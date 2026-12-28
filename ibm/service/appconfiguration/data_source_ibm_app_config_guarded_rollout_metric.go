// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func float(description string) *schema.Schema {
	return AsComputed(&schema.Schema{Type: schema.TypeFloat, Description: description})
}

// getEstimate returns the statistics of one variant of a metric: the original, the target or their difference.
func getEstimate(description string) *schema.Schema {
	return AsComputed(NewObject(description, map[string]*schema.Schema{
		estimate:    float("The point estimate."),
		lower:       float("The lower bound of the confidence interval."),
		upper:       float("The upper bound of the confidence interval."),
		exposures:   number("The number of exposures recorded. Set on original and target only."),
		conversions: number("The number of conversions recorded. Set on original and target only."),
	}))
}

// getMetricResultFields returns the statistics that one metric collected during a guarded rollout.
func getMetricResultFields() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		RolloutID: text("The unique identifier of the guarded rollout."),
		MetricID:  text("The unique identifier of the metric."),
		Status:    text("The status of the guarded rollout metric."),
		subStatus: text("The state behind the status."),
		result: AsComputed(NewList("Time-series statistical results for this metric.", map[string]*schema.Schema{
			timestamp:  text("The time at which this result was computed."),
			difference: getEstimate("Statistics of the difference between the target and the original."),
			original:   getEstimate("Statistics of the original variant."),
			target:     getEstimate("Statistics of the target variant."),
		})),
	}
}

// DataSourceIBMAppConfigGuardedRolloutMetric returns the schema of the data source of the statistics that
// one metric collected during a guarded rollout.
func DataSourceIBMAppConfigGuardedRolloutMetric() *schema.Resource {
	return NewDataSource("Guarded rollout metric", metricKeys, getMetricResultFields(), readGuardedRolloutMetric, guardedRolloutGetFeature())
}

func readGuardedRolloutMetric(c *Call) (any, error) {
	options := c.Client.NewGetGuardedRolloutMetricOptions(c.IDs[0], c.IDs[1], c.IDs[2], c.IDs[3])
	result, _, err := c.Client.GetGuardedRolloutMetricWithContext(c.Ctx, options)
	return result, err
}
