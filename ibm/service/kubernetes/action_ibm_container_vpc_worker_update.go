// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kubernetes

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/IBM-Cloud/bluemix-go/api/container/containerv2"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	k8s "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	workerUpdateOrderZone = "zone"
	workerUpdateOrderAPI  = "api"

	workerUpdateDrainService  = "service"
	workerUpdateDrainEviction = "eviction"

	workerUpdateDefaultTimeout      = 45 * time.Minute
	workerUpdateDefaultDrainTimeout = 15 * time.Minute

	// workerIDNodeLabel is set by IBM Cloud Kubernetes Service on every Node and holds the worker ID.
	workerIDNodeLabel = "ibm-cloud.kubernetes.io/worker-id"

	workerUpdateInterval      = 10 * time.Second
	workerUpdateHealthyChecks = 3
	workerUpdateEvictInterval = 5 * time.Second
)

var (
	_ action.Action                   = &containerVpcWorkerUpdateAction{}
	_ action.ActionWithConfigure      = &containerVpcWorkerUpdateAction{}
	_ action.ActionWithValidateConfig = &containerVpcWorkerUpdateAction{}
)

func NewContainerVpcWorkerUpdateAction() action.Action {
	return &containerVpcWorkerUpdateAction{}
}

type containerVpcWorkerUpdateAction struct {
	clusterClient    containerv2.Clusters
	workerClient     containerv2.Workers
	workerPoolClient containerv2.WorkerPool
}

type workerUpdateModel struct {
	ClusterNameID       types.String `tfsdk:"cluster_name_id"`
	ResourceGroupID     types.String `tfsdk:"resource_group_id"`
	WorkerPools         types.List   `tfsdk:"worker_pools"`
	Order               types.String `tfsdk:"order"`
	Parallelism         types.Int64  `tfsdk:"parallelism"`
	MaxWorkers          types.Int64  `tfsdk:"max_workers"`
	KubeConfigPath      types.String `tfsdk:"kube_config_path"`
	WaitForPDBs         types.Bool   `tfsdk:"wait_for_pdbs"`
	Drain               types.String `tfsdk:"drain"`
	DrainTimeout        types.String `tfsdk:"drain_timeout"`
	StabilizationPeriod types.String `tfsdk:"stabilization_period"`
	TimeoutPerWorker    types.String `tfsdk:"timeout_per_worker"`
	DryRun              types.Bool   `tfsdk:"dry_run"`
}

// workerUpdateOptions is the parsed, defaulted form of workerUpdateModel.
type workerUpdateOptions struct {
	cluster             string
	target              containerv2.ClusterTargetHeader
	pools               []string
	order               string
	parallelism         int
	maxWorkers          int
	kubeConfigPath      string
	waitForPDBs         bool
	drain               string
	drainTimeout        time.Duration
	stabilizationPeriod time.Duration
	timeoutPerWorker    time.Duration
	dryRun              bool
}

func (a *containerVpcWorkerUpdateAction) Metadata(ctx context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "ibm_container_vpc_worker_update"
}

func (a *containerVpcWorkerUpdateAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Updates the outdated worker nodes of a VPC cluster one batch at a time. A worker is outdated when its Kubernetes version differs from the target version, or its operating system differs from its worker pool. Each invocation selects only outdated workers, so invoking the action again resumes a stopped rollout. Actions do not return output values.",
		Attributes: map[string]schema.Attribute{
			"cluster_name_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID or name of the VPC cluster.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the resource group of the cluster. If not specified, the default resource group of the account is used.",
			},
			"worker_pools": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Names or IDs of the worker pools to update. If not specified, all worker pools are updated.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "The order in which workers are replaced. `zone` replaces the workers of one zone before it moves to the next zone, with zones and workers sorted by name. `api` keeps the order returned by the API. Default: `zone`.",
				Validators: []validator.String{
					stringvalidator.OneOf(workerUpdateOrderZone, workerUpdateOrderAPI),
				},
			},
			"parallelism": schema.Int64Attribute{
				Optional:    true,
				Description: "The number of workers replaced at the same time. A batch never spans two zones. Values greater than 1 require `order = \"zone\"`. Default: 1.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"max_workers": schema.Int64Attribute{
				Optional:    true,
				Description: "The maximum number of workers replaced in one invocation. The next invocation continues with the workers that are still outdated. If not specified, all outdated workers are replaced.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"kube_config_path": schema.StringAttribute{
				Optional:    true,
				Description: "Path to a kubeconfig file of the cluster. When set, the action waits for the new Nodes to be `Ready` before it continues. Required by `wait_for_pdbs` and `drain = \"eviction\"`.",
			},
			"wait_for_pdbs": schema.BoolAttribute{
				Optional:    true,
				Description: "If true, the action fails before the first replacement when a PodDisruptionBudget has fewer healthy pods than desired, and after each batch it waits until every PodDisruptionBudget is healthy again. Requires `kube_config_path`. Default: false.",
			},
			"drain": schema.StringAttribute{
				Optional:    true,
				Description: "How a worker is drained before it is replaced. `service` leaves the drain to IBM Cloud Kubernetes Service. `eviction` cordons the Node and evicts its pods through the Kubernetes Eviction API, which honours PodDisruptionBudgets, before the replacement starts. Requires `kube_config_path` when `eviction`. Default: `service`.",
				Validators: []validator.String{
					stringvalidator.OneOf(workerUpdateDrainService, workerUpdateDrainEviction),
				},
			},
			"drain_timeout": schema.StringAttribute{
				Optional:    true,
				Description: "Maximum time to evict the pods of one batch when `drain = \"eviction\"`, for example `15m`. When it runs out, the rollout stops and the Nodes are uncordoned. Default: `15m`.",
				Validators: []validator.String{
					ValidDuration(),
				},
			},
			"stabilization_period": schema.StringAttribute{
				Optional:    true,
				Description: "Time to wait after a batch is healthy before the next batch starts, for example `2m`. Default: `0s`.",
				Validators: []validator.String{
					ValidDuration(),
				},
			},
			"timeout_per_worker": schema.StringAttribute{
				Optional:    true,
				Description: "Maximum time for one batch, from the replace request until the new workers are healthy, for example `45m`. Default: `45m`.",
				Validators: []validator.String{
					ValidDuration(),
				},
			},
			"dry_run": schema.BoolAttribute{
				Optional:    true,
				Description: "If true, the action reports the ordered list of workers that would be replaced and replaces nothing. Default: false.",
			},
		},
	}
}

func (a *containerVpcWorkerUpdateAction) ValidateConfig(ctx context.Context, req action.ValidateConfigRequest, resp *action.ValidateConfigResponse) {
	var config workerUpdateModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	kubeConfigSet := !config.KubeConfigPath.IsNull() && config.KubeConfigPath.ValueString() != ""
	kubeConfigKnown := !config.KubeConfigPath.IsUnknown()

	if kubeConfigKnown && !kubeConfigSet {
		if !config.WaitForPDBs.IsUnknown() && config.WaitForPDBs.ValueBool() {
			resp.Diagnostics.AddAttributeError(path.Root("wait_for_pdbs"), "Missing kube_config_path",
				"wait_for_pdbs = true requires kube_config_path.")
		}
		if !config.Drain.IsUnknown() && config.Drain.ValueString() == workerUpdateDrainEviction {
			resp.Diagnostics.AddAttributeError(path.Root("drain"), "Missing kube_config_path",
				"drain = \"eviction\" requires kube_config_path.")
		}
	}

	if !config.Parallelism.IsNull() && !config.Parallelism.IsUnknown() && config.Parallelism.ValueInt64() > 1 &&
		!config.Order.IsUnknown() && config.Order.ValueString() == workerUpdateOrderAPI {
		resp.Diagnostics.AddAttributeError(path.Root("parallelism"), "Invalid parallelism",
			"parallelism greater than 1 requires order = \"zone\", so that a batch never spans two zones.")
	}
}

