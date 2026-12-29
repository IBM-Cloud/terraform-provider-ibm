// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lbMember(port int, field, value string, weight ...int) map[string]interface{} {
	member := map[string]interface{}{"port": port, field: value}
	if len(weight) > 0 {
		member["weight"] = weight[0]
	}
	return member
}

func lbMembersData(t *testing.T, id string, members ...interface{}) *schema.ResourceData {
	d := schema.TestResourceDataRaw(t, ResourceIBMISLBPoolMembers().Schema, map[string]interface{}{"lb": "lb1", "pool": "p1", "members": members})
	d.SetId(id)
	return d
}

func lbMembersOf(d *schema.ResourceData) []string {
	out := []string{}
	for _, spec := range expandLBPoolMemberSpecs(d) {
		out = append(out, fmt.Sprintf("%s w%d", spec.key(), spec.Weight))
	}
	sort.Strings(out)
	return out
}

func TestLBPoolMembersSchema(t *testing.T) {
	assert.NoError(t, ResourceIBMISLBPoolMembers().InternalValidate(nil, true))
}

func TestLBPoolMembersCreateUsesOnePut(t *testing.T) {
	fake, meta := newFakeLB(t, "weighted_round_robin")
	d := lbMembersData(t, "", lbMember(80, "target_address", "10.0.0.1", 20), lbMember(80, "target_id", "vsi1"), lbMember(80, "target_fqdn", "A.example.com", 0))
	requireNoDiagErrors(t, resourceIBMISLBPoolMembersCreate(context.Background(), d, meta))

	// Weight 0 is sent, and the default weight is left out.
	assert.Equal(t, []string{`PUT members {"members":[` +
		`{"port":80,"target":{"address":"10.0.0.1"},"weight":20},` +
		`{"port":80,"target":{"fqdn":"A.example.com"},"weight":0},` +
		`{"port":80,"target":{"id":"vsi1"}}]}`}, fake.take())
	assert.Equal(t, "lb1/p1", d.Id())
	assert.Equal(t, []string{"address:10.0.0.1|80 w20", "fqdn:a.example.com|80 w0", "id:vsi1|80 w50"}, lbMembersOf(d))
	assert.Len(t, d.Get("member_details"), 3)
	assert.Equal(t, "crn:lb1", d.Get("related_crn"))
}

func TestLBPoolMembersCreateGuards(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": "10.0.0.1"}})
	d := lbMembersData(t, "", lbMember(80, "target_address", "10.0.0.2"))
	diags := resourceIBMISLBPoolMembersCreate(context.Background(), d, meta)
	require.True(t, diags.HasError())
	assert.Contains(t, diags[0].Summary, "lb1/p1")
	assert.Empty(t, d.Id())

	fake.members, fake.instanceGroup = nil, true
	diags = resourceIBMISLBPoolMembersCreate(context.Background(), d, meta)
	require.True(t, diags.HasError())
	assert.Contains(t, diags[0].Summary, "instance group (ig1)")

	fake.instanceGroup, fake.lbStatus = false, "failed"
	diags = resourceIBMISLBPoolMembersCreate(context.Background(), d, meta)
	require.True(t, diags.HasError())
	assert.Empty(t, fake.take())
}

func TestLBPoolMembersWeightIsNotSentToRoundRobinPool(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	d := lbMembersData(t, "", lbMember(80, "target_address", "10.0.0.1", 20))
	diags := resourceIBMISLBPoolMembersCreate(context.Background(), d, meta)
	requireNoDiagErrors(t, diags)
	require.Len(t, diags, 1)
	assert.Equal(t, diag.Warning, diags[0].Severity)
	assert.NotContains(t, fake.take()[0], "weight")
	// The configured weight stays in the state, so there is no permanent diff.
	assert.Equal(t, []string{"address:10.0.0.1|80 w20"}, lbMembersOf(d))
}

