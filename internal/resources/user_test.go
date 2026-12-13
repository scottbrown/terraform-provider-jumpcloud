// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUserResource_Metadata(t *testing.T) {
	var resp resource.MetadataResponse
	NewUserResource().Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "jumpcloud"}, &resp)
	if resp.TypeName != "jumpcloud_user" {
		t.Errorf("expected type name 'jumpcloud_user', got %q", resp.TypeName)
	}
}

func TestUserResource_Schema(t *testing.T) {
	var resp resource.SchemaResponse
	NewUserResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	attrs := resp.Schema.Attributes

	for _, name := range []string{"username", "email"} {
		if a, ok := attrs[name]; !ok || !a.IsRequired() {
			t.Errorf("expected attribute %q to be required", name)
		}
	}
	for _, name := range []string{"firstname", "department", "manager", "sudo", "unix_uid", "state", "password_wo", "password_wo_version", "attributes", "addresses", "phone_numbers"} {
		if a, ok := attrs[name]; !ok || !a.IsOptional() {
			t.Errorf("expected attribute %q to be optional", name)
		}
	}
	pw := attrs["password_wo"]
	if !pw.IsWriteOnly() || !pw.IsSensitive() {
		t.Errorf("expected password_wo to be write-only and sensitive, got write-only %v, sensitive %v", pw.IsWriteOnly(), pw.IsSensitive())
	}
}

func userMinimal() UserResourceModel {
	return UserResourceModel{
		Username:     types.StringValue("jdoe"),
		Email:        types.StringValue("jdoe@example.com"),
		Attributes:   types.SetNull(userAttributeType),
		Addresses:    types.SetNull(userAddressType),
		PhoneNumbers: types.SetNull(userPhoneNumberType),
	}
}