func (a *containerVpcWorkerUpdateAction) Configure(ctx context.Context, req action.ConfigureRequest, resp *action.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	session, ok := req.ProviderData.(conns.ClientSession)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Provider Data Type",
			fmt.Sprintf("Expected conns.ClientSession, got: %T. The provider client session could not be established.", req.ProviderData),
		)
		return
	}

	vpcClient, err := session.VpcContainerAPI()
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create VPC Container Client",
			"An unexpected error occurred when creating the VPC Container client.\n\n"+
				"VPC Container Client Error: "+err.Error(),
		)
		return
	}

	a.clusterClient = vpcClient.Clusters()
	a.workerClient = vpcClient.Workers()
	a.workerPoolClient = vpcClient.WorkerPools()
}

func (a *containerVpcWorkerUpdateAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config workerUpdateModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts, diags := parseWorkerUpdateOptions(ctx, config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	progress := func(format string, args ...interface{}) {
		resp.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf(format, args...)})
	}

	// 1. Preflight: the master must not be updating.
	cls, err := a.clusterClient.GetCluster(opts.cluster, opts.target)
	if err != nil {
		resp.Diagnostics.AddError("Failed to Read Cluster",
			fmt.Sprintf("Failed to read cluster '%s': %s", opts.cluster, err))
		return
	}
	if masterIsUpdating(cls) {
		resp.Diagnostics.AddError("Cluster Master Is Updating",
			fmt.Sprintf("The master of cluster '%s' is still updating (version %q, state %q). Invoke the action again after the master update completes.",
				opts.cluster, cls.MasterKubeVersion, cls.Lifecycle.MasterState))
		return
	}
	clusterID := cls.ID
	if clusterID == "" {
		clusterID = opts.cluster
	}

	// 2. Select the outdated workers.
	pools, err := a.workerPoolClient.ListWorkerPools(clusterID, opts.target)
	if err != nil {
		resp.Diagnostics.AddError("Failed to List Worker Pools",
			fmt.Sprintf("Failed to list worker pools of cluster '%s': %s", opts.cluster, err))
		return
	}
	poolOS, err := selectWorkerPools(pools, opts.pools)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("worker_pools"), "Unknown Worker Pool", err.Error())
		return
	}

	workers, err := a.workerClient.ListWorkers(clusterID, false, opts.target)
	if err != nil {
		resp.Diagnostics.AddError("Failed to List Workers",
			fmt.Sprintf("Failed to list workers of cluster '%s': %s", opts.cluster, err))
		return
	}

	outdated := selectOutdatedWorkers(workers, poolOS)
	if len(outdated) == 0 {
		progress("No outdated workers found in cluster '%s'. Nothing to update.", opts.cluster)
		return
	}

	ordered := orderWorkers(outdated, opts.order)
	remaining := 0
	if opts.maxWorkers > 0 && len(ordered) > opts.maxWorkers {
		remaining = len(ordered) - opts.maxWorkers
		ordered = ordered[:opts.maxWorkers]
	}
	batches := batchWorkers(ordered, opts.order, opts.parallelism)

	// 3. dry_run: report the plan and exit.
	if opts.dryRun {
		progress("Dry run: %d outdated worker(s) would be replaced in cluster '%s' in %d batch(es):", len(ordered), opts.cluster, len(batches))
		for i, b := range batches {
			progress("  batch %d/%d: %s", i+1, len(batches), describeWorkers(b))
		}
		if remaining > 0 {
			progress("Dry run: %d more outdated worker(s) are left for later invocations because of max_workers.", remaining)
		}
		return
	}

	// 4. Optional Kubernetes checks.
	var clientset k8s.Interface
	if opts.kubeConfigPath != "" {
		clientset, err = newKubeClientset(opts.kubeConfigPath)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("kube_config_path"), "Invalid kubeconfig", err.Error())
			return
		}
	}
	if opts.waitForPDBs {
		blocked, zero, err := checkPDBs(ctx, clientset)
		if err != nil {
			resp.Diagnostics.AddError("Failed to Check PodDisruptionBudgets", err.Error())
			return
		}
		if len(blocked) > 0 {
			resp.Diagnostics.AddError("Cluster Is Degraded",
				fmt.Sprintf("These PodDisruptionBudgets have fewer healthy pods than desired, so the rollout does not start: %s", strings.Join(blocked, ", ")))
			return
		}
		if len(zero) > 0 {
			resp.Diagnostics.AddWarning("PodDisruptionBudgets Allow No Disruption",
				fmt.Sprintf("These PodDisruptionBudgets currently allow 0 disruptions and can stall the drain: %s", strings.Join(zero, ", ")))
		}
	}

	// 5. Replace batch by batch.
	known := make(map[string]bool, len(workers))
	for _, w := range workers {
		known[w.ID] = true
	}

	replaced := 0
	for i, batch := range batches {
		progress("Batch %d/%d: replacing %s", i+1, len(batches), describeWorkers(batch))
		newIDs, step, err := a.updateBatch(ctx, clusterID, opts, clientset, batch, known, progress)
		if err != nil {
			resp.Diagnostics.AddError("Worker Update Failed",
				fmt.Sprintf("Batch %d/%d (%s) failed at step %q: %s. %d worker(s) were replaced before the failure. Invoke the action again to resume with the workers that are still outdated.",
					i+1, len(batches), describeWorkers(batch), step, err, replaced))
			return
		}
		for _, id := range newIDs {
			known[id] = true
		}
		replaced += len(batch)
		progress("Batch %d/%d done: new worker(s) %s are healthy (%d/%d replaced).", i+1, len(batches), strings.Join(newIDs, ", "), replaced, len(ordered))

		if opts.stabilizationPeriod > 0 && i < len(batches)-1 {
			progress("Waiting %s for the cluster to stabilize...", opts.stabilizationPeriod)
			if err := sleepContext(ctx, opts.stabilizationPeriod); err != nil {
				resp.Diagnostics.AddError("Worker Update Interrupted", err.Error())
				return
			}
		}
	}

	if remaining > 0 {
		progress("Replaced %d worker(s) in cluster '%s'. %d outdated worker(s) remain; invoke the action again to continue.", replaced, opts.cluster, remaining)
		return
	}
	progress("All %d outdated worker(s) in cluster '%s' were replaced.", replaced, opts.cluster)
}

