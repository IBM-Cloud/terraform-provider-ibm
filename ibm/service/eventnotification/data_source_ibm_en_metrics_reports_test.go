// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

func TestAccIBMEnMetricsReportsDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccCheckIBMEnMetricsReportsDataSourceConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "id"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "instance_id"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "gte"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "lte"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "metrics.#"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "total_count"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "offset"),
					resource.TestCheckResourceAttrSet("data.ibm_en_metrics_reports.en_metrics_reports_instance", "limit"),
				),
			},
		},
	})
}

func testAccCheckIBMEnMetricsReportsDataSourceConfigBasic() string {
	return fmt.Sprintf(`
		data "ibm_en_metrics_reports" "en_metrics_reports_instance" {
			instance_id = "instance_id"
			gte = "gte"
			lte = "lte"
			destination_type = "smtp_custom"
			destination_id = [ "destination_id" ]
			subscription_id = "subscription_id"
			notification_id = "notification_id"
			source_id = [ "source_id" ]
			topic_id = [ "topic_id" ]
			template_id = [ "template_id" ]
			smtp_config_id = [ "smtp_config_id" ]
			domain = [ "domain" ]
			username = [ "username" ]
			email_to = "email_to"
			email_from = "email_from"
			subject = "subject"
			status = "submitted"
		}
	`)
}
