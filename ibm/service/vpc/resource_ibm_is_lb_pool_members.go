// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	isLBPoolMembers             = "members"
	isLBPoolMemberTargetFqdn    = "target_fqdn"
	isLBPoolMemberDefaultWeight = 50
	isLBPoolMembersPending      = "pending"
	isLBPoolMembersDone         = "done"
)

func ResourceIBMISLBPoolMembers() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMISLBPoolMembersCreate,
		ReadContext:   resourceIBMISLBPoolMembersRead,
		UpdateContext: resourceIBMISLBPoolMembersUpdate,
		DeleteContext: resourceIBMISLBPoolMembersDelete,
		Importer:      &schema.ResourceImporter{},
		CustomizeDiff: resourceIBMISLBPoolMembersValidateTargets,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			isLBID: {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Load balancer ID",
			},

			isLBPoolID: {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, o, n string, d *schema.ResourceData) bool {
					// ibm_is_lb_pool exports its id as <lb_id>/<pool_id>, the state holds only the pool id
					poolID, err := getPoolId(n)
					return o != "" && err == nil && poolID == o
				},
				Description: "Load balancer pool ID",
			},

			isLBPoolMembers: {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "The complete set of members of the load balancer pool. Members that are not in this set are removed from the pool.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						isLBPoolMemberPort: {
							Type:         schema.TypeInt,
							Required:     true,
							ValidateFunc: validate.InvokeValidator("ibm_is_lb_pool_members", isLBPoolMemberPort),
							Description:  "The port the member receives load balancer traffic on",
						},
						isLBPoolMemberTargetAddress: {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "The IP address of the pool member",
						},
						isLBPoolMemberTargetID: {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "The unique identifier of the virtual server instance, reserved IP, or application load balancer to target",
						},
						isLBPoolMemberTargetFqdn: {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "The fully qualified domain name (FQDN) to target. The load balancer must have fqdn_pool_members_supported set to true.",
						},
						isLBPoolMemberWeight: {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      isLBPoolMemberDefaultWeight,
							ValidateFunc: validate.InvokeValidator("ibm_is_lb_pool_members", isLBPoolMemberWeight),
							Description:  "The weight of the member. Applicable only if the pool algorithm is weighted_round_robin.",
						},
					},
				},
			},

			flex.RelatedCRN: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The crn of the LB resource",
			},
		},
	}
}

func ResourceIBMISLBPoolMembersValidator() *validate.ResourceValidator {

	validateSchema := make([]validate.ValidateSchema, 0)
	validateSchema = append(validateSchema,
		validate.ValidateSchema{
			Identifier:                 isLBPoolMemberPort,
			ValidateFunctionIdentifier: validate.IntBetween,
			Type:                       validate.TypeInt,
			Required:                   true,
			MinValue:                   "1",
			MaxValue:                   "65535"})
	validateSchema = append(validateSchema,
		validate.ValidateSchema{
			Identifier:                 isLBPoolMemberWeight,
			ValidateFunctionIdentifier: validate.IntBetween,
			Type:                       validate.TypeInt,
			Optional:                   true,
			MinValue:                   "0",
			MaxValue:                   "100"})

	ibmISLBPoolMembersResourceValidator := validate.ResourceValidator{ResourceName: "ibm_is_lb_pool_members", Schema: validateSchema}
	return &ibmISLBPoolMembersResourceValidator
}

// resourceIBMISLBPoolMembersValidateTargets checks at plan time that every member has exactly one target.
// ExactlyOneOf cannot be used for attributes nested in a set.
func resourceIBMISLBPoolMembersValidateTargets(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	rawConfig := diff.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	members := rawConfig.GetAttr(isLBPoolMembers)
	if members.IsNull() || !members.IsKnown() {
		return nil
	}
	for it := members.ElementIterator(); it.Next(); {
		_, member := it.Element()
		if member.IsNull() || !member.IsKnown() {
			continue
		}
		set, unknown := 0, 0
		for _, key := range []string{isLBPoolMemberTargetAddress, isLBPoolMemberTargetID, isLBPoolMemberTargetFqdn} {
			value := member.GetAttr(key)
			if !value.IsKnown() {
				unknown++
			} else if !value.IsNull() && value.AsString() != "" {
				set++
			}
		}
		if set > 1 || (set == 0 && unknown == 0) {
			return fmt.Errorf("[ERROR] each %s block must have exactly one of %s, %s or %s", isLBPoolMembers, isLBPoolMemberTargetAddress, isLBPoolMemberTargetID, isLBPoolMemberTargetFqdn)
		}
	}
	return nil
}

func resourceIBMISLBPoolMembersCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	lbID := d.Get(isLBID).(string)
	lbPoolID, err := getPoolId(d.Get(isLBPoolID).(string))
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "create", "sep-id-parts").GetDiag()
	}

	members, err := expandLBPoolMembers(d.Get(isLBPoolMembers).(*schema.Set).List())
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "create", "expand-members").GetDiag()
	}

	if diags := lbPoolMembersReplace(context, d, meta, lbID, lbPoolID, members, "create", d.Timeout(schema.TimeoutCreate)); diags != nil {
		return diags
	}
	return resourceIBMISLBPoolMembersRead(context, d, meta)
}

func resourceIBMISLBPoolMembersUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	lbID, lbPoolID, err := lbPoolMembersIDParts(d.Id())
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "update", "sep-id-parts").GetDiag()
	}

	if d.HasChange(isLBPoolMembers) {
		members, err := expandLBPoolMembers(d.Get(isLBPoolMembers).(*schema.Set).List())
		if err != nil {
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "update", "expand-members").GetDiag()
		}
		if diags := lbPoolMembersReplace(context, d, meta, lbID, lbPoolID, members, "update", d.Timeout(schema.TimeoutUpdate)); diags != nil {
			return diags
		}
	}
	return resourceIBMISLBPoolMembersRead(context, d, meta)
}

func resourceIBMISLBPoolMembersDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	lbID, lbPoolID, err := lbPoolMembersIDParts(d.Id())
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "delete", "sep-id-parts").GetDiag()
	}

	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "delete", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	collection, response, err := sess.ListLoadBalancerPoolMembersWithContext(context, &vpcv1.ListLoadBalancerPoolMembersOptions{
		LoadBalancerID: &lbID,
		PoolID:         &lbPoolID,
	})
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ListLoadBalancerPoolMembersWithContext failed: %s", err.Error()), "ibm_is_lb_pool_members", "delete")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	// Nothing to remove, do not trigger a load balancer update
	if len(collection.Members) > 0 {
		if diags := lbPoolMembersReplace(context, d, meta, lbID, lbPoolID, []vpcv1.LoadBalancerPoolMemberPrototype{}, "delete", d.Timeout(schema.TimeoutDelete)); diags != nil {
			return diags
		}
	}

	d.SetId("")
	return nil
}

// lbPoolMembersReplace replaces all the members of the pool in a single load balancer update.
// members must not be nil, an empty slice removes all the members.
func lbPoolMembersReplace(context context.Context, d *schema.ResourceData, meta interface{}, lbID, lbPoolID string, members []vpcv1.LoadBalancerPoolMemberPrototype, operation string, timeout time.Duration) diag.Diagnostics {
	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", operation, "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	isLBKey := "load_balancer_key_" + lbID
	conns.IbmMutexKV.Lock(isLBKey)
	defer conns.IbmMutexKV.Unlock(isLBKey)

	_, err = isWaitForLBPoolActive(sess, lbID, lbPoolID, timeout)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("isWaitForLBPoolActive failed: %s", err.Error()), "ibm_is_lb_pool_members", operation)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	_, err = isWaitForLBAvailable(sess, lbID, timeout)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("isWaitForLBAvailable failed: %s", err.Error()), "ibm_is_lb_pool_members", operation)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	_, _, err = sess.ReplaceLoadBalancerPoolMembersWithContext(context, &vpcv1.ReplaceLoadBalancerPoolMembersOptions{
		LoadBalancerID: &lbID,
		PoolID:         &lbPoolID,
		Members:        members,
	})
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ReplaceLoadBalancerPoolMembersWithContext failed: %s", err.Error()), "ibm_is_lb_pool_members", operation)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	// The members are replaced from here on, keep the resource in state even if one of the waits fails
	d.SetId(fmt.Sprintf("%s/%s", lbID, lbPoolID))

	_, err = isWaitForLBPoolMembersSettled(sess, lbID, lbPoolID, timeout)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("isWaitForLBPoolMembersSettled failed: %s", err.Error()), "ibm_is_lb_pool_members", operation)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	_, err = isWaitForLBPoolActive(sess, lbID, lbPoolID, timeout)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("isWaitForLBPoolActive failed: %s", err.Error()), "ibm_is_lb_pool_members", operation)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	_, err = isWaitForLBAvailable(sess, lbID, timeout)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("isWaitForLBAvailable failed: %s", err.Error()), "ibm_is_lb_pool_members", operation)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	return nil
}