// updateBatch drains, replaces and waits for one batch. It returns the IDs of the new workers,
// or the name of the step that failed.
func (a *containerVpcWorkerUpdateAction) updateBatch(ctx context.Context, clusterID string, opts workerUpdateOptions, clientset k8s.Interface,
	batch []containerv2.Worker, known map[string]bool, progress func(string, ...interface{})) ([]string, string, error) {

	if opts.drain == workerUpdateDrainEviction {
		drainCtx, cancel := context.WithTimeout(ctx, opts.drainTimeout)
		err := drainWorkers(drainCtx, clientset, batch, progress)
		cancel()
		if err != nil {
			return nil, "drain", err
		}
	}

	batchCtx, cancel := context.WithTimeout(ctx, opts.timeoutPerWorker)
	defer cancel()

	for _, w := range batch {
		_, err := a.workerClient.ReplaceWokerNode(clusterID, w.ID, opts.target)
		// The API answers 204 No Content, which the client reports as EmptyResponseBody.
		if err != nil && !strings.Contains(err.Error(), "EmptyResponseBody") {
			return nil, "replace " + w.ID, err
		}
	}

	progress("Waiting for the old worker(s) to be deleted...")
	if err := a.waitForWorkersDeleted(batchCtx, clusterID, opts.target, batch); err != nil {
		return nil, "wait for delete", err
	}

	progress("Waiting for the new worker(s) to be healthy...")
	newIDs, err := a.waitForNewWorkersHealthy(batchCtx, clusterID, opts.target, batch, known)
	if err != nil {
		return nil, "wait for new worker", err
	}

	if clientset != nil {
		progress("Waiting for the new Node(s) to be Ready...")
		if err := waitForNodesReady(batchCtx, clientset, newIDs); err != nil {
			return newIDs, "wait for node ready", err
		}
	}
	if opts.waitForPDBs {
		progress("Waiting for all PodDisruptionBudgets to be healthy...")
		if err := waitForPDBsHealthy(batchCtx, clientset); err != nil {
			return newIDs, "wait for pdbs", err
		}
	}
	return newIDs, "", nil
}

