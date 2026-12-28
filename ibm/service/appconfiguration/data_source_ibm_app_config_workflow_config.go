// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigWorkflowConfig returns the data source of one workflow config.
func DataSourceIBMAppConfigWorkflowConfig() *schema.Resource {
	return NewDataSource("Workflow config", workflowIdKeys, getWorkflowFields(Output), readWorkflowConfig)
}

func readWorkflowConfig(c *Call) (any, error) {
	result, _, err := c.Client.GetWorkflowConfigWithContext(c.Ctx, c.Client.NewGetWorkflowConfigOptions(c.IDs[0]))
	if err != nil {
		return nil, err
	}
	return renameProvider(result)
}
