// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/validate"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The schemas look up their validators when they are built. This runs before the
// provider package, if it is linked into the test binary, sets the full dictionary.
func init() {
	validate.SetValidatorDict(validate.ValidatorDict{ResourceValidatorDictionary: map[string]*validate.ResourceValidator{
		"ibm_is_lb_pool_member":  ResourceIBMISLBPoolMemberValidator(),
		"ibm_is_lb_pool_members": ResourceIBMISLBPoolMembersValidator(),
	}})
}

type fakeLBMember struct {
	ID     string
	Port   int64
	Weight int64
	Target map[string]interface{}
	Status string
	// Deleted members stay listed as failed for Linger more list calls, or
	// for ever if Linger is negative.
	Deleted bool
	Linger  int
}

// fakeLBAPI is an in-memory load balancer with one pool. Each mutation makes the
// load balancer pending for a few polls, and a mutation in that time gets a 409.
type fakeLBAPI struct {
	sync.Mutex
	t             *testing.T
	algorithm     string
	instanceGroup bool
	refuseEmpty   bool
	lingerDeletes int    // list calls that a deleted member stays listed as failed, negative for ever
	newStatus     string // status of created members, active if empty
	gone          bool
	failNext      bool
	lbStatus      string
	reservedIPs   map[string]string // id -> address
	members       []*fakeLBMember
	pending       int
	nextID        int
	calls         []string
	lbGets        int
}

func (f *fakeLBAPI) take() []string {
	f.Lock()
	defer f.Unlock()
	calls := f.calls
	f.calls = nil
	return calls
}

func (f *fakeLBAPI) target(raw map[string]interface{}) map[string]interface{} {
	id, _ := raw["id"].(string)
	address, _ := raw["address"].(string)
	for reservedID, reservedAddress := range f.reservedIPs {
		if reservedID == id || reservedAddress == address {
			return map[string]interface{}{"id": reservedID, "address": reservedAddress, "href": "h", "name": "n", "resource_type": "subnet_reserved_ip"}
		}
	}
	return raw
}

func (f *fakeLBAPI) add(raw map[string]interface{}) *fakeLBMember {
	f.nextID++
	member := &fakeLBMember{ID: fmt.Sprintf("m%02d", f.nextID), Weight: 50, Status: "active", Port: int64(raw["port"].(float64)), Target: f.target(raw["target"].(map[string]interface{}))}
	if f.newStatus != "" {
		member.Status = f.newStatus
	}
	if weight, ok := raw["weight"]; ok {
		member.Weight = int64(weight.(float64))
	}
	f.members = append(f.members, member)
	return member
}

func (f *fakeLBAPI) json(m *fakeLBMember) map[string]interface{} {
	out := map[string]interface{}{"id": m.ID, "port": m.Port, "target": m.Target, "health": "ok", "href": "https://x/" + m.ID,
		"created_at": "2026-01-01T00:00:00Z", "provisioning_status": m.Status}
	if f.algorithm == "weighted_round_robin" {
		out["weight"] = m.Weight
	}
	return out
}

func (f *fakeLBAPI) list() map[string]interface{} {
	members := []interface{}{}
	kept := []*fakeLBMember{}
	for _, m := range f.members {
		if m.Deleted && m.Linger >= 0 {
			if m.Linger == 0 {
				continue
			}
			m.Linger--
		}
		kept = append(kept, m)
		members = append(members, f.json(m))
	}
	f.members = kept
	return map[string]interface{}{"members": members}
}

