package provider

import (
	"maps"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestPublicAPISchema(t *testing.T) {
	server := providerserver.NewProtocol6(New("test")())()
	schema, err := server.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range schema.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("프로바이더 스키마 오류 %s %s", d.Summary, d.Detail)
		}
	}
	var attributes []string
	for _, a := range schema.Provider.Block.Attributes {
		attributes = append(attributes, a.Name)
		if a.Name == "api_password" && !a.Sensitive {
			t.Error("API 비밀번호가 민감 정보로 표시되지 않았습니다")
		}
	}
	slices.Sort(attributes)
	if !slices.Equal(attributes, []string{"api_password", "url", "username"}) {
		t.Errorf("프로바이더 속성 확인 필요 %v", attributes)
	}
	if got := slices.Sorted(maps.Keys(schema.ResourceSchemas)); !slices.Equal(got, []string{
		"freshrss_category", "freshrss_label", "freshrss_subscription",
	}) {
		t.Errorf("리소스 목록 확인 필요 %v", got)
	}
	if got := slices.Sorted(maps.Keys(schema.DataSourceSchemas)); !slices.Equal(got, []string{
		"freshrss_categories", "freshrss_category", "freshrss_label",
		"freshrss_labels", "freshrss_subscription", "freshrss_subscriptions",
	}) {
		t.Errorf("데이터 소스 목록 확인 필요 %v", got)
	}
}

func TestReaderConfiguration(t *testing.T) {
	t.Setenv("FRESHRSS_URL", "https://rss.example.invalid")
	t.Setenv("FRESHRSS_USERNAME", "reader")
	t.Setenv("FRESHRSS_API_PASSWORD", "fixture-password")
	if client, d := configureClient(providerModel{}); d.HasError() || client == nil {
		t.Fatalf("환경 변수 설정 실패 %v", d)
	}

	// 명시적으로 설정한 빈 문자열과 미확정 값은 환경 변수로 대체하지 않습니다.
	for name, cfg := range map[string]providerModel{
		"missing-url":      {URL: types.StringValue("")},
		"malformed-url":    {URL: types.StringValue("invalid")},
		"missing-username": {Username: types.StringValue("")},
		"missing-password": {APIPassword: types.StringValue("")},
		"unknown-url":      {URL: types.StringUnknown()},
		"unknown-username": {Username: types.StringUnknown()},
		"unknown-password": {APIPassword: types.StringUnknown()},
	} {
		t.Run(name, func(t *testing.T) {
			if client, d := configureClient(cfg); !d.HasError() || client != nil {
				t.Error("유효하지 않은 설정을 허용했습니다")
			}
		})
	}

	t.Setenv("FRESHRSS_URL", "")
	t.Setenv("FRESHRSS_USERNAME", "")
	t.Setenv("FRESHRSS_API_PASSWORD", "")
	if client, d := configureClient(providerModel{}); d.ErrorsCount() != 3 || client != nil {
		t.Errorf("필수 설정 누락 검사 실패 %v", d)
	}
	cfg := providerModel{
		URL:         types.StringValue("https://rss.example.invalid"),
		Username:    types.StringValue("reader"),
		APIPassword: types.StringValue("fixture-password"),
	}
	if client, d := configureClient(cfg); d.HasError() || client == nil {
		t.Fatalf("명시한 설정으로 클라이언트 생성 실패 %v", d)
	}
}
