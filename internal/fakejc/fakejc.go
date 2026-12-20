// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

// Package fakejc provides an in-memory fake of the JumpCloud API for tests.
//
// The fake stores whatever JSON the client sends, assigns IDs on create, and
// returns items in the envelope each JumpCloud endpoint uses. Association and
// membership endpoints (".../associations" and ".../members") keep a list of
// {id, type} edges per parent and list them as GraphConnections, {"attributes":
// {...}, "to": {"id", "type"}}, 10 to a page unless a limit is sent, as
// JumpCloud does.
package fakejc

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

// defaultEdgePageSize is the number of edges an ".../associations" or
// ".../members" GET returns when it is sent no limit, as in JumpCloud.
const defaultEdgePageSize = 10

type collection struct {
	path       string
	idField    string
	decodeItem func(body Item) Item
	encodeItem func(item Item) any
	encodeList func(items []Item) any
	// mergeOnPut makes PUT update only the fields it is sent, as the v1
	// systemusers endpoint does, instead of replacing the item.
	mergeOnPut bool
	// onCreate, when set, fills in fields the API assigns on create.
	onCreate func(item Item, nextID int)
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

// AddEdge stores an association or membership edge at path, simulating one
// made outside Terraform.
func (s *Server) AddEdge(path string, edge Edge) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.edges[path] = append(s.edges[path], edge)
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
		"/applications",
		"/approvalflows",
		"/authn/policies",
		"/iplists",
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
			path:       "/policies",
			encodeItem: func(item Item) any { return encodePolicy(item) },
		},
		&collection{
			path:       "/commands",
			encodeList: func(items []Item) any { return Item{"totalCount": len(items), "results": items} },
		},
		&collection{
			path:       "/automation-variables",
			encodeItem: func(item Item) any { return encodeAutomationVariable(item) },
			encodeList: func(items []Item) any {
				results := make([]Item, 0, len(items))
				for _, item := range items {
					results = append(results, encodeAutomationVariable(item))
				}
				return Item{"totalCount": len(items), "results": results}
			},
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
			path:       "/systemusers",
			idField:    "_id",
			mergeOnPut: true,
			onCreate:   systemUserDefaults,
			encodeItem: func(item Item) any { return encodeSystemUser(item) },
			encodeList: func(items []Item) any { return systemUserList(items) },
		},
		&collection{
			path:       "/passwordpolicies",
			encodeItem: func(item Item) any { return Item{"objectId": item["id"], "policy": item} },
			encodeList: func(items []Item) any {
				results := make([]Item, len(items))
				for i, item := range items {
					r := copyItem(item)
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

// systemUserDefaults fills in the fields JumpCloud assigns to a new user.
func systemUserDefaults(item Item, n int) {
	if _, ok := item["unix_uid"]; !ok {
		item["unix_uid"] = 5000 + n
	}
	if _, ok := item["unix_guid"]; !ok {
		item["unix_guid"] = 5000 + n
	}
	for _, field := range []string{"sudo", "passwordless_sudo", "enable_managed_uid", "ldap_binding_user", "samba_service_user",
		"password_never_expires", "enable_user_portal_multifactor", "disableDeviceMaxLoginAttempts"} {
		if _, ok := item[field]; !ok {
			item[field] = false
		}
	}
	if _, ok := item["allow_public_key"]; !ok {
		item["allow_public_key"] = true
	}
	if _, ok := item["state"]; !ok {
		item["state"] = "ACTIVATED"
	}
	item["activated"] = item["state"] == "ACTIVATED"
	item["suspended"] = item["state"] == "SUSPENDED"
}

// encodeSystemUser returns the user as the API does: without the password,
// which the stored item (and so Get) keeps.
func encodeSystemUser(item Item) Item {
	out := copyItem(item)
	delete(out, "password")
	return out
}

func systemUserList(items []Item) Item {
	results := make([]Item, 0, len(items))
	for _, item := range items {
		results = append(results, encodeSystemUser(item))
	}
	return Item{"totalCount": len(items), "results": results}
}

// serveSystemUserSearch serves POST /search/systemusers. It supports a
// "filter" that is a list of field/value objects, all of which must match
// exactly, and a "searchFilter" whose searchTerm must be part of one of its
// fields, ignoring case.
func (s *Server) serveSystemUserSearch(w http.ResponseWriter, r *http.Request, body Item) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed)
		return
	}
	filters, _ := body["filter"].([]any)
	var matches []Item
	for _, id := range s.order["/systemusers"] {
		item := s.items["/systemusers"][id]
		ok := true
		for _, f := range filters {
			conds, _ := f.(Item)
			for k, v := range conds {
				if item[k] != v {
					ok = false
				}
			}
		}
		if ok && !matchesSearchFilter(item, body["searchFilter"]) {
			ok = false
		}
		if ok {
			matches = append(matches, item)
		}
	}
	writeJSON(w, http.StatusOK, systemUserList(matches))
}

