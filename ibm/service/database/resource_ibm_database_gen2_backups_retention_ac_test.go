// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package database_test

import (
	"fmt"
	"regexp"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// TestAccIBMDatabaseGen2BackupsRetention provisions a Gen2 PostgreSQL instance with
// backups.retention set and verifies the value is read back into the resource and the data source.
func TestAccIBMDatabaseGen2BackupsRetention(t *testing.T) {
	name := fmt.Sprintf("tf-gen2-retention-%s", acctest.RandString(8))
	rName := "ibm_database.gen2_retention"
	dName := "data.ibm_database.gen2_retention"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheckEnterprise(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccIBMDatabaseGen2BackupsRetentionConfig(name, "30d"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(rName, "id"),
					resource.TestCheckResourceAttr(rName, "backups.#", "1"),
					resource.TestCheckResourceAttr(rName, "backups.0.retention", "30d"),
					resource.TestCheckResourceAttr(dName, "backups.#", "1"),
					resource.TestCheckResourceAttr(dName, "backups.0.retention", "30d"),
				),
			},
		},
	})
}

// TestAccIBMDatabaseGen2BackupsRetentionUpdate creates an instance with one retention value,
// updates it, and verifies the new value is applied and the plan is empty afterwards.
func TestAccIBMDatabaseGen2BackupsRetentionUpdate(t *testing.T) {
	name := fmt.Sprintf("tf-gen2-retention-upd-%s", acctest.RandString(8))
	rName := "ibm_database.gen2_retention"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheckEnterprise(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccIBMDatabaseGen2BackupsRetentionConfig(name, "30d"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(rName, "id"),
					resource.TestCheckResourceAttr(rName, "backups.0.retention", "30d"),
				),
			},
			{
				Config: testAccIBMDatabaseGen2BackupsRetentionConfig(name, "45d"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(rName, "backups.0.retention", "45d"),
				),
			},
			{
				// Same config again: no diff expected once the service has stored 45d.
				Config:   testAccIBMDatabaseGen2BackupsRetentionConfig(name, "45d"),
				PlanOnly: true,
			},
		},
	})
}

// TestAccIBMDatabaseGen2BackupsRetentionClassicRejected verifies the plan fails when a
// backups block is set on a Classic plan. This is plan-only, so no database is created.
func TestAccIBMDatabaseGen2BackupsRetentionClassicRejected(t *testing.T) {
	name := fmt.Sprintf("tf-classic-retention-%s", acctest.RandString(8))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheckEnterprise(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      testAccIBMDatabaseClassicBackupsRetentionConfig(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`backups` is only supported for Gen2 plans"),
			},
		},
	})
}

// testAccIBMDatabaseGen2BackupsRetentionConfig creates a Gen2 PostgreSQL instance with the given
// retention (format <number>d) and reads it back through the data source.
func testAccIBMDatabaseGen2BackupsRetentionConfig(name, retention string) string {
	return fmt.Sprintf(`
data "ibm_resource_group" "test_acc" {
  is_default = true
}

resource "ibm_database" "gen2_retention" {
  resource_group_id = data.ibm_resource_group.test_acc.id
  name              = %[1]q
  service           = "databases-for-postgresql"
  plan              = "standard-gen2"
  location          = "eu-fr2"
  service_endpoints = "private"

  group {
    group_id = "member"
    members {
      allocation_count = 2
    }
    host_flavor {
      id = "bx3d.4x20"
    }
    disk {
      allocation_mb = 10240
    }
  }

  backups {
    retention = %[2]q
  }

  timeouts {
    create = "120m"
    update = "60m"
    delete = "15m"
  }
}

data "ibm_database" "gen2_retention" {
  resource_group_id = data.ibm_resource_group.test_acc.id
  name              = ibm_database.gen2_retention.name
  location          = ibm_database.gen2_retention.location
}
`, name, retention)
}

// testAccIBMDatabaseClassicBackupsRetentionConfig is a Classic plan with a backups block, which
// must be rejected at plan time.
func testAccIBMDatabaseClassicBackupsRetentionConfig(name string) string {
	return fmt.Sprintf(`
data "ibm_resource_group" "test_acc" {
  is_default = true
}

resource "ibm_database" "classic_retention" {
  resource_group_id = data.ibm_resource_group.test_acc.id
  name              = %[1]q
  service           = "databases-for-postgresql"
  plan              = "standard"
  location          = "us-south"
  service_endpoints = "public"

  backups {
    retention = "30d"
  }
}
`, name)
}