func TestLBPoolMembersPlan(t *testing.T) {
	live := func(items ...string) []vpcv1.LoadBalancerPoolMember {
		members := []vpcv1.LoadBalancerPoolMember{}
		for _, item := range items {
			var id, address string
			var port, weight int64
			_, err := fmt.Sscanf(item, "%s %s %d %d", &id, &address, &port, &weight)
			require.NoError(t, err)
			members = append(members, vpcv1.LoadBalancerPoolMember{ID: &id, Port: &port, Weight: &weight, Target: &vpcv1.LoadBalancerPoolMemberTarget{Address: &address}})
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
		want    string
	}{
		{"nothing to do", nil, nil, "replace=false patch=[] create=0 delete=[]"},
		{"empty pool", []lbPoolMemberSpec{spec("a", 80, 50)}, nil, "replace=true patch=[] create=0 delete=[]"},
		{"remove all", nil, live("m1 a 80 50"), "replace=true patch=[] create=0 delete=[]"},
		{"unchanged", []lbPoolMemberSpec{spec("a", 80, 50)}, live("m1 a 80 50"), "replace=false patch=[] create=0 delete=[]"},
		{"weight", []lbPoolMemberSpec{spec("a", 80, 10), spec("b", 80, 50)}, live("m1 a 80 50", "m2 b 80 50"), "replace=false patch=[m1:weight] create=0 delete=[]"},
		{"port of all members", []lbPoolMemberSpec{spec("a", 81, 50), spec("b", 81, 50)}, live("m1 a 80 50", "m2 b 80 50"), "replace=false patch=[m1:port m2:port] create=0 delete=[]"},
		{"add", []lbPoolMemberSpec{spec("a", 80, 50), spec("b", 80, 50)}, live("m1 a 80 50"), "replace=false patch=[] create=1 delete=[]"},
		{"remove", []lbPoolMemberSpec{spec("b", 80, 50)}, live("m1 a 80 50", "m2 b 80 50"), "replace=false patch=[] create=0 delete=[m1]"},
		{"one other target", []lbPoolMemberSpec{spec("a", 80, 50), spec("c", 80, 50)}, live("m1 a 80 50", "m2 b 80 50"), "replace=false patch=[m2:target] create=0 delete=[]"},
		{"all other targets", []lbPoolMemberSpec{spec("c", 80, 50), spec("d", 80, 50)}, live("m1 a 80 50", "m2 b 80 50"), "replace=true patch=[] create=0 delete=[]"},
		{"single other target", []lbPoolMemberSpec{spec("c", 80, 50)}, live("m1 a 80 50"), "replace=false patch=[m1:target] create=0 delete=[]"},
		{"same target on shifted ports", []lbPoolMemberSpec{spec("a", 81, 50), spec("a", 82, 50)}, live("m1 a 80 50", "m2 a 81 50"), "replace=false patch=[m1:port] create=0 delete=[]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := planLBPoolMembers(tc.desired, tc.live)
			require.NoError(t, err)
			patches := []string{}
			for _, patch := range plan.Patches {
				body, err := patch.Patch.AsPatch()
				require.NoError(t, err)
				for field := range body {
					patches = append(patches, patch.ID+":"+field)
				}
			}
			sort.Strings(patches)
			assert.Equal(t, tc.want, fmt.Sprintf("replace=%t patch=%v create=%d delete=%v", plan.Replace, patches, len(plan.Creates), plan.Deletes))
		})
	}
}

