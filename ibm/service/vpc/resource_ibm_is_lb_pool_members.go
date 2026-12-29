// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const (
	isLBPoolMembersResource     = "ibm_is_lb_pool_members"
	isLBPoolMembersMembers      = "members"
	isLBPoolMembersAllowEmpty   = "allow_empty"
	isLBPoolMembersDetails      = "member_details"
	isLBPoolMembersIDFormat     = "<lb_id>/<pool_id>"
	isLBPoolMembersTargetFqdn   = "target_fqdn"
	isLBPoolAlgorithmWeightedRR = "weighted_round_robin"
)

func ResourceIBMISLBPoolMembers() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMISLBPoolMembersCreate,
		ReadContext:   resourceIBMISLBPoolMembersRead,
		UpdateContext: resourceIBMISLBPoolMembersUpdate,
		DeleteContext: resourceIBMISLBPoolMembersDelete,
		CustomizeDiff: resourceIBMISLBPoolMembersCustomizeDiff,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			isLBID: {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The load balancer identifier.",
			},
			isLBPoolID: {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				DiffSuppressFunc: suppressLBPoolIDDiff,
				Description:      "The load balancer pool identifier.",
			},
			isLBPoolMembersMembers: {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "The complete set of members of the pool. Members that are not listed here are removed from the pool.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						isLBPoolMemberPort: {
							Type:         schema.TypeInt,
							Required:     true,
							ValidateFunc: validation.IntBetween(1, 65535),
							Description:  "The port the member receives load balancer traffic on.",
						},
						isLBPoolMemberTargetAddress: {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.IsIPAddress,
							Description:  "The IP address of the member. Exactly one of target_address, target_id or target_fqdn must be set.",
						},
						isLBPoolMemberTargetID: {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringIsNotEmpty,
							Description:  "The identifier of the virtual server instance, reserved IP or load balancer. Exactly one of target_address, target_id or target_fqdn must be set.",
						},
						isLBPoolMembersTargetFqdn: {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringIsNotEmpty,
							Description:  "The fully qualified domain name of the member. Exactly one of target_address, target_id or target_fqdn must be set.",
						},
						isLBPoolMemberWeight: {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      int(lbPoolMemberDefaultWeight),
							ValidateFunc: validate.InvokeValidator(isLBPoolMembersResource, isLBPoolMemberWeight),
							Description:  "The weight of the member. Used only if the pool algorithm is weighted_round_robin.",
						},
					},
				},
			},
			// No default: a default would show a change in the plan after an import.
			isLBPoolMembersAllowEmpty: {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Set to true to allow a pool without members. If it is not set, an empty members set is an error.",
			},
			isLBPoolMembersDetails: {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The members of the pool as returned by the API, ordered by id.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The member identifier.",
						},
						isLBPoolMemberHref: {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The URL of the member.",
						},
						"created_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The date and time that the member was created.",
						},
						isLBPoolMemberHealth: {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The health of the member.",
						},
						isLBPoolMemberProvisioningStatus: {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The provisioning status of the member.",
						},
						isLBPoolMemberPort: {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "The port of the member.",
						},
						isLBPoolMemberWeight: {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "The weight of the member. It is 0 if the API returns no weight.",
						},
						isLBPoolMemberTargetID: {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The target identifier, if the API returns one.",
						},
						isLBPoolMemberTargetAddress: {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The target IP address, if the API returns one.",
						},
						isLBPoolMembersTargetFqdn: {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The target fully qualified domain name, if the API returns one.",
						},
					},
				},
			},
			flex.RelatedCRN: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The CRN of the load balancer.",
			},
		},
	}
}

func ResourceIBMISLBPoolMembersValidator() *validate.ResourceValidator {
	validateSchema := []validate.ValidateSchema{
		{
			Identifier:                 isLBPoolMemberWeight,
			ValidateFunctionIdentifier: validate.IntBetween,
			Type:                       validate.TypeInt,
			Optional:                   true,
			MinValue:                   "0",
			MaxValue:                   "100",
		},
	}
	return &validate.ResourceValidator{ResourceName: isLBPoolMembersResource, Schema: validateSchema}
}

