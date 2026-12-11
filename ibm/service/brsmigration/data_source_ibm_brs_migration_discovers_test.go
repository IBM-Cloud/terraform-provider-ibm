// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

/*
 * IBM OpenAPI Terraform Generator Version: 3.114.3-943fbc81-20260603-173645
 */

package brsmigration_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/brsmigration"
	. "github.com/IBM-Cloud/terraform-provider-ibm/ibm/unittest"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/stretchr/testify/assert"
)

func TestAccIbmBrsMigrationDiscoversDataSourceBasic(t *testing.T) {
	discoverJobBrsInstance := fmt.Sprintf("tf_brs_instance_%d", acctest.RandIntRange(10, 100))
	discoverJobMigrationID := fmt.Sprintf("tf_migration_id_%d", acctest.RandIntRange(10, 100))
	discoverJobEnv := "classic"
	discoverJobLocation := fmt.Sprintf("tf_location_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBrsMigrationDiscoversDataSourceConfigBasic(discoverJobBrsInstance, discoverJobMigrationID, discoverJobEnv, discoverJobLocation),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "brs_instance"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "migration_id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.#"),
					resource.TestCheckResourceAttr("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.env", discoverJobEnv),
					resource.TestCheckResourceAttr("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.location", discoverJobLocation),
				),
			},
		},
	})
}

func TestAccIbmBrsMigrationDiscoversDataSourceAllArgs(t *testing.T) {
	discoverJobBrsInstance := fmt.Sprintf("tf_brs_instance_%d", acctest.RandIntRange(10, 100))
	discoverJobMigrationID := fmt.Sprintf("tf_migration_id_%d", acctest.RandIntRange(10, 100))
	discoverJobEnv := "classic"
	discoverJobLocation := fmt.Sprintf("tf_location_%d", acctest.RandIntRange(10, 100))
	discoverJobVpcID := fmt.Sprintf("tf_vpc_id_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBrsMigrationDiscoversDataSourceConfig(discoverJobBrsInstance, discoverJobMigrationID, discoverJobEnv, discoverJobLocation, discoverJobVpcID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "brs_instance"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "migration_id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "env"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "state"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.#"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.id"),
					resource.TestCheckResourceAttr("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.env", discoverJobEnv),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.state"),
					resource.TestCheckResourceAttr("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.location", discoverJobLocation),
					resource.TestCheckResourceAttr("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.vpc_id", discoverJobVpcID),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.start_time"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.end_time"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_discovers.brs_migration_discovers_instance", "discover.0.message"),
				),
			},
		},
	})
}

func testAccCheckIbmBrsMigrationDiscoversDataSourceConfigBasic(discoverJobBrsInstance string, discoverJobMigrationID string, discoverJobEnv string, discoverJobLocation string) string {
	return fmt.Sprintf(`
		resource "ibm_brs_migration_discover" "brs_migration_discover_instance" {
			brs_instance = "%s"
			migration_id = "%s"
			env = "%s"
			location = "%s"
		}

		data "ibm_brs_migration_discovers" "brs_migration_discovers_instance" {
			brs_instance = ibm_brs_migration_discover.brs_migration_discover_instance.brs_instance
			migration_id = ibm_brs_migration_discover.brs_migration_discover_instance.migration_id
			env = ibm_brs_migration_discover.brs_migration_discover_instance.env
			state = ibm_brs_migration_discover.brs_migration_discover_instance.state
		}
	`, discoverJobBrsInstance, discoverJobMigrationID, discoverJobEnv, discoverJobLocation)
}

