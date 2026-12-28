// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"gopkg.in/yaml.v3"
)

// This file turns what the user wrote (the raw Terraform config, read with cty) into SDK request
// options, and stores SDK responses in the state.

// Guard decides whether a schema field should be included in a request.
type Guard func(data *schema.ResourceData, field string) bool

// configValue returns the value the user wrote for a field.
// It returns false when there is no raw config, the field is not in the schema,
// or the value (or anything nested in it) is not known yet. It never panics.
func configValue(data *schema.ResourceData, field string) (cty.Value, bool) {
	raw := data.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(field) {
		return cty.NilVal, false
	}
	value := raw.GetAttr(field)
	if !value.IsWhollyKnown() {
		return cty.NilVal, false
	}
	return value, true
}

// ForRead (also used when creating) includes a field only if the user wrote it in the config and its value is fully known.
// This tells `expand = false` (sent) apart from an omitted `expand` (not sent).
// Lists, sets, maps and nested blocks count as written when present, even if empty.
func ForRead(data *schema.ResourceData, field string) bool {
	value, ok := configValue(data, field)
	return ok && !value.IsNull()
}

// ForUpdate includes a field that changed in configuration, including when it was removed
// (which sets it back to its zero value so the change is sent and cleared in the API).
func ForUpdate(data *schema.ResourceData, field string) bool {
	return data.HasChange(field)
}

// FillOptions copies the schema fields that pass the guard into an SDK options struct.
//
// Values are taken from the raw config, so only what the user wrote is sent: omitted nested
// attributes stay nil and explicit zero values (false, 0, "") are kept.
// When a field is removed in config during update, its zero value is sent to clear it in the API.
// A field reaches the struct only if its schema key matches the `json` tag of a struct field.
// Use pointer fields (as the SDK does) so that an explicit zero value is distinguishable from unset.
// Output-only (computed, not optional) schema fields are never copied.
//
// A list block with MaxItems 1 is sent as a single object, which is how the SDK models it.
func FillOptions(data *schema.ResourceData, sch map[string]*schema.Schema, guard Guard, options any) error {
	fields := map[string]json.RawMessage{}
	for key, field := range sch {
		if (field.Computed && !field.Optional && !field.Required) || !guard(data, key) {
			continue
		}
		encoded, err := encodeField(data, key, field)
		if err != nil {
			return requestError(key, err)
		}
		if encoded != nil {
			fields[key] = encoded
		}
	}
	raw, err := json.Marshal(fields)
	if err == nil {
		err = json.Unmarshal(raw, options)
	}
	if err != nil {
		return errors.Join(flex.FmtErrorf("Error while building request options"), err)
	}
	return nil
}

// encodeField returns the JSON of a field as written in the config (or the zero value if removed),
// or nil when there is nothing to send.
// Nested objects, which Terraform models as lists of one item, are sent as single objects.
func encodeField(data *schema.ResourceData, key string, field *schema.Schema) (json.RawMessage, error) {
	value, ok := configValue(data, key)
	if !ok || value.IsNull() {
		zeroVal := data.Get(key)
		if zeroVal == nil {
			return nil, nil
		}
		return json.Marshal(zeroVal)
	}
	encoded, err := ctyjson.Marshal(value, value.Type())
	if err != nil {
		return nil, err
	}
	var decoded any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		return nil, err
	}
	decoded = unwrapObjects(decoded, field)
	if decoded == nil {
		return nil, nil
	}
	return json.Marshal(decoded)
}

// unwrapObjects replaces every list with MaxItems 1 by its only item, at any depth.
func unwrapObjects(value any, field *schema.Schema) any {
	nested, ok := field.Elem.(*schema.Resource)
	items, isList := value.([]any)
	if !ok || !isList {
		return value
	}
	for _, item := range items {
		if object, isObject := item.(map[string]any); isObject {
			for key, child := range nested.Schema {
				if _, found := object[key]; found {
					object[key] = unwrapObjects(object[key], child)
				}
			}
		}
	}
	if field.MaxItems != 1 {
		return items
	}
	if len(items) == 0 {
		return nil
	}
	return items[0]
}

// requestError says which field made building the request fail.
func requestError(key string, err error) error {
	return errors.Join(flex.FmtErrorf("Error while building request options, field: %s", key), err)
}

// DecodeField fills a struct from one schema field. It serves the request fields that the SDK
// models as interfaces, which FillOptions cannot fill; use Skip to leave them out of FillOptions.
func DecodeField(data *schema.ResourceData, sch map[string]*schema.Schema, key string, target any) error {
	encoded, err := encodeField(data, key, sch[key])
	if err == nil && encoded != nil {
		err = json.Unmarshal(encoded, target)
	}
	if err != nil {
		return requestError(key, err)
	}
	return nil
}

// Skip returns a guard that leaves out the given fields.
func Skip(guard Guard, fields ...string) Guard {
	return func(data *schema.ResourceData, field string) bool {
		return !slices.Contains(fields, field) && guard(data, field)
	}
}

