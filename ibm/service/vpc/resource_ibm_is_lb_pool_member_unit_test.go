// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"encoding/json"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The schemas look up their validators when they are built. This runs before the
// provider package, if it is linked into the test binary, sets the full dictionary.
func init() {
	validate.SetValidatorDict(validate.ValidatorDict{ResourceValidatorDictionary: map[string]*validate.ResourceValidator{
		"ibm_is_lb_pool_member":  ResourceIBMISLBPoolMemberValidator(),
		"ibm_is_lb_pool_members": ResourceIBMISLBPoolMembersValidator(),
	}})
}

func TestLBPoolMemberSchema(t *testing.T) {
	assert.NoError(t, ResourceIBMISLBPoolMember().InternalValidate(nil, true))
}

func lbMemberPatchJSON(t *testing.T, changes lbPoolMemberChanges) map[string]interface{} {
	t.Helper()
	patch, err := buildMemberPatch(changes).AsPatch()
	require.NoError(t, err)
	body, err := json.Marshal(patch)
	require.NoError(t, err)
	result := map[string]interface{}{}
	require.NoError(t, json.Unmarshal(body, &result))
	return result
}

func TestBuildMemberPatch(t *testing.T) {
	// A port-only change must not send a weight, which would be 0 or a stale value.
	assert.Equal(t, map[string]interface{}{"port": 81.0}, lbMemberPatchJSON(t, lbPoolMemberChanges{Port: core.Int64Ptr(81)}))

	// A changed weight is sent, also the default or 0.
	assert.Equal(t, map[string]interface{}{"weight": 50.0}, lbMemberPatchJSON(t, lbPoolMemberChanges{Weight: core.Int64Ptr(50)}))
	assert.Equal(t, map[string]interface{}{"weight": 0.0}, lbMemberPatchJSON(t, lbPoolMemberChanges{Weight: core.Int64Ptr(0)}))

	// Without a change there is nothing to send.
	assert.Empty(t, lbMemberPatchJSON(t, lbPoolMemberChanges{}))

	// Only one target is sent: the address before the fqdn before the id.
	assert.Equal(t, map[string]interface{}{"target": map[string]interface{}{"address": "10.0.0.1"}},
		lbMemberPatchJSON(t, lbPoolMemberChanges{TargetAddress: core.StringPtr("10.0.0.1"), TargetFqdn: core.StringPtr("a.example.com"), TargetID: core.StringPtr("id")}))
	assert.Equal(t, map[string]interface{}{"target": map[string]interface{}{"fqdn": "a.example.com"}},
		lbMemberPatchJSON(t, lbPoolMemberChanges{TargetFqdn: core.StringPtr("a.example.com"), TargetID: core.StringPtr("id")}))
	assert.Equal(t, map[string]interface{}{"target": map[string]interface{}{"id": "id"}},
		lbMemberPatchJSON(t, lbPoolMemberChanges{TargetID: core.StringPtr("id")}))
}
