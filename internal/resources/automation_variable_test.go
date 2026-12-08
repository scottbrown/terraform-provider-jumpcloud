// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

// upstreamVariable returns the meta and the first entry of the variable as
// the fake stores it, which is with the real value of a secret.
func upstreamVariable(t *testing.T, fake *fakejc.Server, id string) (meta, entry fakejc.Item) {
	t.Helper()
	item := fake.Get("/automation-variables", id)
	if item == nil {
		t.Fatalf("variable %s does not exist upstream", id)
	}
	payload, _ := item["configPayload"].(fakejc.Item)
	meta, _ = payload["meta"].(fakejc.Item)
	entries, _ := payload["entries"].([]any)
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry upstream, got %d", len(entries))
	}
	entry, _ = entries[0].(fakejc.Item)
	return meta, entry
}

func TestAutomationVariableResource_Lifecycle(t *testing.T) {
	h := newHarness[AutomationVariableResourceModel](t, NewAutomationVariableResource())

	config := AutomationVariableResourceModel{
		Name:        types.StringValue("PACKAGE_NAME"),
		Description: types.StringValue("Package to install"),
		Value:       types.StringValue("example"),
	}
	state := h.create(config)
	created := h.decode(state)
	id := created.ID.ValueString()
	if created.Scope.ValueString() != "ORGANIZATION" || created.DataType.ValueString() != "STRING" {
		t.Errorf("expected scope ORGANIZATION and data type STRING, got %q and %q", created.Scope.ValueString(), created.DataType.ValueString())
	}

	meta, entry := upstreamVariable(t, h.fake, id)
	if meta["key"] != "PACKAGE_NAME" || entry["key"] != "PACKAGE_NAME" {
		t.Errorf("expected key PACKAGE_NAME in meta and entry, got %v and %v", meta["key"], entry["key"])
	}
	if meta["variableKind"] != "SCALAR" || entry["isSecret"] != false || entry["value"] != "example" {
		t.Errorf("unexpected upstream variable: meta %v, entry %v", meta, entry)
	}

	state = h.read(state)
	if got := h.decode(state).Value.ValueString(); got != "example" {
		t.Errorf("expected value 'example' after read, got %q", got)
	}

	config.Value = types.StringValue("example-2")
	config.Description = types.StringNull()
	state = h.update(state, config)
	meta, entry = upstreamVariable(t, h.fake, id)
	if entry["value"] != "example-2" || meta["description"] != "" {
		t.Errorf("expected updated value and empty description upstream, got %v and %v", entry["value"], meta["description"])
	}

	imported := h.decode(h.read(h.importState(id)))
	if imported.Name.ValueString() != "PACKAGE_NAME" || imported.Value.ValueString() != "example-2" || imported.Secret.ValueBool() {
		t.Errorf("unexpected imported variable: %+v", imported)
	}
	if !imported.Description.IsNull() {
		t.Errorf("expected imported description to be null, got %q", imported.Description.ValueString())
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}

func TestAutomationVariableResource_Secret(t *testing.T) {
	h := newHarness[AutomationVariableResourceModel](t, NewAutomationVariableResource())

	config := AutomationVariableResourceModel{
		Name:           types.StringValue("PACKAGE_DOWNLOAD_KEY"),
		Secret:         types.BoolValue(true),
		ValueWO:        types.StringValue("first-secret"),
		ValueWOVersion: types.Int64Value(1),
	}
	state := h.create(config)
	id := h.decode(state).ID.ValueString()

	requireNoValueInState := func(step string) {
		t.Helper()
		m := h.decode(state)
		if !m.ValueWO.IsNull() || !m.Value.IsNull() {
			t.Errorf("%s: expected no value in state, got value %v and value_wo %v", step, m.Value, m.ValueWO)
		}
	}
	requireNoValueInState("create")
	if _, entry := upstreamVariable(t, h.fake, id); entry["isSecret"] != true || entry["value"] != "first-secret" {
		t.Errorf("expected the secret to reach the API on create, got %v", entry)
	}

	// The API returns a mask for the value, which must not reach state.
	state = h.read(state)
	requireNoValueInState("read")

	// A change of description resends the secret from the configuration.
	config.Description = types.StringValue("Download key")
	state = h.update(state, config)
	requireNoValueInState("update description")
	meta, entry := upstreamVariable(t, h.fake, id)
	if meta["description"] != "Download key" || entry["value"] != "first-secret" {
		t.Errorf("expected new description and unchanged secret upstream, got %v and %v", meta["description"], entry["value"])
	}

	config.ValueWO = types.StringValue("second-secret")
	config.ValueWOVersion = types.Int64Value(2)
	state = h.update(state, config)
	requireNoValueInState("rotate")
	if _, entry := upstreamVariable(t, h.fake, id); entry["value"] != "second-secret" {
		t.Errorf("expected the rotated secret upstream, got %v", entry["value"])
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}

func TestAutomationVariableResource_UpdateKeepsUnmanagedFields(t *testing.T) {
	h := newHarness[AutomationVariableResourceModel](t, NewAutomationVariableResource())
	id := h.fake.Seed("/automation-variables", fakejc.Item{"configPayload": fakejc.Item{
		"meta":    fakejc.Item{"key": "PORT", "description": "", "scope": "LOCAL", "variableKind": "SCALAR"},
		"entries": []any{fakejc.Item{"key": "PORT", "dataType": "NUMBER", "isSecret": false, "value": "8080"}},
	}})

	state := h.read(h.importState(id))
	state = h.update(state, AutomationVariableResourceModel{
		Name:  types.StringValue("PORT"),
		Value: types.StringValue("8443"),
	})

	meta, entry := upstreamVariable(t, h.fake, id)
	if meta["scope"] != "LOCAL" || entry["dataType"] != "NUMBER" || entry["value"] != "8443" {
		t.Errorf("expected scope LOCAL, data type NUMBER and value 8443 upstream, got meta %v, entry %v", meta, entry)
	}
	m := h.decode(state)
	if m.Scope.ValueString() != "LOCAL" || m.DataType.ValueString() != "NUMBER" {
		t.Errorf("expected scope LOCAL and data type NUMBER in state, got %q and %q", m.Scope.ValueString(), m.DataType.ValueString())
	}
}

func TestAutomationVariableResource_ValidateConfig(t *testing.T) {
	h := newHarness[AutomationVariableResourceModel](t, NewAutomationVariableResource())
	name := types.StringValue("X")

	tests := map[string]struct {
		model   AutomationVariableResourceModel
		wantErr bool
	}{
		"plain with value":         {AutomationVariableResourceModel{Name: name, Value: types.StringValue("v")}, false},
		"plain, secret false":      {AutomationVariableResourceModel{Name: name, Secret: types.BoolValue(false), Value: types.StringValue("v")}, false},
		"plain without value":      {AutomationVariableResourceModel{Name: name}, true},
		"plain with value_wo":      {AutomationVariableResourceModel{Name: name, ValueWO: types.StringValue("s")}, true},
		"secret with value_wo":     {AutomationVariableResourceModel{Name: name, Secret: types.BoolValue(true), ValueWO: types.StringValue("s")}, false},
		"secret, unknown value_wo": {AutomationVariableResourceModel{Name: name, Secret: types.BoolValue(true), ValueWO: types.StringUnknown()}, false},
		"secret without value_wo":  {AutomationVariableResourceModel{Name: name, Secret: types.BoolValue(true)}, true},
		"secret with value":        {AutomationVariableResourceModel{Name: name, Secret: types.BoolValue(true), Value: types.StringValue("v")}, true},
		"secret with both":         {AutomationVariableResourceModel{Name: name, Secret: types.BoolValue(true), Value: types.StringValue("v"), ValueWO: types.StringValue("s")}, true},
		"unknown secret":           {AutomationVariableResourceModel{Name: name, Secret: types.BoolUnknown()}, false},
	}
	v, ok := h.r.(resource.ResourceWithValidateConfig)
	if !ok {
		t.Fatal("resource does not implement ResourceWithValidateConfig")
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var resp resource.ValidateConfigResponse
			v.ValidateConfig(h.ctx, resource.ValidateConfigRequest{Config: h.config(tc.model)}, &resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Errorf("expected error %v, got diagnostics %v", tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestAutomationVariableResource_SchemaKeepsSecretOutOfState(t *testing.T) {
	var resp resource.SchemaResponse
	NewAutomationVariableResource().Schema(t.Context(), resource.SchemaRequest{}, &resp)

	attr := resp.Schema.Attributes["value_wo"]
	if !attr.IsWriteOnly() || !attr.IsSensitive() {
		t.Errorf("expected value_wo to be write-only and sensitive, got write-only %v, sensitive %v", attr.IsWriteOnly(), attr.IsSensitive())
	}
	if diags := resp.Schema.ValidateImplementation(t.Context()); diags.HasError() {
		t.Errorf("schema is not valid: %v", diags)
	}
}
