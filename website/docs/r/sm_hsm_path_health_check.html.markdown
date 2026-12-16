---
layout: "ibm"
page_title: "IBM : ibm_sm_hsm_path_health_check"
description: |-
  Manages sm_hsm_path_health_check.
subcategory: "Secrets Manager"
---

# ibm_sm_hsm_path_health_check

Run a health check on an HSM path and record the result with this resource. It can be used while the path is in the `provisioning` or `pending_approval` state to check its provisioning status.

## Example Usage

```hcl
resource "ibm_sm_hsm_path_health_check" "sm_hsm_path_health_check_instance" {
  destination_id = "b2c3d4e5-f6a7-8901-bcde-f12345678901"
  instance_id = "fe5c5c27-3e44-474a-9484-55892e12d6d1"
  path_id = "fa3d1234-0000-0000-0000-000000000001"
}
```

## Argument Reference

You can specify the following arguments for this resource.

* `destination_id` - (Required, Forces new resource, String) Destination ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `instance_id` - (Required, Forces new resource, String) Secrets Manager instance ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `path_id` - (Required, Forces new resource, String) Path ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `region` - (Optional, Forces new resource, String) The region of the Secrets Manager instance. If not provided defaults to the region defined in the IBM provider configuration.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the sm_hsm_path_health_check.
* `health_state` - (String) Latest health state of the path.
* `health_time_stamp` - (String) Timestamp of the health check that this resource ran when it was created.
* `provisioning_state` - (String) Current provisioning status of the path.

~> **Note:** The health check runs when the resource is created. To check again, replace the resource. Destroying it only removes it from the Terraform state.
