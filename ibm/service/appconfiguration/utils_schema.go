// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"gopkg.in/yaml.v3"
)

// This file has the builders of the schema fields, and the field groups that the resources share.

// Schema field names shared by the App Configuration resources and data sources.
const (
	GUID        = "guid"
	Name        = "name"
	Description = "description"
	Tags        = "tags"
	Href        = "href"
	Type        = "type"
	Format      = "format"
	Enabled     = "enabled"
	Value       = "value"
	Order       = "order"
	Rules       = "rules"

	CreatedTime = "created_time"
	UpdatedTime = "updated_time"

	EnvironmentID = "environment_id"
	CollectionID  = "collection_id"

	// Associated or filtered resources.
	Collections  = "collections"
	Segments     = "segments"
	Features     = "features"
	Properties   = "properties"
	Snapshots    = "snapshots"
	SegmentRules = "segment_rules"

	WorkflowApproval = "workflow_approval"

	// Query parameters of list and get calls.
	Expand  = "expand"
	Include = "include"
	Sort    = "sort"
	Search  = "search"
	Limit   = "limit"
	Offset  = "offset"

	// Pagination fields of list responses.
	TotalCount = "total_count"
	First      = "first"
	Previous   = "previous"
	Next       = "next"
	Last       = "last"
)

// Identifiers of the App Configuration resources.
const (
	FeatureID     = "feature_id"
	PropertyID    = "property_id"
	GitConfigID   = "git_config_id"
	RuleID        = "rule_id"
	RolloutID     = "rollout_id"
	MetricID      = "metric_id"
	IntegrationID = "integration_id"
	WorkflowID    = "workflow_id"
)

// Field names that more than one resource uses.
const (
	AutoRollback          = "auto_rollback"
	Collection            = "collection"
	ColorCode             = "color_code"
	Deleted               = "deleted"
	Direction             = "direction"
	DisabledValue         = "disabled_value"
	Duration              = "duration"
	DurationType          = "duration_type"
	EnabledValue          = "enabled_value"
	Environment           = "environment"
	EvaluationTime        = "evaluation_time"
	EventKey              = "event_key"
	LastEventReceivedTime = "last_event_received_time"
	Metadata              = "metadata"
	MetricName            = "metric_name"
	MetricType            = "metric_type"
	Metrics               = "metrics"
	Percentage            = "percentage"
	Phases                = "phases"
	RolloutConfiguration  = "rollout_configuration"
	RolloutPercentage     = "rollout_percentage"
	RolloutType           = "rollout_type"
	Rule                  = "rule"
	RuleName              = "rule_name"
	SegmentExists         = "segment_exists"
	StartAt               = "start_at"
	Status                = "status"
)

// Builders for the fields that every App Configuration resource and data source has.
// The `resource` argument is the singular name of the resource, e.g. "environment".

func GetGuidSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
		ForceNew: true,
		Description: "GUID of the App Configuration service. " +
			"Get it from the service instance credentials section of the dashboard.",
	}
}

func GetOptionalTagsSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeString,
		Optional: true,
		Description: "Filter the resources to be returned based on the associated tags. " +
			"Specify the parameter as a list of comma separated tags. " +
			"Returns resources associated with any of the specified tags.",
	}
}

func GetExpandSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeBool,
		Optional:    true,
		Description: "If set to `true`, returns expanded view of the resource details.",
	}
}

// AsRequired returns a copy of a schema field that the user must set.
func AsRequired(field *schema.Schema) *schema.Schema {
	clone := *field
	clone.Required, clone.Optional, clone.Computed = true, false, false
	return &clone
}

// AsOptional returns a copy of a schema field that the user may set.
func AsOptional(field *schema.Schema) *schema.Schema {
	clone := *field
	clone.Required, clone.Optional, clone.Computed = false, true, false
	return &clone
}

// AsForceNew returns a copy of a schema field that recreates the resource when it changes.
func AsForceNew(field *schema.Schema) *schema.Schema {
	clone := *field
	clone.ForceNew = true
	return &clone
}

