---
layout: "ibm"
page_title: "IBM : ibm_backup_recovery_protection_group"
description: |-
  Manages backup_recovery_protection_group.
subcategory: "IBM Backup Recovery"
---

# ibm_backup_recovery_protection_group

Create, update, and delete backup_recovery_protection_groups with this resource.

## Example Usage

```hcl
resource "ibm_backup_recovery_protection_group" "backup_recovery_protection_group_instance" {
  advanced_configs {
		key = "key"
		value = "value"
  }
  alert_policy {
		backup_run_status = [ "kSuccess" ]
		alert_targets {
			email_address = "email_address"
			language = "en-us"
			recipient_type = "kTo"
		}
		raise_object_level_failure_alert = true
		raise_object_level_failure_alert_after_last_attempt = true
		raise_object_level_failure_alert_after_each_attempt = true
  }
  environment = "kPhysical"
  db2_params {
		backup_job_arguments {
			key = "key"
			value = "value"
		}
		concurrency = 1
		exclude_object_ids = [ 1 ]
		mounts = 1
		objects {
			id = 1
			name = "name"
		}
		source_id = 1
  }
  sap_hana_params {
		concurrency = 1
		delta = "delta"
		exclude_object_ids = [ 1 ]
		objects {
			id = 1
			name = "name"
		}
		source_id = 1
  }
    kubernetes_params {
		cluster_scoped_resource_inclusion_policy = "kIncludeAll"
		enable_indexing = true
		exclude_label_ids = [ [ 1 ] ]
		exclude_object_ids = [ 1 ]
		exclude_params {
			label_combination_method = "AND"
			label_filter_entity_type = "label_filter_entity_type"
			label_vector {
				key = "key"
				value = "value"
			}
			objects = [ 1 ]
			selected_resources {
				api_group = "api_group"
				is_cluster_scoped = true
				kind = "kind"
				name = "name"
				resource_list {
					entity_id = 1
					name = "name"
				}
				version = "version"
			}
		}
		include_params {
			label_combination_method = "AND"
			label_filter_entity_type = "label_filter_entity_type"
			label_vector {
				key = "key"
				value = "value"
			}
			objects = [ 1 ]
			selected_resources {
				api_group = "api_group"
				is_cluster_scoped = true
				kind = "kind"
				name = "name"
				resource_list {
					entity_id = 1
					name = "name"
				}
				version = "version"
			}
		}
		label_ids = [ [ 1 ] ]
		leverage_csi_snapshot = true
		non_snapshot_backup = true
		objects {
			backup_only_pvc = true
			exclude_params {
				label_combination_method = "AND"
				label_filter_entity_type = "label_filter_entity_type"
				label_vector {
					key = "key"
					value = "value"
				}
				objects = [ 1 ]
				selected_resources {
					api_group = "api_group"
					is_cluster_scoped = true
					kind = "kind"
					name = "name"
					resource_list {
						entity_id = 1
						name = "name"
					}
					version = "version"
				}
			}
			exclude_pvcs {
				id = 1
				metadata_only = true
				name = "name"
			}
			excluded_resources = [ "excludedResources" ]
			fail_backup_on_hook_failure = true
			id = 1
			include_params {
				label_combination_method = "AND"
				label_filter_entity_type = "label_filter_entity_type"
				label_vector {
					key = "key"
					value = "value"
				}
				objects = [ 1 ]
				selected_resources {
					api_group = "api_group"
					is_cluster_scoped = true
					kind = "kind"
					name = "name"
					resource_list {
						entity_id = 1
						name = "name"
					}
					version = "version"
				}
			}
			include_pvcs {
				id = 1
				metadata_only = true
				name = "name"
			}
			included_resources = [ "includedResources" ]
			name = "name"
			quiesce_groups {
				quiesce_mode = "kQuiesceTogether"
				quiesce_rules {
					pod_selector_labels {
						key = "key"
						value = "value"
					}
					post_snapshot_hooks {
						commands = [ "commands" ]
						container = "container"
						fail_on_error = true
						timeout = 1
					}
					pre_snapshot_hooks {
						commands = [ "commands" ]
						container = "container"
						fail_on_error = true
						timeout = 1
					}
				}
			}
		}
		source_id = 1
		source_name = "source_name"
		snapshot_timeout_seconds = 1
		vlan_params {
			disable_vlan = true
			interface_name = "interface_name"
			vlan_id = 1
		}
		volume_backup_failure = true
  }
  mssql_params {
		file_protection_type_params {
			aag_backup_preference_type = "kPrimaryReplicaOnly"
			advanced_settings {
				cloned_db_backup_status = "kError"
				db_backup_if_not_online_status = "kError"
				missing_db_backup_status = "kError"
				offline_restoring_db_backup_status = "kError"
				read_only_db_backup_status = "kError"
				report_all_non_autoprotect_db_errors = "kError"
			}
			backup_system_dbs = true
			exclude_filters {
				filter_string = "filter_string"
				is_regular_expression = true
			}
			full_backups_copy_only = true
			log_backup_num_streams = 1
			log_backup_with_clause = "log_backup_with_clause"
			pre_post_script {
				pre_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
					continue_on_error = true
				}
				post_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
				}
			}
			use_aag_preferences_from_server = true
			user_db_backup_preference_type = "kBackupAllDatabases"
			additional_host_params {
				disable_source_side_deduplication = true
				host_id = 1
				host_name = "host_name"
			}
			objects {
				id = 1
				name = "name"
				source_type = "source_type"
			}
			perform_source_side_deduplication = true
		}
		native_protection_type_params {
			aag_backup_preference_type = "kPrimaryReplicaOnly"
			advanced_settings {
				cloned_db_backup_status = "kError"
				db_backup_if_not_online_status = "kError"
				missing_db_backup_status = "kError"
				offline_restoring_db_backup_status = "kError"
				read_only_db_backup_status = "kError"
				report_all_non_autoprotect_db_errors = "kError"
			}
			backup_system_dbs = true
			exclude_filters {
				filter_string = "filter_string"
				is_regular_expression = true
			}
			full_backups_copy_only = true
			log_backup_num_streams = 1
			log_backup_with_clause = "log_backup_with_clause"
			pre_post_script {
				pre_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
					continue_on_error = true
				}
				post_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
				}
			}
			use_aag_preferences_from_server = true
			user_db_backup_preference_type = "kBackupAllDatabases"
			num_streams = 1
			objects {
				id = 1
				name = "name"
				source_type = "source_type"
			}
			with_clause = "with_clause"
		}
		protection_type = "kFile"
		volume_protection_type_params {
			aag_backup_preference_type = "kPrimaryReplicaOnly"
			advanced_settings {
				cloned_db_backup_status = "kError"
				db_backup_if_not_online_status = "kError"
				missing_db_backup_status = "kError"
				offline_restoring_db_backup_status = "kError"
				read_only_db_backup_status = "kError"
				report_all_non_autoprotect_db_errors = "kError"
			}
			backup_system_dbs = true
			exclude_filters {
				filter_string = "filter_string"
				is_regular_expression = true
			}
			full_backups_copy_only = true
			log_backup_num_streams = 1
			log_backup_with_clause = "log_backup_with_clause"
			pre_post_script {
				pre_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
					continue_on_error = true
				}
				post_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
				}
			}
			use_aag_preferences_from_server = true
			user_db_backup_preference_type = "kBackupAllDatabases"
			additional_host_params {
				enable_system_backup = true
				host_id = 1
				host_name = "host_name"
				volume_guids = [ "volumeGuids" ]
			}
			backup_db_volumes_only = true
			incremental_backup_after_restart = true
			indexing_policy {
				enable_indexing = true
				include_paths = [ "includePaths" ]
				exclude_paths = [ "excludePaths" ]
			}
			objects {
				id = 1
				name = "name"
				source_type = "source_type"
			}
		}
  }
  name = "create-protection-group"
  oracle_params {
		full_auto_kill_timeout_secs = 1
		incr_auto_kill_timeout_secs = 1
		log_auto_kill_timeout_secs = 1
		nfs_protocol = "kNoProtocol"
		objects {
			db_params {
				database_id = 1
				db_channels {
					archive_log_retention_days = 1
					archive_log_retention_hours = 1
					credentials {
						username = "username"
						password = "password"
					}
					database_node_list {
						channel_count = 1
						host_id = "host_id"
						port = 1
						sbt_host_params {
							sbt_library_path = "sbt_library_path"
							view_fs_path = "view_fs_path"
							vip_list = [ "vipList" ]
							vlan_info_list {
								gateway = "gateway"
								id = 1
								ip_list = [ "ipList" ]
								subnet_ip = "subnet_ip"
							}
						}
					}
					database_unique_name = "database_unique_name"
					database_uuid = "database_uuid"
					default_channel_count = 1
					dg_role_based_backup {
						allow_backup_archivelog_on_any_role = true
						backup_on_dg_role = "kPrimary"
					}
					enable_dg_primary_backup = true
					max_host_count = 1
					rman_backup_type = "kImageCopy"
				}
			}
			source_id = 1
		}
		persist_mountpoints = true
		pre_post_script {
			pre_script {
				path = "path"
				params = "params"
				timeout_secs = 1
				is_active = true
				continue_on_error = true
			}
			post_script {
				path = "path"
				params = "params"
				timeout_secs = 1
				is_active = true
			}
		}
		vlan_params {
			disable_vlan = true
			interface_name = "interface_name"
			vlan_id = 1
		}
  }
  physical_params {
		protection_type = "kFile"
		volume_protection_type_params {
			objects {
				id = 1
				name = "name"
				volume_guids = [ "volumeGuids" ]
				enable_system_backup = true
				excluded_vss_writers = [ "excludedVssWriters" ]
			}
			indexing_policy {
				enable_indexing = true
				include_paths = [ "includePaths" ]
				exclude_paths = [ "excludePaths" ]
			}
			perform_source_side_deduplication = true
			quiesce = true
			continue_on_quiesce_failure = true
			incremental_backup_after_restart = true
			pre_post_script {
				pre_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
					continue_on_error = true
				}
				post_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
				}
			}
			dedup_exclusion_source_ids = [ 1 ]
			excluded_vss_writers = [ "excludedVssWriters" ]
			cobmr_backup = true
		}
		file_protection_type_params {
			excluded_vss_writers = [ "excludedVssWriters" ]
			objects {
				excluded_vss_writers = [ "excludedVssWriters" ]
				id = 1
				name = "name"
				file_paths {
					included_path = "included_path"
					excluded_paths = [ "excludedPaths" ]
					skip_nested_volumes = true
				}
				uses_path_level_skip_nested_volume_setting = true
				nested_volume_types_to_skip = [ "nestedVolumeTypesToSkip" ]
				follow_nas_symlink_target = true
				metadata_file_path = "metadata_file_path"
			}
			indexing_policy {
				enable_indexing = true
				include_paths = [ "includePaths" ]
				exclude_paths = [ "excludePaths" ]
			}
			perform_source_side_deduplication = true
			perform_brick_based_deduplication = true
			task_timeouts {
				timeout_mins = 1
				backup_type = "kRegular"
			}
			quiesce = true
			continue_on_quiesce_failure = true
			cobmr_backup = true
			pre_post_script {
				pre_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
					continue_on_error = true
				}
				post_script {
					path = "path"
					params = "params"
					timeout_secs = 1
					is_active = true
				}
			}
			dedup_exclusion_source_ids = [ 1 ]
			global_exclude_paths = [ "globalExcludePaths" ]
			global_exclude_fs = [ "globalExcludeFS" ]
			ignorable_errors = [ "kEOF" ]
			allow_parallel_runs = true
		}
  }
  policy_id = "policy_id"
  sla {
		backup_run_type = "kIncremental"
		sla_minutes = 1
  }
  start_time {
		hour = 0
		minute = 0
		time_zone = "time_zone"
  }
  x_ibm_tenant_id = "x_ibm_tenant_id"
}
```

### Kubernetes label names

Labels can be set by name instead of id. The names are resolved to label IDs on every create and update, so `source_id` is required. Use `label_names` instead of `label_ids`, and `exclude_label_names` instead of `exclude_label_ids`. `label_names` and `label_ids` are mutually exclusive, and so are `exclude_label_names` and `exclude_label_ids`. When names are used, the resolved label IDs are not stored in the state, so the state keeps the names you configured. If you change `source_id`, the names are resolved again against the new source on the next update, and the update fails if a name does not exist in that source.

```hcl
resource "ibm_backup_recovery_protection_group" "k8s_label_names" {
  x_ibm_tenant_id = "x_ibm_tenant_id"
  name            = "k8s-label-names"
  policy_id       = "policy_id"
  environment     = "kKubernetes"
  kubernetes_params {
    source_id = 1
    label_names {
      names = ["brs-test:include", "tier:backend"]
    }
    label_names {
      names = ["brs-test:other"]
    }
    exclude_label_names {
      names = ["brs-test:exclude"]
    }
  }
}
```

## Argument Reference

You can specify the following arguments for this resource.

* `abort_in_blackouts` - (Optional, Boolean) Specifies whether currently executing jobs should abort if a blackout period specified by a policy starts. Available only if the selected policy has at least one blackout period. Default value is false.
* `advanced_configs` - (Optional, List) Specifies the advanced configuration for a protection job.
Nested schema for **advanced_configs**:
	* `key` - (Required, String) key.
	* `value` - (Required, String) value.
* `alert_policy` - (Optional, List) Specifies a policy for alerting users of the status of a Protection Group.
Nested schema for **alert_policy**:
	* `alert_targets` - (Optional, List) Specifies a list of targets to receive the alerts.
	Nested schema for **alert_targets**:
		* `email_address` - (Required, String) Specifies an email address to receive an alert.
		* `language` - (Optional, String) Specifies the language of the delivery target. Default value is 'en-us'.
		  * Constraints: Allowable values are: `en-us`, `ja-jp`, `zh-cn`.
		* `recipient_type` - (Optional, String) Specifies the recipient type of email recipient. Default value is 'kTo'.
		  * Constraints: Allowable values are: `kTo`, `kCc`.
	* `backup_run_status` - (Required, List) Specifies the run status for which the user would like to receive alerts.
	  * Constraints: Allowable list items are: `kSuccess`, `kFailure`, `kSlaViolation`, `kWarning`. The minimum length is `1` item.
	* `raise_object_level_failure_alert` - (Optional, Boolean) Specifies whether object level alerts are raised for backup failures after the backup run.
	* `raise_object_level_failure_alert_after_each_attempt` - (Optional, Boolean) Specifies whether object level alerts are raised for backup failures after each backup attempt.
	* `raise_object_level_failure_alert_after_last_attempt` - (Optional, Boolean) Specifies whether object level alerts are raised for backup failures after last backup attempt.
* `db2_params` - (Optional, List) Specifies parameters related to the DB2 Protection job.
Nested schema for **db2_params**:
	* `backup_job_arguments` - (Optional, List) Specifies the map of custom arguments to be supplied to the various backup scripts.
	Nested schema for **backup_job_arguments**:
		* `key` - (Required, String) key.
		* `value` - (Required, String) value.
	* `concurrency` - (Optional, Integer) Specifies the maximum number of concurrent IO Streams that will be created to exchange data with the cluster. If not specified, the default value is taken as 1.
	  * Constraints: The default value is `8`.
	* `exclude_object_ids` - (Optional, List) Specifies the objects to be excluded in the Protection Group.
	* `mounts` - (Optional, Integer) Specifies the maximum number of view mounts per host. If not specified, the default value is taken as 1.
	  * Constraints: The default value is `1`.
	* `objects` - (Required, List) Specifies a list of fully qualified names of the objects to be protected.
	  * Constraints: The minimum length is `1` item.
	Nested schema for **objects**:
		* `id` - (Optional, Integer) Specifies the ID of the object.
		* `name` - (Optional, String) Specifies the fully qualified name of the object.
	* `source_id` - (Required, Integer) Specifies the source Id of the objects to be protected.
