---

subcategory: "VPC infrastructure"
layout: "ibm"
page_title: "IBM : lb_pool_members"
description: |-
  Manages all the members of an IBM load balancer pool.
---

# ibm_is_lb_pool_members
Create, update, or delete all the members of a VPC load balancer pool in a single request. Any change to the set of members results in one update of the load balancer, whatever the number of members changed. For more information, about load balancer pool members, see [Creating managed pools and instance groups](https://cloud.ibm.com/docs/vpc?topic=vpc-lbaas-integration-with-instance-groups).

~> **Note:** This resource manages the complete set of members of the pool. Members that are not in the configuration are removed from the pool, including members that exist before this resource is created. Do not use it for a pool whose members are managed by `ibm_is_lb_pool_member` or by an instance group, and use only one `ibm_is_lb_pool_members` resource for each pool.

**Note:** 
VPC infrastructure services are a regional specific based endpoint, by default targets to `us-south`. Please make sure to target right region in the provider block as shown in the `provider.tf` file, if VPC service is created in region other than `us-south`.

**provider.tf**

```terraform
provider "ibm" {
  region = "eu-gb"
}
```

## Example usage

### Sample to manage the members of an application load balancer pool.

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

### Sample to create the members from a list of IP addresses.

```terraform
resource "ibm_is_lb_pool_members" "example" {
  lb   = ibm_is_lb.example.id
  pool = ibm_is_lb_pool.example.pool_id

  dynamic "members" {
    for_each = toset(var.worker_ips)
    content {
      port           = 443
      target_address = members.value
    }
  }
}
```

### Sample to manage the members of a network load balancer pool.

```terraform
resource "ibm_is_lb_pool_members" "example" {
  lb   = ibm_is_lb.example.id
  pool = ibm_is_lb_pool.example.pool_id

  members {
    port      = 8080
    target_id = ibm_is_instance.example.id
  }
}
```

## Migrating from ibm_is_lb_pool_member

To move a pool to this resource without removing its members, import the pool into `ibm_is_lb_pool_members` and remove the `ibm_is_lb_pool_member` resources from the state without destroying them. The `removed` block needs Terraform v1.7.0 or later.

```terraform
import {
  to = ibm_is_lb_pool_members.example
  id = "<loadbalancer_ID>/<pool_ID>"
}

removed {
  from = ibm_is_lb_pool_member.example
  lifecycle {
    destroy = false
  }
}
```

## Timeouts
The `ibm_is_lb_pool_members` resource provides the following [Timeouts](https://www.terraform.io/docs/language/resources/syntax.html) configuration options:

- **create** - (Default 10 minutes) Used for creating the members.
- **update** - (Default 10 minutes) Used for updating the members.
- **delete** - (Default 10 minutes) Used for deleting the members.


## Argument reference
Review the argument references that you can specify for your resource. 

- `lb` - (Required, Forces new resource, String) The load balancer unique identifier.
- `pool` - (Required, Forces new resource, String) The load balancer pool unique identifier.
- `members` - (Optional, Set) The complete set of members of the pool. If no `members` block is specified, all the members are removed from the pool.

  Nested scheme for `members`:
  - `port` - (Required, Integer) The port number of the application running in the server member. Allowed values are `1` to `65535`.
  - `target_address` - (Optional, String) The IP address of the pool member. Exactly one of `target_address`, `target_id`, or `target_fqdn` must be set.
  - `target_id` - (Optional, String) The unique identifier for the virtual server instance or application load balancer pool member or subnet reserved ip. Exactly one of `target_address`, `target_id`, or `target_fqdn` must be set.
  - `target_fqdn` - (Optional, String) A fully qualified domain name (FQDN) for this pool member. The load balancer must have `fqdn_pool_members_supported` set to `true`. Exactly one of `target_address`, `target_id`, or `target_fqdn` must be set.
  - `weight` - (Optional, Integer) Weight of the server member. Applicable only if the pool algorithm is `weighted_round_robin`. Allowed values are `0` to `100`. Default: `50`.


## Attribute reference
In addition to all argument reference list, you can access the following attribute reference after your resource is created.

- `id` - (String) The unique identifier of the resource, in the format `<loadbalancer_ID>/<pool_ID>`.
- `related_crn` - (String) The CRN of the load balancer.

The health, provisioning status, and unique identifier of each member are available in the [`ibm_is_lb_pool_members`](../d/is_lb_pool_members.html) data source.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the `ibm_is_lb_pool_members` resource by using `id`.
The `id` property can be formed from `load balancer ID` and `pool ID`. For example:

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

If a member target has both an IP address and an identifier, such as a reserved IP, the import uses `target_address`. If your configuration uses `target_id` for that member, the first plan after the import shows an update.
