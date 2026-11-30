package api

import (
	"context"
	"fmt"
)

// FilterAlert represents a Humio filter alert. A filter alert runs on every
// event as it is ingested and triggers its actions once per matching event.
type FilterAlert struct {
	ID                  string
	Name                string
	Description         string
	QueryString         string
	ActionIDs           []string
	Labels              []string
	Enabled             bool
	ThrottleTimeSeconds int
	ThrottleFields      []string
	RunAsUserID         string
	QueryOwnershipType  string
}

// FilterAlerts provides operations for managing filter alerts
type FilterAlerts struct {
	client *Client
}

// FilterAlerts returns the FilterAlerts API
func (c *Client) FilterAlerts() *FilterAlerts {
	return &FilterAlerts{client: c}
}

const filterAlertFields = `
fragment FilterAlertFields on FilterAlert {
  id
  name
  description
  queryString
  actions {
    id
  }
  labels
  enabled
  throttleTimeSeconds
  throttleFields
  queryOwnership {
    __typename
    id
  }
}
`

const listFilterAlertsQuery = `
query ListFilterAlerts($SearchDomainName: String!) {
  searchDomain(name: $SearchDomainName) {
    filterAlerts {
      ...FilterAlertFields
    }
  }
}
` + filterAlertFields

const createFilterAlertMutation = `
mutation CreateFilterAlert(
  $SearchDomainName: RepoOrViewName!
  $Name: String!
  $Description: String
  $QueryString: String!
  $ActionIdsOrNames: [String!]!
  $Labels: [String!]!
  $Enabled: Boolean!
  $ThrottleTimeSeconds: Long
  $ThrottleFields: [String!]!
  $RunAsUserID: String
  $QueryOwnershipType: QueryOwnershipType!
) {
  createFilterAlert(input: {
    viewName: $SearchDomainName
    name: $Name
    description: $Description
    queryString: $QueryString
    actionIdsOrNames: $ActionIdsOrNames
    labels: $Labels
    enabled: $Enabled
    throttleTimeSeconds: $ThrottleTimeSeconds
    throttleFields: $ThrottleFields
    runAsUserId: $RunAsUserID
    queryOwnershipType: $QueryOwnershipType
  }) {
    ...FilterAlertFields
  }
}
` + filterAlertFields

const updateFilterAlertMutation = `
mutation UpdateFilterAlert(
  $SearchDomainName: RepoOrViewName!
  $ID: String!
  $Name: String!
  $Description: String
  $QueryString: String!
  $ActionIdsOrNames: [String!]!
  $Labels: [String!]!
  $Enabled: Boolean!
  $ThrottleTimeSeconds: Long
  $ThrottleFields: [String!]!
  $RunAsUserID: String
  $QueryOwnershipType: QueryOwnershipType!
) {
  updateFilterAlertV2(input: {
    viewName: $SearchDomainName
    id: $ID
    name: $Name
    description: $Description
    queryString: $QueryString
    actionIdsOrNames: $ActionIdsOrNames
    labels: $Labels
    enabled: $Enabled
    throttleTimeSeconds: $ThrottleTimeSeconds
    throttleFields: $ThrottleFields
    runAsUserId: $RunAsUserID
    queryOwnershipType: $QueryOwnershipType
  }) {
    ...FilterAlertFields
  }
}
` + filterAlertFields

const deleteFilterAlertMutation = `
mutation DeleteFilterAlert($SearchDomainName: RepoOrViewName!, $ID: String!) {
  deleteFilterAlertV2(input: {
    viewName: $SearchDomainName
    id: $ID
  })
}
`

type filterAlertData struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	Description         *string           `json:"description"`
	QueryString         string            `json:"queryString"`
	Actions             []actionReference `json:"actions"`
	Labels              []string          `json:"labels"`
	Enabled             bool              `json:"enabled"`
	ThrottleTimeSeconds *int              `json:"throttleTimeSeconds"`
	ThrottleFields      []string          `json:"throttleFields"`
	QueryOwnership      queryOwnership    `json:"queryOwnership"`
}