func TestLBPoolMembersDelete(t *testing.T) {
	for _, refuse := range []bool{false, true} {
		fake, meta := newFakeLB(t, "round_robin")
		fake.refuseEmpty = refuse
		for _, address := range []string{"10.0.0.1", "10.0.0.2"} {
			fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": address}})
		}
		d := lbMembersData(t, "lb1/p1")
		requireNoDiagErrors(t, resourceIBMISLBPoolMembersDelete(context.Background(), d, meta))
		assert.Empty(t, fake.members)
		assert.Empty(t, d.Id())
		calls := fake.take()
		assert.Equal(t, `PUT members {"members":[]}`, calls[0])
		if refuse {
			assert.Equal(t, []string{"DELETE members/m01", "DELETE members/m02"}, calls[1:])
		} else {
			assert.Len(t, calls, 1)
		}
	}

	fake, meta := newFakeLB(t, "round_robin")
	fake.gone = true
	d := lbMembersData(t, "lb1/p1")
	requireNoDiagErrors(t, resourceIBMISLBPoolMembersDelete(context.Background(), d, meta))
	assert.Empty(t, d.Id())

	fake, meta = newFakeLB(t, "round_robin")
	fake.instanceGroup = true
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"id": "vsi1"}})
	d = lbMembersData(t, "lb1/p1")
	diags := resourceIBMISLBPoolMembersDelete(context.Background(), d, meta)
	requireNoDiagErrors(t, diags)
	assert.Len(t, diags, 1)
	assert.Empty(t, d.Id())
	assert.Empty(t, fake.take())
}

func TestLBPoolMembersReadMissingPool(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	fake.gone = true
	d := lbMembersData(t, "lb1/p1")
	requireNoDiagErrors(t, resourceIBMISLBPoolMembersRead(context.Background(), d, meta))
	assert.Empty(t, d.Id())

	d = lbMembersData(t, "lb1/p1/m1")
	assert.True(t, resourceIBMISLBPoolMembersRead(context.Background(), d, meta).HasError())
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

	// The members can also turn out to be empty during the apply.
	fake, meta := newFakeLB(t, "round_robin")
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": "10.0.0.1"}})
	state := lbMembersData(t, "lb1/p1", lbMember(80, "target_address", "10.0.0.1")).State()
	resourceMembers := ResourceIBMISLBPoolMembers()
	for _, allowEmpty := range []bool{false, true} {
		raw := map[string]interface{}{"lb": "lb1", "pool": "p1"}
		if allowEmpty {
			raw["allow_empty"] = true
		}
		diff, err := resourceMembers.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), meta)
		require.NoError(t, err)
		_, diags := resourceMembers.Apply(context.Background(), state, diff, meta)
		assert.Equal(t, !allowEmpty, diags.HasError())
		if allowEmpty {
			assert.Empty(t, fake.members)
		} else {
			assert.Empty(t, fake.take())
			assert.Len(t, fake.members, 1)
		}
	}
}

func TestLBPoolMembersCreateDoesNotTaint(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	fake.newStatus = "failed"
	d := lbMembersData(t, "", lbMember(80, "target_address", "10.0.0.1"))
	diags := resourceIBMISLBPoolMembersCreate(context.Background(), d, meta)
	requireNoDiagErrors(t, diags)
	require.Len(t, diags, 1)
	assert.Equal(t, diag.Warning, diags[0].Severity)
	assert.Contains(t, diags[0].Detail, "failed provisioning status")
	assert.Equal(t, "lb1/p1", d.Id())

	// If the PUT itself fails, it is an error and nothing is stored.
	fake.members, fake.failNext = nil, true
	d = lbMembersData(t, "", lbMember(80, "target_address", "10.0.0.1"))
	assert.True(t, resourceIBMISLBPoolMembersCreate(context.Background(), d, meta).HasError())
	assert.Empty(t, d.Id())
}

// A member that is already failed, and that an update does not touch, must not
// make the update fail. A member that the update creates and that fails must.
func TestLBPoolMembersUpdateFailsOnlyForTouchedMembers(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": "10.0.0.1"}})
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": "10.0.0.2"}})
	fake.members[0].Status = "failed"
	state := lbMembersData(t, "lb1/p1", lbMember(80, "target_address", "10.0.0.1"), lbMember(80, "target_address", "10.0.0.2")).State()
	resourceMembers := ResourceIBMISLBPoolMembers()
	apply := func(members ...interface{}) diag.Diagnostics {
		config := terraform.NewResourceConfigRaw(map[string]interface{}{"lb": "lb1", "pool": "p1", "members": members})
		diff, err := resourceMembers.Diff(context.Background(), state, config, meta)
		require.NoError(t, err)
		_, diags := resourceMembers.Apply(context.Background(), state, diff, meta)
		return diags
	}

	// Add a healthy member: the untouched failed member is not an error.
	requireNoDiagErrors(t, apply(lbMember(80, "target_address", "10.0.0.1"), lbMember(80, "target_address", "10.0.0.2"), lbMember(80, "target_address", "10.0.0.3")))
	assert.Equal(t, []string{`POST members {"port":80,"target":{"address":"10.0.0.3"}}`}, fake.take())

	// Add a member that fails: that is an error.
	fake.newStatus = "failed"
	diags := apply(lbMember(80, "target_address", "10.0.0.1"), lbMember(80, "target_address", "10.0.0.2"), lbMember(80, "target_address", "10.0.0.3"), lbMember(80, "target_address", "10.0.0.4"))
	require.True(t, diags.HasError())
	assert.Contains(t, diags[0].Summary, "failed provisioning status")
}

