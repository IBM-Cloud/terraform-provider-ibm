// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func suppressKMSInstanceIDDiff(k, old, new string, d *schema.ResourceData) bool {
	// TF currently uses GUID. So just check when instance crn is passed as input it has same GUID in it.
	return old == getInstanceIDFromCRN(new)
}

func getInstanceIDFromResourceData(d *schema.ResourceData, key string) string {
	return getInstanceIDFromCRN(d.Get(key).(string))
}

// Get Instance ID from CRN
func getInstanceIDFromCRN(crn string) string {
	crnSegments := strings.Split(crn, ":")
	if len(crnSegments) > 3 {
		return crnSegments[len(crnSegments)-3]
	}
	return crn
}

func ResourceIBMKmskey() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsKeyCreate,
		ReadContext:   resourceIBMKmsKeyRead,
		UpdateContext: resourceIBMKmsKeyUpdate,
		DeleteContext: resourceIBMKmsKeyDelete,
		Exists:        resourceIBMKmsKeyExists,
		Importer:      &schema.ResourceImporter{},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				Description:      "Key protect or hpcs instance GUID or CRN",
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"key_ring_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "default",
				Description: "Key Ring for the Key",
			},
			"key_alias": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "The identifier to the key that is unique",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"aliases": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "All aliases currently on the key, including those created by ibm_kms_key_alias",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"key_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Key ID",
			},
			"key_name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Key name",
			},
			"type": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "type of service hs-crypto or kms",
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
			},
			"description": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "description of the key",
			},
			"standard_key": {
				Type:        schema.TypeBool,
				Default:     false,
				Optional:    true,
				ForceNew:    true,
				Description: "Standard key type",
			},
			"payload": {
				Type:      schema.TypeString,
				Sensitive: true,
				Computed:  true,
				Optional:  true,
				ForceNew:  true,
			},
			"encrypted_nonce": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Only for imported root key",
			},
			"iv_value": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Only for imported root key",
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "set to true to force delete the key",
				ForceNew:    false,
				Default:     false,
			},
			"crn": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Crn of the key",
			},
			"expiration_date": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The date and time that the key expires in the system, in RFC 3339 format (YYYY-MM-DD HH:MM:SS.SS, for example 2019-10-12T07:20:50.52Z). Use caution when setting an expiration date, as keys created with an expiration date automatically transition to the Deactivated state within one hour after expiration. In this state, the only allowed actions on the key are unwrap, rewrap, rotate, and delete. Deactivated keys cannot be used to encrypt (wrap) new data, even if rotated while deactivated. Rotation does not reset or extend the expiration date, nor does it allow the date to be changed. It is recommended that any data encrypted with an expiring or expired key be re-encrypted using a new customer root key (CRK) before the original CRK expires, to prevent service disruptions. Deleting and restoring a deactivated key does not move it back to the Active state. If the expiration_date attribute is omitted, the key does not expire.",
				ForceNew:    true,
			},
			"instance_crn": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Key protect or hpcs instance CRN",
			},

			"registrations": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Registrations of the key across different services",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The id of the key being used in the registration",
						},
						"resource_crn": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The CRN of the resource tied to the key registration",
						},
						"prevent_key_deletion": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Determines if the registration of the key prevents a deletion.",
						},
					},
				},
			},
			flex.ResourceName: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The name of the resource",
			},

			flex.ResourceCRN: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The crn of the resource",
			},

			flex.ResourceStatus: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The status of the resource",
			},

			flex.ResourceGroupName: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The resource group name in which resource is provisioned",
			},
			flex.ResourceControllerURL: {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The URL of the IBM Cloud dashboard that can be used to explore and view details about the resource",
			},
		},
	}
}

func resourceIBMKmsKeyCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keyData, instanceID, err := ExtractAndValidateKeyDataFromSchema(d, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	body, err := keyCreateBody(keyCreateResource(ctx, keyData))
	if err != nil {
		return diag.FromErr(err)
	}
	opts := kpAPI.NewCreateKeyOptions(instanceID, body)
	if keyRingID := d.Get("key_ring_id").(string); keyRingID != "" {
		opts.XKmsKeyRing = &keyRingID
	}
	key, resp, err := kpAPI.CreateKeyWithContext(ctx, opts)
	if err != nil {
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error creating key %s: %q", keyData["name"].(string), reasonCode)
		}
		return diag.Errorf("[ERROR] Error creating key: %s", err)
	}

	if len(key.Resources) != 1 {
		return diag.Errorf("[ERROR] Create key returned %d resources, expected 1", len(key.Resources))
	}
	d.SetId(*key.Resources[0].Crn)
	return resourceIBMKmsKeyUpdate(ctx, d, meta)
}

func resourceIBMKmsKeyRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	err := setResourceKeyReadData(ctx, d, meta)
	return err
}

func resourceIBMKmsKeyUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if d.HasChange("force_delete") {
		d.Set("force_delete", d.Get("force_delete").(bool))
	}
	return resourceIBMKmsKeyRead(ctx, d, meta)
}

func resourceIBMKmsKeyDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(d.Id())
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	opts := kpAPI.NewDeleteKeyOptions(keyid, instanceID)
	force := d.Get("force_delete").(bool)
	opts.Force = &force

	_, _, err1 := kpAPI.DeleteKeyWithContext(ctx, opts)
	if err1 != nil {
		registrations := d.Get("registrations").([]interface{})
		var registrationLog error
		if len(registrations) > 0 {
			resourceCrns := make([]string, 0)
			for _, registration := range registrations {
				r := registration.(map[string]interface{})
				resourceCrns = append(resourceCrns, r["resource_crn"].(string))
			}
			registrationLog = flex.FmtErrorf(". The key has the following active registrations which may interfere with deletion: %v", resourceCrns)
		}
		return diag.FromErr(flex.FmtErrorf("[ERROR] Error while deleting: %s%s", err1, registrationLog))
	}
	d.SetId("")
	return nil
}

func resourceIBMKmsKeyExists(d *schema.ResourceData, meta interface{}) (bool, error) {
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(d.Id())

	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return false, err
	}

	opts := kpAPI.NewGetKeyOptions(keyid, instanceID)
	_, details, err := kpAPI.GetKey(opts)
	if err != nil {
		if details.StatusCode == 404 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// configuredAliasesOnKey returns the configured aliases that exist on the key, in configured order.
func configuredAliasesOnKey(configured []interface{}, remote []string) []string {
	onKey := make(map[string]bool, len(remote))
	for _, a := range remote {
		onKey[a] = true
	}
	owned := make([]string, 0, len(configured))
	for _, c := range configured {
		if a, ok := c.(string); ok && onKey[a] {
			owned = append(owned, a)
		}
	}
	return owned
}

// Set Key Details in the schema
func setKeyDetails(d *schema.ResourceData, meta interface{}, instanceID string, instanceCRN string, key *kp.KeyWithPayload, kpAPI *kp.IbmKeyProtectApiV2) error {
	d.Set("instance_id", instanceID)
	d.Set("instance_crn", instanceCRN)
	d.Set("key_id", key.ID)
	d.Set("standard_key", key.Extractable)
	d.Set("payload", d.Get("payload"))
	// key_alias and aliases are not part of every resource schema using this helper; d.Set panics on unknown keys.
	// key_alias only tracks aliases declared in config, so aliases managed by ibm_kms_key_alias do not cause drift.
	if configured, ok := d.Get("key_alias").([]interface{}); ok {
		d.Set("key_alias", configuredAliasesOnKey(configured, key.Aliases))
	}
	if d.Get("aliases") != nil {
		d.Set("aliases", key.Aliases)
	}
	d.Set("description", key.Description)
	// d.Set("encrypted_nonce", key.EncryptedNonce)
	// d.Set("iv_value", key.IV)
	d.Set("key_name", key.Name)
	d.Set("crn", key.Crn)
	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}
	d.Set("type", strings.Split(d.Id(), ":")[4])
	if d.Get("force_delete") != nil {
		d.Set("force_delete", d.Get("force_delete").(bool))
	}
	d.Set("key_ring_id", key.KeyRingID)
	if key.ExpirationDate != nil {
		expiration := key.ExpirationDate
		d.Set("expiration_date", time.Time(*expiration).Format(time.RFC3339))
	} else {
		d.Set("expiration_date", "")
	}
	d.Set(flex.ResourceName, key.Name)
	d.Set(flex.ResourceCRN, key.Crn)
	state := key.State
	d.Set(flex.ResourceStatus, strconv.FormatInt(*state, 10))
	rcontroller, err := flex.GetBaseController(meta)
	if err != nil {
		return err
	}
	id := *key.ID
	crn1 := strings.TrimSuffix(*key.Crn, ":key:"+id)

	d.Set(flex.ResourceControllerURL, rcontroller+"/services/kms/"+url.QueryEscape(crn1)+"%3A%3A")

	// Get the Registration of the key
	opts := kpAPI.NewGetRegistrationsOptions(id, instanceID)
	regResp, _, err := kpAPI.GetRegistrations(opts)
	if err != nil {
		return err
	}
	registrations := regResp.Resources
	// making a map[string]interface{} for terraform key.registration Attribute
	rSlice := make([]map[string]interface{}, 0)
	for _, r := range registrations {
		registration := map[string]interface{}{
			"key_id":               r.KeyID,
			"resource_crn":         r.ResourceCrn,
			"prevent_key_deletion": r.PreventKeyDeletion,
		}
		rSlice = append(rSlice, registration)
	}
	d.Set("registrations", rSlice)

	return nil
}

