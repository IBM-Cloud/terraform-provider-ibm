package kms

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/go-sdk-core/v5/core"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
	rc "github.com/IBM/platform-services-go-sdk/resourcecontrollerv2"
	"github.com/go-openapi/strfmt"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

// wrapError returns a err
func wrapError(err error, msg string) error {
	return flex.FmtErrorf("[ERROR] %s: %s", msg, err)
}

// errorBody returns the HTTP error response body as ": <json>" for appending to an error message.
// The SDK error only holds the HTTP status text; the KMS reason code is only in the body.
// JSON bodies are in resp.Result, non-JSON bodies in resp.RawResult.
func errorBody(resp *core.DetailedResponse) string {
	if resp == nil {
		return ""
	}
	if len(resp.RawResult) > 0 {
		return ": " + string(resp.RawResult)
	}
	if resp.Result == nil {
		return ""
	}
	body, err := json.Marshal(resp.Result)
	if err != nil {
		return ""
	}
	return ": " + string(body)
}

const (
	endpointTypePrivate = "private"
	kmsHostLabel        = "kms"
)

// privateKMSURL inserts the "private" label before the region label of a KMS URL.
//
//	https://qa.us-south.kms.test.cloud.ibm.com -> https://qa.private.us-south.kms.test.cloud.ibm.com
//
// URLs that are already private, or have no "kms" host label, are returned unchanged.
func privateKMSURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	labels := strings.Split(u.Hostname(), ".")
	kmsIdx := slices.Index(labels, kmsHostLabel)
	if kmsIdx < 1 || slices.Contains(labels, endpointTypePrivate) {
		return rawURL, nil
	}
	labels = slices.Insert(labels, kmsIdx-1, endpointTypePrivate)
	host := strings.Join(labels, ".")
	if port := u.Port(); port != "" {
		host += ":" + port
	}
	u.Host = host
	return u.String(), nil
}

// initKPClient returns a Key Protect client for the given instance, along with
// the instance CRN. Use it for all Key Protect API/SDK calls in this package.
//
// If the resource sets endpoint_type to "private", the returned client is a
// clone that targets the private endpoint. The shared session client is left
// unchanged.
func initKPClient(d *schema.ResourceData, meta interface{}, instanceID string) (kpAPI *kp.IbmKeyProtectApiV2, instanceCRN *string, err error) {
	kpAPI, err = meta.(conns.ClientSession).KeyManagementAPI()
	if err != nil {
		return nil, nil, err
	}

	if v, ok := d.GetOk("endpoint_type"); ok && v.(string) == endpointTypePrivate {
		privateURL, err := privateKMSURL(kpAPI.GetServiceURL())
		if err != nil {
			return nil, nil, wrapError(err, "invalid KMS service URL")
		}
		// Clone so the shared session client keeps its original URL.
		kpAPI = kpAPI.Clone()
		if err := kpAPI.SetServiceURL(privateURL); err != nil {
			return nil, nil, err
		}
	}

	rsConClient, err := meta.(conns.ClientSession).ResourceControllerV2API()
	if err != nil {
		return nil, nil, err
	}
	resourceInstanceGet := rc.GetResourceInstanceOptions{
		ID: &instanceID,
	}

	instanceData, resp, err := rsConClient.GetResourceInstance(&resourceInstanceGet)
	if err != nil || instanceData == nil {
		return nil, nil, flex.FmtErrorf("[ERROR] Error retrieving resource instance: %s with resp code: %s", err, resp)
	}
	// extensions := instanceData.Extensions

	return kpAPI, instanceData.CRN, nil
}

