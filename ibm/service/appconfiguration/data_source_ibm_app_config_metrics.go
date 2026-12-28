// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigMetrics returns the data source that lists the metrics.
func DataSourceIBMAppConfigMetrics() *schema.Resource {
	return NewListDataSource(metricResourcesName, "Array of metrics.", getMetricFields(Output), readMetrics,
		GetPageQuery(),
		map[string]*schema.Schema{
			Expand:  GetExpandSchema(),
			Include: GetIncludeValuesSchema(metricIncludeValues...),
			Sort:    GetSortValuesSchema(metricResourceName, metricSortValues...),
			Search:  GetSearchSchema("Name"),
		},
	)
}

func readMetrics(c *Call) (map[string]any, error) {
	options := c.Client.NewListMetricsOptions()
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	return ListAll(c, metricResourcesName, &options.Offset, func() (any, error) {
		page, _, err := c.Client.ListMetricsWithContext(c.Ctx, options)
		return page, err
	})
}