func matchesSearchFilter(item Item, v any) bool {
	sf, ok := v.(Item)
	if !ok {
		return true
	}
	term := strings.ToLower(str(sf["searchTerm"]))
	fields, _ := sf["fields"].([]any)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(str(item[str(f)])), term) {
			return true
		}
	}
	return false
}

// encodeAutomationVariable returns the variable as the API does: the value
// of a secret entry is replaced with a mask, and hydratedData is added. The
// stored item, which Get returns, keeps the real value.
func encodeAutomationVariable(item Item) Item {
	// A deep copy, so that masking does not reach the stored item.
	out := Item{}
	if b, err := json.Marshal(item); err != nil || json.Unmarshal(b, &out) != nil {
		return item
	}
	payload, _ := out["configPayload"].(Item)
	entries, _ := payload["entries"].([]any)
	hydrated := Item{}
	for _, e := range entries {
		entry, ok := e.(Item)
		if !ok {
			continue
		}
		if entry["isSecret"] == true {
			entry["value"] = "***"
			hydrated[str(entry["key"])] = Item{}
		} else {
			hydrated[str(entry["key"])] = entry["value"]
		}
	}
	out["hydratedData"] = hydrated
	return out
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

	body, err := decodeBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest)
		return
	}

	if item, ok := s.singletons[path]; ok {
		s.serveSingleton(w, r, path, item, body)
		return
	}

	if path == "/search/systemusers" {
		s.serveSystemUserSearch(w, r, body)
		return
	}

	if strings.HasPrefix(path, "/automation-variables/") && strings.HasSuffix(path, "/associations") {
		s.serveVariableAssociations(w, r, path, body)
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
		page, ok := edgePage(result, r.URL.Query())
		if !ok {
			writeError(w, http.StatusBadRequest)
			return
		}
		connections := make([]Item, 0, len(page))
		for _, e := range page {
			connections = append(connections, Item{
				"attributes": e.Attributes,
				"to":         Item{"id": e.ID, "type": e.Type},
			})
		}
		writeJSON(w, http.StatusOK, connections)
	case http.MethodPost:
		edge := Edge{ID: str(body["id"]), Type: str(body["type"])}
		if attrs, ok := body["attributes"].(map[string]any); ok {
			edge.Attributes = attrs
		}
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

// edgePage returns the edges that the limit and skip parameters select. As in
// JumpCloud, limit defaults to 10 and may not exceed 100.
func edgePage(edges []Edge, q url.Values) ([]Edge, bool) {
	limit, skip := defaultEdgePageSize, 0
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 100 {
			return nil, false
		}
		limit = n
	}
	if v := q.Get("skip"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, false
		}
		skip = n
	}
	if skip >= len(edges) {
		return []Edge{}, true
	}
	return edges[skip:min(skip+limit, len(edges))], true
}

// serveVariableAssociations serves the associations of an automation
// variable, which use their own request and response shapes.
func (s *Server) serveVariableAssociations(w http.ResponseWriter, r *http.Request, path string, body Item) {
	switch r.Method {
	case http.MethodGet:
		associations := []Item{}
		for _, e := range s.edges[path] {
			associations = append(associations, Item{"targetId": e.ID, "targetType": e.Type})
		}
		writeJSON(w, http.StatusOK, Item{"associations": associations, "totalCount": len(associations)})
	case http.MethodPost:
		operations, _ := body["operations"].([]any)
		if len(operations) == 0 {
			writeError(w, http.StatusBadRequest)
			return
		}
		for _, o := range operations {
			op, _ := o.(Item)
			edge := Edge{ID: str(op["id"]), Type: str(op["type"])}
			if edge.ID == "" {
				writeError(w, http.StatusBadRequest)
				return
			}
			switch op["op"] {
			case "VARIABLE_ASSOCIATION_OPERATION_ADD":
				s.edges[path] = append(s.edges[path], edge)
			case "VARIABLE_ASSOCIATION_OPERATION_REMOVE":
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
		}
		writeJSON(w, http.StatusOK, Item{})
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
		if c.onCreate != nil {
			c.onCreate(body, s.nextID+1)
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
		if r.Method == http.MethodPut && !c.mergeOnPut {
			item = Item{}
		} else {
			item = copyItem(item)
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