* `description` - (Optional, String) Specifies a description of the Protection Group.
* `end_time_usecs` - (Optional, Integer) Specifies the end time in micro seconds for this Protection Group. If this is not specified, the Protection Group won't be ended.
* `environment` - (Required, String) Specifies the environment of the Protection Group.
  * Constraints: Allowable values are: `kPhysical`, `kSQL`, `kKubernetes`, `kOracle`, `kSAPHANA`, `kDB2`.
* `is_paused` - (Optional, Boolean) Specifies if the the Protection Group is paused. New runs are not scheduled for the paused Protection Groups. Active run if any is not impacted.
* `delete_snapshots` - (Optional, Boolean) Specifies whether to delete snapshots when deleting the Protection Group. If true, all snapshots associated with this Protection Group will be deleted. Default is false.
* `db2_params` - (Optional, List) Specifies parameters related to the DB2 Protection job.
Nested schema for **db2_params**:
	* `backup_job_arguments` - (Optional, List) Specifies the map of custom arguments to be supplied to the various backup scripts.
	Nested schema for **backup_job_arguments**:
		* `key` - (Required, String) key.
		* `value` - (Required, String) value.
	* `concurrency` - (Optional, Integer) Specifies the maximum number of concurrent IO Streams that will be created to exchange data with the cluster. If not specified, the default value is taken as 1.
	* `exclude_object_ids` - (Optional, List) Specifies the objects to be excluded in the Protection Group.
	* `mounts` - (Optional, Integer) Specifies the maximum number of view mounts per host. If not specified, the default value is taken as 1.
	* `objects` - (Required, List) Specifies a list of fully qualified names of the objects to be protected.
	Nested schema for **objects**:
		* `id` - (Optional, Integer) Specifies the ID of the object.
		* `name` - (Optional, String) Specifies the fully qualified name of the object.
	* `source_id` - (Required, Integer) Specifies the source Id of the objects to be protected.
* `sap_hana_params` - (Optional, List) Specifies parameters related to the SAP HANA Protection job.
Nested schema for **sap_hana_params**:
	* `concurrency` - (Optional, Integer) Specifies the maximum number of concurrent IO Streams that will be created to exchange data with the cluster. If not specified, the default value is taken as 1.
	* `delta` - (Required, String) Specifies the incremental backup delta (incremental/differential).
	* `exclude_object_ids` - (Optional, List) Specifies the objects to be excluded in the Protection Group.
	* `objects` - (Required, List) Specifies a list of fully qualified names of the objects to be protected.
	Nested schema for **objects**:
		* `id` - (Optional, Integer) Specifies the ID of the object.
		* `name` - (Optional, String) Specifies the fully qualified name of the object.
	* `source_id` - (Required, Integer) Specifies the source Id of the objects to be protected.
* `kubernetes_params` - (Optional, List) Specifies the parameters which are related to Kubernetes Protection Groups.
Nested schema for **kubernetes_params**:
	* `cluster_scoped_resource_inclusion_policy` - (Optional, String) Specifies how cluster scoped resource types are handled alongside the namespace scoped resources in the Protection Group. 'kIncludeAll' includes all cluster scoped resource types. 'kExcludeAll' excludes all cluster scoped resource types. 'kDependentOnly' includes only the cluster scoped resources associated with the namespace scoped resources in the backup. 'kGranularSelection' applies the resource type include or exclude list supplied in 'includeParams' or 'excludeParams' (a non-empty list is required, and the two lists are mutually exclusive). Each selected resource requires 'name' (plural lowercase Kubernetes API resource name) and optionally 'apiGroup' (without version). Cluster scoped selection cannot be combined with PVC only backup or with label based selection of virtual machines.
	  * Constraints: Allowable values are: `kIncludeAll`, `kExcludeAll`, `kDependentOnly`, `kGranularSelection`.
	* `enable_indexing` - (Optional, Boolean) Specifies if indexing of files and folders is allowed or not while backing up namespace. If allowed files and folder can be recovered.
	* `exclude_label_names` - (Optional, List) Labels to exclude, specified by name instead of id. Each block is an inner array (labels are intersected) and the blocks are unioned. Requires `source_id`. The names are resolved to label IDs on every create and update. Conflicts with `exclude_label_ids`.
	Nested schema for **exclude_label_names**:
		* `names` - (Required, List) Label names as shown in the source tree, in the form `key:value`, for example `brs-test:exclude`.
	* `exclude_label_ids` - (Optional, List) Array of arrays of label IDs that specify labels to exclude. Optionally specify a list of labels to exclude from protecting by listing protection source ids of labels in this two dimensional array. Using this two dimensional array of label IDs, the Cluster generates a list of namespaces to exclude from protecting, which are derived from intersections of the inner arrays and union of the outer array.
	* `exclude_object_ids` - (Optional, List) Specifies the objects to be excluded in the Protection Group.
	* `exclude_params` - (Optional, List) Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.
	Nested schema for **exclude_params**:
		* `label_combination_method` - (Optional, String) Whether to include all the labels or any of them while performing inclusion/exclusion of objects.
		  * Constraints: Allowable values are: `AND`, `OR`.
		* `label_filter_entity_type` - (Optional, String) The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.
		* `label_vector` - (Optional, List) Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.
		Nested schema for **label_vector**:
			* `key` - (Computed, String) The key of the label, used to identify the label.
			* `value` - (Computed, String) The value associated with the label key.
		* `objects` - (Optional, List) Array of objects that are to be included.
		* `selected_resources` - (Optional, List) Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.
		Nested schema for **selected_resources**:
			* `api_group` - (Optional, String) API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).
			* `is_cluster_scoped` - (Optional, Boolean) Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.
			* `kind` - (Optional, String) The kind of the resource type. (Eg. VirtualMachine).
			* `name` - (Optional, String) The name of the resource. This field is ignored for resource selection during recovery.
			* `resource_list` - (Optional, List) Array of the instances of the resource with group, version and kind mentioned above.
			Nested schema for **resource_list**:
				* `entity_id` - (Optional, Integer) The id of the specific entity to be backed up or restored.
				* `name` - (Optional, String) The name of the specific entity/resource to be backed up or restored.
			* `version` - (Optional, String) The version under the API group for the resource. This field is ignored for resource selection during recovery.
	* `include_params` - (Optional, List) Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.
	Nested schema for **include_params**:
		* `label_combination_method` - (Optional, String) Whether to include all the labels or any of them while performing inclusion/exclusion of objects.
		  * Constraints: Allowable values are: `AND`, `OR`.
		* `label_filter_entity_type` - (Optional, String) The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.
		* `label_vector` - (Optional, List) Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.
		Nested schema for **label_vector**:
			* `key` - (Computed, String) The key of the label, used to identify the label.
			* `value` - (Computed, String) The value associated with the label key.
		* `objects` - (Optional, List) Array of objects that are to be included.
		* `selected_resources` - (Optional, List) Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.
		Nested schema for **selected_resources**:
			* `api_group` - (Optional, String) API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).
			* `is_cluster_scoped` - (Optional, Boolean) Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.
			* `kind` - (Optional, String) The kind of the resource type. (Eg. VirtualMachine).
			* `name` - (Optional, String) The name of the resource. This field is ignored for resource selection during recovery.
			* `resource_list` - (Optional, List) Array of the instances of the resource with group, version and kind mentioned above.
			Nested schema for **resource_list**:
				* `entity_id` - (Optional, Integer) The id of the specific entity to be backed up or restored.
				* `name` - (Optional, String) The name of the specific entity/resource to be backed up or restored.
			* `version` - (Optional, String) The version under the API group for the resource. This field is ignored for resource selection during recovery.
	* `label_names` - (Optional, List) Labels to protect, specified by name instead of id. Each block is an inner array (labels are intersected) and the blocks are unioned. Requires `source_id`. The names are resolved to label IDs on every create and update. Conflicts with `label_ids`.
	Nested schema for **label_names**:
		* `names` - (Required, List) Label names as shown in the source tree, in the form `key:value`, for example `brs-test:include`.
	* `label_ids` - (Optional, List) Array of array of label IDs that specify labels to protect. Optionally specify a list of labels to protect by listing protection source ids of labels in this two dimensional array. Using this two dimensional array of label IDs, the cluster generates a list of namespaces to protect, which are derived from intersections of the inner arrays and union of the outer array.
	* `leverage_csi_snapshot` - (Optional, Boolean) Specifies if CSI snapshots should be used for backup of namespaces.
	* `non_snapshot_backup` - (Optional, Boolean) Specifies if snapshot backup fails, non-snapshot backup will be proceeded.
	* `objects` - (Optional, List) Specifies the objects included in the Protection Group.
	Nested schema for **objects**:
		* `backup_only_pvc` - (Optional, Boolean) Specifies whether to backup pvc and related resources only.
		* `exclude_params` - (Optional, List) Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.
		Nested schema for **exclude_params**:
			* `label_combination_method` - (Optional, String) Whether to include all the labels or any of them while performing inclusion/exclusion of objects.
			  * Constraints: Allowable values are: `AND`, `OR`.
			* `label_filter_entity_type` - (Optional, String) The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.
			* `label_vector` - (Optional, List) Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.
			Nested schema for **label_vector**:
				* `key` - (Computed, String) The key of the label, used to identify the label.
				* `value` - (Computed, String) The value associated with the label key.
			* `objects` - (Optional, List) Array of objects that are to be included.
			* `selected_resources` - (Optional, List) Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.
			Nested schema for **selected_resources**:
				* `api_group` - (Optional, String) API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).
				* `is_cluster_scoped` - (Optional, Boolean) Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.
				* `kind` - (Optional, String) The kind of the resource type. (Eg. VirtualMachine).
				* `name` - (Optional, String) The name of the resource. This field is ignored for resource selection during recovery.
				* `resource_list` - (Optional, List) Array of the instances of the resource with group, version and kind mentioned above.
				Nested schema for **resource_list**:
					* `entity_id` - (Optional, Integer) The id of the specific entity to be backed up or restored.
					* `name` - (Optional, String) The name of the specific entity/resource to be backed up or restored.
				* `version` - (Optional, String) The version under the API group for the resource. This field is ignored for resource selection during recovery.
		* `exclude_pvcs` - (Optional, List) Specifies a list of pvcs to exclude from being protected. This is only applicable to kubernetes.
		Nested schema for **exclude_pvcs**:
			* `id` - (Computed, Integer) Specifies the id of the pvc.
			* `metadata_only` - (Optional, Boolean) This field will be used only for PVCs to indicate whether only metadata is present inside PVCs. Default: false (Both data and metadata present).
			* `name` - (Computed, String) Name of the pvc.
		* `excluded_resources` - (Optional, List) Specifies the resources to exclude during backup.
		* `fail_backup_on_hook_failure` - (Optional, Boolean) If true, fail backups when quiesce hook executions fail.
		* `id` - (Required, Integer) Specifies the id of the object.
		* `include_params` - (Optional, List) Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.
		Nested schema for **include_params**:
			* `label_combination_method` - (Optional, String) Whether to include all the labels or any of them while performing inclusion/exclusion of objects.
			  * Constraints: Allowable values are: `AND`, `OR`.
			* `label_filter_entity_type` - (Optional, String) The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.
			* `label_vector` - (Optional, List) Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.
			Nested schema for **label_vector**:
				* `key` - (Computed, String) The key of the label, used to identify the label.
				* `value` - (Computed, String) The value associated with the label key.
			* `objects` - (Optional, List) Array of objects that are to be included.
			* `selected_resources` - (Optional, List) Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.
			Nested schema for **selected_resources**:
				* `api_group` - (Optional, String) API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).
				* `is_cluster_scoped` - (Optional, Boolean) Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.
				* `kind` - (Optional, String) The kind of the resource type. (Eg. VirtualMachine).
				* `name` - (Optional, String) The name of the resource. This field is ignored for resource selection during recovery.
				* `resource_list` - (Optional, List) Array of the instances of the resource with group, version and kind mentioned above.
				Nested schema for **resource_list**:
					* `entity_id` - (Optional, Integer) The id of the specific entity to be backed up or restored.
					* `name` - (Optional, String) The name of the specific entity/resource to be backed up or restored.
				* `version` - (Optional, String) The version under the API group for the resource. This field is ignored for resource selection during recovery.
		* `include_pvcs` - (Optional, List) Specifies a list of Pvcs to include in the protection. This is only applicable to kubernetes.
		Nested schema for **include_pvcs**:
			* `id` - (Computed, Integer) Specifies the id of the pvc.
			* `metadata_only` - (Optional, Boolean) This field will be used only for PVCs to indicate whether only metadata is present inside PVCs. Default: false (Both data and metadata present).
			* `name` - (Computed, String) Name of the pvc.
		* `included_resources` - (Optional, List) Specifies the resources to include during backup.
		* `name` - (Computed, String) Specifies the name of the object.
		* `quiesce_groups` - (Optional, List) Specifies the quiescing rules are which specified by the user for doing backup.
		Nested schema for **quiesce_groups**:
			* `quiesce_mode` - (Required, String) Specifies quiesce mode for applying quiesce rules.
			  * Constraints: Allowable values are: `kQuiesceTogether`, `kQuiesceIndependently`.
			* `quiesce_rules` - (Required, List) Specifies a list of quiesce rules.
			Nested schema for **quiesce_rules**:
				* `pod_selector_labels` - (Optional, List) Specifies the labels to select a pod.
				Nested schema for **pod_selector_labels**:
					* `key` - (Computed, String) The key of the label, used to identify the label.
					* `value` - (Computed, String) The value associated with the label key.
				* `post_snapshot_hooks` - (Required, List) Specifies the hooks to be applied after taking snapshot.
				Nested schema for **post_snapshot_hooks**:
					* `commands` - (Required, List) Specifies the commands.
					* `container` - (Optional, String) Specifies the name of the container.
					* `fail_on_error` - (Optional, Boolean) Specifies whether to fail on error or not.
					* `timeout` - (Optional, Integer) Specifies timeout for the operation.
				* `pre_snapshot_hooks` - (Required, List) Specifies the hooks to be applied before taking snapshot.
				Nested schema for **pre_snapshot_hooks**:
					* `commands` - (Required, List) Specifies the commands.
					* `container` - (Optional, String) Specifies the name of the container.
					* `fail_on_error` - (Optional, Boolean) Specifies whether to fail on error or not.
					* `timeout` - (Optional, Integer) Specifies timeout for the operation.
	* `source_id` - (Optional, Integer) Specifies the id of the parent of the objects. Required when `label_names` or `exclude_label_names` is set.
	* `source_name` - (Computed, String) Specifies the name of the parent of the objects.
	* `vlan_params` - (Optional, List) Specifies VLAN params associated with the backup/restore operation.
	Nested schema for **vlan_params**:
		* `disable_vlan` - (Optional, Boolean) If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the restore.
		* `interface_name` - (Optional, String) Interface group to use for backup/restore. If this is not specified, primary interface group for the cluster will be used.
		* `vlan_id` - (Optional, Integer) If this is set, then the Cohesity host name or the IP address associated with this VLAN is used for mounting Cohesity's view on the remote host.
	* `volume_backup_failure` - (Optional, Boolean) Specifies whether to process with backup if volumes backup fails.
