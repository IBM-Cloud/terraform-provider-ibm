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

func DataSourceIbmBrsMigrationVolumes() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIbmBrsMigrationVolumesRead,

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
			"env": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by infrastructure environment.",
			},
			"storage_type": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by storage type.",
			},
			"migrated": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Filter by migration status.",
			},
			"volumes": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The list of registered volumes on this page.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Migration service volume ID (vol-{uuid4} format).",
						},
						"env": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Infrastructure environment this volume belongs to.",
						},
						"storage_type": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Storage type of the volume.",
						},
						"attachment_state": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Whether the volume is attached to at least one host.",
						},
						"storage": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Storage details. The shape depends on `env` and `storage_type`.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"global_identifier": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Volume ID in IBM Cloud.",
									},
									"name": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Human-readable name of the volume as set in IBM Cloud.",
									},
									"capacity_gib": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Provisioned capacity in gibibytes (GiB).",
									},
									"iops": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Maximum I/O operations per second. Not present when not reported for the volume type.",
									},
									"profile": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Volume profile or tier.",
									},
									"lifecycle_state": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Lifecycle state of the volume.",
									},
									"encryption": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Encryption type of the volume, `provider_managed` or `user_managed`.",
									},
									"throughput_mbps": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Description: "Maximum throughput in Mbps. Not present when not applicable.",
									},
									"source_paths": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "NFS mount paths of a file volume. Empty for block, SAN, and local volumes. VPC file volumes have one entry per mount target.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"path": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "NFS mount path (host:/export format).",
												},
												"vpc_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "VPC ID of this mount path. Present for VPC file volumes only.",
												},
												"mount_target_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    true,
													Description: "Mount target ID of this mount path. Present for VPC file volumes only.",
												},
											},
										},
									},
									"datacenter": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Classic datacenter slug where this volume is provisioned (e.g. dal10).",
									},
									"iscsi_target_ips": &schema.Schema{
										Type:        schema.TypeList,
										Computed:    true,
										Description: "iSCSI portal IP addresses. Populated for Classic block (iSCSI) volumes only.",
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"region": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "VPC region (e.g. us-south).",
									},
									"zone": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "VPC zone (e.g. us-south-1).",
									},
									"crn": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "IBM Cloud CRN for this VPC volume.",
									},
									"resource_group_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "ID of the IBM Cloud resource group this volume belongs to.",
									},
									"replication_role": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Replication role of the file share: `none`, `source`, or `replica`.",
									},
									"access_control_mode": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Access control mode of the file share: `security_group` or `vpc`. `none` when not applicable.",
									},
									"availability_mode": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Availability scope of the file share: `regional` or `zonal`. `none` when not applicable.",
									},
								},
							},
						},
						"host_attachments": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Per-host attachment records for this volume.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"host_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Migration service host ID (host-{uuid4} format).",
									},
									"mount_path": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "OS-level mount path of the volume on this host (e.g. /mnt/data).",
									},
									"type": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "The filesystem type of this volume on the host (e.g. ext4, xfs, nfs4).",
									},
									"block_device": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Block device path on this host. Present for block/local volumes; empty for file/NFS.",
									},
									"device_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Device identifier of the volume on this host. Not present for all volume types. Populated by infrastructure discovery; read-only. Must start with a letter or digit and contain only letters, digits, `-` and `_`. Classic SAN and local volumes use a numeric disk slot index (0-25).",
									},
								},
							},
						},
						"migrated": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Set to true when the workload that includes this volume has been completed.",
						},
						"workload_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the workload this volume is associated with.",
						},
						"registered_at": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp when this volume was registered in the Migration API.",
						},
					},
				},
			},
		},
	}
}

func dataSourceIbmBrsMigrationVolumesRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	brsMigrationClient, err := meta.(conns.ClientSession).BrsMigrationV1()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_brs_migration_volumes", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	listVolumesOptions := &brsmigrationv1.ListVolumesOptions{}

	listVolumesOptions.SetBrsInstance(d.Get("brs_instance").(string))
	listVolumesOptions.SetMigrationID(d.Get("migration_id").(string))
	if _, ok := d.GetOk("env"); ok {
		listVolumesOptions.SetEnv(d.Get("env").(string))
	}
	if _, ok := d.GetOk("storage_type"); ok {
		listVolumesOptions.SetStorageType(d.Get("storage_type").(string))
	}
	if _, ok := d.GetOk("migrated"); ok {
		listVolumesOptions.SetMigrated(d.Get("migrated").(bool))
	}

	var pager *brsmigrationv1.VolumesPager
	pager, err = brsMigrationClient.NewVolumesPager(listVolumesOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_brs_migration_volumes", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	allItems, err := pager.GetAll()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("VolumesPager.GetAll() failed %s", err), "(Data) ibm_brs_migration_volumes", "read")
		log.Printf("[DEBUG] %s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(dataSourceIbmBrsMigrationVolumesID(d))

	mapSlice := []map[string]interface{}{}
	for _, modelItem := range allItems {
		modelMap, err := DataSourceIbmBrsMigrationVolumesVolumeToMap(&modelItem) // #nosec G601
		if err != nil {
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_brs_migration_volumes", "read", "Volumes-to-map").GetDiag()
		}
		mapSlice = append(mapSlice, modelMap)
	}

	if err = d.Set("volumes", mapSlice); err != nil {
		return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting volumes %s", err), "(Data) ibm_brs_migration_volumes", "read", "volumes-set").GetDiag()
	}

	return nil
}

// dataSourceIbmBrsMigrationVolumesID returns a reasonable ID for the list.
func dataSourceIbmBrsMigrationVolumesID(d *schema.ResourceData) string {
	return time.Now().UTC().String()
}

func DataSourceIbmBrsMigrationVolumesVolumeToMap(model *brsmigrationv1.Volume) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["id"] = *model.ID
	modelMap["env"] = *model.Env
	modelMap["storage_type"] = *model.StorageType
	modelMap["attachment_state"] = *model.AttachmentState
	storageMap, err := DataSourceIbmBrsMigrationVolumesVolumeStorageToMap(model.Storage)
	if err != nil {
		return modelMap, err
	}
	modelMap["storage"] = []map[string]interface{}{storageMap}
	hostAttachments := []map[string]interface{}{}
	for _, hostAttachmentsItem := range model.HostAttachments {
		hostAttachmentsItemMap, err := DataSourceIbmBrsMigrationVolumesHostAttachmentToMap(&hostAttachmentsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		hostAttachments = append(hostAttachments, hostAttachmentsItemMap)
	}
	modelMap["host_attachments"] = hostAttachments
	modelMap["migrated"] = *model.Migrated
	if model.WorkloadID != nil {
		modelMap["workload_id"] = *model.WorkloadID
	}
	modelMap["registered_at"] = model.RegisteredAt.String()
	return modelMap, nil
}

func DataSourceIbmBrsMigrationVolumesVolumeStorageToMap(model brsmigrationv1.VolumeStorageIntf) (map[string]interface{}, error) {
	if _, ok := model.(*brsmigrationv1.VolumeStorageClassicVolumeStorageDetails); ok {
		return DataSourceIbmBrsMigrationVolumesVolumeStorageClassicVolumeStorageDetailsToMap(model.(*brsmigrationv1.VolumeStorageClassicVolumeStorageDetails))
	} else if _, ok := model.(*brsmigrationv1.VolumeStorageVPCVolumeStorageDetails); ok {
		return DataSourceIbmBrsMigrationVolumesVolumeStorageVPCVolumeStorageDetailsToMap(model.(*brsmigrationv1.VolumeStorageVPCVolumeStorageDetails))
	} else if _, ok := model.(*brsmigrationv1.VolumeStorage); ok {
		modelMap := make(map[string]interface{})
		model := model.(*brsmigrationv1.VolumeStorage)
		if model.GlobalIdentifier != nil {
			modelMap["global_identifier"] = *model.GlobalIdentifier
		}
		if model.Name != nil {
			modelMap["name"] = *model.Name
		}
		if model.CapacityGib != nil {
			modelMap["capacity_gib"] = flex.IntValue(model.CapacityGib)
		}
		if model.Iops != nil {
			modelMap["iops"] = flex.IntValue(model.Iops)
		}
		if model.Profile != nil {
			modelMap["profile"] = *model.Profile
		}
		if model.LifecycleState != nil {
			modelMap["lifecycle_state"] = *model.LifecycleState
		}
		if model.Encryption != nil {
			modelMap["encryption"] = *model.Encryption
		}
		if model.ThroughputMbps != nil {
			modelMap["throughput_mbps"] = flex.IntValue(model.ThroughputMbps)
		}
		if model.SourcePaths != nil {
			sourcePaths := []map[string]interface{}{}
			for _, sourcePathsItem := range model.SourcePaths {
				sourcePathsItemMap, err := DataSourceIbmBrsMigrationVolumesSourcePathToMap(&sourcePathsItem) // #nosec G601
				if err != nil {
					return modelMap, err
				}
				sourcePaths = append(sourcePaths, sourcePathsItemMap)
			}
			modelMap["source_paths"] = sourcePaths
		}
		if model.Datacenter != nil {
			modelMap["datacenter"] = *model.Datacenter
		}
		if model.IscsiTargetIps != nil {
			modelMap["iscsi_target_ips"] = model.IscsiTargetIps
		}
		if model.Region != nil {
			modelMap["region"] = *model.Region
		}
		if model.Zone != nil {
			modelMap["zone"] = *model.Zone
		}
		if model.Crn != nil {
			modelMap["crn"] = *model.Crn
		}
		if model.ResourceGroupID != nil {
			modelMap["resource_group_id"] = *model.ResourceGroupID
		}
		if model.ReplicationRole != nil {
			modelMap["replication_role"] = *model.ReplicationRole
		}
		if model.AccessControlMode != nil {
			modelMap["access_control_mode"] = *model.AccessControlMode
		}
		if model.AvailabilityMode != nil {
			modelMap["availability_mode"] = *model.AvailabilityMode
		}
		return modelMap, nil
	} else {
		return nil, fmt.Errorf("Unrecognized brsmigrationv1.VolumeStorageIntf subtype encountered")
	}
}

func DataSourceIbmBrsMigrationVolumesSourcePathToMap(model *brsmigrationv1.SourcePath) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["path"] = *model.Path
	if model.VpcID != nil {
		modelMap["vpc_id"] = *model.VpcID
	}
	if model.MountTargetID != nil {
		modelMap["mount_target_id"] = *model.MountTargetID
	}
	return modelMap, nil
}

