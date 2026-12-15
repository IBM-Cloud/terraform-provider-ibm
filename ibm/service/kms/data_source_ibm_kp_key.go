// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"fmt"

	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceIBMkey() *schema.Resource {
	return &schema.Resource{
		ReadContext:        dataSourceIBMKeyRead,
		DeprecationMessage: "Use data.ibm_kms_key instead.",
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
	var diags diag.Diagnostics
	var keyName string

	instanceID, ok := d.Get("instance_id").(string)
	if !ok {
		return diag.Errorf("instance_id not defined")
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	keyConf, ok := d.GetOk("key_name")
	if ok {
		if keyStr, ok := keyConf.(string); ok {
			keyName = keyStr
		}
	}

	opts := &kp.GetKeysOptions{
		BluemixInstance: &instanceID,
	}
	if keyName != "" {
		searchTerm := fmt.Sprintf("name:%s", keyName)
		opts.Search = &searchTerm
	}
	keys, _, err := kpAPI.GetKeysWithContext(ctx, opts)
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
		keyList = append(keyList, keyInstance)
	}
	d.Set("keys", keyList)
	d.SetId(instanceID)
	d.Set("instance_id", instanceID)

	return diags
}
