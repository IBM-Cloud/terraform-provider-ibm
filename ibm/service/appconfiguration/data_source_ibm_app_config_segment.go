// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigSegment returns the `ibm_app_config_segment` data source.
func DataSourceIBMAppConfigSegment() *schema.Resource {
	return NewDataSource("Segment", segmentIdKeys, getSegmentFields(Output), readSegment,
		map[string]*schema.Schema{
			Include: GetIncludeValuesSchema(Features, Properties, WorkflowApproval),
		},
	)
}

func readSegment(c *Call) (any, error) {
	options := c.Client.NewGetSegmentOptions(c.IDs[0])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.GetSegmentWithContext(c.Ctx, options)
	return result, err
}
