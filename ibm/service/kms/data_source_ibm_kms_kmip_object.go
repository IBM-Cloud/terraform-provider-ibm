// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceIBMKMSKMIPObjectBaseSchema(isForList bool) map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"object_id": {
			Type:        schema.TypeString,
			Required:    !isForList,
			Computed:    isForList,
			Description: "The id of the KMIP Object to be fetched",
		},
		"object_type": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "The type of KMIP object",
		},
		"object_state": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "The state of the KMIP object",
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
		"created_by_cert_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The ID of the certificate that created the object",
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
		"updated_by_cert_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The ID of the certificate that updated the object",
		},
		"destroyed_by": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The unique identifier that is associated with the entity that destroyed the adapter.",
		},
		"destroyed_at": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The date when a resource was destroyed. The date format follows RFC 3339.",
		},
		"destroyed_by_cert_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The ID of the certificate that destroyed the object",
		},
	}
}

func DataSourceIBMKMSKMIPObject() *schema.Resource {
	baseMap := dataSourceIBMKMSKMIPObjectBaseSchema(false)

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
		Description:  "The id of the KMIP adapter that contains the kmip object",
		ForceNew:     true,
		ExactlyOneOf: []string{"adapter_id", "adapter_name"},
	}
	baseMap["adapter_name"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		Description:  "The name of the KMIP adapter that contains the kmip object",
		ForceNew:     true,
		ExactlyOneOf: []string{"adapter_id", "adapter_name"},
	}

	baseMap["endpoint_type"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
		Description:  "public or private",
	}

	return &schema.Resource{
		ReadContext: dataSourceIBMKmsKMIPObjectRead,
		Importer:    &schema.ResourceImporter{},
		Schema:      baseMap,
	}
}

func dataSourceIBMKmsKMIPObjectRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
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

	objectID := d.Get("object_id").(string)
	aOpts := kpAPI.NewGetKmipAdapterOptions(adapterNameOrID, instanceID)

	aResp, _, err := kpAPI.GetKmipAdapterWithContext(ctx, aOpts)
	if err != nil {
		return diag.Errorf("[ERROR] Error while retrieving KMIP adapter to get KMIP object: %s", err)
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

	oOpts := kpAPI.NewGetKmipObjectOptions(adapterNameOrID, instanceID, objectID)
	oResp, resp, err := kpAPI.GetKmipObjectWithContext(ctx, oOpts)
	if err != nil {
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error obtaining kmip object %s: %q", objectID, reasonCode)
		}
		return diag.Errorf("[ERROR] Error obtaining kmip object: %s", err)
	}
	if len(oResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get KMIP object returned %d objects, expected 1", len(oResp.Resources))
	}

	object := oResp.Resources[0]

	err = populateKMIPObjectSchemaDataFromStruct(d, object)
	if err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func populateKMIPObjectSchemaDataFromStruct(d *schema.ResourceData, object kp.KMIPObject) (err error) {
	if err = d.Set("object_id", object.ID); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting object_id: %s", err)
	}
	if err = d.Set("object_type", object.KmipObjectType); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting object_type: %s", err)
	}
	if err = d.Set("object_state", object.KmipObjectType); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting object_state: %s", err)
	}
	if object.CreatedAt != nil {
		if err = d.Set("created_at", object.CreatedAt.String()); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting created_at: %s", err)
		}
		if err = d.Set("created_by", object.CreatedBy); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting created_by: %s", err)
		}
		if err = d.Set("created_by_cert_id", object.CreatedByKmipClientCertID); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting created_by_cert_id: %s", err)
		}
	}
	if object.UpdatedAt != nil {
		if err = d.Set("updated_at", object.UpdatedAt.String()); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting updated_at: %s", err)
		}
		if err = d.Set("updated_by", object.UpdatedBy); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting created_by: %s", err)
		}
		if err = d.Set("updated_by_cert_id", object.UpdatedByKmipClientCertID); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting updated_by_cert_id: %s", err)
		}
	}
	if object.DestroyedAt != nil {
		if err = d.Set("destroyed_at", object.DestroyedAt.String()); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting destroyed_at: %s", err)
		}
		if err = d.Set("destroyed_by", object.DestroyedBy); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting destroyed_by: %s", err)
		}
		if err = d.Set("destroyed_by_cert_id", object.DestroyedByKmipClientCertID); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting destroyed_by_cert_id: %s", err)
		}
	}
	d.SetId(*object.ID)
	return nil
}
