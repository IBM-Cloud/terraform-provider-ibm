// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kubernetes_test

import (
	"fmt"
	"regexp"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// You need to set up env vars:
// export IBM_CLUSTER_ID
// export IBM_CLUSTER_VPC_RESOURCE_GROUP_ID
// export IBMCLOUD_API_KEY
// export IC_API_KEY
// These tests use an existing VPC cluster.

// TestAccIBMContainerVPCWorkerUpdateDryRun lists the outdated workers in zone order and changes nothing.
func TestAccIBMContainerVPCWorkerUpdateDryRun(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acc.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acc.TestAccProtoV6ProviderFactories(),
		ExternalProviders:        workerUpdateExternalProviders(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMContainerVpcWorkerUpdateConfig(acc.IksClusterID, acc.IksClusterResourceGroupID, `
        order       = "zone"
        parallelism = 2
        max_workers = 3
        dry_run     = true`),
			},
		},
	})
}

// TestAccIBMContainerVPCWorkerUpdateOneWorker replaces at most one outdated worker. Run it on a
// cluster whose master was updated and whose workers are outdated, otherwise nothing is replaced.
func TestAccIBMContainerVPCWorkerUpdateOneWorker(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acc.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acc.TestAccProtoV6ProviderFactories(),
		ExternalProviders:        workerUpdateExternalProviders(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMContainerVpcWorkerUpdateConfig(acc.IksClusterID, acc.IksClusterResourceGroupID, `
        max_workers          = 1
        stabilization_period = "30s"
        timeout_per_worker   = "1h"`),
				Check: testAccCheckIBMContainerVpcWorkerState(acc.IksClusterID, "normal", "deployed"),
			},
		},
	})
}

func TestAccIBMContainerVPCWorkerUpdateInvalidConfig(t *testing.T) {
	cases := []struct {
		args string
		err  string
	}{
		{`order = "random"`, `value must be one of`},
		{`parallelism = 0`, `value must be at least 1`},
		{`max_workers = 0`, `value must be at least 1`},
		{`timeout_per_worker = "10abc"`, `Invalid Timeout Format`},
		{`wait_for_pdbs = true`, `Missing kube_config_path`},
		{`drain = "eviction"`, `Missing kube_config_path`},
		{"order = \"api\"\n        parallelism = 2", `Invalid parallelism`},
	}
	for _, c := range cases {
		c := c
		t.Run(c.err, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acc.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: acc.TestAccProtoV6ProviderFactories(),
				ExternalProviders:        workerUpdateExternalProviders(),
				Steps: []resource.TestStep{
					{
						Config:      testAccCheckIBMContainerVpcWorkerUpdateConfig(acc.IksClusterID, acc.IksClusterResourceGroupID, c.args),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(c.err),
					},
				},
			})
		})
	}
}

func workerUpdateExternalProviders() map[string]resource.ExternalProvider {
	return map[string]resource.ExternalProvider{
		"null": {
			Source:            "hashicorp/null",
			VersionConstraint: ">= 3.0.0",
		},
	}
}

func testAccCheckIBMContainerVpcWorkerUpdateConfig(clusterName, resourceGroupID, extra string) string {
	return fmt.Sprintf(`
action "ibm_container_vpc_worker_update" "rollout" {
    config {
        cluster_name_id   = %q
        resource_group_id = %q
        %s
    }
}

resource "null_resource" "trigger_update" {
    provisioner "local-exec" {
        command = "echo 'Triggering worker update now...'"
    }

    lifecycle {
        action_trigger {
            events  = [after_create]
            actions = [action.ibm_container_vpc_worker_update.rollout]
        }
    }
}
`, clusterName, resourceGroupID, extra)
}
