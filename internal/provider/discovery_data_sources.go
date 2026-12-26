package provider

import (
	"context"
	"slices"
	"strings"

	freshrss "github.com/daeho-ro/freshrss-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*namesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*namesDataSource)(nil)
	_ datasource.DataSource              = (*subscriptionsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*subscriptionsDataSource)(nil)
)

type discoveryClient struct {
	client *freshrss.Client
}

func (d *discoveryClient) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = readerClient(req.ProviderData, &resp.Diagnostics)
}

type namesDataSource struct {
	discoveryClient
	suffix      string
	description string
	list        func(*freshrss.Client, context.Context) ([]string, error)
}

type namesModel struct {
	Names []string `tfsdk:"names"`
}

func NewCategoriesDataSource() datasource.DataSource {
	return &namesDataSource{
		suffix:      "_categories",
		description: "FreshRSS 구독 카테고리의 이름 목록을 조회합니다.",
		list:        (*freshrss.Client).ListCategories,
	}
}

func NewLabelsDataSource() datasource.DataSource {
	return &namesDataSource{
		suffix:      "_labels",
		description: "FreshRSS 사용자 라벨의 이름 목록을 조회합니다.",
		list:        (*freshrss.Client).ListLabels,
	}
}

func (d *namesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + d.suffix
}

func (d *namesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: d.description,
		Attributes: map[string]schema.Attribute{
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "사전순으로 정렬한 이름 목록입니다.",
			},
		},
	}
}

func (d *namesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	names, err := d.list(d.client, ctx)
	if err != nil {
		resp.Diagnostics.AddError("Could not discover FreshRSS names", err.Error())
		return
	}
	if names == nil {
		names = []string{}
	}
	slices.Sort(names)
	resp.Diagnostics.Append(resp.State.Set(ctx, &namesModel{Names: names})...)
}

type subscriptionsDataSource struct {
	discoveryClient
}

type subscriptionsModel struct {
	Subscriptions []subscriptionSummary `tfsdk:"subscriptions"`
}

type subscriptionSummary struct {
	ID       string `tfsdk:"id"`
	URL      string `tfsdk:"url"`
	Title    string `tfsdk:"title"`
	Category string `tfsdk:"category"`
	HTMLURL  string `tfsdk:"html_url"`
	Priority string `tfsdk:"priority"`
}

func NewSubscriptionsDataSource() datasource.DataSource {
	return &subscriptionsDataSource{}
}

func (d *subscriptionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscriptions"
}

func (d *subscriptionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Google Reader API로 조회할 수 있는 FreshRSS 구독 목록을 가져옵니다.",
		Attributes: map[string]schema.Attribute{
			"subscriptions": schema.ListNestedAttribute{
				Computed:    true,
				Description: "스트림 ID를 기준으로 사전순으로 정렬한 구독 목록입니다. FreshRSS에서 숨긴 구독은 제외됩니다.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":       schema.StringAttribute{Computed: true, Description: "`feed/42`와 같은 FreshRSS 스트림 ID입니다."},
						"url":      schema.StringAttribute{Computed: true, Description: "FreshRSS에 저장된 피드 URL입니다."},
						"title":    schema.StringAttribute{Computed: true, Description: "현재 구독 제목입니다."},
						"html_url": schema.StringAttribute{Computed: true, Description: "피드가 연결된 웹사이트의 URL입니다."},
						"priority": schema.StringAttribute{Computed: true, Description: "FreshRSS가 반환하는 피드 우선순위입니다. 이전 버전에서는 이 값이 없을 수 있습니다."},
						"category": schema.StringAttribute{Computed: true, Description: "현재 피드가 속한 FreshRSS 카테고리의 이름입니다."},
					},
				},
			},
		},
	}
}

func (d *subscriptionsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	subscriptions, err := d.client.ListSubscriptions(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Could not discover FreshRSS subscriptions", err.Error())
		return
	}
	slices.SortFunc(subscriptions, func(a, b freshrss.Subscription) int {
		return strings.Compare(a.ID, b.ID)
	})

	state := subscriptionsModel{
		Subscriptions: make([]subscriptionSummary, 0, len(subscriptions)),
	}
	for _, subscription := range subscriptions {
		state.Subscriptions = append(state.Subscriptions, subscriptionSummary{
			ID:       subscription.ID,
			URL:      subscription.URL,
			Title:    subscription.Title,
			Category: subscription.Category,
			HTMLURL:  subscription.HTMLURL, Priority: subscription.Priority,
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
