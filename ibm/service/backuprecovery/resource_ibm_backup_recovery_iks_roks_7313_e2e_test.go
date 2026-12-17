// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
)

// End-to-end test for the IBM BaaS 7.3.13 IKS/ROKS features:
//
//	upgrade_mode, kubernetes component upgrade approval, cluster scoped resource
//	inclusion policy and restore hooks.
//
// Flow (each numbered stage is one Terraform step; Check functions poll the BRS API
// and the cluster, so a stage only passes when the real outcome is observed):
//
//  0. deploy a sample app (namespace, labelled deployment, PVC) and seed the PVC
//  1. register the Kubernetes source with upgrade_mode = kManual
//  2. update upgrade_mode to kAlwaysAsk (in-place update)
//  3. refresh the source, optionally approve component upgrades, wait for the namespace to be discovered
//  4. create policy + protection group (cluster_scoped_resource_inclusion_policy = kDependentOnly)
//  5. trigger a backup run and wait for it to succeed
//  6. recover the namespace with restore_hooks, wait for the recovery to succeed,
//     then verify the restored namespace, PVC data, init container (pre hook) and post hook marker
//
// Required env vars (the test is skipped when any is missing):
//
//	TF_ACC=1, IC_API_KEY, IAAS_CLASSIC_API_KEY, IAAS_CLASSIC_USERNAME   (acc.TestAccPreCheck)
//	BRS_TENANT_ID, BRS_CONNECTION_ID, BRS_INSTANCE_ID, BRS_REGION
//	BRS_K8S_ENDPOINT, BRS_K8S_TOKEN        cluster API endpoint and token used for source registration
//
// Optional env vars:
//
//	BRS_SERVICE_NAME            default "backup-recovery"
//	BRS_K8S_DISTRIBUTION        default "kROKS" (kIKS, kROKS, ...)
//	BRS_KUBECONFIG              kubeconfig used by kubectl (default: current kubectl context)
//	BRS_KUBECTL                 kubectl or oc binary (default "kubectl")
//	BRS_APP_IMAGE               image of the sample app and of the pre restore hook (default "icr.io/ext/cohesity/busybox", pullable without Docker Hub access)
//	BRS_STORAGE_CLASS           storage class of the sample PVC (default: cluster default)
//	BRS_APPROVE_UPGRADE=true    also run ibm_backup_recovery_kubernetes_component_upgrade_action
//	                            (only valid when a component upgrade is waiting in kUpgradeAvailable)
//	BRS_KEEP_APP=true           do not delete the sample namespaces at the end
func TestAccIbmBackupRecoveryIksRoks7313EndToEnd(t *testing.T) {
	cfg := newE2EConfig(t)
	rep := &e2eReport{t: t}
	t.Cleanup(rep.print)

	kc := &e2eKube{t: t, bin: cfg.kubectl, kubeconfig: cfg.kubeconfig}
	app := &e2eApp{
		ns:    "tf-iks-e2e-" + acctest.RandString(5),
		label: "tf-iks-e2e",
		seed:  "seed-" + acctest.RandString(12),
	}
	var (
		restoredNs string
		sourceID   string
	)

	t.Cleanup(func() {
		if os.Getenv("BRS_KEEP_APP") == "true" {
			t.Logf("BRS_KEEP_APP=true, leaving namespaces %q and %q in the cluster", app.ns, restoredNs)
			return
		}
		kc.deleteNamespace(app.ns)
		if restoredNs != "" {
			kc.deleteNamespace(restoredNs)
		}
	})

	reg := "ibm_backup_recovery_source_registration.e2e"
	grp := "ibm_backup_recovery_protection_group.e2e"
	run := "ibm_backup_recovery_protection_group_run_request.e2e"
	rec := "ibm_backup_recovery.e2e"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acc.TestAccPreCheck(t)
			rep.run("0 deploy sample app and seed PVC", func() error { return app.deploy(kc, cfg) })
		},
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: cfg.hcl(app, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(reg, "id"),
					resource.TestCheckResourceAttrSet(reg, "source_id"),
					resource.TestCheckResourceAttr(reg, "kubernetes_params.0.upgrade_mode", "kManual"),
					func(s *terraform.State) error {
						sourceID = s.RootModule().Resources[reg].Primary.Attributes["source_id"]
						rep.ok("1 register source with upgrade_mode=kManual (source_id=" + sourceID + ")")
						return nil
					},
				),
			},
			{
				Config: cfg.hcl(app, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(reg, "kubernetes_params.0.upgrade_mode", "kAlwaysAsk"),
					func(s *terraform.State) error {
						rep.ok("2 update upgrade_mode to kAlwaysAsk")
						return nil
					},
				),
			},
			{
				Config: cfg.hcl(app, 3),
				Check: func(s *terraform.State) error {
					rep.ok("3a refresh source" + map[bool]string{true: " + approve component upgrade", false: ""}[cfg.approve])
					return rep.runErr("3b namespace discovered by BRS", func() error {
						c, err := cfg.client()
						if err != nil {
							return err
						}
						return e2eWait(15*time.Minute, 20*time.Second, func() (bool, error) {
							opts := &backuprecoveryv1.SearchObjectsOptions{}
							opts.SetXIBMTenantID(cfg.tenantID)
							opts.SetSearchString(app.ns)
							opts.SetEnvironments([]string{"kKubernetes"})
							resp, _, err := c.SearchObjects(opts)
							if err != nil {
								return false, err
							}
							for _, o := range resp.Objects {
								if o.Name != nil && *o.Name == app.ns {
									return true, nil
								}
							}
							return false, nil
						})
					})
				},
			},
			{
				Config: cfg.hcl(app, 4),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(grp, "id"),
					resource.TestCheckResourceAttr(grp, "kubernetes_params.0.cluster_scoped_resource_inclusion_policy", "kDependentOnly"),
					func(s *terraform.State) error {
						rep.ok("4 protection group with cluster_scoped_resource_inclusion_policy=kDependentOnly")
						return nil
					},
				),
			},
			{
				Config: cfg.hcl(app, 5),
				Check: func(s *terraform.State) error {
					groupID := s.RootModule().Resources[grp].Primary.Attributes["group_id"]
					if _, ok := s.RootModule().Resources[run]; !ok {
						return fmt.Errorf("not found: %s", run)
					}
					return rep.runErr("5 backup run succeeded", func() error {
						c, err := cfg.client()
						if err != nil {
							return err
						}
						return e2eWait(45*time.Minute, 30*time.Second, func() (bool, error) {
							opts := &backuprecoveryv1.GetProtectionGroupRunsOptions{}
							opts.SetID(groupID)
							opts.SetXIBMTenantID(cfg.tenantID)
							opts.SetIncludeObjectDetails(false)
							resp, _, err := c.GetProtectionGroupRuns(opts)
							if err != nil {
								return false, err
							}
							if len(resp.Runs) == 0 {
								return false, nil
							}
							// Instances that back up straight to the cloud vault report the result under
							// archivalInfo and leave localBackupInfo empty, so look at both.
							var statuses []string
							var messages []string
							if lb := resp.Runs[0].LocalBackupInfo; lb != nil && lb.Status != nil {
								statuses = append(statuses, *lb.Status)
								messages = append(messages, lb.Messages...)
							}
							if ai := resp.Runs[0].ArchivalInfo; ai != nil {
								for _, r := range ai.ArchivalTargetResults {
									if r.Status != nil {
										statuses = append(statuses, *r.Status)
									}
								}
							}
							if len(statuses) == 0 {
								return false, nil
							}
							allOK := true
							for _, status := range statuses {
								switch status {
								case "Succeeded", "SucceededWithWarning":
								case "Failed", "Canceled", "Missed", "Skipped":
									return false, fmt.Errorf("backup run ended with status %s, messages: %v", status, messages)
								default:
									allOK = false
								}
							}
							if allOK {
								return true, nil
							}
							return false, nil
						})
					})
				},
			},
			{
				Config: cfg.hcl(app, 6),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(rec, "recovery_id"),
					resource.TestCheckResourceAttr(rec, "kubernetes_params.0.recover_namespace_params.0.kubernetes_target_params.0.objects.0.restore_hooks.0.post_hook_error_policy", "kFail"),
					func(s *terraform.State) error {
						recoveryID := s.RootModule().Resources[rec].Primary.Attributes["recovery_id"]
						err := rep.runErr("6a recovery succeeded (recovery_id="+recoveryID+")", func() error {
							c, err := cfg.client()
							if err != nil {
								return err
							}
							return e2eWait(45*time.Minute, 30*time.Second, func() (bool, error) {
								opts := &backuprecoveryv1.GetRecoveryByIdOptions{}
								opts.SetID(recoveryID)
								opts.SetXIBMTenantID(cfg.tenantID)
								r, _, err := c.GetRecoveryByID(opts)
								if err != nil {
									return false, err
								}
								if r.Status == nil {
									return false, nil
								}
								switch *r.Status {
								case "Succeeded", "SucceededWithWarning":
									return true, nil
								case "Failed", "Canceled":
									return false, fmt.Errorf("recovery ended with status %s, messages: %v", *r.Status, r.Messages)
								}
								return false, nil
							})
						})
						if err != nil {
							return err
						}
						return rep.runErr("6b restored namespace, PVC data and restore hooks verified", func() error {
							var err error
							restoredNs, err = app.verifyRestore(kc, cfg)
							return err
						})
					},
				),
			},
		},
	})
}

