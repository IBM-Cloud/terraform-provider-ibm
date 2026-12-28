// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	allowedOrigins = "allowed_origins"
)

const originConfigResourceName = "origin config"

func getOriginConfigFields(mode Mode) map[string]*schema.Schema {
	return Merge(
		GetAuditFields(originConfigResourceName),
		map[string]*schema.Schema{
			allowedOrigins: mode.Required(NewStringList("List of allowed origins.")),
		},
	)
}

// ResourceIBMAppConfigOriginConfig returns the origin config resource. The API has no call to delete the
// origin config, so destroying the resource only removes it from the state.
func ResourceIBMAppConfigOriginConfig() *schema.Resource {
	return NewResource("Origin config", nil, getOriginConfigFields(Input), Calls{
		Create: saveOriginConfig,
		Get:    getOriginConfig,
		Update: saveOriginConfig,
	})
}

func getOriginConfig(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.ListOriginconfigsWithContext(c.Ctx, c.Client.NewListOriginconfigsOptions())
}

// saveOriginConfig sets the allowed origins of the instance. The API has one call for it, for the first
// time and for each change.
func saveOriginConfig(c *Call) (any, error) {
	options := c.Client.NewUpdateOriginconfigsOptions(nil)
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdateOriginconfigsWithContext(c.Ctx, options)
	return result, err
}
