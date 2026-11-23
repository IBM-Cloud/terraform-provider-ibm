// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceIBMKmsInstancePolicies() *schema.Resource {
	return &schema.Resource{
		ReadContext: resourceIBMKmsInstancePolicyRead,

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				Description:      "Key protect or hpcs instance GUID or CRN",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"policy_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "Type of Policy to be Retrieved",
				ValidateFunc: validate.ValidateAllowedPolicyType([]string{"dualAuthDelete", "keyCreateImportAccess", "metrics", "rotation"}),
			},
			"dual_auth_delete": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Data associated with the dual auth delete policy for instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Data associated with enable/disable dual authorization policy for the instance.",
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
				Computed:    true,
				Description: "Data associated with the rotation policy for instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Data associated with enable/disable of rotation policy for the instance",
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
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Specifies the rotation time interval in months for the instance",
						},
					},
				},
			},
			"key_create_import_access": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Data associated with the key create import access policy for the instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Data associated with enable/disable KCIA policy for the instance.",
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
							Computed:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to create root keys in the instance.",
						},
						"create_standard_key": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to create standard keys in the instance.",
						},
						"import_root_key": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to import root keys into the instance.",
						},
						"import_standard_key": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "If set to true, Key Protect allows you or any authorized users to import standard keys into the instance.",
						},
						"enforce_token": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "If set to true, the service prevents you or any authorized users from importing key material into the specified service instance without using an import token.",
						},
					},
				},
			},
			"metrics": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Data associated with the metric policy for the instance",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Data associated with enable/disable metrics policy on the instance.",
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

func resourceIBMKmsInstancePolicyRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	var instID string
	var pt string
	if idPtr, ok := d.GetOk("instance_id"); !ok {
		return diag.Errorf("[ERROR] Error retrieving instance policies: %s", "instance_id attribute not found")
	} else {
		instID = idPtr.(string)
	}
	if ptPtr, ok := d.GetOk("policy_type"); !ok {
		return diag.Errorf("[ERROR] Error retrieving instance policies: %s", "policy_type attribute not found")
	} else {
		pt = ptPtr.(string)
	}
	kpAPI, err := meta.(conns.ClientSession).KeyManagementAPI()
	if err != nil {
		return diag.FromErr(err)
	}

	po := &kp.GetInstancePolicyOptions{
		Policy:          &pt,
		BluemixInstance: &instID,
	}
	result, _, err := kpAPI.GetInstancePolicyWithContext(context, po)
	if err != nil {
		return diag.Errorf("[ERROR] Error retrieving instance policy: %s", err)
	}

	rotationList := make([]map[string]interface{}, 0)
	dualAuthList := make([]map[string]interface{}, 0)
	metricsList := make([]map[string]interface{}, 0)
	keyCreateImportAccessList := make([]map[string]interface{}, 0)

	if pt != "" {
		switch v := result.(type) {
		case *kp.GetInstancePoliciesOneOfGetInstancePolicyRotation:
			for _, r := range v.Resources {
				m := map[string]interface{}{}
				if r.CreatedBy != nil {
					m["created_by"] = *r.CreatedBy
				}
				if r.CreationDate != nil {
					m["creation_date"] = r.CreationDate.String()
				}
				if r.UpdatedBy != nil {
					m["updated_by"] = *r.UpdatedBy
				}
				if r.LastUpdated != nil {
					m["last_updated"] = r.LastUpdated.String()
				}
				if r.PolicyData != nil {
					if r.PolicyData.Enabled != nil {
						m["enabled"] = *r.PolicyData.Enabled
					}
					if r.PolicyData.Attributes != nil {
						if r.PolicyData.Attributes.IntervalMonth != nil {
							m["interval_month"] = int(*r.PolicyData.Attributes.IntervalMonth)
						}
					}
				}
				rotationList = append(rotationList, m)
			}
		case *kp.GetInstancePoliciesOneOfGetInstancePolicyDualAuthDelete:
			for _, r := range v.Resources {
				m := map[string]interface{}{}
				if r.CreatedBy != nil {
					m["created_by"] = *r.CreatedBy
				}
				if r.CreationDate != nil {
					m["creation_date"] = r.CreationDate.String()
				}
				if r.UpdatedBy != nil {
					m["updated_by"] = *r.UpdatedBy
				}
				if r.LastUpdated != nil {
					m["last_updated"] = r.LastUpdated.String()
				}
				if r.PolicyData != nil && r.PolicyData.Enabled != nil {
					m["enabled"] = *r.PolicyData.Enabled
				}
				dualAuthList = append(dualAuthList, m)
			}
		case *kp.GetInstancePoliciesOneOfGetInstancePolicyMetrics:
			for _, r := range v.Resources {
				m := map[string]interface{}{}
				if r.CreatedBy != nil {
					m["created_by"] = *r.CreatedBy
				}
				if r.CreationDate != nil {
					m["creation_date"] = r.CreationDate.String()
				}
				if r.UpdatedBy != nil {
					m["updated_by"] = *r.UpdatedBy
				}
				if r.LastUpdated != nil {
					m["last_updated"] = r.LastUpdated.String()
				}
				if r.PolicyData != nil && r.PolicyData.Enabled != nil {
					m["enabled"] = *r.PolicyData.Enabled
				}
				metricsList = append(metricsList, m)
			}
		case *kp.GetInstancePoliciesOneOfGetInstancePolicyKeyCreateImportAccess:
			for _, r := range v.Resources {
				m := map[string]interface{}{}
				if r.CreatedBy != nil {
					m["created_by"] = *r.CreatedBy
				}
				if r.CreationDate != nil {
					m["creation_date"] = r.CreationDate.String()
				}
				if r.UpdatedBy != nil {
					m["updated_by"] = *r.UpdatedBy
				}
				if r.LastUpdated != nil {
					m["last_updated"] = r.LastUpdated.String()
				}
				if r.PolicyData != nil {
					if r.PolicyData.Enabled != nil {
						m["enabled"] = *r.PolicyData.Enabled
					}
					if r.PolicyData.Attributes != nil {
						if r.PolicyData.Attributes.CreateRootKey != nil {
							m["create_root_key"] = *r.PolicyData.Attributes.CreateRootKey
						}
						if r.PolicyData.Attributes.CreateStandardKey != nil {
							m["create_standard_key"] = *r.PolicyData.Attributes.CreateStandardKey
						}
						if r.PolicyData.Attributes.ImportRootKey != nil {
							m["import_root_key"] = *r.PolicyData.Attributes.ImportRootKey
						}
						if r.PolicyData.Attributes.ImportStandardKey != nil {
							m["import_standard_key"] = *r.PolicyData.Attributes.ImportStandardKey
						}
						if r.PolicyData.Attributes.EnforceToken != nil {
							m["enforce_token"] = *r.PolicyData.Attributes.EnforceToken
						}
					}
				}
				keyCreateImportAccessList = append(keyCreateImportAccessList, m)
			}
		default:
			return diag.Errorf("Invalid Policy Type")
		}
	} else {
		switch v := result.(type) {
		case *kp.GetInstancePoliciesOneOfGetMultipleInstancePolicies:
			for _, r := range v.Resources {
				policyType := ""
				if r.PolicyType != nil {
					policyType = *r.PolicyType
				}
				m := map[string]interface{}{}
				if r.CreatedBy != nil {
					m["created_by"] = *r.CreatedBy
				}
				if r.CreationDate != nil {
					m["creation_date"] = r.CreationDate.String()
				}
				if r.UpdatedBy != nil {
					m["updated_by"] = *r.UpdatedBy
				}
				if r.LastUpdated != nil {
					m["last_updated"] = r.LastUpdated.String()
				}
				if r.PolicyData != nil {
					if r.PolicyData.Enabled != nil {
						m["enabled"] = *r.PolicyData.Enabled
					}
					if r.PolicyData.Attributes != nil {
						if r.PolicyData.Attributes.IntervalMonth != nil {
							m["interval_month"] = int(*r.PolicyData.Attributes.IntervalMonth)
						}
						if r.PolicyData.Attributes.CreateRootKey != nil {
							m["create_root_key"] = *r.PolicyData.Attributes.CreateRootKey
						}
						if r.PolicyData.Attributes.CreateStandardKey != nil {
							m["create_standard_key"] = *r.PolicyData.Attributes.CreateStandardKey
						}
						if r.PolicyData.Attributes.ImportRootKey != nil {
							m["import_root_key"] = *r.PolicyData.Attributes.ImportRootKey
						}
						if r.PolicyData.Attributes.ImportStandardKey != nil {
							m["import_standard_key"] = *r.PolicyData.Attributes.ImportStandardKey
						}
						if r.PolicyData.Attributes.EnforceToken != nil {
							m["enforce_token"] = *r.PolicyData.Attributes.EnforceToken
						}
					}
				}
				switch policyType {
				case "rotation":
					rotationList = append(rotationList, m)
				case "dualAuthDelete":
					dualAuthList = append(dualAuthList, m)
				case "metrics":
					metricsList = append(metricsList, m)
				case "keyCreateImportAccess":
					keyCreateImportAccessList = append(keyCreateImportAccessList, m)
				}
			}
		case *kp.GetInstancePoliciesOneOf:
			for _, r := range v.Resources {
				policyType := ""
				if r.PolicyType != nil {
					policyType = *r.PolicyType
				}
				m := map[string]interface{}{}
				if r.CreatedBy != nil {
					m["created_by"] = *r.CreatedBy
				}
				if r.CreationDate != nil {
					m["creation_date"] = r.CreationDate.String()
				}
				if r.UpdatedBy != nil {
					m["updated_by"] = *r.UpdatedBy
				}
				if r.LastUpdated != nil {
					m["last_updated"] = r.LastUpdated.String()
				}
				if r.PolicyData != nil && r.PolicyData.Enabled != nil {
					m["enabled"] = *r.PolicyData.Enabled
				}
				switch policyType {
				case "rotation":
					rotationList = append(rotationList, m)
				case "dualAuthDelete":
					dualAuthList = append(dualAuthList, m)
				case "metrics":
					metricsList = append(metricsList, m)
				case "keyCreateImportAccess":
					keyCreateImportAccessList = append(keyCreateImportAccessList, m)
				}
			}
		default:
			return diag.Errorf("Unexpected result type for multiple instance policies: %T", result)
		}
	}

	if pt != "" {
		switch pt {
		case "rotation":
			d.Set("rotation", rotationList)
		case "dualAuthDelete":
			d.Set("dual_auth_delete", dualAuthList)
		case "metrics":
			d.Set("metrics", metricsList)
		case "keyCreateImportAccess":
			d.Set("key_create_import_access", keyCreateImportAccessList)
		}
	} else {
		d.Set("rotation", rotationList)
		d.Set("dual_auth_delete", dualAuthList)
		d.Set("metrics", metricsList)
		d.Set("key_create_import_access", keyCreateImportAccessList)
	}

	d.Set("instance_id", instID)
	d.SetId(instID)

	return nil
}
