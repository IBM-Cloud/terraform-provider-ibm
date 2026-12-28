// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestEnvironmentSchemasAreValid(t *testing.T) {
	for name, res := range map[string]*schema.Resource{
		"environment":  DataSourceIBMAppConfigEnvironment(),
		"environments": DataSourceIBMAppConfigEnvironments(),
	} {
		if err := res.InternalValidate(nil, false); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := ResourceIBMAppConfigEnvironment().InternalValidate(nil, true); err != nil {
		t.Errorf("environment resource: %v", err)
	}
}

// jsonTags returns the json keys of a struct type.
func jsonTags(typ reflect.Type) map[string]bool {
	tags := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		if tag := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]; tag != "" && tag != "-" {
			tags[tag] = true
		}
	}
	return tags
}

// SetFromStruct matches response keys to schema keys by name, so computed keys must exist in the SDK structs.
func TestComputedKeysMatchSDK(t *testing.T) {
	inputs := map[string]bool{"guid": true, EnvironmentID: true, "expand": true, "include": true, "sort": true, "tags_in": true, "limit": true, "offset": true}
	single := jsonTags(reflect.TypeOf(appconfigurationv1.Environment{}))
	for key, sch := range DataSourceIBMAppConfigEnvironment().Schema {
		if sch.Computed && !sch.Optional && !single[key] {
			t.Errorf("environment: computed key %q is not in the SDK response", key)
		}
	}
	for key := range ResourceIBMAppConfigEnvironment().Schema {
		if key != "guid" && !single[key] {
			t.Errorf("environment resource: key %q is not in the SDK response", key)
		}
	}
	list := jsonTags(reflect.TypeOf(appconfigurationv1.EnvironmentList{}))
	for key, sch := range DataSourceIBMAppConfigEnvironments().Schema {
		if sch.Computed && !sch.Optional && !inputs[key] && key != environmentResourcesName && !list[key] {
			t.Errorf("environments: computed key %q is not in the SDK response", key)
		}
	}
	if !list["environments"] {
		t.Error("EnvironmentList no longer has an `environments` key")
	}
}

func TestResourceLifecycle(t *testing.T) {
	stored := map[string]any{"environment_id": "dev", "name": "Dev", "color_code": "#FF0000"}
	meta, calls := NewMeta(t, func(r Request) Reply {
		switch r.Method {
		case http.MethodPost, http.MethodPut:
			for key, value := range r.Body {
				stored[key] = value
			}
		case http.MethodDelete:
			return Reply{Status: http.StatusNoContent}
		}
		return Reply{Status: http.StatusOK, Body: stored}
	})
	res := ResourceIBMAppConfigEnvironment()

	state := Apply(t, res, meta, nil, map[string]any{
		"guid": "guid", "environment_id": "dev", "name": "Dev", "color_code": "#FF0000",
	})
	if state.ID != "guid/dev" || state.Attributes["color_code"] != "#FF0000" {
		t.Fatalf("unexpected state after create: %v", state)
	}

	state = Apply(t, res, meta, state, map[string]any{
		"guid": "guid", "environment_id": "dev", "name": "Development", "color_code": "#FF0000",
	})
	last := (*calls)[len(*calls)-1]
	if last.Method != http.MethodPut || last.Body["name"] != "Development" || last.Body["color_code"] != nil {
		t.Fatalf("update must send only the changed name: %+v", last)
	}

	if state = Refresh(t, res, meta, state); state.Attributes["name"] != "Development" {
		t.Fatalf("refresh did not update the state: %v", state)
	}
	Destroy(t, res, meta, state)
}

func TestResourceGoneIsRemovedFromState(t *testing.T) {
	gone := false
	meta, _ := NewMeta(t, func(r Request) Reply {
		if gone {
			return Reply{Status: http.StatusNotFound, Body: map[string]any{}}
		}
		return Reply{Status: http.StatusOK, Body: map[string]any{"environment_id": "dev", "name": "Dev"}}
	})
	res := ResourceIBMAppConfigEnvironment()
	state := Apply(t, res, meta, nil, map[string]any{"guid": "guid", "environment_id": "dev", "name": "Dev"})
	gone = true
	if Refresh(t, res, meta, state) != nil {
		t.Fatal("a resource that is gone must be removed from the state")
	}
}

func TestListFetchesEveryPage(t *testing.T) {
	meta, calls := NewMeta(t, func(r Request) Reply {
		if r.Query == "" {
			return Reply{Status: http.StatusOK, Body: map[string]any{
				"environments": []any{map[string]any{"environment_id": "a", "name": "A"}},
				"next":         map[string]any{"href": "https://x/environments?offset=1"},
			}}
		}
		return Reply{Status: http.StatusOK, Body: map[string]any{
			"environments": []any{map[string]any{"environment_id": "b", "name": "B"}},
		}}
	})
	got := ReadDataSource(t, DataSourceIBMAppConfigEnvironments(), meta, map[string]any{"guid": "guid"})
	if got["environments.#"] != "2" || got["environments.1.environment_id"] != "b" || len(*calls) != 2 {
		t.Fatalf("expected two environments from two calls, got %v after %d calls", got, len(*calls))
	}
}
