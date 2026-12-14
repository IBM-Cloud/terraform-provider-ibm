---
subcategory: 'Event Notifications'
layout: 'ibm'
page_title: 'IBM : ibm_en_domain'
description: |-
  Get information about an Event Notifications domain
---

# ibm_en_domain

Provides a read-only data source for an Event Notifications domain. You can then reference the fields of the data source in other resources within the same configuration using interpolation syntax.

## Example usage

```terraform
data "ibm_en_domain" "domain" {
  instance_guid = ibm_resource_instance.en_terraform_test_resource.guid
  domain_id     = ibm_en_domain.domain.domain_id
}
```

## Argument reference

Review the argument reference that you can specify for your data source.

- `instance_guid` - (Required, String) Unique identifier for IBM Cloud Event Notifications instance.

- `domain_id` - (Required, String) Unique identifier for the domain.

## Attribute reference

In addition to all argument references listed, you can access the following attribute references after your data source is created.

- `id` - The unique identifier of the domain, in the format `<instance_guid>/<domain_id>`.
- `domain` - (String) Name of the domain.
- `description` - (String) Description of the domain.
- `dkim_config` - (List) DNS TXT record configuration for DKIM domain verification.
  Nested schema for **dkim_config**:
  - `txt_name` - (String) TXT record name.
  - `txt_value` - (String) TXT record value.
- `dkim_verification` - (String) DKIM verification status.
- `spf_config` - (List) DNS TXT record configuration for SPF domain verification.
  Nested schema for **spf_config**:
  - `txt_name` - (String) TXT record name.
  - `txt_value` - (String) TXT record value.
- `spf_verification` - (String) SPF verification status.
- `en_auth_verification` - (Boolean) Whether the Event Notifications authentication verification is complete.
- `created_at` - (String) Created time.
- `updated_at` - (String) Last updated time.
