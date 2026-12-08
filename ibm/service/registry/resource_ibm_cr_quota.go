// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package registry

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/IBM/container-registry-go-sdk/containerregistryv1"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	crDefaultStorageMegabytes int64 = 500
	crDefaultTrafficMegabytes int64 = 5120
)

var (
	_ resource.Resource                     = &crQuotaResource{}
	_ resource.ResourceWithConfigure        = &crQuotaResource{}
	_ resource.ResourceWithConfigValidators = &crQuotaResource{}
	_ resource.ResourceWithImportState      = &crQuotaResource{}
)

// NewCrQuotaResource manages only the quotas set in config and
// resets them to the service defaults (500 MB storage, 5120 MB traffic) on destroy.
func NewCrQuotaResource() resource.Resource {
	return &crQuotaResource{}
}

type crQuotaResource struct {
	client *containerregistryv1.ContainerRegistryV1
}

type crQuotaModel struct {
	ID               types.String `tfsdk:"id"`
	Endpoint         types.String `tfsdk:"endpoint"`
	StorageMegabytes types.Int64  `tfsdk:"storage_megabytes"`
	TrafficMegabytes types.Int64  `tfsdk:"traffic_megabytes"`
	ResetOnDestroy   types.Bool   `tfsdk:"reset_on_destroy"`
	StorageUsage     types.Int64  `tfsdk:"storage_usage_bytes"`
	TrafficUsage     types.Int64  `tfsdk:"traffic_usage_bytes"`
}

func (r *crQuotaResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cr_quota"
}

func (r *crQuotaResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the account-level storage and pull traffic quotas of IBM Cloud Container Registry in one registry region. Only the quotas you set are managed; the other one is left alone.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "The account ID and registry endpoint the quota belongs to.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Regional Container Registry API endpoint, for example 'us.icr.io' or 'https://private.de.icr.io'. Must be an https Container Registry host. Defaults to the endpoint the provider is configured with.",
				Validators:  []validator.String{crEndpointValidator{}},
				PlanModifiers: []planmodifier.String{
					// Runs first, so "us.icr.io" and "https://us.icr.io" never force a replace.
					endpointEquivalentModifier{},
					stringplanmodifier.RequiresReplace(),
				},
			},
			"storage_megabytes": schema.Int64Attribute{
				Optional:    true,
				Validators:  []validator.Int64{int64validator.AtLeast(-1)},
				Description: "Storage quota in megabytes. -1 means unlimited. Not managed when omitted.",
			},
			"traffic_megabytes": schema.Int64Attribute{
				Optional:    true,
				Validators:  []validator.Int64{int64validator.AtLeast(-1)},
				Description: "Pull traffic quota in megabytes per month. -1 means unlimited. Not managed when omitted.",
			},
			"reset_on_destroy": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "When true, destroy sets the managed quotas back to the service defaults (500 MB storage, 5120 MB traffic). Default: true.",
			},
			"storage_usage_bytes": schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Description:   "Current storage usage in bytes, as reported at the last refresh.",
			},
			"traffic_usage_bytes": schema.Int64Attribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Description:   "Current pull traffic usage in bytes, as reported at the last refresh.",
			},
		},
	}
}

// ConfigValidators makes a config with neither quota fail at plan time, instead of
// passing plan and then resetting both quotas during apply.
func (r *crQuotaResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.AtLeastOneOf(
			path.MatchRoot("storage_megabytes"),
			path.MatchRoot("traffic_megabytes"),
		),
	}
}

func (r *crQuotaResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, err := crClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Create Container Registry Client", err.Error())
		return
	}
	r.client = client
}