// Merge combines schema maps into a new one. Later maps win on duplicate keys.
func Merge(parts ...map[string]*schema.Schema) map[string]*schema.Schema {
	merged := map[string]*schema.Schema{}
	for _, part := range parts {
		maps.Copy(merged, part)
	}
	return merged
}

// Mode tells whether a schema describes what the user writes (Input, a resource) or what the
// API reports (Output, a data source). One builder function can then serve both: the same field
// is required in a resource and computed in a data source.
type Mode bool

const (
	Input  Mode = true
	Output Mode = false
)

// Required makes the field required for the user in Input mode, and computed in Output mode.
func (m Mode) Required(field *schema.Schema) *schema.Schema {
	if m == Input {
		return AsRequired(field)
	}
	return AsComputed(field)
}

// Optional makes the field optional for the user in Input mode, and computed in Output mode.
func (m Mode) Optional(field *schema.Schema) *schema.Schema {
	if m == Input {
		return AsOptional(field)
	}
	return AsComputed(field)
}

// OptionalComputed makes the field optional for the user in Input mode, keeping the value the
// API picks when the user sets none, and computed in Output mode.
func (m Mode) OptionalComputed(field *schema.Schema) *schema.Schema {
	if m == Input {
		clone := *field
		clone.Required, clone.Optional, clone.Computed = false, true, true
		return &clone
	}
	return AsComputed(field)
}

// RequiredForceNew is Required for a field that cannot be changed after creation.
func (m Mode) RequiredForceNew(field *schema.Schema) *schema.Schema {
	if m == Input {
		return AsForceNew(AsRequired(field))
	}
	return AsComputed(field)
}

// OptionalForceNew is Optional for a field that cannot be changed after creation.
func (m Mode) OptionalForceNew(field *schema.Schema) *schema.Schema {
	if m == Input {
		return AsForceNew(AsOptional(field))
	}
	return AsComputed(field)
}

// Plain field builders. They set the type and the description only. The caller decides whether
// the field is an input or an output, normally with a Mode.

func NewString(description string) *schema.Schema {
	return &schema.Schema{Type: schema.TypeString, Description: description}
}

// NewValue builds a string field that holds a feature, property or rule value
// and suppresses semantic diffs for JSON and YAML representations.
func NewValue(description string) *schema.Schema {
	field := NewString(description)
	field.DiffSuppressFunc = SuppressEquivalentValue
	return field
}

func NewInt(description string) *schema.Schema {
	return &schema.Schema{Type: schema.TypeInt, Description: description}
}

func NewBool(description string) *schema.Schema {
	return &schema.Schema{Type: schema.TypeBool, Description: description}
}

func NewStringList(description string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Description: description,
	}
}

// NewEnum builds a string field that accepts only the given values.
func NewEnum(description string, values ...string) *schema.Schema {
	field := NewString(withValues(description, values))
	field.ValidateDiagFunc = validation.ToDiagFunc(validation.StringInSlice(values, false))
	return field
}

// NewEnumList builds a list of strings that accepts only the given values.
func NewEnumList(description string, values ...string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Description: withValues(description, values),
		Elem: &schema.Schema{
			Type:             schema.TypeString,
			ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice(values, false)),
		},
	}
}

// NewList builds a list of nested objects.
func NewList(description string, elem map[string]*schema.Schema) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Description: description,
		Elem:        &schema.Resource{Schema: elem},
	}
}

// NewObject builds a single nested object. Terraform models it as a list with one item.
func NewObject(description string, elem map[string]*schema.Schema) *schema.Schema {
	field := NewList(description, elem)
	field.MaxItems = 1
	return field
}

func withValues(description string, values []string) string {
	return fmt.Sprintf("%s Supported values are %s.", description, strings.Join(values, ", "))
}

// Modifiers return a modified copy, so a field can be declared once and reused.

// AsComputed returns a copy of a field that only the API sets.
// Settings that only apply to user input are dropped, because the SDK rejects them on computed fields.
func AsComputed(field *schema.Schema) *schema.Schema {
	clone := *field
	clone.Required, clone.Optional, clone.Computed = false, false, true
	clone.ForceNew, clone.Sensitive = false, false
	clone.MaxItems, clone.MinItems = 0, 0
	clone.ValidateFunc, clone.ValidateDiagFunc = nil, nil
	clone.DiffSuppressFunc = nil
	if nested, ok := clone.Elem.(*schema.Resource); ok {
		computedElem := map[string]*schema.Schema{}
		for k, v := range nested.Schema {
			computedElem[k] = AsComputed(v)
		}
		clone.Elem = &schema.Resource{Schema: computedElem}
	}
	return &clone
}

