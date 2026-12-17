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

func DataSourceIBMKmsKMIPClientCertificates() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMKmsKMIPClientCertList,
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
				Description: "Limit of how many adapters to be fetched",
			},
			"offset": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Offset of adapters to be fetched",
			},
			"show_total_count": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Flag to return the count of how many adapters there are in total",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "If show_total_count is true, this will contain the total number of certificates.",
			},
			"certificates": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The certificates contained in the specified adapter",
				Elem: &schema.Resource{
					Schema: dataSourceIBMKmsKMIPClientCertificateBaseSchema(),
				},
			},
		},
	}
}

func dataSourceIBMKmsKMIPClientCertList(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// initialize API
	instanceID := getInstanceIDFromResourceData(d, "instance_id")
	api, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	// get adapterID
	nameOrID, hasID := d.GetOk("adapter_id")
	if !hasID {
		nameOrID = d.Get("adapter_name")
	}
	adapterNameOrID := nameOrID.(string)

	aOpts := api.NewGetKmipAdapterOptions(adapterNameOrID, instanceID)
	aResp, _, err := api.GetKmipAdapterWithContext(ctx, aOpts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while retrieving KMIP adapter to list certificates: %s", err)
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
	cOpts := api.NewGetKmipClientCertificatesOptions(adapterNameOrID, instanceID)
	if limit, ok := d.GetOk("limit"); ok {
		limitVal := uint32(limit.(int))
		cOpts.SetLimit(int64(limitVal))
	}
	if offset, ok := d.GetOk("offset"); ok {
		offsetVal := uint32(offset.(int))
		cOpts.SetOffset(int64(offsetVal))
	}
	showTotalCountEnabled := false
	if showTotalCount, ok := d.GetOk("show_total_count"); ok {
		showTotalCountEnabled = showTotalCount.(bool)
		cOpts.SetTotalCount(showTotalCountEnabled)
	}

	certs, _, err := api.GetKmipClientCertificatesWithContext(ctx, cOpts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while listing KMIP certs for adapter %s: %s", *adapter.ID, err)
	}

	certsList := certs.Resources

	// set computed values
	mySlice := make([]map[string]interface{}, 0, len(certsList))
	for _, cert := range certsList {
		certMap := dataSourceIBMKMSKmipClientCertToMap(cert)
		mySlice = append(mySlice, certMap)
	}
	d.Set("certificates", mySlice)
	d.SetId(*adapter.ID)
	if showTotalCountEnabled {
		d.Set("total_count", certs.Metadata.TotalCount)
	}
	return nil
}

func dataSourceIBMKMSKmipClientCertToMap(model kp.KMIPClientPartialCertificate) map[string]interface{} {
	modelMap := make(map[string]interface{})
	modelMap["cert_id"] = model.ID
	modelMap["name"] = model.Name
	modelMap["created_at"] = model.CreatedAt.String()
	modelMap["created_by"] = model.CreatedBy
	return modelMap
}
