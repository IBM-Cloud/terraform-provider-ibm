// Copyright IBM Corp. 2017, 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package kms

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceIBMkey() *schema.Resource {
	return &schema.Resource{
		ReadContext:        dataSourceIBMKeyRead,
		DeprecationMessage: "Use data.ibm_kms_key instead.",
		Schema: map[string]*schema.Schema{
			"key_protect_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"instance_id"},
			},
			"instance_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"key_protect_id"},
			},
			"key_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"keys": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"crn": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"standard_key": {
							Type:     schema.TypeBool,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMKeyRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	// Emit a deprecation warning
	diags = append(diags, diag.Diagnostic{
		Severity: diag.Error,
		Summary:  "Resource or behavior is deprecated",
		Detail:   "This resource/configuration is deprecated. Please migrate to data_source_ibm_kms_key instead.",
	})

	// ... rest of your Read logic ...

	return diags
}
