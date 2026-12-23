---
layout: "ibm"
page_title: "IBM : ibm_sm_hsm_destination_health_check"
description: |-
  Manages sm_hsm_destination_health_check.
subcategory: "Secrets Manager"
---

# ibm_sm_hsm_destination_health_check

Run a health check on an HSM destination with this resource. The check covers all paths, HSM HA groups and client certificates of the destination. It runs asynchronously on the service, and Terraform waits until the destination health is evaluated.

## Example Usage

```hcl
resource "ibm_sm_hsm_destination_health_check" "sm_hsm_destination_health_check_instance" {
  destination_id = "b2c3d4e5-f6a7-8901-bcde-f12345678901"
  instance_id = "fe5c5c27-3e44-474a-9484-55892e12d6d1"
}
```

## Argument Reference

You can specify the following arguments for this resource.

* `destination_id` - (Required, Forces new resource, String) Destination ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `instance_id` - (Required, Forces new resource, String) Secrets Manager instance ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `region` - (Optional, Forces new resource, String) The region of the Secrets Manager instance. If not provided defaults to the region defined in the IBM provider configuration.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the sm_hsm_destination_health_check. The ID is `<instance_id>/<destination_id>`.
* `health_as_of` - (String) Timestamp of the destination health snapshot.
* `health_state` - (String) Evaluated destination health state after the check.
  * Constraints: Allowable values are: `healthy`, `degraded`, `unhealthy`.

~> **Note:** The resource is created successfully when the health check has produced a result. An `unhealthy` result still counts as success, because the health check completed. Check `health_state` to see the outcome. The resource fails if the health ends in `unknown` or `not_configured`.

~> **Note:** The health check runs when the resource is created. To run it again, replace the resource. Destroying it only removes it from the Terraform state. The service returns `409` if a health check or an apply is already in progress.

## Timeouts

The `ibm_sm_hsm_destination_health_check` resource provides the following [Timeouts](https://www.terraform.io/docs/language/resources/syntax.html) configuration options:

- **create**: The health check is considered `failed` when it has not completed after 10 minutes.