// defaultSortValues are the attributes that most list calls can be sorted by.
var defaultSortValues = []string{CreatedTime, "id", Name, UpdatedTime}

// GetAuditFields returns the fields the API reports for most resources: when it was
// created, when it was last modified and where it can be fetched.
func GetAuditFields(resource string) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		CreatedTime: AsComputed(NewString(fmt.Sprintf("Creation time of the %s.", resource))),
		UpdatedTime: AsComputed(NewString(fmt.Sprintf("Last modified time of the %s.", resource))),
		Href:        AsComputed(NewString(fmt.Sprintf("%s URL.", resource))),
	}
}

// GetIdentityFields returns the name, the description and the tags, which most resources have.
// The name is required and can be changed. Allowed special characters in names are dot, hyphen and underscore.
func GetIdentityFields(mode Mode, resource string) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		Name:        mode.Required(NewString(fmt.Sprintf("The %s name.", resource))),
		Description: mode.Optional(NewString(fmt.Sprintf("The %s description.", resource))),
		Tags: mode.Optional(NewString(fmt.Sprintf(
			"Tags associated with the %s. Allowed special characters are [_. ,-:].", resource,
		))),
	}
}

// GetParentIDSchema returns the id of the resource that another resource lives under, e.g. the
// environment of a feature. The id is part of the API path, so it cannot be changed.
func GetParentIDSchema(description string) *schema.Schema {
	return AsForceNew(AsRequired(NewString(description)))
}

// GetAssociatedSchema returns the list of features, properties or snapshots that the API
// reports for a resource. `idKey` is the name of the id field of the associated item.
func GetAssociatedSchema(kind, idKey, owner string) *schema.Schema {
	return AsComputed(NewList(
		fmt.Sprintf("List of %ss associated with this %s.", kind, owner),
		map[string]*schema.Schema{
			Name:  AsComputed(NewString(fmt.Sprintf("%s name.", kind))),
			idKey: AsComputed(NewString(fmt.Sprintf("%s Id.", kind))),
		},
	))
}

// GetWorkflowApprovalSchema returns the approval details the API attaches to a resource while
// a change request for it is open.
func GetWorkflowApprovalSchema() *schema.Schema {
	text := func(description string) *schema.Schema { return AsComputed(NewString(description)) }
	return AsComputed(NewObject(
		"Workflow approval information. "+
			"Present only when the workflow is enabled and the resource has an active change request.",
		map[string]*schema.Schema{
			"workflow_name":         text("Name of the workflow configuration."),
			WorkflowID:              text("Unique identifier of the workflow configuration."),
			"provider_type":         text("Type of workflow provider."),
			"change_request_number": text("ServiceNow change request number."),
			"change_request_status": text("Status of the change request in ServiceNow."),
			"execution_status":      text("Execution status of the workflow."),
			"approval_url":          text("URL to view the change request in ServiceNow."),
			"resource_type":         text("Type of resource."),
			"resource_id":           text("Unique identifier of the resource. Not present for environments."),
			EnvironmentID:           text("Environment identifier. Present only for features, properties and environments."),
			CreatedTime:             text("Timestamp when the workflow approval was created."),
			UpdatedTime:             text("Timestamp when the workflow approval was last updated."),
			"last_poll_time":        text("Timestamp when the workflow approval status was last polled from ServiceNow."),
		},
	))
}

// Query parameters of the get and list data sources.

// GetIncludeValuesSchema returns the `include` query parameter with the details that can be included.
func GetIncludeValuesSchema(values ...string) *schema.Schema {
	return AsOptional(NewEnumList("Additional details to include in the response.", values...))
}

