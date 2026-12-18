// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"testing"
)

func TestCollectionSchemasAreValid(t *testing.T) {
	ValidateDataSource(t, "collection", DataSourceIBMAppConfigCollection())
	ValidateDataSource(t, "collections", DataSourceIBMAppConfigCollections())
	ValidateResource(t, "collection", ResourceIBMAppConfigCollection())
}
