// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification_test

import (
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMEnCustomEmailDestinationDataSourceBasic(t *testing.T) {
	name := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))
	instanceName := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))
	description := fmt.Sprintf("tf_description_%d", acctest.RandIntRange(10, 100))
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMEnCustomEmailDestinationDataSourceConfigBasic(instanceName, name, description),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "instance_guid"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "name"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "description"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "type"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "updated_at"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "destination_id"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_6", "subscription_count"),
					resource.TestCheckResourceAttr("data.ibm_en_destination_custom_email.en_destination_data_6", "name", name),
					resource.TestCheckResourceAttr("data.ibm_en_destination_custom_email.en_destination_data_6", "type", "smtp_custom"),
					resource.TestCheckResourceAttr("data.ibm_en_destination_custom_email.en_destination_data_6", "config.0.params.0.domain", "mailx.com"),
				),
			},
		},
	})
}

func TestAccIBMEnCustomEmailDestinationDataSourceWithDomainID(t *testing.T) {
	name := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))
	instanceName := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))
	description := fmt.Sprintf("tf_description_%d", acctest.RandIntRange(10, 100))
	domainID := "03593b0f-c8ac-45d4-a30d-2ce99960979d"
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMEnCustomEmailDestinationDataSourceConfigWithDomainID(instanceName, name, description, domainID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_7", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_7", "destination_id"),
					resource.TestCheckResourceAttr("data.ibm_en_destination_custom_email.en_destination_data_7", "name", name),
					resource.TestCheckResourceAttr("data.ibm_en_destination_custom_email.en_destination_data_7", "type", "smtp_custom"),
					resource.TestCheckResourceAttr("data.ibm_en_destination_custom_email.en_destination_data_7", "config.0.params.0.domain_id", domainID),
					resource.TestCheckResourceAttrSet("data.ibm_en_destination_custom_email.en_destination_data_7", "config.0.params.0.domain"),
				),
			},
		},
	})
}

func testAccCheckIBMEnCustomEmailDestinationDataSourceConfigWithDomainID(instanceName, name, description, domainID string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "en_destination_datasource3" {
		name     = "%s"
		location = "us-south"
		plan     = "standard"
		service  = "event-notifications"
	}

	resource "ibm_en_destination_custom_email" "en_destination_datasource_5" {
		instance_guid = ibm_resource_instance.en_destination_datasource3.guid
		name          = "%s"
		type          = "smtp_custom"
		description   = "%s"
		config {
			params {
				domain_id = "%s"
			}
		}
	}

	data "ibm_en_destination_custom_email" "en_destination_data_7" {
		instance_guid  = ibm_resource_instance.en_destination_datasource3.guid
		destination_id = ibm_en_destination_custom_email.en_destination_datasource_5.destination_id
	}
	`, instanceName, name, description, domainID)
}

func testAccCheckIBMEnCustomEmailDestinationDataSourceConfigBasic(instanceName, name, description string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "en_destination_datasource2" {
		name     = "%s"
		location = "us-south"
		plan     = "standard"
		service  = "event-notifications"
	}
	
	resource "ibm_en_destination_custom_email" "en_destination_datasource_4" {
		instance_guid = ibm_resource_instance.en_destination_datasource2.guid
		name                         = "%s"
		type                         = "smtp_custom"
		description = "%s"
		config {
			params {
                domain = "mailx.com"
			}
		}
	}

		data "ibm_en_destination_custom_email" "en_destination_data_6" {
			instance_guid = ibm_resource_instance.en_destination_datasource2.guid
			destination_id = ibm_en_destination_custom_email.en_destination_datasource_4.destination_id
		}
	`, instanceName, name, description)
}