func (d filterAlertData) toFilterAlert() FilterAlert {
	ownershipType, runAsUserID := d.QueryOwnership.ownershipTypeAndUser()
	alert := FilterAlert{
		ID:                 d.ID,
		Name:               d.Name,
		QueryString:        d.QueryString,
		ActionIDs:          actionIDs(d.Actions),
		Labels:             d.Labels,
		Enabled:            d.Enabled,
		ThrottleFields:     d.ThrottleFields,
		RunAsUserID:        runAsUserID,
		QueryOwnershipType: ownershipType,
	}
	if d.Description != nil {
		alert.Description = *d.Description
	}
	if d.ThrottleTimeSeconds != nil {
		alert.ThrottleTimeSeconds = *d.ThrottleTimeSeconds
	}
	return alert
}

func (a *FilterAlerts) variables(repository string, alert *FilterAlert) map[string]interface{} {
	variables := map[string]interface{}{
		"SearchDomainName":   repository,
		"Name":               alert.Name,
		"Description":        alert.Description,
		"QueryString":        alert.QueryString,
		"ActionIdsOrNames":   nonNil(alert.ActionIDs),
		"Labels":             nonNil(alert.Labels),
		"Enabled":            alert.Enabled,
		"ThrottleFields":     nonNil(alert.ThrottleFields),
		"QueryOwnershipType": alert.QueryOwnershipType,
	}
	// Throttling is optional for filter alerts: no throttle time means none.
	if alert.ThrottleTimeSeconds != 0 {
		variables["ThrottleTimeSeconds"] = alert.ThrottleTimeSeconds
	}
	addRunAsUser(variables, alert.QueryOwnershipType, alert.RunAsUserID)
	return variables
}

// List returns all filter alerts in the given repository or view
func (a *FilterAlerts) List(repository string) ([]FilterAlert, error) {
	var resp struct {
		SearchDomain struct {
			FilterAlerts []filterAlertData `json:"filterAlerts"`
		} `json:"searchDomain"`
	}
	err := a.client.Query(context.Background(), listFilterAlertsQuery, map[string]interface{}{
		"SearchDomainName": repository,
	}, &resp)
	if err != nil {
		return nil, err
	}

	alerts := make([]FilterAlert, len(resp.SearchDomain.FilterAlerts))
	for i, alert := range resp.SearchDomain.FilterAlerts {
		alerts[i] = alert.toFilterAlert()
	}
	return alerts, nil
}

// Get returns the filter alert with the given ID, or an error wrapping
// ErrNotFound if there is none.
func (a *FilterAlerts) Get(repository, id string) (*FilterAlert, error) {
	alerts, err := a.List(repository)
	if err != nil {
		return nil, err
	}
	for _, alert := range alerts {
		if alert.ID == id {
			return &alert, nil
		}
	}
	return nil, fmt.Errorf("filter alert with id %q in %q: %w", id, repository, ErrNotFound)
}

// Add creates a new filter alert and returns it as stored by Humio
func (a *FilterAlerts) Add(repository string, alert *FilterAlert) (*FilterAlert, error) {
	var resp struct {
		CreateFilterAlert filterAlertData `json:"createFilterAlert"`
	}
	err := a.client.Query(context.Background(), createFilterAlertMutation, a.variables(repository, alert), &resp)
	if err != nil {
		return nil, err
	}
	created := resp.CreateFilterAlert.toFilterAlert()
	return &created, nil
}

// Update changes the filter alert with alert.ID in place; its ID is kept
func (a *FilterAlerts) Update(repository string, alert *FilterAlert) (*FilterAlert, error) {
	variables := a.variables(repository, alert)
	variables["ID"] = alert.ID

	var resp struct {
		UpdateFilterAlertV2 filterAlertData `json:"updateFilterAlertV2"`
	}
	err := a.client.Query(context.Background(), updateFilterAlertMutation, variables, &resp)
	if err != nil {
		return nil, err
	}
	updated := resp.UpdateFilterAlertV2.toFilterAlert()
	return &updated, nil
}

// Delete deletes the filter alert with the given ID
func (a *FilterAlerts) Delete(repository, id string) error {
	return a.client.Query(context.Background(), deleteFilterAlertMutation, map[string]interface{}{
		"SearchDomainName": repository,
		"ID":               id,
	}, nil)
}
