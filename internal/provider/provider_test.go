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
			t.Fatalf("provider schema error %s %s", d.Summary, d.Detail)
		}
	}
	var attributes []string
	for _, a := range schema.Provider.Block.Attributes {
		attributes = append(attributes, a.Name)
		if a.Name == "api_password" && !a.Sensitive {
			t.Error("API password is missing the sensitive flag")
		}
	}
	slices.Sort(attributes)
	if !slices.Equal(attributes, []string{"api_password", "url", "username"}) {
		t.Errorf("unexpected provider attributes %v", attributes)
	}
	if got := slices.Sorted(maps.Keys(schema.ResourceSchemas)); !slices.Equal(got, []string{
		"freshrss_category", "freshrss_label", "freshrss_subscription",
	}) {
		t.Errorf("unexpected resources %v", got)
	}
	if got := slices.Sorted(maps.Keys(schema.DataSourceSchemas)); !slices.Equal(got, []string{
		"freshrss_categories", "freshrss_category", "freshrss_label",
		"freshrss_labels", "freshrss_subscription", "freshrss_subscriptions",
	}) {
		t.Errorf("unexpected data sources %v", got)
	}
}

func TestReaderConfiguration(t *testing.T) {
	t.Setenv("FRESHRSS_URL", "https://rss.example.invalid")
	t.Setenv("FRESHRSS_USERNAME", "reader")
	t.Setenv("FRESHRSS_API_PASSWORD", "fixture-password")
	if client, d := configureClient(providerModel{}); d.HasError() || client == nil {
		t.Fatalf("could not configure the provider from environment variables %v", d)
	}

	// Explicit empty strings and unknown values must not fall back to environment variables.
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
				t.Error("accepted an invalid provider configuration")
			}
		})
	}

	t.Setenv("FRESHRSS_URL", "")
	t.Setenv("FRESHRSS_USERNAME", "")
	t.Setenv("FRESHRSS_API_PASSWORD", "")
	if client, d := configureClient(providerModel{}); d.ErrorsCount() != 3 || client != nil {
		t.Errorf("expected a diagnostic for each missing setting, got %v", d)
	}
	cfg := providerModel{
		URL:         types.StringValue("https://rss.example.invalid"),
		Username:    types.StringValue("reader"),
		APIPassword: types.StringValue("fixture-password"),
	}
	if client, d := configureClient(cfg); d.HasError() || client == nil {
		t.Fatalf("could not create a client with explicit settings %v", d)
	}
}
