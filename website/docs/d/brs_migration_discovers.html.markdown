---
layout: "ibm"
page_title: "IBM : ibm_brs_migration_discovers"
description: |-
  Get information about brs_migration_discovers
subcategory: "IBM Cloud Backup and Recovery Migration API"
---

# ibm_brs_migration_discovers

Provides a read-only data source to retrieve information about brs_migration_discovers. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```hcl
data "ibm_brs_migration_discovers" "brs_migration_discovers" {
	brs_instance = ibm_brs_migration_discover.brs_migration_discover_instance.brs_instance
	migration_id = ibm_brs_migration_discover.brs_migration_discover_instance.migration_id
}
```

## Argument Reference

You can specify the following arguments for this data source.

* `brs_instance` - (Required, Forces new resource, String) The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
  * Constraints: The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|crn:v1:bluemix:public:backup-recovery(-tests)?:[a-z0-9-]+:a\/[a-zA-Z0-9]+:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}::)$/`.
* `env` - (Optional, String) Filter discovery jobs by infrastructure environment.
  * Constraints: Allowable values are: `classic`, `vpc`.
* `migration_id` - (Required, Forces new resource, String) The migration project ID (uuid4 format).
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `state` - (Optional, String) Filter discovery jobs by current state.
  * Constraints: Allowable values are: `pending`, `running`, `completed`, `failed`, `canceled`.

## Attribute Reference

After your data source is created, you can read values from the following attributes.

* `id` - The unique identifier of the brs_migration_discovers.
* `discover` - (List) Discovery jobs on this page.
  * Constraints: The maximum length is `1000` items. The minimum length is `0` items.
Nested schema for **discover**:
	* `end_time` - (String) End of the time window used for this discovery run.
	* `env` - (String) Infrastructure environment being discovered.
	  * Constraints: Allowable values are: `classic`, `vpc`.
	* `id` - (String) Unique discovery job ID (job-{uuid4} format).
	  * Constraints: The maximum length is `100` characters. The minimum length is `1` character. The value must match regular expression `/^[0-9a-zA-Z-]+$/`.
	* `location` - (String) Location scope used for this discovery job (datacenter or zone).
	  * Constraints: The maximum length is `32` characters. The minimum length is `3` characters. The value must match regular expression `/^[a-z][a-z0-9-]+[0-9]$/`.
	* `message` - (String) Status or error message. For a completed Classic job, may include a warning when a resource type returned nothing, which can mean the trusted profile lacks the related permission.
	  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
	* `start_time` - (String) Start of the time window used for this discovery run.
	* `state` - (String) Current lifecycle state of the discovery job.
	  * Constraints: Allowable values are: `pending`, `running`, `completed`, `failed`, `canceled`.
	* `summary` - (List) Counts of discovered resources by compute and storage type.
	Nested schema for **summary**:
		* `compute` - (List) Compute resource counts by type.
		Nested schema for **compute**:
			* `bare_metal` - (Integer) Number of bare metal servers discovered.
			  * Constraints: The maximum value is `100000`. The minimum value is `0`.
			* `virtual_server` - (Integer) Number of Virtual Server Instances discovered.
			  * Constraints: The maximum value is `100000`. The minimum value is `0`.
		* `storage` - (List) Storage volume counts by type.
		Nested schema for **storage**:
			* `block` - (Integer) Number of block volumes discovered.
			  * Constraints: The maximum value is `100000`. The minimum value is `0`.
			* `file` - (Integer) Number of file shares discovered.
			  * Constraints: The maximum value is `100000`. The minimum value is `0`.
			* `local` - (Integer) Number of local disks discovered.
			  * Constraints: The maximum value is `100000`. The minimum value is `0`.
			* `san` - (Integer) Number of SAN volumes discovered (Classic only).
			  * Constraints: The maximum value is `100000`. The minimum value is `0`.
		* `total` - (Integer) Total number of compute resources discovered.
		  * Constraints: The maximum value is `100000`. The minimum value is `0`.
	* `vpc_id` - (String) VPC ID used to scope discovery. Present for env=vpc only.
	  * Constraints: The maximum length is `128` characters. The minimum length is `1` character. The value must match regular expression `/^r[0-9]+-[0-9a-zA-Z-]+$/`.