func TestUserResource_Lifecycle(t *testing.T) {
	h := newHarness[UserResourceModel](t, NewUserResource())

	config := userMinimal()
	config.Firstname = types.StringValue("Jane")
	config.Department = types.StringValue("IT")
	config.Sudo = types.BoolValue(true)
	config.Attributes = types.SetValueMust(userAttributeType, []attr.Value{
		types.ObjectValueMust(userAttributeType.AttrTypes, map[string]attr.Value{"name": types.StringValue("team"), "value": types.StringValue("sec")}),
	})
	config.PhoneNumbers = types.SetValueMust(userPhoneNumberType, []attr.Value{
		types.ObjectValueMust(userPhoneNumberType.AttrTypes, map[string]attr.Value{"type": types.StringValue("work"), "number": types.StringValue("555-0100")}),
	})

	state := h.create(config)
	m := h.decode(state)
	id := m.ID.ValueString()
	if id == "" {
		t.Fatal("expected an ID after create")
	}
	// Attributes left out take JumpCloud's values.
	if !m.Sudo.ValueBool() || m.AllowPublicKey.ValueBool() != true || m.UnixUID.ValueInt64() == 0 || m.State.ValueString() != "ACTIVATED" {
		t.Errorf("unexpected computed values after create: sudo %v, allow_public_key %v, unix_uid %v, state %v",
			m.Sudo, m.AllowPublicKey, m.UnixUID, m.State)
	}
	upstream := h.fake.Get("/systemusers", id)
	if _, ok := upstream["lastname"]; ok {
		t.Errorf("expected an unset lastname to be left out of the create request, got %v", upstream["lastname"])
	}
	if _, ok := upstream["unix_uid"]; !ok {
		t.Error("expected the fake to assign a unix_uid")
	}

	state = h.read(state)
	if got := h.decode(state); got.Firstname.ValueString() != "Jane" || !got.Lastname.IsNull() || len(got.Attributes.Elements()) != 1 {
		t.Errorf("unexpected state after read: firstname %v, lastname %v, attributes %v", got.Firstname, got.Lastname, got.Attributes)
	}

	// A change made outside Terraform to an attribute that keeps JumpCloud's
	// value is read back, and an unrelated update does not undo it.
	upstream = h.fake.Get("/systemusers", id)
	upstream["passwordless_sudo"] = true
	h.fake.Seed("/systemusers", upstream)
	state = h.read(state)

	// Removing department and the attributes clears them upstream.
	config.Department = types.StringNull()
	config.Attributes = types.SetNull(userAttributeType)
	config.JobTitle = types.StringValue("Analyst")
	state = h.update(state, config)
	upstream = h.fake.Get("/systemusers", id)
	if upstream["department"] != "" || upstream["jobTitle"] != "Analyst" {
		t.Errorf("expected department cleared and job title set upstream, got %v and %v", upstream["department"], upstream["jobTitle"])
	}
	if a, _ := upstream["attributes"].([]any); len(a) != 0 {
		t.Errorf("expected attributes cleared upstream, got %v", upstream["attributes"])
	}
	if upstream["passwordless_sudo"] != true {
		t.Errorf("expected passwordless_sudo set outside Terraform to be kept, got %v", upstream["passwordless_sudo"])
	}
	if upstream["firstname"] != "Jane" {
		t.Errorf("expected firstname kept, got %v", upstream["firstname"])
	}

	state = h.read(state)
	m = h.decode(state)
	if !m.Department.IsNull() || !m.Attributes.IsNull() || !m.PasswordlessSudo.ValueBool() {
		t.Errorf("unexpected state after update: department %v, attributes %v, passwordless_sudo %v", m.Department, m.Attributes, m.PasswordlessSudo)
	}

	imported := h.decode(h.importState(id))
	if imported.Username.ValueString() != "jdoe" || imported.JobTitle.ValueString() != "Analyst" || len(imported.PhoneNumbers.Elements()) != 1 {
		t.Errorf("unexpected imported user: %+v", imported)
	}
	if !imported.PasswordWO.IsNull() || !imported.PasswordWOVersion.IsNull() {
		t.Error("expected no password values after import")
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}

func TestUserResource_Password(t *testing.T) {
	h := newHarness[UserResourceModel](t, NewUserResource())

	config := userMinimal()
	config.PasswordWO = types.StringValue("first-Passw0rd!")
	config.PasswordWOVersion = types.Int64Value(1)

	state := h.create(config)
	id := h.decode(state).ID.ValueString()
	requireNoPassword := func(step string) {
		t.Helper()
		if m := h.decode(state); !m.PasswordWO.IsNull() {
			t.Errorf("%s: expected no password in state", step)
		}
	}
	requireNoPassword("create")
	if got := h.fake.Get("/systemusers", id)["password"]; got != "first-Passw0rd!" {
		t.Errorf("expected the password to reach the API on create, got %v", got)
	}

	state = h.read(state)
	requireNoPassword("read")

	// An unrelated change does not resend the password, which the user may
	// have changed since.
	upstream := h.fake.Get("/systemusers", id)
	upstream["password"] = "changed-by-user"
	h.fake.Seed("/systemusers", upstream)
	config.Firstname = types.StringValue("Jane")
	state = h.update(state, config)
	requireNoPassword("update")
	if got := h.fake.Get("/systemusers", id)["password"]; got != "changed-by-user" {
		t.Errorf("expected the password to be left alone, got %v", got)
	}

	config.PasswordWO = types.StringValue("second-Passw0rd!")
	config.PasswordWOVersion = types.Int64Value(2)
	state = h.update(state, config)
	requireNoPassword("rotate")
	if got := h.fake.Get("/systemusers", id)["password"]; got != "second-Passw0rd!" {
		t.Errorf("expected the new password upstream, got %v", got)
	}
}

func TestUserResource_ReadKeepsCaseOfEmail(t *testing.T) {
	h := newHarness[UserResourceModel](t, NewUserResource())
	config := userMinimal()
	config.Email = types.StringValue("JDoe@Example.com")
	state := h.create(config)
	id := h.decode(state).ID.ValueString()

	upstream := h.fake.Get("/systemusers", id)
	upstream["email"] = "jdoe@example.com"
	h.fake.Seed("/systemusers", upstream)

	state = h.read(state)
	if got := h.decode(state).Email.ValueString(); got != "JDoe@Example.com" {
		t.Errorf("expected the configured spelling to be kept, got %q", got)
	}

	upstream["email"] = "other@example.com"
	h.fake.Seed("/systemusers", upstream)
	state = h.read(state)
	if got := h.decode(state).Email.ValueString(); got != "other@example.com" {
		t.Errorf("expected a real change to be read, got %q", got)
	}
}

func TestUserResource_SetState(t *testing.T) {
	h := newHarness[UserResourceModel](t, NewUserResource())
	config := userMinimal()
	config.State = types.StringValue("STAGED")
	state := h.create(config)
	id := h.decode(state).ID.ValueString()
	if got := h.fake.Get("/systemusers", id)["state"]; got != "STAGED" {
		t.Errorf("expected a staged user upstream, got %v", got)
	}

	config.State = types.StringValue("SUSPENDED")
	h.update(state, config)
	if got := h.fake.Get("/systemusers", id)["state"]; got != "SUSPENDED" {
		t.Errorf("expected a suspended user upstream, got %v", got)
	}
}

func TestUserResource_Errors(t *testing.T) {
	h := newHarness[UserResourceModel](t, NewUserResource())
	h.fake.Fail("POST", "/systemusers", 400)
	requireErrorDiag(t, "create", h.createDiags(userMinimal()))

	h2 := newHarness[UserResourceModel](t, NewUserResource())
	state := h2.create(userMinimal())
	h2.fake.Fail("GET", "/systemusers", 500)
	_, diags := h2.readDiags(state)
	requireErrorDiag(t, "read", diags)

	_, diags = h2.importDiags("missing")
	requireErrorDiag(t, "import", diags)
}

func TestUserResource_DeleteIgnoresMissing(t *testing.T) {
	h := newHarness[UserResourceModel](t, NewUserResource())
	state := h.create(userMinimal())
	h.fake.Remove("/systemusers", h.decode(state).ID.ValueString())
	h.delete(state)
}
