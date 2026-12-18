// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package fakejc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func do(t *testing.T, s *Server, method, path string, body any) (int, any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	if raw, ok := body.(string); ok {
		reader = bytes.NewBufferString(raw)
	}
	req, err := http.NewRequest(method, s.URL()+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// item returns v as an Item, or an empty Item if it is something else.
func item(v any) Item {
	i, _ := v.(Item)
	return i
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

func TestCollectionCRUD(t *testing.T) {
	s := New(t)

	status, created := do(t, s, http.MethodPost, "/usergroups", Item{"name": "a", "description": "d"})
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d", status)
	}
	id, _ := item(created)["id"].(string)
	if id == "" {
		t.Fatal("expected an assigned id")
	}

	if status, _ := do(t, s, http.MethodGet, "/usergroups/"+id, nil); status != http.StatusOK {
		t.Errorf("expected 200 on get, got %d", status)
	}

	do(t, s, http.MethodPatch, "/usergroups/"+id, Item{"name": "b"})
	if got := s.Get("/usergroups", id); got["name"] != "b" || got["description"] != "d" {
		t.Errorf("expected PATCH to merge, got %v", got)
	}

	do(t, s, http.MethodPut, "/usergroups/"+id, Item{"name": "c"})
	if got := s.Get("/usergroups", id); got["name"] != "c" || got["description"] != nil || got["id"] != id {
		t.Errorf("expected PUT to replace while keeping the id, got %v", got)
	}

	if status, _ := do(t, s, http.MethodDelete, "/usergroups/"+id, nil); status != http.StatusNoContent {
		t.Errorf("expected 204 on delete, got %d", status)
	}
	if s.Get("/usergroups", id) != nil {
		t.Error("expected the item to be gone after delete")
	}
	if status, _ := do(t, s, http.MethodGet, "/usergroups/"+id, nil); status != http.StatusNotFound {
		t.Errorf("expected 404 after delete, got %d", status)
	}
}

func TestListPagination(t *testing.T) {
	s := New(t)
	for _, name := range []string{"a", "b", "c"} {
		s.Seed("/systemgroups", Item{"name": name})
	}

	_, page := do(t, s, http.MethodGet, "/systemgroups?limit=2&skip=1", nil)
	items := list(page)
	if len(items) != 2 || item(items[0])["name"] != "b" {
		t.Errorf("unexpected page: %v", page)
	}

	_, page = do(t, s, http.MethodGet, "/systemgroups?skip=10", nil)
	if len(list(page)) != 0 {
		t.Errorf("expected an empty page past the end, got %v", page)
	}
}

func TestEnvelopes(t *testing.T) {
	s := New(t)

	_, created := do(t, s, http.MethodPost, "/notifications/channels", Item{"channel": Item{"name": "n"}})
	channel := item(item(created)["channel"])
	if channel["objectId"] == nil || channel["name"] != "n" {
		t.Errorf("expected a wrapped channel with an objectId, got %v", created)
	}
	_, listResp := do(t, s, http.MethodGet, "/notifications/channels", nil)
	if _, ok := item(listResp)["channels"]; !ok {
		t.Errorf("expected a channels envelope, got %v", listResp)
	}

	id := s.Seed("/passwordpolicies", Item{"name": "p"})
	_, got := do(t, s, http.MethodGet, "/passwordpolicies/"+id, nil)
	if item(got)["objectId"] != id {
		t.Errorf("expected objectId in password policy response, got %v", got)
	}
	_, listResp = do(t, s, http.MethodGet, "/passwordpolicies", nil)
	results := list(item(listResp)["results"])
	if len(results) != 1 || item(results[0])["objectId"] != id {
		t.Errorf("expected results with objectId, got %v", listResp)
	}

	s.Seed("/commands", Item{"name": "c"})
	_, listResp = do(t, s, http.MethodGet, "/commands", nil)
	if item(listResp)["totalCount"] != float64(1) {
		t.Errorf("expected totalCount 1, got %v", listResp)
	}

	_, created = do(t, s, http.MethodPost, "/reports/scheduled", Item{"scheduledReport": Item{"displayName": "r"}})
	if _, ok := item(created)["scheduledReport"]; !ok {
		t.Errorf("expected a scheduledReport envelope, got %v", created)
	}
}

func TestEdges(t *testing.T) {
	s := New(t)
	path := "/policies/p1/associations"

	do(t, s, http.MethodPost, path, Item{"op": "add", "type": "system", "id": "s1"})
	do(t, s, http.MethodPost, path, Item{"op": "add", "type": "system_group", "id": "g1"})

	_, got := do(t, s, http.MethodGet, path+"?targets=system", nil)
	if len(list(got)) != 1 {
		t.Errorf("expected targets to filter edges, got %v", got)
	}
	to := item(item(list(got)[0])["to"])
	if to["id"] != "s1" || to["type"] != "system" {
		t.Errorf("expected a GraphConnection with to {s1, system}, got %v", got)
	}

	do(t, s, http.MethodPost, path, Item{"op": "remove", "type": "system", "id": "s1"})
	if edges := s.Edges(path); len(edges) != 1 || edges[0].ID != "g1" {
		t.Errorf("expected only g1 to remain, got %v", edges)
	}

	if status, _ := do(t, s, http.MethodPost, path, Item{"op": "bogus"}); status != http.StatusBadRequest {
		t.Errorf("expected 400 for an unknown op, got %d", status)
	}
	if status, _ := do(t, s, http.MethodDelete, path, nil); status != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", status)
	}
}

