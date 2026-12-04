// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package logsrouting

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/logs-router-go-sdk/ibmcloudlogsroutingv0"
	"github.com/go-openapi/strfmt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	serviceTenantResourceName = "ibm_logs_router_service_tenant"

	// serviceTenantCreateAPIVersion is the IBM-API-Version sent on the create
	// call. The other calls use the version of the logs-router-go-sdk.
	serviceTenantCreateAPIVersion = "2025-01-21"

	// Port of the Cloud Logs ingestion endpoint.
	serviceTenantDefaultPort = 3443
)

var (
	_ resource.Resource                = &serviceTenantResource{}
	_ resource.ResourceWithConfigure   = &serviceTenantResource{}
	_ resource.ResourceWithImportState = &serviceTenantResource{}
)

// NewLogsRouterServiceTenantResource returns the ibm_logs_router_service_tenant
// resource. A service level tenant is a V1 IBM Cloud Logs Routing tenant that
// is created under an account level tenant for one service
// (POST /v1/tenants/{account_level_tenant_id}/services). Read, update and delete
// use the regular V1 tenant and target calls.
func NewLogsRouterServiceTenantResource() resource.Resource {
	return &serviceTenantResource{}
}

type serviceTenantResource struct {
	meta conns.ClientSession
}

type serviceTenantModel struct {
	ID                   types.String              `tfsdk:"id"`
	Region               types.String              `tfsdk:"region"`
	AccountLevelTenantID types.String              `tfsdk:"account_level_tenant_id"`
	ServiceName          types.String              `tfsdk:"service_name"`
	Name                 types.String              `tfsdk:"name"`
	Target               *serviceTenantTargetModel `tfsdk:"target"`
	CRN                  types.String              `tfsdk:"crn"`
	Etag                 types.String              `tfsdk:"etag"`
	CreatedAt            types.String              `tfsdk:"created_at"`
	UpdatedAt            types.String              `tfsdk:"updated_at"`
}

type serviceTenantTargetModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	LogSinkCRN types.String `tfsdk:"log_sink_crn"`
	Host       types.String `tfsdk:"host"`
	Port       types.Int64  `tfsdk:"port"`
	Type       types.String `tfsdk:"type"`
	Etag       types.String `tfsdk:"etag"`
}

func (r *serviceTenantResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_logs_router_service_tenant"
}

func (r *serviceTenantResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}

	resp.Schema = schema.Schema{
		Description: "A service level tenant of IBM Cloud Logs Routing (V1). It is created under an account level tenant and routes the platform logs of one service to one target.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "The ID of the service level tenant.",
				PlanModifiers: keep,
			},
			"region": schema.StringAttribute{
				Required:      true,
				Description:   "The region of the Logs Routing endpoint where the tenant is created.",
				PlanModifiers: replace,
			},
			"account_level_tenant_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the account level tenant that owns the service level tenant.",
				PlanModifiers: replace,
			},
			"service_name": schema.StringAttribute{
				Required:      true,
				Description:   "The name of the service whose logs the tenant routes.",
				PlanModifiers: replace,
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the tenant. It must be unique in the region.",
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 32)},
			},
			"target": schema.SingleNestedAttribute{
				Required:    true,
				Description: "The log sink that receives the logs of the service.",
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Computed:      true,
						Description:   "The ID of the target.",
						PlanModifiers: keep,
					},
					"name": schema.StringAttribute{
						Required:    true,
						Description: "The name of the target. It must be unique in the tenant.",
						Validators:  []validator.String{stringvalidator.LengthBetween(1, 32)},
					},
					"log_sink_crn": schema.StringAttribute{
						Required:      true,
						Description:   "The CRN of the log sink, for example an IBM Cloud Logs instance.",
						PlanModifiers: replace,
					},
					"host": schema.StringAttribute{
						Required:    true,
						Description: "The ingestion host of the log sink.",
					},
					"port": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Default:     int64default.StaticInt64(serviceTenantDefaultPort),
						Description: "The ingestion port of the log sink.",
					},
					"type": schema.StringAttribute{
						Computed:      true,
						Description:   "The type of the log sink, for example logs.",
						PlanModifiers: keep,
					},
					"etag": schema.StringAttribute{
						Computed:    true,
						Description: "The version identifier of the target.",
					},
				},
			},
			"crn": schema.StringAttribute{
				Computed:      true,
				Description:   "The CRN of the tenant.",
				PlanModifiers: keep,
			},
			"etag": schema.StringAttribute{
				Computed:    true,
				Description: "The version identifier of the tenant.",
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "The time the tenant was created.",
				PlanModifiers: keep,
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "The time the tenant was last updated.",
			},
		},
	}
}

