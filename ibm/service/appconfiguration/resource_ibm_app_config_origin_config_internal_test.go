// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"testing"
)

func TestOriginConfigSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "origin config", DataSourceIBMAppConfigOriginConfig())
	ValidateResource(t, "origin config", ResourceIBMAppConfigOriginConfig())
}

func TestSingletonWithoutDelete(t *testing.T) {
	stored := map[string]any{"allowed_origins": []any{"*"}}
	meta, calls := NewMeta(t, func(r Request) Reply {
		if r.Method == http.MethodPut {
			stored["allowed_origins"] = r.Body["allowed_origins"]
		}
		return Reply{Status: http.StatusOK, Body: stored}
	})
	res := ResourceIBMAppConfigOriginConfig()
	state := Apply(t, res, meta, nil, map[string]any{"guid": "guid", "allowed_origins": []any{"https://a.com"}})
	if state.ID != "guid" || state.Attributes["allowed_origins.0"] != "https://a.com" {
		t.Fatalf("unexpected state: %v", state)
	}
	state = Refresh(t, res, meta, state)
	before := len(*calls)
	Destroy(t, res, meta, state)
	if len(*calls) != before {
		t.Fatal("the API has no delete call, destroying must only touch the state")
	}
}
