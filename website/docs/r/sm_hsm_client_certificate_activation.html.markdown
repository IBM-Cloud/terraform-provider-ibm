---
layout: "ibm"
page_title: "IBM : ibm_sm_hsm_client_certificate_activation"
description: |-
  Manages sm_hsm_client_certificate_activation.
subcategory: "Secrets Manager"
---

# ibm_sm_hsm_client_certificate_activation

Upload the CA-signed certificate for an HSM client certificate and activate it with this resource. Create the client certificate with `ibm_sm_hsm_client_certificate` first and have its CSR signed. Only one client certificate can be active per destination at a time.

## Example Usage

```hcl
resource "ibm_sm_hsm_client_certificate_activation" "sm_hsm_client_certificate_activation_instance" {
  cert_id = "fa3d1234-0000-0000-0000-000000000001"
  destination_id = "b2c3d4e5-f6a7-8901-bcde-f12345678901"
  instance_id = "fe5c5c27-3e44-474a-9484-55892e12d6d1"
  signed_cert = file("signed_client_cert.pem")
}
```

## Argument Reference

You can specify the following arguments for this resource.

* `cert_id` - (Required, Forces new resource, String) Client certificate ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `destination_id` - (Required, Forces new resource, String) Destination ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `instance_id` - (Required, Forces new resource, String) Secrets Manager instance ID.
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `signed_cert` - (Required, String) Signed client certificate PEM.
* `region` - (Optional, Forces new resource, String) The region of the Secrets Manager instance. If not provided defaults to the region defined in the IBM provider configuration.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the sm_hsm_client_certificate_activation.
* `expires_at` - (String) Expiry date of the activated client certificate.
* `provisioning_state` - (String) Lifecycle state of the client certificate.
  * Constraints: Allowable values are: `csr_generated`, `inactive`, `active`.

~> **Note:** Destroying this resource only removes it from the Terraform state. It does not deactivate or delete the client certificate.

## Import

You can import the `ibm_sm_hsm_client_certificate_activation` resource by using `id`.
The `id` property can be formed from `instance_id`, `destination_id`, and `cert_id` in the following format:

<pre>
&lt;instance_id&gt;/&lt;destination_id&gt;/&lt;cert_id&gt;
</pre>
* `instance_id`: A string in the format `fe5c5c27-3e44-474a-9484-55892e12d6d1`. Secrets Manager instance ID.
* `destination_id`: A string in the format `b2c3d4e5-f6a7-8901-bcde-f12345678901`. Destination ID.
* `cert_id`: A string in the format `fa3d1234-0000-0000-0000-000000000001`. Client certificate ID.
For more information, see [the documentation](https://cloud.ibm.com/docs/secrets-manager).

# Syntax
<pre>
$ terraform import ibm_sm_hsm_client_certificate_activation.sm_hsm_client_certificate_activation &lt;instance_id&gt;/&lt;destination_id&gt;/&lt;cert_id&gt;
</pre>
