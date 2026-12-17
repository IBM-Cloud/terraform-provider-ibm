// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"fmt"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMKmsKMIPClientCertificate() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsKMIPClientCertCreate,
		ReadContext:   resourceIBMKmsKMIPClientCertRead,
		DeleteContext: resourceIBMKmsKMIPClientCertDelete,
		Importer:      &schema.ResourceImporter{},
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
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "The name or UUID of the KMIP adapter that contains the cert",
				ForceNew:    true,
			},
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The name of the KMIP client certificate",
			},
			"cert_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The UUID of the KMIP cert",
			},
			"certificate": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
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
		},
	}
}

func resourceIBMKmsKMIPClientCertCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	certOpts, adapterID, instanceID, err := ExtractAndValidateKMIPClientCertDataFromSchema(d, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}
	certResp, resp, err := kpAPI.AddKmipClientCertificateWithContext(ctx, certOpts)
	if err != nil {
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error creating kmip cert: %q", reasonCode)
		}
		return diag.Errorf("[ERROR] Error creating kmip: %s", err)
	}
	if len(certResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Create kmip cert returned %d certs, expected 1", len(certResp.Resources))
	}
	cert := certResp.Resources[0]

	d.SetId(fmt.Sprintf("%s/%s/%s", instanceID, adapterID, *cert.ID))
	return resourceIBMKmsKMIPClientCertRead(ctx, d, meta)
}

func resourceIBMKmsKMIPClientCertRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// use instanceID and adapterID here to support terraform import case
	instanceID, adapterID, certID, err := splitCertID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}
	certOpts := kpAPI.NewGetKmipClientCertificateOptions(adapterID, certID, instanceID)
	certResp, resp, err := kpAPI.GetKmipClientCertificateWithContext(ctx, certOpts)
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 410) {
			d.SetId("")
			return nil
		}
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error reading kmip cert %s: %q", certID, reasonCode)
		}
		return diag.Errorf("[ERROR] Error reading kmip cert: %s", err)
	}
	if len(certResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get kmip cert returned %d certs, expected 1", len(certResp.Resources))
	}
	cert := certResp.Resources[0]
	err = populateKMIPClientCertSchemaDataFromStruct(d, cert, adapterID, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceIBMKmsKMIPClientCertDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID := d.Get("instance_id").(string)
	adapterID := d.Get("adapter_id").(string)
	_, _, certID, err := splitCertID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	certOpts := kpAPI.NewDeleteKmipClientCertificateOptions(adapterID, certID, instanceID)
	if _, err := kpAPI.DeleteKmipClientCertificateWithContext(ctx, certOpts); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func ExtractAndValidateKMIPClientCertDataFromSchema(d *schema.ResourceData, meta interface{}) (certOpts *kp.AddKmipClientCertificateOptions, adapterIDStr string, instanceID string, err error) {
	instanceID = getInstanceIDFromResourceData(d, "instance_id")
	client, _, clientErr := initKPClient(d, meta, instanceID)
	if clientErr != nil {
		err = clientErr
		return
	}

	adapterID := d.Get("adapter_id")
	adapterIDStr = adapterID.(string)
	var certPayload string
	if payload, ok := d.GetOk("certificate"); ok {
		certPayload = payload.(string)
	}
	cObj, err := client.NewCreateKMIPClientCertificateObject(certPayload)
	metadata, err := client.NewCollectionMetadata(kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsKmipClientCertificateJSON, 1)
	if err != nil {
		return
	}
	if name, ok := d.GetOk("name"); ok {
		certName, ok := name.(string)
		if ok {
			cObj.Name = &certName
		}
	}

	certOpts = client.NewAddKmipClientCertificateOptions(
		adapterIDStr,
		instanceID,
		metadata,
		[]kp.CreateKMIPClientCertificateObject{*cObj},
	)
	return
}

func populateKMIPClientCertSchemaDataFromStruct(d *schema.ResourceData, cert kp.KMIPClientCertificate, adapterID string, instanceID string) (err error) {
	if err = d.Set("name", cert.Name); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting name: %s", err)
	}
	if err = d.Set("adapter_id", adapterID); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting adapter_id: %s", err)
	}
	if err = d.Set("instance_id", instanceID); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting instance_id: %s", err)
	}
	if err = d.Set("cert_id", cert.ID); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting cert_id: %s", err)
	}
	if err = d.Set("certificate", cert.Certificate); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting certificate: %s", err)
	}
	if cert.CreatedAt != nil {
		if err = d.Set("created_at", cert.CreatedAt.String()); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting created_at: %s", err)
		}
		if err = d.Set("created_by", cert.CreatedBy); err != nil {
			return flex.FmtErrorf("[ERROR] Error setting created_by: %s", err)
		}
	}
	return nil
}

func splitCertID(terraformId string) (instanceID, adapterID, certID string, err error) {
	split, err := flex.SepIdParts(terraformId, "/")
	if err != nil {
		return "", "", "", err
	}
	if len(split) != 3 {
		return "", "", "", flex.FmtErrorf("[ERROR] The given id %s does not contain all expected sections, should be of format instance_id/adapter_id/cert_id", terraformId)
	}
	for index, id := range split {
		if uuid.Validate(id) != nil {
			return "", "", "", flex.FmtErrorf("[ERROR] The given id %s at index %d of instance_id/adapter_id/cert_id is not a valid UUID", id, index)
		}
	}
	return split[0], split[1], split[2], nil
}
