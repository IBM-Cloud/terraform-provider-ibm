// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"context"
	"fmt"
	"strings"

	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	approvalExpiration = "approval_expiration"
	approvalGroupName  = "approval_group_name"
	approvalGroups     = "approval_groups"
	crnMask            = "crn_mask"
	defaultEmail       = "default_email"
	enable             = "enable"
	environments       = "environments"
	scopeIds           = "ids"
	scopeModeKey       = "mode"
	resources          = "resources"
	scope              = "scope"
	serviceEnvironment = "service_environment"
	smSecretCrn        = "sm_secret_crn"
	smSecretId         = "sm_secret_id"
	workflowUrl        = "workflow_url"
)

const (
	workflowResourceName  = "workflow config"
	workflowResourcesName = "workflow_configs"

	scopeMode      = "ALL"
	providerConfig = "provider_config"
	apiProvider    = "provider"
)

var (
	providerTypes       = []string{"SERVICENOW_IBM", "SERVICENOW_EXTERNAL"}
	serviceEnvironments = []string{"pre_prod", "production"}
	workflowSortValues  = []string{CreatedTime, Name, UpdatedTime, WorkflowID}
)

var workflowIdKeys = []string{WorkflowID}

// requiredMetadata lists the settings that a provider of each type needs.
var workflowRequiredMetadata = map[string][]string{
	"SERVICENOW_IBM":      {approvalExpiration, crnMask, smSecretCrn},
	"SERVICENOW_EXTERNAL": {approvalExpiration, approvalGroupName, smSecretId, workflowUrl},
}

// scopeKinds are the parts of the scope, of which at least one must be set.
var scopeKinds = []string{Collections, Segments, environments}

// provider is the `provider_config` the user wrote. The API calls it `provider`, and models its
// metadata as an interface, so it is filled apart from the other fields.
type provider struct {
	Type     *string                              `json:"type"`
	Metadata *appconfigurationv1.WorkflowMetadata `json:"metadata"`
}

// getProviderMetadata returns the settings of the ServiceNow provider. `SERVICENOW_IBM` uses `crn_mask`,
// `sm_secret_crn`, `default_email`, `service_environment` and `approval_groups`. `SERVICENOW_EXTERNAL` uses `workflow_url`, `approval_group_name` and `sm_secret_id`.
func getProviderMetadata(mode Mode) map[string]*schema.Schema {
	text := func(description string) *schema.Schema { return mode.Optional(NewString(description)) }
	return map[string]*schema.Schema{
		approvalExpiration: mode.Optional(NewInt("Approval expiration time in days.")),
		approvalGroups: mode.Optional(NewStringList(
			"List of ServiceNow approval groups that are added to the change request. Used by `SERVICENOW_IBM`.",
		)),
		crnMask:      text("CRN mask for the service."),
		smSecretCrn:  text("Secret Manager secret CRN for the ServiceNow credentials."),
		defaultEmail: text("The email id to which the change request is assigned."),
		serviceEnvironment: mode.Optional(NewEnum(
			"The ServiceNow change request environment context. If not provided, it defaults to production.",
			serviceEnvironments...,
		)),
		workflowUrl:       text("ServiceNow instance URL."),
		approvalGroupName: text("Name of the approval group in ServiceNow."),
		smSecretId:        text("Secret Manager secret ID for the ServiceNow credentials."),
	}
}

// getScopeMode returns a scope that covers all resources of a kind. Only the ALL mode is supported.
func getScopeMode(mode Mode, kind string) *schema.Schema {
	return mode.Optional(NewObject(
		"Scope of the "+kind+". Only the ALL mode is supported.",
		map[string]*schema.Schema{
			scopeModeKey: mode.Required(NewEnum("Scope mode.", scopeMode)),
			scopeIds:     mode.Optional(NewStringList("List of ids. Always empty when the mode is ALL.")),
		},
	))
}

func getScope(mode Mode) *schema.Schema {
	return mode.Required(NewObject(
		"Scope of the workflow. At least one of collections, segments or environments must be specified.",
		map[string]*schema.Schema{
			Collections: getScopeMode(mode, "collections"),
			Segments:    getScopeMode(mode, "segments"),
			environments: mode.Optional(NewList(
				"List of environments where the workflow applies.", getEnvironmentScopeFields(mode),
			)),
		},
	))
}

func getEnvironmentScopeFields(mode Mode) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		EnvironmentID: mode.Required(NewString("Environment identifier.")),
		resources: mode.Optional(NewObject(
			"Resources of the environment that the workflow applies to.", getResourcesScopeFields(mode),
		)),
	}
}

func getResourcesScopeFields(mode Mode) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		Environment: mode.Optional(NewObject("The environment itself.", map[string]*schema.Schema{
			enable: mode.Optional(NewBool("Whether changes to the environment need approval.")),
		})),
		Features:   getScopeMode(mode, "features"),
		Properties: getScopeMode(mode, "properties"),
	}
}

// getProviderConfig returns the provider configuration. The API calls it `provider`, which Terraform
// reserves, so it is named `provider_config`.
func getProviderConfig(mode Mode) *schema.Schema {
	return mode.Required(NewObject("Provider configuration for the workflow.", map[string]*schema.Schema{
		Type: mode.Required(NewEnum("Provider type.", providerTypes...)),
		Metadata: mode.Required(NewObject(
			"Metadata of the ServiceNow provider. Which settings apply depends on the provider type.",
			getProviderMetadata(mode),
		)),
	}))
}

func getWorkflowFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetAuditFields(workflowResourceName),
		map[string]*schema.Schema{
			Name:           mode.Required(NewString("Name of the workflow configuration.")),
			WorkflowID:     mode.RequiredForceNew(NewString("Unique identifier for the workflow configuration.")),
			Enabled:        mode.Required(NewBool("Whether the workflow is enabled.")),
			providerConfig: getProviderConfig(mode),
			scope:          getScope(mode),
		},
	)
}

// ResourceIBMAppConfigWorkflowConfig returns the workflow config resource.
func ResourceIBMAppConfigWorkflowConfig() *schema.Resource {
	res := NewResource("Workflow config", workflowIdKeys, getWorkflowFields(Input), Calls{
		Create: createWorkflowConfig,
		Get:    getWorkflowConfig,
		Update: updateWorkflowConfig,
		Delete: deleteWorkflowConfig,
	})
	res.CustomizeDiff = validateConfig
	return res
}

func createWorkflowConfig(c *Call) (any, error) {
	options := &appconfigurationv1.CreateWorkflowConfigsOptions{}
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	var err error
	if options.Provider, err = getProvider(c); err != nil {
		return nil, err
	}
	fillIds(options.Scope)
	result, _, err := c.Client.CreateWorkflowConfigsWithContext(c.Ctx, options)
	if err != nil {
		return nil, err
	}
	return renameProvider(result)
}

func getWorkflowConfig(c *Call) (any, *core.DetailedResponse, error) {
	result, response, err := c.Client.GetWorkflowConfigWithContext(c.Ctx, c.Client.NewGetWorkflowConfigOptions(c.IDs[0]))
	if err != nil {
		return nil, response, err
	}
	fields, err := renameProvider(result)
	return fields, response, err
}

// updateWorkflowConfig sends every field: the API replaces the whole workflow config.
func updateWorkflowConfig(c *Call) (any, error) {
	options := &appconfigurationv1.UpdateWorkflowConfigsOptions{WorkflowConfigID: &c.IDs[0]}
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	var err error
	if options.Provider, err = getProvider(c); err != nil {
		return nil, err
	}
	fillIds(options.Scope)
	result, _, err := c.Client.UpdateWorkflowConfigsWithContext(c.Ctx, options)
	if err != nil {
		return nil, err
	}
	return renameProvider(result)
}

func deleteWorkflowConfig(c *Call) (*core.DetailedResponse, error) {
	return c.Client.DeleteWorkflowConfigsWithContext(c.Ctx, c.Client.NewDeleteWorkflowConfigsOptions(c.IDs[0]))
}

func getProvider(c *Call) (*appconfigurationv1.WorkflowProvider, error) {
	config := provider{}
	if err := DecodeField(c.Data, c.Schema, providerConfig, &config); err != nil {
		return nil, err
	}
	return &appconfigurationv1.WorkflowProvider{Type: config.Type, Metadata: config.Metadata}, nil
}

// validateConfig fails the plan when the metadata lacks a setting that the provider type needs, or when
// the scope is empty. A value that is not known yet, e.g. the output of another resource, is checked when known.
func validateConfig(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if err := workflowValidateMetadata(diff); err != nil {
		return err
	}
	return validateScope(diff)
}

func workflowValidateMetadata(diff *schema.ResourceDiff) error {
	typePath := fmt.Sprintf("%s.0.%s", providerConfig, Type)
	if !diff.NewValueKnown(typePath) {
		return nil
	}
	var missing []string
	for _, key := range workflowRequiredMetadata[diff.Get(typePath).(string)] {
		path := fmt.Sprintf("%s.0.%s.0.%s", providerConfig, Metadata, key)
		if diff.NewValueKnown(path) && isEmpty(diff.Get(path)) {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("metadata of a provider of type %s requires: %s", diff.Get(typePath), strings.Join(missing, ", "))
	}
	return nil
}

func validateScope(diff *schema.ResourceDiff) error {
	for _, kind := range scopeKinds {
		path := fmt.Sprintf("%s.0.%s", scope, kind)
		if !diff.NewValueKnown(path) {
			return nil
		}
		if items, _ := diff.Get(path).([]any); len(items) > 0 {
			return nil
		}
	}
	return fmt.Errorf("scope requires at least one of: %s", strings.Join(scopeKinds, ", "))
}

func isEmpty(value any) bool {
	switch v := value.(type) {
	case string:
		return v == ""
	case int:
		return v == 0
	}
	return value == nil
}

// fillIds sets the empty list of ids that the API requires on each scope mode, which the user leaves out for ALL.
func fillIds(scope *appconfigurationv1.WorkflowScope) {
	if scope == nil {
		return
	}
	modes := []*appconfigurationv1.WorkflowScopeMode{scope.Collections, scope.Segments}
	for _, environment := range scope.Environments {
		if environment.Resources != nil {
			modes = append(modes, environment.Resources.Features, environment.Resources.Properties)
		}
	}
	for _, mode := range modes {
		if mode != nil && mode.Ids == nil {
			mode.Ids = []string{}
		}
	}
}

// renameProvider turns a result into fields whose `provider` is named like the schema field.
func renameProvider(result any) (map[string]any, error) {
	fields, err := FieldMap(result)
	if err != nil {
		return nil, err
	}
	renameKey(fields)
	return fields, nil
}

func renameKey(fields map[string]any) {
	fields[providerConfig] = fields[apiProvider]
	delete(fields, apiProvider)
}