// GetSortValuesSchema returns the `sort` query parameter. Without `values` the common sort keys are used.
func GetSortValuesSchema(resource string, values ...string) *schema.Schema {
	if len(values) == 0 {
		values = defaultSortValues
	}
	return AsOptional(NewEnum(fmt.Sprintf(
		"Sort the %s details based on the specified attribute. By default, items are sorted by name.",
		resource,
	), values...))
}

// GetSearchSchema returns the `search` query parameter. `fields` names what is searched, e.g. "Name OR Tag".
func GetSearchSchema(fields string) *schema.Schema {
	return AsOptional(NewString(fmt.Sprintf(
		"Searches for the provided keyword and returns the appropriate row with that value. "+
			"Here the search happens on the '[%s]' of the entity.",
		fields,
	)))
}

// GetFilterSchema returns a query parameter that keeps only the items related to the given ids.
func GetFilterSchema(description string) *schema.Schema {
	return AsOptional(NewStringList(description))
}

// GetPageQuery returns the `limit` and `offset` query parameters of the list data sources.
func GetPageQuery() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		Limit: AsOptional(NewInt(
			"The number of records to retrieve. By default, the list operation return the first 10 records. " +
				"To retrieve different set of records, use `limit` with `offset` to page through the available records.",
		)),
		Offset: AsOptional(NewInt(
			"The number of records to skip. " +
				"By specifying `offset`, you retrieve a subset of items that starts with the `offset` value. " +
				"Use `offset` with `limit` to page through the available records.",
		)),
	}
}

// GetPaginationFields returns the fields of a list response that describe the page:
// the total number of records and the links to the other pages.
func GetPaginationFields() map[string]*schema.Schema {
	fields := map[string]*schema.Schema{TotalCount: AsComputed(NewInt("Total number of records."))}
	for _, direction := range []string{First, Previous, Next, Last} {
		fields[direction] = AsComputed(NewList(
			fmt.Sprintf("URL to navigate to the %s list of records.", direction),
			map[string]*schema.Schema{Href: AsComputed(NewString("URL of the response."))},
		))
	}
	return fields
}

// Schema parts that features, properties and feature rules have in common:
// value formats, collections, targeting rules and rollouts.

// GetFormatSchema returns the format of a STRING value.
func GetFormatSchema(resource string) *schema.Schema {
	return NewEnum(fmt.Sprintf(
		"Format of the %s. Required when `type` is `STRING`, not used for the other types.", resource,
	), "TEXT", "JSON", "YAML")
}

// GetCollectionsSchema returns the collections a feature or property belongs to.
func GetCollectionsSchema(mode Mode, resource string) *schema.Schema {
	fields := map[string]*schema.Schema{
		CollectionID: mode.Required(NewString("Collection Id.")),
		Name:         AsComputed(NewString("Collection name.")),
	}
	if mode == Input {
		fields[Deleted] = AsOptional(NewBool("Remove the association with the collection when set to `true`."))
	}
	return mode.Optional(NewList(
		fmt.Sprintf("List of collections associated with the %s.", resource), fields,
	))
}

// GetRuleFields returns the fields of a targeting rule: the segments it targets and the value served.
func GetRuleFields(mode Mode) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		Rules: mode.Required(NewList("The list of targeted segments.", map[string]*schema.Schema{
			Segments: mode.Required(NewStringList("The list of segment ids that are used for targeting using the rule.")),
		})),
		Value: mode.Required(NewValue(
			"Value to be used for evaluation for this rule. The value must match the `type` and `format` attributes.",
		)),
	}
}

// GetFeatureRuleFields returns the fields of a targeting rule of a feature flag: the common rule
// fields, an id and a name, and how the rule is rolled out.
func GetFeatureRuleFields(mode Mode) map[string]*schema.Schema {
	return Merge(GetRuleFields(mode), GetRolloutFields(mode), map[string]*schema.Schema{
		RuleID:   mode.OptionalComputed(NewString("Rule id is an identifier used for identifying the rule.")),
		RuleName: mode.Optional(NewString("Name assigned to a particular rule.")),
	})
}

// GetSegmentRulesSchema returns the targeting rules of a feature or property. `rule` holds the fields of
// one rule, and the evaluation order is added to them.
func GetSegmentRulesSchema(mode Mode, resource string, rule map[string]*schema.Schema) *schema.Schema {
	return mode.OptionalComputed(NewList(
		fmt.Sprintf("Targeting rules that set different %s values for different segments.", resource),
		GetOrderedRuleFields(mode, rule),
	))
}