func TestEdgePaging(t *testing.T) {
	s := New(t)
	path := "/usergroups/ug-1/members"
	for i := range 25 {
		s.AddEdge(path, Edge{ID: fmt.Sprintf("u%02d", i), Type: "user"})
	}

	ids := func(v any) []string {
		var out []string
		for _, e := range list(v) {
			out = append(out, fmt.Sprint(item(item(e)["to"])["id"]))
		}
		return out
	}

	_, got := do(t, s, http.MethodGet, path, nil)
	if n := len(list(got)); n != 10 {
		t.Errorf("expected 10 edges without a limit, got %d", n)
	}
	_, got = do(t, s, http.MethodGet, path+"?limit=100&skip=0", nil)
	if n := len(list(got)); n != 25 {
		t.Errorf("expected 25 edges with limit=100, got %d", n)
	}
	_, got = do(t, s, http.MethodGet, path+"?limit=10&skip=20", nil)
	if fmt.Sprint(ids(got)) != "[u20 u21 u22 u23 u24]" {
		t.Errorf("expected the last 5 edges, got %v", ids(got))
	}
	_, got = do(t, s, http.MethodGet, path+"?skip=30", nil)
	if n := len(list(got)); n != 0 {
		t.Errorf("expected no edges past the end, got %d", n)
	}
	if status, _ := do(t, s, http.MethodGet, path+"?limit=101", nil); status != http.StatusBadRequest {
		t.Errorf("expected 400 for a limit over 100, got %d", status)
	}
}

func TestSingleton(t *testing.T) {
	s := New(t)

	if status, _ := do(t, s, http.MethodGet, "/approvalflowsettings", nil); status != http.StatusNotFound {
		t.Errorf("expected 404 before the singleton is set, got %d", status)
	}
	_, got := do(t, s, http.MethodPost, "/approvalflowsettings", Item{"resourceRequest": true})
	if item(got)["id"] == nil {
		t.Errorf("expected an id to be assigned, got %v", got)
	}
	s.SetSingleton("/approvalflowsettings", Item{"id": "x"})
	if _, got := do(t, s, http.MethodGet, "/approvalflowsettings", nil); item(got)["id"] != "x" {
		t.Errorf("expected the seeded singleton, got %v", got)
	}
	if status, _ := do(t, s, http.MethodDelete, "/approvalflowsettings", nil); status != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", status)
	}
}

func TestFailuresAndErrors(t *testing.T) {
	s := New(t)
	id := s.Seed("/roles", Item{"name": "r"})

	s.Fail(http.MethodGet, "/roles", http.StatusTeapot)
	if status, _ := do(t, s, http.MethodGet, "/roles/"+id, nil); status != http.StatusTeapot {
		t.Errorf("expected the injected failure, got %d", status)
	}
	if status, _ := do(t, s, http.MethodDelete, "/roles/"+id, nil); status != http.StatusNoContent {
		t.Errorf("expected failures to match on method, got %d", status)
	}

	if status, _ := do(t, s, http.MethodPost, "/iplists", "{not json"); status != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON, got %d", status)
	}
	if status, _ := do(t, s, http.MethodGet, "/unknown", nil); status != http.StatusNotFound {
		t.Errorf("expected 404 for an unknown path, got %d", status)
	}
	if status, _ := do(t, s, http.MethodDelete, "/iplists", nil); status != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 on a collection, got %d", status)
	}
	itemID := s.Seed("/iplists", Item{"name": "i"})
	if status, _ := do(t, s, http.MethodPost, "/iplists/"+itemID, Item{}); status != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 on an item, got %d", status)
	}

	s.Remove("/iplists", itemID)
	if s.Get("/iplists", itemID) != nil {
		t.Error("expected Remove to delete the item")
	}
}

func TestClientUsesFake(t *testing.T) {
	s := New(t)
	id := s.Seed("/usergroups", Item{"name": "g"})

	group, err := s.Client().GetUserGroup(t.Context(), id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if group.Name != "g" {
		t.Errorf("expected name 'g', got %q", group.Name)
	}
}
