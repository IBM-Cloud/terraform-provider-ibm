// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"fmt"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceIBMKmsKMIPClientCertificateBaseSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"cert_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The id of the KMIP Client Certificate to be fetched",
		},
		"name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The name of the KMIP Client Certificate to be fetched",
		},
		"certificate": {
			Type:        schema.TypeString,
			Computed:    true,
			Sensitive:   true,
			Description: "The PEM-encoded contents of the certificate",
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
	}
}

func DataSourceIBMKmsKMIPClientCertificate() *schema.Resource {
	baseMap := dataSourceIBMKmsKMIPClientCertificateBaseSchema()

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
		Description:      "Key protect Instance GUID",
		ForceNew:         true,
		DiffSuppressFunc: suppressKMSInstanceIDDiff,
	}
	baseMap["adapter_id"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		Description:  "The id of the KMIP adapter that contains the cert",
		ForceNew:     true,
		ExactlyOneOf: []string{"adapter_id", "adapter_name"},
	}
	baseMap["adapter_name"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		Description:  "The name of the KMIP adapter that contains the cert",
		ForceNew:     true,
		ExactlyOneOf: []string{"adapter_id", "adapter_name"},
	}

	baseMap["cert_id"].Optional = true
	baseMap["cert_id"].ExactlyOneOf = []string{"cert_id", "name"}

	baseMap["name"].Optional = true
	baseMap["name"].ExactlyOneOf = []string{"cert_id", "name"}

	return &schema.Resource{
		ReadContext: dataSourceIBMKmsKMIPClientCertRead,
		Importer:    &schema.ResourceImporter{},
		Schema:      baseMap,
	}
}

func dataSourceIBMKmsKMIPClientCertRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// initialize API
	instanceID := getInstanceIDFromResourceData(d, "instance_id")
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	// get adapterID and certID
	nameOrID, hasID := d.GetOk("adapter_id")
	if !hasID {
		nameOrID = d.Get("adapter_name")
	}
	adapterNameOrID := nameOrID.(string)

	aOpts := kpAPI.NewGetKmipAdapterOptions(adapterNameOrID, instanceID)
	aResp, aRaw, err := kpAPI.GetKmipAdapterWithContext(ctx, aOpts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while retrieving KMIP adapter: %s%s", err, errorBody(aRaw))
	}
	if len(aResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get KMIP adapter returned %d adapters, expected 1", len(aResp.Resources))
	}
	adapter := aResp.Resources[0]

	nameOrID, hasID = d.GetOk("cert_id")
	if !hasID {
		nameOrID = d.Get("name")
	}
	certNameOrID := nameOrID.(string)

	cOpts := kpAPI.NewGetKmipClientCertificateOptions(adapterNameOrID, certNameOrID, instanceID)
	cResp, cRaw, err := kpAPI.GetKmipClientCertificateWithContext(ctx, cOpts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while retrieving KMIP client certificate: %s%s", err, errorBody(cRaw))
	}
	if len(cResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get KMIP client certificate returned %d certificates, expected 1", len(cResp.Resources))
	}
	cert := cResp.Resources[0]

	if err = d.Set("adapter_id", adapter.ID); err != nil {
		return diag.Errorf("[ERROR] Error setting adapter_id: %s", err)
	}
	if err = d.Set("adapter_name", adapter.Name); err != nil {
		return diag.Errorf("[ERROR] Error setting adapter_name: %s", err)
	}
	if err := populateKMIPClientCertSchemaDataFromStruct(d, cert, *adapter.ID, instanceID); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(fmt.Sprintf("%s/%s/%s", instanceID, *adapter.ID, *cert.ID))
	return nil
}
