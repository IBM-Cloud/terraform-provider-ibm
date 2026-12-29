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
	isLBPoolMembersResource   = "ibm_is_lb_pool_members"
	isLBPoolMembersMembers    = "members"
	isLBPoolMembersAllowEmpty = "allow_empty"
	isLBPoolMembersDetails    = "member_details"
	isLBPoolMembersIDFormat   = "<lb_id>/<pool_id>"
	isLBPoolMembersTargetFqdn = "target_fqdn"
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
							Description:  "The weight of the member. A private path load balancer accepts a weight other than 50 only if the pool algorithm is weighted_round_robin or weighted_forwarding.",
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

// lbPoolMembersUnchanged reports whether the live members are exactly the wanted
// ones: the same targets, ports and weights. The API keeps a member with the same
// target and port when it gets a PUT, but every PUT starts a load balancer update,
// so an update that changes nothing must not send one. It compares with the live
// members, not with the Terraform state, which makes a retried update free of calls.
func lbPoolMembersUnchanged(desired []lbPoolMemberSpec, live []vpcv1.LoadBalancerPoolMember) (bool, error) {
	if len(desired) != len(live) {
		return false, nil
	}
	used := make([]bool, len(live))
	for _, spec := range desired {
		found := false
		for l, member := range live {
			target, err := lbPoolMemberLiveTarget(member)
			if err != nil {
				return false, err
			}
			if used[l] || member.Port == nil || *member.Port != spec.Port || !spec.Target.matches(target) {
				continue
			}
			// The API saves the weight of a private path load balancer with the
			// round_robin algorithm but does not return it: it cannot be compared.
			if member.Weight != nil && *member.Weight != spec.Weight {
				return false, nil
			}
			used[l], found = true, true
			break
		}
		if !found {
			return false, nil
		}
	}
	return true, nil
}

// lbPoolMembersClient groups what every API call of one operation needs.
type lbPoolMembersClient struct {
	sess    *vpcv1.VpcV1
	lbID    string
	poolID  string
	timeout time.Duration
}

func (c *lbPoolMembersClient) settle(ctx context.Context, opts lbSettleOptions) (*lbPoolSnapshot, error) {
	opts.Timeout = c.timeout
	return waitForLBPoolSettled(ctx, c.sess, c.lbID, c.poolID, opts)
}

// buildReplaceMembers returns the members of the PUT request. The weight is always
// sent, also if it is the default: the API keeps the old weight of a member that
// is sent without one. The slice is never nil: the SDK rejects nil, and sends []
// for an empty one.
func buildReplaceMembers(specs []lbPoolMemberSpec) []vpcv1.LoadBalancerPoolMemberPrototype {
	members := make([]vpcv1.LoadBalancerPoolMemberPrototype, 0, len(specs))
	for _, spec := range specs {
		members = append(members, vpcv1.LoadBalancerPoolMemberPrototype{
			Port:   core.Int64Ptr(spec.Port),
			Target: spec.Target.prototype(),
			Weight: core.Int64Ptr(spec.Weight),
		})
	}
	return members
}

// replace sends one PUT with the complete list of members.
func (c *lbPoolMembersClient) replace(ctx context.Context, specs []lbPoolMemberSpec) (*core.DetailedResponse, error) {
	_, response, err := c.sess.ReplaceLoadBalancerPoolMembersWithContext(ctx, &vpcv1.ReplaceLoadBalancerPoolMembersOptions{
		LoadBalancerID: &c.lbID,
		PoolID:         &c.poolID,
		Members:        buildReplaceMembers(specs),
	})
	if err != nil {
		hint := ""
		if len(specs) > 0 && lbResponseIs(response, http.StatusNotFound) {
			// The API answers a target that does not exist like a missing pool.
			hint = ": the pool or one of the targets was not found"
		}
		return response, fmt.Errorf("ReplaceLoadBalancerPoolMembersWithContext failed: %w%s", err, hint)
	}
	return response, nil
}

// setMembers replaces the members of the pool with specs, which can be empty, and
// waits until the pool settled. before are the members before the call.
// See checkMembersAfterUpdate for the errors.
func (c *lbPoolMembersClient) setMembers(ctx context.Context, specs []lbPoolMemberSpec, before []vpcv1.LoadBalancerPoolMember, deleting bool) error {
	response, err := c.replace(ctx, specs)
	if err != nil {
		if len(specs) == 0 && lbResponseIs(response, http.StatusNotFound) {
			// There is no target in the request: it is the pool that is gone.
			return fmt.Errorf("%w: %s", errLBPoolNotFound, err)
		}
		return err
	}
	snapshot, err := c.settle(ctx, lbSettleOptions{AfterMutation: true, TolerateFailedLB: deleting})
	if err != nil {
		return err
	}
	return checkMembersAfterUpdate(c.poolID, before, snapshot.Members, len(specs))
}

