// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration_test

import (
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

const propertyResource = "ibm_app_config_property.test"

func TestAccIbmAppConfigPropertyBasic(t *testing.T) {
	propertyID := fmt.Sprintf("tf_property_%d", acctest.RandIntRange(10, 1000))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { PreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: CheckDestroy("ibm_app_config_property", getProperty),
		Steps: []resource.TestStep{
			{
				Config: testAccPropertyConfig(propertyID, "Timeout", "30", "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					CheckExists(propertyResource, getProperty),
					resource.TestCheckResourceAttrSet(propertyResource, "id"),
					resource.TestCheckResourceAttrSet(propertyResource, "href"),
					resource.TestCheckResourceAttrSet(propertyResource, "created_time"),
					resource.TestCheckResourceAttr(propertyResource, "property_id", propertyID),
					resource.TestCheckResourceAttr(propertyResource, "type", "NUMERIC"),
					resource.TestCheckResourceAttr(propertyResource, "name", "Timeout"),
					resource.TestCheckResourceAttr(propertyResource, "value", "30"),
					resource.TestCheckResourceAttr(propertyResource, "description", "first"),
				),
			},
			{
				Config: testAccPropertyConfig(propertyID, "Request timeout", "60", "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(propertyResource, "name", "Request timeout"),
					resource.TestCheckResourceAttr(propertyResource, "value", "60"),
					resource.TestCheckResourceAttr(propertyResource, "description", "second"),
				),
			},
			{
				ResourceName:      propertyResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccPropertyConfig(propertyID, name, value, description string) string {
	return EnvironmentConfig() + fmt.Sprintf(`
		resource "ibm_app_config_property" "test" {
			guid           = local.guid
			environment_id = ibm_app_config_environment.test.environment_id
			property_id    = "%s"
			name           = "%s"
			type           = "NUMERIC"
			value          = "%s"
			description    = "%s"
			tags           = "test"
		}`, propertyID, name, value, description)
}

// getProperty fetches the resource, to check that it exists.
func getProperty(c *appconfigurationv1.AppConfigurationV1, ids []string) (*core.DetailedResponse, error) {
	_, response, err := c.GetProperty(c.NewGetPropertyOptions(ids[0], ids[1]))
	return response, err
}

func TestAccIbmAppConfigPropertyDataSourceBasic(t *testing.T) {
	propertyID := fmt.Sprintf("tf_property_%d", acctest.RandIntRange(10, 1000))
	const data = "data.ibm_app_config_property.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { PreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: CheckDestroy("ibm_app_config_property", getProperty),
		Steps: []resource.TestStep{
			{
				Config: testAccPropertyConfig(propertyID, "Timeout", "30", "first") + `
					data "ibm_app_config_property" "test" {
						guid           = ibm_app_config_property.test.guid
						environment_id = ibm_app_config_property.test.environment_id
						property_id    = ibm_app_config_property.test.property_id
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(data, "id"),
					resource.TestCheckResourceAttrSet(data, "href"),
					resource.TestCheckResourceAttr(data, "name", "Timeout"),
					resource.TestCheckResourceAttr(data, "type", "NUMERIC"),
					resource.TestCheckResourceAttr(data, "value", "30"),
				),
			},
		},
	})
}

func TestAccIbmAppConfigPropertiesDataSourceBasic(t *testing.T) {
	// A unique name keeps the search from matching items that are already in the instance.
	name := fmt.Sprintf("Timeout %d", acctest.RandIntRange(10, 100000))
	propertyID := fmt.Sprintf("tf_property_%d", acctest.RandIntRange(10, 1000))
	const data = "data.ibm_app_config_properties.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { PreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: CheckDestroy("ibm_app_config_property", getProperty),
		Steps: []resource.TestStep{
			{
				Config: testAccPropertyConfig(propertyID, name, "30", "first") + `
					data "ibm_app_config_properties" "test" {
						guid           = ibm_app_config_property.test.guid
						environment_id = ibm_app_config_property.test.environment_id
						search         = ibm_app_config_property.test.name
						expand         = true
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(data, "id"),
					resource.TestCheckResourceAttrSet(data, "total_count"),
					resource.TestCheckResourceAttr(data, "properties.#", "1"),
					resource.TestCheckResourceAttr(data, "properties.0.property_id", propertyID),
					resource.TestCheckResourceAttr(data, "properties.0.type", "NUMERIC"),
				),
			},
		},
	})
}
