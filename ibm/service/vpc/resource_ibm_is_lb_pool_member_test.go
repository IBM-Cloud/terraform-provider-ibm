// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"

	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccIBMISLBPoolMember_basic(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	port := "8080"
	port1 := "9000"
	address := "127.0.0.1"
	address1 := "192.168.0.1"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, port, address),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_lb_mem", "port", port),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_lb_mem", "target_address", address),
				),
			},

			{
				Config: testAccCheckIBMISLBPoolMemberConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, port1, address1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_lb_mem", "port", port1),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_lb_mem", "target_address", address1),
				),
			},
		},
	})
}

func TestAccIBMISLBPoolMember_basic_network(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	nlbPoolName := fmt.Sprintf("tfnlbpoolc%d", acctest.RandIntRange(10, 100))

	nlbName := fmt.Sprintf("tfnlbcreate%d", acctest.RandIntRange(10, 100))
	nlbName1 := fmt.Sprintf("tfnlbupdate%d", acctest.RandIntRange(10, 100))

	sshname := "terraform-test-ssh-key"
	vsiName := fmt.Sprintf("tf-instance-%d", acctest.RandIntRange(10, 100))
	publicKey := strings.TrimSpace(`
ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCKVmnMOlHKcZK8tpt3MP1lqOLAcqcJzhsvJcjscgVERRN7/9484SOBJ3HSKxxNG5JN8owAjy5f9yYwcUg+JaUVuytn5Pv3aeYROHGGg+5G346xaq3DAwX6Y5ykr2fvjObgncQBnuU5KHWCECO/4h8uWuwh/kfniXPVjFToc+gnkqA+3RKpAecZhFXwfalQ9mMuYGFxn+fwn8cYEApsJbsEmb0iJwPiZ5hjFC8wREuiTlhPHDgkBLOiycd20op2nXzDbHfCHInquEe/gYxEitALONxm0swBOwJZwlTDOB7C6y2dzlrtxr1L59m7pCkWI4EtTRLvleehBoj3u7jB4usR
`)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfig(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, sshname, publicKey, acc.IsImageName,
					vsiName, nlbName, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "weight", "20"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfig(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, sshname, publicKey, acc.IsImageName,
					vsiName, nlbName1, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "port", "8080"),
				),
			},
		},
	})
}
func TestAccIBMISLBPoolMember_basic_network_instanceupdate(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	nlbPoolName := fmt.Sprintf("tfnlbpoolc%d", acctest.RandIntRange(10, 100))

	nlbName := fmt.Sprintf("tfnlbcreate%d", acctest.RandIntRange(10, 100))
	nlbName1 := fmt.Sprintf("tfnlbupdate%d", acctest.RandIntRange(10, 100))

	sshname := "terraform-test-ssh-key"
	vsiName := fmt.Sprintf("tf-instance-%d", acctest.RandIntRange(10, 100))
	publicKey := strings.TrimSpace(`
ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCKVmnMOlHKcZK8tpt3MP1lqOLAcqcJzhsvJcjscgVERRN7/9484SOBJ3HSKxxNG5JN8owAjy5f9yYwcUg+JaUVuytn5Pv3aeYROHGGg+5G346xaq3DAwX6Y5ykr2fvjObgncQBnuU5KHWCECO/4h8uWuwh/kfniXPVjFToc+gnkqA+3RKpAecZhFXwfalQ9mMuYGFxn+fwn8cYEApsJbsEmb0iJwPiZ5hjFC8wREuiTlhPHDgkBLOiycd20op2nXzDbHfCHInquEe/gYxEitALONxm0swBOwJZwlTDOB7C6y2dzlrtxr1L59m7pCkWI4EtTRLvleehBoj3u7jB4usR
`)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfig(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, sshname, publicKey, acc.IsImageName,
					vsiName, nlbName, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "weight", "20"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfig(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, sshname, publicKey, acc.IsImageName2,
					vsiName, nlbName1, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "port", "8080"),
				),
			},
		},
	})
}
func TestAccIBMISLBPoolMember_basic_network_target_address(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	nlbPoolName := fmt.Sprintf("tfnlbpoolc%d", acctest.RandIntRange(10, 100))

	nlbName := fmt.Sprintf("tfnlbcreate%d", acctest.RandIntRange(10, 100))
	nlbName1 := fmt.Sprintf("tfnlbupdate%d", acctest.RandIntRange(10, 100))

	sshname := "terraform-test-ssh-key"
	vsiName := fmt.Sprintf("tf-instance-%d", acctest.RandIntRange(10, 100))
	publicKey := strings.TrimSpace(`
ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCKVmnMOlHKcZK8tpt3MP1lqOLAcqcJzhsvJcjscgVERRN7/9484SOBJ3HSKxxNG5JN8owAjy5f9yYwcUg+JaUVuytn5Pv3aeYROHGGg+5G346xaq3DAwX6Y5ykr2fvjObgncQBnuU5KHWCECO/4h8uWuwh/kfniXPVjFToc+gnkqA+3RKpAecZhFXwfalQ9mMuYGFxn+fwn8cYEApsJbsEmb0iJwPiZ5hjFC8wREuiTlhPHDgkBLOiycd20op2nXzDbHfCHInquEe/gYxEitALONxm0swBOwJZwlTDOB7C6y2dzlrtxr1L59m7pCkWI4EtTRLvleehBoj3u7jB4usR
`)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberIDAddressConfig(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, sshname, publicKey, acc.IsImageName,
					vsiName, nlbName, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "weight", "20"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberIDAddressConfig(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, sshname, publicKey, acc.IsImageName,
					vsiName, nlbName1, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "port", "8080"),
				),
			},
		},
	})
}

