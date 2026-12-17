// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	attributeName = "attribute_name"
	segmentID     = "segment_id"
	operator      = "operator"
	values        = "values"
)

const (
	segmentResourceName  = "segment"
	segmentResourcesName = "segments"
)

var operators = []string{
	"contains", "endsWith", "greaterThan", "greaterThanEquals", "is", "isNot",
	"lesserThan", "lesserThanEquals", "notContains", "notEndsWith", "notStartsWith", "startsWith",
}

var segmentIdKeys = []string{segmentID}

// getFields returns the fields of a segment, as the user writes them (Input) or as the API returns them (Output).
func getSegmentFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetIdentityFields(mode, segmentResourceName),
		GetAuditFields(segmentResourceName),
		map[string]*schema.Schema{
			segmentID: mode.RequiredForceNew(NewString(
				"Segment id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			Rules: mode.Required(NewList(
				"Rules that determine if an entity belongs to the segment during feature and property evaluation. "+
					"An entity belongs to the segment when it matches any of the rules.",
				map[string]*schema.Schema{
					attributeName: mode.Required(NewString("Attribute name.")),
					operator: mode.Required(NewEnum(
						"Operator to be used for the evaluation if the entity belongs to the segment.", operators...,
					)),
					values: mode.Required(NewStringList(
						"List of values. Entities matching any of the given values belong to the segment.",
					)),
				},
			)),
			Features:         GetAssociatedSchema("feature", FeatureID, segmentResourceName),
			Properties:       GetAssociatedSchema("property", PropertyID, segmentResourceName),
			WorkflowApproval: GetWorkflowApprovalSchema(),
		},
	)
}

// ResourceIBMAppConfigSegment returns the `ibm_app_config_segment` resource.
func ResourceIBMAppConfigSegment() *schema.Resource {
	return NewResource("Segment", segmentIdKeys, getSegmentFields(Input), Calls{
		Create: createSegment,
		Get:    getSegment,
		Update: updateSegment,
		Delete: deleteSegment,
	})
}

func createSegment(c *Call) (any, error) {
	// The rules are filled from the schema, like the other fields.
	options := c.Client.NewCreateSegmentOptions(c.Text(Name), c.IDs[0], nil)
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateSegmentWithContext(c.Ctx, options)
	return result, err
}

func getSegment(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.GetSegmentWithContext(c.Ctx, c.Client.NewGetSegmentOptions(c.IDs[0]))
}

func updateSegment(c *Call) (any, error) {
	options := c.Client.NewUpdateSegmentOptions(c.IDs[0])
	if err := c.Fill(ForUpdate, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdateSegmentWithContext(c.Ctx, options)
	return result, err
}

func deleteSegment(c *Call) (*core.DetailedResponse, error) {
	_, response, err := c.Client.DeleteSegmentWithContext(c.Ctx, c.Client.NewDeleteSegmentOptions(c.IDs[0]))
	return response, err
}
