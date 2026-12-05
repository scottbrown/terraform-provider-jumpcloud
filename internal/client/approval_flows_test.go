// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestGetApprovalFlow(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/approvalflows/flow123" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(ApprovalFlow{
			ID:               "flow123",
			Name:             "Test Flow",
			ApprovalType:     "manual",
			Status:           "active",
			TimeBasedAccess:  true,
			NonAdminApproval: true,
		})
	}))

	flow, err := c.GetApprovalFlow(context.Background(), "flow123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flow.ID != "flow123" {
		t.Errorf("expected id 'flow123', got %q", flow.ID)
	}
	if flow.Name != "Test Flow" {
		t.Errorf("expected name 'Test Flow', got %q", flow.Name)
	}
	if !flow.TimeBasedAccess {
		t.Error("expected TimeBasedAccess to be true")
	}
}

func TestCreateApprovalFlow(t *testing.T) {
	var gotBody ApprovalFlow
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/approvalflows" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		resp := gotBody
		resp.ID = "created-id"
		_ = json.NewEncoder(w).Encode(resp)
	}))

	flow, err := c.CreateApprovalFlow(context.Background(), &ApprovalFlow{
		Name:         "New Flow",
		ApprovalType: "automated",
		Status:       "active",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flow.ID != "created-id" {
		t.Errorf("expected id 'created-id', got %q", flow.ID)
	}
	if gotBody.Name != "New Flow" {
		t.Errorf("expected request name 'New Flow', got %q", gotBody.Name)
	}
}

func TestUpdateApprovalFlow(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/approvalflows/upd-id" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body ApprovalFlow
		_ = json.NewDecoder(r.Body).Decode(&body)
		body.ID = "upd-id"
		_ = json.NewEncoder(w).Encode(body)
	}))

	flow, err := c.UpdateApprovalFlow(context.Background(), "upd-id", &ApprovalFlow{
		Name:   "Updated",
		Status: "disabled",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flow.ID != "upd-id" {
		t.Errorf("expected id 'upd-id', got %q", flow.ID)
	}
}

func TestDeleteApprovalFlow(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/approvalflows/del-id" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	err := c.DeleteApprovalFlow(context.Background(), "del-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestApprovalFlow_GetVisibleToIDs(t *testing.T) {
	flow := ApprovalFlow{
		VisibleTo: []VisibleToEntry{
			{ID: "aaa"},
			{ID: "bbb"},
		},
	}
	ids := flow.GetVisibleToIDs()
	if len(ids) != 2 {
		t.Fatalf("expected 2 ids, got %d", len(ids))
	}
	if ids[0] != "aaa" || ids[1] != "bbb" {
		t.Errorf("unexpected ids: %v", ids)
	}
}

func TestApprovalFlow_GetResourceID(t *testing.T) {
	flow := ApprovalFlow{
		Resources: []ApprovalFlowResource{
			{ResourceID: "res-1", ResourceType: "user_group"},
		},
	}
	if flow.GetResourceID() != "res-1" {
		t.Errorf("expected 'res-1', got %q", flow.GetResourceID())
	}

	empty := ApprovalFlow{}
	if empty.GetResourceID() != "" {
		t.Errorf("expected empty string, got %q", empty.GetResourceID())
	}
}

func captureVisibleTo(t *testing.T, method string, raw *json.RawMessage) *Client {
	t.Helper()
	return testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			t.Errorf("unexpected method: %s", r.Method)
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		*raw = body["visibleTo"]
		_, _ = w.Write([]byte(`{"id":"flow-id","visibleTo":[{"id":"aaa","name":"Engineering"},{"id":"bbb"}]}`))
	}))
}

func TestCreateApprovalFlow_SendsVisibleToAsIDs(t *testing.T) {
	var raw json.RawMessage
	c := captureVisibleTo(t, http.MethodPost, &raw)

	flow, err := c.CreateApprovalFlow(context.Background(), &ApprovalFlow{
		Name:      "Flow",
		VisibleTo: VisibleToEntries{{ID: "aaa"}, {ID: "bbb"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(raw) != `["aaa","bbb"]` {
		t.Errorf("expected visibleTo to be sent as an array of IDs, got %s", raw)
	}
	if got := flow.GetVisibleToIDs(); len(got) != 2 || got[0] != "aaa" || got[1] != "bbb" {
		t.Errorf("unexpected visibleTo IDs from response: %v", got)
	}
}

func TestUpdateApprovalFlow_SendsVisibleToAsIDs(t *testing.T) {
	var raw json.RawMessage
	c := captureVisibleTo(t, http.MethodPut, &raw)

	_, err := c.UpdateApprovalFlow(context.Background(), "flow-id", &ApprovalFlow{
		Name:      "Flow",
		VisibleTo: VisibleToEntries{{ID: "aaa"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(raw) != `["aaa"]` {
		t.Errorf("expected visibleTo to be sent as an array of IDs, got %s", raw)
	}
}

func TestApprovalFlow_OmitsEmptyVisibleTo(t *testing.T) {
	data, err := json.Marshal(ApprovalFlow{Name: "Flow"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := body["visibleTo"]; ok {
		t.Errorf("expected visibleTo to be omitted, got %s", body["visibleTo"])
	}
}

func TestVisibleToEntries_Unmarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    VisibleToEntries
		wantErr bool
	}{
		{
			name:  "objects from API response",
			input: `[{"id":"aaa","name":"Engineering"},{"id":"bbb"}]`,
			want:  VisibleToEntries{{ID: "aaa", Name: "Engineering"}, {ID: "bbb"}},
		},
		{
			name:  "plain IDs",
			input: `["aaa","bbb"]`,
			want:  VisibleToEntries{{ID: "aaa"}, {ID: "bbb"}},
		},
		{
			name:  "null",
			input: `null`,
			want:  nil,
		},
		{
			name:    "unsupported element",
			input:   `[42]`,
			wantErr: true,
		},
		{
			name:    "not an array",
			input:   `"aaa"`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got VisibleToEntries
			err := json.Unmarshal([]byte(tt.input), &got)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error state: %v", err)
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("entry %d: expected %+v, got %+v", i, tt.want[i], got[i])
				}
			}
		})
	}
}