// lbPoolMemberSpec is one configured member block.
type lbPoolMemberSpec struct {
	Port   int64
	Weight int64
	Target lbPoolMemberTarget
}

func (s lbPoolMemberSpec) key() string {
	return fmt.Sprintf("%s|%d", s.Target.key(), s.Port)
}

// weightToSend returns nil when the weight must be left out of a create request:
// the API accepts a weight only for weighted_round_robin pools, and it applies
// the default weight by itself.
func (s lbPoolMemberSpec) weightToSend(algorithm string) *int64 {
	if algorithm != isLBPoolAlgorithmWeightedRR || s.Weight == lbPoolMemberDefaultWeight {
		return nil
	}
	return core.Int64Ptr(s.Weight)
}

func (s lbPoolMemberSpec) toMap() map[string]interface{} {
	return map[string]interface{}{
		isLBPoolMemberPort:          int(s.Port),
		isLBPoolMemberWeight:        int(s.Weight),
		isLBPoolMemberTargetID:      s.Target.ID,
		isLBPoolMemberTargetAddress: s.Target.Address,
		isLBPoolMembersTargetFqdn:   s.Target.Fqdn,
	}
}

func expandLBPoolMemberSpecs(d *schema.ResourceData) []lbPoolMemberSpec {
	raw := d.Get(isLBPoolMembersMembers).(*schema.Set).List()
	specs := make([]lbPoolMemberSpec, 0, len(raw))
	for _, item := range raw {
		member := item.(map[string]interface{})
		specs = append(specs, lbPoolMemberSpec{
			Port:   int64(member[isLBPoolMemberPort].(int)),
			Weight: int64(member[isLBPoolMemberWeight].(int)),
			Target: lbPoolMemberTarget{
				ID:      member[isLBPoolMemberTargetID].(string),
				Address: member[isLBPoolMemberTargetAddress].(string),
				Fqdn:    member[isLBPoolMembersTargetFqdn].(string),
			},
		})
	}
	// Ordered so that the API calls are the same on every run.
	sort.Slice(specs, func(i, j int) bool { return specs[i].key() < specs[j].key() })
	return specs
}

// lbPoolMembersPlan is the list of API calls that turn the live members into
// the desired ones. Replace excludes the other three fields.
type lbPoolMembersPlan struct {
	Replace bool
	Patches []lbPoolMemberPatch
	Creates []lbPoolMemberSpec
	Deletes []string
}

type lbPoolMemberPatch struct {
	ID    string
	Patch vpcv1.LoadBalancerPoolMemberPatch
}

// planLBPoolMembers compares desired with live members. It never reads the
// Terraform state: comparing with the live members makes a retried or a purely
// cosmetic update free of API calls.
func planLBPoolMembers(desired []lbPoolMemberSpec, live []vpcv1.LoadBalancerPoolMember) (*lbPoolMembersPlan, error) {
	plan := &lbPoolMembersPlan{}
	if len(desired) == 0 && len(live) == 0 {
		return plan, nil
	}
	if len(desired) == 0 || len(live) == 0 {
		plan.Replace = true
		return plan, nil
	}

	targets := make([]*vpcv1.LoadBalancerPoolMemberTarget, len(live))
	for i, member := range live {
		target, err := lbPoolMemberLiveTarget(member)
		if err != nil {
			return nil, err
		}
		targets[i] = target
	}

	paired := make([]int, len(desired)) // index into live, or -1
	used := make([]bool, len(live))
	pair := func(match func(d, l int) bool) int {
		count := 0
		for d := range desired {
			if paired[d] >= 0 {
				continue
			}
			for l := range live {
				if !used[l] && match(d, l) {
					paired[d], used[l] = l, true
					count++
					break
				}
			}
		}
		return count
	}
	for d := range paired {
		paired[d] = -1
	}
	samePort := func(d, l int) bool { return live[l].Port != nil && *live[l].Port == desired[d].Port }
	sameTarget := func(d, l int) bool { return desired[d].Target.matches(targets[l]) }

	// 1. Unchanged members, or members with only another weight.
	survivors := pair(func(d, l int) bool { return samePort(d, l) && sameTarget(d, l) })
	// 2. Same target on another port.
	survivors += pair(sameTarget)
	if survivors == 0 && len(desired) > 1 {
		plan.Replace = true
		return plan, nil
	}
	// 3. Another target: reuse a member that is no longer wanted. This keeps the
	//    member count within the quota.
	pair(samePort)
	pair(func(_, _ int) bool { return true })

	for d, spec := range desired {
		l := paired[d]
		if l < 0 {
			plan.Creates = append(plan.Creates, spec)
			continue
		}
		patch := vpcv1.LoadBalancerPoolMemberPatch{}
		changed := false
		if !samePort(d, l) {
			patch.Port, changed = core.Int64Ptr(spec.Port), true
		}
		if !sameTarget(d, l) {
			patch.Target, changed = spec.Target.prototype(), true
		}
		// No live weight means that the pool does not use weights.
		if live[l].Weight != nil && *live[l].Weight != spec.Weight {
			patch.Weight, changed = core.Int64Ptr(spec.Weight), true
		}
		if changed {
			plan.Patches = append(plan.Patches, lbPoolMemberPatch{ID: *live[l].ID, Patch: patch})
		}
	}
	for l, member := range live {
		if !used[l] {
			plan.Deletes = append(plan.Deletes, *member.ID)
		}
	}
	return plan, nil
}

