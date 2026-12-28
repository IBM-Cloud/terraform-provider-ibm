// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	propertyResourceName  = "property"
	propertyResourcesName = "properties"
)

var propertyIncludeValues = []string{Collections, Rules, WorkflowApproval}

var propertyIdKeys = []string{EnvironmentID, PropertyID}

// textFields are written as text by the user, and sent as the value their type and format describe.
var propertyTextFields = []string{Value, SegmentRules}

// getFields returns the fields of a property, as the user writes them (Input) or as the API returns them (Output).
func getPropertyFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetIdentityFields(mode, propertyResourceName),
		GetAuditFields(propertyResourceName),
		map[string]*schema.Schema{
			PropertyID: mode.RequiredForceNew(NewString(
				"Property id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			Type: mode.RequiredForceNew(NewEnum(
				"Type of the property.", "BOOLEAN", "STRING", "NUMERIC", "SECRETREF",
			)),
			Format: mode.OptionalForceNew(GetFormatSchema(propertyResourceName)),
			Value: mode.Required(NewValue(
				"Value of the property. The value must match the `type` and `format` attributes.",
			)),
			SegmentRules: GetSegmentRulesSchema(mode, propertyResourceName, GetRuleFields(mode)),
			SegmentExists: AsComputed(NewBool(
				"Denotes if the targeting rules are specified for the property.",
			)),
			Collections: GetCollectionsSchema(mode, propertyResourceName),
			EvaluationTime: AsComputed(NewString(
				"The last occurrence of the property value evaluation.",
			)),
			WorkflowApproval: GetWorkflowApprovalSchema(),
		},
	)
}

func propertyGetEnvironmentID() map[string]*schema.Schema {
	return map[string]*schema.Schema{EnvironmentID: GetParentIDSchema("Environment Id.")}
}

// ResourceIBMAppConfigProperty returns the `ibm_app_config_property` resource. Its id is `<guid>/<environment_id>/<property_id>`.
func ResourceIBMAppConfigProperty() *schema.Resource {
	return NewResource("Property", propertyIdKeys, getPropertyFields(Input), Calls{
		Create: createProperty,
		Get:    getProperty,
		Update: updateProperty,
		Delete: deleteProperty,
	}, propertyGetEnvironmentID())
}

// createProperty creates a property. The API creates it in every environment of the instance, so when
// it exists already, its type and format must match the configuration, and the fields the user wrote
// are checked and applied to it as an update.
func createProperty(c *Call) (any, error) {
	existing, response, err := c.Client.GetPropertyWithContext(c.Ctx, c.Client.NewGetPropertyOptions(c.IDs[0], c.IDs[1]))
	if err == nil {
		if err := CheckExisting(c, "property", existing.Type, existing.Format); err != nil {
			return nil, err
		}
		return saveProperty(c, ForRead)
	}
	if !IsNotFound(response) {
		return nil, err
	}

	typ, format := c.Text(Type), c.Text(Format)
	value, err := ParseValue(typ, format, c.Text(Value))
	if err != nil {
		return nil, err
	}
	options := c.Client.NewCreatePropertyOptions(c.IDs[0], c.Text(Name), c.IDs[1], typ, value)
	if err := c.Fill(Skip(ForRead, propertyTextFields...), options); err != nil {
		return nil, err
	}
	if err := DecodeRules(c, ForRead, SegmentRules, typ, format, &options.SegmentRules); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreatePropertyWithContext(c.Ctx, options)
	return result, err
}

func getProperty(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.GetPropertyWithContext(c.Ctx, c.Client.NewGetPropertyOptions(c.IDs[0], c.IDs[1]))
}

func updateProperty(c *Call) (any, error) {
	return saveProperty(c, ForUpdate)
}

func deleteProperty(c *Call) (*core.DetailedResponse, error) {
	_, response, err := c.Client.DeletePropertyWithContext(c.Ctx, c.Client.NewDeletePropertyOptions(c.IDs[0], c.IDs[1]))
	return response, err
}

// saveProperty updates the fields that the guard accepts.
func saveProperty(c *Call, guard Guard) (any, error) {
	options := c.Client.NewUpdatePropertyOptions(c.IDs[0], c.IDs[1])
	if err := c.Fill(Skip(guard, propertyTextFields...), options); err != nil {
		return nil, err
	}
	typ, format := c.Text(Type), c.Text(Format)
	if guard(c.Data, Value) {
		value, err := ParseValue(typ, format, c.Text(Value))
		if err != nil {
			return nil, err
		}
		options.Value = value
	}
	if err := DecodeRules(c, guard, SegmentRules, typ, format, &options.SegmentRules); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdatePropertyWithContext(c.Ctx, options)
	return result, err
}
