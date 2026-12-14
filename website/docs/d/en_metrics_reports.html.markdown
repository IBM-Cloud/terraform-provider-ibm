---
layout: "ibm"
page_title: "IBM : ibm_en_metrics_reports"
description: |-
  Get information about en_metrics_reports
subcategory: "Event Notifications API"
---

# ibm_en_metrics_reports

Provides a read-only data source to retrieve information about en_metrics_reports. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```hcl
data "ibm_en_metrics_reports" "en_metrics_reports" {
	gte = "gte"
	instance_id = "instance_id"
	lte = "lte"
}
```

## Argument Reference

You can specify the following arguments for this data source.

* `destination_id` - (Optional, List) Unique identifiers for Destinations (UUID v4 each). Multiple values allowed.
  * Constraints: The list items must match regular expression `/^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$/`. The maximum length is `100` items. The minimum length is `1` item.
* `destination_type` - (Optional, String) Destination type for which metrics are requested. Supported values: smtp_custom, smtp_interface. Required when querying metrics for custom email destinations.
  * Constraints: Allowable values are: `smtp_custom`, `smtp_interface`.
* `domain` - (Optional, List) Sending domains. Multiple values allowed.
  * Constraints: The list items must match regular expression `/^[A-Za-z0-9.\\-]+$/`. The maximum length is `100` items. The minimum length is `1` item.
* `email_from` - (Optional, String) Sender email address.
  * Constraints: The maximum length is `256` characters. The minimum length is `0` characters. The value must match regular expression `/[A-Za-z0-9\\._%+\\-]+@[A-Za-z0-9\\.\\-]+\\.[A-Za-z]{2,}/`.
* `email_to` - (Optional, String) Receiver email id.
  * Constraints: The maximum length is `256` characters. The minimum length is `0` characters. The value must match regular expression `/[A-Za-z0-9\\._%+\\-]+@[A-Za-z0-9\\.\\-]+\\.[A-Za-z]{2,}/`.
* `gte` - (Required, String) GTE (greater than equal), start timestamp in UTC.
  * Constraints: The maximum length is `28` characters. The minimum length is `1` character. The value must match regular expression `/[0-9]{1,4}-[0-9]{1,2}-[0-9]{1,2}T[0-9]{1,2}:[0-9]{1,2}:[0-9]{1,2}Z/`.
* `instance_id` - (Required, Forces new resource, String) Unique identifier for IBM Cloud Event Notifications instance.
  * Constraints: The maximum length is `32` characters. The minimum length is `32` characters. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
* `lte` - (Required, String) LTE (less than equal), end timestamp in UTC.
  * Constraints: The maximum length is `28` characters. The minimum length is `1` character. The value must match regular expression `/[0-9]{1,4}-[0-9]{1,2}-[0-9]{1,2}T[0-9]{1,2}:[0-9]{1,2}:[0-9]{1,2}Z/`.
* `limit` - (Optional, Integer) Maximum number of report records to return.
* `notification_id` - (Optional, String) Notification Id.
  * Constraints: The maximum length is `36` characters. The minimum length is `36` characters. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
