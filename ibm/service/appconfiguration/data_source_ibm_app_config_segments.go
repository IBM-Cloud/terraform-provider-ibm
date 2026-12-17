// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigSegments returns the `ibm_app_config_segments` data source.
func DataSourceIBMAppConfigSegments() *schema.Resource {
	return NewListDataSource(segmentResourcesName, "Array of segments.", getSegmentFields(Output), readSegments,
		GetPageQuery(),
		map[string]*schema.Schema{
			Expand:  GetExpandSchema(),
			Sort:    GetSortValuesSchema(segmentResourceName),
			Tags:    GetOptionalTagsSchema(),
			Include: GetIncludeValuesSchema(Rules, WorkflowApproval),
			Search:  GetSearchSchema("Name OR Tag"),
		},
	)
}

func readSegments(c *Call) (map[string]any, error) {
	options := c.Client.NewListSegmentsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, segmentResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListSegmentsWithContext(c.Ctx, options)
		return page, err
	})
}
