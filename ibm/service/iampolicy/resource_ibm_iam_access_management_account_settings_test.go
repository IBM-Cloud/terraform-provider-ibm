// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package iampolicy_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/iampolicy"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/platform-services-go-sdk/iampolicymanagementv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccIBMIAMAccountSettingsExternalInteraction_User(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionRead(acc.IAMAccountId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.state", "enabled"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.external_allowed_accounts.#", "0"),
				),
			},
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionUpdate(acc.IAMAccountId, "user", "service_id", "service"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.state", "monitor"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.external_allowed_accounts.#", "2"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.external_allowed_accounts.0", "account_id_01"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.external_allowed_accounts.1", "account_id_02"),
				),
			},
		},
	})
}

func TestAccIBMIAMAccountSettingsExternalInteraction_ServiceID(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionRead(acc.IAMAccountId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.0.state", "enabled"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.0.external_allowed_accounts.#", "0"),
				),
			},
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionUpdate(acc.IAMAccountId, "service_id", "user", "service"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.0.state", "monitor"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.0.external_allowed_accounts.#", "2"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.0.external_allowed_accounts.0", "account_id_01"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.0.external_allowed_accounts.1", "account_id_02"),
				),
			},
		},
	})
}

func TestAccIBMIAMAccountSettingsExternalInteraction_Service(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionRead(acc.IAMAccountId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.0.state", "enabled"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.0.external_allowed_accounts.#", "0"),
				),
			},
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionUpdate(acc.IAMAccountId, "service", "user", "service_id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.0.state", "monitor"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.0.external_allowed_accounts.#", "2"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.0.external_allowed_accounts.0", "account_id_01"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.0.external_allowed_accounts.1", "account_id_02"),
				),
			},
		},
	})
}

func TestAccIBMIAMAccountSettingsExternalInteraction_Restore(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionRestoreOriginal(acc.IAMAccountId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_iam_account_settings_external_interaction.initial_settings", "external_account_identity_interaction.0.identity_types.0.user.0.state", "enabled"),
					resource.TestCheckResourceAttr("data.ibm_iam_account_settings_external_interaction.initial_settings", "external_account_identity_interaction.0.identity_types.0.user.0.external_allowed_accounts.#", "0"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.restored_settings", "external_account_identity_interaction.0.identity_types.0.user.0.state", "enabled"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.restored_settings", "external_account_identity_interaction.0.identity_types.0.user.0.external_allowed_accounts.#", "0"),
				),
			},
		},
	})
}

// Configures a single identity type. The test framework fails the step if the plan after apply is
// not empty, which is what catches the identity types that the API returns but are not configured.
func TestAccIBMIAMAccountSettingsExternalInteraction_SingleIdentityType(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckIBMIAMAccountSettingsExternalInteractionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIAMAccountSettingsExternalInteractionSingleType(acc.IAMAccountId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.#", "1"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.user.0.state", "monitor"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service_id.#", "0"),
					resource.TestCheckResourceAttr("ibm_iam_account_settings_external_interaction.settings", "external_account_identity_interaction.0.identity_types.0.service.#", "0"),
				),
			},
		},
	})
}

// Destroy resets every identity type to enabled with no external accounts.
func testAccCheckIBMIAMAccountSettingsExternalInteractionDestroy(s *terraform.State) error {
	iamPolicyManagementClient, err := acc.TestAccProvider.Meta().(conns.ClientSession).IAMPolicyManagementV1API()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ibm_iam_account_settings_external_interaction" {
			continue
		}

		accountID := rs.Primary.ID
		settings, _, err := iamPolicyManagementClient.GetSettings(&iampolicymanagementv1.GetSettingsOptions{AccountID: &accountID})
		if err != nil {
			return fmt.Errorf("Error checking ibm_iam_account_settings_external_interaction (%s) has been reset: %s", accountID, err)
		}

		identityTypes := settings.ExternalAccountIdentityInteraction.IdentityTypes
		for name, identityType := range map[string]*iampolicymanagementv1.IdentityTypesBase{
			"user":       identityTypes.User,
			"service_id": identityTypes.ServiceID,
			"service":    identityTypes.Service,
		} {
			if identityType == nil || *identityType.State != "enabled" || len(identityType.ExternalAllowedAccounts) != 0 {
				return fmt.Errorf("ibm_iam_account_settings_external_interaction (%s) was not reset to the default for identity type %s", accountID, name)
			}
		}
	}
	return nil
}

