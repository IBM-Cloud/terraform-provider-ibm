// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	bluemix "github.com/IBM-Cloud/bluemix-go"
	"github.com/IBM-Cloud/bluemix-go/session"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/go-openapi/strfmt"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var testSchema = map[string]*schema.Schema{
	GUID:    {Type: schema.TypeString, Required: true},
	"id":    {Type: schema.TypeString, Required: true},
	Expand:  {Type: schema.TypeBool, Optional: true},
	Include: {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
	Tags:    {Type: schema.TypeString, Optional: true},
	Limit:   {Type: schema.TypeInt, Optional: true},
	Name:    {Type: schema.TypeString, Computed: true},
}

// runRead runs fn inside a data source read, with ResourceData built the way the SDK builds it.
func runRead(t *testing.T, sch map[string]*schema.Schema, config map[string]any, fn func(data *schema.ResourceData)) {
	t.Helper()
	res := &schema.Resource{Schema: sch, ReadContext: func(_ context.Context, data *schema.ResourceData, _ any) diag.Diagnostics {
		fn(data)
		return nil
	}}
	block := res.CoreConfigSchema()
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	value, err := ctyjson.Unmarshal(raw, block.ImpliedType())
	if err != nil {
		t.Fatal(err)
	}
	diff, err := res.Diff(context.Background(), nil, terraform.NewResourceConfigShimmed(value, block), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = value
	if _, diags := res.ReadDataApply(context.Background(), diff, nil); diags.HasError() {
		t.Fatal(diags)
	}
}

func TestFillOptions(t *testing.T) {
	t.Run("explicit false and list are sent", func(t *testing.T) {
		runRead(t, testSchema, map[string]any{GUID: "g", "id": "e", Expand: false, Include: []string{"features"}}, func(data *schema.ResourceData) {
			options := &appconfigurationv1.GetEnvironmentOptions{}
			if err := FillOptions(data, testSchema, ForRead, options); err != nil {
				t.Fatal(err)
			}
			if options.Expand == nil || *options.Expand {
				t.Errorf("Expand = %v, want pointer to false", options.Expand)
			}
			if !reflect.DeepEqual(options.Include, []string{"features"}) {
				t.Errorf("Include = %v", options.Include)
			}
		})
	})
	t.Run("omitted optionals stay nil", func(t *testing.T) {
		runRead(t, testSchema, map[string]any{GUID: "g", "id": "e"}, func(data *schema.ResourceData) {
			options := &appconfigurationv1.GetEnvironmentOptions{}
			if err := FillOptions(data, testSchema, ForRead, options); err != nil {
				t.Fatal(err)
			}
			if options.Expand != nil || options.Include != nil {
				t.Errorf("want nil optionals, got Expand=%v Include=%v", options.Expand, options.Include)
			}
		})
	})
	t.Run("same fields fill a different options struct", func(t *testing.T) {
		runRead(t, testSchema, map[string]any{GUID: "g", "id": "e", Tags: "a,b", Limit: 5}, func(data *schema.ResourceData) {
			options := &appconfigurationv1.ListEnvironmentsOptions{}
			if err := FillOptions(data, testSchema, ForRead, options); err != nil {
				t.Fatal(err)
			}
			if options.Tags == nil || *options.Tags != "a,b" || options.Limit == nil || *options.Limit != 5 {
				t.Errorf("Tags=%v Limit=%v", options.Tags, options.Limit)
			}
		})
	})
	t.Run("output-only fields are never copied", func(t *testing.T) {
		type withName struct {
			Name *string `json:"name"`
		}
		runRead(t, testSchema, map[string]any{GUID: "g", "id": "e"}, func(data *schema.ResourceData) {
			if err := data.Set(Name, "from-state"); err != nil {
				t.Fatal(err)
			}
			target := &withName{}
			if err := FillOptions(data, testSchema, func(*schema.ResourceData, string) bool { return true }, target); err != nil {
				t.Fatal(err)
			}
			if target.Name != nil {
				t.Errorf("computed field leaked into request: %v", *target.Name)
			}
		})
	})
}

func TestForReadUnknownField(t *testing.T) {
	runRead(t, testSchema, map[string]any{GUID: "g", "id": "e"}, func(data *schema.ResourceData) {
		if ForRead(data, "not_in_schema") {
			t.Error("unknown field must not pass the guard")
		}
	})
	// ResourceData without any config (e.g. outside a read) must not panic either
	data := (&schema.Resource{Schema: testSchema}).Data(nil)
	if ForRead(data, Expand) {
		t.Error("field must not pass the guard without a config")
	}
}

func TestForUpdate(t *testing.T) {
	sch := map[string]*schema.Schema{
		"id":   {Type: schema.TypeString, Required: true},
		"name": {Type: schema.TypeString, Optional: true},
		"tags": {Type: schema.TypeString, Optional: true},
	}
	prior := map[string]string{"id": "x", "name": "n", "tags": "a"}
	cases := []struct {
		name   string
		prior  map[string]string
		config map[string]any
		want   map[string]bool // nil means Terraform does not call Update at all
	}{
		{"changed value", prior, map[string]any{"id": "x", "name": "n", "tags": "b"}, map[string]bool{"name": false, "tags": true}},
		{"changed to zero value", prior, map[string]any{"id": "x", "name": "n", "tags": ""}, map[string]bool{"name": false, "tags": true}},
		{"removed from config", prior, map[string]any{"id": "x", "name": "n"}, map[string]bool{"name": false, "tags": true}},
		{"unchanged", prior, map[string]any{"id": "x", "name": "n", "tags": "a"}, nil},
		// the SDK compares against the zero value, so "never set" -> "set to zero" is no change
		{"never set to explicit zero value", map[string]string{"id": "x", "name": "n"}, map[string]any{"id": "x", "name": "n2", "tags": ""}, map[string]bool{"name": true, "tags": false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := map[string]bool{}
			res := &schema.Resource{Schema: sch,
				ReadContext: func(context.Context, *schema.ResourceData, any) diag.Diagnostics { return nil },
				UpdateContext: func(_ context.Context, data *schema.ResourceData, _ any) diag.Diagnostics {
					for _, field := range []string{"name", "tags"} {
						got[field] = ForUpdate(data, field)
					}
					return nil
				}}
			block := res.CoreConfigSchema()
			raw, _ := json.Marshal(tc.config)
			value, err := ctyjson.Unmarshal(raw, block.ImpliedType())
			if err != nil {
				t.Fatal(err)
			}
			state := &terraform.InstanceState{ID: "x", Attributes: tc.prior}
			diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(value, block), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil {
				if tc.want != nil {
					t.Fatal("expected a diff")
				}
				return
			}
			diff.RawConfig = value
			if _, diags := res.Apply(context.Background(), state, diff, nil); diags.HasError() {
				t.Fatal(diags)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// complexOptions has one field per complex schema type.
type complexOptions struct {
	Settings *struct {
		Retries *int64  `json:"retries"`
		Verbose *bool   `json:"verbose"`
		Label   *string `json:"label"`
	} `json:"settings"`
	Blocks []struct {
		A *string `json:"a"`
	} `json:"blocks"`
	Labels map[string]string `json:"labels"`
	Names  []string          `json:"names"`
	Flags  []string          `json:"flags"`
}

var complexSchema = map[string]*schema.Schema{
	GUID: {Type: schema.TypeString, Required: true},
	"settings": {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
		"retries": {Type: schema.TypeInt, Optional: true},
		"verbose": {Type: schema.TypeBool, Optional: true},
		"label":   {Type: schema.TypeString, Optional: true},
	}}},
	"blocks": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
		"a": {Type: schema.TypeString, Optional: true},
	}}},
	"labels": {Type: schema.TypeMap, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
	"names":  {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
	"flags":  {Type: schema.TypeSet, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
}

func TestFillOptionsComplexTypes(t *testing.T) {
	t.Run("populated", func(t *testing.T) {
		config := map[string]any{
			GUID:       "g",
			"settings": []any{map[string]any{"retries": 0, "verbose": false}},
			"blocks":   []any{map[string]any{"a": "x"}, map[string]any{"a": "y"}},
			"labels":   map[string]any{"k": "v"},
			"names":    []any{"n1", "n2"},
			"flags":    []any{"f"},
		}
		runRead(t, complexSchema, config, func(data *schema.ResourceData) {
			options := &complexOptions{}
			if err := FillOptions(data, complexSchema, ForRead, options); err != nil {
				t.Fatal(err)
			}
			// MaxItems 1 block becomes an object, and only what the user wrote is set
			if options.Settings == nil || options.Settings.Retries == nil || *options.Settings.Retries != 0 {
				t.Fatalf("settings.retries must be an explicit 0, got %+v", options.Settings)
			}
			if options.Settings.Verbose == nil || *options.Settings.Verbose {
				t.Errorf("settings.verbose must be an explicit false")
			}
			if options.Settings.Label != nil {
				t.Errorf("omitted nested attribute must stay nil, got %q", *options.Settings.Label)
			}
			if len(options.Blocks) != 2 || *options.Blocks[1].A != "y" {
				t.Errorf("blocks = %+v", options.Blocks)
			}
			if options.Labels["k"] != "v" || !reflect.DeepEqual(options.Names, []string{"n1", "n2"}) || !reflect.DeepEqual(options.Flags, []string{"f"}) {
				t.Errorf("labels=%v names=%v flags=%v", options.Labels, options.Names, options.Flags)
			}
		})
	})
	t.Run("omitted", func(t *testing.T) {
		runRead(t, complexSchema, map[string]any{GUID: "g"}, func(data *schema.ResourceData) {
			options := &complexOptions{}
			if err := FillOptions(data, complexSchema, ForRead, options); err != nil {
				t.Fatal(err)
			}
			if options.Settings != nil || options.Blocks != nil || options.Labels != nil || options.Names != nil || options.Flags != nil {
				t.Errorf("omitted complex fields must stay nil: %+v", options)
			}
		})
	})
	t.Run("empty list is an explicit value", func(t *testing.T) {
		runRead(t, complexSchema, map[string]any{GUID: "g", "names": []any{}}, func(data *schema.ResourceData) {
			options := &complexOptions{}
			if err := FillOptions(data, complexSchema, ForRead, options); err != nil {
				t.Fatal(err)
			}
			if options.Names == nil || len(options.Names) != 0 {
				t.Errorf("names = %#v, want empty non-nil slice", options.Names)
			}
		})
	})
}

func TestForReadComplexTypes(t *testing.T) {
	// a list that contains an unknown element must not be sent half-built
	res := &schema.Resource{Schema: complexSchema}
	block := res.CoreConfigSchema()
	base, err := ctyjson.Unmarshal([]byte(`{"`+GUID+`":"g"}`), block.ImpliedType())
	if err != nil {
		t.Fatal(err)
	}
	values := base.AsValueMap()
	values["names"] = cty.ListVal([]cty.Value{cty.StringVal("a"), cty.UnknownVal(cty.String)})
	value := cty.ObjectVal(values)

	diff, err := res.Diff(context.Background(), nil, terraform.NewResourceConfigShimmed(value, block), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = value
	res.ReadContext = func(_ context.Context, data *schema.ResourceData, _ any) diag.Diagnostics {
		if ForRead(data, "names") {
			t.Error("a list with an unknown element must not pass the guard")
		}
		return nil
	}
	if _, diags := res.ReadDataApply(context.Background(), diff, nil); diags.HasError() {
		t.Fatal(diags)
	}
}

func TestFillOptionsTypeMismatch(t *testing.T) {
	// a string schema field that maps to a []string struct field must error, not be dropped
	sch := map[string]*schema.Schema{Include: {Type: schema.TypeString, Optional: true}}
	runRead(t, sch, map[string]any{Include: "features"}, func(data *schema.ResourceData) {
		if err := FillOptions(data, sch, ForRead, &appconfigurationv1.GetEnvironmentOptions{}); err == nil {
			t.Error("expected a type mismatch error")
		}
	})
}

func str(s string) *string { return &s }

var resultSchema = map[string]*schema.Schema{
	GUID:        {Type: schema.TypeString, Required: true},
	Name:        {Type: schema.TypeString, Computed: true},
	Tags:        {Type: schema.TypeString, Computed: true},
	CreatedTime: {Type: schema.TypeString, Computed: true},
	TotalCount:  {Type: schema.TypeInt, Computed: true},
	"features": {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
		Name:         {Type: schema.TypeString, Computed: true},
		"feature_id": {Type: schema.TypeString, Computed: true},
	}}},
	Next: {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
		Href: {Type: schema.TypeString, Computed: true},
	}}},
}

func TestSetFromStruct(t *testing.T) {
	data := (&schema.Resource{Schema: resultSchema}).Data(nil)
	created := strfmt.NewDateTime()
	next := "https://x/environments?offset=10"
	result := &appconfigurationv1.EnvironmentList{
		Environments: []appconfigurationv1.Environment{{Name: str("dev")}},
		TotalCount:   func() *int64 { v := int64(3); return &v }(),
		Next:         &appconfigurationv1.PaginatedListNext{Href: &next},
	}
	env := &appconfigurationv1.Environment{
		Name:        str("dev"),
		CreatedTime: &created,
		Features:    []appconfigurationv1.FeatureOutput{{Name: str("f"), FeatureID: str("fid")}},
	}

	if err := data.Set(GUID, "my-guid"); err != nil {
		t.Fatal(err)
	}
	if err := SetFromStruct(data, resultSchema, env); err != nil {
		t.Fatal(err)
	}
	if got := data.Get(Name); got != "dev" {
		t.Errorf("name = %v", got)
	}
	if got := data.Get(CreatedTime); got != created.String() {
		t.Errorf("created_time = %v, want %v", got, created.String())
	}
	if got := data.Get("features").([]any); len(got) != 1 || got[0].(map[string]any)["feature_id"] != "fid" {
		t.Errorf("features = %v", got)
	}
	if got := data.Get(Tags); got != "" {
		t.Errorf("absent field must stay empty, got %v", got)
	}
	if got := data.Get(GUID); got != "my-guid" {
		t.Errorf("input field was overwritten: %v", got)
	}

	if err := SetFromStruct(data, resultSchema, result); err != nil {
		t.Fatal(err)
	}
	if got := data.Get(TotalCount); got != 3 {
		t.Errorf("total_count = %v", got)
	}
	// pagination object is wrapped into a one element list
	nextLinks := data.Get(Next).([]any)
	if len(nextLinks) != 1 || nextLinks[0].(map[string]any)[Href] != next {
		t.Errorf("next = %v", nextLinks)
	}
}

func TestSetFromStructBigInteger(t *testing.T) {
	data := (&schema.Resource{Schema: resultSchema}).Data(nil)
	count := int64(9007199254740993) // 2^53 + 1, not exact as float64
	if err := SetFromStruct(data, resultSchema, &appconfigurationv1.EnvironmentList{TotalCount: &count}); err != nil {
		t.Fatal(err)
	}
	if got := data.Get(TotalCount); got != int(count) {
		t.Errorf("total_count = %v, want %v", got, count)
	}
}

func TestSetFromStructReportsEveryFailure(t *testing.T) {
	data := (&schema.Resource{Schema: resultSchema}).Data(nil)
	// features is a list in the schema but a string here
	err := SetFromStruct(data, resultSchema, map[string]any{"features": "oops", Name: "ok"})
	if err == nil {
		t.Fatal("expected an error for the mismatched field")
	}
	if got := data.Get(Name); got != "ok" {
		t.Errorf("valid fields must still be set, name = %v", got)
	}
}

func TestNextOffset(t *testing.T) {
	cases := []struct {
		name string
		href *string
		want int64
	}{
		{"nil", nil, 0},
		{"offset", str("https://x/e?limit=10&offset=20"), 20},
		{"start", str("https://x/e?start=30"), 30},
		{"no query", str("https://x/e"), 0},
		{"garbage value", str("https://x/e?offset=abc"), 0},
		{"invalid url", str("://bad"), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NextOffset(tc.href); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

// A computed list that the API leaves out is stored as an empty list. Without it Terraform plans the list as
// "known after apply" after every apply, and a test or a user sees a change that never goes away.
func TestSetFromStructStoresAbsentComputedListAsEmpty(t *testing.T) {
	data := (&schema.Resource{Schema: resultSchema}).Data(nil)
	if err := SetFromStruct(data, resultSchema, &appconfigurationv1.Environment{Name: str("dev")}); err != nil {
		t.Fatal(err)
	}
	raw, exists := data.GetOkExists("features")
	if got, isList := raw.([]any); !exists || !isList || len(got) != 0 {
		t.Errorf("features = %v (exists %v), want an empty list", raw, exists)
	}
	if got := data.Get("tags"); got != "" {
		t.Errorf("a missing string must stay unset, got %q", got)
	}
}

func TestSuppressEquivalentValue(t *testing.T) {
	cases := []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{
			name: "identical strings",
			old:  "hello",
			new:  "hello",
			want: true,
		},
		{
			name: "different strings",
			old:  "hello",
			new:  "world",
			want: false,
		},
		{
			name: "empty strings",
			old:  "",
			new:  "hello",
			want: false,
		},
		{
			name: "equivalent JSON formatting",
			old:  `{"a":"x","b":1}`,
			new:  "{\n  \"b\": 1,\n  \"a\": \"x\"\n}",
			want: true,
		},
		{
			name: "different JSON values",
			old:  `{"a":"x","b":1}`,
			new:  `{"a":"x","b":2}`,
			want: false,
		},
		{
			name: "YAML in config vs JSON from API",
			old:  `{"a":"x","b":1}`,
			new:  "b: 1\na: x\n",
			want: true,
		},
		{
			name: "different YAML values",
			old:  `{"a":"x","b":1}`,
			new:  "b: 2\na: x\n",
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SuppressEquivalentValue("value", tc.old, tc.new, nil); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Request is an API call that the fake API received.
type Request struct {
	Method, Path, Query string
	Body                map[string]any
}

// Reply is what the fake API answers: a status and a JSON body.
type Reply struct {
	Status int
	Body   any
}

// Handler answers a call of the fake API.
type Handler func(r Request) Reply

type fakeSession struct {
	conns.ClientSession
	client *appconfigurationv1.AppConfigurationV1
}

func (s fakeSession) BluemixSession() (*session.Session, error) {
	return &session.Session{Config: &bluemix.Config{Region: "test"}}, nil
}

func (s fakeSession) AppConfigurationV1() (*appconfigurationv1.AppConfigurationV1, error) {
	return s.client, nil
}

// NewMeta starts a fake App Configuration API and returns the provider meta that points to it, and
// the calls the API received. Paths are relative to the instance: `/environments/dev`.
func NewMeta(t *testing.T, handler Handler) (meta any, calls *[]Request) {
	t.Helper()
	const instance = "/apprapp/feature/v1/instances/guid"
	received := &[]Request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		call := Request{Method: r.Method, Path: r.URL.Path[len(instance):], Query: r.URL.RawQuery}
		_ = json.Unmarshal(raw, &call.Body)
		*received = append(*received, call)
		reply := handler(call)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(reply.Status)
		_ = json.NewEncoder(w).Encode(reply.Body)
	}))
	t.Cleanup(server.Close)
	t.Setenv("IBMCLOUD_APP_CONFIG_API_ENDPOINT", server.URL)
	client, err := appconfigurationv1.NewAppConfigurationV1(&appconfigurationv1.AppConfigurationV1Options{
		Authenticator: &core.NoAuthAuthenticator{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return fakeSession{client: client}, received
}

// Apply creates or updates a resource, as Terraform does, from the config the user wrote.
// It returns the new state. `state` is nil for a new resource.
func Apply(t *testing.T, res *schema.Resource, meta any, state *terraform.InstanceState, config map[string]any) *terraform.InstanceState {
	t.Helper()
	block := res.CoreConfigSchema()
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	value, err := ctyjson.Unmarshal(raw, block.ImpliedType())
	if err != nil {
		t.Fatal(err)
	}
	return apply(t, res, meta, state, value, block)
}

func apply(t *testing.T, res *schema.Resource, meta any, state *terraform.InstanceState, value cty.Value, _ any) *terraform.InstanceState {
	t.Helper()
	next, err := tryApply(res, meta, state, value)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func tryApply(res *schema.Resource, meta any, state *terraform.InstanceState, value cty.Value) (*terraform.InstanceState, error) {
	diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(value, res.CoreConfigSchema()), meta)
	if err != nil {
		return nil, err
	}
	diff.RawConfig = value
	next, diags := res.Apply(context.Background(), state, diff, meta)
	if diags.HasError() {
		return nil, fmt.Errorf("%v", diags)
	}
	return next, nil
}

// TryApply is Apply for a config that is expected to fail. It returns the error.
func TryApply(t *testing.T, res *schema.Resource, meta any, state *terraform.InstanceState, config map[string]any) error {
	t.Helper()
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	value, err := ctyjson.Unmarshal(raw, res.CoreConfigSchema().ImpliedType())
	if err != nil {
		t.Fatal(err)
	}
	_, err = tryApply(res, meta, state, value)
	return err
}

// Refresh reads a resource again, as `terraform refresh` does. It returns nil when the resource is gone.
func Refresh(t *testing.T, res *schema.Resource, meta any, state *terraform.InstanceState) *terraform.InstanceState {
	t.Helper()
	next, diags := res.RefreshWithoutUpgrade(context.Background(), state, meta)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return next
}

// Destroy deletes a resource.
func Destroy(t *testing.T, res *schema.Resource, meta any, state *terraform.InstanceState) {
	t.Helper()
	_, diags := res.Apply(context.Background(), state, &terraform.InstanceDiff{Destroy: true}, meta)
	if diags.HasError() {
		t.Fatal(diags)
	}
}

// ReadDataSource reads a data source from the config the user wrote and returns its state.
func ReadDataSource(t *testing.T, res *schema.Resource, meta any, config map[string]any) map[string]string {
	t.Helper()
	block := res.CoreConfigSchema()
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	value, err := ctyjson.Unmarshal(raw, block.ImpliedType())
	if err != nil {
		t.Fatal(err)
	}
	diff, err := res.Diff(context.Background(), nil, terraform.NewResourceConfigShimmed(value, block), meta)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = value
	state, diags := res.ReadDataApply(context.Background(), diff, meta)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return state.Attributes
}

// ValidateDataSource fails the test if the schema is not valid for a data source.
func ValidateDataSource(t *testing.T, name string, res *schema.Resource) {
	t.Helper()
	if err := res.InternalValidate(nil, false); err != nil {
		t.Errorf("data source %s: %v", name, err)
	}
}

// ValidateResource fails the test if the schema is not valid for a resource.
func ValidateResource(t *testing.T, name string, res *schema.Resource) {
	t.Helper()
	if err := res.InternalValidate(nil, true); err != nil {
		t.Errorf("resource %s: %v", name, err)
	}
}
