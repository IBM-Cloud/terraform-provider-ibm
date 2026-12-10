// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package eventnotification

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
	"github.com/IBM/event-notifications-go-admin-sdk/eventnotificationsv1"
)

func DataSourceIBMEnMetricsReports() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMEnMetricsReportsRead,

		Schema: map[string]*schema.Schema{
			"instance_id": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "Unique identifier for IBM Cloud Event Notifications instance.",
			},
			"gte": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "GTE (greater than equal), start timestamp in UTC.",
			},
			"lte": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "LTE (less than equal), end timestamp in UTC.",
			},
			"destination_type": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Destination type for which metrics are requested. Supported values: smtp_custom, smtp_interface. Required when querying metrics for custom email destinations.",
			},
			"destination_id": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Unique identifiers for Destinations (UUID v4 each). Multiple values allowed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"subscription_id": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Unique identifier for Subscription.",
			},
			"notification_id": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Notification Id.",
			},
			"source_id": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Unique identifiers for Sources. Multiple values allowed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"topic_id": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Unique identifiers for Topics (UUID v4 each). Multiple values allowed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"template_id": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Unique identifiers for Templates (UUID v4 each). Multiple values allowed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"smtp_config_id": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "SMTP configuration ID. Multiple values allowed. Not allowed together with destination_type=smtp_custom.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"domain": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Sending domains. Multiple values allowed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"username": &schema.Schema{
				Type:        schema.TypeList,
				Optional:    true,
				Description: "SMTP usernames. Multiple values allowed.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"email_to": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Receiver email id.",
			},
			"email_from": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Sender email address.",
			},
			"subject": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Email subject.",
			},
			"status": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by delivery status. If omitted, all statuses are returned.",
			},
			"metrics": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Description: "array of report records.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"timestamp": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Time of the latest event.",
						},
						"status": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Delivery status of an email metric.",
						},
						"notification_type": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Notification type.",
						},
						"subscription_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Subscription ID.",
						},
						"notification_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Notification ID.",
						},
						"destination_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Destination ID.",
						},
						"topic_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Topic ID.",
						},
						"source_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Source ID.",
						},
						"template_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Template ID.",
						},
						"email_address": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Recipient email.",
						},
						"email_from": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Sender email address.",
						},
						"sender_name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Sender display name.",
						},
						"subject": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Email subject.",
						},
						"error_message": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Bounce or deferral reason, empty if none.",
						},
						"ip_address": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Sending IP.",
						},
						"domain": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Sending domain.",
						},
						"username": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "SMTP username.",
						},
						"smtp_config_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "SMTP configuration ID.",
						},
						"sent": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Submitted timestamp.",
						},
						"delivered": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Delivered timestamp.",
						},
						"opened": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Opened timestamp.",
						},
						"bounced": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Bounced timestamp.",
						},
						"deferred": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Deferred timestamp.",
						},
						"clicks": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Link clicks.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"url": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Clicked URL.",
									},
									"clicked_at": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Time of the click.",
									},
								},
							},
						},
					},
				},
			},
			"total_count": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "total number of report records.",
			},
			"offset": &schema.Schema{
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Offset of the report records to return.",
			},
			"limit": &schema.Schema{
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Maximum number of report records to return.",
			},
		},
	}
}

func dataSourceIBMEnMetricsReportsRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	eventNotificationsClient, err := meta.(conns.ClientSession).EventNotificationsApiV1()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_en_metrics_reports", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	getMetricsReportsOptions := &eventnotificationsv1.GetMetricsReportsOptions{}

	getMetricsReportsOptions.SetInstanceID(d.Get("instance_id").(string))
	getMetricsReportsOptions.SetGte(d.Get("gte").(string))
	getMetricsReportsOptions.SetLte(d.Get("lte").(string))
	if _, ok := d.GetOk("limit"); ok {
		getMetricsReportsOptions.SetLimit(int64(d.Get("limit").(int)))
	}
	if _, ok := d.GetOk("offset"); ok {
		getMetricsReportsOptions.SetOffset(int64(d.Get("offset").(int)))
	}
	if _, ok := d.GetOk("destination_type"); ok {
		getMetricsReportsOptions.SetDestinationType(d.Get("destination_type").(string))
	}
	if _, ok := d.GetOk("destination_id"); ok {
		var destinationID []string
		for _, v := range d.Get("destination_id").([]interface{}) {
			destinationIDItem := v.(string)
			destinationID = append(destinationID, destinationIDItem)
		}
		getMetricsReportsOptions.SetDestinationID(destinationID)
	}
	if _, ok := d.GetOk("subscription_id"); ok {
		getMetricsReportsOptions.SetSubscriptionID(d.Get("subscription_id").(string))
	}
	if _, ok := d.GetOk("notification_id"); ok {
		getMetricsReportsOptions.SetNotificationID(d.Get("notification_id").(string))
	}
	if _, ok := d.GetOk("source_id"); ok {
		var sourceID []string
		for _, v := range d.Get("source_id").([]interface{}) {
			sourceIDItem := v.(string)
			sourceID = append(sourceID, sourceIDItem)
		}
		getMetricsReportsOptions.SetSourceID(sourceID)
	}
	if _, ok := d.GetOk("topic_id"); ok {
		var topicID []string
		for _, v := range d.Get("topic_id").([]interface{}) {
			topicIDItem := v.(string)
			topicID = append(topicID, topicIDItem)
		}
		getMetricsReportsOptions.SetTopicID(topicID)
	}
	if _, ok := d.GetOk("template_id"); ok {
		var templateID []string
		for _, v := range d.Get("template_id").([]interface{}) {
			templateIDItem := v.(string)
			templateID = append(templateID, templateIDItem)
		}
		getMetricsReportsOptions.SetTemplateID(templateID)
	}
	if _, ok := d.GetOk("smtp_config_id"); ok {
		var smtpConfigID []string
		for _, v := range d.Get("smtp_config_id").([]interface{}) {
			smtpConfigIDItem := v.(string)
			smtpConfigID = append(smtpConfigID, smtpConfigIDItem)
		}
		getMetricsReportsOptions.SetSMTPConfigID(smtpConfigID)
	}
	if _, ok := d.GetOk("domain"); ok {
		var domain []string
		for _, v := range d.Get("domain").([]interface{}) {
			domainItem := v.(string)
			domain = append(domain, domainItem)
		}
		getMetricsReportsOptions.SetDomain(domain)
	}
	if _, ok := d.GetOk("username"); ok {
		var username []string
		for _, v := range d.Get("username").([]interface{}) {
			usernameItem := v.(string)
			username = append(username, usernameItem)
		}
		getMetricsReportsOptions.SetUsername(username)
	}
	if _, ok := d.GetOk("email_to"); ok {
		getMetricsReportsOptions.SetEmailTo(d.Get("email_to").(string))
	}
	if _, ok := d.GetOk("email_from"); ok {
		getMetricsReportsOptions.SetEmailFrom(d.Get("email_from").(string))
	}
	if _, ok := d.GetOk("subject"); ok {
		getMetricsReportsOptions.SetSubject(d.Get("subject").(string))
	}
	if _, ok := d.GetOk("status"); ok {
		getMetricsReportsOptions.SetStatus(d.Get("status").(string))
	}

	metricsReports, _, err := eventNotificationsClient.GetMetricsReportsWithContext(context, getMetricsReportsOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetMetricsReportsWithContext failed: %s", err.Error()), "(Data) ibm_en_metrics_reports", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(dataSourceIBMEnMetricsReportsID(d))

	metrics := []map[string]interface{}{}
	if metricsReports.Metrics != nil {
		for _, modelItem := range metricsReports.Metrics {
			modelMap, err := dataSourceIBMEnMetricsReportsMetricsReportItemToMap(&modelItem)
			if err != nil {
				tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_en_metrics_reports", "read")
				return tfErr.GetDiag()
			}
			metrics = append(metrics, modelMap)
		}
	}
	if err = d.Set("metrics", metrics); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting metrics: %s", err), "(Data) ibm_en_metrics_reports", "read")
		return tfErr.GetDiag()
	}

	if err = d.Set("total_count", flex.IntValue(metricsReports.TotalCount)); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting total_count: %s", err), "(Data) ibm_en_metrics_reports", "read")
		return tfErr.GetDiag()
	}

	if err = d.Set("offset", flex.IntValue(metricsReports.Offset)); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting offset: %s", err), "(Data) ibm_en_metrics_reports", "read")
		return tfErr.GetDiag()
	}

	if err = d.Set("limit", flex.IntValue(metricsReports.Limit)); err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("Error setting limit: %s", err), "(Data) ibm_en_metrics_reports", "read")
		return tfErr.GetDiag()
	}

	return nil
}

