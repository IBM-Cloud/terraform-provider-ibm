// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"errors"
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lbTestMember(id, status string) vpcv1.LoadBalancerPoolMember {
	return vpcv1.LoadBalancerPoolMember{ID: core.StringPtr(id), ProvisioningStatus: core.StringPtr(status)}
}

func TestLBPoolMembersState(t *testing.T) {
	active, failed, pending := "active", "failed", "update_pending"
	tests := []struct {
		name    string
		members []vpcv1.LoadBalancerPoolMember
		opts    lbSettleOptions
		want    string
		err     string
	}{
		{"empty pool", nil, lbSettleOptions{}, lbSettleStateReady, ""},
		{"all active", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active), lbTestMember("m2", active)}, lbSettleOptions{}, lbSettleStateReady, ""},
		{"one pending", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active), lbTestMember("m2", pending)}, lbSettleOptions{}, lbSettleStatePending, ""},
		{"delete pending", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", "delete_pending")}, lbSettleOptions{}, lbSettleStatePending, ""},
		{"failed is ready", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", failed)}, lbSettleOptions{}, lbSettleStateReady, ""},
		{"failed is an error if asked", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", failed)}, lbSettleOptions{FailOnFailedMember: true}, "", "failed provisioning status"},
		{"only the checked member counts", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active), lbTestMember("m2", pending)}, lbSettleOptions{MemberID: "m1"}, lbSettleStateReady, ""},
		{"the checked member is pending", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", pending), lbTestMember("m2", active)}, lbSettleOptions{MemberID: "m1"}, lbSettleStatePending, ""},
		{"the checked member is missing", []vpcv1.LoadBalancerPoolMember{lbTestMember("m2", active)}, lbSettleOptions{MemberID: "m1"}, "", "m1) not found"},
		{"absent, but still listed as active", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", active)}, lbSettleOptions{MemberID: "m1", MemberAbsent: true}, lbSettleStatePending, ""},
		{"absent, but still listed as delete_pending", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", "delete_pending")}, lbSettleOptions{MemberID: "m1", MemberAbsent: true}, lbSettleStatePending, ""},
		// The API can list a deleted member as failed for a few seconds. That is no
		// error: the member has to disappear, whatever its status.
		{"absent, but still listed as failed", []vpcv1.LoadBalancerPoolMember{lbTestMember("m1", failed)}, lbSettleOptions{MemberID: "m1", MemberAbsent: true, FailOnFailedMember: true}, lbSettleStatePending, ""},
		{"absent and gone", []vpcv1.LoadBalancerPoolMember{lbTestMember("m2", pending)}, lbSettleOptions{MemberID: "m1", MemberAbsent: true}, lbSettleStateReady, ""},
		{"absent and the pool is empty", nil, lbSettleOptions{MemberID: "m1", MemberAbsent: true}, lbSettleStateReady, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := lbPoolMembersState(tc.members, tc.opts)
			if tc.err != "" {
				assert.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLBStatusReady(t *testing.T) {
	tests := []struct {
		status         string
		tolerateFailed bool
		ready          bool
		err            bool
	}{
		{"active", false, true, false},
		{"failed", true, true, false},
		{"failed", false, false, true},
		{"update_pending", false, false, false},
		{"maintenance_pending", true, false, false},
		{"migrate_pending", false, false, false},
	}
	for _, tc := range tests {
		ready, err := lbStatusReady("load balancer", "lb1", core.StringPtr(tc.status), tc.tolerateFailed)
		assert.Equal(t, tc.ready, ready, tc.status)
		assert.Equal(t, tc.err, err != nil, tc.status)
	}
}

func TestLBPoolReadErrorWrapsNotFound(t *testing.T) {
	err := lbPoolReadError("GetLoadBalancerPoolWithContext", &core.DetailedResponse{StatusCode: 404}, errors.New("gone"))
	assert.True(t, errors.Is(err, errLBPoolNotFound))
	err = lbPoolReadError("GetLoadBalancerPoolWithContext", &core.DetailedResponse{StatusCode: 500}, errors.New("boom"))
	assert.False(t, errors.Is(err, errLBPoolNotFound))
	err = lbPoolReadError("GetLoadBalancerPoolWithContext", nil, errors.New("no response"))
	assert.False(t, errors.Is(err, errLBPoolNotFound))
}

func TestLBPoolMemberTargetMatches(t *testing.T) {
	live := func(id, address, fqdn string) *vpcv1.LoadBalancerPoolMemberTarget {
		target := &vpcv1.LoadBalancerPoolMemberTarget{}
		if id != "" {
			target.ID = core.StringPtr(id)
		}
		if address != "" {
			target.Address = core.StringPtr(address)
		}
		if fqdn != "" {
			target.Fqdn = core.StringPtr(fqdn)
		}
		return target
	}
	tests := []struct {
		name   string
		target lbPoolMemberTarget
		live   *vpcv1.LoadBalancerPoolMemberTarget
		want   bool
	}{
		{"same id", lbPoolMemberTarget{ID: "vsi1"}, live("vsi1", "", ""), true},
		{"other id", lbPoolMemberTarget{ID: "vsi1"}, live("vsi2", "", ""), false},
		{"id, but the live target has none", lbPoolMemberTarget{ID: "vsi1"}, live("", "10.0.0.1", ""), false},
		{"reserved IP by id", lbPoolMemberTarget{ID: "rip1"}, live("rip1", "10.0.0.9", ""), true},
		{"reserved IP by address", lbPoolMemberTarget{Address: "10.0.0.9"}, live("rip1", "10.0.0.9", ""), true},
		{"fqdn, case and trailing dot", lbPoolMemberTarget{Fqdn: "A.Example.com."}, live("", "", "a.example.com"), true},
		{"other fqdn", lbPoolMemberTarget{Fqdn: "a.example.com"}, live("", "", "b.example.com"), false},
		{"IPv6 in another form", lbPoolMemberTarget{Address: "2001:0db8:0:0:0:0:0:1"}, live("", "2001:db8::1", ""), true},
		{"other address", lbPoolMemberTarget{Address: "10.0.0.1"}, live("", "10.0.0.2", ""), false},
		{"no live target", lbPoolMemberTarget{ID: "vsi1"}, nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.target.matches(tc.live))
		})
	}
}

func TestLBPoolMemberTargetKeyAndForm(t *testing.T) {
	assert.Equal(t, lbPoolMemberTarget{Fqdn: "A.b."}.key(), lbPoolMemberTarget{Fqdn: "a.B"}.key())
	assert.Equal(t, lbPoolMemberTarget{Address: "2001:0db8::1"}.key(), lbPoolMemberTarget{Address: "2001:db8:0::1"}.key())
	assert.NotEqual(t, lbPoolMemberTarget{ID: "a"}.key(), lbPoolMemberTarget{Address: "a"}.key())

	// Without a configured form, the id is stored first, then the fqdn, then the address.
	full := &vpcv1.LoadBalancerPoolMemberTarget{ID: core.StringPtr("rip1"), Address: core.StringPtr("10.0.0.9"), Fqdn: core.StringPtr("a.b")}
	assert.Equal(t, lbPoolMemberTarget{ID: "rip1"}, canonicalLBPoolMemberTarget(full))
	full.ID = nil
	assert.Equal(t, lbPoolMemberTarget{Fqdn: "a.b"}, canonicalLBPoolMemberTarget(full))
	full.Fqdn = nil
	assert.Equal(t, lbPoolMemberTarget{Address: "10.0.0.9"}, canonicalLBPoolMemberTarget(full))

	// The prototype sets only the configured field.
	assert.Equal(t, "vsi1", *lbPoolMemberTarget{ID: "vsi1"}.prototype().ID)
	assert.Nil(t, lbPoolMemberTarget{ID: "vsi1"}.prototype().Address)
	assert.Equal(t, "a.b", *lbPoolMemberTarget{Fqdn: "a.b"}.prototype().Fqdn)
	assert.Equal(t, "10.0.0.1", *lbPoolMemberTarget{Address: "10.0.0.1"}.prototype().Address)
}

func TestLBPoolMemberLiveTarget(t *testing.T) {
	target, err := lbPoolMemberLiveTarget(vpcv1.LoadBalancerPoolMember{ID: core.StringPtr("m1"), Target: &vpcv1.LoadBalancerPoolMemberTarget{Address: core.StringPtr("10.0.0.1")}})
	require.NoError(t, err)
	assert.Equal(t, "10.0.0.1", *target.Address)

	_, err = lbPoolMemberLiveTarget(vpcv1.LoadBalancerPoolMember{ID: core.StringPtr("m1")})
	assert.ErrorContains(t, err, "m1")
}

func TestParseLBCompositeID(t *testing.T) {
	tests := []struct {
		id    string
		count int
		want  []string
	}{
		{"lb/pool/member", 3, []string{"lb", "pool", "member"}},
		{"lb/pool", 2, []string{"lb", "pool"}},
		{"lb/pool", 3, nil},
		{"lb", 3, nil},
		{"lb/pool/", 3, nil},
		{"/pool/member", 3, nil},
		{"lb/pool/member/extra", 3, nil},
		{"", 2, nil},
	}
	for _, tc := range tests {
		parts, err := parseLBCompositeID(tc.id, tc.count, "<format>")
		if tc.want == nil {
			assert.ErrorContains(t, err, "<format>", tc.id)
			continue
		}
		require.NoError(t, err, tc.id)
		assert.Equal(t, tc.want, parts)
	}
}

func TestSuppressLBPoolIDDiff(t *testing.T) {
	tests := []struct {
		name     string
		old, new string
		want     bool
	}{
		{"nothing in the state", "", "pool", false},
		{"same", "pool", "pool", true},
		{"lb and pool in the configuration", "pool", "lb/pool", true},
		{"another pool", "pool", "lb/other", false},
		{"another pool without lb", "pool", "other", false},
		{"too many parts", "pool", "a/b/pool", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, suppressLBPoolIDDiff("pool", tc.old, tc.new, nil))
		})
	}
}
