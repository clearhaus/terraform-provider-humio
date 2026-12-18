package humio

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// Shared by the resources for the newer trigger types (filter and aggregate
// alerts). Unlike humio_alert, these are identified by their Humio ID, which
// Humio keeps when they are updated, so they are changed in place.

// triggerSchema returns the attributes all newer trigger types have in common.
func triggerSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"repository": {
			Type:        schema.TypeString,
			Required:    true,
			ForceNew:    true,
			Description: "Name of the repository or view the trigger runs in.",
		},
		"alert_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "ID Humio assigned. It stays the same when the trigger is updated.",
		},
		"name": {
			Type:     schema.TypeString,
			Required: true,
		},
		"description": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"query": {
			Type:     schema.TypeString,
			Required: true,
		},
		"enabled": {
			Type:     schema.TypeBool,
			Optional: true,
			Default:  false,
		},
		"actions": {
			Type:        schema.TypeSet,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Description: "IDs of the actions to trigger, e.g. humio_action.example.action_id.",
		},
		"labels": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem:     &schema.Schema{Type: schema.TypeString},
		},
		"throttle_fields": {
			Type:        schema.TypeSet,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Description: "Fields to throttle on: the trigger is throttled per distinct combination of their values.",
		},
		"query_ownership_type": {
			Type:             schema.TypeString,
			Optional:         true,
			Default:          "User",
			ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{"Organization", "User"}, false)),
		},
		"run_as_user_id": {
			Type:        schema.TypeString,
			Optional:    true,
			Computed:    true,
			Description: "User the query runs as when query_ownership_type is User. Defaults to the owner of the API token.",
			// Organization ownership names no user, so one in the
			// configuration would otherwise be a diff on every plan.
			DiffSuppressFunc: func(_, _, _ string, d *schema.ResourceData) bool {
				return d.Get("query_ownership_type").(string) == "Organization"
			},
		},
	}
}

// triggerID is the Terraform ID of a trigger.
func triggerID(repository, id string) string {
	return fmt.Sprintf("%s+%s", repository, id)
}

// triggerRepositoryAndID splits the Terraform ID of a trigger.
func triggerRepositoryAndID(d *schema.ResourceData) (string, string, error) {
	parts := parseRepositoryAndID(d.Id())
	if parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("unexpected ID %q, expected REPOSITORY+ID", d.Id())
	}
	return parts[0], parts[1], nil
}

func setToStringSlice(s *schema.Set) []string {
	return convertInterfaceListToStringSlice(s.List())
}

// setAll sets the given attributes, stopping at the first error.
func setAll(d *schema.ResourceData, values map[string]interface{}) diag.Diagnostics {
	for key, value := range values {
		if err := d.Set(key, value); err != nil {
			return diag.Errorf("error setting %s for resource %s: %s", key, d.Id(), err)
		}
	}
	return nil
}
