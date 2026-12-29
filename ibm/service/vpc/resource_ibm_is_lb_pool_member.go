// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	isLBPoolID                       = "pool"
	isLBPoolMemberPort               = "port"
	isLBPoolMemberTargetAddress      = "target_address"
	isLBPoolMemberTargetID           = "target_id"
	isLBPoolMemberWeight             = "weight"
	isLBPoolMemberProvisioningStatus = "provisioning_status"
	isLBPoolMemberHealth             = "health"
	isLBPoolMemberHref               = "href"
	isLBPoolMemberIDFormat           = "<lb_id>/<pool_id>/<member_id>"
)

func ResourceIBMISLBPoolMember() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMISLBPoolMemberCreate,
		ReadContext:   resourceIBMISLBPoolMemberRead,
		UpdateContext: resourceIBMISLBPoolMemberUpdate,
		DeleteContext: resourceIBMISLBPoolMemberDelete,
		Importer:      &schema.ResourceImporter{},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			isLBPoolID: {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				DiffSuppressFunc: suppressLBPoolIDDiff,
				Description:      "Load balancer pool ID",
			},

			isLBID: {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Load balancer ID",
			},

			isLBPoolMemberPort: {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Load Balancer Pool port",
			},

			isLBPoolMemberTargetAddress: {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{isLBPoolMemberTargetAddress, isLBPoolMemberTargetID, "target_fqdn"},
				Description:  "Load balancer pool member target address",
			},
			"target_fqdn": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{isLBPoolMemberTargetAddress, isLBPoolMemberTargetID, "target_fqdn"},
				Description:  "The fully qualified domain name (FQDN) to target. The load balancer must have fqdn_pool_members_supported set to true. Member health checks will fail if the FQDN cannot be resolved.",
			},

			isLBPoolMemberTargetID: {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{isLBPoolMemberTargetAddress, isLBPoolMemberTargetID, "target_fqdn"},
				Description:  "Load balancer pool member target id",
			},

			isLBPoolMemberWeight: {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.InvokeValidator("ibm_is_lb_pool_member", isLBPoolMemberWeight),
				Description:  "Load balancer pool member weight",
			},

			isLBPoolMemberProvisioningStatus: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Load balancer Pool member provisioning status",
			},

			isLBPoolMemberHealth: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "LB Pool member health",
			},

			isLBPoolMemberHref: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "LB pool member Href value",
			},

			flex.RelatedCRN: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The crn of the LB resource",
			},
		},
	}
}

func ResourceIBMISLBPoolMemberValidator() *validate.ResourceValidator {

	validateSchema := make([]validate.ValidateSchema, 0)
	validateSchema = append(validateSchema,
		validate.ValidateSchema{
			Identifier:                 isLBPoolMemberWeight,
			ValidateFunctionIdentifier: validate.IntBetween,
			Type:                       validate.TypeInt,
			Optional:                   true,
			MinValue:                   "0",
			MaxValue:                   "100"})

	ibmISLBResourceValidator := validate.ResourceValidator{ResourceName: "ibm_is_lb_pool_member", Schema: validateSchema}
	return &ibmISLBResourceValidator
}

func resourceIBMISLBPoolMemberCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {

	log.Printf("[DEBUG] LB pool member create")
	lbPoolID, err := getPoolId(d.Get(isLBPoolID).(string))
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "create", "sep-id-parts").GetDiag()
	}

	lbID := d.Get(isLBID).(string)
	port := d.Get(isLBPoolMemberPort).(int)
	port64 := int64(port)

	isLBKey := "load_balancer_key_" + lbID
	conns.IbmMutexKV.Lock(isLBKey)
	defer conns.IbmMutexKV.Unlock(isLBKey)

	diag := lbpMemberCreate(context, d, meta, lbID, lbPoolID, port64)
	if diag != nil {
		return diag
	}

	return resourceIBMISLBPoolMemberRead(context, d, meta)
}

