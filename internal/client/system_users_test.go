// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetSystemUser(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/systemusers/u1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"_id":"u1","username":"jdoe","email":"jdoe@example.com","department":"IT",
			"sudo":true,"unix_uid":5001,"state":"ACTIVATED","activated":true,
			"attributes":[{"name":"team","value":"sec"}],"phoneNumbers":[{"type":"work","number":"555-0100"}]}`)
	}))

	user, err := c.GetSystemUser(context.Background(), "u1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != "u1" {
		t.Errorf("expected ID from _id, got %q", user.ID)
	}
	if user.Department == nil || *user.Department != "IT" {
		t.Errorf("expected department IT, got %v", user.Department)
	}
	if user.Firstname != nil {
		t.Errorf("expected absent firstname to stay nil, got %q", *user.Firstname)
	}
	if user.Sudo == nil || !*user.Sudo || user.UnixUID == nil || *user.UnixUID != 5001 {
		t.Errorf("unexpected sudo or unix_uid: %v %v", user.Sudo, user.UnixUID)
	}
	if !user.Activated || user.State != "ACTIVATED" {
		t.Errorf("unexpected activated or state: %v %q", user.Activated, user.State)
	}
	if user.Attributes == nil || len(*user.Attributes) != 1 || (*user.Attributes)[0].Value != "sec" {
		t.Errorf("unexpected attributes: %v", user.Attributes)
	}
	if user.PhoneNumbers == nil || (*user.PhoneNumbers)[0].Number != "555-0100" {
		t.Errorf("unexpected phone numbers: %v", user.PhoneNumbers)
	}
}

func TestSystemUser_UnmarshalAcceptsID(t *testing.T) {
	var user SystemUser
	if err := json.Unmarshal([]byte(`{"id":"u2","username":"a"}`), &user); err != nil {
		t.Fatal(err)
	}
	if user.ID != "u2" {
		t.Errorf("expected ID from id, got %q", user.ID)
	}
}

func TestCreateSystemUser_SendsOnlySetFields(t *testing.T) {
	var raw map[string]any
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/systemusers" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&raw)
		_, _ = io.WriteString(w, `{"_id":"new-user","username":"jdoe","email":"jdoe@example.com"}`)
	}))

	empty := ""
	sudo := false
	attrs := []SystemUserAttribute{}
	user, err := c.CreateSystemUser(context.Background(), &SystemUser{
		ID:         "ignored",
		Username:   "jdoe",
		Email:      "jdoe@example.com",
		Department: &empty,
		Sudo:       &sudo,
		Password:   "s3cret",
		Attributes: &attrs,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != "new-user" {
		t.Errorf("expected id 'new-user', got %q", user.ID)
	}

	for _, field := range []string{"id", "_id", "firstname", "allow_public_key", "unix_uid", "state", "addresses", "activated", "suspended", "account_locked"} {
		if _, ok := raw[field]; ok {
			t.Errorf("expected %q to be left out of the request, got %v", field, raw[field])
		}
	}
	if raw["department"] != "" {
		t.Errorf("expected an empty department to be sent, got %v", raw["department"])
	}
	if raw["sudo"] != false {
		t.Errorf("expected sudo false to be sent, got %v", raw["sudo"])
	}
	if raw["password"] != "s3cret" {
		t.Errorf("expected the password to be sent, got %v", raw["password"])
	}
	if a, ok := raw["attributes"].([]any); !ok || len(a) != 0 {
		t.Errorf("expected an empty attributes list to be sent, got %v", raw["attributes"])
	}
}

func TestUpdateAndDeleteSystemUser(t *testing.T) {
	var methods []string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/systemusers/u1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		methods = append(methods, r.Method)
		if r.Method == "DELETE" {
			w.WriteHeader(http.StatusOK)
			return
		}
		_, _ = io.WriteString(w, `{"_id":"u1","username":"jdoe","email":"jdoe@example.com"}`)
	}))

	if _, err := c.UpdateSystemUser(context.Background(), "u1", &SystemUser{Username: "jdoe", Email: "jdoe@example.com"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := c.DeleteSystemUser(context.Background(), "u1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if strings.Join(methods, ",") != "PUT,DELETE" {
		t.Errorf("unexpected methods: %v", methods)
	}
}

func TestGetSystemUserByUsername(t *testing.T) {
	var body map[string]any
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/search/systemusers" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"totalCount":2,"results":[
			{"_id":"u1","username":"jdoe-admin","email":"a@example.com"},
			{"_id":"u2","username":"JDoe","email":"b@example.com"}]}`)
	}))

	user, err := c.GetSystemUserByUsername(context.Background(), "jdoe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != "u2" {
		t.Errorf("expected the case-insensitive exact match u2, got %q", user.ID)
	}
	sf, _ := body["searchFilter"].(map[string]any)
	fields, _ := sf["fields"].([]any)
	if sf["searchTerm"] != "jdoe" || len(fields) != 1 || fields[0] != "username" {
		t.Errorf("expected a username search filter, got %v", body["searchFilter"])
	}
}

func TestGetSystemUserByEmail_Errors(t *testing.T) {
	results := `[]`
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"results":`+results+`}`)
	}))

	if _, err := c.GetSystemUserByEmail(context.Background(), "x@example.com"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected a not found error, got %v", err)
	}

	results = `[{"_id":"u1","email":"x@example.com"},{"_id":"u2","email":"X@example.com"}]`
	if _, err := c.GetSystemUserByEmail(context.Background(), "x@example.com"); err == nil || !strings.Contains(err.Error(), "found 2 users") {
		t.Errorf("expected an error for two matches, got %v", err)
	}
}

func TestSearchSystemUsers_Paginates(t *testing.T) {
	var skips []float64
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		skip, _ := body["skip"].(float64)
		skips = append(skips, skip)
		n := 100
		if skip > 0 {
			n = 1
		}
		results := make([]map[string]string, n)
		for i := range results {
			results[i] = map[string]string{"_id": "u", "username": "u"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	}))

	users, err := c.SearchSystemUsers(context.Background(), map[string]any{"filter": []any{map[string]string{"department": "IT"}}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 101 || len(skips) != 2 || skips[1] != 100 {
		t.Errorf("expected 101 users over two pages, got %d users and skips %v", len(users), skips)
	}
}
