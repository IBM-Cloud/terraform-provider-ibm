package kms_test

import (
	"fmt"
	"regexp"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMKMSKeyAliasResource_Name(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	// cosInstanceName := fmt.Sprintf("cos_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket-test77")
	aliasName := fmt.Sprintf("alias_%s", acctest.RandString(6))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	_, keyID := createPreTestKey(t, keyName)
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsResourceAliasConfig(instanceName, keyID, aliasName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.AliasTest", "alias", aliasName),
				),
			},
		},
	})
}

func TestAccIBMKMSKeyAliasResource_Duplicate(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	// cosInstanceName := fmt.Sprintf("cos_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket-test77")
	aliasName := fmt.Sprintf("alias_%s", acctest.RandString(6))

	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      testAccCheckIBMKmsResourceAliasDuplicateConfig(instanceName, keyName, aliasName),
				ExpectError: regexp.MustCompile("KEY_ALIAS_NOT_UNIQUE_ERR"),
			},
		},
	})
}

// TODO: The following test case needs more debugging

// func TestAccIBMKMSResource_Key_Alias_Key_Duplicacy(t *testing.T) {
// 	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
// 	// cosInstanceName := fmt.Sprintf("cos_%d", acctest.RandIntRange(10, 100))
// 	// bucketName := fmt.Sprintf("bucket-test77")
// 	aliasName := fmt.Sprintf("alias_%d", acctest.RandIntRange(10, 100))
// 	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

// 	resource.Test(t, resource.TestCase{
// 		PreCheck:  func() { acc.TestAccPreCheck(t) },
// 		Providers: acc.TestAccProviders,
// 		Steps: []resource.TestStep{
// 			{
// 				Config: testAccCheckIBMKmsResourceAliasDuplicateConfig(instanceName, keyName, aliasName),
// 				Check: resource.ComposeTestCheckFunc(
// 					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
// 					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
// 				),
// 			},
// 		},
// 	})
// }

func TestAccIBMKMSKeyAliasResource_key_check(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	aliasName := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName2 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	_, keyID := createPreTestKey(t, keyName)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsResourceAliasTwo(instanceName, keyID, aliasName, aliasName2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
				),
			},
			{
				Config: testAccCheckIBMKmsResourceAliasOne(instanceName, keyID, aliasName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
				),
			},
			{
				Config: testAccCheckIBMKmsResourceAliasOne(instanceName, keyID, aliasName2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName2),
				),
			},
		},
	})
}

func TestAccIBMKMSKeyAliasResource_resource_key_usage(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	aliasName := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName2 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	_, keyID := createPreTestKey(t, keyName)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsResourceAliasOne(instanceName, keyID, aliasName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
				),
			},
			{
				Config: testAccCheckIBMKmsResourceAliasWithExistingAlias(instanceName, keyID, aliasName, aliasName2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias2", "existing_alias", aliasName),
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias2", "alias", aliasName2),
				),
			},
		},
	})
}

// Drift: the key is deleted outside Terraform. Read must drop the alias from
// state, so the next plan wants to recreate it.
func TestAccIBMKMSKeyAliasResource_key_deleted_drift(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	aliasName := fmt.Sprintf("alias_%s", acctest.RandString(6))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	instanceID, keyID := createPreTestKey(t, keyName)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsResourceAliasByKeyID(instanceName, keyID, aliasName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key_alias.testAlias", "alias", aliasName),
				),
			},
			{
				PreConfig: func() {
					kpAPI := newKPClient(t)
					if _, resp, err := kpAPI.DeleteKey(kpAPI.NewDeleteKeyOptions(keyID, instanceID)); err != nil && resp.StatusCode == 429 {
						t.Fatalf("failed to delete key out-of-band: %v", err)
					}
				},
				Config:             testAccCheckIBMKmsResourceAliasByKeyID(instanceName, keyID, aliasName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccIBMKMSKeyAliasResource_key_limit(t *testing.T) {
	instanceName := fmt.Sprintf("tf_kms_%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	aliasName := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName2 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName3 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName4 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName5 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	aliasName6 := fmt.Sprintf("alias_%s", acctest.RandString(6))
	instanceID, keyID := createPreTestKey(t, keyName)
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: buildResourceSet(
					WithResourceKMSInstance(instanceName),
					WithDataKMSKey(keyID, instanceID),
					WithResourceKMSKeyAlias(aliasName, aliasName, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName2, aliasName2, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName3, aliasName3, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName4, aliasName4, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName5, aliasName5, "data.ibm_kms_key.test_key.key_id"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test_key", "key_name", keyName),
					resource.TestCheckResourceAttr(fmt.Sprintf("ibm_kms_key_alias.%s", aliasName), "alias", aliasName),
					resource.TestCheckResourceAttr(fmt.Sprintf("ibm_kms_key_alias.%s", aliasName2), "alias", aliasName2),
					resource.TestCheckResourceAttr(fmt.Sprintf("ibm_kms_key_alias.%s", aliasName3), "alias", aliasName3),
					resource.TestCheckResourceAttr(fmt.Sprintf("ibm_kms_key_alias.%s", aliasName4), "alias", aliasName4),
					resource.TestCheckResourceAttr(fmt.Sprintf("ibm_kms_key_alias.%s", aliasName5), "alias", aliasName5),
				),
			},
			{
				Config: buildResourceSet(
					WithResourceKMSInstance(instanceName),
					WithDataKMSKey(keyID, instanceID),
					WithResourceKMSKeyAlias(aliasName, aliasName, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName2, aliasName2, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName3, aliasName3, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName4, aliasName4, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName5, aliasName5, "data.ibm_kms_key.test_key.key_id"),
					WithResourceKMSKeyAlias(aliasName6, aliasName6, "data.ibm_kms_key.test_key.key_id"),
				),
				ExpectError: regexp.MustCompile("(KEY_ALIAS_QUOTA_ERR)"),
			},
		},
	})
}

