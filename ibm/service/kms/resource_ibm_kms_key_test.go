// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms_test

import (
	"fmt"
	"math/rand"
	"regexp"
	"testing"
	"time"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMKMSResourceKmsKey_basic(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	cosInstanceName := fmt.Sprintf("cos_%d", acctest.RandIntRange(10, 100))
	bucketName := fmt.Sprintf("bucket-%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	payload := "LqMWNtSi3Snr4gFNO0PsFFLFRNs57mSXCQE7O2oE+g0="
	resourceName := "ibm_kms_key"
	standard_key := true
	customDescription := "i am a custom description"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				// Test Imported Standard Key
				Config: testAccCheckIBMKmsResourceImportConfig(instanceName, resourceName, keyName, standard_key, payload),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
				),
			},
			{
				// Test Imported Root Key
				Config: testAccCheckIBMKmsResourceImportConfig(instanceName, resourceName, keyName, !standard_key, payload),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
				),
			},
			{
				// Test Root Key
				Config: testAccCheckIBMKmsResourceConfig(instanceName, resourceName, keyName, !standard_key),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
				),
			},
			{
				// Test Standard Key
				Config: testAccCheckIBMKmsResourceConfig(instanceName, resourceName, keyName, standard_key),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
				),
			},
			{
				// Test Terraform import
				ResourceName:      "ibm_kms_key.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"force_delete", // not returned by the API
					"payload",      // read back from state only (setKeyDetails)
				},
			},
			{
				Config: testAccCheckIBMKmsResourceRootkeyWithCOSConfig(instanceName, resourceName, keyName, cosInstanceName, bucketName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
				),
			},
			{
				// Test Description in Root Key
				Config: testAccCheckIBMKmsResourceConfigDescription(instanceName, resourceName, keyName, !standard_key, customDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "description", customDescription),
				),
			},
		},
	})
}

func TestAccIBMKMSResourceKmsKeyHpcs_basic(t *testing.T) {
	t.Skip()
	hpcskeyName := fmt.Sprintf("hpcs_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsResourceHpcsConfig(acc.HpcsInstanceID, hpcskeyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.hpcstest", "key_name", hpcskeyName),
				),
			},
		},
	})
}

// Test for valid expiration date for create key operation
func TestAccIBMKMSResource_ValidExpDate(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	hours := time.Duration(rand.Intn(24) + 1)
	mins := time.Duration(rand.Intn(60) + 1)
	sec := time.Duration(rand.Intn(60) + 1)
	loc, _ := time.LoadLocation("UTC")
	expirationDateValid := time.Now().In(loc).Add(time.Hour*hours + time.Minute*mins + time.Second*sec).Format(time.RFC3339)
	resourceName := "ibm_kms_key"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsCreateStandardKeyConfig(instanceName, resourceName, keyName, expirationDateValid),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key.test", "expiration_date", expirationDateValid),
				),
			},
			{
				Config: testAccCheckIBMKmsCreateRootKeyConfig(instanceName, resourceName, keyName, expirationDateValid),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("ibm_kms_key.test", "expiration_date", expirationDateValid),
				),
			},
		},
	})
}

// Test for invalid expiration date for create key operation
func TestAccIBMKMSResourceKmsKey_InvalidExpDate(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	hours := time.Duration(rand.Intn(24) + 1)
	mins := time.Duration(rand.Intn(60) + 1)
	sec := time.Duration(rand.Intn(60) + 1)
	expirationDateInvalid := time.Now().Add(time.Hour*hours + time.Minute*mins + time.Second*sec).String()
	resourceName := "ibm_kms_key"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      testAccCheckIBMKmsCreateStandardKeyConfig(instanceName, resourceName, keyName, expirationDateInvalid),
				ExpectError: regexp.MustCompile("Invalid time format"),
			},
			{
				Config:      testAccCheckIBMKmsCreateRootKeyConfig(instanceName, resourceName, keyName, expirationDateInvalid),
				ExpectError: regexp.MustCompile("Invalid time format"),
			},
		},
	})
}

func testAccCheckIBMKmsResourceConfig(instanceName, resource, KeyName string, standard_key bool) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	}
	resource "%s" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key = %t
		force_delete = true
	}
`, addPrefixToResourceName(instanceName), resource, KeyName, standard_key)
}

func testAccCheckIBMKmsResourceConfigDescription(instanceName, resource, KeyName string, standard_key bool, description string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	}
	resource "%s" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key = %t
		description = "%s"
		force_delete = true
	}
`, addPrefixToResourceName(instanceName), resource, KeyName, standard_key, description)
}