func DataSourceIbmBrsMigrationVolumesVolumeStorageClassicVolumeStorageDetailsToMap(model *brsmigrationv1.VolumeStorageClassicVolumeStorageDetails) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["global_identifier"] = *model.GlobalIdentifier
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.CapacityGib != nil {
		modelMap["capacity_gib"] = flex.IntValue(model.CapacityGib)
	}
	if model.Iops != nil {
		modelMap["iops"] = flex.IntValue(model.Iops)
	}
	if model.Profile != nil {
		modelMap["profile"] = *model.Profile
	}
	modelMap["lifecycle_state"] = *model.LifecycleState
	if model.Encryption != nil {
		modelMap["encryption"] = *model.Encryption
	}
	if model.ThroughputMbps != nil {
		modelMap["throughput_mbps"] = flex.IntValue(model.ThroughputMbps)
	}
	sourcePaths := []map[string]interface{}{}
	for _, sourcePathsItem := range model.SourcePaths {
		sourcePathsItemMap, err := DataSourceIbmBrsMigrationVolumesSourcePathToMap(&sourcePathsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		sourcePaths = append(sourcePaths, sourcePathsItemMap)
	}
	modelMap["source_paths"] = sourcePaths
	modelMap["datacenter"] = *model.Datacenter
	modelMap["iscsi_target_ips"] = model.IscsiTargetIps
	return modelMap, nil
}

func DataSourceIbmBrsMigrationVolumesVolumeStorageVPCVolumeStorageDetailsToMap(model *brsmigrationv1.VolumeStorageVPCVolumeStorageDetails) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["global_identifier"] = *model.GlobalIdentifier
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.CapacityGib != nil {
		modelMap["capacity_gib"] = flex.IntValue(model.CapacityGib)
	}
	if model.Iops != nil {
		modelMap["iops"] = flex.IntValue(model.Iops)
	}
	if model.Profile != nil {
		modelMap["profile"] = *model.Profile
	}
	modelMap["lifecycle_state"] = *model.LifecycleState
	if model.Encryption != nil {
		modelMap["encryption"] = *model.Encryption
	}
	if model.ThroughputMbps != nil {
		modelMap["throughput_mbps"] = flex.IntValue(model.ThroughputMbps)
	}
	sourcePaths := []map[string]interface{}{}
	for _, sourcePathsItem := range model.SourcePaths {
		sourcePathsItemMap, err := DataSourceIbmBrsMigrationVolumesSourcePathToMap(&sourcePathsItem) // #nosec G601
		if err != nil {
			return modelMap, err
		}
		sourcePaths = append(sourcePaths, sourcePathsItemMap)
	}
	modelMap["source_paths"] = sourcePaths
	modelMap["region"] = *model.Region
	modelMap["zone"] = *model.Zone
	if model.Crn != nil {
		modelMap["crn"] = *model.Crn
	}
	if model.ResourceGroupID != nil {
		modelMap["resource_group_id"] = *model.ResourceGroupID
	}
	modelMap["replication_role"] = *model.ReplicationRole
	modelMap["access_control_mode"] = *model.AccessControlMode
	modelMap["availability_mode"] = *model.AvailabilityMode
	return modelMap, nil
}

func DataSourceIbmBrsMigrationVolumesHostAttachmentToMap(model *brsmigrationv1.HostAttachment) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	modelMap["host_id"] = *model.HostID
	if model.MountPath != nil {
		modelMap["mount_path"] = *model.MountPath
	}
	if model.Type != nil {
		modelMap["type"] = *model.Type
	}
	if model.BlockDevice != nil {
		modelMap["block_device"] = *model.BlockDevice
	}
	if model.DeviceID != nil {
		modelMap["device_id"] = *model.DeviceID
	}
	return modelMap, nil
}
