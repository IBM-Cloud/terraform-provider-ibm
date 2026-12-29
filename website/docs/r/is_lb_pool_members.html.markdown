---
subcategory: "VPC infrastructure"
layout: "ibm"
page_title: "IBM : lb_pool_members"
description: |-
  Manages all members of an IBM load balancer pool.
---

# ibm_is_lb_pool_members
Manage the complete set of members of a VPC load balancer pool. For more information, see [Working with pools](https://cloud.ibm.com/docs/vpc?topic=vpc-nlb-pools).

~> **Note:** This resource owns every member of the pool. It removes members that are not in the configuration, including members that were added outside Terraform. Do not use it together with `ibm_is_lb_pool_member` for the same pool, or for a pool whose members are managed by an instance group or by a Kubernetes or OpenShift cluster.

**Note:**
VPC infrastructure services are a regional specific based endpoint, by default targets to `us-south`. Please make sure to target right region in the provider block as shown in the `provider.tf` file, if VPC service is created in region other than `us-south`.

**provider.tf**

```terraform
provider "ibm" {
  region = "eu-gb"
}
```

## Example usage

### Members with IP addresses

```terraform
resource "ibm_is_lb_pool_members" "example" {
  lb   = ibm_is_lb.example.id
  pool = ibm_is_lb_pool.example.pool_id

  members {
    port           = 8080
    target_address = "10.240.0.4"
    weight         = 60
  }
  members {
    port           = 8080
    target_address = "10.240.0.5"
    weight         = 40
  }
}
```

### One member for each virtual server instance

```terraform
resource "ibm_is_lb_pool_members" "example" {
  lb   = ibm_is_lb.example.id
  pool = ibm_is_lb_pool.example.pool_id

  dynamic "members" {
    for_each = ibm_is_instance.example
    content {
      port      = 8080
      target_id = members.value.id
    }
  }
}
```

### One pool for each load balancer in a nested map

```terraform
locals {
  alb_data = {
    lb1 = { target_address_backend = ["10.240.0.4", "10.240.0.5", "10.240.0.6"] }
    lb2 = { target_address_backend = ["10.240.64.4", "10.240.64.5"] }
  }
}

resource "ibm_is_lb_pool_members" "example" {
  for_each = local.alb_data

  lb   = ibm_is_lb.alb[each.key].id
  pool = ibm_is_lb_pool.alb_pool[each.key].pool_id

  dynamic "members" {
    for_each = each.value.target_address_backend
    content {
      port           = 443
      target_address = members.value
    }
  }
}
```

## Availability during an update
Every change is sent as one request with the complete list of members. The API keeps a member that has the same target and port, with the same ID, and changes its weight if needed. A member with a new port or a new target is a new member with a new ID, and the old one is removed. If the configuration already matches the pool, no request is sent.

The resource waits until the change is provisioned and the removed members are gone, but it does not wait for the health checks. If you change the port or the target of every member, the pool can be without a healthy member until the new members pass their health checks. To avoid this, add the new members in one apply, and remove the old ones in a second apply.

An update fails if a member ends in the `failed` status because of the update, or if a removed member is still in the pool afterwards. A member that was already `failed` before the update does not make the update fail.

If you change the algorithm of the pool, for example from `weighted_round_robin` to `round_robin` on an application load balancer, the API can reset the weights of the members to `50`. Run `terraform apply` a second time to set the weights again.

If the members are created but do not become ready, the resource reports a warning and not an error. An error would make Terraform delete and create all members in the next apply. To stop on this, check the status in a `check` block or a postcondition:

```terraform
lifecycle {
  postcondition {
    condition     = alltrue([for m in self.member_details : m.provisioning_status == "active"])
    error_message = "A load balancer pool member is not active."
  }
}
```

## Timeouts
The `ibm_is_lb_pool_members` resource provides the following [Timeouts](https://www.terraform.io/docs/language/resources/syntax.html) configuration options:

- **create** - (Default 30 minutes) Used for creating the members.
- **update** - (Default 30 minutes) Used for updating the members.
- **delete** - (Default 30 minutes) Used for deleting the members.

## Argument reference
Review the argument references that you can specify for your resource.

- `lb` - (Required, Forces new resource, String) The load balancer unique identifier.
- `pool` - (Required, Forces new resource, String) The load balancer pool unique identifier.
- `allow_empty` - (Optional, Boolean) Set to `true` to allow a pool without members. If it is not set, a configuration without `members` blocks is an error. This protects the pool if, for example, a `dynamic` block iterates over an empty list.
- `members` - (Optional, Set) The complete set of members of the pool.

  Nested scheme for `members`:
  - `port` - (Required, Integer) The port the member receives traffic on.
  - `target_address` - (Optional, String) The IP address of the member. Exactly one of `target_address`, `target_id`, or `target_fqdn` must be set.
  - `target_fqdn` - (Optional, String) The fully qualified domain name of the member. The load balancer must have `fqdn_pool_members_supported` set to `true`.
  - `target_id` - (Optional, String) The unique identifier of the virtual server instance, reserved IP, or application load balancer.
  - `weight` - (Optional, Integer) The weight of the member, from `0` to `100`. Default: `50`. The weight is always sent to the API. A private path network load balancer saves a weight but does not return it, unless the pool algorithm is `weighted_round_robin` or `weighted_forwarding`. Terraform would then show a change after every apply, so for such a load balancer a weight other than `50` is an error.

~> **Note:** The resource cannot be created for a pool that already has members. Import the pool members instead.

## Attribute reference
In addition to all argument reference list, you can access the following attribute reference after your resource is created.

- `id` - (String) The identifier of the resource, in the format `<loadbalancer_ID>/<pool_ID>`.
- `member_details` - (List) The members as returned by the API, ordered by `id`.

  Nested scheme for `member_details`:
  - `created_at` - (String) The date and time that the member was created.
  - `health` - (String) The health of the member.
  - `href` - (String) The member's canonical URL.
  - `id` - (String) The unique identifier of the member.
  - `port` - (Integer) The port of the member.
  - `provisioning_status` - (String) The provisioning status of the member.
  - `target_address` - (String) The IP address of the target, if there is one.
  - `target_fqdn` - (String) The fully qualified domain name of the target, if there is one.
  - `target_id` - (String) The unique identifier of the target, if there is one.
  - `weight` - (Integer) The weight of the member. It is `0` if the API returns no weight.
- `related_crn` - (String) The CRN of the load balancer.

## Import
In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the `ibm_is_lb_pool_members` resource by using `id`.
The `id` property is formed from `load balancer ID` and `pool ID`. For example:

```terraform
import {
  to = ibm_is_lb_pool_members.example
  id = "<loadbalancer_ID>/<pool_ID>"
}
```

Using `terraform import`. For example:

```console
% terraform import ibm_is_lb_pool_members.example <loadbalancer_ID>/<pool_ID>
```

## Migrating from ibm_is_lb_pool_member
Remove the `ibm_is_lb_pool_member` blocks, and add the following blocks with an `ibm_is_lb_pool_members` resource that lists the same members. This requires Terraform v1.7.0 or later. The members are not changed.

```terraform
removed {
  from = ibm_is_lb_pool_member.example
  lifecycle {
    destroy = false
  }
}

import {
  to = ibm_is_lb_pool_members.example
  id = "<loadbalancer_ID>/<pool_ID>"
}
```

Apply only if the plan shows one resource to import and nothing to add, change, or destroy.
