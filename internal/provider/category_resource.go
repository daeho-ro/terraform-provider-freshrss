package provider

import (
	"context"
	"errors"

	freshrss "github.com/daeho-ro/freshrss-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*categoryResource)(nil)
	_ resource.ResourceWithConfigure   = (*categoryResource)(nil)
	_ resource.ResourceWithImportState = (*categoryResource)(nil)
)

type categoryResource struct {
	client *freshrss.Client
}

type categoryModel struct {
	Name                       types.String `tfsdk:"name"`
	MoveFeedsToDefaultOnDelete types.Bool   `tfsdk:"move_feeds_to_default_on_delete"`
}

func NewCategoryResource() resource.Resource {
	return &categoryResource{}
}

func (r *categoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_category"
}

func (r *categoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a FreshRSS subscription category by name.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The exact category name in FreshRSS. Use this name to import an existing category.",
				Validators:  []validator.String{freshRSSNameValidator{}},
			},
			"move_feeds_to_default_on_delete": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Set to `true` to move subscriptions to the default category (`Uncategorized`) before deleting this category. The default is `false`, which allows deletion only when the category is empty.",
			},
		},
	}
}

func (r *categoryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = readerClient(req.ProviderData, &resp.Diagnostics)
}

func (r *categoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan categoryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.CreateCategory(ctx, plan.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not create the category", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *categoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state categoryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.GetCategory(ctx, state.Name.ValueString())
	if errors.Is(err, freshrss.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the category", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *categoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state categoryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	from, to := state.Name.ValueString(), plan.Name.ValueString()
	if from != to {
		if err := r.client.RenameCategory(ctx, from, to); err != nil {
			resp.Diagnostics.AddError("Could not rename the category", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *categoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state categoryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteCategory(ctx, state.Name.ValueString(), state.MoveFeedsToDefaultOnDelete.ValueBool())
	if err != nil && !errors.Is(err, freshrss.ErrNotFound) {
		resp.Diagnostics.AddError("Could not delete the category", err.Error())
	}
}

func (r *categoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if err := freshrss.ValidateName(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid category import name", err.Error())
		return
	}
	state := categoryModel{
		Name:                       types.StringValue(req.ID),
		MoveFeedsToDefaultOnDelete: types.BoolValue(false),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