// TestAccIbmBackupRecoveryIksRoks7313RestoreOnly runs stage 6 of the end-to-end flow against a source,
// protection group and backup that already exist, for example from an earlier run that was kept with
// BRS_KEEP_APP=true or interrupted after the backup stage.
//
// Extra required env vars: BRS_E2E_NAMESPACE (the protected namespace still present in the cluster),
// BRS_E2E_OBJECT_ID (BRS object id of that namespace) and BRS_E2E_GROUP_ID (protection group id).
// The data written to the PVC is read back from the live namespace, so it must still be running.
func TestAccIbmBackupRecoveryIksRoks7313RestoreOnly(t *testing.T) {
	cfg := newE2EConfig(t)
	ns, objectID, groupID := os.Getenv("BRS_E2E_NAMESPACE"), os.Getenv("BRS_E2E_OBJECT_ID"), os.Getenv("BRS_E2E_GROUP_ID")
	if ns == "" || objectID == "" || groupID == "" {
		t.Skip("set BRS_E2E_NAMESPACE, BRS_E2E_OBJECT_ID, BRS_E2E_GROUP_ID to run")
	}
	rep := &e2eReport{t: t}
	t.Cleanup(rep.print)

	kc := &e2eKube{t: t, bin: cfg.kubectl, kubeconfig: cfg.kubeconfig}
	app := &e2eApp{ns: ns, label: "tf-iks-e2e"}
	var restoredNs string
	t.Cleanup(func() {
		if os.Getenv("BRS_KEEP_APP") != "true" && restoredNs != "" {
			kc.deleteNamespace(restoredNs)
		}
	})

	rec := "ibm_backup_recovery.e2e"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acc.TestAccPreCheck(t)
			rep.run("0 read seed data from the live PVC", func() error {
				seed, err := kc.run("", "-n", ns, "exec", "deploy/app", "-c", "app", "--", "cat", "/data/seed.txt")
				app.seed = seed
				return err
			})
		},
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: cfg.restoreHCL(app, objectID, groupID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(rec, "recovery_id"),
					resource.TestCheckResourceAttr(rec, "kubernetes_params.0.recover_namespace_params.0.kubernetes_target_params.0.objects.0.restore_hooks.0.post_hook_error_policy", "kFail"),
					func(s *terraform.State) error {
						recoveryID := s.RootModule().Resources[rec].Primary.Attributes["recovery_id"]
						if err := rep.runErr("1a recovery succeeded (recovery_id="+recoveryID+")", func() error {
							return cfg.waitRecovery(recoveryID)
						}); err != nil {
							return err
						}
						return rep.runErr("1b restored namespace, PVC data and restore hooks verified", func() error {
							var err error
							restoredNs, err = app.verifyRestore(kc, cfg)
							return err
						})
					},
				),
			},
		},
	})
}

