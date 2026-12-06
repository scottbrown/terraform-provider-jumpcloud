// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

// Package fakejc provides an in-memory fake of the JumpCloud API for tests.
//
// The fake stores whatever JSON the client sends, assigns IDs on create, and
// returns items in the envelope each JumpCloud endpoint uses. Association and
// membership endpoints (".../associations" and ".../members") keep a list of
// {id, type} edges per parent.
package fakejc

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

// Item is a stored API object.
type Item = map[string]any

// Edge is an association or membership entry.
type Edge struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type collection struct {
	path       string
	idField    string
	decodeItem func(body Item) Item
	encodeItem func(item Item) any
	encodeList func(items []Item) any
}

type failure struct {
	method string
	prefix string
	status int
}

// Server is a fake JumpCloud API.
type Server struct {
	srv *httptest.Server

	mu          sync.Mutex
	collections []*collection
	items       map[string]map[string]Item
	order       map[string][]string
	edges       map[string][]Edge
	singletons  map[string]Item
	failures    []failure
	nextID      int
}

// New starts a fake JumpCloud API that is shut down when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{
		items:      map[string]map[string]Item{},
		order:      map[string][]string{},
		edges:      map[string][]Edge{},
		singletons: map[string]Item{"/approvalflowsettings": nil},
	}
	s.registerJumpCloudCollections()
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the base URL of the fake API.
func (s *Server) URL() string {
	return s.srv.URL
}

// Client returns an API client pointed at the fake.
func (s *Server) Client() *client.Client {
	return client.New("test-api-key", "test-org-id", s.srv.URL)
}

// Seed stores item in the collection at path and returns its ID.
func (s *Server) Seed(path string, item Item) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store(path, item)
}

// Get returns a copy of the stored item, or nil if it does not exist.
func (s *Server) Get(path, id string) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[path][id]
	if !ok {
		return nil
	}
	return copyItem(item)
}

// Remove deletes a stored item, simulating out-of-band deletion.
func (s *Server) Remove(path, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.delete(path, id)
}

// Edges returns the association or membership edges stored at path.
func (s *Server) Edges(path string) []Edge {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Edge(nil), s.edges[path]...)
}

// SetSingleton stores the object served at a singleton path such as
// /approvalflowsettings. A nil item makes GET return 404.
func (s *Server) SetSingleton(path string, item Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.singletons[path] = item
}

// Fail makes every request whose method matches and whose path starts with
// prefix return status. An empty method matches all methods.
func (s *Server) Fail(method, prefix string, status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures = append(s.failures, failure{method: method, prefix: prefix, status: status})
}

func (s *Server) registerJumpCloudCollections() {
	plain := []string{
		"/approvalflows",
		"/authn/policies",
		"/iplists",
		"/policies",
		"/policygroups",
		"/policytemplates",
		"/roles",
		"/softwareapps",
		"/systemgroups",
		"/usergroups",
	}
	for _, p := range plain {
		s.collections = append(s.collections, &collection{path: p})
	}

	s.collections = append(s.collections,
		&collection{
			path:       "/applications",
			encodeList: func(items []Item) any { return Item{"totalCount": len(items), "results": items} },
		},
		&collection{
			path:       "/commands",
			encodeList: func(items []Item) any { return Item{"totalCount": len(items), "results": items} },
		},
		&collection{
			path:       "/notifications/channels",
			idField:    "objectId",
			decodeItem: unwrap("channel"),
			encodeItem: func(item Item) any { return Item{"channel": item} },
			encodeList: func(items []Item) any { return Item{"channels": items} },
		},
		wrapped("/reports/scheduled", "scheduledReport", "scheduledReports"),
		&collection{
			// Create and update send {"groupIds": [...], "policy": {...}}.
			// Responses are {"objectId": ..., "policy": {...}, "groups": [...]}.
			path: "/passwordpolicies",
			decodeItem: func(body Item) Item {
				item, ok := body["policy"].(Item)
				if !ok {
					item = Item{}
				}
				var groups []any
				if ids, ok := body["groupIds"].([]any); ok {
					for _, id := range ids {
						groups = append(groups, Item{"groupId": id})
					}
				}
				if groups != nil {
					item["groups"] = groups
				}
				// Precedence changes only through /passwordpolicies/precedence/set,
				// so tests exercise that endpoint.
				delete(item, "precedence")
				return item
			},
			encodeItem: func(item Item) any {
				policy := copyItem(item)
				delete(policy, "groups")
				resp := Item{"objectId": item["id"], "policy": policy}
				if groups, ok := item["groups"]; ok {
					resp["groups"] = groups
				}
				return resp
			},
			encodeList: func(items []Item) any {
				results := make([]Item, len(items))
				for i, item := range items {
					r := copyItem(item)
					delete(r, "groups")
					r["objectId"] = item["id"]
					results[i] = r
				}
				return Item{"results": results}
			},
		},
	)

	sort.Slice(s.collections, func(i, j int) bool {
		return len(s.collections[i].path) > len(s.collections[j].path)
	})
}

