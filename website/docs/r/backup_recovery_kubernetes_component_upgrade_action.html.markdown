---
layout: "ibm"
page_title: "IBM : ibm_backup_recovery_kubernetes_component_upgrade_action"
description: |-
  Manages backup_recovery_kubernetes_component_upgrade_action.
subcategory: "IBM Backup Recovery API"
---

# ibm_backup_recovery_kubernetes_component_upgrade_action

Approve the pending component upgrades of a Kubernetes (IKS/ROKS) source with this resource. The action applies to sources registered with `upgrade_mode = "kAlwaysAsk"`.

## Example Usage

```hcl
resource "ibm_backup_recovery_kubernetes_component_upgrade_action" "backup_recovery_kubernetes_component_upgrade_action_instance" {
  action = "Approve"
  source_id = 8
  x_ibm_tenant_id = "tenantId"
}
```

## Argument Reference

You can specify the following arguments for this resource.

* `action` - (Required, Forces new resource, String) Specifies the action to perform. 'Approve' approves every component currently in 'kUpgradeAvailable' state. Approving individual components is not supported.
  * Constraints: Allowable values are: `Approve`.
* `source_id` - (Required, Forces new resource, Integer) Specifies the id of the registered Kubernetes cluster.
* `x_ibm_tenant_id` - (Required, Forces new resource, String) Specifies the unique id of the tenant.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the backup_recovery_kubernetes_component_upgrade_action. It is the `source_id`.
* `message` - (String) Specifies a message describing the result of the action.

~> **Note:** Approval only records the decision. The images are installed during a subsequent source refresh (see `ibm_backup_recovery_protection_source_refresh`). The request is rejected if the source is not configured for `kAlwaysAsk`, no upgrade is available for approval, the source refresh has not completed, or component management is already in progress.

## Import

This resource performs a one-time action and does not support import.
