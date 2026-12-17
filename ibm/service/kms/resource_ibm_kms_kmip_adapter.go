// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var resourceIBMKmsKMIPAdapterValidProfiles = []string{"native_1.0"}

func ResourceIBMKmsKMIPAdapter() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsKMIPAdapterCreate,
		ReadContext:   resourceIBMKmsKMIPAdapterRead,
		DeleteContext: resourceIBMKmsKMIPAdapterDelete,
		Exists:        resourceIBMKmsKMIPAdapterExists,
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
			"profile": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				Description:  "The profile of the KMIP adapter",
				ValidateFunc: validate.ValidateAllowedStringValues(resourceIBMKmsKMIPAdapterValidProfiles),
			},
			"profile_data": {
				Type:        schema.TypeMap,
				Required:    true,
				ForceNew:    true,
				Description: "The data specific to the KMIP Adapter profile; using crk_id is most likely needed",
			},
			"adapter_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ID of the KMIP adapter",
			},
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "The name of the KMIP adapter",
			},
			"description": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "The description of the KMIP adapter",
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
		},
	}
}

func resourceIBMKmsKMIPAdapterProfileToProfileFunc(client *kp.IbmKeyProtectApiV2, profile string, profileData map[string]string) (*kp.KMIPProfileDataBodyKMIPProfileDataNative, error) {
	if profile == resourceIBMKmsKMIPAdapterValidProfiles[0] {
		// native_1.0
		return client.NewKMIPProfileDataBodyKMIPProfileDataNative(profileData["crk_id"])
	}
	// Shouldn't reach here, since we check for profile validity before this.
	return nil, errors.New("problem creating Profile Data")
}

func resourceIBMKmsKMIPAdapterCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	data, instanceID, err := ExtractAndValidateKMIPAdapterDataFromSchema(d, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	kmipObject, err := kpAPI.NewCreateKMIPAdapterObject(*data.Profile)
	if err != nil {
		return diag.FromErr(err)
	}
	kmipObject.Name = data.Name
	kmipObject.Description = data.Description
	kmipObject.ProfileData = data.ProfileData
	resources := []kp.CreateKMIPAdapterObject{*kmipObject}

	md, err := kpAPI.NewCollectionMetadata("application/vnd.ibm.kms.kmip_adapter+json", 1)
	if err != nil {
		return diag.FromErr(err)
	}
	opts := kpAPI.NewCreateKmipAdapterOptions(instanceID, md, resources)

	collection, resp, err := kpAPI.CreateKmipAdapter(opts)
	if err != nil {
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error creating kmip adapter %s: %q", *data.Name, reasonCode)
		}
		return diag.Errorf("[ERROR] Error creating kmip adapter: %s", err)
	}
	if collection == nil || len(collection.Resources) == 0 || collection.Resources[0].ID == nil {
		return diag.Errorf("[ERROR] Error creating kmip adapter: empty response")
	}
	d.SetId(fmt.Sprintf("%s/%s", instanceID, *collection.Resources[0].ID))
	return resourceIBMKmsKMIPAdapterRead(ctx, d, meta)
}

// TODO: Change this to a ReadCOntext func
func resourceIBMKmsKMIPAdapterRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID, adapterID, err := splitAdapterID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	if strings.Contains(kpAPI.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}
	opts := kpAPI.NewGetKmipAdapterOptions(adapterID, instanceID)
	collection, resp, err := kpAPI.GetKmipAdapterWithContext(ctx, opts)
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 410) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	if len(collection.Resources) != 1 {
		return diag.Errorf("[ERROR] Get kmip adapter returned %d adapters, expected 1", len(collection.Resources))
	}
	adapter := collection.Resources[0]
	if err := populateKMIPAdapterSchemaDataFromStruct(d, &adapter, instanceID); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceIBMKmsKMIPAdapterDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID := d.Get("instance_id").(string)
	_, adapterID, err := splitAdapterID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	opts := kpAPI.NewGetKmipObjectsOptions(adapterID, instanceID)
	objects, _, err := kpAPI.GetKmipObjectsWithContext(ctx, opts)
	if err != nil {
		return diag.Errorf("[ERROR] Failed to fetch KMIP objects associated with adapter '%s' for deletion: %v", adapterID, err)
	}

	for _, object := range objects.Resources {
		opts := kpAPI.NewDeleteKmipObjectOptions(adapterID, instanceID, *object.ID)
		resp, err := kpAPI.DeleteKmipObjectWithContext(ctx, opts)
		if err != nil {

			if resp.StatusCode == 404 || resp.StatusCode == 410 {
				// if the kmip object is already deleted, do not error out
				continue
			}

			return diag.Errorf(
				"[ERROR] Failed to delete KMIP object associated with adapter (%s): %s",
				adapterID,
				err,
			)
		}
	}
	delAptOpts := kpAPI.NewDeleteKmipAdapterOptions(adapterID, instanceID)
	if _, err = kpAPI.DeleteKmipAdapterWithContext(ctx, delAptOpts); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceIBMKmsKMIPAdapterExists(d *schema.ResourceData, meta interface{}) (bool, error) {
	instanceID, adapterID, err := splitAdapterID(d.Id())
	if err != nil {
		return false, err
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return false, err
	}
	ctx := context.Background()
	opts := kpAPI.NewGetKmipAdapterOptions(adapterID, instanceID)
	_, resp, err := kpAPI.GetKmipAdapterWithContext(ctx, opts)
	if err != nil {
		if resp.StatusCode == 404 {
			return false, nil
		}
		return false, wrapError(err, "Error checking adapter existence")
	}
	return true, nil
}

