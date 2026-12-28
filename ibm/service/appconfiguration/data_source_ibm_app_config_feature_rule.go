// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigFeatureRule returns the data source of one rule of a feature.
func DataSourceIBMAppConfigFeatureRule() *schema.Resource {
	return NewDataSource("Rule", ruleIdKeys, getRuleFields(Output), readRule, getParents())
}

func readRule(c *Call) (any, error) {
	result, _, err := c.Client.GetFeatureRuleWithContext(c.Ctx, c.Client.NewGetFeatureRuleOptions(c.IDs[0], c.IDs[1], c.IDs[2]))
	return result, err
}