// Extract Instance and Key related info from crn
func getInstanceAndKeyDataFromCRN(crn string) (instanceCRN string, instanceID string, keyID string) {
	crnData := strings.Split(crn, ":")
	instanceCRN = fmt.Sprintf("%s::", strings.Split(crn, ":key:")[0])
	keyID = crnData[len(crnData)-1]
	instanceID = crnData[len(crnData)-3]
	return instanceCRN, instanceID, keyID
}

// Construct KMS URL
func KmsEndpointURL(kpAPI *kp.IbmKeyProtectApiV2, endpointType string, extensions map[string]interface{}) (*url.URL, error) {
	exturl := extensions["endpoints"].(map[string]interface{})["public"]
	if endpointType == "private" || strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		exturl = extensions["endpoints"].(map[string]interface{})["private"]
	}
	endpointURL := fmt.Sprintf("%s/api/v2/keys", exturl.(string))

	url1 := conns.EnvFallBack([]string{"IBMCLOUD_KP_API_ENDPOINT"}, endpointURL)
	if !strings.HasSuffix(url1, "/api/v2/keys") {
		url1 = url1 + "/api/v2/keys"
	}
	u, err := url.Parse(url1)
	if err != nil {
		return nil, flex.FmtErrorf("[ERROR] Error Parsing KMS EndpointURL")
	}
	return u, nil
}

// Extract and Validate data from schema related to a key
func ExtractAndValidateKeyDataFromSchema(d *schema.ResourceData, meta interface{}) (key map[string]interface{}, instanceID string, err error) {
	instanceID = getInstanceIDFromCRN(d.Get("instance_id").(string))
	var expiration *time.Time
	if es, ok := d.GetOk("expiration_date"); ok {
		expiration_string := es.(string)
		// parse string to required time format
		expiration_time, err := time.Parse(time.RFC3339, expiration_string)
		if err != nil {
			return key, "", flex.FmtErrorf("[ERROR] Invalid time format (the date format follows RFC 3339): %s", err)
		}
		expiration = &expiration_time
	} else {
		expiration = nil
	}

	key = map[string]interface{}{
		"name":           d.Get("key_name").(string),
		"extractable":    d.Get("standard_key").(bool),
		"description":    d.Get("description").(string),
		"expirationDate": expiration,
		// ImportKey
		"payload": d.Get("payload").(string),
	}
	if payload, ok := d.GetOk("payload"); ok {
		key["payload"] = payload.(string)
	}
	secureImport := map[string]interface{}{
		"iv":             d.Get("iv_value").(string),
		"encryptedNonce": d.Get("encrypted_nonce").(string),
	}
	var empty, set int
	for _, v := range secureImport {
		if val := v.(string); val == "" {
			empty++
		} else {
			set++
		}
	}
	if empty == 0 && set == len(secureImport) {
		secureImport["encryptionAlgorithm"] = "RSAES_OAEP_SHA_256"
	}
	if _, ok := key["payload"]; ok && d.Get("payload").(string) != "" {
		if empty == 0 {
			maps.Copy(key, secureImport)
		} else if empty > 0 && set > 0 {
			return key, instanceID, flex.FmtErrorf("[ERROR] fields iv_value and encrypted_nonce need to be set together")
		}
	}
	if aList, ok := d.GetOk("key_alias"); ok {
		aList := aList.([]interface{})
		strList := make([]string, len(aList))
		for i, v := range aList {
			str, ok := v.(string)
			if !ok {
				return key, instanceID, flex.FmtErrorf("[ERROR] error converting key_alias index %d to string", i)
			}
			strList[i] = str
		}
		key["aliases"] = strList
	}
	if keyring, ok := d.GetOk("key_ring_id"); ok {
		kID, ok := keyring.(string)
		if !ok {
			return key, instanceID, flex.FmtErrorf("[ERROR] error converting key_ring_id to string")
		}
		key["keyRingID"] = kID
	}
	return key, instanceID, nil
}

