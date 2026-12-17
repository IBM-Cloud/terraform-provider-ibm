// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceIBMKMSKmipAdapterBaseSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"adapter_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The UUID of the KMIP adapter to be fetched",
		},
		"name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The name of the KMIP adapter to be fetched",
		},
		"description": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The description of the KMIP adapter to be fetched",
		},
		"profile": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The profile of the KMIP adapter to be fetched",
		},
		"profile_data": {
			Type:        schema.TypeMap,
			Computed:    true,
			Description: "The data specific to the KMIP Adapter profile",
		},
		"created_by": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The unique identifier that is associated with the entity that created the adapter.",
		},
		"created_at": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The date when a resource was created. The date format follows RFC 3339.",
		},
		"updated_by": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The unique identifier that is associated with the entity that updated the adapter.",
		},
		"updated_at": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The date when a resource was updated. The date format follows RFC 3339.",
		},
	}
}

func DataSourceIBMKMSKmipAdapter() *schema.Resource {
	baseMap := dataSourceIBMKMSKmipAdapterBaseSchema()

	baseMap["endpoint_type"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
		Description:  "public or private",
	}

	baseMap["instance_id"] = &schema.Schema{
		Type:             schema.TypeString,
		Required:         true,
		Description:      "Key protect or hpcs instance GUID",
		DiffSuppressFunc: suppressKMSInstanceIDDiff,
	}
	baseMap["adapter_id"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		ExactlyOneOf: []string{"adapter_id", "name"},
	}
	baseMap["name"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		ExactlyOneOf: []string{"adapter_id", "name"},
	}

	return &schema.Resource{
		ReadContext: dataSourceIBMKMSKmipAdapterRead,
		Schema:      baseMap,
	}
}

func dataSourceIBMKMSKmipAdapterRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// initialize API
	instanceID := getInstanceIDFromResourceData(d, "instance_id")
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	var nameOrID string
	adaptID, ok := d.GetOk("adapter_id")
	if ok {
		nameOrID = adaptID.(string)
	}
	if name, ok := d.GetOk("name"); ok {
		nameOrID = name.(string)
	}
	// call GetKMIPAdapter api
	ao := kpAPI.NewGetKmipAdapterOptions(nameOrID, instanceID)

	adapter, _, err := kpAPI.GetKmipAdapterWithContext(context, ao)
	if err != nil {
		return diag.FromErr(err)
	}

	var kmipAdapter kp.KMIPAdapter
	if adapter != nil {
		if len(adapter.Resources) != 1 {
			return diag.Errorf("[ERROR] Get KMIP adapter returned %d adapters, expected 1", len(adapter.Resources))
		}
		kmipAdapter = adapter.Resources[0]
	}
	// set computed values
	if err := populateKMIPAdapterSchemaDataFromStruct(d, &kmipAdapter, instanceID); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