func testAccCheckIBMKmsResourceImportConfig(instanceName, resource, KeyName string, standard_key bool, payload string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	}
	resource "%s" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  %t
		payload = "%s"
		force_delete = true
	}
`, addPrefixToResourceName(instanceName), resource, KeyName, standard_key, payload)
}

// Test out Creating a COS Bucket using the KMS Key CRN
func testAccCheckIBMKmsResourceRootkeyWithCOSConfig(instanceName, resource, KeyName, cosInstanceName, bucketName string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
	%s
	resource "%s" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  false
		force_delete = true
	}
	resource "ibm_resource_instance" "cos_instance" {
		name     = "%s"
		service  = "cloud-object-storage"
		plan     = "standard"
		location = "global"
	}
	resource "ibm_iam_authorization_policy" "policy" {
		source_service_name = "cloud-object-storage"
		target_service_name = "kms"
		roles               = ["Reader"]
	}
	resource "ibm_cos_bucket" "smart-us-south" {
		depends_on           = [ibm_iam_authorization_policy.policy]
		bucket_name          = "%s"
		resource_instance_id = ibm_resource_instance.cos_instance.id
		region_location      = "us-south"
		storage_class        = "smart"
		kms_key_crn          = ibm_kms_key.test.id
	}
`, kmsInstanceConfig(instanceName), resource, KeyName, cosInstanceName, bucketName))
}

func testAccCheckIBMKmsResourceHpcsConfig(hpcsInstanceID, KeyName string) string {
	return fmt.Sprintf(`
	  resource "ibm_kms_key" "hpcstest" {
		instance_id = "%s"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
`, acc.HpcsInstanceID, KeyName)
}

func testAccCheckIBMKmsCreateStandardKeyConfig(instanceName, resource, KeyName, expirationDate string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	}
	resource "%s" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  true
		force_delete = true
		expiration_date = "%s"
	}
`, addPrefixToResourceName(instanceName), resource, KeyName, expirationDate)
}

func testAccCheckIBMKmsCreateRootKeyConfig(instanceName, resource, KeyName, expirationDate string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	}
	resource "%s" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  false
		force_delete = true
		expiration_date = "%s"
	}
`, addPrefixToResourceName(instanceName), resource, KeyName, expirationDate)
}

// This test is invalid as ibm_kms_key does not support policies anymore

// func testAccCheckIBMKmsKeyPolicyStandardConfig(instanceName, KeyName string, rotation_interval int, dual_auth_delete bool) string {
// 	return fmt.Sprintf(`
// 	resource "ibm_resource_instance" "kp_instance" {
// 		name     = "%s"
// 		service  = "kms"
// 		plan     = "tiered-pricing"
// 		location = "us-south"
// 	  }

// 	  resource "ibm_kms_key" "test" {
// 		instance_id = ibm_resource_instance.kp_instance.guid
// 		key_name       = "%s"
// 		standard_key   = false
// 		policies {
// 		  rotation {
// 			interval_month = %d
// 		  }
// 		  dual_auth_delete {
// 			enabled = %t
// 		  }
// 		}
// 	  }
// `, instanceName, KeyName, rotation_interval, dual_auth_delete)
// }

// This test is invalid as ibm_kms_key does not support policies anymore

// func testAccCheckIBMKmsKeyPolicyRotation(instanceName, KeyName string, rotation_interval int) string {
// 	return fmt.Sprintf(`
// 	resource "ibm_resource_instance" "kp_instance" {
// 		name     = "%s"
// 		service  = "kms"
// 		plan     = "tiered-pricing"
// 		location = "us-south"
// 	  }

// 	  resource "ibm_kms_key" "test" {
// 		instance_id = ibm_resource_instance.kp_instance.guid
// 		key_name       = "%s"
// 		standard_key   = false
// 		policies {
// 		  rotation {
// 			interval_month = %d
// 		  }
// 		}
// 	  }
// `, instanceName, KeyName, rotation_interval)
// }

// This test is invalid as ibm_kms_key does not support policies anymore

// func testAccCheckIBMKmsKeyPolicyDualAuth(instanceName, resource, KeyName string, dual_auth_delete bool) string {
// 	return fmt.Sprintf(`
// 	resource "ibm_resource_instance" "kp_instance" {
// 		name     = "%s"
// 		service  = "kms"
// 		plan     = "tiered-pricing"
// 		location = "us-south"
// 	  }

// 	  resource "%s" "test" {
// 		instance_id = ibm_resource_instance.kp_instance.guid
// 		key_name       = "%s"
// 		standard_key   = false
// 		policies {
// 		  dual_auth_delete {
// 			enabled = %t
// 		  }
// 		}
// 	  }
// `, instanceName, resource, KeyName, dual_auth_delete)
// }