func testAccCheckIbmBrsMigrationDiscoversDataSourceConfig(discoverJobBrsInstance string, discoverJobMigrationID string, discoverJobEnv string, discoverJobLocation string, discoverJobVpcID string) string {
	return fmt.Sprintf(`
		resource "ibm_brs_migration_discover" "brs_migration_discover_instance" {
			brs_instance = "%s"
			migration_id = "%s"
			env = "%s"
			location = "%s"
			vpc_id = "%s"
		}

		data "ibm_brs_migration_discovers" "brs_migration_discovers_instance" {
			brs_instance = ibm_brs_migration_discover.brs_migration_discover_instance.brs_instance
			migration_id = ibm_brs_migration_discover.brs_migration_discover_instance.migration_id
			env = ibm_brs_migration_discover.brs_migration_discover_instance.env
			state = ibm_brs_migration_discover.brs_migration_discover_instance.state
		}
	`, discoverJobBrsInstance, discoverJobMigrationID, discoverJobEnv, discoverJobLocation, discoverJobVpcID)
}

func TestDataSourceIbmBrsMigrationDiscoversDiscoverJobToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		discoverJobComputeCountsModel := make(map[string]interface{})
		discoverJobComputeCountsModel["virtual_server"] = int(0)
		discoverJobComputeCountsModel["bare_metal"] = int(0)

		discoverJobStorageCountsModel := make(map[string]interface{})
		discoverJobStorageCountsModel["block"] = int(0)
		discoverJobStorageCountsModel["file"] = int(0)
		discoverJobStorageCountsModel["san"] = int(0)
		discoverJobStorageCountsModel["local"] = int(0)

		discoverJobSummaryModel := make(map[string]interface{})
		discoverJobSummaryModel["total"] = int(0)
		discoverJobSummaryModel["compute"] = []map[string]interface{}{discoverJobComputeCountsModel}
		discoverJobSummaryModel["storage"] = []map[string]interface{}{discoverJobStorageCountsModel}

		model := make(map[string]interface{})
		model["id"] = "job-12345678-abcd-ef01-2345-678901234567"
		model["env"] = "classic"
		model["state"] = "pending"
		model["location"] = "us-south-1"
		model["vpc_id"] = "r134-abcdef01-2345-6789-abcd-ef0123456789"
		model["start_time"] = "2019-01-01T12:00:00.000Z"
		model["end_time"] = "2019-01-01T12:00:00.000Z"
		model["message"] = "Discovery completed: 12 hosts and 34 volumes found."
		model["summary"] = []map[string]interface{}{discoverJobSummaryModel}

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

	discoverJobSummaryModel := new(brsmigrationv1.DiscoverJobSummary)
	discoverJobSummaryModel.Total = core.Int64Ptr(int64(0))
	discoverJobSummaryModel.Compute = discoverJobComputeCountsModel
	discoverJobSummaryModel.Storage = discoverJobStorageCountsModel

	model := new(brsmigrationv1.DiscoverJob)
	model.ID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
	model.Env = core.StringPtr("classic")
	model.State = core.StringPtr("pending")
	model.Location = core.StringPtr("us-south-1")
	model.VpcID = core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")
	model.StartTime = CreateMockDateTime("2019-01-01T12:00:00.000Z")
	model.EndTime = CreateMockDateTime("2019-01-01T12:00:00.000Z")
	model.Message = core.StringPtr("Discovery completed: 12 hosts and 34 volumes found.")
	model.Summary = discoverJobSummaryModel

	result, err := brsmigration.DataSourceIbmBrsMigrationDiscoversDiscoverJobToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationDiscoversDiscoverJobSummaryToMap(t *testing.T) {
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

	result, err := brsmigration.DataSourceIbmBrsMigrationDiscoversDiscoverJobSummaryToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationDiscoversDiscoverJobComputeCountsToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["virtual_server"] = int(0)
		model["bare_metal"] = int(0)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.DiscoverJobComputeCounts)
	model.VirtualServer = core.Int64Ptr(int64(0))
	model.BareMetal = core.Int64Ptr(int64(0))

	result, err := brsmigration.DataSourceIbmBrsMigrationDiscoversDiscoverJobComputeCountsToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationDiscoversDiscoverJobStorageCountsToMap(t *testing.T) {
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

	result, err := brsmigration.DataSourceIbmBrsMigrationDiscoversDiscoverJobStorageCountsToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}
