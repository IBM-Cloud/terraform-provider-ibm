// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const ruleResourcesName = SegmentRules

// DataSourceIBMAppConfigFeatureRules returns the data source that lists the rules of a feature.
func DataSourceIBMAppConfigFeatureRules() *schema.Resource {
	return NewListDataSource(ruleResourcesName, "Array of rules of the feature.", getRuleFields(Output), readRules,
		getParents(),
	)
}

func readRules(c *Call) (map[string]any, error) {
	return ListAll(c, ruleResourcesName, nil, func() (any, error) {
		page, _, err := c.Client.ListFeatureRulesWithContext(c.Ctx, c.Client.NewListFeatureRulesOptions(
			c.Text(EnvironmentID), c.Text(FeatureID),
		))
		return page, err
	})
}
