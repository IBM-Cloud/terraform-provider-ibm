// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"reflect"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/backuprecovery"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestKubernetesLabelNamesFromList(t *testing.T) {
	list := []interface{}{
		map[string]interface{}{"names": []interface{}{"a:1", "b:2"}},
		map[string]interface{}{"names": []interface{}{"c:3"}},
	}
	got := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupLabelNamesFromList(list)
	want := [][]string{{"a:1", "b:2"}, {"c:3"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestKubernetesParamsMapLabelNames(t *testing.T) {
	modelMap := map[string]interface{}{
		"label_names":         []interface{}{map[string]interface{}{"names": []interface{}{"a:1"}}},
		"exclude_label_names": []interface{}{map[string]interface{}{"names": []interface{}{"b:2"}}},
	}
	model, err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupMapToKubernetesProtectionGroupParams(modelMap)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(model.LabelNames, [][]string{{"a:1"}}) {
		t.Fatalf("LabelNames = %v", model.LabelNames)
	}
	if !reflect.DeepEqual(model.ExcludeLabelNames, [][]string{{"b:2"}}) {
		t.Fatalf("ExcludeLabelNames = %v", model.ExcludeLabelNames)
	}
}

func TestKubernetesParamsMapLabelIds(t *testing.T) {
	modelMap := map[string]interface{}{
		"label_ids":         []interface{}{[]interface{}{193}, []interface{}{1, 2}},
		"exclude_label_ids": []interface{}{[]interface{}{7}},
	}
	model, err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupMapToKubernetesProtectionGroupParams(modelMap)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(model.LabelIds, [][]int64{{193}, {1, 2}}) {
		t.Fatalf("LabelIds = %v", model.LabelIds)
	}
	if !reflect.DeepEqual(model.ExcludeLabelIds, [][]int64{{7}}) {
		t.Fatalf("ExcludeLabelIds = %v", model.ExcludeLabelIds)
	}
}

func TestKubernetesLabelIdsSchemaIsNested(t *testing.T) {
	kp := backuprecovery.ResourceIbmBackupRecoveryProtectionGroup().Schema["kubernetes_params"].Elem.(*schema.Resource).Schema
	for _, name := range []string{"label_ids", "exclude_label_ids"} {
		inner, ok := kp[name].Elem.(*schema.Schema)
		if !ok || inner.Type != schema.TypeList {
			t.Fatalf("%s must be a list of lists", name)
		}
	}
}

func TestKubernetesLabelNamesConflictsWith(t *testing.T) {
	kp := backuprecovery.ResourceIbmBackupRecoveryProtectionGroup().Schema["kubernetes_params"].Elem.(*schema.Resource).Schema
	cases := map[string]string{
		"label_names":         "kubernetes_params.0.label_ids",
		"exclude_label_names": "kubernetes_params.0.exclude_label_ids",
	}
	for name, want := range cases {
		if !kp[name].Optional || !reflect.DeepEqual(kp[name].ConflictsWith, []string{want}) {
			t.Fatalf("%s: Optional=%v ConflictsWith=%v, want [%s]", name, kp[name].Optional, kp[name].ConflictsWith, want)
		}
	}
}

func TestKubernetesLabelNamesRequireSourceID(t *testing.T) {
	names := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"names": cty.ListVal([]cty.Value{cty.StringVal("a:1")})})})
	build := func(attrs map[string]cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"kubernetes_params": cty.ListVal([]cty.Value{cty.ObjectVal(attrs)})})
	}
	nullNames := cty.NullVal(names.Type())
	for _, attr := range []string{"label_names", "exclude_label_names"} {
		other := "exclude_label_names"
		if attr == "exclude_label_names" {
			other = "label_names"
		}
		attrs := map[string]cty.Value{attr: names, other: nullNames, "source_id": cty.NullVal(cty.Number)}
		if err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupValidateLabelNamesSourceID(build(attrs)); err == nil {
			t.Fatalf("%s without source_id: expected error", attr)
		}
		attrs["source_id"] = cty.NumberIntVal(42)
		if err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupValidateLabelNamesSourceID(build(attrs)); err != nil {
			t.Fatalf("%s with source_id: unexpected error %v", attr, err)
		}
	}
	noNames := map[string]cty.Value{"label_names": nullNames, "exclude_label_names": nullNames, "source_id": cty.NullVal(cty.Number)}
	if err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupValidateLabelNamesSourceID(build(noNames)); err != nil {
		t.Fatalf("no names: unexpected error %v", err)
	}
}

func TestKubernetesLabelIdsReadBackIntoState(t *testing.T) {
	ids := [][]int64{{110490}, {1, 2}}
	model := &backuprecoveryv1.KubernetesProtectionGroupParams{LabelIds: ids, ExcludeLabelIds: [][]int64{{110489}}}
	modelMap, err := backuprecovery.ResourceIbmBackupRecoveryProtectionGroupKubernetesProtectionGroupParamsToMap(model)
	if err != nil {
		t.Fatal(err)
	}
	r := backuprecovery.ResourceIbmBackupRecoveryProtectionGroup()
	d := r.TestResourceData()
	if err := d.Set("kubernetes_params", []map[string]interface{}{modelMap}); err != nil {
		t.Fatalf("d.Set kubernetes_params: %v", err)
	}
	if got := d.Get("kubernetes_params.0.label_ids.0.0"); got != 110490 {
		t.Fatalf("label_ids.0.0 = %v", got)
	}
	if got := d.Get("kubernetes_params.0.label_ids.1.1"); got != 2 {
		t.Fatalf("label_ids.1.1 = %v", got)
	}
	if got := d.Get("kubernetes_params.0.exclude_label_ids.0.0"); got != 110489 {
		t.Fatalf("exclude_label_ids.0.0 = %v", got)
	}
}
