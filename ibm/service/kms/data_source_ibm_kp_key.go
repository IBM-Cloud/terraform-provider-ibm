// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceIBMkey() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMKeyRead,

		Schema: map[string]*schema.Schema{
			"key_protect_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"instance_id"},
			},
			"instance_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"key_protect_id"},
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
						"standard_key": {
							Type:     schema.TypeBool,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMKeyRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	var instanceID string
	var keyID string
	if nameOrID, ok := d.GetOk("adapter_id"); ok {
		instanceID = nameOrID.(string)
	}
	if kpID, ok := d.GetOk("key_protect_id"); ok {
		instanceID = kpID.(string)
	}
	if id, ok := d.GetOk("key_name"); ok {
		keyID = id.(string)
	} else {
		return diag.FromErr(errors.New("key_name was not defined"))
	}
	api, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	opts := api.NewGetKeyOptions(keyID, instanceID)
	keyResp, _, err := api.GetKeyWithContext(ctx, opts)
	if err != nil {
		return diag.Errorf(
			"Get Keys failed with error: %s", err,
		)
	}
	retreivedKeys := keyResp.Resources
	if len(retreivedKeys) != 1 {
		return diag.Errorf("No keys in instance  %s", instanceID)
	}

	keyMap := make([]map[string]interface{}, 0, len(retreivedKeys))

	for _, key := range retreivedKeys {
		keyInstance := make(map[string]interface{})
		keyInstance["id"] = key.ID
		keyInstance["name"] = key.Name
		keyInstance["crn"] = key.Crn
		keyInstance["standard_key"] = key.Extractable
		keyMap = append(keyMap, keyInstance)
	}

	d.SetId(instanceID)
	d.Set("keys", keyMap)
	d.Set("key_protect_id", instanceID)

	return nil
}
