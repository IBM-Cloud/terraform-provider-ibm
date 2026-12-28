// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"testing"
)

func TestSegmentSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "segment", DataSourceIBMAppConfigSegment())
	ValidateDataSource(t, "segments", DataSourceIBMAppConfigSegments())
	ValidateResource(t, "segment", ResourceIBMAppConfigSegment())
}

func TestCreateSendsRules(t *testing.T) {
	rules := []any{map[string]any{"attribute_name": "email", "operator": "endsWith", "values": []any{"@ibm.com"}}}
	meta, calls := NewMeta(t, func(r Request) Reply {
		return Reply{Status: http.StatusOK, Body: map[string]any{
			"segment_id": "s1", "name": "S", "rules": rules,
		}}
	})
	state := Apply(t, ResourceIBMAppConfigSegment(), meta, nil, map[string]any{
		"guid": "guid", "segment_id": "s1", "name": "S", "rules": rules,
	})
	sent := (*calls)[0].Body["rules"].([]any)[0].(map[string]any)
	if sent["attribute_name"] != "email" || sent["values"].([]any)[0] != "@ibm.com" {
		t.Fatalf("rules were not sent as the API expects: %v", (*calls)[0].Body)
	}
	if state.Attributes["rules.0.operator"] != "endsWith" {
		t.Fatalf("rules were not stored: %v", state.Attributes)
	}
}
