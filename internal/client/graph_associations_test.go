// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestGraphAssociation_UnmarshalGraphConnection(t *testing.T) {
	data := `[
		{"attributes": null, "to": {"attributes": null, "id": "sys-1", "type": "system"}},
		{"attributes": {"sudo": {"enabled": true, "withoutPassword": true}}, "to": {"id": "sg-1", "type": "system_group"}},
		{"to": {"id": "sg-2", "type": "system_group", "attributes": {"sudo": {"enabled": true, "withoutPassword": false}}}},
		{"id": "app-1", "type": "application"}
	]`

	var got []GraphAssociation
	if err := json.Unmarshal([]byte(data), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("expected 4 associations, got %d", len(got))
	}

	if got[0].ID != "sys-1" || got[0].Type != "system" || got[0].Sudo != nil {
		t.Errorf("unexpected first association: %+v", got[0])
	}
	if got[1].ID != "sg-1" || got[1].Sudo == nil || !got[1].Sudo.Enabled || !got[1].Sudo.WithoutPassword {
		t.Errorf("expected sudo from the connection attributes, got %+v", got[1])
	}
	if got[2].Sudo == nil || !got[2].Sudo.Enabled || got[2].Sudo.WithoutPassword {
		t.Errorf("expected sudo from the target attributes, got %+v", got[2])
	}
	if got[3].ID != "app-1" || got[3].Type != "application" {
		t.Errorf("expected a bare id/type entry to be read, got %+v", got[3])
	}
}

func TestGetUserGroupAssociations_ReadsAllPages(t *testing.T) {
	var skips []string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/usergroups/ug-1/associations" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("targets") != "system" {
			t.Errorf("expected targets=system, got %q", q.Get("targets"))
		}
		if q.Get("limit") != "100" {
			t.Errorf("expected limit=100, got %q", q.Get("limit"))
		}
		skips = append(skips, q.Get("skip"))

		n := 100
		if q.Get("skip") == "100" {
			n = 3
		}
		page := make([]map[string]any, 0, n)
		for i := range n {
			page = append(page, map[string]any{"to": map[string]any{"id": fmt.Sprintf("sys-%s-%d", q.Get("skip"), i), "type": "system"}})
		}
		_ = json.NewEncoder(w).Encode(page)
	}))

	got, err := c.GetUserGroupAssociations(context.Background(), "ug-1", "system")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 103 {
		t.Errorf("expected 103 associations across two pages, got %d", len(got))
	}
	if len(skips) != 2 || skips[0] != "0" || skips[1] != "100" {
		t.Errorf("expected skips [0 100], got %v", skips)
	}
}

func TestUserGroupAssociation_AddAndRemoveBodies(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/usergroups/ug-1/associations" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		w.WriteHeader(http.StatusNoContent)
	}))

	assoc := &GraphAssociation{ID: "ldap-1", Type: "ldap_server"}
	if err := c.AddUserGroupAssociation(context.Background(), "ug-1", assoc); err != nil {
		t.Fatalf("add: unexpected error: %v", err)
	}
	if err := c.RemoveUserGroupAssociation(context.Background(), "ug-1", assoc); err != nil {
		t.Fatalf("remove: unexpected error: %v", err)
	}

	want := []map[string]any{
		{"op": "add", "type": "ldap_server", "id": "ldap-1"},
		{"op": "remove", "type": "ldap_server", "id": "ldap-1"},
	}
	if len(bodies) != len(want) {
		t.Fatalf("expected %d requests, got %d", len(want), len(bodies))
	}
	for i := range want {
		for k, v := range want[i] {
			if bodies[i][k] != v {
				t.Errorf("request %d: expected %s=%v, got %v", i, k, v, bodies[i][k])
			}
		}
		if _, ok := bodies[i]["attributes"]; ok {
			t.Errorf("request %d: expected no attributes, got %v", i, bodies[i]["attributes"])
		}
	}
}

func TestUserAssociation_AddSendsSudo(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/users/u-1/associations" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		w.WriteHeader(http.StatusNoContent)
	}))

	assoc := &GraphAssociation{ID: "sg-1", Type: "system_group", Sudo: &AssociationSudo{Enabled: true}}
	if err := c.AddUserAssociation(context.Background(), "u-1", assoc); err != nil {
		t.Fatalf("add: unexpected error: %v", err)
	}
	if err := c.RemoveUserAssociation(context.Background(), "u-1", assoc); err != nil {
		t.Fatalf("remove: unexpected error: %v", err)
	}
	if len(bodies) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(bodies))
	}

	attrs, ok := bodies[0]["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("expected attributes on add, got %v", bodies[0])
	}
	sudo, ok := attrs["sudo"].(map[string]any)
	if !ok || sudo["enabled"] != true || sudo["withoutPassword"] != false {
		t.Errorf("expected sudo {enabled: true, withoutPassword: false}, got %v", attrs["sudo"])
	}
	if _, ok := bodies[1]["attributes"]; ok {
		t.Errorf("expected no attributes on remove, got %v", bodies[1]["attributes"])
	}
}

func TestGetUserAssociations_Error(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))

	_, err := c.GetUserAssociations(context.Background(), "missing", "system")
	if !IsNotFound(err) {
		t.Errorf("expected a not-found error, got %v", err)
	}
}