// lbPoolMembersClient groups what every API call of one operation needs.
type lbPoolMembersClient struct {
	sess      *vpcv1.VpcV1
	lbID      string
	poolID    string
	timeout   time.Duration
	algorithm string
}

func (c *lbPoolMembersClient) settle(ctx context.Context, opts lbSettleOptions) (*lbPoolSnapshot, error) {
	opts.Timeout = c.timeout
	return waitForLBPoolSettled(ctx, c.sess, c.lbID, c.poolID, opts)
}

func (c *lbPoolMembersClient) replace(ctx context.Context, specs []lbPoolMemberSpec) (*core.DetailedResponse, error) {
	// The slice must not be nil: the SDK rejects nil, and sends [] for an empty one.
	members := make([]vpcv1.LoadBalancerPoolMemberPrototype, 0, len(specs))
	for _, spec := range specs {
		members = append(members, vpcv1.LoadBalancerPoolMemberPrototype{
			Port:   core.Int64Ptr(spec.Port),
			Target: spec.Target.prototype(),
			Weight: spec.weightToSend(c.algorithm),
		})
	}
	_, response, err := c.sess.ReplaceLoadBalancerPoolMembersWithContext(ctx, &vpcv1.ReplaceLoadBalancerPoolMembersOptions{
		LoadBalancerID: &c.lbID,
		PoolID:         &c.poolID,
		Members:        members,
	})
	if err != nil {
		return response, fmt.Errorf("ReplaceLoadBalancerPoolMembersWithContext failed: %w", err)
	}
	return response, nil
}

// create adds one member and returns its ID.
func (c *lbPoolMembersClient) create(ctx context.Context, spec lbPoolMemberSpec) (string, error) {
	member, _, err := c.sess.CreateLoadBalancerPoolMemberWithContext(ctx, &vpcv1.CreateLoadBalancerPoolMemberOptions{
		LoadBalancerID: &c.lbID,
		PoolID:         &c.poolID,
		Port:           core.Int64Ptr(spec.Port),
		Target:         spec.Target.prototype(),
		Weight:         spec.weightToSend(c.algorithm),
	})
	if err != nil {
		return "", fmt.Errorf("CreateLoadBalancerPoolMemberWithContext failed: %w", err)
	}
	return core.StringNilMapper(member.ID), nil
}

func (c *lbPoolMembersClient) update(ctx context.Context, patch lbPoolMemberPatch) error {
	body, err := patch.Patch.AsPatch()
	if err != nil {
		return fmt.Errorf("LoadBalancerPoolMemberPatch.AsPatch failed: %w", err)
	}
	_, _, err = c.sess.UpdateLoadBalancerPoolMemberWithContext(ctx, &vpcv1.UpdateLoadBalancerPoolMemberOptions{
		LoadBalancerID:              &c.lbID,
		PoolID:                      &c.poolID,
		ID:                          core.StringPtr(patch.ID),
		LoadBalancerPoolMemberPatch: body,
	})
	if err != nil {
		return fmt.Errorf("UpdateLoadBalancerPoolMemberWithContext (%s) failed: %w", patch.ID, err)
	}
	return nil
}