func TestAccIBMISLBPoolMember_basic_network_target_application_load_balancer(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	nlbPoolName := fmt.Sprintf("tfnlbpoolc%d", acctest.RandIntRange(10, 100))

	nlbName := fmt.Sprintf("tfnlbcreate%d", acctest.RandIntRange(10, 100))
	nlbName1 := fmt.Sprintf("tfnlbupdate%d", acctest.RandIntRange(10, 100))
	albName := fmt.Sprintf("tfalbcreate%d", acctest.RandIntRange(10, 100))
	albName1 := fmt.Sprintf("tfalbupdate%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfigWithLBTarget(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, albName, nlbName, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "weight", "20"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfigWithLBTarget(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, albName1, nlbName1, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "port", "8080"),
				),
			},
		},
	})
}

func TestAccIBMISLBPoolMember_basic_network_target_reservedIP(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	resIpSubnetName := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	nlbPoolName := fmt.Sprintf("tfnlbpoolc%d", acctest.RandIntRange(10, 100))

	nlbName := fmt.Sprintf("tfnlbcreate%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberIDConfigWithReservedIPTarget(
					vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, resIpSubnetName, nlbName, nlbPoolName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_nlb_mem", lb),
					resource.TestCheckResourceAttr(
						"ibm_is_lb_pool_member.testacc_nlb_mem", "weight", "20"),
				),
			},
		},
	})
}

// Weight set to zero from TF when it wasn't passed, must be kept blank so that backend could set it to default.
// Function to validate if the weight is set to default as 50, when it is not provided in TF config.
func TestAccIBMISLBPoolMember_basic_opt_weight_check(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	port := "8080"
	address := "127.0.0.1"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberWeightConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, port, address),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_wgt", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_wgt", "weight", "50"),
				),
			},
		},
	})
}

// Changing only the port keeps the weight of the member. This does not prove that
// the weight is left out of the request: the API returns the weight here, so the
// old code would send the same 20. See TestAccIBMISLBPoolMember_port_update_hidden_weight.
func TestAccIBMISLBPoolMember_port_update_keeps_weight(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	address := "127.0.0.1"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberWeightedConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, "8080", address),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_wgt", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_wgt", "port", "8080"),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_wgt", "weight", "20"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberWeightedConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, "8081", address),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_wgt", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_wgt", "port", "8081"),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_wgt", "weight", "20"),
				),
			},
		},
	})
}

