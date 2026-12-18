// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// edgeCase describes an association or membership resource, which binds a
// parent to a target through a ".../associations" or ".../members" endpoint.
type edgeCase[M any] struct {
	resource  resource.Resource
	model     M
	edgesPath string
	importID  string
	wantID    string
}

func testEdgeResource[M any](t *testing.T, c edgeCase[M]) {
	t.Helper()
	h := newHarness[M](t, c.resource)

	state := h.create(c.model)
	if got := len(h.fake.Edges(c.edgesPath)); got != 1 {
		t.Fatalf("expected 1 edge at %s after create, got %d", c.edgesPath, got)
	}
	var id types.String
	requireNoDiags(t, "read id", state.GetAttribute(h.ctx, idPath, &id))
	if id.ValueString() != c.wantID {
		t.Errorf("expected composite ID %q, got %q", c.wantID, id.ValueString())
	}

	state = h.read(state)

	_, diags := h.updateDiags(state, c.model)
	requireErrorDiag(t, "update", diags)

	imported := h.read(h.importState(c.importID))
	requireNoDiags(t, "read imported id", imported.GetAttribute(h.ctx, idPath, &id))
	if id.ValueString() != c.wantID {
		t.Errorf("expected imported ID %q, got %q", c.wantID, id.ValueString())
	}
	_, diags = h.importDiags("not-a-composite-id")
	requireErrorDiag(t, "import with malformed ID", diags)

	h.delete(state)
	if got := len(h.fake.Edges(c.edgesPath)); got != 0 {
		t.Errorf("expected no edges at %s after delete, got %d", c.edgesPath, got)
	}
	h.requireRemovedAfterDelete(state)
}

func TestCommandAssociationResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[CommandAssociationResourceModel]{
		resource: NewCommandAssociationResource(),
		model: CommandAssociationResourceModel{
			CommandID:  types.StringValue("cmd-1"),
			TargetType: types.StringValue("system"),
			TargetID:   types.StringValue("sys-1"),
		},
		edgesPath: "/commands/cmd-1/associations",
		importID:  "cmd-1/system/sys-1",
		wantID:    "cmd-1/system/sys-1",
	})
}

func TestCommandAssociationResource_PasswordManagerItem(t *testing.T) {
	testEdgeResource(t, edgeCase[CommandAssociationResourceModel]{
		resource: NewCommandAssociationResource(),
		model: CommandAssociationResourceModel{
			CommandID:  types.StringValue("cmd-1"),
			TargetType: types.StringValue("password_manager_item"),
			TargetID:   types.StringValue("pmi-1"),
		},
		edgesPath: "/commands/cmd-1/associations",
		importID:  "cmd-1/password_manager_item/pmi-1",
		wantID:    "cmd-1/password_manager_item/pmi-1",
	})
}

func TestAutomationVariableAssociationResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[AutomationVariableAssociationResourceModel]{
		resource: NewAutomationVariableAssociationResource(),
		model: AutomationVariableAssociationResourceModel{
			VariableID: types.StringValue("var-1"),
			CommandID:  types.StringValue("cmd-1"),
		},
		edgesPath: "/automation-variables/var-1/associations",
		importID:  "var-1/command/cmd-1",
		wantID:    "var-1/command/cmd-1",
	})
}

func TestAutomationVariableAssociationResource_ImportRejectsOtherTargetType(t *testing.T) {
	h := newHarness[AutomationVariableAssociationResourceModel](t, NewAutomationVariableAssociationResource())
	_, diags := h.importDiags("var-1/system/sys-1")
	requireErrorDiag(t, "import with a target type other than command", diags)
}

func TestPolicyAssociationResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[PolicyAssociationResourceModel]{
		resource: NewPolicyAssociationResource(),
		model: PolicyAssociationResourceModel{
			PolicyID:   types.StringValue("pol-1"),
			TargetType: types.StringValue("system_group"),
			TargetID:   types.StringValue("sg-1"),
		},
		edgesPath: "/policies/pol-1/associations",
		importID:  "pol-1/system_group/sg-1",
		wantID:    "pol-1/system_group/sg-1",
	})
}

func TestPolicyGroupAssociationResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[PolicyGroupAssociationResourceModel]{
		resource: NewPolicyGroupAssociationResource(),
		model: PolicyGroupAssociationResourceModel{
			GroupID:    types.StringValue("pg-1"),
			TargetType: types.StringValue("system"),
			TargetID:   types.StringValue("sys-1"),
		},
		edgesPath: "/policygroups/pg-1/associations",
		importID:  "pg-1/system/sys-1",
		wantID:    "pg-1/system/sys-1",
	})
}

func TestSoftwareAppAssociationResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[SoftwareAppAssociationResourceModel]{
		resource: NewSoftwareAppAssociationResource(),
		model: SoftwareAppAssociationResourceModel{
			AppID:      types.StringValue("app-1"),
			TargetType: types.StringValue("system_group"),
			TargetID:   types.StringValue("sg-1"),
		},
		edgesPath: "/softwareapps/app-1/associations",
		importID:  "app-1/system_group/sg-1",
		wantID:    "app-1/system_group/sg-1",
	})
}

func TestApplicationAssociationResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[ApplicationAssociationResourceModel]{
		resource: NewApplicationAssociationResource(),
		model: ApplicationAssociationResourceModel{
			ApplicationID: types.StringValue("sso-1"),
			TargetType:    types.StringValue("user_group"),
			TargetID:      types.StringValue("ug-1"),
		},
		edgesPath: "/applications/sso-1/associations",
		importID:  "sso-1/user_group/ug-1",
		wantID:    "sso-1/user_group/ug-1",
	})
}

func TestUserGroupMembershipResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[UserGroupMembershipResourceModel]{
		resource: NewUserGroupMembershipResource(),
		model: UserGroupMembershipResourceModel{
			GroupID: types.StringValue("ug-1"),
			UserID:  types.StringValue("user-1"),
		},
		edgesPath: "/usergroups/ug-1/members",
		importID:  "ug-1/user-1",
		wantID:    "ug-1/user-1",
	})
}

func TestSystemGroupMembershipResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[SystemGroupMembershipResourceModel]{
		resource: NewSystemGroupMembershipResource(),
		model: SystemGroupMembershipResourceModel{
			GroupID:  types.StringValue("sg-1"),
			SystemID: types.StringValue("sys-1"),
		},
		edgesPath: "/systemgroups/sg-1/members",
		importID:  "sg-1/sys-1",
		wantID:    "sg-1/sys-1",
	})
}

func TestPolicyGroupMembershipResource_Lifecycle(t *testing.T) {
	testEdgeResource(t, edgeCase[PolicyGroupMembershipResourceModel]{
		resource: NewPolicyGroupMembershipResource(),
		model: PolicyGroupMembershipResourceModel{
			GroupID:  types.StringValue("pg-1"),
			PolicyID: types.StringValue("pol-1"),
		},
		edgesPath: "/policygroups/pg-1/members",
		importID:  "pg-1/pol-1",
		wantID:    "pg-1/pol-1",
	})
}

func TestUserGroupAssociationResource_Lifecycle(t *testing.T) {
	for _, targetType := range userGraphTargetTypes {
		t.Run(targetType, func(t *testing.T) {
			testEdgeResource(t, edgeCase[UserGroupAssociationResourceModel]{
				resource: NewUserGroupAssociationResource(),
				model: UserGroupAssociationResourceModel{
					UserGroupID: types.StringValue("ug-1"),
					TargetType:  types.StringValue(targetType),
					TargetID:    types.StringValue("target-1"),
				},
				edgesPath: "/usergroups/ug-1/associations",
				importID:  "ug-1/" + targetType + "/target-1",
				wantID:    "ug-1/" + targetType + "/target-1",
			})
		})
	}
}

func TestUserAssociationResource_Lifecycle(t *testing.T) {
	for _, targetType := range userGraphTargetTypes {
		t.Run(targetType, func(t *testing.T) {
			testEdgeResource(t, edgeCase[UserAssociationResourceModel]{
				resource: NewUserAssociationResource(),
				model: UserAssociationResourceModel{
					UserID:     types.StringValue("user-1"),
					TargetType: types.StringValue(targetType),
					TargetID:   types.StringValue("target-1"),
				},
				edgesPath: "/users/user-1/associations",
				importID:  "user-1/" + targetType + "/target-1",
				wantID:    "user-1/" + targetType + "/target-1",
			})
		})
	}
}