func (c *lbPoolMembersClient) delete(ctx context.Context, memberID string) error {
	response, err := c.sess.DeleteLoadBalancerPoolMemberWithContext(ctx, &vpcv1.DeleteLoadBalancerPoolMemberOptions{
		LoadBalancerID: &c.lbID,
		PoolID:         &c.poolID,
		ID:             core.StringPtr(memberID),
	})
	if err != nil && !lbResponseIs(response, http.StatusNotFound) {
		return fmt.Errorf("DeleteLoadBalancerPoolMemberWithContext (%s) failed: %w", memberID, err)
	}
	return nil
}

// removeAll empties the pool. It uses one PUT, and deletes the members one by
// one if the API refuses an empty list.
func (c *lbPoolMembersClient) removeAll(ctx context.Context, live []vpcv1.LoadBalancerPoolMember, deleting bool) error {
	afterMutation := lbSettleOptions{AfterMutation: true, TolerateFailedLB: deleting}
	response, err := c.replace(ctx, nil)
	if err == nil {
		_, err = c.settle(ctx, afterMutation)
		return err
	}
	if lbResponseIs(response, http.StatusNotFound) {
		return fmt.Errorf("%w: %s", errLBPoolNotFound, err)
	}
	if !lbResponseIs(response, http.StatusBadRequest) {
		return err
	}
	log.Printf("[WARN] Emptying load balancer pool (%s) with one request was refused, deleting its members one by one: %s", c.poolID, err)
	for _, member := range live {
		if err := c.delete(ctx, *member.ID); err != nil {
			return err
		}
		wait := afterMutation
		wait.MemberID, wait.MemberAbsent = *member.ID, true
		if _, err := c.settle(ctx, wait); err != nil {
			return err
		}
	}
	return nil
}

// lbPoolMembersStep is one API call. It returns what to wait for afterwards.
// Only a member that the call created or changed may fail the update, and a
// deleted member must be gone. A member that was already failed and is not
// touched is not an error of this update.
type lbPoolMembersStep func() (wait lbSettleOptions, err error)

func (c *lbPoolMembersClient) apply(ctx context.Context, plan *lbPoolMembersPlan, desired []lbPoolMemberSpec, live []vpcv1.LoadBalancerPoolMember) error {
	if plan.Replace {
		if len(desired) == 0 {
			return c.removeAll(ctx, live, false)
		}
		if _, err := c.replace(ctx, desired); err != nil {
			return err
		}
		// Every member was created by the PUT.
		_, err := c.settle(ctx, lbSettleOptions{AfterMutation: true, FailOnFailedMember: true})
		return err
	}

	steps := make([]lbPoolMembersStep, 0, len(plan.Patches)+len(plan.Creates)+len(plan.Deletes))
	for _, patch := range plan.Patches {
		steps = append(steps, func() (lbSettleOptions, error) {
			return lbSettleOptions{FailOnFailedMemberIDs: []string{patch.ID}}, c.update(ctx, patch)
		})
	}
	for _, spec := range plan.Creates {
		steps = append(steps, func() (lbSettleOptions, error) {
			id, err := c.create(ctx, spec)
			return lbSettleOptions{FailOnFailedMemberIDs: []string{id}}, err
		})
	}
	for _, id := range plan.Deletes {
		steps = append(steps, func() (lbSettleOptions, error) {
			return lbSettleOptions{MemberID: id, MemberAbsent: true}, c.delete(ctx, id)
		})
	}
	for _, step := range steps {
		wait, err := step()
		if err != nil {
			return err
		}
		wait.AfterMutation = true
		if _, err := c.settle(ctx, wait); err != nil {
			return err
		}
	}
	return nil
}

