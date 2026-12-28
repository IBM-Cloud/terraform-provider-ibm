// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigFeatures returns the `ibm_app_config_features` data source.
func DataSourceIBMAppConfigFeatures() *schema.Resource {
	return NewListDataSource(featureResourcesName, "Array of features.", getFeatureFields(Output), readFeatures,
		featureGetEnvironmentID(),
		GetPageQuery(),
		map[string]*schema.Schema{
			Expand:      GetExpandSchema(),
			Sort:        GetSortValuesSchema(featureResourceName),
			Tags:        GetOptionalTagsSchema(),
			Collections: GetFilterSchema("Filter features by a list of collections."),
			Segments:    GetFilterSchema("Filter features by a list of segments."),
			Include:     GetIncludeValuesSchema(featureIncludeValues...),
			Search:      GetSearchSchema("Name OR Tag"),
		},
	)
}

func readFeatures(c *Call) (map[string]any, error) {
	options := c.Client.NewListFeaturesOptions(c.Text(EnvironmentID))
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, featureResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListFeaturesWithContext(c.Ctx, options)
		return page, err
	})
}