func wrapped(path, itemKey, listKey string) *collection {
	return &collection{
		path:       path,
		decodeItem: unwrap(itemKey),
		encodeItem: func(item Item) any { return Item{itemKey: item} },
		encodeList: func(items []Item) any { return Item{listKey: items} },
	}
}

func unwrap(key string) func(Item) Item {
	return func(body Item) Item {
		if inner, ok := body[key].(Item); ok {
			return inner
		}
		return body
	}
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := r.URL.Path
	for _, f := range s.failures {
		if (f.method == "" || f.method == r.Method) && strings.HasPrefix(path, f.prefix) {
			writeError(w, f.status)
			return
		}
	}

	if path == "/passwordpolicies/precedence/set" && r.Method == http.MethodPut {
		s.setPasswordPolicyPrecedence(w, r)
		return
	}

	body, err := decodeBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest)
		return
	}

	if item, ok := s.singletons[path]; ok {
		s.serveSingleton(w, r, path, item, body)
		return
	}

	if rest, ok := strings.CutSuffix(path, "/logo"); ok && r.Method == http.MethodDelete {
		s.deleteField(w, rest, "logo")
		return
	}

	if strings.HasSuffix(path, "/associations") || strings.HasSuffix(path, "/members") {
		s.serveEdges(w, r, path, body)
		return
	}

	for _, c := range s.collections {
		if path == c.path {
			s.serveCollection(w, r, c, body)
			return
		}
		rest, ok := strings.CutPrefix(path, c.path+"/")
		if ok && rest != "" && !strings.Contains(rest, "/") {
			s.serveItem(w, r, c, rest, body)
			return
		}
	}

	writeError(w, http.StatusNotFound)
}

// setPasswordPolicyPrecedence handles PUT /passwordpolicies/precedence/set,
// whose body is an array of {"objectId", "precedence"}.
func (s *Server) setPasswordPolicyPrecedence(w http.ResponseWriter, r *http.Request) {
	var entries []struct {
		ObjectID   string `json:"objectId"`
		Precedence int    `json:"precedence"`
	}
	if err := json.NewDecoder(r.Body).Decode(&entries); err != nil {
		writeError(w, http.StatusBadRequest)
		return
	}
	for _, e := range entries {
		item, ok := s.items["/passwordpolicies"][e.ObjectID]
		if !ok {
			writeError(w, http.StatusNotFound)
			return
		}
		item["precedence"] = float64(e.Precedence)
	}
	writeJSON(w, http.StatusOK, Item{})
}

