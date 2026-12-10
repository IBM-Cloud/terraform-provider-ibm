// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMKmskeyPolicies() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsKeyPolicyCreate,
		ReadContext:   resourceIBMKmsKeyPolicyRead,
		UpdateContext: resourceIBMKmsKeyPolicyUpdate,
		DeleteContext: resourceIBMKmsKeyPolicyDelete,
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
				Description:      "Key protect or hpcs instance GUID",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"key_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "Key ID",
				ExactlyOneOf: []string{"key_id", "alias"},
			},
			"alias": {
				Type:         schema.TypeString,
				Optional:     true,
				ExactlyOneOf: []string{"key_id", "alias"},
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
				ForceNew:     true,
				Default:      "public",
			},
			"rotation": {
				Type:         schema.TypeList,
				Optional:     true,
				Computed:     true,
				AtLeastOneOf: []string{"rotation", "dual_auth_delete"},
				Description:  "Specifies the key rotation time interval in months, with a minimum of 1, and a maximum of 12",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The v4 UUID used to uniquely identify the policy resource, as specified by RFC 4122.",
						},
						"crn": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
						},
						"created_by": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The unique identifier for the resource that created the policy.",
						},
						"creation_date": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The date the policy was created. The date format follows RFC 3339.",
						},
						"updated_by": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The unique identifier for the resource that updated the policy.",
						},
						"last_update_date": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Updates when the policy is replaced or modified. The date format follows RFC 3339.",
						},
						"enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "If set to true, Key Protect enables a rotation policy on a single key.",
							Default:     true,
						},
						"interval_month": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validate.ValidateAllowedRangeInt(1, 12),
							Description:  "Specifies the key rotation time interval in months",
						},
					},
				},
			},
			"dual_auth_delete": {
				Type:         schema.TypeList,
				Optional:     true,
				Computed:     true,
				AtLeastOneOf: []string{"rotation", "dual_auth_delete"},
				Description:  "Data associated with the dual authorization delete policy.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The v4 UUID used to uniquely identify the policy resource, as specified by RFC 4122.",
						},
						"crn": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
						},
						"created_by": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The unique identifier for the resource that created the policy.",
						},
						"creation_date": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The date the policy was created. The date format follows RFC 3339.",
						},
						"updated_by": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The unique identifier for the resource that updated the policy.",
						},
						"last_update_date": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Updates when the policy is replaced or modified. The date format follows RFC 3339.",
						},
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a dual authorization policy on a single key.",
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
			flex.ResourceControllerURL: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The URL of the IBM Cloud dashboard that can be used to explore and view details about the resource",
			},
		},
	}
}

func resourceIBMKmsKeyPolicyCreate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
	var id string
	if v, ok := d.GetOk("key_id"); ok {
		id = v.(string)
		// d.Set("key_id", id)
	}
	if v, ok := d.GetOk("alias"); ok {
		id = v.(string)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	keyResp, _, err := kpAPI.GetKeyWithContext(context, kpAPI.NewGetKeyOptions(id, instanceID))
	if err != nil {
		return diag.Errorf("Get Key failed with error while creating policies: %s", err)
	}
	if len(keyResp.Resources) != 1 {
		return diag.Errorf("Get Key returned %d keys while creating policies, expected 1", len(keyResp.Resources))
	}
	err = resourceHandlePolicies(context, d, kpAPI, meta, id)
	if err != nil {
		return diag.Errorf("Could not create policies: %s", err)
	}
	d.SetId(*keyResp.Resources[0].Crn)
	return resourceIBMKmsKeyPolicyRead(context, d, meta)
}

func resourceIBMKmsKeyPolicyRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(d.Id())
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	keyResp, resp, err := kpAPI.GetKeyWithContext(context, kpAPI.NewGetKeyOptions(keyid, instanceID))
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 409) {
			d.SetId("")
			return nil
		}
		return diag.Errorf("Get Key failed with error while reading policies: %s", err)
	}
	if len(keyResp.Resources) != 1 {
		return diag.Errorf("Get Key returned %d keys while reading policies, expected 1", len(keyResp.Resources))
	}
	key := keyResp.Resources[0]
	if key.State != nil && *key.State == 5 { // Refers to Deleted state of the Key
		d.SetId("")
		return nil
	}

	d.Set("instance_id", instanceID)
	d.Set("key_id", keyid)
	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}
	d.Set(flex.ResourceName, key.Name)
	d.Set(flex.ResourceCRN, key.Crn)
	if key.State != nil {
		d.Set(flex.ResourceStatus, strconv.Itoa(int(*key.State)))
	}
	rcontroller, err := flex.GetBaseController(meta)
	if err != nil {
		return diag.FromErr(err)
	}
	crn1 := strings.TrimSuffix(*key.Crn, ":key:"+*key.ID)

	d.Set(flex.ResourceControllerURL, rcontroller+"/services/kms/"+url.QueryEscape(crn1)+"%3A%3A")

	raw, err := getPolicyRaw(context, kpAPI, kpAPI.NewGetPolicyOptions(keyid, instanceID))
	if err != nil {
		return diag.Errorf("Failed to read policies: %s", err)
	}
	policies, err := decodePolicies(raw)
	if err != nil {
		return diag.Errorf("Failed to decode policies: %s", err)
	}
	flat := FlattenKeyPolicies(policies)[0]
	d.Set("rotation", flat["rotation"])
	d.Set("dual_auth_delete", flat["dual_auth_delete"])

	return nil
}

func resourceIBMKmsKeyPolicyUpdate(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if d.HasChange("rotation") || d.HasChange("dual_auth_delete") {

		instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
		kpAPI, _, err := initKPClient(d, meta, instanceID)
		if err != nil {
			return diag.FromErr(err)
		}
		_, _, key_id := getInstanceAndKeyDataFromCRN(d.Id())

		err = resourceHandlePolicies(context, d, kpAPI, meta, key_id)
		if err != nil {
			return diag.Errorf("Could not update policies: %s", err)
		}
	}
	return resourceIBMKmsKeyPolicyRead(context, d, meta)
}

func resourceIBMKmsKeyPolicyDelete(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// Do not support delete Policies
	log.Println("Warning:  `terraform destroy` does not remove the policies of the Key but only clears the state file. Key Policies get deleted when the associated key resource is destroyed.")
	d.SetId("")
	return nil
}

// multiKeyPoliciesBody is the request body for setting rotation and dual_auth_delete in one call.
// The SDK's SetMultipleKeyPoliciesResource always serializes both policy fields, but the API expects
// one resource per policy, so the resources are typed as the per-policy SDK structs instead.
// Embedding kp.SetKeyPoliciesOneOf satisfies kp.SetKeyPoliciesOneOfIntf; the outer fields take
// precedence over the embedded ones during JSON encoding.
type multiKeyPoliciesBody struct {
	kp.SetKeyPoliciesOneOf
	Metadata  *kp.CollectionMetadata `json:"metadata"`
	Resources []interface{}          `json:"resources"`
}

