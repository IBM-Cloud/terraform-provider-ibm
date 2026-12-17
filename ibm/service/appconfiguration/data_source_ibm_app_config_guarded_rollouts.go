// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const guardedRolloutResourcesName = "guarded_rollouts"

// DataSourceIBMAppConfigGuardedRollouts returns the data source that lists the guarded rollouts of a feature.
func DataSourceIBMAppConfigGuardedRollouts() *schema.Resource {
	return NewListDataSource(guardedRolloutResourcesName, "Array of guarded rollouts.", getSummaryFields(), readGuardedRollouts,
		guardedRolloutGetFeature(),
		GetPageQuery(),
	)
}

func readGuardedRollouts(c *Call) (map[string]any, error) {
	options := c.Client.NewListGuardedRolloutsOptions(c.Text(EnvironmentID), c.Text(FeatureID))
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, guardedRolloutResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListGuardedRolloutsWithContext(c.Ctx, options)
		return page, err
	})
}
