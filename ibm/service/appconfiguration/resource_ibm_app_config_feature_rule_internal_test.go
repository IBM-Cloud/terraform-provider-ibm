// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"testing"
)

func TestRuleSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "rule", DataSourceIBMAppConfigFeatureRule())
	ValidateDataSource(t, "rules", DataSourceIBMAppConfigFeatureRules())
	ValidateResource(t, "rule", ResourceIBMAppConfigFeatureRule())
}

func TestValueFollowsTheTypeOfTheFeature(t *testing.T) {
	meta, calls := NewMeta(t, func(r Request) Reply {
		if r.Path == "/environments/dev/features/f1" {
			return Reply{Status: http.StatusOK, Body: map[string]any{"feature_id": "f1", "type": "NUMERIC"}}
		}
		return Reply{Status: http.StatusOK, Body: map[string]any{
			"rule_id": "r1", "value": 7, "order": 1, "rules": []any{map[string]any{"segments": []any{"s1"}}},
		}}
	})
	state := Apply(t, ResourceIBMAppConfigFeatureRule(), meta, nil, map[string]any{
		"guid": "guid", "environment_id": "dev", "feature_id": "f1", "rule_id": "r1", "value": "7",
		"rules": []any{map[string]any{"segments": []any{"s1"}}},
	})
	created := (*calls)[len(*calls)-1]
	if created.Method != http.MethodPost || created.Body["value"] != float64(7) {
		t.Fatalf("a numeric feature needs a number as value: %+v", created)
	}
	if state.ID != "guid/dev/f1/r1" || state.Attributes["value"] != "7" {
		t.Fatalf("unexpected state: %v", state)
	}
}