* `endpoint_type` - (Optional, String) Backup Recovery Endpoint type. By default set to "public".
* `instance_id` - (Optional, String) Backup Recovery instance ID. If provided here along with region, the provider constructs the endpoint URL using them, which overrides any value set through environment variables or the `endpoints.json` file.
* `region` - (Optional, String) Backup Recovery region. If provided here along with instance_id, the provider constructs the endpoint URL using them, which overrides any value set through environment variables or the `endpoints.json` file.  
* `last_modified_timestamp_usecs` - (Optional, Integer) Specifies the last time this protection group was updated. If this is passed into a PUT request, then the backend will validate that the timestamp passed in matches the time that the protection group was actually last modified. If the two timestamps do not match, then the request will be rejected with a stale error.
* `mssql_params` - (Optional, List) Specifies the parameters specific to MSSQL Protection Group.
Nested schema for **mssql_params**:
	* `file_protection_type_params` - (Optional, List) Specifies the params to create a File based MSSQL Protection Group.
	Nested schema for **file_protection_type_params**:
		* `aag_backup_preference_type` - (Optional, String) Specifies the preference type for backing up databases that are part of an AAG. If not specified, then default preferences of the AAG server are applied. This field wont be applicable if user DB preference is set to skip AAG databases.
		  * Constraints: Allowable values are: `kPrimaryReplicaOnly`, `kSecondaryReplicaOnly`, `kPreferSecondaryReplica`, `kAnyReplica`.
		* `additional_host_params` - (Optional, List) Specifies settings which are to be applied to specific host containers in this protection group.
		Nested schema for **additional_host_params**:
			* `disable_source_side_deduplication` - (Optional, Boolean) Specifies whether or not to disable source side deduplication on this source. The default behavior is false unless the user has set 'performSourceSideDeduplication' to true.
			* `host_id` - (Required, Integer) Specifies the id of the host container on which databases are hosted.
			* `host_name` - (Computed, String) Specifies the name of the host container on which databases are hosted.
		* `advanced_settings` - (Optional, List) This is used to regulate certain gflag values from the UI. The values passed by the user from the UI will be used for the respective gflags.
		Nested schema for **advanced_settings**:
			* `cloned_db_backup_status` - (Optional, String) Whether to report error if SQL database is cloned.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `db_backup_if_not_online_status` - (Optional, String) Whether to report error if SQL database is not online.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `missing_db_backup_status` - (Optional, String) Fail the backup job when the database is missing. The database may be missing if it is deleted or corrupted.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `offline_restoring_db_backup_status` - (Optional, String) Fail the backup job when database is offline or restoring.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `read_only_db_backup_status` - (Optional, String) Whether to skip backup for read-only SQL databases.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `report_all_non_autoprotect_db_errors` - (Optional, String) Whether to report error for all dbs in non-autoprotect jobs.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
		* `backup_system_dbs` - (Optional, Boolean) Specifies whether to backup system databases. If not specified then parameter is set to true.
		* `exclude_filters` - (Optional, List) Specifies the list of exclusion filters applied during the group creation or edit. These exclusion filters can be wildcard supported strings or regular expressions. Objects satisfying the will filters will be excluded during backup and also auto protected objects will be ignored if filtered by any of the filters.
		Nested schema for **exclude_filters**:
			* `filter_string` - (Optional, String) Specifies the filter string using wildcard supported strings or regular expressions.
			* `is_regular_expression` - (Optional, Boolean) Specifies whether the provided filter string is a regular expression or not. This needs to be explicitly set to true if user is trying to filter by regular expressions. Not providing this value in case of regular expression can result in unintended results. The default value is assumed to be false.
			  * Constraints: The default value is `false`.
		* `full_backups_copy_only` - (Optional, Boolean) Specifies whether full backups should be copy-only.
		* `log_backup_num_streams` - (Optional, Integer) Specifies the number of streams to be used for log backups.
		* `log_backup_with_clause` - (Optional, String) Specifies the WithClause to be used for log backups.
		* `objects` - (Required, List) Specifies the list of object params to be protected.
		  * Constraints: The minimum length is `1` item.
		Nested schema for **objects**:
			* `id` - (Required, Integer) Specifies the ID of the object being protected. If this is a non leaf level object, then the object will be auto-protected unless leaf objects are specified for exclusion.
			* `name` - (Computed, String) Specifies the name of the object being protected.
			* `source_type` - (Computed, String) Specifies the type of source being protected.
		* `perform_source_side_deduplication` - (Optional, Boolean) Specifies whether or not to perform source side deduplication on this Protection Group.
		* `pre_post_script` - (Optional, List) Specifies the params for pre and post scripts.
		Nested schema for **pre_post_script**:
			* `post_script` - (Optional, List) Specifies the common params for PostBackup scripts.
			Nested schema for **post_script**:
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
			* `pre_script` - (Optional, List) Specifies the common params for PreBackup scripts.
			Nested schema for **pre_script**:
				* `continue_on_error` - (Optional, Boolean) Specifies if the script needs to continue even if there is an occurence of an error. If this flag is set to true, then Backup Run will start even if the pre backup script fails. If not specified or false, then backup run will not start when script fails.
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
		* `use_aag_preferences_from_server` - (Optional, Boolean) Specifies whether or not the AAG backup preferences specified on the SQL Server host should be used.
		* `user_db_backup_preference_type` - (Optional, String) Specifies the preference type for backing up user databases on the host.
		  * Constraints: Allowable values are: `kBackupAllDatabases`, `kBackupAllExceptAAGDatabases`, `kBackupOnlyAAGDatabases`.
	* `native_protection_type_params` - (Optional, List) Specifies the params to create a Native based MSSQL Protection Group.
	Nested schema for **native_protection_type_params**:
		* `aag_backup_preference_type` - (Optional, String) Specifies the preference type for backing up databases that are part of an AAG. If not specified, then default preferences of the AAG server are applied. This field wont be applicable if user DB preference is set to skip AAG databases.
		  * Constraints: Allowable values are: `kPrimaryReplicaOnly`, `kSecondaryReplicaOnly`, `kPreferSecondaryReplica`, `kAnyReplica`.
		* `advanced_settings` - (Optional, List) This is used to regulate certain gflag values from the UI. The values passed by the user from the UI will be used for the respective gflags.
		Nested schema for **advanced_settings**:
			* `cloned_db_backup_status` - (Optional, String) Whether to report error if SQL database is cloned.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `db_backup_if_not_online_status` - (Optional, String) Whether to report error if SQL database is not online.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `missing_db_backup_status` - (Optional, String) Fail the backup job when the database is missing. The database may be missing if it is deleted or corrupted.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `offline_restoring_db_backup_status` - (Optional, String) Fail the backup job when database is offline or restoring.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `read_only_db_backup_status` - (Optional, String) Whether to skip backup for read-only SQL databases.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `report_all_non_autoprotect_db_errors` - (Optional, String) Whether to report error for all dbs in non-autoprotect jobs.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
		* `backup_system_dbs` - (Optional, Boolean) Specifies whether to backup system databases. If not specified then parameter is set to true.
		* `exclude_filters` - (Optional, List) Specifies the list of exclusion filters applied during the group creation or edit. These exclusion filters can be wildcard supported strings or regular expressions. Objects satisfying the will filters will be excluded during backup and also auto protected objects will be ignored if filtered by any of the filters.
		Nested schema for **exclude_filters**:
			* `filter_string` - (Optional, String) Specifies the filter string using wildcard supported strings or regular expressions.
			* `is_regular_expression` - (Optional, Boolean) Specifies whether the provided filter string is a regular expression or not. This needs to be explicitly set to true if user is trying to filter by regular expressions. Not providing this value in case of regular expression can result in unintended results. The default value is assumed to be false.
			  * Constraints: The default value is `false`.
		* `full_backups_copy_only` - (Optional, Boolean) Specifies whether full backups should be copy-only.
		* `log_backup_num_streams` - (Optional, Integer) Specifies the number of streams to be used for log backups.
		* `log_backup_with_clause` - (Optional, String) Specifies the WithClause to be used for log backups.
		* `num_streams` - (Optional, Integer) Specifies the number of streams to be used.
		* `objects` - (Required, List) Specifies the list of object params to be protected.
		  * Constraints: The minimum length is `1` item.
		Nested schema for **objects**:
			* `id` - (Required, Integer) Specifies the ID of the object being protected. If this is a non leaf level object, then the object will be auto-protected unless leaf objects are specified for exclusion.
			* `name` - (Computed, String) Specifies the name of the object being protected.
			* `source_type` - (Computed, String) Specifies the type of source being protected.
		* `pre_post_script` - (Optional, List) Specifies the params for pre and post scripts.
		Nested schema for **pre_post_script**:
			* `post_script` - (Optional, List) Specifies the common params for PostBackup scripts.
			Nested schema for **post_script**:
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
			* `pre_script` - (Optional, List) Specifies the common params for PreBackup scripts.
			Nested schema for **pre_script**:
				* `continue_on_error` - (Optional, Boolean) Specifies if the script needs to continue even if there is an occurence of an error. If this flag is set to true, then Backup Run will start even if the pre backup script fails. If not specified or false, then backup run will not start when script fails.
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
		* `use_aag_preferences_from_server` - (Optional, Boolean) Specifies whether or not the AAG backup preferences specified on the SQL Server host should be used.
		* `user_db_backup_preference_type` - (Optional, String) Specifies the preference type for backing up user databases on the host.
		  * Constraints: Allowable values are: `kBackupAllDatabases`, `kBackupAllExceptAAGDatabases`, `kBackupOnlyAAGDatabases`.
		* `with_clause` - (Optional, String) Specifies the WithClause to be used.
	* `protection_type` - (Required, String) Specifies the MSSQL Protection Group type.
	  * Constraints: Allowable values are: `kFile`, `kVolume`, `kNative`.
	* `volume_protection_type_params` - (Optional, List) Specifies the params to create a Volume based MSSQL Protection Group.
	Nested schema for **volume_protection_type_params**:
		* `aag_backup_preference_type` - (Optional, String) Specifies the preference type for backing up databases that are part of an AAG. If not specified, then default preferences of the AAG server are applied. This field wont be applicable if user DB preference is set to skip AAG databases.
		  * Constraints: Allowable values are: `kPrimaryReplicaOnly`, `kSecondaryReplicaOnly`, `kPreferSecondaryReplica`, `kAnyReplica`.
		* `additional_host_params` - (Optional, List) Specifies settings which are to be applied to specific host containers in this protection group.
		Nested schema for **additional_host_params**:
			* `enable_system_backup` - (Optional, Boolean) Specifies whether to enable system/bmr backup using 3rd party tools installed on agent host.
			* `host_id` - (Required, Integer) Specifies the id of the host container on which databases are hosted.
			* `host_name` - (Computed, String) Specifies the name of the host container on which databases are hosted.
			* `volume_guids` - (Optional, List) Specifies the list of volume GUIDs to be protected. If not specified, all the volumes of the host will be protected. Note that volumes of host on which databases are hosted are protected even if its not mentioned in this list.
		* `advanced_settings` - (Optional, List) This is used to regulate certain gflag values from the UI. The values passed by the user from the UI will be used for the respective gflags.
		Nested schema for **advanced_settings**:
			* `cloned_db_backup_status` - (Optional, String) Whether to report error if SQL database is cloned.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `db_backup_if_not_online_status` - (Optional, String) Whether to report error if SQL database is not online.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `missing_db_backup_status` - (Optional, String) Fail the backup job when the database is missing. The database may be missing if it is deleted or corrupted.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `offline_restoring_db_backup_status` - (Optional, String) Fail the backup job when database is offline or restoring.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `read_only_db_backup_status` - (Optional, String) Whether to skip backup for read-only SQL databases.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
			* `report_all_non_autoprotect_db_errors` - (Optional, String) Whether to report error for all dbs in non-autoprotect jobs.
			  * Constraints: Allowable values are: `kError`, `kWarn`, `kIgnore`.
		* `backup_db_volumes_only` - (Optional, Boolean) Specifies whether to only backup volumes on which the specified databases reside. If not specified (default), all the volumes of the host will be protected.
		* `backup_system_dbs` - (Optional, Boolean) Specifies whether to backup system databases. If not specified then parameter is set to true.
		* `exclude_filters` - (Optional, List) Specifies the list of exclusion filters applied during the group creation or edit. These exclusion filters can be wildcard supported strings or regular expressions. Objects satisfying the will filters will be excluded during backup and also auto protected objects will be ignored if filtered by any of the filters.
		Nested schema for **exclude_filters**:
			* `filter_string` - (Optional, String) Specifies the filter string using wildcard supported strings or regular expressions.
			* `is_regular_expression` - (Optional, Boolean) Specifies whether the provided filter string is a regular expression or not. This needs to be explicitly set to true if user is trying to filter by regular expressions. Not providing this value in case of regular expression can result in unintended results. The default value is assumed to be false.
			  * Constraints: The default value is `false`.
		* `full_backups_copy_only` - (Optional, Boolean) Specifies whether full backups should be copy-only.
		* `incremental_backup_after_restart` - (Optional, Boolean) Specifies whether or to perform incremental backups the first time after a server restarts. By default, a full backup will be performed.
		* `indexing_policy` - (Optional, List) Specifies settings for indexing files found in an Object (such as a VM) so these files can be searched and recovered. This also specifies inclusion and exclusion rules that determine the directories to index.
		Nested schema for **indexing_policy**:
			* `enable_indexing` - (Required, Boolean) Specifies if the files found in an Object (such as a VM) should be indexed. If true (the default), files are indexed.
			* `exclude_paths` - (Optional, List) Array of Excluded Directories. Specifies a list of directories to exclude from indexing.Regular expression can also be specified to provide the directory paths. Example: /Users/<wildcard>/AppData.
			* `include_paths` - (Optional, List) Array of Indexed Directories. Specifies a list of directories to index. Regular expression can also be specified to provide the directory paths. Example: /Users/<wildcard>/AppData.
		* `log_backup_num_streams` - (Optional, Integer) Specifies the number of streams to be used for log backups.
		* `log_backup_with_clause` - (Optional, String) Specifies the WithClause to be used for log backups.
		* `objects` - (Required, List) Specifies the list of object ids to be protected.
		Nested schema for **objects**:
			* `id` - (Required, Integer) Specifies the ID of the object being protected. If this is a non leaf level object, then the object will be auto-protected unless leaf objects are specified for exclusion.
			* `name` - (Computed, String) Specifies the name of the object being protected.
			* `source_type` - (Computed, String) Specifies the type of source being protected.
		* `pre_post_script` - (Optional, List) Specifies the params for pre and post scripts.
		Nested schema for **pre_post_script**:
			* `post_script` - (Optional, List) Specifies the common params for PostBackup scripts.
			Nested schema for **post_script**:
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
			* `pre_script` - (Optional, List) Specifies the common params for PreBackup scripts.
			Nested schema for **pre_script**:
				* `continue_on_error` - (Optional, Boolean) Specifies if the script needs to continue even if there is an occurence of an error. If this flag is set to true, then Backup Run will start even if the pre backup script fails. If not specified or false, then backup run will not start when script fails.
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
		* `use_aag_preferences_from_server` - (Optional, Boolean) Specifies whether or not the AAG backup preferences specified on the SQL Server host should be used.
		* `user_db_backup_preference_type` - (Optional, String) Specifies the preference type for backing up user databases on the host.
		  * Constraints: Allowable values are: `kBackupAllDatabases`, `kBackupAllExceptAAGDatabases`, `kBackupOnlyAAGDatabases`.