// resourceHandlePolicies sets the rotation and dual_auth_delete policies configured in the schema.
// While updating a rotation policy, if the user does not set interval_month it is omitted from
// the request, so the policy update only enables or disables the policy.
func resourceHandlePolicies(context context.Context, d *schema.ResourceData, kpAPI *kp.IbmKeyProtectApiV2, meta interface{}, key_id string) error {
	instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
	policy := getPolicyFromSchema(d)
	metadata, err := kpAPI.NewCollectionMetadata(kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsPolicyJSON, 1)
	if err != nil {
		return err
	}

	if policy.Rotation != nil && policy.DualAuthDelete != nil {
		// Both set: send them together in a single request body.
		rotationItem, err := kpAPI.NewKeyPolicyRotation(kp.KeyPolicyRotation_Type_ApplicationVndIbmKmsPolicyJSON, policy.Rotation)
		if err != nil {
			return err
		}
		dualAuthItem, err := kpAPI.NewKeyPolicyDualAuthDelete(kp.KeyPolicyDualAuthDelete_Type_ApplicationVndIbmKmsPolicyJSON, policy.DualAuthDelete)
		if err != nil {
			return err
		}
		multiMetadata, err := kpAPI.NewCollectionMetadata(kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsPolicyJSON, 2)
		if err != nil {
			return err
		}
		body := &multiKeyPoliciesBody{
			Metadata:  multiMetadata,
			Resources: []interface{}{rotationItem, dualAuthItem},
		}
		opts := kpAPI.NewPutPolicyOptions(key_id, instanceID, body)
		// opts.Policy is left nil: it selects a single policy, and the body carries both.
		if _, resp, err := kpAPI.PutPolicyWithContext(context, opts); err != nil {
			if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
				return flex.FmtErrorf("[Error] Error while setting key policies: %q", reasonCode)
			}
			return flex.FmtErrorf("[ERROR] Error while setting key policies: %s", err)
		}
		return nil
	}
	if policy.Rotation != nil {
		item, err := kpAPI.NewKeyPolicyRotation(kp.KeyPolicyRotation_Type_ApplicationVndIbmKmsPolicyJSON, policy.Rotation)
		if err != nil {
			return err
		}
		body, err := kpAPI.NewSetKeyPoliciesOneOfSetKeyPolicyRotation(metadata, []kp.KeyPolicyRotation{*item})
		if err != nil {
			return err
		}
		opts := kpAPI.NewPutPolicyOptions(key_id, instanceID, body)
		rotation := kp.PutPolicyOptions_Policy_Rotation
		opts.Policy = &rotation
		if _, _, err := kpAPI.PutPolicyWithContext(context, opts); err != nil {
			return flex.FmtErrorf("[ERROR] Error while setting key rotation policies: %s", err)
		}
	}
	if policy.DualAuthDelete != nil {
		item, err := kpAPI.NewKeyPolicyDualAuthDelete(kp.KeyPolicyDualAuthDelete_Type_ApplicationVndIbmKmsPolicyJSON, policy.DualAuthDelete)
		if err != nil {
			return err
		}
		body, err := kpAPI.NewSetKeyPoliciesOneOfSetKeyPolicyDualAuthDelete(metadata, []kp.KeyPolicyDualAuthDelete{*item})
		if err != nil {
			return err
		}
		opts := kpAPI.NewPutPolicyOptions(key_id, instanceID, body)
		dualAuth := kp.PutPolicyOptions_Policy_Dualauthdelete // pragma: allowlist secret
		opts.Policy = &dualAuth
		if _, _, err := kpAPI.PutPolicyWithContext(context, opts); err != nil {
			return flex.FmtErrorf("[ERROR] Error while setting dual_auth_delete policies: %s", err)
		}
	}
	return nil
}

// getPolicyFromSchema returns the policies set in the schema; unset policies are nil.
func getPolicyFromSchema(d *schema.ResourceData) kp.SetMultipleKeyPoliciesResource {
	var policy kp.SetMultipleKeyPoliciesResource
	if rotationPolicyInfo, ok := d.GetOk("rotation"); ok {
		rotationPolicyList := rotationPolicyInfo.([]interface{})
		if len(rotationPolicyList) != 0 {
			rotationPolicyMap := rotationPolicyList[0].(map[string]interface{})
			enabled := rotationPolicyMap["enabled"].(bool)
			policy.Rotation = &kp.KeyPolicyRotationRotation{Enabled: &enabled}
			if interval := int64(rotationPolicyMap["interval_month"].(int)); interval != 0 {
				policy.Rotation.IntervalMonth = &interval
			}
		}
	}
	if dualAuthPolicyInfo, ok := d.GetOk("dual_auth_delete"); ok {
		dualAuthPolicyList := dualAuthPolicyInfo.([]interface{})
		if len(dualAuthPolicyList) != 0 {
			enabled := dualAuthPolicyList[0].(map[string]interface{})["enabled"].(bool)
			policy.DualAuthDelete = &kp.KeyPolicyDualAuthDeleteDualAuthDelete{Enabled: &enabled}
		}
	}
	return policy
}
