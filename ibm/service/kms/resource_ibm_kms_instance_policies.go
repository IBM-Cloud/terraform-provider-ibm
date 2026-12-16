// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMKmsInstancePolicy() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsInstancePolicyCreate,
		ReadContext:   resourceIBMKmsInstancePoliciesRead,
		UpdateContext: resourceIBMKmsInstancePolicyUpdate,
		DeleteContext: resourceIBMKmsInstancePolicyDelete,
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
				Description:      "Key protect or hpcs instance GUID or CRN",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
			},
			"dual_auth_delete": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Data associated with the dual authorization delete policy for instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a dual authorization policy for the instance.",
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
						"last_updated": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Updates when the policy is replaced or modified. The date format follows RFC 3339.",
						},
					},
				},
			},
			"rotation": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Data associated with the rotation policy for instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a rotation policy for the instance.",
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
						"last_updated": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Updates when the policy is replaced or modified. The date format follows RFC 3339.",
						},
						"interval_month": {
							Type:         schema.TypeInt,
							Optional:     true,
							Description:  "Specifies the rotation time interval in months for the instance.",
							ValidateFunc: validate.ValidateAllowedRangeInt(1, 12),
						},
					},
				},
			},
			"key_create_import_access": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Data associated with the key create import access policy for the instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a KCIA policy for the instance.",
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
						"last_updated": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Updates when the policy is replaced or modified. The date format follows RFC 3339.",
						},
						"create_root_key": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to create root keys in the instance.",
							Default:     true,
						},
						"create_standard_key": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to create standard keys in the instance.",
							Default:     true,
						},
						"import_root_key": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to import root keys into the instance.",
							Default:     true,
						},
						"import_standard_key": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to import standard keys into the instance.",
							Default:     true,
						},
						"enforce_token": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "If set to true, the service prevents you or any authorized users from importing key material into the specified service instance without using an import token.",
							Default:     false,
						},
					},
				},
			},
			"metrics": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Data associated with the metric policy for instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "If set to true, Key Protect enables a metrics policy on the instance.",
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
						"last_updated": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Updates when the policy is replaced or modified. The date format follows RFC 3339.",
						},
					},
				},
			},
		},
	}
}

func resourceIBMKmsInstancePolicyCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
	kpAPI, instanceCRN, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	err = policyCreateOrUpdate(ctx, d, kpAPI)
	if err != nil {
		return diag.Errorf("Could not create the policies: %s", err)
	}
	d.SetId(*instanceCRN)
	return resourceIBMKmsInstancePoliciesRead(ctx, d, meta)
}

func resourceIBMKmsInstancePoliciesRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	_, instanceID, _ := getInstanceAndKeyDataFromCRN(d.Id())
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	policyOpts := kpAPI.NewGetInstancePolicyOptions(instanceID)
	raw, resp, err := getInstancePolicyRaw(ctx, kpAPI, policyOpts)
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 409) {
			d.SetId("")
			return nil
		}
		return diag.Errorf("[ERROR] Get Policies failed with error : %s", err)
	}
	polResp, err := decodeInstancePolicies(raw)
	if err != nil {
		return diag.Errorf("[ERROR] Failed to decode instance policies: %s", err)
	}
	d.Set("instance_id", instanceID)

	policies := FlattenInstancePolicies(polResp)
	for attr, val := range policies {
		if val != nil {
			d.Set(attr, val)
		}
	}

	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}

	return nil
}

func resourceIBMKmsInstancePolicyUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if d.HasChange("rotation") || d.HasChange("dual_auth_delete") || d.HasChange("metrics") || d.HasChange("key_create_import_access") {

		instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
		kpAPI, _, err := initKPClient(d, meta, instanceID)
		if err != nil {
			return diag.FromErr(err)
		}

		err = policyCreateOrUpdate(ctx, d, kpAPI)
		if err != nil {
			return diag.Errorf("Could not update the policies: %s", err)
		}
	}
	return resourceIBMKmsInstancePoliciesRead(ctx, d, meta)
}

func resourceIBMKmsInstancePolicyDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// Do not support delete Policies
	log.Println("[WARN] `terraform destroy` does not remove the policies of the Instance but only clears the state file. Instance Policies get deleted when the associated instance resource is destroyed.")
	d.SetId("")
	return nil
}

func policyCreateOrUpdate(ctx context.Context, d *schema.ResourceData, kpAPI *kp.IbmKeyProtectApiV2) error {
	instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
	policyList := make([]kp.SetMultipleInstancePoliciesResourcesItem, 0, 4)
	add := func(policyType string, enabled bool, attrs *kp.SetMultipleInstancePoliciesResourcesItemPolicyDataAttributes) error {
		data, err := kpAPI.NewSetMultipleInstancePoliciesResourcesItemPolicyData(enabled)
		if err != nil {
			return err
		}
		data.Attributes = attrs
		item, err := kpAPI.NewSetMultipleInstancePoliciesResourcesItem(policyType, data)
		if err != nil {
			return err
		}
		policyList = append(policyList, *item)
		return nil
	}
	first := func(attr string) map[string]interface{} {
		list, ok := d.Get(attr).([]interface{})
		if !ok || len(list) == 0 {
			return nil
		}
		m, _ := list[0].(map[string]interface{})
		return m
	}

	if da := first("dual_auth_delete"); da != nil {
		err := add(kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Dualauthdelete, da["enabled"].(bool), nil)
		if err != nil {
			return err
		}
	}

	if rot := first("rotation"); rot != nil {
		var attrs *kp.SetMultipleInstancePoliciesResourcesItemPolicyDataAttributes
		// For case when enabled = false && no input to interval month.
		if iM := int64(rot["interval_month"].(int)); iM != 0 {
			attrs = &kp.SetMultipleInstancePoliciesResourcesItemPolicyDataAttributes{IntervalMonth: &iM}
		}
		err := add(kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Rotation, rot["enabled"].(bool), attrs)
		if err != nil {
			return err
		}
	}

	if met := first("metrics"); met != nil {
		err := add(kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Metrics, met["enabled"].(bool), nil)
		if err != nil {
			return err
		}
	}

	if kcia := first("key_create_import_access"); kcia != nil {
		enabled := kcia["enabled"].(bool)
		var attrs *kp.SetMultipleInstancePoliciesResourcesItemPolicyDataAttributes
		// we must make sure not to attempt any updates on attributes when enabled is false or face input validation errors
		if enabled {
			createRootKey := kcia["create_root_key"].(bool)
			createStandardKey := kcia["create_standard_key"].(bool)
			importRootKey := kcia["import_root_key"].(bool)
			importStandardKey := kcia["import_standard_key"].(bool)
			enforceToken := kcia["enforce_token"].(bool)
			attrs = &kp.SetMultipleInstancePoliciesResourcesItemPolicyDataAttributes{
				CreateRootKey:     &createRootKey,
				CreateStandardKey: &createStandardKey,
				ImportRootKey:     &importRootKey,
				ImportStandardKey: &importStandardKey,
				EnforceToken:      &enforceToken,
			}
		}
		err := add(kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Keycreateimportaccess, enabled, attrs)
		if err != nil {
			return err
		}
	}

	if len(policyList) == 0 {
		return nil
	}
	metadata, err := kpAPI.NewCollectionMetadata(kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsPolicyJSON, int64(len(policyList)))
	if err != nil {
		return err
	}
	body, err := kpAPI.NewSetInstancePoliciesOneOfSetMultipleInstancePolicies(metadata, policyList)
	if err != nil {
		return err
	}
	_, err = kpAPI.PutInstancePolicyWithContext(ctx, kpAPI.NewPutInstancePolicyOptions(instanceID, body))
	if err != nil {
		return flex.FmtErrorf("[ERROR] Error while setting instance policies: %s", err)
	}
	return nil
}
