// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

func TestApplicationResource_Metadata(t *testing.T) {
	r := NewApplicationResource()
	req := resource.MetadataRequest{ProviderTypeName: "jumpcloud"}
	var resp resource.MetadataResponse
	r.Metadata(context.Background(), req, &resp)

	if resp.TypeName != "jumpcloud_application" {
		t.Errorf("expected type name 'jumpcloud_application', got %q", resp.TypeName)
	}
}

func TestApplicationResource_Schema(t *testing.T) {
	r := NewApplicationResource()
	req := resource.SchemaRequest{}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), req, &resp)

	attrs := resp.Schema.Attributes
	if _, ok := attrs["name"]; !ok {
		t.Error("expected attribute 'name' to exist")
	}
	if !attrs["name"].IsRequired() {
		t.Error("expected attribute 'name' to be required")
	}

	optional := []string{"display_label", "sso_url", "logo", "sso", "provision"}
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

// A logo is uploaded in JumpCloud, which assigns its URL. A configuration that
// leaves the logo out must not plan its removal.
func TestApplicationResource_Schema_LogoIsComputed(t *testing.T) {
	r := NewApplicationResource()
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)

	logo := resp.Schema.Attributes["logo"]
	if !logo.IsOptional() || !logo.IsComputed() {
		t.Errorf("expected 'logo' to be optional and computed, got optional=%v computed=%v", logo.IsOptional(), logo.IsComputed())
	}
}

func TestApplicationResource_ModelToAPI_Minimal(t *testing.T) {
	r := &ApplicationResource{}
	ctx := context.Background()

	model := &ApplicationResourceModel{
		Name:         types.StringValue("My App"),
		DisplayLabel: types.StringNull(),
		SsoURL:       types.StringNull(),
		Logo:         types.ObjectNull(appLogoAttrTypes()),
		SSO:          types.ObjectNull(appSSOAttrTypes()),
		Provision:    types.ObjectNull(appProvisionAttrTypes()),
	}

	app := r.modelToAPI(ctx, model)

	if app.Name != "My App" {
		t.Errorf("expected name 'My App', got %q", app.Name)
	}
	if app.DisplayLabel != "" {
		t.Errorf("expected empty display_label, got %q", app.DisplayLabel)
	}
	if app.Logo != nil {
		t.Error("expected logo to be nil")
	}
	if app.SSO != nil {
		t.Error("expected sso to be nil")
	}
	if app.Provision != nil {
		t.Error("expected provision to be nil")
	}
}

func TestApplicationResource_APIToModel(t *testing.T) {
	r := &ApplicationResource{}

	t.Run("full application", func(t *testing.T) {
		app := &client.Application{
			ID:           "app-123",
			Name:         "Slack",
			DisplayLabel: "Slack SSO",
			SsoURL:       "https://slack.com/sso",
			Logo:         &client.ApplicationLogo{URL: "https://img.example.com/slack.png"},
			SSO: &client.ApplicationSSO{
				Type:        "saml",
				SpEntityID:  "https://slack.com/entity",
				AcsURL:      "https://slack.com/acs",
				IdpEntityID: "https://jumpcloud.com/entity",
			},
		}

		var model ApplicationResourceModel
		r.apiToModel(app, &model)

		if model.ID.ValueString() != "app-123" {
			t.Errorf("expected id 'app-123', got %q", model.ID.ValueString())
		}
		if model.Name.ValueString() != "Slack" {
			t.Errorf("expected name 'Slack', got %q", model.Name.ValueString())
		}
		if model.DisplayLabel.ValueString() != "Slack SSO" {
			t.Errorf("expected display_label 'Slack SSO', got %q", model.DisplayLabel.ValueString())
		}
		if model.Logo.IsNull() {
			t.Error("expected logo to not be null")
		}
		if model.SSO.IsNull() {
			t.Error("expected sso to not be null")
		}
		if !model.Provision.IsNull() {
			t.Error("expected provision to be null")
		}
	})

	t.Run("minimal application", func(t *testing.T) {
		app := &client.Application{
			ID:   "app-456",
			Name: "Simple App",
		}

		var model ApplicationResourceModel
		r.apiToModel(app, &model)

		if !model.DisplayLabel.IsNull() {
			t.Error("expected display_label to be null")
		}
		if !model.SsoURL.IsNull() {
			t.Error("expected sso_url to be null")
		}
		if !model.Logo.IsNull() {
			t.Error("expected logo to be null")
		}
		if !model.SSO.IsNull() {
			t.Error("expected sso to be null")
		}
		if !model.Provision.IsNull() {
			t.Error("expected provision to be null")
		}
	})
}

func TestApplicationAssociationResource_Metadata(t *testing.T) {
	r := NewApplicationAssociationResource()
	req := resource.MetadataRequest{ProviderTypeName: "jumpcloud"}
	var resp resource.MetadataResponse
	r.Metadata(context.Background(), req, &resp)

	if resp.TypeName != "jumpcloud_application_association" {
		t.Errorf("expected type name 'jumpcloud_application_association', got %q", resp.TypeName)
	}
}

func TestApplicationAssociationResource_Schema(t *testing.T) {
	r := NewApplicationAssociationResource()
	req := resource.SchemaRequest{}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), req, &resp)

	attrs := resp.Schema.Attributes
	required := []string{"application_id", "target_id", "target_type"}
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
}

func TestApplicationResource_Lifecycle(t *testing.T) {
	ctx := context.Background()
	h := newHarness[ApplicationResourceModel](t, NewApplicationResource())
	logo, _ := types.ObjectValue(appLogoAttrTypes(), map[string]attr.Value{
		"url": types.StringValue("https://img.example.com/app.png"),
	})
	redirectURIs, _ := types.ListValueFrom(ctx, types.StringType, []string{"https://app.example.com/cb"})
	sso, _ := types.ObjectValue(appSSOAttrTypes(), map[string]attr.Value{
		"type":          types.StringValue("saml"),
		"sp_entity_id":  types.StringValue("https://app.example.com/entity"),
		"acs_url":       types.StringValue("https://app.example.com/acs"),
		"idp_entity_id": types.StringValue("https://sso.jumpcloud.com/app"),
		"idp_cert":      types.StringValue(""),
		"client_id":     types.StringValue(""),
		"client_secret": types.StringValue(""),
		"redirect_uris": redirectURIs,
	})

	model := ApplicationResourceModel{
		Name:         types.StringValue("custom-saml"),
		DisplayLabel: types.StringValue("Custom SAML"),
		SsoURL:       types.StringValue("https://sso.jumpcloud.com/saml2/custom"),
		Logo:         logo,
		SSO:          sso,
		Provision:    types.ObjectNull(appProvisionAttrTypes()),
	}
	state := h.create(model)
	id := h.decode(state).ID.ValueString()

	state = h.read(state)
	if got := h.decode(state).DisplayLabel.ValueString(); got != "Custom SAML" {
		t.Errorf("expected display_label 'Custom SAML' after read, got %q", got)
	}

	model.DisplayLabel = types.StringValue("Custom SAML app")
	state = h.update(state, model)

	if got := h.decode(h.importState(id)).DisplayLabel.ValueString(); got != "Custom SAML app" {
		t.Errorf("expected imported display_label 'Custom SAML app', got %q", got)
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}
