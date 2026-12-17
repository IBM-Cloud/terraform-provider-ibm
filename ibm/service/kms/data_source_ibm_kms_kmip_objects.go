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

func DataSourceIBMKMSKMIPObjects() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMKmsKMIPObjectList,
		Importer:    &schema.ResourceImporter{},
		Schema: map[string]*schema.Schema{
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
			},
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "Key protect Instance GUID",
				ForceNew:         true,
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"adapter_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				Description:  "The id of the KMIP adapter that contains the cert",
				ForceNew:     true,
				ExactlyOneOf: []string{"adapter_id", "adapter_name"},
			},
			"adapter_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				Description:  "The name of the KMIP adapter that contains the cert",
				ForceNew:     true,
				ExactlyOneOf: []string{"adapter_id", "adapter_name"},
			},
			"limit": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Limit of how many objects to be fetched",
			},
			"offset": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Offset of objects to be fetched",
			},
			"show_total_count": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Flag to return the count of how many objects there are in total after the filter",
			},
			"object_state_filter": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "A list of integers representing Object States to filter for",
				Elem: &schema.Schema{
					Type: schema.TypeInt,
				},
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "If show_total_count is true, this will contain the total number of KMIP objects after pagination.",
			},
			"objects": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The objects contained in the specified adapter",
				Elem: &schema.Resource{
					Schema: dataSourceIBMKMSKMIPObjectBaseSchema(true),
				},
			},
		},
	}
}

func dataSourceIBMKmsKMIPObjectList(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// initialize API
	instanceID := getInstanceIDFromResourceData(d, "instance_id")
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	// get adapterID
	nameOrID, hasID := d.GetOk("adapter_id")
	if !hasID {
		nameOrID = d.Get("adapter_name")
	}
	adapterNameOrID := nameOrID.(string)
	aOpts := kpAPI.NewGetKmipAdapterOptions(adapterNameOrID, instanceID)

	aResp, _, err := kpAPI.GetKmipAdapterWithContext(ctx, aOpts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while retrieving KMIP adapter to list KMIP objects: %s", err)
	}
	if len(aResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get KMIP adapter returned %d adapters, expected 1", len(aResp.Resources))
	}
	adapter := aResp.Resources[0]
	if err = d.Set("adapter_id", adapter.ID); err != nil {
		return diag.Errorf("[ERROR] Error setting adapter_id: %s", err)
	}
	if err = d.Set("adapter_name", adapter.Name); err != nil {
		return diag.Errorf("[ERROR] Error setting adapter_name: %s", err)
	}

	opts := kpAPI.NewGetKmipObjectsOptions(adapterNameOrID, instanceID)
	if limit, ok := d.GetOk("limit"); ok {
		limitVal := int64(limit.(int))
		opts.SetLimit(int64(limitVal))
	}
	if offset, ok := d.GetOk("offset"); ok {
		offsetVal := int64(offset.(int))
		opts.SetOffset(int64(offsetVal))
	}
	var showTotalCountEnabled bool
	if showTotalCount, ok := d.GetOk("show_total_count"); ok {
		showTotalCountEnabled := showTotalCount.(bool)
		opts.SetTotalCount(showTotalCountEnabled)
	}
	if stateFilter, ok := d.GetOk("object_state_filter"); ok {
		arrayVal, ok2 := stateFilter.([]any)
		if !ok2 {
			return diag.Errorf("[ERROR] Error converting object_state_filter into []any")
		}
		stateArr := make([]int64, 0, len(arrayVal))
		for _, myint := range arrayVal {
			stateArr = append(stateArr, int64(myint.(int)))
		}
		opts.SetState(stateArr)
	}
	oResp, _, err := kpAPI.GetKmipObjectsWithContext(ctx, opts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while retrieving KMIP objects associated with adapter ID '%s': %v", *adapter.ID, err)
	}
	objsList := oResp.Resources
	// set computed values
	mySlice := make([]map[string]interface{}, 0, len(objsList))
	for _, obj := range objsList {
		objMap := dataSourceIBMKMSKmipObjectToMap(obj)
		mySlice = append(mySlice, objMap)
	}
	d.Set("objects", mySlice)
	d.SetId(*adapter.ID)

	if showTotalCountEnabled {
		d.Set("total_count", oResp.Metadata.TotalCount)
	}

	return nil
}

func dataSourceIBMKMSKmipObjectToMap(model kp.KMIPObject) map[string]interface{} {
	modelMap := make(map[string]interface{})
	modelMap["object_id"] = model.ID
	modelMap["object_type"] = model.KmipObjectType
	modelMap["object_state"] = model.KmipObjectType
	if model.CreatedAt != nil {
		modelMap["created_at"] = model.CreatedAt.String()
		modelMap["created_by"] = model.CreatedBy
		modelMap["created_by_cert_id"] = model.CreatedByKmipClientCertID
	}
	if model.UpdatedAt != nil {
		modelMap["updated_at"] = model.UpdatedAt.String()
		modelMap["updated_by"] = model.UpdatedBy
		modelMap["updated_by_cert_id"] = model.UpdatedByKmipClientCertID
	}
	if model.DestroyedAt != nil {
		modelMap["destroyed_at"] = model.DestroyedAt.String()
		modelMap["destroyed_by"] = model.DestroyedBy
		modelMap["destroyed_by_cert_id"] = model.DestroyedByKmipClientCertID
	}

	return modelMap
}
