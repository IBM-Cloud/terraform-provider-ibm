// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLBPoolMembersSchema(t *testing.T) {
	assert.NoError(t, ResourceIBMISLBPoolMembers().InternalValidate(nil, true))
}

func TestLBPoolMembersUnchanged(t *testing.T) {
	live := func(items ...string) []vpcv1.LoadBalancerPoolMember {
		members := []vpcv1.LoadBalancerPoolMember{}
		for _, item := range items {
			var id, address string
			var port, weight int64
			_, err := fmt.Sscanf(item, "%s %s %d %d", &id, &address, &port, &weight)
			require.NoError(t, err)
			member := vpcv1.LoadBalancerPoolMember{ID: &id, Port: &port, Weight: &weight, Target: &vpcv1.LoadBalancerPoolMemberTarget{Address: &address}}
			if weight < 0 { // the API returned no weight
				member.Weight = nil
			}
			members = append(members, member)
		}
		return members
	}
	spec := func(address string, port, weight int64) lbPoolMemberSpec {
		return lbPoolMemberSpec{Port: port, Weight: weight, Target: lbPoolMemberTarget{Address: address}}
	}
	tests := []struct {
		name    string
		desired []lbPoolMemberSpec
		live    []vpcv1.LoadBalancerPoolMember
		want    bool
	}{
		{"nothing", nil, nil, true},
		{"unchanged", []lbPoolMemberSpec{spec("a", 80, 50), spec("b", 80, 20)}, live("m1 b 80 20", "m2 a 80 50"), true},
		{"weight back to 50", []lbPoolMemberSpec{spec("a", 80, 50)}, live("m1 a 80 10"), false},
		{"weight", []lbPoolMemberSpec{spec("a", 80, 10)}, live("m1 a 80 50"), false},
		{"no weight returned", []lbPoolMemberSpec{spec("a", 80, 50)}, live("m1 a 80 -1"), true},
		{"port", []lbPoolMemberSpec{spec("a", 81, 50)}, live("m1 a 80 50"), false},
		{"target", []lbPoolMemberSpec{spec("b", 80, 50)}, live("m1 a 80 50"), false},
		{"added", []lbPoolMemberSpec{spec("a", 80, 50), spec("b", 80, 50)}, live("m1 a 80 50"), false},
		{"removed", []lbPoolMemberSpec{spec("a", 80, 50)}, live("m1 a 80 50", "m2 b 80 50"), false},
		{"all removed", nil, live("m1 a 80 50"), false},
		{"first added", []lbPoolMemberSpec{spec("a", 80, 50)}, nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unchanged, err := lbPoolMembersUnchanged(tc.desired, tc.live)
			require.NoError(t, err)
			assert.Equal(t, tc.want, unchanged)
		})
	}
}

func TestLBPoolMembersConfigValidation(t *testing.T) {
	str, num := cty.StringVal, cty.NumberIntVal
	none, unknown := cty.NullVal(cty.String), cty.UnknownVal(cty.String)
	member := func(port, id, address, fqdn cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"port": port, "target_id": id, "target_address": address, "target_fqdn": fqdn})
	}
	tests := []struct {
		name    string
		members []cty.Value
		err     string
	}{
		{"valid", []cty.Value{member(num(80), str("a"), none, none), member(num(81), str("a"), none, none)}, ""},
		{"no target", []cty.Value{member(num(80), none, none, none)}, "exactly one"},
		{"two targets", []cty.Value{member(num(80), str("a"), str("10.0.0.1"), none)}, "exactly one"},
		{"unknown target", []cty.Value{member(num(80), unknown, none, none)}, ""},
		{"duplicate", []cty.Value{member(num(80), none, none, str("a.b.")), member(num(80), none, none, str("A.b"))}, "same target"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateLBPoolMembersConfig(cty.ObjectVal(map[string]cty.Value{
				"members":     cty.SetVal(tc.members),
				"allow_empty": cty.NullVal(cty.Bool),
			}))
			if tc.err == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tc.err)
			}
		})
	}
}