* `name` - (Required, String) Specifies the name of the Protection Group.
* `oracle_params` - (Optional, List) Specifies the parameters to create Oracle Protection Group.
Nested schema for **oracle_params**:
	* `full_auto_kill_timeout_secs` - (Optional, Integer) Time in seconds after which the full backup of the database in given backup job should be auto-killed.
	* `incr_auto_kill_timeout_secs` - (Optional, Integer) Time in seconds after which the incremental backup of the database in given backup job should be auto-killed.
	* `log_auto_kill_timeout_secs` - (Optional, Integer) Time in seconds after which the log backup of the database in given backup job should be auto-killed.
	* `nfs_protocol` - (Optional, String) Specifies the preferred protocol to use if this device supports multiple protocols.
	  * Constraints: Allowable values are: `kNoProtocol`, `kNfs3`, `kNfs4_1`, `kCifs1`, `kCifs2`, `kCifs3`.
	* `objects` - (Required, List) Specifies the list of object ids to be protected.
	  * Constraints: The minimum length is `1` item.
	Nested schema for **objects**:
		* `db_params` - (Optional, List) Specifies the properties of the Oracle databases.
		Nested schema for **db_params**:
			* `database_id` - (Optional, Integer) Specifies the id of the Oracle database.
			* `database_name` - (Computed, String) Specifies the name of the Oracle database.
			* `db_channels` - (Optional, List) Specifies the Oracle database node channels info. If not specified, the default values assigned by the server are applied to all the databases.
			Nested schema for **db_channels**:
				* `archive_log_retention_days` - (Optional, Integer) Specifies the number of days archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after n days, set this to n.
				* `archive_log_retention_hours` - (Optional, Integer) Specifies the number of hours archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after k hours, set this to k.
				* `credentials` - (Optional, List) Specifies the object to hold username and password.
				Nested schema for **credentials**:
					* `password` - (Required, String) Specifies the password to access target entity.
					* `username` - (Required, String) Specifies the username to access target entity.
				* `database_node_list` - (Optional, List) Specifies the Node info from where we are allowed to take the backup/restore.
				Nested schema for **database_node_list**:
					* `channel_count` - (Optional, Integer) Specifies the number of channels to be created for this host. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host.
					* `host_id` - (Optional, String) Specifies the id of the database host from which backup is allowed.
					* `port` - (Optional, Integer) Specifies the port where the Database is listening.
					* `sbt_host_params` - (Optional, List) Specifies details about capturing Oracle SBT host info.
					Nested schema for **sbt_host_params**:
						* `sbt_library_path` - (Optional, String) Specifies the path of sbt library.
						* `view_fs_path` - (Optional, String) Specifies the IBM view path.
						* `vip_list` - (Optional, List) Specifies the list of IBM primary VIPs.
						* `vlan_info_list` - (Optional, List) Specifies the Vlan information for IBM cluster.
						Nested schema for **vlan_info_list**:
							* `gateway` - (Optional, String) Specifies the gateway of this VLAN.
							* `id` - (Optional, Integer) Specifies the Id of this VLAN.
							* `ip_list` - (Optional, List) Specifies the list of Ips in this VLAN.
							* `subnet_ip` - (Optional, String) Specifies the subnet Ip for this VLAN.
				* `database_unique_name` - (Optional, String) Specifies the unique Name of the database.
				* `database_uuid` - (Optional, String) Specifies the database unique id. This is an internal field and is filled by magneto master based on corresponding app entity id.
				* `default_channel_count` - (Optional, Integer) Specifies the default number of channels to use per node per database. This value is used on all Oracle Database Nodes unless databaseNodeList item's channelCount is specified for the node. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host. If the number of channels is unspecified here and unspecified within databaseNodeList, the above formula will be used to determine the same.
				* `dg_role_based_backup` - (Optional, List) Control the Oracle Data Guard role based backup.
				Nested schema for **dg_role_based_backup**:
					* `allow_backup_archivelog_on_any_role` - (Optional, Boolean) Specifies if the archive log backup is allowed on all the roles.
					  * Constraints: The default value is `false`.
					* `backup_on_dg_role` - (Optional, String) Specifies the Data Guard role for which backup is allowed.
					  * Constraints: Allowable values are: `kPrimary`, `kStandby`.
				* `enable_dg_primary_backup` - (Optional, Boolean) Specifies whether the database having the Primary role within Data Guard configuration is to be backed up.
				* `max_host_count` - (Optional, Integer) Specifies the maximum number of hosts from which backup/restore is allowed in parallel. This will be less than or equal to the number of databaseNode specified within databaseNodeList.
				* `rman_backup_type` - (Optional, String) Specifies the type of Oracle RMAN backup requested.
				  * Constraints: Allowable values are: `kImageCopy`, `kBackupSets`, `kSbt`.
		* `source_id` - (Required, Integer) Specifies the id of the host on which databases are hosted.
		* `source_name` - (Computed, String) Specifies the name of the host on which databases are hosted.
	* `persist_mountpoints` - (Optional, Boolean) Specifies whether the mountpoints created while backing up Oracle DBs should be persisted. Defaults to true if value is null to handle the backward compatibility for the upgrade case.
	  * Constraints: The default value is `true`.
	* `pre_post_script` - (Optional, List) Specifies the params for pre and post scripts.
	Nested schema for **pre_post_script**:
		* `post_script` - (Optional, List) Specifies the common params for PostBackup scripts.
		Nested schema for **post_script**:
			* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
			* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
			* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
			* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
			  * Constraints: The minimum value is `1`.
		* `pre_script` - (Optional, List) Specifies the common params for PreBackup scripts.
		Nested schema for **pre_script**:
			* `continue_on_error` - (Optional, Boolean) Specifies if the script needs to continue even if there is an occurence of an error. If this flag is set to true, then Backup Run will start even if the pre backup script fails. If not specified or false, then backup run will not start when script fails.
			* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
			* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
			* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
			* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
			  * Constraints: The minimum value is `1`.
	* `vlan_params` - (Optional, List) Specifies VLAN params associated with the backup/restore operation.
	Nested schema for **vlan_params**:
		* `disable_vlan` - (Optional, Boolean) If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the restore.
		* `interface_name` - (Optional, String) Interface group to use for backup/restore. If this is not specified, primary interface group for the cluster will be used.
		* `vlan_id` - (Optional, Integer) If this is set, then the Cohesity host name or the IP address associated with this VLAN is used for mounting Cohesity's view on the remote host.
* `pause_in_blackouts` - (Optional, Boolean) Specifies whether currently executing jobs should be paused if a blackout period specified by a policy starts. Available only if the selected policy has at least one blackout period. Default value is false. This field should not be set to true if 'abortInBlackouts' is sent as true.
* `physical_params` - (Optional, List) 
Nested schema for **physical_params**:
	* `file_protection_type_params` - (Optional, List) Specifies the parameters which are specific to Physical related Protection Groups.
	Nested schema for **file_protection_type_params**:
		* `allow_parallel_runs` - (Optional, Boolean) Specifies whether or not this job can have parallel runs.
		* `cobmr_backup` - (Optional, Boolean) Specifies whether to take CoBMR backup.
		* `continue_on_quiesce_failure` - (Optional, Boolean) Specifies whether to continue backing up on quiesce failure.
		* `dedup_exclusion_source_ids` - (Optional, List) Specifies ids of sources for which deduplication has to be disabled.
		* `excluded_vss_writers` - (Optional, List) Specifies writer names which should be excluded from physical file based backups.
		* `global_exclude_fs` - (Optional, List) Specifies global exclude filesystems which are applied to all sources in a job.
		* `global_exclude_paths` - (Optional, List) Specifies global exclude filters which are applied to all sources in a job.
		* `ignorable_errors` - (Optional, List) Specifies the Errors to be ignored in error db.
		  * Constraints: Allowable list items are: `kEOF`, `kNonExistent`.
		* `indexing_policy` - (Optional, List) Specifies settings for indexing files found in an Object (such as a VM) so these files can be searched and recovered. This also specifies inclusion and exclusion rules that determine the directories to index.
		Nested schema for **indexing_policy**:
			* `enable_indexing` - (Required, Boolean) Specifies if the files found in an Object (such as a VM) should be indexed. If true (the default), files are indexed.
			* `exclude_paths` - (Optional, List) Array of Excluded Directories. Specifies a list of directories to exclude from indexing.Regular expression can also be specified to provide the directory paths. Example: /Users/<wildcard>/AppData.
			* `include_paths` - (Optional, List) Array of Indexed Directories. Specifies a list of directories to index. Regular expression can also be specified to provide the directory paths. Example: /Users/<wildcard>/AppData.
		* `objects` - (Required, List) Specifies the list of objects protected by this Protection Group.
		  * Constraints: The minimum length is `1` item.
		Nested schema for **objects**:
			* `excluded_vss_writers` - (Optional, List) Specifies writer names which should be excluded from physical file based backups.
			* `file_paths` - (Optional, List) Specifies a list of file paths to be protected by this Protection Group.
			Nested schema for **file_paths**:
				* `excluded_paths` - (Optional, List) Specifies a set of paths nested under the include path which should be excluded from the Protection Group.
				* `included_path` - (Required, String) Specifies a path to be included on the source. All paths under this path will be included unless they are specifically mentioned in excluded paths.
				* `skip_nested_volumes` - (Optional, Boolean) Specifies whether to skip any nested volumes (both local and network) that are mounted under include path. Applicable only for windows sources.
			* `follow_nas_symlink_target` - (Optional, Boolean) Specifies whether to follow NAS target pointed by symlink for windows sources.
			* `id` - (Required, Integer) Specifies the ID of the object protected.
			* `metadata_file_path` - (Optional, String) Specifies the path of metadatafile on source. This file contains absolute paths of files that needs to be backed up on the same source.
			* `name` - (Computed, String) Specifies the name of the object protected.
			* `nested_volume_types_to_skip` - (Optional, List) Specifies mount types of nested volumes to be skipped.
			* `uses_path_level_skip_nested_volume_setting` - (Optional, Boolean) Specifies whether path level or object level skip nested volume setting will be used.
		* `perform_brick_based_deduplication` - (Optional, Boolean) Specifies whether or not to perform brick based deduplication on this Protection Group.
		* `perform_source_side_deduplication` - (Optional, Boolean) Specifies whether or not to perform source side deduplication on this Protection Group.
		* `pre_post_script` - (Optional, List) Specifies the params for pre and post scripts.
		Nested schema for **pre_post_script**:
			* `post_script` - (Optional, List) Specifies the common params for PostBackup scripts.
			Nested schema for **post_script**:
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
			* `pre_script` - (Optional, List) Specifies the common params for PreBackup scripts.
			Nested schema for **pre_script**:
				* `continue_on_error` - (Optional, Boolean) Specifies if the script needs to continue even if there is an occurence of an error. If this flag is set to true, then Backup Run will start even if the pre backup script fails. If not specified or false, then backup run will not start when script fails.
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
		* `quiesce` - (Optional, Boolean) Specifies Whether to take app-consistent snapshots by quiescing apps and the filesystem before taking a backup.
		* `task_timeouts` - (Optional, List) Specifies the timeouts for all the objects inside this Protection Group, for both full and incremental backups.
		Nested schema for **task_timeouts**:
			* `backup_type` - (Optional, String) The scheduled backup type(kFull, kRegular etc.).
			  * Constraints: Allowable values are: `kRegular`, `kFull`, `kLog`, `kSystem`, `kHydrateCDP`, `kStorageArraySnapshot`.
			* `timeout_mins` - (Optional, Integer) Specifies the timeout in mins.
	* `protection_type` - (Required, String) Specifies the Physical Protection Group type.
	  * Constraints: Allowable values are: `kFile`, `kVolume`.
	* `volume_protection_type_params` - (Optional, List) Specifies the parameters which are specific to Volume based physical Protection Groups.
	Nested schema for **volume_protection_type_params**:
		* `cobmr_backup` - (Optional, Boolean) Specifies whether to take a CoBMR backup.
		* `continue_on_quiesce_failure` - (Optional, Boolean) Specifies whether to continue backing up on quiesce failure.
		* `dedup_exclusion_source_ids` - (Optional, List) Specifies ids of sources for which deduplication has to be disabled.
		* `excluded_vss_writers` - (Optional, List) Specifies writer names which should be excluded from physical volume based backups.
		* `incremental_backup_after_restart` - (Optional, Boolean) Specifies whether or not to perform an incremental backup after the server restarts. This is applicable to windows environments.
		* `indexing_policy` - (Optional, List) Specifies settings for indexing files found in an Object (such as a VM) so these files can be searched and recovered. This also specifies inclusion and exclusion rules that determine the directories to index.
		Nested schema for **indexing_policy**:
			* `enable_indexing` - (Required, Boolean) Specifies if the files found in an Object (such as a VM) should be indexed. If true (the default), files are indexed.
			* `exclude_paths` - (Optional, List) Array of Excluded Directories. Specifies a list of directories to exclude from indexing.Regular expression can also be specified to provide the directory paths. Example: /Users/<wildcard>/AppData.
			* `include_paths` - (Optional, List) Array of Indexed Directories. Specifies a list of directories to index. Regular expression can also be specified to provide the directory paths. Example: /Users/<wildcard>/AppData.
		* `objects` - (Required, List)
		  * Constraints: The minimum length is `1` item.
		Nested schema for **objects**:
			* `enable_system_backup` - (Optional, Boolean) Specifies whether or not to take a system backup. Applicable only for windows sources.
			* `excluded_vss_writers` - (Optional, List) Specifies writer names which should be excluded from physical volume based backups for a given source.
			* `id` - (Required, Integer) Specifies the ID of the object protected.
			* `name` - (Computed, String) Specifies the name of the object protected.
			* `volume_guids` - (Optional, List) Specifies the list of GUIDs of volumes protected. If empty, then all volumes will be protected by default.
		* `perform_source_side_deduplication` - (Optional, Boolean) Specifies whether or not to perform source side deduplication on this Protection Group.
		* `pre_post_script` - (Optional, List) Specifies the params for pre and post scripts.
		Nested schema for **pre_post_script**:
			* `post_script` - (Optional, List) Specifies the common params for PostBackup scripts.
			Nested schema for **post_script**:
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
			* `pre_script` - (Optional, List) Specifies the common params for PreBackup scripts.
			Nested schema for **pre_script**:
				* `continue_on_error` - (Optional, Boolean) Specifies if the script needs to continue even if there is an occurence of an error. If this flag is set to true, then Backup Run will start even if the pre backup script fails. If not specified or false, then backup run will not start when script fails.
				* `is_active` - (Optional, Boolean) Specifies whether the script should be enabled, default value set to true.
				* `params` - (Optional, String) Specifies the arguments or parameters and values to pass into the remote script. For example if the script expects values for the 'database' and 'user' parameters, specify the parameters and values using the following string: "database=myDatabase user=me".
				* `path` - (Required, String) Specifies the absolute path to the script on the remote host.
				* `timeout_secs` - (Optional, Integer) Specifies the timeout of the script in seconds. The script will be killed if it exceeds this value. By default, no timeout will occur if left empty.
				  * Constraints: The minimum value is `1`.
		* `quiesce` - (Optional, Boolean) Specifies Whether to take app-consistent snapshots by quiescing apps and the filesystem before taking a backup.
* `policy_id` - (Required, String) Specifies the unique id of the Protection Policy associated with the Protection Group. The Policy provides retry settings Protection Schedules, Priority, SLA, etc.
* `priority` - (Optional, String) Specifies the priority of the Protection Group.
  * Constraints: Allowable values are: `kLow`, `kMedium`, `kHigh`.
* `qos_policy` - (Optional, String) Specifies whether the Protection Group will be written to HDD or SSD.
  * Constraints: Allowable values are: `kBackupHDD`, `kBackupSSD`, `kTestAndDevHigh`, `kBackupAll`.
* `sap_hana_params` - (Optional, List) Specifies parameters related to the SAP HANA Protection job.
Nested schema for **sap_hana_params**:
	* `concurrency` - (Optional, Integer) Specifies the maximum number of concurrent IO Streams that will be created to exchange data with the cluster. If not specified, the default value is taken as 1.
	  * Constraints: The default value is `8`.
	* `delta` - (Required, String) Specifies the incremental backup delta (incremental/differential).
	* `exclude_object_ids` - (Optional, List) Specifies the objects to be excluded in the Protection Group.
	* `objects` - (Required, List) Specifies a list of fully qualified names of the objects to be protected.
	  * Constraints: The minimum length is `1` item.
	Nested schema for **objects**:
		* `id` - (Optional, Integer) Specifies the ID of the object.
		* `name` - (Optional, String) Specifies the fully qualified name of the object.
	* `source_id` - (Required, Integer) Specifies the source Id of the objects to be protected.
* `sla` - (Optional, List) Specifies the SLA parameters for this Protection Group.
Nested schema for **sla**:
	* `backup_run_type` - (Optional, String) Specifies the type of run this rule should apply to.
	  * Constraints: Allowable values are: `kIncremental`, `kFull`, `kLog`.
	* `sla_minutes` - (Optional, Integer) Specifies the number of minutes allotted to a run of the specified type before SLA is considered violated.
	  * Constraints: The minimum value is `1`.
