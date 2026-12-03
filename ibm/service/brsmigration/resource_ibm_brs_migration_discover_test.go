// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package brsmigration_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/brsmigration"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/stretchr/testify/assert"
	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

func TestAccIbmBrsMigrationDiscoverBasic(t *testing.T) {
	var conf brsmigrationv1.DiscoverJob
	brsInstance := fmt.Sprintf("tf_brs_instance_%d", acctest.RandIntRange(10, 100))
	migrationID := fmt.Sprintf("tf_migration_id_%d", acctest.RandIntRange(10, 100))
	env := "classic"
	location := fmt.Sprintf("tf_location_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIbmBrsMigrationDiscoverDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBrsMigrationDiscoverConfigBasic(brsInstance, migrationID, env, location),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIbmBrsMigrationDiscoverExists("ibm_brs_migration_discover.brs_migration_discover_instance", conf),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "brs_instance", brsInstance),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "migration_id", migrationID),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "env", env),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "location", location),
				),
			},
		},
	})
}

func TestAccIbmBrsMigrationDiscoverAllArgs(t *testing.T) {
	var conf brsmigrationv1.DiscoverJob
	brsInstance := fmt.Sprintf("tf_brs_instance_%d", acctest.RandIntRange(10, 100))
	migrationID := fmt.Sprintf("tf_migration_id_%d", acctest.RandIntRange(10, 100))
	env := "classic"
	location := fmt.Sprintf("tf_location_%d", acctest.RandIntRange(10, 100))
	vpcID := fmt.Sprintf("tf_vpc_id_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIbmBrsMigrationDiscoverDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBrsMigrationDiscoverConfig(brsInstance, migrationID, env, location, vpcID),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIbmBrsMigrationDiscoverExists("ibm_brs_migration_discover.brs_migration_discover_instance", conf),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "brs_instance", brsInstance),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "migration_id", migrationID),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "env", env),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "location", location),
					resource.TestCheckResourceAttr("ibm_brs_migration_discover.brs_migration_discover_instance", "vpc_id", vpcID),
				),
			},
			resource.TestStep{
				ResourceName:      "ibm_brs_migration_discover.brs_migration_discover_instance",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckIbmBrsMigrationDiscoverConfigBasic(brsInstance string, migrationID string, env string, location string) string {
	return fmt.Sprintf(`
		resource "ibm_brs_migration_discover" "brs_migration_discover_instance" {
			brs_instance = "%s"
			migration_id = "%s"
			env = "%s"
			location = "%s"
		}
	`, brsInstance, migrationID, env, location)
}

func testAccCheckIbmBrsMigrationDiscoverConfig(brsInstance string, migrationID string, env string, location string, vpcID string) string {
	return fmt.Sprintf(`

		resource "ibm_brs_migration_discover" "brs_migration_discover_instance" {
			brs_instance = "%s"
			migration_id = "%s"
			env = "%s"
			location = "%s"
			vpc_id = "%s"
		}
	`, brsInstance, migrationID, env, location, vpcID)
}

func testAccCheckIbmBrsMigrationDiscoverExists(n string, obj brsmigrationv1.DiscoverJob) resource.TestCheckFunc {

	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		brsMigrationClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).BrsMigrationV1()
		if err != nil {
			return err
		}

		getDiscoverOptions := &brsmigrationv1.GetDiscoverOptions{}

		parts, err := flex.SepIdParts(rs.Primary.ID, "/")
		if err != nil {
			return err
		}

		getDiscoverOptions.SetBrsInstance(parts[0])
		getDiscoverOptions.SetMigrationID(parts[1])

		discoverJob, _, err := brsMigrationClient.GetDiscover(getDiscoverOptions)
		if err != nil {
			return err
		}

		obj = *discoverJob
		return nil
	}
}

func testAccCheckIbmBrsMigrationDiscoverDestroy(s *terraform.State) error {
	brsMigrationClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).BrsMigrationV1()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_brs_migration_discover" {
			continue
		}

		getDiscoverOptions := &brsmigrationv1.GetDiscoverOptions{}

		parts, err := flex.SepIdParts(rs.Primary.ID, "/")
		if err != nil {
			return err
		}

		getDiscoverOptions.SetBrsInstance(parts[0])
		getDiscoverOptions.SetMigrationID(parts[1])

		// Try to find the key
		_, response, err := brsMigrationClient.GetDiscover(getDiscoverOptions)

		if err == nil {
			return fmt.Errorf("brs_migration_discover still exists: %s", rs.Primary.ID)
		} else if response.StatusCode != 404 {
			return fmt.Errorf("Error checking for brs_migration_discover (%s) has been destroyed: %s", rs.Primary.ID, err)
		}
	}

	return nil
}