func TestLBPoolMembersEmptyNeedsAllowEmpty(t *testing.T) {
	empty := cty.SetValEmpty(cty.EmptyObject)
	tests := []struct {
		name       string
		members    cty.Value
		allowEmpty cty.Value
		err        bool
	}{
		{"not set", empty, cty.NullVal(cty.Bool), true},
		{"false", empty, cty.False, true},
		{"true", empty, cty.True, false},
		{"no blocks and not set", cty.NullVal(cty.Set(cty.EmptyObject)), cty.NullVal(cty.Bool), true},
		{"members not known yet", cty.UnknownVal(cty.Set(cty.EmptyObject)), cty.NullVal(cty.Bool), false},
		{"allow_empty not known yet", empty, cty.UnknownVal(cty.Bool), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateLBPoolMembersConfig(cty.ObjectVal(map[string]cty.Value{"members": tc.members, "allow_empty": tc.allowEmpty}))
			if tc.err {
				assert.ErrorContains(t, err, "allow_empty = true")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestLBPoolMemberSpecKey(t *testing.T) {
	spec := func(port int64, target lbPoolMemberTarget) lbPoolMemberSpec {
		return lbPoolMemberSpec{Port: port, Target: target}
	}
	// The same target in another spelling is the same member.
	assert.Equal(t, spec(80, lbPoolMemberTarget{Fqdn: "A.example.com."}).key(), spec(80, lbPoolMemberTarget{Fqdn: "a.example.com"}).key())
	// Another port, or another kind of target, is another member.
	assert.NotEqual(t, spec(80, lbPoolMemberTarget{ID: "a"}).key(), spec(81, lbPoolMemberTarget{ID: "a"}).key())
	assert.NotEqual(t, spec(80, lbPoolMemberTarget{ID: "a"}).key(), spec(80, lbPoolMemberTarget{Address: "a"}).key())
}

func TestFlattenLBPoolMembers(t *testing.T) {
	member := func(id string, port int64, weight *int64, target *vpcv1.LoadBalancerPoolMemberTarget) vpcv1.LoadBalancerPoolMember {
		return vpcv1.LoadBalancerPoolMember{
			ID: core.StringPtr(id), Port: core.Int64Ptr(port), Weight: weight, Target: target,
			Health: core.StringPtr("ok"), ProvisioningStatus: core.StringPtr("active"),
		}
	}
	address := func(address string) *vpcv1.LoadBalancerPoolMemberTarget {
		return &vpcv1.LoadBalancerPoolMemberTarget{Address: core.StringPtr(address)}
	}
	reservedIP := &vpcv1.LoadBalancerPoolMemberTarget{ID: core.StringPtr("rip1"), Address: core.StringPtr("10.0.0.9")}
	field := func(items []interface{}, index int, name string) interface{} {
		return items[index].(map[string]interface{})[name]
	}

	t.Run("no weight returned is the default weight", func(t *testing.T) {
		// The API does not return the weight of a private path load balancer with
		// the round_robin algorithm: the state must not keep a configured weight.
		members, details, err := flattenLBPoolMembers([]vpcv1.LoadBalancerPoolMember{member("m1", 80, nil, address("10.0.0.1"))},
			[]lbPoolMemberSpec{{Port: 80, Weight: 30, Target: lbPoolMemberTarget{Address: "10.0.0.1"}}})
		require.NoError(t, err)
		assert.Equal(t, 50, field(members, 0, "weight"))
		assert.Equal(t, 0, field(details, 0, "weight"), "member_details shows what the API returned")
	})

	t.Run("a weight that is returned is kept", func(t *testing.T) {
		members, details, err := flattenLBPoolMembers([]vpcv1.LoadBalancerPoolMember{member("m1", 80, core.Int64Ptr(30), address("10.0.0.1"))}, nil)
		require.NoError(t, err)
		assert.Equal(t, 30, field(members, 0, "weight"))
		assert.Equal(t, 30, field(details, 0, "weight"))
	})

	t.Run("a reserved IP keeps the configured form", func(t *testing.T) {
		live := []vpcv1.LoadBalancerPoolMember{member("m1", 80, core.Int64Ptr(50), reservedIP)}
		byAddress, _, err := flattenLBPoolMembers(live, []lbPoolMemberSpec{{Port: 80, Weight: 50, Target: lbPoolMemberTarget{Address: "10.0.0.9"}}})
		require.NoError(t, err)
		assert.Equal(t, "10.0.0.9", field(byAddress, 0, "target_address"))
		assert.Equal(t, "", field(byAddress, 0, "target_id"))

		byID, _, err := flattenLBPoolMembers(live, []lbPoolMemberSpec{{Port: 80, Weight: 50, Target: lbPoolMemberTarget{ID: "rip1"}}})
		require.NoError(t, err)
		assert.Equal(t, "rip1", field(byID, 0, "target_id"))
		assert.Equal(t, "", field(byID, 0, "target_address"))

		// Imported: nothing is configured, so the id is stored.
		imported, details, err := flattenLBPoolMembers(live, nil)
		require.NoError(t, err)
		assert.Equal(t, "rip1", field(imported, 0, "target_id"))
		assert.Equal(t, "", field(imported, 0, "target_address"))
		assert.Equal(t, "10.0.0.9", field(details, 0, "target_address"), "member_details shows both")
		assert.Equal(t, "rip1", field(details, 0, "target_id"))
	})

	t.Run("ordered by id", func(t *testing.T) {
		_, details, err := flattenLBPoolMembers([]vpcv1.LoadBalancerPoolMember{
			member("m2", 80, nil, address("10.0.0.2")), member("m1", 80, nil, address("10.0.0.1")),
		}, nil)
		require.NoError(t, err)
		assert.Equal(t, "m1", field(details, 0, "id"))
		assert.Equal(t, "m2", field(details, 1, "id"))
	})

	t.Run("an unexpected target type is an error", func(t *testing.T) {
		_, _, err := flattenLBPoolMembers([]vpcv1.LoadBalancerPoolMember{{ID: core.StringPtr("m1")}}, nil)
		assert.ErrorContains(t, err, "m1")
	})
}

func TestBuildReplaceMembers(t *testing.T) {
	address := lbPoolMemberTarget{Address: "10.0.0.1"}

	body := func(specs []lbPoolMemberSpec) string {
		out, err := json.Marshal(buildReplaceMembers(specs))
		require.NoError(t, err)
		return string(out)
	}

	// The default weight is sent too: the API keeps the old weight of a member
	// that is sent without one.
	assert.JSONEq(t, `[{"port":80,"weight":50,"target":{"address":"10.0.0.1"}}]`,
		body([]lbPoolMemberSpec{{Port: 80, Weight: 50, Target: address}}))
	assert.JSONEq(t, `[{"port":80,"weight":20,"target":{"address":"10.0.0.1"}}]`,
		body([]lbPoolMemberSpec{{Port: 80, Weight: 20, Target: address}}))
	assert.JSONEq(t, `[{"port":80,"weight":0,"target":{"id":"i1"}},{"port":81,"weight":50,"target":{"fqdn":"a.example.com"}}]`,
		body([]lbPoolMemberSpec{
			{Port: 80, Weight: 0, Target: lbPoolMemberTarget{ID: "i1"}},
			{Port: 81, Weight: 50, Target: lbPoolMemberTarget{Fqdn: "a.example.com"}},
		}))

	// An empty list must be an empty slice, not nil: the SDK rejects nil.
	for _, specs := range [][]lbPoolMemberSpec{nil, {}} {
		members := buildReplaceMembers(specs)
		assert.NotNil(t, members)
		assert.Empty(t, members)
		assert.Equal(t, "[]", body(specs))
	}
}

func TestCheckMembersAfterUpdate(t *testing.T) {
	active, failed := vpcv1.LoadBalancerPoolMemberProvisioningStatusActiveConst, vpcv1.LoadBalancerPoolMemberProvisioningStatusFailedConst

	t.Run("all members as requested", func(t *testing.T) {
		after := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active), lbTestMember("m2", active)}
		assert.NoError(t, checkMembersAfterUpdate("p1", nil, after, 2))
		assert.NoError(t, checkMembersAfterUpdate("p1", after, nil, 0), "all members removed")
	})

	t.Run("a member that should be gone is left behind", func(t *testing.T) {
		before := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active), lbTestMember("m2", active)}
		after := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active), lbTestMember("m2", failed)}
		err := checkMembersAfterUpdate("p1", before, after, 1)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "m2")
		assert.Contains(t, err.Error(), "2 member(s)")
	})

	t.Run("fewer members than requested", func(t *testing.T) {
		assert.Error(t, checkMembersAfterUpdate("p1", nil, []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active)}, 2))
	})

	t.Run("a member that is newly failed", func(t *testing.T) {
		before := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active)}
		after := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", failed)}
		assert.ErrorContains(t, checkMembersAfterUpdate("p1", before, after, 1), "m1")
	})

	t.Run("a member that had already failed is not an error", func(t *testing.T) {
		before := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", failed), lbTestMember("m2", active)}
		after := []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", failed), lbTestMember("m2", active)}
		assert.NoError(t, checkMembersAfterUpdate("p1", before, after, 2))
	})
}

