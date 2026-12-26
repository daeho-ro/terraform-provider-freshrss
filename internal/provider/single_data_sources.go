package provider

import (
	"context"
	"errors"

	freshrss "github.com/daeho-ro/freshrss-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type singleNameSource struct {
	discoveryClient
	kind  string
	check func(*freshrss.Client, context.Context, string) error
}

type singleNameModel struct {
	Name types.String `tfsdk:"name"`
	ID   types.String `tfsdk:"id"`
}

func NewCategoryDataSource() datasource.DataSource {
	return &singleNameSource{kind: "category", check: (*freshrss.Client).GetCategory}
}
func NewLabelDataSource() datasource.DataSource {
	return &singleNameSource{kind: "label", check: (*freshrss.Client).GetLabel}
}
func (d *singleNameSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.kind
}
func (d *singleNameSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	kindName := d.kind
	resp.Schema = schema.Schema{
		Description: "Looks up a FreshRSS " + kindName + " by its exact name.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{Required: true, Description: "The exact name of the " + kindName + " in FreshRSS.", Validators: []validator.String{freshRSSNameValidator{}}},
			"id":   schema.StringAttribute{Computed: true, Description: "The Google Reader stream ID for the " + kindName + "."},
		},
	}
}
func (d *singleNameSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config singleNameModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := d.check(d.client, ctx, config.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not find FreshRSS "+d.kind, err.Error())
		return
	}
	config.ID = types.StringValue(string(freshrss.CategoryStream(config.Name.ValueString())))
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

type singleSubscriptionSource struct{ discoveryClient }
type singleSubscriptionModel struct {
	ID       types.String `tfsdk:"id"`
	URL      types.String `tfsdk:"url"`
	Title    types.String `tfsdk:"title"`
	Category types.String `tfsdk:"category"`
	HTMLURL  types.String `tfsdk:"html_url"`
	Priority types.String `tfsdk:"priority"`
}

func NewSubscriptionDataSource() datasource.DataSource { return &singleSubscriptionSource{} }
func (*singleSubscriptionSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscription"
}
func (*singleSubscriptionSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Looks up a visible FreshRSS subscription. Specify exactly one of `id` or `url`.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Optional: true, Computed: true, Description: "The stream ID, such as `feed/42`."},
			"url":      schema.StringAttribute{Optional: true, Computed: true, Description: "The exact feed URL stored in FreshRSS.", Validators: []validator.String{feedURLValidator{}}},
			"title":    schema.StringAttribute{Computed: true, Description: "The current subscription title."},
			"html_url": schema.StringAttribute{Computed: true, Description: "The website URL associated with the feed."},
			"priority": schema.StringAttribute{Computed: true, Description: "The feed priority reported by FreshRSS. Older versions may omit this value."},
			"category": schema.StringAttribute{Computed: true, Description: "The name of the category that contains the feed."},
		},
	}
}
func (m singleSubscriptionModel) validSelector() bool { return m.ID.IsNull() != m.URL.IsNull() }
func (*singleSubscriptionSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var m singleSubscriptionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if !resp.Diagnostics.HasError() && !m.ID.IsUnknown() && !m.URL.IsUnknown() && !m.validSelector() {
		resp.Diagnostics.AddError("Invalid subscription selector", "Set exactly one of id or url.")
	}
}
func (d *singleSubscriptionSource) lookup(ctx context.Context, m singleSubscriptionModel) (freshrss.Subscription, error) {
	if !m.validSelector() {
		return freshrss.Subscription{}, errors.New("set exactly one of id or url")
	}
	if !m.ID.IsNull() {
		return d.client.GetSubscription(ctx, m.ID.ValueString(), "")
	}
	return d.client.FindSubscription(ctx, m.URL.ValueString())
}
func (d *singleSubscriptionSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m singleSubscriptionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	s, err := d.lookup(ctx, m)
	if err != nil {
		resp.Diagnostics.AddError("Could not find FreshRSS subscription", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &singleSubscriptionModel{
		ID: types.StringValue(s.ID), URL: types.StringValue(s.URL), Title: types.StringValue(s.Title), Category: types.StringValue(s.Category),
		HTMLURL: types.StringValue(s.HTMLURL), Priority: types.StringValue(s.Priority),
	})...)
}

var _ datasource.DataSourceWithValidateConfig = (*singleSubscriptionSource)(nil)
