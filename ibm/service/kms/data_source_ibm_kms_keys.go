// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"fmt"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var validateSortField = validate.ValidateAllowedStringValues([]string{
	kp.GetKeysOptions_Sort_ID,
	kp.GetKeysOptions_Sort_Creationdate,
	kp.GetKeysOptions_Sort_Deletiondate,
	kp.GetKeysOptions_Sort_Expirationdate,
	kp.GetKeysOptions_Sort_Extractable,
	kp.GetKeysOptions_Sort_Imported,
	kp.GetKeysOptions_Sort_Lastrotatedate,
	kp.GetKeysOptions_Sort_Lastupdatedate,
	kp.GetKeysOptions_Sort_State,
})

// validateKeysSort accepts a comma-separated list of sort fields, each with an
// optional "-" prefix (descending), e.g. "state,-lastUpdateDate".
func validateKeysSort(v interface{}, k string) (ws []string, errs []error) {
	for _, field := range strings.Split(v.(string), ",") {
		w, e := validateSortField(strings.TrimPrefix(field, "-"), k)
		ws = append(ws, w...)
		errs = append(errs, e...)
	}
	return ws, errs
}

func DataSourceIBMKMSkeys() *schema.Resource {
	return &schema.Resource{
		ReadContext:   dataSourceIBMKMSKeysRead,
		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Type:    dataSourceIBMKeysv0().CoreConfigSchema().ImpliedType(),
				Upgrade: dataSourceIBMKeysStateUpgradeV0,
				Version: 0,
			},
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "Key protect or HPCS instance GUID",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"key_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The name of the key to be fetched",
				ConflictsWith: []string{"key_id"},
			},
			"limit": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Limit till the keys to be fetched",
			},
			"offset": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(0),
				Description:  "Number of keys to skip before returning results",
			},
			"sort": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validateKeysSort,
				Description:  "Comma-separated properties to sort the returned keys by. Prefix a property with \"-\" for descending order",
			},
			"alias": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The name of the key to be fetched",
				ConflictsWith: []string{"key_id"},
			},
			"key_id": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The ID of the key to look for",
				ConflictsWith: []string{"key_name", "alias"},
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
				ForceNew:     true,
				Default:      "public",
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
						"key_ring_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The key ring id of the key to be fetched",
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
												"crn": {
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
												},
												"created_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"creation_date": {
													Type:     schema.TypeString,
													Computed: true,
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
												"crn": {
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
												},
												"created_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"creation_date": {
													Type:     schema.TypeString,
													Computed: true,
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

func dataSourceIBMKMSKeysRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	var instanceID string
	if id, ok := d.GetOk("instance_id"); !ok {
		return diag.Errorf("[ERROR] Error retrieving instance policies: %s", "instance_id attribute not found")
	} else {
		if iID, ok := id.(string); ok {
			instanceID = iID
		}
	}

	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	ko := &kp.GetKeysOptions{
		BluemixInstance: &instanceID,
	}
	if l, ok := d.GetOk("limit"); ok {
		limit := int64(l.(int))
		ko.Limit = &limit
	}
	if o, ok := d.GetOk("offset"); ok {
		offset := int64(o.(int))
		ko.Offset = &offset
	}
	if s, ok := d.GetOk("sort"); ok {
		sort := s.(string)
		ko.Sort = &sort
	}
	keyName, hasName := d.GetOk("key_name")
	alias, hasAlias := d.GetOk("alias")
	switch {
	case hasName && hasAlias:
		if keyName != alias {
			return diag.Errorf("[ERROR] key_name and alias must have the same value when both are set")
		}
		searchTerm := fmt.Sprintf("name:alias:%s", keyName)
		ko.Search = &searchTerm
	case hasName:
		searchTerm := fmt.Sprintf("name:%s", keyName)
		ko.Search = &searchTerm
	case hasAlias:
		searchTerm := fmt.Sprintf("alias:%s", alias)
		ko.Search = &searchTerm
	}
	if keyID, ok := d.GetOk("key_id"); ok {
		searchTerm := fmt.Sprintf("%s", keyID)
		ko.Search = &searchTerm
	}
	keys, _, err := kpAPI.GetKeysWithContext(context, ko)
	if err != nil {
		return diag.FromErr(err)
	}
	keyList := make([]map[string]interface{}, 0)
	for _, key := range keys.Resources {
		keyInstance := map[string]interface{}{}
		keyInstance["id"] = key.ID
		keyInstance["name"] = key.Name
		keyInstance["crn"] = key.Crn
		keyInstance["standard_key"] = key.Extractable
		keyInstance["description"] = key.Description
		keyInstance["aliases"] = key.Aliases
		keyInstance["key_ring_id"] = key.KeyRingID
		// policies
		pm := map[string]interface{}{}
		if key.Rotation != nil {
			rm := map[string]interface{}{}
			rp := key.Rotation
			if rp.Enabled != nil {
				rm["enabled"] = bool(*rp.Enabled)
			}
			if rp.IntervalMonth != nil {
				rm["interval_month"] = int(*rp.IntervalMonth)
			}
			pm["rotation"] = []map[string]interface{}{rm}
		}
		if key.DualAuthDelete != nil {
			dm := map[string]interface{}{}
			dp := key.DualAuthDelete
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
			keyInstance["policies"] = []map[string]interface{}{pm}
		}
		keyList = append(keyList, keyInstance)
	}
	d.Set("keys", keyList)

	d.SetId(instanceID)
	d.Set("instance_id", instanceID)
	return nil
}

func dataSourceIBMKeysv0() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "Key protect or hpcs instance GUID",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"key_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The name of the key to be fetched",
				ConflictsWith: []string{"alias", "key_id"},
			},
			"limit": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Limit till the keys to be fetched",
			},
			"alias": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The name of the key to be fetched",
				ConflictsWith: []string{"key_name", "key_id"},
			},
			"key_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"alias", "key_name"},
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
				ForceNew:     true,
				Default:      "public",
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
						"key_ring_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The key ring id of the key to be fetched",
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
												"crn": {
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
												},
												"created_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"creation_date": {
													Type:     schema.TypeString,
													Computed: true,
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
												"crn": {
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Cloud Resource Name (CRN) that uniquely identifies your cloud resources.",
												},
												"created_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"creation_date": {
													Type:     schema.TypeString,
													Computed: true,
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

func dataSourceIBMKeysStateUpgradeV0(ctx context.Context, rawState map[string]interface{}, meta interface{}) (map[string]interface{}, error) {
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
