// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// This file has the client, the ids, and the constructors of the resources and data sources.
// The request and response conversion is in utils_request.go, the schema builders in utils_schema.go.

// EndpointEnvVar overrides the App Configuration API endpoint.
const EndpointEnvVar = "IBMCLOUD_APP_CONFIG_API_ENDPOINT"

// GetAppConfigClient returns the App Configuration client pointed at the instance
// whose GUID is stored in the data.
func GetAppConfigClient(meta any, data *schema.ResourceData) (*appconfigurationv1.AppConfigurationV1, error) {
	return NewClient(meta, data.Get(GUID).(string))
}

// NewClient returns a cloned App Configuration client pointed at the instance with the given GUID.
// The endpoint can be overridden with IBMCLOUD_APP_CONFIG_API_ENDPOINT.
func NewClient(meta any, guid string) (*appconfigurationv1.AppConfigurationV1, error) {
	guid = strings.TrimSpace(guid)
	if guid == "" {
		return nil, flex.FmtErrorf("Empty|Blank string has been passed as GUID")
	}
	session := meta.(conns.ClientSession)
	bluemixSession, err := session.BluemixSession()
	if err != nil {
		return nil, err
	}
	originalClient, err := session.AppConfigurationV1()
	if err != nil {
		return nil, err
	}
	defaultEndpoint := fmt.Sprintf("https://%s.apprapp.cloud.ibm.com", bluemixSession.Config.Region)
	endpoint := conns.EnvFallBack([]string{EndpointEnvVar}, defaultEndpoint)
	instanceURL := fmt.Sprintf("%s/apprapp/feature/v1/instances/%s", endpoint, guid)

	client := &appconfigurationv1.AppConfigurationV1{
		Service: originalClient.Service.Clone(),
	}
	client.Service.SetServiceURL(instanceURL)
	return client, nil
}

// IsNotFound reports whether an API response is a 404.
func IsNotFound(response *core.DetailedResponse) bool {
	return response != nil && response.StatusCode == http.StatusNotFound
}

// Fail turns an error into diagnostics, with a message that says which operation failed.
func Fail(err error, format string, args ...any) diag.Diagnostics {
	return diag.FromErr(errors.Join(flex.FmtErrorf(format, args...), err))
}

const idSeparator = "/"

// BuildID joins the GUID and the ids of a resource into a Terraform id: `<guid>/<id>/...`.
func BuildID(guid string, ids ...string) string {
	return strings.Join(append([]string{guid}, ids...), idSeparator)
}

// ParseID splits a resource id of the form `<guid>/<id>/...` and stores the GUID in the data,
// so that GetAppConfigClient works for resources that are read by id only (e.g. after an import).
// A resource without ids has the GUID as its id.
// It expects exactly `parts` ids after the GUID and returns them.
func ParseID(data *schema.ResourceData, parts int) ([]string, error) {
	if parts == 0 {
		return nil, data.Set(GUID, data.Id())
	}
	ids, err := flex.IdParts(data.Id())
	if err != nil {
		return nil, err
	}
	if len(ids) != parts+1 || strings.TrimSpace(ids[0]) == "" {
		return nil, flex.FmtErrorf(
			"The given id %s is invalid, expected format: <guid>%s",
			data.Id(), strings.Repeat(idSeparator+"<id>", parts),
		)
	}
	if err := data.Set(GUID, ids[0]); err != nil {
		return nil, err
	}
	return ids[1:], nil
}

// Call is what an API call of a resource or a data source needs: the client, the data of the
// request, the schema that describes it and the ids of the resource (the ones in its Terraform id).
type Call struct {
	Ctx    context.Context
	Client *appconfigurationv1.AppConfigurationV1
	Data   *schema.ResourceData
	Schema map[string]*schema.Schema
	IDs    []string
}

// Fill copies the fields of the data that pass the guard into an SDK options struct.
func (c *Call) Fill(guard Guard, options any) error {
	return FillOptions(c.Data, c.Schema, guard, options)
}

// Text returns a string field of the data.
func (c *Call) Text(key string) string {
	return c.Data.Get(key).(string)
}

// Calls are the API calls of a resource. A call the API does not have is left nil:
// a resource without Update has only fields that force a new resource, and without Delete
// it is only removed from the state.
//
// Create and Update return the resource that the API returns. Get returns it too, along with the
// response, so that a resource that is gone (404) can be dropped from the state.
// A result can be an SDK struct, or a field map when it needs changes before it is set.
type Calls struct {
	Create func(c *Call) (any, error)
	Get    func(c *Call) (any, *core.DetailedResponse, error)
	Update func(c *Call) (any, error)
	Delete func(c *Call) (*core.DetailedResponse, error)
}

