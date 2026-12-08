// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"fmt"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceIBMKMSkey() *schema.Resource {
	return &schema.Resource{
		ReadContext:   dataSourceIBMKMSKeyRead,
		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Type:    dataSourceIBMKeyV0().CoreConfigSchema().ImpliedType(),
				Upgrade: dataSourceIBMKeyStateUpgradeV0,
				Version: 0,
			},
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Key protect or hpcs instance GUID",
			},
			"key_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "The ID of the key to be fetched",
				ExactlyOneOf: []string{"alias", "key_id"},
			},
			"key_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The name of the key to be fetched",
			},
			"alias": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "The alias associated with the key",
				ExactlyOneOf: []string{"alias", "key_id"},
			},
			"crn": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The CRN of the key",
			},
			"extractable": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "If set to false, key is a nonextractable root key used for wrap and unwrap actions. If set to true, the key as a standard key that you can store in your apps and services.",
			},
			"aliases": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The aliases associated with the key",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"limit": {
				Type:       schema.TypeInt,
				Optional:   true,
				Deprecated: "This attribute will be removed in the next major version.",
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
				Default:      "public",
			},
			"key_ring_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The ID that identifies the key ring.",
			},
			"policies": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"rotation": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"interval_month": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"enabled": {
										Type:     schema.TypeBool,
										Computed: true,
									},
								},
							},
						},
						"dual_auth_delete": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"auth_expiration": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"enabled": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"set_key_deletion": {
										Type:     schema.TypeBool,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMKMSKeyRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID, ok := d.Get("instance_id").(string)
	if !ok {
		return diag.Errorf("instance_id not defined")
	}
	var idIsSet bool
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	var keyID string

	alias, ok := d.GetOk("alias")
	if ok {
		if keyStr, ok := alias.(string); ok {
			keyID = keyStr
			idIsSet = true
		}
	}

	keyConf, ok := d.GetOk("key_id")
	if ok {
		if keyStr, ok := keyConf.(string); ok {
			keyID = keyStr
			idIsSet = true
		}
	}
	if !idIsSet {
		return diag.Errorf("key_id or alias must be set")
	}
	ko := &kp.GetKeyOptions{
		ID:              &keyID,
		BluemixInstance: &instanceID,
	}

	key, _, err := kpAPI.GetKeyWithContext(context, ko)
	if err != nil {
		return diag.FromErr(err)
	}
	if len(key.Resources) == 0 {
		return diag.Errorf("did not obtain a key using identifier %s", keyID)
	}
	m := make(map[string]interface{})
	// TODO: endpoint_type, instance type
	r := key.Resources[0]
	if r.ID != nil {
		m["key_id"] = *r.ID
	}
	if r.Name != nil {
		m["key_name"] = *r.Name
	}
	if r.Aliases != nil {
		aliases := make([]string, 0, len(r.Aliases))
		for _, a := range r.Aliases {
			aliases = append(aliases, a)
		}
		m["aliases"] = aliases
	}
	if r.Crn != nil {
		m["crn"] = *r.Crn
	}
	if r.Extractable != nil {
		m["extractable"] = bool(*r.Extractable)
	}
	if r.KeyRingID != nil {
		m["key_ring_id"] = *r.KeyRingID
	}
	pm := map[string]interface{}{}
	if r.Rotation != nil {
		rm := map[string]interface{}{}
		rp := r.Rotation
		if rp.Enabled != nil {
			rm["enabled"] = bool(*rp.Enabled)
		}
		if rp.IntervalMonth != nil {
			rm["interval_month"] = int(*rp.IntervalMonth)
		}
		pm["rotation"] = []map[string]interface{}{rm}
	}
	if r.DualAuthDelete != nil {
		dm := map[string]interface{}{}
		dp := r.DualAuthDelete
		if dp.AuthExpiration != nil {
			dm["auth_expiration"] = dp.AuthExpiration.String()
		}
		if dp.Enabled != nil {
			dm["enabled"] = bool(*dp.Enabled)
		}
		if dp.KeySetForDeletion != nil {
			dm["set_key_deletion"] = bool(*dp.KeySetForDeletion)
		}
		pm["dual_auth_delete"] = []map[string]interface{}{dm}
	}
	if len(pm) > 0 {
		m["policies"] = []map[string]interface{}{pm}
	}
	d.SetId(fmt.Sprintf("%s/%s", instanceID, keyID))
	if err := d.Set("instance_id", instanceID); err != nil {
		return diag.Errorf("error setting instance_id: %s", err)
	}
	for k, v := range m {
		if err := d.Set(k, v); err != nil {
			return diag.Errorf("error setting %s: %s", k, err)
		}
	}

	return nil
}

func dataSourceIBMKeyV0() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"key_protect_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"key_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"keys": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"aliases": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"key_ring_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The key ring id of the key to be fetched",
						},
						"crn": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"standard_key": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"policies": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"rotation": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"created_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"creation_date": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"crn": {
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
												},
												"updated_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"last_update_date": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"interval_month": {
													Type:     schema.TypeInt,
													Computed: true,
												},
												"enabled": {
													Type:     schema.TypeBool,
													Computed: true,
												},
											},
										},
									},
									"dual_auth_delete": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"created_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"creation_date": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"crn": {
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
												},
												"updated_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"last_update_date": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"enabled": {
													Type:     schema.TypeBool,
													Computed: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMKeyStateUpgradeV0(ctx context.Context, rawState map[string]interface{}, meta interface{}) (map[string]interface{}, error) {
	if rawKeys, ok := rawState["keys"].([]interface{}); ok && len(rawKeys) > 0 {
		if firstKey, ok := rawKeys[0].(map[string]interface{}); ok {
			if policies, ok := firstKey["policies"]; ok && policies != nil {
				rawState["policies"] = policies
			}
		}
		delete(rawState, "keys")
	}

	return rawState, nil
}