* `start_time` - (Optional, List) Specifies the time of day. Used for scheduling purposes.
Nested schema for **start_time**:
	* `hour` - (Required, Integer) Specifies the hour of the day (0-23).
	  * Constraints: The maximum value is `23`. The minimum value is `0`.
	* `minute` - (Required, Integer) Specifies the minute of the hour (0-59).
	  * Constraints: The maximum value is `59`. The minimum value is `0`.
	* `time_zone` - (Optional, String) Specifies the time zone of the user. If not specified, default value is assumed as America/Los_Angeles.
	  * Constraints: The default value is `America/Los_Angeles`.
* `x_ibm_tenant_id` - (Required, String) Specifies the key to be used to encrypt the source credential. If includeSourceCredentials is set to true this key must be specified.

## Attribute Reference

After your resource is created, you can read values from the listed arguments and the following attributes.

* `id` - The unique identifier of the backup_recovery_protection_group.
* `cluster_id` - (String) Specifies the cluster ID.
* `group_id` - The unique identifier of the group ID.
* `group_id` - The unique identifier of the group.
* `invalid_entities` - (List) Specifies the Information about invalid entities. An entity will be considered invalid if it is part of an active protection group but has lost compatibility for the given backup type.
Nested schema for **invalid_entities**:
	* `id` - (Integer) Specifies the ID of the object.
	* `name` - (String) Specifies the name of the object.
	* `parent_source_id` - (Integer) Specifies the id of the parent source of the object.
	* `parent_source_name` - (String) Specifies the name of the parent source of the object.
