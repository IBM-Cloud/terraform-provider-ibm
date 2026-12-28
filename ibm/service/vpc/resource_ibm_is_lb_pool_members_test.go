// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"fmt"
	"regexp"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"

	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccIBMISLBPoolMembers_basic(t *testing.T) {
	vpcname := fmt.Sprintf("tflbpms-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpms-subnet-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tflbpms%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpmspool%d", acctest.RandIntRange(10, 100))
	resourceName := "ibm_is_lb_pool_members.testacc_lb_members"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, "round_robin", poolName, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
					}
					members {
						port           = 8080
						target_address = "192.168.0.2"
					}`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMembersCount(resourceName, 2),
					resource.TestCheckResourceAttr(resourceName, "members.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"port":           "8080",
						"target_address": "192.168.0.1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"port":           "8080",
						"target_address": "192.168.0.2",
					}),
					resource.TestCheckResourceAttrSet(resourceName, "related_crn"),
				),
			},
			// one member is kept, one is removed and two are added
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, "round_robin", poolName, `
					dynamic "members" {
						for_each = toset(["192.168.0.2", "192.168.0.3", "192.168.0.4"])
						content {
							port           = 8080
							target_address = members.value
						}
					}`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMembersCount(resourceName, 3),
					resource.TestCheckResourceAttr(resourceName, "members.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"port":           "8080",
						"target_address": "192.168.0.4",
					}),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// no members block removes all the members
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, "round_robin", poolName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMembersCount(resourceName, 0),
					resource.TestCheckResourceAttr(resourceName, "members.#", "0"),
				),
			},
		},
	})
}

func TestAccIBMISLBPoolMembers_weight(t *testing.T) {
	vpcname := fmt.Sprintf("tflbpms-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpms-subnet-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tflbpms%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpmspool%d", acctest.RandIntRange(10, 100))
	resourceName := "ibm_is_lb_pool_members.testacc_lb_members"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, "weighted_round_robin", poolName, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
						weight         = 0
					}
					members {
						port           = 8080
						target_address = "192.168.0.2"
					}`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMembersCount(resourceName, 2),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"target_address": "192.168.0.1",
						"weight":         "0",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"target_address": "192.168.0.2",
						"weight":         "50",
					}),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, "weighted_round_robin", poolName, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
					}
					members {
						port           = 9000
						target_address = "192.168.0.2"
						weight         = 100
					}`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMembersCount(resourceName, 2),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"port":           "8080",
						"target_address": "192.168.0.1",
						"weight":         "50",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "members.*", map[string]string{
						"port":           "9000",
						"target_address": "192.168.0.2",
						"weight":         "100",
					}),
				),
			},
		},
	})
}

func TestAccIBMISLBPoolMembers_private_path_target_reservedIP(t *testing.T) {
	vpcname := fmt.Sprintf("tflbpms-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpms-subnet-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tflbpms%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpmspool%d", acctest.RandIntRange(10, 100))
	resourceName := "ibm_is_lb_pool_members.testacc_lb_members"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersReservedIPConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMembersCount(resourceName, 1),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "members.*.target_id", "ibm_is_subnet_reserved_ip.testacc_rip", "reserved_ip"),
				),
			},
		},
	})
}

func TestAccIBMISLBPoolMembers_invalid_target(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "ibm_is_lb_pool_members" "testacc_lb_members" {
					lb   = "lb-id"
					pool = "pool-id"
					members {
						port           = 8080
						target_address = "192.168.0.1"
						target_fqdn    = "example.com"
					}
				}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("must have exactly one of"),
			},
			{
				Config: `
				resource "ibm_is_lb_pool_members" "testacc_lb_members" {
					lb   = "lb-id"
					pool = "pool-id"
					members {
						port = 8080
					}
				}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("must have exactly one of"),
			},
		},
	})
}

func testAccCheckIBMISLBPoolMembersDestroy(s *terraform.State) error {
	sess, _ := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_is_lb_pool_members" {
			continue
		}
		parts, err := flex.IdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		collection, _, err := sess.ListLoadBalancerPoolMembers(&vpcv1.ListLoadBalancerPoolMembersOptions{
			LoadBalancerID: &parts[0],
			PoolID:         &parts[1],
		})
		if err == nil && len(collection.Members) > 0 {
			return fmt.Errorf("LB Pool members still exist: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckIBMISLBPoolMembersCount(n string, count int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}
		parts, err := flex.IdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		sess, _ := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
		collection, _, err := sess.ListLoadBalancerPoolMembers(&vpcv1.ListLoadBalancerPoolMembersOptions{
			LoadBalancerID: &parts[0],
			PoolID:         &parts[1],
		})
		if err != nil {
			return err
		}
		if len(collection.Members) != count {
			return fmt.Errorf("Expected %d members in LB pool %s, found %d", count, rs.Primary.ID, len(collection.Members))
		}
		return nil
	}
}

func testAccCheckIBMISLBPoolMembersConfig(vpcname, subnetname, zone, cidr, name, algorithm, poolName, members string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}
	resource "ibm_is_subnet" "testacc_subnet" {
		name            = "%s"
		vpc             = ibm_is_vpc.testacc_vpc.id
		zone            = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_lb" "testacc_LB" {
		name    = "%s"
		subnets = [ibm_is_subnet.testacc_subnet.id]
	}
	resource "ibm_is_lb_pool" "testacc_lb_pool" {
		name           = "%s"
		lb             = ibm_is_lb.testacc_LB.id
		algorithm      = "%s"
		protocol       = "http"
		health_delay   = 45
		health_retries = 5
		health_timeout = 30
		health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_members" "testacc_lb_members" {
		lb   = ibm_is_lb.testacc_LB.id
		pool = ibm_is_lb_pool.testacc_lb_pool.id
		%s
	}`, vpcname, subnetname, zone, cidr, name, poolName, algorithm, members)
}

func testAccCheckIBMISLBPoolMembersReservedIPConfig(vpcname, subnetname, zone, cidr, name, poolName string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "%s"
	}
	resource "ibm_is_subnet" "testacc_subnet" {
		name            = "%s"
		vpc             = ibm_is_vpc.testacc_vpc.id
		zone            = "%s"
		ipv4_cidr_block = "%s"
	}
	resource "ibm_is_subnet_reserved_ip" "testacc_rip" {
		subnet = ibm_is_subnet.testacc_subnet.id
	}
	resource "ibm_is_lb" "testacc_NLB" {
		name    = "%s"
		subnets = [ibm_is_subnet.testacc_subnet.id]
		profile = "network-private-path"
		type    = "private_path"
	}
	resource "ibm_is_lb_pool" "testacc_nlb_pool" {
		name           = "%s"
		lb             = ibm_is_lb.testacc_NLB.id
		algorithm      = "round_robin"
		protocol       = "tcp"
		health_delay   = 60
		health_retries = 5
		health_timeout = 30
		health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_members" "testacc_lb_members" {
		lb   = ibm_is_lb.testacc_NLB.id
		pool = ibm_is_lb_pool.testacc_nlb_pool.pool_id
		members {
			port      = 8080
			target_id = ibm_is_subnet_reserved_ip.testacc_rip.reserved_ip
		}
	}`, vpcname, subnetname, zone, cidr, name, poolName)
}