func (a *containerVpcWorkerUpdateAction) waitForWorkersDeleted(ctx context.Context, clusterID string, target containerv2.ClusterTargetHeader, batch []containerv2.Worker) error {
	pending := make(map[string]bool, len(batch))
	for _, w := range batch {
		pending[w.ID] = true
	}
	return pollContext(ctx, workerUpdateInterval, func() (bool, error) {
		for id := range pending {
			w, err := a.workerClient.Get(clusterID, id, target)
			// A worker that cannot be read any more is treated as deleted, like the cluster resource does.
			if err != nil || w.LifeCycle.ActualState == "deleted" {
				delete(pending, id)
			}
		}
		return len(pending) == 0, nil
	}, func() string { return "still deleting: " + strings.Join(sortedKeys(pending), ", ") })
}

// waitForNewWorkersHealthy waits until, for every pool and zone of the batch, as many new workers exist
// as were replaced, and all of them report a normal health state several times in a row.
func (a *containerVpcWorkerUpdateAction) waitForNewWorkersHealthy(ctx context.Context, clusterID string, target containerv2.ClusterTargetHeader,
	batch []containerv2.Worker, known map[string]bool) ([]string, error) {

	expected := map[string]int{}
	for _, w := range batch {
		expected[poolZoneKey(w)]++
	}

	var newIDs []string
	healthyChecks := 0
	lastState := ""
	err := pollContext(ctx, workerUpdateInterval, func() (bool, error) {
		workers, err := a.workerClient.ListWorkers(clusterID, false, target)
		if err != nil {
			// Transient errors are retried until the batch timeout.
			lastState = err.Error()
			healthyChecks = 0
			return false, nil
		}
		newIDs, lastState = matchNewWorkers(workers, known, expected)
		if lastState != "" {
			healthyChecks = 0
			return false, nil
		}
		healthyChecks++
		return healthyChecks >= workerUpdateHealthyChecks, nil
	}, func() string { return lastState })
	return newIDs, err
}

// matchNewWorkers picks, per pool and zone, the new workers that replace the batch. It returns
// a non-empty reason while the new workers are missing or not yet healthy.
func matchNewWorkers(workers []containerv2.Worker, known map[string]bool, expected map[string]int) ([]string, string) {
	candidates := map[string][]containerv2.Worker{}
	for _, w := range workers {
		if known[w.ID] {
			continue
		}
		k := poolZoneKey(w)
		if _, ok := expected[k]; ok {
			candidates[k] = append(candidates[k], w)
		}
	}

	var ids []string
	var waiting []string
	for _, k := range sortedKeys(expected) {
		c := candidates[k]
		sort.Slice(c, func(i, j int) bool { return c[i].ID < c[j].ID })
		if len(c) < expected[k] {
			waiting = append(waiting, fmt.Sprintf("%d/%d new worker(s) in %s", len(c), expected[k], k))
			continue
		}
		for _, w := range c[:expected[k]] {
			ids = append(ids, w.ID)
			if w.Health.State != "normal" {
				waiting = append(waiting, fmt.Sprintf("worker %s health is %q", w.ID, w.Health.State))
			}
		}
	}
	return ids, strings.Join(waiting, "; ")
}

