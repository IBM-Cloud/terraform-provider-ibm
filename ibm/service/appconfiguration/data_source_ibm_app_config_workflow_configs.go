// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigWorkflowConfigs returns the data source that lists the workflow configs.
func DataSourceIBMAppConfigWorkflowConfigs() *schema.Resource {
	return NewListDataSource(workflowResourcesName, "Array of workflow configs.", getWorkflowFields(Output), readWorkflowConfigs,
		GetPageQuery(),
		map[string]*schema.Schema{
			Sort:   GetSortValuesSchema(workflowResourceName, workflowSortValues...),
			Search: GetSearchSchema("Name"),
		},
	)
}

func readWorkflowConfigs(c *Call) (map[string]any, error) {
	options := c.Client.NewListWorkflowConfigsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	fields, err := ListAll(c, workflowResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListWorkflowConfigsWithContext(c.Ctx, options)
		return page, err
	})
	if err != nil {
		return nil, err
	}
	items, _ := fields[workflowResourcesName].([]any)
	for _, item := range items {
		renameKey(item.(map[string]any))
	}
	return fields, nil
}