func lbpMemberCreate(context context.Context, d *schema.ResourceData, meta interface{}, lbID, lbPoolID string, port int64) diag.Diagnostics {
	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "create", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	_, err = waitForLBPoolSettled(context, sess, lbID, lbPoolID, lbSettleOptions{
		Timeout:          d.Timeout(schema.TimeoutCreate),
		TolerateFailedLB: true,
		IgnoreMembers:    true,
	})
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForLBPoolSettled failed: %s", err.Error()), "ibm_is_lb_pool_member", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	options := &vpcv1.CreateLoadBalancerPoolMemberOptions{
		LoadBalancerID: &lbID,
		PoolID:         &lbPoolID,
		Port:           &port,
	}

	if _, ok := d.GetOk(isLBPoolMemberTargetAddress); ok {
		targetAddress := d.Get(isLBPoolMemberTargetAddress).(string)
		target := &vpcv1.LoadBalancerPoolMemberTargetPrototype{
			Address: &targetAddress,
		}
		options.Target = target
	} else if _, ok := d.GetOk("target_fqdn"); ok {
		targetFqdn := d.Get("target_fqdn").(string)
		target := &vpcv1.LoadBalancerPoolMemberTargetPrototype{
			Fqdn: &targetFqdn,
		}
		options.Target = target
	} else {
		targetID := d.Get(isLBPoolMemberTargetID).(string)
		target := &vpcv1.LoadBalancerPoolMemberTargetPrototype{
			ID: &targetID,
		}
		options.Target = target
	}
	if w, ok := d.GetOkExists(isLBPoolMemberWeight); ok {
		weight := int64(w.(int))
		options.Weight = &weight
	}

	lbPoolMember, _, err := sess.CreateLoadBalancerPoolMemberWithContext(context, options)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("CreateLoadBalancerPoolMemberWithContext failed: %s", err.Error()), "ibm_is_lb_pool_member", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(fmt.Sprintf("%s/%s/%s", lbID, lbPoolID, *lbPoolMember.ID))
	log.Printf("[INFO] lbpool member : %s", *lbPoolMember.ID)

	_, err = waitForLBPoolSettled(context, sess, lbID, lbPoolID, lbSettleOptions{
		Timeout:            d.Timeout(schema.TimeoutCreate),
		AfterMutation:      true,
		TolerateFailedLB:   true,
		MemberID:           *lbPoolMember.ID,
		FailOnFailedMember: true,
	})
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForLBPoolSettled failed: %s", err.Error()), "ibm_is_lb_pool_member", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	return nil
}

func resourceIBMISLBPoolMemberRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {

	parts, err := parseLBCompositeID(d.Id(), 3, isLBPoolMemberIDFormat)
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "sep-id-parts").GetDiag()
	}

	lbID := parts[0]
	lbPoolID := parts[1]
	lbPoolMemID := parts[2]

	diag := lbpmemberGet(context, d, meta, lbID, lbPoolID, lbPoolMemID)
	if diag != nil {
		return diag
	}

	return nil
}

func lbpmemberGet(context context.Context, d *schema.ResourceData, meta interface{}, lbID, lbPoolID, lbPoolMemID string) diag.Diagnostics {
	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	getlbpmoptions := &vpcv1.GetLoadBalancerPoolMemberOptions{
		LoadBalancerID: &lbID,
		PoolID:         &lbPoolID,
		ID:             &lbPoolMemID,
	}
	loadBalancerPoolMember, response, err := sess.GetLoadBalancerPoolMemberWithContext(context, getlbpmoptions)
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetLoadBalancerPoolMemberWithContext failed: %s", err.Error()), "ibm_is_lb_pool_member", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	if err = d.Set(isLBPoolID, lbPoolID); err != nil {
		err = fmt.Errorf("Error setting pool: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-pool").GetDiag()
	}
	if err = d.Set(isLBID, lbID); err != nil {
		err = fmt.Errorf("Error setting lb: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-lb").GetDiag()
	}
	if err = d.Set("port", flex.IntValue(loadBalancerPoolMember.Port)); err != nil {
		err = fmt.Errorf("Error setting port: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-port").GetDiag()
	}

	target, ok := loadBalancerPoolMember.Target.(*vpcv1.LoadBalancerPoolMemberTarget)
	if !ok || target == nil {
		err = fmt.Errorf("unexpected target type returned by API")
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "target-type-assertion").GetDiag()
	}
	// Always zero all three target fields first; then populate only the one the
	// API returned. This prevents stale values from persisting in state after a
	// target type switch (e.g. fqdn → address).
	targetAddress := ""
	if target.Address != nil {
		targetAddress = *target.Address
	}
	if err = d.Set(isLBPoolMemberTargetAddress, targetAddress); err != nil {
		err = fmt.Errorf("Error setting target_address: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-target_address").GetDiag()
	}
	targetFqdn := ""
	if target.Fqdn != nil {
		targetFqdn = *target.Fqdn
	}
	if err = d.Set("target_fqdn", targetFqdn); err != nil {
		err = fmt.Errorf("Error setting target_fqdn: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-target_fqdn").GetDiag()
	}
	targetID := ""
	if target.ID != nil {
		targetID = *target.ID
	}
	if err = d.Set(isLBPoolMemberTargetID, targetID); err != nil {
		err = fmt.Errorf("Error setting target_id: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-target_id").GetDiag()
	}
	if !core.IsNil(loadBalancerPoolMember.Weight) {
		if err = d.Set("weight", flex.IntValue(loadBalancerPoolMember.Weight)); err != nil {
			err = fmt.Errorf("Error setting weight: %s", err)
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-weight").GetDiag()
		}
	}
	if err = d.Set("provisioning_status", loadBalancerPoolMember.ProvisioningStatus); err != nil {
		err = fmt.Errorf("Error setting provisioning_status: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-provisioning_status").GetDiag()
	}
	if err = d.Set("health", loadBalancerPoolMember.Health); err != nil {
		err = fmt.Errorf("Error setting health: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-health").GetDiag()
	}
	if err = d.Set("href", loadBalancerPoolMember.Href); err != nil {
		err = fmt.Errorf("Error setting href: %s", err)
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-href").GetDiag()
	}
	// The CRN of the load balancer never changes, so it is read only once.
	if d.Get(flex.RelatedCRN).(string) == "" {
		lb, response, err := sess.GetLoadBalancerWithContext(context, &vpcv1.GetLoadBalancerOptions{ID: &lbID})
		if err != nil {
			if lbResponseIs(response, http.StatusNotFound) {
				d.SetId("")
				return nil
			}
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetLoadBalancerWithContext failed: %s", err.Error()), "ibm_is_lb_pool_member", "read")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}
		if err = d.Set(flex.RelatedCRN, lb.CRN); err != nil {
			err = fmt.Errorf("Error setting related_crn: %s", err)
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "read", "set-related_crn").GetDiag()
		}
	}
	return nil
}

func resourceIBMISLBPoolMemberUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {

	parts, err := parseLBCompositeID(d.Id(), 3, isLBPoolMemberIDFormat)
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "update", "sep-id-parts").GetDiag()
	}

	lbID := parts[0]
	lbPoolID := parts[1]
	lbPoolMemID := parts[2]

	diag := lbpmemberUpdate(context, d, meta, lbID, lbPoolID, lbPoolMemID)
	if diag != nil {
		return diag
	}

	return resourceIBMISLBPoolMemberRead(context, d, meta)
}

// lbPoolMemberChanges holds the fields of a member that changed. A nil field did
// not change and is not sent.
type lbPoolMemberChanges struct {
	Port          *int64
	Weight        *int64
	TargetAddress *string
	TargetFqdn    *string
	TargetID      *string
}

// buildMemberPatch returns the update request for the changed fields. Only one
// target is sent: the address, then the fqdn, then the id.
func buildMemberPatch(changes lbPoolMemberChanges) *vpcv1.LoadBalancerPoolMemberPatch {
	patch := &vpcv1.LoadBalancerPoolMemberPatch{Port: changes.Port, Weight: changes.Weight}
	switch {
	case changes.TargetAddress != nil:
		patch.Target = &vpcv1.LoadBalancerPoolMemberTargetPrototype{Address: changes.TargetAddress}
	case changes.TargetFqdn != nil:
		patch.Target = &vpcv1.LoadBalancerPoolMemberTargetPrototype{Fqdn: changes.TargetFqdn}
	case changes.TargetID != nil:
		patch.Target = &vpcv1.LoadBalancerPoolMemberTargetPrototype{ID: changes.TargetID}
	}
	return patch
}

