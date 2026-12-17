// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"reflect"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/backuprecovery"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// kubernetesParamsFromConfig builds resource data from a kubernetes_params block and returns the
// SDK model that Create and Update send, so the schema and the mapper are exercised together.
func kubernetesParamsFromConfig(t *testing.T, kubernetesParams map[string]interface{}) *backuprecoveryv1.KubernetesProtectionGroupParams {
	t.Helper()
	r := backuprecovery.ResourceIbmBackupRecoveryProtectionGroup()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"x_ibm_tenant_id":   "tenant/",
		"name":              "name",
		"policy_id":         "policy",
		"environment":       "kKubernetes",
		"kubernetes_params": []interface{}{kubernetesParams},
	})
	model, err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupMapToKubernetesProtectionGroupParams(d.Get("kubernetes_params.0").(map[string]interface{}))
	if err != nil {
		t.Fatal(err)
	}
	return model
}

func TestKubernetesLabelIdsAreSentNested(t *testing.T) {
	model := kubernetesParamsFromConfig(t, map[string]interface{}{
		"label_ids":         []interface{}{[]interface{}{1, 2}, []interface{}{3}},
		"exclude_label_ids": []interface{}{[]interface{}{9}},
	})
	if want := [][]int64{{1, 2}, {3}}; !reflect.DeepEqual(model.LabelIds, want) {
		t.Errorf("LabelIds = %v, want %v", model.LabelIds, want)
	}
	if want := [][]int64{{9}}; !reflect.DeepEqual(model.ExcludeLabelIds, want) {
		t.Errorf("ExcludeLabelIds = %v, want %v", model.ExcludeLabelIds, want)
	}
	if len(model.LabelNames) != 0 || len(model.ExcludeLabelNames) != 0 {
		t.Errorf("label names must stay empty when ids are used: %v %v", model.LabelNames, model.ExcludeLabelNames)
	}
	if model.SourceID != nil {
		t.Errorf("an unset source_id must not be sent, got %d", *model.SourceID)
	}
}

func TestKubernetesLabelNamesAreSentWithSourceID(t *testing.T) {
	model := kubernetesParamsFromConfig(t, map[string]interface{}{
		"source_id": 7,
		"label_names": []interface{}{
			map[string]interface{}{"names": []interface{}{"a:1", "b:2"}},
			map[string]interface{}{"names": []interface{}{"c:3"}},
		},
		"exclude_label_names": []interface{}{map[string]interface{}{"names": []interface{}{"x:9"}}},
	})
	if want := [][]string{{"a:1", "b:2"}, {"c:3"}}; !reflect.DeepEqual(model.LabelNames, want) {
		t.Errorf("LabelNames = %v, want %v", model.LabelNames, want)
	}
	if want := [][]string{{"x:9"}}; !reflect.DeepEqual(model.ExcludeLabelNames, want) {
		t.Errorf("ExcludeLabelNames = %v, want %v", model.ExcludeLabelNames, want)
	}
	if model.SourceID == nil || *model.SourceID != 7 {
		t.Errorf("source_id must be sent so the SDK can resolve the names")
	}
	if len(model.LabelIds) != 0 || len(model.ExcludeLabelIds) != 0 {
		t.Errorf("label ids must stay empty when names are used: %v %v", model.LabelIds, model.ExcludeLabelIds)
	}
}

// A changed source_id is an in-place update: the new value is sent and the SDK re-resolves the
// names against that source.
func TestKubernetesSourceIDChangeIsSentOnUpdate(t *testing.T) {
	names := []interface{}{map[string]interface{}{"names": []interface{}{"a:1"}}}
	before := kubernetesParamsFromConfig(t, map[string]interface{}{"source_id": 7, "label_names": names})
	after := kubernetesParamsFromConfig(t, map[string]interface{}{"source_id": 8, "label_names": names})
	if *before.SourceID != 7 || *after.SourceID != 8 {
		t.Fatalf("source ids = %d, %d", *before.SourceID, *after.SourceID)
	}
	if !reflect.DeepEqual(before.LabelNames, after.LabelNames) {
		t.Errorf("names must be unchanged: %v vs %v", before.LabelNames, after.LabelNames)
	}
	if forceNew := backuprecovery.ResourceIbmBackupRecoveryProtectionGroup().Schema["kubernetes_params"].Elem.(*schema.Resource).Schema["source_id"].ForceNew; forceNew {
		t.Errorf("source_id must update in place")
	}
}

func TestKubernetesLabelIdsReadBackIntoDataSources(t *testing.T) {
	model := &backuprecoveryv1.KubernetesProtectionGroupParams{
		LabelIds:        [][]int64{{110490}, {1, 2}},
		ExcludeLabelIds: [][]int64{{110489}},
	}

	single := backuprecovery.DataSourceIbmBackupRecoveryProtectionGroup()
	d := schema.TestResourceDataRaw(t, single.Schema, map[string]interface{}{"x_ibm_tenant_id": "tenant/", "protection_group_id": "pg"})
	modelMap, err := backuprecovery.DataSourceIbmBackupRecoveryProtectionGroupKubernetesProtectionGroupParamsToMap(model)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("kubernetes_params", []map[string]interface{}{modelMap}); err != nil {
		t.Fatalf("protection group data source: %v", err)
	}
	for key, want := range map[string]int{
		"kubernetes_params.0.label_ids.0.0":         110490,
		"kubernetes_params.0.label_ids.1.1":         2,
		"kubernetes_params.0.exclude_label_ids.0.0": 110489,
	} {
		if got := d.Get(key); got != want {
			t.Errorf("protection group data source %s = %v, want %d", key, got, want)
		}
	}

	list := backuprecovery.DataSourceIbmBackupRecoveryProtectionGroups()
	d = schema.TestResourceDataRaw(t, list.Schema, map[string]interface{}{"x_ibm_tenant_id": "tenant/"})
	modelMap, err = backuprecovery.DataSourceIbmBackupRecoveryProtectionGroupsKubernetesProtectionGroupParamsToMap(model)
	if err != nil {
		t.Fatal(err)
	}
	group := map[string]interface{}{"name": "pg", "kubernetes_params": []map[string]interface{}{modelMap}}
	if err := d.Set("protection_groups", []map[string]interface{}{group}); err != nil {
		t.Fatalf("protection groups data source: %v", err)
	}
	for key, want := range map[string]int{
		"protection_groups.0.kubernetes_params.0.label_ids.0.0":         110490,
		"protection_groups.0.kubernetes_params.0.label_ids.1.1":         2,
		"protection_groups.0.kubernetes_params.0.exclude_label_ids.0.0": 110489,
	} {
		if got := d.Get(key); got != want {
			t.Errorf("protection groups data source %s = %v, want %d", key, got, want)
		}
	}
}
