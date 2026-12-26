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
		// 스키마를 검증할 때는 프로바이더가 아직 설정되지 않을 수 있습니다.
		return nil
	}
	client, ok := data.(*freshrss.Client)
	if !ok || client == nil {
		diagnostics.AddError("FreshRSS 클라이언트 설정 오류", "프로바이더에서 유효한 FreshRSS 클라이언트를 전달받지 못했습니다.")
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
		MarkdownDescription: "FreshRSS의 Google Reader 호환 API로 사용자 계정의 구독, 카테고리, 라벨을 관리합니다.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "FreshRSS 인스턴스의 기본 URL입니다. 생략하면 `FRESHRSS_URL` 환경 변수 값을 사용합니다.",
			},
			"username": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "FreshRSS 사용자 이름입니다. 생략하면 `FRESHRSS_USERNAME` 환경 변수 값을 사용합니다.",
			},
			"api_password": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "FreshRSS 사용자 프로필에서 설정한 API 비밀번호입니다. 생략하면 `FRESHRSS_API_PASSWORD` 환경 변수 값을 사용합니다.",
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
			diagnostics.AddAttributeError(path.Root(setting.attribute), "FreshRSS 설정값을 확인할 수 없습니다", "프로바이더에 연결하기 전에 "+setting.attribute+" 값을 확정하세요.")
			continue
		}
		if setting.value.IsNull() {
			*setting.value = types.StringValue(os.Getenv(setting.env))
		}
		if setting.value.ValueString() == "" {
			diagnostics.AddAttributeError(path.Root(setting.attribute), "FreshRSS 설정값이 필요합니다", setting.attribute+" 속성 또는 "+setting.env+" 환경 변수를 지정하세요.")
		}
	}
	if diagnostics.HasError() {
		return nil, diagnostics
	}
	client, err := freshrss.NewClient(config.URL.ValueString(), config.Username.ValueString(), config.APIPassword.ValueString(), nil)
	if err != nil {
		diagnostics.AddError("FreshRSS 연결 설정이 올바르지 않습니다", err.Error())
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
