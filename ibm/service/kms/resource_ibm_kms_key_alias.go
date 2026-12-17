package kms

import (
	"context"
	"fmt"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceIBMKmskeyAlias() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceIBMKmsKeyAliasCreate,
		DeleteContext: resourceIBMKmsKeyAliasDelete,
		ReadContext:   resourceIBMKmsKeyAliasRead,
		Importer:      &schema.ResourceImporter{},

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "The ID of the instance",
				ForceNew:         true,
				DiffSuppressFunc: suppressKMSInstanceIDDiff,
			},
			"alias": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Key Protect or HPCS key alias name to add to the key",
			},
			"key_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "Key ID of an existing key",
				ForceNew:     true,
				ExactlyOneOf: []string{"key_id", "existing_alias"},
			},
			"existing_alias": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "Existing Alias of the Key to use as identification",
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

func resourceIBMKmsKeyAliasCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	instanceID := getInstanceIDFromCRN(d.Get("instance_id").(string))
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	aliasName := d.Get("alias").(string)
	var id string
	// if key_id was used, use the key get call
	if v, ok := d.GetOk("key_id"); ok {
		id = v.(string)
	}

	// if existing alias was used, use key search call
	if v, ok := d.GetOk("existing_alias"); ok {
		alias := v.(string)
		if keyID, err := getKeyIdFromAlias(ctx, kpAPI, instanceID, alias); err != nil {
			return diag.FromErr(err)
		} else {
			id = keyID
		}
	}

	keyResp, _, err := kpAPI.GetKeyWithContext(ctx, kpAPI.NewGetKeyOptions(id, instanceID))
	if err != nil {
		return diag.Errorf("[ERROR] Get Key failed with error: %s", err)
	} else if len(keyResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Create alias returned %d resources, expected 1", len(keyResp.Resources))
	}

	_, resp, err := kpAPI.CreateKeyAliasWithContext(ctx, kpAPI.NewCreateKeyAliasOptions(id, aliasName, instanceID))
	if err != nil {
		if reasonCode := getKMSReasonCode(resp); reasonCode != "" {
			return diag.Errorf("[ERROR] Error while creating alias %s for key %s: %q", aliasName, id, reasonCode)
		}
		return diag.Errorf("[ERROR] Error while creating alias %s for key %s: %s", aliasName, id, err)
	}

	d.SetId(fmt.Sprintf("%s:alias:%s", aliasName, *keyResp.Resources[0].Crn))
	if v, ok := d.GetOk("key_id"); ok {
		d.Set("key_id", v.(string))
	}
	if v, ok := d.GetOk("existing_alias"); ok {
		d.Set("existing_alias", v.(string))
	}
	return resourceIBMKmsKeyAliasRead(ctx, d, meta)
}

func resourceIBMKmsKeyAliasRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	id := strings.Split(d.Id(), ":alias:")
	if len(id) < 2 {
		return diag.Errorf("[ERROR] Incorrect ID %s: Id should be a combination of keyAlias:alias:keyCRN", d.Id())
	}
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(id[1])
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	keyResp, resp, err := kpAPI.GetKeyWithContext(context.Background(), kpAPI.NewGetKeyOptions(keyid, instanceID))
	if err != nil {
		if resp != nil && (resp.StatusCode == 404 || resp.StatusCode == 409) {
			d.SetId("")
			return nil
		}
		return diag.Errorf("[ERROR] Get Key failed with error while reading policies: %s", err)
	}
	if len(keyResp.Resources) != 1 {
		return diag.Errorf("[ERROR] Get Key returned %d keys, expected 1", len(keyResp.Resources))
	}
	key := keyResp.Resources[0]
	if key.State != nil && *key.State == 5 { // Refers to Deleted state of the Key
		d.SetId("")
		return nil
	}
	d.Set("alias", id[0])
	// key_id and existing_alias are mutually exclusive and both ForceNew; don't populate key_id when existing_alias was used.
	if _, ok := d.GetOk("existing_alias"); !ok {
		d.Set("key_id", key.ID)
	}
	d.Set("instance_id", instanceID)
	if strings.Contains(kpAPI.Service.GetServiceURL(), "private") {
		d.Set("endpoint_type", "private")
	} else {
		d.Set("endpoint_type", "public")
	}

	return nil
}

func resourceIBMKmsKeyAliasDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	id := strings.Split(d.Id(), ":alias:")
	_, instanceID, keyid := getInstanceAndKeyDataFromCRN(id[1])
	kpAPI, _, err := initKPClient(d, meta, instanceID)
	if err != nil {
		return diag.FromErr(err)
	}
	resp, err1 := kpAPI.DeleteKeyAliasWithContext(context.Background(), kpAPI.NewDeleteKeyAliasOptions(keyid, id[0], instanceID))
	if err1 != nil {
		if resp != nil && resp.StatusCode == 404 {
			return nil
		}
		return diag.Errorf("[ERROR] Delete Key alias failed to Destroy with error: %s", err1)
	}
	return nil
}

func getKeyIdFromAlias(ctx context.Context, kpAPI *kp.IbmKeyProtectApiV2, instanceID, alias string) (string, error) {
	ko := &kp.GetKeysOptions{
		BluemixInstance: &instanceID,
	}
	searchTerm := fmt.Sprintf("alias:%s", alias)
	ko.Search = &searchTerm
	keys, _, err := kpAPI.GetKeysWithContext(ctx, ko)
	if err != nil {
		return "", err
	}
	if len(keys.Resources) != 1 {
		return "", fmt.Errorf("[ERROR] Create alias returned %d resources, expected 1", len(keys.Resources))
	}
	key := keys.Resources[0]
	return *key.ID, nil
}
