// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

/*
 * IBM OpenAPI Terraform Generator Version: 3.114.3-943fbc81-20260603-173645
 */

package brsmigration_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/brsmigration"
	. "github.com/IBM-Cloud/terraform-provider-ibm/ibm/unittest"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/stretchr/testify/assert"
)

func TestAccIbmBrsMigrationWorkloadsDataSourceBasic(t *testing.T) {
	workloadBrsInstance := fmt.Sprintf("tf_brs_instance_%d", acctest.RandIntRange(10, 100))
	workloadMigrationID := fmt.Sprintf("tf_migration_id_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBrsMigrationWorkloadsDataSourceConfigBasic(workloadBrsInstance, workloadMigrationID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "brs_instance"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "migration_id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.#"),
				),
			},
		},
	})
}

func TestAccIbmBrsMigrationWorkloadsDataSourceAllArgs(t *testing.T) {
	workloadBrsInstance := fmt.Sprintf("tf_brs_instance_%d", acctest.RandIntRange(10, 100))
	workloadMigrationID := fmt.Sprintf("tf_migration_id_%d", acctest.RandIntRange(10, 100))
	workloadName := fmt.Sprintf("tf_name_%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIbmBrsMigrationWorkloadsDataSourceConfig(workloadBrsInstance, workloadMigrationID, workloadName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "brs_instance"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "migration_id"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.#"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.id"),
					resource.TestCheckResourceAttr("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.name", workloadName),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.state"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.scheduling_error"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.created_at"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.updated_at"),
					resource.TestCheckResourceAttrSet("data.ibm_brs_migration_workloads.brs_migration_workloads_instance", "workloads.0.completed_at"),
				),
			},
		},
	})
}

func testAccCheckIbmBrsMigrationWorkloadsDataSourceConfigBasic(workloadBrsInstance string, workloadMigrationID string) string {
	return fmt.Sprintf(`
		resource "ibm_brs_migration_workload" "brs_migration_workload_instance" {
			brs_instance = "%s"
			migration_id = "%s"
			payloads {
				id = "pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
				source_host_id = "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				destination_host_id = "host-b2c3d4e5-f6a7-8901-bcde-f01234567890"
				data_specs {
					data_format = "file_system"
					source {
						volume_id = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
						type = "ext4"
						path = "/mnt/data"
					}
					destination {
						volume_id = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
						type = "ext4"
						path = "/mnt/data"
					}
				}
			}
		}

		data "ibm_brs_migration_workloads" "brs_migration_workloads_instance" {
			brs_instance = ibm_brs_migration_workload.brs_migration_workload_instance.brs_instance
			migration_id = ibm_brs_migration_workload.brs_migration_workload_instance.migration_id
		}
	`, workloadBrsInstance, workloadMigrationID)
}

func testAccCheckIbmBrsMigrationWorkloadsDataSourceConfig(workloadBrsInstance string, workloadMigrationID string, workloadName string) string {
	return fmt.Sprintf(`
		resource "ibm_brs_migration_workload" "brs_migration_workload_instance" {
			brs_instance = "%s"
			migration_id = "%s"
			name = "%s"
			payloads {
				id = "pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
				source_host_id = "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				destination_host_id = "host-b2c3d4e5-f6a7-8901-bcde-f01234567890"
				data_specs {
					data_format = "file_system"
					source {
						volume_id = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
						type = "ext4"
						path = "/mnt/data"
					}
					destination {
						volume_id = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
						type = "ext4"
						path = "/mnt/data"
					}
				}
			}
		}

		data "ibm_brs_migration_workloads" "brs_migration_workloads_instance" {
			brs_instance = ibm_brs_migration_workload.brs_migration_workload_instance.brs_instance
			migration_id = ibm_brs_migration_workload.brs_migration_workload_instance.migration_id
		}
	`, workloadBrsInstance, workloadMigrationID, workloadName)
}

