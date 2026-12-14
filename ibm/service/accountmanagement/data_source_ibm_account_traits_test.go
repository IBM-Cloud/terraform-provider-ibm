// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package accountmanagement_test

import (
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// Read only, so it runs on any account the acceptance tests use.
func TestAccIBMAccountTraitsDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acc.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acc.TestAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `data "ibm_account_traits" "test" {}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_account_traits.test", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_account_traits.test", "account_id"),
					resource.TestCheckResourceAttrPair("data.ibm_account_traits.test", "id", "data.ibm_account_traits.test", "account_id"),
					resource.TestCheckResourceAttrSet("data.ibm_account_traits.test", "fs_ready"),
					resource.TestCheckResourceAttrSet("data.ibm_account_traits.test", "team_directory_enabled"),
				),
			},
		},
	})
}
