// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"errors"

	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var ruleIdKeys = []string{EnvironmentID, FeatureID, RuleID}

// getFields returns the fields of a feature rule, as the user writes them (Input) or as the API returns them (Output).
// The order of a rule is not set on the rule itself, the API changes it with a separate reorder call.
func getRuleFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetFeatureRuleFields(mode),
		map[string]*schema.Schema{
			RuleID: mode.RequiredForceNew(NewString("Rule id is an identifier used for identifying the rule.")),
			Order: AsComputed(NewInt(
				"Order of the rule, used during evaluation. The value of the first matching rule is used for evaluation.",
			)),
			Href: AsComputed(NewString("Feature flag rule URL.")),
		},
	)
}

// getParents returns the feature the rule belongs to. The ids are part of the API path, so they cannot change.
func getParents() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		EnvironmentID: GetParentIDSchema("Environment Id."),
		FeatureID:     GetParentIDSchema("Feature Id."),
	}
}

// ResourceIBMAppConfigFeatureRule returns the targeting rule resource.
func ResourceIBMAppConfigFeatureRule() *schema.Resource {
	return NewResource("Rule", ruleIdKeys, getRuleFields(Input), Calls{
		Create: createRule,
		Get:    getRule,
		Update: updateRule,
		Delete: deleteRule,
	}, getParents())
}

func createRule(c *Call) (any, error) {
	options := c.Client.NewCreateFeatureRuleOptions(c.IDs[0], c.IDs[1], nil, nil, c.IDs[2])
	if err := c.Fill(Skip(ForRead, Value), options); err != nil {
		return nil, err
	}
	var err error
	if options.Value, err = getValue(c); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateFeatureRuleWithContext(c.Ctx, options)
	return result, err
}

func getRule(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.GetFeatureRuleWithContext(c.Ctx, c.Client.NewGetFeatureRuleOptions(c.IDs[0], c.IDs[1], c.IDs[2]))
}

func updateRule(c *Call) (any, error) {
	options := c.Client.NewUpdateFeatureRuleOptions(c.IDs[0], c.IDs[1], c.IDs[2])
	if err := c.Fill(Skip(ForUpdate, Value), options); err != nil {
		return nil, err
	}
	if c.Data.HasChange(Value) {
		var err error
		if options.Value, err = getValue(c); err != nil {
			return nil, err
		}
	}
	result, _, err := c.Client.UpdateFeatureRuleWithContext(c.Ctx, options)
	return result, err
}

func deleteRule(c *Call) (*core.DetailedResponse, error) {
	_, response, err := c.Client.DeleteFeatureRuleWithContext(c.Ctx, c.Client.NewDeleteFeatureRuleOptions(c.IDs[0], c.IDs[1], c.IDs[2]))
	return response, err
}

// getValue converts the value the user wrote. Its type and format are the ones of the feature.
func getValue(c *Call) (any, error) {
	feature, _, err := c.Client.GetFeatureWithContext(c.Ctx, c.Client.NewGetFeatureOptions(c.IDs[0], c.IDs[1]))
	if err != nil {
		return nil, err
	}
	return parseFeatureValue(feature, c.Text(Value))
}

func parseFeatureValue(feature *appconfigurationv1.Feature, text string) (any, error) {
	if feature == nil || feature.Type == nil {
		return nil, errors.New("feature or feature type is missing in API response")
	}
	format := ""
	if feature.Format != nil {
		format = *feature.Format
	}
	return ParseValue(*feature.Type, format, text)
}
