// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
)

// Live test for IBM BaaS 7.3.13 recoverClusterScopedResources (granular recovery of cluster scoped resources).
//
// The test follows the workflow required by the release notes:
//
//  1. deploy a namespace with cluster scoped dependencies (ClusterRole, ClusterRoleBinding, PriorityClass)
//  2. back it up with clusterScopedResourceInclusionPolicy = kIncludeAll
//  3. call POST /data-protect/snapshots/{snapshotId}/meta-info and read kubernetesParams.backedUpResources
//  4. recover with ibm_backup_recovery.recover_cluster_scoped_resources, passing entries exactly as returned
//     by meta-info, and verify in the cluster which cluster scoped resources were restored
//
// Before every recovery the three cluster scoped resources are deleted from the cluster, because BRS does not
// overwrite existing resources. Whatever exists afterwards was restored by that recovery.
//
// Required env vars: the BRS_* variables of the end-to-end test plus BRS_E2E_SOURCE_ID (registered source id).
func TestAccIbmBackupRecoveryIksRoks7313RecoverClusterScopedResources(t *testing.T) {
	cfg := newE2EConfig(t)
	sourceID := os.Getenv("BRS_E2E_SOURCE_ID")
	if sourceID == "" {
		t.Skip("set BRS_E2E_SOURCE_ID to run")
	}
	rep := &e2eReport{t: t}
	t.Cleanup(rep.print)

	kc := &e2eKube{t: t, bin: cfg.kubectl, kubeconfig: cfg.kubeconfig}
	cs := newClusterScopedApp(cfg)
	client, err := cs.directClient(cfg)
	if err != nil {
		t.Fatalf("cannot create BRS client: %v", err)
	}

	var recovered []string
	t.Cleanup(func() {
		if cs.groupID != "" {
			opts := &backuprecoveryv1.DeleteProtectionGroupOptions{}
			opts.SetID(cs.groupID)
			opts.SetXIBMTenantID(cfg.tenantID)
			opts.SetDeleteSnapshots(true)
			if _, err := client.DeleteProtectionGroup(opts); err != nil {
				t.Logf("cleanup of protection group %s failed: %v", cs.groupID, err)
			}
		}
		if os.Getenv("BRS_KEEP_APP") == "true" {
			t.Logf("BRS_KEEP_APP=true, leaving namespace %q and cluster scoped resources in the cluster", cs.ns)
			return
		}
		cs.deleteClusterScoped(kc)
		kc.deleteNamespace(cs.ns)
		for _, ns := range recovered {
			kc.deleteNamespace(ns)
		}
	})

	// ---- setup: deploy, back up, meta-info -------------------------------------------------------------------
	rep.run("0a deploy namespace with ClusterRole, ClusterRoleBinding and PriorityClass", func() error { return cs.deploy(kc, cfg) })
	rep.run("0b refresh source and discover namespace", func() error { return cs.discover(client, cfg, sourceID) })
	rep.run("0c backup with kIncludeAll succeeded", func() error { return cs.backup(client, cfg) })
	rep.run("0d meta-info lists backedUpResources with ClusterRole, ClusterRoleBinding, PriorityClass", func() error { return cs.metaInfo(client, cfg) })

	scenarios := []clusterScopedScenario{
		{
			name:    "include_only_clusterroles",
			include: []string{"ClusterRole"},
			want:    map[string]bool{"clusterrole": true, "clusterrolebinding": false, "priorityclass": false},
		},
		{
			name:    "exclude_priorityclasses",
			exclude: []string{"PriorityClass"},
			want:    map[string]bool{"clusterrole": true, "clusterrolebinding": true, "priorityclass": false},
		},
		{
			name: "no_list_recovers_everything",
			want: map[string]bool{"clusterrole": true, "clusterrolebinding": true, "priorityclass": true},
		},
		{
			name:        "include_and_exclude_are_mutually_exclusive",
			include:     []string{"ClusterRole"},
			exclude:     []string{"PriorityClass"},
			expectError: regexp.MustCompile(`(?s)CreateRecoveryWithContext failed`),
		},
		{
			name:        "resource_type_not_in_snapshot_is_rejected",
			bogus:       true,
			expectError: regexp.MustCompile(`(?s)CreateRecoveryWithContext failed`),
		},
	}

	for _, sc := range scenarios {
		sc := sc
		t.Run(sc.name, func(t *testing.T) {
			prefix := fmt.Sprintf("tf-cs-%s-", acctest.RandString(4))
			resName := "ibm_backup_recovery.scope"
			step := resource.TestStep{
				PreConfig: func() { cs.deleteClusterScoped(kc) },
				Config:    cs.recoveryHCL(cfg, sc, prefix),
			}
			if sc.expectError != nil {
				step.ExpectError = sc.expectError
			} else {
				step.Check = resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(resName, "recovery_id"),
					cs.readBackChecks(resName, sc),
					func(s *terraform.State) error {
						recoveryID := s.RootModule().Resources[resName].Primary.Attributes["recovery_id"]
						if err := cfg.waitRecovery(recoveryID); err != nil {
							return fmt.Errorf("recovery %s: %w", recoveryID, err)
						}
						recovered = append(recovered, prefix+cs.ns)
						return cs.verifyRestored(t, kc, sc.want)
					},
				)
			}
			resource.Test(t, resource.TestCase{
				PreCheck:  func() { acc.TestAccPreCheck(t) },
				Providers: acc.TestAccProviders,
				Steps:     []resource.TestStep{step},
			})
			rep.ok(sc.name)
		})
	}
}

