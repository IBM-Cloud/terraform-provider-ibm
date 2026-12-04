---
layout: "ibm"
page_title: "IBM : ibm_logs_router_service_tenant"
description: |-
  Manages a service level tenant of IBM Cloud Logs Routing.
subcategory: "IBM Cloud Logs Routing"
---

# ibm_logs_router_service_tenant

Create, update, and delete a service level tenant of IBM Cloud Logs Routing (V1 API). A service level tenant is created under an account level tenant (`ibm_logs_router_tenant`) and routes the platform logs of one service to one target.

## Example Usage

```hcl
resource "ibm_logs_router_service_tenant" "service_level_tenant" {
  region                  = "us-south"
  account_level_tenant_id = ibm_logs_router_tenant.account_level.id
  service_name            = "my-service"
  name                    = "my-service-us-south-s-tenant"

  target = {
    name         = "my-service-us-south-s-t-target"
    log_sink_crn = ibm_resource_instance.cloud_logs.crn
    host         = "<instance-id>.ingress.us-south.logs.cloud.ibm.com"
    port         = 3443
  }
}
```

## Argument Reference

* `region` - (Required, Forces new resource, String) The region of the Logs Routing endpoint where the tenant is created.
* `account_level_tenant_id` - (Required, Forces new resource, String) The ID of the account level tenant that owns the service level tenant.
* `service_name` - (Required, Forces new resource, String) The name of the service whose logs the tenant routes.
* `name` - (Required, String) The name of the tenant. 1 to 32 characters. It must be unique in the region.
* `target` - (Required, Object) The log sink that receives the logs of the service.
  * `name` - (Required, String) The name of the target. 1 to 32 characters.
  * `log_sink_crn` - (Required, Forces new resource, String) The CRN of the log sink, for example an IBM Cloud Logs instance.
  * `host` - (Required, String) The ingestion host of the log sink.
  * `port` - (Optional, Integer) The ingestion port of the log sink. The default is `3443`.

## Attribute Reference

In addition to all argument references listed, you can access the following attribute references after your resource is created.

* `id` - The ID of the service level tenant.
* `crn` - The CRN of the tenant.
* `etag` - The version identifier of the tenant.
* `created_at` - The time the tenant was created.
* `updated_at` - The time the tenant was last updated.
* `target.id` - The ID of the target.
* `target.type` - The type of the log sink, for example `logs`.
* `target.etag` - The version identifier of the target.

## Import

Import a service level tenant with an ID in the form `<region>/<account_level_tenant_id>/<service_name>/<tenant_id>`. The account level tenant and the service name are part of the ID because the tenant API does not return them.

```hcl
import {
  to = ibm_logs_router_service_tenant.service_level_tenant
  id = "us-south/<account_level_tenant_id>/my-service/<tenant_id>"
}
```

```bash
terraform import ibm_logs_router_service_tenant.service_level_tenant us-south/<account_level_tenant_id>/my-service/<tenant_id>
```