// getPolicyRaw performs GET /keys/{id}/policies and returns the undecoded body.
// kp.GetPolicy cannot be used for this: it always decodes into the base
// GetKeyPoliciesOneOf, which drops the "rotation" field, and it does not set
// DetailedResponse.RawResult on success.
func getPolicyRaw(ctx context.Context, api *kp.IbmKeyProtectApiV2, opts *kp.GetPolicyOptions) (map[string]json.RawMessage, error) {
	builder := core.NewRequestBuilder(core.GET).WithContext(ctx)
	_, err := builder.ResolveRequestURL(api.Service.Options.URL, `/api/v2/keys/{id}/policies`, map[string]string{"id": *opts.ID})
	if err != nil {
		return nil, err
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Bluemix-Instance", *opts.BluemixInstance)
	if opts.XKmsKeyRing != nil {
		builder.AddHeader("X-Kms-Key-Ring", *opts.XKmsKeyRing)
	}
	if opts.Policy != nil {
		builder.AddQuery("policy", *opts.Policy)
	}
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if _, err := api.Service.Request(request, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// decodePolicies decodes the raw body from getPolicyRaw (GET /keys/{id}/policies)
// into the key policy type that matches its resources. This is for key
// policies only. For instance policies, see decodeInstancePolicies.
//
// The type depends on which policy fields every resource has:
//   - all rotation only: GetKeyPoliciesOneOfGetKeyPolicyRotation
//   - all dualAuthDelete only: GetKeyPoliciesOneOfGetKeyPolicyDualAuthDelete
//   - mixed, or no resources: GetKeyPoliciesOneOfGetMultipleKeyPolicies
//
// Use this instead of kp.GetPolicy, which always decodes into the base type
// and drops the "rotation" field.
func decodePolicies(raw map[string]json.RawMessage) (kp.GetKeyPoliciesOneOfIntf, error) {
	var res []map[string]json.RawMessage
	if err := json.Unmarshal(raw["resources"], &res); err != nil {
		return nil, err
	}

	allRotation, allDualAuth := len(res) > 0, len(res) > 0
	for _, r := range res {
		_, hasRotation := r["rotation"]
		_, hasDualAuth := r["dualAuthDelete"]
		if !hasRotation || hasDualAuth {
			allRotation = false
		}
		if !hasDualAuth || hasRotation {
			allDualAuth = false
		}
	}

	switch {
	case allRotation:
		var out *kp.GetKeyPoliciesOneOfGetKeyPolicyRotation
		err := kp.UnmarshalGetKeyPoliciesOneOfGetKeyPolicyRotation(raw, &out)
		return out, err
	case allDualAuth:
		var out *kp.GetKeyPoliciesOneOfGetKeyPolicyDualAuthDelete
		err := kp.UnmarshalGetKeyPoliciesOneOfGetKeyPolicyDualAuthDelete(raw, &out)
		return out, err
	default: // mixed, or empty
		var out *kp.GetKeyPoliciesOneOfGetMultipleKeyPolicies
		err := kp.UnmarshalGetKeyPoliciesOneOfGetMultipleKeyPolicies(raw, &out)
		return out, err
	}
}

func policyBase(id, crn, createdBy, updatedBy *string, created, updated *strfmt.DateTime) map[string]interface{} {
	m := map[string]interface{}{
		"id":         core.StringNilMapper(id),
		"crn":        core.StringNilMapper(crn),
		"created_by": core.StringNilMapper(createdBy),
		"updated_by": core.StringNilMapper(updatedBy),
	}
	if created != nil {
		m["creation_date"] = created.String()
	}
	if updated != nil {
		m["last_update_date"] = updated.String()
	}
	return m
}

func FlattenKeyPolicies(policies kp.GetKeyPoliciesOneOfIntf) []map[string]interface{} {
	rotationMap := make([]map[string]interface{}, 0, 1)
	dualAuthMap := make([]map[string]interface{}, 0, 1)
	switch p := policies.(type) {
	case *kp.GetKeyPoliciesOneOfGetKeyPolicyRotation:
		for _, r := range p.Resources {
			m := policyBase(r.ID, r.Crn, r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdateDate)
			if r.Rotation != nil {
				m["enabled"] = *r.Rotation.Enabled
				if r.Rotation.IntervalMonth != nil {
					m["interval_month"] = int(*r.Rotation.IntervalMonth)
				}
			}
			rotationMap = append(rotationMap, m)
		}
	case *kp.GetKeyPoliciesOneOfGetKeyPolicyDualAuthDelete:
		for _, r := range p.Resources {
			m := policyBase(r.ID, r.Crn, r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdateDate)
			if r.DualAuthDelete != nil {
				m["enabled"] = *r.DualAuthDelete.Enabled
			}
			dualAuthMap = append(dualAuthMap, m)
		}
	case *kp.GetKeyPoliciesOneOfGetMultipleKeyPolicies:
		for _, r := range p.Resources {
			m := policyBase(r.ID, r.Crn, r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdateDate)
			if r.Rotation != nil {
				m["enabled"] = *r.Rotation.Enabled
				if r.Rotation.IntervalMonth != nil {
					m["interval_month"] = int(*r.Rotation.IntervalMonth)
				}
				rotationMap = append(rotationMap, m)
			} else if r.DualAuthDelete != nil {
				m["enabled"] = *r.DualAuthDelete.Enabled
				dualAuthMap = append(dualAuthMap, m)
			}
		}
	}
	return []map[string]interface{}{{
		"rotation":         rotationMap,
		"dual_auth_delete": dualAuthMap,
	}}
}

// FlattenKeyIndividualPolicy flattens a single key policy resource into a map.
// It returns nil if the policy is of an unsupported type or has no rotation/dual auth data.
func FlattenKeyIndividualPolicy(policy interface{}) map[string]interface{} {
	switch r := policy.(type) {
	case *kp.GetKeyPolicyRotationResourcesItem:
		m := policyBase(r.ID, r.Crn, r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdateDate)
		if r.Rotation != nil {
			return withRotation(m, r.Rotation.Enabled, r.Rotation.IntervalMonth)
		}
	case *kp.GetKeyPoliciesOneOfGetKeyPolicyDualAuthDeleteResourcesItem:
		m := policyBase(r.ID, r.Crn, r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdateDate)
		if r.DualAuthDelete != nil {
			return withEnabled(m, r.DualAuthDelete.Enabled)
		}
	case *kp.GetMultipleKeyPoliciesResource:
		m := policyBase(r.ID, r.Crn, r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdateDate)
		if r.Rotation != nil {
			return withRotation(m, r.Rotation.Enabled, r.Rotation.IntervalMonth)
		}
		if r.DualAuthDelete != nil {
			return withEnabled(m, r.DualAuthDelete.Enabled)
		}
	}
	return nil
}

func withEnabled(m map[string]interface{}, enabled *bool) map[string]interface{} {
	if enabled != nil {
		m["enabled"] = *enabled
	}
	return m
}

func withRotation(m map[string]interface{}, enabled *bool, intervalMonth *int64) map[string]interface{} {
	if intervalMonth != nil {
		m["interval_month"] = int(*intervalMonth)
	}
	return withEnabled(m, enabled)
}

// FlattenInstancePolicy flattens a single instance policy resource into a map.
// It returns nil if the policy is of an unsupported type or has no policy data.
func FlattenInstancePolicy(policy interface{}) map[string]interface{} {
	switch r := policy.(type) {
	case *kp.GetInstancePolicyRotationResourcesItem:
		if r.PolicyData == nil {
			return nil
		}
		m := instancePolicyBase(r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdated)
		var interval *int64
		if r.PolicyData.Attributes != nil {
			interval = r.PolicyData.Attributes.IntervalMonth
		}
		return withRotation(m, r.PolicyData.Enabled, interval)
	case *kp.GetInstancePolicyDualAuthDeleteResourcesItem:
		if r.PolicyData == nil {
			return nil
		}
		m := instancePolicyBase(r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdated)
		return withEnabled(m, r.PolicyData.Enabled)
	case *kp.GetInstancePolicyMetricsResourcesItem:
		if r.PolicyData == nil {
			return nil
		}
		m := instancePolicyBase(r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdated)
		return withEnabled(m, r.PolicyData.Enabled)
	case *kp.GetInstancePoliciesOneOfGetInstancePolicyKeyCreateImportAccessResourcesItem:
		if r.PolicyData == nil {
			return nil
		}
		m := instancePolicyBase(r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdated)
		withEnabled(m, r.PolicyData.Enabled)
		if a := r.PolicyData.Attributes; a != nil {
			withKeyCreateImportAccess(m, a.CreateRootKey, a.CreateStandardKey, a.ImportRootKey, a.ImportStandardKey, a.EnforceToken)
		}
		return m
	case *kp.InstancePolicyResource:
		return flattenMultipleInstancePolicy(r)
	}
	return nil
}

func flattenMultipleInstancePolicy(r *kp.InstancePolicyResource) map[string]interface{} {
	if r.PolicyData == nil || r.PolicyType == nil {
		return nil
	}
	m := instancePolicyBase(r.CreatedBy, r.UpdatedBy, r.CreationDate, r.LastUpdated)
	a := r.PolicyData.Attributes
	switch *r.PolicyType {
	case kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Rotation:
		var interval *int64
		if a != nil {
			interval = a.IntervalMonth
		}
		return withRotation(m, r.PolicyData.Enabled, interval)
	case kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Dualauthdelete,
		kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Metrics:
		return withEnabled(m, r.PolicyData.Enabled)
	case kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Keycreateimportaccess:
		withEnabled(m, r.PolicyData.Enabled)
		if a != nil {
			withKeyCreateImportAccess(m, a.CreateRootKey, a.CreateStandardKey, a.ImportRootKey, a.ImportStandardKey, a.EnforceToken)
		}
		return m
	}
	return nil
}

func instancePolicyBase(createdBy, updatedBy *string, created, updated *strfmt.DateTime) map[string]interface{} {
	m := map[string]interface{}{
		"created_by": core.StringNilMapper(createdBy),
		"updated_by": core.StringNilMapper(updatedBy),
	}
	if created != nil {
		m["creation_date"] = created.String()
	}
	if updated != nil {
		m["last_updated"] = updated.String()
	}
	return m
}

func withKeyCreateImportAccess(m map[string]interface{}, createRoot, createStandard, importRoot, importStandard, enforceToken *bool) {
	attrs := map[string]*bool{
		"create_root_key":     createRoot,
		"create_standard_key": createStandard,
		"import_root_key":     importRoot,
		"import_standard_key": importStandard,
		"enforce_token":       enforceToken,
	}
	for k, v := range attrs {
		if v != nil {
			m[k] = *v
		}
	}
}

// getInstancePolicyRaw performs GET /instance/policies and returns the undecoded body.
// kp.GetInstancePolicyWithContext always decodes into the base GetInstancePoliciesOneOf,
// which drops every policy attribute except allowed_network.

func getInstancePolicyRaw(ctx context.Context, api *kp.IbmKeyProtectApiV2, opts *kp.GetInstancePolicyOptions) (map[string]json.RawMessage, *core.DetailedResponse, error) {
	builder := core.NewRequestBuilder(core.GET).WithContext(ctx)
	_, err := builder.ResolveRequestURL(api.Service.Options.URL, `/api/v2/instance/policies`, nil)
	if err != nil {
		return nil, nil, err
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Bluemix-Instance", *opts.BluemixInstance)
	if opts.Policy != nil {
		builder.AddQuery("policy", *opts.Policy)
	}
	request, err := builder.Build()
	if err != nil {
		return nil, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := api.Service.Request(request, &raw)
	if err != nil {
		return nil, resp, err
	}
	return raw, resp, nil
}

func decodeInstancePolicies(raw map[string]json.RawMessage) (*kp.GetInstancePoliciesOneOfGetMultipleInstancePolicies, error) {
	var out *kp.GetInstancePoliciesOneOfGetMultipleInstancePolicies
	err := kp.UnmarshalGetInstancePoliciesOneOfGetMultipleInstancePolicies(raw, &out)
	return out, err
}

// FlattenInstancePolicies groups the instance policies by schema attribute.
// Attributes for policy types not present in the response are omitted.
func FlattenInstancePolicies(policies *kp.GetInstancePoliciesOneOfGetMultipleInstancePolicies) map[string]interface{} {
	attrByType := map[string]string{
		kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Rotation:              "rotation",
		kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Dualauthdelete:        "dual_auth_delete",
		kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Metrics:               "metrics",
		kp.SetMultipleInstancePoliciesResourcesItem_PolicyType_Keycreateimportaccess: "key_create_import_access",
	}
	out := map[string]interface{}{}
	if policies == nil {
		return out
	}
	for i := range policies.Resources {
		r := &policies.Resources[i]
		if r.PolicyType == nil {
			continue
		}
		attr, ok := attrByType[*r.PolicyType]
		if !ok {
			continue
		}
		m := FlattenInstancePolicy(r)
		if m == nil {
			continue
		}
		list, _ := out[attr].([]map[string]interface{})
		out[attr] = append(list, m)
	}
	return out
}

const correlationIDHeader = "Correlation-Id"

// getKMSReasonCode extracts the first reason code from the KMS error response body if present.
// The Correlation-Id response header, when set, is always appended so failures can be traced:
// "<code>, Correlation-Id: <id>", or "Correlation-Id: <id>" when there is no reason code.
func getKMSReasonCode(resp *core.DetailedResponse) string {
	if resp == nil {
		return ""
	}
	code := kmsBodyReasonCode(resp)
	correlationID := resp.GetHeaders().Get(correlationIDHeader)
	if correlationID == "" {
		return code
	}
	suffix := correlationIDHeader + ": " + correlationID
	if code == "" {
		return suffix
	}
	return code + ", " + suffix
}

func kmsBodyReasonCode(resp *core.DetailedResponse) string {
	var errResp struct {
		Resources []struct {
			Reasons []struct {
				Code string `json:"code"`
			} `json:"reasons"`
		} `json:"resources"`
	}

	var data []byte
	if len(resp.RawResult) > 0 {
		data = resp.RawResult
	} else if resp.Result != nil {
		data, _ = json.Marshal(resp.Result)
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &errResp); err == nil {
			if len(errResp.Resources) > 0 && len(errResp.Resources[0].Reasons) > 0 {
				return errResp.Resources[0].Reasons[0].Code
			}
		}
	}
	return ""
}
