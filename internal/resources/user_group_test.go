// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

func TestUserGroupResource_Metadata(t *testing.T) {
	r := NewUserGroupResource()
	req := resource.MetadataRequest{ProviderTypeName: "jumpcloud"}
	var resp resource.MetadataResponse
	r.Metadata(context.Background(), req, &resp)

	if resp.TypeName != "jumpcloud_user_group" {
		t.Errorf("expected type name 'jumpcloud_user_group', got %q", resp.TypeName)
	}
}

func TestUserGroupResource_Schema(t *testing.T) {
	r := NewUserGroupResource()
	req := resource.SchemaRequest{}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), req, &resp)

	attrs := resp.Schema.Attributes
	required := []string{"name"}
	for _, name := range required {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsRequired() {
			t.Errorf("expected attribute %q to be required", name)
		}
	}

	computed := []string{"id"}
	for _, name := range computed {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsComputed() {
			t.Errorf("expected attribute %q to be computed", name)
		}
	}

	optional := []string{"description", "membership_method"}
	for _, name := range optional {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsOptional() {
			t.Errorf("expected attribute %q to be optional", name)
		}
	}
}

func TestUserGroupResource_ModelConversion(t *testing.T) {
	r := &UserGroupResource{}

	t.Run("create from model", func(t *testing.T) {
		model := UserGroupResourceModel{
			Name:             types.StringValue("Engineers"),
			Description:      types.StringValue("Engineering team"),
			MembershipMethod: types.StringValue("STATIC"),
		}

		group := &client.UserGroup{
			Name:             model.Name.ValueString(),
			Description:      model.Description.ValueString(),
			MembershipMethod: model.MembershipMethod.ValueString(),
		}

		if group.Name != "Engineers" {
			t.Errorf("expected name 'Engineers', got %q", group.Name)
		}
		if group.Description != "Engineering team" {
			t.Errorf("expected description 'Engineering team', got %q", group.Description)
		}
		if group.MembershipMethod != "STATIC" {
			t.Errorf("expected membership_method 'STATIC', got %q", group.MembershipMethod)
		}
		_ = r
	})

	t.Run("import state maps fields", func(t *testing.T) {
		group := &client.UserGroup{
			ID:               "grp-123",
			Name:             "DevOps",
			Description:      "DevOps team",
			MembershipMethod: "DYNAMIC_AUTOMATED",
		}

		state := UserGroupResourceModel{
			ID:          types.StringValue(group.ID),
			Name:        types.StringValue(group.Name),
			Description: types.StringValue(group.Description),
		}
		if group.MembershipMethod != "" {
			state.MembershipMethod = types.StringValue(group.MembershipMethod)
		}

		if state.ID.ValueString() != "grp-123" {
			t.Errorf("expected id 'grp-123', got %q", state.ID.ValueString())
		}
		if state.MembershipMethod.ValueString() != "DYNAMIC_AUTOMATED" {
			t.Errorf("expected membership_method 'DYNAMIC_AUTOMATED', got %q", state.MembershipMethod.ValueString())
		}
	})

	t.Run("empty membership_method stays null", func(t *testing.T) {
		group := &client.UserGroup{
			ID:   "grp-456",
			Name: "Basic Group",
		}

		state := UserGroupResourceModel{
			ID:   types.StringValue(group.ID),
			Name: types.StringValue(group.Name),
		}
		if group.MembershipMethod != "" {
			state.MembershipMethod = types.StringValue(group.MembershipMethod)
		}

		if !state.MembershipMethod.IsNull() {
			t.Errorf("expected membership_method to be null, got %q", state.MembershipMethod.ValueString())
		}
	})
}

