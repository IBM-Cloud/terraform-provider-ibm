// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigSnapshots returns the `ibm_app_config_snapshots` data source.
func DataSourceIBMAppConfigSnapshots() *schema.Resource {
	return NewListDataSource(snapshotResourcesName, "Array of snapshots.", getSnapshotFields(Output), readSnapshots,
		GetPageQuery(),
		map[string]*schema.Schema{
			Sort:          GetSortValuesSchema("git config"),
			CollectionID:  AsOptional(NewString("Filters the response based on the specified collection_id.")),
			EnvironmentID: AsOptional(NewString("Filters the response based on the specified environment_id.")),
			Search:        GetSearchSchema("Name"),
		},
	)
}

func readSnapshots(c *Call) (map[string]any, error) {
	options := c.Client.NewListGitconfigsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, snapshotResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListGitconfigsWithContext(c.Ctx, options)
		return page, err
	})
}
