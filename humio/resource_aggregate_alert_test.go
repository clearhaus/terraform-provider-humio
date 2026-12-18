package humio

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	humio "github.com/clearhaus/terraform-provider-humio/internal/api"
)

func TestAccAggregateAlertRequiredFields(t *testing.T) {
	config := `resource "humio_aggregate_alert" "test" {}`
	accTestCase(t, []resource.TestStep{
		{Config: config, ExpectError: regexp.MustCompile(`The argument "repository" is required`)},
		{Config: config, ExpectError: regexp.MustCompile(`The argument "name" is required`)},
		{Config: config, ExpectError: regexp.MustCompile(`The argument "query" is required`)},
		{Config: config, ExpectError: regexp.MustCompile(`The argument "throttle_time_seconds" is required`)},
		{Config: config, ExpectError: regexp.MustCompile(`The argument "search_interval_seconds" is required`)},
	}, nil)
}

func TestAccAggregateAlertInvalidInputs(t *testing.T) {
	config := `
resource "humio_aggregate_alert" "test" {
	repository              = "sandbox"
	name                    = "aggregate-alert-test"
	query                   = "groupBy(host)"
	throttle_time_seconds   = 3600
	search_interval_seconds = 3600
	trigger_mode            = "Sometimes"
	query_timestamp_type    = "Whenever"
	query_ownership_type    = "Nobody"
}
`
	accTestCase(t, []resource.TestStep{
		{Config: config, ExpectError: regexp.MustCompile(`expected trigger_mode to be one of`)},
		{Config: config, ExpectError: regexp.MustCompile(`expected query_timestamp_type to be one of`)},
		{Config: config, ExpectError: regexp.MustCompile(`expected query_ownership_type to be one of`)},
	}, nil)
}

func TestAccAggregateAlertBasic(t *testing.T) {
	name := "tf-acc-aggregate-" + acctest.RandString(8)
	accTestCase(t, []resource.TestStep{
		{
			Config: aggregateAlertBasic(name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "repository", "sandbox"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "name", name),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "query", "nosuchfield=nosuchvalue | groupBy(host)"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "description", ""),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "enabled", "false"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "throttle_time_seconds", "3600"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "search_interval_seconds", "3600"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "trigger_mode", "CompleteMode"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "query_timestamp_type", "EventTimestamp"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "throttle_fields.#", "0"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "actions.#", "0"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "labels.#", "0"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "query_ownership_type", "User"),
				resource.TestCheckResourceAttrSet("humio_aggregate_alert.test", "run_as_user_id"),
				resource.TestCheckResourceAttrSet("humio_aggregate_alert.test", "alert_id"),
			),
		},
		{
			ResourceName:      "humio_aggregate_alert.test",
			ImportState:       true,
			ImportStateVerify: true,
		},
	}, testAccCheckAggregateAlertDestroy)
}

func TestAccAggregateAlertUpdateInPlace(t *testing.T) {
	name := "tf-acc-aggregate-" + acctest.RandString(8)
	var alertID string
	accTestCase(t, []resource.TestStep{
		{
			Config: aggregateAlertBasic(name),
			Check:  testAccCaptureAttr("humio_aggregate_alert.test", "alert_id", &alertID),
		},
		{
			Config: aggregateAlertFull(name + "-renamed"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPtr("humio_aggregate_alert.test", "alert_id", &alertID),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "name", name+"-renamed"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "description", "some text"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "enabled", "true"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "throttle_time_seconds", "7200"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "search_interval_seconds", "900"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "trigger_mode", "ImmediateMode"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "query_timestamp_type", "IngestTimestamp"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "throttle_fields.#", "1"),
				resource.TestCheckTypeSetElemAttr("humio_aggregate_alert.test", "throttle_fields.*", "host"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "labels.#", "2"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "actions.#", "1"),
				resource.TestCheckTypeSetElemAttrPair("humio_aggregate_alert.test", "actions.*", "humio_action.test", "action_id"),
			),
		},
		{
			// The action stays: Humio refuses to delete an action that an
			// alert still uses, and Terraform would delete it first.
			Config: testAccTriggerAction(name+"-renamed") + aggregateAlertBasic(name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPtr("humio_aggregate_alert.test", "alert_id", &alertID),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "name", name),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "trigger_mode", "CompleteMode"),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "actions.#", "0"),
			),
		},
	}, testAccCheckAggregateAlertDestroy)
}