func parseWorkerUpdateOptions(ctx context.Context, config workerUpdateModel) (workerUpdateOptions, diag.Diagnostics) {
	var diags diag.Diagnostics
	opts := workerUpdateOptions{
		cluster:          config.ClusterNameID.ValueString(),
		order:            workerUpdateOrderZone,
		parallelism:      1,
		drain:            workerUpdateDrainService,
		drainTimeout:     workerUpdateDefaultDrainTimeout,
		timeoutPerWorker: workerUpdateDefaultTimeout,
		kubeConfigPath:   config.KubeConfigPath.ValueString(),
		waitForPDBs:      config.WaitForPDBs.ValueBool(),
		dryRun:           config.DryRun.ValueBool(),
	}
	if v := config.ResourceGroupID.ValueString(); v != "" {
		opts.target.ResourceGroup = v
	}
	if !config.WorkerPools.IsNull() && !config.WorkerPools.IsUnknown() {
		diags.Append(config.WorkerPools.ElementsAs(ctx, &opts.pools, false)...)
	}
	if v := config.Order.ValueString(); v != "" {
		opts.order = v
	}
	if !config.Parallelism.IsNull() {
		opts.parallelism = int(config.Parallelism.ValueInt64())
	}
	if !config.MaxWorkers.IsNull() {
		opts.maxWorkers = int(config.MaxWorkers.ValueInt64())
	}
	if v := config.Drain.ValueString(); v != "" {
		opts.drain = v
	}

	parse := func(attr string, v types.String, dst *time.Duration) {
		if v.IsNull() || v.ValueString() == "" {
			return
		}
		d, err := time.ParseDuration(v.ValueString())
		if err != nil {
			diags.AddAttributeError(path.Root(attr), "Invalid Timeout Format", err.Error())
			return
		}
		*dst = d
	}
	parse("drain_timeout", config.DrainTimeout, &opts.drainTimeout)
	parse("stabilization_period", config.StabilizationPeriod, &opts.stabilizationPeriod)
	parse("timeout_per_worker", config.TimeoutPerWorker, &opts.timeoutPerWorker)

	// Repeat the cross-attribute checks: values unknown at validation time are known now.
	if opts.kubeConfigPath == "" && (opts.waitForPDBs || opts.drain == workerUpdateDrainEviction) {
		diags.AddAttributeError(path.Root("kube_config_path"), "Missing kube_config_path",
			"wait_for_pdbs = true and drain = \"eviction\" require kube_config_path.")
	}
	if opts.parallelism > 1 && opts.order != workerUpdateOrderZone {
		diags.AddAttributeError(path.Root("parallelism"), "Invalid parallelism",
			"parallelism greater than 1 requires order = \"zone\".")
	}
	return opts, diags
}

func masterIsUpdating(cls *containerv2.ClusterInfo) bool {
	if cls == nil {
		return false
	}
	if strings.Contains(cls.MasterKubeVersion, "(pending)") {
		return true
	}
	switch strings.ToLower(cls.Lifecycle.MasterState) {
	case "deploying", "updating":
		return true
	}
	return false
}

// selectWorkerPools returns the operating system of each selected pool, keyed by pool ID.
// An empty selection means all pools. Each selected entry may be a pool name or ID.
func selectWorkerPools(pools []containerv2.GetWorkerPoolResponse, selected []string) (map[string]string, error) {
	all := len(selected) == 0
	want := map[string]bool{}
	for _, s := range selected {
		want[s] = true
	}
	result := map[string]string{}
	for _, p := range pools {
		if all || want[p.ID] || want[p.PoolName] {
			result[p.ID] = p.OperatingSystem
			delete(want, p.ID)
			delete(want, p.PoolName)
		}
	}
	if len(want) > 0 {
		return nil, fmt.Errorf("worker pool(s) not found in the cluster: %s", strings.Join(sortedKeys(want), ", "))
	}
	return result, nil
}

// selectOutdatedWorkers uses the same check as the update loop of ibm_container_vpc_cluster,
// limited to the selected pools and to workers that are not already being deleted.
func selectOutdatedWorkers(workers []containerv2.Worker, poolOS map[string]string) []containerv2.Worker {
	var out []containerv2.Worker
	for _, w := range workers {
		wantOS, ok := poolOS[w.PoolID]
		if !ok {
			continue
		}
		switch w.LifeCycle.ActualState {
		case "deleting", "deleted":
			continue
		}
		if w.KubeVersion.Actual != w.KubeVersion.Target || (wantOS != "" && w.LifeCycle.ActualOperatingSystem != wantOS) {
			out = append(out, w)
		}
	}
	return out
}

func orderWorkers(workers []containerv2.Worker, order string) []containerv2.Worker {
	out := append([]containerv2.Worker(nil), workers...)
	if order == workerUpdateOrderZone {
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Location != out[j].Location {
				return out[i].Location < out[j].Location
			}
			return out[i].ID < out[j].ID
		})
	}
	return out
}

