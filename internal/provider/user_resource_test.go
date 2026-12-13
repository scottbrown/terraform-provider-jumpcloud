// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccUserResource exercises the full lifecycle of a user and reads it
// back through the data source. It creates a real user in JumpCloud and
// requires TF_ACC=1 plus JUMPCLOUD_API_KEY (and JUMPCLOUD_ORG_ID for
// multi-tenant keys). The user is STAGED, so JumpCloud sends no activation
// email, and its address is on the reserved example.com domain.
func TestAccUserResource(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccUserResourceConfig(username, "Security"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("jumpcloud_user.test", tfjsonpath.New("username"), knownvalue.StringExact(username)),
					statecheck.ExpectKnownValue("jumpcloud_user.test", tfjsonpath.New("department"), knownvalue.StringExact("Security")),
					statecheck.ExpectKnownValue("jumpcloud_user.test", tfjsonpath.New("state"), knownvalue.StringExact("STAGED")),
					statecheck.ExpectKnownValue("jumpcloud_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("jumpcloud_user.test", tfjsonpath.New("unix_uid"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.jumpcloud_user.by_username", tfjsonpath.New("department"), knownvalue.StringExact("Security")),
					statecheck.ExpectKnownValue("data.jumpcloud_user.by_email", tfjsonpath.New("username"), knownvalue.StringExact(username)),
				},
			},
			// ImportState testing. The password is write-only, so there is
			// nothing to compare for it.
			{
				ResourceName:            "jumpcloud_user.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password_wo_version"},
			},
			// Update and Read testing
			{
				Config: testAccUserResourceConfig(username, "Platform"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("jumpcloud_user.test", tfjsonpath.New("department"), knownvalue.StringExact("Platform")),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccUserResourceConfig(username, department string) string {
	return fmt.Sprintf(`
resource "jumpcloud_user" "test" {
  username   = %[1]q
  email      = "%[1]s@example.com"
  firstname  = "Acceptance"
  lastname   = "Test"
  department = %[2]q
  state      = "STAGED"

  attributes = [
    { name = "source", value = "terraform-acc-test" },
  ]
}

data "jumpcloud_user" "by_username" {
  username = jumpcloud_user.test.username
}

data "jumpcloud_user" "by_email" {
  email = jumpcloud_user.test.email
}
`, username, department)
}
