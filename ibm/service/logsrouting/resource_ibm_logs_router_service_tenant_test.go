// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package logsrouting_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM/logs-router-go-sdk/ibmcloudlogsroutingv0"
)

const serviceTenantResource = "ibm_logs_router_service_tenant.service_tenant"

// serviceTenantTestEnv holds the inputs of the service level tenant tests.
//
//	IBMCLOUD_LOGS_ROUTER_SERVICE_NAME        (required) a service name that Logs Routing accepts for a service level tenant
//	IBMCLOUD_LOGS_ROUTER_LOG_SINK_CRN        (required) CRN of an IBM Cloud Logs instance
//	IBMCLOUD_LOGS_ROUTER_INGESTION_HOST      (required) ingestion host of that instance
//	IBMCLOUD_LOGS_ROUTER_REGION              (optional) Logs Routing region, default us-south
//	IBMCLOUD_LOGS_ROUTER_ACCOUNT_TENANT_ID   (optional) existing account level tenant; when not set the test creates one
type serviceTenantTestEnv struct {
	serviceName     string
	logSinkCRN      string
	host            string
	region          string
	accountTenantID string
}

func serviceTenantEnv(t *testing.T) serviceTenantTestEnv {
	t.Helper()
	e := serviceTenantTestEnv{
		serviceName:     os.Getenv("IBMCLOUD_LOGS_ROUTER_SERVICE_NAME"),
		logSinkCRN:      os.Getenv("IBMCLOUD_LOGS_ROUTER_LOG_SINK_CRN"),
		host:            os.Getenv("IBMCLOUD_LOGS_ROUTER_INGESTION_HOST"),
		region:          os.Getenv("IBMCLOUD_LOGS_ROUTER_REGION"),
		accountTenantID: os.Getenv("IBMCLOUD_LOGS_ROUTER_ACCOUNT_TENANT_ID"),
	}
	if e.serviceName == "" || e.logSinkCRN == "" || e.host == "" {
		t.Skip("set IBMCLOUD_LOGS_ROUTER_SERVICE_NAME, IBMCLOUD_LOGS_ROUTER_LOG_SINK_CRN and IBMCLOUD_LOGS_ROUTER_INGESTION_HOST to run the service level tenant acceptance tests")
	}
	if e.region == "" {
		e.region = "us-south"
	}
	return e
}

func TestAccIBMLogsRouterServiceTenantBasic(t *testing.T) {
	e := serviceTenantEnv(t)
	suffix := acctest.RandString(6)
	name := "tf-st-" + suffix
	nameUpdate := "tf-st-upd-" + suffix
	targetName := "tf-st-t-" + suffix
	targetNameUpdate := "tf-st-t-upd-" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acc.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acc.TestAccProtoV6ProviderFactories(),
		CheckDestroy:             testAccCheckIBMLogsRouterServiceTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceTenantConfig(e, name, targetName, 3443),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIBMLogsRouterServiceTenantExists(serviceTenantResource),
					resource.TestCheckResourceAttr(serviceTenantResource, "name", name),
					resource.TestCheckResourceAttr(serviceTenantResource, "service_name", e.serviceName),
					resource.TestCheckResourceAttr(serviceTenantResource, "region", e.region),
					resource.TestCheckResourceAttr(serviceTenantResource, "target.name", targetName),
					resource.TestCheckResourceAttr(serviceTenantResource, "target.log_sink_crn", e.logSinkCRN),
					resource.TestCheckResourceAttr(serviceTenantResource, "target.host", e.host),
					resource.TestCheckResourceAttr(serviceTenantResource, "target.port", "3443"),
					resource.TestCheckResourceAttrSet(serviceTenantResource, "id"),
					resource.TestCheckResourceAttrSet(serviceTenantResource, "crn"),
					resource.TestCheckResourceAttrSet(serviceTenantResource, "etag"),
					resource.TestCheckResourceAttrSet(serviceTenantResource, "target.id"),
				),
			},
			{
				// In place update of the tenant name and the target name.
				Config: testAccServiceTenantConfig(e, nameUpdate, targetNameUpdate, 3443),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(serviceTenantResource, "name", nameUpdate),
					resource.TestCheckResourceAttr(serviceTenantResource, "target.name", targetNameUpdate),
				),
			},
			{
				ResourceName:      serviceTenantResource,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[serviceTenantResource]
					if !ok {
						return "", fmt.Errorf("not found: %s", serviceTenantResource)
					}
					a := rs.Primary.Attributes
					return fmt.Sprintf("%s/%s/%s/%s", a["region"], a["account_level_tenant_id"], a["service_name"], rs.Primary.ID), nil
				},
			},
		},
	})
}

