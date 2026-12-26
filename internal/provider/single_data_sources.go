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
	kindName := map[string]string{"category": "카테고리", "label": "라벨"}[d.kind]
	resp.Schema = schema.Schema{
		Description: "정확한 이름으로 FreshRSS " + kindName + " 정보를 조회합니다.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{Required: true, Description: "FreshRSS에 등록된 정확한 " + kindName + " 이름입니다.", Validators: []validator.String{freshRSSNameValidator{}}},
			"id":   schema.StringAttribute{Computed: true, Description: "해당 " + kindName + "의 Google Reader 스트림 ID입니다."},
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
		Description: "숨김 처리하지 않은 FreshRSS 구독 하나를 조회합니다. `id`와 `url` 중 하나만 지정하세요.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Optional: true, Computed: true, Description: "`feed/42`와 같은 스트림 ID입니다."},
			"url":      schema.StringAttribute{Optional: true, Computed: true, Description: "FreshRSS에 저장된 피드 URL을 정확히 입력하세요.", Validators: []validator.String{feedURLValidator{}}},
			"title":    schema.StringAttribute{Computed: true, Description: "현재 구독 제목입니다."},
			"html_url": schema.StringAttribute{Computed: true, Description: "피드가 연결된 웹사이트의 URL입니다."},
			"priority": schema.StringAttribute{Computed: true, Description: "FreshRSS가 반환하는 피드 우선순위입니다. 이전 버전에서는 이 값이 없을 수 있습니다."},
			"category": schema.StringAttribute{Computed: true, Description: "피드가 속한 카테고리의 이름입니다."},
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
