// Copyright IBM Corp. 2024 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification

import (
	"context"
	"fmt"
	"log"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	en "github.com/IBM/event-notifications-go-admin-sdk/eventnotificationsv1"
)

func DataSourceIBMEnDomain() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMEnDomainRead,

		Schema: map[string]*schema.Schema{
			"instance_guid": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Unique identifier for IBM Cloud Event Notifications instance.",
			},
			"domain_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Unique identifier for Domain.",
			},
			"domain": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Name of the Domain.",
			},
			"description": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Description of the Domain.",
			},
			"dkim_config": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "DNS TXT record configuration for DKIM domain verification.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"txt_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "TXT record name.",
						},
						"txt_value": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "TXT record value.",
						},
					},
				},
			},
			"dkim_verification": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "DKIM verification status.",
			},
			"spf_config": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "DNS TXT record configuration for SPF domain verification.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"txt_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "TXT record name.",
						},
						"txt_value": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "TXT record value.",
						},
					},
				},
			},
			"spf_verification": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "SPF verification status.",
			},
			"en_auth_verification": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Whether the Event Notifications authentication verification is complete.",
			},
			"created_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Created time.",
			},
			"updated_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Last updated time.",
			},
		},
	}
}

func dataSourceIBMEnDomainRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	enClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_en_domain", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	options := &en.GetDomainOptions{}

	options.SetInstanceID(d.Get("instance_guid").(string))
	options.SetID(d.Get("domain_id").(string))

	result, _, err := enClient.GetDomainWithContext(context, options)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetDomainWithContext failed: %s", err.Error()), "(Data) ibm_en_domain", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(fmt.Sprintf("%s/%s", *options.InstanceID, *options.ID))

	if err = d.Set("domain", result.Domain); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting domain: %s", err), "(Data) ibm_en_domain", "read")
		return tfErr.GetDiag()
	}

	if result.Description != nil {
		if err = d.Set("description", result.Description); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting description: %s", err), "(Data) ibm_en_domain", "read")
			return tfErr.GetDiag()
		}
	}

	if result.DkimConfig != nil {
		if err = d.Set("dkim_config", enFlattenDomainConfig(result.DkimConfig)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting dkim_config: %s", err), "(Data) ibm_en_domain", "read")
			return tfErr.GetDiag()
		}
	}

	if err = d.Set("dkim_verification", result.DkimVerification); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting dkim_verification: %s", err), "(Data) ibm_en_domain", "read")
		return tfErr.GetDiag()
	}

	if result.SpfConfig != nil {
		if err = d.Set("spf_config", enFlattenDomainConfig(result.SpfConfig)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting spf_config: %s", err), "(Data) ibm_en_domain", "read")
			return tfErr.GetDiag()
		}
	}

	if err = d.Set("spf_verification", result.SpfVerification); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting spf_verification: %s", err), "(Data) ibm_en_domain", "read")
		return tfErr.GetDiag()
	}

	if err = d.Set("en_auth_verification", result.EnAuthVerification); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting en_auth_verification: %s", err), "(Data) ibm_en_domain", "read")
		return tfErr.GetDiag()
	}

	if result.CreatedAt != nil {
		if err = d.Set("created_at", flex.DateTimeToString(result.CreatedAt)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting created_at: %s", err), "(Data) ibm_en_domain", "read")
			return tfErr.GetDiag()
		}
	}

	if result.UpdatedAt != nil {
		if err = d.Set("updated_at", flex.DateTimeToString(result.UpdatedAt)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting updated_at: %s", err), "(Data) ibm_en_domain", "read")
			return tfErr.GetDiag()
		}
	}

	return nil
}