func (r *serviceTenantResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	meta, ok := req.ProviderData.(conns.ClientSession)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Expected conns.ClientSession, got %T.", req.ProviderData))
		return
	}
	r.meta = meta
}

// client returns a Logs Routing V1 client that points to the endpoint of the region.
func (r *serviceTenantResource) client(region string) (*ibmcloudlogsroutingv0.IBMCloudLogsRoutingV0, error) {
	if r.meta == nil {
		return nil, fmt.Errorf("the provider is not configured")
	}
	c, err := r.meta.IBMCloudLogsRoutingV0()
	if err != nil {
		return nil, err
	}
	bx, err := r.meta.BluemixSession()
	if err != nil {
		return nil, err
	}
	return cloneClientForRegion(c, bx, region), nil
}

func (r *serviceTenantResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serviceTenantModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := r.client(plan.Region.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Logs Routing client", err.Error())
		return
	}

	body := map[string]interface{}{
		"name":         plan.Name.ValueString(),
		"service_name": plan.ServiceName.ValueString(),
		"targets": []map[string]interface{}{
			{
				"name":         plan.Target.Name.ValueString(),
				"log_sink_crn": plan.Target.LogSinkCRN.ValueString(),
				"parameters": map[string]interface{}{
					"host": plan.Target.Host.ValueString(),
					"port": plan.Target.Port.ValueInt64(),
				},
			},
		},
	}

	accountID := ""
	if user, err := r.meta.BluemixUserDetails(); err == nil && user != nil {
		accountID = user.UserAccount
	}

	tenant, err := createServiceTenant(ctx, client, plan.AccountLevelTenantID.ValueString(), accountID, body)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Error creating %s", serviceTenantResourceName), err.Error())
		return
	}

	plan.ID = types.StringValue(tenant.ID.String())
	// Save the ID first, so a failed read does not leave an untracked tenant.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.ID)...)

	r.readInto(ctx, client, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// createServiceTenant calls POST /tenants/{account_level_tenant_id}/services.
// The logs-router-go-sdk has no method for this call, so the request is built
// with the core of the SDK. It uses the authenticator, retries and service URL
// of the SDK client.
func createServiceTenant(ctx context.Context, client *ibmcloudlogsroutingv0.IBMCloudLogsRoutingV0, accountLevelTenantID, accountID string, body map[string]interface{}) (*ibmcloudlogsroutingv0.Tenant, error) {
	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = client.GetEnableGzipCompression()
	_, err := builder.ResolveRequestURL(client.Service.Options.URL, `/tenants/{tenant_id}/services`, map[string]string{
		"tenant_id": accountLevelTenantID,
	})
	if err != nil {
		return nil, err
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")
	builder.AddHeader("IBM-API-Version", serviceTenantCreateAPIVersion)
	if accountID != "" {
		builder.AddHeader("Bss-Account-Id", accountID)
	}
	if _, err = builder.SetBodyContentJSON(body); err != nil {
		return nil, err
	}
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	var raw map[string]json.RawMessage
	_, err = client.Service.Request(request, &raw)
	if err != nil {
		return nil, fmt.Errorf("POST /tenants/%s/services failed: %w", accountLevelTenantID, err)
	}
	var tenant *ibmcloudlogsroutingv0.Tenant
	if err = core.UnmarshalModel(raw, "", &tenant, ibmcloudlogsroutingv0.UnmarshalTenant); err != nil {
		return nil, fmt.Errorf("unable to read the create response: %w", err)
	}
	if tenant == nil || tenant.ID == nil || tenant.ID.String() == "" {
		return nil, fmt.Errorf("the create response has no tenant id")
	}
	return tenant, nil
}

func (r *serviceTenantResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serviceTenantModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := r.client(state.Region.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Logs Routing client", err.Error())
		return
	}

	if found := r.readInto(ctx, client, &state, &resp.Diagnostics); !found {
		if !resp.Diagnostics.HasError() {
			resp.State.RemoveResource(ctx)
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// readInto reads the tenant and copies it to m. It returns false when the
// tenant does not exist or the read failed.
func (r *serviceTenantResource) readInto(ctx context.Context, client *ibmcloudlogsroutingv0.IBMCloudLogsRoutingV0, m *serviceTenantModel, diags *diag.Diagnostics) bool {
	tenantID := strfmt.UUID(m.ID.ValueString())
	opts := &ibmcloudlogsroutingv0.GetTenantDetailOptions{}
	opts.SetTenantID(&tenantID)
	opts.SetRegion(m.Region.ValueString())

	tenant, response, err := client.GetTenantDetailWithContextEndpoint(ctx, opts)
	if err != nil {
		if response != nil && response.StatusCode == 404 {
			log.Printf("[WARN] %s %s not found, removing it from the state", serviceTenantResourceName, m.ID.ValueString())
			return false
		}
		diags.AddError(fmt.Sprintf("Error reading %s %s", serviceTenantResourceName, m.ID.ValueString()), err.Error())
		return false
	}

	m.Name = types.StringPointerValue(tenant.Name)
	m.CRN = types.StringPointerValue(tenant.CRN)
	m.Etag = types.StringPointerValue(tenant.Etag)
	m.CreatedAt = types.StringPointerValue(tenant.CreatedAt)
	m.UpdatedAt = types.StringPointerValue(tenant.UpdatedAt)

	wantID := ""
	if m.Target != nil {
		wantID = m.Target.ID.ValueString()
	}
	target := pickServiceTenantTarget(tenant.Targets, wantID)
	if target == nil {
		diags.AddWarning(
			fmt.Sprintf("%s %s has no target", serviceTenantResourceName, m.ID.ValueString()),
			"The tenant has no target. Replace the resource (terraform apply -replace) to create it again with its target.",
		)
		m.Target = nil
		return true
	}
	m.Target = target
	return true
}

// pickServiceTenantTarget returns the target with the given ID, or the first
// target when the ID is empty or not found.
func pickServiceTenantTarget(targets []ibmcloudlogsroutingv0.TargetTypeIntf, wantID string) *serviceTenantTargetModel {
	var first *serviceTenantTargetModel
	for _, t := range targets {
		m := serviceTenantTargetFromSDK(t)
		if m == nil {
			continue
		}
		if first == nil {
			first = m
		}
		if wantID != "" && m.ID.ValueString() == wantID {
			return m
		}
	}
	return first
}

func serviceTenantTargetFromSDK(t ibmcloudlogsroutingv0.TargetTypeIntf) *serviceTenantTargetModel {
	m := &serviceTenantTargetModel{}
	var id *strfmt.UUID
	var host *string
	var port *int64
	switch v := t.(type) {
	case *ibmcloudlogsroutingv0.TargetTypeLogs:
		id, m.Name, m.LogSinkCRN = v.ID, types.StringPointerValue(v.Name), types.StringPointerValue(v.LogSinkCRN)
		m.Type, m.Etag = types.StringPointerValue(v.Type), types.StringPointerValue(v.Etag)
		if v.Parameters != nil {
			host, port = v.Parameters.Host, v.Parameters.Port
		}
	case *ibmcloudlogsroutingv0.TargetTypeLogDna:
		id, m.Name, m.LogSinkCRN = v.ID, types.StringPointerValue(v.Name), types.StringPointerValue(v.LogSinkCRN)
		m.Type, m.Etag = types.StringPointerValue(v.Type), types.StringPointerValue(v.Etag)
		if v.Parameters != nil {
			host, port = v.Parameters.Host, v.Parameters.Port
		}
	case *ibmcloudlogsroutingv0.TargetType:
		id, m.Name, m.LogSinkCRN = v.ID, types.StringPointerValue(v.Name), types.StringPointerValue(v.LogSinkCRN)
		m.Type, m.Etag = types.StringPointerValue(v.Type), types.StringPointerValue(v.Etag)
		if v.Parameters != nil {
			host, port = v.Parameters.Host, v.Parameters.Port
		}
	default:
		return nil
	}
	if id != nil {
		m.ID = types.StringValue(id.String())
	} else {
		m.ID = types.StringNull()
	}
	m.Host = types.StringPointerValue(host)
	m.Port = types.Int64PointerValue(port)
	return m
}

func (r *serviceTenantResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state serviceTenantModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := r.client(state.Region.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Logs Routing client", err.Error())
		return
	}
	tenantID := strfmt.UUID(state.ID.ValueString())

	if !plan.Name.Equal(state.Name) {
		opts := &ibmcloudlogsroutingv0.UpdateTenantOptions{}
		opts.SetTenantID(&tenantID)
		opts.SetRegion(state.Region.ValueString())
		opts.SetIfMatch(state.Etag.ValueString())
		opts.TenantPatch = map[string]interface{}{"name": plan.Name.ValueString()}
		if _, _, err := client.UpdateTenantWithContextEndpoint(ctx, opts); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Error updating the name of %s %s", serviceTenantResourceName, state.ID.ValueString()), err.Error())
			return
		}
	}

	if state.Target == nil || state.Target.ID.IsNull() || state.Target.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("%s %s has no target to update", serviceTenantResourceName, state.ID.ValueString()),
			"Replace the resource (terraform apply -replace) to create it again with its target.",
		)
		return
	}

	patch := map[string]interface{}{}
	if !plan.Target.Name.Equal(state.Target.Name) {
		patch["name"] = plan.Target.Name.ValueString()
	}
	if !plan.Target.Host.Equal(state.Target.Host) || !plan.Target.Port.Equal(state.Target.Port) {
		patch["parameters"] = map[string]interface{}{
			"host": plan.Target.Host.ValueString(),
			"port": plan.Target.Port.ValueInt64(),
		}
	}
	if len(patch) > 0 {
		targetID := strfmt.UUID(state.Target.ID.ValueString())
		opts := &ibmcloudlogsroutingv0.UpdateTargetOptions{}
		opts.SetTenantID(&tenantID)
		opts.SetTargetID(&targetID)
		opts.SetRegion(state.Region.ValueString())
		opts.SetIfMatch(state.Target.Etag.ValueString())
		opts.TargetTypePatch = patch
		if strings.Contains(state.Target.LogSinkCRN.ValueString(), ":logs:") {
			_, _, err = client.UpdateLogsTargetWithContextEndpoint(ctx, opts)
		} else {
			_, _, err = client.UpdateTargetWithContextEndpoint(ctx, opts)
		}
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Error updating the target of %s %s", serviceTenantResourceName, state.ID.ValueString()), err.Error())
			return
		}
	}

	plan.ID = state.ID
	plan.Target.ID = state.Target.ID
	if !r.readInto(ctx, client, &plan, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError(fmt.Sprintf("%s %s disappeared during the update", serviceTenantResourceName, state.ID.ValueString()), "")
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceTenantResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state serviceTenantModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := r.client(state.Region.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Logs Routing client", err.Error())
		return
	}

	tenantID := strfmt.UUID(state.ID.ValueString())
	opts := &ibmcloudlogsroutingv0.DeleteTenantOptions{}
	opts.SetTenantID(&tenantID)
	opts.SetRegion(state.Region.ValueString())
	response, err := client.DeleteTenantWithContextEndpoint(ctx, opts)
	if err != nil && (response == nil || response.StatusCode != 404) {
		resp.Diagnostics.AddError(fmt.Sprintf("Error deleting %s %s", serviceTenantResourceName, state.ID.ValueString()), err.Error())
	}
}

// ImportState takes an ID in the form
// <region>/<account_level_tenant_id>/<service_name>/<tenant_id>.
// The tenant API does not return the account level tenant or the service name,
// so they are part of the import ID.
func (r *serviceTenantResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 4 || parts[0] == "" || parts[1] == "" || parts[2] == "" || parts[3] == "" {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			fmt.Sprintf("Expected <region>/<account_level_tenant_id>/<service_name>/<tenant_id>, got %q.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("region"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("account_level_tenant_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_name"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[3])...)
}
