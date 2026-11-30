# A filter alert runs on each event as it is ingested and triggers its actions
# once per matching event. Its query cannot use aggregate functions.
resource "humio_filter_alert" "example_filter_alert" {
  repository  = humio_action.example_email.repository
  name        = "example_filter_alert"
  description = "Out of memory errors"

  actions = [humio_action.example_email.action_id]

  labels  = ["terraform", "ops"]
  enabled = true
  query   = "loglevel=ERROR OutOfMemoryError"
}

# Without throttling, every matching event triggers. Here a host triggers at
# most once an hour.
resource "humio_filter_alert" "example_filter_alert_with_throttling" {
  repository = humio_action.example_email.repository
  name       = "example_filter_alert_with_throttling"

  actions = [humio_action.example_email.action_id]

  throttle_time_seconds = 3600
  throttle_fields       = ["host"]
  enabled               = true
  query                 = "loglevel=ERROR"
}

# By default the query runs as the owner of the API token, or as
# run_as_user_id when that is set. With organization ownership it is not tied
# to a user; this needs the OrganizationOwnedQueries permission and a repository
# other than a sandbox.
resource "humio_filter_alert" "example_filter_alert_owned_by_organization" {
  repository = humio_action.example_email.repository
  name       = "example_filter_alert_owned_by_organization"

  enabled = true
  query   = "loglevel=ERROR"

  query_ownership_type = "Organization"
}
