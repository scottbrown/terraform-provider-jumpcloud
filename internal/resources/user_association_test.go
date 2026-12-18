// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

func TestUserAssociationResource_SudoRoundTrip(t *testing.T) {
	h := newHarness[UserAssociationResourceModel](t, NewUserAssociationResource())
	model := UserAssociationResourceModel{
		UserID:     types.StringValue("user-1"),
		TargetType: types.StringValue("system_group"),
		TargetID:   types.StringValue("sg-1"),
		Sudo: &UserAssociationSudoModel{
			Enabled:         types.BoolValue(true),
			WithoutPassword: types.BoolValue(false),
		},
	}

	state := h.create(model)
	edges := h.fake.Edges("/users/user-1/associations")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	sudo, ok := edges[0].Attributes["sudo"].(map[string]any)
	if !ok || sudo["enabled"] != true || sudo["withoutPassword"] != false {
		t.Fatalf("expected sudo {enabled: true, withoutPassword: false} sent on add, got %v", edges[0].Attributes)
	}

	got := h.decode(h.read(state))
	if got.Sudo == nil || !got.Sudo.Enabled.ValueBool() || got.Sudo.WithoutPassword.ValueBool() {
		t.Errorf("expected sudo enabled without password=false after read, got %+v", got.Sudo)
	}

	imported := h.decode(h.read(h.importState("user-1/system_group/sg-1")))
	if imported.Sudo == nil || !imported.Sudo.Enabled.ValueBool() {
		t.Errorf("expected import to read sudo, got %+v", imported.Sudo)
	}
}

func TestUserAssociationResource_NoSudoSendsNoAttributes(t *testing.T) {
	h := newHarness[UserAssociationResourceModel](t, NewUserAssociationResource())
	state := h.create(UserAssociationResourceModel{
		UserID:     types.StringValue("user-1"),
		TargetType: types.StringValue("system"),
		TargetID:   types.StringValue("sys-1"),
	})

	edges := h.fake.Edges("/users/user-1/associations")
	if len(edges) != 1 || edges[0].Attributes != nil {
		t.Fatalf("expected one edge with no attributes, got %+v", edges)
	}
	if got := h.decode(h.read(state)); got.Sudo != nil {
		t.Errorf("expected sudo to stay null, got %+v", got.Sudo)
	}
}

func TestSudoFromAPI(t *testing.T) {
	enabled := &UserAssociationSudoModel{Enabled: types.BoolValue(true), WithoutPassword: types.BoolValue(true)}

	tests := []struct {
		name        string
		api         *client.AssociationSudo
		prior       *UserAssociationSudoModel
		wantNil     bool
		wantEnabled bool
	}{
		{name: "no attribute keeps prior", api: nil, prior: enabled, wantEnabled: true},
		{name: "no attribute keeps null", api: nil, prior: nil, wantNil: true},
		{name: "all false stays null", api: &client.AssociationSudo{}, prior: nil, wantNil: true},
		{name: "all false shows drift from prior", api: &client.AssociationSudo{}, prior: enabled, wantEnabled: false},
		{name: "enabled shows drift from null", api: &client.AssociationSudo{Enabled: true}, prior: nil, wantEnabled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sudoFromAPI(tt.api, tt.prior)
			if tt.wantNil {
				if got != nil {
					t.Errorf("expected nil, got %+v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected a sudo value, got nil")
			}
			if got.Enabled.ValueBool() != tt.wantEnabled {
				t.Errorf("expected enabled=%v, got %v", tt.wantEnabled, got.Enabled.ValueBool())
			}
		})
	}
}

func TestUserAssociationResource_ValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		model   UserAssociationResourceModel
		wantErr bool
	}{
		{
			name: "sudo on a system",
			model: UserAssociationResourceModel{
				TargetType: types.StringValue("system"),
				Sudo:       &UserAssociationSudoModel{Enabled: types.BoolValue(true), WithoutPassword: types.BoolValue(true)},
			},
		},
		{
			name:  "no sudo on an application",
			model: UserAssociationResourceModel{TargetType: types.StringValue("application")},
		},
		{
			name: "sudo on an application",
			model: UserAssociationResourceModel{
				TargetType: types.StringValue("application"),
				Sudo:       &UserAssociationSudoModel{Enabled: types.BoolValue(true), WithoutPassword: types.BoolValue(false)},
			},
			wantErr: true,
		},
		{
			name: "without_password without enabled",
			model: UserAssociationResourceModel{
				TargetType: types.StringValue("system_group"),
				Sudo:       &UserAssociationSudoModel{Enabled: types.BoolValue(false), WithoutPassword: types.BoolValue(true)},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness[UserAssociationResourceModel](t, NewUserAssociationResource())
			m := tt.model
			m.UserID = types.StringValue("user-1")
			m.TargetID = types.StringValue("target-1")

			r, ok := h.r.(resource.ResourceWithValidateConfig)
			if !ok {
				t.Fatal("resource does not implement ResourceWithValidateConfig")
			}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(h.ctx, resource.ValidateConfigRequest{Config: h.config(m)}, &resp)
			if got := resp.Diagnostics.HasError(); got != tt.wantErr {
				t.Errorf("expected error=%v, got diagnostics %v", tt.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestAssociationResources_ImportRejectsBadIDs(t *testing.T) {
	ids := []string{"ug-1/system", "ug-1//sys-1", "ug-1/user/u-1", "ug-1/system/sys-1/extra"}

	ug := newHarness[UserGroupAssociationResourceModel](t, NewUserGroupAssociationResource())
	u := newHarness[UserAssociationResourceModel](t, NewUserAssociationResource())
	for _, id := range ids {
		_, diags := ug.importDiags(id)
		requireErrorDiag(t, "user group association import "+id, diags)
		_, diags = u.importDiags(id)
		requireErrorDiag(t, "user association import "+id, diags)
	}
}

func TestAssociationResources_ReadErrorsAndOutOfBandRemoval(t *testing.T) {
	h := newHarness[UserGroupAssociationResourceModel](t, NewUserGroupAssociationResource())
	state := h.create(UserGroupAssociationResourceModel{
		UserGroupID: types.StringValue("ug-1"),
		TargetType:  types.StringValue("radius_server"),
		TargetID:    types.StringValue("rad-1"),
	})

	h.fake.Fail("GET", "/usergroups/ug-1/associations", 500)
	_, diags := h.readDiags(state)
	requireErrorDiag(t, "read with a server error", diags)

	h2 := newHarness[UserGroupAssociationResourceModel](t, NewUserGroupAssociationResource())
	state = h2.create(UserGroupAssociationResourceModel{
		UserGroupID: types.StringValue("ug-1"),
		TargetType:  types.StringValue("radius_server"),
		TargetID:    types.StringValue("rad-1"),
	})
	h2.fake.Fail("GET", "/usergroups/ug-1/associations", 404)
	newState, diags := h2.readDiags(state)
	requireNoDiags(t, "read with a missing group", diags)
	if !newState.Raw.IsNull() {
		t.Error("expected read to remove the association when the group is gone")
	}
}
