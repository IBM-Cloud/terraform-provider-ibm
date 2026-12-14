// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

/*
 * IBM OpenAPI Terraform Generator Version: 3.94.0-fa797aec-20240814-142622
 */

package backuprecovery_test

import (
	"fmt"
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/backuprecovery"
)

func TestAccIbmBackupRecoveryProtectionSourcesDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBackupRecoveryProtectionSourcesDataSourceConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_backup_recovery_protection_sources.backup_recovery_protection_sources_instance", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_backup_recovery_protection_sources.backup_recovery_protection_sources_instance", "x_ibm_tenant_id"),
				),
			},
		},
	})
}

// Reads Kubernetes sources without num_levels. On a cluster with namespaces and
// workloads the API returns more levels than the schema models; the read must
// succeed and expose the first three levels.
func TestAccIbmBackupRecoveryProtectionSourcesDataSourceKubernetesDeepTree(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBackupRecoveryProtectionSourcesDataSourceConfigKubernetes(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_backup_recovery_protection_sources.k8s", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_backup_recovery_protection_sources.k8s", "protection_sources.#"),
				),
			},
		},
	})
}

func testAccCheckIbmBackupRecoveryProtectionSourcesDataSourceConfigKubernetes() string {
	return fmt.Sprintf(`
	data "ibm_backup_recovery_protection_sources" "k8s" {
		x_ibm_tenant_id = "%s"
		environment     = "kKubernetes"
	}
	`, tenantId)
}

func TestDataSourceIbmBackupRecoveryProtectionSourcesSourcesIDArgumentInSchema(t *testing.T) {
	ds := backuprecovery.DataSourceIbmBackupRecoveryProtectionSources()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"backup_recovery_protection_sources_id": 344,
	})
	v, ok := d.GetOk("backup_recovery_protection_sources_id")
	assert.True(t, ok)
	assert.Equal(t, 344, v)
}

func protectionSourcesTestNode(id int64, children ...backuprecoveryv1.ProtectionSourceNodes) backuprecoveryv1.ProtectionSourceNodes {
	return backuprecoveryv1.ProtectionSourceNodes{
		LogicalSize: core.Int64Ptr(id),
		ProtectionSource: &backuprecoveryv1.ProtectionSourceNode{
			ID:   core.Int64Ptr(id),
			Name: core.StringPtr(fmt.Sprintf("node-%d", id)),
		},
		Nodes: children,
	}
}

func flattenProtectionSourcesForTest(t *testing.T, roots ...backuprecoveryv1.ProtectionSourceNodes) []map[string]interface{} {
	out := []map[string]interface{}{}
	for i := range roots {
		m, err := backuprecovery.DataSourceIbmBackupRecoveryProtectionSourcesProtectionSourceNodesToMap(&roots[i])
		assert.Nil(t, err)
		out = append(out, m)
	}
	return out
}

func TestDataSourceIbmBackupRecoveryProtectionSourcesPruneToSchemaDeepTree(t *testing.T) {
	// cluster -> namespace -> workload -> pod -> container: five levels.
	root := protectionSourcesTestNode(1,
		protectionSourcesTestNode(2,
			protectionSourcesTestNode(3,
				protectionSourcesTestNode(4,
					protectionSourcesTestNode(5)))))
	flattened := flattenProtectionSourcesForTest(t, root)

	ds := backuprecovery.DataSourceIbmBackupRecoveryProtectionSources()

	// Without pruning, the deep tree reproduces the reported d.Set failure.
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{})
	assert.NotNil(t, d.Set("protection_sources", flattened))

	pruned, truncated := backuprecovery.DataSourceIbmBackupRecoveryProtectionSourcesPruneToSchema(flattened, ds.Schema["protection_sources"])
	assert.True(t, truncated)

	d = schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{})
	assert.Nil(t, d.Set("protection_sources", pruned))
	assert.Equal(t, "node-1", d.Get("protection_sources.0.protection_source.0.name"))
	assert.Equal(t, "node-4", d.Get("protection_sources.0.nodes.0.nodes.0.nodes.0.protection_source.0.name"))
	assert.Equal(t, 4, d.Get("protection_sources.0.nodes.0.nodes.0.nodes.0.logical_size"))
	_, deeperSet := d.GetOk("protection_sources.0.nodes.0.nodes.0.nodes.0.nodes.0")
	assert.False(t, deeperSet)
	level3 := pruned.([]map[string]interface{})[0]["nodes"].([]map[string]interface{})[0]["nodes"].([]map[string]interface{})[0]["nodes"].([]map[string]interface{})[0]
	assert.NotContains(t, level3, "nodes")
}

func TestDataSourceIbmBackupRecoveryProtectionSourcesPruneToSchemaShallowTree(t *testing.T) {
	root := protectionSourcesTestNode(1, protectionSourcesTestNode(2), protectionSourcesTestNode(3))
	flattened := flattenProtectionSourcesForTest(t, root)
	ds := backuprecovery.DataSourceIbmBackupRecoveryProtectionSources()

	pruned, truncated := backuprecovery.DataSourceIbmBackupRecoveryProtectionSourcesPruneToSchema(flattened, ds.Schema["protection_sources"])
	assert.False(t, truncated)
	assert.Equal(t, flattened, pruned)

	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{})
	assert.Nil(t, d.Set("protection_sources", pruned))
	assert.Equal(t, 2, d.Get("protection_sources.0.nodes.#"))
}

func TestDataSourceIbmBackupRecoveryProtectionSourcesPruneToSchemaEmptyAndNil(t *testing.T) {
	ds := backuprecovery.DataSourceIbmBackupRecoveryProtectionSources()
	pruned, truncated := backuprecovery.DataSourceIbmBackupRecoveryProtectionSourcesPruneToSchema([]map[string]interface{}{}, ds.Schema["protection_sources"])
	assert.False(t, truncated)
	assert.Equal(t, []map[string]interface{}{}, pruned)

	pruned, truncated = backuprecovery.DataSourceIbmBackupRecoveryProtectionSourcesPruneToSchema(nil, ds.Schema["protection_sources"])
	assert.False(t, truncated)
	assert.Nil(t, pruned)
}

func TestDataSourceIbmBackupRecoveryProtectionSourcesApplicationNodesUseOwnField(t *testing.T) {
	model := backuprecoveryv1.ProtectionSourceNodes{
		ApplicationNodes: []backuprecoveryv1.ProtectionSourceNodes{protectionSourcesTestNode(10)},
		Nodes:            []backuprecoveryv1.ProtectionSourceNodes{protectionSourcesTestNode(20), protectionSourcesTestNode(21)},
	}
	m, err := backuprecovery.DataSourceIbmBackupRecoveryProtectionSourcesProtectionSourceNodesToMap(&model)
	assert.Nil(t, err)
	appNodes := m["application_nodes"].([]map[string]interface{})
	assert.Len(t, appNodes, 1)
	assert.Equal(t, 10, appNodes[0]["logical_size"])
}

func testAccCheckIbmBackupRecoveryProtectionSourcesDataSourceConfigBasic() string {
	return fmt.Sprintf(`
	data "ibm_backup_recovery_protection_sources" "backup_recovery_protection_sources_instance"{
		x_ibm_tenant_id = "%s"
		
		backup_recovery_protection_source_nodes_id = 344
		}
	`, tenantId)
}
