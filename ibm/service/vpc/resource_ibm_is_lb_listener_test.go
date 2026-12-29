// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"errors"
	"fmt"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"

	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccIBMISLBListener_basic(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "http"
	port1 := "8080"

	protocol2 := "tcp"
	port2 := "9080"

	connLimit := "100"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBListenerConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", port1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "accept_proxy_protocol", "true"),
				),
			},

			{
				Config: testAccCheckIBMISLBListenerConfigUpdate(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port2, protocol2, connLimit),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", port2),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol2),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "connection_limit", connLimit),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "accept_proxy_protocol", "false"),
				),
			},
		},
	})
}
func TestAccIBMISLBListener_httpToHttpsMigration(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))
	port1 := "80"
	port2 := "443"
	resourceName := "ibm_is_lb_listener.testacc_lb_listener"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBListenerHttpToHttpsConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, "http", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists(resourceName, lb),
					resource.TestCheckResourceAttr(resourceName, "port", port1),
					resource.TestCheckResourceAttr(resourceName, "protocol", "http"),
					resource.TestCheckResourceAttr(resourceName, "certificate_instance", ""),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerHttpToHttpsConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port2, "https", acc.LbListerenerCertificateInstance),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists(resourceName, lb),
					resource.TestCheckResourceAttr(resourceName, "port", port2),
					resource.TestCheckResourceAttr(resourceName, "protocol", "https"),
					resource.TestCheckResourceAttr(resourceName, "certificate_instance", acc.LbListerenerCertificateInstance),
				),
			},
		},
	})
}