// isWaitForLBPoolMembersSettled waits until no member of the pool is being created, updated or deleted.
func isWaitForLBPoolMembersSettled(sess *vpcv1.VpcV1, lbID, lbPoolID string, timeout time.Duration) (interface{}, error) {
	log.Printf("Waiting for the members of load balancer pool (%s) to be available.", lbPoolID)

	stateConf := &resource.StateChangeConf{
		Pending:    []string{isLBPoolMembersPending},
		Target:     []string{isLBPoolMembersDone},
		Refresh:    isLBPoolMembersRefreshFunc(sess, lbID, lbPoolID),
		Timeout:    timeout,
		Delay:      10 * time.Second,
		MinTimeout: 10 * time.Second,
	}

	return stateConf.WaitForState()
}

func isLBPoolMembersRefreshFunc(sess *vpcv1.VpcV1, lbID, lbPoolID string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		collection, response, err := sess.ListLoadBalancerPoolMembers(&vpcv1.ListLoadBalancerPoolMembersOptions{
			LoadBalancerID: &lbID,
			PoolID:         &lbPoolID,
		})
		if err != nil {
			return nil, "", fmt.Errorf("[ERROR] Error Listing Load Balancer Pool Members: %s\n%s", err, response)
		}
		for _, member := range collection.Members {
			// create_pending, update_pending, delete_pending and maintenance_pending
			if member.ProvisioningStatus != nil && strings.HasSuffix(*member.ProvisioningStatus, "_pending") {
				return collection, isLBPoolMembersPending, nil
			}
		}
		return collection, isLBPoolMembersDone, nil
	}
}

func resourceIBMISLBPoolMembersRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	lbID, lbPoolID, err := lbPoolMembersIDParts(d.Id())
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "sep-id-parts").GetDiag()
	}

	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	collection, response, err := sess.ListLoadBalancerPoolMembersWithContext(context, &vpcv1.ListLoadBalancerPoolMembersOptions{
		LoadBalancerID: &lbID,
		PoolID:         &lbPoolID,
	})
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ListLoadBalancerPoolMembersWithContext failed: %s", err.Error()), "ibm_is_lb_pool_members", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	members, err := flattenLBPoolMembers(collection.Members, d.Get(isLBPoolMembers).(*schema.Set).List())
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "flatten-members").GetDiag()
	}
	if err = d.Set(isLBPoolMembers, members); err != nil {
		err = fmt.Errorf("Error setting members: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "set-members").GetDiag()
	}
	if err = d.Set(isLBID, lbID); err != nil {
		err = fmt.Errorf("Error setting lb: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "set-lb").GetDiag()
	}
	if err = d.Set(isLBPoolID, lbPoolID); err != nil {
		err = fmt.Errorf("Error setting pool: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "set-pool").GetDiag()
	}

	lb, _, err := sess.GetLoadBalancerWithContext(context, &vpcv1.GetLoadBalancerOptions{ID: &lbID})
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetLoadBalancerWithContext failed: %s", err.Error()), "ibm_is_lb_pool_members", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	if err = d.Set(flex.RelatedCRN, lb.CRN); err != nil {
		err = fmt.Errorf("Error setting related_crn: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_members", "read", "set-related_crn").GetDiag()
	}
	return nil
}

func lbPoolMembersIDParts(id string) (string, string, error) {
	parts, err := flex.IdParts(id)
	if err != nil {
		return "", "", err
	}
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("[ERROR] Incorrect ID %s: ID should be a combination of loadBalancerID/poolID", id)
	}
	return parts[0], parts[1], nil
}

