// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceIBMAppConfigOriginConfig returns the origin config data source.
func DataSourceIBMAppConfigOriginConfig() *schema.Resource {
	return NewDataSource("Origin config", nil, getOriginConfigFields(Output), readOriginConfig)
}

func readOriginConfig(c *Call) (any, error) {
	result, _, err := getOriginConfig(c)
	return result, err
}
