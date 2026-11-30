---
subcategory: "Cloud Databases"
layout: "ibm"
page_title: "IBM : Cloud Databases instance"
description: |-
  Get information on an IBM Cloud database instance.
---

# ibm_database

Retrieve information about an existing [IBM Cloud Database instance](https://cloud.ibm.com/docs/cloud-databases).

**Note**
Configuration of an IBM Cloud Databases `data_source` requires that the `region` parameter is set for the IBM provider in the `provider.tf`. The region must be the same as the `location` that the IBM Cloud Databases instance is deployed into. If not specified, `us-south` is used by default. A `terraform refresh` of the `data_source` fails if the region and the location differ.

## Example usage
The following example retrieves information about the `mydatabase` instance in `us-east`.

```terraform
data "ibm_database" "database" {
  name = "mydatabase"
  location = "us-east"
}
```

### MongoDB Enterprise Sharding Gen2 example
The following example retrieves information about a MongoDB Enterprise Sharding Gen2 instance and outputs its shard count.

```terraform
data "ibm_database" "mongo_sharded" {
  name     = "my-mongo-sharded"
  location = "ca-mon"
  service  = "databases-for-mongodb"
}

output "shard_count" {
  value = data.ibm_database.mongo_sharded.shards
}
```

## Argument reference
Review the argument reference that you can specify for your data source. 

- `name` - (Required, String) The name of the IBM Cloud Databases instance. IBM Cloud does not enforce that service names are unique and it is possible that duplicate service names exist. The first located service instance is used by  Terraform. The name must not include spaces.
- `location` - (Optional, String) The location where the IBM Cloud Databases instance is deployed into.
- `resource_group_id`- (Optional, String) The ID of the resource group where the IBM Cloud Databases instance is deployed into. The default is `default`.
- `service` - (Optional, String) The service type of the instance. To retrieve this value, run `ibmcloud catalog service-marketplace` or `ibmcloud catalog search`.

## Attribute reference
In addition to all argument references list, you can access the following attribute references after your data source is created. 

- `adminuser` - (String)  The user ID of the default administration user for the database, such as `admin` or `root`.
- `configuration_schema` (String) Database Configuration Schema in JSON format.
- `id` - (String) The CRN of the IBM Cloud Databases instance.
- `guid` - (String) The unique identifier of the IBM Cloud Databases instance.
- `plan` - (String)  The service plan of the IBM Cloud Databases instance.
- `shards` - (Integer) The number of shards for a MongoDB Enterprise Edition Sharding Gen2 instance. Only populated for `databases-for-mongodb` with plan `enterprise-sharding-gen2`. Not set for all other services and plans.
- `maintenance` - (List) Maintenance window configuration. Applicable to Gen2 plans only.

  Nested scheme for `maintenance`:
  - `window` - (List) Maintenance window schedule.

    Nested scheme for `window`:
    - `start_time` - (String) Earliest time at which maintenance can begin (`hh:mmZ`).
    - `days` - (Set of String) Day(s) of the week on which maintenance can run.
    - `system_assigned` - (Boolean) True when IBM Cloud controls the maintenance schedule.

- `location` - (String)  The location where the IBM Cloud Databases instance is deployed into.
- `status` - (String)  The status of the IBM Cloud Databases instance.
- `version` - (String) The database version.
- `platform_options`-  (String) The CRN of key protect key.
   
   Nested scheme for `platform_options`:
   - `disk_encryption_key_crn`-  (String) The CRN of disk encryption key.
   - `backup_encryption_key_crn`-  (String) The CRN of backup encryption key.
   
- `backups` - (List) The backup configuration of the instance. Only populated for Gen2 plans; empty for Classic instances.

  Nested scheme for `backups`:
  - `retention` - (String) The number of days backups are retained before they can be deleted, in the format `<number>d` (e.g., `30d`).
- `backups` - (List) The backup configuration of the instance. Only populated for Gen2 plans; empty for Classic instances.

  Nested scheme for `backups`:
  - `preserve` - (Boolean) Whether independent backups, except for on-demand backup copies, persist after the database instance is hard deleted.
  - `automatic_backups` - (List) Settings for automatic backups.

    Nested scheme for `automatic_backups`:
    - `copy` - (List) Settings for cross-regional copies of automatic backups.

      Nested scheme for `copy`:
      - `enabled` - (Boolean) Whether cross-regional copies of automatic backups are created.
      - `target` - (List) The regions that automatic backup copies are created in.

        Nested scheme for `target`:
        - `region` - (String) The region the automatic backup copy is created in.     
        Supported regions and usecases  Please refer [API docs](https://cloud.ibm.com/docs/cloud-databases-gen2?topic=cloud-databases-gen2-independent-backups&interface=terraform#independent-backups-crc).


- `auto_scaling` (List)Configure rules to allow your database to automatically increase its resources. Single block of autoscaling is allowed at once.

  Nested scheme for `auto_scaling`:
  - `disk` (List) Disk auto scaling.
  
    Nested scheme for `disk`:
    - `capacity_enabled`- (Boolean) Auto scaling scalar enables or disables the scalar capacity.
    - `free_space_less_than_percent`- (Integer) Auto scaling scalar capacity free space less than percent.
    - `io_above_percent`- (Integer) Auto scaling scalar I/O utilization above percent.
    - `io_enabled`- (Boolean) Auto scaling scalar I/O utilization enabled.
    - `io_over_period`- (Boolean) Auto scaling scalar I/O utilization over period.
    - `rate_increase_percent`- (Integer) Auto scaling rate increase percent.
    - `rate_limit_mb_per_member`- (Integer) Auto scaling rate limit in megabytes per member.
    - `rate_period_seconds`- (Integer) Auto scaling rate period in seconds.
    - `rate_units` - (String) Auto scaling rate in units.
	
  - `memory` (List) Memory Auto Scaling.

    Nested scheme for `memory`:
    - `io_above_percent`- (Integer) Auto scaling scalar I/O utilization above percent.
    - `io_enabled`- (Boolean) Auto scaling scalar I/O utilization enabled.
    - `io_over_period` - (String) Auto scaling scalar I/O utilization over period.
    - `rate_increase_percent`- (Integer) Auto scaling rate in increase percent.
    - `rate_limit_mb_per_member`- (Integer) Auto scaling rate limit in megabytes per member.
    - `rate_period_seconds`- (Integer) Auto scaling rate period in seconds.
    - `rate_units` - (String) Auto scaling rate in units.
- `allowlist`  - (List) A list of allowed IP addresses or ranges.
- `users` - (List) A list of users configured for the database.


**Note**
The provider only exports the admin user ID and associated connection string. It does not export any user IDs that are configured for the instance in addition.


## Gen2 Support
This data source supports both Classic and Gen2 database instances. The backend is automatically selected based on the database plan.

### Gen2 Limitations
The following attributes are not supported for Gen2 databases:
- `adminuser` - Gen2 databases do not create a default admin user. Use `ibm_resource_key` to manage credentials.
- `adminpassword` - Not available for Gen2 databases. Use `ibm_resource_key` to manage credentials.
- `users` - User management is not supported. Use `ibm_resource_key` to manage credentials.
- `allowlist` - IP allowlisting is not supported for Gen2 databases. Use Context-Based Restrictions (`ibm_cbr_rule`) for IP allowlisting in Gen2.
- `auto_scaling` - Auto-scaling configuration is not currently supported for Gen2 databases.
- `configuration_schema` - Configuration schema is not available for Gen2 databases.
- `platform_options.backup_encryption_key_crn` - Backup encryption key is not supported for Gen2 databases (only `disk_encryption_key_crn` is supported).

### Gen2 Independent Backups and S2S Authorization

Gen2 database instances support **Independent Backups** — automated backups managed independently of the database instance lifecycle. When a Gen2 instance is configured to use Independent Backups, it requires a service-to-service (S2S) IAM authorization between the database service and the backup storage.

If this authorization is missing or incomplete, Terraform emits a **non-blocking warning** during `plan` or `apply`:

```
╷
│ Warning: Database backup authorization required
│
│   with data.ibm_database.<name>,
│
│ This database uses Independent Backups.
│ Existing backups remain available for 30 days from their creation date.
│ Backup creation and management are unavailable until the required service authorization is completed.
│
│ Complete the required service authorization to enable backup operations.
╵
```

The warning appears only when the instance has Independent Backups configured **and** the required S2S authorizations (`independent_backups` and `resource_group`) are not both `true`. It is suppressed for Classic plans and Gen2 instances not enrolled in Independent Backups.

To resolve the warning, create the required IAM service-to-service authorization between the database service and `databases-independent-backups`. Once both authorizations are in place, the warning will no longer appear.
### Gen2 Specific Attributes
The following attributes are only populated for Gen2 instances:
- `shards` - The live shard count, populated only for `databases-for-mongodb` with plan `enterprise-sharding-gen2`. Returns `1` for a single-shard instance. Not set for any other service or plan.
- `maintenance` - Maintenance window configuration from instance extensions (only populated for Gen2 instances).

### Gen2 Example
```terraform
data "ibm_database" "postgres_gen2" {
  name     = "my-postgres-gen2"
  location = "us-south"
  service  = "databases-for-postgresql"
}

# Use ibm_resource_key to manage credentials for Gen2 databases
resource "ibm_resource_key" "db_credentials" {
  name                 = "my-db-credentials"
  resource_instance_id = data.ibm_database.postgres_gen2.id
  role                 = "Administrator"
}
```
