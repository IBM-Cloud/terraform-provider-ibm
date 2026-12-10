---
subcategory: "Key Management Service"
layout: "ibm"
page_title: "IBM : kms-key"
description: |-
  Manages an IBM hs-crypto or key-protect key.
---

# ibm_kms_key
Retrieves a single key from the Hyper Protect Crypto Services (HPCS) and Key Protect services by using the key ID or an alias. The region parameter in the `provider.tf` file must be set. If region parameter is not specified, `us-south` is used by default. If the region in the `provider.tf` file is different from the Key Protect instance, the instance cannot be retrieved by  Terraform and the  Terraform action fails. For more information, about hs-crypto or key-protect keys, see [getting started tutorial](https://cloud.ibm.com/docs/key-protect?topic=key-protect-getting-started-tutorial).

## Example usage

```terraform
data "ibm_kms_key" "test" {
  instance_id = "guid-of-keyprotect-or-hs-crypto-instance"
  key_id      = "id-of-key"
}
OR
data "ibm_kms_key" "test" {
  instance_id = "guid-of-keyprotect-or-hs-crypto-instance"
  alias       = "alias_name"
}
resource "ibm_cos_bucket" "smart-us-south" {
  bucket_name          = "atest-bucket"
  resource_instance_id = "cos-instance-id"
  region_location      = "us-south"
  storage_class        = "smart"
  kms_key_crn          = data.ibm_kms_key.test.crn
}
```

**Note**

1) Specify exactly one of `key_id` or `alias` to retrieve the key.
2) `limit` is deprecated and will be removed in the next major version.
3) `key_name` is populated from the retrieved key. It is not used to look up the key.


## Argument reference
Review the argument references that you can specify for your data source.  

- `alias` - (Optional, String) The alias of the key. Conflicts with `key_id`. You must specify exactly one of `key_id` or `alias`.
- `endpoint_type` - (Optional, String) The type of the public or private endpoint to be used for fetching the key. Allowed values: `public`, `private`. Default: `public`.
- `instance_id` - (Required, String) The Key Protect or HPCS instance GUID.
- `key_id` - (Optional, String) The ID of the key to be fetched. Conflicts with `alias`. You must specify exactly one of `key_id` or `alias`.
- `key_name` - (Optional, String) The name of the key. It is overwritten with the name of the retrieved key.
- `key_ring_id` - (Optional, String) The ID that identifies the key ring.
- `limit` - (Optional, Integer, **Deprecated**) This attribute will be removed in the next major version.

## Attribute reference
In addition to all argument reference list, you can access the following attribute references after your data source is created.

- `id` - (String) The unique identifier of the data source, in the format `<instance_id>/<key_id or alias>`.
- `aliases` - (List of String) The aliases associated with the key.
- `crn` - (String) The CRN of the key.
- `extractable` - (Boolean) If `false`, the key is a non-extractable root key used for wrap and unwrap actions. If `true`, the key is a standard key that you can store in your apps and services.
- `key_id` - (String) The ID of the key.
- `key_name` - (String) The name of the key.
- `key_ring_id` - (String) The ID of the key ring that the key belongs to.
- `policies` - (List) The policies associated with the key.

  Nested schema for `policies`:
  - `rotation` - (List) The key rotation policy.

    Nested schema for `rotation`:
    - `enabled` - (Boolean) If `true`, key rotation is enabled.
    - `interval_month` - (Integer) The key rotation interval in months.
  - `dual_auth_delete` - (List) The dual authorization delete policy.

    Nested schema for `dual_auth_delete`:
    - `auth_expiration` - (String) The expiration of the dual authorization delete authorization.
    - `enabled` - (Boolean) If `true`, a dual authorization delete policy is enabled on the key.
    - `set_key_deletion` - (Boolean) If `true`, the key is set for deletion.