* `is_active` - (Boolean) Specifies if the Protection Group is active or not.
* `is_deleted` - (Boolean) Specifies if the Protection Group has been deleted.
* `is_protect_once` - (Boolean) Specifies if the the Protection Group is using a protect once type of policy. This field is helpful to identify run happen for this group.
* `last_run` - (List) Specifies the parameters which are common between Protection Group runs of all Protection Groups.
Nested schema for **last_run**:
	* `archival_info` - (List) Specifies summary information about archival run.
	Nested schema for **archival_info**:
		* `archival_target_results` - (List) Archival results for each archival target.
		Nested schema for **archival_target_results**:
			* `archival_task_id` - (String) Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.
			* `cancelled_app_objects_count` - (Integer) Specifies the count of app objects for which backup was cancelled.
			* `cancelled_objects_count` - (Integer) Specifies the count of objects for which backup was cancelled.
			* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
			Nested schema for **data_lock_constraints**:
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
				* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
				  * Constraints: Allowable values are: `Compliance`, `Administrative`.
			* `end_time_usecs` - (Integer) Specifies the end time of replication run in Unix epoch Timestamp(in microseconds) for an archival target.
			* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
			* `failed_app_objects_count` - (Integer) Specifies the count of app objects for which backup failed.
			* `failed_objects_count` - (Integer) Specifies the count of objects for which backup failed.
			* `indexing_task_id` - (String) Progress monitor task for indexing.
			* `is_cad_archive` - (Boolean) Whether this is CAD archive or not.
			* `is_forever_incremental` - (Boolean) Whether this is forever incremental or not.
			* `is_incremental` - (Boolean) Whether this is an incremental archive. If set to true, this is an incremental archive, otherwise this is a full archive.
			* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
			* `is_sla_violated` - (Boolean) Indicated if SLA has been violated for this run.
			* `message` - (String) Message about the archival run.
			* `on_legal_hold` - (Boolean) Specifies the legal hold status for a archival target.
			* `ownership_context` - (String) Specifies the ownership context for the target.
			  * Constraints: Allowable values are: `Local`, `FortKnox`.
			* `progress_task_id` - (String) Progress monitor task id for archival.
			* `queued_time_usecs` - (Integer) Specifies the time when the archival is queued for schedule in Unix epoch Timestamp(in microseconds) for a target.
			* `run_type` - (String) Type of Protection Group run. 'kRegular' indicates an incremental (CBT) backup. Incremental backups utilizing CBT (if supported) are captured of the target protection objects. The first run of a kRegular schedule captures all the blocks. 'kFull' indicates a full (no CBT) backup. A complete backup (all blocks) of the target protection objects are always captured and Change Block Tracking (CBT) is not utilized. 'kLog' indicates a Database Log backup. Capture the database transaction logs to allow rolling back to a specific point in time. 'kSystem' indicates system volume backup. It produces an image for bare metal recovery.
			  * Constraints: Allowable values are: `kRegular`, `kFull`, `kLog`, `kSystem`, `kHydrateCDP`, `kStorageArraySnapshot`.
			* `snapshot_id` - (String) Snapshot id for a successful snapshot. This field will not be set if the archival Run fails to take the snapshot.
			* `start_time_usecs` - (Integer) Specifies the start time of replication run in Unix epoch Timestamp(in microseconds) for an archival target.
			* `stats` - (List) Specifies statistics about archival data.
			Nested schema for **stats**:
				* `avg_logical_transfer_rate_bps` - (Integer) Specifies the average rate of transfer in bytes per second.
				* `backup_file_count` - (Integer) Specifies the total number of file and directory entities that are backed up in this run. Only applicable to file based backups.
				* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
				* `file_walk_done` - (Boolean) Specifies whether the file system walk is done. Only applicable to file based backups.
				* `logical_bytes_transferred` - (Integer) Specifies the logical bytes transferred.
				* `logical_size_bytes` - (Integer) Specifies the logicalSizeBytes.
				* `physical_bytes_transferred` - (Integer) Specifies the physical bytes transferred.
				* `total_file_count` - (Integer) Specifies the total number of file and directory entities visited in this backup. Only applicable to file based backups.
			* `stats_task_id` - (String) Run Stats task id for archival.
			* `status` - (String) Status of the replication run for an archival target. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
			  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
			* `successful_app_objects_count` - (Integer) Specifies the count of app objects for which backup was successful.
			* `successful_objects_count` - (Integer) Specifies the count of objects for which backup was successful.
			* `target_id` - (Integer) Specifies the archival target ID.
			* `target_name` - (String) Specifies the archival target name.
			* `target_type` - (String) Specifies the archival target type.
			  * Constraints: Allowable values are: `Tape`, `Cloud`, `Nas`.
			* `tier_settings` - (List) Specifies the tier info for archival.
			Nested schema for **tier_settings**:
				* `aws_tiering` - (List) Specifies aws tiers.
				Nested schema for **aws_tiering**:
					* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
					Nested schema for **tiers**:
						* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
						* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
						  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
						* `tier_type` - (String) Specifies the AWS tier types.
						  * Constraints: Allowable values are: `kAmazonS3Standard`, `kAmazonS3StandardIA`, `kAmazonS3OneZoneIA`, `kAmazonS3IntelligentTiering`, `kAmazonS3Glacier`, `kAmazonS3GlacierDeepArchive`.
				* `azure_tiering` - (List) Specifies Azure tiers.
				Nested schema for **azure_tiering**:
					* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
					Nested schema for **tiers**:
						* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
						* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
						  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
						* `tier_type` - (String) Specifies the Azure tier types.
						  * Constraints: Allowable values are: `kAzureTierHot`, `kAzureTierCool`, `kAzureTierArchive`.
				* `cloud_platform` - (String) Specifies the cloud platform to enable tiering.
				  * Constraints: Allowable values are: `AWS`, `Azure`, `Oracle`, `Google`.
				* `current_tier_type` - (String) Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.
				  * Constraints: Allowable values are: `kAmazonS3Standard`, `kAmazonS3StandardIA`, `kAmazonS3OneZoneIA`, `kAmazonS3IntelligentTiering`, `kAmazonS3Glacier`, `kAmazonS3GlacierDeepArchive`, `kAzureTierHot`, `kAzureTierCool`, `kAzureTierArchive`, `kGoogleStandard`, `kGoogleRegional`, `kGoogleMultiRegional`, `kGoogleNearline`, `kGoogleColdline`, `kOracleTierStandard`, `kOracleTierArchive`.
				* `google_tiering` - (List) Specifies Google tiers.
				Nested schema for **google_tiering**:
					* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
					Nested schema for **tiers**:
						* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
						* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
						  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
						* `tier_type` - (String) Specifies the Google tier types.
						  * Constraints: Allowable values are: `kGoogleStandard`, `kGoogleRegional`, `kGoogleMultiRegional`, `kGoogleNearline`, `kGoogleColdline`.
				* `oracle_tiering` - (List) Specifies Oracle tiers.
				Nested schema for **oracle_tiering**:
					* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
					Nested schema for **tiers**:
						* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
						* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
						  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
						* `tier_type` - (String) Specifies the Oracle tier types.
						  * Constraints: Allowable values are: `kOracleTierStandard`, `kOracleTierArchive`.
			* `usage_type` - (String) Specifies the usage type for the target.
			  * Constraints: Allowable values are: `Archival`, `Tiering`, `Rpaas`.
			* `worm_properties` - (List) Specifies the WORM related properties for this archive.
			Nested schema for **worm_properties**:
				* `is_archive_worm_compliant` - (Boolean) Specifies whether this archive run is WORM compliant.
				* `worm_expiry_time_usecs` - (Integer) Specifies the time at which the WORM protection expires.
				* `worm_non_compliance_reason` - (String) Specifies reason of archive not being worm compliant.
	* `cloud_spin_info` - (List) Specifies summary information about cloud spin run.
	Nested schema for **cloud_spin_info**:
		* `cloud_spin_target_results` - (List) Cloud Spin results for each Cloud Spin target.
		Nested schema for **cloud_spin_target_results**:
			* `aws_params` - (List) Specifies various resources when converting and deploying a VM to AWS.
			Nested schema for **aws_params**:
				* `custom_tag_list` - (List) Specifies tags of various resources when converting and deploying a VM to AWS.
				Nested schema for **custom_tag_list**:
					* `key` - (String) Specifies key of the custom tag.
					* `value` - (String) Specifies value of the custom tag.
				* `region` - (Integer) Specifies id of the AWS region in which to deploy the VM.
				* `subnet_id` - (Integer) Specifies id of the subnet within above VPC.
				* `vpc_id` - (Integer) Specifies id of the Virtual Private Cloud to chose for the instance type.
			* `azure_params` - (List) Specifies various resources when converting and deploying a VM to Azure.
			Nested schema for **azure_params**:
				* `availability_set_id` - (Integer) Specifies the availability set.
				* `network_resource_group_id` - (Integer) Specifies id of the resource group for the selected virtual network.
				* `resource_group_id` - (Integer) Specifies id of the Azure resource group. Its value is globally unique within Azure.
				* `storage_account_id` - (Integer) Specifies id of the storage account that will contain the storage container within which we will create the blob that will become the VHD disk for the cloned VM.
				* `storage_container_id` - (Integer) Specifies id of the storage container within the above storage account.
				* `storage_resource_group_id` - (Integer) Specifies id of the resource group for the selected storage account.
				* `temp_vm_resource_group_id` - (Integer) Specifies id of the temporary Azure resource group.
				* `temp_vm_storage_account_id` - (Integer) Specifies id of the temporary VM storage account that will contain the storage container within which we will create the blob that will become the VHD disk for the cloned VM.
				* `temp_vm_storage_container_id` - (Integer) Specifies id of the temporary VM storage container within the above storage account.
				* `temp_vm_subnet_id` - (Integer) Specifies Id of the temporary VM subnet within the above virtual network.
				* `temp_vm_virtual_network_id` - (Integer) Specifies Id of the temporary VM Virtual Network.
			* `cloudspin_task_id` - (String) Task ID for a CloudSpin protection run.
			* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
			Nested schema for **data_lock_constraints**:
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
				* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
				  * Constraints: Allowable values are: `Compliance`, `Administrative`.
			* `end_time_usecs` - (Integer) Specifies the end time of Cloud Spin in Unix epoch Timestamp(in microseconds) for a target.
			* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds) for an object.
			* `id` - (Integer) Specifies the unique id of the cloud spin entity.
			* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
			* `message` - (String) Message about the Cloud Spin run.
			* `name` - (String) Specifies the name of the already added cloud spin target.
			* `on_legal_hold` - (Boolean) Specifies the legal hold status for a cloud spin target.
			* `progress_task_id` - (String) Progress monitor task id for Cloud Spin run.
			* `start_time_usecs` - (Integer) Specifies the start time of Cloud Spin in Unix epoch Timestamp(in microseconds) for a target.
			* `stats` - (List) Specifies statistics about Cloud Spin data.
			Nested schema for **stats**:
				* `physical_bytes_transferred` - (Integer) Specifies the physical bytes transferred.
			* `status` - (String) Status of the Cloud Spin for a target. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
			  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
	* `environment` - (String) Specifies the environment of the Protection Group.
	* `externally_triggered_backup_tag` - (String) The tag of externally triggered backup job.
	* `has_local_snapshot` - (Boolean) Specifies whether the run has a local snapshot. For cloud retrieved runs there may not be local snapshots.
	* `id` - (String) Specifies the ID of the Protection Group run.
	* `is_cloud_archival_direct` - (Boolean) Specifies whether the run is a CAD run if cloud archive direct feature is enabled. If this field is true, the primary backup copy will only be available at the given archived location.
	* `is_local_snapshots_deleted` - (Boolean) Specifies if snapshots for this run has been deleted.
	* `is_replication_run` - (Boolean) Specifies if this protection run is a replication run.
	* `local_backup_info` - (List) Specifies summary information about local snapshot run across all objects.
	Nested schema for **local_backup_info**:
		* `cancelled_app_objects_count` - (Integer) Specifies the count of app objects for which backup was cancelled.
		* `cancelled_objects_count` - (Integer) Specifies the count of objects for which backup was cancelled.
		* `data_lock` - (String) This field is deprecated. Use DataLockConstraints field instead.
		  * Constraints: Allowable values are: `Compliance`, `Administrative`.
		* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
		Nested schema for **data_lock_constraints**:
			* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
			* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
			  * Constraints: Allowable values are: `Compliance`, `Administrative`.
		* `end_time_usecs` - (Integer) Specifies the end time of backup run in Unix epoch Timestamp(in microseconds).
		* `failed_app_objects_count` - (Integer) Specifies the count of app objects for which backup failed.
		* `failed_objects_count` - (Integer) Specifies the count of objects for which backup failed.
		* `indexing_task_id` - (String) Progress monitor task for indexing.
		* `is_sla_violated` - (Boolean) Indicated if SLA has been violated for this run.
		* `local_snapshot_stats` - (List) Specifies statistics about local snapshot.
		Nested schema for **local_snapshot_stats**:
			* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
			* `bytes_written` - (Integer) Specifies total size of data in bytes written after taking backup.
			* `logical_size_bytes` - (Integer) Specifies total logical size of object(s) in bytes.
		* `local_task_id` - (String) Task ID for a local protection run.
		* `messages` - (List) Message about the backup run.
		* `progress_task_id` - (String) Progress monitor task id for local backup run.
		* `run_type` - (String) Type of Protection Group run. 'kRegular' indicates an incremental (CBT) backup. Incremental backups utilizing CBT (if supported) are captured of the target protection objects. The first run of a kRegular schedule captures all the blocks. 'kFull' indicates a full (no CBT) backup. A complete backup (all blocks) of the target protection objects are always captured and Change Block Tracking (CBT) is not utilized. 'kLog' indicates a Database Log backup. Capture the database transaction logs to allow rolling back to a specific point in time. 'kSystem' indicates system volume backup. It produces an image for bare metal recovery. 'kStorageArraySnapshot' indicates storage array snapshot backup.
		  * Constraints: Allowable values are: `kRegular`, `kFull`, `kLog`, `kSystem`, `kHydrateCDP`, `kStorageArraySnapshot`.
		* `skipped_objects_count` - (Integer) Specifies the count of objects for which backup was skipped.
		* `start_time_usecs` - (Integer) Specifies the start time of backup run in Unix epoch Timestamp(in microseconds).
		* `stats_task_id` - (String) Stats task id for local backup run.
		* `status` - (String) Status of the backup run. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
		  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
		* `successful_app_objects_count` - (Integer) Specifies the count of app objects for which backup was successful.
		* `successful_objects_count` - (Integer) Specifies the count of objects for which backup was successful.
	* `objects` - (List) Snapahot, replication, archival results for each object.
	Nested schema for **objects**:
		* `archival_info` - (List) Specifies information about archival run for an object.
		Nested schema for **archival_info**:
			* `archival_target_results` - (List) Archival result for an archival target.
			Nested schema for **archival_target_results**:
				* `archival_task_id` - (String) Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.
				* `cancelled_app_objects_count` - (Integer) Specifies the count of app objects for which backup was cancelled.
				* `cancelled_objects_count` - (Integer) Specifies the count of objects for which backup was cancelled.
				* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
				Nested schema for **data_lock_constraints**:
					* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
					* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
					  * Constraints: Allowable values are: `Compliance`, `Administrative`.
				* `end_time_usecs` - (Integer) Specifies the end time of replication run in Unix epoch Timestamp(in microseconds) for an archival target.
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
				* `failed_app_objects_count` - (Integer) Specifies the count of app objects for which backup failed.
				* `failed_objects_count` - (Integer) Specifies the count of objects for which backup failed.
				* `indexing_task_id` - (String) Progress monitor task for indexing.
				* `is_cad_archive` - (Boolean) Whether this is CAD archive or not.
				* `is_forever_incremental` - (Boolean) Whether this is forever incremental or not.
				* `is_incremental` - (Boolean) Whether this is an incremental archive. If set to true, this is an incremental archive, otherwise this is a full archive.
				* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
				* `is_sla_violated` - (Boolean) Indicated if SLA has been violated for this run.
				* `message` - (String) Message about the archival run.
				* `on_legal_hold` - (Boolean) Specifies the legal hold status for a archival target.
				* `ownership_context` - (String) Specifies the ownership context for the target.
				  * Constraints: Allowable values are: `Local`, `FortKnox`.
				* `progress_task_id` - (String) Progress monitor task id for archival.
				* `queued_time_usecs` - (Integer) Specifies the time when the archival is queued for schedule in Unix epoch Timestamp(in microseconds) for a target.
				* `run_type` - (String) Type of Protection Group run. 'kRegular' indicates an incremental (CBT) backup. Incremental backups utilizing CBT (if supported) are captured of the target protection objects. The first run of a kRegular schedule captures all the blocks. 'kFull' indicates a full (no CBT) backup. A complete backup (all blocks) of the target protection objects are always captured and Change Block Tracking (CBT) is not utilized. 'kLog' indicates a Database Log backup. Capture the database transaction logs to allow rolling back to a specific point in time. 'kSystem' indicates system volume backup. It produces an image for bare metal recovery.
				  * Constraints: Allowable values are: `kRegular`, `kFull`, `kLog`, `kSystem`, `kHydrateCDP`, `kStorageArraySnapshot`.
				* `snapshot_id` - (String) Snapshot id for a successful snapshot. This field will not be set if the archival Run fails to take the snapshot.
				* `start_time_usecs` - (Integer) Specifies the start time of replication run in Unix epoch Timestamp(in microseconds) for an archival target.
				* `stats` - (List) Specifies statistics about archival data.
				Nested schema for **stats**:
					* `avg_logical_transfer_rate_bps` - (Integer) Specifies the average rate of transfer in bytes per second.
					* `backup_file_count` - (Integer) Specifies the total number of file and directory entities that are backed up in this run. Only applicable to file based backups.
					* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
					* `file_walk_done` - (Boolean) Specifies whether the file system walk is done. Only applicable to file based backups.
					* `logical_bytes_transferred` - (Integer) Specifies the logical bytes transferred.
					* `logical_size_bytes` - (Integer) Specifies the logicalSizeBytes.
					* `physical_bytes_transferred` - (Integer) Specifies the physical bytes transferred.
					* `total_file_count` - (Integer) Specifies the total number of file and directory entities visited in this backup. Only applicable to file based backups.
				* `stats_task_id` - (String) Run Stats task id for archival.
				* `status` - (String) Status of the replication run for an archival target. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
				  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
				* `successful_app_objects_count` - (Integer) Specifies the count of app objects for which backup was successful.
				* `successful_objects_count` - (Integer) Specifies the count of objects for which backup was successful.
				* `target_id` - (Integer) Specifies the archival target ID.
				* `target_name` - (String) Specifies the archival target name.
				* `target_type` - (String) Specifies the archival target type.
				  * Constraints: Allowable values are: `Tape`, `Cloud`, `Nas`.
				* `tier_settings` - (List) Specifies the tier info for archival.
				Nested schema for **tier_settings**:
					* `aws_tiering` - (List) Specifies aws tiers.
					Nested schema for **aws_tiering**:
						* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
						Nested schema for **tiers**:
							* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
							* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
							  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
							* `tier_type` - (String) Specifies the AWS tier types.
							  * Constraints: Allowable values are: `kAmazonS3Standard`, `kAmazonS3StandardIA`, `kAmazonS3OneZoneIA`, `kAmazonS3IntelligentTiering`, `kAmazonS3Glacier`, `kAmazonS3GlacierDeepArchive`.
					* `azure_tiering` - (List) Specifies Azure tiers.
					Nested schema for **azure_tiering**:
						* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
						Nested schema for **tiers**:
							* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
							* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
							  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
							* `tier_type` - (String) Specifies the Azure tier types.
							  * Constraints: Allowable values are: `kAzureTierHot`, `kAzureTierCool`, `kAzureTierArchive`.
					* `cloud_platform` - (String) Specifies the cloud platform to enable tiering.
					  * Constraints: Allowable values are: `AWS`, `Azure`, `Oracle`, `Google`.
					* `current_tier_type` - (String) Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.
					  * Constraints: Allowable values are: `kAmazonS3Standard`, `kAmazonS3StandardIA`, `kAmazonS3OneZoneIA`, `kAmazonS3IntelligentTiering`, `kAmazonS3Glacier`, `kAmazonS3GlacierDeepArchive`, `kAzureTierHot`, `kAzureTierCool`, `kAzureTierArchive`, `kGoogleStandard`, `kGoogleRegional`, `kGoogleMultiRegional`, `kGoogleNearline`, `kGoogleColdline`, `kOracleTierStandard`, `kOracleTierArchive`.
					* `google_tiering` - (List) Specifies Google tiers.
					Nested schema for **google_tiering**:
						* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
						Nested schema for **tiers**:
							* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
							* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
							  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
							* `tier_type` - (String) Specifies the Google tier types.
							  * Constraints: Allowable values are: `kGoogleStandard`, `kGoogleRegional`, `kGoogleMultiRegional`, `kGoogleNearline`, `kGoogleColdline`.
					* `oracle_tiering` - (List) Specifies Oracle tiers.
					Nested schema for **oracle_tiering**:
						* `tiers` - (List) Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.
						Nested schema for **tiers**:
							* `move_after` - (Integer) Specifies the time period after which the backup will be moved from current tier to next tier.
							* `move_after_unit` - (String) Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.
							  * Constraints: Allowable values are: `Days`, `Weeks`, `Months`, `Years`.
							* `tier_type` - (String) Specifies the Oracle tier types.
							  * Constraints: Allowable values are: `kOracleTierStandard`, `kOracleTierArchive`.
				* `usage_type` - (String) Specifies the usage type for the target.
				  * Constraints: Allowable values are: `Archival`, `Tiering`, `Rpaas`.
				* `worm_properties` - (List) Specifies the WORM related properties for this archive.
				Nested schema for **worm_properties**:
					* `is_archive_worm_compliant` - (Boolean) Specifies whether this archive run is WORM compliant.
					* `worm_expiry_time_usecs` - (Integer) Specifies the time at which the WORM protection expires.
					* `worm_non_compliance_reason` - (String) Specifies reason of archive not being worm compliant.
		* `cloud_spin_info` - (List) Specifies information about Cloud Spin run for an object.
		Nested schema for **cloud_spin_info**:
			* `cloud_spin_target_results` - (List) Cloud Spin result for a target.
			Nested schema for **cloud_spin_target_results**:
				* `aws_params` - (List) Specifies various resources when converting and deploying a VM to AWS.
				Nested schema for **aws_params**:
					* `custom_tag_list` - (List) Specifies tags of various resources when converting and deploying a VM to AWS.
					Nested schema for **custom_tag_list**:
						* `key` - (String) Specifies key of the custom tag.
						* `value` - (String) Specifies value of the custom tag.
					* `region` - (Integer) Specifies id of the AWS region in which to deploy the VM.
					* `subnet_id` - (Integer) Specifies id of the subnet within above VPC.
					* `vpc_id` - (Integer) Specifies id of the Virtual Private Cloud to chose for the instance type.
				* `azure_params` - (List) Specifies various resources when converting and deploying a VM to Azure.
				Nested schema for **azure_params**:
					* `availability_set_id` - (Integer) Specifies the availability set.
					* `network_resource_group_id` - (Integer) Specifies id of the resource group for the selected virtual network.
					* `resource_group_id` - (Integer) Specifies id of the Azure resource group. Its value is globally unique within Azure.
					* `storage_account_id` - (Integer) Specifies id of the storage account that will contain the storage container within which we will create the blob that will become the VHD disk for the cloned VM.
					* `storage_container_id` - (Integer) Specifies id of the storage container within the above storage account.
					* `storage_resource_group_id` - (Integer) Specifies id of the resource group for the selected storage account.
					* `temp_vm_resource_group_id` - (Integer) Specifies id of the temporary Azure resource group.
					* `temp_vm_storage_account_id` - (Integer) Specifies id of the temporary VM storage account that will contain the storage container within which we will create the blob that will become the VHD disk for the cloned VM.
					* `temp_vm_storage_container_id` - (Integer) Specifies id of the temporary VM storage container within the above storage account.
					* `temp_vm_subnet_id` - (Integer) Specifies Id of the temporary VM subnet within the above virtual network.
					* `temp_vm_virtual_network_id` - (Integer) Specifies Id of the temporary VM Virtual Network.
				* `cloudspin_task_id` - (String) Task ID for a CloudSpin protection run.
				* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
				Nested schema for **data_lock_constraints**:
					* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
					* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
					  * Constraints: Allowable values are: `Compliance`, `Administrative`.
				* `end_time_usecs` - (Integer) Specifies the end time of Cloud Spin in Unix epoch Timestamp(in microseconds) for a target.
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds) for an object.
				* `id` - (Integer) Specifies the unique id of the cloud spin entity.
				* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
				* `message` - (String) Message about the Cloud Spin run.
				* `name` - (String) Specifies the name of the already added cloud spin target.
				* `on_legal_hold` - (Boolean) Specifies the legal hold status for a cloud spin target.
				* `progress_task_id` - (String) Progress monitor task id for Cloud Spin run.
				* `start_time_usecs` - (Integer) Specifies the start time of Cloud Spin in Unix epoch Timestamp(in microseconds) for a target.
				* `stats` - (List) Specifies statistics about Cloud Spin data.
				Nested schema for **stats**:
					* `physical_bytes_transferred` - (Integer) Specifies the physical bytes transferred.
				* `status` - (String) Status of the Cloud Spin for a target. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
				  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
		* `local_snapshot_info` - (List) Specifies information about backup run for an object.
		Nested schema for **local_snapshot_info**:
			* `failed_attempts` - (List) Failed backup attempts for an object.
			Nested schema for **failed_attempts**:
				* `admitted_time_usecs` - (Integer) Specifies the time at which the backup task was admitted to run in Unix epoch Timestamp(in microseconds) for an object.
				* `end_time_usecs` - (Integer) Specifies the end time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `message` - (String) A message about the error if encountered while performing backup.
				* `permit_grant_time_usecs` - (Integer) Specifies the time when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated to the time when permit is granted again.
				* `progress_task_id` - (String) Progress monitor task for an object.
				* `queue_duration_usecs` - (Integer) Specifies the duration between the startTime and when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated considering the time when permit is granted again. Queue duration = PermitGrantTimeUsecs - StartTimeUsecs.
				* `snapshot_creation_time_usecs` - (Integer) Specifies the time at which the source snapshot was taken in Unix epoch Timestamp(in microseconds) for an object.
				* `start_time_usecs` - (Integer) Specifies the start time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `stats` - (List) Specifies statistics about local snapshot.
				Nested schema for **stats**:
					* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
					* `bytes_written` - (Integer) Specifies total size of data in bytes written after taking backup.
					* `logical_size_bytes` - (Integer) Specifies total logical size of object(s) in bytes.
				* `status` - (String) Status of the attempt for an object. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Pausing' indicates that the ongoing run is in the process of being paused. 'Resuming' indicates that the already paused run is in the process of being running again. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
				  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
			* `snapshot_info` - (List) Snapshot info for an object.
			Nested schema for **snapshot_info**:
				* `admitted_time_usecs` - (Integer) Specifies the time at which the backup task was admitted to run in Unix epoch Timestamp(in microseconds) for an object.
				* `backup_file_count` - (Integer) The total number of file and directory entities that are backed up in this run. Only applicable to file based backups.
				* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
				Nested schema for **data_lock_constraints**:
					* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
					* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
					  * Constraints: Allowable values are: `Compliance`, `Administrative`.
				* `end_time_usecs` - (Integer) Specifies the end time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds) for an object.
				* `indexing_task_id` - (String) Progress monitor task for the indexing of documents in an object.
				* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
				* `permit_grant_time_usecs` - (Integer) Specifies the time when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated to the time when permit is granted again.
				* `progress_task_id` - (String) Progress monitor task for backup of the object.
				* `queue_duration_usecs` - (Integer) Specifies the duration between the startTime and when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated considering the time when permit is granted again. Queue duration = PermitGrantTimeUsecs - StartTimeUsecs.
				* `snapshot_creation_time_usecs` - (Integer) Specifies the time at which the source snapshot was taken in Unix epoch Timestamp(in microseconds) for an object.
				* `snapshot_id` - (String) Snapshot id for a successful snapshot. This field will not be set if the Protection Group Run has no successful attempt.
				* `start_time_usecs` - (Integer) Specifies the start time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `stats` - (List) Specifies statistics about local snapshot.
				Nested schema for **stats**:
					* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
					* `bytes_written` - (Integer) Specifies total size of data in bytes written after taking backup.
					* `logical_size_bytes` - (Integer) Specifies total logical size of object(s) in bytes.
				* `stats_task_id` - (String) Stats task for an object.
				* `status` - (String) Status of snapshot.
				  * Constraints: Allowable values are: `kInProgress`, `kSuccessful`, `kFailed`, `kWaitingForNextAttempt`, `kWarning`, `kCurrentAttemptPaused`, `kCurrentAttemptResuming`, `kCurrentAttemptPausing`, `kWaitingForOlderBackupRun`.
				* `status_message` - (String) A message decribing the status. This will be populated currently only for kWaitingForOlderBackupRun status.
				* `total_file_count` - (Integer) The total number of file and directory entities visited in this backup. Only applicable to file based backups.
				* `warnings` - (List) Specifies a list of warning messages.
		* `object` - (List) Specifies the Object Summary.
		Nested schema for **object**:
			* `child_objects` - (List) Specifies child object details.
			Nested schema for **child_objects**:
			* `environment` - (String) Specifies the environment of the object.
			  * Constraints: Allowable values are: `kPhysical`, `kSQL`, `kOracle`, `kSAPHANA`, `kDB2`.
			* `global_id` - (String) Specifies the global id which is a unique identifier of the object.
			* `id` - (Integer) Specifies object id.
			* `logical_size_bytes` - (Integer) Specifies the logical size of object in bytes.
			* `name` - (String) Specifies the name of the object.
			* `object_hash` - (String) Specifies the hash identifier of the object.
			* `object_type` - (String) Specifies the type of the object.
			  * Constraints: Allowable values are: `kCluster`, `kVserver`, `kVolume`, `kVCenter`, `kStandaloneHost`, `kvCloudDirector`, `kFolder`, `kDatacenter`, `kComputeResource`, `kClusterComputeResource`, `kResourcePool`, `kDatastore`, `kHostSystem`, `kVirtualMachine`, `kVirtualApp`, `kStoragePod`, `kNetwork`, `kDistributedVirtualPortgroup`, `kTagCategory`, `kTag`, `kOpaqueNetwork`, `kOrganization`, `kVirtualDatacenter`, `kCatalog`, `kOrgMetadata`, `kStoragePolicy`, `kVirtualAppTemplate`, `kDomain`, `kOutlook`, `kMailbox`, `kUsers`, `kGroups`, `kSites`, `kUser`, `kGroup`, `kSite`, `kApplication`, `kGraphUser`, `kPublicFolders`, `kPublicFolder`, `kTeams`, `kTeam`, `kRootPublicFolder`, `kO365Exchange`, `kO365OneDrive`, `kO365Sharepoint`, `kKeyspace`, `kTable`, `kDatabase`, `kCollection`, `kBucket`, `kNamespace`, `kSCVMMServer`, `kStandaloneCluster`, `kHostGroup`, `kHypervHost`, `kHostCluster`, `kCustomProperty`, `kTenant`, `kSubscription`, `kResourceGroup`, `kStorageAccount`, `kStorageKey`, `kStorageContainer`, `kStorageBlob`, `kNetworkSecurityGroup`, `kVirtualNetwork`, `kSubnet`, `kComputeOptions`, `kSnapshotManagerPermit`, `kAvailabilitySet`, `kOVirtManager`, `kHost`, `kStorageDomain`, `kVNicProfile`, `kIAMUser`, `kRegion`, `kAvailabilityZone`, `kEC2Instance`, `kVPC`, `kInstanceType`, `kKeyPair`, `kRDSOptionGroup`, `kRDSParameterGroup`, `kRDSInstance`, `kRDSSubnet`, `kRDSTag`, `kAuroraTag`, `kAuroraCluster`, `kAccount`, `kSubTaskPermit`, `kS3Bucket`, `kS3Tag`, `kKmsKey`, `kProject`, `kLabel`, `kMetadata`, `kVPCConnector`, `kPrismCentral`, `kOtherHypervisorCluster`, `kZone`, `kMountPoint`, `kStorageArray`, `kFileSystem`, `kContainer`, `kFilesystem`, `kFileset`, `kPureProtectionGroup`, `kVolumeGroup`, `kStoragePool`, `kViewBox`, `kView`, `kWindowsCluster`, `kOracleRACCluster`, `kOracleAPCluster`, `kService`, `kPVC`, `kPersistentVolumeClaim`, `kPersistentVolume`, `kRootContainer`, `kDAGRootContainer`, `kExchangeNode`, `kExchangeDAGDatabaseCopy`, `kExchangeStandaloneDatabase`, `kExchangeDAG`, `kExchangeDAGDatabase`, `kDomainController`, `kInstance`, `kAAG`, `kAAGRootContainer`, `kAAGDatabase`, `kRACRootContainer`, `kTableSpace`, `kPDB`, `kObject`, `kOrg`, `kAppInstance`.
			* `os_type` - (String) Specifies the operating system type of the object.
			  * Constraints: Allowable values are: `kLinux`, `kWindows`.
			* `protection_type` - (String) Specifies the protection type of the object if any.
			  * Constraints: Allowable values are: `kAgent`, `kNative`, `kSnapshotManager`, `kRDSSnapshotManager`, `kAuroraSnapshotManager`, `kAwsS3`, `kAwsRDSPostgresBackup`, `kAwsAuroraPostgres`, `kAwsRDSPostgres`, `kAzureSQL`, `kFile`, `kVolume`.
			* `sharepoint_site_summary` - (List) Specifies the common parameters for Sharepoint site objects.
			Nested schema for **sharepoint_site_summary**:
				* `site_web_url` - (String) Specifies the web url for the Sharepoint site.
			* `source_id` - (Integer) Specifies registered source id to which object belongs.
			* `source_name` - (String) Specifies registered source name to which object belongs.
			* `uuid` - (String) Specifies the uuid which is a unique identifier of the object.
			* `v_center_summary` - (List)
			Nested schema for **v_center_summary**:
				* `is_cloud_env` - (Boolean) Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.
			* `windows_cluster_summary` - (List)
			Nested schema for **windows_cluster_summary**:
				* `cluster_source_type` - (String) Specifies the type of cluster resource this source represents.
		* `on_legal_hold` - (Boolean) Specifies if object's snapshot is on legal hold.
		* `original_backup_info` - (List) Specifies information about backup run for an object.
		Nested schema for **original_backup_info**:
			* `failed_attempts` - (List) Failed backup attempts for an object.
			Nested schema for **failed_attempts**:
				* `admitted_time_usecs` - (Integer) Specifies the time at which the backup task was admitted to run in Unix epoch Timestamp(in microseconds) for an object.
				* `end_time_usecs` - (Integer) Specifies the end time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `message` - (String) A message about the error if encountered while performing backup.
				* `permit_grant_time_usecs` - (Integer) Specifies the time when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated to the time when permit is granted again.
				* `progress_task_id` - (String) Progress monitor task for an object.
				* `queue_duration_usecs` - (Integer) Specifies the duration between the startTime and when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated considering the time when permit is granted again. Queue duration = PermitGrantTimeUsecs - StartTimeUsecs.
				* `snapshot_creation_time_usecs` - (Integer) Specifies the time at which the source snapshot was taken in Unix epoch Timestamp(in microseconds) for an object.
				* `start_time_usecs` - (Integer) Specifies the start time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `stats` - (List) Specifies statistics about local snapshot.
				Nested schema for **stats**:
					* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
					* `bytes_written` - (Integer) Specifies total size of data in bytes written after taking backup.
					* `logical_size_bytes` - (Integer) Specifies total logical size of object(s) in bytes.
				* `status` - (String) Status of the attempt for an object. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Pausing' indicates that the ongoing run is in the process of being paused. 'Resuming' indicates that the already paused run is in the process of being running again. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
				  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
			* `snapshot_info` - (List) Snapshot info for an object.
			Nested schema for **snapshot_info**:
				* `admitted_time_usecs` - (Integer) Specifies the time at which the backup task was admitted to run in Unix epoch Timestamp(in microseconds) for an object.
				* `backup_file_count` - (Integer) The total number of file and directory entities that are backed up in this run. Only applicable to file based backups.
				* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
				Nested schema for **data_lock_constraints**:
					* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
					* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
					  * Constraints: Allowable values are: `Compliance`, `Administrative`.
				* `end_time_usecs` - (Integer) Specifies the end time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds) for an object.
				* `indexing_task_id` - (String) Progress monitor task for the indexing of documents in an object.
				* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
				* `permit_grant_time_usecs` - (Integer) Specifies the time when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated to the time when permit is granted again.
				* `progress_task_id` - (String) Progress monitor task for backup of the object.
				* `queue_duration_usecs` - (Integer) Specifies the duration between the startTime and when gatekeeper permit is granted to the backup task. If the backup task is rescheduled due to errors, the field is updated considering the time when permit is granted again. Queue duration = PermitGrantTimeUsecs - StartTimeUsecs.
				* `snapshot_creation_time_usecs` - (Integer) Specifies the time at which the source snapshot was taken in Unix epoch Timestamp(in microseconds) for an object.
				* `snapshot_id` - (String) Snapshot id for a successful snapshot. This field will not be set if the Protection Group Run has no successful attempt.
				* `start_time_usecs` - (Integer) Specifies the start time of attempt in Unix epoch Timestamp(in microseconds) for an object.
				* `stats` - (List) Specifies statistics about local snapshot.
				Nested schema for **stats**:
					* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
					* `bytes_written` - (Integer) Specifies total size of data in bytes written after taking backup.
					* `logical_size_bytes` - (Integer) Specifies total logical size of object(s) in bytes.
				* `stats_task_id` - (String) Stats task for an object.
				* `status` - (String) Status of snapshot.
				  * Constraints: Allowable values are: `kInProgress`, `kSuccessful`, `kFailed`, `kWaitingForNextAttempt`, `kWarning`, `kCurrentAttemptPaused`, `kCurrentAttemptResuming`, `kCurrentAttemptPausing`, `kWaitingForOlderBackupRun`.
				* `status_message` - (String) A message decribing the status. This will be populated currently only for kWaitingForOlderBackupRun status.
				* `total_file_count` - (Integer) The total number of file and directory entities visited in this backup. Only applicable to file based backups.
				* `warnings` - (List) Specifies a list of warning messages.
		* `replication_info` - (List) Specifies information about replication run for an object.
		Nested schema for **replication_info**:
			* `replication_target_results` - (List) Replication result for a target.
			Nested schema for **replication_target_results**:
				* `aws_target_config` - (List) Specifies the configuration for adding AWS as repilcation target.
				Nested schema for **aws_target_config**:
					* `name` - (String) Specifies the name of the AWS Replication target.
					* `region` - (Integer) Specifies id of the AWS region in which to replicate the Snapshot to. Applicable if replication target is AWS target.
					* `region_name` - (String) Specifies name of the AWS region in which to replicate the Snapshot to. Applicable if replication target is AWS target.
					* `source_id` - (Integer) Specifies the source id of the AWS protection source registered on IBM cluster.
				* `azure_target_config` - (List) Specifies the configuration for adding Azure as replication target.
				Nested schema for **azure_target_config**:
					* `name` - (String) Specifies the name of the Azure Replication target.
					* `resource_group` - (Integer) Specifies id of the Azure resource group used to filter regions in UI.
					* `resource_group_name` - (String) Specifies name of the Azure resource group used to filter regions in UI.
					* `source_id` - (Integer) Specifies the source id of the Azure protection source registered on IBM cluster.
					* `storage_account` - (Integer) Specifies id of the storage account of Azure replication target which will contain storage container.
					* `storage_account_name` - (String) Specifies name of the storage account of Azure replication target which will contain storage container.
					* `storage_container` - (Integer) Specifies id of the storage container of Azure Replication target.
					* `storage_container_name` - (String) Specifies name of the storage container of Azure Replication target.
					* `storage_resource_group` - (Integer) Specifies id of the storage resource group of Azure Replication target.
					* `storage_resource_group_name` - (String) Specifies name of the storage resource group of Azure Replication target.
				* `cluster_id` - (Integer) Specifies the id of the cluster.
				* `cluster_incarnation_id` - (Integer) Specifies the incarnation id of the cluster.
				* `cluster_name` - (String) Specifies the name of the cluster.
				* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
				Nested schema for **data_lock_constraints**:
					* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
					* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
					  * Constraints: Allowable values are: `Compliance`, `Administrative`.
				* `end_time_usecs` - (Integer) Specifies the end time of replication in Unix epoch Timestamp(in microseconds) for a target.
				* `entries_changed` - (Integer) Specifies the number of metadata actions completed during the protection run.
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds) for an object.
				* `is_in_bound` - (Boolean) Specifies the direction of the replication. If the snapshot is replicated to this cluster, then isInBound is true. If the snapshot is replicated from this cluster to another cluster, then isInBound is false.
				* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
				* `message` - (String) Message about the replication run.
				* `multi_object_replication` - (Boolean) Specifies whether view based replication was used. In this case, the view containing all objects is replicated as a whole instead of replicating on a per object basis.
				* `on_legal_hold` - (Boolean) Specifies the legal hold status for a replication target.
				* `percentage_completed` - (Integer) Specifies the progress in percentage.
				* `queued_time_usecs` - (Integer) Specifies the time when the replication is queued for schedule in Unix epoch Timestamp(in microseconds) for a target.
				* `replication_task_id` - (String) Task UID for a replication protection run. This is for tasks that are replicated from another cluster.
				* `start_time_usecs` - (Integer) Specifies the start time of replication in Unix epoch Timestamp(in microseconds) for a target.
				* `stats` - (List) Specifies statistics about replication data.
				Nested schema for **stats**:
					* `logical_bytes_transferred` - (Integer) Specifies the total logical bytes transferred.
					* `logical_size_bytes` - (Integer) Specifies the total logical size in bytes.
					* `physical_bytes_transferred` - (Integer) Specifies the total physical bytes transferred.
				* `status` - (String) Status of the replication for a target. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
				  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
	* `on_legal_hold` - (Boolean) Specifies if the Protection Run is on legal hold.
	* `origin_cluster_identifier` - (List) Specifies the information about a cluster.
	Nested schema for **origin_cluster_identifier**:
		* `cluster_id` - (Integer) Specifies the id of the cluster.
		* `cluster_incarnation_id` - (Integer) Specifies the incarnation id of the cluster.
		* `cluster_name` - (String) Specifies the name of the cluster.
	* `origin_protection_group_id` - (String) ProtectionGroupId to which this run belongs on the primary cluster if this run is a replication run.
	* `original_backup_info` - (List) Specifies summary information about local snapshot run across all objects.
	Nested schema for **original_backup_info**:
		* `cancelled_app_objects_count` - (Integer) Specifies the count of app objects for which backup was cancelled.
		* `cancelled_objects_count` - (Integer) Specifies the count of objects for which backup was cancelled.
		* `data_lock` - (String) This field is deprecated. Use DataLockConstraints field instead.
		  * Constraints: Allowable values are: `Compliance`, `Administrative`.
		* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
		Nested schema for **data_lock_constraints**:
			* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
			* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
			  * Constraints: Allowable values are: `Compliance`, `Administrative`.
		* `end_time_usecs` - (Integer) Specifies the end time of backup run in Unix epoch Timestamp(in microseconds).
		* `failed_app_objects_count` - (Integer) Specifies the count of app objects for which backup failed.
		* `failed_objects_count` - (Integer) Specifies the count of objects for which backup failed.
		* `indexing_task_id` - (String) Progress monitor task for indexing.
		* `is_sla_violated` - (Boolean) Indicated if SLA has been violated for this run.
		* `local_snapshot_stats` - (List) Specifies statistics about local snapshot.
		Nested schema for **local_snapshot_stats**:
			* `bytes_read` - (Integer) Specifies total logical bytes read for creating the snapshot.
			* `bytes_written` - (Integer) Specifies total size of data in bytes written after taking backup.
			* `logical_size_bytes` - (Integer) Specifies total logical size of object(s) in bytes.
		* `local_task_id` - (String) Task ID for a local protection run.
		* `messages` - (List) Message about the backup run.
		* `progress_task_id` - (String) Progress monitor task id for local backup run.
		* `run_type` - (String) Type of Protection Group run. 'kRegular' indicates an incremental (CBT) backup. Incremental backups utilizing CBT (if supported) are captured of the target protection objects. The first run of a kRegular schedule captures all the blocks. 'kFull' indicates a full (no CBT) backup. A complete backup (all blocks) of the target protection objects are always captured and Change Block Tracking (CBT) is not utilized. 'kLog' indicates a Database Log backup. Capture the database transaction logs to allow rolling back to a specific point in time. 'kSystem' indicates system volume backup. It produces an image for bare metal recovery. 'kStorageArraySnapshot' indicates storage array snapshot backup.
		  * Constraints: Allowable values are: `kRegular`, `kFull`, `kLog`, `kSystem`, `kHydrateCDP`, `kStorageArraySnapshot`.
		* `skipped_objects_count` - (Integer) Specifies the count of objects for which backup was skipped.
		* `start_time_usecs` - (Integer) Specifies the start time of backup run in Unix epoch Timestamp(in microseconds).
		* `stats_task_id` - (String) Stats task id for local backup run.
		* `status` - (String) Status of the backup run. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
		  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
		* `successful_app_objects_count` - (Integer) Specifies the count of app objects for which backup was successful.
		* `successful_objects_count` - (Integer) Specifies the count of objects for which backup was successful.
	* `permissions` - (List) Specifies the list of tenants that have permissions for this protection group run.
	Nested schema for **permissions**:
		* `created_at_time_msecs` - (Integer) Epoch time when tenant was created.
		* `deleted_at_time_msecs` - (Integer) Epoch time when tenant was last updated.
		* `description` - (String) Description about the tenant.
		* `external_vendor_metadata` - (List) Specifies the additional metadata for the tenant that is specifically set by the external vendors who are responsible for managing tenants. This field will only applicable if tenant creation is happening for a specially provisioned clusters for external vendors.
		Nested schema for **external_vendor_metadata**:
			* `ibm_tenant_metadata_params` - (List) Specifies the additional metadata for the tenant that is specifically set by the external vendor of type 'IBM'.
			Nested schema for **ibm_tenant_metadata_params**:
				* `account_id` - (String) Specifies the unique identifier of the IBM's account ID.
				* `crn` - (String) Specifies the unique CRN associated with the tenant.
				* `custom_properties` - (List) Specifies the list of custom properties associated with the tenant. External vendors can choose to set any properties inside following list. Note that the fields set inside the following will not be available for direct filtering. API callers should make sure that no sensitive information such as passwords is sent in these fields.
				Nested schema for **custom_properties**:
					* `key` - (String) Specifies the unique key for custom property.
					* `value` - (String) Specifies the value for the above custom key.
				* `liveness_mode` - (String) Specifies the current liveness mode of the tenant. This mode may change based on AZ failures when vendor chooses to failover or failback the tenants to other AZs.
				  * Constraints: Allowable values are: `Active`, `Standby`.
				* `metrics_config` - (List) Specifies the metadata for metrics configuration. The metadata defined here will be used by cluster to send the usgae metrics to IBM cloud metering service for calculating the tenant billing.
				Nested schema for **metrics_config**:
					* `cos_resource_config` - (List) Specifies the details of COS resource configuration required for posting metrics and trackinb billing information for IBM tenants.
					Nested schema for **cos_resource_config**:
						* `resource_url` - (String) Specifies the resource COS resource configuration endpoint that will be used for fetching bucket usage for a given tenant.
					* `iam_metrics_config` - (List) Specifies the IAM configuration that will be used for accessing the billing service in IBM cloud.
					Nested schema for **iam_metrics_config**:
						* `billing_api_key_secret_id` - (String) Specifies Id of the secret that contains the API key.
						* `iam_url` - (String) Specifies the IAM URL needed to fetch the operator token from IBM. The operator token is needed to make service API calls to IBM billing service.
					* `metering_config` - (List) Specifies the metering configuration that will be used for IBM cluster to send the billing details to IBM billing service.
					Nested schema for **metering_config**:
						* `part_ids` - (List) Specifies the list of part identifiers used for metrics identification.
						  * Constraints: Allowable list items are: `USAGETERABYTE`. The minimum length is `1` item.
						* `submission_interval_in_secs` - (Integer) Specifies the frequency in seconds at which the metrics will be pushed to IBM billing service from cluster.
						* `url` - (String) Specifies the base metering URL that will be used by cluster to send the billing information.
				* `ownership_mode` - (String) Specifies the current ownership mode for the tenant. The ownership of the tenant represents the active role for functioning of the tenant.
				  * Constraints: Allowable values are: `Primary`, `Secondary`.
				* `plan_id` - (String) Specifies the Plan Id associated with the tenant. This field is introduced for tracking purposes inside IBM enviournment.
				* `resource_group_id` - (String) Specifies the Resource Group ID associated with the tenant.
				* `resource_instance_id` - (String) Specifies the Resource Instance ID associated with the tenant. This field is introduced for tracking purposes inside IBM enviournment.
			* `type` - (String) Specifies the type of the external vendor. The type specific parameters must be specified the provided type.
			  * Constraints: Allowable values are: `IBM`.
		* `id` - (String) The tenant id.
		* `is_managed_on_helios` - (Boolean) Flag to indicate if tenant is managed on helios.
		* `last_updated_at_time_msecs` - (Integer) Epoch time when tenant was last updated.
		* `name` - (String) Name of the Tenant.
		* `network` - (List) Networking information about a Tenant on a Cluster.
		Nested schema for **network**:
			* `cluster_hostname` - (String) The hostname for Cohesity cluster as seen by tenants and as is routable from the tenant's network. Tenant's VLAN's hostname, if available can be used instead but it is mandatory to provide this value if there's no VLAN hostname to use. Also, when set, this field would take precedence over VLAN hostname.
			* `cluster_ips` - (List) Set of IPs as seen from the tenant's network for the Cohesity cluster. Only one from 'clusterHostname' and 'clusterIps' is needed.
			* `connector_enabled` - (Boolean) Whether connector (hybrid extender) is enabled.
		* `status` - (String) Current Status of the Tenant.
		  * Constraints: Allowable values are: `Active`, `Inactive`, `MarkedForDeletion`, `Deleted`.
	* `protection_group_id` - (String) ProtectionGroupId to which this run belongs.
	* `protection_group_instance_id` - (Integer) Protection Group instance Id. This field will be removed later.
	* `protection_group_name` - (String) Name of the Protection Group to which this run belongs.
	* `replication_info` - (List) Specifies summary information about replication run.
	Nested schema for **replication_info**:
		* `replication_target_results` - (List) Replication results for each replication target.
		Nested schema for **replication_target_results**:
			* `aws_target_config` - (List) Specifies the configuration for adding AWS as repilcation target.
			Nested schema for **aws_target_config**:
				* `name` - (String) Specifies the name of the AWS Replication target.
				* `region` - (Integer) Specifies id of the AWS region in which to replicate the Snapshot to. Applicable if replication target is AWS target.
				* `region_name` - (String) Specifies name of the AWS region in which to replicate the Snapshot to. Applicable if replication target is AWS target.
				* `source_id` - (Integer) Specifies the source id of the AWS protection source registered on IBM cluster.
			* `azure_target_config` - (List) Specifies the configuration for adding Azure as replication target.
			Nested schema for **azure_target_config**:
				* `name` - (String) Specifies the name of the Azure Replication target.
				* `resource_group` - (Integer) Specifies id of the Azure resource group used to filter regions in UI.
				* `resource_group_name` - (String) Specifies name of the Azure resource group used to filter regions in UI.
				* `source_id` - (Integer) Specifies the source id of the Azure protection source registered on IBM cluster.
				* `storage_account` - (Integer) Specifies id of the storage account of Azure replication target which will contain storage container.
				* `storage_account_name` - (String) Specifies name of the storage account of Azure replication target which will contain storage container.
				* `storage_container` - (Integer) Specifies id of the storage container of Azure Replication target.
				* `storage_container_name` - (String) Specifies name of the storage container of Azure Replication target.
				* `storage_resource_group` - (Integer) Specifies id of the storage resource group of Azure Replication target.
				* `storage_resource_group_name` - (String) Specifies name of the storage resource group of Azure Replication target.
			* `cluster_id` - (Integer) Specifies the id of the cluster.
			* `cluster_incarnation_id` - (Integer) Specifies the incarnation id of the cluster.
			* `cluster_name` - (String) Specifies the name of the cluster.
			* `data_lock_constraints` - (List) Specifies the dataLock constraints for local or target snapshot.
			Nested schema for **data_lock_constraints**:
				* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds).
				* `mode` - (String) Specifies the type of WORM retention type. <br>'Compliance' implies WORM retention is set for compliance reason. <br>'Administrative' implies WORM retention is set for administrative purposes.
				  * Constraints: Allowable values are: `Compliance`, `Administrative`.
			* `end_time_usecs` - (Integer) Specifies the end time of replication in Unix epoch Timestamp(in microseconds) for a target.
			* `entries_changed` - (Integer) Specifies the number of metadata actions completed during the protection run.
			* `expiry_time_usecs` - (Integer) Specifies the expiry time of attempt in Unix epoch Timestamp (in microseconds) for an object.
			* `is_in_bound` - (Boolean) Specifies the direction of the replication. If the snapshot is replicated to this cluster, then isInBound is true. If the snapshot is replicated from this cluster to another cluster, then isInBound is false.
			* `is_manually_deleted` - (Boolean) Specifies whether the snapshot is deleted manually.
			* `message` - (String) Message about the replication run.
			* `multi_object_replication` - (Boolean) Specifies whether view based replication was used. In this case, the view containing all objects is replicated as a whole instead of replicating on a per object basis.
			* `on_legal_hold` - (Boolean) Specifies the legal hold status for a replication target.
			* `percentage_completed` - (Integer) Specifies the progress in percentage.
			* `queued_time_usecs` - (Integer) Specifies the time when the replication is queued for schedule in Unix epoch Timestamp(in microseconds) for a target.
			* `replication_task_id` - (String) Task UID for a replication protection run. This is for tasks that are replicated from another cluster.
			* `start_time_usecs` - (Integer) Specifies the start time of replication in Unix epoch Timestamp(in microseconds) for a target.
			* `stats` - (List) Specifies statistics about replication data.
			Nested schema for **stats**:
				* `logical_bytes_transferred` - (Integer) Specifies the total logical bytes transferred.
				* `logical_size_bytes` - (Integer) Specifies the total logical size in bytes.
				* `physical_bytes_transferred` - (Integer) Specifies the total physical bytes transferred.
			* `status` - (String) Status of the replication for a target. 'Running' indicates that the run is still running. 'Canceled' indicates that the run has been canceled. 'Canceling' indicates that the run is in the process of being canceled. 'Paused' indicates that the ongoing run has been paused. 'Failed' indicates that the run has failed. 'Missed' indicates that the run was unable to take place at the scheduled time because the previous run was still happening. 'Succeeded' indicates that the run has finished successfully. 'SucceededWithWarning' indicates that the run finished successfully, but there were some warning messages. 'Skipped' indicates that the run was skipped.
			  * Constraints: Allowable values are: `Accepted`, `Running`, `Canceled`, `Canceling`, `Failed`, `Missed`, `Succeeded`, `SucceededWithWarning`, `OnHold`, `Finalizing`, `Skipped`, `Paused`.
