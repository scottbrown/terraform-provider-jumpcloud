// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package datasources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

func TestAutomationVariableDataSource_SecretHasNoValue(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	ds := newConfiguredDataSource(t, NewAutomationVariableDataSource(), fake)
	id := fake.Seed("/automation-variables", fakejc.Item{"configPayload": fakejc.Item{
		"meta":    fakejc.Item{"key": "API_KEY", "description": "", "scope": "ORGANIZATION", "variableKind": "SCALAR"},
		"entries": []any{fakejc.Item{"key": "API_KEY", "dataType": "STRING", "isSecret": true, "value": "the-secret"}},
	}})

	state, diags := readDataSource(t, ds, map[string]string{"id": id})
	requireNoDiags(t, diags)

	var secret types.Bool
	requireNoDiags(t, state.GetAttribute(ctx, path.Root("secret"), &secret))
	if !secret.ValueBool() {
		t.Error("expected secret to be true")
	}
	var value types.String
	requireNoDiags(t, state.GetAttribute(ctx, path.Root("value"), &value))
	if !value.IsNull() {
		t.Errorf("expected value to be null for a secret, got %q", value.ValueString())
	}
}
