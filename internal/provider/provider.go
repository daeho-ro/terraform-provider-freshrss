package provider

import (
	"context"
	"os"

	freshrss "github.com/daeho-ro/freshrss-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const Address = "registry.terraform.io/daeho-ro/freshrss"

var _ provider.Provider = (*freshRSSProvider)(nil)

type freshRSSProvider struct {
	version string
}

type providerModel struct {
	URL         types.String `tfsdk:"url"`
	Username    types.String `tfsdk:"username"`
	APIPassword types.String `tfsdk:"api_password"`
}

func readerClient(data any, diagnostics *diag.Diagnostics) *freshrss.Client {
	if data == nil {
		// The provider may still be unconfigured during schema validation.
		return nil
	}
	client, ok := data.(*freshrss.Client)
	if !ok || client == nil {
		diagnostics.AddError("Invalid FreshRSS client", "The provider did not supply a valid FreshRSS client.")
		return nil
	}
	return client
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &freshRSSProvider{version: version}
	}
}

func (p *freshRSSProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "freshrss"
	resp.Version = p.version
}

func (p *freshRSSProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages subscriptions, categories, and article labels through the Google Reader API in FreshRSS.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The base URL of the FreshRSS instance, including any installation path. Defaults to the value of `FRESHRSS_URL`.",
			},
			"username": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The FreshRSS username. Defaults to the value of `FRESHRSS_USERNAME`.",
			},
			"api_password": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "The API password set in the user's FreshRSS profile. Defaults to the value of `FRESHRSS_API_PASSWORD`.",
			},
		},
	}
}

func (p *freshRSSProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, diags := configureClient(config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.ResourceData = client
	resp.DataSourceData = client
}

func configureClient(config providerModel) (*freshrss.Client, diag.Diagnostics) {
	var diagnostics diag.Diagnostics
	for _, setting := range []struct {
		attribute string
		env       string
		value     *types.String
	}{
		{"url", "FRESHRSS_URL", &config.URL},
		{"username", "FRESHRSS_USERNAME", &config.Username},
		{"api_password", "FRESHRSS_API_PASSWORD", &config.APIPassword},
	} {
		if setting.value.IsUnknown() {
			diagnostics.AddAttributeError(path.Root(setting.attribute), "Unknown FreshRSS setting", "The value of "+setting.attribute+" must be known before the provider connects.")
			continue
		}
		if setting.value.IsNull() {
			*setting.value = types.StringValue(os.Getenv(setting.env))
		}
		if setting.value.ValueString() == "" {
			diagnostics.AddAttributeError(path.Root(setting.attribute), "Missing FreshRSS setting", "Set the "+setting.attribute+" attribute or the "+setting.env+" environment variable.")
		}
	}
	if diagnostics.HasError() {
		return nil, diagnostics
	}
	client, err := freshrss.NewClient(config.URL.ValueString(), config.Username.ValueString(), config.APIPassword.ValueString(), nil)
	if err != nil {
		diagnostics.AddError("Invalid FreshRSS connection settings", err.Error())
		return nil, diagnostics
	}
	return client, diagnostics
}

func (p *freshRSSProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewSubscriptionResource, NewCategoryResource, NewLabelResource,
	}
}

func (p *freshRSSProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewCategoriesDataSource, NewLabelsDataSource, NewSubscriptionsDataSource,
		NewCategoryDataSource, NewLabelDataSource, NewSubscriptionDataSource,
	}
}
