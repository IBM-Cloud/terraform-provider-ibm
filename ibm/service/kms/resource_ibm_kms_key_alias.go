package kms

import (
	"context"
	"fmt"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMKmskeyAlias() *schema.Resource {
	return &schema.Resource{
		Create:   resourceIBMKmsKeyAliasCreate,
		Delete:   resourceIBMKmsKeyAliasDelete,
		Read:     resourceIBMKmsKeyAliasRead,
		Importer: &schema.ResourceImporter{},

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "Key ID",
				ForceNew:         true,
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"alias": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Key protect or hpcs key alias name",
			},
			"key_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "Key ID",
				ForceNew:     true,
				ExactlyOneOf: []string{"key_id", "existing_alias"},
			},
			"existing_alias": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "Existing Alias of the Key",
				ForceNew:     true,
				ExactlyOneOf: []string{"key_id", "existing_alias"},
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validate.ValidateAllowedStringValues([]string{"public", "private"}),
				Description:  "public or private",
				ForceNew:     true,
			},
		},
	}
}

func resourceIBMKmsKeyAliasCreate(d *schema.ResourceData, meta interface{}) error {
	instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return err
	}

	aliasName := d.Get("alias").(string)
	var id string
	if v, ok := d.GetOk("key_id"); ok {
		id = v.(string)
		d.Set("key_id", id)
	}
	if v, ok := d.GetOk("existing_alias"); ok {
		id = v.(string)
	}
	aliasResp, _, err := kpAPI.CreateKeyAliasWithContext(context.Background(), kpAPI.NewCreateKeyAliasOptions(id, aliasName, instanceID))
	if err != nil {
		return flex.FmtErrorf("[ERROR] Error while creating alias name for the key: %s", err)
	}
	if len(aliasResp.Resources) != 1 {
		return flex.FmtErrorf("[ERROR] Create alias returned %d resources, expected 1", len(aliasResp.Resources))
	}
	stkey := aliasResp.Resources[0]
	keyResp, _, err := kpAPI.GetKeyWithContext(context.Background(), kpAPI.NewGetKeyOptions(*stkey.KeyID, instanceID))
	if err != nil {
		return flex.FmtErrorf("[ERROR] Get Key failed with error: %s", err)
	}
	if len(keyResp.Resources) != 1 {
		return flex.FmtErrorf("[ERROR] Get Key returned %d keys, expected 1", len(keyResp.Resources))
	}
	d.SetId(fmt.Sprintf("%s:alias:%s", *stkey.Alias, *keyResp.Resources[0].Crn))

	return resourceIBMKmsKeyAliasRead(d, meta)
}

func resourceIBMKmsKeyAliasRead(d *schema.ResourceData, meta interface{}) error {
	id := strings.Split(d.Id(), ":alias:")
	if len(id) < 2 {
		return flex.FmtErrorf("[ERROR] Incorrect ID %s: Id should be a combination of keyAlias:alias:keyCRN", d.Id())
	}
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(id[1])
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return err
	}
	keyResp, resp, err := kpAPI.GetKeyWithContext(context.Background(), kpAPI.NewGetKeyOptions(keyid, instanceID))
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 409) {
			d.SetId("")
			return nil
		}
		return flex.FmtErrorf("[ERROR] Get Key failed with error while reading policies: %s", err)
	}
	if len(keyResp.Resources) != 1 {
		return flex.FmtErrorf("[ERROR] Get Key returned %d keys, expected 1", len(keyResp.Resources))
	}
	key := keyResp.Resources[0]
	if key.State != nil && *key.State == 5 { // Refers to Deleted state of the Key
		d.SetId("")
		return nil
	}
	d.Set("alias", id[0])
	d.Set("key_id", key.ID)
	d.Set("instance_id", instanceID)
	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}

	return nil
}

func resourceIBMKmsKeyAliasDelete(d *schema.ResourceData, meta interface{}) error {
	id := strings.Split(d.Id(), ":alias:")
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(id[1])
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return err
	}
	resp, err1 := kpAPI.DeleteKeyAliasWithContext(context.Background(), kpAPI.NewDeleteKeyAliasOptions(keyid, id[0], instanceID))
	if err1 != nil {
		if resp != nil && resp.StatusCode == 404 {
			return nil
		}
		return flex.FmtErrorf(" failed to Destroy alias with error: %s", err1)
	}
	return nil
}
