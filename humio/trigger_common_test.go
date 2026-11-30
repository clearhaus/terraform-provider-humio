package humio

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// testAccCaptureAttr stores the value of an attribute, for comparing it in a
// later step.
func testAccCaptureAttr(resourceName, attr string, into *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceName)
		}
		*into = rs.Primary.Attributes[attr]
		if *into == "" {
			return fmt.Errorf("%s.%s is empty", resourceName, attr)
		}
		return nil
	}
}

// testAccCheckAttrChanged checks that an attribute no longer has the value
// captured earlier.
func testAccCheckAttrChanged(resourceName, attr string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceName)
		}
		if got := rs.Primary.Attributes[attr]; got == *captured {
			return fmt.Errorf("%s.%s is still %q", resourceName, attr, got)
		}
		return nil
	}
}

// testAccTriggerAction is an action for the alerts under test to refer to.
func testAccTriggerAction(name string) string {
	return fmt.Sprintf(`
resource "humio_action" "test" {
	repository = "sandbox"
	type       = "SlackAction"
	name       = "%s-action"
	slack {
		fields = {
			"Query" = "{query_string}"
		}
		url       = "https://hooks.slack.com/services/XXXXXXXXX/YYYYYYYYY/ZZZZZZZZZZZZZZZZZZZZZZZZ"
		use_proxy = true
	}
}
`, name)
}

// Organization ownership names no user, so a configured one must not show up
// as a change on every plan. Sandboxes do not allow organization ownership,
// which is why this is not an acceptance test.
func TestRunAsUserIgnoredForOrganizationOwnership(t *testing.T) {
	for ownership, wantDiff := range map[string]bool{"Organization": false, "User": true} {
		state := &terraform.InstanceState{
			ID: "sandbox+abc123",
			Attributes: map[string]string{
				"repository":           "sandbox",
				"name":                 "test",
				"query":                "nosuchfield=nosuchvalue",
				"query_ownership_type": ownership,
				"run_as_user_id":       "",
			},
		}
		config := terraform.NewResourceConfigRaw(map[string]interface{}{
			"repository":           "sandbox",
			"name":                 "test",
			"query":                "nosuchfield=nosuchvalue",
			"query_ownership_type": ownership,
			"run_as_user_id":       "user1",
		})
		diff, err := resourceFilterAlert().Diff(context.Background(), state, config, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, gotDiff := diff.GetAttribute("run_as_user_id")
		if gotDiff != wantDiff {
			t.Errorf("%s ownership: run_as_user_id in diff = %t, want %t", ownership, gotDiff, wantDiff)
		}
	}
}
