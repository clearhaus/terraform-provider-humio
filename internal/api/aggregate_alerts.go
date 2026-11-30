package api

import (
	"context"
	"fmt"
)

// AggregateAlert represents a Humio aggregate alert. An aggregate alert runs
// an aggregating query over a search interval and triggers its actions once
// per evaluation that returns results.
type AggregateAlert struct {
	ID                    string
	Name                  string
	Description           string
	QueryString           string
	ActionIDs             []string
	Labels                []string
	Enabled               bool
	ThrottleTimeSeconds   int
	ThrottleFields        []string
	SearchIntervalSeconds int
	QueryTimestampType    string
	TriggerMode           string
	RunAsUserID           string
	QueryOwnershipType    string
}

// AggregateAlerts provides operations for managing aggregate alerts
type AggregateAlerts struct {
	client *Client
}

// AggregateAlerts returns the AggregateAlerts API
func (c *Client) AggregateAlerts() *AggregateAlerts {
	return &AggregateAlerts{client: c}
}

const aggregateAlertFields = `
fragment AggregateAlertFields on AggregateAlert {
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
  searchIntervalSeconds
  queryTimestampType
  triggerMode
  queryOwnership {
    __typename
    id
  }
}
`

const listAggregateAlertsQuery = `
query ListAggregateAlerts($SearchDomainName: String!) {
  searchDomain(name: $SearchDomainName) {
    aggregateAlerts {
      ...AggregateAlertFields
    }
  }
}
` + aggregateAlertFields

const createAggregateAlertMutation = `
mutation CreateAggregateAlert(
  $SearchDomainName: RepoOrViewName!
  $Name: String!
  $Description: String
  $QueryString: String!
  $ActionIdsOrNames: [String!]!
  $Labels: [String!]!
  $Enabled: Boolean!
  $ThrottleTimeSeconds: Long!
  $ThrottleFields: [String!]!
  $SearchIntervalSeconds: Long!
  $QueryTimestampType: QueryTimestampType!
  $TriggerMode: TriggerMode!
  $RunAsUserID: String
  $QueryOwnershipType: QueryOwnershipType!
) {
  createAggregateAlert(input: {
    viewName: $SearchDomainName
    name: $Name
    description: $Description
    queryString: $QueryString
    actionIdsOrNames: $ActionIdsOrNames
    labels: $Labels
    enabled: $Enabled
    throttleTimeSeconds: $ThrottleTimeSeconds
    throttleFields: $ThrottleFields
    searchIntervalSeconds: $SearchIntervalSeconds
    queryTimestampType: $QueryTimestampType
    triggerMode: $TriggerMode
    runAsUserId: $RunAsUserID
    queryOwnershipType: $QueryOwnershipType
  }) {
    ...AggregateAlertFields
  }
}
` + aggregateAlertFields

const updateAggregateAlertMutation = `
mutation UpdateAggregateAlert(
  $SearchDomainName: RepoOrViewName!
  $ID: String!
  $Name: String!
  $Description: String
  $QueryString: String!
  $ActionIdsOrNames: [String!]!
  $Labels: [String!]!
  $Enabled: Boolean!
  $ThrottleTimeSeconds: Long!
  $ThrottleFields: [String!]!
  $SearchIntervalSeconds: Long!
  $QueryTimestampType: QueryTimestampType!
  $TriggerMode: TriggerMode!
  $RunAsUserID: String
  $QueryOwnershipType: QueryOwnershipType!
) {
  updateAggregateAlertV2(input: {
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
    searchIntervalSeconds: $SearchIntervalSeconds
    queryTimestampType: $QueryTimestampType
    triggerMode: $TriggerMode
    runAsUserId: $RunAsUserID
    queryOwnershipType: $QueryOwnershipType
  }) {
    ...AggregateAlertFields
  }
}
` + aggregateAlertFields

const deleteAggregateAlertMutation = `
mutation DeleteAggregateAlert($SearchDomainName: RepoOrViewName!, $ID: String!) {
  deleteAggregateAlertV2(input: {
    viewName: $SearchDomainName
    id: $ID
  })
}
`

type aggregateAlertData struct {
	ID                    string            `json:"id"`
	Name                  string            `json:"name"`
	Description           *string           `json:"description"`
	QueryString           string            `json:"queryString"`
	Actions               []actionReference `json:"actions"`
	Labels                []string          `json:"labels"`
	Enabled               bool              `json:"enabled"`
	ThrottleTimeSeconds   int               `json:"throttleTimeSeconds"`
	ThrottleFields        []string          `json:"throttleFields"`
	SearchIntervalSeconds int               `json:"searchIntervalSeconds"`
	QueryTimestampType    string            `json:"queryTimestampType"`
	TriggerMode           string            `json:"triggerMode"`
	QueryOwnership        queryOwnership    `json:"queryOwnership"`
}

