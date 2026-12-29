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

const testAccLBPoolMembersName = "ibm_is_lb_pool_members.testacc_members"

func TestAccIBMISLBPoolMembers_basic(t *testing.T) {
	suffix := acctest.RandIntRange(1000, 9999)
	ids := map[string]string{}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(suffix, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
					}
					members {
						port           = 8080
						target_address = "192.168.0.2"
						weight         = 20
					}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccLBPoolMembersName, "members.#", "2"),
					resource.TestCheckResourceAttr(testAccLBPoolMembersName, "member_details.#", "2"),
					resource.TestCheckResourceAttrSet(testAccLBPoolMembersName, "related_crn"),
					resource.TestCheckTypeSetElemNestedAttrs(testAccLBPoolMembersName, "members.*", map[string]string{"target_address": "192.168.0.1", "weight": "50"}),
					resource.TestCheckTypeSetElemNestedAttrs(testAccLBPoolMembersName, "members.*", map[string]string{"target_address": "192.168.0.2", "weight": "20"}),
					testAccLBPoolMembersIDs(ids, nil),
				),
			},
			{
				ResourceName:      testAccLBPoolMembersName,
				ImportState:       true,
				ImportStateVerify: true,
				// The health of a member can change between two reads.
				ImportStateVerifyIgnore: []string{"member_details"},
			},
			{
				// A weight change and an added member keep the IDs of the others.
				Config: testAccCheckIBMISLBPoolMembersConfig(suffix, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
						weight         = 10
					}
					members {
						port           = 8080
						target_address = "192.168.0.2"
						weight         = 20
					}
					members {
						port           = 8080
						target_address = "192.168.0.3"
					}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccLBPoolMembersName, "members.#", "3"),
					testAccLBPoolMembersIDs(ids, []string{"192.168.0.1", "192.168.0.2"}),
				),
			},
			{
				Config:      testAccCheckIBMISLBPoolMembersConfig(suffix, ``),
				ExpectError: regexp.MustCompile(`allow_empty\s+=\s+true`),
			},
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(suffix, `allow_empty = true`),
				Check:  resource.TestCheckResourceAttr(testAccLBPoolMembersName, "member_details.#", "0"),
			},
		},
	})
}

// The API saves and returns a weight on a round_robin pool of an application load
// balancer. The weight has to be sent, or the next plan shows a change from 50 to 30.
func TestAccIBMISLBPoolMembers_roundRobinWeight(t *testing.T) {
	suffix := acctest.RandIntRange(1000, 9999)
	config := testAccCheckIBMISLBPoolMembersBaseConfigAlgorithm(suffix, "round_robin") + `
	resource "ibm_is_lb_pool_members" "testacc_members" {
		lb   = ibm_is_lb.testacc_lb.id
		pool = ibm_is_lb_pool.testacc_pool.pool_id
		members {
			port           = 8080
			target_address = "192.168.0.1"
			weight         = 30
		}
	}`

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.TestCheckTypeSetElemNestedAttrs(testAccLBPoolMembersName, "members.*", map[string]string{
					"target_address": "192.168.0.1", "weight": "30",
				}),
			},
			{
				// The second plan is empty.
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

func TestAccIBMISLBPoolMembers_poolNotEmpty(t *testing.T) {
	suffix := acctest.RandIntRange(1000, 9999)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersBaseConfig(suffix) + `
				resource "ibm_is_lb_pool_member" "testacc_member" {
					lb             = ibm_is_lb.testacc_lb.id
					pool           = ibm_is_lb_pool.testacc_pool.pool_id
					port           = 8080
					target_address = "192.168.0.1"
				}
				resource "ibm_is_lb_pool_members" "testacc_members" {
					depends_on = [ibm_is_lb_pool_member.testacc_member]
					lb         = ibm_is_lb.testacc_lb.id
					pool       = ibm_is_lb_pool.testacc_pool.pool_id
					members {
						port           = 8080
						target_address = "192.168.0.2"
					}
				}`,
				ExpectError: regexp.MustCompile(`already\s+has\s+1\s+member`),
			},
		},
	})
}

