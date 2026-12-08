---
subcategory: "Container Registry"
layout: "ibm"
page_title: "IBM : ibm_cr_quota"
description: |-
  Manages IBM Cloud Container Registry storage and traffic quotas.
---

# ibm_cr_quota

Manages the account-level storage and pull traffic quotas of Container Registry in one region. Only the quotas you set are managed.

## Example usage

```terraform
resource "ibm_cr_quota" "quota" {
  endpoint          = "https://us.icr.io"
  storage_megabytes = 5120
  traffic_megabytes = 10240
}
```

## Argument reference

- `endpoint` - (Optional, Forces new resource, String) Regional Container Registry endpoint, for example `us.icr.io` or `https://private.de.icr.io`. A value without a scheme gets `https://`. Only `https` Container Registry hosts (`icr.io`, `<region>.icr.io`, `private.<region>.icr.io`) are accepted, because the request carries your IAM token. For a test or mock endpoint, set the `IBMCLOUD_CR_API_ENDPOINT` environment variable instead. Spellings of the same URL do not force a new resource. Defaults to the provider endpoint.
- `storage_megabytes` - (Optional, Integer) Storage quota in MB. `-1` means unlimited.
- `traffic_megabytes` - (Optional, Integer) Pull traffic quota in MB. `-1` means unlimited.
- `reset_on_destroy` - (Optional, Boolean) Reset managed quotas to the defaults (500 MB storage, 5120 MB traffic) on destroy. Default `true`.

At least one of `storage_megabytes` or `traffic_megabytes` must be set. This is checked at plan time. Both values must be `-1` or greater.

## Attribute reference

- `id` - Account ID and endpoint.
- `storage_usage_bytes` - Current storage usage in bytes.
- `traffic_usage_bytes` - Current pull traffic usage in bytes.

## Import

Import existing quotas with the registry endpoint, and optionally choose which quota to manage.

```
terraform import ibm_cr_quota.quota us.icr.io
terraform import ibm_cr_quota.storage us.icr.io,storage
terraform import ibm_cr_quota.traffic https://de.icr.io,traffic
```

Without a selector both quotas are managed. The values are read from the API.
