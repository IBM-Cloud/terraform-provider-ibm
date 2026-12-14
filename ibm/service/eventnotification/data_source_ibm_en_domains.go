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

func DataSourceIBMEnDomains() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMEnDomainsRead,

		Schema: map[string]*schema.Schema{
			"instance_guid": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Unique identifier for IBM Cloud Event Notifications instance.",
			},
			"search_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Search string for filtering results.",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of domains.",
			},
			"domains": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of domains.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Domain ID.",
						},
						"domain": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the domain.",
						},
						"description": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Description of the domain.",
						},
						"dkim_verification": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "DKIM verification status.",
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
				},
			},
		},
	}
}

func dataSourceIBMEnDomainsRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	enClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_en_domains", "list")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	options := &en.ListDomainsOptions{}

	options.SetInstanceID(d.Get("instance_guid").(string))

	if _, ok := d.GetOk("search_key"); ok {
		options.SetSearch(d.Get("search_key").(string))
	}
	var domainList *en.DomainsList

	finalList := []en.DomainListItem{}

	var offset int64 = 0
	var limit int64 = 100

	options.SetLimit(limit)

	for {
		options.SetOffset(offset)

		result, _, err := enClient.ListDomainsWithContext(context, options)

		domainList = result

		if err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("ListDomainsWithContext failed: %s", err.Error()), "(Data) ibm_en_domains", "list")
			log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
			return tfErr.GetDiag()
		}

		offset = offset + limit

		finalList = append(finalList, result.Domains...)

		if offset > *result.TotalCount {
			break
		}
	}

	domainList.Domains = finalList

	d.SetId(fmt.Sprintf("Domains/%s", *options.InstanceID))

	if err = d.Set("total_count", flex.IntValue(domainList.TotalCount)); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting total_count: %s", err), "(Data) ibm_en_domains", "list")
		return tfErr.GetDiag()
	}

	if domainList.Domains != nil {
		if err = d.Set("domains", enFlattenDomainsList(domainList.Domains)); err != nil {
			tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting domains: %s", err), "(Data) ibm_en_domains", "list")
			return tfErr.GetDiag()
		}
	}

	return nil
}

func enFlattenDomainsList(result []en.DomainListItem) (domains []map[string]interface{}) {
	for _, domainItem := range result {
		domains = append(domains, enDomainListItemToMap(domainItem))
	}

	return domains
}

func enDomainListItemToMap(domainItem en.DomainListItem) (domain map[string]interface{}) {
	domain = map[string]interface{}{}

	if domainItem.ID != nil {
		domain["id"] = domainItem.ID
	}
	if domainItem.Domain != nil {
		domain["domain"] = domainItem.Domain
	}
	if domainItem.Description != nil {
		domain["description"] = domainItem.Description
	}
	if domainItem.DkimVerification != nil {
		domain["dkim_verification"] = domainItem.DkimVerification
	}
	if domainItem.SpfVerification != nil {
		domain["spf_verification"] = domainItem.SpfVerification
	}
	if domainItem.EnAuthVerification != nil {
		domain["en_auth_verification"] = domainItem.EnAuthVerification
	}
	if domainItem.CreatedAt != nil {
		domain["created_at"] = flex.DateTimeToString(domainItem.CreatedAt)
	}
	if domainItem.UpdatedAt != nil {
		domain["updated_at"] = flex.DateTimeToString(domainItem.UpdatedAt)
	}

	return domain
}
