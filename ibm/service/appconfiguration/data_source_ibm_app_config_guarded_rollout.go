// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"slices"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	conversions                 = "conversions"
	currentPhaseIndex           = "current_phase_index"
	difference                  = "difference"
	endTime                     = "end_time"
	estimate                    = "estimate"
	exposures                   = "exposures"
	extended                    = "extended"
	featureSnapshot             = "feature_snapshot"
	lastRegressionDetectedTime  = "last_regression_detected_time"
	lastRegressionDismissedTime = "last_regression_dismissed_time"
	lower                       = "lower"
	original                    = "original"
	phaseIndex                  = "phase_index"
	result                      = "result"
	startTime                   = "start_time"
	subStatus                   = "sub_status"
	target                      = "target"
	timestamp                   = "timestamp"
	upper                       = "upper"
)

var (
	rolloutKeys = []string{EnvironmentID, FeatureID, RolloutID}
	metricKeys  = append(slices.Clone(rolloutKeys), MetricID)
)

func text(description string) *schema.Schema { return AsComputed(NewString(description)) }

func number(description string) *schema.Schema { return AsComputed(NewInt(description)) }

// getGuardedRolloutMetricFields returns what a guarded rollout reports about a metric it monitors.
func getGuardedRolloutMetricFields() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		MetricID:     text("The unique identifier of the metric."),
		MetricName:   text("The display name of the metric."),
		Description:  text("A description of what the metric tracks."),
		EventKey:     text("The event key used to record metric data."),
		MetricType:   text("The type of metric."),
		Direction:    text("Whether a higher or lower metric value indicates improvement."),
		AutoRollback: AsComputed(NewBool("Whether a regression in this metric triggers an automatic rollback.")),
		Status: text(
			"The status of the metric: HEALTHY, INCONCLUSIVE_HEALTHY, INCONCLUSIVE_WORSE, INSUFFICIENT_DATA, NO_EVENTS or REGRESSED.",
		),
		subStatus: text(
			"The state behind the status: PAUSE_AUTO, PAUSE_CONTINUE, PAUSE_FINAL_STAGE, " +
				"PAUSE_SAMPLE_COLLECTION, PHASE_EXTEND or ROLLBACK.",
		),
		lastRegressionDetectedTime:  text("The time a regression was last detected for this metric."),
		lastRegressionDismissedTime: text("The time a regression was last dismissed for this metric."),
		LastEventReceivedTime:       text("The time the most recent event was received for this metric."),
	}
}

// getSummaryFields returns what the list reports for each guarded rollout.
func getSummaryFields() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		RolloutID: text("The unique identifier of the guarded rollout."),
		RuleID:    text("The rule associated with this guarded rollout. Not set if the rollout applies to the feature."),
		startTime: text("The date and time the guarded rollout was started."),
		endTime:   text("The date and time the guarded rollout completed. Not set while it is in progress."),
		Status: text(
			"The current status of the guarded rollout: COMPLETED, IN_PROGRESS, PAUSED, ROLLED_BACK or STOPPED.",
		),
	}
}

// getDetailFields returns what the API reports for one guarded rollout.
func getDetailFields() map[string]*schema.Schema {
	return Merge(getSummaryFields(), map[string]*schema.Schema{
		Description: text("A human-readable description of the rollout outcome."),
		Rule: AsComputed(NewObject(
			"The targeting rule that is rolled out.",
			GetOrderedRuleFields(Output, GetFeatureRuleFields(Output)),
		)),
		currentPhaseIndex: number("The index of the current or last active phase."),
		Phases: AsComputed(NewList("Ordered list of rollout phases.", map[string]*schema.Schema{
			phaseIndex:   number("Zero-based index of the phase."),
			Percentage:   number("The rollout percentage for this phase."),
			Duration:     number("The duration this phase runs before advancing. Not set for the final phase."),
			DurationType: text("The unit of the duration value: days, hours or minutes."),
			extended:     AsComputed(NewBool("Whether this phase has been extended beyond its original duration.")),
		})),
		featureSnapshot: AsComputed(NewObject(
			"Snapshot of the feature flag values at the time of the guarded rollout.",
			map[string]*schema.Schema{
				Collections:   GetCollectionsSchema(Output, "feature"),
				EnabledValue:  text("The value served when the feature flag is enabled."),
				DisabledValue: text("The value served when the feature flag is disabled."),
			},
		)),
		Metrics: AsComputed(NewList("Metrics monitored during the guarded rollout.", getGuardedRolloutMetricFields())),
	})
}

func guardedRolloutGetFeature() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		EnvironmentID: GetParentIDSchema("Environment Id."),
		FeatureID:     GetParentIDSchema("Feature Id."),
	}
}

// DataSourceIBMAppConfigGuardedRollout returns the data source of one guarded rollout.
func DataSourceIBMAppConfigGuardedRollout() *schema.Resource {
	return NewDataSource("Guarded rollout", rolloutKeys, getDetailFields(), readGuardedRollout, guardedRolloutGetFeature())
}

func readGuardedRollout(c *Call) (any, error) {
	options := c.Client.NewGetGuardedRolloutOptions(c.IDs[0], c.IDs[1], c.IDs[2])
	result, _, err := c.Client.GetGuardedRolloutWithContext(c.Ctx, options)
	return result, err
}
