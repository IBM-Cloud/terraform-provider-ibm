// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

/*
 * IBM OpenAPI Terraform Generator Version: 3.114.3-943fbc81-20260603-173645
 */

package brsmigration

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
)

func DataSourceIbmBrsMigrationWorkloads() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIbmBrsMigrationWorkloadsRead,

		Schema: map[string]*schema.Schema{
			"brs_instance": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.",
			},
			"migration_id": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "The migration project ID (uuid4 format).",
			},
			"workloads": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The list of workloads on this page.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Migration service workload ID (wl-{uuid4} format).",
						},
						"name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Human-readable name for this workload.",
						},
						"volume_ownership_map": &schema.Schema{
							Type:        schema.TypeMap,
							Computed:    true,
							Description: "Maps each `vol-*` volume ID to the payload that owns it. Present only when the same volume appears in more than one payload. Null otherwise.",
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
						"state": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Current lifecycle state of the workload.",
						},
						"payloads": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "List of source-to-destination payload mappings.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Migration service payload ID (pl-{uuid4} format).",
									},
									"source_host_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Migration service ID of the source host.",
									},
									"destination_host_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Migration service ID of the destination host.",
									},
									"data_specs": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "One or more data specifications for this payload.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"data_format": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "How this data unit is structured. Use `file_system` to migrate a file system (mount path or directory) and `database` to migrate a database data directory.",
												},
												"source": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Source data location and format for this mapping.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"volume_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Migration service `vol-*` ID of the volume.",
															},
															"type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Filesystem type or database engine.",
															},
															"path": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "OS mount path or database data directory path.",
															},
														},
													},
												},
												"destination": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Destination data location and format for this mapping.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"volume_id": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Migration service `vol-*` ID of the volume.",
															},
															"type": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Filesystem type or database engine.",
															},
															"path": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "OS mount path or database data directory path.",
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
						"schedule": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Schedule of the workload. Null until setup completes.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"name": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Human-readable name for the schedule / protection policy.",
									},
									"description": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Optional description of the schedule.",
									},
									"backup_policy": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Specifies the backup schedule and retentions of a protection policy.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"regular": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Incremental and full backup schedules with retention. If `incremental` or `full` is set, `retention` is required. If neither is set, a default daily incremental backup with 30-day retention is used.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"incremental": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies incremental backup schedule settings.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"schedule": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Defines how frequently incremental backup runs are started. Provide the sub-schedule that matches `unit`: `minutes` → `minute_schedule`, `hours` → `hour_schedule`, `days` → `day_schedule`, `weeks` → `week_schedule` (with at least one day), `months` → `month_schedule`, `years` → `year_schedule`.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"unit": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Frequency unit for the incremental schedule.",
																					},
																					"minute_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "A simple multiplier schedule — repeat every N units.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"frequency": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "How many units between each run.",
																								},
																							},
																						},
																					},
																					"hour_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "A simple multiplier schedule — repeat every N units.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"frequency": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "How many units between each run.",
																								},
																							},
																						},
																					},
																					"day_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "A simple multiplier schedule — repeat every N units.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"frequency": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "How many units between each run.",
																								},
																							},
																						},
																					},
																					"week_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Runs on specific days of the week. At least one day must be specified.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"day_of_week": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Days of the week on which runs are started. At least one day is required.",
																									Elem: &schema.Schema{
																										Type: schema.TypeString,
																									},
																								},
																							},
																						},
																					},
																					"month_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Runs on a specific week and day within a month, or on a fixed day-of-month. Use `week_of_month` + `day_of_week` for a week-relative run (e.g. \"first Sunday\"), or `day_of_month` alone for a fixed calendar date. These two forms are mutually exclusive; `day_of_month` takes precedence when both are supplied.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"day_of_week": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Days of the week when runs are started (used with `week_of_month`). Must contain at least one entry.",
																									Elem: &schema.Schema{
																										Type: schema.TypeString,
																									},
																								},
																								"week_of_month": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Which week of the month the run falls on. Use with `day_of_week`.",
																								},
																								"day_of_month": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Exact day of the month (1-31) for the run. When set, `week_of_month` and `day_of_week` are ignored.",
																								},
																							},
																						},
																					},
																					"year_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Runs on the first or last day of the year.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"day_of_year": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Day of the year when the run starts.",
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
															"full": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies full backup schedule settings.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"schedule": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "Defines when full backup runs are started. Provide the sub-schedule that matches `unit`: `days` → `day_schedule`, `weeks` → `week_schedule` (with at least one day), `months` → `month_schedule`, `years` → `year_schedule`.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"unit": &schema.Schema{
																						Type:        schema.TypeString,
																						Computed:    true,
																						Description: "Frequency unit for the full backup schedule.",
																					},
																					"day_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "A simple multiplier schedule — repeat every N units.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"frequency": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "How many units between each run.",
																								},
																							},
																						},
																					},
																					"week_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Runs on specific days of the week. At least one day must be specified.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"day_of_week": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Days of the week on which runs are started. At least one day is required.",
																									Elem: &schema.Schema{
																										Type: schema.TypeString,
																									},
																								},
																							},
																						},
																					},
																					"month_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Runs on a specific week and day within a month, or on a fixed day-of-month. Use `week_of_month` + `day_of_week` for a week-relative run (e.g. \"first Sunday\"), or `day_of_month` alone for a fixed calendar date. These two forms are mutually exclusive; `day_of_month` takes precedence when both are supplied.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"day_of_week": &schema.Schema{
																									Type:        schema.TypeList,
																									Computed:    true,
																									Description: "Days of the week when runs are started (used with `week_of_month`). Must contain at least one entry.",
																									Elem: &schema.Schema{
																										Type: schema.TypeString,
																									},
																								},
																								"week_of_month": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Which week of the month the run falls on. Use with `day_of_week`.",
																								},
																								"day_of_month": &schema.Schema{
																									Type:        schema.TypeInt,
																									Computed:    true,
																									Description: "Exact day of the month (1-31) for the run. When set, `week_of_month` and `day_of_week` are ignored.",
																								},
																							},
																						},
																					},
																					"year_schedule": &schema.Schema{
																						Type:        schema.TypeList,
																						Computed:    true,
																						Description: "Runs on the first or last day of the year.",
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"day_of_year": &schema.Schema{
																									Type:        schema.TypeString,
																									Computed:    true,
																									Description: "Day of the year when the run starts.",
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
															"retention": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Specifies how long backup snapshots are retained.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"unit": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Retention time unit.",
																		},
																		"duration": &schema.Schema{
																			Type:        schema.TypeInt,
																			Computed:    true,
																			Description: "Number of `unit`s to retain the snapshot.",
																		},
																	},
																},
															},
														},
													},
												},
												"log": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies log backup schedule settings for database workloads.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"schedule": &schema.Schema{
																Type:        schema.TypeList,
																Computed:    true,
																Description: "Defines how frequently log backup runs are started.",
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"unit": &schema.Schema{
																			Type:        schema.TypeString,
																			Computed:    true,
																			Description: "Frequency unit for the log backup schedule.",
																		},
																		"minute_schedule": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "A simple multiplier schedule — repeat every N units.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"frequency": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "How many units between each run.",
																					},
																				},
																			},
																		},
																		"hour_schedule": &schema.Schema{
																			Type:        schema.TypeList,
																			Computed:    true,
																			Description: "A simple multiplier schedule — repeat every N units.",
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"frequency": &schema.Schema{
																						Type:        schema.TypeInt,
																						Computed:    true,
																						Description: "How many units between each run.",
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
										},
									},
									"blackout_window": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Time windows when new runs are not started.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"day": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Day of the week the blackout applies to.",
												},
												"start_time": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies a time of day used in scheduling and blackout windows.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"hour": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Hour of the day (0-23).",
															},
															"minute": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Minute of the hour (0-59).",
															},
															"timezone": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "IANA time zone name. Defaults to `America/Los_Angeles` if omitted.",
															},
														},
													},
												},
												"end_time": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies a time of day used in scheduling and blackout windows.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"hour": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Hour of the day (0-23).",
															},
															"minute": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Minute of the hour (0-59).",
															},
															"timezone": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "IANA time zone name. Defaults to `America/Los_Angeles` if omitted.",
															},
														},
													},
												},
											},
										},
									},
									"extended_retention": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Extra retention rules applied on top of regular retention.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"schedule": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Frequency at which the extended retention rule applies.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"unit": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Schedule unit for extended retention.",
															},
															"frequency": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Multiplier applied to the unit.",
															},
														},
													},
												},
												"retention": &schema.Schema{
													Type:        schema.TypeList,
													Computed:    true,
													Description: "Specifies how long backup snapshots are retained.",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"unit": &schema.Schema{
																Type:        schema.TypeString,
																Computed:    true,
																Description: "Retention time unit.",
															},
															"duration": &schema.Schema{
																Type:        schema.TypeInt,
																Computed:    true,
																Description: "Number of `unit`s to retain the snapshot.",
															},
														},
													},
												},
												"run_type": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "The backup run type this extended retention applies to.",
												},
											},
										},
									},
									"retry_options": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "Controls how failed runs are retried.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"retries": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Number of retry attempts before the run is marked failed.",
												},
												"retry_interval_mins": &schema.Schema{
													Type:        schema.TypeInt,
													Computed:    true,
													Description: "Minutes to wait between retry attempts.",
												},
											},
										},
									},
								},
							},
						},
						"scheduling_error": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Reason the workload is `failed`, when setup failed.",
						},
						"created_at": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp when this workload was created.",
						},
						"updated_at": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp of the last update to this workload.",
						},
						"completed_at": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp when `POST /migrations/{migration_id}/workloads/{workload_id}/complete` finished.",
						},
					},
				},
			},
		},
	}
}

