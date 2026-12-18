// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"testing"
)

func TestMetricSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "metric", DataSourceIBMAppConfigMetric())
	ValidateDataSource(t, "metrics", DataSourceIBMAppConfigMetrics())
	ValidateResource(t, "metric", ResourceIBMAppConfigMetric())
}

func TestFavoriteHasItsOwnCall(t *testing.T) {
	stored := map[string]any{"metric_id": "m1", "metric_name": "M", "is_favorite": false}
	meta, calls := NewMeta(t, func(r Request) Reply {
		if r.Method != http.MethodGet {
			for key, value := range r.Body {
				stored[key] = value
			}
		}
		return Reply{Status: http.StatusOK, Body: stored}
	})
	res := ResourceIBMAppConfigMetric()
	config := map[string]any{
		"guid": "guid", "metric_id": "m1", "metric_name": "M", "event_type": "CUSTOM", "metric_type": "COUNT",
		"event_key": "k", "direction": "HIGHER", "is_favorite": true,
	}
	state := Apply(t, res, meta, nil, config)
	if got := (*calls)[len(*calls)-1]; got.Method != http.MethodPatch || got.Path != "/metrics/m1/favorite" {
		t.Fatalf("expected the favorite call after create, got %+v", got)
	}

	config["is_favorite"] = false
	before := len(*calls)
	Apply(t, res, meta, state, config)
	for _, call := range (*calls)[before:] {
		if call.Path == "/metrics/m1" && call.Method == http.MethodPut {
			t.Fatalf("a favorite change must not update the metric: %+v", call)
		}
	}
}