func (d aggregateAlertData) toAggregateAlert() AggregateAlert {
	ownershipType, runAsUserID := d.QueryOwnership.ownershipTypeAndUser()
	alert := AggregateAlert{
		ID:                    d.ID,
		Name:                  d.Name,
		QueryString:           d.QueryString,
		ActionIDs:             actionIDs(d.Actions),
		Labels:                d.Labels,
		Enabled:               d.Enabled,
		ThrottleTimeSeconds:   d.ThrottleTimeSeconds,
		ThrottleFields:        d.ThrottleFields,
		SearchIntervalSeconds: d.SearchIntervalSeconds,
		QueryTimestampType:    d.QueryTimestampType,
		TriggerMode:           d.TriggerMode,
		RunAsUserID:           runAsUserID,
		QueryOwnershipType:    ownershipType,
	}
	if d.Description != nil {
		alert.Description = *d.Description
	}
	return alert
}

func (a *AggregateAlerts) variables(repository string, alert *AggregateAlert) map[string]interface{} {
	variables := map[string]interface{}{
		"SearchDomainName":      repository,
		"Name":                  alert.Name,
		"Description":           alert.Description,
		"QueryString":           alert.QueryString,
		"ActionIdsOrNames":      nonNil(alert.ActionIDs),
		"Labels":                nonNil(alert.Labels),
		"Enabled":               alert.Enabled,
		"ThrottleTimeSeconds":   alert.ThrottleTimeSeconds,
		"ThrottleFields":        nonNil(alert.ThrottleFields),
		"SearchIntervalSeconds": alert.SearchIntervalSeconds,
		"QueryTimestampType":    alert.QueryTimestampType,
		"TriggerMode":           alert.TriggerMode,
		"QueryOwnershipType":    alert.QueryOwnershipType,
	}
	addRunAsUser(variables, alert.QueryOwnershipType, alert.RunAsUserID)
	return variables
}

// List returns all aggregate alerts in the given repository or view
func (a *AggregateAlerts) List(repository string) ([]AggregateAlert, error) {
	var resp struct {
		SearchDomain struct {
			AggregateAlerts []aggregateAlertData `json:"aggregateAlerts"`
		} `json:"searchDomain"`
	}
	err := a.client.Query(context.Background(), listAggregateAlertsQuery, map[string]interface{}{
		"SearchDomainName": repository,
	}, &resp)
	if err != nil {
		return nil, err
	}

	alerts := make([]AggregateAlert, len(resp.SearchDomain.AggregateAlerts))
	for i, alert := range resp.SearchDomain.AggregateAlerts {
		alerts[i] = alert.toAggregateAlert()
	}
	return alerts, nil
}

// Get returns the aggregate alert with the given ID, or an error wrapping
// ErrNotFound if there is none.
func (a *AggregateAlerts) Get(repository, id string) (*AggregateAlert, error) {
	alerts, err := a.List(repository)
	if err != nil {
		return nil, err
	}
	for _, alert := range alerts {
		if alert.ID == id {
			return &alert, nil
		}
	}
	return nil, fmt.Errorf("aggregate alert with id %q in %q: %w", id, repository, ErrNotFound)
}

// Add creates a new aggregate alert and returns it as stored by Humio
func (a *AggregateAlerts) Add(repository string, alert *AggregateAlert) (*AggregateAlert, error) {
	var resp struct {
		CreateAggregateAlert aggregateAlertData `json:"createAggregateAlert"`
	}
	err := a.client.Query(context.Background(), createAggregateAlertMutation, a.variables(repository, alert), &resp)
	if err != nil {
		return nil, err
	}
	created := resp.CreateAggregateAlert.toAggregateAlert()
	return &created, nil
}

// Update changes the aggregate alert with alert.ID in place; its ID is kept
func (a *AggregateAlerts) Update(repository string, alert *AggregateAlert) (*AggregateAlert, error) {
	variables := a.variables(repository, alert)
	variables["ID"] = alert.ID

	var resp struct {
		UpdateAggregateAlertV2 aggregateAlertData `json:"updateAggregateAlertV2"`
	}
	err := a.client.Query(context.Background(), updateAggregateAlertMutation, variables, &resp)
	if err != nil {
		return nil, err
	}
	updated := resp.UpdateAggregateAlertV2.toAggregateAlert()
	return &updated, nil
}

// Delete deletes the aggregate alert with the given ID
func (a *AggregateAlerts) Delete(repository, id string) error {
	return a.client.Query(context.Background(), deleteAggregateAlertMutation, map[string]interface{}{
		"SearchDomainName": repository,
		"ID":               id,
	}, nil)
}
