// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

type sentHeaders struct {
	apiKey string
	orgID  string
}

// headerRecorder is a JumpCloud stand-in that records the credentials the
// client sends.
func headerRecorder(t *testing.T) (*httptest.Server, *sentHeaders) {
	t.Helper()
	got := &sentHeaders{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.apiKey = r.Header.Get("x-api-key")
		got.orgID = r.Header.Get("x-org-id")
		_, _ = w.Write([]byte(`{"id":"g","name":"g"}`))
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func configure(t *testing.T, config map[string]*string) (*client.Client, diag.Diagnostics) {
	t.Helper()
	ctx := context.Background()
	p := New("test")()

	var schemaResp provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schemaResp)

	attrs := map[string]tftypes.Value{}
	attrTypes := map[string]tftypes.Type{}
	for _, name := range []string{"api_key", "org_id", "base_url"} {
		attrTypes[name] = tftypes.String
		var v any
		if config[name] != nil {
			v = *config[name]
		}
		attrs[name] = tftypes.NewValue(tftypes.String, v)
	}
	raw := tftypes.NewValue(tftypes.Object{AttributeTypes: attrTypes}, attrs)

	var resp provider.ConfigureResponse
	p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw}}, &resp)
	if resp.Diagnostics.HasError() {
		return nil, resp.Diagnostics
	}

	c, ok := resp.ResourceData.(*client.Client)
	if !ok {
		t.Fatalf("expected ResourceData to be *client.Client, got %T", resp.ResourceData)
	}
	if resp.DataSourceData != resp.ResourceData {
		t.Error("expected data sources and resources to share the client")
	}
	return c, resp.Diagnostics
}

func ptr(s string) *string { return &s }

func TestProvider_Configure_FromConfig(t *testing.T) {
	t.Setenv("JUMPCLOUD_API_KEY", "env-key")
	t.Setenv("JUMPCLOUD_ORG_ID", "env-org")
	srv, sent := headerRecorder(t)

	c, diags := configure(t, map[string]*string{
		"api_key":  ptr("config-key"),
		"org_id":   ptr("config-org"),
		"base_url": ptr(srv.URL),
	})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if _, err := c.GetUserGroup(context.Background(), "g"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sent.apiKey != "config-key" || sent.orgID != "config-org" {
		t.Errorf("expected explicit config to win over the environment, sent %+v", sent)
	}
}

func TestProvider_Configure_FromEnvironment(t *testing.T) {
	srv, sent := headerRecorder(t)
	t.Setenv("JUMPCLOUD_API_KEY", "env-key")
	t.Setenv("JUMPCLOUD_ORG_ID", "env-org")
	t.Setenv("JUMPCLOUD_BASE_URL", srv.URL)

	c, diags := configure(t, map[string]*string{})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if _, err := c.GetUserGroup(context.Background(), "g"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sent.apiKey != "env-key" || sent.orgID != "env-org" {
		t.Errorf("expected credentials from the environment, sent %+v", sent)
	}
}

func TestProvider_Configure_MissingAPIKey(t *testing.T) {
	t.Setenv("JUMPCLOUD_API_KEY", "")

	_, diags := configure(t, map[string]*string{})
	if !diags.HasError() {
		t.Fatal("expected an error when no API key is configured")
	}
}