// ---------------------------------------------------------------------------
// configuration
// ---------------------------------------------------------------------------

type e2eConfig struct {
	tenantID, connectionID, instanceID, region, serviceName string
	endpoint, token, distribution                           string
	kubectl, kubeconfig, image, storageClass                string
	approve                                                 bool
	suffix, prefix                                          string
}

func newE2EConfig(t *testing.T) *e2eConfig {
	t.Helper()
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	c := &e2eConfig{
		tenantID:     os.Getenv("BRS_TENANT_ID"),
		connectionID: os.Getenv("BRS_CONNECTION_ID"),
		instanceID:   os.Getenv("BRS_INSTANCE_ID"),
		region:       os.Getenv("BRS_REGION"),
		serviceName:  get("BRS_SERVICE_NAME", "backup-recovery"),
		endpoint:     os.Getenv("BRS_K8S_ENDPOINT"),
		token:        os.Getenv("BRS_K8S_TOKEN"),
		distribution: get("BRS_K8S_DISTRIBUTION", "kROKS"),
		kubectl:      get("BRS_KUBECTL", "kubectl"),
		kubeconfig:   os.Getenv("BRS_KUBECONFIG"),
		image:        get("BRS_APP_IMAGE", "icr.io/ext/cohesity/busybox"),
		storageClass: os.Getenv("BRS_STORAGE_CLASS"),
		approve:      os.Getenv("BRS_APPROVE_UPGRADE") == "true",
		suffix:       acctest.RandString(5),
	}
	c.prefix = "tf-restored-" + c.suffix + "-"
	if c.tenantID == "" || c.connectionID == "" || c.instanceID == "" || c.region == "" || c.endpoint == "" || c.token == "" {
		t.Skip("set BRS_TENANT_ID, BRS_CONNECTION_ID, BRS_INSTANCE_ID, BRS_REGION, BRS_K8S_ENDPOINT, BRS_K8S_TOKEN to run")
	}
	if os.Getenv("TF_ACC") == "" {
		t.Skip("set TF_ACC=1 to run")
	}
	return c
}

