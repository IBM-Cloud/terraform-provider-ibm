// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package database

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func backupsPlanFill(ty cty.Type, v interface{}) cty.Value {
	if v == nil {
		return cty.NullVal(ty)
	}
	switch {
	case ty.IsObjectType():
		m := v.(map[string]interface{})
		out := map[string]cty.Value{}
		for k, at := range ty.AttributeTypes() {
			out[k] = backupsPlanFill(at, m[k])
		}
		return cty.ObjectVal(out)
	case ty.IsListType(), ty.IsSetType():
		var els []cty.Value
		for _, e := range v.([]interface{}) {
			els = append(els, backupsPlanFill(ty.ElementType(), e))
		}
		if ty.IsListType() {
			if len(els) == 0 {
				return cty.ListValEmpty(ty.ElementType())
			}
			return cty.ListVal(els)
		}
		if len(els) == 0 {
			return cty.SetValEmpty(ty.ElementType())
		}
		return cty.SetVal(els)
	case ty == cty.String:
		return cty.StringVal(v.(string))
	case ty == cty.Bool:
		return cty.BoolVal(v.(bool))
	}
	return cty.NullVal(ty)
}

func backupsPlanConfig(regions ...string) map[string]interface{} {
	var tg []interface{}
	for _, r := range regions {
		tg = append(tg, map[string]interface{}{"region": r})
	}
	return map[string]interface{}{
		"name": "x", "service": "databases-for-postgresql", "plan": "standard-gen2", "location": "eu-fr2",
		"backups": []interface{}{map[string]interface{}{
			"preserve": true,
			"automatic_backups": []interface{}{map[string]interface{}{
				"copy": []interface{}{map[string]interface{}{"enabled": true, "target": tg}},
			}},
		}},
	}
}

// TestBackupsCopyTargetThroughPlanAndApply drives the real plan and apply protocol for
// backups.automatic_backups.copy.target. It guards against the target becoming unknown at plan
// time (so it is never sent on create) and against region order causing a diff.
func TestBackupsCopyTargetThroughPlanAndApply(t *testing.T) {
	r := ResourceIBMDatabaseInstance()
	var saw string
	r.CreateContext = func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
		saw = fmt.Sprintf("%v", buildBackupsConfig(d, false))
		d.SetId("crn:x")
		// what the service would report back, in ITS order
		_ = d.Set("backups", flattenBackupsFromExtensions(map[string]interface{}{"dataservices": map[string]interface{}{"backups": map[string]interface{}{
			"preserve": true,
			"automatic_backups": map[string]interface{}{"copy": map[string]interface{}{"enabled": true,
				"target": []interface{}{map[string]interface{}{"region": "eu-de"}, map[string]interface{}{"region": "ca-mon"}}}},
		}}}))
		return nil
	}
	r.ReadContext = func(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics { return nil }
	srv := schema.NewGRPCProviderServer(&schema.Provider{ResourcesMap: map[string]*schema.Resource{"ibm_database": r}})
	ty := r.CoreConfigSchema().ImpliedType()
	enc := func(v cty.Value) *tfprotov5.DynamicValue {
		b, err := msgpack.Marshal(v, ty)
		require.NoError(t, err)
		return &tfprotov5.DynamicValue{MsgPack: b}
	}
	targetOf := func(v cty.Value) cty.Value {
		return v.GetAttr("backups").Index(cty.NumberIntVal(0)).GetAttr("automatic_backups").Index(cty.NumberIntVal(0)).GetAttr("copy").Index(cty.NumberIntVal(0)).GetAttr("target")
	}

	// 1. create with one region: the target must be known at plan time and sent on create
	cfg := backupsPlanFill(ty, backupsPlanConfig("eu-de"))
	plan, err := srv.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName: "ibm_database", PriorState: enc(cty.NullVal(ty)), ProposedNewState: enc(cfg), Config: enc(cfg)})
	require.NoError(t, err)
	pv, _ := msgpack.Unmarshal(plan.PlannedState.MsgPack, ty)
	require.True(t, targetOf(pv).IsWhollyKnown(), "target must be known at plan time, otherwise it is not sent on create")
	_, err = srv.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName: "ibm_database", PriorState: enc(cty.NullVal(ty)), PlannedState: plan.PlannedState, Config: enc(cfg)})
	require.NoError(t, err)
	require.Contains(t, saw, "eu-de")

	// 2. two regions, state holds API order [eu-de, ca-mon]; config lists them [ca-mon, eu-de]
	two := backupsPlanFill(ty, backupsPlanConfig("eu-de", "ca-mon"))
	plan2, _ := srv.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName: "ibm_database", PriorState: enc(cty.NullVal(ty)), ProposedNewState: enc(two), Config: enc(two)})
	ap, err := srv.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName: "ibm_database", PriorState: enc(cty.NullVal(ty)), PlannedState: plan2.PlannedState, Config: enc(two)})
	require.NoError(t, err)
	state, _ := msgpack.Unmarshal(ap.NewState.MsgPack, ty)

	reordered := backupsPlanFill(ty, backupsPlanConfig("ca-mon", "eu-de"))
	rp, err := srv.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName: "ibm_database", PriorState: enc(state), ProposedNewState: enc(reordered), Config: enc(reordered)})
	require.NoError(t, err)
	planned2, _ := msgpack.Unmarshal(rp.PlannedState.MsgPack, ty)
	require.True(t, planned2.GetAttr("backups").RawEquals(state.GetAttr("backups")), "reordered regions must give no diff")

	// 3. a real change must still be a diff
	changed := backupsPlanFill(ty, backupsPlanConfig("ca-mon", "us-south"))
	cp, _ := srv.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName: "ibm_database", PriorState: enc(state), ProposedNewState: enc(changed), Config: enc(changed)})
	pc, _ := msgpack.Unmarshal(cp.PlannedState.MsgPack, ty)
	require.False(t, pc.GetAttr("backups").RawEquals(state.GetAttr("backups")), "a real change must plan a diff")
}
