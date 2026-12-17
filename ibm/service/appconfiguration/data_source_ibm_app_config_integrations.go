// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigIntegrations returns the `ibm_app_config_integrations` data source.
func DataSourceIBMAppConfigIntegrations() *schema.Resource {
	return NewListDataSource(integrationResourcesName, "Array of integrations.", getIntegrationFields(Output), readIntegrations,
		GetPageQuery(),
		map[string]*schema.Schema{Expand: GetExpandSchema()},
	)
}

func readIntegrations(c *Call) (map[string]any, error) {
	options := c.Client.NewListIntegrationsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, integrationResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListIntegrationsWithContext(c.Ctx, options)
		return page, err
	})
}
