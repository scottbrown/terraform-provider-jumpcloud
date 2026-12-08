// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestGetCommand(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/commands/cmd123" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(Command{
			ID:      "cmd123",
			Name:    "Test Command",
			Command: "echo hello",
			User:    "root",
		})
	}))

	cmd, err := c.GetCommand(context.Background(), "cmd123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.ID != "cmd123" {
		t.Errorf("expected id 'cmd123', got %q", cmd.ID)
	}
	if cmd.Command != "echo hello" {
		t.Errorf("expected command 'echo hello', got %q", cmd.Command)
	}
}

func TestCreateCommand(t *testing.T) {
	var gotBody Command
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/commands" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		resp := gotBody
		resp.ID = "new-cmd"
		_ = json.NewEncoder(w).Encode(resp)
	}))

	cmd, err := c.CreateCommand(context.Background(), &Command{
		Name:    "New Command",
		Command: "ls -la",
		User:    "000000000000000000000000",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.ID != "new-cmd" {
		t.Errorf("expected id 'new-cmd', got %q", cmd.ID)
	}
	if gotBody.Name != "New Command" {
		t.Errorf("expected name 'New Command', got %q", gotBody.Name)
	}
}

func TestDeleteCommand(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/commands/del-cmd" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	err := c.DeleteCommand(context.Background(), "del-cmd")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListCommands(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("limit") != "50" {
			t.Errorf("expected limit=50, got %q", r.URL.Query().Get("limit"))
		}
		_ = json.NewEncoder(w).Encode(commandListResponse{
			TotalCount: 2,
			Results: []Command{
				{ID: "1", Name: "Cmd A"},
				{ID: "2", Name: "Cmd B"},
			},
		})
	}))

	cmds, err := c.ListCommands(context.Background(), &PaginationParams{Limit: 50})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cmds) != 2 {
		t.Errorf("expected 2 commands, got %d", len(cmds))
	}
}

func TestGetCommand_Templated(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{
			"name": "Install example package",
			"command": "#!/bin/bash\ncurl -H \"Authorization: Bearer {{package_download_key}}\" https://example.com/pkg",
			"commandType": "mac",
			"template": "",
			"templatingRequired": true
		}`))
	}))

	cmd, err := c.GetCommand(context.Background(), "cmd123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cmd.TemplatingRequired {
		t.Error("expected templatingRequired to be true")
	}
	if cmd.Template == nil || *cmd.Template != "" {
		t.Errorf("expected template to be an empty string, got %v", cmd.Template)
	}
	want := "#!/bin/bash\ncurl -H \"Authorization: Bearer {{package_download_key}}\" https://example.com/pkg"
	if cmd.Command != want {
		t.Errorf("expected command %q, got %q", want, cmd.Command)
	}
}

func TestUpdateCommand_SendsTemplatingFields(t *testing.T) {
	const script = "curl -H \"Authorization: Bearer {{key}}\" https://example.com/a?b=1&c=2 > /tmp/out"
	empty := ""
	tests := map[string]struct {
		cmd          Command
		wantRequired bool
		wantTemplate any
	}{
		"false is sent":          {cmd: Command{Command: script}, wantRequired: false, wantTemplate: nil},
		"true is sent":           {cmd: Command{Command: script, TemplatingRequired: true}, wantRequired: true, wantTemplate: nil},
		"empty template is sent": {cmd: Command{Command: script, Template: &empty}, wantRequired: false, wantTemplate: ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var got map[string]any
			c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "PUT" || r.URL.Path != "/commands/cmd123" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				_ = json.NewDecoder(r.Body).Decode(&got)
				_ = json.NewEncoder(w).Encode(got)
			}))

			if _, err := c.UpdateCommand(context.Background(), "cmd123", &tc.cmd); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			required, ok := got["templatingRequired"]
			if !ok || required != tc.wantRequired {
				t.Errorf("expected templatingRequired %v in the body, got %v (present=%v)", tc.wantRequired, required, ok)
			}
			template, ok := got["template"]
			if ok != (tc.wantTemplate != nil) || template != tc.wantTemplate {
				t.Errorf("expected template %v, got %v (present=%v)", tc.wantTemplate, template, ok)
			}
			if got["command"] != script {
				t.Errorf("script changed in transit: got %q", got["command"])
			}
		})
	}
}

func TestCreateCommand_SendsEmptyLists(t *testing.T) {
	var got map[string]any
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_ = json.NewEncoder(w).Encode(got)
	}))

	cmd := &Command{Name: "n", Command: "c", CommandType: "linux"}
	if _, err := c.CreateCommand(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, k := range []string{"files", "commandRunners"} {
		if list, ok := got[k].([]any); !ok || len(list) != 0 {
			t.Errorf("expected %s to be an empty array, got %v", k, got[k])
		}
	}
	for _, k := range []string{"description", "timeToLiveSeconds", "scheduleYear"} {
		if _, ok := got[k]; !ok {
			t.Errorf("expected %s in the body", k)
		}
	}
	if cmd.Files != nil {
		t.Error("expected the caller's command to be left unchanged")
	}
}
