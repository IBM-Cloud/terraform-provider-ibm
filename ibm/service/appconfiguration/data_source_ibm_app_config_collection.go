// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigCollection returns the `ibm_app_config_collection` data source.
func DataSourceIBMAppConfigCollection() *schema.Resource {
	return NewDataSource("Collection", collectionIdKeys, getCollectionFields(Output), readCollection,
		map[string]*schema.Schema{
			Expand:  GetExpandSchema(),
			Include: GetIncludeValuesSchema(collectionIncludeValues...),
		},
	)
}

func readCollection(c *Call) (any, error) {
	options := c.Client.NewGetCollectionOptions(c.IDs[0])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.GetCollectionWithContext(c.Ctx, options)
	return result, err
}
