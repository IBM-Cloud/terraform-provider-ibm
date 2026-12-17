// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigEnvironments returns the `ibm_app_config_environments` data source.
func DataSourceIBMAppConfigEnvironments() *schema.Resource {
	return NewListDataSource(environmentResourcesName, "Array of environments.", getEnvironmentFields(Output), readEnvironments,
		GetPageQuery(),
		map[string]*schema.Schema{
			Expand:  GetExpandSchema(),
			Sort:    GetSortValuesSchema(environmentResourceName),
			Tags:    GetOptionalTagsSchema(),
			Include: GetIncludeValuesSchema(environmentIncludeValues...),
			Search:  GetSearchSchema("Name OR Tag"),
		},
	)
}

func readEnvironments(c *Call) (map[string]any, error) {
	options := c.Client.NewListEnvironmentsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, environmentResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListEnvironmentsWithContext(c.Ctx, options)
		return page, err
	})
}
