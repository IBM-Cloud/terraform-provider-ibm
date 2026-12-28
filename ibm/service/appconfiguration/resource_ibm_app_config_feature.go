// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	rolloutRule  = "rollout_rule"
	segmentCount = "segment_count"
)

const (
	featureResourceName  = "feature"
	featureResourcesName = "features"
)

var featureIncludeValues = []string{Collections, Rules, WorkflowApproval}

var featureIdKeys = []string{EnvironmentID, FeatureID}

// textFields are written as text by the user, and sent as the value their type and format describe.
var featureTextFields = []string{EnabledValue, DisabledValue, SegmentRules}

// getRolloutRule returns the rule that is currently under a progressive rollout.
func getRolloutRule() *schema.Schema {
	return AsComputed(NewObject(
		"The rule of the feature flag that is currently under a progressive rollout. Only one rule can be under rollout at a time.",
		map[string]*schema.Schema{
			Type:   AsComputed(NewString("The rollout strategy type.")),
			RuleID: AsComputed(NewString("The identifier of the rule that is under rollout.")),
		},
	))
}

// getFields returns the fields of a feature flag, as the user writes them (Input) or as the API returns them (Output).
func getFeatureFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetIdentityFields(mode, featureResourceName),
		GetAuditFields(featureResourceName),
		GetRolloutFields(mode),
		map[string]*schema.Schema{
			FeatureID: mode.RequiredForceNew(NewString(
				"Feature id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			Type:   mode.RequiredForceNew(NewEnum("Type of the feature.", "BOOLEAN", "STRING", "NUMERIC")),
			Format: mode.OptionalForceNew(GetFormatSchema(featureResourceName)),
			EnabledValue: mode.Required(NewValue(
				"Value of the feature when it is enabled. The value must match the `type` and `format` attributes.",
			)),
			DisabledValue: mode.Required(NewValue(
				"Value of the feature when it is disabled. The value must match the `type` and `format` attributes.",
			)),
			Enabled:      mode.OptionalComputed(NewBool("The state of the feature flag.")),
			SegmentRules: GetSegmentRulesSchema(mode, featureResourceName, GetFeatureRuleFields(mode)),
			SegmentExists: AsComputed(NewBool(
				"Denotes if the targeting rules are specified for the feature flag.",
			)),
			segmentCount: AsComputed(NewInt(
				"The number of targeting rules configured for the feature flag.",
			)),
			rolloutRule: getRolloutRule(),
			Collections: GetCollectionsSchema(mode, featureResourceName),
			EvaluationTime: AsComputed(NewString(
				"The last occurrence of the feature flag value evaluation.",
			)),
			WorkflowApproval: GetWorkflowApprovalSchema(),
		},
	)
}

func featureGetEnvironmentID() map[string]*schema.Schema {
	return map[string]*schema.Schema{EnvironmentID: GetParentIDSchema("Environment Id.")}
}

// ResourceIBMAppConfigFeature returns the `ibm_app_config_feature` resource. Its id is `<guid>/<environment_id>/<feature_id>`.
func ResourceIBMAppConfigFeature() *schema.Resource {
	return NewResource("Feature", featureIdKeys, getFeatureFields(Input), Calls{
		Create: createFeature,
		Get:    featureGetFeature,
		Update: updateFeature,
		Delete: deleteFeature,
	}, featureGetEnvironmentID())
}

// createFeature creates a feature. The API creates it in every environment of the instance, so when
// it exists already, its type and format must match the configuration, and the fields the user wrote
// are checked and applied to it as an update.
func createFeature(c *Call) (any, error) {
	existing, response, err := c.Client.GetFeatureWithContext(c.Ctx, c.Client.NewGetFeatureOptions(c.IDs[0], c.IDs[1]))
	if err == nil {
		if err := CheckExisting(c, "feature", existing.Type, existing.Format); err != nil {
			return nil, err
		}
		return saveFeature(c, ForRead)
	}
	if !IsNotFound(response) {
		return nil, err
	}

	typ, format := c.Text(Type), c.Text(Format)
	enabled, err := ParseValue(typ, format, c.Text(EnabledValue))
	if err != nil {
		return nil, err
	}
	disabled, err := ParseValue(typ, format, c.Text(DisabledValue))
	if err != nil {
		return nil, err
	}
	options := c.Client.NewCreateFeatureOptions(c.IDs[0], c.Text(Name), c.IDs[1], typ, enabled, disabled)
	if err := c.Fill(Skip(ForRead, featureTextFields...), options); err != nil {
		return nil, err
	}
	if err := DecodeRules(c, ForRead, SegmentRules, typ, format, &options.SegmentRules); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateFeatureWithContext(c.Ctx, options)
	return result, err
}

func featureGetFeature(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.GetFeatureWithContext(c.Ctx, c.Client.NewGetFeatureOptions(c.IDs[0], c.IDs[1]))
}

func updateFeature(c *Call) (any, error) {
	return saveFeature(c, ForUpdate)
}

func deleteFeature(c *Call) (*core.DetailedResponse, error) {
	_, response, err := c.Client.DeleteFeatureWithContext(c.Ctx, c.Client.NewDeleteFeatureOptions(c.IDs[0], c.IDs[1]))
	return response, err
}

// saveFeature updates the fields that the guard accepts.
func saveFeature(c *Call, guard Guard) (any, error) {
	options := c.Client.NewUpdateFeatureOptions(c.IDs[0], c.IDs[1])
	if err := c.Fill(Skip(guard, featureTextFields...), options); err != nil {
		return nil, err
	}
	typ, format := c.Text(Type), c.Text(Format)
	for key, target := range map[string]*any{EnabledValue: &options.EnabledValue, DisabledValue: &options.DisabledValue} {
		if !guard(c.Data, key) {
			continue
		}
		value, err := ParseValue(typ, format, c.Text(key))
		if err != nil {
			return nil, err
		}
		*target = value
	}
	if err := DecodeRules(c, guard, SegmentRules, typ, format, &options.SegmentRules); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdateFeatureWithContext(c.Ctx, options)
	return result, err
}
