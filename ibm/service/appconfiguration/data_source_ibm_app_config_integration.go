// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigIntegration returns the data source of one integration.
func DataSourceIBMAppConfigIntegration() *schema.Resource {
	return NewDataSource("Integration", integrationIdKeys, getIntegrationFields(Output), readIntegration)
}

func readIntegration(c *Call) (any, error) {
	result, _, err := c.Client.GetIntegrationWithContext(c.Ctx, c.Client.NewGetIntegrationOptions(c.IDs[0]))
	return result, err
}
