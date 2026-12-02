// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification_test

import (
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	en "github.com/IBM/event-notifications-go-admin-sdk/eventnotificationsv1"
)

func TestAccIBMEnDomainAllArgs(t *testing.T) {
	var config en.DomainResponse
	domainName := fmt.Sprintf("tf-domain-%d.example.com", acctest.RandIntRange(100, 1000))
	instanceName := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))
	description := fmt.Sprintf("tf_description_%d", acctest.RandIntRange(10, 100))
	newDescription := fmt.Sprintf("tf_description_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMEnDomainDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMEnDomainConfig(instanceName, domainName, description),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIBMEnDomainExists("ibm_en_domain.en_domain_resource_1", config),
					resource.TestCheckResourceAttr("ibm_en_domain.en_domain_resource_1", "domain", domainName),
					resource.TestCheckResourceAttr("ibm_en_domain.en_domain_resource_1", "description", description),
					resource.TestCheckResourceAttrSet("ibm_en_domain.en_domain_resource_1", "domain_id"),
					resource.TestCheckResourceAttrSet("ibm_en_domain.en_domain_resource_1", "dkim_verification"),
					resource.TestCheckResourceAttrSet("ibm_en_domain.en_domain_resource_1", "spf_verification"),
					resource.TestCheckResourceAttrSet("ibm_en_domain.en_domain_resource_1", "en_auth_verification"),
				),
			},
			{
				Config: testAccCheckIBMEnDomainConfig(instanceName, domainName, newDescription),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_en_domain.en_domain_resource_1", "domain", domainName),
					resource.TestCheckResourceAttr("ibm_en_domain.en_domain_resource_1", "description", newDescription),
				),
			},
			{
				ResourceName:      "ibm_en_domain.en_domain_resource_1",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckIBMEnDomainConfig(instanceName, domain, description string) string {
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "en_domain_resource" {
		name     = "%s"
		location = "us-south"
		plan     = "standard"
		service  = "event-notifications"
	}

	resource "ibm_en_domain" "en_domain_resource_1" {
		instance_guid = ibm_resource_instance.en_domain_resource.guid
		domain        = "%s"
		description   = "%s"
	}
	`, instanceName, domain, description)
}

func testAccCheckIBMEnDomainExists(n string, obj en.DomainResponse) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		enClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).EventNotificationsApiV1()
		if err != nil {
			return err
		}

		options := &en.GetDomainOptions{}

		parts, err := flex.SepIdParts(rs.Primary.ID, "/")
		if err != nil {
			return err
		}

		options.SetInstanceID(parts[0])
		options.SetID(parts[1])

		result, _, err := enClient.GetDomain(options)
		if err != nil {
			return err
		}

		obj = *result
		return nil
	}
}

func testAccCheckIBMEnDomainDestroy(s *terraform.State) error {
	enClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_en_domain" {
			continue
		}

		options := &en.GetDomainOptions{}

		parts, err := flex.SepIdParts(rs.Primary.ID, "/")
		if err != nil {
			return err
		}

		options.SetInstanceID(parts[0])
		options.SetID(parts[1])

		_, response, err := enClient.GetDomain(options)
		if err == nil {
			return fmt.Errorf("en_domain still exists: %s", rs.Primary.ID)
		} else if response != nil && response.StatusCode != 404 {
			return fmt.Errorf("[ERROR] Error checking for en_domain (%s) has been destroyed: %s", rs.Primary.ID, err)
		}
	}

	return nil
}