// accountTenantConfig returns the HCL of the account level tenant and the
// expression of its ID.
func accountTenantConfig(e serviceTenantTestEnv, suffix string) (string, string) {
	if e.accountTenantID != "" {
		return "", fmt.Sprintf("%q", e.accountTenantID)
	}
	return fmt.Sprintf(`
resource "ibm_logs_router_tenant" "account_tenant" {
  name   = "tf-acct-%[1]s"
  region = %[2]q
  targets {
    log_sink_crn = %[3]q
    name         = "tf-acct-t-%[1]s"
    parameters {
      host = %[4]q
      port = 443
    }
  }
}
`, suffix, e.region, e.logSinkCRN, e.host), "ibm_logs_router_tenant.account_tenant.id"
}

func testAccServiceTenantConfig(e serviceTenantTestEnv, name, targetName string, port int) string {
	acct, acctID := accountTenantConfig(e, name)
	return acct + fmt.Sprintf(`
resource "ibm_logs_router_service_tenant" "service_tenant" {
  region                  = %[1]q
  account_level_tenant_id = %[2]s
  service_name            = %[3]q
  name                    = %[4]q

  target = {
    name         = %[5]q
    log_sink_crn = %[6]q
    host         = %[7]q
    port         = %[8]d
  }
}
`, e.region, acctID, e.serviceName, name, targetName, e.logSinkCRN, e.host, port)
}

// regionalLogsRoutingClient returns a V1 client for the public endpoint of the region.
func regionalLogsRoutingClient(region string) (*ibmcloudlogsroutingv0.IBMCloudLogsRoutingV0, error) {
	c, err := acc.TestAccProvider.Meta().(conns.ClientSession).IBMCloudLogsRoutingV0()
	if err != nil {
		return nil, err
	}
	clone := &ibmcloudlogsroutingv0.IBMCloudLogsRoutingV0{Service: c.Service.Clone()}
	if err := clone.Service.SetServiceURL(fmt.Sprintf("https://management.%s.logs-router.cloud.ibm.com/v1", region)); err != nil {
		return nil, err
	}
	return clone, nil
}

func getServiceTenant(rs *terraform.ResourceState) (*ibmcloudlogsroutingv0.Tenant, int, error) {
	region := rs.Primary.Attributes["region"]
	client, err := regionalLogsRoutingClient(region)
	if err != nil {
		return nil, 0, err
	}
	id := strfmt.UUID(rs.Primary.ID)
	opts := &ibmcloudlogsroutingv0.GetTenantDetailOptions{}
	opts.SetTenantID(&id)
	opts.SetRegion(region)
	tenant, response, err := client.GetTenantDetail(opts)
	status := 0
	if response != nil {
		status = response.StatusCode
	}
	return tenant, status, err
}

func testAccCheckIBMLogsRouterServiceTenantExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		tenant, _, err := getServiceTenant(rs)
		if err != nil {
			return err
		}
		if tenant.Name == nil || *tenant.Name != rs.Primary.Attributes["name"] {
			return fmt.Errorf("tenant %s has an unexpected name", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckIBMLogsRouterServiceTenantDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_logs_router_service_tenant" {
			continue
		}
		_, status, err := getServiceTenant(rs)
		if err == nil {
			return fmt.Errorf("service level tenant still exists: %s", rs.Primary.ID)
		}
		if status != 404 {
			return fmt.Errorf("error checking service level tenant %s: %s", rs.Primary.ID, err)
		}
	}
	return nil
}