func dataSourceIbmBrsMigrationWorkloadsRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	brsMigrationClient, err := meta.(conns.ClientSession).BrsMigrationV1()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_brs_migration_workloads", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	listWorkloadsOptions := &brsmigrationv1.ListWorkloadsOptions{}

	listWorkloadsOptions.SetBrsInstance(d.Get("brs_instance").(string))
	listWorkloadsOptions.SetMigrationID(d.Get("migration_id").(string))

	var pager *brsmigrationv1.WorkloadsPager
	pager, err = brsMigrationClient.NewWorkloadsPager(listWorkloadsOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_brs_migration_workloads", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	allItems, err := pager.GetAll()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("WorkloadsPager.GetAll() failed %s", err), "(Data) ibm_brs_migration_workloads", "read")
		log.Printf("[DEBUG] %s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(dataSourceIbmBrsMigrationWorkloadsID(d))

	mapSlice := []map[string]interface{}{}
	for _, modelItem := range allItems {
		modelMap, err := DataSourceIbmBrsMigrationWorkloadsWorkloadToMap(&modelItem) // #nosec G601
		if err != nil {
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_brs_migration_workloads", "read", "Workloads-to-map").GetDiag()
		}
		mapSlice = append(mapSlice, modelMap)
	}

	if err = d.Set("workloads", mapSlice); err != nil {
		return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting workloads %s", err), "(Data) ibm_brs_migration_workloads", "read", "workloads-set").GetDiag()
	}

	return nil
}

// dataSourceIbmBrsMigrationWorkloadsID returns a reasonable ID for the list.
func dataSourceIbmBrsMigrationWorkloadsID(d *schema.ResourceData) string {
	return time.Now().UTC().String()
}

func DataSourceIbmBrsMigrationWorkloadsWorkloadToMap(model *brsmigrationv1.Workload) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = *model.ID
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.VolumeOwnershipMap != nil {
		volumeOwnershipMap := make(map[string]interface{})
		for k, v := range model.VolumeOwnershipMap {
			volumeOwnershipMap[k] = flex.Stringify(v)
		}
		modelMap["volume_ownership_map"] = volumeOwnershipMap
	}
	modelMap["state"] = *model.State
	payloads := []map[string]interface{}{}
	for _, payloadsItem := range model.Payloads {
		payloadsItemMap, err := DataSourceIbmBrsMigrationWorkloadsWorkloadPayloadMappingToMap(&payloadsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		payloads = append(payloads, payloadsItemMap)
	}
	modelMap["payloads"] = payloads
	if model.Schedule != nil {
		scheduleMap, err := DataSourceIbmBrsMigrationWorkloadsWorkloadScheduleToMap(model.Schedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["schedule"] = []map[string]interface{}{scheduleMap}
	}
	if model.SchedulingError != nil {
		modelMap["scheduling_error"] = *model.SchedulingError
	}
	modelMap["created_at"] = model.CreatedAt.String()
	if model.UpdatedAt != nil {
		modelMap["updated_at"] = model.UpdatedAt.String()
	}
	if model.CompletedAt != nil {
		modelMap["completed_at"] = model.CompletedAt.String()
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsWorkloadPayloadMappingToMap(model *brsmigrationv1.WorkloadPayloadMapping) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = *model.ID
	modelMap["source_host_id"] = *model.SourceHostID
	modelMap["destination_host_id"] = *model.DestinationHostID
	dataSpecs := []map[string]interface{}{}
	for _, dataSpecsItem := range model.DataSpecs {
		dataSpecsItemMap, err := DataSourceIbmBrsMigrationWorkloadsDataSpecToMap(&dataSpecsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		dataSpecs = append(dataSpecs, dataSpecsItemMap)
	}
	modelMap["data_specs"] = dataSpecs
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsDataSpecToMap(model *brsmigrationv1.DataSpec) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["data_format"] = *model.DataFormat
	sourceMap, err := DataSourceIbmBrsMigrationWorkloadsDataPayloadToMap(model.Source)
	if err != nil {
		return modelMap, err
	}
	modelMap["source"] = []map[string]interface{}{sourceMap}
	destinationMap, err := DataSourceIbmBrsMigrationWorkloadsDataPayloadToMap(model.Destination)
	if err != nil {
		return modelMap, err
	}
	modelMap["destination"] = []map[string]interface{}{destinationMap}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsDataPayloadToMap(model *brsmigrationv1.DataPayload) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.VolumeID != nil {
		modelMap["volume_id"] = *model.VolumeID
	}
	if model.Type != nil {
		modelMap["type"] = *model.Type
	}
	if model.Path != nil {
		modelMap["path"] = *model.Path
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsWorkloadScheduleToMap(model *brsmigrationv1.WorkloadSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.Description != nil {
		modelMap["description"] = *model.Description
	}
	backupPolicyMap, err := DataSourceIbmBrsMigrationWorkloadsBackupPolicyToMap(model.BackupPolicy)
	if err != nil {
		return modelMap, err
	}
	modelMap["backup_policy"] = []map[string]interface{}{backupPolicyMap}
	blackoutWindow := []map[string]interface{}{}
	for _, blackoutWindowItem := range model.BlackoutWindow {
		blackoutWindowItemMap, err := DataSourceIbmBrsMigrationWorkloadsBlackoutWindowToMap(&blackoutWindowItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		blackoutWindow = append(blackoutWindow, blackoutWindowItemMap)
	}
	modelMap["blackout_window"] = blackoutWindow
	extendedRetention := []map[string]interface{}{}
	for _, extendedRetentionItem := range model.ExtendedRetention {
		extendedRetentionItemMap, err := DataSourceIbmBrsMigrationWorkloadsExtendedRetentionPolicyToMap(&extendedRetentionItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		extendedRetention = append(extendedRetention, extendedRetentionItemMap)
	}
	modelMap["extended_retention"] = extendedRetention
	if model.RetryOptions != nil {
		retryOptionsMap, err := DataSourceIbmBrsMigrationWorkloadsRetryOptionsToMap(model.RetryOptions)
		if err != nil {
			return modelMap, err
		}
		modelMap["retry_options"] = []map[string]interface{}{retryOptionsMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsBackupPolicyToMap(model *brsmigrationv1.BackupPolicy) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	regularMap, err := DataSourceIbmBrsMigrationWorkloadsRegularBackupPolicyToMap(model.Regular)
	if err != nil {
		return modelMap, err
	}
	modelMap["regular"] = []map[string]interface{}{regularMap}
	if model.Log != nil {
		logMap, err := DataSourceIbmBrsMigrationWorkloadsLogBackupPolicyToMap(model.Log)
		if err != nil {
			return modelMap, err
		}
		modelMap["log"] = []map[string]interface{}{logMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsRegularBackupPolicyToMap(model *brsmigrationv1.RegularBackupPolicy) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Incremental != nil {
		incrementalMap, err := DataSourceIbmBrsMigrationWorkloadsIncrementalBackupPolicyToMap(model.Incremental)
		if err != nil {
			return modelMap, err
		}
		modelMap["incremental"] = []map[string]interface{}{incrementalMap}
	}
	if model.Full != nil {
		fullMap, err := DataSourceIbmBrsMigrationWorkloadsFullBackupPolicyToMap(model.Full)
		if err != nil {
			return modelMap, err
		}
		modelMap["full"] = []map[string]interface{}{fullMap}
	}
	if model.Retention != nil {
		retentionMap, err := DataSourceIbmBrsMigrationWorkloadsRetentionToMap(model.Retention)
		if err != nil {
			return modelMap, err
		}
		modelMap["retention"] = []map[string]interface{}{retentionMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsIncrementalBackupPolicyToMap(model *brsmigrationv1.IncrementalBackupPolicy) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	scheduleMap, err := DataSourceIbmBrsMigrationWorkloadsIncrementalScheduleToMap(model.Schedule)
	if err != nil {
		return modelMap, err
	}
	modelMap["schedule"] = []map[string]interface{}{scheduleMap}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsIncrementalScheduleToMap(model *brsmigrationv1.IncrementalSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["unit"] = *model.Unit
	if model.MinuteSchedule != nil {
		minuteScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model.MinuteSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["minute_schedule"] = []map[string]interface{}{minuteScheduleMap}
	}
	if model.HourSchedule != nil {
		hourScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model.HourSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["hour_schedule"] = []map[string]interface{}{hourScheduleMap}
	}
	if model.DaySchedule != nil {
		dayScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model.DaySchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["day_schedule"] = []map[string]interface{}{dayScheduleMap}
	}
	if model.WeekSchedule != nil {
		weekScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsWeekScheduleToMap(model.WeekSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["week_schedule"] = []map[string]interface{}{weekScheduleMap}
	}
	if model.MonthSchedule != nil {
		monthScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsMonthScheduleToMap(model.MonthSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["month_schedule"] = []map[string]interface{}{monthScheduleMap}
	}
	if model.YearSchedule != nil {
		yearScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsYearScheduleToMap(model.YearSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["year_schedule"] = []map[string]interface{}{yearScheduleMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model *brsmigrationv1.FrequencySchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["frequency"] = flex.IntValue(model.Frequency)
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsWeekScheduleToMap(model *brsmigrationv1.WeekSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["day_of_week"] = model.DayOfWeek
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsMonthScheduleToMap(model *brsmigrationv1.MonthSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["day_of_week"] = model.DayOfWeek
	modelMap["week_of_month"] = *model.WeekOfMonth
	if model.DayOfMonth != nil {
		modelMap["day_of_month"] = flex.IntValue(model.DayOfMonth)
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsYearScheduleToMap(model *brsmigrationv1.YearSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["day_of_year"] = *model.DayOfYear
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsFullBackupPolicyToMap(model *brsmigrationv1.FullBackupPolicy) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Schedule != nil {
		scheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFullScheduleToMap(model.Schedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["schedule"] = []map[string]interface{}{scheduleMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsFullScheduleToMap(model *brsmigrationv1.FullSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["unit"] = *model.Unit
	if model.DaySchedule != nil {
		dayScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model.DaySchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["day_schedule"] = []map[string]interface{}{dayScheduleMap}
	}
	if model.WeekSchedule != nil {
		weekScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsWeekScheduleToMap(model.WeekSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["week_schedule"] = []map[string]interface{}{weekScheduleMap}
	}
	if model.MonthSchedule != nil {
		monthScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsMonthScheduleToMap(model.MonthSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["month_schedule"] = []map[string]interface{}{monthScheduleMap}
	}
	if model.YearSchedule != nil {
		yearScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsYearScheduleToMap(model.YearSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["year_schedule"] = []map[string]interface{}{yearScheduleMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsRetentionToMap(model *brsmigrationv1.Retention) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["unit"] = *model.Unit
	modelMap["duration"] = flex.IntValue(model.Duration)
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsLogBackupPolicyToMap(model *brsmigrationv1.LogBackupPolicy) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Schedule != nil {
		scheduleMap, err := DataSourceIbmBrsMigrationWorkloadsLogScheduleToMap(model.Schedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["schedule"] = []map[string]interface{}{scheduleMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsLogScheduleToMap(model *brsmigrationv1.LogSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["unit"] = *model.Unit
	if model.MinuteSchedule != nil {
		minuteScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model.MinuteSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["minute_schedule"] = []map[string]interface{}{minuteScheduleMap}
	}
	if model.HourSchedule != nil {
		hourScheduleMap, err := DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model.HourSchedule)
		if err != nil {
			return modelMap, err
		}
		modelMap["hour_schedule"] = []map[string]interface{}{hourScheduleMap}
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsBlackoutWindowToMap(model *brsmigrationv1.BlackoutWindow) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["day"] = *model.Day
	startTimeMap, err := DataSourceIbmBrsMigrationWorkloadsTimeOfDayToMap(model.StartTime)
	if err != nil {
		return modelMap, err
	}
	modelMap["start_time"] = []map[string]interface{}{startTimeMap}
	endTimeMap, err := DataSourceIbmBrsMigrationWorkloadsTimeOfDayToMap(model.EndTime)
	if err != nil {
		return modelMap, err
	}
	modelMap["end_time"] = []map[string]interface{}{endTimeMap}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsTimeOfDayToMap(model *brsmigrationv1.TimeOfDay) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["hour"] = flex.IntValue(model.Hour)
	modelMap["minute"] = flex.IntValue(model.Minute)
	if model.Timezone != nil {
		modelMap["timezone"] = *model.Timezone
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsExtendedRetentionPolicyToMap(model *brsmigrationv1.ExtendedRetentionPolicy) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	scheduleMap, err := DataSourceIbmBrsMigrationWorkloadsExtendedRetentionScheduleToMap(model.Schedule)
	if err != nil {
		return modelMap, err
	}
	modelMap["schedule"] = []map[string]interface{}{scheduleMap}
	retentionMap, err := DataSourceIbmBrsMigrationWorkloadsRetentionToMap(model.Retention)
	if err != nil {
		return modelMap, err
	}
	modelMap["retention"] = []map[string]interface{}{retentionMap}
	modelMap["run_type"] = *model.RunType
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsExtendedRetentionScheduleToMap(model *brsmigrationv1.ExtendedRetentionSchedule) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["unit"] = *model.Unit
	if model.Frequency != nil {
		modelMap["frequency"] = flex.IntValue(model.Frequency)
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationWorkloadsRetryOptionsToMap(model *brsmigrationv1.RetryOptions) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Retries != nil {
		modelMap["retries"] = flex.IntValue(model.Retries)
	}
	if model.RetryIntervalMins != nil {
		modelMap["retry_interval_mins"] = flex.IntValue(model.RetryIntervalMins)
	}
	return modelMap, nil
}
