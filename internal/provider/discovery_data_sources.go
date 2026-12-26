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
		description: "Lists the names of the user's subscription categories in FreshRSS.",
		list:        (*freshrss.Client).ListCategories,
	}
}

func NewLabelsDataSource() datasource.DataSource {
	return &namesDataSource{
		suffix:      "_labels",
		description: "Lists the names of the user's article labels in FreshRSS.",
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
				Description: "Names in lexicographic order.",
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
		Description: "Lists the FreshRSS subscriptions visible through the Google Reader API.",
		Attributes: map[string]schema.Attribute{
			"subscriptions": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Subscriptions sorted lexicographically by stream ID. FreshRSS omits hidden feeds.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":       schema.StringAttribute{Computed: true, Description: "The stream ID, such as `feed/42`."},
						"url":      schema.StringAttribute{Computed: true, Description: "The feed URL stored in FreshRSS."},
						"title":    schema.StringAttribute{Computed: true, Description: "The current subscription title."},
						"html_url": schema.StringAttribute{Computed: true, Description: "The website URL associated with the feed."},
						"priority": schema.StringAttribute{Computed: true, Description: "The feed priority reported by FreshRSS. Older versions may omit this value."},
						"category": schema.StringAttribute{Computed: true, Description: "The name of the category that contains the feed."},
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