func testAccCheckIBMISLBListenerHttpToHttpsConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN string) string {
	certAttr := ""
	if certCRN != "" {
		certAttr = fmt.Sprintf("certificate_instance = \"%s\"", certCRN)
	}
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = ibm_is_vpc.testacc_vpc.id
		zone = "%s"
		ipv4_cidr_block = "%s"
	}

	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = [ibm_is_subnet.testacc_subnet.id]
	}

	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb = ibm_is_lb.testacc_LB.id
		port = %s
		protocol = "%s"
		%s
	}`, vpcname, subnetname, zone, cidr, lbname, port, protocol, certAttr)
}

func TestAccIBMISLBListener_basic_udp(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "udp"
	port1 := "8080"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBUdpListenerConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", port1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol1),
				),
			},
		},
	})
}
func TestAccIBMISLBListener_connTimeout(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "http"
	port1 := "8080"

	protocol2 := "tcp"
	port2 := "9080"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBListenerConfigIdealConnTimeout(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1, "900"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", port1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "accept_proxy_protocol", "true"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "idle_connection_timeout", "900"),
				),
			},

			{
				Config: testAccCheckIBMISLBListenerConfigIdealConnTimeout(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port2, protocol2, "800"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", port2),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol2),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "idle_connection_timeout", "800"),
				),
			},
		},
	})
}
func TestAccIBMISNLBRouteModeListener_basic(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "tcp"
	port1 := "1"
	port2 := "65535"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISNLBRouteModeListenerConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "type", "private"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "route_mode", "true"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", port1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port_min", port1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port_max", port2),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol1),
				),
			},
		},
	})
}
func TestAccIBMISNLBPortRangeListener_basic(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "tcp"
	portMin := "20"
	portMax := "40"
	portMin1 := "20"
	portMax2 := "40"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISNLBPortRangeListenerConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, portMin, portMax, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "type", "public"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "route_mode", "false"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", portMin),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port_min", portMin),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port_max", portMax),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol1),
				),
			},
			{
				Config: testAccCheckIBMISNLBPortRangeListenerConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, portMin1, portMax2, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "type", "public"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "route_mode", "false"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port", portMin1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port_min", portMin1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "port_max", portMax2),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.testacc_lb_listener", "protocol", protocol1),
				),
			},
		},
	})
}

func TestAccIBMISLBListenerHttpRedirect_basic(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "https"
	port1 := "9086"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect_status_code", "301"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect_uri", "/example?doc=geta"),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectConfigUpdate(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect_status_code", "303"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect_uri", "/example?doc=updated"),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectConfigRemove(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect_uri", ""),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect_listener", ""),
				),
			},
		},
	})
}
func TestAccIBMISLBListenerHttpRedirectNew_basic(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol1 := "https"
	port1 := "9086"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectNewConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.0.http_status_code", "302"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.0.uri", "/example?doc=get"),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectNewConfigUpdate(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.0.http_status_code", "303"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.0.uri", "/example?doc=getupdated"),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectNewConfigURIRemove(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.0.http_status_code", "303"),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.0.uri", ""),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerHttpsRedirectNewConfigRemove(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port1, protocol1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.lb_listener2", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckNoResourceAttr(
						"ibm_is_lb_listener.lb_listener2", "https_redirect.#"),
				),
			},
		},
	})
}

func TestAccIBMISLBListener_ClientAuth(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflblis-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflblis-subnet-%d", acctest.RandIntRange(10, 100))
	lbname := fmt.Sprintf("tflblis%d", acctest.RandIntRange(10, 100))

	protocol := "https"
	port := "443"

	// Example CRNs - replace with actual values from your test environment
	certCRN := "crn:v1:bluemix:public:secrets-manager:us-south:a/7f75c7b025e54bc5635f754b2f888665:152af435-37ac-4b3e-83c3-828805bfc8e0:secret:0ed079f8-5b93-66e9-86c6-ba79157036d6"
	caCRN := "crn:v1:bluemix:public:secrets-manager:us-south:a/7f75c7b025e54bc5635f754b2f888665:152af435-37ac-4b3e-83c3-828805bfc8e0:secret:78b29d17-a610-9349-a220-32a50f3cd9e6"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBListenerClientAuthConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port, protocol, certCRN, caCRN),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener_mtls", lb),
					resource.TestCheckResourceAttr("ibm_is_lb.testacc_LB", "name", lbname),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "port", port),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "protocol", protocol),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "certificate_instance", certCRN),
					resource.TestCheckResourceAttrSet("ibm_is_lb_listener.testacc_lb_listener_mtls", "client_authentication.#"),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "client_authentication.0.certificate_authority", caCRN),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerClientAuthConfigUpdate(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port, protocol, certCRN, caCRN),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener_mtls", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "port", port),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "protocol", protocol),
					resource.TestCheckResourceAttrSet("ibm_is_lb_listener.testacc_lb_listener_mtls", "client_authentication.#"),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "client_authentication.0.certificate_authority", caCRN),
					resource.TestCheckResourceAttrSet("ibm_is_lb_listener.testacc_lb_listener_mtls", "client_authentication.0.certificate_revocation_list"),
				),
			},
			{
				Config: testAccCheckIBMISLBListenerClientAuthConfigRemove(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, lbname, port, protocol, certCRN),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBListenerExists("ibm_is_lb_listener.testacc_lb_listener_mtls", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "port", port),
					resource.TestCheckResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "protocol", protocol),
					resource.TestCheckNoResourceAttr("ibm_is_lb_listener.testacc_lb_listener_mtls", "client_authentication.#"),
				),
			},
		},
	})
}

func testAccCheckIBMISLBListenerDestroy(s *terraform.State) error {

	sess, _ := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_is_lb_listener" {
			continue
		}

		parts, err := flex.IdParts(rs.Primary.ID)
		if err != nil {
			return err
		}

		lbID := parts[0]
		lbListenerID := parts[1]
		getlblptions := &vpcv1.GetLoadBalancerListenerOptions{
			LoadBalancerID: &lbID,
			ID:             &lbListenerID,
		}
		_, _, err1 := sess.GetLoadBalancerListener(getlblptions)
		if err1 == nil {
			return fmt.Errorf("LB Listener still exists: %s", rs.Primary.ID)
		}
	}

	return nil
}

func testAccCheckIBMISLBListenerExists(n, LBListener string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]

		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("No Record ID is set")
		}

		parts, err := flex.IdParts(rs.Primary.ID)
		if err != nil {
			return err
		}

		lbID := parts[0]
		lbListenerID := parts[1]

		sess, _ := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
		getlblptions := &vpcv1.GetLoadBalancerListenerOptions{
			LoadBalancerID: &lbID,
			ID:             &lbListenerID,
		}
		foundLBListener, _, err := sess.GetLoadBalancerListener(getlblptions)
		if err != nil {
			return err
		}
		LBListener = *foundLBListener.ID

		return nil
	}
}

func testAccCheckIBMISLBListenerConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb = "${ibm_is_lb.testacc_LB.id}"
		port = %s
		protocol = "%s"
		accept_proxy_protocol = true
    }`, vpcname, subnetname, zone, cidr, lbname, port, protocol)

}
func testAccCheckIBMISLBListenerConfigIdealConnTimeout(vpcname, subnetname, zone, cidr, lbname, port, protocol, timeout string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb = "${ibm_is_lb.testacc_LB.id}"
		port = %s
		protocol = "%s"
		idle_connection_timeout = "%s"
		accept_proxy_protocol = true
    }`, vpcname, subnetname, zone, cidr, lbname, port, protocol, timeout)

}
func testAccCheckIBMISLBUdpListenerConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name 		= "%s"
		vpc 		= "${ibm_is_vpc.testacc_vpc.id}"
		zone 		= "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name 	= "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
		profile = "network-fixed"
		type 	= "public"
	}
	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb 			= "${ibm_is_lb.testacc_LB.id}"
		port 		= %s
		protocol 	= "%s"
    }`, vpcname, subnetname, zone, cidr, lbname, port, protocol)

}

