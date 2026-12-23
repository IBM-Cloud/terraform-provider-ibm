// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package secretsmanagerinstancemanagement

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/secrets-manager-management-go-sdk/v2/secretsmanagerinstancemanagementv2"
)

func ResourceIbmSmHsmDestinationHealthCheck() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIbmSmHsmDestinationHealthCheckCreate,
		ReadContext:   resourceIbmSmHsmDestinationHealthCheckRead,
		DeleteContext: resourceIbmSmHsmDestinationHealthCheckDelete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"region": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "The region of the Secrets Manager instance.",
			},
			"instance_id": &schema.Schema{
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.InvokeValidator("ibm_sm_hsm_destination_health_check", "instance_id"),
				Description:  "Secrets Manager instance ID.",
			},
			"destination_id": &schema.Schema{
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.InvokeValidator("ibm_sm_hsm_destination_health_check", "destination_id"),
				Description:  "Destination ID.",
			},
			"health_state": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Evaluated destination health state.",
			},
			"health_as_of": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Timestamp of the destination health snapshot.",
			},
		},
	}
}

func ResourceIbmSmHsmDestinationHealthCheckValidator() *validate.ResourceValidator {
	validateSchema := make([]validate.ValidateSchema, 0)
	validateSchema = append(validateSchema,
		validate.ValidateSchema{
			Identifier:                 "instance_id",
			ValidateFunctionIdentifier: validate.ValidateRegexpLen,
			Type:                       validate.TypeString,
			Required:                   true,
			Regexp:                     `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
			MinValueLength:             36,
			MaxValueLength:             36,
		},
		validate.ValidateSchema{
			Identifier:                 "destination_id",
			ValidateFunctionIdentifier: validate.ValidateRegexpLen,
			Type:                       validate.TypeString,
			Required:                   true,
			Regexp:                     `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
			MinValueLength:             36,
			MaxValueLength:             36,
		},
	)

	resourceValidator := validate.ResourceValidator{ResourceName: "ibm_sm_hsm_destination_health_check", Schema: validateSchema}
	return &resourceValidator
}

func resourceIbmSmHsmDestinationHealthCheckCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	secretsManagerInstanceManagementClient, err := getInstanceManagementClient(d, meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_sm_hsm_destination_health_check", "create", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	region := getRegion(secretsManagerInstanceManagementClient, d)
	if err = d.Set("region", region); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting region"), "ibm_sm_hsm_destination_health_check", "create")
		return tfErr.GetDiag()
	}

	runHsmDestinationHealthCheckOptions := &secretsmanagerinstancemanagementv2.RunHsmDestinationHealthCheckOptions{}
	runHsmDestinationHealthCheckOptions.SetInstanceID(d.Get("instance_id").(string))
	runHsmDestinationHealthCheckOptions.SetDestinationID(d.Get("destination_id").(string))

	_, _, err = secretsManagerInstanceManagementClient.RunHsmDestinationHealthCheckWithContext(context, runHsmDestinationHealthCheckOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("RunHsmDestinationHealthCheckWithContext failed: %s", err.Error()), "ibm_sm_hsm_destination_health_check", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(fmt.Sprintf("%s/%s", *runHsmDestinationHealthCheckOptions.InstanceID, *runHsmDestinationHealthCheckOptions.DestinationID))

	_, err = waitForHsmDestinationApply(context, d, meta)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("waitForHsmDestinationHealthCheck failed: %s", err.Error()), "ibm_sm_hsm_destination_health_check", "create")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	return resourceIbmSmHsmDestinationHealthCheckRead(context, d, meta)
}

func resourceIbmSmHsmDestinationHealthCheckRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	secretsManagerInstanceManagementClient, err := getInstanceManagementClient(d, meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_sm_hsm_destination_health_check", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	region := getRegion(secretsManagerInstanceManagementClient, d)
	if err = d.Set("region", region); err != nil {
		tfErr := flex.TerraformErrorf(err, "Error setting region", "ibm_sm_hsm_destination_health_check", "read")
		return tfErr.GetDiag()
	}

	parts, err := flex.SepIdParts(d.Id(), "/")
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_sm_hsm_destination_health_check", "read", "sep-id-parts").GetDiag()
	}

	getHsmDestinationHealthSnapshotOptions := &secretsmanagerinstancemanagementv2.GetHsmDestinationHealthSnapshotOptions{}
	getHsmDestinationHealthSnapshotOptions.SetInstanceID(parts[0])
	getHsmDestinationHealthSnapshotOptions.SetDestinationID(parts[1])

	snapshot, response, err := secretsManagerInstanceManagementClient.GetHsmDestinationHealthSnapshotWithContext(context, getHsmDestinationHealthSnapshotOptions)
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			d.SetId("")
			return nil
		}
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetHsmDestinationHealthSnapshotWithContext failed: %s", err.Error()), "ibm_sm_hsm_destination_health_check", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	if snapshot.HealthState != nil {
		if err = d.Set("health_state", *snapshot.HealthState); err != nil {
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_sm_hsm_destination_health_check", "read", "set-health_state").GetDiag()
		}
	}
	if snapshot.HealthAsOf != nil {
		if err = d.Set("health_as_of", snapshot.HealthAsOf.String()); err != nil {
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "ibm_sm_hsm_destination_health_check", "read", "set-health_as_of").GetDiag()
		}
	}
	return nil
}

func resourceIbmSmHsmDestinationHealthCheckDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// This resource does not support a "delete" operation.
	d.SetId("")
	return nil
}