// NewResource builds a resource. `kind` names it in messages, e.g. "Collection". `idKeys` are the
// fields that make up its Terraform id after the GUID: `<guid>/<idKeys[0]>/<idKeys[1]>/...`.
// `fields` are the fields of the resource as the user writes them, `parents` the ids of the
// resources it lives under, e.g. the environment of a feature.
func NewResource(
	kind string,
	idKeys []string,
	fields map[string]*schema.Schema,
	calls Calls,
	parents ...map[string]*schema.Schema,
) *schema.Resource {
	sch := Merge(append([]map[string]*schema.Schema{fields, {GUID: GetGuidSchema()}}, parents...)...)
	r := resource{kind: kind, idKeys: idKeys, schema: sch, calls: calls}
	res := &schema.Resource{
		CreateContext: r.create,
		ReadContext:   r.read,
		DeleteContext: r.delete,
		Importer:      &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema:        sch,
	}
	if calls.Update != nil {
		res.UpdateContext = r.update
	}
	return res
}

type resource struct {
	kind   string
	idKeys []string
	schema map[string]*schema.Schema
	calls  Calls
}

func (r resource) create(ctx context.Context, data *schema.ResourceData, meta any) diag.Diagnostics {
	client, err := GetAppConfigClient(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}
	c := &Call{Ctx: ctx, Client: client, Data: data, Schema: r.schema, IDs: idValues(data, r.idKeys)}
	result, err := r.calls.Create(c)
	if err == nil {
		data.SetId(BuildID(data.Get(GUID).(string), c.IDs...))
		err = setFields(data, r.schema, result, r.kind)
	}
	if err != nil {
		return Fail(err, "Error while creating %s: %s", r.kind, idLabel(c.IDs))
	}
	return nil
}

// read refreshes the state. A resource that no longer exists is removed from the state.
func (r resource) read(ctx context.Context, data *schema.ResourceData, meta any) diag.Diagnostics {
	c, err := r.existingCall(ctx, data, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	result, response, err := r.calls.Get(c)
	if IsNotFound(response) {
		data.SetId("")
		return nil
	}
	if err == nil {
		err = setFields(data, r.schema, result, r.kind)
	}
	if err != nil {
		return Fail(err, "Error while fetching %s: %s", r.kind, idLabel(c.IDs))
	}
	return nil
}

func (r resource) update(ctx context.Context, data *schema.ResourceData, meta any) diag.Diagnostics {
	c, err := r.existingCall(ctx, data, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	result, err := r.calls.Update(c)
	if err == nil {
		err = setFields(data, r.schema, result, r.kind)
	}
	if err != nil {
		return Fail(err, "Error while updating %s: %s", r.kind, idLabel(c.IDs))
	}
	return nil
}

// delete deletes the resource. A resource that is already gone is not an error.
func (r resource) delete(ctx context.Context, data *schema.ResourceData, meta any) diag.Diagnostics {
	if r.calls.Delete != nil {
		c, err := r.existingCall(ctx, data, meta)
		if err != nil {
			return diag.FromErr(err)
		}
		if response, err := r.calls.Delete(c); err != nil && !IsNotFound(response) {
			return Fail(err, "Error while deleting %s: %s", r.kind, idLabel(c.IDs))
		}
	}
	data.SetId("")
	return nil
}

// existingCall prepares a call on a resource that exists: its ids come from the Terraform id,
// and are stored in the data, so that a resource that is only imported has them too.
func (r resource) existingCall(ctx context.Context, data *schema.ResourceData, meta any) (*Call, error) {
	ids, err := ParseID(data, len(r.idKeys))
	if err != nil {
		return nil, err
	}
	client, err := GetAppConfigClient(meta, data)
	if err != nil {
		return nil, err
	}
	for i, key := range r.idKeys {
		if err := data.Set(key, ids[i]); err != nil {
			return nil, err
		}
	}
	return &Call{Ctx: ctx, Client: client, Data: data, Schema: r.schema, IDs: ids}, nil
}

// idValues returns what the data holds in the id fields.
func idValues(data *schema.ResourceData, keys []string) []string {
	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i] = data.Get(key).(string)
	}
	return ids
}

// NewDataSource builds a data source that reads one item. The item is identified by `idKeys`.
// `fields` are the fields the API returns. `inputs` are the extra arguments of the call, e.g. the
// parent ids and the query parameters.
func NewDataSource(
	kind string,
	idKeys []string,
	fields map[string]*schema.Schema,
	get func(c *Call) (any, error),
	inputs ...map[string]*schema.Schema,
) *schema.Resource {
	sch := Merge(append([]map[string]*schema.Schema{fields, {GUID: GetGuidSchema()}}, inputs...)...)
	for _, key := range idKeys {
		sch[key] = AsRequired(sch[key])
	}
	return &schema.Resource{
		Schema: sch,
		ReadContext: func(ctx context.Context, data *schema.ResourceData, meta any) diag.Diagnostics {
			client, err := GetAppConfigClient(meta, data)
			if err != nil {
				return diag.FromErr(err)
			}
			ids := idValues(data, idKeys)
			result, err := get(&Call{Ctx: ctx, Client: client, Data: data, Schema: sch, IDs: ids})
			if err == nil {
				data.SetId(BuildID(data.Get(GUID).(string), ids...))
				err = setFields(data, sch, result, kind)
			}
			if err != nil {
				return Fail(err, "Error while fetching %s: %s", kind, idLabel(ids))
			}
			return nil
		},
	}
}