// batchWorkers splits ordered workers into batches of at most parallelism workers.
// With zone order a batch never spans two zones.
func batchWorkers(workers []containerv2.Worker, order string, parallelism int) [][]containerv2.Worker {
	if parallelism < 1 {
		parallelism = 1
	}
	var batches [][]containerv2.Worker
	var cur []containerv2.Worker
	for _, w := range workers {
		if len(cur) > 0 && (len(cur) >= parallelism || (order == workerUpdateOrderZone && cur[0].Location != w.Location)) {
			batches = append(batches, cur)
			cur = nil
		}
		cur = append(cur, w)
	}
	if len(cur) > 0 {
		batches = append(batches, cur)
	}
	return batches
}

func describeWorkers(workers []containerv2.Worker) string {
	parts := make([]string, 0, len(workers))
	for _, w := range workers {
		parts = append(parts, fmt.Sprintf("%s (zone %s, pool %s, version %s -> %s)", w.ID, w.Location, w.PoolName, w.KubeVersion.Actual, w.KubeVersion.Target))
	}
	return strings.Join(parts, ", ")
}

func poolZoneKey(w containerv2.Worker) string {
	return fmt.Sprintf("pool %s zone %s", w.PoolID, w.Location)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// pollContext calls check every interval until it returns true, returns an error, or ctx ends.
// status describes what is still pending when ctx ends.
func pollContext(ctx context.Context, interval time.Duration, check func() (bool, error), status func() string) error {
	for {
		done, err := check()
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		select {
		case <-ctx.Done():
			if s := status(); s != "" {
				return fmt.Errorf("%s (%s)", ctx.Err(), s)
			}
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func newKubeClientset(kubeConfigPath string) (k8s.Interface, error) {
	config, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load kubeconfig %q: %s", kubeConfigPath, err)
	}
	clientset, err := k8s.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes client from %q: %s", kubeConfigPath, err)
	}
	return clientset, nil
}

// checkPDBs returns the PodDisruptionBudgets that are below their desired healthy count,
// and those that currently allow no disruption.
func checkPDBs(ctx context.Context, clientset k8s.Interface) (blocked, zero []string, err error) {
	pdbs, err := clientset.PolicyV1().PodDisruptionBudgets(metav1.NamespaceAll).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list PodDisruptionBudgets: %s", err)
	}
	for _, p := range pdbs.Items {
		name := p.Namespace + "/" + p.Name
		// Skip budgets the disruption controller has not processed yet.
		if p.Status.ObservedGeneration < p.Generation {
			continue
		}
		if p.Status.CurrentHealthy < p.Status.DesiredHealthy {
			blocked = append(blocked, fmt.Sprintf("%s (%d/%d healthy)", name, p.Status.CurrentHealthy, p.Status.DesiredHealthy))
		} else if p.Status.DisruptionsAllowed == 0 {
			zero = append(zero, name)
		}
	}
	return blocked, zero, nil
}

func waitForPDBsHealthy(ctx context.Context, clientset k8s.Interface) error {
	var last []string
	return pollContext(ctx, workerUpdateInterval, func() (bool, error) {
		blocked, _, err := checkPDBs(ctx, clientset)
		if err != nil {
			last = []string{err.Error()}
			return false, nil
		}
		last = blocked
		return len(blocked) == 0, nil
	}, func() string { return strings.Join(last, ", ") })
}

func findNodeForWorker(ctx context.Context, clientset k8s.Interface, workerID string) (*corev1.Node, error) {
	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{LabelSelector: workerIDNodeLabel + "=" + workerID})
	if err != nil {
		return nil, err
	}
	if len(nodes.Items) == 0 {
		return nil, nil
	}
	return &nodes.Items[0], nil
}