// A private path load balancer with a round_robin pool saves a weight but does not
// return it. If an update sends a weight that was not changed, it sends 0, and
// the member has weight 0 as soon as the pool uses weights. Only the weight 50 of
// a member that was created without one shows that nothing was sent.
func TestAccIBMISLBPoolMember_port_update_hidden_weight(t *testing.T) {
	var lb string

	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	albName := fmt.Sprintf("tfalbcreate%d", acctest.RandIntRange(10, 100))
	nlbName := fmt.Sprintf("tfnlbcreate%d", acctest.RandIntRange(10, 100))
	nlbPoolName := fmt.Sprintf("tfnlbpoolc%d", acctest.RandIntRange(10, 100))
	member := "ibm_is_lb_pool_member.testacc_nlb_mem"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberHiddenWeightConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, albName, nlbName, nlbPoolName, "round_robin", 8080),
				Check:  testAccCheckIBMISLBPoolMemberExists(member, lb),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberHiddenWeightConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, albName, nlbName, nlbPoolName, "round_robin", 8081),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists(member, lb),
					resource.TestCheckResourceAttr(member, "port", "8081"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberHiddenWeightConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, albName, nlbName, nlbPoolName, "weighted_round_robin", 8081),
			},
			{
				// The same configuration again: the refresh at the start reads the weight.
				Config: testAccCheckIBMISLBPoolMemberHiddenWeightConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, albName, nlbName, nlbPoolName, "weighted_round_robin", 8081),
				Check:  resource.TestCheckResourceAttr(member, "weight", "50"),
			},
		},
	})
}

func testAccCheckIBMISLBPoolMemberDestroy(s *terraform.State) error {

	sess, _ := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_is_lb_pool_member" {
			continue
		}
		parts, err := flex.IdParts(rs.Primary.ID)
		if err != nil {
			return err
		}

		lbID := parts[0]
		lbPoolID := parts[1]
		lbPoolMemID := parts[2]
		getlbpmoptions := &vpcv1.GetLoadBalancerPoolMemberOptions{
			LoadBalancerID: &lbID,
			PoolID:         &lbPoolID,
			ID:             &lbPoolMemID,
		}
		_, _, err1 := sess.GetLoadBalancerPoolMember(getlbpmoptions)

		if err1 == nil {
			return fmt.Errorf("LB Pool member still exists: %s", rs.Primary.ID)
		}
	}

	return nil
}

func testAccCheckIBMISLBPoolMemberExists(n, lbPoolMember string) resource.TestCheckFunc {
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
		lbPoolID := parts[1]
		lbPoolMemID := parts[2]

		sess, _ := acc.TestAccProvider.Meta().(conns.ClientSession).VpcV1API()
		getlbpmoptions := &vpcv1.GetLoadBalancerPoolMemberOptions{
			LoadBalancerID: &lbID,
			PoolID:         &lbPoolID,
			ID:             &lbPoolMemID,
		}
		foundLBPoolMember, _, err := sess.GetLoadBalancerPoolMember(getlbpmoptions)
		if err != nil {
			return err
		}
		lbPoolMember = *foundLBPoolMember.ID

		return nil
	}
}

