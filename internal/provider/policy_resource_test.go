// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

// TestAccPolicyResource_customMDMPayload applies a custom MDM policy whose
// payload is an indented property list. JumpCloud stores the payload on one
// line with its own PayloadIdentifier, so the value it returns never matches
// the bytes sent. The apply must succeed and the next plan must be empty.
//
// It runs against the fake JumpCloud API, so it needs TF_ACC=1 but no API key.
func TestAccPolicyResource_customMDMPayload(t *testing.T) {
	fake := fakejc.New(t)
	t.Setenv("JUMPCLOUD_BASE_URL", fake.URL())
	t.Setenv("JUMPCLOUD_API_KEY", "fake")

	noChanges := resource.ConfigPlanChecks{
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:           testAccPolicyResourceConfig("false"),
				ConfigPlanChecks: noChanges,
			},
			{
				Config: testAccPolicyResourceConfig("true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("jumpcloud_policy.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: noChanges.PostApplyPostRefresh,
				},
			},
		},
	})
}

func testAccPolicyResourceConfig(setting string) string {
	return fmt.Sprintf(`
resource "jumpcloud_policy" "test" {
  name        = "tf-acc-test custom MDM"
  template_id = "5f21c4d3b544067fd53ba0af"
  values = jsonencode([{
    configFieldID   = "5f21c4d3b544067fd53ba0b0"
    configFieldName = "payload"
    sensitive       = false
    value = base64encode(<<-EOT
      <?xml version="1.0" encoding="UTF-8"?>
      <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
      <plist version="1.0">
      <dict>
        <key>PayloadContent</key>
        <array>
          <dict>
            <key>PayloadIdentifier</key>
            <string>com.example.settings</string>
            <key>PayloadType</key>
            <string>com.example.app</string>
            <key>PayloadUUID</key>
            <string>04677885-C118-4D3A-9D9D-C4784EC8C35C</string>
            <key>exampleEnabled</key>
            <%s/>
          </dict>
        </array>
        <key>PayloadIdentifier</key>
        <string>com.example</string>
        <key>PayloadType</key>
        <string>Configuration</string>
        <key>PayloadUUID</key>
        <string>29414976-901A-5735-8E4A-25B158261AAA</string>
        <key>PayloadVersion</key>
        <integer>1</integer>
      </dict>
      </plist>
    EOT
    )
  }])
}
`, setting)
}
