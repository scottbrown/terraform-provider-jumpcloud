// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccUserGroupAssociationResource binds a new user group to a new system
// group, imports the association and removes it. It creates real groups in
// JumpCloud and requires TF_ACC=1 plus JUMPCLOUD_API_KEY (and
// JUMPCLOUD_ORG_ID for multi-tenant keys). Both groups are empty, so the
// binding gives no one access to any device.
func TestAccUserGroupAssociationResource(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccUserGroupAssociationResourceConfig(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("jumpcloud_user_group_association.test", tfjsonpath.New("target_type"), knownvalue.StringExact("system_group")),
					statecheck.ExpectKnownValue("jumpcloud_user_group_association.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			// A second plan finds the association and plans nothing.
			{
				Config: testAccUserGroupAssociationResourceConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// ImportState testing
			{
				ResourceName:      "jumpcloud_user_group_association.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccUserGroupAssociationResourceConfig(name string) string {
	return fmt.Sprintf(`
resource "jumpcloud_user_group" "test" {
  name        = %[1]q
  description = "created by acceptance test"
}

resource "jumpcloud_system_group" "test" {
  name        = %[1]q
  description = "created by acceptance test"
}

resource "jumpcloud_user_group_association" "test" {
  user_group_id = jumpcloud_user_group.test.id
  target_type   = "system_group"
  target_id     = jumpcloud_system_group.test.id
}
`, name)
}

// TestAccUserAssociationResource binds a new user to a new system group with
// sudo, changes sudo (which replaces the association), imports it and
// removes it. It creates a real user and group in JumpCloud and requires
// TF_ACC=1 plus JUMPCLOUD_API_KEY (and JUMPCLOUD_ORG_ID for multi-tenant
// keys). The user is STAGED on the reserved example.com domain, so JumpCloud
// sends no activation email, and the group has no devices.
func TestAccUserAssociationResource(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccUserAssociationResourceConfig(name, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("jumpcloud_user_association.test", tfjsonpath.New("sudo").AtMapKey("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("jumpcloud_user_association.test", tfjsonpath.New("sudo").AtMapKey("without_password"), knownvalue.Bool(false)),
				},
			},
			// A second plan finds the association and its sudo and plans
			// nothing.
			{
				Config: testAccUserAssociationResourceConfig(name, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// ImportState testing
			{
				ResourceName:      "jumpcloud_user_association.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Changing sudo replaces the association.
			{
				Config: testAccUserAssociationResourceConfig(name, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("jumpcloud_user_association.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("jumpcloud_user_association.test", tfjsonpath.New("sudo").AtMapKey("without_password"), knownvalue.Bool(true)),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccUserAssociationResourceConfig(name string, withoutPassword bool) string {
	return fmt.Sprintf(`
resource "jumpcloud_user" "test" {
  username  = %[1]q
  email     = "%[1]s@example.com"
  firstname = "Acceptance"
  lastname  = "Test"
  state     = "STAGED"
}

resource "jumpcloud_system_group" "test" {
  name        = %[1]q
  description = "created by acceptance test"
}

resource "jumpcloud_user_association" "test" {
  user_id     = jumpcloud_user.test.id
  target_type = "system_group"
  target_id   = jumpcloud_system_group.test.id

  sudo = {
    enabled          = true
    without_password = %[2]t
  }
}
`, name, withoutPassword)
}