func TestAccIBMISLBPoolMembers_invalidMembers(t *testing.T) {
	config := func(members string) string {
		return fmt.Sprintf(`
		resource "ibm_is_lb_pool_members" "testacc_members" {
			lb   = "lb-id"
			pool = "pool-id"
			%s
		}`, members)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      config(`members { port = 80 }`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must\s+set\s+exactly\s+one`),
			},
			{
				Config: config(`
					members {
						port           = 80
						target_address = "192.168.0.1"
						weight         = 10
					}
					members {
						port           = 80
						target_address = "192.168.0.1"
						weight         = 20
					}`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`have\s+the\s+same\s+target`),
			},
		},
	})
}

// A weight that is removed from the configuration is the default weight again.
// The API keeps the old weight of a member that is sent without one, so the
// weight has to be sent as 50.
func TestAccIBMISLBPoolMembers_weightBackToDefault(t *testing.T) {
	suffix := acctest.RandIntRange(1000, 9999)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(suffix, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
						weight         = 10
					}`),
				Check: resource.TestCheckTypeSetElemNestedAttrs(testAccLBPoolMembersName, "members.*", map[string]string{
					"target_address": "192.168.0.1", "weight": "10",
				}),
			},
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(suffix, `
					members {
						port           = 8080
						target_address = "192.168.0.1"
					}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(testAccLBPoolMembersName, "members.*", map[string]string{
						"target_address": "192.168.0.1", "weight": "50",
					}),
					resource.TestCheckResourceAttr(testAccLBPoolMembersName, "member_details.0.weight", "50"),
				),
			},
		},
	})
}

// A private path load balancer does not return a weight that its algorithm
// ignores, so the weight is refused before any member is created. A private path
// load balancer accepts only an application load balancer as a target.
func TestAccIBMISLBPoolMembers_privatePathWeight(t *testing.T) {
	suffix := acctest.RandIntRange(1000, 9999)
	config := func(weight int) string {
		return fmt.Sprintf(`
		resource "ibm_is_vpc" "testacc_vpc" {
			name = "tflbpms-vpc-%[1]d"
		}
		resource "ibm_is_subnet" "testacc_subnet" {
			name            = "tflbpms-subnet-%[1]d"
			vpc             = ibm_is_vpc.testacc_vpc.id
			zone            = "%[2]s"
			ipv4_cidr_block = "%[3]s"
		}
		resource "ibm_is_lb" "testacc_alb" {
			name    = "tflbpms-alb-%[1]d"
			subnets = [ibm_is_subnet.testacc_subnet.id]
		}
		resource "ibm_is_lb" "testacc_lb" {
			name    = "tflbpms-lb-%[1]d"
			profile = "network-private-path"
			type    = "private_path"
			subnets = [ibm_is_subnet.testacc_subnet.id]
		}
		resource "ibm_is_lb_pool" "testacc_pool" {
			name           = "tflbpms-pool-%[1]d"
			lb             = ibm_is_lb.testacc_lb.id
			algorithm      = "round_robin"
			protocol       = "tcp"
			health_delay   = 45
			health_retries = 5
			health_timeout = 30
			health_type    = "tcp"
		}
		resource "ibm_is_lb_pool_members" "testacc_members" {
			lb   = ibm_is_lb.testacc_lb.id
			pool = ibm_is_lb_pool.testacc_pool.pool_id
			members {
				port      = 8080
				target_id = ibm_is_lb.testacc_alb.id
				weight    = %[4]d
			}
		}`, suffix, acc.ISZoneName, acc.ISCIDR, weight)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config:      config(30),
				ExpectError: regexp.MustCompile(`does\s+not\s+use\s+member\s+weights`),
			},
			{
				Config: config(50),
				Check:  resource.TestCheckResourceAttr(testAccLBPoolMembersName, "members.#", "1"),
			},
		},
	})
}

// A target that does not exist is an error, and the pool stays without members.
func TestAccIBMISLBPoolMembers_unknownTarget(t *testing.T) {
	suffix := acctest.RandIntRange(1000, 9999)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMembersConfig(suffix, `
					members {
						port      = 8080
						target_id = "0717_00000000-0000-0000-0000-000000000000"
					}`),
				ExpectError: regexp.MustCompile(`ReplaceLoadBalancerPoolMembersWithContext\s+failed`),
			},
		},
	})
}

// testAccLBPoolMembersIDs records the member ID of each address in ids. For the
// addresses in unchanged, it first checks that the ID is the recorded one.
func testAccLBPoolMembersIDs(ids map[string]string, unchanged []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[testAccLBPoolMembersName]
		if !ok {
			return fmt.Errorf("Not found: %s", testAccLBPoolMembersName)
		}
		found := map[string]string{}
		for i := 0; ; i++ {
			prefix := fmt.Sprintf("member_details.%d.", i)
			id, ok := rs.Primary.Attributes[prefix+"id"]
			if !ok {
				break
			}
			found[rs.Primary.Attributes[prefix+"target_address"]] = id
		}
		for _, address := range unchanged {
			if found[address] != ids[address] {
				return fmt.Errorf("member %s was recreated: %s became %s", address, ids[address], found[address])
			}
		}
		for address, id := range found {
			ids[address] = id
		}
		return nil
	}
}

func testAccCheckIBMISLBPoolMembersDestroy(s *terraform.State) error {
	sess, err := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_is_lb_pool_members" {
			continue
		}
		parts, err := flex.IdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		collection, response, err := sess.ListLoadBalancerPoolMembers(&vpcv1.ListLoadBalancerPoolMembersOptions{
			LoadBalancerID: &parts[0],
			PoolID:         &parts[1],
		})
		if err != nil {
			if response != nil && response.StatusCode == 404 {
				continue
			}
			return err
		}
		if len(collection.Members) > 0 {
			return fmt.Errorf("LB pool still has members: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckIBMISLBPoolMembersBaseConfig(suffix int) string {
	return testAccCheckIBMISLBPoolMembersBaseConfigAlgorithm(suffix, "weighted_round_robin")
}

func testAccCheckIBMISLBPoolMembersBaseConfigAlgorithm(suffix int, algorithm string) string {
	return fmt.Sprintf(`
	resource "ibm_is_vpc" "testacc_vpc" {
		name = "tflbpms-vpc-%[1]d"
	}
	resource "ibm_is_subnet" "testacc_subnet" {
		name            = "tflbpms-subnet-%[1]d"
		vpc             = ibm_is_vpc.testacc_vpc.id
		zone            = "%[2]s"
		ipv4_cidr_block = "%[3]s"
	}
	resource "ibm_is_lb" "testacc_lb" {
		name    = "tflbpms-lb-%[1]d"
		subnets = [ibm_is_subnet.testacc_subnet.id]
	}
	resource "ibm_is_lb_pool" "testacc_pool" {
		name           = "tflbpms-pool-%[1]d"
		lb             = ibm_is_lb.testacc_lb.id
		algorithm      = "%[4]s"
		protocol       = "http"
		health_delay   = 45
		health_retries = 5
		health_timeout = 30
		health_type    = "tcp"
	}
	`, suffix, acc.ISZoneName, acc.ISCIDR, algorithm)
}

func testAccCheckIBMISLBPoolMembersConfig(suffix int, members string) string {
	return testAccCheckIBMISLBPoolMembersBaseConfig(suffix) + fmt.Sprintf(`
	resource "ibm_is_lb_pool_members" "testacc_members" {
		lb   = ibm_is_lb.testacc_lb.id
		pool = ibm_is_lb_pool.testacc_pool.pool_id
		%s
	}
	`, members)
}
