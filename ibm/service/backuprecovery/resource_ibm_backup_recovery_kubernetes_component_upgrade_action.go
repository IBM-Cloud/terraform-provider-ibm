// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

/*
 * IBM OpenAPI Terraform Generator Version: 3.114.3-943fbc81-20260603-173645
 */

package backuprecovery

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
)

func ResourceIbmBackupRecoveryKubernetesComponentUpgradeAction() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIbmBackupRecoveryKubernetesComponentUpgradeActionCreate,
		ReadContext:   resourceIbmBackupRecoveryKubernetesComponentUpgradeActionRead,
		UpdateContext: resourceIbmBackupRecoveryKubernetesComponentUpgradeActionUpdate,
		DeleteContext: resourceIbmBackupRecoveryKubernetesComponentUpgradeActionDelete,
		Importer:      &schema.ResourceImporter{},

		Schema: map[string]*schema.Schema{
			"source_id": &schema.Schema{
				Type:        schema.TypeInt,
				Required:    true,
				ForceNew:    true,
				Description: "Specifies the id of the registered Kubernetes cluster.",
			},
			"x_ibm_tenant_id": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Specifies the unique id of the tenant.",
			},
			"action": &schema.Schema{
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Approve"}, false),
				Description:  "Specifies the action to perform. 'Approve' approves every component currently in 'kUpgradeAvailable' state. Approving individual components is not supported.",
			},
			"message": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Specifies a message describing the result of the action.",
			},
		},
	}
}

func resourceIbmBackupRecoveryKubernetesComponentUpgradeActionCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	backupRecoveryClient, err := meta.(conns.ClientSession).BackupRecoveryV1()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_backup_recovery_kubernetes_component_upgrade_action", "create", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	endpointType := d.Get("endpoint_type").(string)
	instanceId, region, serviceName := getInstanceIdAndRegion(d)
	if instanceId != "" && region != "" {
		bmxsession, err := meta.(conns.ClientSession).BluemixSession()
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("unable to get clientSession"), "ibm_backup_recovery_kubernetes_component_upgrade_action", "create")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}
		backupRecoveryClient = getClientWithInstanceEndpoint(backupRecoveryClient, bmxsession, instanceId, region, endpointType, serviceName)
	}

	performKubernetesComponentUpgradeActionOptions := &backuprecoveryv1.PerformKubernetesComponentUpgradeActionOptions{}

	performKubernetesComponentUpgradeActionOptions.SetSourceID(int64(d.Get("source_id").(int)))
	performKubernetesComponentUpgradeActionOptions.SetAction(d.Get("action").(string))
	performKubernetesComponentUpgradeActionOptions.SetHeaders(map[string]string{
		"X-IBM-Tenant-Id": d.Get("x_ibm_tenant_id").(string),
	})

	kubernetesComponentUpgradeActionResponse, _, err := backupRecoveryClient.PerformKubernetesComponentUpgradeActionWithContext(context, performKubernetesComponentUpgradeActionOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("PerformKubernetesComponentUpgradeActionWithContext failed: %s", err.Error()), "ibm_backup_recovery_kubernetes_component_upgrade_action", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(strconv.Itoa(int(*performKubernetesComponentUpgradeActionOptions.SourceID)))

	if kubernetesComponentUpgradeActionResponse != nil && kubernetesComponentUpgradeActionResponse.Message != nil {
		if err = d.Set("message", *kubernetesComponentUpgradeActionResponse.Message); err != nil {
			err = fmt.Errorf("Error setting message: %s", err)
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_backup_recovery_kubernetes_component_upgrade_action", "create", "set-message").GetDiag()
		}
	}

	return resourceIbmBackupRecoveryKubernetesComponentUpgradeActionRead(context, d, meta)
}

func resourceIbmBackupRecoveryKubernetesComponentUpgradeActionRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// This resource triggers a one-time action; there is nothing to read back from the backend.
	return nil
}

func resourceIbmBackupRecoveryKubernetesComponentUpgradeActionDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// This resource does not support a "delete" operation.

	var diags diag.Diagnostics
	warning := diag.Diagnostic{
		Severity: diag.Warning,
		Summary:  "Delete Not Supported",
		Detail:   "The resource definition will be only be removed from the terraform statefile. This resource cannot be deleted from the backend. ",
	}
	diags = append(diags, warning)
	d.SetId("")
	return diags
}

func resourceIbmBackupRecoveryKubernetesComponentUpgradeActionUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// This resource does not support an "update" operation.
	var diags diag.Diagnostics
	warning := diag.Diagnostic{
		Severity: diag.Warning,
		Summary:  "Resource update will only affect terraform state and not the actual backend resource",
		Detail:   "Update operation for this resource is not supported and will only affect the terraform statefile. No changes will be made to the backend resource.",
	}
	diags = append(diags, warning)
	return diags
}
