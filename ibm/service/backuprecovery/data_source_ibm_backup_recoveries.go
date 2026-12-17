// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

/*
 * IBM OpenAPI Terraform Generator Version: 3.94.0-fa797aec-20240814-142622
 */

package backuprecovery

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-backup-recovery-sdk-go/backuprecoveryv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceIbmBackupRecoveries() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIbmBackupRecoveriesRead,

		Schema: map[string]*schema.Schema{
			"x_ibm_tenant_id": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "Specifies the key to be used to encrypt the source credential. If includeSourceCredentials is set to true this key must be specified.",
			},
			"ids": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Filter Recoveries for given ids.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"return_only_child_recoveries": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Returns only child recoveries if passed as true. This filter should always be used along with 'ids' filter.",
			},
			"start_time_usecs": &schema.Schema{
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Returns the recoveries which are started after the specific time. This value should be in Unix timestamp epoch in microseconds.",
			},
			"end_time_usecs": &schema.Schema{
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Returns the recoveries which are started before the specific time. This value should be in Unix timestamp epoch in microseconds.",
			},
			"snapshot_target_type": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Specifies the snapshot's target type from which recovery has been performed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"archival_target_type": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Specifies the snapshot's archival target type from which recovery has been performed. This parameter applies only if 'snapshotTargetType' is 'Archival'.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"snapshot_environments": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Specifies the list of snapshot environment types to filter Recoveries. If empty, Recoveries related to all environments will be returned.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"status": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Specifies the list of run status to filter Recoveries. If empty, Recoveries with all run status will be returned.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"recovery_actions": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Specifies the list of recovery actions to filter Recoveries. If empty, Recoveries related to all actions will be returned.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"recoveries": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Specifies list of Recoveries.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specifies the id of the Recovery.",
						},
						"name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specifies the name of the Recovery.",
						},
						"start_time_usecs": &schema.Schema{
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
						},
						"end_time_usecs": &schema.Schema{
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
						},
						"status": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
						},
						"progress_task_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Progress monitor task id for Recovery.",
						},
						"snapshot_environment": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specifies the type of snapshot environment for which the Recovery was performed.",
						},
						"recovery_action": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specifies the type of recover action.",
						},
						"permissions": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the list of tenants that have permissions for this recovery.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"created_at_time_msecs": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Epoch time when tenant was created.",
									},
									"deleted_at_time_msecs": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Epoch time when tenant was last updated.",
									},
									"description": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Description about the tenant.",
									},
									"external_vendor_metadata": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the additional metadata for the tenant that is specifically set by the external vendors who are responsible for managing tenants. This field will only applicable if tenant creation is happening for a specially provisioned clusters for external vendors.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"ibm_tenant_metadata_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the additional metadata for the tenant that is specifically set by the external vendor of type 'IBM'.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"account_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the unique identifier of the IBM's account ID.",
															},
															"crn": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the unique CRN associated with the tenant.",
															},
															"custom_properties": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the list of custom properties associated with the tenant. External vendors can choose to set any properties inside following list. Note that the fields set inside the following will not be available for direct filtering. API callers should make sure that no sensitive information such as passwords is sent in these fields.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"key": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the unique key for custom property.",
																		},
																		"value": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the value for the above custom key.",
																		},
																	},
																},
															},
															"liveness_mode": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the current liveness mode of the tenant. This mode may change based on AZ failures when vendor chooses to failover or failback the tenants to other AZs.",
															},
															"metrics_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the metadata for metrics configuration. The metadata defined here will be used by cluster to send the usgae metrics to IBM cloud metering service for calculating the tenant billing.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"cos_resource_config": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the details of COS resource configuration required for posting metrics and trackinb billing information for IBM tenants.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"resource_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the resource COS resource configuration endpoint that will be used for fetching bucket usage for a given tenant.",
																					},
																				},
																			},
																		},
																		"iam_metrics_config": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the IAM configuration that will be used for accessing the billing service in IBM cloud.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"iam_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the IAM URL needed to fetch the operator token from IBM. The operator token is needed to make service API calls to IBM billing service.",
																					},
																					"billing_api_key_secret_id": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies Id of the secret that contains the API key.",
																					},
																				},
																			},
																		},
																		"metering_config": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the metering configuration that will be used for IBM cluster to send the billing details to IBM billing service.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"part_ids": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the list of part identifiers used for metrics identification.",
																						Elem: &schema.Schema{
																							Type: schema.TypeString,
																						},
																					},
																					"submission_interval_in_secs": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the frequency in seconds at which the metrics will be pushed to IBM billing service from cluster.",
																					},
																					"url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the base metering URL that will be used by cluster to send the billing information.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"ownership_mode": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the current ownership mode for the tenant. The ownership of the tenant represents the active role for functioning of the tenant.",
															},
															"plan_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the Plan Id associated with the tenant. This field is introduced for tracking purposes inside IBM enviournment.",
															},
															"resource_group_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the Resource Group ID associated with the tenant.",
															},
															"resource_instance_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the Resource Instance ID associated with the tenant. This field is introduced for tracking purposes inside IBM enviournment.",
															},
														},
													},
												},
												"type": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the type of the external vendor. The type specific parameters must be specified the provided type.",
												},
											},
										},
									},
									"id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "The tenant id.",
									},
									"is_managed_on_helios": &schema.Schema{
										Type:        schema.TypeBool,
										Computed:    true,
										Description: "Flag to indicate if tenant is managed on helios.",
									},
									"last_updated_at_time_msecs": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Epoch time when tenant was last updated.",
									},
									"name": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Name of the Tenant.",
									},
									"network": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Networking information about a Tenant on a Cluster.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"connector_enabled": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Whether connector (hybrid extender) is enabled.",
												},
												"cluster_hostname": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "The hostname for Cohesity cluster as seen by tenants and as is routable from the tenant's network. Tenant's VLAN's hostname, if available can be used instead but it is mandatory to provide this value if there's no VLAN hostname to use. Also, when set, this field would take precedence over VLAN hostname.",
												},
												"cluster_ips": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Set of IPs as seen from the tenant's network for the Cohesity cluster. Only one from 'clusterHostname' and 'clusterIps' is needed.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
											},
										},
									},
									"status": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Current Status of the Tenant.",
									},
								},
							},
						},
						"creation_info": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the information about the creation of the protection group or recovery.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"user_name": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the name of the user who created the protection group or recovery.",
									},
								},
							},
						},
						"can_tear_down": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Specifies whether it's possible to tear down the objects created by the recovery.",
						},
						"tear_down_status": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specifies the status of the tear down operation. This is only set when the canTearDown is set to true. 'DestroyScheduled' indicates that the tear down is ready to schedule. 'Destroying' indicates that the tear down is still running. 'Destroyed' indicates that the tear down succeeded. 'DestroyError' indicates that the tear down failed.",
						},
						"tear_down_message": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specifies the error message about the tear down operation if it fails.",
						},
						"messages": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies messages about the recovery.",
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
						"is_parent_recovery": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Specifies whether the current recovery operation has created child recoveries. This is currently used in SQL recovery where multiple child recoveries can be tracked under a common/parent recovery.",
						},
						"parent_recovery_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "If current recovery is child recovery triggered by another parent recovery operation, then this field willt specify the id of the parent recovery.",
						},
						"retrieve_archive_tasks": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the list of persistent state of a retrieve of an archive task.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"task_uid": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the globally unique id for this retrieval of an archive task.",
									},
									"uptier_expiry_times": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies how much time the retrieved entity is present in the hot-tiers.",
										Elem: &schema.Schema{
											Type: schema.TypeInt,
										},
									},
								},
							},
						},
						"is_multi_stage_restore": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Specifies whether the current recovery operation is a multi-stage restore operation. This is currently used by VMware recoveres for the migration/hot-standby use case.",
						},
						"db2_params": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the recovery options specific to DB2 environment.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"recover_db2_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to recover DB2 objects.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"concurrency": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the maximum number of concurrent IO Streams that will be created to exchange data with the cluster. If not specified, the default value is taken as 1.",
												},
												"mounts": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the maximum number of view mounts per host. If not specified, the default value is taken as 1.",
												},
												"recover_to_new_source": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Specifies the parameter whether the recovery should be performed to a new or an existing Source Target.",
												},
												"recovery_job_arguments": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the map of custom arguments to be supplied to the restore job script.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"key": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "key.",
															},
															"value": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "value.",
															},
														},
													},
												},
												"recovery_target_config": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the target object parameters to recover DB2.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"source": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the object identifier to perform recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the id of the object.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																	},
																},
															},
														},
													},
												},
												"rollforward_database": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Roll forward the database after the recovery is complete. Enabled by default.",
												},
												"snapshots": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the local snapshot ids and other details of the objects to be recovered.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"snapshot_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the snapshot id.",
															},
															"point_in_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
															},
															"protection_group_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection group id of the object snapshot.",
															},
															"protection_group_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection group name of the object snapshot.",
															},
															"snapshot_creation_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
															},
															"object_info": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the information about the object for which the snapshot is taken.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies object id.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies registered source id to which object belongs.",
																		},
																		"source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies registered source name to which object belongs.",
																		},
																		"environment": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the environment of the object.",
																		},
																		"object_hash": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the hash identifier of the object.",
																		},
																		"object_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the object.",
																		},
																		"logical_size_bytes": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the logical size of object in bytes.",
																		},
																		"uuid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the uuid which is a unique identifier of the object.",
																		},
																		"global_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the global id which is a unique identifier of the object.",
																		},
																		"protection_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection type of the object if any.",
																		},
																		"sharepoint_site_summary": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the common parameters for Sharepoint site objects.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"site_web_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the web url for the Sharepoint site.",
																					},
																				},
																			},
																		},
																		"os_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the operating system type of the object.",
																		},
																		"child_objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies child object details.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies object id.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies registered source id to which object belongs.",
																					},
																					"source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies registered source name to which object belongs.",
																					},
																					"environment": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the environment of the object.",
																					},
																					"object_hash": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the hash identifier of the object.",
																					},
																					"object_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of the object.",
																					},
																					"logical_size_bytes": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the logical size of object in bytes.",
																					},
																					"uuid": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the uuid which is a unique identifier of the object.",
																					},
																					"global_id": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the global id which is a unique identifier of the object.",
																					},
																					"protection_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the protection type of the object if any.",
																					},
																					"sharepoint_site_summary": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the common parameters for Sharepoint site objects.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"site_web_url": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the web url for the Sharepoint site.",
																								},
																							},
																						},
																					},
																					"os_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the operating system type of the object.",
																					},
																					"child_objects": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies child object details.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{},
																						},
																					},
																					"v_center_summary": &schema.Schema{
																						Type:     schema.TypeList,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"is_cloud_env": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																								},
																							},
																						},
																					},
																					"windows_cluster_summary": &schema.Schema{
																						Type:     schema.TypeList,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"cluster_source_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of cluster resource this source represents.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"v_center_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"is_cloud_env": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																					},
																				},
																			},
																		},
																		"windows_cluster_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"cluster_source_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of cluster resource this source represents.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"snapshot_target_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the snapshot target type.",
															},
															"archival_target_info": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"target_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the archival target ID.",
																		},
																		"archival_task_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
																		},
																		"target_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the archival target name.",
																		},
																		"target_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the archival target type.",
																		},
																		"usage_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the usage type for the target.",
																		},
																		"ownership_context": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the ownership context for the target.",
																		},
																		"tier_settings": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the tier info for archival.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"aws_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies aws tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the AWS tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"azure_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies Azure tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Azure tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"cloud_platform": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the cloud platform to enable tiering.",
																					},
																					"google_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies Google tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Google tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"oracle_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies Oracle tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Oracle tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"current_tier_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"progress_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Progress monitor task id for Recovery of VM.",
															},
															"recover_from_standby": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
															},
															"start_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
															},
															"end_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
															},
															"messages": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specify error messages about the object.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"bytes_restored": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specify the total bytes restored.",
															},
															"objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the local snapshot ids and other details of the objects to be recovered.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"object_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the ID of the object.",
																		},
																		"object_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the fully qualified name of the object to be restored.",
																		},
																		"overwrite": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Set to true to overwrite an existing object at the destination. If set to false, and the same object exists at the destination, then recovery will fail for that object.",
																		},
																		"rename_to": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the new name to which the object should be renamed to after the recovery.",
																		},
																	},
																},
															},
														},
													},
												},
												"warnings": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "This field will hold the warnings in cases where the job status is SucceededWithWarnings.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
											},
										},
									},
									"recovery_action": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the type of recover action to be performed.",
									},
								},
							},
						},
						"oracle_params": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the recovery options specific to oracle environment.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"objects": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the list of parameters for list of objects to be recovered.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"snapshot_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot id.",
												},
												"point_in_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
												},
												"protection_group_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group id of the object snapshot.",
												},
												"protection_group_name": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group name of the object snapshot.",
												},
												"snapshot_creation_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
												},
												"object_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the information about the object for which the snapshot is taken.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies object id.",
															},
															"name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the name of the object.",
															},
															"source_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies registered source id to which object belongs.",
															},
															"source_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies registered source name to which object belongs.",
															},
															"environment": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the environment of the object.",
															},
															"object_hash": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the hash identifier of the object.",
															},
															"object_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the type of the object.",
															},
															"logical_size_bytes": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the logical size of object in bytes.",
															},
															"uuid": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the uuid which is a unique identifier of the object.",
															},
															"global_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the global id which is a unique identifier of the object.",
															},
															"protection_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection type of the object if any.",
															},
															"sharepoint_site_summary": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the common parameters for Sharepoint site objects.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"site_web_url": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the web url for the Sharepoint site.",
																		},
																	},
																},
															},
															"os_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the operating system type of the object.",
															},
															"child_objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies child object details.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies object id.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies registered source id to which object belongs.",
																		},
																		"source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies registered source name to which object belongs.",
																		},
																		"environment": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the environment of the object.",
																		},
																		"object_hash": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the hash identifier of the object.",
																		},
																		"object_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the object.",
																		},
																		"logical_size_bytes": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the logical size of object in bytes.",
																		},
																		"uuid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the uuid which is a unique identifier of the object.",
																		},
																		"global_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the global id which is a unique identifier of the object.",
																		},
																		"protection_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection type of the object if any.",
																		},
																		"sharepoint_site_summary": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the common parameters for Sharepoint site objects.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"site_web_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the web url for the Sharepoint site.",
																					},
																				},
																			},
																		},
																		"os_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the operating system type of the object.",
																		},
																		"child_objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies child object details.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{},
																			},
																		},
																		"v_center_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"is_cloud_env": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																					},
																				},
																			},
																		},
																		"windows_cluster_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"cluster_source_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of cluster resource this source represents.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"v_center_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"is_cloud_env": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																		},
																	},
																},
															},
															"windows_cluster_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"cluster_source_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of cluster resource this source represents.",
																		},
																	},
																},
															},
														},
													},
												},
												"snapshot_target_type": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot target type.",
												},
												"archival_target_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"target_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the archival target ID.",
															},
															"archival_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
															},
															"target_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target name.",
															},
															"target_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target type.",
															},
															"usage_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the usage type for the target.",
															},
															"ownership_context": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the ownership context for the target.",
															},
															"tier_settings": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the tier info for archival.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"aws_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies aws tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the AWS tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"azure_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Azure tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Azure tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"cloud_platform": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the cloud platform to enable tiering.",
																		},
																		"google_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Google tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Google tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"oracle_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Oracle tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Oracle tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"current_tier_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																		},
																	},
																},
															},
														},
													},
												},
												"progress_task_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Progress monitor task id for Recovery of VM.",
												},
												"recover_from_standby": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
												},
												"status": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
												},
												"start_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
												},
												"end_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
												},
												"messages": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specify error messages about the object.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"bytes_restored": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specify the total bytes restored.",
												},
												"instant_recovery_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the info about instant recovery. This is only applicable for RecoverOracle.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"end_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the end time in Unix timestamp epoch in microseconds.",
															},
															"progress_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the progress monitor id.",
															},
															"start_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the start time in Unix timestamp epoch in microseconds.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the status of the recovery.",
															},
														},
													},
												},
											},
										},
									},
									"recover_app_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to recover Oracle databases.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"oracle_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the snapshot parameters to recover Oracle databases.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"new_source_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the new destination Source configuration where the databases will be recovered.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"host": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the object identifier to perform recovery.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the object.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																				},
																			},
																		},
																		"recover_database_params": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies a common parameters used when restoring back to original or new source.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"db_channels": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the Oracle database node channels info. If not specified, the default values assigned by the server are applied to all the databases.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"archive_log_retention_days": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the number of days archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after n days, set this to n.",
																								},
																								"archive_log_retention_hours": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the number of hours archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after k hours, set this to k.",
																								},
																								"credentials": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the object to hold username and password.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"username": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the username to access target entity.",
																											},
																											"password": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the password to access target entity.",
																											},
																										},
																									},
																								},
																								"database_node_list": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the Node info from where we are allowed to take the backup/restore.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"channel_count": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the number of channels to be created for this host. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host.",
																											},
																											"host_id": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the id of the database host from which backup is allowed.",
																											},
																											"port": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the port where the Database is listening.",
																											},
																											"sbt_host_params": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies details about capturing Oracle SBT host info.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"sbt_library_path": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the path of sbt library.",
																														},
																														"view_fs_path": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the IBM view path.",
																														},
																														"vip_list": &schema.Schema{
																															Type:        schema.TypeList,
																															Computed:    true,
																															Description: "Specifies the list of IBM primary VIPs.",
																															Elem: &schema.Schema{
																																Type: schema.TypeString,
																															},
																														},
																														"vlan_info_list": &schema.Schema{
																															Type:        schema.TypeList,
																															Computed:    true,
																															Description: "Specifies the Vlan information for IBM cluster.",
																															Elem: &schema.Resource{
																																Schema: map[string]*schema.Schema{
																																	"gateway": &schema.Schema{
																																		Type:        schema.TypeString,
																																		Computed:    true,
																																		Description: "Specifies the gateway of this VLAN.",
																																	},
																																	"id": &schema.Schema{
																																		Type:        schema.TypeInt,
																																		Computed:    true,
																																		Description: "Specifies the Id of this VLAN.",
																																	},
																																	"ip_list": &schema.Schema{
																																		Type:        schema.TypeList,
																																		Computed:    true,
																																		Description: "Specifies the list of Ips in this VLAN.",
																																		Elem: &schema.Schema{
																																			Type: schema.TypeString,
																																		},
																																	},
																																	"subnet_ip": &schema.Schema{
																																		Type:        schema.TypeString,
																																		Computed:    true,
																																		Description: "Specifies the subnet Ip for this VLAN.",
																																	},
																																},
																															},
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																								"database_unique_name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unique Name of the database.",
																								},
																								"database_uuid": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the database unique id. This is an internal field and is filled by magneto master based on corresponding app entity id.",
																								},
																								"default_channel_count": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the default number of channels to use per node per database. This value is used on all Oracle Database Nodes unless databaseNodeList item's channelCount is specified for the node. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host. If the number of channels is unspecified here and unspecified within databaseNodeList, the above formula will be used to determine the same.",
																								},
																								"dg_role_based_backup": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Control the Oracle Data Guard role based backup.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"allow_backup_archivelog_on_any_role": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies if the archive log backup is allowed on all the roles.",
																											},
																											"backup_on_dg_role": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Data Guard role for which backup is allowed.",
																											},
																										},
																									},
																								},
																								"enable_dg_primary_backup": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether the database having the Primary role within Data Guard configuration is to be backed up.",
																								},
																								"max_host_count": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the maximum number of hosts from which backup/restore is allowed in parallel. This will be less than or equal to the number of databaseNode specified within databaseNodeList.",
																								},
																								"rman_backup_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of Oracle RMAN backup requested.",
																								},
																							},
																						},
																					},
																					"granular_restore_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information about list of objects (PDBs) to restore.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"granularity_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies type of granular restore.",
																								},
																								"pdb_restore_params": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies information about the list of pdbs to be restored.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"drop_duplicate_pdb": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies if the PDB should be ignored if a PDB already exists with same name.",
																											},
																											"include_in_restore": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies whether to restore or skip the provided PDBs list.",
																											},
																											"pdb_objects": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies list of PDB objects to restore.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"db_id": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies pluggable database id.",
																														},
																														"db_name": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies name of the DB.",
																														},
																													},
																												},
																											},
																											"rename_pdb_map": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the new PDB name mapping to existing PDBs.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"key": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "key.",
																														},
																														"value": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "value.",
																														},
																													},
																												},
																											},
																											"restore_to_existing_cdb": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies if pdbs should be restored to an existing CDB.",
																											},
																											"source_cdb_keystore_password": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the keystore password of the source CDB.",
																											},
																											"target_cdb_keystore_password": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the keystore password of the target CDB.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"nfs_protocol": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the preferred protocol to use if this device supports multiple protocols.",
																					},
																					"oracle_archive_log_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information related to archive log restore.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"archive_log_restore_dest": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies destination where archive logs are to be restored.",
																								},
																								"range_info_vec": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies an array of oracle restore ranges.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"end_of_range": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies ending value of the range in time (usecs), SCN or sequence no.",
																											},
																											"incarnation_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies incarnation id associated with the oracle db for which the restore range belongs. Only applicable for ranges of type SCN and sequence no.",
																											},
																											"protection_group_id": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies id of the Protection Group corresponding to this oracle range.",
																											},
																											"reset_log_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies resetlogs identifier associated with the oracle range. Only applicable for ranges of type SCN and sequence no.",
																											},
																											"start_of_range": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies starting value of the range in time (usecs), SCN or sequence no.",
																											},
																											"thread_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies thread id associated with the oracle db for which the restore range belongs. Only applicable for ranges of type sequence no.",
																											},
																										},
																									},
																								},
																								"range_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of range.",
																								},
																							},
																						},
																					},
																					"oracle_recovery_validation_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information related to Oracle Recovery Validation.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"create_dummy_instance": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether we will be creating a dummy oracle instance to run the validations. Generally if source and target location are different we create a dummy oracle instance else we use the source db.",
																								},
																							},
																						},
																					},
																					"recovery_mode": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies if database should be left in recovery mode.",
																					},
																					"restore_spfile_or_pfile_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information related to restoring Spfile/Pfile.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"file_location": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the location where spfile/file will be restored. If this is empty and shouldRestoreSpfileOrPfile is true we restore at default location: $ORACLE_HOME/dbs.",
																								},
																								"should_restore_spfile_or_pfile": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether to restore spfile/pfile or skip it.",
																								},
																							},
																						},
																					},
																					"restore_time_usecs": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the time in the past to which the Oracle db needs to be restored. This allows for granular recovery of Oracle databases. If this is not set, the Oracle db will be restored from the full/incremental snapshot.",
																					},
																					"shell_evironment_vars": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies key value pairs of shell variables which defines the restore shell environment.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"key": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the name of the shell environment variable.",
																								},
																								"value": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the value of the shell environment variable.",
																								},
																							},
																						},
																					},
																					"use_scn_for_restore": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies whether database recovery performed should use scn value or not.",
																					},
																				},
																			},
																		},
																		"recover_view_params": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies a common parameters used when restoring back to original or new source.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"db_channels": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the Oracle database node channels info. If not specified, the default values assigned by the server are applied to all the databases.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"archive_log_retention_days": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the number of days archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after n days, set this to n.",
																								},
																								"archive_log_retention_hours": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the number of hours archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after k hours, set this to k.",
																								},
																								"credentials": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the object to hold username and password.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"username": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the username to access target entity.",
																											},
																											"password": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the password to access target entity.",
																											},
																										},
																									},
																								},
																								"database_node_list": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the Node info from where we are allowed to take the backup/restore.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"channel_count": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the number of channels to be created for this host. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host.",
																											},
																											"host_id": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the id of the database host from which backup is allowed.",
																											},
																											"port": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the port where the Database is listening.",
																											},
																											"sbt_host_params": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies details about capturing Oracle SBT host info.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"sbt_library_path": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the path of sbt library.",
																														},
																														"view_fs_path": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the IBM view path.",
																														},
																														"vip_list": &schema.Schema{
																															Type:        schema.TypeList,
																															Computed:    true,
																															Description: "Specifies the list of IBM primary VIPs.",
																															Elem: &schema.Schema{
																																Type: schema.TypeString,
																															},
																														},
																														"vlan_info_list": &schema.Schema{
																															Type:        schema.TypeList,
																															Computed:    true,
																															Description: "Specifies the Vlan information for IBM cluster.",
																															Elem: &schema.Resource{
																																Schema: map[string]*schema.Schema{
																																	"gateway": &schema.Schema{
																																		Type:        schema.TypeString,
																																		Computed:    true,
																																		Description: "Specifies the gateway of this VLAN.",
																																	},
																																	"id": &schema.Schema{
																																		Type:        schema.TypeInt,
																																		Computed:    true,
																																		Description: "Specifies the Id of this VLAN.",
																																	},
																																	"ip_list": &schema.Schema{
																																		Type:        schema.TypeList,
																																		Computed:    true,
																																		Description: "Specifies the list of Ips in this VLAN.",
																																		Elem: &schema.Schema{
																																			Type: schema.TypeString,
																																		},
																																	},
																																	"subnet_ip": &schema.Schema{
																																		Type:        schema.TypeString,
																																		Computed:    true,
																																		Description: "Specifies the subnet Ip for this VLAN.",
																																	},
																																},
																															},
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																								"database_unique_name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unique Name of the database.",
																								},
																								"database_uuid": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the database unique id. This is an internal field and is filled by magneto master based on corresponding app entity id.",
																								},
																								"default_channel_count": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the default number of channels to use per node per database. This value is used on all Oracle Database Nodes unless databaseNodeList item's channelCount is specified for the node. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host. If the number of channels is unspecified here and unspecified within databaseNodeList, the above formula will be used to determine the same.",
																								},
																								"dg_role_based_backup": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Control the Oracle Data Guard role based backup.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"allow_backup_archivelog_on_any_role": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies if the archive log backup is allowed on all the roles.",
																											},
																											"backup_on_dg_role": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Data Guard role for which backup is allowed.",
																											},
																										},
																									},
																								},
																								"enable_dg_primary_backup": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether the database having the Primary role within Data Guard configuration is to be backed up.",
																								},
																								"max_host_count": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the maximum number of hosts from which backup/restore is allowed in parallel. This will be less than or equal to the number of databaseNode specified within databaseNodeList.",
																								},
																								"rman_backup_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of Oracle RMAN backup requested.",
																								},
																							},
																						},
																					},
																					"granular_restore_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information about list of objects (PDBs) to restore.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"granularity_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies type of granular restore.",
																								},
																								"pdb_restore_params": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies information about the list of pdbs to be restored.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"drop_duplicate_pdb": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies if the PDB should be ignored if a PDB already exists with same name.",
																											},
																											"include_in_restore": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies whether to restore or skip the provided PDBs list.",
																											},
																											"pdb_objects": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies list of PDB objects to restore.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"db_id": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies pluggable database id.",
																														},
																														"db_name": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies name of the DB.",
																														},
																													},
																												},
																											},
																											"rename_pdb_map": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the new PDB name mapping to existing PDBs.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"key": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "key.",
																														},
																														"value": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "value.",
																														},
																													},
																												},
																											},
																											"restore_to_existing_cdb": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies if pdbs should be restored to an existing CDB.",
																											},
																											"source_cdb_keystore_password": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the keystore password of the source CDB.",
																											},
																											"target_cdb_keystore_password": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the keystore password of the target CDB.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"nfs_protocol": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the preferred protocol to use if this device supports multiple protocols.",
																					},
																					"oracle_archive_log_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information related to archive log restore.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"archive_log_restore_dest": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies destination where archive logs are to be restored.",
																								},
																								"range_info_vec": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies an array of oracle restore ranges.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"end_of_range": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies ending value of the range in time (usecs), SCN or sequence no.",
																											},
																											"incarnation_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies incarnation id associated with the oracle db for which the restore range belongs. Only applicable for ranges of type SCN and sequence no.",
																											},
																											"protection_group_id": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies id of the Protection Group corresponding to this oracle range.",
																											},
																											"reset_log_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies resetlogs identifier associated with the oracle range. Only applicable for ranges of type SCN and sequence no.",
																											},
																											"start_of_range": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies starting value of the range in time (usecs), SCN or sequence no.",
																											},
																											"thread_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies thread id associated with the oracle db for which the restore range belongs. Only applicable for ranges of type sequence no.",
																											},
																										},
																									},
																								},
																								"range_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of range.",
																								},
																							},
																						},
																					},
																					"oracle_recovery_validation_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information related to Oracle Recovery Validation.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"create_dummy_instance": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether we will be creating a dummy oracle instance to run the validations. Generally if source and target location are different we create a dummy oracle instance else we use the source db.",
																								},
																							},
																						},
																					},
																					"recovery_mode": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies if database should be left in recovery mode.",
																					},
																					"restore_spfile_or_pfile_info": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information related to restoring Spfile/Pfile.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"file_location": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the location where spfile/file will be restored. If this is empty and shouldRestoreSpfileOrPfile is true we restore at default location: $ORACLE_HOME/dbs.",
																								},
																								"should_restore_spfile_or_pfile": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether to restore spfile/pfile or skip it.",
																								},
																							},
																						},
																					},
																					"restore_time_usecs": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the time in the past to which the Oracle db needs to be restored. This allows for granular recovery of Oracle databases. If this is not set, the Oracle db will be restored from the full/incremental snapshot.",
																					},
																					"shell_evironment_vars": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies key value pairs of shell variables which defines the restore shell environment.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"key": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the name of the shell environment variable.",
																								},
																								"value": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the value of the shell environment variable.",
																								},
																							},
																						},
																					},
																					"use_scn_for_restore": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies whether database recovery performed should use scn value or not.",
																					},
																				},
																			},
																		},
																		"recovery_target": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies if recovery target is a database or a view.",
																		},
																	},
																},
															},
															"original_source_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies a common parameters used when restoring back to original or new source.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"db_channels": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the Oracle database node channels info. If not specified, the default values assigned by the server are applied to all the databases.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"archive_log_retention_days": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the number of days archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after n days, set this to n.",
																					},
																					"archive_log_retention_hours": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the number of hours archive log should be stored. For keeping the archived log forever, set this to -1. For deleting the archived log immediately, set this to 0. For deleting the archived log after k hours, set this to k.",
																					},
																					"credentials": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the object to hold username and password.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"username": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the username to access target entity.",
																								},
																								"password": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the password to access target entity.",
																								},
																							},
																						},
																					},
																					"database_node_list": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the Node info from where we are allowed to take the backup/restore.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"channel_count": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the number of channels to be created for this host. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host.",
																								},
																								"host_id": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the id of the database host from which backup is allowed.",
																								},
																								"port": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the port where the Database is listening.",
																								},
																								"sbt_host_params": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies details about capturing Oracle SBT host info.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"sbt_library_path": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the path of sbt library.",
																											},
																											"view_fs_path": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the IBM view path.",
																											},
																											"vip_list": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the list of IBM primary VIPs.",
																												Elem: &schema.Schema{
																													Type: schema.TypeString,
																												},
																											},
																											"vlan_info_list": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the Vlan information for IBM cluster.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"gateway": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the gateway of this VLAN.",
																														},
																														"id": &schema.Schema{
																															Type:        schema.TypeInt,
																															Computed:    true,
																															Description: "Specifies the Id of this VLAN.",
																														},
																														"ip_list": &schema.Schema{
																															Type:        schema.TypeList,
																															Computed:    true,
																															Description: "Specifies the list of Ips in this VLAN.",
																															Elem: &schema.Schema{
																																Type: schema.TypeString,
																															},
																														},
																														"subnet_ip": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the subnet Ip for this VLAN.",
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"database_unique_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the unique Name of the database.",
																					},
																					"database_uuid": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the database unique id. This is an internal field and is filled by magneto master based on corresponding app entity id.",
																					},
																					"default_channel_count": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the default number of channels to use per node per database. This value is used on all Oracle Database Nodes unless databaseNodeList item's channelCount is specified for the node. Default value for the number of channels will be calculated as the minimum of number of nodes in IBM cluster and 2 * number of CPU on the host. If the number of channels is unspecified here and unspecified within databaseNodeList, the above formula will be used to determine the same.",
																					},
																					"dg_role_based_backup": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Control the Oracle Data Guard role based backup.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"allow_backup_archivelog_on_any_role": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies if the archive log backup is allowed on all the roles.",
																								},
																								"backup_on_dg_role": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Data Guard role for which backup is allowed.",
																								},
																							},
																						},
																					},
																					"enable_dg_primary_backup": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies whether the database having the Primary role within Data Guard configuration is to be backed up.",
																					},
																					"max_host_count": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the maximum number of hosts from which backup/restore is allowed in parallel. This will be less than or equal to the number of databaseNode specified within databaseNodeList.",
																					},
																					"rman_backup_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of Oracle RMAN backup requested.",
																					},
																				},
																			},
																		},
																		"granular_restore_info": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies information about list of objects (PDBs) to restore.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"granularity_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies type of granular restore.",
																					},
																					"pdb_restore_params": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies information about the list of pdbs to be restored.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"drop_duplicate_pdb": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies if the PDB should be ignored if a PDB already exists with same name.",
																								},
																								"include_in_restore": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether to restore or skip the provided PDBs list.",
																								},
																								"pdb_objects": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies list of PDB objects to restore.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"db_id": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies pluggable database id.",
																											},
																											"db_name": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies name of the DB.",
																											},
																										},
																									},
																								},
																								"rename_pdb_map": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the new PDB name mapping to existing PDBs.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"key": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "key.",
																											},
																											"value": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "value.",
																											},
																										},
																									},
																								},
																								"restore_to_existing_cdb": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies if pdbs should be restored to an existing CDB.",
																								},
																								"source_cdb_keystore_password": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the keystore password of the source CDB.",
																								},
																								"target_cdb_keystore_password": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the keystore password of the target CDB.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"nfs_protocol": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the preferred protocol to use if this device supports multiple protocols.",
																		},
																		"oracle_archive_log_info": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies information related to archive log restore.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"archive_log_restore_dest": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies destination where archive logs are to be restored.",
																					},
																					"range_info_vec": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies an array of oracle restore ranges.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"end_of_range": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies ending value of the range in time (usecs), SCN or sequence no.",
																								},
																								"incarnation_id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies incarnation id associated with the oracle db for which the restore range belongs. Only applicable for ranges of type SCN and sequence no.",
																								},
																								"protection_group_id": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies id of the Protection Group corresponding to this oracle range.",
																								},
																								"reset_log_id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies resetlogs identifier associated with the oracle range. Only applicable for ranges of type SCN and sequence no.",
																								},
																								"start_of_range": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies starting value of the range in time (usecs), SCN or sequence no.",
																								},
																								"thread_id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies thread id associated with the oracle db for which the restore range belongs. Only applicable for ranges of type sequence no.",
																								},
																							},
																						},
																					},
																					"range_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of range.",
																					},
																				},
																			},
																		},
																		"oracle_recovery_validation_info": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies information related to Oracle Recovery Validation.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"create_dummy_instance": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies whether we will be creating a dummy oracle instance to run the validations. Generally if source and target location are different we create a dummy oracle instance else we use the source db.",
																					},
																				},
																			},
																		},
																		"recovery_mode": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies if database should be left in recovery mode.",
																		},
																		"restore_spfile_or_pfile_info": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies information related to restoring Spfile/Pfile.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"file_location": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the location where spfile/file will be restored. If this is empty and shouldRestoreSpfileOrPfile is true we restore at default location: $ORACLE_HOME/dbs.",
																					},
																					"should_restore_spfile_or_pfile": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies whether to restore spfile/pfile or skip it.",
																					},
																				},
																			},
																		},
																		"restore_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the time in the past to which the Oracle db needs to be restored. This allows for granular recovery of Oracle databases. If this is not set, the Oracle db will be restored from the full/incremental snapshot.",
																		},
																		"shell_evironment_vars": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies key value pairs of shell variables which defines the restore shell environment.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"key": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the shell environment variable.",
																					},
																					"value": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the value of the shell environment variable.",
																					},
																				},
																			},
																		},
																		"use_scn_for_restore": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether database recovery performed should use scn value or not.",
																		},
																	},
																},
															},
															"recover_to_new_source": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies the parameter whether the recovery should be performed to a new source or an original Source Target.",
															},
														},
													},
												},
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out.",
												},
												"vlan_config": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the VLAN configuration for Recovery.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
															},
															"disable_vlan": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
															},
															"interface_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Interface group to use for Recovery.",
															},
														},
													},
												},
											},
										},
									},
									"recovery_action": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the type of recover action to be performed.",
									},
								},
							},
						},
						"sap_hana_params": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the recovery options specific to SAP HANA environment.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"recover_sap_hana_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to recover SAP HANA objects.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"concurrency": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the maximum number of concurrent IO Streams that will be created to exchange data with the cluster. If not specified, the default value is taken as 1.",
												},
												"recover_to": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the 'Source Registration ID' of the source where the objects are to be recovered. If this is not specified, the recovery job will recover to the original location.",
												},
												"snapshots": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the local snapshot ids and other details of the objects to be recovered.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"snapshot_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the snapshot id.",
															},
															"point_in_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
															},
															"protection_group_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection group id of the object snapshot.",
															},
															"protection_group_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection group name of the object snapshot.",
															},
															"snapshot_creation_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
															},
															"object_info": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the information about the object for which the snapshot is taken.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies object id.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies registered source id to which object belongs.",
																		},
																		"source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies registered source name to which object belongs.",
																		},
																		"environment": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the environment of the object.",
																		},
																		"object_hash": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the hash identifier of the object.",
																		},
																		"object_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the object.",
																		},
																		"logical_size_bytes": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the logical size of object in bytes.",
																		},
																		"uuid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the uuid which is a unique identifier of the object.",
																		},
																		"global_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the global id which is a unique identifier of the object.",
																		},
																		"protection_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection type of the object if any.",
																		},
																		"sharepoint_site_summary": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the common parameters for Sharepoint site objects.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"site_web_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the web url for the Sharepoint site.",
																					},
																				},
																			},
																		},
																		"os_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the operating system type of the object.",
																		},
																		"child_objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies child object details.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies object id.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies registered source id to which object belongs.",
																					},
																					"source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies registered source name to which object belongs.",
																					},
																					"environment": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the environment of the object.",
																					},
																					"object_hash": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the hash identifier of the object.",
																					},
																					"object_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of the object.",
																					},
																					"logical_size_bytes": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the logical size of object in bytes.",
																					},
																					"uuid": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the uuid which is a unique identifier of the object.",
																					},
																					"global_id": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the global id which is a unique identifier of the object.",
																					},
																					"protection_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the protection type of the object if any.",
																					},
																					"sharepoint_site_summary": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the common parameters for Sharepoint site objects.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"site_web_url": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the web url for the Sharepoint site.",
																								},
																							},
																						},
																					},
																					"os_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the operating system type of the object.",
																					},
																					"child_objects": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies child object details.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{},
																						},
																					},
																					"v_center_summary": &schema.Schema{
																						Type:     schema.TypeList,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"is_cloud_env": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																								},
																							},
																						},
																					},
																					"windows_cluster_summary": &schema.Schema{
																						Type:     schema.TypeList,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"cluster_source_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of cluster resource this source represents.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"v_center_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"is_cloud_env": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																					},
																				},
																			},
																		},
																		"windows_cluster_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"cluster_source_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of cluster resource this source represents.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"snapshot_target_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the snapshot target type.",
															},
															"archival_target_info": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"target_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the archival target ID.",
																		},
																		"archival_task_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
																		},
																		"target_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the archival target name.",
																		},
																		"target_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the archival target type.",
																		},
																		"usage_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the usage type for the target.",
																		},
																		"ownership_context": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the ownership context for the target.",
																		},
																		"tier_settings": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the tier info for archival.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"aws_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies aws tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the AWS tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"azure_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies Azure tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Azure tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"cloud_platform": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the cloud platform to enable tiering.",
																					},
																					"google_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies Google tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Google tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"oracle_tiering": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies Oracle tiers.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"tiers": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"move_after_unit": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																											},
																											"move_after": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																											},
																											"tier_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the Oracle tier types.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"current_tier_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"progress_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Progress monitor task id for Recovery of VM.",
															},
															"recover_from_standby": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
															},
															"start_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
															},
															"end_time_usecs": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
															},
															"messages": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specify error messages about the object.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"bytes_restored": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specify the total bytes restored.",
															},
															"objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the local snapshot ids and other details of the objects to be recovered.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"object_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the ID of the object.",
																		},
																		"object_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the fully qualified name of the object to be restored.",
																		},
																		"overwrite": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Set to true to overwrite an existing object at the destination. If set to false, and the same object exists at the destination, then recovery will fail for that object.",
																		},
																		"rename_to": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the new name to which the object should be renamed to after the recovery.",
																		},
																	},
																},
															},
														},
													},
												},
												"start_database": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Start the database after the recovery is complete.",
												},
												"warnings": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "This field will hold the warnings in cases where the job status is SucceededWithWarnings.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
											},
										},
									},
									"recovery_action": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the type of recover action to be performed.",
									},
								},
							},
						},
						"physical_params": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the recovery options specific to Physical environment.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"objects": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the list of Recover Object parameters. For recovering files, specifies the object contains the file to recover.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"snapshot_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot id.",
												},
												"point_in_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
												},
												"protection_group_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group id of the object snapshot.",
												},
												"protection_group_name": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group name of the object snapshot.",
												},
												"snapshot_creation_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
												},
												"object_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the information about the object for which the snapshot is taken.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies object id.",
															},
															"name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the name of the object.",
															},
															"source_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies registered source id to which object belongs.",
															},
															"source_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies registered source name to which object belongs.",
															},
															"environment": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the environment of the object.",
															},
															"object_hash": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the hash identifier of the object.",
															},
															"object_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the type of the object.",
															},
															"logical_size_bytes": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the logical size of object in bytes.",
															},
															"uuid": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the uuid which is a unique identifier of the object.",
															},
															"global_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the global id which is a unique identifier of the object.",
															},
															"protection_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection type of the object if any.",
															},
															"sharepoint_site_summary": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the common parameters for Sharepoint site objects.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"site_web_url": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the web url for the Sharepoint site.",
																		},
																	},
																},
															},
															"os_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the operating system type of the object.",
															},
															"child_objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies child object details.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies object id.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies registered source id to which object belongs.",
																		},
																		"source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies registered source name to which object belongs.",
																		},
																		"environment": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the environment of the object.",
																		},
																		"object_hash": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the hash identifier of the object.",
																		},
																		"object_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the object.",
																		},
																		"logical_size_bytes": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the logical size of object in bytes.",
																		},
																		"uuid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the uuid which is a unique identifier of the object.",
																		},
																		"global_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the global id which is a unique identifier of the object.",
																		},
																		"protection_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection type of the object if any.",
																		},
																		"sharepoint_site_summary": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the common parameters for Sharepoint site objects.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"site_web_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the web url for the Sharepoint site.",
																					},
																				},
																			},
																		},
																		"os_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the operating system type of the object.",
																		},
																		"child_objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies child object details.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{},
																			},
																		},
																		"v_center_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"is_cloud_env": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																					},
																				},
																			},
																		},
																		"windows_cluster_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"cluster_source_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of cluster resource this source represents.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"v_center_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"is_cloud_env": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																		},
																	},
																},
															},
															"windows_cluster_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"cluster_source_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of cluster resource this source represents.",
																		},
																	},
																},
															},
														},
													},
												},
												"snapshot_target_type": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot target type.",
												},
												"archival_target_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"target_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the archival target ID.",
															},
															"archival_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
															},
															"target_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target name.",
															},
															"target_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target type.",
															},
															"usage_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the usage type for the target.",
															},
															"ownership_context": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the ownership context for the target.",
															},
															"tier_settings": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the tier info for archival.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"aws_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies aws tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the AWS tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"azure_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Azure tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Azure tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"cloud_platform": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the cloud platform to enable tiering.",
																		},
																		"google_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Google tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Google tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"oracle_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Oracle tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Oracle tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"current_tier_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																		},
																	},
																},
															},
														},
													},
												},
												"progress_task_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Progress monitor task id for Recovery of VM.",
												},
												"recover_from_standby": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
												},
												"status": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
												},
												"start_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
												},
												"end_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
												},
												"messages": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specify error messages about the object.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"bytes_restored": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specify the total bytes restored.",
												},
											},
										},
									},
									"recovery_action": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the type of recover action to be performed.",
									},
									"recover_volume_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to recover Physical Volumes.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out.",
												},
												"physical_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the params for recovering to a physical target.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"mount_target": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the target entity where the volumes are being mounted.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the id of the object.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																	},
																},
															},
															"volume_mapping": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the mapping from source volumes to destination volumes.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"source_volume_guid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the guid of the source volume.",
																		},
																		"destination_volume_guid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the guid of the destination volume.",
																		},
																	},
																},
															},
															"force_unmount_volume": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether volume would be dismounted first during LockVolume failure. If not specified, default is false.",
															},
															"vlan_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies VLAN Params associated with the recovered. If this is not specified, then the VLAN settings will be automatically selected from one of the below options: a. If VLANs are configured on Cohesity, then the VLAN host/VIP will be automatically based on the client's (e.g. ESXI host) IP address. b. If VLANs are not configured on Cohesity, then the partition hostname or VIPs will be used for Recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
																		},
																		"disable_vlan": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
																		},
																		"interface_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Interface group to use for Recovery.",
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
									"mount_volume_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to mount Physical Volumes.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out.",
												},
												"physical_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the params for recovering to a physical target.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"mount_to_original_target": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to mount to the original target. If true, originalTargetConfig must be specified. If false, newTargetConfig must be specified.",
															},
															"original_target_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the configuration for mounting to the original target.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"server_credentials": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies credentials to access the target server. This is required if the server is of Linux OS.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"username": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the username to access target entity.",
																					},
																					"password": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the password to access target entity.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"new_target_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the configuration for mounting to a new target.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"mount_target": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the target entity to recover to.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the object.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"parent_source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the parent source of the target.",
																					},
																					"parent_source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the parent source of the target.",
																					},
																				},
																			},
																		},
																		"server_credentials": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies credentials to access the target server. This is required if the server is of Linux OS.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"username": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the username to access target entity.",
																					},
																					"password": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the password to access target entity.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"read_only_mount": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to perform a read-only mount. Default is false.",
															},
															"volume_names": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the names of volumes that need to be mounted. If this is not specified then all volumes that are part of the source VM will be mounted on the target VM.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"mounted_volume_mapping": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the mapping of original volumes and mounted volumes.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"original_volume": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the original volume.",
																		},
																		"mounted_volume": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the point where the volume is mounted.",
																		},
																		"file_system_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the file system of the volume.",
																		},
																	},
																},
															},
															"vlan_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies VLAN Params associated with the recovered. If this is not specified, then the VLAN settings will be automatically selected from one of the below options: a. If VLANs are configured on Cohesity, then the VLAN host/VIP will be automatically based on the client's (e.g. ESXI host) IP address. b. If VLANs are not configured on Cohesity, then the partition hostname or VIPs will be used for Recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
																		},
																		"disable_vlan": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
																		},
																		"interface_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Interface group to use for Recovery.",
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
									"recover_file_and_folder_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to perform a file and folder recovery.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"files_and_folders": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the information about the files and folders to be recovered.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"absolute_path": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the absolute path to the file or folder.",
															},
															"destination_dir": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the destination directory where the file/directory was copied.",
															},
															"is_directory": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether this is a directory or not.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the recovery status for this file or folder.",
															},
															"messages": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specify error messages about the file during recovery.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"is_view_file_recovery": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specify if the recovery is of type view file/folder.",
															},
														},
													},
												},
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out.",
												},
												"physical_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the parameters to recover to a Physical target.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"recover_target": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the target entity where the volumes are being mounted.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the id of the object.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"parent_source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the id of the parent source of the target.",
																		},
																		"parent_source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the parent source of the target.",
																		},
																	},
																},
															},
															"restore_to_original_paths": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "If this is true, then files will be restored to original paths.",
															},
															"overwrite_existing": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to overwrite existing file/folder during recovery.",
															},
															"alternate_restore_directory": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the directory path where restore should happen if restore_to_original_paths is set to false.",
															},
															"preserve_attributes": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to preserve file/folder attributes during recovery.",
															},
															"preserve_timestamps": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Whether to preserve the original time stamps.",
															},
															"preserve_acls": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Whether to preserve the ACLs of the original file.",
															},
															"continue_on_error": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to continue recovering other volumes if one of the volumes fails to recover. Default value is false.",
															},
															"save_success_files": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to save success files or not. Default value is false.",
															},
															"vlan_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies VLAN Params associated with the recovered. If this is not specified, then the VLAN settings will be automatically selected from one of the below options: a. If VLANs are configured on Cohesity, then the VLAN host/VIP will be automatically based on the client's (e.g. ESXI host) IP address. b. If VLANs are not configured on Cohesity, then the partition hostname or VIPs will be used for Recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
																		},
																		"disable_vlan": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
																		},
																		"interface_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Interface group to use for Recovery.",
																		},
																	},
																},
															},
															"restore_entity_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the restore type (restore everything or ACLs only) when restoring or downloading files or folders from a Physical file based or block based backup snapshot.",
															},
														},
													},
												},
											},
										},
									},
									"download_file_and_folder_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to download files and folders.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"expiry_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the time upto which the download link is available.",
												},
												"files_and_folders": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the info about the files and folders to be recovered.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"absolute_path": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the absolute path to the file or folder.",
															},
															"destination_dir": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the destination directory where the file/directory was copied.",
															},
															"is_directory": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether this is a directory or not.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the recovery status for this file or folder.",
															},
															"messages": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specify error messages about the file during recovery.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"is_view_file_recovery": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specify if the recovery is of type view file/folder.",
															},
														},
													},
												},
												"download_file_path": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the path location to download the files and folders.",
												},
											},
										},
									},
									"system_recovery_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to perform a system recovery.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"full_nas_path": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the path to the recovery view.",
												},
											},
										},
									},
								},
							},
						},
						"kubernetes_params": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the recovery options specific to Kubernetes environment.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"download_file_and_folder_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to download files and folders.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"expiry_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the time upto which the download link is available.",
												},
												"files_and_folders": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the info about the files and folders to be recovered.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"absolute_path": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the absolute path to the file or folder.",
															},
															"destination_dir": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the destination directory where the file/directory was copied.",
															},
															"is_directory": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether this is a directory or not.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the recovery status for this file or folder.",
															},
															"messages": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specify error messages about the file during recovery.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"is_view_file_recovery": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specify if the recovery is of type view file/folder.",
															},
														},
													},
												},
												"download_file_path": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the path location to download the files and folders.",
												},
											},
										},
									},
									"objects": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the list of objects which need to be recovered.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"snapshot_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot id.",
												},
												"point_in_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
												},
												"protection_group_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group id of the object snapshot.",
												},
												"protection_group_name": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group name of the object snapshot.",
												},
												"snapshot_creation_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
												},
												"object_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the information about the object for which the snapshot is taken.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies object id.",
															},
															"name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the name of the object.",
															},
															"source_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies registered source id to which object belongs.",
															},
															"source_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies registered source name to which object belongs.",
															},
															"environment": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the environment of the object.",
															},
															"object_hash": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the hash identifier of the object.",
															},
															"object_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the type of the object.",
															},
															"logical_size_bytes": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the logical size of object in bytes.",
															},
															"uuid": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the uuid which is a unique identifier of the object.",
															},
															"global_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the global id which is a unique identifier of the object.",
															},
															"protection_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection type of the object if any.",
															},
															"sharepoint_site_summary": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the common parameters for Sharepoint site objects.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"site_web_url": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the web url for the Sharepoint site.",
																		},
																	},
																},
															},
															"os_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the operating system type of the object.",
															},
															"child_objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies child object details.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies object id.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies registered source id to which object belongs.",
																		},
																		"source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies registered source name to which object belongs.",
																		},
																		"environment": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the environment of the object.",
																		},
																		"object_hash": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the hash identifier of the object.",
																		},
																		"object_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the object.",
																		},
																		"logical_size_bytes": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the logical size of object in bytes.",
																		},
																		"uuid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the uuid which is a unique identifier of the object.",
																		},
																		"global_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the global id which is a unique identifier of the object.",
																		},
																		"protection_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection type of the object if any.",
																		},
																		"sharepoint_site_summary": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the common parameters for Sharepoint site objects.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"site_web_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the web url for the Sharepoint site.",
																					},
																				},
																			},
																		},
																		"os_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the operating system type of the object.",
																		},
																		"child_objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies child object details.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{},
																			},
																		},
																		"v_center_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"is_cloud_env": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																					},
																				},
																			},
																		},
																		"windows_cluster_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"cluster_source_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of cluster resource this source represents.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"v_center_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"is_cloud_env": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																		},
																	},
																},
															},
															"windows_cluster_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"cluster_source_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of cluster resource this source represents.",
																		},
																	},
																},
															},
														},
													},
												},
												"snapshot_target_type": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot target type.",
												},
												"archival_target_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"target_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the archival target ID.",
															},
															"archival_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
															},
															"target_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target name.",
															},
															"target_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target type.",
															},
															"usage_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the usage type for the target.",
															},
															"ownership_context": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the ownership context for the target.",
															},
															"tier_settings": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the tier info for archival.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"aws_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies aws tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the AWS tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"azure_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Azure tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Azure tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"cloud_platform": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the cloud platform to enable tiering.",
																		},
																		"google_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Google tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Google tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"oracle_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Oracle tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Oracle tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"current_tier_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																		},
																	},
																},
															},
														},
													},
												},
												"progress_task_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Progress monitor task id for Recovery of VM.",
												},
												"recover_from_standby": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
												},
												"status": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
												},
												"start_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
												},
												"end_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
												},
												"messages": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specify error messages about the object.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"bytes_restored": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specify the total bytes restored.",
												},
											},
										},
									},
									"recover_file_and_folder_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to perform a file and folder recovery.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"files_and_folders": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the information about the files and folders to be recovered.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"absolute_path": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the absolute path to the file or folder.",
															},
															"destination_dir": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the destination directory where the file/directory was copied.",
															},
															"is_directory": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether this is a directory or not.",
															},
															"status": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the recovery status for this file or folder.",
															},
															"messages": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specify error messages about the file during recovery.",
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
															"is_view_file_recovery": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specify if the recovery is of type view file/folder.",
															},
														},
													},
												},
												"kubernetes_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the parameters to recover to a Kubernetes target.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"continue_on_error": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to continue recovering other files if one of files or folders failed to recover. Default value is false.",
															},
															"new_target_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the configuration for recovering to a new target.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"absolute_path": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the absolute path of the file.",
																		},
																		"target_namespace": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the target namespace to recover files and folders to.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the object.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"parent_source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the parent source of the target.",
																					},
																					"parent_source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the parent source of the target.",
																					},
																				},
																			},
																		},
																		"target_pvc": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the target PVC(Persistent Volume Claim) to recover files and folders to.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the object.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"parent_source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the parent source of the target.",
																					},
																					"parent_source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the parent source of the target.",
																					},
																				},
																			},
																		},
																		"target_source": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the target kubernetes to recover files and folders to.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the object.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"parent_source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the parent source of the target.",
																					},
																					"parent_source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the parent source of the target.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"original_target_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the configuration for recovering to the original target.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"alternate_path": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the alternate path location to recover files to.",
																		},
																		"recover_to_original_path": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether to recover files and folders to the original path location. If false, alternatePath must be specified.",
																		},
																	},
																},
															},
															"overwrite_existing": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to overwrite the existing files. Default is true.",
															},
															"preserve_attributes": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to preserve original attributes. Default is true.",
															},
															"recover_to_original_target": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to recover to the original target. If true, originalTargetConfig must be specified. If false, newTargetConfig must be specified.",
															},
															"vlan_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies VLAN Params associated with the recovered files and folders. If this is not specified, then the VLAN settings will be automatically selected from one of the below options: a. If VLANs are configured on Cohesity, then the VLAN host/VIP will be automatically based on the client's (e.g. ESXI host) IP address. b. If VLANs are not configured on Cohesity, then the partition hostname or VIPs will be used for Recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
																		},
																		"disable_vlan": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
																		},
																		"interface_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Interface group to use for Recovery.",
																		},
																	},
																},
															},
														},
													},
												},
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out.",
												},
											},
										},
									},
									"recover_namespace_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to recover Kubernetes Namespaces.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"kubernetes_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the params for recovering to a Kubernetes host.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"exclude_params": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"label_combination_method": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Whether to include all the labels or any of them while performing inclusion/exclusion of objects.",
																		},
																		"label_filter_entity_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.",
																		},
																		"label_vector": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"key": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The key of the label, used to identify the label.",
																					},
																					"value": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The value associated with the label key.",
																					},
																				},
																			},
																		},
																		"objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Array of objects that are to be included.",
																			Elem: &schema.Schema{
																				Type: schema.TypeInt,
																			},
																		},
																		"selected_resources": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"api_group": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).",
																					},
																					"is_cluster_scoped": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.",
																					},
																					"kind": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The kind of the resource type. (Eg. VirtualMachine).",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The name of the resource. This field is ignored for resource selection during recovery.",
																					},
																					"resource_list": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of the instances of the resource with group, version and kind mentioned above.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"entity_id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "The id of the specific entity to be backed up or restored.",
																								},
																								"name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The name of the specific entity/resource to be backed up or restored.",
																								},
																							},
																						},
																					},
																					"version": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The version under the API group for the resource. This field is ignored for resource selection during recovery.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"excluded_pvcs": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the list of pvc to be excluded from recovery. This will be deprecated in the future. This is overridden by the object level param.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the id of the pvc.",
																		},
																		"metadata_only": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "This field will be used only for PVCs to indicate whether only metadata is present inside PVCs. Default: false (Both data and metadata present).",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Name of the pvc.",
																		},
																	},
																},
															},
															"include_params": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"label_combination_method": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Whether to include all the labels or any of them while performing inclusion/exclusion of objects.",
																		},
																		"label_filter_entity_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.",
																		},
																		"label_vector": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"key": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The key of the label, used to identify the label.",
																					},
																					"value": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The value associated with the label key.",
																					},
																				},
																			},
																		},
																		"objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Array of objects that are to be included.",
																			Elem: &schema.Schema{
																				Type: schema.TypeInt,
																			},
																		},
																		"selected_resources": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"api_group": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).",
																					},
																					"is_cluster_scoped": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.",
																					},
																					"kind": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The kind of the resource type. (Eg. VirtualMachine).",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The name of the resource. This field is ignored for resource selection during recovery.",
																					},
																					"resource_list": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of the instances of the resource with group, version and kind mentioned above.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"entity_id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "The id of the specific entity to be backed up or restored.",
																								},
																								"name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The name of the specific entity/resource to be backed up or restored.",
																								},
																							},
																						},
																					},
																					"version": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The version under the API group for the resource. This field is ignored for resource selection during recovery.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the objects to be recovered.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"snapshot_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the snapshot id.",
																		},
																		"point_in_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
																		},
																		"protection_group_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection group id of the object snapshot.",
																		},
																		"protection_group_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection group name of the object snapshot.",
																		},
																		"snapshot_creation_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
																		},
																		"object_info": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the information about the object for which the snapshot is taken.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies object id.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																					"source_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies registered source id to which object belongs.",
																					},
																					"source_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies registered source name to which object belongs.",
																					},
																					"environment": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the environment of the object.",
																					},
																					"object_hash": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the hash identifier of the object.",
																					},
																					"object_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of the object.",
																					},
																					"logical_size_bytes": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the logical size of object in bytes.",
																					},
																					"uuid": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the uuid which is a unique identifier of the object.",
																					},
																					"global_id": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the global id which is a unique identifier of the object.",
																					},
																					"protection_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the protection type of the object if any.",
																					},
																					"sharepoint_site_summary": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the common parameters for Sharepoint site objects.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"site_web_url": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the web url for the Sharepoint site.",
																								},
																							},
																						},
																					},
																					"os_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the operating system type of the object.",
																					},
																					"child_objects": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies child object details.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies object id.",
																								},
																								"name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the name of the object.",
																								},
																								"source_id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies registered source id to which object belongs.",
																								},
																								"source_name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies registered source name to which object belongs.",
																								},
																								"environment": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the environment of the object.",
																								},
																								"object_hash": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the hash identifier of the object.",
																								},
																								"object_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of the object.",
																								},
																								"logical_size_bytes": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the logical size of object in bytes.",
																								},
																								"uuid": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the uuid which is a unique identifier of the object.",
																								},
																								"global_id": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the global id which is a unique identifier of the object.",
																								},
																								"protection_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the protection type of the object if any.",
																								},
																								"sharepoint_site_summary": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the common parameters for Sharepoint site objects.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"site_web_url": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the web url for the Sharepoint site.",
																											},
																										},
																									},
																								},
																								"os_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the operating system type of the object.",
																								},
																								"child_objects": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies child object details.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{},
																									},
																								},
																								"v_center_summary": &schema.Schema{
																									Type:     schema.TypeList,
																									Computed: true,
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"is_cloud_env": &schema.Schema{
																												Type:        schema.TypeBool,
																												Computed:    true,
																												Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																											},
																										},
																									},
																								},
																								"windows_cluster_summary": &schema.Schema{
																									Type:     schema.TypeList,
																									Computed: true,
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"cluster_source_type": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the type of cluster resource this source represents.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																					"v_center_summary": &schema.Schema{
																						Type:     schema.TypeList,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"is_cloud_env": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																								},
																							},
																						},
																					},
																					"windows_cluster_summary": &schema.Schema{
																						Type:     schema.TypeList,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"cluster_source_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of cluster resource this source represents.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"snapshot_target_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the snapshot target type.",
																		},
																		"archival_target_info": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"target_id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the archival target ID.",
																					},
																					"archival_task_id": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
																					},
																					"target_name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the archival target name.",
																					},
																					"target_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the archival target type.",
																					},
																					"usage_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the usage type for the target.",
																					},
																					"ownership_context": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the ownership context for the target.",
																					},
																					"tier_settings": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tier info for archival.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"aws_tiering": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies aws tiers.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"tiers": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"move_after_unit": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																														},
																														"move_after": &schema.Schema{
																															Type:        schema.TypeInt,
																															Computed:    true,
																															Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																														},
																														"tier_type": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the AWS tier types.",
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																								"azure_tiering": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies Azure tiers.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"tiers": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"move_after_unit": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																														},
																														"move_after": &schema.Schema{
																															Type:        schema.TypeInt,
																															Computed:    true,
																															Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																														},
																														"tier_type": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the Azure tier types.",
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																								"cloud_platform": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the cloud platform to enable tiering.",
																								},
																								"google_tiering": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies Google tiers.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"tiers": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"move_after_unit": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																														},
																														"move_after": &schema.Schema{
																															Type:        schema.TypeInt,
																															Computed:    true,
																															Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																														},
																														"tier_type": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the Google tier types.",
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																								"oracle_tiering": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies Oracle tiers.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"tiers": &schema.Schema{
																												Type:        schema.TypeList,
																												Computed:    true,
																												Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																												Elem: &schema.Resource{
																													Schema: map[string]*schema.Schema{
																														"move_after_unit": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																														},
																														"move_after": &schema.Schema{
																															Type:        schema.TypeInt,
																															Computed:    true,
																															Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																														},
																														"tier_type": &schema.Schema{
																															Type:        schema.TypeString,
																															Computed:    true,
																															Description: "Specifies the Oracle tier types.",
																														},
																													},
																												},
																											},
																										},
																									},
																								},
																								"current_tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"progress_task_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Progress monitor task id for Recovery of VM.",
																		},
																		"recover_from_standby": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
																		},
																		"status": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
																		},
																		"start_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
																		},
																		"end_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
																		},
																		"messages": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specify error messages about the object.",
																			Elem: &schema.Schema{
																				Type: schema.TypeString,
																			},
																		},
																		"bytes_restored": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specify the total bytes restored.",
																		},
																		"exclude_params": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"label_combination_method": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Whether to include all the labels or any of them while performing inclusion/exclusion of objects.",
																					},
																					"label_filter_entity_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.",
																					},
																					"label_vector": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"key": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The key of the label, used to identify the label.",
																								},
																								"value": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The value associated with the label key.",
																								},
																							},
																						},
																					},
																					"objects": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of objects that are to be included.",
																						Elem: &schema.Schema{
																							Type: schema.TypeInt,
																						},
																					},
																					"selected_resources": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"api_group": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).",
																								},
																								"is_cluster_scoped": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.",
																								},
																								"kind": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The kind of the resource type. (Eg. VirtualMachine).",
																								},
																								"name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The name of the resource. This field is ignored for resource selection during recovery.",
																								},
																								"resource_list": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Array of the instances of the resource with group, version and kind mentioned above.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"entity_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "The id of the specific entity to be backed up or restored.",
																											},
																											"name": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "The name of the specific entity/resource to be backed up or restored.",
																											},
																										},
																									},
																								},
																								"version": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The version under the API group for the resource. This field is ignored for resource selection during recovery.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"include_params": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the parameters to in/exclude objects (e.g.: volumes). An object satisfying any of these criteria will be included by this filter.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"label_combination_method": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Whether to include all the labels or any of them while performing inclusion/exclusion of objects.",
																					},
																					"label_filter_entity_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The type of the entity for which the label filters are specified. Example: kPersistentVolumeClaim or kVirtualMachine.",
																					},
																					"label_vector": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of Object to represent Label that Specify Objects (e.g.: Persistent Volumes and Persistent Volume Claims) to Include or Exclude.It will be a two-dimensional array, where each inner array will consist of a key and value representing labels. Using this two dimensional array of Labels, the Cluster generates a list of items to include in the filter, which are derived from intersections or the union of these labels, as decided by operation parameter.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"key": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The key of the label, used to identify the label.",
																								},
																								"value": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The value associated with the label key.",
																								},
																							},
																						},
																					},
																					"objects": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of objects that are to be included.",
																						Elem: &schema.Schema{
																							Type: schema.TypeInt,
																						},
																					},
																					"selected_resources": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Array of Object which has group, version, kind, etc. as its fields to identify a resource type and a resource list which is essentially the list of instances of that resource type.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"api_group": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "API group name of the resource (excluding the version). (Eg. apps, kubevirt.io).",
																								},
																								"is_cluster_scoped": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Boolean indicating whether the resource is cluster scoped or not. This field is ignored for resource selection during recovery.",
																								},
																								"kind": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The kind of the resource type. (Eg. VirtualMachine).",
																								},
																								"name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The name of the resource. This field is ignored for resource selection during recovery.",
																								},
																								"resource_list": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Array of the instances of the resource with group, version and kind mentioned above.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"entity_id": &schema.Schema{
																												Type:        schema.TypeInt,
																												Computed:    true,
																												Description: "The id of the specific entity to be backed up or restored.",
																											},
																											"name": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "The name of the specific entity/resource to be backed up or restored.",
																											},
																										},
																									},
																								},
																								"version": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The version under the API group for the resource. This field is ignored for resource selection during recovery.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"recover_pvcs_only": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether to recover PVCs only during recovery. Default: false.",
																		},
																		"restore_hooks": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the restore hooks to run while the namespace is being recovered. Each hook rule is applied to the restored pods whose labels match every key-value pair in the rule's 'labelSelector'. Not supported when 'recoverPvcsOnly' is true, when pods are excluded or not part of the selected resources, or when virtual machines are included or excluded. Hooks are skipped for pods that already exist in the destination namespace or that carry Velero restore hook annotations.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"label_selector": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies a non-empty list of pod label key-value pairs. A pod is selected only if every pair matches. Keys and values must be non-empty and use valid Kubernetes label syntax.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"key": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the label key.",
																								},
																								"value": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the label value.",
																								},
																							},
																						},
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies a descriptive name for the hook rule. A name is generated if omitted.",
																					},
																					"post_hook_error_policy": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the failure policy for all post recovery hooks in this rule. 'kFail' marks the recovery as failed and stops executing subsequent restore hooks. 'kContinue' records a warning and continues the recovery and the remaining hooks.",
																					},
																					"post_recovery_hooks": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the commands to execute in the matching restored pods. Required if no pre recovery hooks are specified.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"command": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the command as a single string. It is split into a command and arguments using shell style spaces, quotes and escaping and is not run in a shell implicitly. Use an explicit shell, for example \"/bin/sh -c '...'\", for pipelines, redirection or multiple commands.",
																								},
																								"command_timeout_secs": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the maximum command execution time in seconds. Default: 60. Valid range: 1 through 10800.",
																								},
																								"container_name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the existing application container in which to run the command. The first container is used if omitted.",
																								},
																								"wait_for_ready": &schema.Schema{
																									Type:        schema.TypeBool,
																									Computed:    true,
																									Description: "Specifies whether to wait for the target container to become Ready before running the command. Default: true.",
																								},
																								"wait_timeout_secs": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the maximum readiness wait in seconds. Default: 600. Valid range: 1 through 10800. Must not be specified when waitForReady is false.",
																								},
																							},
																						},
																					},
																					"pre_recovery_hook_timeout_secs": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the maximum initialization time in seconds for each matching pod, including image pulls and volume setup. Default: 600. Valid range: 31 through 10800.",
																					},
																					"pre_recovery_hooks": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the init containers to inject into the matching restored pods. Required if no post recovery hooks are specified. A pre recovery hook failure always fails the namespace recovery.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"command": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the command as a single string. It is split into a command and arguments using shell style spaces, quotes and escaping and is not run in a shell implicitly. Use an explicit shell, for example \"/bin/sh -c '...'\", for pipelines, redirection or multiple commands.",
																								},
																								"container_image": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the image of the injected init container. The target cluster must be able to pull this image.",
																								},
																								"container_name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the name of the injected init container. It must be unique within the hook rule. A name is generated if omitted.",
																								},
																								"volume_mounts": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Specifies the existing pod volumes to mount in the init container. A volume name or mount path must not be repeated within one init container.",
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"mount_path": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the absolute path within the init container at which the volume is mounted.",
																											},
																											"name": &schema.Schema{
																												Type:        schema.TypeString,
																												Computed:    true,
																												Description: "Specifies the name of the volume. It must match a volume defined in the restored pod specification.",
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"storage_class": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the storage class parameters for recovery of namespace.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"storage_class_mapping": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies mapping of storage classes.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"key": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The key of the label, used to identify the label.",
																								},
																								"value": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "The value associated with the label key.",
																								},
																							},
																						},
																					},
																					"use_storage_class_mapping": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies whether or not to use storage class mapping.",
																					},
																				},
																			},
																		},
																		"unbind_pvcs": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether the volume bindings will be removed from all restored PVCs. This will effectively unbind the PVCs from their original PVs. Default: false.",
																		},
																		"use_instant_recovery": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether to use instant recovery for the VMs. The VMs will be restored using copy recovery by default when this field is unset or set to false. Default: false.",
																		},
																	},
																},
															},
															"recover_cluster_scoped_resources": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the parameters from where the cluster scoped resources would be recovered.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"snapshot_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the snapshot id of the namespace from where the cluster scoped resources are to be recovered.",
																		},
																		"included_cluster_scoped_resources": dataSourceIbmBackupRecoveriesClusterScopedResourceFilterSchema("Specifies the cluster scoped resource types to recover."),
																		"excluded_cluster_scoped_resources": dataSourceIbmBackupRecoveriesClusterScopedResourceFilterSchema("Specifies the cluster scoped resource types to exclude from recovery."),
																	},
																},
															},
															"preserve_mac_address": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to preserve mac address for restored vm. Default is false.",
															},
															"recover_protection_group_runs_params": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the Protection Group Runs params to recover. All the VM's that are successfully backed up by specified Runs will be recovered. This can be specified along with individual snapshots of VMs. User has to make sure that specified Object snapshots and Protection Group Runs should not have any intersection. For example, user cannot specify multiple Runs which has same Object or an Object snapshot and a Run which has same Object's snapshot.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"archival_target_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the archival target id. If specified and Protection Group run has an archival snapshot then VMs are recovered from the specified archival snapshot. If not specified (default), VMs are recovered from local snapshot.",
																		},
																		"protection_group_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the local Protection Group id. In case of recovering a replication Run, this field should be provided with local Protection Group id.",
																		},
																		"protection_group_instance_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the Protection Group Instance id.",
																		},
																		"protection_group_run_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the Protection Group Run id from which to recover VMs. All the VM's that are successfully protected by this Run will be recovered.",
																		},
																	},
																},
															},
															"recover_pvcs_only": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to recover PVCs only during recovery.. This is overridden with the object level settings and will be deprecated in the future.",
															},
															"recovery_region_migration_params": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies an individual migration rule for mapping a region/zone to another for cross region recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"current_value": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the current value for the mapping that needs to be mutated.",
																		},
																		"new_value": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the new value for the mapping with which the fields need to be updated with.",
																		},
																	},
																},
															},
															"recovery_target_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the recovery target configuration of the Namespace recovery.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"new_source_config": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the new source configuration if a Kubernetes Namespace is being restored to a different source than the one from which it was protected.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"source": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the id of the parent source to recover the Namespaces.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"id": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the id of the object.",
																								},
																								"name": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the name of the object.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"recover_to_new_source": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether or not to recover the Namespaces to a different source than they were backed up from.",
																		},
																	},
																},
															},
															"recovery_zone_migration_params": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies rules for performing zone migrations during recovery. Used in case of recovery to new location and the namespace being recovered is in a different zone.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"current_value": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the current value for the mapping that needs to be mutated.",
																		},
																		"new_value": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the new value for the mapping with which the fields need to be updated with.",
																		},
																	},
																},
															},
															"rename_recovered_namespaces_params": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies params to rename the Namespaces that are recovered. If not specified, the original names of the Namespaces are preserved. If a name collision occurs then the Namespace being recovered will overwrite the Namespace already present on the source.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"prefix": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the prefix string to be added to recovered or cloned object names.",
																		},
																		"suffix": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the suffix string to be added to recovered or cloned object names.",
																		},
																	},
																},
															},
															"skip_cluster_compatibility_check": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies whether to skip checking if the target cluster, to restore to, is compatible or not. By default restore allowed to compatible cluster only.",
															},
															"storage_class": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the storage class parameters for recovery of namespace.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"storage_class_mapping": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies mapping of storage classes.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"key": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The key of the label, used to identify the label.",
																					},
																					"value": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "The value associated with the label key.",
																					},
																				},
																			},
																		},
																		"use_storage_class_mapping": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether or not to use storage class mapping.",
																		},
																	},
																},
															},
														},
													},
												},
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out. As of now only kubernetes target environment is supported.",
												},
												"vlan_config": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies VLAN Params associated with the recovered. If this is not specified, then the VLAN settings will be automatically selected from one of the below options: a. If VLANs are configured on Cohesity, then the VLAN host/VIP will be automatically based on the client's (e.g. ESXI host) IP address. b. If VLANs are not configured on Cohesity, then the partition hostname or VIPs will be used for Recovery.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
															},
															"disable_vlan": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
															},
															"interface_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Interface group to use for Recovery.",
															},
														},
													},
												},
											},
										},
									},
									"recovery_action": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the type of recover action to be performed.",
									},
								},
							},
						},
						"mssql_params": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Specifies the recovery options specific to Sql environment.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"recover_app_params": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the parameters to recover Sql databases.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"snapshot_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot id.",
												},
												"point_in_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the timestamp (in microseconds. from epoch) for recovering to a point-in-time in the past.",
												},
												"protection_group_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group id of the object snapshot.",
												},
												"protection_group_name": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the protection group name of the object snapshot.",
												},
												"snapshot_creation_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the time when the snapshot is created in Unix timestamp epoch in microseconds.",
												},
												"object_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the information about the object for which the snapshot is taken.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies object id.",
															},
															"name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the name of the object.",
															},
															"source_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies registered source id to which object belongs.",
															},
															"source_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies registered source name to which object belongs.",
															},
															"environment": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the environment of the object.",
															},
															"object_hash": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the hash identifier of the object.",
															},
															"object_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the type of the object.",
															},
															"logical_size_bytes": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the logical size of object in bytes.",
															},
															"uuid": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the uuid which is a unique identifier of the object.",
															},
															"global_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the global id which is a unique identifier of the object.",
															},
															"protection_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the protection type of the object if any.",
															},
															"sharepoint_site_summary": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the common parameters for Sharepoint site objects.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"site_web_url": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the web url for the Sharepoint site.",
																		},
																	},
																},
															},
															"os_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the operating system type of the object.",
															},
															"child_objects": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies child object details.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies object id.",
																		},
																		"name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the name of the object.",
																		},
																		"source_id": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies registered source id to which object belongs.",
																		},
																		"source_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies registered source name to which object belongs.",
																		},
																		"environment": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the environment of the object.",
																		},
																		"object_hash": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the hash identifier of the object.",
																		},
																		"object_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the object.",
																		},
																		"logical_size_bytes": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the logical size of object in bytes.",
																		},
																		"uuid": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the uuid which is a unique identifier of the object.",
																		},
																		"global_id": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the global id which is a unique identifier of the object.",
																		},
																		"protection_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the protection type of the object if any.",
																		},
																		"sharepoint_site_summary": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the common parameters for Sharepoint site objects.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"site_web_url": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the web url for the Sharepoint site.",
																					},
																				},
																			},
																		},
																		"os_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the operating system type of the object.",
																		},
																		"child_objects": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies child object details.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{},
																			},
																		},
																		"v_center_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"is_cloud_env": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																					},
																				},
																			},
																		},
																		"windows_cluster_summary": &schema.Schema{
																			Type:     schema.TypeList,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"cluster_source_type": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the type of cluster resource this source represents.",
																					},
																				},
																			},
																		},
																	},
																},
															},
															"v_center_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"is_cloud_env": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies that registered vCenter source is a VMC (VMware Cloud) environment or not.",
																		},
																	},
																},
															},
															"windows_cluster_summary": &schema.Schema{
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"cluster_source_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of cluster resource this source represents.",
																		},
																	},
																},
															},
														},
													},
												},
												"snapshot_target_type": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the snapshot target type.",
												},
												"archival_target_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the archival target information if the snapshot is an archival snapshot.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"target_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the archival target ID.",
															},
															"archival_task_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival task id. This is a protection group UID which only applies when archival type is 'Tape'.",
															},
															"target_name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target name.",
															},
															"target_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the archival target type.",
															},
															"usage_type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the usage type for the target.",
															},
															"ownership_context": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the ownership context for the target.",
															},
															"tier_settings": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the tier info for archival.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"aws_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies aws tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the AWS tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"azure_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Azure tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Azure tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"cloud_platform": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the cloud platform to enable tiering.",
																		},
																		"google_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Google tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Google tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"oracle_tiering": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies Oracle tiers.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"tiers": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Specifies the tiers that are used to move the archived backup from current tier to next tier. The order of the tiers determines which tier will be used next for moving the archived backup. The first tier input should always be default tier where backup will be acrhived. Each tier specifies how much time after the backup will be moved to next tier from the current tier.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"move_after_unit": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the unit for moving the data from current tier to next tier. This unit will be a base unit for the 'moveAfter' field specified below.",
																								},
																								"move_after": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Specifies the time period after which the backup will be moved from current tier to next tier.",
																								},
																								"tier_type": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Specifies the Oracle tier types.",
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"current_tier_type": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the type of the current tier where the snapshot resides. This will be specified if the run is a CAD run.",
																		},
																	},
																},
															},
														},
													},
												},
												"progress_task_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Progress monitor task id for Recovery of VM.",
												},
												"recover_from_standby": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Specifies that user wants to perform standby restore if it is enabled for this object.",
												},
												"status": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Status of the Recovery. 'Running' indicates that the Recovery is still running. 'Canceled' indicates that the Recovery has been cancelled. 'Canceling' indicates that the Recovery is in the process of being cancelled. 'Failed' indicates that the Recovery has failed. 'Succeeded' indicates that the Recovery has finished successfully. 'SucceededWithWarning' indicates that the Recovery finished successfully, but there were some warning messages. 'Skipped' indicates that the Recovery task was skipped.",
												},
												"start_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the start time of the Recovery in Unix timestamp epoch in microseconds.",
												},
												"end_time_usecs": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specifies the end time of the Recovery in Unix timestamp epoch in microseconds. This field will be populated only after Recovery is finished.",
												},
												"messages": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specify error messages about the object.",
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"bytes_restored": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Specify the total bytes restored.",
												},
												"aag_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Object details for Mssql.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the AAG name.",
															},
															"object_id": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Specifies the AAG object Id.",
															},
														},
													},
												},
												"host_info": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the host information for a objects. This is mainly populated in case of App objects where app object is hosted by another object such as VM or physical server.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the id of the host object.",
															},
															"name": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the name of the host object.",
															},
															"environment": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Specifies the environment of the object.",
															},
														},
													},
												},
												"is_encrypted": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "Specifies whether the database is TDE enabled.",
												},
												"sql_target_params": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies the params for recovering to a sql host. Specifiy seperate settings for each db object that need to be recovered. Provided sql backup should be recovered to same type of target host. For Example: If you have sql backup taken from a physical host then that should be recovered to physical host only.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"new_source_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the destination Source configuration parameters where the databases will be recovered. This is mandatory if recoverToNewSource is set to true.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"keep_cdc": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether to keep CDC (Change Data Capture) on recovered databases or not. If not passed, this is assumed to be true. If withNoRecovery is passed as true, then this field must not be set to true. Passing this field as true in this scenario will be a invalid request.",
																		},
																		"multi_stage_restore_options": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the parameters related to multi stage Sql restore.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"enable_auto_sync": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Set this to true if you want to enable auto sync for multi stage restore.",
																					},
																					"enable_multi_stage_restore": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Set this to true if you are creating a multi-stage Sql restore task needed for features such as Hot-Standby.",
																					},
																				},
																			},
																		},
																		"native_log_recovery_with_clause": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the WITH clause to be used in native sql log restore command. This is only applicable for native log restore.",
																		},
																		"native_recovery_with_clause": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "'with_clause' contains 'with clause' to be used in native sql restore command. This is only applicable for database restore of native sql backup. Here user can specify multiple restore options. Example: 'WITH BUFFERCOUNT = 575, MAXTRANSFERSIZE = 2097152'.",
																		},
																		"overwriting_policy": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies a policy to be used while recovering existing databases.",
																		},
																		"replay_entire_last_log": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies the option to set replay last log bit while creating the sql restore task and doing restore to latest point-in-time. If this is set to true, we will replay the entire last log without STOPAT.",
																		},
																		"restore_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the time in the past to which the Sql database needs to be restored. This allows for granular recovery of Sql databases. If this is not set, the Sql database will be restored from the full/incremental snapshot.",
																		},
																		"secondary_data_files_dir_list": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the secondary data filename pattern and corresponding direcories of the DB. Secondary data files are optional and are user defined. The recommended file extention for secondary files is \".ndf\". If this option is specified and the destination folders do not exist they will be automatically created.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"directory": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the directory where to keep the files matching the pattern.",
																					},
																					"filename_pattern": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies a pattern to be matched with filenames. This can be a regex expression.",
																					},
																				},
																			},
																		},
																		"with_no_recovery": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies the flag to bring DBs online or not after successful recovery. If this is passed as true, then it means DBs won't be brought online.",
																		},
																		"data_file_directory_location": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the directory where to put the database data files. Missing directory will be automatically created.",
																		},
																		"database_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies a new name for the restored database. If this field is not specified, then the original database will be overwritten after recovery.",
																		},
																		"host": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the source id of target host where databases will be recovered. This source id can be a physical host or virtual machine.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"id": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "Specifies the id of the object.",
																					},
																					"name": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the name of the object.",
																					},
																				},
																			},
																		},
																		"instance_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies an instance name of the Sql Server that should be used for restoring databases to.",
																		},
																		"log_file_directory_location": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the directory where to put the database log files. Missing directory will be automatically created.",
																		},
																	},
																},
															},
															"original_source_config": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies the Source configuration if databases are being recovered to Original Source. If not specified, all the configuration parameters will be retained.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"keep_cdc": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies whether to keep CDC (Change Data Capture) on recovered databases or not. If not passed, this is assumed to be true. If withNoRecovery is passed as true, then this field must not be set to true. Passing this field as true in this scenario will be a invalid request.",
																		},
																		"multi_stage_restore_options": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the parameters related to multi stage Sql restore.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"enable_auto_sync": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Set this to true if you want to enable auto sync for multi stage restore.",
																					},
																					"enable_multi_stage_restore": &schema.Schema{
																						Type:        schema.TypeBool,
																						Computed:    true,
																						Description: "Set this to true if you are creating a multi-stage Sql restore task needed for features such as Hot-Standby.",
																					},
																				},
																			},
																		},
																		"native_log_recovery_with_clause": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the WITH clause to be used in native sql log restore command. This is only applicable for native log restore.",
																		},
																		"native_recovery_with_clause": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "'with_clause' contains 'with clause' to be used in native sql restore command. This is only applicable for database restore of native sql backup. Here user can specify multiple restore options. Example: 'WITH BUFFERCOUNT = 575, MAXTRANSFERSIZE = 2097152'.",
																		},
																		"overwriting_policy": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies a policy to be used while recovering existing databases.",
																		},
																		"replay_entire_last_log": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies the option to set replay last log bit while creating the sql restore task and doing restore to latest point-in-time. If this is set to true, we will replay the entire last log without STOPAT.",
																		},
																		"restore_time_usecs": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Specifies the time in the past to which the Sql database needs to be restored. This allows for granular recovery of Sql databases. If this is not set, the Sql database will be restored from the full/incremental snapshot.",
																		},
																		"secondary_data_files_dir_list": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Specifies the secondary data filename pattern and corresponding direcories of the DB. Secondary data files are optional and are user defined. The recommended file extention for secondary files is \".ndf\". If this option is specified and the destination folders do not exist they will be automatically created.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"directory": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies the directory where to keep the files matching the pattern.",
																					},
																					"filename_pattern": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Specifies a pattern to be matched with filenames. This can be a regex expression.",
																					},
																				},
																			},
																		},
																		"with_no_recovery": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Specifies the flag to bring DBs online or not after successful recovery. If this is passed as true, then it means DBs won't be brought online.",
																		},
																		"capture_tail_logs": &schema.Schema{
																			Type:        schema.TypeBool,
																			Computed:    true,
																			Description: "Set this to true if tail logs are to be captured before the recovery operation. This is only applicable if database is not being renamed.",
																		},
																		"data_file_directory_location": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the directory where to put the database data files. Missing directory will be automatically created. If you are overwriting the existing database then this field will be ignored.",
																		},
																		"log_file_directory_location": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies the directory where to put the database log files. Missing directory will be automatically created. If you are overwriting the existing database then this field will be ignored.",
																		},
																		"new_database_name": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Specifies a new name for the restored database. If this field is not specified, then the original database will be overwritten after recovery.",
																		},
																	},
																},
															},
															"recover_to_new_source": &schema.Schema{
																Type:        schema.TypeBool,
																Computed:    true,
																Description: "Specifies the parameter whether the recovery should be performed to a new sources or an original Source Target.",
															},
														},
													},
												},
												"target_environment": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Specifies the environment of the recovery target. The corresponding params below must be filled out.",
												},
											},
										},
									},
									"recovery_action": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Specifies the type of recover action to be performed.",
									},
									"vlan_config": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies VLAN Params associated with the recovered. If this is not specified, then the VLAN settings will be automatically selected from one of the below options: a. If VLANs are configured on IBM, then the VLAN host/VIP will be automatically based on the client's (e.g. ESXI host) IP address. b. If VLANs are not configured on IBM, then the partition hostname or VIPs will be used for Recovery.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"id": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "If this is set, then the Cohesity host name or the IP address associated with this vlan is used for mounting Cohesity's view on the remote host.",
												},
												"disable_vlan": &schema.Schema{
													Type:        schema.TypeBool,
													Computed:    true,
													Description: "If this is set to true, then even if VLANs are configured on the system, the partition VIPs will be used for the Recovery.",
												},
												"interface_name": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Interface group to use for Recovery.",
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceIbmBackupRecoveriesRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	backupRecoveryClient, err := meta.(conns.ClientSession).BackupRecoveryV1()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_backup_recovery_recoveries", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	endpointType := d.Get("endpoint_type").(string)
	instanceId, region, serviceName := getInstanceIdAndRegion(d)
	if instanceId != "" && region != "" {
		bmxsession, err := meta.(conns.ClientSession).BluemixSession()
		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("unable to get clientSession"), "ibm_backup_recovery", "create")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}
		backupRecoveryClient = getClientWithInstanceEndpoint(backupRecoveryClient, bmxsession, instanceId, region, endpointType, serviceName)
	}

	getRecoveriesOptions := &backuprecoveryv1.GetRecoveriesOptions{}

	getRecoveriesOptions.SetXIBMTenantID(d.Get("x_ibm_tenant_id").(string))
	if _, ok := d.GetOk("ids"); ok {
		var ids []string
		for _, v := range d.Get("ids").([]interface{}) {
			idsItem := v.(string)
			ids = append(ids, idsItem)
		}
		getRecoveriesOptions.SetIds(ids)
	}
	if _, ok := d.GetOk("return_only_child_recoveries"); ok {
		getRecoveriesOptions.SetReturnOnlyChildRecoveries(d.Get("return_only_child_recoveries").(bool))
	}
	if _, ok := d.GetOk("start_time_usecs"); ok {
		getRecoveriesOptions.SetStartTimeUsecs(int64(d.Get("start_time_usecs").(int)))
	}
	if _, ok := d.GetOk("end_time_usecs"); ok {
		getRecoveriesOptions.SetEndTimeUsecs(int64(d.Get("end_time_usecs").(int)))
	}
	if _, ok := d.GetOk("snapshot_target_type"); ok {
		var snapshotTargetType []string
		for _, v := range d.Get("snapshot_target_type").([]interface{}) {
			snapshotTargetTypeItem := v.(string)
			snapshotTargetType = append(snapshotTargetType, snapshotTargetTypeItem)
		}
		getRecoveriesOptions.SetSnapshotTargetType(snapshotTargetType)
	}
	if _, ok := d.GetOk("archival_target_type"); ok {
		var archivalTargetType []string
		for _, v := range d.Get("archival_target_type").([]interface{}) {
			archivalTargetTypeItem := v.(string)
			archivalTargetType = append(archivalTargetType, archivalTargetTypeItem)
		}
		getRecoveriesOptions.SetArchivalTargetType(archivalTargetType)
	}
	if _, ok := d.GetOk("snapshot_environments"); ok {
		var snapshotEnvironments []string
		for _, v := range d.Get("snapshot_environments").([]interface{}) {
			snapshotEnvironmentsItem := v.(string)
			snapshotEnvironments = append(snapshotEnvironments, snapshotEnvironmentsItem)
		}
		getRecoveriesOptions.SetSnapshotEnvironments(snapshotEnvironments)
	}
	if _, ok := d.GetOk("status"); ok {
		var status []string
		for _, v := range d.Get("status").([]interface{}) {
			statusItem := v.(string)
			status = append(status, statusItem)
		}
		getRecoveriesOptions.SetStatus(status)
	}
	if _, ok := d.GetOk("recovery_actions"); ok {
		var recoveryActions []string
		for _, v := range d.Get("recovery_actions").([]interface{}) {
			recoveryActionsItem := v.(string)
			recoveryActions = append(recoveryActions, recoveryActionsItem)
		}
		getRecoveriesOptions.SetRecoveryActions(recoveryActions)
	}

	recoveriesResponse, _, err := backupRecoveryClient.GetRecoveriesWithContext(context, getRecoveriesOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetRecoveriesWithContext failed: %s", err.Error()), "(Data) ibm_backup_recovery_recoveries", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(dataSourceIbmBackupRecoveriesID(d))
	if !core.IsNil(recoveriesResponse.Recoveries) {
		recoveries := []map[string]interface{}{}
		for _, recoveriesItem := range recoveriesResponse.Recoveries {
			recoveriesItemMap, err := DataSourceIbmBackupRecoveriesRecoveryToMap(&recoveriesItem) // #nosec G601
			if err != nil {
				return flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_backup_recovery_recoveries", "read", "recoveries-to-map").GetDiag()
			}
			recoveries = append(recoveries, recoveriesItemMap)
		}
		if err = d.Set("recoveries", recoveries); err != nil {
			return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting recoveries: %s", err), "(Data) ibm_backup_recovery_recoveries", "read", "set-recoveries").GetDiag()
		}
	}

	return nil
}

