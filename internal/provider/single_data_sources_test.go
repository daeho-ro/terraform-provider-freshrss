package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestSingleSubscriptionSelector(t *testing.T) {
	id, u := types.StringValue("feed/1"), types.StringValue("https://example.org/feed")
	for _, tc := range []struct {
		model singleSubscriptionModel
		want  bool
	}{
		{singleSubscriptionModel{}, false},
		{singleSubscriptionModel{ID: id}, true},
		{singleSubscriptionModel{URL: u}, true},
		{singleSubscriptionModel{ID: id, URL: u}, false},
	} {
		if tc.model.validSelector() != tc.want {
			t.Errorf("invalid selector result for %+v", tc.model)
		}
	}
}
