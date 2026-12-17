// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigCollections returns the `ibm_app_config_collections` data source.
func DataSourceIBMAppConfigCollections() *schema.Resource {
	return NewListDataSource(collectionResourcesName, "Array of collections.", getCollectionFields(Output), readCollections,
		GetPageQuery(),
		map[string]*schema.Schema{
			Expand:     GetExpandSchema(),
			Sort:       GetSortValuesSchema(collectionResourceName),
			Tags:       GetOptionalTagsSchema(),
			Features:   GetFilterSchema("Filter collections by a list of features."),
			Properties: GetFilterSchema("Filter collections by a list of properties."),
			Include:    GetIncludeValuesSchema(collectionIncludeValues...),
			Search:     GetSearchSchema("Name OR Tag"),
		},
	)
}

func readCollections(c *Call) (map[string]any, error) {
	options := c.Client.NewListCollectionsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, collectionResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListCollectionsWithContext(c.Ctx, options)
		return page, err
	})
}