// NewListDataSource builds a data source that lists items. The items are stored under `itemsKey`.
// `fields` are the fields of one item. `list` returns the response as a field map, normally with
// ListAll. `inputs` are the extra arguments of the call, e.g. the parent ids and the query parameters.
func NewListDataSource(
	itemsKey, description string,
	fields map[string]*schema.Schema,
	list func(c *Call) (map[string]any, error),
	inputs ...map[string]*schema.Schema,
) *schema.Resource {
	kind := itemsKey
	base := map[string]*schema.Schema{
		GUID:     GetGuidSchema(),
		itemsKey: AsComputed(NewList(description, fields)),
	}
	sch := Merge(append([]map[string]*schema.Schema{base, GetPaginationFields()}, inputs...)...)
	return &schema.Resource{
		Schema: sch,
		ReadContext: func(ctx context.Context, data *schema.ResourceData, meta any) diag.Diagnostics {
			client, err := GetAppConfigClient(meta, data)
			if err != nil {
				return diag.FromErr(err)
			}
			guid := data.Get(GUID).(string)
			fields, err := list(&Call{Ctx: ctx, Client: client, Data: data, Schema: sch})
			if err == nil {
				data.SetId(guid)
				err = SetFields(data, sch, fields)
			}
			if err != nil {
				return Fail(err, "Error while listing %s of: %s", kind, guid)
			}
			return nil
		},
	}
}

// setFields stores an API result in the state. The result is an SDK struct or a field map.
func setFields(data *schema.ResourceData, sch map[string]*schema.Schema, result any, kind string) error {
	if value := reflect.ValueOf(result); result == nil || value.Kind() == reflect.Pointer && value.IsNil() {
		return flex.FmtErrorf("SDK failed to provide valid %s", kind)
	}
	if fields, ok := result.(map[string]any); ok {
		return SetFields(data, sch, fields)
	}
	return SetFromStruct(data, sch, result)
}

func idLabel(ids []string) string {
	return strings.Join(ids, idSeparator)
}

// NextOffset returns the offset of the next page from a pagination link, or 0 when there is none.
func NextOffset(href *string) int64 {
	if href == nil {
		return 0
	}
	link, err := url.Parse(*href)
	if err != nil {
		return 0
	}
	query := link.Query()
	value := query.Get("offset")
	if value == "" {
		value = query.Get("start")
	}
	offset, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return offset
}

// ListAll fetches the pages of a list call and returns the last page as a field map, whose `itemsKey`
// holds the items of all fetched pages. `offset` is the `Offset` field of the call options: the first
// page starts there and it is moved to each next page. Only the first page is fetched when the user
// set `limit`, or when `offset` is nil because the call has no paging.
func ListAll(c *Call, itemsKey string, offset **int64, fetch func() (any, error)) (map[string]any, error) {
	singlePage := offset == nil || ForRead(c.Data, Limit)
	var current int64
	if offset != nil && *offset != nil {
		current = **offset
	}
	var all []any
	for {
		page, err := fetch()
		if err != nil {
			return nil, err
		}
		fields, err := FieldMap(page)
		if err != nil {
			return nil, err
		}
		items, _ := fields[itemsKey].([]any)
		all = append(all, items...)
		fields[itemsKey] = all

		link, _ := fields[Next].(map[string]any)
		href, _ := link[Href].(string)
		next := NextOffset(&href)
		// Stop when the next link is missing or does not move forward, to avoid looping forever.
		if singlePage || next == 0 || next <= current {
			return fields, nil
		}
		current = next
		*offset = &next
	}
}

// CheckExisting fails when the type or the format a user wrote differ from those of a feature or property
// that exists already. The API cannot change them, so the values would be checked against the wrong ones.
func CheckExisting(c *Call, kind string, serverType, serverFormat *string) error {
	for key, server := range map[string]*string{Type: serverType, Format: serverFormat} {
		written, found := "", server != nil
		if found {
			written = *server
		}
		if c.Text(key) != written {
			return flex.FmtErrorf(
				"The %s %s exists with %s %q, but the configuration has %q. It cannot be changed, remove the %s from the configuration or use the same one",
				kind, c.IDs[1], key, written, c.Text(key), key,
			)
		}
	}
	return nil
}
