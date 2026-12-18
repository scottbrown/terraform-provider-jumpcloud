// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

// testEdgeReadPastFirstPage checks that an association or membership
// resource stays in state when its edge is listed after many others. The
// fake API, like JumpCloud, lists edges as GraphConnections and returns only
// 10 of them unless the client asks for more, so the edge here is found only
// by a client that reads the wrapped shape and every page.
func testEdgeReadPastFirstPage[M any](t *testing.T, r resource.Resource, model M, edgesPath, edgeType, importID string) {
	t.Helper()
	h := newHarness[M](t, r)

	for i := range 150 {
		h.fake.AddEdge(edgesPath, fakejc.Edge{ID: fmt.Sprintf("other-%03d", i), Type: edgeType})
	}
	h.fake.AddEdge(edgesPath, fakejc.Edge{ID: "other-of-another-type", Type: "another_type"})

	state := h.create(model)
	if got := len(h.fake.Edges(edgesPath)); got != 152 {
		t.Fatalf("expected 152 edges at %s after create, got %d", edgesPath, got)
	}

	h.read(state)
	h.read(h.importState(importID))
}

func TestEdgeResources_ReadPastFirstPage(t *testing.T) {
	t.Run("command association", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewCommandAssociationResource(), CommandAssociationResourceModel{
			CommandID:  types.StringValue("cmd-1"),
			TargetType: types.StringValue("system"),
			TargetID:   types.StringValue("sys-1"),
		}, "/commands/cmd-1/associations", "system", "cmd-1/system/sys-1")
	})
	t.Run("policy association", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewPolicyAssociationResource(), PolicyAssociationResourceModel{
			PolicyID:   types.StringValue("pol-1"),
			TargetType: types.StringValue("system_group"),
			TargetID:   types.StringValue("sg-1"),
		}, "/policies/pol-1/associations", "system_group", "pol-1/system_group/sg-1")
	})
	t.Run("policy group association", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewPolicyGroupAssociationResource(), PolicyGroupAssociationResourceModel{
			GroupID:    types.StringValue("pg-1"),
			TargetType: types.StringValue("system"),
			TargetID:   types.StringValue("sys-1"),
		}, "/policygroups/pg-1/associations", "system", "pg-1/system/sys-1")
	})
	t.Run("software app association", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewSoftwareAppAssociationResource(), SoftwareAppAssociationResourceModel{
			AppID:      types.StringValue("app-1"),
			TargetType: types.StringValue("system_group"),
			TargetID:   types.StringValue("sg-1"),
		}, "/softwareapps/app-1/associations", "system_group", "app-1/system_group/sg-1")
	})
	t.Run("application association", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewApplicationAssociationResource(), ApplicationAssociationResourceModel{
			ApplicationID: types.StringValue("sso-1"),
			TargetType:    types.StringValue("user_group"),
			TargetID:      types.StringValue("ug-1"),
		}, "/applications/sso-1/associations", "user_group", "sso-1/user_group/ug-1")
	})
	t.Run("user group membership", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewUserGroupMembershipResource(), UserGroupMembershipResourceModel{
			GroupID: types.StringValue("ug-1"),
			UserID:  types.StringValue("user-1"),
		}, "/usergroups/ug-1/members", "user", "ug-1/user-1")
	})
	t.Run("system group membership", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewSystemGroupMembershipResource(), SystemGroupMembershipResourceModel{
			GroupID:  types.StringValue("sg-1"),
			SystemID: types.StringValue("sys-1"),
		}, "/systemgroups/sg-1/members", "system", "sg-1/sys-1")
	})
	t.Run("policy group membership", func(t *testing.T) {
		testEdgeReadPastFirstPage(t, NewPolicyGroupMembershipResource(), PolicyGroupMembershipResourceModel{
			GroupID:  types.StringValue("pg-1"),
			PolicyID: types.StringValue("pol-1"),
		}, "/policygroups/pg-1/members", "policy", "pg-1/pol-1")
	})
}
