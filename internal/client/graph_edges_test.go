// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
)

// graphEdgeGetter is one of the older association and membership getters,
// reduced to the IDs and types it returns.
type graphEdgeGetter struct {
	name       string
	path       string
	targetType string // empty for ".../members", which takes no targets
	get        func(c *Client) ([]string, []string, error)
}

func edgeIDsAndTypes[T any](edges []T, err error, idType func(T) (string, string)) ([]string, []string, error) {
	if err != nil {
		return nil, nil, err
	}
	var ids, typs []string
	for _, e := range edges {
		id, typ := idType(e)
		ids = append(ids, id)
		typs = append(typs, typ)
	}
	return ids, typs, nil
}

var graphEdgeGetters = []graphEdgeGetter{
	{"command associations", "/commands/cmd-1/associations", "system", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetCommandAssociations(context.Background(), "cmd-1", "system")
		return edgeIDsAndTypes(edges, err, func(e CommandAssociation) (string, string) { return e.ID, e.Type })
	}},
	{"policy associations", "/policies/pol-1/associations", "system_group", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetPolicyAssociations(context.Background(), "pol-1", "system_group")
		return edgeIDsAndTypes(edges, err, func(e PolicyAssociation) (string, string) { return e.ID, e.Type })
	}},
	{"policy group associations", "/policygroups/pg-1/associations", "system", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetPolicyGroupAssociations(context.Background(), "pg-1", "system")
		return edgeIDsAndTypes(edges, err, func(e PolicyGroupAssociation) (string, string) { return e.ID, e.Type })
	}},
	{"software app associations", "/softwareapps/app-1/associations", "system_group", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetSoftwareAppAssociations(context.Background(), "app-1", "system_group")
		return edgeIDsAndTypes(edges, err, func(e SoftwareAppAssociation) (string, string) { return e.ID, e.Type })
	}},
	{"application associations", "/applications/sso-1/associations", "user_group", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetApplicationAssociations(context.Background(), "sso-1", "user_group")
		return edgeIDsAndTypes(edges, err, func(e ApplicationAssociation) (string, string) { return e.ID, e.Type })
	}},
	{"policy group members", "/policygroups/pg-1/members", "", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetPolicyGroupMembers(context.Background(), "pg-1")
		return edgeIDsAndTypes(edges, err, func(e PolicyGroupMembership) (string, string) { return e.ID, e.Type })
	}},
	{"system group members", "/systemgroups/sg-1/members", "", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetSystemGroupMembers(context.Background(), "sg-1")
		return edgeIDsAndTypes(edges, err, func(e SystemGroupMembership) (string, string) { return e.ID, e.Type })
	}},
	{"user group members", "/usergroups/ug-1/members", "", func(c *Client) ([]string, []string, error) {
		edges, err := c.GetUserGroupMembers(context.Background(), "ug-1")
		return edgeIDsAndTypes(edges, err, func(e UserGroupMembership) (string, string) { return e.ID, e.Type })
	}},
}

// TestGraphEdgeGetters_ReadWrappedPages serves the shape the JumpCloud v2 API
// documents for these endpoints: an array of GraphConnections, {"attributes":
// ..., "to": {"id", "type"}}, one page at a time. Every getter must ask for
// full pages and read the ID and type inside "to" on every page.
func TestGraphEdgeGetters_ReadWrappedPages(t *testing.T) {
	const total = 205 // two full pages of 100 and a third of 5

	for _, g := range graphEdgeGetters {
		t.Run(g.name, func(t *testing.T) {
			edgeType := g.targetType
			if edgeType == "" {
				edgeType = "member_type"
			}

			var skips []string
			c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != g.path {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				if q.Get("targets") != g.targetType {
					t.Errorf("expected targets=%q, got %q", g.targetType, q.Get("targets"))
				}
				if q.Get("limit") != "100" {
					t.Errorf("expected limit=100, got %q", q.Get("limit"))
				}
				skips = append(skips, q.Get("skip"))

				skip, err := strconv.Atoi(q.Get("skip"))
				if err != nil {
					t.Errorf("bad skip %q", q.Get("skip"))
				}
				page := []map[string]any{}
				for i := skip; i < min(skip+100, total); i++ {
					page = append(page, map[string]any{
						"attributes": nil,
						"to": map[string]any{
							"attributes": nil,
							"id":         fmt.Sprintf("edge-%03d", i),
							"type":       edgeType,
						},
					})
				}
				_ = json.NewEncoder(w).Encode(page)
			}))

			ids, typs, err := g.get(c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(ids) != total {
				t.Fatalf("expected %d edges across three pages, got %d", total, len(ids))
			}
			for i, id := range ids {
				if want := fmt.Sprintf("edge-%03d", i); id != want || typs[i] != edgeType {
					t.Fatalf("edge %d: expected %s/%s, got %s/%s", i, edgeType, want, typs[i], id)
				}
			}
			if fmt.Sprint(skips) != "[0 100 200]" {
				t.Errorf("expected skips [0 100 200], got %v", skips)
			}
		})
	}
}

// TestGraphEdgeGetters_StopAfterShortPage checks that a getter makes one
// request when the first page is not full, and reads an empty list.
func TestGraphEdgeGetters_StopAfterShortPage(t *testing.T) {
	for _, g := range graphEdgeGetters {
		t.Run(g.name, func(t *testing.T) {
			requests := 0
			c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests++
				_, _ = w.Write([]byte("[]"))
			}))

			ids, _, err := g.get(c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(ids) != 0 || requests != 1 {
				t.Errorf("expected no edges from one request, got %d edges from %d requests", len(ids), requests)
			}
		})
	}
}

// TestGraphEdgeGetters_EscapeParentID checks that the parent ID is escaped
// into the path rather than able to change it.
func TestGraphEdgeGetters_EscapeParentID(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/usergroups/ug%2F1%3Fx/members" {
			t.Errorf("expected the group ID to be escaped, got %s", r.URL.EscapedPath())
		}
		_, _ = w.Write([]byte("[]"))
	}))
	if _, err := c.GetUserGroupMembers(context.Background(), "ug/1?x"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