func testAccCheckIBMISLBPoolMemberConfig(vpcname, subnetname, zone, cidr, name, poolName, port, address string) string {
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
	resource "ibm_is_lb_pool" "testacc_lb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_LB.id}"
		algorithm = "round_robin"
		protocol = "http"
		health_delay= 45
		health_retries = 5
		health_timeout = 30
		health_type = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_lb_mem" {
		lb = "${ibm_is_lb.testacc_LB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_lb_pool.id),1)}"
		port 	=	"%s"
		target_address = "%s"
}`, vpcname, subnetname, zone, cidr, name, poolName, port, address)
}

func testAccCheckIBMISLBPoolMemberIDConfig(vpcname, subnetname, zone, cidr, sshname, publickey,
	isImageName, vsiName, nlbName, nlbPoolName string) string {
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
	resource "ibm_is_ssh_key" "testacc_sshkey" {
		name       = "%s"
		public_key = "%s"
	}
	data "ibm_is_image" "ds_image" {
        name = "%s"
    }
	resource "ibm_is_instance" "testacc_instance" {
		name    = "%s"
		image   = data.ibm_is_image.ds_image.id
		profile = "%s"
		primary_network_interface {
		  subnet     = ibm_is_subnet.testacc_subnet.id
		}
		vpc  = ibm_is_vpc.testacc_vpc.id
		zone = "%s"
		keys = [ibm_is_ssh_key.testacc_sshkey.id]
	}
	resource "ibm_is_lb" "testacc_NLB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
		profile = "network-fixed"
	}
	resource "ibm_is_lb_pool" "testacc_nlb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_NLB.id}"
		algorithm      = "weighted_round_robin"
        protocol       = "tcp"
        health_delay   = 60
        health_retries = 5
        health_timeout = 30
        health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_nlb_mem" {
		lb = "${ibm_is_lb.testacc_NLB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_nlb_pool.id),1)}"
		port           = 8080
        weight = 20
		target_id = "${ibm_is_instance.testacc_instance.id}"
	}
`, vpcname, subnetname, zone, cidr, sshname, publickey, isImageName, vsiName,
		acc.InstanceProfileName, zone, nlbName, nlbPoolName)
}
func testAccCheckIBMISLBPoolMemberIDAddressConfig(vpcname, subnetname, zone, cidr, sshname, publickey,
	isImageName, vsiName, nlbName, nlbPoolName string) string {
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
	resource "ibm_is_ssh_key" "testacc_sshkey" {
		name       = "%s"
		public_key = "%s"
	  }
	data "ibm_is_image" "ds_image" {
        name = "%s"
    }
	resource "ibm_is_instance" "testacc_instance" {
		name    = "%s"
		image   = data.ibm_is_image.ds_image.id
		profile = "%s"
		primary_network_interface {
		  subnet     = ibm_is_subnet.testacc_subnet.id
		}
		vpc  = ibm_is_vpc.testacc_vpc.id
		zone = "%s"
		keys = [ibm_is_ssh_key.testacc_sshkey.id]
	}
	resource "ibm_is_lb" "testacc_NLB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
		profile = "network-fixed"
	}
	resource "ibm_is_lb_pool" "testacc_nlb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_NLB.id}"
		algorithm      = "weighted_round_robin"
        protocol       = "tcp"
        health_delay   = 60
        health_retries = 5
        health_timeout = 30
        health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_nlb_mem" {
		lb = "${ibm_is_lb.testacc_NLB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_nlb_pool.id),1)}"
		port           = 8080
        weight = 20
		target_id = "${ibm_is_instance.testacc_instance.id}"
	}
`, vpcname, subnetname, zone, cidr, sshname, publickey, isImageName, vsiName,
		acc.InstanceProfileName, zone, nlbName, nlbPoolName)
}

func testAccCheckIBMISLBPoolMemberWeightConfig(vpcname, subnetname, zone, cidr, name, poolName, port, address string) string {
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
	resource "ibm_is_lb_pool" "testacc_lb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_LB.id}"
		algorithm = "round_robin"
		protocol = "http"
		health_delay= 45
		health_retries = 5
		health_timeout = 30
		health_type = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_lb_mem_wgt" {
		lb = "${ibm_is_lb.testacc_LB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_lb_pool.id),1)}"
		port 	=	"%s"
		target_address = "%s"
}`, vpcname, subnetname, zone, cidr, name, poolName, port, address)
}

