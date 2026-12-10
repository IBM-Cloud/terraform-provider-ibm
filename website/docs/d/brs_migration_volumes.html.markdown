---
layout: "ibm"
page_title: "IBM : ibm_brs_migration_volumes"
description: |-
  Get information about brs_migration_volumes
subcategory: "IBM Cloud Backup and Recovery Migration API"
---

# ibm_brs_migration_volumes

Provides a read-only data source to retrieve information about brs_migration_volumes. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```hcl
data "ibm_brs_migration_volumes" "brs_migration_volumes" {
	brs_instance = "00000000-0000-4000-8000-000000000001"
	migration_id = "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
}
```

## Argument Reference

You can specify the following arguments for this data source.

* `brs_instance` - (Required, Forces new resource, String) The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
  * Constraints: The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.
* `env` - (Optional, String) Filter by infrastructure environment.
  * Constraints: Allowable values are: `classic`, `vpc`.
* `migrated` - (Optional, Boolean) Filter by migration status.
* `migration_id` - (Required, Forces new resource, String) The migration project ID (uuid4 format).
  * Constraints: Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.
* `storage_type` - (Optional, String) Filter by storage type.
  * Constraints: Allowable values are: `block`, `file`, `san`, `local`.

## Attribute Reference

After your data source is created, you can read values from the following attributes.

* `id` - The unique identifier of the brs_migration_volumes.
* `volumes` - (List) The list of registered volumes on this page.
  * Constraints: The maximum length is `100` items. The minimum length is `0` items.
Nested schema for **volumes**:
	* `attachment_state` - (String) Whether the volume is attached to at least one host.
	  * Constraints: Allowable values are: `attached`, `unattached`.
	* `env` - (String) Infrastructure environment this volume belongs to.
	  * Constraints: Allowable values are: `vpc`, `classic`.
	* `host_attachments` - (List) Per-host attachment records for this volume.
	  * Constraints: The maximum length is `1000` items. The minimum length is `0` items.
	Nested schema for **host_attachments**:
		* `block_device` - (String) Block device path on this host. Present for block/local volumes; empty for file/NFS.
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `device_id` - (String) Device identifier of the volume on this host. Not present for all volume types. Populated by infrastructure discovery; read-only. Must start with a letter or digit and contain only letters, digits, `-` and `_`. Classic SAN and local volumes use a numeric disk slot index (0-25).
		  * Constraints: The maximum length is `64` characters. The minimum length is `1` character. The value must match regular expression `/^[A-Za-z0-9][A-Za-z0-9_-]*$/`.
		* `host_id` - (String) Migration service host ID (host-{uuid4} format).
		  * Constraints: Length must be `41` characters. The value must match regular expression `/^host-[0-9a-f-]{36}$/`.
		* `mount_path` - (String) OS-level mount path of the volume on this host (e.g. /mnt/data).
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `type` - (String) The filesystem type of this volume on the host (e.g. ext4, xfs, nfs4).
		  * Constraints: The maximum length is `64` characters. The minimum length is `1` character. The value must match regular expression `/^[a-zA-Z0-9._-]+$/`.
	* `id` - (String) Migration service volume ID (vol-{uuid4} format).
	  * Constraints: Length must be `40` characters. The value must match regular expression `/^vol-[0-9a-f-]{36}$/`.
	* `migrated` - (Boolean) Set to true when the workload that includes this volume has been completed.
	  * Constraints: The default value is `false`.
	* `registered_at` - (String) Timestamp when this volume was registered in the Migration API.
	* `storage` - (List) Storage details. The shape depends on `env` and `storage_type`.
	Nested schema for **storage**:
		* `access_control_mode` - (String) Access control mode of the file share: `security_group` or `vpc`. `none` when not applicable.
		  * Constraints: Allowable values are: `none`, `security_group`, `vpc`.
		* `availability_mode` - (String) Availability scope of the file share: `regional` or `zonal`. `none` when not applicable.
		  * Constraints: Allowable values are: `none`, `regional`, `zonal`.
		* `capacity_gib` - (Integer) Provisioned capacity in gibibytes (GiB).
		  * Constraints: The maximum value is `65536`. The minimum value is `0`.
		* `crn` - (String) IBM Cloud CRN for this VPC volume.
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `datacenter` - (String) Classic datacenter slug where this volume is provisioned (e.g. dal10).
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `encryption` - (String) Encryption type of the volume, `provider_managed` or `user_managed`.
		  * Constraints: The maximum length is `256` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `global_identifier` - (String) Volume ID in IBM Cloud.
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `iops` - (Integer) Maximum I/O operations per second. Not present when not reported for the volume type.
		  * Constraints: The maximum value is `96000`. The minimum value is `0`.
		* `iscsi_target_ips` - (List) iSCSI portal IP addresses. Populated for Classic block (iSCSI) volumes only.
		  * Constraints: The list items must match regular expression `/^.+$/`. The maximum length is `100` items. The minimum length is `0` items.
		* `lifecycle_state` - (String) Lifecycle state of the volume.
		  * Constraints: Allowable values are: `deleting`, `failed`, `pending`, `stable`, `suspended`, `unusable`, `updating`, `waiting`.
		* `name` - (String) Human-readable name of the volume as set in IBM Cloud.
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `profile` - (String) Volume profile or tier.
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `region` - (String) VPC region (e.g. us-south).
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `replication_role` - (String) Replication role of the file share: `none`, `source`, or `replica`.
		  * Constraints: Allowable values are: `none`, `replica`, `source`.
		* `resource_group_id` - (String) ID of the IBM Cloud resource group this volume belongs to.
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `source_paths` - (List) NFS mount paths of a file volume. Empty for block, SAN, and local volumes. VPC file volumes have one entry per mount target.
		  * Constraints: The maximum length is `1000` items. The minimum length is `0` items.
		Nested schema for **source_paths**:
			* `mount_target_id` - (String) Mount target ID of this mount path. Present for VPC file volumes only.
			  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
			* `path` - (String) NFS mount path (host:/export format).
			  * Constraints: The maximum length is `2048` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
			* `vpc_id` - (String) VPC ID of this mount path. Present for VPC file volumes only.
			  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
		* `throughput_mbps` - (Integer) Maximum throughput in Mbps. Not present when not applicable.
		  * Constraints: The maximum value is `102400`. The minimum value is `0`.
		* `zone` - (String) VPC zone (e.g. us-south-1).
		  * Constraints: The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.
	* `storage_type` - (String) Storage type of the volume.
	  * Constraints: Allowable values are: `block`, `file`, `san`, `local`.
	* `workload_id` - (String) ID of the workload this volume is associated with.
	  * Constraints: Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

