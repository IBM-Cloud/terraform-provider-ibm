// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"context"
	"fmt"
	"strings"

	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	eventNotificationsEndpoint          = "event_notifications_endpoint"
	eventNotificationsInstanceCrn       = "event_notifications_instance_crn"
	eventNotificationsSourceDescription = "event_notifications_source_description"
	eventNotificationsSourceId          = "event_notifications_source_id"
	eventNotificationsSourceName        = "event_notifications_source_name"
	integrationType                     = "integration_type"
	keyStatus                           = "key_status"
	kmsEndpoint                         = "kms_endpoint"
	kmsInstanceCrn                      = "kms_instance_crn"
	kmsSchemeType                       = "kms_scheme_type"
	rootKeyId                           = "root_key_id"
)

const (
	integrationResourceName  = "integration"
	integrationResourcesName = "integrations"
)

const (
	typeEventNotifications = "EVENT_NOTIFICATIONS"
	typeKMS                = "KMS"
)

var types = []string{typeEventNotifications, typeKMS}

// requiredMetadata lists the settings that an integration of each type needs.
var integrationRequiredMetadata = map[string][]string{
	typeEventNotifications: {eventNotificationsInstanceCrn, eventNotificationsEndpoint, eventNotificationsSourceName},
	typeKMS:                {kmsInstanceCrn, kmsEndpoint, rootKeyId},
}

var integrationIdKeys = []string{IntegrationID}

// getMetadata returns the settings of an integration. Which ones apply depends on the integration type:
// the `event_notifications_*` ones for EVENT_NOTIFICATIONS and the `kms_*` ones and `root_key_id` for KMS.
func getMetadata(mode Mode) *schema.Schema {
	text := func(description string) *schema.Schema { return mode.Optional(NewString(description)) }
	fields := map[string]*schema.Schema{
		eventNotificationsInstanceCrn: text("The CRN of the Event Notifications service instance."),
		eventNotificationsEndpoint:    text("The URL endpoint of the Event Notifications service instance."),
		kmsInstanceCrn:                text("The CRN of the Key Protect service instance."),
		kmsEndpoint:                   text("The URL endpoint of the Key Protect instance."),
		rootKeyId:                     text("The root key id of the Key Protect instance."),
	}
	// The API takes the source name and description on creation, and returns the source id and the key
	// status instead. The returned ones are outputs, also in a resource.
	fields[eventNotificationsSourceId] = AsComputed(NewString("Event Notifications source id."))
	fields[keyStatus] = AsComputed(NewString("Key Protect instance root key status."))
	fields[kmsSchemeType] = AsComputed(NewString(`For the service name "kms" the schema type is "BYOK".`))
	if mode == Input {
		fields[eventNotificationsSourceName] = text(
			"Source name. This name is shown in the sources page of your Event Notifications instance.",
		)
		fields[eventNotificationsSourceDescription] = text(
			"Source description. This description is shown in the sources page of your Event Notifications instance.",
		)
	}
	field := NewObject("Settings of the integration, which depend on the integration type.", fields)
	return mode.RequiredForceNew(field)
}

func getIntegrationFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetAuditFields(integrationResourceName),
		map[string]*schema.Schema{
			IntegrationID: mode.RequiredForceNew(NewString(
				"Integration id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			integrationType: mode.RequiredForceNew(NewEnum("Integration type.", types...)),
			Metadata:        getMetadata(mode),
		},
	)
}

// ResourceIBMAppConfigIntegration returns the integration resource. The API has no call to update an integration,
// so every field of it forces a new one.
func ResourceIBMAppConfigIntegration() *schema.Resource {
	res := NewResource("Integration", integrationIdKeys, getIntegrationFields(Input), Calls{
		Create: createIntegration,
		Get:    getIntegration,
		Delete: deleteIntegration,
	})
	res.CustomizeDiff = integrationValidateMetadata
	return res
}

func createIntegration(c *Call) (any, error) {
	// The API models the metadata as an interface, so it is filled apart from the other fields.
	metadata := &appconfigurationv1.CreateIntegrationMetadata{}
	if err := DecodeField(c.Data, c.Schema, Metadata, metadata); err != nil {
		return nil, err
	}
	options := c.Client.NewCreateIntegrationOptions(c.IDs[0], c.Text(integrationType), metadata)
	result, _, err := c.Client.CreateIntegrationWithContext(c.Ctx, options)
	if err != nil {
		return nil, err
	}
	return keepSourceFields(c, result)
}

func getIntegration(c *Call) (any, *core.DetailedResponse, error) {
	result, response, err := c.Client.GetIntegrationWithContext(c.Ctx, c.Client.NewGetIntegrationOptions(c.IDs[0]))
	if err != nil {
		return nil, response, err
	}
	fields, err := keepSourceFields(c, result)
	return fields, response, err
}

func deleteIntegration(c *Call) (*core.DetailedResponse, error) {
	return c.Client.DeleteIntegrationWithContext(c.Ctx, c.Client.NewDeleteIntegrationOptions(c.IDs[0]))
}

// keepSourceFields adds the source name and description the user wrote to the metadata of the result.
// The API takes them on creation but does not return them, and a changed value would replace the integration.
func keepSourceFields(c *Call, result any) (map[string]any, error) {
	fields, err := FieldMap(result)
	if err != nil {
		return nil, err
	}
	configuredMetadata, _ := c.Data.Get(Metadata).([]any)
	metadata, _ := fields[Metadata].(map[string]any)
	if len(configuredMetadata) == 0 || metadata == nil {
		return fields, nil
	}
	source, _ := configuredMetadata[0].(map[string]any)
	for _, key := range []string{eventNotificationsSourceName, eventNotificationsSourceDescription} {
		if value, _ := source[key].(string); value != "" {
			metadata[key] = value
		}
	}
	return fields, nil
}

// validateMetadata fails the plan when the metadata lacks a setting that the integration type needs.
// A value that is not known yet, e.g. the output of another resource, is checked when it is known.
func integrationValidateMetadata(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if !diff.NewValueKnown(integrationType) {
		return nil
	}
	var missing []string
	for _, key := range integrationRequiredMetadata[diff.Get(integrationType).(string)] {
		path := fmt.Sprintf("%s.0.%s", Metadata, key)
		if diff.NewValueKnown(path) && diff.Get(path).(string) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("metadata of an integration of type %s requires: %s",
			diff.Get(integrationType), strings.Join(missing, ", "))
	}
	return nil
}
