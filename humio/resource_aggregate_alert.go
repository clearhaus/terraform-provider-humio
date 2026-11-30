package humio

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	humio "github.com/clearhaus/terraform-provider-humio/internal/api"
)

func resourceAggregateAlert() *schema.Resource {
	s := triggerSchema()
	s["throttle_time_seconds"] = &schema.Schema{
		Type:         schema.TypeInt,
		Required:     true,
		ValidateFunc: validation.IntAtLeast(1),
		Description:  "Minimum time between triggers.",
	}
	s["search_interval_seconds"] = &schema.Schema{
		Type:         schema.TypeInt,
		Required:     true,
		ValidateFunc: validation.IntAtLeast(1),
		Description:  "Time span the query searches on each evaluation.",
	}
	s["trigger_mode"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Default:      "CompleteMode",
		ValidateFunc: validation.StringInSlice([]string{"CompleteMode", "ImmediateMode"}, false),
		Description:  "CompleteMode waits until the whole search interval has been searched; ImmediateMode triggers as soon as there are results.",
	}
	s["query_timestamp_type"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Default:      "EventTimestamp",
		ValidateFunc: validation.StringInSlice([]string{"EventTimestamp", "IngestTimestamp"}, false),
		Description:  "Whether the search interval applies to the events' own timestamps or to when they were ingested.",
	}

	return &schema.Resource{
		Description: "An aggregate alert runs an aggregating query over a search interval and triggers its actions once per evaluation with results.",

		CreateContext: resourceAggregateAlertCreate,
		ReadContext:   resourceAggregateAlertRead,
		UpdateContext: resourceAggregateAlertUpdate,
		DeleteContext: resourceAggregateAlertDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: s,
	}
}

func resourceAggregateAlertCreate(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	alert := aggregateAlertFromResourceData(d)
	repository := d.Get("repository").(string)

	created, err := client.(*humio.Client).AggregateAlerts().Add(repository, &alert)
	if err != nil {
		return diag.Errorf("could not create aggregate alert: %s", err)
	}
	d.SetId(triggerID(repository, created.ID))

	// The state is filled from the answer: reading the alert back could miss
	// it, and would then take it for deleted.
	return resourceDataFromAggregateAlert(created, d)
}

func resourceAggregateAlertRead(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	repository, id, err := triggerRepositoryAndID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	alert, err := client.(*humio.Client).AggregateAlerts().Get(repository, id)
	if errors.Is(err, humio.ErrNotFound) {
		// Deleted outside of Terraform, so it is created again.
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.Errorf("could not get aggregate alert: %s", err)
	}

	if diags := setAll(d, map[string]interface{}{"repository": repository}); diags != nil {
		return diags
	}
	return resourceDataFromAggregateAlert(alert, d)
}

func resourceAggregateAlertUpdate(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	repository, id, err := triggerRepositoryAndID(d)
	if err != nil {
		return diag.FromErr(err)
	}
	alert := aggregateAlertFromResourceData(d)
	alert.ID = id

	updated, err := client.(*humio.Client).AggregateAlerts().Update(repository, &alert)
	if err != nil {
		return diag.Errorf("could not update aggregate alert: %s", err)
	}

	return resourceDataFromAggregateAlert(updated, d)
}

func resourceAggregateAlertDelete(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	repository, id, err := triggerRepositoryAndID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	err = client.(*humio.Client).AggregateAlerts().Delete(repository, id)
	if err != nil {
		return diag.Errorf("could not delete aggregate alert: %s", err)
	}
	return nil
}

func resourceDataFromAggregateAlert(a *humio.AggregateAlert, d *schema.ResourceData) diag.Diagnostics {
	return setAll(d, map[string]interface{}{
		"alert_id":                a.ID,
		"name":                    a.Name,
		"description":             a.Description,
		"query":                   a.QueryString,
		"enabled":                 a.Enabled,
		"actions":                 a.ActionIDs,
		"labels":                  a.Labels,
		"throttle_time_seconds":   a.ThrottleTimeSeconds,
		"throttle_fields":         a.ThrottleFields,
		"search_interval_seconds": a.SearchIntervalSeconds,
		"trigger_mode":            a.TriggerMode,
		"query_timestamp_type":    a.QueryTimestampType,
		"query_ownership_type":    a.QueryOwnershipType,
		"run_as_user_id":          a.RunAsUserID,
	})
}

func aggregateAlertFromResourceData(d *schema.ResourceData) humio.AggregateAlert {
	return humio.AggregateAlert{
		Name:                  d.Get("name").(string),
		Description:           d.Get("description").(string),
		QueryString:           d.Get("query").(string),
		Enabled:               d.Get("enabled").(bool),
		ActionIDs:             setToStringSlice(d.Get("actions").(*schema.Set)),
		Labels:                setToStringSlice(d.Get("labels").(*schema.Set)),
		ThrottleTimeSeconds:   d.Get("throttle_time_seconds").(int),
		ThrottleFields:        setToStringSlice(d.Get("throttle_fields").(*schema.Set)),
		SearchIntervalSeconds: d.Get("search_interval_seconds").(int),
		TriggerMode:           d.Get("trigger_mode").(string),
		QueryTimestampType:    d.Get("query_timestamp_type").(string),
		QueryOwnershipType:    d.Get("query_ownership_type").(string),
		RunAsUserID:           d.Get("run_as_user_id").(string),
	}
}