func TestValidateWeights(t *testing.T) {
	round := vpcv1.LoadBalancerPoolAlgorithmRoundRobinConst
	weighted := vpcv1.LoadBalancerPoolAlgorithmWeightedRoundRobinConst
	forwarding := vpcv1.LoadBalancerPoolAlgorithmWeightedForwardingConst
	specs := func(weights ...int64) []lbPoolMemberSpec {
		out := []lbPoolMemberSpec{}
		for i, weight := range weights {
			out = append(out, lbPoolMemberSpec{Port: int64(80 + i), Weight: weight, Target: lbPoolMemberTarget{ID: "i1"}})
		}
		return out
	}

	// The private path load balancer does not return a weight that its algorithm ignores.
	assert.ErrorContains(t, validateWeights("lb1", true, round, specs(30)), "lb1")
	assert.ErrorContains(t, validateWeights("lb1", true, round, specs(50, 30)), "private path")
	assert.NoError(t, validateWeights("lb1", true, round, specs(50)))
	assert.NoError(t, validateWeights("lb1", true, round, nil))

	assert.NoError(t, validateWeights("lb1", true, weighted, specs(30)))
	assert.NoError(t, validateWeights("lb1", true, forwarding, specs(30)))

	assert.NoError(t, validateWeights("lb1", false, round, specs(30)))
}