func TestDataSourceIbmBrsMigrationWorkloadsWorkloadToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		dataPayloadModel := make(map[string]interface{})
		dataPayloadModel["volume_id"] = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		dataPayloadModel["type"] = "ext4"
		dataPayloadModel["path"] = "/mnt/data"

		dataSpecModel := make(map[string]interface{})
		dataSpecModel["data_format"] = "file_system"
		dataSpecModel["source"] = []map[string]interface{}{dataPayloadModel}
		dataSpecModel["destination"] = []map[string]interface{}{dataPayloadModel}

		workloadPayloadMappingModel := make(map[string]interface{})
		workloadPayloadMappingModel["id"] = "pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
		workloadPayloadMappingModel["source_host_id"] = "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		workloadPayloadMappingModel["destination_host_id"] = "host-b2c3d4e5-f6a7-8901-bcde-f01234567890"
		workloadPayloadMappingModel["data_specs"] = []map[string]interface{}{dataSpecModel}

		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		incrementalScheduleModel := make(map[string]interface{})
		incrementalScheduleModel["unit"] = "minutes"
		incrementalScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		incrementalScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		incrementalScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		incrementalBackupPolicyModel := make(map[string]interface{})
		incrementalBackupPolicyModel["schedule"] = []map[string]interface{}{incrementalScheduleModel}

		fullScheduleModel := make(map[string]interface{})
		fullScheduleModel["unit"] = "days"
		fullScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		fullScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		fullScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		fullScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		fullBackupPolicyModel := make(map[string]interface{})
		fullBackupPolicyModel["schedule"] = []map[string]interface{}{fullScheduleModel}

		retentionModel := make(map[string]interface{})
		retentionModel["unit"] = "days"
		retentionModel["duration"] = int(1)

		regularBackupPolicyModel := make(map[string]interface{})
		regularBackupPolicyModel["incremental"] = []map[string]interface{}{incrementalBackupPolicyModel}
		regularBackupPolicyModel["full"] = []map[string]interface{}{fullBackupPolicyModel}
		regularBackupPolicyModel["retention"] = []map[string]interface{}{retentionModel}

		logScheduleModel := make(map[string]interface{})
		logScheduleModel["unit"] = "minutes"
		logScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		logScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}

		logBackupPolicyModel := make(map[string]interface{})
		logBackupPolicyModel["schedule"] = []map[string]interface{}{logScheduleModel}

		backupPolicyModel := make(map[string]interface{})
		backupPolicyModel["regular"] = []map[string]interface{}{regularBackupPolicyModel}
		backupPolicyModel["log"] = []map[string]interface{}{logBackupPolicyModel}

		timeOfDayModel := make(map[string]interface{})
		timeOfDayModel["hour"] = int(0)
		timeOfDayModel["minute"] = int(0)
		timeOfDayModel["timezone"] = "America/New_York"

		blackoutWindowModel := make(map[string]interface{})
		blackoutWindowModel["day"] = "sunday"
		blackoutWindowModel["start_time"] = []map[string]interface{}{timeOfDayModel}
		blackoutWindowModel["end_time"] = []map[string]interface{}{timeOfDayModel}

		extendedRetentionScheduleModel := make(map[string]interface{})
		extendedRetentionScheduleModel["unit"] = "runs"
		extendedRetentionScheduleModel["frequency"] = int(1)

		extendedRetentionPolicyModel := make(map[string]interface{})
		extendedRetentionPolicyModel["schedule"] = []map[string]interface{}{extendedRetentionScheduleModel}
		extendedRetentionPolicyModel["retention"] = []map[string]interface{}{retentionModel}
		extendedRetentionPolicyModel["run_type"] = "regular"

		retryOptionsModel := make(map[string]interface{})
		retryOptionsModel["retries"] = int(0)
		retryOptionsModel["retry_interval_mins"] = int(1)

		workloadScheduleModel := make(map[string]interface{})
		workloadScheduleModel["name"] = "daily-incremental-weekly-full"
		workloadScheduleModel["description"] = "Daily incremental with weekly full backup and 30-day retention"
		workloadScheduleModel["backup_policy"] = []map[string]interface{}{backupPolicyModel}
		workloadScheduleModel["blackout_window"] = []map[string]interface{}{blackoutWindowModel}
		workloadScheduleModel["extended_retention"] = []map[string]interface{}{extendedRetentionPolicyModel}
		workloadScheduleModel["retry_options"] = []map[string]interface{}{retryOptionsModel}

		model := make(map[string]interface{})
		model["id"] = "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		model["name"] = "prod-to-vpc-migration"
		model["volume_ownership_map"] = map[string]interface{}{"key1": "testString"}
		model["state"] = "created"
		model["payloads"] = []map[string]interface{}{workloadPayloadMappingModel}
		model["schedule"] = []map[string]interface{}{workloadScheduleModel}
		model["scheduling_error"] = "BRS protection group creation failed: policy not found"
		model["created_at"] = "2019-01-01T12:00:00.000Z"
		model["updated_at"] = "2019-01-01T12:00:00.000Z"
		model["completed_at"] = "2019-01-01T12:00:00.000Z"

		assert.Equal(t, result, model)
	}

	dataPayloadModel := new(brsmigrationv1.DataPayload)
	dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
	dataPayloadModel.Type = core.StringPtr("ext4")
	dataPayloadModel.Path = core.StringPtr("/mnt/data")

	dataSpecModel := new(brsmigrationv1.DataSpec)
	dataSpecModel.DataFormat = core.StringPtr("file_system")
	dataSpecModel.Source = dataPayloadModel
	dataSpecModel.Destination = dataPayloadModel

	workloadPayloadMappingModel := new(brsmigrationv1.WorkloadPayloadMapping)
	workloadPayloadMappingModel.ID = core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")
	workloadPayloadMappingModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	workloadPayloadMappingModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
	workloadPayloadMappingModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
	incrementalScheduleModel.Unit = core.StringPtr("minutes")
	incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
	incrementalScheduleModel.HourSchedule = frequencyScheduleModel
	incrementalScheduleModel.DaySchedule = frequencyScheduleModel
	incrementalScheduleModel.WeekSchedule = weekScheduleModel
	incrementalScheduleModel.MonthSchedule = monthScheduleModel
	incrementalScheduleModel.YearSchedule = yearScheduleModel

	incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
	incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

	fullScheduleModel := new(brsmigrationv1.FullSchedule)
	fullScheduleModel.Unit = core.StringPtr("days")
	fullScheduleModel.DaySchedule = frequencyScheduleModel
	fullScheduleModel.WeekSchedule = weekScheduleModel
	fullScheduleModel.MonthSchedule = monthScheduleModel
	fullScheduleModel.YearSchedule = yearScheduleModel

	fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
	fullBackupPolicyModel.Schedule = fullScheduleModel

	retentionModel := new(brsmigrationv1.Retention)
	retentionModel.Unit = core.StringPtr("days")
	retentionModel.Duration = core.Int64Ptr(int64(1))

	regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
	regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
	regularBackupPolicyModel.Full = fullBackupPolicyModel
	regularBackupPolicyModel.Retention = retentionModel

	logScheduleModel := new(brsmigrationv1.LogSchedule)
	logScheduleModel.Unit = core.StringPtr("minutes")
	logScheduleModel.MinuteSchedule = frequencyScheduleModel
	logScheduleModel.HourSchedule = frequencyScheduleModel

	logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
	logBackupPolicyModel.Schedule = logScheduleModel

	backupPolicyModel := new(brsmigrationv1.BackupPolicy)
	backupPolicyModel.Regular = regularBackupPolicyModel
	backupPolicyModel.Log = logBackupPolicyModel

	timeOfDayModel := new(brsmigrationv1.TimeOfDay)
	timeOfDayModel.Hour = core.Int64Ptr(int64(0))
	timeOfDayModel.Minute = core.Int64Ptr(int64(0))
	timeOfDayModel.Timezone = core.StringPtr("America/New_York")

	blackoutWindowModel := new(brsmigrationv1.BlackoutWindow)
	blackoutWindowModel.Day = core.StringPtr("sunday")
	blackoutWindowModel.StartTime = timeOfDayModel
	blackoutWindowModel.EndTime = timeOfDayModel

	extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
	extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
	extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))

	extendedRetentionPolicyModel := new(brsmigrationv1.ExtendedRetentionPolicy)
	extendedRetentionPolicyModel.Schedule = extendedRetentionScheduleModel
	extendedRetentionPolicyModel.Retention = retentionModel
	extendedRetentionPolicyModel.RunType = core.StringPtr("regular")

	retryOptionsModel := new(brsmigrationv1.RetryOptions)
	retryOptionsModel.Retries = core.Int64Ptr(int64(0))
	retryOptionsModel.RetryIntervalMins = core.Int64Ptr(int64(1))

	workloadScheduleModel := new(brsmigrationv1.WorkloadSchedule)
	workloadScheduleModel.Name = core.StringPtr("daily-incremental-weekly-full")
	workloadScheduleModel.Description = core.StringPtr("Daily incremental with weekly full backup and 30-day retention")
	workloadScheduleModel.BackupPolicy = backupPolicyModel
	workloadScheduleModel.BlackoutWindow = []brsmigrationv1.BlackoutWindow{*blackoutWindowModel}
	workloadScheduleModel.ExtendedRetention = []brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel}
	workloadScheduleModel.RetryOptions = retryOptionsModel

	model := new(brsmigrationv1.Workload)
	model.ID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	model.Name = core.StringPtr("prod-to-vpc-migration")
	model.VolumeOwnershipMap = map[string]string{"key1": "testString"}
	model.State = core.StringPtr("created")
	model.Payloads = []brsmigrationv1.WorkloadPayloadMapping{*workloadPayloadMappingModel}
	model.Schedule = workloadScheduleModel
	model.SchedulingError = core.StringPtr("BRS protection group creation failed: policy not found")
	model.CreatedAt = CreateMockDateTime("2019-01-01T12:00:00.000Z")
	model.UpdatedAt = CreateMockDateTime("2019-01-01T12:00:00.000Z")
	model.CompletedAt = CreateMockDateTime("2019-01-01T12:00:00.000Z")

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsWorkloadToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsWorkloadPayloadMappingToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		dataPayloadModel := make(map[string]interface{})
		dataPayloadModel["volume_id"] = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		dataPayloadModel["type"] = "ext4"
		dataPayloadModel["path"] = "/mnt/data"

		dataSpecModel := make(map[string]interface{})
		dataSpecModel["data_format"] = "file_system"
		dataSpecModel["source"] = []map[string]interface{}{dataPayloadModel}
		dataSpecModel["destination"] = []map[string]interface{}{dataPayloadModel}

		model := make(map[string]interface{})
		model["id"] = "pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
		model["source_host_id"] = "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		model["destination_host_id"] = "host-b2c3d4e5-f6a7-8901-bcde-f01234567890"
		model["data_specs"] = []map[string]interface{}{dataSpecModel}

		assert.Equal(t, result, model)
	}

	dataPayloadModel := new(brsmigrationv1.DataPayload)
	dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
	dataPayloadModel.Type = core.StringPtr("ext4")
	dataPayloadModel.Path = core.StringPtr("/mnt/data")

	dataSpecModel := new(brsmigrationv1.DataSpec)
	dataSpecModel.DataFormat = core.StringPtr("file_system")
	dataSpecModel.Source = dataPayloadModel
	dataSpecModel.Destination = dataPayloadModel

	model := new(brsmigrationv1.WorkloadPayloadMapping)
	model.ID = core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")
	model.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	model.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
	model.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsWorkloadPayloadMappingToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsDataSpecToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		dataPayloadModel := make(map[string]interface{})
		dataPayloadModel["volume_id"] = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		dataPayloadModel["type"] = "ext4"
		dataPayloadModel["path"] = "/mnt/data"

		model := make(map[string]interface{})
		model["data_format"] = "file_system"
		model["source"] = []map[string]interface{}{dataPayloadModel}
		model["destination"] = []map[string]interface{}{dataPayloadModel}

		assert.Equal(t, result, model)
	}

	dataPayloadModel := new(brsmigrationv1.DataPayload)
	dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
	dataPayloadModel.Type = core.StringPtr("ext4")
	dataPayloadModel.Path = core.StringPtr("/mnt/data")

	model := new(brsmigrationv1.DataSpec)
	model.DataFormat = core.StringPtr("file_system")
	model.Source = dataPayloadModel
	model.Destination = dataPayloadModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsDataSpecToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsDataPayloadToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["volume_id"] = "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		model["type"] = "ext4"
		model["path"] = "/mnt/data"

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.DataPayload)
	model.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
	model.Type = core.StringPtr("ext4")
	model.Path = core.StringPtr("/mnt/data")

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsDataPayloadToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsWorkloadScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		incrementalScheduleModel := make(map[string]interface{})
		incrementalScheduleModel["unit"] = "minutes"
		incrementalScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		incrementalScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		incrementalScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		incrementalBackupPolicyModel := make(map[string]interface{})
		incrementalBackupPolicyModel["schedule"] = []map[string]interface{}{incrementalScheduleModel}

		fullScheduleModel := make(map[string]interface{})
		fullScheduleModel["unit"] = "days"
		fullScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		fullScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		fullScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		fullScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		fullBackupPolicyModel := make(map[string]interface{})
		fullBackupPolicyModel["schedule"] = []map[string]interface{}{fullScheduleModel}

		retentionModel := make(map[string]interface{})
		retentionModel["unit"] = "days"
		retentionModel["duration"] = int(1)

		regularBackupPolicyModel := make(map[string]interface{})
		regularBackupPolicyModel["incremental"] = []map[string]interface{}{incrementalBackupPolicyModel}
		regularBackupPolicyModel["full"] = []map[string]interface{}{fullBackupPolicyModel}
		regularBackupPolicyModel["retention"] = []map[string]interface{}{retentionModel}

		logScheduleModel := make(map[string]interface{})
		logScheduleModel["unit"] = "minutes"
		logScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		logScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}

		logBackupPolicyModel := make(map[string]interface{})
		logBackupPolicyModel["schedule"] = []map[string]interface{}{logScheduleModel}

		backupPolicyModel := make(map[string]interface{})
		backupPolicyModel["regular"] = []map[string]interface{}{regularBackupPolicyModel}
		backupPolicyModel["log"] = []map[string]interface{}{logBackupPolicyModel}

		timeOfDayModel := make(map[string]interface{})
		timeOfDayModel["hour"] = int(0)
		timeOfDayModel["minute"] = int(0)
		timeOfDayModel["timezone"] = "America/New_York"

		blackoutWindowModel := make(map[string]interface{})
		blackoutWindowModel["day"] = "sunday"
		blackoutWindowModel["start_time"] = []map[string]interface{}{timeOfDayModel}
		blackoutWindowModel["end_time"] = []map[string]interface{}{timeOfDayModel}

		extendedRetentionScheduleModel := make(map[string]interface{})
		extendedRetentionScheduleModel["unit"] = "runs"
		extendedRetentionScheduleModel["frequency"] = int(1)

		extendedRetentionPolicyModel := make(map[string]interface{})
		extendedRetentionPolicyModel["schedule"] = []map[string]interface{}{extendedRetentionScheduleModel}
		extendedRetentionPolicyModel["retention"] = []map[string]interface{}{retentionModel}
		extendedRetentionPolicyModel["run_type"] = "regular"

		retryOptionsModel := make(map[string]interface{})
		retryOptionsModel["retries"] = int(0)
		retryOptionsModel["retry_interval_mins"] = int(1)

		model := make(map[string]interface{})
		model["name"] = "daily-incremental-weekly-full"
		model["description"] = "Daily incremental with weekly full backup and 30-day retention"
		model["backup_policy"] = []map[string]interface{}{backupPolicyModel}
		model["blackout_window"] = []map[string]interface{}{blackoutWindowModel}
		model["extended_retention"] = []map[string]interface{}{extendedRetentionPolicyModel}
		model["retry_options"] = []map[string]interface{}{retryOptionsModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
	incrementalScheduleModel.Unit = core.StringPtr("minutes")
	incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
	incrementalScheduleModel.HourSchedule = frequencyScheduleModel
	incrementalScheduleModel.DaySchedule = frequencyScheduleModel
	incrementalScheduleModel.WeekSchedule = weekScheduleModel
	incrementalScheduleModel.MonthSchedule = monthScheduleModel
	incrementalScheduleModel.YearSchedule = yearScheduleModel

	incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
	incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

	fullScheduleModel := new(brsmigrationv1.FullSchedule)
	fullScheduleModel.Unit = core.StringPtr("days")
	fullScheduleModel.DaySchedule = frequencyScheduleModel
	fullScheduleModel.WeekSchedule = weekScheduleModel
	fullScheduleModel.MonthSchedule = monthScheduleModel
	fullScheduleModel.YearSchedule = yearScheduleModel

	fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
	fullBackupPolicyModel.Schedule = fullScheduleModel

	retentionModel := new(brsmigrationv1.Retention)
	retentionModel.Unit = core.StringPtr("days")
	retentionModel.Duration = core.Int64Ptr(int64(1))

	regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
	regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
	regularBackupPolicyModel.Full = fullBackupPolicyModel
	regularBackupPolicyModel.Retention = retentionModel

	logScheduleModel := new(brsmigrationv1.LogSchedule)
	logScheduleModel.Unit = core.StringPtr("minutes")
	logScheduleModel.MinuteSchedule = frequencyScheduleModel
	logScheduleModel.HourSchedule = frequencyScheduleModel

	logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
	logBackupPolicyModel.Schedule = logScheduleModel

	backupPolicyModel := new(brsmigrationv1.BackupPolicy)
	backupPolicyModel.Regular = regularBackupPolicyModel
	backupPolicyModel.Log = logBackupPolicyModel

	timeOfDayModel := new(brsmigrationv1.TimeOfDay)
	timeOfDayModel.Hour = core.Int64Ptr(int64(0))
	timeOfDayModel.Minute = core.Int64Ptr(int64(0))
	timeOfDayModel.Timezone = core.StringPtr("America/New_York")

	blackoutWindowModel := new(brsmigrationv1.BlackoutWindow)
	blackoutWindowModel.Day = core.StringPtr("sunday")
	blackoutWindowModel.StartTime = timeOfDayModel
	blackoutWindowModel.EndTime = timeOfDayModel

	extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
	extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
	extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))

	extendedRetentionPolicyModel := new(brsmigrationv1.ExtendedRetentionPolicy)
	extendedRetentionPolicyModel.Schedule = extendedRetentionScheduleModel
	extendedRetentionPolicyModel.Retention = retentionModel
	extendedRetentionPolicyModel.RunType = core.StringPtr("regular")

	retryOptionsModel := new(brsmigrationv1.RetryOptions)
	retryOptionsModel.Retries = core.Int64Ptr(int64(0))
	retryOptionsModel.RetryIntervalMins = core.Int64Ptr(int64(1))

	model := new(brsmigrationv1.WorkloadSchedule)
	model.Name = core.StringPtr("daily-incremental-weekly-full")
	model.Description = core.StringPtr("Daily incremental with weekly full backup and 30-day retention")
	model.BackupPolicy = backupPolicyModel
	model.BlackoutWindow = []brsmigrationv1.BlackoutWindow{*blackoutWindowModel}
	model.ExtendedRetention = []brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel}
	model.RetryOptions = retryOptionsModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsWorkloadScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsBackupPolicyToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		incrementalScheduleModel := make(map[string]interface{})
		incrementalScheduleModel["unit"] = "minutes"
		incrementalScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		incrementalScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		incrementalScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		incrementalBackupPolicyModel := make(map[string]interface{})
		incrementalBackupPolicyModel["schedule"] = []map[string]interface{}{incrementalScheduleModel}

		fullScheduleModel := make(map[string]interface{})
		fullScheduleModel["unit"] = "days"
		fullScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		fullScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		fullScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		fullScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		fullBackupPolicyModel := make(map[string]interface{})
		fullBackupPolicyModel["schedule"] = []map[string]interface{}{fullScheduleModel}

		retentionModel := make(map[string]interface{})
		retentionModel["unit"] = "days"
		retentionModel["duration"] = int(1)

		regularBackupPolicyModel := make(map[string]interface{})
		regularBackupPolicyModel["incremental"] = []map[string]interface{}{incrementalBackupPolicyModel}
		regularBackupPolicyModel["full"] = []map[string]interface{}{fullBackupPolicyModel}
		regularBackupPolicyModel["retention"] = []map[string]interface{}{retentionModel}

		logScheduleModel := make(map[string]interface{})
		logScheduleModel["unit"] = "minutes"
		logScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		logScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}

		logBackupPolicyModel := make(map[string]interface{})
		logBackupPolicyModel["schedule"] = []map[string]interface{}{logScheduleModel}

		model := make(map[string]interface{})
		model["regular"] = []map[string]interface{}{regularBackupPolicyModel}
		model["log"] = []map[string]interface{}{logBackupPolicyModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
	incrementalScheduleModel.Unit = core.StringPtr("minutes")
	incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
	incrementalScheduleModel.HourSchedule = frequencyScheduleModel
	incrementalScheduleModel.DaySchedule = frequencyScheduleModel
	incrementalScheduleModel.WeekSchedule = weekScheduleModel
	incrementalScheduleModel.MonthSchedule = monthScheduleModel
	incrementalScheduleModel.YearSchedule = yearScheduleModel

	incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
	incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

	fullScheduleModel := new(brsmigrationv1.FullSchedule)
	fullScheduleModel.Unit = core.StringPtr("days")
	fullScheduleModel.DaySchedule = frequencyScheduleModel
	fullScheduleModel.WeekSchedule = weekScheduleModel
	fullScheduleModel.MonthSchedule = monthScheduleModel
	fullScheduleModel.YearSchedule = yearScheduleModel

	fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
	fullBackupPolicyModel.Schedule = fullScheduleModel

	retentionModel := new(brsmigrationv1.Retention)
	retentionModel.Unit = core.StringPtr("days")
	retentionModel.Duration = core.Int64Ptr(int64(1))

	regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
	regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
	regularBackupPolicyModel.Full = fullBackupPolicyModel
	regularBackupPolicyModel.Retention = retentionModel

	logScheduleModel := new(brsmigrationv1.LogSchedule)
	logScheduleModel.Unit = core.StringPtr("minutes")
	logScheduleModel.MinuteSchedule = frequencyScheduleModel
	logScheduleModel.HourSchedule = frequencyScheduleModel

	logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
	logBackupPolicyModel.Schedule = logScheduleModel

	model := new(brsmigrationv1.BackupPolicy)
	model.Regular = regularBackupPolicyModel
	model.Log = logBackupPolicyModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsBackupPolicyToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsRegularBackupPolicyToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		incrementalScheduleModel := make(map[string]interface{})
		incrementalScheduleModel["unit"] = "minutes"
		incrementalScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		incrementalScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		incrementalScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		incrementalBackupPolicyModel := make(map[string]interface{})
		incrementalBackupPolicyModel["schedule"] = []map[string]interface{}{incrementalScheduleModel}

		fullScheduleModel := make(map[string]interface{})
		fullScheduleModel["unit"] = "days"
		fullScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		fullScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		fullScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		fullScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		fullBackupPolicyModel := make(map[string]interface{})
		fullBackupPolicyModel["schedule"] = []map[string]interface{}{fullScheduleModel}

		retentionModel := make(map[string]interface{})
		retentionModel["unit"] = "days"
		retentionModel["duration"] = int(1)

		model := make(map[string]interface{})
		model["incremental"] = []map[string]interface{}{incrementalBackupPolicyModel}
		model["full"] = []map[string]interface{}{fullBackupPolicyModel}
		model["retention"] = []map[string]interface{}{retentionModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
	incrementalScheduleModel.Unit = core.StringPtr("minutes")
	incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
	incrementalScheduleModel.HourSchedule = frequencyScheduleModel
	incrementalScheduleModel.DaySchedule = frequencyScheduleModel
	incrementalScheduleModel.WeekSchedule = weekScheduleModel
	incrementalScheduleModel.MonthSchedule = monthScheduleModel
	incrementalScheduleModel.YearSchedule = yearScheduleModel

	incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
	incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

	fullScheduleModel := new(brsmigrationv1.FullSchedule)
	fullScheduleModel.Unit = core.StringPtr("days")
	fullScheduleModel.DaySchedule = frequencyScheduleModel
	fullScheduleModel.WeekSchedule = weekScheduleModel
	fullScheduleModel.MonthSchedule = monthScheduleModel
	fullScheduleModel.YearSchedule = yearScheduleModel

	fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
	fullBackupPolicyModel.Schedule = fullScheduleModel

	retentionModel := new(brsmigrationv1.Retention)
	retentionModel.Unit = core.StringPtr("days")
	retentionModel.Duration = core.Int64Ptr(int64(1))

	model := new(brsmigrationv1.RegularBackupPolicy)
	model.Incremental = incrementalBackupPolicyModel
	model.Full = fullBackupPolicyModel
	model.Retention = retentionModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsRegularBackupPolicyToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsIncrementalBackupPolicyToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		incrementalScheduleModel := make(map[string]interface{})
		incrementalScheduleModel["unit"] = "minutes"
		incrementalScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		incrementalScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		incrementalScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		incrementalScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		model := make(map[string]interface{})
		model["schedule"] = []map[string]interface{}{incrementalScheduleModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
	incrementalScheduleModel.Unit = core.StringPtr("minutes")
	incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
	incrementalScheduleModel.HourSchedule = frequencyScheduleModel
	incrementalScheduleModel.DaySchedule = frequencyScheduleModel
	incrementalScheduleModel.WeekSchedule = weekScheduleModel
	incrementalScheduleModel.MonthSchedule = monthScheduleModel
	incrementalScheduleModel.YearSchedule = yearScheduleModel

	model := new(brsmigrationv1.IncrementalBackupPolicy)
	model.Schedule = incrementalScheduleModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsIncrementalBackupPolicyToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsIncrementalScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		model := make(map[string]interface{})
		model["unit"] = "minutes"
		model["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		model["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		model["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		model["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		model["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		model["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	model := new(brsmigrationv1.IncrementalSchedule)
	model.Unit = core.StringPtr("minutes")
	model.MinuteSchedule = frequencyScheduleModel
	model.HourSchedule = frequencyScheduleModel
	model.DaySchedule = frequencyScheduleModel
	model.WeekSchedule = weekScheduleModel
	model.MonthSchedule = monthScheduleModel
	model.YearSchedule = yearScheduleModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsIncrementalScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["frequency"] = int(1)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.FrequencySchedule)
	model.Frequency = core.Int64Ptr(int64(1))

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsFrequencyScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsWeekScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["day_of_week"] = []string{"sunday"}

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.WeekSchedule)
	model.DayOfWeek = []string{"sunday"}

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsWeekScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsMonthScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["day_of_week"] = []string{"sunday"}
		model["week_of_month"] = "first"
		model["day_of_month"] = int(1)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.MonthSchedule)
	model.DayOfWeek = []string{"sunday"}
	model.WeekOfMonth = core.StringPtr("first")
	model.DayOfMonth = core.Int64Ptr(int64(1))

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsMonthScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsYearScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["day_of_year"] = "first"

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.YearSchedule)
	model.DayOfYear = core.StringPtr("first")

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsYearScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsFullBackupPolicyToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		fullScheduleModel := make(map[string]interface{})
		fullScheduleModel["unit"] = "days"
		fullScheduleModel["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		fullScheduleModel["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		fullScheduleModel["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		fullScheduleModel["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		model := make(map[string]interface{})
		model["schedule"] = []map[string]interface{}{fullScheduleModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	fullScheduleModel := new(brsmigrationv1.FullSchedule)
	fullScheduleModel.Unit = core.StringPtr("days")
	fullScheduleModel.DaySchedule = frequencyScheduleModel
	fullScheduleModel.WeekSchedule = weekScheduleModel
	fullScheduleModel.MonthSchedule = monthScheduleModel
	fullScheduleModel.YearSchedule = yearScheduleModel

	model := new(brsmigrationv1.FullBackupPolicy)
	model.Schedule = fullScheduleModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsFullBackupPolicyToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsFullScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		weekScheduleModel := make(map[string]interface{})
		weekScheduleModel["day_of_week"] = []string{"sunday"}

		monthScheduleModel := make(map[string]interface{})
		monthScheduleModel["day_of_week"] = []string{"sunday"}
		monthScheduleModel["week_of_month"] = "first"
		monthScheduleModel["day_of_month"] = int(1)

		yearScheduleModel := make(map[string]interface{})
		yearScheduleModel["day_of_year"] = "first"

		model := make(map[string]interface{})
		model["unit"] = "days"
		model["day_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		model["week_schedule"] = []map[string]interface{}{weekScheduleModel}
		model["month_schedule"] = []map[string]interface{}{monthScheduleModel}
		model["year_schedule"] = []map[string]interface{}{yearScheduleModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	weekScheduleModel := new(brsmigrationv1.WeekSchedule)
	weekScheduleModel.DayOfWeek = []string{"sunday"}

	monthScheduleModel := new(brsmigrationv1.MonthSchedule)
	monthScheduleModel.DayOfWeek = []string{"sunday"}
	monthScheduleModel.WeekOfMonth = core.StringPtr("first")
	monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

	yearScheduleModel := new(brsmigrationv1.YearSchedule)
	yearScheduleModel.DayOfYear = core.StringPtr("first")

	model := new(brsmigrationv1.FullSchedule)
	model.Unit = core.StringPtr("days")
	model.DaySchedule = frequencyScheduleModel
	model.WeekSchedule = weekScheduleModel
	model.MonthSchedule = monthScheduleModel
	model.YearSchedule = yearScheduleModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsFullScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsRetentionToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["unit"] = "days"
		model["duration"] = int(1)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.Retention)
	model.Unit = core.StringPtr("days")
	model.Duration = core.Int64Ptr(int64(1))

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsRetentionToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsLogBackupPolicyToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		logScheduleModel := make(map[string]interface{})
		logScheduleModel["unit"] = "minutes"
		logScheduleModel["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		logScheduleModel["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}

		model := make(map[string]interface{})
		model["schedule"] = []map[string]interface{}{logScheduleModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	logScheduleModel := new(brsmigrationv1.LogSchedule)
	logScheduleModel.Unit = core.StringPtr("minutes")
	logScheduleModel.MinuteSchedule = frequencyScheduleModel
	logScheduleModel.HourSchedule = frequencyScheduleModel

	model := new(brsmigrationv1.LogBackupPolicy)
	model.Schedule = logScheduleModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsLogBackupPolicyToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsLogScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		frequencyScheduleModel := make(map[string]interface{})
		frequencyScheduleModel["frequency"] = int(1)

		model := make(map[string]interface{})
		model["unit"] = "minutes"
		model["minute_schedule"] = []map[string]interface{}{frequencyScheduleModel}
		model["hour_schedule"] = []map[string]interface{}{frequencyScheduleModel}

		assert.Equal(t, result, model)
	}

	frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
	frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

	model := new(brsmigrationv1.LogSchedule)
	model.Unit = core.StringPtr("minutes")
	model.MinuteSchedule = frequencyScheduleModel
	model.HourSchedule = frequencyScheduleModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsLogScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsBlackoutWindowToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		timeOfDayModel := make(map[string]interface{})
		timeOfDayModel["hour"] = int(0)
		timeOfDayModel["minute"] = int(0)
		timeOfDayModel["timezone"] = "America/New_York"

		model := make(map[string]interface{})
		model["day"] = "sunday"
		model["start_time"] = []map[string]interface{}{timeOfDayModel}
		model["end_time"] = []map[string]interface{}{timeOfDayModel}

		assert.Equal(t, result, model)
	}

	timeOfDayModel := new(brsmigrationv1.TimeOfDay)
	timeOfDayModel.Hour = core.Int64Ptr(int64(0))
	timeOfDayModel.Minute = core.Int64Ptr(int64(0))
	timeOfDayModel.Timezone = core.StringPtr("America/New_York")

	model := new(brsmigrationv1.BlackoutWindow)
	model.Day = core.StringPtr("sunday")
	model.StartTime = timeOfDayModel
	model.EndTime = timeOfDayModel

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsBlackoutWindowToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsTimeOfDayToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["hour"] = int(0)
		model["minute"] = int(0)
		model["timezone"] = "America/New_York"

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.TimeOfDay)
	model.Hour = core.Int64Ptr(int64(0))
	model.Minute = core.Int64Ptr(int64(0))
	model.Timezone = core.StringPtr("America/New_York")

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsTimeOfDayToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsExtendedRetentionPolicyToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		extendedRetentionScheduleModel := make(map[string]interface{})
		extendedRetentionScheduleModel["unit"] = "runs"
		extendedRetentionScheduleModel["frequency"] = int(1)

		retentionModel := make(map[string]interface{})
		retentionModel["unit"] = "days"
		retentionModel["duration"] = int(1)

		model := make(map[string]interface{})
		model["schedule"] = []map[string]interface{}{extendedRetentionScheduleModel}
		model["retention"] = []map[string]interface{}{retentionModel}
		model["run_type"] = "regular"

		assert.Equal(t, result, model)
	}

	extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
	extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
	extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))

	retentionModel := new(brsmigrationv1.Retention)
	retentionModel.Unit = core.StringPtr("days")
	retentionModel.Duration = core.Int64Ptr(int64(1))

	model := new(brsmigrationv1.ExtendedRetentionPolicy)
	model.Schedule = extendedRetentionScheduleModel
	model.Retention = retentionModel
	model.RunType = core.StringPtr("regular")

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsExtendedRetentionPolicyToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsExtendedRetentionScheduleToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["unit"] = "runs"
		model["frequency"] = int(1)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.ExtendedRetentionSchedule)
	model.Unit = core.StringPtr("runs")
	model.Frequency = core.Int64Ptr(int64(1))

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsExtendedRetentionScheduleToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}

func TestDataSourceIbmBrsMigrationWorkloadsRetryOptionsToMap(t *testing.T) {
	checkResult := func(result map[string]interface{}) {
		model := make(map[string]interface{})
		model["retries"] = int(0)
		model["retry_interval_mins"] = int(1)

		assert.Equal(t, result, model)
	}

	model := new(brsmigrationv1.RetryOptions)
	model.Retries = core.Int64Ptr(int64(0))
	model.RetryIntervalMins = core.Int64Ptr(int64(1))

	result, err := brsmigration.DataSourceIbmBrsMigrationWorkloadsRetryOptionsToMap(model)
	assert.Nil(t, err)
	checkResult(result)
}
