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

func TestAccFilterAlertRequiredFields(t *testing.T) {
	config := `resource "humio_filter_alert" "test" {}`
	accTestCase(t, []resource.TestStep{
		{Config: config, ExpectError: regexp.MustCompile(`The argument "repository" is required`)},
		{Config: config, ExpectError: regexp.MustCompile(`The argument "name" is required`)},
		{Config: config, ExpectError: regexp.MustCompile(`The argument "query" is required`)},
	}, nil)
}

func TestAccFilterAlertThrottleFieldsNeedThrottleTime(t *testing.T) {
	accTestCase(t, []resource.TestStep{
		{
			Config: `
resource "humio_filter_alert" "test" {
	repository      = "sandbox"
	name            = "filter-alert-test"
	query           = "nosuchfield=nosuchvalue"
	throttle_fields = ["host"]
}
`,
			ExpectError: regexp.MustCompile(`"throttle_fields": all of `),
		},
	}, nil)
}

func TestAccFilterAlertBasic(t *testing.T) {
	name := "tf-acc-filter-" + acctest.RandString(8)
	accTestCase(t, []resource.TestStep{
		{
			Config: filterAlertBasic(name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("humio_filter_alert.test", "repository", "sandbox"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "name", name),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "query", "nosuchfield=nosuchvalue"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "description", ""),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "enabled", "false"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "throttle_time_seconds", "0"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "throttle_fields.#", "0"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "actions.#", "0"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "labels.#", "0"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "query_ownership_type", "User"),
				resource.TestCheckResourceAttrSet("humio_filter_alert.test", "run_as_user_id"),
				resource.TestCheckResourceAttrSet("humio_filter_alert.test", "alert_id"),
			),
		},
		{
			ResourceName:      "humio_filter_alert.test",
			ImportState:       true,
			ImportStateVerify: true,
		},
	}, testAccCheckFilterAlertDestroy)
}

func TestAccFilterAlertUpdateInPlace(t *testing.T) {
	name := "tf-acc-filter-" + acctest.RandString(8)
	var alertID string
	accTestCase(t, []resource.TestStep{
		{
			Config: filterAlertBasic(name),
			Check:  testAccCaptureAttr("humio_filter_alert.test", "alert_id", &alertID),
		},
		{
			Config: filterAlertFull(name + "-renamed"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPtr("humio_filter_alert.test", "alert_id", &alertID),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "name", name+"-renamed"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "description", "some text"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "enabled", "true"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "throttle_time_seconds", "3600"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "throttle_fields.#", "2"),
				resource.TestCheckTypeSetElemAttr("humio_filter_alert.test", "throttle_fields.*", "host"),
				resource.TestCheckTypeSetElemAttr("humio_filter_alert.test", "throttle_fields.*", "namespace"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "labels.#", "2"),
				resource.TestCheckTypeSetElemAttr("humio_filter_alert.test", "labels.*", "errors"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "actions.#", "1"),
				resource.TestCheckTypeSetElemAttrPair("humio_filter_alert.test", "actions.*", "humio_action.test", "action_id"),
			),
		},
		{
			// The action stays: Humio refuses to delete an action that an
			// alert still uses, and Terraform would delete it first.
			Config: testAccTriggerAction(name+"-renamed") + filterAlertBasic(name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPtr("humio_filter_alert.test", "alert_id", &alertID),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "name", name),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "throttle_fields.#", "0"),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "actions.#", "0"),
			),
		},
	}, testAccCheckFilterAlertDestroy)
}

func TestAccFilterAlertDeletedOutsideTerraform(t *testing.T) {
	name := "tf-acc-filter-" + acctest.RandString(8)
	var alertID string
	accTestCase(t, []resource.TestStep{
		{
			Config: filterAlertBasic(name),
			Check:  testAccCaptureAttr("humio_filter_alert.test", "alert_id", &alertID),
		},
		{
			PreConfig: func() {
				conn := testAccProviders["humio"].Meta().(*humio.Client)
				if err := conn.FilterAlerts().Delete("sandbox", alertID); err != nil {
					t.Fatalf("could not delete filter alert: %s", err)
				}
			},
			Config: filterAlertBasic(name),
			Check: resource.ComposeTestCheckFunc(
				testAccCheckAttrChanged("humio_filter_alert.test", "alert_id", &alertID),
				resource.TestCheckResourceAttr("humio_filter_alert.test", "name", name),
			),
		},
	}, testAccCheckFilterAlertDestroy)
}

func testAccCheckFilterAlertDestroy(s *terraform.State) error {
	conn := testAccProviders["humio"].Meta().(*humio.Client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "humio_filter_alert" {
			continue
		}
		parts := parseRepositoryAndID(rs.Primary.ID)
		_, err := conn.FilterAlerts().Get(parts[0], parts[1])
		if err == nil {
			return fmt.Errorf("filter alert %s still exists", rs.Primary.ID)
		}
		if !errors.Is(err, humio.ErrNotFound) {
			return fmt.Errorf("could not check whether filter alert %s was deleted: %s", rs.Primary.ID, err)
		}
	}
	return nil
}

func filterAlertBasic(name string) string {
	return fmt.Sprintf(`
resource "humio_filter_alert" "test" {
	repository = "sandbox"
	name       = %q
	query      = "nosuchfield=nosuchvalue"
}
`, name)
}

func filterAlertFull(name string) string {
	return testAccTriggerAction(name) + fmt.Sprintf(`
resource "humio_filter_alert" "test" {
	repository            = "sandbox"
	name                  = %q
	description           = "some text"
	query                 = "nosuchfield=nosuchvalue"
	enabled               = true
	throttle_time_seconds = 3600
	throttle_fields       = ["host", "namespace"]
	labels                = ["errors", "important"]
	actions               = [humio_action.test.action_id]
}
`, name)
}

func TestEncodeDecodeFilterAlertResource(t *testing.T) {
	want := humio.FilterAlert{
		Name:                "error in payment service",
		Description:         "errors occurred",
		QueryString:         "service=payment loglevel=ERROR",
		ActionIDs:           []string{"action1", "action2"},
		Labels:              []string{"error", "important"},
		Enabled:             true,
		ThrottleTimeSeconds: 600,
		ThrottleFields:      []string{"host", "namespace"},
		RunAsUserID:         "user1",
		QueryOwnershipType:  "User",
	}

	data := resourceFilterAlert().TestResourceData()
	if diags := resourceDataFromFilterAlert(&want, data); diags.HasError() {
		t.Fatal(diags)
	}
	got := filterAlertFromResourceData(data)

	// Sets do not keep the order.
	for _, s := range [][]string{got.ActionIDs, got.Labels, got.ThrottleFields} {
		sort.Strings(s)
	}
	if !cmp.Equal(want, got) {
		t.Error(cmp.Diff(want, got))
	}
}