// client returns a BRS client pointing at the configured instance endpoint, using the
// credentials of the provider under test.
func (c *e2eConfig) client() (*backuprecoveryv1.BackupRecoveryV1, error) {
	base, err := acc.TestAccProvider.Meta().(conns.ClientSession).BackupRecoveryV1()
	if err != nil {
		return nil, err
	}
	domain := "cloud.ibm.com"
	if strings.Contains(os.Getenv("IBMCLOUD_IAM_API_ENDPOINT"), "test") {
		domain = "test.cloud.ibm.com"
	}
	cl := &backuprecoveryv1.BackupRecoveryV1{Service: base.Service.Clone()}
	cl.Service.SetServiceURL(fmt.Sprintf("https://%s.%s.%s.%s/v2", c.instanceID, c.region, c.serviceName, domain))
	return cl, nil
}

// hcl builds the cumulative Terraform configuration for the given stage (1..6).
func (c *e2eConfig) hcl(app *e2eApp, stage int) string {
	inst := fmt.Sprintf(`
		instance_id     = "%s"
		region          = "%s"
		service_name    = "%s"
		endpoint_type   = "public"`, c.instanceID, c.region, c.serviceName)
	tenant := fmt.Sprintf(`x_ibm_tenant_id = "%s"`, c.tenantID)

	mode := "kManual"
	if stage >= 2 {
		mode = "kAlwaysAsk"
	}

	var b strings.Builder
	fmt.Fprintf(&b, `
	resource "ibm_backup_recovery_source_registration" "e2e" {
		%s
		%s
		environment   = "kKubernetes"
		connection_id = "%s"
		kubernetes_params {
			endpoint                = "%s"
			kubernetes_distribution = "%s"
			kubernetes_type         = "kCluster"
			client_private_key      = "%s" # pragma: allowlist secret
			datamover_service_type  = "kNodePort"
			upgrade_mode            = "%s"
		}
	}
	`, tenant, inst, c.connectionID, c.endpoint, c.distribution, c.token, mode)

	if stage >= 3 {
		fmt.Fprintf(&b, `
	resource "ibm_backup_recovery_protection_source_refresh" "e2e" {
		%s
		%s
		backup_recovery_protection_source_id = ibm_backup_recovery_source_registration.e2e.source_id
	}
	`, tenant, inst)
		if c.approve {
			fmt.Fprintf(&b, `
	resource "ibm_backup_recovery_kubernetes_component_upgrade_action" "e2e" {
		%s
		%s
		source_id = ibm_backup_recovery_source_registration.e2e.source_id
		action    = "Approve"
		depends_on = [ibm_backup_recovery_protection_source_refresh.e2e]
	}
	`, tenant, inst)
		}
	}

	if stage >= 4 {
		fmt.Fprintf(&b, `
	data "ibm_backup_recovery_search_objects" "ns" {
		%s
		%s
		environments  = ["kKubernetes"]
		source_ids    = [ibm_backup_recovery_source_registration.e2e.source_id]
		search_string = "%s"
	}

	locals {
		ns_object_id = [for o in data.ibm_backup_recovery_search_objects.ns.objects : o.object_protection_infos[0].object_id if o.name == "%s"][0]
	}

	resource "ibm_backup_recovery_protection_policy" "e2e" {
		%s
		%s
		name = "tf-iks-e2e-policy-%s"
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

	resource "ibm_backup_recovery_protection_group" "e2e" {
		%s
		%s
		policy_id   = ibm_backup_recovery_protection_policy.e2e.policy_id
		name        = "tf-iks-e2e-group-%s"
		environment = "kKubernetes"
		priority    = "kMedium"
		qos_policy  = "kBackupHDD"
		kubernetes_params {
			cluster_scoped_resource_inclusion_policy = "kDependentOnly"
			objects {
				id = local.ns_object_id
			}
		}
	}
	`, tenant, inst, app.ns, app.ns, tenant, inst, c.suffix, tenant, inst, c.suffix)
	}

	if stage >= 5 {
		fmt.Fprintf(&b, `
	resource "ibm_backup_recovery_protection_group_run_request" "e2e" {
		%s
		%s
		group_id = ibm_backup_recovery_protection_group.e2e.group_id
		run_type = "kRegular"
	}
	`, tenant, inst)
	}

	if stage >= 6 {
		fmt.Fprintf(&b, `
	data "ibm_backup_recovery_object_snapshots" "ns" {
		%s
		%s
		object_id            = local.ns_object_id
		protection_group_ids = [ibm_backup_recovery_protection_group.e2e.group_id]
	}

	resource "ibm_backup_recovery" "e2e" {
		%s
		%s
		snapshot_environment = "kKubernetes"
		name                 = "tf-iks-e2e-recovery-%s"
		kubernetes_params {
			recovery_action = "RecoverNamespaces"
			recover_namespace_params {
				target_environment = "kKubernetes"
				kubernetes_target_params {
					objects {
						snapshot_id = data.ibm_backup_recovery_object_snapshots.ns.snapshots.0.id
						restore_hooks {
							label_selector {
								key   = "app"
								value = "%s"
							}
							post_hook_error_policy         = "kFail"
							pre_recovery_hook_timeout_secs = 120
							pre_recovery_hooks {
								container_name  = "tf-pre-hook"
								container_image = "%s"
								command         = "/bin/sh -c 'echo pre-hook-ran'"
							}
							post_recovery_hooks {
								container_name       = "app"
								command              = "/bin/sh -c 'echo post-hook-ran > /tmp/post-hook-marker'"
								command_timeout_secs = 60
								wait_for_ready       = true
								wait_timeout_secs    = 300
							}
						}
					}
					rename_recovered_namespaces_params {
						prefix = "%s"
					}
					recovery_target_config {
						recover_to_new_source = false
					}
				}
			}
		}
	}
	`, tenant, inst, tenant, inst, c.suffix, c.prefix, app.label, c.image)
	}
	return b.String()
}

