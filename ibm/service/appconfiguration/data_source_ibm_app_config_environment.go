// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigEnvironment returns the `ibm_app_config_environment` data source.
func DataSourceIBMAppConfigEnvironment() *schema.Resource {
	return NewDataSource("Environment", environmentIdKeys, getEnvironmentFields(Output), readEnvironment,
		map[string]*schema.Schema{
			Expand:  GetExpandSchema(),
			Include: GetIncludeValuesSchema(environmentIncludeValues...),
		},
	)
}

func readEnvironment(c *Call) (any, error) {
	options := c.Client.NewGetEnvironmentOptions(c.IDs[0])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.GetEnvironmentWithContext(c.Ctx, options)
	return result, err
}