func TestAccAggregateAlertDeletedOutsideTerraform(t *testing.T) {
	name := "tf-acc-aggregate-" + acctest.RandString(8)
	var alertID string
	accTestCase(t, []resource.TestStep{
		{
			Config: aggregateAlertBasic(name),
			Check:  testAccCaptureAttr("humio_aggregate_alert.test", "alert_id", &alertID),
		},
		{
			PreConfig: func() {
				conn := testAccProviders["humio"].Meta().(*humio.Client)
				if err := conn.AggregateAlerts().Delete("sandbox", alertID); err != nil {
					t.Fatalf("could not delete aggregate alert: %s", err)
				}
			},
			Config: aggregateAlertBasic(name),
			Check: resource.ComposeTestCheckFunc(
				testAccCheckAttrChanged("humio_aggregate_alert.test", "alert_id", &alertID),
				resource.TestCheckResourceAttr("humio_aggregate_alert.test", "name", name),
			),
		},
	}, testAccCheckAggregateAlertDestroy)
}

func testAccCheckAggregateAlertDestroy(s *terraform.State) error {
	conn := testAccProviders["humio"].Meta().(*humio.Client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "humio_aggregate_alert" {
			continue
		}
		parts := parseRepositoryAndID(rs.Primary.ID)
		_, err := conn.AggregateAlerts().Get(parts[0], parts[1])
		if err == nil {
			return fmt.Errorf("aggregate alert %s still exists", rs.Primary.ID)
		}
		if !errors.Is(err, humio.ErrNotFound) {
			return fmt.Errorf("could not check whether aggregate alert %s was deleted: %s", rs.Primary.ID, err)
		}
	}
	return nil
}

func aggregateAlertBasic(name string) string {
	return fmt.Sprintf(`
resource "humio_aggregate_alert" "test" {
	repository              = "sandbox"
	name                    = %q
	query                   = "nosuchfield=nosuchvalue | groupBy(host)"
	throttle_time_seconds   = 3600
	search_interval_seconds = 3600
}
`, name)
}

func aggregateAlertFull(name string) string {
	return testAccTriggerAction(name) + fmt.Sprintf(`
resource "humio_aggregate_alert" "test" {
	repository              = "sandbox"
	name                    = %q
	description             = "some text"
	query                   = "nosuchfield=nosuchvalue | groupBy(host)"
	enabled                 = true
	throttle_time_seconds   = 7200
	throttle_fields         = ["host"]
	search_interval_seconds = 900
	trigger_mode            = "ImmediateMode"
	query_timestamp_type    = "IngestTimestamp"
	labels                  = ["errors", "important"]
	actions                 = [humio_action.test.action_id]
}
`, name)
}

func TestEncodeDecodeAggregateAlertResource(t *testing.T) {
	want := humio.AggregateAlert{
		Name:                  "too many errors",
		Description:           "errors occurred",
		QueryString:           "loglevel=ERROR | count() | _count > 1000",
		ActionIDs:             []string{"action1", "action2"},
		Labels:                []string{"error", "important"},
		Enabled:               true,
		ThrottleTimeSeconds:   3600,
		ThrottleFields:        []string{"host"},
		SearchIntervalSeconds: 900,
		QueryTimestampType:    "IngestTimestamp",
		TriggerMode:           "ImmediateMode",
		RunAsUserID:           "user1",
		QueryOwnershipType:    "User",
	}

	data := resourceAggregateAlert().TestResourceData()
	if diags := resourceDataFromAggregateAlert(&want, data); diags.HasError() {
		t.Fatal(diags)
	}
	got := aggregateAlertFromResourceData(data)

	// Sets do not keep the order.
	for _, s := range [][]string{got.ActionIDs, got.Labels, got.ThrottleFields} {
		sort.Strings(s)
	}
	if !cmp.Equal(want, got) {
		t.Error(cmp.Diff(want, got))
	}
}