func lbPoolMembersError(err error, operation, discriminator string) diag.Diagnostics {
	tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), isLBPoolMembersResource, operation, discriminator)
	log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
	return tfErr.GetDiag()
}

// checkLBPoolNotInstanceGroupManaged rejects pools whose members are owned by
// an instance group: both would keep undoing each other's changes.
func checkLBPoolNotInstanceGroupManaged(pool *vpcv1.LoadBalancerPool) error {
	if pool.InstanceGroup == nil {
		return nil
	}
	return fmt.Errorf("the members of load balancer pool (%s) are managed by instance group (%s) and cannot be managed by %s",
		core.StringNilMapper(pool.ID), core.StringNilMapper(pool.InstanceGroup.ID), isLBPoolMembersResource)
}

func lbPoolMembersWeightWarning(desired []lbPoolMemberSpec, algorithm string) diag.Diagnostics {
	if algorithm == isLBPoolAlgorithmWeightedRR {
		return nil
	}
	for _, spec := range desired {
		if spec.Weight != lbPoolMemberDefaultWeight {
			return diag.Diagnostics{{
				Severity: diag.Warning,
				Summary:  "Load balancer pool member weight is not used",
				Detail:   fmt.Sprintf("The pool algorithm is %s. Member weights are sent only if it is %s.", algorithm, isLBPoolAlgorithmWeightedRR),
			}}
		}
	}
	return nil
}

// lbPoolMembersCreateWarning turns errors into warnings.
func lbPoolMembersCreateWarning(diags diag.Diagnostics) diag.Diagnostics {
	warnings := make(diag.Diagnostics, 0, len(diags))
	for _, item := range diags {
		if item.Severity == diag.Error {
			item = diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Load balancer pool members were created, but they are not confirmed to be ready",
				Detail: "The pool may not serve traffic yet. Check the status of the load balancer and its members, and run terraform plan. " +
					"This is not an error because Terraform would then delete and create all members in the next apply.\n\n" + item.Summary,
			}
		}
		warnings = append(warnings, item)
	}
	return warnings
}

// checkLBPoolMembersEmptyAllowed protects a pool from losing all members by
// accident, for example when a dynamic block iterates over an empty list.
func checkLBPoolMembersEmptyAllowed(count int, allowEmpty bool) error {
	if count > 0 || allowEmpty {
		return nil
	}
	return fmt.Errorf("there are no %s blocks, which would leave the load balancer pool without members. Set %s = true if this is intended",
		isLBPoolMembersMembers, isLBPoolMembersAllowEmpty)
}

func resourceIBMISLBPoolMembersCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sess, err := vpcClient(meta)
	if err != nil {
		return lbPoolMembersError(err, "create", "initialize-client")
	}
	poolID, err := getPoolId(d.Get(isLBPoolID).(string))
	if err != nil {
		return lbPoolMembersError(err, "create", "sep-id-parts")
	}
	client := &lbPoolMembersClient{sess: sess, lbID: d.Get(isLBID).(string), poolID: poolID, timeout: d.Timeout(schema.TimeoutCreate)}
	desired := expandLBPoolMemberSpecs(d)
	if err = checkLBPoolMembersEmptyAllowed(len(desired), d.Get(isLBPoolMembersAllowEmpty).(bool)); err != nil {
		return lbPoolMembersError(err, "create", "empty-members")
	}

	isLBKey := "load_balancer_key_" + client.lbID
	conns.IbmMutexKV.Lock(isLBKey)
	defer conns.IbmMutexKV.Unlock(isLBKey)

	snapshot, err := client.settle(ctx, lbSettleOptions{})
	if err != nil {
		return lbPoolMembersError(err, "create", "wait-before")
	}
	if err = checkLBPoolNotInstanceGroupManaged(snapshot.Pool); err != nil {
		return lbPoolMembersError(err, "create", "instance-group")
	}
	id := fmt.Sprintf("%s/%s", client.lbID, client.poolID)
	if len(snapshot.Members) > 0 {
		err = fmt.Errorf("load balancer pool (%s) already has %d member(s). Creating %s would delete them. "+
			"To manage the existing members, import them with the id %q. "+
			"If ibm_is_lb_pool_member resources manage them, first remove those from the state without destroying them",
			client.poolID, len(snapshot.Members), isLBPoolMembersResource, id)
		return lbPoolMembersError(err, "create", "pool-not-empty")
	}
	client.algorithm = core.StringNilMapper(snapshot.Pool.Algorithm)

	if len(desired) > 0 {
		if _, err = client.replace(ctx, desired); err != nil {
			return lbPoolMembersError(err, "create", "replace-members")
		}
	}
	d.SetId(id)

	// The members exist from here on. An error would make Terraform taint the
	// resource, and the next apply would empty the pool and fill it again. So
	// everything that fails from here on is reported as a warning.
	diags := lbPoolMembersWeightWarning(desired, client.algorithm)
	if len(desired) > 0 {
		if _, err = client.settle(ctx, lbSettleOptions{AfterMutation: true, FailOnFailedMember: true}); err != nil {
			diags = append(diags, lbPoolMembersCreateWarning(lbPoolMembersError(err, "create", "wait-after"))...)
		}
	}
	return append(diags, lbPoolMembersCreateWarning(resourceIBMISLBPoolMembersRead(ctx, d, meta))...)
}

func resourceIBMISLBPoolMembersRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	parts, err := parseLBCompositeID(d.Id(), 2, isLBPoolMembersIDFormat)
	if err != nil {
		return lbPoolMembersError(err, "read", "sep-id-parts")
	}
	lbID, poolID := parts[0], parts[1]
	sess, err := vpcClient(meta)
	if err != nil {
		return lbPoolMembersError(err, "read", "initialize-client")
	}

	live, err := listLBPoolMembers(ctx, sess, lbID, poolID)
	if err != nil {
		if errors.Is(err, errLBPoolNotFound) {
			d.SetId("")
			return nil
		}
		return lbPoolMembersError(err, "read", "list-members")
	}
	members, details, err := flattenLBPoolMembers(live, expandLBPoolMemberSpecs(d))
	if err != nil {
		return lbPoolMembersError(err, "read", "flatten-members")
	}

	// The CRN never changes, so it is read only once.
	relatedCRN := d.Get(flex.RelatedCRN).(string)
	if relatedCRN == "" {
		lb, response, err := sess.GetLoadBalancerWithContext(ctx, &vpcv1.GetLoadBalancerOptions{ID: &lbID})
		if err != nil {
			if lbResponseIs(response, http.StatusNotFound) {
				d.SetId("")
				return nil
			}
			return lbPoolMembersError(fmt.Errorf("GetLoadBalancerWithContext failed: %w", err), "read", "get-load-balancer")
		}
		relatedCRN = core.StringNilMapper(lb.CRN)
	}

	for _, attribute := range []struct {
		name  string
		value interface{}
	}{
		{isLBID, lbID},
		{isLBPoolID, poolID},
		{isLBPoolMembersMembers, members},
		{isLBPoolMembersDetails, details},
		{flex.RelatedCRN, relatedCRN},
	} {
		if err = d.Set(attribute.name, attribute.value); err != nil {
			return lbPoolMembersError(fmt.Errorf("error setting %s: %w", attribute.name, err), "read", "set-"+attribute.name)
		}
	}
	return nil
}

