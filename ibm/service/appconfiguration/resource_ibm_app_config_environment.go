// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	environmentResourceName  = "environment"
	environmentResourcesName = "environments"
)

var environmentIncludeValues = []string{Features, Properties, Snapshots, WorkflowApproval}

var environmentIdKeys = []string{EnvironmentID}

// getFields returns the fields of an environment. Every schema of this package is built from them:
// a resource sets what the user writes (Input), a data source reports what the API returns (Output).
func getEnvironmentFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetIdentityFields(mode, environmentResourceName),
		GetAuditFields(environmentResourceName),
		map[string]*schema.Schema{
			EnvironmentID: mode.RequiredForceNew(NewString(
				"Environment Id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			ColorCode: mode.OptionalComputed(NewString(
				"Color code to distinguish the environment. The Hex code for the color. For example `#FF0000` for `red`.",
			)),
			Features:         GetAssociatedSchema("feature", FeatureID, environmentResourceName),
			Properties:       GetAssociatedSchema("property", PropertyID, environmentResourceName),
			Snapshots:        GetAssociatedSchema("git config", GitConfigID, environmentResourceName),
			WorkflowApproval: GetWorkflowApprovalSchema(),
		},
	)
}

// ResourceIBMAppConfigEnvironment returns the `ibm_app_config_environment` resource.
func ResourceIBMAppConfigEnvironment() *schema.Resource {
	return NewResource("Environment", environmentIdKeys, getEnvironmentFields(Input), Calls{
		Create: createEnvironment,
		Get:    getEnvironment,
		Update: updateEnvironment,
		Delete: deleteEnvironment,
	})
}

func createEnvironment(c *Call) (any, error) {
	options := c.Client.NewCreateEnvironmentOptions(c.Text(Name), c.IDs[0])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateEnvironmentWithContext(c.Ctx, options)
	return result, err
}

// getEnvironment asks for the expanded view: without it the API leaves out most fields.
func getEnvironment(c *Call) (any, *core.DetailedResponse, error) {
	options := c.Client.NewGetEnvironmentOptions(c.IDs[0]).SetExpand(true)
	return c.Client.GetEnvironmentWithContext(c.Ctx, options)
}

func updateEnvironment(c *Call) (any, error) {
	options := c.Client.NewUpdateEnvironmentOptions(c.IDs[0])
	if err := c.Fill(ForUpdate, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdateEnvironmentWithContext(c.Ctx, options)
	return result, err
}

func deleteEnvironment(c *Call) (*core.DetailedResponse, error) {
	_, response, err := c.Client.DeleteEnvironmentWithContext(c.Ctx, c.Client.NewDeleteEnvironmentOptions(c.IDs[0]))
	return response, err
}