// GetOrderedRuleFields adds the evaluation order to the fields of a targeting rule.
func GetOrderedRuleFields(mode Mode, rule map[string]*schema.Schema) map[string]*schema.Schema {
	return Merge(rule, map[string]*schema.Schema{
		Order: mode.Required(NewInt(
			"Order of the rule, used during evaluation. The evaluation is performed in the order defined " +
				"and the value associated with the first matching rule is used for evaluation. " +
				"Index 1 based numbering is used for order.",
		)),
	})
}

// GetRolloutFields returns how a value is rolled out: all at once, in phases, or in phases that
// are watched by metrics.
func GetRolloutFields(mode Mode) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		RolloutPercentage: mode.OptionalComputed(NewInt(
			"Rollout percentage. Supported only for Lite and Enterprise plans.",
		)),
		RolloutType: mode.OptionalComputed(NewEnum(
			"The rollout strategy type. `MANUAL` is the default. `PROGRESSIVE` enables automatic phase-based "+
				"rollout. `GUARDED` enables automatic phase-based rollout that is monitored against the configured metrics.",
			"MANUAL", "PROGRESSIVE", "GUARDED",
		)),
		RolloutConfiguration: mode.Optional(NewObject(
			"Configuration that controls the rollout behaviour for a `PROGRESSIVE` or `GUARDED` rollout type.",
			map[string]*schema.Schema{
				"duration_preset": mode.Required(NewString(
					"A predefined duration preset that sets the overall pace of the rollout. Use `CUSTOM` to define " +
						"phases manually with explicit `duration` and `duration_type` values on each phase.",
				)),
				StartAt: mode.Optional(NewString("The UTC date and time at which the rollout should start, in ISO 8601 format.")),
				Phases: mode.Required(NewList(
					"The ordered list of rollout phases. Each phase defines a target percentage and a wait duration "+
						"before the next phase begins.",
					map[string]*schema.Schema{
						Percentage: mode.Required(NewInt("The rollout percentage target for this phase, from 0 to 100.")),
						Duration:   mode.Optional(NewInt("The length of time to wait before advancing to the next phase.")),
						DurationType: mode.Optional(NewEnum(
							"The unit of time for the `duration` field.", "days", "hours", "minutes",
						)),
					},
				)),
				Status: AsComputed(NewString("The current execution status of the rollout: `QUEUED`, `RUNNING` or `STOPPED`.")),
				Metrics: mode.Optional(NewList(
					"The metrics monitored during the rollout. Applicable only when `rollout_type` is `GUARDED`. "+
						"Each `metric_id` must be unique.",
					map[string]*schema.Schema{
						MetricID: mode.Required(NewString("The unique identifier of the metric.")),
						AutoRollback: mode.Optional(NewBool(
							"Whether a regression in this metric triggers an automatic rollback.",
						)),
						MetricName: AsComputed(NewString("The display name of the metric.")),
						Direction:  AsComputed(NewString("Whether a higher or lower metric value indicates improvement.")),
						MetricType: AsComputed(NewString("The type of metric.")),
					},
				)),
			},
		)),
	}
}

// SuppressEquivalentValue suppresses diffs when old and new represent the same value
// under JSON or YAML formatting (e.g. YAML in config vs JSON from API, or JSON reformatting).
func SuppressEquivalentValue(k, old, new string, d *schema.ResourceData) bool {
	if old == new {
		return true
	}
	if old == "" || new == "" {
		return false
	}
	var oldJSON, newJSON any
	if json.Unmarshal([]byte(old), &oldJSON) == nil && json.Unmarshal([]byte(new), &newJSON) == nil {
		if reflect.DeepEqual(oldJSON, newJSON) {
			return true
		}
	}
	var oldYAML, newYAML any
	if yaml.Unmarshal([]byte(old), &oldYAML) == nil && yaml.Unmarshal([]byte(new), &newYAML) == nil {
		if reflect.DeepEqual(oldYAML, newYAML) {
			return true
		}
	}
	return false
}
