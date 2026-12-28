// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigProperty returns the `ibm_app_config_property` data source.
func DataSourceIBMAppConfigProperty() *schema.Resource {
	return NewDataSource("Property", propertyIdKeys, getPropertyFields(Output), readProperty,
		propertyGetEnvironmentID(),
		map[string]*schema.Schema{
			Include: GetIncludeValuesSchema(propertyIncludeValues...),
		},
	)
}

func readProperty(c *Call) (any, error) {
	options := c.Client.NewGetPropertyOptions(c.IDs[0], c.IDs[1])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.GetPropertyWithContext(c.Ctx, options)
	return result, err
}
