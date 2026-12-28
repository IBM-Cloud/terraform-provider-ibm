// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigSnapshot returns the `ibm_app_config_snapshot` data source.
func DataSourceIBMAppConfigSnapshot() *schema.Resource {
	return NewDataSource("Snapshot", snapshotIdKeys, getSnapshotFields(Output), readSnapshot)
}

func readSnapshot(c *Call) (any, error) {
	result, _, err := c.Client.GetGitconfigWithContext(c.Ctx, c.Client.NewGetGitconfigOptions(c.IDs[0]))
	return result, err
}