func (r *crQuotaResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan crQuotaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.StorageMegabytes.IsNull() && plan.TrafficMegabytes.IsNull() {
		resp.Diagnostics.AddError("Missing Quota", "Set at least one of storage_megabytes or traffic_megabytes.")
		return
	}

	client, err := crClientForEndpoint(r.client, plan.Endpoint)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Container Registry Endpoint", err.Error())
		return
	}
	if err := r.apply(ctx, client, plan.StorageMegabytes, plan.TrafficMegabytes); err != nil {
		resp.Diagnostics.AddError("Unable to Update Container Registry Quota", err.Error())
		return
	}

	account := ""
	if client.Account != nil {
		account = *client.Account
	}
	plan.ID = types.StringValue(fmt.Sprintf("%s/%s", account, client.Service.GetServiceURL()))
	r.refreshUsage(ctx, client, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *crQuotaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state crQuotaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := crClientForEndpoint(r.client, state.Endpoint)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Container Registry Endpoint", err.Error())
		return
	}

	quota, _, err := client.GetQuotaWithContext(ctx, client.NewGetQuotaOptions())
	if err != nil {
		resp.Diagnostics.AddError("Unable to Read Container Registry Quota", err.Error())
		return
	}
	// Only managed quotas are refreshed, so a quota set outside Terraform for the
	// other dimension never shows as drift.
	if quota != nil && quota.Limit != nil {
		if !state.StorageMegabytes.IsNull() && quota.Limit.StorageBytes != nil {
			state.StorageMegabytes = types.Int64Value(bytesToMegabytes(*quota.Limit.StorageBytes))
		}
		if !state.TrafficMegabytes.IsNull() && quota.Limit.TrafficBytes != nil {
			state.TrafficMegabytes = types.Int64Value(bytesToMegabytes(*quota.Limit.TrafficBytes))
		}
	}
	setUsage(quota, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *crQuotaResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state crQuotaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := crClientForEndpoint(r.client, plan.Endpoint)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Container Registry Endpoint", err.Error())
		return
	}

	storage, traffic := plan.StorageMegabytes, plan.TrafficMegabytes
	// A quota that was managed and is now removed from config goes back to its default.
	if storage.IsNull() && !state.StorageMegabytes.IsNull() && plan.ResetOnDestroy.ValueBool() {
		storage = types.Int64Value(crDefaultStorageMegabytes)
	}
	if traffic.IsNull() && !state.TrafficMegabytes.IsNull() && plan.ResetOnDestroy.ValueBool() {
		traffic = types.Int64Value(crDefaultTrafficMegabytes)
	}
	if err := r.apply(ctx, client, storage, traffic); err != nil {
		resp.Diagnostics.AddError("Unable to Update Container Registry Quota", err.Error())
		return
	}

	plan.ID = state.ID
	r.refreshUsage(ctx, client, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *crQuotaResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state crQuotaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !state.ResetOnDestroy.ValueBool() {
		return
	}
	client, err := crClientForEndpoint(r.client, state.Endpoint)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Container Registry Endpoint", err.Error())
		return
	}

	storage, traffic := types.Int64Null(), types.Int64Null()
	if !state.StorageMegabytes.IsNull() {
		storage = types.Int64Value(crDefaultStorageMegabytes)
	}
	if !state.TrafficMegabytes.IsNull() {
		traffic = types.Int64Value(crDefaultTrafficMegabytes)
	}
	if err := r.apply(ctx, client, storage, traffic); err != nil {
		resp.Diagnostics.AddError("Unable to Reset Container Registry Quota", err.Error())
	}
}

func (r *crQuotaResource) apply(ctx context.Context, client *containerregistryv1.ContainerRegistryV1, storage, traffic types.Int64) error {
	if storage.IsNull() && traffic.IsNull() {
		return nil
	}
	opts := client.NewUpdateQuotaOptions()
	if !storage.IsNull() {
		opts.SetStorageMegabytes(storage.ValueInt64())
	}
	if !traffic.IsNull() {
		opts.SetTrafficMegabytes(traffic.ValueInt64())
	}
	_, err := client.UpdateQuotaWithContext(ctx, opts)
	return err
}

func (r *crQuotaResource) refreshUsage(ctx context.Context, client *containerregistryv1.ContainerRegistryV1, model *crQuotaModel) {
	quota, _, err := client.GetQuotaWithContext(ctx, client.NewGetQuotaOptions())
	if err != nil {
		setUsage(nil, model)
		// Usage is informational only; a failed read must not fail the apply.
		return
	}
	setUsage(quota, model)
}

func setUsage(quota *containerregistryv1.Quota, model *crQuotaModel) {
	// Computed values must never be left unknown after apply.
	if model.StorageUsage.IsUnknown() {
		model.StorageUsage = types.Int64Value(0)
	}
	if model.TrafficUsage.IsUnknown() {
		model.TrafficUsage = types.Int64Value(0)
	}
	if quota == nil || quota.Usage == nil {
		return
	}
	if quota.Usage.StorageBytes != nil {
		model.StorageUsage = types.Int64Value(*quota.Usage.StorageBytes)
	}
	if quota.Usage.TrafficBytes != nil {
		model.TrafficUsage = types.Int64Value(*quota.Usage.TrafficBytes)
	}
}

// bytesToMegabytes converts an API limit back to the unit users configure.
// The API reports -1 for unlimited, which is kept as is.
func bytesToMegabytes(b int64) int64 {
	if b < 0 {
		return b
	}
	return b / (1024 * 1024)
}

