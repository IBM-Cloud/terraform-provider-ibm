// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"log"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMKmsKeyWithPolicyOverrides() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsKeyWithPolicyOverridesCreate,
		ReadContext:   resourceIBMKmsKeyWithPolicyOverridesRead,
		UpdateContext: resourceIBMKmsKeyWithPolicyOverridesUpdate,
		DeleteContext: resourceIBMKmsKeyWithPolicyOverridesDelete,
		Exists:        resourceIBMKmsKeyExists,
		Importer:      &schema.ResourceImporter{},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				Description:      "Key protect or HPCS instance GUID or CRN",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"description": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "description of the key",
			},
			"key_ring_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "default",
				Description: "Key Ring for the Key",
			},
			"key_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Key ID",
			},
			"key_name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Key name",
			},
			"type": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Type of service hs-crypto or kms",
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "Public or Private",
				ForceNew:     true,
			},
			"standard_key": {
				Type:        schema.TypeBool,
				Default:     false,
				Optional:    true,
				ForceNew:    true,
				Description: "Standard key type",
			},
			"payload": {
				Type:      schema.TypeString,
				Sensitive: true,
				Computed:  true,
				Optional:  true,
				ForceNew:  true,
			},
			"encrypted_nonce": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Only for imported root key",
			},
			"iv_value": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Only for imported root key",
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "set to true to force delete the key",
				ForceNew:    false,
				Default:     false,
			},
			"crn": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Crn of the key",
			},
			"expiration_date": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The date and time that the key expires in the system, in RFC 3339 format (YYYY-MM-DD HH:MM:SS.SS, for example 2019-10-12T07:20:50.52Z). Use caution when setting an expiration date, as keys created with an expiration date automatically transition to the Deactivated state within one hour after expiration. In this state, the only allowed actions on the key are unwrap, rewrap, rotate, and delete. Deactivated keys cannot be used to encrypt (wrap) new data, even if rotated while deactivated. Rotation does not reset or extend the expiration date, nor does it allow the date to be changed. It is recommended that any data encrypted with an expiring or expired key be re-encrypted using a new customer root key (CRK) before the original CRK expires, to prevent service disruptions. Deleting and restoring a deactivated key does not move it back to the Active state. If the expiration_date attribute is omitted, the key does not expire.",
				ForceNew:    true,
			},
			"instance_crn": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Key protect or HPCS instance CRN",
			},
			"rotation": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "Data associated with the key rotation policy",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a rotation policy on a single key.",
						},
						"interval_month": {
							Type:         schema.TypeInt,
							Required:     true,
							ValidateFunc: validate.ValidateAllowedRangeInt(1, 12),
							Description:  "Specifies the key rotation time interval in months, with a minimum of 1, and a maximum of 12",
						},
					},
				},
			},
			"dual_auth_delete": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "Data associated with the dual authorization delete policy.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a dual authorization policy on a single key.",
						},
					},
				},
			},
			"registrations": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Registrations of the key across different services",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The id of the key being used in the registration",
						},
						"resource_crn": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The CRN of the resource tied to the key registration",
						},
						"prevent_key_deletion": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Determines if the registration of the key prevents a deletion.",
						},
					},
				},
			},
			flex.ResourceName: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The name of the resource",
			},

			flex.ResourceCRN: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The crn of the resource",
			},

			flex.ResourceStatus: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The status of the resource",
			},

			flex.ResourceGroupName: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The resource group name in which resource is provisioned",
			},
			flex.ResourceControllerURL: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The URL of the IBM Cloud dashboard that can be used to explore and view details about the resource",
			},
		},
	}
}