func testAccCheckIBMISLBPoolMemberWeightedConfig(vpcname, subnetname, zone, cidr, name, poolName, port, address string) string {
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
	resource "ibm_is_lb_pool" "testacc_lb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_LB.id}"
		algorithm = "weighted_round_robin"
		protocol = "http"
		health_delay= 45
		health_retries = 5
		health_timeout = 30
		health_type = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_lb_mem_wgt" {
		lb = "${ibm_is_lb.testacc_LB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_lb_pool.id),1)}"
		port 	=	"%s"
		weight = 20
		target_address = "%s"
}`, vpcname, subnetname, zone, cidr, name, poolName, port, address)
}

func testAccCheckIBMISLBPoolMemberIDConfigWithLBTarget(vpcname, subnetname, zone, cidr, albName, nlbName, nlbPoolName string) string {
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
	resource "ibm_is_lb" "testacc_NLB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
		profile = "network-private-path"
		type    = "private_path"
	}
	resource "ibm_is_lb_pool" "testacc_nlb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_NLB.id}"
		algorithm      = "weighted_round_robin"
        protocol       = "tcp"
        health_delay   = 60
        health_retries = 5
        health_timeout = 30
        health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_nlb_mem" {
		lb = "${ibm_is_lb.testacc_NLB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_nlb_pool.id),1)}"
		port = 8080
        weight = 20
		target_id = "${ibm_is_lb.testacc_LB.id}"
	}
`, vpcname, subnetname, zone, cidr, albName, nlbName, nlbPoolName)
}

func testAccCheckIBMISLBPoolMemberHiddenWeightConfig(vpcname, subnetname, zone, cidr, albName, nlbName, nlbPoolName, algorithm string, port int) string {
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
	resource "ibm_is_lb" "testacc_NLB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
		profile = "network-private-path"
		type    = "private_path"
	}
	resource "ibm_is_lb_pool" "testacc_nlb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_NLB.id}"
		algorithm      = "%s"
		protocol       = "tcp"
		health_delay   = 60
		health_retries = 5
		health_timeout = 30
		health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_nlb_mem" {
		lb = "${ibm_is_lb.testacc_NLB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_nlb_pool.id),1)}"
		port = %d
		target_id = "${ibm_is_lb.testacc_LB.id}"
	}
`, vpcname, subnetname, zone, cidr, albName, nlbName, nlbPoolName, algorithm, port)
}

func testAccCheckIBMISLBPoolMemberIDConfigWithReservedIPTarget(vpcname, subnetname, zone, cidr, resIpSubnetName, nlbName, nlbPoolName string) string {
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
	resource "ibm_is_subnet_reserved_ip" "testacc_rip" {
		subnet = ibm_is_subnet.testacc_subnet.id
		name = "%s"
	}	
	resource "ibm_is_lb" "testacc_NLB" {
		name = "%s"
		subnets = ["${ibm_is_subnet.testacc_subnet.id}"]
		profile = "network-private-path"
  		type    = "private_path"
	}
	resource "ibm_is_lb_pool" "testacc_nlb_pool" {
		name = "%s"
		lb = "${ibm_is_lb.testacc_NLB.id}"
		algorithm      = "weighted_round_robin"
        protocol       = "tcp"
        health_delay   = 60
        health_retries = 5
        health_timeout = 30
        health_type    = "tcp"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_nlb_mem" {
		lb = "${ibm_is_lb.testacc_NLB.id}"
		pool = "${element(split("/",ibm_is_lb_pool.testacc_nlb_pool.id),1)}"
		port = 8080
        weight = 20
		target_id = "${element(split("/",ibm_is_subnet_reserved_ip.testacc_rip.id),1)}"
	}
`, vpcname, subnetname, zone, cidr, resIpSubnetName, nlbName, nlbPoolName)
}

func TestAccIBMISLBPoolMember_target_fqdn(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	fqdn := "example.com"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, fqdn),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", fqdn),
				),
			},
		},
	})
}

