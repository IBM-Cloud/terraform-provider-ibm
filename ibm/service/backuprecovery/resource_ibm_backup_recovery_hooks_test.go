// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"strings"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/backuprecovery"
)

func TestPostRecoveryHookDoesNotSendUnsetValues(t *testing.T) {
	// Terraform hands unset nested values to the mapper as zero values.
	hook, err := backuprecovery.ResourceIbmBackupRecoveryMapToPostRecoveryHookParams(map[string]interface{}{
		"command":              "sh -c 'true'",
		"command_timeout_secs": 0,
		"container_name":       "",
		"wait_for_ready":       true, // schema default
		"wait_timeout_secs":    0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hook.CommandTimeoutSecs != nil {
		t.Errorf("command_timeout_secs must not be sent when unset, got %d", *hook.CommandTimeoutSecs)
	}
	if hook.WaitTimeoutSecs != nil {
		t.Errorf("wait_timeout_secs must not be sent when unset, got %d", *hook.WaitTimeoutSecs)
	}
	if hook.WaitForReady == nil || !*hook.WaitForReady {
		t.Errorf("wait_for_ready must be true when left at its default")
	}
}

func TestPostRecoveryHookSendsExplicitValues(t *testing.T) {
	hook, err := backuprecovery.ResourceIbmBackupRecoveryMapToPostRecoveryHookParams(map[string]interface{}{
		"command":              "sh -c 'true'",
		"command_timeout_secs": 120,
		"wait_for_ready":       true,
		"wait_timeout_secs":    300,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hook.CommandTimeoutSecs == nil || *hook.CommandTimeoutSecs != 120 {
		t.Errorf("command_timeout_secs not sent")
	}
	if hook.WaitTimeoutSecs == nil || *hook.WaitTimeoutSecs != 300 {
		t.Errorf("wait_timeout_secs not sent")
	}
}

func TestPostRecoveryHookOmitsWaitTimeoutWhenNotWaiting(t *testing.T) {
	hook, err := backuprecovery.ResourceIbmBackupRecoveryMapToPostRecoveryHookParams(map[string]interface{}{
		"command":           "sh -c 'true'",
		"wait_for_ready":    false,
		"wait_timeout_secs": 300,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hook.WaitForReady == nil || *hook.WaitForReady {
		t.Errorf("wait_for_ready=false must be sent as false")
	}
	if hook.WaitTimeoutSecs != nil {
		t.Errorf("wait_timeout_secs must not be sent when wait_for_ready is false")
	}
}

func TestRestoreHookDoesNotSendUnsetPreRecoveryTimeout(t *testing.T) {
	hook, err := backuprecovery.ResourceIbmBackupRecoveryMapToRestoreHookParams(map[string]interface{}{
		"label_selector":                 []interface{}{},
		"post_hook_error_policy":         "Fail",
		"pre_recovery_hook_timeout_secs": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hook.PreRecoveryHookTimeoutSecs != nil {
		t.Errorf("pre_recovery_hook_timeout_secs must not be sent when unset, got %d", *hook.PreRecoveryHookTimeoutSecs)
	}
}

func TestClusterScopedResourcesAreMutuallyExclusive(t *testing.T) {
	filter := []interface{}{map[string]interface{}{}}
	_, err := backuprecovery.ResourceIbmBackupRecoveryMapToRecoverClusterScopedResourcesParams(map[string]interface{}{
		"snapshot_id":                       "snap",
		"included_cluster_scoped_resources": filter,
		"excluded_cluster_scoped_resources": filter,
	})
	if err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
		t.Fatalf("expected a mutually exclusive error, got %v", err)
	}
	for _, key := range []string{"included_cluster_scoped_resources", "excluded_cluster_scoped_resources"} {
		if _, err := backuprecovery.ResourceIbmBackupRecoveryMapToRecoverClusterScopedResourcesParams(map[string]interface{}{
			"snapshot_id": "snap",
			key:           filter,
		}); err != nil {
			t.Errorf("%s alone must be accepted: %v", key, err)
		}
	}
}

func TestKubernetesComponentUpgradeActionHasNoImporter(t *testing.T) {
	if backuprecovery.ResourceIbmBackupRecoveryKubernetesComponentUpgradeAction().Importer != nil {
		t.Error("the upgrade action is a one-time action and must not support import")
	}
}