* `offset` - (Optional, Integer) Offset of the report records to return.
* `smtp_config_id` - (Optional, List) SMTP configuration ID. Multiple values allowed. Not allowed together with destination_type=smtp_custom.
  * Constraints: The list items must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`. The maximum length is `100` items. The minimum length is `1` item.
* `source_id` - (Optional, List) Unique identifiers for Sources. Multiple values allowed.
  * Constraints: The list items must match regular expression `/[a-zA-Z0-9-:_]*/`. The maximum length is `100` items. The minimum length is `1` item.
* `status` - (Optional, String) Filter by delivery status. If omitted, all statuses are returned.
  * Constraints: Allowable values are: `submitted`, `success`, `opened`, `bounced`, `deferred`, `clicked`. The maximum length is `255` characters. The minimum length is `1` character.
* `subject` - (Optional, String) Email subject.
  * Constraints: The maximum length is `256` characters. The minimum length is `0` characters. The value must match regular expression `/[a-zA-Z0-9]/`.
* `subscription_id` - (Optional, String) Unique identifier for Subscription.
  * Constraints: The maximum length is `36` characters. The minimum length is `36` characters. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
* `template_id` - (Optional, List) Unique identifiers for Templates (UUID v4 each). Multiple values allowed.
  * Constraints: The list items must match regular expression `/^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$/`. The maximum length is `100` items. The minimum length is `1` item.
* `topic_id` - (Optional, List) Unique identifiers for Topics (UUID v4 each). Multiple values allowed.
  * Constraints: The list items must match regular expression `/^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$/`. The maximum length is `100` items. The minimum length is `1` item.
* `username` - (Optional, List) SMTP usernames. Multiple values allowed.
  * Constraints: The list items must match regular expression `/^[^\\s]+$/`. The maximum length is `100` items. The minimum length is `1` item.

## Attribute Reference

After your data source is created, you can read values from the following attributes.

* `id` - The unique identifier of the en_metrics_reports.
* `metrics` - (List) array of report records.
  * Constraints: The maximum length is `100` items. The minimum length is `0` items.
Nested schema for **metrics**:
	* `bounced` - (String) Bounced timestamp.
	* `clicks` - (List) Link clicks.
	  * Constraints: The maximum length is `1000` items. The minimum length is `0` items.
	Nested schema for **clicks**:
		* `clicked_at` - (String) Time of the click.
		* `url` - (String) Clicked URL.
		  * Constraints: The maximum length is `2048` characters. The minimum length is `1` character. The value must match regular expression `/.*/`.
	* `deferred` - (String) Deferred timestamp.
	* `delivered` - (String) Delivered timestamp.
	* `destination_id` - (String) Destination ID.
	  * Constraints: The maximum length is `150` characters. The minimum length is `1` character. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
	* `domain` - (String) Sending domain.
	  * Constraints: The maximum length is `255` characters. The minimum length is `0` characters. The value must match regular expression `/.*/`.
	* `email_address` - (String) Recipient email.
	  * Constraints: The maximum length is `255` characters. The minimum length is `1` character. The value must match regular expression `/^[a-zA-Z0-9+_.-]+@[a-zA-Z0-9.-]+$/`.
	* `email_from` - (String) Sender email address.
	  * Constraints: The maximum length is `255` characters. The minimum length is `1` character. The value must match regular expression `/^[a-zA-Z0-9+_.-]+@[a-zA-Z0-9.-]+$/`.
	* `error_message` - (String) Bounce or deferral reason, empty if none.
	  * Constraints: The maximum length is `255` characters. The minimum length is `0` characters. The value must match regular expression `/.*/`.
	* `ip_address` - (String) Sending IP.
	  * Constraints: The maximum length is `255` characters. The minimum length is `0` characters. The value must match regular expression `/^\\d{1,3}(\\.\\d{1,3}){3}$/`.
	* `notification_id` - (String) Notification ID.
	  * Constraints: The maximum length is `150` characters. The minimum length is `1` character. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
	* `notification_type` - (String) Notification type.
	  * Constraints: Allowable values are: `smtp_custom`, `smtp_interface`.
	* `opened` - (String) Opened timestamp.
	* `sender_name` - (String) Sender display name.
	  * Constraints: The maximum length is `255` characters. The minimum length is `0` characters. The value must match regular expression `/.*/`.
	* `sent` - (String) Submitted timestamp.
	* `smtp_config_id` - (String) SMTP configuration ID.
	  * Constraints: The maximum length is `150` characters. The minimum length is `1` character. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
	* `source_id` - (String) Source ID.
	  * Constraints: The maximum length is `100` characters. The minimum length is `1` character. The value must match regular expression `/[a-zA-Z0-9-:_]*/`.
	* `status` - (String) Delivery status of an email metric.
	  * Constraints: Allowable values are: `submitted`, `success`, `opened`, `bounced`, `deferred`, `clicked`. The maximum length is `255` characters. The minimum length is `1` character.
	* `subject` - (String) Email subject.
	  * Constraints: The maximum length is `255` characters. The minimum length is `0` characters. The value must match regular expression `/.*/`.
	* `subscription_id` - (String) Subscription ID.
	  * Constraints: The maximum length is `150` characters. The minimum length is `1` character. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
	* `template_id` - (String) Template ID.
	  * Constraints: The maximum length is `150` characters. The minimum length is `1` character. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
	* `timestamp` - (String) Time of the latest event.
	* `topic_id` - (String) Topic ID.
	  * Constraints: The maximum length is `150` characters. The minimum length is `1` character. The value must match regular expression `/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}/`.
	* `username` - (String) SMTP username.
	  * Constraints: The maximum length is `255` characters. The minimum length is `0` characters. The value must match regular expression `/.*/`.

* `total_count` - (Integer) total number of report records.
  * Constraints: The minimum value is `0`.

