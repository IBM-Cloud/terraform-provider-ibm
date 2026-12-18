// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigFeature returns the `ibm_app_config_feature` data source.
func DataSourceIBMAppConfigFeature() *schema.Resource {
	return NewDataSource("Feature", featureIdKeys, getFeatureFields(Output), readFeature,
		featureGetEnvironmentID(),
		map[string]*schema.Schema{
			Include: GetIncludeValuesSchema(featureIncludeValues...),
		},
	)
}

func readFeature(c *Call) (any, error) {
	options := c.Client.NewGetFeatureOptions(c.IDs[0], c.IDs[1])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.GetFeatureWithContext(c.Ctx, options)
	return result, err
}