// KMS Key Read helper
func setResourceKeyReadData(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceCRN, instanceID, keyid := getInstanceAndKeyDataFromCRN(d.Id())

	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	// keyid := d.Id()
	opts := kpAPI.NewGetKeyOptions(keyid, instanceID)
	keyResp, resp, err := kpAPI.GetKeyWithContext(ctx, opts)
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 409) {
			d.SetId("")
			return diag.Errorf("key %s not responsive", keyid)
		}
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error reading key %s: %q", keyid, reasonCode)
		}
		return diag.Errorf("[ERROR] Get Key failed with error while reading Key: %s", err)
	} else if len(keyResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get Key returned %d keys, expected 1", len(keyResp.Resources))
	} else if *keyResp.Resources[0].State == 5 { // Refers to Deleted state of the Key
		d.SetId("")
		return diag.Errorf("[ERROR] Get Key failed with error while reading Key %s: %s", keyid, "key is deleted")
	}
	key := keyResp.Resources[0]

	err = setKeyDetails(d, meta, instanceID, instanceCRN, &key, kpAPI)
	if err != nil {
		return diag.FromErr(err)
	}

	// Set the ID to the CRN for dependent service resources
	d.SetId(*key.Crn)

	return nil
}

// keyCreateResource converts the schema key data into the key resource of a create request.
// Empty values are omitted, as the API treats them as not provided.
//
//	"name":           d.Get("key_name").(string),
//	"extractable":    d.Get("standard_key").(bool),
//	"expirationDate": expiration,
//	"payload":        d.Get("payload").(string),
//	"description":    d.Get("description").(string),
//	"encryptedNonce": d.Get("encrypted_nonce").(string),
//	"iv":             d.Get("iv_value").(string),
func keyCreateResource(ctx context.Context, keyData map[string]interface{}) map[string]interface{} {
	resource := map[string]interface{}{
		"type":        kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsKeyJSON,
		"extractable": keyData["extractable"],
	}
	for _, k := range []string{"name", "description"} {
		if v := keyData[k].(string); v != "" {
			resource[k] = v
		}
	}
	// for ImportKeyRequestBody
	if payload, ok := keyData["payload"]; ok {
		resource["payload"] = payload.(string)
		// for ImportKeyWithImportTokenRequestBody
		for _, k := range []string{"encryptedNonce", "iv", "encryptionAlgorithm"} {
			if v, ok := keyData[k]; ok {
				if s, ok := v.(string); ok {
					resource[k] = s
				}
			}
		}
	}
	if exp, ok := keyData["expirationDate"].(*time.Time); ok && exp != nil {
		resource["expirationDate"] = exp.Format(time.RFC3339)
	}
	if aliases, ok := keyData["aliases"]; ok {
		resource["aliases"] = aliases.([]string)
	}
	return resource
}

// keyCreateBody wraps a key resource in the metadata/resources envelope the API expects.
func keyCreateBody(resource map[string]interface{}) (io.ReadCloser, error) {
	return mapToReadCloser(map[string]interface{}{
		"metadata": map[string]interface{}{
			"collectionType":  kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsKeyJSON,
			"collectionTotal": 1,
		},
		"resources": []interface{}{resource},
	})
}

// used for Creating a Key
func mapToReadCloser(data map[string]interface{}) (io.ReadCloser, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	reader := bytes.NewReader(jsonBytes)
	readCloser := io.NopCloser(reader)
	return readCloser, nil
}