// ---------------------------------------------------------------------------------------------------------------

type clusterScopedScenario struct {
	name             string
	include, exclude []string // Kinds taken from the meta-info result
	bogus            bool     // select a resource type that is not part of the snapshot
	want             map[string]bool
	expectError      *regexp.Regexp
}

type clusterScopedApp struct {
	suffix, ns string
	cr, crb    string
	pc         string
	objectID   int64
	groupID    string
	snapshotID string
	backedUp   []backuprecoveryv1.ResourceInfo
}

func newClusterScopedApp(cfg *e2eConfig) *clusterScopedApp {
	s := strings.ToLower(acctest.RandString(5))
	return &clusterScopedApp{
		suffix: s,
		ns:     "tf-cs-e2e-" + s,
		cr:     "tf-cs-cr-" + s,
		crb:    "tf-cs-crb-" + s,
		pc:     "tf-cs-pc-" + s,
	}
}

// directClient builds a BRS client that does not depend on the provider under test, so it can be used before
// resource.Test starts.
func (a *clusterScopedApp) directClient(cfg *e2eConfig) (*backuprecoveryv1.BackupRecoveryV1, error) {
	iam := os.Getenv("IBMCLOUD_IAM_API_ENDPOINT")
	if iam == "" {
		iam = "https://iam.cloud.ibm.com"
	}
	return backuprecoveryv1.NewBackupRecoveryV1(&backuprecoveryv1.BackupRecoveryV1Options{
		URL:           fmt.Sprintf("https://%s.%s.%s.cloud.ibm.com/v2", cfg.instanceID, cfg.region, cfg.serviceName),
		Authenticator: &core.IamAuthenticator{ApiKey: os.Getenv("IC_API_KEY"), URL: iam},
	})
}

