# An aggregate alert runs an aggregating query over a search interval and
# triggers its actions once per evaluation that returns results.
resource "humio_aggregate_alert" "example_aggregate_alert" {
  repository  = humio_action.example_email.repository
  name        = "example_aggregate_alert"
  description = "More than 100 errors in 15 minutes"

  actions = [humio_action.example_email.action_id]

  labels                  = ["terraform", "ops"]
  enabled                 = true
  query                   = "loglevel=ERROR | count() | _count > 100"
  search_interval_seconds = 900
  throttle_time_seconds   = 3600
}

# Triggers as soon as a host has results instead of waiting for the whole
# interval, at most once an hour per host, judged by ingest time.
resource "humio_aggregate_alert" "example_aggregate_alert_immediate" {
  repository = humio_action.example_email.repository
  name       = "example_aggregate_alert_immediate"

  actions = [humio_action.example_email.action_id]

  enabled                 = true
  query                   = "loglevel=ERROR | groupBy(host) | _count > 100"
  search_interval_seconds = 900
  throttle_time_seconds   = 3600
  throttle_fields         = ["host"]
  trigger_mode            = "ImmediateMode"
  query_timestamp_type    = "IngestTimestamp"
}
