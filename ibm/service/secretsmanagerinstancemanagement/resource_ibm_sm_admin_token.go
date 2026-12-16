// Copyright IBM Corp. 2022 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package secretsmanagerinstancemanagement

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/secrets-manager-management-go-sdk/v2/secretsmanagerinstancemanagementv2"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const AdminTokenResourceName = "ibm_sm_admin_token"
const validityInterval = time.Hour                // Token validity interval
const minimumExpirationInterval = time.Minute * 5 // How long before expiration the token should be refreshed

func ResourceIbmSmAdminToken() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIbmSmAdminTokenCreate,
		ReadContext:   resourceIbmSmAdminTokenRead,
		DeleteContext: resourceIbmSmAdminTokenDelete,

		Schema: map[string]*schema.Schema{
			"instance_id": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "The service instance ID.",
				ForceNew:    true,
			},
			"region": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The region of the Secrets Manager instance.",
			},
			"created_at": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date that the admin token was created. The date format follows RFC 3339.",
			},
			"token": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The admin token.",
				Sensitive:   true,
			},
			"response_wrapping": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				ForceNew:    true,
				Description: "If true, the admin token is returned as a Vault response-wrapped token in wrapped_token instead of token.",
			},
			"wrapped_token": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "A Vault response-wrapped token. Present only when response wrapping is requested.",
				Sensitive:   true,
			},
		},
	}
}

func generateSmAdminToken(context context.Context, d *schema.ResourceData, meta interface{}, operation string) diag.Diagnostics {
	secretsManagerInstanceManagementClient, err := getInstanceManagementClient(d, meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), AdminTokenResourceName, operation, "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	createTokenOptions := &secretsmanagerinstancemanagementv2.CreateVaultAdmintokenOptions{}
	createTokenOptions.SetInstanceID(d.Get("instance_id").(string))
	if v, ok := d.GetOk("response_wrapping"); ok {
		createTokenOptions.SetResponseWrapping(v.(bool))
	}
	tokenResponse, _, err := secretsManagerInstanceManagementClient.CreateVaultAdmintokenWithContext(context, createTokenOptions)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), AdminTokenResourceName, operation, "create-token")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	tokenResp, ok := tokenResponse.(*secretsmanagerinstancemanagementv2.Token)
	if !ok {
		err := fmt.Errorf("unexpected admin token response type %T", tokenResponse)
		tfErr := flex.TerraformErrorf(
			err, err.Error(), AdminTokenResourceName, operation,
		)
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.Set("token", tokenResp.Token)
	d.Set("wrapped_token", tokenResp.WrappedToken)
	d.Set("created_at", time.Now().Format(time.RFC3339))
	return nil
}

func resourceIbmSmAdminTokenUniqueId(d *schema.ResourceData) string {
	instanceId := d.Get("instance_id").(string)
	timestamp := strconv.FormatInt(time.Now().UnixNano(), 16)
	return fmt.Sprintf("%s:%s", instanceId, timestamp)
}

func resourceIbmSmAdminTokenCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if errToken := generateSmAdminToken(context, d, meta, "create"); errToken != nil {
		return errToken
	}

	d.SetId(resourceIbmSmAdminTokenUniqueId(d))

	secretsManagerInstanceManagementClient, err := getInstanceManagementClient(d, meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), AdminTokenResourceName, "create", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	region := getRegion(secretsManagerInstanceManagementClient, d)
	if err = d.Set("region", region); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting region"), AdminTokenResourceName, "create")
		return tfErr.GetDiag()
	}

	return nil
}

func resourceIbmSmAdminTokenRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	secretsManagerInstanceManagementClient, err := getInstanceManagementClient(d, meta)
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), AdminTokenResourceName, "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	region := getRegion(secretsManagerInstanceManagementClient, d)
	if err = d.Set("region", region); err != nil {
		tfErr := flex.TerraformErrorf(err, "Error setting region", AdminTokenResourceName, "read")
		return tfErr.GetDiag()
	}

	creationTime, err := time.Parse(time.RFC3339, d.Get("created_at").(string))
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), AdminTokenResourceName, "read", "parse-creation-time")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}
	isFrseh := creationTime.Add(validityInterval - minimumExpirationInterval).After(time.Now())
	if !isFrseh {
		return generateSmAdminToken(context, d, meta, "read")
	}
	return nil
}

func resourceIbmSmAdminTokenDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	d.SetId("")
	return nil
}
