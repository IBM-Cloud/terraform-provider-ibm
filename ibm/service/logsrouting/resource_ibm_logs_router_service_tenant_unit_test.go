// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package logsrouting

import (
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/logs-router-go-sdk/ibmcloudlogsroutingv0"
	"github.com/go-openapi/strfmt"
)

func TestPickServiceTenantTarget(t *testing.T) {
	id1 := strfmt.UUID("66666666-7777-8888-9999-000000000000")
	id2 := strfmt.UUID("11111111-2222-3333-4444-555555555555")
	targets := []ibmcloudlogsroutingv0.TargetTypeIntf{
		&ibmcloudlogsroutingv0.TargetTypeLogs{ID: &id1, Name: core.StringPtr("a"), Parameters: &ibmcloudlogsroutingv0.TargetParametersTypeLogs{Host: core.StringPtr("h"), Port: core.Int64Ptr(3443)}},
		&ibmcloudlogsroutingv0.TargetTypeLogs{ID: &id2, Name: core.StringPtr("b")},
	}
	if got := pickServiceTenantTarget(targets, ""); got.Name.ValueString() != "a" || got.Port.ValueInt64() != 3443 {
		t.Errorf("first target: got %+v", got)
	}
	if got := pickServiceTenantTarget(targets, id2.String()); got.Name.ValueString() != "b" {
		t.Errorf("target by id: got %+v", got)
	}
	if got := pickServiceTenantTarget(nil, ""); got != nil {
		t.Errorf("no targets: got %+v", got)
	}
}
