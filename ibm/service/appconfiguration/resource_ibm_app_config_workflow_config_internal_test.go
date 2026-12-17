// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"strings"
	"testing"
)

func TestWorkflowSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "workflow config", DataSourceIBMAppConfigWorkflowConfig())
	ValidateDataSource(t, "workflow configs", DataSourceIBMAppConfigWorkflowConfigs())
	ValidateResource(t, "workflow config", ResourceIBMAppConfigWorkflowConfig())
}

func TestProviderConfigIsSentAsProvider(t *testing.T) {
	stored := map[string]any{}
	meta, calls := NewMeta(t, func(r Request) Reply {
		for key, value := range r.Body {
			stored[key] = value
		}
		stored["workflow_id"] = "w1"
		return Reply{Status: http.StatusOK, Body: stored}
	})
	res := ResourceIBMAppConfigWorkflowConfig()
	state := Apply(t, res, meta, nil, map[string]any{
		"guid": "guid", "name": "W", "workflow_id": "w1", "enabled": true,
		"provider_config": []any{map[string]any{
			"type": "SERVICENOW_IBM",
			"metadata": []any{map[string]any{
				"crn_mask": "mask", "sm_secret_crn": "crn", "approval_expiration": 7,
				"approval_groups": []any{"group"}, "service_environment": "production",
			}},
		}},
		"scope": []any{map[string]any{"collections": []any{map[string]any{"mode": "ALL"}}}},
	})
	body := (*calls)[0].Body
	provider, _ := body["provider"].(map[string]any)
	if provider["type"] != "SERVICENOW_IBM" || provider["metadata"].(map[string]any)["crn_mask"] != "mask" {
		t.Fatalf("provider_config must be sent as `provider`: %v", body)
	}
	if provider["metadata"].(map[string]any)["approval_groups"].([]any)[0] != "group" {
		t.Fatalf("approval_groups was not sent: %v", body)
	}
	if state.Attributes["provider_config.0.metadata.0.crn_mask"] != "mask" ||
		state.Attributes["scope.0.collections.0.mode"] != "ALL" {
		t.Fatalf("response was not stored: %v", state.Attributes)
	}
}

func TestConfigIsValidated(t *testing.T) {
	collections := []any{map[string]any{"mode": "ALL"}}
	cases := []struct {
		name     string
		provider map[string]any
		scope    map[string]any
		want     string
	}{
		{"ibm lacks required settings", map[string]any{"type": "SERVICENOW_IBM", "metadata": []any{map[string]any{"crn_mask": "m"}}},
			map[string]any{"collections": collections}, "approval_expiration, sm_secret_crn"},
		{"external lacks required settings", map[string]any{"type": "SERVICENOW_EXTERNAL", "metadata": []any{map[string]any{"approval_expiration": 7}}},
			map[string]any{"collections": collections}, "approval_group_name, sm_secret_id, workflow_url"},
		{"empty scope", map[string]any{"type": "SERVICENOW_IBM", "metadata": []any{map[string]any{
			"approval_expiration": 7, "crn_mask": "m", "sm_secret_crn": "c"}}},
			map[string]any{}, "scope requires at least one of"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			meta, calls := NewMeta(t, func(Request) Reply {
				return Reply{Status: http.StatusOK, Body: map[string]any{}}
			})
			err := TryApply(t, ResourceIBMAppConfigWorkflowConfig(), meta, nil, map[string]any{
				"guid": "guid", "name": "W", "workflow_id": "w1", "enabled": true,
				"provider_config": []any{tc.provider}, "scope": []any{tc.scope},
			})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got error %v, want one with %q", err, tc.want)
			}
			if len(*calls) != 0 {
				t.Fatalf("the API must not be called: %v", *calls)
			}
		})
	}
}
