// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigMetric returns the data source of one metric.
func DataSourceIBMAppConfigMetric() *schema.Resource {
	return NewDataSource("Metric", metricIdKeys, getMetricFields(Output), readMetric,
		map[string]*schema.Schema{
			Include: GetIncludeValuesSchema(metricIncludeValues...),
		},
	)
}

func readMetric(c *Call) (any, error) {
	options := c.Client.NewGetMetricOptions(c.IDs[0])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.GetMetricWithContext(c.Ctx, options)
	return result, err
}
