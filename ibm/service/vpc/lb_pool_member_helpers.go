// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	lbSettleStatePending = "pending"
	lbSettleStateReady   = "ready"

	// lbPoolMemberDefaultWeight is the weight the API assigns when none is sent.
	lbPoolMemberDefaultWeight = int64(50)
)

// Wait tuning. These are variables only so that unit tests can shorten them.
var (
	// lbSettlePostDelay gives the API time to move out of "active" after a
	// mutation, so that the first poll does not read a stale status.
	lbSettlePostDelay = 2 * time.Second
	// lbSettlePollInterval is the time between polls.
	lbSettlePollInterval = 3 * time.Second
	// lbSettlePostConfirmations is how many consecutive ready polls are needed
	// after a mutation. A single one could be a stale read.
	lbSettlePostConfirmations = 2
)

// errLBPoolNotFound is returned when the load balancer or the pool is gone.
var errLBPoolNotFound = errors.New("load balancer or load balancer pool not found")

// lbPoolSnapshot is the state of a pool, read once the load balancer settled.
type lbPoolSnapshot struct {
	Pool    *vpcv1.LoadBalancerPool
	Members []vpcv1.LoadBalancerPoolMember
}

// lbSettleOptions controls waitForLBPoolSettled.
type lbSettleOptions struct {
	// Timeout is the maximum time to wait.
	Timeout time.Duration
	// AfterMutation adds the initial delay and the repeated confirmation.
	AfterMutation bool
	// TolerateFailedLB accepts a load balancer or pool in "failed" status.
	TolerateFailedLB bool
	// IgnoreMembers skips the member check. Used before a call that must work
	// even if another member is stuck in a pending status.
	IgnoreMembers bool
	// MemberID limits the member check to one member. Empty checks all members.
	MemberID string
	// MemberAbsent waits until MemberID is no longer in the pool.
	MemberAbsent bool
	// FailOnFailedMember returns an error for a checked member in "failed" status.
	FailOnFailedMember bool
	// FailOnFailedMemberIDs returns an error only if one of these members is in
	// "failed" status. Other members must still leave a pending status, but a
	// failed one that the caller did not touch is not the caller's error.
	FailOnFailedMemberIDs []string
}

// waitForLBPoolSettled waits until the load balancer, the pool and the checked
// members have no operation in progress, and returns what it read last.
// The caller must hold the "load_balancer_key_<lbID>" mutex.
func waitForLBPoolSettled(ctx context.Context, sess *vpcv1.VpcV1, lbID, poolID string, opts lbSettleOptions) (*lbPoolSnapshot, error) {
	log.Printf("[DEBUG] Waiting for load balancer (%s) pool (%s) to settle", lbID, poolID)

	stateConf := &retry.StateChangeConf{
		Pending:                   []string{lbSettleStatePending},
		Target:                    []string{lbSettleStateReady},
		Refresh:                   lbPoolSettledRefreshFunc(ctx, sess, lbID, poolID, opts),
		Timeout:                   opts.Timeout,
		PollInterval:              lbSettlePollInterval,
		ContinuousTargetOccurence: 1,
	}
	if opts.AfterMutation {
		stateConf.Delay = lbSettlePostDelay
		stateConf.ContinuousTargetOccurence = lbSettlePostConfirmations
	}

	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	return result.(*lbPoolSnapshot), nil
}