func lbpmemberUpdate(context context.Context, d *schema.ResourceData, meta interface{}, lbID, lbPoolID, lbPoolMemID string) diag.Diagnostics {
	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "update", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	if d.HasChange(isLBPoolMemberTargetID) || d.HasChange(isLBPoolMemberTargetAddress) || d.HasChange("target_fqdn") || d.HasChange(isLBPoolMemberPort) || d.HasChange(isLBPoolMemberWeight) {

		isLBKey := "load_balancer_key_" + lbID
		conns.IbmMutexKV.Lock(isLBKey)
		defer conns.IbmMutexKV.Unlock(isLBKey)

		_, err = waitForLBPoolSettled(context, sess, lbID, lbPoolID, lbSettleOptions{
			Timeout:          d.Timeout(schema.TimeoutUpdate),
			TolerateFailedLB: true,
			MemberID:         lbPoolMemID,
		})
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForLBPoolSettled failed: %s", err.Error()), "ibm_is_lb_pool_member", "update")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}

		updatelbpmoptions := &vpcv1.UpdateLoadBalancerPoolMemberOptions{
			LoadBalancerID: &lbID,
			PoolID:         &lbPoolID,
			ID:             &lbPoolMemID,
		}

		// Only changed values are sent. A weight that was not configured is
		// not sent as 0, which would stop the traffic to the member.
		changes := lbPoolMemberChanges{}
		if d.HasChange(isLBPoolMemberPort) {
			port := int64(d.Get(isLBPoolMemberPort).(int))
			changes.Port = &port
		}
		if d.HasChange(isLBPoolMemberWeight) {
			weight := int64(d.Get(isLBPoolMemberWeight).(int))
			changes.Weight = &weight
		}
		if d.HasChange(isLBPoolMemberTargetAddress) {
			targetAddress := d.Get(isLBPoolMemberTargetAddress).(string)
			changes.TargetAddress = &targetAddress
		}
		if d.HasChange("target_fqdn") {
			targetFqdn := d.Get("target_fqdn").(string)
			changes.TargetFqdn = &targetFqdn
		}
		if d.HasChange(isLBPoolMemberTargetID) {
			targetID := d.Get(isLBPoolMemberTargetID).(string)
			changes.TargetID = &targetID
		}
		loadBalancerPoolMemberPatchModel := buildMemberPatch(changes)

		loadBalancerPoolMemberPatch, err := loadBalancerPoolMemberPatchModel.AsPatch()
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("loadBalancerPoolMemberPatchModel.AsPatch() failed: %s", err.Error()), "ibm_is_lb_pool_member", "update")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}
		updatelbpmoptions.LoadBalancerPoolMemberPatch = loadBalancerPoolMemberPatch

		_, _, err = sess.UpdateLoadBalancerPoolMemberWithContext(context, updatelbpmoptions)
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("UpdateLoadBalancerPoolMemberWithContext failed: %s", err.Error()), "ibm_is_lb_pool_member", "update")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}
		_, err = waitForLBPoolSettled(context, sess, lbID, lbPoolID, lbSettleOptions{
			Timeout:            d.Timeout(schema.TimeoutUpdate),
			AfterMutation:      true,
			TolerateFailedLB:   true,
			MemberID:           lbPoolMemID,
			FailOnFailedMember: true,
		})
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForLBPoolSettled failed: %s", err.Error()), "ibm_is_lb_pool_member", "update")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}
	}
	return nil
}

func resourceIBMISLBPoolMemberDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {

	parts, err := parseLBCompositeID(d.Id(), 3, isLBPoolMemberIDFormat)
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "delete", "sep-id-parts").GetDiag()
	}

	lbID := parts[0]
	lbPoolID := parts[1]
	lbPoolMemID := parts[2]

	isLBKey := "load_balancer_key_" + lbID
	conns.IbmMutexKV.Lock(isLBKey)
	defer conns.IbmMutexKV.Unlock(isLBKey)

	diag := lbpmemberDelete(context, d, meta, lbID, lbPoolID, lbPoolMemID)
	if diag != nil {
		return diag
	}

	return nil
}

func lbpmemberDelete(context context.Context, d *schema.ResourceData, meta interface{}, lbID, lbPoolID, lbPoolMemID string) diag.Diagnostics {
	sess, err := vpcClient(meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_is_lb_pool_member", "delete", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	_, err = waitForLBPoolSettled(context, sess, lbID, lbPoolID, lbSettleOptions{
		Timeout:          d.Timeout(schema.TimeoutDelete),
		TolerateFailedLB: true,
		IgnoreMembers:    true,
	})
	if err != nil {
		if errors.Is(err, errLBPoolNotFound) {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForLBPoolSettled failed: %s", err.Error()), "ibm_is_lb_pool_member", "delete")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	dellbpmoptions := &vpcv1.DeleteLoadBalancerPoolMemberOptions{
		LoadBalancerID: &lbID,
		PoolID:         &lbPoolID,
		ID:             &lbPoolMemID,
	}
	response, err := sess.DeleteLoadBalancerPoolMemberWithContext(context, dellbpmoptions)
	if err != nil {
		if lbResponseIs(response, http.StatusNotFound) {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("DeleteLoadBalancerPoolMemberWithContext failed: %s", err.Error()), "ibm_is_lb_pool_member", "delete")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	_, err = waitForLBPoolSettled(context, sess, lbID, lbPoolID, lbSettleOptions{
		Timeout:            d.Timeout(schema.TimeoutDelete),
		AfterMutation:      true,
		TolerateFailedLB:   true,
		MemberID:           lbPoolMemID,
		MemberAbsent:       true,
		FailOnFailedMember: true,
	})
	if err != nil && !errors.Is(err, errLBPoolNotFound) {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForLBPoolSettled failed: %s", err.Error()), "ibm_is_lb_pool_member", "delete")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId("")
	return nil
}

func getPoolId(id string) (string, error) {
	if strings.Contains(id, "/") {
		parts, err := flex.IdParts(id)
		if err != nil {
			return "", err
		}

		return parts[1], nil
	} else {
		return id, nil
	}
}