func testAccCheckIBMIAMAccountSettingsExternalInteractionRead(accountID string) string {
	return fmt.Sprintf(` 
		resource "ibm_iam_account_settings_external_interaction" "settings" {
			account_id = "%s"

			external_account_identity_interaction {
			  identity_types {
			    user {
			      state                     = "enabled"
                  external_allowed_accounts = []
			    }

                service_id {
			      state                     = "enabled"
                  external_allowed_accounts = []
			    }

                service {
			      state                     = "enabled"
                  external_allowed_accounts = []
			    }
              }
            }
	  }
	`, accountID)
}

func testAccCheckIBMIAMAccountSettingsExternalInteractionSingleType(accountID string) string {
	return fmt.Sprintf(`
		resource "ibm_iam_account_settings_external_interaction" "settings" {
			account_id = "%s"

			external_account_identity_interaction {
			  identity_types {
			    user {
			      state                     = "monitor"
			      external_allowed_accounts = ["account_id_01", "account_id_02"]
			    }
			  }
			}
		}
	`, accountID)
}

func testAccCheckIBMIAMAccountSettingsExternalInteractionUpdate(accountID string, type1 string, type2 string, type3 string) string {
	return fmt.Sprintf(` 
		resource "ibm_iam_account_settings_external_interaction" "settings" {
			account_id = "%s"

			external_account_identity_interaction {
			  identity_types {
			    %s {
			      state                     = "monitor"
                  external_allowed_accounts = ["account_id_01", "account_id_02"]
			    }

                %s {
			      state                     = "enabled"
                  external_allowed_accounts = []
			    }

                %s {
			      state                     = "enabled"
                  external_allowed_accounts = []
			    }
              }
            }
	  }
	`, accountID, type1, type2, type3)
}

func testAccCheckIBMIAMAccountSettingsExternalInteractionRestoreOriginal(accountID string) string {
	return fmt.Sprintf(`
		data "ibm_iam_account_settings_external_interaction" "initial_settings" {
			account_id = "%s"
		}

        resource "ibm_iam_account_settings_external_interaction" "restored_settings" {
			account_id = "%s"
		
			external_account_identity_interaction {
			  identity_types {
				user {
				  state                     = one(one(one(data.ibm_iam_account_settings_external_interaction.initial_settings.external_account_identity_interaction[*]).identity_types[*]).user[*]).state
				  external_allowed_accounts = one(one(one(data.ibm_iam_account_settings_external_interaction.initial_settings.external_account_identity_interaction[*]).identity_types[*]).user[*]).external_allowed_accounts
				}
		
				service_id {
			      state                     = one(one(one(data.ibm_iam_account_settings_external_interaction.initial_settings.external_account_identity_interaction[*]).identity_types[*]).service_id[*]).state
				  external_allowed_accounts = one(one(one(data.ibm_iam_account_settings_external_interaction.initial_settings.external_account_identity_interaction[*]).identity_types[*]).service_id[*]).external_allowed_accounts
			    }

                service {
			      state                     = one(one(one(data.ibm_iam_account_settings_external_interaction.initial_settings.external_account_identity_interaction[*]).identity_types[*]).service[*]).state
				  external_allowed_accounts = one(one(one(data.ibm_iam_account_settings_external_interaction.initial_settings.external_account_identity_interaction[*]).identity_types[*]).service[*]).external_allowed_accounts
			    }
			  }
			}
		}
	`, accountID, accountID)
}

// fakeIAMPolicyManagementSession returns a client pointed at a local test server so the
// resource's Read can run without IBM Cloud credentials.
type fakeIAMPolicyManagementSession struct {
	conns.ClientSession
	client *iampolicymanagementv1.IamPolicyManagementV1
}