func TestResourceIbmBrsMigrationDiscoverDiscoverJobSummaryToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		discoverJobComputeCountsModel := make(map[string]interface{})
		discoverJobComputeCountsModel["virtual_server"] = int(0)
		discoverJobComputeCountsModel["bare_metal"] = int(0)

		discoverJobStorageCountsModel := make(map[string]interface{})
		discoverJobStorageCountsModel["block"] = int(0)
		discoverJobStorageCountsModel["file"] = int(0)
		discoverJobStorageCountsModel["san"] = int(0)
		discoverJobStorageCountsModel["local"] = int(0)

		model := make(map[string]interface{})
		model["total"] = int(0)
		model["compute"] = []map[string]interface{}{discoverJobComputeCountsModel}
		model["storage"] = []map[string]interface{}{discoverJobStorageCountsModel}

		assert.Equal(t, result, model)
	}

	discoverJobComputeCountsModel := new(brsmigrationv1.DiscoverJobComputeCounts)
	discoverJobComputeCountsModel.VirtualServer = core.Int64Ptr(int64(0))
	discoverJobComputeCountsModel.BareMetal = core.Int64Ptr(int64(0))

	discoverJobStorageCountsModel := new(brsmigrationv1.DiscoverJobStorageCounts)
	discoverJobStorageCountsModel.Block = core.Int64Ptr(int64(0))
	discoverJobStorageCountsModel.File = core.Int64Ptr(int64(0))
	discoverJobStorageCountsModel.San = core.Int64Ptr(int64(0))
	discoverJobStorageCountsModel.Local = core.Int64Ptr(int64(0))

	model := new(brsmigrationv1.DiscoverJobSummary)
	model.Total = core.Int64Ptr(int64(0))
	model.Compute = discoverJobComputeCountsModel
	model.Storage = discoverJobStorageCountsModel

	result, err := brsmigration.ResourceIbmBrsMigrationDiscoverDiscoverJobSummaryToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestResourceIbmBrsMigrationDiscoverDiscoverJobComputeCountsToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["virtual_server"] = int(0)
		model["bare_metal"] = int(0)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.DiscoverJobComputeCounts)
	model.VirtualServer = core.Int64Ptr(int64(0))
	model.BareMetal = core.Int64Ptr(int64(0))

	result, err := brsmigration.ResourceIbmBrsMigrationDiscoverDiscoverJobComputeCountsToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestResourceIbmBrsMigrationDiscoverDiscoverJobStorageCountsToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["block"] = int(0)
		model["file"] = int(0)
		model["san"] = int(0)
		model["local"] = int(0)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.DiscoverJobStorageCounts)
	model.Block = core.Int64Ptr(int64(0))
	model.File = core.Int64Ptr(int64(0))
	model.San = core.Int64Ptr(int64(0))
	model.Local = core.Int64Ptr(int64(0))

	result, err := brsmigration.ResourceIbmBrsMigrationDiscoverDiscoverJobStorageCountsToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestResourceIbmBrsMigrationDiscoverMapToDiscoverJobPrototypeCompute(t *testing.T) {
	checkResult := func(result *brsmigrationv1.DiscoverJobPrototypeCompute) {
		model := new(brsmigrationv1.DiscoverJobPrototypeCompute)
		model.Types = []string{"virtual_server"}

		assert.Equal(t, result, model)
	}

	model := make(map[string]interface{})
	model["types"] = []interface{}{"virtual_server"}

	result, err := brsmigration.ResourceIbmBrsMigrationDiscoverMapToDiscoverJobPrototypeCompute(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestResourceIbmBrsMigrationDiscoverMapToDiscoverJobPrototypeStorage(t *testing.T) {
	checkResult := func(result *brsmigrationv1.DiscoverJobPrototypeStorage) {
		model := new(brsmigrationv1.DiscoverJobPrototypeStorage)
		model.Types = []string{"block"}

		assert.Equal(t, result, model)
	}

	model := make(map[string]interface{})
	model["types"] = []interface{}{"block"}

	result, err := brsmigration.ResourceIbmBrsMigrationDiscoverMapToDiscoverJobPrototypeStorage(model)
	assert.Nil(t, err)
	checkResult(result)
}