func lbPoolSettledRefreshFunc(ctx context.Context, sess *vpcv1.VpcV1, lbID, poolID string, opts lbSettleOptions) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		// A non-nil result is always returned: StateChangeConf counts a nil
		// result as "not found" and gives up after 20 of them.
		snapshot := &lbPoolSnapshot{}

		lb, response, err := sess.GetLoadBalancerWithContext(ctx, &vpcv1.GetLoadBalancerOptions{ID: &lbID})
		if err != nil {
			return snapshot, "", lbPoolReadError("GetLoadBalancerWithContext", response, err)
		}
		ready, err := lbStatusReady("load balancer", lbID, lb.ProvisioningStatus, opts.TolerateFailedLB)
		if err != nil || !ready {
			return snapshot, lbSettleStatePending, err
		}

		pool, response, err := sess.GetLoadBalancerPoolWithContext(ctx, &vpcv1.GetLoadBalancerPoolOptions{
			LoadBalancerID: &lbID,
			ID:             &poolID,
		})
		if err != nil {
			return snapshot, "", lbPoolReadError("GetLoadBalancerPoolWithContext", response, err)
		}
		ready, err = lbStatusReady("load balancer pool", poolID, pool.ProvisioningStatus, opts.TolerateFailedLB)
		if err != nil || !ready {
			return snapshot, lbSettleStatePending, err
		}
		snapshot.Pool = pool

		members, err := listLBPoolMembers(ctx, sess, lbID, poolID)
		if err != nil {
			return snapshot, "", err
		}
		snapshot.Members = members
		if opts.IgnoreMembers {
			return snapshot, lbSettleStateReady, nil
		}

		state, err := lbPoolMembersState(members, opts)
		return snapshot, state, err
	}
}

// lbStatusReady reports whether a load balancer or pool status allows the next
// operation. Every status other than active and failed is an operation in progress.
func lbStatusReady(kind, id string, status *string, tolerateFailed bool) (bool, error) {
	switch core.StringNilMapper(status) {
	case vpcv1.LoadBalancerProvisioningStatusActiveConst:
		return true, nil
	case vpcv1.LoadBalancerProvisioningStatusFailedConst:
		if tolerateFailed {
			return true, nil
		}
		return false, fmt.Errorf("the %s (%s) is in failed provisioning status", kind, id)
	default:
		return false, nil
	}
}

func lbPoolMembersState(members []vpcv1.LoadBalancerPoolMember, opts lbSettleOptions) (string, error) {
	found := false
	for _, member := range members {
		id := core.StringNilMapper(member.ID)
		if opts.MemberID != "" && opts.MemberID != id {
			continue
		}
		found = true
		if opts.MemberAbsent {
			// Whatever its status is, the member has to disappear.
			return lbSettleStatePending, nil
		}
		switch core.StringNilMapper(member.ProvisioningStatus) {
		case vpcv1.LoadBalancerPoolMemberProvisioningStatusActiveConst:
		case vpcv1.LoadBalancerPoolMemberProvisioningStatusFailedConst:
			if opts.FailOnFailedMember || slices.Contains(opts.FailOnFailedMemberIDs, id) {
				return "", fmt.Errorf("load balancer pool member (%s) is in failed provisioning status", id)
			}
		default:
			return lbSettleStatePending, nil
		}
	}
	if opts.MemberID != "" && !opts.MemberAbsent && !found {
		return "", fmt.Errorf("load balancer pool member (%s) not found", opts.MemberID)
	}
	return lbSettleStateReady, nil
}

// lbPoolReadError wraps an API error, and marks a 404 with errLBPoolNotFound.
func lbPoolReadError(operation string, response *core.DetailedResponse, err error) error {
	if lbResponseIs(response, http.StatusNotFound) {
		return fmt.Errorf("%s failed: %w: %s", operation, errLBPoolNotFound, err)
	}
	return fmt.Errorf("%s failed: %w", operation, err)
}

func lbResponseIs(response *core.DetailedResponse, statusCode int) bool {
	return response != nil && response.StatusCode == statusCode
}

func listLBPoolMembers(ctx context.Context, sess *vpcv1.VpcV1, lbID, poolID string) ([]vpcv1.LoadBalancerPoolMember, error) {
	collection, response, err := sess.ListLoadBalancerPoolMembersWithContext(ctx, &vpcv1.ListLoadBalancerPoolMembersOptions{
		LoadBalancerID: &lbID,
		PoolID:         &poolID,
	})
	if err != nil {
		return nil, lbPoolReadError("ListLoadBalancerPoolMembersWithContext", response, err)
	}
	return collection.Members, nil
}

