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

const environmentResource = "ibm_app_config_environment.test"

func TestAccIbmAppConfigEnvironmentBasic(t *testing.T) {
	environmentID := fmt.Sprintf("tf_env_%d", acctest.RandIntRange(10, 1000))
	name1 := fmt.Sprintf("Development %d", acctest.RandIntRange(10, 100000))
	name2 := fmt.Sprintf("Testing %d", acctest.RandIntRange(10, 100000))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { PreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: CheckDestroy("ibm_app_config_environment", getEnvironment),
		Steps: []resource.TestStep{
			{
				Config: testAccEnvironmentConfig(environmentID, name1, "#e2a222", "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					CheckExists(environmentResource, getEnvironment),
					resource.TestCheckResourceAttrSet(environmentResource, "id"),
					resource.TestCheckResourceAttrSet(environmentResource, "href"),
					resource.TestCheckResourceAttrSet(environmentResource, "created_time"),
					resource.TestCheckResourceAttrSet(environmentResource, "updated_time"),
					resource.TestCheckResourceAttr(environmentResource, "environment_id", environmentID),
					resource.TestCheckResourceAttr(environmentResource, "name", name1),
					resource.TestCheckResourceAttr(environmentResource, "color_code", "#e2a222"),
					resource.TestCheckResourceAttr(environmentResource, "description", "first"),
				),
			},
			{
				Config: testAccEnvironmentConfig(environmentID, name2, "#431133", "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(environmentResource, "name", name2),
					resource.TestCheckResourceAttr(environmentResource, "color_code", "#431133"),
					resource.TestCheckResourceAttr(environmentResource, "description", "second"),
				),
			},
			{
				ResourceName:      environmentResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccEnvironmentConfig(environmentID, name, colorCode, description string) string {
	return GUIDConfig() + fmt.Sprintf(`
		resource "ibm_app_config_environment" "test" {
			guid           = local.guid
			environment_id = "%s"
			name           = "%s"
			color_code     = "%s"
			description    = "%s"
			tags           = "version v1"
		}`, environmentID, name, colorCode, description)
}

// getEnvironment fetches the resource, to check that it exists.
func getEnvironment(c *appconfigurationv1.AppConfigurationV1, ids []string) (*core.DetailedResponse, error) {
	_, response, err := c.GetEnvironment(c.NewGetEnvironmentOptions(ids[0]))
	return response, err
}

func TestAccIbmAppConfigEnvironmentDataSourceBasic(t *testing.T) {
	environmentID := fmt.Sprintf("tf_env_%d", acctest.RandIntRange(10, 1000))
	const data = "data.ibm_app_config_environment.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { PreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: CheckDestroy("ibm_app_config_environment", getEnvironment),
		Steps: []resource.TestStep{
			{
				Config: testAccEnvironmentConfig(environmentID, "Development", "#e2a222", "first") + `
					data "ibm_app_config_environment" "test" {
						guid           = ibm_app_config_environment.test.guid
						environment_id = ibm_app_config_environment.test.environment_id
						expand         = true
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(data, "id"),
					resource.TestCheckResourceAttrSet(data, "href"),
					resource.TestCheckResourceAttrSet(data, "created_time"),
					resource.TestCheckResourceAttrSet(data, "updated_time"),
					resource.TestCheckResourceAttr(data, "name", "Development"),
					resource.TestCheckResourceAttr(data, "color_code", "#e2a222"),
					resource.TestCheckResourceAttr(data, "description", "first"),
					resource.TestCheckResourceAttr(data, "tags", "version v1"),
				),
			},
		},
	})
}

func TestAccIbmAppConfigEnvironmentsDataSourceBasic(t *testing.T) {
	// A unique name keeps the search from matching items that are already in the instance.
	name := fmt.Sprintf("Development %d", acctest.RandIntRange(10, 100000))
	environmentID := fmt.Sprintf("tf_env_%d", acctest.RandIntRange(10, 1000))
	const data = "data.ibm_app_config_environments.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { PreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: CheckDestroy("ibm_app_config_environment", getEnvironment),
		Steps: []resource.TestStep{
			{
				Config: testAccEnvironmentConfig(environmentID, name, "#e2a222", "first") + `
					data "ibm_app_config_environments" "test" {
						guid   = ibm_app_config_environment.test.guid
						search = ibm_app_config_environment.test.name
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(data, "id"),
					resource.TestCheckResourceAttrSet(data, "total_count"),
					resource.TestCheckResourceAttr(data, "environments.#", "1"),
					resource.TestCheckResourceAttr(data, "environments.0.environment_id", environmentID),
					resource.TestCheckResourceAttr(data, "environments.0.name", name),
				),
			},
		},
	})
}