func (a *clusterScopedApp) manifest(cfg *e2eConfig) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Namespace
metadata:
  name: %[1]s
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: app
  namespace: %[1]s
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: %[2]s
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  verbs: ["get", "list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: %[3]s
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: %[2]s
subjects:
- kind: ServiceAccount
  name: app
  namespace: %[1]s
---
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: %[4]s
value: 1000
globalDefault: false
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: app
  namespace: %[1]s
spec:
  replicas: 1
  selector:
    matchLabels:
      app: tf-cs
  template:
    metadata:
      labels:
        app: tf-cs
    spec:
      serviceAccountName: app
      priorityClassName: %[4]s
      containers:
      - name: app
        image: %[5]s
        command: ["sh", "-c", "sleep 36000"]
`, a.ns, a.cr, a.crb, a.pc, cfg.image)
}

func (a *clusterScopedApp) deploy(k *e2eKube, cfg *e2eConfig) error {
	if out, err := k.run(a.manifest(cfg), "apply", "-f", "-"); err != nil {
		return fmt.Errorf("deploy failed: %v (%s)", err, out)
	}
	if out, err := k.run("", "-n", a.ns, "rollout", "status", "deployment/app", "--timeout=300s"); err != nil {
		return fmt.Errorf("app not ready: %v (%s)", err, out)
	}
	return nil
}

// deleteClusterScoped removes the cluster scoped resources so that a recovery has to bring them back.
func (a *clusterScopedApp) deleteClusterScoped(k *e2eKube) {
	for _, r := range [][2]string{{"clusterrolebinding", a.crb}, {"clusterrole", a.cr}, {"priorityclass", a.pc}} {
		if out, err := k.run("", "delete", r[0], r[1], "--ignore-not-found", "--wait=true"); err != nil {
			k.t.Logf("deleting %s/%s failed: %v (%s)", r[0], r[1], err, out)
		}
	}
}

func (a *clusterScopedApp) discover(c *backuprecoveryv1.BackupRecoveryV1, cfg *e2eConfig, sourceID string) error {
	var id int64
	if _, err := fmt.Sscanf(sourceID, "%d", &id); err != nil {
		return fmt.Errorf("BRS_E2E_SOURCE_ID %q is not a number", sourceID)
	}
	refresh := &backuprecoveryv1.RefreshProtectionSourceByIdOptions{}
	refresh.SetID(id)
	refresh.SetXIBMTenantID(cfg.tenantID)
	if _, err := c.RefreshProtectionSourceByID(refresh); err != nil {
		return fmt.Errorf("refresh failed: %w", err)
	}
	return e2eWait(15*time.Minute, 20*time.Second, func() (bool, error) {
		opts := &backuprecoveryv1.SearchObjectsOptions{}
		opts.SetXIBMTenantID(cfg.tenantID)
		opts.SetSearchString(a.ns)
		opts.SetEnvironments([]string{"kKubernetes"})
		opts.SetSourceIds([]int64{id})
		resp, _, err := c.SearchObjects(opts)
		if err != nil {
			return false, err
		}
		for _, o := range resp.Objects {
			if o.Name != nil && *o.Name == a.ns && len(o.ObjectProtectionInfos) > 0 && o.ObjectProtectionInfos[0].ObjectID != nil {
				a.objectID = *o.ObjectProtectionInfos[0].ObjectID
				return true, nil
			}
		}
		return false, nil
	})
}

func (a *clusterScopedApp) backup(c *backuprecoveryv1.BackupRecoveryV1, cfg *e2eConfig) error {
	pols := &backuprecoveryv1.GetProtectionPoliciesOptions{}
	pols.SetXIBMTenantID(cfg.tenantID)
	pr, _, err := c.GetProtectionPolicies(pols)
	if err != nil || len(pr.Policies) == 0 || pr.Policies[0].ID == nil {
		return fmt.Errorf("no protection policy available: %v", err)
	}

	create := &backuprecoveryv1.CreateProtectionGroupOptions{}
	create.SetXIBMTenantID(cfg.tenantID)
	create.SetName("tf-cs-e2e-group-" + a.suffix)
	create.SetPolicyID(*pr.Policies[0].ID)
	create.SetEnvironment("kKubernetes")
	create.SetPriority("kMedium")
	create.SetQosPolicy("kBackupHDD")
	create.SetKubernetesParams(&backuprecoveryv1.KubernetesProtectionGroupParams{
		ClusterScopedResourceInclusionPolicy: core.StringPtr("kIncludeAll"),
		Objects:                              []backuprecoveryv1.KubernetesProtectionGroupObjectParams{{ID: core.Int64Ptr(a.objectID)}},
	})
	pg, _, err := c.CreateProtectionGroup(create)
	if err != nil {
		return fmt.Errorf("create protection group: %w", err)
	}
	a.groupID = *pg.ID

	run := &backuprecoveryv1.CreateProtectionGroupRunOptions{}
	run.SetID(a.groupID)
	run.SetXIBMTenantID(cfg.tenantID)
	run.SetRunType("kRegular")
	if _, _, err := c.CreateProtectionGroupRun(run); err != nil {
		return fmt.Errorf("start run: %w", err)
	}

	err = e2eWait(45*time.Minute, 30*time.Second, func() (bool, error) {
		opts := &backuprecoveryv1.GetProtectionGroupRunsOptions{}
		opts.SetID(a.groupID)
		opts.SetXIBMTenantID(cfg.tenantID)
		opts.SetIncludeObjectDetails(false)
		resp, _, err := c.GetProtectionGroupRuns(opts)
		if err != nil || len(resp.Runs) == 0 {
			return false, err
		}
		return e2eRunFinished(resp.Runs[0])
	})
	if err != nil {
		return err
	}

	return e2eWait(10*time.Minute, 15*time.Second, func() (bool, error) {
		opts := &backuprecoveryv1.GetObjectSnapshotsOptions{}
		opts.SetID(a.objectID)
		opts.SetXIBMTenantID(cfg.tenantID)
		opts.SetProtectionGroupIds([]string{a.groupID})
		resp, _, err := c.GetObjectSnapshots(opts)
		if err != nil || len(resp.Snapshots) == 0 || resp.Snapshots[0].ID == nil {
			return false, err
		}
		a.snapshotID = *resp.Snapshots[0].ID
		return true, nil
	})
}

// e2eRunFinished reports whether a protection group run succeeded. Instances that back up directly to a cloud
// vault report the result under archivalInfo, so both localBackupInfo and archivalInfo are evaluated.
func e2eRunFinished(run backuprecoveryv1.ProtectionGroupRun) (bool, error) {
	var statuses []string
	if lb := run.LocalBackupInfo; lb != nil && lb.Status != nil {
		statuses = append(statuses, *lb.Status)
	}
	if ai := run.ArchivalInfo; ai != nil {
		for _, r := range ai.ArchivalTargetResults {
			if r.Status != nil {
				statuses = append(statuses, *r.Status)
			}
		}
	}
	if len(statuses) == 0 {
		return false, nil
	}
	done := true
	for _, s := range statuses {
		switch s {
		case "Succeeded", "SucceededWithWarning":
		case "Failed", "Canceled", "Missed", "Skipped":
			return false, fmt.Errorf("backup run ended with status %s", s)
		default:
			done = false
		}
	}
	return done, nil
}

// metaInfo calls the snapshot meta-info API and keeps backedUpResources, which is the only valid source of
// entries for recover_cluster_scoped_resources.
func (a *clusterScopedApp) metaInfo(c *backuprecoveryv1.BackupRecoveryV1, cfg *e2eConfig) error {
	opts := &backuprecoveryv1.ConstructMetaInfoOptions{}
	opts.SetSnapshotID(a.snapshotID)
	opts.SetXIBMTenantID(cfg.tenantID)
	opts.SetEnvironment("kKubernetes")
	opts.SetKubernetesParams(&backuprecoveryv1.ConstructMetaInfoRequestKubernetesParams{ObjectID: core.Int64Ptr(a.objectID)})
	res, _, err := c.ConstructMetaInfo(opts)
	if err != nil {
		return fmt.Errorf("meta-info: %w", err)
	}
	if res.KubernetesParams == nil {
		return fmt.Errorf("meta-info returned no kubernetesParams")
	}
	a.backedUp = res.KubernetesParams.BackedUpResources
	for _, kind := range []string{"ClusterRole", "ClusterRoleBinding", "PriorityClass"} {
		if a.entry(kind) == nil {
			return fmt.Errorf("backedUpResources has no %s entry (got %d entries)", kind, len(a.backedUp))
		}
	}
	return nil
}

func (a *clusterScopedApp) entry(kind string) *backuprecoveryv1.ResourceInfo {
	for i := range a.backedUp {
		if a.backedUp[i].Kind != nil && *a.backedUp[i].Kind == kind {
			return &a.backedUp[i]
		}
	}
	return nil
}

// selected renders selected_resources blocks for the given kinds, copying every field exactly as meta-info
// returned it.
func (a *clusterScopedApp) selected(kinds []string, bogus bool) string {
	var b strings.Builder
	if bogus {
		b.WriteString(`
				selected_resources {
					api_group = "tf.example.com"
					kind      = "TfNotInSnapshot"
					name      = "tfnotinsnapshots"
				}`)
	}
	for _, k := range kinds {
		e := a.entry(k)
		b.WriteString("\n\t\t\t\tselected_resources {")
		fmt.Fprintf(&b, "\n\t\t\t\t\tapi_group = %q", core.StringNilMapper(e.ApiGroup))
		fmt.Fprintf(&b, "\n\t\t\t\t\tkind      = %q", core.StringNilMapper(e.Kind))
		if e.Name != nil {
			fmt.Fprintf(&b, "\n\t\t\t\t\tname      = %q", *e.Name)
		}
		if e.Version != nil {
			fmt.Fprintf(&b, "\n\t\t\t\t\tversion   = %q", *e.Version)
		}
		if e.IsClusterScoped != nil {
			fmt.Fprintf(&b, "\n\t\t\t\t\tis_cluster_scoped = %t", *e.IsClusterScoped)
		}
		b.WriteString("\n\t\t\t\t}")
	}
	return b.String()
}

func (a *clusterScopedApp) recoveryHCL(cfg *e2eConfig, sc clusterScopedScenario, prefix string) string {
	var lists strings.Builder
	if len(sc.include) > 0 || sc.bogus {
		fmt.Fprintf(&lists, "\n\t\t\tincluded_cluster_scoped_resources {%s\n\t\t\t}", a.selected(sc.include, sc.bogus))
	}
	if len(sc.exclude) > 0 {
		fmt.Fprintf(&lists, "\n\t\t\texcluded_cluster_scoped_resources {%s\n\t\t\t}", a.selected(sc.exclude, false))
	}
	return fmt.Sprintf(`
	resource "ibm_backup_recovery" "scope" {
		x_ibm_tenant_id      = "%[1]s"
		instance_id          = "%[2]s"
		region               = "%[3]s"
		service_name         = "%[4]s"
		endpoint_type        = "public"
		snapshot_environment = "kKubernetes"
		name                 = "tf-cs-%[5]s-%[6]s"
		kubernetes_params {
			recovery_action = "RecoverNamespaces"
			recover_namespace_params {
				target_environment = "kKubernetes"
				kubernetes_target_params {
					objects {
						snapshot_id = "%[7]s"
					}
					rename_recovered_namespaces_params {
						prefix = "%[8]s"
					}
					recovery_target_config {
						recover_to_new_source = false
					}
					recover_cluster_scoped_resources {
						snapshot_id = "%[7]s"%[9]s
					}
				}
			}
		}
	}
	`, cfg.tenantID, cfg.instanceID, cfg.region, cfg.serviceName, sc.name[:min(len(sc.name), 20)], a.suffix, a.snapshotID, prefix, lists.String())
}

// readBackChecks verifies that the include and exclude lists are returned by the API and read back into state.
func (a *clusterScopedApp) readBackChecks(res string, sc clusterScopedScenario) resource.TestCheckFunc {
	base := "kubernetes_params.0.recover_namespace_params.0.kubernetes_target_params.0.recover_cluster_scoped_resources.0."
	checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(res, base+"snapshot_id", a.snapshotID)}
	if len(sc.include) > 0 {
		checks = append(checks, resource.TestCheckResourceAttr(res, base+"included_cluster_scoped_resources.0.selected_resources.0.kind", sc.include[0]))
	}
	if len(sc.exclude) > 0 {
		checks = append(checks, resource.TestCheckResourceAttr(res, base+"excluded_cluster_scoped_resources.0.selected_resources.0.kind", sc.exclude[0]))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

// verifyRestored checks which cluster scoped resources exist in the cluster after a recovery.
func (a *clusterScopedApp) verifyRestored(t *testing.T, k *e2eKube, want map[string]bool) error {
	names := map[string]string{"clusterrole": a.cr, "clusterrolebinding": a.crb, "priorityclass": a.pc}
	exists := func(kind string) (bool, error) {
		out, err := k.run("", "get", kind, names[kind], "--ignore-not-found", "-o", "name")
		return strings.TrimSpace(out) != "", err
	}
	// restored resources can show up shortly after BRS reports the recovery as finished
	err := e2eWait(5*time.Minute, 10*time.Second, func() (bool, error) {
		for kind, should := range want {
			if !should {
				continue
			}
			ok, err := exists(kind)
			if err != nil || !ok {
				return false, err
			}
		}
		return true, nil
	})
	if err != nil {
		return fmt.Errorf("expected cluster scoped resources were not restored: %w", err)
	}
	for kind, should := range want {
		ok, err := exists(kind)
		if err != nil {
			return err
		}
		t.Logf("%-20s %-45s restored=%t expected=%t", kind, names[kind], ok, should)
		if ok != should {
			return fmt.Errorf("%s %s: restored=%t, expected=%t", kind, names[kind], ok, should)
		}
	}
	return nil
}
