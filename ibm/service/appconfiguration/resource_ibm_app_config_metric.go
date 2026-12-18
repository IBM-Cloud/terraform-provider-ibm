// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	environmentName      = "environment_name"
	eventType            = "event_type"
	experimentId         = "experiment_id"
	experimentStatus     = "experiment_status"
	experiments          = "experiments"
	experimentsCount     = "experiments_count"
	featureName          = "feature_name"
	guardedRollouts      = "guarded_rollouts"
	guardedRolloutsCount = "guarded_rollouts_count"
	isFavorite           = "is_favorite"
	rolloutStatus        = "rollout_status"
)

const (
	metricResourceName  = "metric"
	metricResourcesName = "metrics"
)

var (
	eventTypes          = []string{"CLICK", "CUSTOM", "PAGE_VIEW"}
	metricTypes         = []string{"BINARY", "COUNT", "NUMERIC"}
	directions          = []string{"HIGHER", "LOWER"}
	metricIncludeValues = []string{"experiments", "guarded_rollouts"}
	metricSortValues    = []string{CreatedTime, MetricID, "metric_name", UpdatedTime}
)

var metricIdKeys = []string{MetricID}

// getFields returns the fields of a metric, as the user writes them (Input) or as the API returns them (Output).
// The favorite flag is not part of the metric itself, the API sets it with a separate call.
func getMetricFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetAuditFields(metricResourceName),
		map[string]*schema.Schema{
			MetricID: mode.RequiredForceNew(NewString(
				"Metric ID. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			MetricName: mode.Required(NewString(
				"Metric name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			Description: mode.Optional(NewString("Metric description.")),
			eventType:   mode.RequiredForceNew(NewEnum("The type of event.", eventTypes...)),
			MetricType:  mode.RequiredForceNew(NewEnum("The type of metric.", metricTypes...)),
			EventKey:    mode.Required(NewString("The event key used to record metric data.")),
			Direction: mode.Required(NewEnum(
				"Whether a higher or lower metric value indicates improvement.", directions...,
			)),
			isFavorite: mode.OptionalComputed(NewBool("Whether the metric is marked as favorite.")),
			LastEventReceivedTime: AsComputed(NewString(
				"The time the most recent event was received for this metric. Set only when an event was recorded.",
			)),
			experiments: AsComputed(NewList(
				"List of experiments that use this metric. Set only when `include` has `experiments`.",
				map[string]*schema.Schema{
					experimentId:     AsComputed(NewString("The unique identifier of the experiment.")),
					Name:             AsComputed(NewString("The name of the experiment.")),
					experimentStatus: AsComputed(NewString("The status of the experiment.")),
				},
			)),
			experimentsCount: AsComputed(NewInt("Total count of experiments that use this metric.")),
			guardedRollouts: AsComputed(NewList(
				"List of guarded rollouts that use this metric. Set only when `include` has `guarded_rollouts`.",
				map[string]*schema.Schema{
					RolloutID:       AsComputed(NewString("The unique identifier of the guarded rollout.")),
					rolloutStatus:   AsComputed(NewString("The current status of the guarded rollout.")),
					FeatureID:       AsComputed(NewString("The unique identifier of the feature flag.")),
					featureName:     AsComputed(NewString("The name of the feature flag.")),
					EnvironmentID:   AsComputed(NewString("The unique identifier of the environment.")),
					environmentName: AsComputed(NewString("The name of the environment.")),
				},
			)),
			guardedRolloutsCount: AsComputed(NewInt("Total count of guarded rollouts that use this metric.")),
		},
	)
}

// ResourceIBMAppConfigMetric returns the metric resource.
func ResourceIBMAppConfigMetric() *schema.Resource {
	return NewResource("Metric", metricIdKeys, getMetricFields(Input), Calls{
		Create: createMetric,
		Get:    getMetric,
		Update: updateMetric,
		Delete: deleteMetric,
	})
}

func createMetric(c *Call) (any, error) {
	options := c.Client.NewCreateMetricOptions(
		c.IDs[0], c.Text(MetricName), c.Text(MetricType),
		c.Text(eventType), c.Text(EventKey), c.Text(Direction),
	)
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateMetricWithContext(c.Ctx, options)
	if err != nil || !ForRead(c.Data, isFavorite) {
		return result, err
	}
	// The API creates a metric that is not a favorite, so the flag is set with its own call.
	return setFavorite(c)
}

func getMetric(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.GetMetricWithContext(c.Ctx, c.Client.NewGetMetricOptions(c.IDs[0]))
}

// updateMetric sends the changed fields, and the favorite flag with its own call.
func updateMetric(c *Call) (any, error) {
	if !c.Data.HasChange(isFavorite) || c.Data.HasChangesExcept(isFavorite) {
		options := c.Client.NewUpdateMetricOptions(c.IDs[0])
		if err := c.Fill(ForUpdate, options); err != nil {
			return nil, err
		}
		result, _, err := c.Client.UpdateMetricWithContext(c.Ctx, options)
		if err != nil || !c.Data.HasChange(isFavorite) {
			return result, err
		}
	}
	return setFavorite(c)
}

func deleteMetric(c *Call) (*core.DetailedResponse, error) {
	return c.Client.DeleteMetricWithContext(c.Ctx, c.Client.NewDeleteMetricOptions(c.IDs[0]))
}

func setFavorite(c *Call) (any, error) {
	options := c.Client.NewSetMetricFavoriteOptions(c.IDs[0], c.Data.Get(isFavorite).(bool))
	result, _, err := c.Client.SetMetricFavoriteWithContext(c.Ctx, options)
	return result, err
}
