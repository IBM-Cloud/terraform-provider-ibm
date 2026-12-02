// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccIbmBackupRecoveryKubernetesComponentUpgradeActionBasic(t *testing.T) {
	sourceID := fmt.Sprintf("%d", acctest.RandIntRange(10, 100))
	xIbmTenantID := fmt.Sprintf("tf_x_ibm_tenant_id_%d", acctest.RandIntRange(10, 100))
	action := "Approve"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBackupRecoveryKubernetesComponentUpgradeActionConfigBasic(sourceID, xIbmTenantID, action),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_backup_recovery_kubernetes_component_upgrade_action.backup_recovery_kubernetes_component_upgrade_action_instance", "source_id", sourceID),
					resource.TestCheckResourceAttr("ibm_backup_recovery_kubernetes_component_upgrade_action.backup_recovery_kubernetes_component_upgrade_action_instance", "x_ibm_tenant_id", xIbmTenantID),
					resource.TestCheckResourceAttr("ibm_backup_recovery_kubernetes_component_upgrade_action.backup_recovery_kubernetes_component_upgrade_action_instance", "action", action),
				),
			},
		},
	})
}

func testAccCheckIbmBackupRecoveryKubernetesComponentUpgradeActionConfigBasic(sourceID string, xIbmTenantID string, action string) string {
	return fmt.Sprintf(`
		resource "ibm_backup_recovery_kubernetes_component_upgrade_action" "backup_recovery_kubernetes_component_upgrade_action_instance" {
			source_id = %s
			x_ibm_tenant_id = "%s"
			action = "%s"
		}
	`, sourceID, xIbmTenantID, action)
}