// checkMembersAfterUpdate returns an error if the pool does not have as many
// members as requested, for example because a member that had to be removed is
// still there as failed, or if a member failed that had not failed before. A
// member that was failed before and stays in the pool is not an error.
func checkMembersAfterUpdate(poolID string, before, after []vpcv1.LoadBalancerPoolMember, requested int) error {
	if len(after) != requested {
		ids := make([]string, 0, len(after))
		for _, member := range after {
			ids = append(ids, core.StringNilMapper(member.ID))
		}
		return fmt.Errorf("load balancer pool (%s) has %d member(s) %v after the update, but %d were requested",
			poolID, len(after), ids, requested)
	}
	failedBefore := map[string]bool{}
	for _, member := range before {
		if core.StringNilMapper(member.ProvisioningStatus) == vpcv1.LoadBalancerPoolMemberProvisioningStatusFailedConst {
			failedBefore[core.StringNilMapper(member.ID)] = true
		}
	}
	for _, member := range after {
		id := core.StringNilMapper(member.ID)
		if core.StringNilMapper(member.ProvisioningStatus) == vpcv1.LoadBalancerPoolMemberProvisioningStatusFailedConst && !failedBefore[id] {
			return fmt.Errorf("load balancer pool member (%s) is in failed provisioning status", id)
		}
	}
	return nil
}

// lbPoolWeightMayBeHidden reports whether the API could save a weight but not
// return it: only a weighted algorithm returns the weight of a private path load
// balancer. Only a weight other than the default can be hidden.
func lbPoolWeightMayBeHidden(algorithm string, specs []lbPoolMemberSpec) bool {
	if algorithm == vpcv1.LoadBalancerPoolAlgorithmWeightedRoundRobinConst || algorithm == vpcv1.LoadBalancerPoolAlgorithmWeightedForwardingConst {
		return false
	}
	for _, spec := range specs {
		if spec.Weight != lbPoolMemberDefaultWeight {
			return true
		}
	}
	return false
}

// validateWeights rejects a weight that a private path load balancer would save
// but not return. Terraform would show a change after every apply.
func validateWeights(lbID string, privatePath bool, algorithm string, specs []lbPoolMemberSpec) error {
	if !privatePath || !lbPoolWeightMayBeHidden(algorithm, specs) {
		return nil
	}
	return fmt.Errorf("the pool algorithm of private path load balancer (%s) is %s, which does not use member weights. "+
		"Leave the weight of every member at %d, or use the %s or %s algorithm",
		lbID, algorithm, lbPoolMemberDefaultWeight,
		vpcv1.LoadBalancerPoolAlgorithmWeightedRoundRobinConst, vpcv1.LoadBalancerPoolAlgorithmWeightedForwardingConst)
}

// checkWeights reads the load balancer, only if a weight could be hidden, and
// calls validateWeights.
func (c *lbPoolMembersClient) checkWeights(ctx context.Context, desired []lbPoolMemberSpec, algorithm string) error {
	if !lbPoolWeightMayBeHidden(algorithm, desired) {
		return nil
	}
	lb, _, err := c.sess.GetLoadBalancerWithContext(ctx, &vpcv1.GetLoadBalancerOptions{ID: &c.lbID})
	if err != nil {
		return fmt.Errorf("GetLoadBalancerWithContext failed: %w", err)
	}
	return validateWeights(c.lbID, lb.IsPrivatePath != nil && *lb.IsPrivatePath, algorithm, desired)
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

// checkLBPoolEmpty rejects a pool that has members: creating the resource would
// delete them. id is the import id of the resource.
func checkLBPoolEmpty(poolID string, members int, id string) error {
	if members == 0 {
		return nil
	}
	return fmt.Errorf("load balancer pool (%s) already has %d member(s). Creating %s would delete them. "+
		"To manage the existing members, import them with the id %q. "+
		"If ibm_is_lb_pool_member resources manage them, first remove those from the state without destroying them",
		poolID, members, isLBPoolMembersResource, id)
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
	if err = checkLBPoolEmpty(client.poolID, len(snapshot.Members), id); err != nil {
		return lbPoolMembersError(err, "create", "pool-not-empty")
	}
	if err = client.checkWeights(ctx, desired, core.StringNilMapper(snapshot.Pool.Algorithm)); err != nil {
		return lbPoolMembersError(err, "create", "weight")
	}

	if len(desired) > 0 {
		if _, err = client.replace(ctx, desired); err != nil {
			return lbPoolMembersError(err, "create", "replace-members")
		}
	}
	d.SetId(id)

	// The members exist from here on. An error would make Terraform taint the
	// resource, and the next apply would empty the pool and fill it again. So
	// everything that fails from here on is reported as a warning.
	var diags diag.Diagnostics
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
// id and an address). A weight that the API does not return is the default one.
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
	// Before the comparison: a weight that the API would hide looks unchanged.
	if err = client.checkWeights(ctx, desired, core.StringNilMapper(snapshot.Pool.Algorithm)); err != nil {
		return lbPoolMembersError(err, "update", "weight")
	}

	unchanged, err := lbPoolMembersUnchanged(desired, snapshot.Members)
	if err != nil {
		return lbPoolMembersError(err, "update", "compare-members")
	}
	if unchanged {
		log.Printf("[DEBUG] Load balancer pool (%s) already has the wanted members", client.poolID)
	} else if err = client.setMembers(ctx, desired, snapshot.Members, false); err != nil {
		return lbPoolMembersError(err, "update", "replace-members")
	}

	return resourceIBMISLBPoolMembersRead(ctx, d, meta)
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
			err = client.setMembers(ctx, nil, snapshot.Members, true)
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