func TestLBPoolWeightMayBeHidden(t *testing.T) {
	// The load balancer is read only if this is true.
	specs := func(weight int64) []lbPoolMemberSpec { return []lbPoolMemberSpec{{Port: 80, Weight: weight}} }
	assert.True(t, lbPoolWeightMayBeHidden(vpcv1.LoadBalancerPoolAlgorithmRoundRobinConst, specs(30)))
	assert.False(t, lbPoolWeightMayBeHidden(vpcv1.LoadBalancerPoolAlgorithmRoundRobinConst, specs(50)))
	assert.False(t, lbPoolWeightMayBeHidden(vpcv1.LoadBalancerPoolAlgorithmWeightedRoundRobinConst, specs(30)))
}

func TestCheckLBPoolNotInstanceGroupManaged(t *testing.T) {
	assert.NoError(t, checkLBPoolNotInstanceGroupManaged(&vpcv1.LoadBalancerPool{ID: core.StringPtr("p1")}))

	err := checkLBPoolNotInstanceGroupManaged(&vpcv1.LoadBalancerPool{
		ID:            core.StringPtr("p1"),
		InstanceGroup: &vpcv1.InstanceGroupReference{ID: core.StringPtr("ig1")},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "p1")
	assert.Contains(t, err.Error(), "ig1")
}

func TestCheckLBPoolEmpty(t *testing.T) {
	assert.NoError(t, checkLBPoolEmpty("p1", 0, "lb1/p1"))

	err := checkLBPoolEmpty("p1", 2, "lb1/p1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "2 member(s)")
	assert.Contains(t, err.Error(), `"lb1/p1"`, "the message names the import id")
}

func TestLBPoolMembersCreateWarning(t *testing.T) {
	diags := lbPoolMembersCreateWarning(diag.Diagnostics{
		{Severity: diag.Error, Summary: "wait failed"},
		{Severity: diag.Warning, Summary: "already a warning"},
	})
	require.Len(t, diags, 2)
	for _, item := range diags {
		assert.Equal(t, diag.Warning, item.Severity, "nothing may fail the create: Terraform would taint the resource")
	}
	assert.Contains(t, diags[0].Detail, "wait failed", "the original error is kept")
	assert.Equal(t, "already a warning", diags[1].Summary)

	assert.Empty(t, lbPoolMembersCreateWarning(nil))
}