func testAccCheckIBMISLBListenerHttpsRedirectConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9086"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
		https_redirect_listener = ibm_is_lb_listener.lb_listener1.listener_id
		https_redirect_status_code = 301
		https_redirect_uri = "/example?doc=geta" 
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISLBListenerHttpsRedirectConfigUpdate(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9086"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
		https_redirect_listener = ibm_is_lb_listener.lb_listener1.listener_id
		https_redirect_status_code = 303
		https_redirect_uri = "/example?doc=updated" 
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISLBListenerHttpsRedirectConfigRemove(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9086"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISLBListenerHttpsRedirectNewConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9088"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
		https_redirect {
			http_status_code = 302
			listener {
				id = ibm_is_lb_listener.lb_listener1.listener_id
			}
			uri = "/example?doc=get"
		  }
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISLBListenerHttpsRedirectNewConfigUpdate(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9086"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
		https_redirect {
			http_status_code = 303
			listener {
				id = ibm_is_lb_listener.lb_listener1.listener_id
			}
			uri = "/example?doc=getupdated"
		  }
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISLBListenerHttpsRedirectNewConfigURIRemove(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9086"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
		https_redirect {
			http_status_code = 303
			listener {
				id = ibm_is_lb_listener.lb_listener1.listener_id
			}
		  }
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISLBListenerHttpsRedirectNewConfigRemove(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "lb_listener1"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9086"
		protocol = "https"
		certificate_instance="%s"
	  }
	  
	  resource "ibm_is_lb_listener" "lb_listener2"{
		lb       = ibm_is_lb.testacc_LB.id
		port     = "9087"
		protocol = "http"
	  }`, vpcname, subnetname, zone, cidr, lbname, acc.LbListerenerCertificateInstance)

}

func testAccCheckIBMISNLBRouteModeListenerConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name 			= "%s"
		vpc 			= "${ibm_is_vpc.testacc_vpc.id}"
		zone 			= "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name			= "%s"
		subnets 		= ["${ibm_is_subnet.testacc_subnet.id}"]
		profile 		= "network-fixed"
		route_mode 		= true
		type 			= "private"
	}
	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb 			= "${ibm_is_lb.testacc_LB.id}"
		port 		= %s
		protocol 	= "%s"
}`, vpcname, subnetname, zone, cidr, lbname, port, protocol)

}
func testAccCheckIBMISNLBPortRangeListenerConfig(vpcname, subnetname, zone, cidr, lbname, portMin, portMax, protocol string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name 			= "%s"
		vpc 			= "${ibm_is_vpc.testacc_vpc.id}"
		zone 			= "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name			= "%s"
		subnets 		= ["${ibm_is_subnet.testacc_subnet.id}"]
		profile 		= "network-fixed"
		type 			= "public"
	}
	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb 			= "${ibm_is_lb.testacc_LB.id}"
		port_min 	= %s
		port_max 	= %s
		protocol 	= "%s"
}`, vpcname, subnetname, zone, cidr, lbname, portMin, portMax, protocol)

}

func testAccCheckIBMISLBListenerConfigUpdate(vpcname, subnetname, zone, cidr, lbname, port, protocol, connLimit string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = "${ibm_is_vpc.testacc_vpc.id}"
		zone = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
	}
	resource "ibm_is_lb_listener" "testacc_lb_listener" {
		lb = "${ibm_is_lb.testacc_LB.id}"
		port = %s
		protocol = "%s"
		connection_limit = %s
		accept_proxy_protocol = false
}`, vpcname, subnetname, zone, cidr, lbname, port, protocol, connLimit)

}