// waitRecovery polls the recovery until it reaches a terminal state.
func (c *e2eConfig) waitRecovery(recoveryID string) error {
	cl, err := c.client()
	if err != nil {
		return err
	}
	return e2eWait(45*time.Minute, 30*time.Second, func() (bool, error) {
		opts := &backuprecoveryv1.GetRecoveryByIdOptions{}
		opts.SetID(recoveryID)
		opts.SetXIBMTenantID(c.tenantID)
		r, _, err := cl.GetRecoveryByID(opts)
		if err != nil {
			return false, err
		}
		if r.Status == nil {
			return false, nil
		}
		switch *r.Status {
		case "Succeeded", "SucceededWithWarning":
			return true, nil
		case "Failed", "Canceled":
			return false, fmt.Errorf("recovery ended with status %s, messages: %v", *r.Status, r.Messages)
		}
		return false, nil
	})
}

// restoreHCL builds a configuration that only recovers an existing backup.
func (c *e2eConfig) restoreHCL(app *e2eApp, objectID, groupID string) string {
	return fmt.Sprintf(`
	data "ibm_backup_recovery_object_snapshots" "ns" {
		x_ibm_tenant_id      = "%[1]s"
		instance_id          = "%[2]s"
		region               = "%[3]s"
		service_name         = "%[4]s"
		endpoint_type        = "public"
		object_id            = %[5]s
		protection_group_ids = ["%[6]s"]
	}

	resource "ibm_backup_recovery" "e2e" {
		x_ibm_tenant_id      = "%[1]s"
		instance_id          = "%[2]s"
		region               = "%[3]s"
		service_name         = "%[4]s"
		endpoint_type        = "public"
		snapshot_environment = "kKubernetes"
		name                 = "tf-iks-e2e-recovery-%[7]s"
		kubernetes_params {
			recovery_action = "RecoverNamespaces"
			recover_namespace_params {
				target_environment = "kKubernetes"
				kubernetes_target_params {
					objects {
						snapshot_id = data.ibm_backup_recovery_object_snapshots.ns.snapshots.0.id
						restore_hooks {
							label_selector {
								key   = "app"
								value = "%[9]s"
							}
							post_hook_error_policy         = "kFail"
							pre_recovery_hook_timeout_secs = 120
							pre_recovery_hooks {
								container_name  = "tf-pre-hook"
								container_image = "%[10]s"
								command         = "/bin/sh -c 'echo pre-hook-ran'"
							}
							post_recovery_hooks {
								container_name       = "app"
								command              = "/bin/sh -c 'echo post-hook-ran > /tmp/post-hook-marker'"
								command_timeout_secs = 60
								wait_for_ready       = true
								wait_timeout_secs    = 300
							}
						}
					}
					rename_recovered_namespaces_params {
						prefix = "%[8]s"
					}
					recovery_target_config {
						recover_to_new_source = false
					}
				}
			}
		}
	}
	`, c.tenantID, c.instanceID, c.region, c.serviceName, objectID, groupID, c.suffix, c.prefix, app.label, c.image)
}

