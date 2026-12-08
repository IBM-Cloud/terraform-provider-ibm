// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms_test

import (
	"strings"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/provider"
)

func TestAccIBMKpDataSource_basic(t *testing.T) {
	ds, ok := provider.Provider().DataSourcesMap["ibm_kp_key"]
	if !ok {
		t.Fatal("data source example_widget not found in provider")
	}
	if !strings.Contains(ds.DeprecationMessage, "Use data.ibm_kms_key instead.") {
		t.Errorf("unexpected data source deprecation message: %q", ds.DeprecationMessage)
	}
}
