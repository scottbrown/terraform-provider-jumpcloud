// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestGetApplicationDetails(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/applications/app123" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"_id": "app123", "id": "app123", "name": "saml2", "displayLabel": "Finance",
			"description": "Finance portal", "beta": true, "learnMore": "https://docs.example.com", "color": null, "active": true,
			"config": {
				"acsUrl": {"label": "ACS URL", "position": 1, "readOnly": false, "required": true, "tooltip": {"template": "t"}, "type": "text", "value": "https://finance.example.com/acs", "visible": true},
				"idpPrivateKey": {"label": "IdP Private Key", "type": "file", "value": "", "visible": true},
				"includeGroups": {"type": "boolean", "value": false},
				"constantAttributes": {"type": "array", "value": [{"name": "role", "value": "admin"}]},
				"authClaimConfiguration": {"type": "authClaim", "visible": false, "authnContextMode": {"type": "string"}}
			}
		}`))
	}))

	got, err := c.GetApplicationDetails(context.Background(), "app123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &ApplicationDetails{
		Description: "Finance portal", Beta: true, LearnMore: "https://docs.example.com", Color: "",
		Config: map[string]any{
			"acsUrl":             "https://finance.example.com/acs",
			"idpPrivateKey":      "",
			"includeGroups":      false,
			"constantAttributes": []any{map[string]any{"name": "role", "value": "admin"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}