func nodeIsReady(n *corev1.Node) bool {
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func waitForNodesReady(ctx context.Context, clientset k8s.Interface, workerIDs []string) error {
	pending := map[string]bool{}
	for _, id := range workerIDs {
		pending[id] = true
	}
	return pollContext(ctx, workerUpdateInterval, func() (bool, error) {
		for id := range pending {
			n, err := findNodeForWorker(ctx, clientset, id)
			if err == nil && n != nil && nodeIsReady(n) {
				delete(pending, id)
			}
		}
		return len(pending) == 0, nil
	}, func() string { return "Node not Ready for worker(s): " + strings.Join(sortedKeys(pending), ", ") })
}

func setNodeUnschedulable(ctx context.Context, clientset k8s.Interface, node string, unschedulable bool) error {
	patch := []byte(fmt.Sprintf(`{"spec":{"unschedulable":%t}}`, unschedulable))
	_, err := clientset.CoreV1().Nodes().Patch(ctx, node, k8stypes.StrategicMergePatchType, patch, metav1.PatchOptions{})
	return err
}

// podNeedsEviction skips pods that a drain leaves alone: finished pods, mirror pods and DaemonSet pods.
func podNeedsEviction(p corev1.Pod) bool {
	if p.Status.Phase == corev1.PodSucceeded || p.Status.Phase == corev1.PodFailed {
		return false
	}
	if _, ok := p.Annotations[corev1.MirrorPodAnnotationKey]; ok {
		return false
	}
	for _, o := range p.OwnerReferences {
		if o.Kind == "DaemonSet" {
			return false
		}
	}
	return true
}

// drainWorkers cordons the Nodes of the batch and evicts their pods through the Eviction API.
// If ctx ends first, the Nodes are uncordoned and the pods that could not be evicted are reported.
func drainWorkers(ctx context.Context, clientset k8s.Interface, batch []containerv2.Worker, progress func(string, ...interface{})) (err error) {
	var nodes []string
	for _, w := range batch {
		n, ferr := findNodeForWorker(ctx, clientset, w.ID)
		if ferr != nil {
			return fmt.Errorf("failed to find the Node of worker %s: %s", w.ID, ferr)
		}
		if n == nil {
			// Nothing to drain: the worker has no Node, for example because it never joined.
			progress("Worker %s has no Node; skipping its drain.", w.ID)
			continue
		}
		nodes = append(nodes, n.Name)
	}

	defer func() {
		if err != nil {
			// Use a fresh context: ctx may already be done.
			for _, n := range nodes {
				_ = setNodeUnschedulable(context.Background(), clientset, n, false)
			}
		}
	}()

	for _, n := range nodes {
		if cerr := setNodeUnschedulable(ctx, clientset, n, true); cerr != nil {
			return fmt.Errorf("failed to cordon Node %s: %s", n, cerr)
		}
	}
	if len(nodes) > 0 {
		progress("Cordoned Node(s) %s; evicting pods...", strings.Join(nodes, ", "))
	}

	var lastReason map[string]string
	return pollContext(ctx, workerUpdateEvictInterval, func() (bool, error) {
		lastReason = map[string]string{}
		left := 0
		for _, n := range nodes {
			pods, lerr := clientset.CoreV1().Pods(metav1.NamespaceAll).List(ctx, metav1.ListOptions{FieldSelector: "spec.nodeName=" + n})
			if lerr != nil {
				lastReason["list "+n] = lerr.Error()
				left++
				continue
			}
			for _, p := range pods.Items {
				if !podNeedsEviction(p) {
					continue
				}
				left++
				key := p.Namespace + "/" + p.Name
				if p.DeletionTimestamp != nil {
					lastReason[key] = "terminating"
					continue
				}
				eerr := clientset.PolicyV1().Evictions(p.Namespace).Evict(ctx, &policyv1.Eviction{
					ObjectMeta: metav1.ObjectMeta{Name: p.Name, Namespace: p.Namespace},
				})
				switch {
				case eerr == nil, apierrors.IsNotFound(eerr):
					lastReason[key] = "evicting"
				case apierrors.IsTooManyRequests(eerr):
					// A PodDisruptionBudget blocks this eviction for now.
					lastReason[key] = "blocked by PodDisruptionBudget: " + eerr.Error()
				default:
					lastReason[key] = eerr.Error()
				}
			}
		}
		return left == 0, nil
	}, func() string {
		parts := make([]string, 0, len(lastReason))
		for _, k := range sortedKeys(lastReason) {
			parts = append(parts, k+": "+lastReason[k])
		}
		return "drain_timeout reached, pods not evicted: " + strings.Join(parts, "; ")
	})
}
