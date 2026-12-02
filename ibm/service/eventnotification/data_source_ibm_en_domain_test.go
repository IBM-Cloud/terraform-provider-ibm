// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification_test

import (
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIBMEnDomainDataSourceBasic(t *testing.T) {
	domainName := fmt.Sprintf("tf-domain-%d.example.com", acctest.RandIntRange(100, 1000))
	instanceName := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))
	description := fmt.Sprintf("tf_description_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMEnDomainDataSourceConfigBasic(instanceName, domainName, description),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_en_domain.en_domain_data_1", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_en_domain.en_domain_data_1", "instance_guid"),
					resource.TestCheckResourceAttrSet("data.ibm_en_domain.en_domain_data_1", "domain_id"),
					resource.TestCheckResourceAttr("data.ibm_en_domain.en_domain_data_1", "domain", domainName),
					resource.TestCheckResourceAttr("data.ibm_en_domain.en_domain_data_1", "description", description),
					resource.TestCheckResourceAttrSet("data.ibm_en_domain.en_domain_data_1", "dkim_verification"),
					resource.TestCheckResourceAttrSet("data.ibm_en_domain.en_domain_data_1", "spf_verification"),
					resource.TestCheckResourceAttrSet("data.ibm_en_domain.en_domain_data_1", "en_auth_verification"),
				),
			},
		},
	})
}

func testAccCheckIBMEnDomainDataSourceConfigBasic(instanceName, domain, description string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "en_domain_datasource_instance" {
		name     = "%s"
		location = "us-south"
		plan     = "standard"
		service  = "event-notifications"
	}

	resource "ibm_en_domain" "en_domain_resource_1" {
		instance_guid = ibm_resource_instance.en_domain_datasource_instance.guid
		domain        = "%s"
		description   = "%s"
	}

	data "ibm_en_domain" "en_domain_data_1" {
		instance_guid = ibm_resource_instance.en_domain_datasource_instance.guid
		domain_id     = ibm_en_domain.en_domain_resource_1.domain_id
	}
	`, instanceName, domain, description)
}