// lbPoolMemberTarget is a configured target. Exactly one field is set.
type lbPoolMemberTarget struct {
	ID      string
	Address string
	Fqdn    string
}

func (t lbPoolMemberTarget) prototype() *vpcv1.LoadBalancerPoolMemberTargetPrototype {
	switch {
	case t.ID != "":
		return &vpcv1.LoadBalancerPoolMemberTargetPrototype{ID: core.StringPtr(t.ID)}
	case t.Fqdn != "":
		return &vpcv1.LoadBalancerPoolMemberTargetPrototype{Fqdn: core.StringPtr(t.Fqdn)}
	default:
		return &vpcv1.LoadBalancerPoolMemberTargetPrototype{Address: core.StringPtr(t.Address)}
	}
}

// matches reports whether t refers to the target the API returned. The API
// returns both id and address for a reserved IP, so either form can match.
func (t lbPoolMemberTarget) matches(live *vpcv1.LoadBalancerPoolMemberTarget) bool {
	switch {
	case live == nil:
		return false
	case t.ID != "":
		return live.ID != nil && *live.ID == t.ID
	case t.Fqdn != "":
		return live.Fqdn != nil && normalizeLBFqdn(*live.Fqdn) == normalizeLBFqdn(t.Fqdn)
	case t.Address != "":
		return live.Address != nil && normalizeLBAddress(*live.Address) == normalizeLBAddress(t.Address)
	default:
		return false
	}
}

// key identifies the target for duplicate detection and stable ordering.
func (t lbPoolMemberTarget) key() string {
	switch {
	case t.ID != "":
		return "id:" + t.ID
	case t.Fqdn != "":
		return "fqdn:" + normalizeLBFqdn(t.Fqdn)
	default:
		return "address:" + normalizeLBAddress(t.Address)
	}
}

// canonicalLBPoolMemberTarget picks the form to store when no configured form
// is known, for example on import: id, then fqdn, then address.
func canonicalLBPoolMemberTarget(live *vpcv1.LoadBalancerPoolMemberTarget) lbPoolMemberTarget {
	switch {
	case live.ID != nil && *live.ID != "":
		return lbPoolMemberTarget{ID: *live.ID}
	case live.Fqdn != nil && *live.Fqdn != "":
		return lbPoolMemberTarget{Fqdn: *live.Fqdn}
	default:
		return lbPoolMemberTarget{Address: core.StringNilMapper(live.Address)}
	}
}

// lbPoolMemberLiveTarget returns the generic target model. The SDK always
// unmarshals into it, so any other type is an unsupported SDK change.
func lbPoolMemberLiveTarget(member vpcv1.LoadBalancerPoolMember) (*vpcv1.LoadBalancerPoolMemberTarget, error) {
	target, ok := member.Target.(*vpcv1.LoadBalancerPoolMemberTarget)
	if !ok || target == nil {
		return nil, fmt.Errorf("unexpected target type %T for load balancer pool member (%s)", member.Target, core.StringNilMapper(member.ID))
	}
	return target, nil
}

func normalizeLBFqdn(fqdn string) string {
	return strings.ToLower(strings.TrimSuffix(fqdn, "."))
}

func normalizeLBAddress(address string) string {
	if parsed, err := netip.ParseAddr(address); err == nil {
		return parsed.String()
	}
	return address
}

// parseLBCompositeID splits an ID into exactly count non-empty parts.
func parseLBCompositeID(id string, count int, format string) ([]string, error) {
	parts := strings.Split(id, "/")
	valid := len(parts) == count
	for _, part := range parts {
		valid = valid && part != ""
	}
	if !valid {
		return nil, fmt.Errorf("the id (%s) must have the format %s", id, format)
	}
	return parts, nil
}

// suppressLBPoolIDDiff treats "<lb_id>/<pool_id>" and "<pool_id>" as equal.
func suppressLBPoolIDDiff(_, o, n string, _ *schema.ResourceData) bool {
	if o == "" {
		return false
	}
	if n == o {
		return true
	}
	parts := strings.Split(n, "/")
	return len(parts) == 2 && parts[1] == o
}