func (f *fakeLBAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	defer f.Unlock()
	reply := func(code int, body interface{}) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}
	fail := func(code int, message string) {
		reply(code, map[string]interface{}{"errors": []interface{}{map[string]interface{}{"code": "x", "message": message}}})
	}
	if f.gone {
		fail(404, "not found")
		return
	}
	path := strings.Trim(r.URL.Path, "/")
	body := map[string]interface{}{}
	if r.Method != http.MethodGet && r.Method != http.MethodDelete {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	if r.Method != http.MethodGet {
		encoded, _ := json.Marshal(body)
		f.calls = append(f.calls, strings.TrimSpace(r.Method+" "+strings.TrimPrefix(path, "load_balancers/lb1/pools/p1/")+" "+strings.TrimSuffix(string(encoded), "{}")))
		if f.pending > 0 {
			fail(409, "load balancer is updating")
			return
		}
		if f.failNext {
			f.failNext = false
			fail(500, "injected")
			return
		}
		all := []interface{}{body}
		if list, ok := body["members"].([]interface{}); ok {
			all = list
		}
		for _, item := range all {
			if _, ok := item.(map[string]interface{})["weight"]; ok && f.algorithm != "weighted_round_robin" {
				fail(400, "weight needs weighted_round_robin")
				return
			}
		}
	}
	switch {
	case path == "load_balancers/lb1":
		f.lbGets++
		status := f.lbStatus
		if f.pending > 0 {
			f.pending--
			status = "update_pending"
		}
		reply(200, map[string]interface{}{"id": "lb1", "crn": "crn:lb1", "provisioning_status": status})
	case path == "load_balancers/lb1/pools/p1":
		pool := map[string]interface{}{"id": "p1", "algorithm": f.algorithm, "provisioning_status": "active"}
		if f.instanceGroup {
			pool["instance_group"] = map[string]interface{}{"id": "ig1", "crn": "c", "href": "h", "name": "n"}
		}
		reply(200, pool)
	case strings.HasSuffix(path, "/members") && r.Method == http.MethodGet:
		reply(200, f.list())
	case strings.HasSuffix(path, "/members") && r.Method == http.MethodPut:
		list, ok := body["members"].([]interface{})
		if !ok || (len(list) == 0 && f.refuseEmpty) {
			fail(400, "members required")
			return
		}
		f.members = nil
		for _, item := range list {
			f.add(item.(map[string]interface{}))
		}
		f.pending = 2
		reply(202, f.list())
	case strings.HasSuffix(path, "/members") && r.Method == http.MethodPost:
		m := f.add(body)
		f.pending = 2
		reply(201, f.json(m))
	default:
		id := path[strings.LastIndex(path, "/")+1:]
		for i, m := range f.members {
			if m.ID != id {
				continue
			}
			switch r.Method {
			case http.MethodGet:
				reply(200, f.json(m))
				return
			case http.MethodPatch:
				if port, ok := body["port"]; ok {
					m.Port = int64(port.(float64))
				}
				if weight, ok := body["weight"]; ok {
					m.Weight = int64(weight.(float64))
				}
				if target, ok := body["target"]; ok {
					m.Target = f.target(target.(map[string]interface{}))
				}
				reply(200, f.json(m))
			case http.MethodDelete:
				if f.lingerDeletes != 0 {
					m.Status, m.Deleted, m.Linger = "failed", true, f.lingerDeletes
				} else {
					f.members = append(f.members[:i:i], f.members[i+1:]...)
				}
				reply(202, nil)
			}
			f.pending = 2
			return
		}
		fail(404, "member not found")
	}
}

type fakeLBSession struct {
	conns.ClientSession
	vpc *vpcv1.VpcV1
}

func (s fakeLBSession) VpcV1API() (*vpcv1.VpcV1, error) { return s.vpc, nil }

func newFakeLB(t *testing.T, algorithm string) (*fakeLBAPI, fakeLBSession) {
	delay, poll := lbSettlePostDelay, lbSettlePollInterval
	lbSettlePostDelay, lbSettlePollInterval = time.Millisecond, time.Millisecond
	t.Cleanup(func() { lbSettlePostDelay, lbSettlePollInterval = delay, poll })

	fake := &fakeLBAPI{t: t, algorithm: algorithm, lbStatus: "active", reservedIPs: map[string]string{"rip1": "10.0.0.9"}}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	client, err := vpcv1.NewVpcV1(&vpcv1.VpcV1Options{URL: server.URL, Authenticator: &core.NoAuthAuthenticator{}, Version: core.StringPtr("2026-01-01")})
	require.NoError(t, err)
	return fake, fakeLBSession{vpc: client}
}

