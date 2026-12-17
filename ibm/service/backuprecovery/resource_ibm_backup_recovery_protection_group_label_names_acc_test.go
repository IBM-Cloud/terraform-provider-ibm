// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
)

const (
	labelIncludeName = "brs-test:include"
	labelExcludeName = "brs-test:exclude"
	labelsResource   = "ibm_backup_recovery_protection_group.label_names"
)

// labelsEnv holds the settings for the Kubernetes label tests. They come from the environment so no
// tenant, source or credential is committed.
type labelsEnv struct {
	tenantID, policyID, instanceID, region, serviceName string
	sourceID                                            int64
}

func labelsEnvFromOS(t *testing.T) labelsEnv {
	t.Helper()
	e := labelsEnv{
		tenantID:    os.Getenv("BRS_TEST_TENANT_ID"),
		policyID:    os.Getenv("BRS_TEST_POLICY_ID"),
		instanceID:  os.Getenv("BRS_TEST_INSTANCE_ID"),
		region:      os.Getenv("BRS_TEST_REGION"),
		serviceName: os.Getenv("BRS_TEST_SERVICE_NAME"),
	}
	var missing []string
	for k, v := range map[string]string{"BRS_TEST_TENANT_ID": e.tenantID, "BRS_TEST_POLICY_ID": e.policyID,
		"BRS_TEST_INSTANCE_ID": e.instanceID, "BRS_TEST_REGION": e.region, "IC_API_KEY": os.Getenv("IC_API_KEY")} {
		if v == "" {
			missing = append(missing, k)
		}
	}
	if _, err := fmt.Sscan(os.Getenv("BRS_TEST_SOURCE_ID"), &e.sourceID); err != nil || e.sourceID == 0 {
		missing = append(missing, "BRS_TEST_SOURCE_ID")
	}
	if len(missing) > 0 {
		t.Skipf("set %s to run the Kubernetes label tests", strings.Join(missing, ", "))
	}
	return e
}

func (e labelsEnv) client(t *testing.T) *backuprecoveryv1.BackupRecoveryV1 {
	t.Helper()
	service := e.serviceName
	if service == "" {
		service = "backup-recovery"
	}
	c, err := backuprecoveryv1.NewBackupRecoveryV1(&backuprecoveryv1.BackupRecoveryV1Options{
		URL:           fmt.Sprintf("https://%s.%s.%s.cloud.ibm.com/v2", e.instanceID, e.region, service),
		Authenticator: &core.IamAuthenticator{ApiKey: os.Getenv("IC_API_KEY")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// sourceLabelIDs returns label name -> id as reported by the source tree.
func (e labelsEnv) sourceLabelIDs(t *testing.T) map[string]int64 {
	t.Helper()
	opts := (&backuprecoveryv1.ListProtectionSourcesOptions{}).SetXIBMTenantID(e.tenantID).SetID(e.sourceID).SetEnvironments([]string{"kKubernetes"})
	nodes, _, err := e.client(t).ListProtectionSources(opts)
	if err != nil {
		t.Fatalf("list protection sources: %v", err)
	}
	ids := map[string]int64{}
	var walk func([]backuprecoveryv1.ProtectionSourceNodes)
	walk = func(list []backuprecoveryv1.ProtectionSourceNodes) {
		for _, n := range list {
			if n.ProtectionSource != nil && n.ProtectionSource.KubernetesProtectionSource != nil {
				for _, l := range n.ProtectionSource.KubernetesProtectionSource.LabelAttributes {
					if l.Name != nil && l.ID != nil {
						ids[*l.Name] = *l.ID
					}
				}
			}
			walk(n.Nodes)
		}
	}
	walk(nodes)
	return ids
}

func (e labelsEnv) config(name, kubernetesParams string) string {
	return fmt.Sprintf(`
resource "ibm_backup_recovery_protection_group" "label_names" {
  instance_id     = %q
  region          = %q
  service_name    = %q
  x_ibm_tenant_id = %q
  policy_id       = %q
  name            = %q
  environment     = "kKubernetes"
  priority        = "kMedium"
  qos_policy      = "kBackupHDD"
  is_paused       = true
  kubernetes_params {
    source_id = %d
%s
  }
}`, e.instanceID, e.region, e.serviceNameOrDefault(), e.tenantID, e.policyID, name, e.sourceID, kubernetesParams)
}

func (e labelsEnv) serviceNameOrDefault() string {
	if e.serviceName == "" {
		return "backup-recovery"
	}
	return e.serviceName
}

// checkAPIKubernetesLabelIDs reads the group back from the API and compares the stored ids.
func (e labelsEnv) checkAPIKubernetesLabelIDs(t *testing.T, wantInclude, wantExclude [][]int64) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[labelsResource]
		if !ok {
			return fmt.Errorf("%s not in state", labelsResource)
		}
		opts := (&backuprecoveryv1.GetProtectionGroupByIdOptions{}).SetID(rs.Primary.Attributes["group_id"]).SetXIBMTenantID(e.tenantID)
		pg, _, err := e.client(t).GetProtectionGroupByID(opts)
		if err != nil {
			return err
		}
		if pg.KubernetesParams == nil {
			return fmt.Errorf("API returned no kubernetes_params")
		}
		if !reflect.DeepEqual(pg.KubernetesParams.LabelIds, wantInclude) {
			return fmt.Errorf("API labelIds = %v, source tree says %v", pg.KubernetesParams.LabelIds, wantInclude)
		}
		if !reflect.DeepEqual(pg.KubernetesParams.ExcludeLabelIds, wantExclude) {
			return fmt.Errorf("API excludeLabelIds = %v, source tree says %v", pg.KubernetesParams.ExcludeLabelIds, wantExclude)
		}
		return nil
	}
}

func (e labelsEnv) checkDestroy(t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "ibm_backup_recovery_protection_group" {
				continue
			}
			opts := (&backuprecoveryv1.GetProtectionGroupByIdOptions{}).SetID(rs.Primary.Attributes["group_id"]).SetXIBMTenantID(e.tenantID)
			pg, resp, err := e.client(t).GetProtectionGroupByID(opts)
			if err == nil {
				if pg.Name != nil && strings.Contains(*pg.Name, "_DELETED_") {
					continue
				}
				return fmt.Errorf("protection group %s still exists", rs.Primary.ID)
			}
			if resp == nil || resp.StatusCode != 404 {
				return fmt.Errorf("checking protection group %s: %v", rs.Primary.ID, err)
			}
		}
		return nil
	}
}