// ImportState adopts quotas that already exist on the account.
//
// Import ID formats:
//
//	<endpoint>                 manage both storage and traffic
//	<endpoint>,storage         manage only storage
//	<endpoint>,traffic         manage only traffic
//
// The endpoint may be given with or without the scheme, for example
// "us.icr.io" or "https://us.icr.io". The quota values are read from the API.
func (r *crQuotaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	endpoint, storage, traffic, err := parseCrQuotaImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
		return
	}
	if err := validateCrEndpoint(endpoint); err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
		return
	}

	model := crQuotaModel{
		Endpoint:         types.StringValue(endpoint),
		StorageMegabytes: types.Int64Null(),
		TrafficMegabytes: types.Int64Null(),
		ResetOnDestroy:   types.BoolValue(true),
		StorageUsage:     types.Int64Value(0),
		TrafficUsage:     types.Int64Value(0),
		ID:               types.StringValue(endpoint),
	}
	// Read only refreshes quotas that are not null, so mark the imported ones
	// with a placeholder and let the Read that follows import fill in the real value.
	if storage {
		model.StorageMegabytes = types.Int64Value(0)
	}
	if traffic {
		model.TrafficMegabytes = types.Int64Value(0)
	}

	if client, cerr := crClientForEndpoint(r.client, model.Endpoint); cerr == nil {
		account := ""
		if client.Account != nil {
			account = *client.Account
		}
		model.ID = types.StringValue(fmt.Sprintf("%s/%s", account, client.Service.GetServiceURL()))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// parseCrQuotaImportID splits an import ID into the normalized endpoint and the
// quotas to manage. See ImportState for the accepted formats.
func parseCrQuotaImportID(id string) (endpoint string, storage, traffic bool, err error) {
	parts := strings.Split(strings.TrimSpace(id), ",")
	if len(parts) > 2 || strings.TrimSpace(parts[0]) == "" {
		return "", false, false, fmt.Errorf("expected <endpoint>, <endpoint>,storage or <endpoint>,traffic, got %q", id)
	}
	endpoint = normalizeCrEndpoint(strings.TrimSpace(parts[0]))
	if len(parts) == 1 {
		return endpoint, true, true, nil
	}
	switch strings.ToLower(strings.TrimSpace(parts[1])) {
	case "storage":
		return endpoint, true, false, nil
	case "traffic":
		return endpoint, false, true, nil
	default:
		return "", false, false, fmt.Errorf("quota selector must be storage or traffic, got %q", parts[1])
	}
}

// normalizeCrEndpoint adds https:// when no scheme is given and removes a trailing slash.
func normalizeCrEndpoint(endpoint string) string {
	e := strings.TrimSuffix(endpoint, "/")
	if strings.HasPrefix(e, "http://") || strings.HasPrefix(e, "https://") {
		return e
	}
	return "https://" + strings.TrimPrefix(e, "//")
}

// crEndpointHostPattern matches the public and private IBM Cloud Container
// Registry API hosts, for example icr.io, us.icr.io, jp2.icr.io and
// private.de.icr.io. It is the same pattern the terraform-ibm-container-registry
// module uses, so new regions do not need a provider change.
var crEndpointHostPattern = regexp.MustCompile(`^(private\.)?([a-z]{2}[0-9]?\.)?icr\.io$`)

// validateCrEndpoint rejects endpoints that are not an https Container Registry
// host. The SDK client sends the IAM bearer token with every request, so an
// endpoint set to any other host would hand that token to it, and http would
// send it in clear text. Test or mock endpoints are set with the
// IBMCLOUD_CR_API_ENDPOINT environment variable, which bypasses this attribute.
func validateCrEndpoint(endpoint string) error {
	u, err := url.Parse(normalizeCrEndpoint(endpoint))
	if err != nil {
		return fmt.Errorf("endpoint %q is not a valid URL: %w", endpoint, err)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("endpoint %q must use https, because the request carries an IAM token", endpoint)
	}
	if u.User != nil || u.Port() != "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("endpoint %q must be a bare host such as us.icr.io, with no user, port, path or query", endpoint)
	}
	if !crEndpointHostPattern.MatchString(strings.ToLower(u.Hostname())) {
		return fmt.Errorf("endpoint %q is not a Container Registry host; expected a host such as icr.io, us.icr.io or private.de.icr.io", endpoint)
	}
	return nil
}

// crEndpointValidator applies validateCrEndpoint at plan time.
type crEndpointValidator struct{}

func (v crEndpointValidator) Description(ctx context.Context) string {
	return "must be an https IBM Cloud Container Registry host, for example us.icr.io or private.de.icr.io"
}

func (v crEndpointValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v crEndpointValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := validateCrEndpoint(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Container Registry Endpoint", err.Error())
	}
}

// endpointEquivalentModifier keeps the state value when the configured endpoint
// points at the same URL in a different spelling. Without it, a config value of
// "us.icr.io" against a state value of "https://us.icr.io" (written by import)
// would force a replace, and the destroy half of that replace would reset the
// quota to the defaults.
type endpointEquivalentModifier struct{}

func (m endpointEquivalentModifier) Description(ctx context.Context) string {
	return "Treats endpoints that differ only in scheme or trailing slash as equal."
}

func (m endpointEquivalentModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m endpointEquivalentModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if normalizeCrEndpoint(req.PlanValue.ValueString()) == normalizeCrEndpoint(req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}