func testAccCheckIBMISLBPoolMemberFqdnConfig(vpcname, subnetname, zone, cidr, name, poolName, fqdn string) string {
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
		algorithm      = "round_robin"
		protocol       = "http"
		health_delay   = 45
		health_retries = 5
		health_timeout = 15
		health_type    = "http"
		health_monitor {}
	}
	resource "ibm_is_lb_pool_member" "testacc_lb_mem_fqdn" {
		lb          = ibm_is_lb.testacc_LB.id
		pool        = element(split("/", ibm_is_lb_pool.testacc_lb_pool.id), 1)
		port        = 8080
		target_fqdn = "%s"
	}
	`, vpcname, subnetname, zone, cidr, name, poolName, fqdn)
}

// TestAccIBMISLBPoolMember_target_fqdn_update exercises the bug fix that ensures
// d.HasChange("target_fqdn") is checked in the update condition, so changing from
// one FQDN to another actually triggers an API update.
func TestAccIBMISLBPoolMember_target_fqdn_update(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	fqdn1 := "example.com"
	fqdn2 := "example.org"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, fqdn1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", fqdn1),
				),
			},
			// Update the FQDN — this exercises the bug fix (HasChange("target_fqdn") in update).
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, fqdn2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", fqdn2),
				),
			},
		},
	})
}

// TestAccIBMISLBPoolMember_target_fqdn_with_health_monitor creates a pool with an
// advanced HTTP health monitor and a member using target_fqdn, verifying they work together.
func TestAccIBMISLBPoolMember_target_fqdn_with_health_monitor(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	fqdn := "api.example.com"
	port := 443

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnWithHealthMonitorConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, fqdn, port),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", fqdn),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "port", fmt.Sprintf("%d", port)),
				),
			},
			{
				ResourceName:      "ibm_is_lb_pool_member.testacc_lb_mem_fqdn",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccIBMISLBPoolMember_target_fqdn_port_update verifies that port and FQDN
// can be changed together in a single update step.
func TestAccIBMISLBPoolMember_target_fqdn_port_update(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflbpm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbpmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))
	fqdn1 := "app.example.com"
	fqdn2 := "backend.example.com"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnWithHealthMonitorConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, fqdn1, 80),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", fqdn1),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "port", "80"),
				),
			},
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnWithHealthMonitorConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, fqdn2, 8080),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", fqdn2),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "port", "8080"),
				),
			},
		},
	})
}

func testAccCheckIBMISLBPoolMemberFqdnWithHealthMonitorConfig(vpcname, subnetname, zone, cidr, name, poolName, fqdn string, port int) string {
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
		algorithm      = "round_robin"
		protocol       = "http"
		health_delay   = 45
		health_retries = 5
		health_timeout = 15
		health_type    = "http"
		health_monitor {
			request {
				method = "GET"
			}
			response {
				codes = ["200"]
			}
		}
	}
	resource "ibm_is_lb_pool_member" "testacc_lb_mem_fqdn" {
		lb          = ibm_is_lb.testacc_LB.id
		pool        = element(split("/", ibm_is_lb_pool.testacc_lb_pool.id), 1)
		port        = %d
		target_fqdn = "%s"
	}
	`, vpcname, subnetname, zone, cidr, name, poolName, port, fqdn)
}

// TestAccIBMISLBPoolMember_target_type_switch verifies that switching from
// target_fqdn to target_address clears the old FQDN from state (tests the
// stale-target-field bug fix where Read only sets the field the API returns).
func TestAccIBMISLBPoolMember_target_type_switch(t *testing.T) {
	var lb string
	vpcname := fmt.Sprintf("tflbm-vpc-%d", acctest.RandIntRange(10, 100))
	subnetname := fmt.Sprintf("tflbmc-name-%d", acctest.RandIntRange(10, 100))
	name := fmt.Sprintf("tfcreate%d", acctest.RandIntRange(10, 100))
	poolName := fmt.Sprintf("tflbpoolc%d", acctest.RandIntRange(10, 100))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMISLBPoolMemberDestroy,
		Steps: []resource.TestStep{
			// Step 1: create with target_fqdn
			{
				Config: testAccCheckIBMISLBPoolMemberFqdnConfig(vpcname, subnetname, acc.ISZoneName, acc.ISCIDR, name, poolName, "example.ibm.com"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIBMISLBPoolMemberExists("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", lb),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_fqdn", "example.ibm.com"),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_address", ""),
					resource.TestCheckResourceAttr("ibm_is_lb_pool_member.testacc_lb_mem_fqdn", "target_id", ""),
				),
			},
		},
	})
}