func ExtractAndValidateKMIPAdapterDataFromSchema(d *schema.ResourceData, meta interface{}) (adapter kp.KMIPAdapter, instanceID string, err error) {
	err = nil
	instanceID = getInstanceIDFromResourceData(d, "instance_id")
	profile, ok := d.Get("profile").(string)
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return
	}
	if !ok {
		err = flex.FmtErrorf("[ERROR] Error converting profile to string")
		return
	}
	adapter = kp.KMIPAdapter{
		Profile: &profile,
	}
	if name, ok := d.GetOk("name"); ok {
		nameStr, ok2 := name.(string)
		if !ok2 {
			err = flex.FmtErrorf("[ERROR] Error converting name to string")
			return
		}
		adapter.Name = &nameStr
	}
	if desc, ok := d.GetOk("description"); ok {
		descStr, ok2 := desc.(string)
		if !ok2 {
			err = flex.FmtErrorf("[ERROR] Error converting description to string")
			return
		}
		adapter.Description = &descStr
	}
	if data, ok := d.GetOk("profile_data"); ok {
		dataMap, ok2 := data.(map[string]interface{})
		if !ok2 {
			err = flex.FmtErrorf("[ERROR] Error converting profile data to map[string]interface{}")
			return
		}
		profileData := map[string]string{}
		for key := range dataMap {
			if val, ok := dataMap[key].(string); ok {
				profileData[key] = val
			} else {
				err = flex.FmtErrorf("[ERROR] Error converting value with key {%s} into string", key)
				return
			}
		}
		adapter.ProfileData, err = resourceIBMKmsKMIPAdapterProfileToProfileFunc(kpAPI, profile, profileData)
		if err != nil {
			return
		}
	}
	return
}

// flattenKMIPProfileData converts the API profile data into the schema's map form.
func flattenKMIPProfileData(profileData kp.KMIPProfileDataBodyIntf) map[string]interface{} {
	result := map[string]interface{}{}
	switch pd := profileData.(type) {
	case *kp.KMIPProfileDataBody:
		if pd != nil && pd.CrkID != nil {
			result["crk_id"] = *pd.CrkID
		}
	case *kp.KMIPProfileDataBodyKMIPProfileDataNative:
		if pd != nil && pd.CrkID != nil {
			result["crk_id"] = *pd.CrkID
		}
	}
	return result
}

func populateKMIPAdapterSchemaDataFromStruct(d *schema.ResourceData, adapter *kp.KMIPAdapter, instanceID string) (err error) {
	d.SetId(fmt.Sprintf("%s/%s", instanceID, *adapter.ID))

	if err = d.Set("name", adapter.Name); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting name: %s", err)
	}
	if err = d.Set("adapter_id", adapter.ID); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting adapter_id: %s", err)
	}
	if err = d.Set("instance_id", instanceID); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting instance_id: %s", err)
	}
	if err = d.Set("description", adapter.Description); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting description: %s", err)
	}
	if err = d.Set("profile", adapter.Profile); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting profile: %s", err)
	}
	if err = d.Set("profile_data", flattenKMIPProfileData(adapter.ProfileData)); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting profile_data: %s", err)
	}
	if err = d.Set("created_at", adapter.CreatedAt.String()); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting created_at: %s", err)
	}
	if err = d.Set("created_by", adapter.CreatedBy); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting created_by: %s", err)
	}
	if err = d.Set("updated_at", adapter.UpdatedAt.String()); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting updated_at: %s", err)
	}
	if err = d.Set("updated_by", adapter.UpdatedBy); err != nil {
		return flex.FmtErrorf("[ERROR] Error setting updated_by: %s", err)
	}
	return nil
}

func splitAdapterID(terraformId string) (instanceID, adapterID string, err error) {
	split, err := flex.SepIdParts(terraformId, "/")
	if err != nil {
		return "", "", err
	}
	if len(split) != 2 {
		return "", "", flex.FmtErrorf("[ERROR] The given id %s does not contain all expected sections, should be of format instance_id/adapter_id", terraformId)
	}
	for index, id := range split {
		if uuid.Validate(id) != nil {
			return "", "", flex.FmtErrorf("[ERROR] The given id %s at index %d of instance_id/adapter_id is not a valid UUID", id, index)
		}
	}
	return split[0], split[1], nil
}
