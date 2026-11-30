package humio

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	humio "github.com/clearhaus/terraform-provider-humio/internal/api"
)

func resourceFilterAlert() *schema.Resource {
	s := triggerSchema()
	s["throttle_time_seconds"] = &schema.Schema{
		Type:         schema.TypeInt,
		Optional:     true,
		ValidateFunc: validation.IntAtLeast(1),
		Description:  "Minimum time between triggers. Without it, every matching event triggers.",
	}
	s["throttle_fields"].RequiredWith = []string{"throttle_time_seconds"}

	return &schema.Resource{
		Description: "A filter alert runs its query on each event as it is ingested and triggers its actions once per matching event.",

		CreateContext: resourceFilterAlertCreate,
		ReadContext:   resourceFilterAlertRead,
		UpdateContext: resourceFilterAlertUpdate,
		DeleteContext: resourceFilterAlertDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: s,
	}
}

func resourceFilterAlertCreate(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	alert := filterAlertFromResourceData(d)
	repository := d.Get("repository").(string)

	created, err := client.(*humio.Client).FilterAlerts().Add(repository, &alert)
	if err != nil {
		return diag.Errorf("could not create filter alert: %s", err)
	}
	d.SetId(triggerID(repository, created.ID))

	// The state is filled from the answer: reading the alert back could miss
	// it, and would then take it for deleted.
	return resourceDataFromFilterAlert(created, d)
}

func resourceFilterAlertRead(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	repository, id, err := triggerRepositoryAndID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	alert, err := client.(*humio.Client).FilterAlerts().Get(repository, id)
	if errors.Is(err, humio.ErrNotFound) {
		// Deleted outside of Terraform, so it is created again.
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.Errorf("could not get filter alert: %s", err)
	}

	if diags := setAll(d, map[string]interface{}{"repository": repository}); diags != nil {
		return diags
	}
	return resourceDataFromFilterAlert(alert, d)
}

func resourceFilterAlertUpdate(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	repository, id, err := triggerRepositoryAndID(d)
	if err != nil {
		return diag.FromErr(err)
	}
	alert := filterAlertFromResourceData(d)
	alert.ID = id

	updated, err := client.(*humio.Client).FilterAlerts().Update(repository, &alert)
	if err != nil {
		return diag.Errorf("could not update filter alert: %s", err)
	}

	return resourceDataFromFilterAlert(updated, d)
}

func resourceFilterAlertDelete(_ context.Context, d *schema.ResourceData, client interface{}) diag.Diagnostics {
	repository, id, err := triggerRepositoryAndID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	err = client.(*humio.Client).FilterAlerts().Delete(repository, id)
	if err != nil {
		return diag.Errorf("could not delete filter alert: %s", err)
	}
	return nil
}

func resourceDataFromFilterAlert(a *humio.FilterAlert, d *schema.ResourceData) diag.Diagnostics {
	return setAll(d, map[string]interface{}{
		"alert_id":              a.ID,
		"name":                  a.Name,
		"description":           a.Description,
		"query":                 a.QueryString,
		"enabled":               a.Enabled,
		"actions":               a.ActionIDs,
		"labels":                a.Labels,
		"throttle_time_seconds": a.ThrottleTimeSeconds,
		"throttle_fields":       a.ThrottleFields,
		"query_ownership_type":  a.QueryOwnershipType,
		"run_as_user_id":        a.RunAsUserID,
	})
}

func filterAlertFromResourceData(d *schema.ResourceData) humio.FilterAlert {
	return humio.FilterAlert{
		Name:                d.Get("name").(string),
		Description:         d.Get("description").(string),
		QueryString:         d.Get("query").(string),
		Enabled:             d.Get("enabled").(bool),
		ActionIDs:           setToStringSlice(d.Get("actions").(*schema.Set)),
		Labels:              setToStringSlice(d.Get("labels").(*schema.Set)),
		ThrottleTimeSeconds: d.Get("throttle_time_seconds").(int),
		ThrottleFields:      setToStringSlice(d.Get("throttle_fields").(*schema.Set)),
		QueryOwnershipType:  d.Get("query_ownership_type").(string),
		RunAsUserID:         d.Get("run_as_user_id").(string),
	}
}
