---
layout: "ibm"
page_title: "IBM : ibm_sm_hsm_path_reset"
description: |-
  Manages sm_hsm_path_reset.
subcategory: "Secrets Manager"
---

# ibm_sm_hsm_path_reset

Reset an HSM destination path to its initial pending state with this resource. A reset is allowed only when the path `provisioning_state` is `crn_already_in_use`, `approval_declined`, `completed`, or `vpe_provisioning_failed`. In any other state the service returns `409`. After a reset, you can build the path again with `ibm_sm_hsm_path_build`.

## Example Usage

```hcl
resource "ibm_sm_hsm_path_reset" "sm_hsm_path_reset_instance" {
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

* `id` - The unique identifier of the sm_hsm_path_reset. The ID is `<instance_id>/<destination_id>/<path_id>`.
* `href` - (String) URL of the path resource.
* `provisioning_state` - (String) Lifecycle state of the path.

## Notes

This resource only triggers the reset. Destroying it does not change the path.