func (s fakeIAMPolicyManagementSession) IAMPolicyManagementV1API() (*iampolicymanagementv1.IamPolicyManagementV1, error) {
	return s.client, nil
}

// The IAM API always returns every identity type, whatever the configuration contains.
const fakeAccessManagementSettingsResponse = `{
  "external_account_identity_interaction": {
    "identity_types": {
      "user":       {"state": "limited", "external_allowed_accounts": []},
      "service":    {"state": "enabled", "external_allowed_accounts": []},
      "service_id": {"state": "enabled", "external_allowed_accounts": []}
    }
  }
}`

func newFakeIAMPolicyManagementSession(t *testing.T) fakeIAMPolicyManagementSession {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fakeAccessManagementSettingsResponse))
	}))
	t.Cleanup(server.Close)

	client, err := iampolicymanagementv1.NewIamPolicyManagementV1(&iampolicymanagementv1.IamPolicyManagementV1Options{
		URL:           server.URL,
		Authenticator: &core.NoAuthAuthenticator{},
	})
	if err != nil {
		t.Fatalf("creating fake IAM policy management client: %s", err)
	}
	return fakeIAMPolicyManagementSession{client: client}
}

// The API values returned by the fake server, keyed by identity type. A configuration that
// declares an identity type uses the same values, so any diff comes from the schema handling
// and not from a real change.
var fakeAccessManagementSettingsStates = map[string]string{
	"user":       "limited",
	"service":    "enabled",
	"service_id": "enabled",
}

func TestIBMIAMAccountSettingsExternalInteraction_ReadKeepsOnlyConfiguredIdentityTypes(t *testing.T) {
	testCases := map[string][]string{
		"user only":              {"user"},
		"service only":           {"service"},
		"service_id only":        {"service_id"},
		"user and service":       {"user", "service"},
		"all identity types":     {"user", "service", "service_id"},
		"service and service_id": {"service", "service_id"},
	}

	for name, configuredTypes := range testCases {
		t.Run(name, func(t *testing.T) {
			identityTypes := map[string]interface{}{}
			for _, identityType := range configuredTypes {
				identityTypes[identityType] = []interface{}{map[string]interface{}{
					"state":                     fakeAccessManagementSettingsStates[identityType],
					"external_allowed_accounts": []interface{}{},
				}}
			}
			config := map[string]interface{}{
				"account_id": "test-account-id",
				"external_account_identity_interaction": []interface{}{map[string]interface{}{
					"identity_types": []interface{}{identityTypes},
				}},
			}

			ctx := context.Background()
			meta := newFakeIAMPolicyManagementSession(t)
			r := iampolicy.ResourceIBMIAMAccountSettingsExternalInteraction()

			// Read runs at the end of create, with the planned (configured) values in d.
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			if diags := r.ReadContext(ctx, d, meta); diags.HasError() {
				t.Fatalf("read failed: %v", diags)
			}

			// The API returns every identity type, so state must only hold the configured ones.
			interaction := d.Get("external_account_identity_interaction").(*schema.Set).List()[0].(map[string]interface{})
			stateTypes := interaction["identity_types"].(*schema.Set).List()[0].(map[string]interface{})
			for _, identityType := range []string{"user", "service", "service_id"} {
				expected := 0
				if _, configured := identityTypes[identityType]; configured {
					expected = 1
				}
				if actual := stateTypes[identityType].(*schema.Set).Len(); actual != expected {
					t.Errorf("expected %d %s element(s) in state, got %d", expected, identityType, actual)
				}
			}

			diff, err := r.Diff(ctx, d.State(), terraform.NewResourceConfigRaw(config), meta)
			if err != nil {
				t.Fatalf("diff failed: %s", err)
			}
			if diff != nil && !diff.Empty() {
				keys := make([]string, 0, len(diff.Attributes))
				for key := range diff.Attributes {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				t.Fatalf("expected no diff after read, got changes to: %s", strings.Join(keys, ", "))
			}
		})
	}
}