func requireNoDiagErrors(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	require.False(t, diags.HasError(), "%v", diags)
}

func TestLBPoolMemberSchema(t *testing.T) {
	assert.NoError(t, ResourceIBMISLBPoolMember().InternalValidate(nil, true))
}

func lbSingleMemberData(t *testing.T, id string, raw map[string]interface{}) *schema.ResourceData {
	raw["lb"], raw["pool"] = "lb1", "p1"
	d := schema.TestResourceDataRaw(t, ResourceIBMISLBPoolMember().Schema, raw)
	d.SetId(id)
	return d
}

func TestLBPoolMemberLifecycle(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	d := lbSingleMemberData(t, "", map[string]interface{}{"port": 80, "target_address": "10.0.0.1"})
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberCreate(context.Background(), d, meta))
	assert.Equal(t, "lb1/p1/m01", d.Id())
	assert.Equal(t, "crn:lb1", d.Get("related_crn"))

	gets := fake.lbGets
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberRead(context.Background(), d, meta))
	assert.Equal(t, gets, fake.lbGets, "a refresh must not read the load balancer again")

	// Another member that is stuck does not block creating or deleting members.
	stuck := fake.add(map[string]interface{}{"port": 99.0, "target": map[string]interface{}{"address": "10.0.0.99"}})
	stuck.Status = "update_pending"
	other := lbSingleMemberData(t, "", map[string]interface{}{"port": 81, "target_address": "10.0.0.1"})
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberCreate(context.Background(), other, meta))
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberDelete(context.Background(), other, meta))

	// A failed member can be deleted.
	fake.members[0].Status = "failed"
	fake.take()
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberDelete(context.Background(), d, meta))
	assert.Equal(t, []string{"DELETE members/m01"}, fake.take())
	assert.Empty(t, d.Id())

	// A malformed ID gives an error instead of a panic.
	for _, id := range []string{"lb1", "lb1/p1", "lb1/p1/"} {
		d.SetId(id)
		assert.True(t, resourceIBMISLBPoolMemberUpdate(context.Background(), d, meta).HasError())
		assert.True(t, resourceIBMISLBPoolMemberDelete(context.Background(), d, meta).HasError())
	}
}

func TestLBPoolMemberUpdateSendsOnlyChanges(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	d := lbSingleMemberData(t, "", map[string]interface{}{"port": 80, "target_address": "10.0.0.1"})
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberCreate(context.Background(), d, meta))
	fake.take()

	// A weight in the request would be refused, because the pool does not use weights.
	resourceMember := ResourceIBMISLBPoolMember()
	config := terraform.NewResourceConfigRaw(map[string]interface{}{"lb": "lb1", "pool": "p1", "port": 81, "target_address": "10.0.0.1"})
	diff, err := resourceMember.Diff(context.Background(), d.State(), config, meta)
	require.NoError(t, err)
	_, diags := resourceMember.Apply(context.Background(), d.State(), diff, meta)
	requireNoDiagErrors(t, diags)
	assert.Equal(t, []string{`PATCH members/m01 {"port":81}`}, fake.take())
}

// The API can list a deleted member as failed for a few more seconds. The delete
// has to wait until the member is gone, and not stop with an error.
func TestLBPoolMemberDeleteWaitsForFailedMemberToDisappear(t *testing.T) {
	fake, meta := newFakeLB(t, "round_robin")
	d := lbSingleMemberData(t, "", map[string]interface{}{"port": 80, "target_address": "10.0.0.1"})
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberCreate(context.Background(), d, meta))

	fake.members[0].Status = "failed"
	fake.lingerDeletes = 3
	requireNoDiagErrors(t, resourceIBMISLBPoolMemberDelete(context.Background(), d, meta))
	assert.Empty(t, fake.members)
	assert.Empty(t, d.Id())
}