// ---------------------------------------------------------------------------
// sample app + kubectl helpers
// ---------------------------------------------------------------------------

type e2eApp struct {
	ns, label, seed string
}

type e2eKube struct {
	t          *testing.T
	bin        string
	kubeconfig string
}

func (k *e2eKube) run(stdin string, args ...string) (string, error) {
	if k.kubeconfig != "" {
		args = append([]string{"--kubeconfig", k.kubeconfig}, args...)
	}
	cmd := exec.Command(k.bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %v: %s", k.bin, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func (k *e2eKube) deleteNamespace(ns string) {
	if out, err := k.run("", "delete", "namespace", ns, "--ignore-not-found", "--wait=false"); err != nil {
		k.t.Logf("cleanup of namespace %s failed: %v (%s)", ns, err, out)
	}
}

func (a *e2eApp) manifest(c *e2eConfig) string {
	sc := ""
	if c.storageClass != "" {
		sc = "\n  storageClassName: " + c.storageClass
	}
	return fmt.Sprintf(`apiVersion: v1
kind: Namespace
metadata:
  name: %[1]s
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: data
  namespace: %[1]s
spec:
  accessModes: ["ReadWriteOnce"]
  resources:
    requests:
      storage: 1Gi%[4]s
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: app
  namespace: %[1]s
  labels:
    app: %[2]s
spec:
  replicas: 1
  selector:
    matchLabels:
      app: %[2]s
  template:
    metadata:
      labels:
        app: %[2]s
    spec:
      containers:
      - name: app
        image: %[3]s
        command: ["sh", "-c", "sleep 36000"]
        volumeMounts:
        - name: data
          mountPath: /data
      volumes:
      - name: data
        persistentVolumeClaim:
          claimName: data
`, a.ns, a.label, c.image, sc)
}

func (a *e2eApp) deploy(k *e2eKube, c *e2eConfig) error {
	if out, err := k.run(a.manifest(c), "apply", "-f", "-"); err != nil {
		return fmt.Errorf("deploy failed: %v (%s)", err, out)
	}
	if out, err := k.run("", "-n", a.ns, "rollout", "status", "deployment/app", "--timeout=300s"); err != nil {
		return fmt.Errorf("app not ready: %v (%s)", err, out)
	}
	if out, err := k.run("", "-n", a.ns, "exec", "deploy/app", "--", "sh", "-c", fmt.Sprintf("echo %s > /data/seed.txt && sync", a.seed)); err != nil {
		return fmt.Errorf("seeding PVC failed: %v (%s)", err, out)
	}
	return nil
}

// verifyRestore locates the renamed namespace and checks the PVC data and both restore hooks.
func (a *e2eApp) verifyRestore(k *e2eKube, c *e2eConfig) (string, error) {
	var restored string
	err := e2eWait(10*time.Minute, 15*time.Second, func() (bool, error) {
		out, err := k.run("", "get", "namespaces", "-o", "jsonpath={.items[*].metadata.name}")
		if err != nil {
			return false, err
		}
		for _, n := range strings.Fields(out) {
			if strings.HasPrefix(n, c.prefix) && strings.Contains(n, a.ns) {
				restored = n
				return true, nil
			}
		}
		return false, nil
	})
	if err != nil {
		return "", fmt.Errorf("restored namespace with prefix %q not found: %w", c.prefix, err)
	}
	if out, err := k.run("", "-n", restored, "rollout", "status", "deployment/app", "--timeout=600s"); err != nil {
		return restored, fmt.Errorf("restored app not ready: %v (%s)", err, out)
	}

	got, err := k.run("", "-n", restored, "exec", "deploy/app", "-c", "app", "--", "cat", "/data/seed.txt")
	if err != nil {
		return restored, fmt.Errorf("reading restored PVC data failed: %w", err)
	}
	if got != a.seed {
		return restored, fmt.Errorf("restored PVC data mismatch: want %q got %q", a.seed, got)
	}

	// pre recovery hook: an init container must have been injected into the restored pod
	init, err := k.run("", "-n", restored, "get", "pods", "-l", "app="+a.label, "-o", "jsonpath={.items[*].spec.initContainers[*].name}")
	if err != nil {
		return restored, err
	}
	if !strings.Contains(init, "tf-pre-hook") {
		return restored, fmt.Errorf("pre recovery hook init container not found in restored pod, initContainers=%q", init)
	}

	// post recovery hook: the command must have run in the matching container
	marker, err := k.run("", "-n", restored, "exec", "deploy/app", "-c", "app", "--", "cat", "/tmp/post-hook-marker")
	if err != nil {
		return restored, fmt.Errorf("post recovery hook marker missing: %w", err)
	}
	if marker != "post-hook-ran" {
		return restored, fmt.Errorf("unexpected post recovery hook marker %q", marker)
	}
	return restored, nil
}

// ---------------------------------------------------------------------------
// polling + reporting
// ---------------------------------------------------------------------------

func e2eWait(timeout, interval time.Duration, fn func() (bool, error)) error {
	deadline := time.Now().Add(timeout)
	for {
		done, err := fn()
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s", timeout)
		}
		time.Sleep(interval)
	}
}

type e2eReport struct {
	t       *testing.T
	results []string
}

func (r *e2eReport) ok(name string) {
	r.t.Logf("PASS stage %s", name)
	r.results = append(r.results, "PASS  "+name)
}

func (r *e2eReport) runErr(name string, fn func() error) error {
	start := time.Now()
	if err := fn(); err != nil {
		r.t.Logf("FAIL stage %s: %v", name, err)
		r.results = append(r.results, "FAIL  "+name+": "+err.Error())
		return fmt.Errorf("%s: %w", name, err)
	}
	r.ok(fmt.Sprintf("%s (%s)", name, time.Since(start).Round(time.Second)))
	return nil
}

// run is used from PreCheck, where an error must abort the test.
func (r *e2eReport) run(name string, fn func() error) {
	if err := r.runErr(name, fn); err != nil {
		r.t.Fatal(err)
	}
}

func (r *e2eReport) print() {
	r.t.Log("==== IKS/ROKS 7.3.13 end-to-end result ====")
	for _, line := range r.results {
		r.t.Log(line)
	}
	if r.t.Failed() {
		r.t.Log("RESULT: FAILED")
	} else {
		r.t.Log("RESULT: PASSED")
	}
}