// dataSourceIbmBackupRecoveriesID returns a reasonable ID for the list.
func dataSourceIbmBackupRecoveriesID(d *schema.ResourceData) string {
	return time.Now().UTC().String()
}

func DataSourceIbmBackupRecoveriesRecoveryToMap(model *backuprecoveryv1.Recovery) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = *model.ID
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.SnapshotEnvironment != nil {
		modelMap["snapshot_environment"] = *model.SnapshotEnvironment
	}
	if model.RecoveryAction != nil {
		modelMap["recovery_action"] = *model.RecoveryAction
	}
	if model.Permissions != nil {
		permissions := []map[string]interface{}{}
		for _, permissionsItem := range model.Permissions {
			permissionsItemMap, err := DataSourceIbmBackupRecoveriesTenantToMap(&permissionsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			permissions = append(permissions, permissionsItemMap)
		}
		modelMap["permissions"] = permissions
	}
	if model.CreationInfo != nil {
		creationInfoMap, err := DataSourceIbmBackupRecoveriesCreationInfoToMap(model.CreationInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["creation_info"] = []map[string]interface{}{creationInfoMap}
	}
	if model.CanTearDown != nil {
		modelMap["can_tear_down"] = *model.CanTearDown
	}
	if model.TearDownStatus != nil {
		modelMap["tear_down_status"] = *model.TearDownStatus
	}
	if model.TearDownMessage != nil {
		modelMap["tear_down_message"] = *model.TearDownMessage
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.IsParentRecovery != nil {
		modelMap["is_parent_recovery"] = *model.IsParentRecovery
	}
	if model.ParentRecoveryID != nil {
		modelMap["parent_recovery_id"] = *model.ParentRecoveryID
	}
	if model.RetrieveArchiveTasks != nil {
		retrieveArchiveTasks := []map[string]interface{}{}
		for _, retrieveArchiveTasksItem := range model.RetrieveArchiveTasks {
			retrieveArchiveTasksItemMap, err := DataSourceIbmBackupRecoveriesRetrieveArchiveTaskToMap(&retrieveArchiveTasksItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			retrieveArchiveTasks = append(retrieveArchiveTasks, retrieveArchiveTasksItemMap)
		}
		modelMap["retrieve_archive_tasks"] = retrieveArchiveTasks
	}
	if model.IsMultiStageRestore != nil {
		modelMap["is_multi_stage_restore"] = *model.IsMultiStageRestore
	}
	if model.Db2Params != nil {
		db2ParamsMap, err := DataSourceIbmBackupRecoveriesDB2ParamsToMap(model.Db2Params)
		if err != nil {
			return modelMap, err
		}
		modelMap["db2_params"] = []map[string]interface{}{db2ParamsMap}
	}
	if model.OracleParams != nil {
		oracleParamsMap, err := DataSourceIbmBackupRecoveriesRecoverOracleParamsToMap(model.OracleParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["oracle_params"] = []map[string]interface{}{oracleParamsMap}
	}
	if model.SapHanaParams != nil {
		sapHanaParamsMap, err := DataSourceIbmBackupRecoveriesSapHanaParamsToMap(model.SapHanaParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["sap_hana_params"] = []map[string]interface{}{sapHanaParamsMap}
	}
	if model.PhysicalParams != nil {
		physicalParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalParamsToMap(model.PhysicalParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["physical_params"] = []map[string]interface{}{physicalParamsMap}
	}
	if model.KubernetesParams != nil {
		kubernetesParamsMap, err := DataSourceIbmBackupRecoveriesRecoveryKubernetesParamsToMap(model.KubernetesParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["kubernetes_params"] = []map[string]interface{}{kubernetesParamsMap}
	}
	if model.MssqlParams != nil {
		mssqlParamsMap, err := DataSourceIbmBackupRecoveriesRecoverSqlParamsToMap(model.MssqlParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["mssql_params"] = []map[string]interface{}{mssqlParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesTenantToMap(model *backuprecoveryv1.Tenant) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.CreatedAtTimeMsecs != nil && *(model.CreatedAtTimeMsecs) != 0 {
		modelMap["created_at_time_msecs"] = flex.IntValue(model.CreatedAtTimeMsecs)
	}
	if model.DeletedAtTimeMsecs != nil && *(model.DeletedAtTimeMsecs) != 0 {
		modelMap["deleted_at_time_msecs"] = flex.IntValue(model.DeletedAtTimeMsecs)
	}
	if model.Description != nil {
		modelMap["description"] = *model.Description
	}
	if model.ExternalVendorMetadata != nil {
		externalVendorMetadataMap, err := DataSourceIbmBackupRecoveriesExternalVendorTenantMetadataToMap(model.ExternalVendorMetadata)
		if err != nil {
			return modelMap, err
		}
		modelMap["external_vendor_metadata"] = []map[string]interface{}{externalVendorMetadataMap}
	}
	if model.ID != nil {
		modelMap["id"] = *model.ID
	}
	if model.IsManagedOnHelios != nil {
		modelMap["is_managed_on_helios"] = *model.IsManagedOnHelios
	}
	if model.LastUpdatedAtTimeMsecs != nil && *(model.LastUpdatedAtTimeMsecs) != 0 {
		modelMap["last_updated_at_time_msecs"] = flex.IntValue(model.LastUpdatedAtTimeMsecs)
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.Network != nil {
		networkMap, err := DataSourceIbmBackupRecoveriesTenantNetworkToMap(model.Network)
		if err != nil {
			return modelMap, err
		}
		modelMap["network"] = []map[string]interface{}{networkMap}
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesExternalVendorTenantMetadataToMap(model *backuprecoveryv1.ExternalVendorTenantMetadata) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.IbmTenantMetadataParams != nil {
		ibmTenantMetadataParamsMap, err := DataSourceIbmBackupRecoveriesIbmTenantMetadataParamsToMap(model.IbmTenantMetadataParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["ibm_tenant_metadata_params"] = []map[string]interface{}{ibmTenantMetadataParamsMap}
	}
	modelMap["type"] = *model.Type
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesIbmTenantMetadataParamsToMap(model *backuprecoveryv1.IbmTenantMetadataParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.AccountID != nil {
		modelMap["account_id"] = *model.AccountID
	}
	if model.Crn != nil {
		modelMap["crn"] = *model.Crn
	}
	if model.CustomProperties != nil {
		customProperties := []map[string]interface{}{}
		for _, customPropertiesItem := range model.CustomProperties {
			customPropertiesItemMap, err := DataSourceIbmBackupRecoveriesExternalVendorCustomPropertiesToMap(&customPropertiesItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			customProperties = append(customProperties, customPropertiesItemMap)
		}
		modelMap["custom_properties"] = customProperties
	}
	if model.LivenessMode != nil {
		modelMap["liveness_mode"] = *model.LivenessMode
	}
	if model.MetricsConfig != nil {
		metricsConfigMap, err := DataSourceIbmBackupRecoveriesIbmTenantMetricsConfigToMap(model.MetricsConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["metrics_config"] = []map[string]interface{}{metricsConfigMap}
	}
	if model.OwnershipMode != nil {
		modelMap["ownership_mode"] = *model.OwnershipMode
	}
	if model.PlanID != nil {
		modelMap["plan_id"] = *model.PlanID
	}
	if model.ResourceGroupID != nil {
		modelMap["resource_group_id"] = *model.ResourceGroupID
	}
	if model.ResourceInstanceID != nil {
		modelMap["resource_instance_id"] = *model.ResourceInstanceID
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesExternalVendorCustomPropertiesToMap(model *backuprecoveryv1.ExternalVendorCustomProperties) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Key != nil {
		modelMap["key"] = *model.Key
	}
	if model.Value != nil {
		modelMap["value"] = *model.Value
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesIbmTenantMetricsConfigToMap(model *backuprecoveryv1.IbmTenantMetricsConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.CosResourceConfig != nil {
		cosResourceConfigMap, err := DataSourceIbmBackupRecoveriesIbmTenantCOSResourceConfigToMap(model.CosResourceConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["cos_resource_config"] = []map[string]interface{}{cosResourceConfigMap}
	}
	if model.IamMetricsConfig != nil {
		iamMetricsConfigMap, err := DataSourceIbmBackupRecoveriesIbmTenantIAMMetricsConfigToMap(model.IamMetricsConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["iam_metrics_config"] = []map[string]interface{}{iamMetricsConfigMap}
	}
	if model.MeteringConfig != nil {
		meteringConfigMap, err := DataSourceIbmBackupRecoveriesIbmTenantMeteringConfigToMap(model.MeteringConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["metering_config"] = []map[string]interface{}{meteringConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesIbmTenantCOSResourceConfigToMap(model *backuprecoveryv1.IbmTenantCOSResourceConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ResourceURL != nil {
		modelMap["resource_url"] = *model.ResourceURL
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesIbmTenantIAMMetricsConfigToMap(model *backuprecoveryv1.IbmTenantIAMMetricsConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.IAMURL != nil {
		modelMap["iam_url"] = *model.IAMURL
	}
	if model.BillingApiKeySecretID != nil {
		modelMap["billing_api_key_secret_id"] = *model.BillingApiKeySecretID
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesIbmTenantMeteringConfigToMap(model *backuprecoveryv1.IbmTenantMeteringConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.PartIds != nil {
		modelMap["part_ids"] = model.PartIds
	}
	if model.SubmissionIntervalInSecs != nil {
		modelMap["submission_interval_in_secs"] = flex.IntValue(model.SubmissionIntervalInSecs)
	}
	if model.URL != nil {
		modelMap["url"] = *model.URL
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesTenantNetworkToMap(model *backuprecoveryv1.TenantNetwork) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["connector_enabled"] = *model.ConnectorEnabled
	if model.ClusterHostname != nil {
		modelMap["cluster_hostname"] = *model.ClusterHostname
	}
	if model.ClusterIps != nil {
		modelMap["cluster_ips"] = model.ClusterIps
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCreationInfoToMap(model *backuprecoveryv1.CreationInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.UserName != nil {
		modelMap["user_name"] = *model.UserName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRetrieveArchiveTaskToMap(model *backuprecoveryv1.RetrieveArchiveTask) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.TaskUid != nil {
		modelMap["task_uid"] = *model.TaskUid
	}
	if model.UptierExpiryTimes != nil {
		modelMap["uptier_expiry_times"] = model.UptierExpiryTimes
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesDB2ParamsToMap(model *backuprecoveryv1.DB2Params) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	recoverDB2ParamsMap, err := DataSourceIbmBackupRecoveriesRecoverDB2ParamsToMap(model.RecoverDB2Params)
	if err != nil {
		return modelMap, err
	}
	modelMap["recover_db2_params"] = []map[string]interface{}{recoverDB2ParamsMap}
	modelMap["recovery_action"] = *model.RecoveryAction
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverDB2ParamsToMap(model *backuprecoveryv1.RecoverDB2Params) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Concurrency != nil {
		modelMap["concurrency"] = flex.IntValue(model.Concurrency)
	}
	if model.Mounts != nil {
		modelMap["mounts"] = flex.IntValue(model.Mounts)
	}
	modelMap["recover_to_new_source"] = *model.RecoverToNewSource
	if model.RecoveryJobArguments != nil {
		recoveryJobArguments := []map[string]interface{}{}
		for _, recoveryJobArgumentsItem := range model.RecoveryJobArguments {
			recoveryJobArgumentsItemMap, err := DataSourceIbmBackupRecoveriesKeyValuePairToMap(&recoveryJobArgumentsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			recoveryJobArguments = append(recoveryJobArguments, recoveryJobArgumentsItemMap)
		}
		modelMap["recovery_job_arguments"] = recoveryJobArguments
	}
	if model.RecoveryTargetConfig != nil {
		recoveryTargetConfigMap, err := DataSourceIbmBackupRecoveriesRecoverDB2TargetConfigToMap(model.RecoveryTargetConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["recovery_target_config"] = []map[string]interface{}{recoveryTargetConfigMap}
	}
	if model.RollforwardDatabase != nil {
		modelMap["rollforward_database"] = *model.RollforwardDatabase
	}
	snapshots := []map[string]interface{}{}
	for _, snapshotsItem := range model.Snapshots {
		snapshotsItemMap, err := DataSourceIbmBackupRecoveriesRecoverUdaSnapshotParamsToMap(&snapshotsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		snapshots = append(snapshots, snapshotsItemMap)
	}
	modelMap["snapshots"] = snapshots
	if model.Warnings != nil {
		modelMap["warnings"] = model.Warnings
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKeyValuePairToMap(model *backuprecoveryv1.KeyValuePair) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["key"] = *model.Key
	modelMap["value"] = *model.Value
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverDB2TargetConfigToMap(model *backuprecoveryv1.RecoverDB2TargetConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	sourceMap, err := DataSourceIbmBackupRecoveriesRecoveryObjectIdentifierToMap(model.Source)
	if err != nil {
		return modelMap, err
	}
	modelMap["source"] = []map[string]interface{}{sourceMap}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoveryObjectIdentifierToMap(model *backuprecoveryv1.RecoveryObjectIdentifier) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverUdaSnapshotParamsToMap(model *backuprecoveryv1.RecoverUdaSnapshotParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["snapshot_id"] = *model.SnapshotID
	if model.PointInTimeUsecs != nil {
		modelMap["point_in_time_usecs"] = flex.IntValue(model.PointInTimeUsecs)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	if model.ProtectionGroupName != nil {
		modelMap["protection_group_name"] = *model.ProtectionGroupName
	}
	if model.SnapshotCreationTimeUsecs != nil && *(model.SnapshotCreationTimeUsecs) != 0 {
		modelMap["snapshot_creation_time_usecs"] = flex.IntValue(model.SnapshotCreationTimeUsecs)
	}
	if model.ObjectInfo != nil {
		objectInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsObjectInfoToMap(model.ObjectInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["object_info"] = []map[string]interface{}{objectInfoMap}
	}
	if model.SnapshotTargetType != nil {
		modelMap["snapshot_target_type"] = *model.SnapshotTargetType
	}
	if model.ArchivalTargetInfo != nil {
		archivalTargetInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsArchivalTargetInfoToMap(model.ArchivalTargetInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["archival_target_info"] = []map[string]interface{}{archivalTargetInfoMap}
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.RecoverFromStandby != nil {
		modelMap["recover_from_standby"] = *model.RecoverFromStandby
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.BytesRestored != nil {
		modelMap["bytes_restored"] = flex.IntValue(model.BytesRestored)
	}
	if model.Objects != nil {
		objects := []map[string]interface{}{}
		for _, objectsItem := range model.Objects {
			objectsItemMap, err := DataSourceIbmBackupRecoveriesRecoverUdaObjectParamsToMap(&objectsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			objects = append(objects, objectsItemMap)
		}
		modelMap["objects"] = objects
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsObjectInfoToMap(model *backuprecoveryv1.CommonRecoverObjectSnapshotParamsObjectInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.SourceID != nil {
		modelMap["source_id"] = flex.IntValue(model.SourceID)
	}
	if model.SourceName != nil {
		modelMap["source_name"] = *model.SourceName
	}
	if model.Environment != nil {
		modelMap["environment"] = *model.Environment
	}
	if model.ObjectHash != nil {
		modelMap["object_hash"] = *model.ObjectHash
	}
	if model.ObjectType != nil {
		modelMap["object_type"] = *model.ObjectType
	}
	if model.LogicalSizeBytes != nil {
		modelMap["logical_size_bytes"] = flex.IntValue(model.LogicalSizeBytes)
	}
	if model.UUID != nil {
		modelMap["uuid"] = *model.UUID
	}
	if model.GlobalID != nil {
		modelMap["global_id"] = *model.GlobalID
	}
	if model.ProtectionType != nil {
		modelMap["protection_type"] = *model.ProtectionType
	}
	if model.SharepointSiteSummary != nil {
		sharepointSiteSummaryMap, err := DataSourceIbmBackupRecoveriesSharepointObjectParamsToMap(model.SharepointSiteSummary)
		if err != nil {
			return modelMap, err
		}
		modelMap["sharepoint_site_summary"] = []map[string]interface{}{sharepointSiteSummaryMap}
	}
	if model.OsType != nil {
		modelMap["os_type"] = *model.OsType
	}
	if model.ChildObjects != nil {
		childObjects := []map[string]interface{}{}
		for _, childObjectsItem := range model.ChildObjects {
			childObjectsItemMap, err := DataSourceIbmBackupRecoveriesObjectSummaryToMap(&childObjectsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			childObjects = append(childObjects, childObjectsItemMap)
		}
		modelMap["child_objects"] = childObjects
	}
	if model.VCenterSummary != nil {
		vCenterSummaryMap, err := DataSourceIbmBackupRecoveriesObjectTypeVCenterParamsToMap(model.VCenterSummary)
		if err != nil {
			return modelMap, err
		}
		modelMap["v_center_summary"] = []map[string]interface{}{vCenterSummaryMap}
	}
	if model.WindowsClusterSummary != nil {
		windowsClusterSummaryMap, err := DataSourceIbmBackupRecoveriesObjectTypeWindowsClusterParamsToMap(model.WindowsClusterSummary)
		if err != nil {
			return modelMap, err
		}
		modelMap["windows_cluster_summary"] = []map[string]interface{}{windowsClusterSummaryMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesSharepointObjectParamsToMap(model *backuprecoveryv1.SharepointObjectParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.SiteWebURL != nil {
		modelMap["site_web_url"] = *model.SiteWebURL
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesObjectSummaryToMap(model *backuprecoveryv1.ObjectSummary) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.SourceID != nil {
		modelMap["source_id"] = flex.IntValue(model.SourceID)
	}
	if model.SourceName != nil {
		modelMap["source_name"] = *model.SourceName
	}
	if model.Environment != nil {
		modelMap["environment"] = *model.Environment
	}
	if model.ObjectHash != nil {
		modelMap["object_hash"] = *model.ObjectHash
	}
	if model.ObjectType != nil {
		modelMap["object_type"] = *model.ObjectType
	}
	if model.LogicalSizeBytes != nil {
		modelMap["logical_size_bytes"] = flex.IntValue(model.LogicalSizeBytes)
	}
	if model.UUID != nil {
		modelMap["uuid"] = *model.UUID
	}
	if model.GlobalID != nil {
		modelMap["global_id"] = *model.GlobalID
	}
	if model.ProtectionType != nil {
		modelMap["protection_type"] = *model.ProtectionType
	}
	if model.SharepointSiteSummary != nil {
		sharepointSiteSummaryMap, err := DataSourceIbmBackupRecoveriesSharepointObjectParamsToMap(model.SharepointSiteSummary)
		if err != nil {
			return modelMap, err
		}
		modelMap["sharepoint_site_summary"] = []map[string]interface{}{sharepointSiteSummaryMap}
	}
	if model.OsType != nil {
		modelMap["os_type"] = *model.OsType
	}
	if model.ChildObjects != nil {
		childObjects := []map[string]interface{}{}
		for _, childObjectsItem := range model.ChildObjects {
			childObjectsItemMap, err := DataSourceIbmBackupRecoveriesObjectSummaryToMap(&childObjectsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			childObjects = append(childObjects, childObjectsItemMap)
		}
		modelMap["child_objects"] = childObjects
	}
	if model.VCenterSummary != nil {
		vCenterSummaryMap, err := DataSourceIbmBackupRecoveriesObjectTypeVCenterParamsToMap(model.VCenterSummary)
		if err != nil {
			return modelMap, err
		}
		modelMap["v_center_summary"] = []map[string]interface{}{vCenterSummaryMap}
	}
	if model.WindowsClusterSummary != nil {
		windowsClusterSummaryMap, err := DataSourceIbmBackupRecoveriesObjectTypeWindowsClusterParamsToMap(model.WindowsClusterSummary)
		if err != nil {
			return modelMap, err
		}
		modelMap["windows_cluster_summary"] = []map[string]interface{}{windowsClusterSummaryMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesObjectTypeVCenterParamsToMap(model *backuprecoveryv1.ObjectTypeVCenterParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.IsCloudEnv != nil {
		modelMap["is_cloud_env"] = *model.IsCloudEnv
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesObjectTypeWindowsClusterParamsToMap(model *backuprecoveryv1.ObjectTypeWindowsClusterParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ClusterSourceType != nil {
		modelMap["cluster_source_type"] = *model.ClusterSourceType
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsArchivalTargetInfoToMap(model *backuprecoveryv1.CommonRecoverObjectSnapshotParamsArchivalTargetInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.TargetID != nil {
		modelMap["target_id"] = flex.IntValue(model.TargetID)
	}
	if model.ArchivalTaskID != nil {
		modelMap["archival_task_id"] = *model.ArchivalTaskID
	}
	if model.TargetName != nil {
		modelMap["target_name"] = *model.TargetName
	}
	if model.TargetType != nil {
		modelMap["target_type"] = *model.TargetType
	}
	if model.UsageType != nil {
		modelMap["usage_type"] = *model.UsageType
	}
	if model.OwnershipContext != nil {
		modelMap["ownership_context"] = *model.OwnershipContext
	}
	if model.TierSettings != nil {
		tierSettingsMap, err := DataSourceIbmBackupRecoveriesArchivalTargetTierInfoToMap(model.TierSettings)
		if err != nil {
			return modelMap, err
		}
		modelMap["tier_settings"] = []map[string]interface{}{tierSettingsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesArchivalTargetTierInfoToMap(model *backuprecoveryv1.ArchivalTargetTierInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.AwsTiering != nil {
		awsTieringMap, err := DataSourceIbmBackupRecoveriesAWSTiersToMap(model.AwsTiering)
		if err != nil {
			return modelMap, err
		}
		modelMap["aws_tiering"] = []map[string]interface{}{awsTieringMap}
	}
	if model.AzureTiering != nil {
		azureTieringMap, err := DataSourceIbmBackupRecoveriesAzureTiersToMap(model.AzureTiering)
		if err != nil {
			return modelMap, err
		}
		modelMap["azure_tiering"] = []map[string]interface{}{azureTieringMap}
	}
	if model.CloudPlatform != nil {
		modelMap["cloud_platform"] = *model.CloudPlatform
	}
	if model.GoogleTiering != nil {
		googleTieringMap, err := DataSourceIbmBackupRecoveriesGoogleTiersToMap(model.GoogleTiering)
		if err != nil {
			return modelMap, err
		}
		modelMap["google_tiering"] = []map[string]interface{}{googleTieringMap}
	}
	if model.OracleTiering != nil {
		oracleTieringMap, err := DataSourceIbmBackupRecoveriesOracleTiersToMap(model.OracleTiering)
		if err != nil {
			return modelMap, err
		}
		modelMap["oracle_tiering"] = []map[string]interface{}{oracleTieringMap}
	}
	if model.CurrentTierType != nil {
		modelMap["current_tier_type"] = *model.CurrentTierType
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesAWSTiersToMap(model *backuprecoveryv1.AWSTiers) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	tiers := []map[string]interface{}{}
	for _, tiersItem := range model.Tiers {
		tiersItemMap, err := DataSourceIbmBackupRecoveriesAWSTierToMap(&tiersItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		tiers = append(tiers, tiersItemMap)
	}
	modelMap["tiers"] = tiers
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesAWSTierToMap(model *backuprecoveryv1.AWSTier) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.MoveAfterUnit != nil {
		modelMap["move_after_unit"] = *model.MoveAfterUnit
	}
	if model.MoveAfter != nil {
		modelMap["move_after"] = flex.IntValue(model.MoveAfter)
	}
	modelMap["tier_type"] = *model.TierType
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesAzureTiersToMap(model *backuprecoveryv1.AzureTiers) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Tiers != nil {
		tiers := []map[string]interface{}{}
		for _, tiersItem := range model.Tiers {
			tiersItemMap, err := DataSourceIbmBackupRecoveriesAzureTierToMap(&tiersItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			tiers = append(tiers, tiersItemMap)
		}
		modelMap["tiers"] = tiers
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesAzureTierToMap(model *backuprecoveryv1.AzureTier) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.MoveAfterUnit != nil {
		modelMap["move_after_unit"] = *model.MoveAfterUnit
	}
	if model.MoveAfter != nil {
		modelMap["move_after"] = flex.IntValue(model.MoveAfter)
	}
	modelMap["tier_type"] = *model.TierType
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesGoogleTiersToMap(model *backuprecoveryv1.GoogleTiers) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	tiers := []map[string]interface{}{}
	for _, tiersItem := range model.Tiers {
		tiersItemMap, err := DataSourceIbmBackupRecoveriesGoogleTierToMap(&tiersItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		tiers = append(tiers, tiersItemMap)
	}
	modelMap["tiers"] = tiers
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesGoogleTierToMap(model *backuprecoveryv1.GoogleTier) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.MoveAfterUnit != nil {
		modelMap["move_after_unit"] = *model.MoveAfterUnit
	}
	if model.MoveAfter != nil {
		modelMap["move_after"] = flex.IntValue(model.MoveAfter)
	}
	modelMap["tier_type"] = *model.TierType
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleTiersToMap(model *backuprecoveryv1.OracleTiers) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	tiers := []map[string]interface{}{}
	for _, tiersItem := range model.Tiers {
		tiersItemMap, err := DataSourceIbmBackupRecoveriesOracleTierToMap(&tiersItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		tiers = append(tiers, tiersItemMap)
	}
	modelMap["tiers"] = tiers
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleTierToMap(model *backuprecoveryv1.OracleTier) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.MoveAfterUnit != nil {
		modelMap["move_after_unit"] = *model.MoveAfterUnit
	}
	if model.MoveAfter != nil {
		modelMap["move_after"] = flex.IntValue(model.MoveAfter)
	}
	modelMap["tier_type"] = *model.TierType
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverUdaObjectParamsToMap(model *backuprecoveryv1.RecoverUdaObjectParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ObjectID != nil {
		modelMap["object_id"] = flex.IntValue(model.ObjectID)
	}
	if model.ObjectName != nil {
		modelMap["object_name"] = *model.ObjectName
	}
	if model.Overwrite != nil {
		modelMap["overwrite"] = *model.Overwrite
	}
	if model.RenameTo != nil {
		modelMap["rename_to"] = *model.RenameTo
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleParamsToMap(model *backuprecoveryv1.RecoverOracleParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	objects := []map[string]interface{}{}
	for _, objectsItem := range model.Objects {
		objectsItemMap, err := DataSourceIbmBackupRecoveriesRecoverOracleDbSnapshotParamsToMap(&objectsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		objects = append(objects, objectsItemMap)
	}
	modelMap["objects"] = objects
	if model.RecoverAppParams != nil {
		recoverAppParamsMap, err := DataSourceIbmBackupRecoveriesRecoverOracleAppParamsToMap(model.RecoverAppParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_app_params"] = []map[string]interface{}{recoverAppParamsMap}
	}
	modelMap["recovery_action"] = *model.RecoveryAction
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleDbSnapshotParamsToMap(model *backuprecoveryv1.RecoverOracleDbSnapshotParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["snapshot_id"] = *model.SnapshotID
	if model.PointInTimeUsecs != nil {
		modelMap["point_in_time_usecs"] = flex.IntValue(model.PointInTimeUsecs)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	if model.ProtectionGroupName != nil {
		modelMap["protection_group_name"] = *model.ProtectionGroupName
	}
	if model.SnapshotCreationTimeUsecs != nil {
		modelMap["snapshot_creation_time_usecs"] = flex.IntValue(model.SnapshotCreationTimeUsecs)
	}
	if model.ObjectInfo != nil {
		objectInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsObjectInfoToMap(model.ObjectInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["object_info"] = []map[string]interface{}{objectInfoMap}
	}
	if model.SnapshotTargetType != nil {
		modelMap["snapshot_target_type"] = *model.SnapshotTargetType
	}
	if model.ArchivalTargetInfo != nil {
		archivalTargetInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsArchivalTargetInfoToMap(model.ArchivalTargetInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["archival_target_info"] = []map[string]interface{}{archivalTargetInfoMap}
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.RecoverFromStandby != nil {
		modelMap["recover_from_standby"] = *model.RecoverFromStandby
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.BytesRestored != nil {
		modelMap["bytes_restored"] = flex.IntValue(model.BytesRestored)
	}
	if model.InstantRecoveryInfo != nil {
		instantRecoveryInfoMap, err := DataSourceIbmBackupRecoveriesRecoverOracleDbSnapshotParamsInstantRecoveryInfoToMap(model.InstantRecoveryInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["instant_recovery_info"] = []map[string]interface{}{instantRecoveryInfoMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleDbSnapshotParamsInstantRecoveryInfoToMap(model *backuprecoveryv1.RecoverOracleDbSnapshotParamsInstantRecoveryInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleAppParamsToMap(model *backuprecoveryv1.RecoverOracleAppParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.OracleTargetParams != nil {
		oracleTargetParamsMap, err := DataSourceIbmBackupRecoveriesCommonRecoverOracleAppTargetParamsToMap(model.OracleTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["oracle_target_params"] = []map[string]interface{}{oracleTargetParamsMap}
	}
	modelMap["target_environment"] = *model.TargetEnvironment
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesRecoveryVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCommonRecoverOracleAppTargetParamsToMap(model *backuprecoveryv1.CommonRecoverOracleAppTargetParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.NewSourceConfig != nil {
		newSourceConfigMap, err := DataSourceIbmBackupRecoveriesRecoverOracleAppNewSourceConfigToMap(model.NewSourceConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["new_source_config"] = []map[string]interface{}{newSourceConfigMap}
	}
	if model.OriginalSourceConfig != nil {
		originalSourceConfigMap, err := DataSourceIbmBackupRecoveriesCommonOracleAppSourceConfigToMap(model.OriginalSourceConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["original_source_config"] = []map[string]interface{}{originalSourceConfigMap}
	}
	modelMap["recover_to_new_source"] = *model.RecoverToNewSource
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleAppNewSourceConfigToMap(model *backuprecoveryv1.RecoverOracleAppNewSourceConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	hostMap, err := DataSourceIbmBackupRecoveriesRecoveryObjectIdentifierToMap(model.Host)
	if err != nil {
		return modelMap, err
	}
	modelMap["host"] = []map[string]interface{}{hostMap}
	if model.RecoverDatabaseParams != nil {
		recoverDatabaseParamsMap, err := DataSourceIbmBackupRecoveriesCommonOracleAppSourceConfigToMap(model.RecoverDatabaseParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_database_params"] = []map[string]interface{}{recoverDatabaseParamsMap}
	}
	if model.RecoverViewParams != nil {
		recoverViewParamsMap, err := DataSourceIbmBackupRecoveriesCommonOracleAppSourceConfigToMap(model.RecoverViewParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_view_params"] = []map[string]interface{}{recoverViewParamsMap}
	}
	if model.RecoveryTarget != nil {
		modelMap["recovery_target"] = *model.RecoveryTarget
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCommonOracleAppSourceConfigToMap(model *backuprecoveryv1.CommonOracleAppSourceConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.DbChannels != nil {
		dbChannels := []map[string]interface{}{}
		for _, dbChannelsItem := range model.DbChannels {
			dbChannelsItemMap, err := DataSourceIbmBackupRecoveriesOracleDbChannelToMap(&dbChannelsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			dbChannels = append(dbChannels, dbChannelsItemMap)
		}
		modelMap["db_channels"] = dbChannels
	}
	if model.GranularRestoreInfo != nil {
		granularRestoreInfoMap, err := DataSourceIbmBackupRecoveriesRecoverOracleGranularRestoreInfoToMap(model.GranularRestoreInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["granular_restore_info"] = []map[string]interface{}{granularRestoreInfoMap}
	}
	if model.NfsProtocol != nil {
		modelMap["nfs_protocol"] = *model.NfsProtocol
	}
	if model.OracleArchiveLogInfo != nil {
		oracleArchiveLogInfoMap, err := DataSourceIbmBackupRecoveriesOracleArchiveLogInfoToMap(model.OracleArchiveLogInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["oracle_archive_log_info"] = []map[string]interface{}{oracleArchiveLogInfoMap}
	}
	if model.OracleRecoveryValidationInfo != nil {
		oracleRecoveryValidationInfoMap, err := DataSourceIbmBackupRecoveriesOracleRecoveryValidationInfoToMap(model.OracleRecoveryValidationInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["oracle_recovery_validation_info"] = []map[string]interface{}{oracleRecoveryValidationInfoMap}
	}
	if model.RecoveryMode != nil {
		modelMap["recovery_mode"] = *model.RecoveryMode
	}
	if model.RestoreSpfileOrPfileInfo != nil {
		restoreSpfileOrPfileInfoMap, err := DataSourceIbmBackupRecoveriesRestoreSpfileOrPfileInfoToMap(model.RestoreSpfileOrPfileInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["restore_spfile_or_pfile_info"] = []map[string]interface{}{restoreSpfileOrPfileInfoMap}
	}
	if model.RestoreTimeUsecs != nil {
		modelMap["restore_time_usecs"] = flex.IntValue(model.RestoreTimeUsecs)
	}
	if model.ShellEvironmentVars != nil {
		shellEvironmentVars := []map[string]interface{}{}
		for _, shellEvironmentVarsItem := range model.ShellEvironmentVars {
			shellEvironmentVarsItemMap, err := DataSourceIbmBackupRecoveriesShellKeyValuePairToMap(&shellEvironmentVarsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			shellEvironmentVars = append(shellEvironmentVars, shellEvironmentVarsItemMap)
		}
		modelMap["shell_evironment_vars"] = shellEvironmentVars
	}
	if model.UseScnForRestore != nil {
		modelMap["use_scn_for_restore"] = *model.UseScnForRestore
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleDbChannelToMap(model *backuprecoveryv1.OracleDbChannel) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ArchiveLogRetentionDays != nil {
		modelMap["archive_log_retention_days"] = flex.IntValue(model.ArchiveLogRetentionDays)
	}
	if model.ArchiveLogRetentionHours != nil {
		modelMap["archive_log_retention_hours"] = flex.IntValue(model.ArchiveLogRetentionHours)
	}
	if model.Credentials != nil {
		credentialsMap, err := DataSourceIbmBackupRecoveriesCredentialsToMap(model.Credentials)
		if err != nil {
			return modelMap, err
		}
		modelMap["credentials"] = []map[string]interface{}{credentialsMap}
	}
	if model.DatabaseNodeList != nil {
		databaseNodeList := []map[string]interface{}{}
		for _, databaseNodeListItem := range model.DatabaseNodeList {
			databaseNodeListItemMap, err := DataSourceIbmBackupRecoveriesOracleDatabaseHostToMap(&databaseNodeListItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			databaseNodeList = append(databaseNodeList, databaseNodeListItemMap)
		}
		modelMap["database_node_list"] = databaseNodeList
	}
	if model.DatabaseUniqueName != nil {
		modelMap["database_unique_name"] = *model.DatabaseUniqueName
	}
	if model.DatabaseUUID != nil {
		modelMap["database_uuid"] = *model.DatabaseUUID
	}
	if model.DefaultChannelCount != nil {
		modelMap["default_channel_count"] = flex.IntValue(model.DefaultChannelCount)
	}
	if model.DgRoleBasedBackup != nil {
		dgRoleBasedBackupMap, err := DataSourceIbmBackupRecoveriesDgRoleBasedBackupToMap(model.DgRoleBasedBackup)
		if err != nil {
			return modelMap, err
		}
		modelMap["dg_role_based_backup"] = []map[string]interface{}{dgRoleBasedBackupMap}
	}
	if model.EnableDgPrimaryBackup != nil {
		modelMap["enable_dg_primary_backup"] = *model.EnableDgPrimaryBackup
	}
	if model.MaxHostCount != nil {
		modelMap["max_host_count"] = flex.IntValue(model.MaxHostCount)
	}
	if model.RmanBackupType != nil {
		modelMap["rman_backup_type"] = *model.RmanBackupType
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCredentialsToMap(model *backuprecoveryv1.Credentials) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["username"] = *model.Username
	modelMap["password"] = *model.Password
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleDatabaseHostToMap(model *backuprecoveryv1.OracleDatabaseHost) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ChannelCount != nil {
		modelMap["channel_count"] = flex.IntValue(model.ChannelCount)
	}
	if model.HostID != nil {
		modelMap["host_id"] = *model.HostID
	}
	if model.Port != nil {
		modelMap["port"] = flex.IntValue(model.Port)
	}
	if model.SbtHostParams != nil {
		sbtHostParamsMap, err := DataSourceIbmBackupRecoveriesOracleSbtHostParamsToMap(model.SbtHostParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["sbt_host_params"] = []map[string]interface{}{sbtHostParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleSbtHostParamsToMap(model *backuprecoveryv1.OracleSbtHostParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.SbtLibraryPath != nil {
		modelMap["sbt_library_path"] = *model.SbtLibraryPath
	}
	if model.ViewFsPath != nil {
		modelMap["view_fs_path"] = *model.ViewFsPath
	}
	if model.VipList != nil {
		modelMap["vip_list"] = model.VipList
	}
	if model.VlanInfoList != nil {
		vlanInfoList := []map[string]interface{}{}
		for _, vlanInfoListItem := range model.VlanInfoList {
			vlanInfoListItemMap, err := DataSourceIbmBackupRecoveriesOracleVlanInfoToMap(&vlanInfoListItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			vlanInfoList = append(vlanInfoList, vlanInfoListItemMap)
		}
		modelMap["vlan_info_list"] = vlanInfoList
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleVlanInfoToMap(model *backuprecoveryv1.OracleVlanInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Gateway != nil {
		modelMap["gateway"] = *model.Gateway
	}
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.IpList != nil {
		modelMap["ip_list"] = model.IpList
	}
	if model.SubnetIp != nil {
		modelMap["subnet_ip"] = *model.SubnetIp
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesDgRoleBasedBackupToMap(model *backuprecoveryv1.DgRoleBasedBackup) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.AllowBackupArchivelogOnAnyRole != nil {
		modelMap["allow_backup_archivelog_on_any_role"] = *model.AllowBackupArchivelogOnAnyRole
	}
	if model.BackupOnDgRole != nil {
		modelMap["backup_on_dg_role"] = *model.BackupOnDgRole
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleGranularRestoreInfoToMap(model *backuprecoveryv1.RecoverOracleGranularRestoreInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.GranularityType != nil {
		modelMap["granularity_type"] = *model.GranularityType
	}
	if model.PdbRestoreParams != nil {
		pdbRestoreParamsMap, err := DataSourceIbmBackupRecoveriesRecoverOracleGranularRestoreInfoPdbRestoreParamsToMap(model.PdbRestoreParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["pdb_restore_params"] = []map[string]interface{}{pdbRestoreParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverOracleGranularRestoreInfoPdbRestoreParamsToMap(model *backuprecoveryv1.RecoverOracleGranularRestoreInfoPdbRestoreParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.DropDuplicatePDB != nil {
		modelMap["drop_duplicate_pdb"] = *model.DropDuplicatePDB
	}
	if model.IncludeInRestore != nil {
		modelMap["include_in_restore"] = *model.IncludeInRestore
	}
	if model.PdbObjects != nil {
		pdbObjects := []map[string]interface{}{}
		for _, pdbObjectsItem := range model.PdbObjects {
			pdbObjectsItemMap, err := DataSourceIbmBackupRecoveriesOraclePdbObjectInfoToMap(&pdbObjectsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			pdbObjects = append(pdbObjects, pdbObjectsItemMap)
		}
		modelMap["pdb_objects"] = pdbObjects
	}
	if model.RenamePdbMap != nil {
		renamePdbMap := []map[string]interface{}{}
		for _, renamePdbMapItem := range model.RenamePdbMap {
			renamePdbMapItemMap, err := DataSourceIbmBackupRecoveriesKeyValuePairToMap(&renamePdbMapItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			renamePdbMap = append(renamePdbMap, renamePdbMapItemMap)
		}
		modelMap["rename_pdb_map"] = renamePdbMap
	}
	if model.RestoreToExistingCdb != nil {
		modelMap["restore_to_existing_cdb"] = *model.RestoreToExistingCdb
	}
	if model.SourceCdbKeystorePassword != nil {
		modelMap["source_cdb_keystore_password"] = *model.SourceCdbKeystorePassword
	}
	if model.TargetCdbKeystorePassword != nil {
		modelMap["target_cdb_keystore_password"] = *model.TargetCdbKeystorePassword
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOraclePdbObjectInfoToMap(model *backuprecoveryv1.OraclePdbObjectInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["db_id"] = *model.DbID
	modelMap["db_name"] = *model.DbName
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleArchiveLogInfoToMap(model *backuprecoveryv1.OracleArchiveLogInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ArchiveLogRestoreDest != nil {
		modelMap["archive_log_restore_dest"] = *model.ArchiveLogRestoreDest
	}
	if model.RangeInfoVec != nil {
		rangeInfoVec := []map[string]interface{}{}
		for _, rangeInfoVecItem := range model.RangeInfoVec {
			rangeInfoVecItemMap, err := DataSourceIbmBackupRecoveriesOracleRangeMetaInfoToMap(&rangeInfoVecItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			rangeInfoVec = append(rangeInfoVec, rangeInfoVecItemMap)
		}
		modelMap["range_info_vec"] = rangeInfoVec
	}
	if model.RangeType != nil {
		modelMap["range_type"] = *model.RangeType
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleRangeMetaInfoToMap(model *backuprecoveryv1.OracleRangeMetaInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.EndOfRange != nil {
		modelMap["end_of_range"] = flex.IntValue(model.EndOfRange)
	}
	if model.IncarnationID != nil {
		modelMap["incarnation_id"] = flex.IntValue(model.IncarnationID)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	if model.ResetLogID != nil {
		modelMap["reset_log_id"] = flex.IntValue(model.ResetLogID)
	}
	if model.StartOfRange != nil {
		modelMap["start_of_range"] = flex.IntValue(model.StartOfRange)
	}
	if model.ThreadID != nil {
		modelMap["thread_id"] = flex.IntValue(model.ThreadID)
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesOracleRecoveryValidationInfoToMap(model *backuprecoveryv1.OracleRecoveryValidationInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.CreateDummyInstance != nil {
		modelMap["create_dummy_instance"] = *model.CreateDummyInstance
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRestoreSpfileOrPfileInfoToMap(model *backuprecoveryv1.RestoreSpfileOrPfileInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.FileLocation != nil {
		modelMap["file_location"] = *model.FileLocation
	}
	if model.ShouldRestoreSpfileOrPfile != nil {
		modelMap["should_restore_spfile_or_pfile"] = *model.ShouldRestoreSpfileOrPfile
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesShellKeyValuePairToMap(model *backuprecoveryv1.ShellKeyValuePair) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Key != nil {
		modelMap["key"] = *model.Key
	}
	if model.Value != nil {
		modelMap["value"] = *model.Value
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoveryVlanConfigToMap(model *backuprecoveryv1.RecoveryVlanConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.DisableVlan != nil {
		modelMap["disable_vlan"] = *model.DisableVlan
	}
	if model.InterfaceName != nil {
		modelMap["interface_name"] = *model.InterfaceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesSapHanaParamsToMap(model *backuprecoveryv1.SapHanaParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	recoverSapHanaParamsMap, err := DataSourceIbmBackupRecoveriesRecoverSapHanaParamsToMap(model.RecoverSapHanaParams)
	if err != nil {
		return modelMap, err
	}
	modelMap["recover_sap_hana_params"] = []map[string]interface{}{recoverSapHanaParamsMap}
	modelMap["recovery_action"] = *model.RecoveryAction
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverSapHanaParamsToMap(model *backuprecoveryv1.RecoverSapHanaParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Concurrency != nil {
		modelMap["concurrency"] = flex.IntValue(model.Concurrency)
	}
	if model.RecoverTo != nil {
		modelMap["recover_to"] = flex.IntValue(model.RecoverTo)
	}
	snapshots := []map[string]interface{}{}
	for _, snapshotsItem := range model.Snapshots {
		snapshotsItemMap, err := DataSourceIbmBackupRecoveriesRecoverUdaSnapshotParamsToMap(&snapshotsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		snapshots = append(snapshots, snapshotsItemMap)
	}
	modelMap["snapshots"] = snapshots
	if model.StartDatabase != nil {
		modelMap["start_database"] = *model.StartDatabase
	}
	if model.Warnings != nil {
		modelMap["warnings"] = model.Warnings
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalParamsToMap(model *backuprecoveryv1.RecoverPhysicalParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	objects := []map[string]interface{}{}
	for _, objectsItem := range model.Objects {
		objectsItemMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsToMap(&objectsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		objects = append(objects, objectsItemMap)
	}
	modelMap["objects"] = objects
	modelMap["recovery_action"] = *model.RecoveryAction
	if model.RecoverVolumeParams != nil {
		recoverVolumeParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalParamsRecoverVolumeParamsToMap(model.RecoverVolumeParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_volume_params"] = []map[string]interface{}{recoverVolumeParamsMap}
	}
	if model.MountVolumeParams != nil {
		mountVolumeParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalParamsMountVolumeParamsToMap(model.MountVolumeParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["mount_volume_params"] = []map[string]interface{}{mountVolumeParamsMap}
	}
	if model.RecoverFileAndFolderParams != nil {
		recoverFileAndFolderParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalParamsRecoverFileAndFolderParamsToMap(model.RecoverFileAndFolderParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_file_and_folder_params"] = []map[string]interface{}{recoverFileAndFolderParamsMap}
	}
	if model.DownloadFileAndFolderParams != nil {
		downloadFileAndFolderParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalParamsDownloadFileAndFolderParamsToMap(model.DownloadFileAndFolderParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["download_file_and_folder_params"] = []map[string]interface{}{downloadFileAndFolderParamsMap}
	}
	if model.SystemRecoveryParams != nil {
		systemRecoveryParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalParamsSystemRecoveryParamsToMap(model.SystemRecoveryParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["system_recovery_params"] = []map[string]interface{}{systemRecoveryParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsToMap(model *backuprecoveryv1.CommonRecoverObjectSnapshotParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["snapshot_id"] = *model.SnapshotID
	if model.PointInTimeUsecs != nil {
		modelMap["point_in_time_usecs"] = flex.IntValue(model.PointInTimeUsecs)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	if model.ProtectionGroupName != nil {
		modelMap["protection_group_name"] = *model.ProtectionGroupName
	}
	if model.SnapshotCreationTimeUsecs != nil {
		modelMap["snapshot_creation_time_usecs"] = flex.IntValue(model.SnapshotCreationTimeUsecs)
	}
	if model.ObjectInfo != nil {
		objectInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsObjectInfoToMap(model.ObjectInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["object_info"] = []map[string]interface{}{objectInfoMap}
	}
	if model.SnapshotTargetType != nil {
		modelMap["snapshot_target_type"] = *model.SnapshotTargetType
	}
	if model.ArchivalTargetInfo != nil {
		archivalTargetInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsArchivalTargetInfoToMap(model.ArchivalTargetInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["archival_target_info"] = []map[string]interface{}{archivalTargetInfoMap}
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.RecoverFromStandby != nil {
		modelMap["recover_from_standby"] = *model.RecoverFromStandby
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.BytesRestored != nil {
		modelMap["bytes_restored"] = flex.IntValue(model.BytesRestored)
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalParamsRecoverVolumeParamsToMap(model *backuprecoveryv1.RecoverPhysicalParamsRecoverVolumeParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["target_environment"] = *model.TargetEnvironment
	if model.PhysicalTargetParams != nil {
		physicalTargetParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalVolumeParamsPhysicalTargetParamsToMap(model.PhysicalTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["physical_target_params"] = []map[string]interface{}{physicalTargetParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalVolumeParamsPhysicalTargetParamsToMap(model *backuprecoveryv1.RecoverPhysicalVolumeParamsPhysicalTargetParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	mountTargetMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverVolumeMountTargetToMap(model.MountTarget)
	if err != nil {
		return modelMap, err
	}
	modelMap["mount_target"] = []map[string]interface{}{mountTargetMap}
	volumeMapping := []map[string]interface{}{}
	for _, volumeMappingItem := range model.VolumeMapping {
		volumeMappingItemMap, err := DataSourceIbmBackupRecoveriesRecoverVolumeMappingToMap(&volumeMappingItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		volumeMapping = append(volumeMapping, volumeMappingItemMap)
	}
	modelMap["volume_mapping"] = volumeMapping
	if model.ForceUnmountVolume != nil {
		modelMap["force_unmount_volume"] = *model.ForceUnmountVolume
	}
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverVolumeVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverVolumeMountTargetToMap(model *backuprecoveryv1.PhysicalTargetParamsForRecoverVolumeMountTarget) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverVolumeMappingToMap(model *backuprecoveryv1.RecoverVolumeMapping) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["source_volume_guid"] = *model.SourceVolumeGuid
	modelMap["destination_volume_guid"] = *model.DestinationVolumeGuid
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverVolumeVlanConfigToMap(model *backuprecoveryv1.PhysicalTargetParamsForRecoverVolumeVlanConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.DisableVlan != nil {
		modelMap["disable_vlan"] = *model.DisableVlan
	}
	if model.InterfaceName != nil {
		modelMap["interface_name"] = *model.InterfaceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalParamsMountVolumeParamsToMap(model *backuprecoveryv1.RecoverPhysicalParamsMountVolumeParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["target_environment"] = *model.TargetEnvironment
	if model.PhysicalTargetParams != nil {
		physicalTargetParamsMap, err := DataSourceIbmBackupRecoveriesMountPhysicalVolumeParamsPhysicalTargetParamsToMap(model.PhysicalTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["physical_target_params"] = []map[string]interface{}{physicalTargetParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesMountPhysicalVolumeParamsPhysicalTargetParamsToMap(model *backuprecoveryv1.MountPhysicalVolumeParamsPhysicalTargetParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["mount_to_original_target"] = *model.MountToOriginalTarget
	if model.OriginalTargetConfig != nil {
		originalTargetConfigMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForMountVolumeOriginalTargetConfigToMap(model.OriginalTargetConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["original_target_config"] = []map[string]interface{}{originalTargetConfigMap}
	}
	if model.NewTargetConfig != nil {
		newTargetConfigMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForMountVolumeNewTargetConfigToMap(model.NewTargetConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["new_target_config"] = []map[string]interface{}{newTargetConfigMap}
	}
	if model.ReadOnlyMount != nil {
		modelMap["read_only_mount"] = *model.ReadOnlyMount
	}
	if model.VolumeNames != nil {
		modelMap["volume_names"] = model.VolumeNames
	}
	if model.MountedVolumeMapping != nil {
		mountedVolumeMapping := []map[string]interface{}{}
		for _, mountedVolumeMappingItem := range model.MountedVolumeMapping {
			mountedVolumeMappingItemMap, err := DataSourceIbmBackupRecoveriesMountedVolumeMappingToMap(&mountedVolumeMappingItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			mountedVolumeMapping = append(mountedVolumeMapping, mountedVolumeMappingItemMap)
		}
		modelMap["mounted_volume_mapping"] = mountedVolumeMapping
	}
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForMountVolumeVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForMountVolumeOriginalTargetConfigToMap(model *backuprecoveryv1.PhysicalTargetParamsForMountVolumeOriginalTargetConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ServerCredentials != nil {
		serverCredentialsMap, err := DataSourceIbmBackupRecoveriesPhysicalMountVolumesOriginalTargetConfigServerCredentialsToMap(model.ServerCredentials)
		if err != nil {
			return modelMap, err
		}
		modelMap["server_credentials"] = []map[string]interface{}{serverCredentialsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalMountVolumesOriginalTargetConfigServerCredentialsToMap(model *backuprecoveryv1.PhysicalMountVolumesOriginalTargetConfigServerCredentials) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["username"] = *model.Username
	modelMap["password"] = *model.Password
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForMountVolumeNewTargetConfigToMap(model *backuprecoveryv1.PhysicalTargetParamsForMountVolumeNewTargetConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	mountTargetMap, err := DataSourceIbmBackupRecoveriesRecoverTargetToMap(model.MountTarget)
	if err != nil {
		return modelMap, err
	}
	modelMap["mount_target"] = []map[string]interface{}{mountTargetMap}
	if model.ServerCredentials != nil {
		serverCredentialsMap, err := DataSourceIbmBackupRecoveriesPhysicalMountVolumesNewTargetConfigServerCredentialsToMap(model.ServerCredentials)
		if err != nil {
			return modelMap, err
		}
		modelMap["server_credentials"] = []map[string]interface{}{serverCredentialsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverTargetToMap(model *backuprecoveryv1.RecoverTarget) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ParentSourceID != nil {
		modelMap["parent_source_id"] = flex.IntValue(model.ParentSourceID)
	}
	if model.ParentSourceName != nil {
		modelMap["parent_source_name"] = *model.ParentSourceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalMountVolumesNewTargetConfigServerCredentialsToMap(model *backuprecoveryv1.PhysicalMountVolumesNewTargetConfigServerCredentials) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["username"] = *model.Username
	modelMap["password"] = *model.Password
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesMountedVolumeMappingToMap(model *backuprecoveryv1.MountedVolumeMapping) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.OriginalVolume != nil {
		modelMap["original_volume"] = *model.OriginalVolume
	}
	if model.MountedVolume != nil {
		modelMap["mounted_volume"] = *model.MountedVolume
	}
	if model.FileSystemType != nil {
		modelMap["file_system_type"] = *model.FileSystemType
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForMountVolumeVlanConfigToMap(model *backuprecoveryv1.PhysicalTargetParamsForMountVolumeVlanConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.DisableVlan != nil {
		modelMap["disable_vlan"] = *model.DisableVlan
	}
	if model.InterfaceName != nil {
		modelMap["interface_name"] = *model.InterfaceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalParamsRecoverFileAndFolderParamsToMap(model *backuprecoveryv1.RecoverPhysicalParamsRecoverFileAndFolderParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	filesAndFolders := []map[string]interface{}{}
	for _, filesAndFoldersItem := range model.FilesAndFolders {
		filesAndFoldersItemMap, err := DataSourceIbmBackupRecoveriesCommonRecoverFileAndFolderInfoToMap(&filesAndFoldersItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		filesAndFolders = append(filesAndFolders, filesAndFoldersItemMap)
	}
	modelMap["files_and_folders"] = filesAndFolders
	modelMap["target_environment"] = *model.TargetEnvironment
	if model.PhysicalTargetParams != nil {
		physicalTargetParamsMap, err := DataSourceIbmBackupRecoveriesRecoverPhysicalFileAndFolderParamsPhysicalTargetParamsToMap(model.PhysicalTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["physical_target_params"] = []map[string]interface{}{physicalTargetParamsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesCommonRecoverFileAndFolderInfoToMap(model *backuprecoveryv1.CommonRecoverFileAndFolderInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["absolute_path"] = *model.AbsolutePath
	if model.DestinationDir != nil {
		modelMap["destination_dir"] = *model.DestinationDir
	}
	if model.IsDirectory != nil {
		modelMap["is_directory"] = *model.IsDirectory
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.IsViewFileRecovery != nil {
		modelMap["is_view_file_recovery"] = *model.IsViewFileRecovery
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalFileAndFolderParamsPhysicalTargetParamsToMap(model *backuprecoveryv1.RecoverPhysicalFileAndFolderParamsPhysicalTargetParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	recoverTargetMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverFileAndFolderRecoverTargetToMap(model.RecoverTarget)
	if err != nil {
		return modelMap, err
	}
	modelMap["recover_target"] = []map[string]interface{}{recoverTargetMap}
	if model.RestoreToOriginalPaths != nil {
		modelMap["restore_to_original_paths"] = *model.RestoreToOriginalPaths
	}
	if model.OverwriteExisting != nil {
		modelMap["overwrite_existing"] = *model.OverwriteExisting
	}
	if model.AlternateRestoreDirectory != nil {
		modelMap["alternate_restore_directory"] = *model.AlternateRestoreDirectory
	}
	if model.PreserveAttributes != nil {
		modelMap["preserve_attributes"] = *model.PreserveAttributes
	}
	if model.PreserveTimestamps != nil {
		modelMap["preserve_timestamps"] = *model.PreserveTimestamps
	}
	if model.PreserveAcls != nil {
		modelMap["preserve_acls"] = *model.PreserveAcls
	}
	if model.ContinueOnError != nil {
		modelMap["continue_on_error"] = *model.ContinueOnError
	}
	if model.SaveSuccessFiles != nil {
		modelMap["save_success_files"] = *model.SaveSuccessFiles
	}
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverFileAndFolderVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	if model.RestoreEntityType != nil {
		modelMap["restore_entity_type"] = *model.RestoreEntityType
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverFileAndFolderRecoverTargetToMap(model *backuprecoveryv1.PhysicalTargetParamsForRecoverFileAndFolderRecoverTarget) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ParentSourceID != nil {
		modelMap["parent_source_id"] = flex.IntValue(model.ParentSourceID)
	}
	if model.ParentSourceName != nil {
		modelMap["parent_source_name"] = *model.ParentSourceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPhysicalTargetParamsForRecoverFileAndFolderVlanConfigToMap(model *backuprecoveryv1.PhysicalTargetParamsForRecoverFileAndFolderVlanConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.DisableVlan != nil {
		modelMap["disable_vlan"] = *model.DisableVlan
	}
	if model.InterfaceName != nil {
		modelMap["interface_name"] = *model.InterfaceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalParamsDownloadFileAndFolderParamsToMap(model *backuprecoveryv1.RecoverPhysicalParamsDownloadFileAndFolderParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ExpiryTimeUsecs != nil {
		modelMap["expiry_time_usecs"] = flex.IntValue(model.ExpiryTimeUsecs)
	}
	if model.FilesAndFolders != nil {
		filesAndFolders := []map[string]interface{}{}
		for _, filesAndFoldersItem := range model.FilesAndFolders {
			filesAndFoldersItemMap, err := DataSourceIbmBackupRecoveriesCommonRecoverFileAndFolderInfoToMap(&filesAndFoldersItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			filesAndFolders = append(filesAndFolders, filesAndFoldersItemMap)
		}
		modelMap["files_and_folders"] = filesAndFolders
	}
	if model.DownloadFilePath != nil {
		modelMap["download_file_path"] = *model.DownloadFilePath
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverPhysicalParamsSystemRecoveryParamsToMap(model *backuprecoveryv1.RecoverPhysicalParamsSystemRecoveryParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.FullNasPath != nil {
		modelMap["full_nas_path"] = *model.FullNasPath
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoveryKubernetesParamsToMap(model *backuprecoveryv1.RecoveryKubernetesParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.DownloadFileAndFolderParams != nil {
		downloadFileAndFolderParamsMap, err := DataSourceIbmBackupRecoveriesRecoverKubernetesParamsDownloadFileAndFolderParamsToMap(model.DownloadFileAndFolderParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["download_file_and_folder_params"] = []map[string]interface{}{downloadFileAndFolderParamsMap}
	}
	if model.Objects != nil {
		objects := []map[string]interface{}{}
		for _, objectsItem := range model.Objects {
			objectsItemMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsToMap(&objectsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			objects = append(objects, objectsItemMap)
		}
		modelMap["objects"] = objects
	}

	if model.RecoverFileAndFolderParams != nil {
		recoverFileAndFolderParamsMap, err := DataSourceIbmBackupRecoveriesRecoverKubernetesParamsRecoverFileAndFolderParamsToMap(model.RecoverFileAndFolderParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_file_and_folder_params"] = []map[string]interface{}{recoverFileAndFolderParamsMap}
	}
	if model.RecoverNamespaceParams != nil {
		recoverNamespaceParamsMap, err := DataSourceIbmBackupRecoveriesRecoverKubernetesParamsRecoverNamespaceParamsToMap(model.RecoverNamespaceParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_namespace_params"] = []map[string]interface{}{recoverNamespaceParamsMap}
	}
	modelMap["recovery_action"] = *model.RecoveryAction
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverKubernetesParamsDownloadFileAndFolderParamsToMap(model *backuprecoveryv1.RecoverKubernetesParamsDownloadFileAndFolderParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ExpiryTimeUsecs != nil {
		modelMap["expiry_time_usecs"] = flex.IntValue(model.ExpiryTimeUsecs)
	}
	if model.FilesAndFolders != nil {
		filesAndFolders := []map[string]interface{}{}
		for _, filesAndFoldersItem := range model.FilesAndFolders {
			filesAndFoldersItemMap, err := DataSourceIbmBackupRecoveriesCommonRecoverFileAndFolderInfoToMap(&filesAndFoldersItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			filesAndFolders = append(filesAndFolders, filesAndFoldersItemMap)
		}
		modelMap["files_and_folders"] = filesAndFolders
	}
	if model.DownloadFilePath != nil {
		modelMap["download_file_path"] = *model.DownloadFilePath
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverKubernetesParamsRecoverFileAndFolderParamsToMap(model *backuprecoveryv1.RecoverKubernetesParamsRecoverFileAndFolderParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	filesAndFolders := []map[string]interface{}{}
	for _, filesAndFoldersItem := range model.FilesAndFolders {
		filesAndFoldersItemMap, err := DataSourceIbmBackupRecoveriesCommonRecoverFileAndFolderInfoToMap(&filesAndFoldersItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		filesAndFolders = append(filesAndFolders, filesAndFoldersItemMap)
	}
	modelMap["files_and_folders"] = filesAndFolders
	if model.KubernetesTargetParams != nil {
		kubernetesTargetParamsMap, err := DataSourceIbmBackupRecoveriesRecoverKubernetesFileAndFolderParamsKubernetesTargetParamsToMap(model.KubernetesTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["kubernetes_target_params"] = []map[string]interface{}{kubernetesTargetParamsMap}
	}
	modelMap["target_environment"] = *model.TargetEnvironment
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverKubernetesFileAndFolderParamsKubernetesTargetParamsToMap(model *backuprecoveryv1.RecoverKubernetesFileAndFolderParamsKubernetesTargetParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ContinueOnError != nil {
		modelMap["continue_on_error"] = *model.ContinueOnError
	}
	if model.NewTargetConfig != nil {
		newTargetConfigMap, err := DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverFileAndFolderNewTargetConfigToMap(model.NewTargetConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["new_target_config"] = []map[string]interface{}{newTargetConfigMap}
	}
	if model.OriginalTargetConfig != nil {
		originalTargetConfigMap, err := DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverFileAndFolderOriginalTargetConfigToMap(model.OriginalTargetConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["original_target_config"] = []map[string]interface{}{originalTargetConfigMap}
	}
	if model.OverwriteExisting != nil {
		modelMap["overwrite_existing"] = *model.OverwriteExisting
	}
	if model.PreserveAttributes != nil {
		modelMap["preserve_attributes"] = *model.PreserveAttributes
	}
	modelMap["recover_to_original_target"] = *model.RecoverToOriginalTarget
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverFileAndFolderVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverFileAndFolderNewTargetConfigToMap(model *backuprecoveryv1.KubernetesTargetParamsForRecoverFileAndFolderNewTargetConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["absolute_path"] = *model.AbsolutePath
	if model.TargetNamespace != nil {
		targetNamespaceMap, err := DataSourceIbmBackupRecoveriesKubernetesRecoverFilesNewTargetConfigTargetNamespaceToMap(model.TargetNamespace)
		if err != nil {
			return modelMap, err
		}
		modelMap["target_namespace"] = []map[string]interface{}{targetNamespaceMap}
	}
	targetPvcMap, err := DataSourceIbmBackupRecoveriesKubernetesRecoverFilesNewTargetConfigTargetPvcToMap(model.TargetPvc)
	if err != nil {
		return modelMap, err
	}
	modelMap["target_pvc"] = []map[string]interface{}{targetPvcMap}
	if model.TargetSource != nil {
		targetSourceMap, err := DataSourceIbmBackupRecoveriesKubernetesRecoverFilesNewTargetConfigTargetSourceToMap(model.TargetSource)
		if err != nil {
			return modelMap, err
		}
		modelMap["target_source"] = []map[string]interface{}{targetSourceMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesRecoverFilesNewTargetConfigTargetNamespaceToMap(model *backuprecoveryv1.KubernetesRecoverFilesNewTargetConfigTargetNamespace) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ParentSourceID != nil {
		modelMap["parent_source_id"] = flex.IntValue(model.ParentSourceID)
	}
	if model.ParentSourceName != nil {
		modelMap["parent_source_name"] = *model.ParentSourceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesRecoverFilesNewTargetConfigTargetPvcToMap(model *backuprecoveryv1.KubernetesRecoverFilesNewTargetConfigTargetPvc) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ParentSourceID != nil {
		modelMap["parent_source_id"] = flex.IntValue(model.ParentSourceID)
	}
	if model.ParentSourceName != nil {
		modelMap["parent_source_name"] = *model.ParentSourceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesRecoverFilesNewTargetConfigTargetSourceToMap(model *backuprecoveryv1.KubernetesRecoverFilesNewTargetConfigTargetSource) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ParentSourceID != nil {
		modelMap["parent_source_id"] = flex.IntValue(model.ParentSourceID)
	}
	if model.ParentSourceName != nil {
		modelMap["parent_source_name"] = *model.ParentSourceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverFileAndFolderOriginalTargetConfigToMap(model *backuprecoveryv1.KubernetesTargetParamsForRecoverFileAndFolderOriginalTargetConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.AlternatePath != nil {
		modelMap["alternate_path"] = *model.AlternatePath
	}
	modelMap["recover_to_original_path"] = *model.RecoverToOriginalPath
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverFileAndFolderVlanConfigToMap(model *backuprecoveryv1.KubernetesTargetParamsForRecoverFileAndFolderVlanConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.DisableVlan != nil {
		modelMap["disable_vlan"] = *model.DisableVlan
	}
	if model.InterfaceName != nil {
		modelMap["interface_name"] = *model.InterfaceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverKubernetesParamsRecoverNamespaceParamsToMap(model *backuprecoveryv1.RecoverKubernetesParamsRecoverNamespaceParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.KubernetesTargetParams != nil {
		kubernetesTargetParamsMap, err := DataSourceIbmBackupRecoveriesRecoverKubernetesNamespaceParamsKubernetesTargetParamsToMap(model.KubernetesTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["kubernetes_target_params"] = []map[string]interface{}{kubernetesTargetParamsMap}
	}
	modelMap["target_environment"] = *model.TargetEnvironment
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesRecoverKubernetesNamespaceParamsVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverKubernetesNamespaceParamsKubernetesTargetParamsToMap(model *backuprecoveryv1.RecoverKubernetesNamespaceParamsKubernetesTargetParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ExcludeParams != nil {
		excludeParamsMap, err := DataSourceIbmBackupRecoveriesKubernetesFilterParamsToMap(model.ExcludeParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["exclude_params"] = []map[string]interface{}{excludeParamsMap}
	}
	if model.ExcludedPvcs != nil {
		excludedPvcs := []map[string]interface{}{}
		for _, excludedPvcsItem := range model.ExcludedPvcs {
			excludedPvcsItemMap, err := DataSourceIbmBackupRecoveriesKubernetesPvcInfoToMap(&excludedPvcsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			excludedPvcs = append(excludedPvcs, excludedPvcsItemMap)
		}
		modelMap["excluded_pvcs"] = excludedPvcs
	}
	if model.IncludeParams != nil {
		includeParamsMap, err := DataSourceIbmBackupRecoveriesKubernetesFilterParamsToMap(model.IncludeParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["include_params"] = []map[string]interface{}{includeParamsMap}
	}
	if model.Objects != nil {
		objects := []map[string]interface{}{}
		for _, objectsItem := range model.Objects {
			objectsItemMap, err := DataSourceIbmBackupRecoveriesKubernetesRecoveryObjectParamsToMap(&objectsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			objects = append(objects, objectsItemMap)
		}
		modelMap["objects"] = objects
	}
	if model.PreserveMacAddress != nil {
		modelMap["preserve_mac_address"] = *model.PreserveMacAddress
	}
	if model.RecoverClusterScopedResources != nil {
		recoverClusterScopedResourcesMap, err := DataSourceIbmBackupRecoveriesRecoverClusterScopedResourcesParamsToMap(model.RecoverClusterScopedResources)
		if err != nil {
			return modelMap, err
		}
		modelMap["recover_cluster_scoped_resources"] = []map[string]interface{}{recoverClusterScopedResourcesMap}
	}
	if model.RecoverProtectionGroupRunsParams != nil {
		recoverProtectionGroupRunsParams := []map[string]interface{}{}
		for _, recoverProtectionGroupRunsParamsItem := range model.RecoverProtectionGroupRunsParams {
			recoverProtectionGroupRunsParamsItemMap, err := DataSourceIbmBackupRecoveriesRecoverProtectionGroupRunParamsToMap(&recoverProtectionGroupRunsParamsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			recoverProtectionGroupRunsParams = append(recoverProtectionGroupRunsParams, recoverProtectionGroupRunsParamsItemMap)
		}
		modelMap["recover_protection_group_runs_params"] = recoverProtectionGroupRunsParams
	}
	if model.RecoverPvcsOnly != nil {
		modelMap["recover_pvcs_only"] = *model.RecoverPvcsOnly
	}
	if model.RecoveryRegionMigrationParams != nil {
		recoveryRegionMigrationParamsMap, err := DataSourceIbmBackupRecoveriesKubernetesRecoveryMigrationParamsToMap(model.RecoveryRegionMigrationParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["recovery_region_migration_params"] = []map[string]interface{}{recoveryRegionMigrationParamsMap}
	}
	recoveryTargetConfigMap, err := DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverKubernetesNamespaceRecoveryTargetConfigToMap(model.RecoveryTargetConfig)
	if err != nil {
		return modelMap, err
	}
	modelMap["recovery_target_config"] = []map[string]interface{}{recoveryTargetConfigMap}
	if model.RecoveryZoneMigrationParams != nil {
		recoveryZoneMigrationParams := []map[string]interface{}{}
		for _, recoveryZoneMigrationParamsItem := range model.RecoveryZoneMigrationParams {
			recoveryZoneMigrationParamsItemMap, err := DataSourceIbmBackupRecoveriesKubernetesRecoveryMigrationParamsToMap(&recoveryZoneMigrationParamsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			recoveryZoneMigrationParams = append(recoveryZoneMigrationParams, recoveryZoneMigrationParamsItemMap)
		}
		modelMap["recovery_zone_migration_params"] = recoveryZoneMigrationParams
	}
	if model.RenameRecoveredNamespacesParams != nil {
		renameRecoveredNamespacesParamsMap, err := DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverKubernetesNamespaceRenameRecoveredNamespacesParamsToMap(model.RenameRecoveredNamespacesParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["rename_recovered_namespaces_params"] = []map[string]interface{}{renameRecoveredNamespacesParamsMap}
	}
	if model.SkipClusterCompatibilityCheck != nil {
		modelMap["skip_cluster_compatibility_check"] = *model.SkipClusterCompatibilityCheck
	}
	if model.StorageClass != nil {
		storageClassMap, err := DataSourceIbmBackupRecoveriesKubernetesStorageClassParamsToMap(model.StorageClass)
		if err != nil {
			return modelMap, err
		}
		modelMap["storage_class"] = []map[string]interface{}{storageClassMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesFilterParamsToMap(model *backuprecoveryv1.KubernetesFilterParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.LabelCombinationMethod != nil {
		modelMap["label_combination_method"] = *model.LabelCombinationMethod
	}
	if model.LabelFilterEntityType != nil {
		modelMap["label_filter_entity_type"] = *model.LabelFilterEntityType
	}
	if model.LabelVector != nil {
		labelVector := []map[string]interface{}{}
		for _, labelVectorItem := range model.LabelVector {
			labelVectorItemMap, err := DataSourceIbmBackupRecoveriesKubernetesLabelToMap(&labelVectorItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			labelVector = append(labelVector, labelVectorItemMap)
		}
		modelMap["label_vector"] = labelVector
	}
	if model.Objects != nil {
		modelMap["objects"] = model.Objects
	}
	if model.SelectedResources != nil {
		selectedResources := []map[string]interface{}{}
		for _, selectedResourcesItem := range model.SelectedResources {
			selectedResourcesItemMap, err := DataSourceIbmBackupRecoveriesResourceInfoToMap(&selectedResourcesItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			selectedResources = append(selectedResources, selectedResourcesItemMap)
		}
		modelMap["selected_resources"] = selectedResources
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesLabelToMap(model *backuprecoveryv1.KubernetesLabel) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Key != nil {
		modelMap["key"] = *model.Key
	}
	if model.Value != nil {
		modelMap["value"] = *model.Value
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesResourceInfoToMap(model *backuprecoveryv1.ResourceInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ApiGroup != nil {
		modelMap["api_group"] = *model.ApiGroup
	}
	if model.IsClusterScoped != nil {
		modelMap["is_cluster_scoped"] = *model.IsClusterScoped
	}
	if model.Kind != nil {
		modelMap["kind"] = *model.Kind
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ResourceList != nil {
		resourceList := []map[string]interface{}{}
		for _, resourceListItem := range model.ResourceList {
			resourceListItemMap, err := DataSourceIbmBackupRecoveriesResourceInstanceToMap(&resourceListItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			resourceList = append(resourceList, resourceListItemMap)
		}
		modelMap["resource_list"] = resourceList
	}
	if model.Version != nil {
		modelMap["version"] = *model.Version
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesResourceInstanceToMap(model *backuprecoveryv1.ResourceInstance) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.EntityID != nil {
		modelMap["entity_id"] = flex.IntValue(model.EntityID)
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesPvcInfoToMap(model *backuprecoveryv1.KubernetesPvcInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.MetadataOnly != nil {
		modelMap["metadata_only"] = *model.MetadataOnly
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesRecoveryObjectParamsToMap(model *backuprecoveryv1.KubernetesRecoveryObjectParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["snapshot_id"] = *model.SnapshotID
	if model.PointInTimeUsecs != nil {
		modelMap["point_in_time_usecs"] = flex.IntValue(model.PointInTimeUsecs)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	if model.ProtectionGroupName != nil {
		modelMap["protection_group_name"] = *model.ProtectionGroupName
	}
	if model.SnapshotCreationTimeUsecs != nil {
		modelMap["snapshot_creation_time_usecs"] = flex.IntValue(model.SnapshotCreationTimeUsecs)
	}
	if model.ObjectInfo != nil {
		objectInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsObjectInfoToMap(model.ObjectInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["object_info"] = []map[string]interface{}{objectInfoMap}
	}
	if model.SnapshotTargetType != nil {
		modelMap["snapshot_target_type"] = *model.SnapshotTargetType
	}
	if model.ArchivalTargetInfo != nil {
		archivalTargetInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsArchivalTargetInfoToMap(model.ArchivalTargetInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["archival_target_info"] = []map[string]interface{}{archivalTargetInfoMap}
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.RecoverFromStandby != nil {
		modelMap["recover_from_standby"] = *model.RecoverFromStandby
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.BytesRestored != nil {
		modelMap["bytes_restored"] = flex.IntValue(model.BytesRestored)
	}
	if model.ExcludeParams != nil {
		excludeParamsMap, err := DataSourceIbmBackupRecoveriesKubernetesFilterParamsToMap(model.ExcludeParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["exclude_params"] = []map[string]interface{}{excludeParamsMap}
	}
	if model.IncludeParams != nil {
		includeParamsMap, err := DataSourceIbmBackupRecoveriesKubernetesFilterParamsToMap(model.IncludeParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["include_params"] = []map[string]interface{}{includeParamsMap}
	}
	if model.RecoverPvcsOnly != nil {
		modelMap["recover_pvcs_only"] = *model.RecoverPvcsOnly
	}
	if model.RestoreHooks != nil {
		restoreHooks := []map[string]interface{}{}
		for _, restoreHooksItem := range model.RestoreHooks {
			restoreHooksItemMap, err := DataSourceIbmBackupRecoveriesRestoreHookParamsToMap(&restoreHooksItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			restoreHooks = append(restoreHooks, restoreHooksItemMap)
		}
		modelMap["restore_hooks"] = restoreHooks
	}
	if model.StorageClass != nil {
		storageClassMap, err := DataSourceIbmBackupRecoveriesKubernetesStorageClassParamsToMap(model.StorageClass)
		if err != nil {
			return modelMap, err
		}
		modelMap["storage_class"] = []map[string]interface{}{storageClassMap}
	}
	if model.UnbindPvcs != nil {
		modelMap["unbind_pvcs"] = *model.UnbindPvcs
	}
	if model.UseInstantRecovery != nil {
		modelMap["use_instant_recovery"] = *model.UseInstantRecovery
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverClusterScopedResourcesParamsToMap(model *backuprecoveryv1.RecoverClusterScopedResourcesParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.SnapshotID != nil {
		modelMap["snapshot_id"] = *model.SnapshotID
	}
	if model.IncludedClusterScopedResources != nil {
		includedMap, err := DataSourceIbmBackupRecoveriesClusterScopedResourceFilterToMap(model.IncludedClusterScopedResources)
		if err != nil {
			return modelMap, err
		}
		modelMap["included_cluster_scoped_resources"] = []map[string]interface{}{includedMap}
	}
	if model.ExcludedClusterScopedResources != nil {
		excludedMap, err := DataSourceIbmBackupRecoveriesClusterScopedResourceFilterToMap(model.ExcludedClusterScopedResources)
		if err != nil {
			return modelMap, err
		}
		modelMap["excluded_cluster_scoped_resources"] = []map[string]interface{}{excludedMap}
	}
	return modelMap, nil
}

// dataSourceIbmBackupRecoveriesClusterScopedResourceFilterSchema is the computed schema of the include and exclude lists of
// recover_cluster_scoped_resources.
func dataSourceIbmBackupRecoveriesClusterScopedResourceFilterSchema(description string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Computed:    true,
		Description: description,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"selected_resources": &schema.Schema{
					Type:        schema.TypeList,
					Computed:    true,
					Description: "Array of cluster scoped resource types.",
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"api_group":         &schema.Schema{Type: schema.TypeString, Computed: true, Description: "API group name of the resource (excluding the version)."},
							"is_cluster_scoped": &schema.Schema{Type: schema.TypeBool, Computed: true, Description: "Boolean indicating whether the resource is cluster scoped or not."},
							"kind":              &schema.Schema{Type: schema.TypeString, Computed: true, Description: "The kind of the resource type."},
							"name":              &schema.Schema{Type: schema.TypeString, Computed: true, Description: "The plural lowercase name of the resource type."},
							"version":           &schema.Schema{Type: schema.TypeString, Computed: true, Description: "The version under the API group for the resource."},
						},
					},
				},
			},
		},
	}
}

// DataSourceIbmBackupRecoveriesClusterScopedResourceFilterToMap flattens the include and exclude lists of recover_cluster_scoped_resources.
// Only selected_resources is used by the API for these lists, so no other filter field is set in state.
func DataSourceIbmBackupRecoveriesClusterScopedResourceFilterToMap(model *backuprecoveryv1.KubernetesFilterParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.SelectedResources != nil {
		selectedResources := []map[string]interface{}{}
		for _, item := range model.SelectedResources {
			itemMap, err := DataSourceIbmBackupRecoveriesResourceInfoToMap(&item) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			selectedResources = append(selectedResources, itemMap)
		}
		modelMap["selected_resources"] = selectedResources
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverProtectionGroupRunParamsToMap(model *backuprecoveryv1.RecoverProtectionGroupRunParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ArchivalTargetID != nil {
		modelMap["archival_target_id"] = flex.IntValue(model.ArchivalTargetID)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	modelMap["protection_group_instance_id"] = flex.IntValue(model.ProtectionGroupInstanceID)
	modelMap["protection_group_run_id"] = *model.ProtectionGroupRunID
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesRecoveryMigrationParamsToMap(model *backuprecoveryv1.KubernetesRecoveryMigrationParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["current_value"] = *model.CurrentValue
	modelMap["new_value"] = *model.NewValue
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverKubernetesNamespaceRecoveryTargetConfigToMap(model *backuprecoveryv1.KubernetesTargetParamsForRecoverKubernetesNamespaceRecoveryTargetConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.NewSourceConfig != nil {
		newSourceConfigMap, err := DataSourceIbmBackupRecoveriesKubernetesNamespaceRecoveryTargetConfigNewSourceConfigToMap(model.NewSourceConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["new_source_config"] = []map[string]interface{}{newSourceConfigMap}
	}
	modelMap["recover_to_new_source"] = *model.RecoverToNewSource
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesNamespaceRecoveryTargetConfigNewSourceConfigToMap(model *backuprecoveryv1.KubernetesNamespaceRecoveryTargetConfigNewSourceConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	sourceMap, err := DataSourceIbmBackupRecoveriesKubernetesNamespaceRecoveryNewSourceConfigSourceToMap(model.Source)
	if err != nil {
		return modelMap, err
	}
	modelMap["source"] = []map[string]interface{}{sourceMap}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesNamespaceRecoveryNewSourceConfigSourceToMap(model *backuprecoveryv1.KubernetesNamespaceRecoveryNewSourceConfigSource) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = flex.IntValue(model.ID)
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesTargetParamsForRecoverKubernetesNamespaceRenameRecoveredNamespacesParamsToMap(model *backuprecoveryv1.KubernetesTargetParamsForRecoverKubernetesNamespaceRenameRecoveredNamespacesParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Prefix != nil {
		modelMap["prefix"] = *model.Prefix
	}
	if model.Suffix != nil {
		modelMap["suffix"] = *model.Suffix
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesKubernetesStorageClassParamsToMap(model *backuprecoveryv1.KubernetesStorageClassParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.StorageClassMapping != nil {
		storageClassMapping := []map[string]interface{}{}
		for _, storageClassMappingItem := range model.StorageClassMapping {
			storageClassMappingItemMap, err := DataSourceIbmBackupRecoveriesKubernetesLabelToMap(&storageClassMappingItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			storageClassMapping = append(storageClassMapping, storageClassMappingItemMap)
		}
		modelMap["storage_class_mapping"] = storageClassMapping
	}
	if model.UseStorageClassMapping != nil {
		modelMap["use_storage_class_mapping"] = *model.UseStorageClassMapping
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverKubernetesNamespaceParamsVlanConfigToMap(model *backuprecoveryv1.RecoverKubernetesNamespaceParamsVlanConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = flex.IntValue(model.ID)
	}
	if model.DisableVlan != nil {
		modelMap["disable_vlan"] = *model.DisableVlan
	}
	if model.InterfaceName != nil {
		modelMap["interface_name"] = *model.InterfaceName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverSqlParamsToMap(model *backuprecoveryv1.RecoverSqlParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.RecoverAppParams != nil {
		recoverAppParams := []map[string]interface{}{}
		for _, recoverAppParamsItem := range model.RecoverAppParams {
			recoverAppParamsItemMap, err := DataSourceIbmBackupRecoveriesRecoverSqlAppParamsToMap(&recoverAppParamsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			recoverAppParams = append(recoverAppParams, recoverAppParamsItemMap)
		}
		modelMap["recover_app_params"] = recoverAppParams
	}
	modelMap["recovery_action"] = *model.RecoveryAction
	if model.VlanConfig != nil {
		vlanConfigMap, err := DataSourceIbmBackupRecoveriesRecoveryVlanConfigToMap(model.VlanConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["vlan_config"] = []map[string]interface{}{vlanConfigMap}
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverSqlAppParamsToMap(model *backuprecoveryv1.RecoverSqlAppParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["snapshot_id"] = *model.SnapshotID
	if model.PointInTimeUsecs != nil {
		modelMap["point_in_time_usecs"] = flex.IntValue(model.PointInTimeUsecs)
	}
	if model.ProtectionGroupID != nil {
		modelMap["protection_group_id"] = *model.ProtectionGroupID
	}
	if model.ProtectionGroupName != nil {
		modelMap["protection_group_name"] = *model.ProtectionGroupName
	}
	if model.SnapshotCreationTimeUsecs != nil {
		modelMap["snapshot_creation_time_usecs"] = flex.IntValue(model.SnapshotCreationTimeUsecs)
	}
	if model.ObjectInfo != nil {
		objectInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsObjectInfoToMap(model.ObjectInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["object_info"] = []map[string]interface{}{objectInfoMap}
	}
	if model.SnapshotTargetType != nil {
		modelMap["snapshot_target_type"] = *model.SnapshotTargetType
	}
	if model.ArchivalTargetInfo != nil {
		archivalTargetInfoMap, err := DataSourceIbmBackupRecoveriesCommonRecoverObjectSnapshotParamsArchivalTargetInfoToMap(model.ArchivalTargetInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["archival_target_info"] = []map[string]interface{}{archivalTargetInfoMap}
	}
	if model.ProgressTaskID != nil {
		modelMap["progress_task_id"] = *model.ProgressTaskID
	}
	if model.RecoverFromStandby != nil {
		modelMap["recover_from_standby"] = *model.RecoverFromStandby
	}
	if model.Status != nil {
		modelMap["status"] = *model.Status
	}
	if model.StartTimeUsecs != nil {
		modelMap["start_time_usecs"] = flex.IntValue(model.StartTimeUsecs)
	}
	if model.EndTimeUsecs != nil {
		modelMap["end_time_usecs"] = flex.IntValue(model.EndTimeUsecs)
	}
	if model.Messages != nil {
		modelMap["messages"] = model.Messages
	}
	if model.BytesRestored != nil {
		modelMap["bytes_restored"] = flex.IntValue(model.BytesRestored)
	}
	if model.AagInfo != nil {
		aagInfoMap, err := DataSourceIbmBackupRecoveriesAAGInfoToMap(model.AagInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["aag_info"] = []map[string]interface{}{aagInfoMap}
	}
	if model.HostInfo != nil {
		hostInfoMap, err := DataSourceIbmBackupRecoveriesHostInformationToMap(model.HostInfo)
		if err != nil {
			return modelMap, err
		}
		modelMap["host_info"] = []map[string]interface{}{hostInfoMap}
	}
	if model.IsEncrypted != nil {
		modelMap["is_encrypted"] = *model.IsEncrypted
	}
	if model.SqlTargetParams != nil {
		sqlTargetParamsMap, err := DataSourceIbmBackupRecoveriesSqlTargetParamsForRecoverSqlAppToMap(model.SqlTargetParams)
		if err != nil {
			return modelMap, err
		}
		modelMap["sql_target_params"] = []map[string]interface{}{sqlTargetParamsMap}
	}
	modelMap["target_environment"] = *model.TargetEnvironment
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesAAGInfoToMap(model *backuprecoveryv1.AAGInfo) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ObjectID != nil {
		modelMap["object_id"] = flex.IntValue(model.ObjectID)
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesHostInformationToMap(model *backuprecoveryv1.HostInformation) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.ID != nil {
		modelMap["id"] = *model.ID
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.Environment != nil {
		modelMap["environment"] = *model.Environment
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesSqlTargetParamsForRecoverSqlAppToMap(model *backuprecoveryv1.SqlTargetParamsForRecoverSqlApp) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.NewSourceConfig != nil {
		newSourceConfigMap, err := DataSourceIbmBackupRecoveriesRecoverSqlAppNewSourceConfigToMap(model.NewSourceConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["new_source_config"] = []map[string]interface{}{newSourceConfigMap}
	}
	if model.OriginalSourceConfig != nil {
		originalSourceConfigMap, err := DataSourceIbmBackupRecoveriesRecoverSqlAppOriginalSourceConfigToMap(model.OriginalSourceConfig)
		if err != nil {
			return modelMap, err
		}
		modelMap["original_source_config"] = []map[string]interface{}{originalSourceConfigMap}
	}
	modelMap["recover_to_new_source"] = *model.RecoverToNewSource
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverSqlAppNewSourceConfigToMap(model *backuprecoveryv1.RecoverSqlAppNewSourceConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.KeepCdc != nil {
		modelMap["keep_cdc"] = *model.KeepCdc
	}
	if model.MultiStageRestoreOptions != nil {
		multiStageRestoreOptionsMap, err := DataSourceIbmBackupRecoveriesMultiStageRestoreOptionsToMap(model.MultiStageRestoreOptions)
		if err != nil {
			return modelMap, err
		}
		modelMap["multi_stage_restore_options"] = []map[string]interface{}{multiStageRestoreOptionsMap}
	}
	if model.NativeLogRecoveryWithClause != nil {
		modelMap["native_log_recovery_with_clause"] = *model.NativeLogRecoveryWithClause
	}
	if model.NativeRecoveryWithClause != nil {
		modelMap["native_recovery_with_clause"] = *model.NativeRecoveryWithClause
	}
	if model.OverwritingPolicy != nil {
		modelMap["overwriting_policy"] = *model.OverwritingPolicy
	}
	if model.ReplayEntireLastLog != nil {
		modelMap["replay_entire_last_log"] = *model.ReplayEntireLastLog
	}
	if model.RestoreTimeUsecs != nil {
		modelMap["restore_time_usecs"] = flex.IntValue(model.RestoreTimeUsecs)
	}
	if model.SecondaryDataFilesDirList != nil {
		secondaryDataFilesDirList := []map[string]interface{}{}
		for _, secondaryDataFilesDirListItem := range model.SecondaryDataFilesDirList {
			secondaryDataFilesDirListItemMap, err := DataSourceIbmBackupRecoveriesFilenamePatternToDirectoryToMap(&secondaryDataFilesDirListItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			secondaryDataFilesDirList = append(secondaryDataFilesDirList, secondaryDataFilesDirListItemMap)
		}
		modelMap["secondary_data_files_dir_list"] = secondaryDataFilesDirList
	}
	if model.WithNoRecovery != nil {
		modelMap["with_no_recovery"] = *model.WithNoRecovery
	}
	modelMap["data_file_directory_location"] = *model.DataFileDirectoryLocation
	if model.DatabaseName != nil {
		modelMap["database_name"] = *model.DatabaseName
	}
	hostMap, err := DataSourceIbmBackupRecoveriesRecoveryObjectIdentifierToMap(model.Host)
	if err != nil {
		return modelMap, err
	}
	modelMap["host"] = []map[string]interface{}{hostMap}
	modelMap["instance_name"] = *model.InstanceName
	modelMap["log_file_directory_location"] = *model.LogFileDirectoryLocation
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesMultiStageRestoreOptionsToMap(model *backuprecoveryv1.MultiStageRestoreOptions) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.EnableAutoSync != nil {
		modelMap["enable_auto_sync"] = *model.EnableAutoSync
	}
	if model.EnableMultiStageRestore != nil {
		modelMap["enable_multi_stage_restore"] = *model.EnableMultiStageRestore
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesFilenamePatternToDirectoryToMap(model *backuprecoveryv1.FilenamePatternToDirectory) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Directory != nil {
		modelMap["directory"] = *model.Directory
	}
	if model.FilenamePattern != nil {
		modelMap["filename_pattern"] = *model.FilenamePattern
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRecoverSqlAppOriginalSourceConfigToMap(model *backuprecoveryv1.RecoverSqlAppOriginalSourceConfig) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.KeepCdc != nil {
		modelMap["keep_cdc"] = *model.KeepCdc
	}
	if model.MultiStageRestoreOptions != nil {
		multiStageRestoreOptionsMap, err := DataSourceIbmBackupRecoveriesMultiStageRestoreOptionsToMap(model.MultiStageRestoreOptions)
		if err != nil {
			return modelMap, err
		}
		modelMap["multi_stage_restore_options"] = []map[string]interface{}{multiStageRestoreOptionsMap}
	}
	if model.NativeLogRecoveryWithClause != nil {
		modelMap["native_log_recovery_with_clause"] = *model.NativeLogRecoveryWithClause
	}
	if model.NativeRecoveryWithClause != nil {
		modelMap["native_recovery_with_clause"] = *model.NativeRecoveryWithClause
	}
	if model.OverwritingPolicy != nil {
		modelMap["overwriting_policy"] = *model.OverwritingPolicy
	}
	if model.ReplayEntireLastLog != nil {
		modelMap["replay_entire_last_log"] = *model.ReplayEntireLastLog
	}
	if model.RestoreTimeUsecs != nil {
		modelMap["restore_time_usecs"] = flex.IntValue(model.RestoreTimeUsecs)
	}
	if model.SecondaryDataFilesDirList != nil {
		secondaryDataFilesDirList := []map[string]interface{}{}
		for _, secondaryDataFilesDirListItem := range model.SecondaryDataFilesDirList {
			secondaryDataFilesDirListItemMap, err := DataSourceIbmBackupRecoveriesFilenamePatternToDirectoryToMap(&secondaryDataFilesDirListItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			secondaryDataFilesDirList = append(secondaryDataFilesDirList, secondaryDataFilesDirListItemMap)
		}
		modelMap["secondary_data_files_dir_list"] = secondaryDataFilesDirList
	}
	if model.WithNoRecovery != nil {
		modelMap["with_no_recovery"] = *model.WithNoRecovery
	}
	if model.CaptureTailLogs != nil {
		modelMap["capture_tail_logs"] = *model.CaptureTailLogs
	}
	if model.DataFileDirectoryLocation != nil {
		modelMap["data_file_directory_location"] = *model.DataFileDirectoryLocation
	}
	if model.LogFileDirectoryLocation != nil {
		modelMap["log_file_directory_location"] = *model.LogFileDirectoryLocation
	}
	if model.NewDatabaseName != nil {
		modelMap["new_database_name"] = *model.NewDatabaseName
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRestoreHookParamsToMap(model *backuprecoveryv1.RestoreHookParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	labelSelector := []map[string]interface{}{}
	for _, labelSelectorItem := range model.LabelSelector {
		labelSelectorItemMap, err := DataSourceIbmBackupRecoveriesKubernetesLabelToMap(&labelSelectorItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		labelSelector = append(labelSelector, labelSelectorItemMap)
	}
	modelMap["label_selector"] = labelSelector
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	modelMap["post_hook_error_policy"] = *model.PostHookErrorPolicy
	if model.PostRecoveryHooks != nil {
		postRecoveryHooks := []map[string]interface{}{}
		for _, postRecoveryHooksItem := range model.PostRecoveryHooks {
			postRecoveryHooksItemMap, err := DataSourceIbmBackupRecoveriesPostRecoveryHookParamsToMap(&postRecoveryHooksItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			postRecoveryHooks = append(postRecoveryHooks, postRecoveryHooksItemMap)
		}
		modelMap["post_recovery_hooks"] = postRecoveryHooks
	}
	if model.PreRecoveryHookTimeoutSecs != nil {
		modelMap["pre_recovery_hook_timeout_secs"] = flex.IntValue(model.PreRecoveryHookTimeoutSecs)
	}
	if model.PreRecoveryHooks != nil {
		preRecoveryHooks := []map[string]interface{}{}
		for _, preRecoveryHooksItem := range model.PreRecoveryHooks {
			preRecoveryHooksItemMap, err := DataSourceIbmBackupRecoveriesPreRecoveryHookParamsToMap(&preRecoveryHooksItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			preRecoveryHooks = append(preRecoveryHooks, preRecoveryHooksItemMap)
		}
		modelMap["pre_recovery_hooks"] = preRecoveryHooks
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPostRecoveryHookParamsToMap(model *backuprecoveryv1.PostRecoveryHookParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["command"] = *model.Command
	if model.CommandTimeoutSecs != nil {
		modelMap["command_timeout_secs"] = flex.IntValue(model.CommandTimeoutSecs)
	}
	if model.ContainerName != nil {
		modelMap["container_name"] = *model.ContainerName
	}
	if model.WaitForReady != nil {
		modelMap["wait_for_ready"] = *model.WaitForReady
	}
	if model.WaitTimeoutSecs != nil {
		modelMap["wait_timeout_secs"] = flex.IntValue(model.WaitTimeoutSecs)
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesPreRecoveryHookParamsToMap(model *backuprecoveryv1.PreRecoveryHookParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["command"] = *model.Command
	modelMap["container_image"] = *model.ContainerImage
	if model.ContainerName != nil {
		modelMap["container_name"] = *model.ContainerName
	}
	if model.VolumeMounts != nil {
		volumeMounts := []map[string]interface{}{}
		for _, volumeMountsItem := range model.VolumeMounts {
			volumeMountsItemMap, err := DataSourceIbmBackupRecoveriesRestoreHookVolumeMountParamsToMap(&volumeMountsItem) // #nosec G601
			if err != nil {
				return modelMap, err
			}
			volumeMounts = append(volumeMounts, volumeMountsItemMap)
		}
		modelMap["volume_mounts"] = volumeMounts
	}
	return modelMap, nil
}

func DataSourceIbmBackupRecoveriesRestoreHookVolumeMountParamsToMap(model *backuprecoveryv1.RestoreHookVolumeMountParams) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["mount_path"] = *model.MountPath
	modelMap["name"] = *model.Name
	return modelMap, nil
}
