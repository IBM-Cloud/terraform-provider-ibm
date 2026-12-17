// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMkey() *schema.Resource {
	return &schema.Resource{
		Create:             resourceIBMKeyCreate,
		Read:               resourceIBMKeyRead,
		Update:             resourceIBMKeyUpdate,
		Delete:             resourceIBMKeyDelete,
		Exists:             resourceIBMKeyExists,
		DeprecationMessage: "Use resource.ibm_kms_key instead.",
		Importer:           &schema.ResourceImporter{},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"key_protect_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Key protect instance ID",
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
			"standard_key": {
				Type:        schema.TypeBool,
				Default:     false,
				Optional:    true,
				ForceNew:    true,
				Description: "Standard key type",
			},
			"payload": {
				Type:     schema.TypeString,
				Computed: true,
				Optional: true,
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "set to true to force delete the key",
				ForceNew:    false,
				Default:     false,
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
			"crn": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Crn of the key",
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

func resourceIBMKeyCreate(d *schema.ResourceData, meta interface{}) error {
	instanceID := d.Get("key_protect_id").(string)
	api, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return err
	}
	standardKey := d.Get("standard_key").(bool)

	keyData := map[string]interface{}{
		"name":           d.Get("key_name").(string),
		"extractable":    standardKey,
		"payload":        "",
		"description":    "",
		"encryptedNonce": "",
		"iv":             "",
	}
	if v, ok := d.GetOk("payload"); ok {
		keyData["payload"] = v.(string)
		// the encrypted nonce and iv apply only to an imported root key
		if !standardKey {
			keyData["encryptedNonce"] = d.Get("encrypted_nonce").(string)
			keyData["iv"] = d.Get("iv_value").(string)
		}
	}
	keyType := "Root"
	if standardKey {
		keyType = "standard"
	}

	body, err := keyCreateBody(keyCreateResource(context.Background(), keyData))
	if err != nil {
		return err
	}
	key, _, err := api.CreateKeyWithContext(context.Background(), api.NewCreateKeyOptions(instanceID, body))
	if err != nil {
		return flex.FmtErrorf(
			"Error while creating %s key: %s", keyType, err,
		)
	}
	if len(key.Resources) != 1 {
		return flex.FmtErrorf("Create key returned %d resources, expected 1", len(key.Resources))
	}
	d.SetId(*key.Resources[0].Crn)
	d.Set("force_delete", d.Get("force_delete").(bool))

	return resourceIBMKeyRead(d, meta)
}

func resourceIBMKeyRead(d *schema.ResourceData, meta interface{}) error {
	crn := d.Id()
	crnData := strings.Split(crn, ":")

	instanceID := crnData[len(crnData)-3]
	keyid := crnData[len(crnData)-1]
	api, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return err
	}
	keyResp, resp, err := api.GetKeyWithContext(context.Background(), api.NewGetKeyOptions(keyid, instanceID))
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 409) {
			d.SetId("")
			return nil
		}
		return flex.FmtErrorf("Get Key failed with error: %s", err)
	}
	if len(keyResp.Resources) != 1 {
		return flex.FmtErrorf("Get Key returned %d keys, expected 1", len(keyResp.Resources))
	}
	key := keyResp.Resources[0]
	if key.State != nil && *key.State == 5 {
		d.SetId("")
		return nil
	}
	d.Set("key_id", keyid)
	d.Set("standard_key", key.Extractable)
	if key.Payload != nil {
		d.Set("payload", base64.StdEncoding.EncodeToString(*key.Payload))
	}
	d.Set("key_name", key.Name)
	d.Set("crn", key.Crn)

	d.Set(flex.ResourceName, key.Name)
	d.Set(flex.ResourceCRN, key.Crn)

	if key.State != nil {
		d.Set(flex.ResourceStatus, strconv.FormatInt(*key.State, 10))
	}

	rcontroller, err := flex.GetBaseController(meta)
	if err != nil {
		return err
	}
	crn1 := strings.TrimSuffix(*key.Crn, ":key:"+*key.ID)

	d.Set(flex.ResourceControllerURL, rcontroller+"/services/kms/"+url.QueryEscape(crn1)+"%3A%3A")

	return nil
}

func resourceIBMKeyUpdate(d *schema.ResourceData, meta interface{}) error {
	if d.HasChange("force_delete") {
		d.Set("force_delete", d.Get("force_delete").(bool))
	}
	return resourceIBMKeyRead(d, meta)
}

func resourceIBMKeyDelete(d *schema.ResourceData, meta interface{}) error {
	crn := d.Id()
	crnData := strings.Split(crn, ":")

	instanceID := crnData[len(crnData)-3]
	keyid := crnData[len(crnData)-1]
	api, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return err
	}
	force := d.Get("force_delete").(bool)
	opts := api.NewDeleteKeyOptions(keyid, instanceID)
	opts.Force = &force
	prefer := kp.DeleteKeyOptions_Prefer_ReturnRepresentation
	opts.Prefer = &prefer
	_, _, err1 := api.DeleteKeyWithContext(context.Background(), opts)
	if err1 != nil {
		return flex.FmtErrorf(
			"Error while deleting: %s", err1,
		)
	}
	d.SetId("")
	return nil
}

func resourceIBMKeyExists(d *schema.ResourceData, meta interface{}) (bool, error) {
	crn := d.Id()
	crnData := strings.Split(crn, ":")

	instanceID := crnData[len(crnData)-3]
	keyid := crnData[len(crnData)-1]
	api, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return false, err
	}
	_, resp, err := api.GetKeyWithContext(context.Background(), api.NewGetKeyOptions(keyid, instanceID))
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
