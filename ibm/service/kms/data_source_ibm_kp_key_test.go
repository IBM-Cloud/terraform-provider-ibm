// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms_test

import (
	"fmt"
	"strings"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/provider"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMKpDataSource_basic(t *testing.T) {
	ds, ok := provider.Provider().DataSourcesMap["ibm_kp_key"]
	if !ok {
		t.Fatal("data source example_widget not found in provider")
	}
	if !strings.Contains(ds.DeprecationMessage, "Use data.ibm_kms_key instead.") {
		t.Errorf("unexpected data source deprecation message: %q", ds.DeprecationMessage)
	}
}

func TestAccIBMDataSourceKpKey_basic(t *testing.T) {
	instanceName := fmt.Sprintf("kms_%d", acctest.RandIntRange(10, 100))
	// bucketName := fmt.Sprintf("bucket", acctest.RandIntRange(10, 100))
	keyName := fmt.Sprintf("key_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMKpDataSourceConfig(instanceName, keyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_kms_key.test", "key_name", keyName),
					resource.TestCheckResourceAttrSet("data.ibm_kp_key.test", "keys.#"),
					resource.TestCheckResourceAttr("data.ibm_kp_key.test", "keys.#", "1"),
				),
			},
		},
	})
}

func testAccCheckIBMKpDataSourceConfig(instanceName, keyName string) string {
	return acc.KmsUseExistingInstance(fmt.Sprintf(`
%s
	resource "ibm_kms_key" "test" {
		instance_id = "${ibm_resource_instance.kms_instance.guid}"
		key_name = "%s"
		standard_key =  true
		force_delete = true
	}
	data "ibm_kp_key" "test" {
		instance_id = "${ibm_kms_key.test.instance_id}"
		key_name = "${ibm_kms_key.test.key_name}"
	}
`, kmsInstanceConfig(instanceName), keyName))
}
