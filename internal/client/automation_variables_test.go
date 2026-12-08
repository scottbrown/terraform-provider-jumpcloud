// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

const automationVariableBody = `{
	"id": "var123",
	"configPayload": {
		"meta": {"key": "PACKAGE_NAME", "variableKind": "SCALAR", "description": "Package to install", "scope": "ORGANIZATION"},
		"entries": [{"key": "PACKAGE_NAME", "value": "example", "dataType": "STRING", "isSecret": false}]
	},
	"hydratedData": {"PACKAGE_NAME": "example"},
	"createdAt": "2026-12-08T20:41:35.909Z",
	"updatedAt": "2026-12-08T20:41:35.914Z",
	"createdBy": {"user": "admin@example.com", "id": "adm1"}
}`

func TestGetAutomationVariable(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/automation-variables/var123" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(automationVariableBody))
	}))

	got, err := c.GetAutomationVariable(context.Background(), "var123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &AutomationVariable{
		ID: "var123", Name: "PACKAGE_NAME", Description: "Package to install",
		Scope: "ORGANIZATION", Kind: "SCALAR", DataType: "STRING", Value: "example",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestGetAutomationVariable_Secret(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{
			"id": "var123",
			"configPayload": {
				"meta": {"key": "API_KEY", "variableKind": "SCALAR", "description": "", "scope": "ORGANIZATION"},
				"entries": [{"key": "API_KEY", "value": "***", "dataType": "STRING", "isSecret": true}]
			},
			"hydratedData": {"API_KEY": {}}
		}`))
	}))

	got, err := c.GetAutomationVariable(context.Background(), "var123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Secret || got.Value != AutomationVariableSecretMask {
		t.Errorf("expected a secret with the masked value, got secret %v, value %q", got.Secret, got.Value)
	}
}

func TestCreateAndUpdateAutomationVariable_Body(t *testing.T) {
	want := map[string]any{
		"configPayload": map[string]any{
			"meta": map[string]any{"key": "API_KEY", "description": "", "scope": "ORGANIZATION", "variableKind": "SCALAR"},
			"entries": []any{
				map[string]any{"key": "API_KEY", "dataType": "STRING", "isSecret": true, "value": "s3cr3t"},
			},
		},
	}
	v := &AutomationVariable{Name: "API_KEY", Scope: "ORGANIZATION", Kind: "SCALAR", DataType: "STRING", Secret: true, Value: "s3cr3t"}

	requests := map[string]bool{}
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests[r.Method+" "+r.URL.Path] = true
		var got map[string]any
		_ = json.NewDecoder(r.Body).Decode(&got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: expected body %v, got %v", r.Method, want, got)
		}
		_, _ = w.Write([]byte(automationVariableBody))
	}))

	created, err := c.CreateAutomationVariable(context.Background(), v)
	if err != nil {
		t.Fatalf("create: unexpected error: %v", err)
	}
	if created.ID != "var123" {
		t.Errorf("expected id 'var123', got %q", created.ID)
	}
	if _, err := c.UpdateAutomationVariable(context.Background(), "var123", v); err != nil {
		t.Fatalf("update: unexpected error: %v", err)
	}
	for _, r := range []string{"POST /automation-variables", "PUT /automation-variables/var123"} {
		if !requests[r] {
			t.Errorf("expected request %s", r)
		}
	}
}

func TestDeleteAutomationVariable(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/automation-variables/var123" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{}`))
	}))

	if err := c.DeleteAutomationVariable(context.Background(), "var123"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetAutomationVariableByName(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/automation-variables" || r.URL.Query().Get("limit") != "100" {
			t.Errorf("unexpected request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"totalCount": 2, "results": [
			{"id": "a", "configPayload": {"meta": {"key": "OTHER"}, "entries": []}},
			` + automationVariableBody + `
		]}`))
	}))

	got, err := c.GetAutomationVariableByName(context.Background(), "PACKAGE_NAME")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != "var123" {
		t.Errorf("expected id 'var123', got %q", got.ID)
	}
	if _, err := c.GetAutomationVariableByName(context.Background(), "MISSING"); err == nil {
		t.Error("expected an error for a name that does not exist")
	}
}

func TestAutomationVariableCommandAssociations(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/automation-variables/var123/associations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method == "GET" {
			_, _ = w.Write([]byte(`{"associations": [
				{"targetId": "cmd1", "targetType": "VARIABLE_ASSOCIATION_TYPE_COMMAND"},
				{"targetId": "other", "targetType": "VARIABLE_ASSOCIATION_TYPE_SOMETHING_ELSE"},
				{"targetId": "cmd2", "targetType": "VARIABLE_ASSOCIATION_TYPE_COMMAND"}
			], "totalCount": 3}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		_, _ = w.Write([]byte(`{}`))
	}))
	ctx := context.Background()

	ids, err := c.GetAutomationVariableCommandIDs(ctx, "var123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(ids, []string{"cmd1", "cmd2"}) {
		t.Errorf("expected command IDs [cmd1 cmd2], got %v", ids)
	}

	if err := c.AddAutomationVariableCommand(ctx, "var123", "cmd1"); err != nil {
		t.Fatalf("add: unexpected error: %v", err)
	}
	if err := c.RemoveAutomationVariableCommand(ctx, "var123", "cmd1"); err != nil {
		t.Fatalf("remove: unexpected error: %v", err)
	}
	operation := func(op string) map[string]any {
		return map[string]any{"operations": []any{
			map[string]any{"op": op, "id": "cmd1", "type": "VARIABLE_ASSOCIATION_TYPE_COMMAND"},
		}}
	}
	want := []map[string]any{operation("VARIABLE_ASSOCIATION_OPERATION_ADD"), operation("VARIABLE_ASSOCIATION_OPERATION_REMOVE")}
	if !reflect.DeepEqual(bodies, want) {
		t.Errorf("expected request bodies %v, got %v", want, bodies)
	}
}