func testAccCheckIBMKmsResourceAliasConfig(instanceName, keyID, aliasName string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
%s

	data "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_id = "%s"
	}
	resource "ibm_kms_key_alias" "testAlias" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		alias = "%s"
		key_id = "${data.ibm_kms_key.test.key_id}"
	}
	data "ibm_kms_keys" "AliasTest" {
		instance_id = ibm_kms_key_alias.testAlias.instance_id
		alias = "${ibm_kms_key_alias.testAlias.alias}"
	}
`, kmsInstanceConfig(instanceName), keyID, aliasName))
}

func testAccCheckIBMKmsResourceAliasDuplicateConfig(instanceName, KeyName, aliasName string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
%s
	resource "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
	resource "ibm_kms_key_alias" "testAlias" {
		instance_id = "${ibm_kms_key.test.instance_id}"
		alias = "%s"
		key_id = "${ibm_kms_key.test.key_id}"
	}
	resource "ibm_kms_key" "test2" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "New"
		standard_key =  true
		force_delete = true
	}
	resource "ibm_kms_key_alias" "testAlias2" {
		instance_id = "${ibm_kms_key.test2.instance_id}"
		alias = "%s"
		key_id = "${ibm_kms_key.test2.key_id}"
	}

`, kmsInstanceConfig(instanceName), KeyName, aliasName, aliasName))
}

func testAccCheckIBMKmsResourceAliasTwo(instanceName, keyID, aliasName, aliasName2 string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
%s
	data "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_id = "%s"
	}
	resource "ibm_kms_key_alias" "testAlias" {
		instance_id = "${data.ibm_kms_key.test.instance_id}"
		alias = "%s"
		key_id = "${data.ibm_kms_key.test.key_id}"
	}
	resource "ibm_kms_key_alias" "testAlias2" {
		instance_id = "${ibm_kms_key_alias.testAlias.instance_id}"
		alias = "%s"
		key_id = "${data.ibm_kms_key.test.key_id}"
	}

`, kmsInstanceConfig(instanceName), keyID, aliasName, aliasName2))
}

func testAccCheckIBMKmsResourceAliasWithExistingAlias(instanceName, keyID, aliasName, aliasName2 string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
	%s
	data "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_id = "%s"
	}
	resource "ibm_kms_key_alias" "testAlias" {
		instance_id = "${data.ibm_kms_key.test.instance_id}"
		alias = "%s"
		key_id = "${data.ibm_kms_key.test.key_id}"
	}
	resource "ibm_kms_key_alias" "testAlias2" {
		instance_id = "${ibm_kms_key_alias.testAlias.instance_id}"
		alias = "%s"
		existing_alias = "${ibm_kms_key_alias.testAlias.alias}"
	}

`, kmsInstanceConfig(instanceName), keyID, aliasName, aliasName2))
}

// testAccCheckIBMKmsResourceAliasByKeyID has no key data source, so a deleted key
// doesn't fail the refresh before the alias resource is read.
func testAccCheckIBMKmsResourceAliasByKeyID(instanceName, keyID, aliasName string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
	%s
	resource "ibm_kms_key_alias" "testAlias" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		alias = "%s"
		key_id = "%s"
	}
`, kmsInstanceConfig(instanceName), aliasName, keyID))
}

func testAccCheckIBMKmsResourceAliasOne(instanceName, keyID, aliasName string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
	%s
	data "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_id = "%s"
	}
	resource "ibm_kms_key_alias" "testAlias" {
		instance_id = "${data.ibm_kms_key.test.instance_id}"
		alias = "%s"
		key_id = "${data.ibm_kms_key.test.key_id}"
	}

`, kmsInstanceConfig(instanceName), keyID, aliasName))
}
