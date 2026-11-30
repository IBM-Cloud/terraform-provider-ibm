// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package backuprecovery_test

import (
	"reflect"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/backuprecovery"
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
