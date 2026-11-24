package kms

import (
	"context"
	"encoding/json"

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

// Populate KP Client using info from schema
//
// returns the KP Client, instanceCRN, and err
func initKPClient(d *schema.ResourceData, meta interface{}, instanceID string) (kpAPI *kp.IbmKeyProtectApiV2, instanceCRN *string, err error) {
	// var endpointType string

	// if v, ok := d.GetOk("endpoint_type"); ok {
	// 	endpointType = v.(string)
	// }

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

	kpAPI, err = meta.(conns.ClientSession).KeyManagementAPI()
	if err != nil {
		return nil, nil, err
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
				m["enabled"] = (*r.Rotation.Enabled)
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