// SetFromStruct sets every schema field that is present in an SDK result.
//
// The result is converted to JSON, so a schema key is filled when it matches a `json` tag of the
// result struct. Nested lists and objects follow the same rule. Fields missing from the result
// (nil or omitted) are left untouched. See SetFields for how values are fitted to the schema.
func SetFromStruct(data *schema.ResourceData, sch map[string]*schema.Schema, result any) error {
	fields, err := FieldMap(result)
	if err != nil {
		return err
	}
	return SetFields(data, sch, fields)
}

// SetFields sets every schema field that has a value in `fields`, which is keyed like the API response.
// Values are fitted to the schema first: keys the schema does not have are dropped, an object
// is wrapped into a one item list, and a value that is not a string is turned into one
// (a JSON value of a feature, for example). A computed list the response lacks is set to an empty list. Use it to rename or adjust response fields before setting them.
func SetFields(data *schema.ResourceData, sch map[string]*schema.Schema, fields map[string]any) error {
	var errs []error
	for key, field := range sch {
		value := fields[key]
		if value == nil {
			// The API leaves out a list that is empty or not asked for with `expand`. A computed list that is
			// not in the state is planned as unknown on every run, so it is stored as an empty list.
			if field.Computed && !field.Optional && (field.Type == schema.TypeList || field.Type == schema.TypeSet) {
				value = []any{}
			} else {
				continue
			}
		}
		if err := data.Set(key, fit(value, field)); err != nil {
			errs = append(errs, flex.FmtErrorf("Error while setting field: %s: %w", key, err))
		}
	}
	return errors.Join(errs...)
}

// FieldMap converts a struct to a map keyed by its `json` tags.
func FieldMap(result any) (map[string]any, error) {
	raw, err := json.Marshal(result)
	if err != nil {
		return nil, errors.Join(flex.FmtErrorf("Error while reading response"), err)
	}
	// UseNumber keeps large integers exact and rejects fractions for integer fields.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	fields := map[string]any{}
	if err := decoder.Decode(&fields); err != nil {
		return nil, errors.Join(flex.FmtErrorf("Error while reading response"), err)
	}
	return fields, nil
}

// fit shapes a response value like its schema field.
func fit(value any, field *schema.Schema) any {
	if field.Type == schema.TypeString {
		return toText(value)
	}
	nested, ok := field.Elem.(*schema.Resource)
	if !ok || (field.Type != schema.TypeList && field.Type != schema.TypeSet) {
		return value
	}
	if object, isObject := value.(map[string]any); isObject {
		value = []any{object}
	}
	items, isList := value.([]any)
	if !isList {
		return value
	}
	fitted := make([]any, len(items))
	for i, item := range items {
		fitted[i] = item
		if object, isObject := item.(map[string]any); isObject {
			fields := map[string]any{}
			for key, child := range nested.Schema {
				if value := object[key]; value != nil {
					fields[key] = fit(value, child)
				}
			}
			fitted[i] = fields
		}
	}
	return fitted
}

// toText returns a value as a string: JSON for objects and lists, the plain text for the rest.
func toText(value any) any {
	switch typed := value.(type) {
	case string, nil:
		return value
	case map[string]any, []any:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return value
		}
		return string(encoded)
	default:
		return fmt.Sprint(typed)
	}
}

// ParseValue converts the text a user wrote into the value the API expects for a feature or
// property of the given type and format.
func ParseValue(typ, format, text string) (any, error) {
	switch typ {
	case "BOOLEAN":
		return parse(strconv.ParseBool(text))
	case "NUMERIC":
		return parse(strconv.ParseInt(text, 10, 64))
	case "STRING":
		return parseString(format, text)
	case "SECRETREF":
		return parseString("JSON", text)
	}
	return nil, flex.FmtErrorf("invalid type %q, expected BOOLEAN, STRING, NUMERIC or SECRETREF", typ)
}

func parseString(format, text string) (any, error) {
	var parsed map[string]any
	switch format {
	case "TEXT", "":
		return text, nil
	case "JSON":
		return parse(parsed, json.Unmarshal([]byte(text), &parsed))
	case "YAML":
		return parse(parsed, yaml.Unmarshal([]byte(text), &parsed))
	}
	return nil, flex.FmtErrorf("invalid format %q, expected TEXT, JSON or YAML", format)
}

func parse[T any](value T, err error) (any, error) {
	if err != nil {
		return nil, flex.FmtErrorf("value does not match the type or format: %s", err)
	}
	return value, nil
}

// DecodeRules fills a list of targeting rules from a field, if the guard accepts it. The user writes the
// value of each rule as text, so it is converted like the value of the feature or property it belongs to.
func DecodeRules(c *Call, guard Guard, key, typ, format string, target any) error {
	if !guard(c.Data, key) {
		return nil
	}
	encoded, err := encodeField(c.Data, key, c.Schema[key])
	if err != nil || encoded == nil {
		return err
	}
	var rules []map[string]any
	if err := json.Unmarshal(encoded, &rules); err != nil {
		return err
	}
	for _, rule := range rules {
		text, _ := rule[Value].(string)
		if rule[Value], err = ParseValue(typ, format, text); err != nil {
			return requestError(key, err)
		}
	}
	converted, err := json.Marshal(rules)
	if err != nil {
		return err
	}
	return json.Unmarshal(converted, target)
}