// TestAccIbmBackupRecoveryProtectionGroupKubernetesLabels creates a group from label names, checks that
// the API stores the ids the source tree reports for those names and that a second plan is empty, then
// updates the group to use label ids directly and back to names.
//
// Required environment: IC_API_KEY, BRS_TEST_TENANT_ID, BRS_TEST_POLICY_ID, BRS_TEST_SOURCE_ID,
// BRS_TEST_INSTANCE_ID, BRS_TEST_REGION and optionally BRS_TEST_SERVICE_NAME. The source must carry the
// labels brs-test:include and brs-test:exclude.
func TestAccIbmBackupRecoveryProtectionGroupKubernetesLabels(t *testing.T) {
	e := labelsEnvFromOS(t)
	tree := e.sourceLabelIDs(t)
	includeID, okInc := tree[labelIncludeName]
	excludeID, okExc := tree[labelExcludeName]
	if !okInc || !okExc {
		t.Skipf("source %d does not carry %s and %s (found %v)", e.sourceID, labelIncludeName, labelExcludeName, tree)
	}
	include, exclude := [][]int64{{includeID}}, [][]int64{{excludeID}}
	name := fmt.Sprintf("tf-label-names-%d", acctest.RandIntRange(1000, 9999))

	byNames := e.config(name, fmt.Sprintf(`
    label_names {
      names = [%q]
    }
    exclude_label_names {
      names = [%q]
    }`, labelIncludeName, labelExcludeName))
	byIDs := e.config(name, fmt.Sprintf(`
    label_ids         = [[%d]]
    exclude_label_ids = [[%d]]`, includeID, excludeID))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: e.checkDestroy(t),
		Steps: []resource.TestStep{
			{
				// create from names; the harness also asserts the plan after apply is empty
				Config: byNames,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(labelsResource, "kubernetes_params.0.label_names.0.names.0", labelIncludeName),
					resource.TestCheckResourceAttr(labelsResource, "kubernetes_params.0.exclude_label_names.0.names.0", labelExcludeName),
					resource.TestCheckNoResourceAttr(labelsResource, "kubernetes_params.0.label_ids.0.0"),
					e.checkAPIKubernetesLabelIDs(t, include, exclude),
				),
			},
			{
				// second plan with the same config must be empty
				Config:   byNames,
				PlanOnly: true,
			},
			{
				// update to ids
				Config: byIDs,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(labelsResource, "kubernetes_params.0.label_ids.0.0", fmt.Sprint(includeID)),
					resource.TestCheckResourceAttr(labelsResource, "kubernetes_params.0.exclude_label_ids.0.0", fmt.Sprint(excludeID)),
					e.checkAPIKubernetesLabelIDs(t, include, exclude),
				),
			},
			{
				Config:   byIDs,
				PlanOnly: true,
			},
			{
				// and back to names
				Config: byNames,
				Check:  e.checkAPIKubernetesLabelIDs(t, include, exclude),
			},
		},
	})
}

// TestAccIbmBackupRecoveryProtectionGroupKubernetesLabelNamesUnknown checks that unknown names fail before
// the request is sent and that the error lists every missing name.
func TestAccIbmBackupRecoveryProtectionGroupKubernetesLabelNamesUnknown(t *testing.T) {
	e := labelsEnvFromOS(t)
	cfg := e.config(fmt.Sprintf("tf-label-missing-%d", acctest.RandIntRange(1000, 9999)), `
    label_names {
      names = ["tf-missing:one", "tf-missing:two"]
    }`)
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{{
			Config:      cfg,
			ExpectError: regexp.MustCompile(`(?s)tf-missing:one.*tf-missing:two`),
		}},
	})
}
