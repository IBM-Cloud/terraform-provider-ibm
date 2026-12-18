// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigProperties returns the `ibm_app_config_properties` data source.
func DataSourceIBMAppConfigProperties() *schema.Resource {
	return NewListDataSource(propertyResourcesName, "Array of properties.", getPropertyFields(Output), readProperties,
		propertyGetEnvironmentID(),
		GetPageQuery(),
		map[string]*schema.Schema{
			Expand:      GetExpandSchema(),
			Sort:        GetSortValuesSchema(propertyResourceName),
			Tags:        GetOptionalTagsSchema(),
			Collections: GetFilterSchema("Filter properties by a list of collections."),
			Segments:    GetFilterSchema("Filter properties by a list of segments."),
			Include:     GetIncludeValuesSchema(propertyIncludeValues...),
			Search:      GetSearchSchema("Name OR Tag"),
		},
	)
}

func readProperties(c *Call) (map[string]any, error) {
	options := c.Client.NewListPropertiesOptions(c.Text(EnvironmentID))
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, propertyResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListPropertiesWithContext(c.Ctx, options)
		return page, err
	})
}