// deleteField removes field from the item at itemPath, for sub-resource
// DELETE endpoints such as /applications/{id}/logo.
func (s *Server) deleteField(w http.ResponseWriter, itemPath, field string) {
	for _, c := range s.collections {
		id, ok := strings.CutPrefix(itemPath, c.path+"/")
		if !ok {
			continue
		}
		item, ok := s.items[c.path][id]
		if !ok {
			break
		}
		delete(item, field)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeError(w, http.StatusNotFound)
}

func (s *Server) serveSingleton(w http.ResponseWriter, r *http.Request, path string, item Item, body Item) {
	switch r.Method {
	case http.MethodGet:
		if item == nil {
			writeError(w, http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		if str(body["id"]) == "" {
			body["id"] = strings.TrimPrefix(path, "/")
		}
		s.singletons[path] = body
		writeJSON(w, http.StatusOK, body)
	default:
		writeError(w, http.StatusMethodNotAllowed)
	}
}

func (s *Server) serveEdges(w http.ResponseWriter, r *http.Request, path string, body Item) {
	switch r.Method {
	case http.MethodGet:
		target := r.URL.Query().Get("targets")
		result := []Edge{}
		for _, e := range s.edges[path] {
			if target == "" || e.Type == target {
				result = append(result, e)
			}
		}
		writeJSON(w, http.StatusOK, result)
	case http.MethodPost:
		edge := Edge{ID: str(body["id"]), Type: str(body["type"])}
		switch body["op"] {
		case "add":
			s.edges[path] = append(s.edges[path], edge)
		case "remove":
			kept := s.edges[path][:0]
			for _, e := range s.edges[path] {
				if e.ID != edge.ID {
					kept = append(kept, e)
				}
			}
			s.edges[path] = kept
		default:
			writeError(w, http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed)
	}
}

func (s *Server) serveCollection(w http.ResponseWriter, r *http.Request, c *collection, body Item) {
	switch r.Method {
	case http.MethodGet:
		ids := s.order[c.path]
		skip, _ := strconv.Atoi(r.URL.Query().Get("skip"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if skip > len(ids) {
			skip = len(ids)
		}
		ids = ids[skip:]
		if limit > 0 && limit < len(ids) {
			ids = ids[:limit]
		}
		items := make([]Item, 0, len(ids))
		for _, id := range ids {
			items = append(items, s.items[c.path][id])
		}
		if c.encodeList != nil {
			writeJSON(w, http.StatusOK, c.encodeList(items))
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		if c.decodeItem != nil {
			body = c.decodeItem(body)
		}
		id := s.storeAs(c.path, c.idFieldName(), body)
		writeJSON(w, http.StatusCreated, c.encode(s.items[c.path][id]))
	default:
		writeError(w, http.StatusMethodNotAllowed)
	}
}

func (s *Server) serveItem(w http.ResponseWriter, r *http.Request, c *collection, id string, body Item) {
	item, ok := s.items[c.path][id]
	if !ok {
		writeError(w, http.StatusNotFound)
		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, c.encode(item))
	case http.MethodPut, http.MethodPatch:
		if c.decodeItem != nil {
			body = c.decodeItem(body)
		}
		if r.Method == http.MethodPut {
			item = Item{}
		}
		for k, v := range body {
			item[k] = v
		}
		item[c.idFieldName()] = id
		s.items[c.path][id] = item
		writeJSON(w, http.StatusOK, c.encode(item))
	case http.MethodDelete:
		s.delete(c.path, id)
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed)
	}
}

func (c *collection) idFieldName() string {
	if c.idField == "" {
		return "id"
	}
	return c.idField
}

func (c *collection) encode(item Item) any {
	if c.encodeItem != nil {
		return c.encodeItem(item)
	}
	return item
}

func (s *Server) store(path string, item Item) string {
	idField := "id"
	for _, c := range s.collections {
		if c.path == path {
			idField = c.idFieldName()
		}
	}
	return s.storeAs(path, idField, item)
}

func (s *Server) storeAs(path, idField string, item Item) string {
	item = copyItem(item)
	id, _ := item[idField].(string)
	if id == "" {
		s.nextID++
		id = fmt.Sprintf("id-%d", s.nextID)
		item[idField] = id
	}
	if s.items[path] == nil {
		s.items[path] = map[string]Item{}
	}
	if _, exists := s.items[path][id]; !exists {
		s.order[path] = append(s.order[path], id)
	}
	s.items[path][id] = item
	return id
}

func (s *Server) delete(path, id string) {
	delete(s.items[path], id)
	kept := s.order[path][:0]
	for _, existing := range s.order[path] {
		if existing != id {
			kept = append(kept, existing)
		}
	}
	s.order[path] = kept
}

func decodeBody(r *http.Request) (Item, error) {
	b, err := io.ReadAll(r.Body)
	if err != nil || len(b) == 0 {
		return Item{}, err
	}
	var body Item
	if err := json.Unmarshal(b, &body); err != nil {
		return nil, err
	}
	return body, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int) {
	writeJSON(w, status, Item{"message": http.StatusText(status)})
}

func copyItem(item Item) Item {
	out := make(Item, len(item))
	for k, v := range item {
		out[k] = v
	}
	return out
}

func str(v any) string {
	s, _ := v.(string)
	return s
}