func testAccCheckIBMISLBListenerClientAuthConfig(vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN, caCRN string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = ibm_is_vpc.testacc_vpc.id
		zone = "%s"
		ipv4_cidr_block = "%s"
	}

	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = [ibm_is_subnet.testacc_subnet.id]
	}

	resource "ibm_is_lb_listener" "testacc_lb_listener_mtls" {
		lb = ibm_is_lb.testacc_LB.id
		port = %s
		protocol = "%s"
		certificate_instance = "%s"
		client_authentication {
			certificate_authority = "%s"
		}
	}
	`, vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN, caCRN)
}

func testAccCheckIBMISLBListenerClientAuthConfigUpdate(vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN, caCRN string) string {
	// Example CRL - properly escaped for Terraform configuration
	crl := `-----BEGIN X509 CRL-----
MIICvTCBpgIBATANBgkqhkiG9w0BAQsFADBMMQswCQYDVQQGEwJVUzEOMAwGA1UE
CAwFZGVsYXMxDDAKBgNVBAoMA0lCTTENMAsGA1UECwwEcm9vdDEQMA4GA1UEAwwH
cm9vdC1jYRcNMjUwOTA4MDUwMjQwWhcNMjUxMDA4MDUwMjQwWjAVMBMCAhAAFw0y
NTA5MDgwNTAxNTlaoA8wDTALBgNVHRQEBAICEAAwDQYJKoZIhvcNAQELBQADggIB
ACeEcj7ompUepc5qTvTrNA5PoK5bN71gNI7Rbhq/Bxf1YPMp2iU3qMSj7YpVP7aw
GNrxFoIZcQ4X7PYyHMfDk6Z83PSTVMnSOVk09fZW49tyVTWmzBVLz3R1bPasnWTZ
0hRIv9j9n7Lemin+0ubIR/2zmsfBs1JFAFEbbRcgwg+qotsfZNLkX6bjHDpsRQzE
mXUEu4/AqAsWPbFzG2uMKZ9pKOK+Nn3bt/NEK+AFlnSmgjEqzQ+0zhsrCExIReJV
c2oiLBkLG6rBwxlGDog+PqwjP+1wGNIL1J3c2lMW1IGMNcts/aDBO5LtPVIY1LsQ
FoeaTfm3U3GKC/pTczoDk/pKN756f8O05nTWUHgktcNsPvgqDKnpvEkI3VPf9Y4a
fMOzKgVTgY1dSgjzHO8+4ZfcVGpBePsjOe0/RCUwkgtgOyGtcmBPTMJa0elJzjaM
jD9myqIXkB359sqbuEmcrjgo5uUUvubFYpmT/W0YxOi/py/bDK+7uUs38nUElNkZ
+YFRpNWjLF9JtAghX5MhA5BwhTTuATvWYuDdK769ifi9qcYvE4u+VNxYfOpPY6sv
x4FnkZ9+A7s2hk11d+DEq29Efa0xak8rO1LzT5hCSFT0P3KfZEZMpbuXpzVGiZoM
g5cWHgYcNnzhUatKodvzZizAOVGRR7UFg42O4ylhxDVe
-----END X509 CRL-----
`

	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = ibm_is_vpc.testacc_vpc.id
		zone = "%s"
		ipv4_cidr_block = "%s"
	}

	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = [ibm_is_subnet.testacc_subnet.id]
	}

	resource "ibm_is_lb_listener" "testacc_lb_listener_mtls" {
		lb = ibm_is_lb.testacc_LB.id
		port = %s
		protocol = "%s"
		certificate_instance = "%s"
		client_authentication {
			certificate_authority = "%s"
			certificate_revocation_list = <<-EOT
%sEOT
		}
	}
	`, vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN, caCRN, crl)
}

func testAccCheckIBMISLBListenerClientAuthConfigRemove(vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}

	resource "ibm_is_subnet" "testacc_subnet" {
		name = "%s"
		vpc = ibm_is_vpc.testacc_vpc.id
		zone = "%s"
		ipv4_cidr_block = "%s"
	}

	resource "ibm_is_lb" "testacc_LB" {
		name = "%s"
		subnets = [ibm_is_subnet.testacc_subnet.id]
	}

	resource "ibm_is_lb_listener" "testacc_lb_listener_mtls" {
		lb = ibm_is_lb.testacc_LB.id
		port = %s
		protocol = "%s"
		certificate_instance = "%s"
	}
	`, vpcname, subnetname, zone, cidr, lbname, port, protocol, certCRN)
}
