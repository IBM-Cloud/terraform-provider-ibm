package kms_test

import (
	"fmt"
	"regexp"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMKMSKeyRingResource_Name(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	keyRing := fmt.Sprintf("keyRing%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: buildResourceSet(WithResourceKMSInstance(instanceName), WithResourceKMSKeyRing(keyRing, false)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key_rings.test", "key_ring_id", keyRing),
				),
			},
		},
	})
}

func TestAccIBMKMSKeyRingResource_Key(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	keyRing := fmt.Sprintf("keyRing%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: buildResourceSet(WithResourceKMSInstance(instanceName), WithResourceKMSKeyRing(keyRing, false), WithResourceKMSKey(keyName, "ibm_kms_key_rings.test.key_ring_id")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_ring_id", keyRing),
				),
			},
			// Cleanup: Change force_delete to true to allow for cleanup
			{
				Config: buildResourceSet(WithResourceKMSInstance(instanceName), WithResourceKMSKeyRing(keyRing, true), WithResourceKMSKey(keyName, "ibm_kms_key_rings.test.key_ring_id")),
			},
		},
	})
}

func TestAccIBMKMSKeyRingResource_Not_Exist(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	keyRing := fmt.Sprintf("keyRing%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: buildResourceSet(
					WithResourceKMSInstance(instanceName),
					WithResourceKMSKey(keyName, keyRing),
				),
				ExpectError: regexp.MustCompile("KEY_RING_NOT_FOUND_ERR"),
			},
		},
	})
}

func TestAccIBMKMSKeyRingResource_AlwaysForceDeleteTrue(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	keyRing := fmt.Sprintf("keyRing%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			// Create a Key Ring and check force_delete is false
			{
				Config: buildResourceSet(
					NewResourceKMSInstance(instanceName),
					WithResourceKMSKeyRing(keyRing, true),
					WithResourceKMSKey(keyName, "ibm_kms_key_rings.test.key_ring_id"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_ring_id", keyRing),
					resource.TestCheckResourceAttr("ibm_kms_key_rings.test", "force_delete", "true"),
				),
			},
			// Delete the key ring and key; the keys data source still resolves (no longer an error)
			{
				Config: buildResourceSet(
					NewResourceKMSInstance(instanceName),
					WithDataKMSKeys(),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_kms_keys.test_keys", "id"),
				),
			},
		},
	})
}

type CreateResourceOption func(resourceText *string)

func buildResourceSet(options ...CreateResourceOption) string {
	var fullResourceSet *string
	emptyString := ""
	fullResourceSet = &emptyString
	for _, opt := range options {
		opt(fullResourceSet)
		*fullResourceSet += "\n"
	}
	return acc.KmsUseExistingInstance(*fullResourceSet)
}

// WithResourceKMSInstance returns a CreateResourceOption that appends a KMS (Key Protect)
// instance resource configuration to the Terraform resource definition set.
//
// If a pre-existing KMS instance configuration is available via the test configuration,
// it appends that pre-existing configuration block instead of defining a new dynamic instance.
// Otherwise, it generates and appends an HCL definition for a new "ibm_resource_instance"
// resource named after the provided instanceName with the tiered-pricing plan in us-south.
func WithResourceKMSInstance(instanceName string) CreateResourceOption {
	if existing := acc.KmsExistingInstanceConfig(); existing != "" {
		return func(resources *string) { *resources += existing }
	}
	return func(resources *string) {
		*resources += fmt.Sprintf(`
		resource "ibm_resource_instance" "kms_instance" {
			name              = "%s"
			service           = "kms"
			plan              = "tiered-pricing"
			location          =  "us-south"
		}`, addPrefixToResourceName(instanceName))
	}
}

func NewResourceKMSInstance(instanceName string) CreateResourceOption {
	return func(resources *string) {
		*resources += fmt.Sprintf(`
		resource "ibm_resource_instance" "kms_instance" {
			name              = "%s"
			service           = "kms"
			plan              = "tiered-pricing"
			location          =  "us-south"
		}`, addPrefixToResourceName(instanceName))
	}
}

func WithResourceKMSKeyRing(keyRing string, forceDelete bool) CreateResourceOption {
	return func(resources *string) {
		*resources += fmt.Sprintf(`
		resource "ibm_kms_key_rings" "test" {
			instance_id = ibm_resource_instance.kms_instance.guid
			key_ring_id = "%s"
			force_delete = %t
		}`, keyRing, forceDelete)
	}
}

func WithResourceKMSKey(keyName string, keyRing string) CreateResourceOption {
	if keyRing != "ibm_kms_key_rings.test.key_ring_id" {
		keyRing = `"` + keyRing + `"`
	}
	return func(resources *string) {
		*resources += fmt.Sprintf(`
		resource "ibm_kms_key" "test" {
			instance_id = ibm_resource_instance.kms_instance.guid
			key_name = "%s"
			key_ring_id = %s
			standard_key =  true
			force_delete = true
		}`, keyName, keyRing)
	}
}

func WithDataKMSKey(keyID, instanceID string) CreateResourceOption {
	return func(resources *string) {
		*resources += fmt.Sprintf(`
		data "ibm_kms_key" "test_key" {
			instance_id = "%s"
			key_id = "%s"
   		}`, instanceID, keyID)
	}
}

func WithDataKMSKeys() CreateResourceOption {
	return func(resources *string) {
		*resources += `
		data "ibm_kms_keys" "test_keys" {
			instance_id = "${ibm_resource_instance.kms_instance.guid}"
   		}`
	}
}

func WithDataKMSKeyRings() CreateResourceOption {
	return func(resources *string) {
		*resources += `
		data "ibm_kms_key_rings" "test_key_rings" {
			instance_id = "${ibm_resource_instance.kms_instance.guid}"
   		}`
	}
}

func WithResourceKMSKeyAlias(tfConfigId string, alias string, tfConfigKeyId string) CreateResourceOption {
	return func(resources *string) {
		*resources += fmt.Sprintf(`
		resource "ibm_kms_key_alias" "%s" {
			instance_id = "${ibm_resource_instance.kms_instance.guid}"
			alias = "%s"
			key_id = "${%s}"
		}`, tfConfigId, alias, tfConfigKeyId)
	}
}