func expandLBPoolMembers(configured []interface{}) ([]vpcv1.LoadBalancerPoolMemberPrototype, error) {
	members := make([]vpcv1.LoadBalancerPoolMemberPrototype, 0, len(configured))
	for _, item := range configured {
		member := item.(map[string]interface{})
		port := int64(member[isLBPoolMemberPort].(int))

		target := &vpcv1.LoadBalancerPoolMemberTargetPrototype{}
		if address := member[isLBPoolMemberTargetAddress].(string); address != "" {
			target.Address = &address
		} else if fqdn := member[isLBPoolMemberTargetFqdn].(string); fqdn != "" {
			target.Fqdn = &fqdn
		} else if id := member[isLBPoolMemberTargetID].(string); id != "" {
			target.ID = &id
		} else {
			return nil, fmt.Errorf("[ERROR] the member with port %d has no target", port)
		}

		prototype := vpcv1.LoadBalancerPoolMemberPrototype{
			Port:   &port,
			Target: target,
		}
		// The API rejects a weight unless the pool algorithm is weighted_round_robin, so the
		// default is left out. The API then applies the same default where a weight is applicable.
		if weight := int64(member[isLBPoolMemberWeight].(int)); weight != isLBPoolMemberDefaultWeight {
			prototype.Weight = &weight
		}
		members = append(members, prototype)
	}
	return members, nil
}

// flattenLBPoolMembers converts the members returned by the API. The API can return both an address and
// an id for the same target (a reserved IP, for example), and leaves out the weight if it is not applicable.
// The known members (from configuration or state) decide which form is kept, so that no false diff is shown.
func flattenLBPoolMembers(members []vpcv1.LoadBalancerPoolMember, known []interface{}) ([]map[string]interface{}, error) {
	result := make([]map[string]interface{}, 0, len(members))
	for _, member := range members {
		target, ok := member.Target.(*vpcv1.LoadBalancerPoolMemberTarget)
		if !ok || target == nil {
			return nil, fmt.Errorf("[ERROR] unexpected target type returned by API")
		}
		port := flex.IntValue(member.Port)

		flattened := map[string]interface{}{
			isLBPoolMemberPort:   port,
			isLBPoolMemberWeight: isLBPoolMemberDefaultWeight,
		}
		targetKey, targetValue := "", ""
		for _, item := range known {
			knownMember := item.(map[string]interface{})
			key, value := matchLBPoolMemberTarget(target, knownMember)
			if key == "" {
				continue
			}
			targetKey, targetValue = key, value
			if knownMember[isLBPoolMemberPort].(int) == port {
				flattened[isLBPoolMemberWeight] = knownMember[isLBPoolMemberWeight]
				break
			}
		}
		if targetKey == "" {
			switch {
			case target.Address != nil:
				targetKey, targetValue = isLBPoolMemberTargetAddress, *target.Address
			case target.Fqdn != nil:
				targetKey, targetValue = isLBPoolMemberTargetFqdn, *target.Fqdn
			case target.ID != nil:
				targetKey, targetValue = isLBPoolMemberTargetID, *target.ID
			}
		}
		if targetKey != "" {
			flattened[targetKey] = targetValue
		}
		if member.Weight != nil {
			flattened[isLBPoolMemberWeight] = flex.IntValue(member.Weight)
		}
		result = append(result, flattened)
	}
	return result, nil
}

// matchLBPoolMemberTarget returns the target attribute of the known member, and its value, if it refers to the given target.
func matchLBPoolMemberTarget(target *vpcv1.LoadBalancerPoolMemberTarget, known map[string]interface{}) (string, string) {
	for key, actual := range map[string]*string{
		isLBPoolMemberTargetAddress: target.Address,
		isLBPoolMemberTargetFqdn:    target.Fqdn,
		isLBPoolMemberTargetID:      target.ID,
	} {
		if value := known[key].(string); value != "" && actual != nil && strings.EqualFold(value, *actual) {
			return key, value
		}
	}
	return "", ""
}
