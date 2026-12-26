package provider

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	freshrss "github.com/daeho-ro/freshrss-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*subscriptionResource)(nil)
	_ resource.ResourceWithConfigure   = (*subscriptionResource)(nil)
	_ resource.ResourceWithImportState = (*subscriptionResource)(nil)
)

type subscriptionResource struct {
	client *freshrss.Client
}

type subscriptionModel struct {
	ID          types.String `tfsdk:"id"`
	URL         types.String `tfsdk:"url"`
	ResolvedURL types.String `tfsdk:"resolved_url"`
	Title       types.String `tfsdk:"title"`
	Category    types.String `tfsdk:"category"`
}

func NewSubscriptionResource() resource.Resource {
	return &subscriptionResource{}
}

func (r *subscriptionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscription"
}

func (r *subscriptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a FreshRSS feed subscription through the Google Reader API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The FreshRSS subscription ID in `feed/<id>` format.",
			},
			"url": schema.StringAttribute{
				Required:      true,
				Description:   "The HTTP or HTTPS URL of the feed. Changing this URL replaces the subscription.",
				Validators:    []validator.String{feedURLValidator{}},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"resolved_url": schema.StringAttribute{
				Computed:    true,
				Description: "The feed URL returned by FreshRSS when Terraform creates or refreshes the subscription.",
			},
			"title": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The subscription title. If omitted, Terraform uses the title from FreshRSS.",
				Validators:  []validator.String{freshRSSNameValidator{}},
			},
			"category": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The category name. FreshRSS can create a missing category when assigning the feed. Set this to `Uncategorized` to move a feed back to the default category.",
				Validators:  []validator.String{freshRSSNameValidator{}},
			},
		},
	}
}

func (r *subscriptionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = readerClient(req.ProviderData, &resp.Diagnostics)
}

func (r *subscriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config subscriptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	feedURL := plan.URL.ValueString()
	existing, err := r.client.FindSubscription(ctx, feedURL)
	switch {
	case err == nil:
		resp.Diagnostics.AddError("Subscription already exists", fmt.Sprintf("Import %s to manage the existing subscription.", existing.ID))
		return
	case errors.Is(err, freshrss.ErrHidden):
		resp.Diagnostics.AddError("Subscription is hidden", "Show the subscription in FreshRSS and import it before managing it.")
		return
	case !errors.Is(err, freshrss.ErrNotFound):
		resp.Diagnostics.AddError("Could not check the subscription", err.Error())
		return
	}

	id, err := r.client.CreateSubscription(ctx, feedURL)
	if err != nil {
		resp.Diagnostics.AddError("Could not subscribe to the feed", err.Error())
		return
	}

	// Retain the ID if a later request fails so a successful add is recoverable.
	state := subscriptionModel{ID: types.StringValue(id), URL: plan.URL}
	current, err := r.client.GetSubscription(ctx, id, feedURL)
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		resp.Diagnostics.AddError("Subscription was created but could not be read", err.Error())
		return
	}

	updated, err := r.applyMetadata(ctx, config, current)
	state = subscriptionState(plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if err != nil {
		resp.Diagnostics.AddError("Subscription was created but its settings could not be applied", err.Error())
	}
}

func (r *subscriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state subscriptionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current, err := r.client.GetSubscription(ctx, state.ID.ValueString(), state.knownURL())
	if errors.Is(err, freshrss.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the subscription", err.Error())
		return
	}
	state = subscriptionState(state, current)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *subscriptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config subscriptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current, err := r.client.GetSubscription(ctx, state.ID.ValueString(), state.knownURL())
	if err != nil {
		resp.Diagnostics.AddError("Could not read the subscription before updating it", err.Error())
		return
	}
	updated, err := r.applyMetadata(ctx, config, current)
	if err != nil {
		resp.Diagnostics.AddError("Could not update the subscription", err.Error())
		return
	}
	state = subscriptionState(plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *subscriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state subscriptionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	_, err := r.client.GetSubscription(ctx, id, state.knownURL())
	if errors.Is(err, freshrss.ErrNotFound) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not check the subscription before removing it", err.Error())
		return
	}
	if err := r.client.DeleteSubscription(ctx, id); err != nil && !errors.Is(err, freshrss.ErrNotFound) {
		resp.Diagnostics.AddError("Could not unsubscribe from the feed", err.Error())
	}
}

func (r *subscriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	rawID, ok := strings.CutPrefix(req.ID, "feed/")
	id, err := strconv.ParseInt(rawID, 10, 64)
	if !ok || err != nil || id <= 0 || strconv.FormatInt(id, 10) != rawID {
		resp.Diagnostics.AddError("Invalid subscription import ID", "Use the FreshRSS feed ID in feed/<id> form, for example feed/42.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *subscriptionResource) applyMetadata(ctx context.Context, desired subscriptionModel, current freshrss.Subscription) (freshrss.Subscription, error) {
	var title, category *string
	if !desired.Title.IsNull() && !desired.Title.IsUnknown() {
		value := desired.Title.ValueString()
		if value != current.Title {
			title = &value
		}
	}
	if !desired.Category.IsNull() && !desired.Category.IsUnknown() {
		value := desired.Category.ValueString()
		if value != current.Category {
			category = &value
		}
	}
	if title == nil && category == nil {
		return current, nil
	}
	if err := r.client.UpdateSubscription(ctx, current.ID, title, category); err != nil {
		return current, err
	}
	updated, err := r.client.GetSubscription(ctx, current.ID, current.URL)
	if err != nil {
		return current, err
	}
	if title != nil && *title != updated.Title {
		return updated, errors.New("FreshRSS did not return the requested subscription title")
	}
	if category != nil && *category != updated.Category {
		return updated, errors.New("FreshRSS did not return the requested subscription category")
	}
	return updated, nil
}

func (state subscriptionModel) knownURL() string {
	if resolved := state.ResolvedURL.ValueString(); resolved != "" {
		return resolved
	}
	return state.URL.ValueString()
}

func subscriptionState(prior subscriptionModel, current freshrss.Subscription) subscriptionModel {
	prior.ID = types.StringValue(current.ID)
	prior.ResolvedURL = types.StringValue(current.URL)
	if prior.URL.IsNull() || prior.URL.IsUnknown() {
		prior.URL = prior.ResolvedURL
	}
	prior.Title = types.StringValue(current.Title)
	prior.Category = types.StringValue(current.Category)
	return prior
}

type feedURLValidator struct{}

func (feedURLValidator) Description(context.Context) string {
	return "Enter an HTTP or HTTPS feed URL without embedded credentials or a URL fragment."
}

func (v feedURLValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (feedURLValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	raw := req.ConfigValue.ValueString()
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || strings.Contains(raw, "#") || raw != strings.TrimSpace(raw) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid feed URL", "Set an absolute HTTP(S) feed URL without user information, a fragment, or surrounding whitespace.")
	}
}
