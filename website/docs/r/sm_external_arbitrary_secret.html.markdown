---
layout: "ibm"
page_title: "IBM : ibm_sm_external_arbitrary_secret"
description: |-
  Creates a new version of an existing Secrets Manager arbitrary secret that is not managed by Terraform.
subcategory: "Secrets Manager"
---

# ibm_sm_external_arbitrary_secret

Creates a new version of an existing arbitrary secret in Secrets Manager, without managing the secret itself.

Use this resource when the secret is created and owned outside your Terraform configuration (for example by another module, another team, or the console), and you only need to put a new payload into it. It calls `POST /api/v2/secrets/{secret_id}/versions`.

Supported secret types: `arbitrary`.

!> **Warning:** Do not use this resource on a secret that is also managed by `ibm_sm_arbitrary_secret`. Every new version created by this resource changes the secret's current version, so `ibm_sm_arbitrary_secret` shows a change on the next plan for `payload` and `version_custom_metadata` (and `custom_metadata`, if set here). Applying that plan writes the old values back as another new version, and the two resources keep overwriting each other. If you must use both, see [Using with ibm_sm_arbitrary_secret](#using-with-ibm_sm_arbitrary_secret).

## Example Usage

### Basic Usage

```hcl
resource "ibm_sm_external_arbitrary_secret" "api_key" {
  instance_id = ibm_resource_instance.sm_instance.guid
  region      = "us-south"
  secret_id   = var.secret_id
  payload     = var.api_key

  version_custom_metadata = {
    source = "terraform"
  }
}
```

### Using with ibm_sm_arbitrary_secret

When the same secret is also managed by `ibm_sm_arbitrary_secret`, add `ignore_changes` to it so it does not revert the versions created by this resource.

```hcl
resource "ibm_sm_arbitrary_secret" "secret" {
  instance_id = ibm_resource_instance.sm_instance.guid
  region      = "us-south"
  name        = "example-secret"
  payload     = "initial-payload"

  lifecycle {
    ignore_changes = [payload, version_custom_metadata, custom_metadata]
  }
}

resource "ibm_sm_external_arbitrary_secret" "api_key" {
  instance_id = ibm_resource_instance.sm_instance.guid
  region      = "us-south"
  secret_id   = ibm_sm_arbitrary_secret.secret.secret_id
  payload     = var.api_key
}
```

## Lifecycle behavior

- **Create**: adds a new version to the secret. The new version becomes the current version.
- **Change**: all arguments force replacement. Changing `payload` (or any other argument) adds another new version. Older versions are kept by Secrets Manager.
- **Destroy**: removes the resource from Terraform state only. Nothing is deleted in Secrets Manager. The secret and all its versions stay as they are.
- **Drift**: if the secret or the version is deleted outside Terraform, the next plan creates a new version.

## Argument Reference

You can specify the following arguments for this resource.

* `instance_id` - (Required, Forces new resource, String) The GUID of the Secrets Manager instance.
* `region` - (Optional, Forces new resource, String) The region of the Secrets Manager instance. If not provided defaults to the region defined in the IBM provider configuration.
* `endpoint_type` - (Optional, String) - The endpoint type. If not provided the endpoint type is determined by the `visibility` argument provided in the provider configuration.
  * Constraints: Allowable values are: `private`, `public`.
* `secret_id` - (Required, Forces new resource, String) The ID of the existing secret. The secret must be of type `arbitrary`.
* `payload` - (Required, Forces new resource, String) The secret data to store in the new version. This value is sensitive.
* `custom_metadata` - (Optional, Forces new resource, Map) The secret metadata that a user can customize. It is sent with the new version and applied to the secret.
* `version_custom_metadata` - (Optional, Forces new resource, Map) The secret version metadata that a user can customize.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the secret version, in the format `<region>/<instance_id>/<secret_id>/<version_id>`.
* `secret_type` - (String) The secret type.
* `secret_name` - (String) The human-readable name of the secret.
* `secret_group_id` - (String) The ID of the secret group the secret belongs to.
* `created_by` - (String) The unique identifier of the entity that created the version.
* `created_at` - (String) The date when the version was created. The date format follows RFC 3339.
* `payload_available` - (Boolean) Indicates whether the secret payload is available in this version.

## Import

Import is not supported. Secrets Manager does not return a payload for a version in a way this resource can compare, so an imported version would always plan a replacement. Declare the resource and let it create a new version instead.