// flattenLBPoolMembers converts the live members to the member blocks and to
// member_details. known holds the member blocks from the configuration or the
// state. They decide the form of a target that has several (a reserved IP has an
// id and an address), and the weight where the API returns none.
func flattenLBPoolMembers(live []vpcv1.LoadBalancerPoolMember, known []lbPoolMemberSpec) (members, details []interface{}, err error) {
	sorted := append([]vpcv1.LoadBalancerPoolMember{}, live...)
	sort.Slice(sorted, func(i, j int) bool {
		return core.StringNilMapper(sorted[i].ID) < core.StringNilMapper(sorted[j].ID)
	})

	members = make([]interface{}, 0, len(sorted))
	details = make([]interface{}, 0, len(sorted))
	for _, member := range sorted {
		target, err := lbPoolMemberLiveTarget(member)
		if err != nil {
			return nil, nil, err
		}
		spec := lbPoolMemberSpec{
			Port:   int64(flex.IntValue(member.Port)),
			Weight: lbPoolMemberDefaultWeight,
			Target: canonicalLBPoolMemberTarget(target),
		}
		for _, candidate := range known {
			if !candidate.Target.matches(target) {
				continue
			}
			spec.Target = candidate.Target
			if candidate.Port == spec.Port {
				spec.Weight = candidate.Weight
				break
			}
		}
		if member.Weight != nil {
			spec.Weight = *member.Weight
		}
		members = append(members, spec.toMap())

		createdAt := ""
		if member.CreatedAt != nil {
			createdAt = member.CreatedAt.String()
		}
		details = append(details, map[string]interface{}{
			"id":                             core.StringNilMapper(member.ID),
			isLBPoolMemberHref:               core.StringNilMapper(member.Href),
			"created_at":                     createdAt,
			isLBPoolMemberHealth:             core.StringNilMapper(member.Health),
			isLBPoolMemberProvisioningStatus: core.StringNilMapper(member.ProvisioningStatus),
			isLBPoolMemberPort:               flex.IntValue(member.Port),
			isLBPoolMemberWeight:             flex.IntValue(member.Weight),
			isLBPoolMemberTargetID:           core.StringNilMapper(target.ID),
			isLBPoolMemberTargetAddress:      core.StringNilMapper(target.Address),
			isLBPoolMembersTargetFqdn:        core.StringNilMapper(target.Fqdn),
		})
	}
	return members, details, nil
}

func resourceIBMISLBPoolMembersUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if !d.HasChange(isLBPoolMembersMembers) {
		return resourceIBMISLBPoolMembersRead(ctx, d, meta)
	}
	parts, err := parseLBCompositeID(d.Id(), 2, isLBPoolMembersIDFormat)
	if err != nil {
		return lbPoolMembersError(err, "update", "sep-id-parts")
	}
	sess, err := vpcClient(meta)
	if err != nil {
		return lbPoolMembersError(err, "update", "initialize-client")
	}
	client := &lbPoolMembersClient{sess: sess, lbID: parts[0], poolID: parts[1], timeout: d.Timeout(schema.TimeoutUpdate)}
	desired := expandLBPoolMemberSpecs(d)
	if err = checkLBPoolMembersEmptyAllowed(len(desired), d.Get(isLBPoolMembersAllowEmpty).(bool)); err != nil {
		return lbPoolMembersError(err, "update", "empty-members")
	}

	isLBKey := "load_balancer_key_" + client.lbID
	conns.IbmMutexKV.Lock(isLBKey)
	defer conns.IbmMutexKV.Unlock(isLBKey)

	snapshot, err := client.settle(ctx, lbSettleOptions{})
	if err != nil {
		return lbPoolMembersError(err, "update", "wait-before")
	}
	if err = checkLBPoolNotInstanceGroupManaged(snapshot.Pool); err != nil {
		return lbPoolMembersError(err, "update", "instance-group")
	}
	client.algorithm = core.StringNilMapper(snapshot.Pool.Algorithm)

	plan, err := planLBPoolMembers(desired, snapshot.Members)
	if err != nil {
		return lbPoolMembersError(err, "update", "plan-members")
	}
	log.Printf("[DEBUG] Load balancer pool (%s) members: replace=%t patch=%d create=%d delete=%d",
		client.poolID, plan.Replace, len(plan.Patches), len(plan.Creates), len(plan.Deletes))
	if err = client.apply(ctx, plan, desired, snapshot.Members); err != nil {
		return lbPoolMembersError(err, "update", "apply-members")
	}

	return append(lbPoolMembersWeightWarning(desired, client.algorithm), resourceIBMISLBPoolMembersRead(ctx, d, meta)...)
}

func resourceIBMISLBPoolMembersDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	parts, err := parseLBCompositeID(d.Id(), 2, isLBPoolMembersIDFormat)
	if err != nil {
		return lbPoolMembersError(err, "delete", "sep-id-parts")
	}
	sess, err := vpcClient(meta)
	if err != nil {
		return lbPoolMembersError(err, "delete", "initialize-client")
	}
	client := &lbPoolMembersClient{sess: sess, lbID: parts[0], poolID: parts[1], timeout: d.Timeout(schema.TimeoutDelete)}

	isLBKey := "load_balancer_key_" + client.lbID
	conns.IbmMutexKV.Lock(isLBKey)
	defer conns.IbmMutexKV.Unlock(isLBKey)

	snapshot, err := client.settle(ctx, lbSettleOptions{TolerateFailedLB: true, IgnoreMembers: true})
	if err == nil {
		if err = checkLBPoolNotInstanceGroupManaged(snapshot.Pool); err != nil {
			// The members belong to the instance group now: leave them alone.
			d.SetId("")
			return diag.Diagnostics{{
				Severity: diag.Warning,
				Summary:  "Load balancer pool members were not deleted",
				Detail:   err.Error(),
			}}
		}
		if len(snapshot.Members) > 0 {
			err = client.removeAll(ctx, snapshot.Members, true)
		}
	}
	if err != nil && !errors.Is(err, errLBPoolNotFound) {
		return lbPoolMembersError(err, "delete", "remove-members")
	}
	d.SetId("")
	return nil
}

func resourceIBMISLBPoolMembersCustomizeDiff(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	if err := validateLBPoolMembersConfig(diff.GetRawConfig()); err != nil {
		return err
	}
	if diff.Id() != "" && (diff.HasChange(isLBPoolMembersMembers) || !diff.NewValueKnown(isLBPoolMembersMembers)) {
		return diff.SetNewComputed(isLBPoolMembersDetails)
	}
	return nil
}

// validateLBPoolMembersConfig checks what the schema cannot express: an empty
// set must be intended, each member has exactly one target, and there are no
// duplicate members. Values that are not known yet are accepted.
func validateLBPoolMembersConfig(config cty.Value) error {
	if config.IsNull() || !config.IsKnown() {
		return nil
	}
	members := config.GetAttr(isLBPoolMembersMembers)
	if !members.IsKnown() {
		return nil
	}
	allowEmpty := config.GetAttr(isLBPoolMembersAllowEmpty)
	if allowEmpty.IsKnown() {
		count := 0
		if !members.IsNull() {
			count = members.LengthInt()
		}
		if err := checkLBPoolMembersEmptyAllowed(count, !allowEmpty.IsNull() && allowEmpty.True()); err != nil {
			return err
		}
	}
	if members.IsNull() {
		return nil
	}

	seen := map[string]bool{}
	for it := members.ElementIterator(); it.Next(); {
		_, member := it.Element()
		if member.IsNull() || !member.IsKnown() {
			continue
		}
		set, known := 0, true
		values := map[string]string{}
		for _, name := range []string{isLBPoolMemberTargetID, isLBPoolMemberTargetAddress, isLBPoolMembersTargetFqdn} {
			value := member.GetAttr(name)
			if !value.IsKnown() {
				known = false
				continue
			}
			if !value.IsNull() && value.AsString() != "" {
				set++
				values[name] = value.AsString()
			}
		}
		if set > 1 || (set == 0 && known) {
			return fmt.Errorf("each members block must set exactly one of %s, %s or %s, but one sets %d of them",
				isLBPoolMemberTargetAddress, isLBPoolMemberTargetID, isLBPoolMembersTargetFqdn, set)
		}

		port := member.GetAttr(isLBPoolMemberPort)
		if set != 1 || port.IsNull() || !port.IsKnown() {
			continue
		}
		portNumber, _ := port.AsBigFloat().Int64()
		spec := lbPoolMemberSpec{Port: portNumber, Target: lbPoolMemberTarget{
			ID:      values[isLBPoolMemberTargetID],
			Address: values[isLBPoolMemberTargetAddress],
			Fqdn:    values[isLBPoolMembersTargetFqdn],
		}}
		if seen[spec.key()] {
			return fmt.Errorf("two members blocks have the same target (%s) and port (%d)", spec.Target.key(), spec.Port)
		}
		seen[spec.key()] = true
	}
	return nil
}