// dataSourceIBMEnMetricsReportsID returns a reasonable ID for the list.
func dataSourceIBMEnMetricsReportsID(d *schema.ResourceData) string {
	return time.Now().UTC().String()
}

func dataSourceIBMEnMetricsReportsMetricsReportItemToMap(model *eventnotificationsv1.MetricsReportItem) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Timestamp != nil {
		modelMap["timestamp"] = model.Timestamp.String()
	}
	if model.Status != nil {
		modelMap["status"] = model.Status
	}
	if model.NotificationType != nil {
		modelMap["notification_type"] = model.NotificationType
	}
	if model.SubscriptionID != nil {
		modelMap["subscription_id"] = model.SubscriptionID
	}
	if model.NotificationID != nil {
		modelMap["notification_id"] = model.NotificationID
	}
	if model.DestinationID != nil {
		modelMap["destination_id"] = model.DestinationID
	}
	if model.TopicID != nil {
		modelMap["topic_id"] = model.TopicID
	}
	if model.SourceID != nil {
		modelMap["source_id"] = model.SourceID
	}
	if model.TemplateID != nil {
		modelMap["template_id"] = model.TemplateID
	}
	if model.EmailAddress != nil {
		modelMap["email_address"] = model.EmailAddress
	}
	if model.EmailFrom != nil {
		modelMap["email_from"] = model.EmailFrom
	}
	if model.SenderName != nil {
		modelMap["sender_name"] = model.SenderName
	}
	if model.Subject != nil {
		modelMap["subject"] = model.Subject
	}
	if model.ErrorMessage != nil {
		modelMap["error_message"] = model.ErrorMessage
	}
	if model.IPAddress != nil {
		modelMap["ip_address"] = model.IPAddress
	}
	if model.Domain != nil {
		modelMap["domain"] = model.Domain
	}
	if model.Username != nil {
		modelMap["username"] = model.Username
	}
	if model.SMTPConfigID != nil {
		modelMap["smtp_config_id"] = model.SMTPConfigID
	}
	if model.Sent != nil {
		modelMap["sent"] = model.Sent.String()
	}
	if model.Delivered != nil {
		modelMap["delivered"] = model.Delivered.String()
	}
	if model.Opened != nil {
		modelMap["opened"] = model.Opened.String()
	}
	if model.Bounced != nil {
		modelMap["bounced"] = model.Bounced.String()
	}
	if model.Deferred != nil {
		modelMap["deferred"] = model.Deferred.String()
	}
	if model.Clicks != nil {
		clicks := []map[string]interface{}{}
		for _, clicksItem := range model.Clicks {
			clicksItemMap, err := dataSourceIBMEnMetricsReportsMetricsReportClickToMap(&clicksItem)
			if err != nil {
				return modelMap, err
			}
			clicks = append(clicks, clicksItemMap)
		}
		modelMap["clicks"] = clicks
	}
	return modelMap, nil
}

func dataSourceIBMEnMetricsReportsMetricsReportClickToMap(model *eventnotificationsv1.MetricsReportClick) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.URL != nil {
		modelMap["url"] = model.URL
	}
	if model.ClickedAt != nil {
		modelMap["clicked_at"] = model.ClickedAt.String()
	}
	return modelMap, nil
}
