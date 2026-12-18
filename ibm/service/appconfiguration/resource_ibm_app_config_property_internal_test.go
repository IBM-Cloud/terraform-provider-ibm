// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"testing"
)

func TestPropertySchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "property", DataSourceIBMAppConfigProperty())
	ValidateDataSource(t, "properties", DataSourceIBMAppConfigProperties())
	ValidateResource(t, "property", ResourceIBMAppConfigProperty())
}

func propertyConfig() map[string]any {
	return map[string]any{
		"guid": "guid", "environment_id": "dev", "property_id": "p1", "name": "P", "type": "STRING",
		"format": "JSON", "value": `{"a":1}`,
	}
}

func fakePropertyAPI(t *testing.T, exists bool) (any, *[]Request) {
	return NewMeta(t, func(r Request) Reply {
		if r.Method == http.MethodGet && !exists {
			return Reply{Status: http.StatusNotFound, Body: map[string]any{}}
		}
		exists = true
		return Reply{Status: http.StatusOK, Body: map[string]any{
			"property_id": "p1", "name": "P", "type": "STRING", "format": "JSON", "value": map[string]any{"a": 1},
		}}
	})
}

func TestCreateNewProperty(t *testing.T) {
	meta, calls := fakePropertyAPI(t, false)
	state := Apply(t, ResourceIBMAppConfigProperty(), meta, nil, propertyConfig())

	created := (*calls)[len(*calls)-1]
	if created.Method != http.MethodPost || created.Body["value"].(map[string]any)["a"] != float64(1) {
		t.Fatalf("a JSON value must be sent as an object, got %+v", created)
	}
	if state.ID != "guid/dev/p1" || state.Attributes["value"] != `{"a":1}` {
		t.Fatalf("unexpected state: %v", state)
	}
}

func TestCreateExistingPropertyUpdatesIt(t *testing.T) {
	meta, calls := fakePropertyAPI(t, true)
	Apply(t, ResourceIBMAppConfigProperty(), meta, nil, propertyConfig())

	updated := (*calls)[len(*calls)-1]
	if updated.Method != http.MethodPut || updated.Path != "/environments/dev/properties/p1" {
		t.Fatalf("a property that exists must be updated, got %+v", updated)
	}
}

func TestExistingPropertyWithAnotherFormatIsRejected(t *testing.T) {
	meta, calls := fakePropertyAPI(t, true)
	input := propertyConfig()
	input["format"], input["value"] = "TEXT", "plain"
	if err := TryApply(t, ResourceIBMAppConfigProperty(), meta, nil, input); err == nil || len(*calls) != 1 {
		t.Fatalf("a format that differs from the server must stop before any update, got %v after %d calls", err, len(*calls))
	}
}
