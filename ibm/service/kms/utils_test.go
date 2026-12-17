package kms_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
	"github.com/IBM/go-sdk-core/v5/core"
	kp "github.com/IBM/keyprotect-go-client/ibmkeyprotectapiv2"
)

const (
	ibmKMSResourceNamePrefix = "test-acc-ibm-kms"
)

// TODO: adding sweepers to clean up after tests would be nice.
// Reference: https://developer.hashicorp.com/terraform/plugin/sdkv2/testing/acceptance-tests/sweepers

// func init() {
// 	resource.AddTestSweepers("IBM_KMS", &resource.Sweeper{
// 		Name: "IBM_KMS",
// 		F: func(region string) error {
// 			rsConClient, err := meta.(conns.ClientSession).ResourceControllerV2API()
// 			if err != nil {
// 				return flex.FmtErrorf("Error getting client: %s", err)
// 			}
// 			conn := client.(*ExampleClient)

// 			instances, err := conn.DescribeComputeInstances()
// 			if err != nil {
// 				return flex.FmtErrorf("Error getting instances: %s", err)
// 			}
// 			for _, instance := range instances {
// 				if strings.HasPrefix(instance.Name, "test-acc") {
// 					err := conn.DestroyInstance(instance.ID)

// 					if err != nil {
// 						log.Printf("Error destroying %s during sweep: %s", instance.Name, err)
// 					}
// 				}
// 			}
// 			return nil
// 		},
// 	})
// }

func addPrefixToResourceName(resourceName string) string {
	return fmt.Sprintf("%s-%s", ibmKMSResourceNamePrefix, resourceName)
}

// kmsInstanceConfig returns the kms_instance resource block, or the existing
// instance locals when IBM_KMS_INSTANCE_ID is set. Wrap the final config with
// acc.KmsUseExistingInstance to repoint the guid references.
func kmsInstanceConfig(instanceName string) string {
	if acc.KmsInstanceID != "" {
		return acc.KmsExistingInstanceConfig()
	}
	return fmt.Sprintf(`
	resource "ibm_resource_instance" "kms_instance" {
		name              = "%s"
		service           = "kms"
		plan              = "tiered-pricing"
		location          = "us-south"
	}`, addPrefixToResourceName(instanceName))
}

func convertMapToTerraformConfigString(mapToConv map[string]string) string {
	// For maximum flexibility, this will not escape or parse anything
	output := "{"
	for k, v := range mapToConv {
		output += fmt.Sprintf("%s = %s \n", k, v)
	}
	output += "}"
	return output
}

func wrapQuotes(input string) string {
	return fmt.Sprintf("\"%s\"", input)
}

// keyCreateBody wraps a key resource in the metadata/resources envelope the API expects.
func keyCreateBody(resource map[string]interface{}) (io.ReadCloser, error) {
	return mapToReadCloser(map[string]interface{}{
		"metadata": map[string]interface{}{
			"collectionType":  kp.CollectionMetadata_CollectionType_ApplicationVndIbmKmsKeyJSON,
			"collectionTotal": 1,
		},
		"resources": []interface{}{resource},
	})
}

func mapToReadCloser(data map[string]interface{}) (io.ReadCloser, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	reader := bytes.NewReader(jsonBytes)
	readCloser := io.NopCloser(reader)
	return readCloser, nil
}

func keyCreateResource(keyName string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "application/vnd.ibm.kms.key+json",
		"name":        keyName,
		"description": "A Key Protect key used for integration testing",
		"extractable": false,
	}
}

// newKPClient returns a Key Protect API client built from the environment.
func newKPClient(t *testing.T) *kp.IbmKeyProtectApiV2 {
	t.Helper()

	kpAPI, err := kp.NewIbmKeyProtectApiV2(&kp.IbmKeyProtectApiV2Options{
		URL: EnvFallBack([]string{"IBMCLOUD_KP_API_ENDPOINT"}, ""),
		Authenticator: &core.IamAuthenticator{
			ApiKey: EnvFallBack([]string{"IBMCLOUD_API_KEY", "IC_API_KEY"}, ""),
			URL:    EnvFallBack([]string{"IBMCLOUD_IAM_API_ENDPOINT"}, "iam.cloud.ibm.com"),
		},
	})
	if err != nil {
		t.Fatalf("[ERROR]: could not create Key Protect client: %v", err)
	}
	return kpAPI
}

// createPreTestKey creates a key directly through the Key Protect API in the
// instance given by IBM_KMS_INSTANCE_ID and deletes it when the test ends.
// It skips the test if IBM_KMS_INSTANCE_ID is unset. Returns the instance ID and key ID.
func createPreTestKey(t *testing.T, keyName string) (instanceID, keyID string) {
	t.Helper()

	instanceID = os.Getenv("IBM_KMS_INSTANCE_ID")
	if instanceID == "" {
		t.Skip("IBM_KMS_INSTANCE_ID has to be set for this resource")
	}

	kpAPI := newKPClient(t)

	body, err := keyCreateBody(keyCreateResource(keyName))
	if err != nil {
		t.Fatalf("[ERROR]: could not create key request body: %v", err)
	}

	key, _, err := kpAPI.CreateKey(kpAPI.NewCreateKeyOptions(instanceID, body))
	if err != nil {
		t.Fatalf("failed to create prerequisite key: %v", err)
	}
	keyID = *key.Resources[0].ID

	t.Cleanup(func() {
		if _, _, err := kpAPI.DeleteKey(kpAPI.NewDeleteKeyOptions(keyID, instanceID)); err != nil {
			t.Logf("[WARNING]: failed to clean up out-of-band key %s: %v", keyID, err)
		}
	})
	return instanceID, keyID
}

func EnvFallBack(envs []string, defaultValue string) string {
	for _, k := range envs {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return defaultValue
}
