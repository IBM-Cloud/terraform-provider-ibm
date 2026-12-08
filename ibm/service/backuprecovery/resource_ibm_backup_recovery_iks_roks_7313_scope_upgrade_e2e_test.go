// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

// Live tests for the 7.3.13 IKS/ROKS cluster scoped resource inclusion policy and the Kubernetes
// component upgrade approval, run against a source and namespace that are already registered.
//
// Required env vars (skipped when missing): the BRS_* variables used by the end-to-end test, plus
//
//	BRS_E2E_SOURCE_ID    registered Kubernetes source id
//	BRS_E2E_OBJECT_ID    BRS object id of a namespace under that source
type scopeUpgradeEnv struct {
	*e2eConfig
	sourceID, objectID string
}

func newScopeUpgradeEnv(t *testing.T) *scopeUpgradeEnv {
	cfg := newE2EConfig(t)
	e := &scopeUpgradeEnv{e2eConfig: cfg, sourceID: os.Getenv("BRS_E2E_SOURCE_ID"), objectID: os.Getenv("BRS_E2E_OBJECT_ID")}
	if e.sourceID == "" || e.objectID == "" {
		t.Skip("set BRS_E2E_SOURCE_ID and BRS_E2E_OBJECT_ID to run")
	}
	return e
}

func (e *scopeUpgradeEnv) common() string {
	return fmt.Sprintf(`
		x_ibm_tenant_id = "%s"
		instance_id     = "%s"
		region          = "%s"
		service_name    = "%s"
		endpoint_type   = "public"`, e.tenantID, e.instanceID, e.region, e.serviceName)
}

// groupHCL renders a policy plus a Kubernetes protection group with the given kubernetes_params body.
func (e *scopeUpgradeEnv) groupHCL(name, params string) string {
	return fmt.Sprintf(`
	resource "ibm_backup_recovery_protection_policy" "scope" {
		%[1]s
		name = "%[2]s-policy"
		backup_policy {
			regular {
				incremental {
					schedule {
						unit = "Days"
						day_schedule {
							frequency = 1
						}
					}
				}
				retention {
					duration = 1
					unit     = "Weeks"
				}
				primary_backup_target {
					use_default_backup_target = true
				}
			}
		}
		retry_options {
			retries             = 3
			retry_interval_mins = 5
		}
	}

	resource "ibm_backup_recovery_protection_group" "scope" {
		%[1]s
		policy_id   = ibm_backup_recovery_protection_policy.scope.policy_id
		name        = "%[2]s"
		environment = "kKubernetes"
		priority    = "kMedium"
		qos_policy  = "kBackupHDD"
		kubernetes_params {
			%[3]s
			objects {
				id = %[4]s
			}
		}
	}
	`, e.common(), name, params, e.objectID)
}

func TestAccIbmBackupRecoveryIksRoks7313ClusterScopedInclusionPolicy(t *testing.T) {
	e := newScopeUpgradeEnv(t)
	rep := &e2eReport{t: t}
	t.Cleanup(rep.print)

	name := "tf-iks-scope-" + acctest.RandString(5)
	res := "ibm_backup_recovery_protection_group.scope"
	attr := "kubernetes_params.0.cluster_scoped_resource_inclusion_policy"

	step := func(label, params string, checks ...resource.TestCheckFunc) resource.TestStep {
		return resource.TestStep{
			Config: e.groupHCL(name, params),
			Check: resource.ComposeAggregateTestCheckFunc(append(checks, func(*terraform.State) error {
				rep.ok(label)
				return nil
			})...),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			step("create group with kIncludeAll", `cluster_scoped_resource_inclusion_policy = "kIncludeAll"`,
				resource.TestCheckResourceAttr(res, attr, "kIncludeAll")),
			step("update in place to kExcludeAll", `cluster_scoped_resource_inclusion_policy = "kExcludeAll"`,
				resource.TestCheckResourceAttr(res, attr, "kExcludeAll")),
			step("update in place to kGranularSelection with include_params (storageclasses)", `
			cluster_scoped_resource_inclusion_policy = "kGranularSelection"
			include_params {
				selected_resources {
					name              = "storageclasses"
					api_group         = "storage.k8s.io"
					is_cluster_scoped = true
				}
			}`,
				resource.TestCheckResourceAttr(res, attr, "kGranularSelection"),
				resource.TestCheckResourceAttr(res, "kubernetes_params.0.include_params.0.selected_resources.0.name", "storageclasses"),
				resource.TestCheckResourceAttr(res, "kubernetes_params.0.include_params.0.selected_resources.0.api_group", "storage.k8s.io")),
			step("update in place to kDependentOnly", `cluster_scoped_resource_inclusion_policy = "kDependentOnly"`,
				resource.TestCheckResourceAttr(res, attr, "kDependentOnly")),
		},
	})
}

func TestAccIbmBackupRecoveryIksRoks7313ComponentUpgradeApprove(t *testing.T) {
	e := newScopeUpgradeEnv(t)
	rep := &e2eReport{t: t}
	t.Cleanup(rep.print)

	cfg := fmt.Sprintf(`
	resource "ibm_backup_recovery_kubernetes_component_upgrade_action" "approve" {
		%s
		source_id = %s
		action    = "Approve"
	}
	`, e.common(), e.sourceID)

	if os.Getenv("BRS_UPGRADE_PENDING") == "true" {
		// A component is waiting in kUpgradeAvailable: the approval must succeed.
		resource.Test(t, resource.TestCase{
			PreCheck:  func() { acc.TestAccPreCheck(t) },
			Providers: acc.TestAccProviders,
			Steps: []resource.TestStep{{
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("ibm_backup_recovery_kubernetes_component_upgrade_action.approve", "message"),
					func(*terraform.State) error {
						rep.ok("approve accepted for source " + e.sourceID)
						return nil
					}),
			}},
		})
		return
	}

	// Nothing is pending, so BRS must reject the request. This proves that the provider reaches
	// POST /data-protect/sources/kubernetes/{sourceId}/component-upgrades/actions with a valid
	// {"action":"Approve"} body and surfaces the API error.
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{{
			Config:      cfg,
			ExpectError: regexp.MustCompile(`No upgrade information\s+available`),
		}},
	})
	rep.ok("approve with no pending upgrade is rejected by BRS: No upgrade information available")
}