* `missing_entities` - (List) Specifies the Information about missing entities.
Nested schema for **missing_entities**:
	* `id` - (Integer) Specifies the ID of the object.
	* `name` - (String) Specifies the name of the object.
	* `parent_source_id` - (Integer) Specifies the id of the parent source of the object.
	* `parent_source_name` - (String) Specifies the name of the parent source of the object.
* `num_protected_objects` - (Integer) Specifies the number of protected objects of the Protection Group.
* `permissions` - (List) Specifies the list of tenants that have permissions for this protection group.
Nested schema for **permissions**:
	* `created_at_time_msecs` - (Integer) Epoch time when tenant was created.
	* `deleted_at_time_msecs` - (Integer) Epoch time when tenant was last updated.
	* `description` - (String) Description about the tenant.
	* `external_vendor_metadata` - (List) Specifies the additional metadata for the tenant that is specifically set by the external vendors who are responsible for managing tenants. This field will only applicable if tenant creation is happening for a specially provisioned clusters for external vendors.
	Nested schema for **external_vendor_metadata**:
		* `ibm_tenant_metadata_params` - (List) Specifies the additional metadata for the tenant that is specifically set by the external vendor of type 'IBM'.
		Nested schema for **ibm_tenant_metadata_params**:
			* `account_id` - (String) Specifies the unique identifier of the IBM's account ID.
			* `crn` - (String) Specifies the unique CRN associated with the tenant.
			* `custom_properties` - (List) Specifies the list of custom properties associated with the tenant. External vendors can choose to set any properties inside following list. Note that the fields set inside the following will not be available for direct filtering. API callers should make sure that no sensitive information such as passwords is sent in these fields.
			Nested schema for **custom_properties**:
				* `key` - (String) Specifies the unique key for custom property.
				* `value` - (String) Specifies the value for the above custom key.
			* `liveness_mode` - (String) Specifies the current liveness mode of the tenant. This mode may change based on AZ failures when vendor chooses to failover or failback the tenants to other AZs.
			  * Constraints: Allowable values are: `Active`, `Standby`.
			* `metrics_config` - (List) Specifies the metadata for metrics configuration. The metadata defined here will be used by cluster to send the usgae metrics to IBM cloud metering service for calculating the tenant billing.
			Nested schema for **metrics_config**:
				* `cos_resource_config` - (List) Specifies the details of COS resource configuration required for posting metrics and trackinb billing information for IBM tenants.
				Nested schema for **cos_resource_config**:
					* `resource_url` - (String) Specifies the resource COS resource configuration endpoint that will be used for fetching bucket usage for a given tenant.
				* `iam_metrics_config` - (List) Specifies the IAM configuration that will be used for accessing the billing service in IBM cloud.
				Nested schema for **iam_metrics_config**:
					* `billing_api_key_secret_id` - (String) Specifies Id of the secret that contains the API key.
					* `iam_url` - (String) Specifies the IAM URL needed to fetch the operator token from IBM. The operator token is needed to make service API calls to IBM billing service.
				* `metering_config` - (List) Specifies the metering configuration that will be used for IBM cluster to send the billing details to IBM billing service.
				Nested schema for **metering_config**:
					* `part_ids` - (List) Specifies the list of part identifiers used for metrics identification.
					  * Constraints: Allowable list items are: `USAGETERABYTE`. The minimum length is `1` item.
					* `submission_interval_in_secs` - (Integer) Specifies the frequency in seconds at which the metrics will be pushed to IBM billing service from cluster.
					* `url` - (String) Specifies the base metering URL that will be used by cluster to send the billing information.
			* `ownership_mode` - (String) Specifies the current ownership mode for the tenant. The ownership of the tenant represents the active role for functioning of the tenant.
			  * Constraints: Allowable values are: `Primary`, `Secondary`.
			* `plan_id` - (String) Specifies the Plan Id associated with the tenant. This field is introduced for tracking purposes inside IBM enviournment.
			* `resource_group_id` - (String) Specifies the Resource Group ID associated with the tenant.
			* `resource_instance_id` - (String) Specifies the Resource Instance ID associated with the tenant. This field is introduced for tracking purposes inside IBM enviournment.
		* `type` - (String) Specifies the type of the external vendor. The type specific parameters must be specified the provided type.
		  * Constraints: Allowable values are: `IBM`.
	* `id` - (String) The tenant id.
	* `is_managed_on_helios` - (Boolean) Flag to indicate if tenant is managed on helios.
	* `last_updated_at_time_msecs` - (Integer) Epoch time when tenant was last updated.
	* `name` - (String) Name of the Tenant.
	* `network` - (List) Networking information about a Tenant on a Cluster.
	Nested schema for **network**:
		* `cluster_hostname` - (String) The hostname for Cohesity cluster as seen by tenants and as is routable from the tenant's network. Tenant's VLAN's hostname, if available can be used instead but it is mandatory to provide this value if there's no VLAN hostname to use. Also, when set, this field would take precedence over VLAN hostname.
		* `cluster_ips` - (List) Set of IPs as seen from the tenant's network for the Cohesity cluster. Only one from 'clusterHostname' and 'clusterIps' is needed.
		* `connector_enabled` - (Boolean) Whether connector (hybrid extender) is enabled.
	* `status` - (String) Current Status of the Tenant.
	  * Constraints: Allowable values are: `Active`, `Inactive`, `MarkedForDeletion`, `Deleted`.
* `region_id` - (String) Specifies the region ID.


## Import

You can import the `ibm_backup_recovery_protection_group` resource by using `id`. The ID is formed using tenantID and resourceId.
`id = <tenantId>::<group_id>`. 


#### Syntax
```
import {
	to = <ibm_backup_recovery_resource>
	id = "<tenantId>::<group_id>"
}
```

#### Example
```
resource "ibm_backup_recovery_protection_group" "backup_recovery_protection_group_instance" {
			x_ibm_tenant_id = "jhxqx715r9/"
			policy_id = ibm_backup_recovery_protection_policy.terra_policy_1.policy_id
			name = "terra-test-group-1"
			environment = "kPhysical"
			physical_params {
				protection_type = "kFile"
				file_protection_type_params {
				objects {
					id = 3
					file_paths{
						included_path = "/"
					}
				  }
				}
			}
}

import {
	to = ibm_backup_recovery_protection_group.backup_recovery_protection_group_instance
	id = "jhxqx715r9/::5170815044477768:1732541085048:246"
}
```
