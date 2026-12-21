// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package secretsmanager_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM/secrets-manager-go-sdk/v2/secretsmanagerv2"
)

var secretVersionSecretName = "terraform-test-external-arbitrary-secret"
var secretVersionPayload = "secret-version-payload"
var modifiedSecretVersionPayload = "modified-secret-version-payload"

func TestAccIbmSmExternalArbitrarySecretBasic(t *testing.T) {
	versionResource := "ibm_sm_external_arbitrary_secret.sm_external_arbitrary_secret"
	secretResource := "ibm_sm_arbitrary_secret.sm_external_arbitrary_secret_parent"
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIbmSmArbitrarySecretDestroy,
		Steps: []resource.TestStep{
			{
				Config: externalArbitrarySecretConfig(secretVersionPayload),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(versionResource, "id"),
					resource.TestCheckResourceAttrSet(versionResource, "created_by"),
					resource.TestCheckResourceAttrSet(versionResource, "created_at"),
					resource.TestCheckResourceAttr(versionResource, "secret_type", "arbitrary"),
					resource.TestCheckResourceAttr(versionResource, "secret_name", secretVersionSecretName),
					resource.TestCheckResourceAttr(versionResource, "payload_available", "true"),
					resource.TestCheckResourceAttr(versionResource, "version_custom_metadata.source", "terraform"),
					testAccCheckIbmSmExternalArbitrarySecretPayload(secretResource, secretVersionPayload, 2),
				),
			},
			{
				// A payload change must create another version, not delete anything.
				Config: externalArbitrarySecretConfig(modifiedSecretVersionPayload),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(versionResource, "id"),
					testAccCheckIbmSmExternalArbitrarySecretPayload(secretResource, modifiedSecretVersionPayload, 3),
				),
			},
		},
	})
}

func externalArbitrarySecretConfig(versionPayload string) string {
	return fmt.Sprintf(`
		resource "ibm_sm_arbitrary_secret" "sm_external_arbitrary_secret_parent" {
			instance_id = "%[1]s"
			region      = "%[2]s"
			name        = "%[3]s"
			payload     = "initial-payload"

			lifecycle {
				ignore_changes = [payload]
			}
		}

		resource "ibm_sm_external_arbitrary_secret" "sm_external_arbitrary_secret" {
			instance_id = "%[1]s"
			region      = "%[2]s"
			secret_id   = ibm_sm_arbitrary_secret.sm_external_arbitrary_secret_parent.secret_id
			payload     = "%[4]s"
			version_custom_metadata = {
				source = "terraform"
			}
		}`, acc.SecretsManagerInstanceID, acc.SecretsManagerInstanceRegion, secretVersionSecretName, versionPayload)
}

// testAccCheckIbmSmExternalArbitrarySecretPayload checks that the current payload of the parent
// secret matches the expected value and that the expected number of versions exists.
func testAccCheckIbmSmExternalArbitrarySecretPayload(secretResource, expectedPayload string, expectedVersions int64) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		secretIntf, err := getSecret(s, secretResource)
		if err != nil {
			return err
		}
		secret, ok := secretIntf.(*secretsmanagerv2.ArbitrarySecret)
		if !ok {
			return fmt.Errorf("secret %s is not an arbitrary secret", secretResource)
		}
		if secret.Payload == nil || *secret.Payload != expectedPayload {
			return fmt.Errorf("wrong payload in current version of %s", secretResource)
		}
		if secret.VersionsTotal == nil || *secret.VersionsTotal != expectedVersions {
			return fmt.Errorf("expected %d versions, got %v", expectedVersions, secret.VersionsTotal)
		}
		return nil
	}
}
