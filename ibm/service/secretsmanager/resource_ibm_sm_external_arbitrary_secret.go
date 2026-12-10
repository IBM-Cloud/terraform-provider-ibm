// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package secretsmanager

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/secrets-manager-go-sdk/v2/secretsmanagerv2"
)

// ResourceIbmSmExternalArbitrarySecret creates a new version of an existing secret that is not
// managed by Terraform. Supported secret types: arbitrary.
//
// Lifecycle:
//   - Create: POST /api/v2/secrets/{secret_id}/versions
//   - Read:   GET  /api/v2/secrets/{secret_id}/versions/{id}/metadata
//   - Update: only endpoint_type can change in place (no API call). Every other input
//     is ForceNew, so a change creates a new version
//   - Delete: removes the resource from state only. Secret versions cannot be deleted
//     individually, and the parent secret is not owned by this resource.
func ResourceIbmSmExternalArbitrarySecret() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIbmSmExternalArbitrarySecretCreate,
		ReadContext:   resourceIbmSmExternalArbitrarySecretRead,
		UpdateContext: resourceIbmSmExternalArbitrarySecretUpdate,
		DeleteContext: resourceIbmSmExternalArbitrarySecretDelete,

		Schema: map[string]*schema.Schema{
			"secret_id": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The ID of the existing secret to create a new version for.",
			},
			"payload": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Sensitive:   true,
				Description: "The secret data to store in the new version. Changing this value creates a new secret version.",
			},
			"custom_metadata": &schema.Schema{
				Type:        schema.TypeMap,
				Optional:    true,
				ForceNew:    true,
				Description: "The secret metadata that a user can customize. Applied to the secret when the version is created.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"version_custom_metadata": &schema.Schema{
				Type:        schema.TypeMap,
				Optional:    true,
				ForceNew:    true,
				Description: "The secret version metadata that a user can customize.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"secret_type": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The secret type.",
			},
			"secret_name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The human-readable name of the secret.",
			},
			"secret_group_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ID of the secret group the secret belongs to.",
			},
			"created_by": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The unique identifier that is associated with the entity that created the secret version.",
			},
			"created_at": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date when the secret version was created. The date format follows RFC 3339.",
			},
			"payload_available": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Indicates whether the secret payload is available in this secret version.",
			},
		},
	}
}

func resourceIbmSmExternalArbitrarySecretCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	secretsManagerClient, endpointsFile, err := getSecretsManagerSession(meta.(conns.ClientSession))
	if err != nil {
		tfErr := flex.TerraformErrorf(err, "", ExternalArbitrarySecretResourceName, "create")
		return tfErr.GetDiag()
	}

	region := getRegion(secretsManagerClient, d)
	instanceId := d.Get("instance_id").(string)
	secretId := d.Get("secret_id").(string)
	secretsManagerClient = getClientWithInstanceEndpoint(secretsManagerClient, instanceId, region, getEndpointType(secretsManagerClient, d), endpointsFile)

	// Check the secret type first, so the user gets a clear error instead of a
	// payload validation error from the API.
	getSecretMetadataOptions := &secretsmanagerv2.GetSecretMetadataOptions{}
	getSecretMetadataOptions.SetID(secretId)
	secretMetadataIntf, response, err := secretsManagerClient.GetSecretMetadataWithContext(context, getSecretMetadataOptions)
	if err != nil {
		log.Printf("[DEBUG] GetSecretMetadataWithContext failed %s\n%s", err, response)
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetSecretMetadataWithContext failed %s\n%s", err, response), ExternalArbitrarySecretResourceName, "create")
		return tfErr.GetDiag()
	}
	if _, ok := secretMetadataIntf.(*secretsmanagerv2.ArbitrarySecretMetadata); !ok {
		tfErr := flex.TerraformErrorf(nil, fmt.Sprintf("Unsupported secret type for secret %s. Only %s secrets are supported.", secretId, ArbitrarySecretType), ExternalArbitrarySecretResourceName, "create")
		return tfErr.GetDiag()
	}

	versionModel := &secretsmanagerv2.ArbitrarySecretVersionPrototype{}
	versionModel.Payload = core.StringPtr(d.Get("payload").(string))
	if v, ok := d.GetOk("custom_metadata"); ok {
		versionModel.CustomMetadata = v.(map[string]interface{})
	}
	if v, ok := d.GetOk("version_custom_metadata"); ok {
		versionModel.VersionCustomMetadata = v.(map[string]interface{})
	}

	createSecretVersionOptions := &secretsmanagerv2.CreateSecretVersionOptions{}
	createSecretVersionOptions.SetSecretID(secretId)
	createSecretVersionOptions.SetSecretVersionPrototype(versionModel)

	versionIntf, response, err := secretsManagerClient.CreateSecretVersionWithContext(context, createSecretVersionOptions)
	if err != nil {
		log.Printf("[DEBUG] CreateSecretVersionWithContext failed %s\n%s", err, response)
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("CreateSecretVersionWithContext failed %s\n%s", err, response), ExternalArbitrarySecretResourceName, "create")
		return tfErr.GetDiag()
	}

	version, ok := versionIntf.(*secretsmanagerv2.ArbitrarySecretVersion)
	if !ok || version.ID == nil {
		tfErr := flex.TerraformErrorf(nil, "Unexpected response from CreateSecretVersion: missing arbitrary secret version ID", ExternalArbitrarySecretResourceName, "create")
		return tfErr.GetDiag()
	}

	d.SetId(fmt.Sprintf("%s/%s/%s/%s", region, instanceId, secretId, *version.ID))

	return resourceIbmSmExternalArbitrarySecretRead(context, d, meta)
}

func resourceIbmSmExternalArbitrarySecretRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	secretsManagerClient, endpointsFile, err := getSecretsManagerSession(meta.(conns.ClientSession))
	if err != nil {
		tfErr := flex.TerraformErrorf(err, "", ExternalArbitrarySecretResourceName, "read")
		return tfErr.GetDiag()
	}

	id := strings.Split(d.Id(), "/")
	if len(id) != 4 {
		tfErr := flex.TerraformErrorf(nil, "Wrong format of resource ID. Expected format `<region>/<instance_id>/<secret_id>/<version_id>`", ExternalArbitrarySecretResourceName, "read")
		return tfErr.GetDiag()
	}
	region := id[0]
	instanceId := id[1]
	secretId := id[2]
	versionId := id[3]
	secretsManagerClient = getClientWithInstanceEndpoint(secretsManagerClient, instanceId, region, getEndpointType(secretsManagerClient, d), endpointsFile)

	getOptions := &secretsmanagerv2.GetSecretVersionMetadataOptions{}
	getOptions.SetSecretID(secretId)
	getOptions.SetID(versionId)

	metadataIntf, response, err := secretsManagerClient.GetSecretVersionMetadataWithContext(context, getOptions)
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			// The secret (or the version) no longer exists. Drop it from state so the
			// next apply creates a fresh version.
			d.SetId("")
			return nil
		}
		log.Printf("[DEBUG] GetSecretVersionMetadataWithContext failed %s\n%s", err, response)
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetSecretVersionMetadataWithContext failed %s\n%s", err, response), ExternalArbitrarySecretResourceName, "read")
		return tfErr.GetDiag()
	}

	metadata, ok := metadataIntf.(*secretsmanagerv2.ArbitrarySecretVersionMetadata)
	if !ok {
		tfErr := flex.TerraformErrorf(nil, fmt.Sprintf("Unsupported secret type for secret %s. Only %s secrets are supported.", secretId, ArbitrarySecretType), ExternalArbitrarySecretResourceName, "read")
		return tfErr.GetDiag()
	}

	set := func(key string, value interface{}) diag.Diagnostics {
		if err := d.Set(key, value); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting %s", key), ExternalArbitrarySecretResourceName, "read")
			return tfErr.GetDiag()
		}
		return nil
	}

	values := map[string]interface{}{
		"region":            region,
		"instance_id":       instanceId,
		"secret_type":       flex.StringValue(metadata.SecretType),
		"secret_name":       flex.StringValue(metadata.SecretName),
		"secret_group_id":   flex.StringValue(metadata.SecretGroupID),
		"created_by":        flex.StringValue(metadata.CreatedBy),
		"created_at":        DateTimeToRFC3339(metadata.CreatedAt),
		"payload_available": metadata.PayloadAvailable != nil && *metadata.PayloadAvailable,
	}
	for k, v := range values {
		if diags := set(k, v); diags != nil {
			return diags
		}
	}
	if metadata.VersionCustomMetadata != nil {
		if diags := set("version_custom_metadata", metadata.VersionCustomMetadata); diags != nil {
			return diags
		}
	}

	return nil
}

// resourceIbmSmExternalArbitrarySecretDelete only removes the resource from state. Secrets Manager
// has no API to delete a single secret version, and the parent secret is owned elsewhere.
func resourceIbmSmExternalArbitrarySecretDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("[INFO] Removing %s %s from state. The secret version is kept in Secrets Manager.", ExternalArbitrarySecretResourceName, d.Id())
	d.SetId("")
	return nil
}

// resourceIbmSmExternalArbitrarySecretUpdate handles in-place changes. Only endpoint_type is not
// ForceNew, and it only changes how the API is reached, so a re-read is enough.
func resourceIbmSmExternalArbitrarySecretUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return resourceIbmSmExternalArbitrarySecretRead(context, d, meta)
}