func TestUserGroupResource_Lifecycle(t *testing.T) {
	h := newHarness[UserGroupResourceModel](t, NewUserGroupResource())

	state := h.create(UserGroupResourceModel{
		Name:             types.StringValue("engineers"),
		Description:      types.StringValue("Engineering"),
		MembershipMethod: types.StringValue("STATIC"),
	})
	created := h.decode(state)
	if created.ID.ValueString() == "" {
		t.Fatal("expected an ID after create")
	}

	state = h.read(state)
	if got := h.decode(state).Name.ValueString(); got != "engineers" {
		t.Errorf("expected name 'engineers' after read, got %q", got)
	}

	state = h.update(state, UserGroupResourceModel{
		Name:             types.StringValue("engineering"),
		Description:      types.StringValue("Engineering team"),
		MembershipMethod: types.StringValue("STATIC"),
	})
	if got := h.fake.Get("/usergroups", created.ID.ValueString())["name"]; got != "engineering" {
		t.Errorf("expected upstream name 'engineering', got %v", got)
	}

	imported := h.decode(h.importState(created.ID.ValueString()))
	if imported.Description.ValueString() != "Engineering team" {
		t.Errorf("expected imported description 'Engineering team', got %q", imported.Description.ValueString())
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}

func TestUserGroupResource_APIErrors(t *testing.T) {
	h := newHarness[UserGroupResourceModel](t, NewUserGroupResource())
	state := h.create(UserGroupResourceModel{Name: types.StringValue("g")})

	h.fake.Fail("", "/usergroups", 500)
	requireErrorDiag(t, "create", h.createDiags(UserGroupResourceModel{Name: types.StringValue("g2")}))
	_, diags := h.readDiags(state)
	requireErrorDiag(t, "read", diags)
	_, diags = h.updateDiags(state, UserGroupResourceModel{Name: types.StringValue("g3")})
	requireErrorDiag(t, "update", diags)
	requireErrorDiag(t, "delete", h.deleteDiags(state))
	_, diags = h.importDiags("missing")
	requireErrorDiag(t, "import", diags)
}

func TestUserGroupResource_DynamicGroupAndAttributes(t *testing.T) {
	h := newHarness[UserGroupResourceModel](t, NewUserGroupResource())

	model := UserGroupResourceModel{
		Name:             types.StringValue("engineers"),
		Email:            types.StringValue("eng@example.com"),
		MembershipMethod: types.StringValue("DYNAMIC_AUTOMATED"),
		// Key order differs from the API encoding to check that read keeps it.
		MemberQuery: types.StringValue(`{"filters":["department:$eq:Engineering"],"queryType":"FilterQuery"}`),
		MemberQueryExemptions: []graphObjectModel{
			{ID: types.StringValue("user-1"), Type: types.StringValue("user")},
		},
		MemberSuggestionsNotify: types.BoolValue(true),
		Attributes: &userGroupAttributesModel{
			Sudo:         &sudoModel{Enabled: types.BoolValue(true), WithoutPassword: types.BoolValue(false)},
			PosixGroups:  []posixGroupModel{{ID: types.Int64Value(5001), Name: types.StringValue("eng")}},
			LdapGroups:   []string{"eng-ldap"},
			RadiusReply:  []radiusReplyModel{{Name: types.StringValue("Filter-Id"), Value: types.StringValue("eng")}},
			SambaEnabled: types.BoolValue(false),
		},
	}

	state := h.create(model)
	id := h.decode(state).ID.ValueString()

	upstream := h.fake.Get("/usergroups", id)
	if upstream["email"] != "eng@example.com" {
		t.Errorf("expected upstream email, got %v", upstream["email"])
	}
	if upstream["memberSuggestionsNotify"] != true {
		t.Errorf("expected upstream memberSuggestionsNotify true, got %v", upstream["memberSuggestionsNotify"])
	}
	attrs, ok := upstream["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("expected upstream attributes object, got %T", upstream["attributes"])
	}
	for _, key := range []string{"sudo", "posixGroups", "ldapGroups", "radius", "sambaEnabled"} {
		if _, ok := attrs[key]; !ok {
			t.Errorf("expected upstream attributes.%s", key)
		}
	}

	read := h.read(state)
	if !read.Raw.Equal(state.Raw) {
		t.Errorf("read changed state (drift):\nbefore: %v\nafter:  %v", state.Raw, read.Raw)
	}

	// Remove the dynamic settings and attributes.
	state = h.update(read, UserGroupResourceModel{
		Name:                    types.StringValue("engineers"),
		MembershipMethod:        types.StringValue("STATIC"),
		MemberSuggestionsNotify: types.BoolValue(false),
	})
	got := h.decode(h.read(state))
	if got.Attributes != nil {
		t.Errorf("expected attributes to be null, got %+v", got.Attributes)
	}
	if !got.MemberQuery.IsNull() || !got.Email.IsNull() || got.MemberQueryExemptions != nil {
		t.Errorf("expected member_query, email and exemptions to be null, got %+v", got)
	}

	imported := h.decode(h.importState(id))
	if imported.Name.ValueString() != "engineers" {
		t.Errorf("expected imported name 'engineers', got %q", imported.Name.ValueString())
	}
}

func TestUserGroupResource_InvalidMemberQuery(t *testing.T) {
	h := newHarness[UserGroupResourceModel](t, NewUserGroupResource())
	requireErrorDiag(t, "create", h.createDiags(UserGroupResourceModel{
		Name:        types.StringValue("g"),
		MemberQuery: types.StringValue("not json"),
	}))
}

func TestUserGroupResource_EmptyAttributesBlockIsKept(t *testing.T) {
	h := newHarness[UserGroupResourceModel](t, NewUserGroupResource())
	state := h.create(UserGroupResourceModel{
		Name:       types.StringValue("g"),
		Attributes: &userGroupAttributesModel{SambaEnabled: types.BoolNull()},
	})
	read := h.read(state)
	if !read.Raw.Equal(state.Raw) {
		t.Errorf("read changed state (drift):\nbefore: %v\nafter:  %v", state.Raw, read.Raw)
	}
}
