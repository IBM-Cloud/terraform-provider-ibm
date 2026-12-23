// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package secretsmanagerinstancemanagement_test

import (
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/secretsmanagerinstancemanagement"
	"github.com/stretchr/testify/assert"
)

func TestResourceIbmSmHsmDestinationHealthCheckSchema(t *testing.T) {
	res := secretsmanagerinstancemanagement.ResourceIbmSmHsmDestinationHealthCheck()
	assert.Nil(t, res.InternalValidate(nil, true))

	for _, name := range []string{"instance_id", "destination_id"} {
		assert.True(t, res.Schema[name].Required, name)
		assert.True(t, res.Schema[name].ForceNew, name)
	}
	for _, name := range []string{"health_state", "health_as_of"} {
		assert.True(t, res.Schema[name].Computed, name)
	}
}

func TestResourceIbmSmHsmDestinationHealthCheckIsRegistered(t *testing.T) {
	assert.Contains(t, acc.TestAccProvider.ResourcesMap, "ibm_sm_hsm_destination_health_check")
}
