// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	featuresCount   = "features_count"
	propertiesCount = "properties_count"
	snapshotCount   = "snapshot_count"
)

const (
	collectionResourceName  = "collection"
	collectionResourcesName = "collections"
)

var collectionIncludeValues = []string{Features, Properties, Snapshots, WorkflowApproval}

var collectionIdKeys = []string{CollectionID}

// getFields returns the fields of a collection. Every schema of this package is built from them:
// a resource sets what the user writes (Input), a data source reports what the API returns (Output).
func getCollectionFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetIdentityFields(mode, collectionResourceName),
		GetAuditFields(collectionResourceName),
		map[string]*schema.Schema{
			CollectionID: mode.RequiredForceNew(NewString(
				"Collection Id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			Features:         GetAssociatedSchema("feature", FeatureID, collectionResourceName),
			Properties:       GetAssociatedSchema("property", PropertyID, collectionResourceName),
			Snapshots:        GetAssociatedSchema("git config", GitConfigID, collectionResourceName),
			featuresCount:    AsComputed(NewInt("Number of features associated with the collection.")),
			propertiesCount:  AsComputed(NewInt("Number of properties associated with the collection.")),
			snapshotCount:    AsComputed(NewInt("Number of snapshots associated with the collection.")),
			WorkflowApproval: GetWorkflowApprovalSchema(),
		},
	)
}

// ResourceIBMAppConfigCollection returns the `ibm_app_config_collection` resource.
func ResourceIBMAppConfigCollection() *schema.Resource {
	return NewResource("Collection", collectionIdKeys, getCollectionFields(Input), Calls{
		Create: createCollection,
		Get:    getCollection,
		Update: updateCollection,
		Delete: deleteCollection,
	})
}

func createCollection(c *Call) (any, error) {
	options := c.Client.NewCreateCollectionOptions(c.Text(Name), c.IDs[0])
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateCollectionWithContext(c.Ctx, options)
	return result, err
}

// getCollection asks for the expanded view: without it the API leaves out the description, tags, times and href.
func getCollection(c *Call) (any, *core.DetailedResponse, error) {
	options := c.Client.NewGetCollectionOptions(c.IDs[0]).SetExpand(true)
	return c.Client.GetCollectionWithContext(c.Ctx, options)
}

func updateCollection(c *Call) (any, error) {
	options := c.Client.NewUpdateCollectionOptions(c.IDs[0])
	if err := c.Fill(ForUpdate, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdateCollectionWithContext(c.Ctx, options)
	return result, err
}

func deleteCollection(c *Call) (*core.DetailedResponse, error) {
	_, response, err := c.Client.DeleteCollectionWithContext(c.Ctx, c.Client.NewDeleteCollectionOptions(c.IDs[0]))
	return response, err
}