func resourceIBMKmsKeyWithPolicyOverridesCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keyData, instanceID, err := ExtractAndValidateKeyDataFromSchema(d, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	policy := getPolicyFromSchema(d)
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	resource := keyCreateResource(context, keyData)
	if policy.Rotation != nil {
		/* A zero interval_month is sent as -1 so that the API returns its own validation error
		(interval_month must be between 1 and 12) instead of reporting the field as missing. */
		if policy.Rotation.IntervalMonth == nil {
			invalidInterval := int64(-1)
			policy.Rotation.IntervalMonth = &invalidInterval
		}
		resource["rotation"] = policy.Rotation
	}
	if policy.DualAuthDelete != nil {
		resource["dualAuthDelete"] = policy.DualAuthDelete
	}
	body, err := keyCreateBody(resource)
	if err != nil {
		return diag.FromErr(err)
	}

	opts := &kp.CreateKeyWithPoliciesOverridesOptions{
		BluemixInstance:                  &instanceID,
		KeyWithPolicyOverridesCreateBody: body,
	}
	if keyRingID := d.Get("key_ring_id").(string); keyRingID != "" {
		opts.XKmsKeyRing = &keyRingID
	}
	key, _, err := kpAPI.CreateKeyWithPoliciesOverridesWithContext(context, opts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while creating key: %s", err)
	}

	if len(key.Resources) != 1 {
		return diag.Errorf("[ERROR] Create key returned %d resources, expected 1", len(key.Resources))
	}
	d.SetId(*key.Resources[0].Crn)
	return resourceIBMKmsKeyWithPolicyOverridesUpdate(context, d, meta)
}

func resourceIBMKmsKeyWithPolicyOverridesRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	diags := setResourceKeyReadData(context, d, meta)
	if diags.HasError() {
		return diags
	}
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(d.Id())
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	raw, err := getPolicyRaw(context, kpAPI, kpAPI.NewGetPolicyOptions(keyid, instanceID))
	if err != nil {
		return diag.Errorf("[ERROR] Failed to read policies: %s", err)
	}
	policies, err := decodePolicies(raw)
	if err != nil {
		return diag.Errorf("[ERROR] Failed to decode policies: %s", err)
	}
	flat := FlattenKeyPolicies(policies)[0]
	d.Set("rotation", pickPolicyFields(flat["rotation"], "enabled", "interval_month"))
	d.Set("dual_auth_delete", pickPolicyFields(flat["dual_auth_delete"], "enabled"))
	return nil
}

// pickPolicyFields keeps only the given keys; d.Set panics on keys missing from the nested schema.
func pickPolicyFields(policies interface{}, keys ...string) []map[string]interface{} {
	list, _ := policies.([]map[string]interface{})
	out := make([]map[string]interface{}, 0, len(list))
	for _, p := range list {
		m := make(map[string]interface{}, len(keys))
		for _, k := range keys {
			if v, ok := p[k]; ok {
				m[k] = v
			}
		}
		out = append(out, m)
	}
	return out
}

func resourceIBMKmsKeyWithPolicyOverridesUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if d.HasChange("force_delete") {
		d.Set("force_delete", d.Get("force_delete").(bool))
	}
	if d.HasChange("rotation") || d.HasChange("dual_auth_delete") {
		_, rotationOk := d.GetOk("rotation")
		_, dualAuthOk := d.GetOk("dual_auth_delete")
		if !rotationOk || !dualAuthOk {
			log.Println("Warning: Removing Policy details does not delete the policies of the Key. Key Policies get deleted when the associated key resource is destroyed.")
			return resourceIBMKmsKeyWithPolicyOverridesRead(context, d, meta)
		}
		_, instanceID, key_id := getInstanceAndKeyDataFromCRN(d.Id())
		kpAPI, _, err := initKPClient(d, meta, instanceID)
		if err != nil {
			return diag.FromErr(err)
		}

		err = resourceHandlePolicies(context, d, kpAPI, meta, key_id)
		if err != nil {
			return diag.Errorf("Could not create policies: %s", err)
		}
	}
	return resourceIBMKmsKeyWithPolicyOverridesRead(context, d, meta)
}

func resourceIBMKmsKeyWithPolicyOverridesDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return resourceIBMKmsKeyDelete(context, d, meta)
}
