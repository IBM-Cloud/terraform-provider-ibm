// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"testing"
)

func TestGuardedRolloutSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "guarded rollout", DataSourceIBMAppConfigGuardedRollout())
	ValidateDataSource(t, "guarded rollouts", DataSourceIBMAppConfigGuardedRollouts())
	ValidateDataSource(t, "guarded rollout metric", DataSourceIBMAppConfigGuardedRolloutMetric())
}
