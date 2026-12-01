// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/kms"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccIBMKMSDataSource_basic(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsDataSourceConfig(instanceName, keyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttrSet("data.ibm_kms_keys.test", "keys.#"),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test", "keys.#", "1"),
				),
			},
		},
	})
}

func TestAccIBMKMSHPCSDataSource_basic(t *testing.T) {
	t.Skip()
	// bucketName := fmt.Sprintf("bucket", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsDataSourceHpcsConfig(acc.HpcsInstanceID, keyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
				),
			},
		},
	})
}

func TestAccIBMKMSKeyDataSource_Keys(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsKeyDataSourceKeysConfig(instanceName, keyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttrSet("data.ibm_kms_keys.test2", "keys.#"),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test2", "keys.#", "3"),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test2", "keys.0.name", keyName),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test2", "keys.1.name", keyName),
				),
			},
		},
	})
}

func TestAccIBMKmsDataSourceKeysPolicy_basic(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	interval_month := 3
	enabled := false
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsDataSourceKeysPolicyConfig(instanceName, keyName, interval_month, enabled),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test", "keys.0.policies.0.rotation.0.interval_month", "3"),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test", "keys.0.policies.0.dual_auth_delete.0.enabled", "false"),
				),
			},
		},
	})
}

func TestAccIBMKMSKeyDataSource_KeysAlias(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKmsKeyDataSourceKeysConfigAlias(instanceName, keyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttrSet("data.ibm_kms_keys.test2", "keys.#"),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test2", "keys.#", "3"),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test2", "keys.0.name", keyName),
					resource.TestCheckResourceAttr("data.ibm_kms_keys.test2", "keys.1.name", keyName),
				),
			},
		},
	})
}

func TestDataSourceIBMKMSKeysStateUpgradeV0(t *testing.T) {
	upgraders := kms.DataSourceIBMKMSkeys().StateUpgraders
	var v0Upgrader *schema.StateUpgrader
	for _, u := range upgraders {
		if u.Version == 0 {
			v0Upgrader = &u
			break
		}
	}
	if v0Upgrader == nil {
		t.Fatal("expected state upgrader for version 0 not found")
	}

	t.Run("with policies in keys", func(t *testing.T) {
		policies := []interface{}{
			map[string]interface{}{
				"rotation": []interface{}{
					map[string]interface{}{
						"interval_month": 3,
						"enabled":        true,
					},
				},
				"dual_auth_delete": []interface{}{
					map[string]interface{}{
						"enabled": false,
					},
				},
			},
		}

		rawState := map[string]interface{}{
			"instance_id": "test-instance-id",
			"keys": []interface{}{
				map[string]interface{}{
					"id":          "test-key-id",
					"name":        "test-key-name",
					"crn":         "crn:v1:bluemix:public:kms:us-south:a/test:test-instance-id:key:test-key-id",
					"key_ring_id": "default",
					"policies":    policies,
				},
			},
		}

		expectedState := map[string]interface{}{
			"instance_id": "test-instance-id",
			"policies":    policies,
		}

		actualState, err := v0Upgrader.Upgrade(context.Background(), rawState, nil)
		if err != nil {
			t.Fatalf("unexpected error during state upgrade: %s", err)
		}

		if !reflect.DeepEqual(actualState, expectedState) {
			t.Fatalf("expected state:\n%#v\ngot:\n%#v", expectedState, actualState)
		}
	})

	t.Run("without policies in keys", func(t *testing.T) {
		rawState := map[string]interface{}{
			"instance_id": "test-instance-id",
			"keys": []interface{}{
				map[string]interface{}{
					"id":   "test-key-id",
					"name": "test-key-name",
				},
			},
		}

		expectedState := map[string]interface{}{
			"instance_id": "test-instance-id",
		}

		actualState, err := v0Upgrader.Upgrade(context.Background(), rawState, nil)
		if err != nil {
			t.Fatalf("unexpected error during state upgrade: %s", err)
		}

		if !reflect.DeepEqual(actualState, expectedState) {
			t.Fatalf("expected state:\n%#v\ngot:\n%#v", expectedState, actualState)
		}
	})
}

func testAccCheckIBMKmsKeyDataSourceKeysConfig(instanceName, keyName string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	  }
	resource "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
	resource "ibm_kms_key" "test2" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "${ibm_kms_key.test.key_name}"
		standard_key =  true
		force_delete = true
	}
	resource "ibm_kms_key" "test3" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "${ibm_kms_key.test.key_name}"
		standard_key =  true
		force_delete = true
	}
	data "ibm_kms_key" "test" {
		instance_id = "${ibm_kms_key.test3.instance_id}"
		key_id = "${ibm_kms_key.test.key_id}"
	}
	data "ibm_kms_keys" "test2" {
		instance_id = "${ibm_kms_key.test3.instance_id}"
		limit = 2
		key_name = "${ibm_kms_key.test.key_name}"
	}
`, addPrefixToResourceName(instanceName), keyName)
}

func testAccCheckIBMKmsKeyDataSourceKeysConfigAlias(instanceName, keyName string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	  }
	resource "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
	resource "ibm_kms_key" "test2" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "${ibm_kms_key.test.key_name}"
		standard_key =  true
		force_delete = true
	}
	resource "ibm_kms_key" "test3" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "${ibm_kms_key.test.key_name}"
		key_alias = ["foo"]
		standard_key =  true
		force_delete = true
	}
	data "ibm_kms_key" "test" {
		instance_id = "${ibm_kms_key.test3.instance_id}"
		key_id = "${ibm_kms_key.test.key_id}"
	}
	data "ibm_kms_keys" "test2" {
		instance_id = "${ibm_kms_key.test3.instance_id}"
		limit = 2
		alias = "foo"
	}
`, addPrefixToResourceName(instanceName), keyName)
}

func testAccCheckIBMKmsDataSourceConfig(instanceName, keyName string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	  }
	  resource "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
	data "ibm_kms_keys" "test" {
		instance_id = "${ibm_kms_key.test.instance_id}"
	}
`, addPrefixToResourceName(instanceName), keyName)
}

func testAccCheckIBMKmsDataSourceHpcsConfig(hpcsInstanceID, KeyName string) string {
	return fmt.Sprintf(`
	  resource "ibm_kms_key" "test" {
		instance_id = "%s"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
	data "ibm_kms_keys" "test" {
		instance_id = "${ibm_kms_key.test.instance_id}"
	}

`, acc.HpcsInstanceID, KeyName)
}

func testAccCheckIBMKmsDataSourceKeysPolicyConfig(instanceName, keyName string, interval_month int, enabled bool) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kp_instance" {
		name     = "%s"
		service  = "kms"
		plan     = "tiered-pricing"
		location = "us-south"
	}

	resource "ibm_kms_key" "test" {
		instance_id = ibm_resource_instance.kp_instance.guid
		key_name       = "%s"
		standard_key   = false
	}
	
	resource "ibm_kms_key_policies" "testPolicy"{
		instance_id = ibm_kms_key.test.instance_id
		key_id = ibm_kms_key.test.key_id
		rotation {
			interval_month = %d
		}
		dual_auth_delete {
			enabled = %t
		}
	}
	data "ibm_kms_keys" "test" {
		instance_id = "${ibm_kms_key_policies.testPolicy.instance_id}"
		key_id = ibm_kms_key.test.key_id
	}
`, addPrefixToResourceName(instanceName), keyName, interval_month, enabled)
}
