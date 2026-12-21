---
subcategory: "Kubernetes Service"
layout: "ibm"
page_title: "IBM : ibm_container_vpc_worker_update"
description: |-
  Executes a zone-by-zone, resumable update of the outdated worker nodes of an IBM Cloud Kubernetes Service VPC cluster.
---

# ibm_container_vpc_worker_update

Use the `ibm_container_vpc_worker_update` action to replace the outdated worker nodes of an IBM Cloud Kubernetes Service or Red Hat OpenShift on IBM Cloud VPC cluster, one batch at a time.

A worker is outdated when its Kubernetes version differs from its target version, or when its operating system differs from the operating system of its worker pool. This is the same check that `update_all_workers` of `ibm_container_vpc_cluster` uses.

Every invocation selects only the workers that are still outdated. If a run stops, because of a failure or because `max_workers` is reached, invoking the action again continues with the remaining workers. The action keeps no state, so nothing has to be reset or untainted.

~> **Note** This action requires Terraform 1.14 or later.

## Example usage

### Zone-by-zone rollout with Kubernetes health checks

```terraform
data "ibm_container_cluster_config" "this" {
  cluster_name_id = ibm_container_vpc_cluster.this.id
  admin           = true
  endpoint_type   = "private"
  config_dir      = path.module
}

action "ibm_container_vpc_worker_update" "rollout" {
  config {
    cluster_name_id      = ibm_container_vpc_cluster.this.id
    worker_pools         = ["default"]
    order                = "zone"
    kube_config_path     = data.ibm_container_cluster_config.this.config_file_path
    wait_for_pdbs        = true
    drain                = "eviction"
    drain_timeout        = "15m"
    stabilization_period = "2m"
    max_workers          = 3
    timeout_per_worker   = "45m"
  }
}
```

### Preview the rollout

```terraform
action "ibm_container_vpc_worker_update" "preview" {
  config {
    cluster_name_id = ibm_container_vpc_cluster.this.id
    dry_run         = true
  }
}
```

### Replace a whole zone at a time

```terraform
action "ibm_container_vpc_worker_update" "zone_batches" {
  config {
    cluster_name_id = ibm_container_vpc_cluster.this.id
    order           = "zone"
    parallelism     = 3
  }
}
```

Invoke the action explicitly by using the `-invoke` flag.

```bash
terraform apply -invoke action.ibm_container_vpc_worker_update.rollout
```

The action can also run after a master update through `lifecycle.action_trigger` on another resource.

## Argument reference

Review the argument references that you can specify for the action configuration.

- `cluster_name_id` - (Required, String) The ID or name of the VPC cluster.
- `resource_group_id` - (Optional, String) The ID of the resource group of the cluster. If not specified, the default resource group of the account is used.
- `worker_pools` - (Optional, List of String) Names or IDs of the worker pools to update. If not specified, all worker pools are updated. The action fails if a listed pool does not exist.
- `order` - (Optional, String) The order in which workers are replaced. Supported values are `zone` and `api`. With `zone`, the workers of one zone are replaced before the next zone starts; zones are sorted by name and workers by ID. With `api`, workers are replaced in the order the API returns them, as `update_all_workers` does. The default value is `zone`.
- `parallelism` - (Optional, Integer) The number of workers replaced at the same time. A batch never contains workers of two different zones. Values greater than `1` require `order = "zone"`. The default value is `1`. Each batch takes that many workers of one zone down at once; single-replica pods that use zonal block storage are unavailable for the whole batch.
- `max_workers` - (Optional, Integer) The maximum number of workers replaced in one invocation. Use it to fit a long rollout into CI job limits or maintenance windows. If not specified, all outdated workers are replaced.
- `kube_config_path` - (Optional, String) Path to a kubeconfig file of the cluster. When set, the action waits for the new Kubernetes Nodes to be `Ready` after each batch. Required by `wait_for_pdbs` and by `drain = "eviction"`.
- `wait_for_pdbs` - (Optional, Boolean) If `true`, the action does not start when a PodDisruptionBudget has fewer healthy pods than desired, warns about PodDisruptionBudgets that allow 0 disruptions, and after each batch waits until every PodDisruptionBudget is healthy again. The default value is `false`.
- `drain` - (Optional, String) How a worker is drained before it is replaced. Supported values are `service` and `eviction`. With `service`, IBM Cloud Kubernetes Service drains the worker. With `eviction`, the action cordons the Nodes of the batch and evicts their pods through the Kubernetes Eviction API, which honours PodDisruptionBudgets, before the replacement starts. DaemonSet pods, mirror pods and finished pods are not evicted. The default value is `service`.
- `drain_timeout` - (Optional, String) The maximum time to evict the pods of one batch when `drain = "eviction"`, such as `15m`. When it runs out, the rollout stops, the Nodes are uncordoned, and the pods that could not be evicted are reported. The default value is `15m`.
- `stabilization_period` - (Optional, String) The time to wait after a batch is healthy before the next batch starts, such as `2m`. The default value is `0s`.
- `timeout_per_worker` - (Optional, String) The maximum time for one batch, from the replace request until the new workers are healthy and all checks pass, such as `45m`. The default value is `45m`.
- `dry_run` - (Optional, Boolean) If `true`, the action reports the ordered batches of workers that would be replaced and replaces nothing. The default value is `false`.

## Behavior

When invoked, this action performs the following steps:

1. Fails if the cluster master is still updating.
2. Selects the outdated workers of the selected worker pools, orders them, applies `max_workers`, and splits them into batches. With `dry_run = true`, reports the batches and stops here.
3. If `wait_for_pdbs` is `true`, fails if any PodDisruptionBudget is already below its desired healthy count.
4. For each batch:
   1. If `drain = "eviction"`, cordons the Nodes and evicts their pods within `drain_timeout`.
   2. Requests the replacement of each worker. The service deletes the old worker before it creates the new one.
   3. Waits for the old workers to be deleted and for the new workers to report a `normal` health state three times in a row.
   4. If `kube_config_path` is set, waits for the new Nodes to be `Ready`. If `wait_for_pdbs` is `true`, waits for every PodDisruptionBudget to be healthy.
   5. Waits for `stabilization_period` and reports progress.
5. On failure, stops and reports the batch, the worker and the step that failed. Invoke the action again to resume.

This action does not return output values.

## Related information

For more information about using Terraform actions, see the [HashiCorp documentation](https://developer.hashicorp.com/terraform/language/invoke-actions).