func TestLBPoolMembersNoDiffAfterImport(t *testing.T) {
	for _, algorithm := range []string{"round_robin", "weighted_round_robin"} {
		t.Run(algorithm, func(t *testing.T) {
			fake, meta := newFakeLB(t, algorithm)
			for _, target := range []map[string]interface{}{{"address": "10.0.0.1"}, {"id": "rip1"}, {"fqdn": "a.example.com"}} {
				fake.add(map[string]interface{}{"port": 80.0, "target": target})
			}
			resourceMembers := ResourceIBMISLBPoolMembers()
			d := resourceMembers.Data(nil)
			d.SetId("lb1/p1")
			requireNoDiagErrors(t, resourceIBMISLBPoolMembersRead(context.Background(), d, meta))

			diff := func(config ...interface{}) *terraform.InstanceDiff {
				raw := map[string]interface{}{"lb": "lb1", "pool": "lb1/p1", "members": config}
				result, err := resourceMembers.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(raw), meta)
				require.NoError(t, err)
				return result
			}
			assert.Nil(t, diff(lbMember(80, "target_address", "10.0.0.1"), lbMember(80, "target_id", "rip1"), lbMember(80, "target_fqdn", "a.example.com")))

			// The other form of a reserved IP is a diff, but makes no API call.
			change := diff(lbMember(80, "target_address", "10.0.0.1"), lbMember(80, "target_address", "10.0.0.9"), lbMember(80, "target_fqdn", "a.example.com"))
			require.NotNil(t, change)
			_, diags := resourceMembers.Apply(context.Background(), d.State(), change, meta)
			requireNoDiagErrors(t, diags)
			assert.Empty(t, fake.take())
		})
	}
}

// A member that an update deletes has to be gone before the update succeeds,
// whatever status the API reports for it in the meantime.
func TestLBPoolMembersUpdateWaitsForDeletedMember(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": "10.0.0.1"}})
	fake.add(map[string]interface{}{"port": 80.0, "target": map[string]interface{}{"address": "10.0.0.2"}})
	state := lbMembersData(t, "lb1/p1", lbMember(80, "target_address", "10.0.0.1"), lbMember(80, "target_address", "10.0.0.2")).State()
	resourceMembers := ResourceIBMISLBPoolMembers()
	apply := func(ctx context.Context) diag.Diagnostics {
		config := terraform.NewResourceConfigRaw(map[string]interface{}{"lb": "lb1", "pool": "p1", "members": []interface{}{lbMember(80, "target_address", "10.0.0.1")}})
		diff, err := resourceMembers.Diff(ctx, state, config, meta)
		require.NoError(t, err)
		_, diags := resourceMembers.Apply(ctx, state, diff, meta)
		return diags
	}

	// The member stays in the pool as failed: the update must not report success.
	fake.lingerDeletes = -1
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	assert.True(t, apply(ctx).HasError())
	assert.Equal(t, []string{"DELETE members/m02"}, fake.take())

	// The member disappears after a few polls: the update succeeds.
	fake.members[1].Status, fake.members[1].Deleted = "active", false
	fake.lingerDeletes = 3
	requireNoDiagErrors(t, apply(context.Background()))
	assert.Len(t, fake.members, 1)
}
