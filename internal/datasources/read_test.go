// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package datasources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

type dataSourceCase struct {
	name       string
	newDS      func() datasource.DataSource
	typeName   string
	collection string
	seed       fakejc.Item
	// nameAttr is the attribute a data source can look objects up by, if any.
	nameAttr string
	// want maps attribute names to the string values expected after a read.
	want map[string]string
}

var dataSourceCases = []dataSourceCase{
	{
		name: "user group", newDS: NewUserGroupDataSource, typeName: "jumpcloud_user_group",
		collection: "/usergroups", nameAttr: "name",
		seed: fakejc.Item{"name": "engineers", "description": "Engineering", "membershipMethod": "DYNAMIC_AUTOMATED",
			"email": "eng@example.com", "memberQuery": fakejc.Item{"queryType": "Filter", "filters": []any{"department:$eq:Engineering"}}},
		want: map[string]string{"name": "engineers", "description": "Engineering", "membership_method": "DYNAMIC_AUTOMATED",
			"email": "eng@example.com", "member_query": `{"queryType":"Filter","filters":["department:$eq:Engineering"]}`},
	},
	{
		name: "user", newDS: NewUserDataSource, typeName: "jumpcloud_user",
		collection: "/systemusers", nameAttr: "username",
		seed: fakejc.Item{"username": "jdoe", "email": "jdoe@example.com", "firstname": "Jane", "department": "IT",
			"state": "ACTIVATED", "created": "2026-12-01T00:00:00Z"},
		want: map[string]string{"username": "jdoe", "email": "jdoe@example.com", "firstname": "Jane", "department": "IT",
			"lastname": "", "state": "ACTIVATED", "created": "2026-12-01T00:00:00Z"},
	},
	{
		name: "system group", newDS: NewSystemGroupDataSource, typeName: "jumpcloud_system_group",
		collection: "/systemgroups", nameAttr: "name",
		seed: fakejc.Item{"name": "servers", "description": "Linux servers", "membershipMethod": "DYNAMIC_AUTOMATED",
			"memberQuery": fakejc.Item{"queryType": "Filter", "filters": []any{"os:$eq:Ubuntu"}}, "email": "ops@example.com"},
		want: map[string]string{"name": "servers", "membership_method": "DYNAMIC_AUTOMATED", "email": "ops@example.com"},
	},
	{
		name: "policy group", newDS: NewPolicyGroupDataSource, typeName: "jumpcloud_policy_group",
		collection: "/policygroups", nameAttr: "name",
		seed: fakejc.Item{"name": "baseline", "description": "Baseline policies"},
		want: map[string]string{"name": "baseline", "description": "Baseline policies"},
	},
	{
		name: "software app", newDS: NewSoftwareAppDataSource, typeName: "jumpcloud_software_app",
		collection: "/softwareapps", nameAttr: "display_name",
		seed: fakejc.Item{"displayName": "Firefox", "settings": []any{fakejc.Item{"packageId": "firefox"}}},
		want: map[string]string{"display_name": "Firefox", "settings": `[{"packageId":"firefox"}]`},
	},
	{
		name: "notification channel", newDS: NewNotificationChannelDataSource, typeName: "jumpcloud_notification_channel",
		collection: "/notifications/channels", nameAttr: "name",
		seed: fakejc.Item{"name": "alerts", "type": "webhook", "enabled": true, "config": fakejc.Item{"url": "https://hooks.example.com"}},
		want: map[string]string{"name": "alerts", "type": "webhook", "configuration": `{"url":"https://hooks.example.com"}`},
	},
	{
		name: "password policy", newDS: NewPasswordPolicyDataSource, typeName: "jumpcloud_password_policy",
		collection: "/passwordpolicies", nameAttr: "name",
		seed: fakejc.Item{"name": "strong", "enableMinLength": true, "minLength": 14},
		want: map[string]string{"name": "strong"},
	},
	{
		name: "scheduled report", newDS: NewScheduledReportDataSource, typeName: "jumpcloud_scheduled_report",
		collection: "/reports/scheduled", nameAttr: "display_name",
		seed: fakejc.Item{
			"displayName": "Weekly users", "description": "Weekly", "scheduleFrequency": "weekly",
			"scheduleTime": "09:00 AM", "timeZone": "America/Edmonton", "days": []any{"MONDAY"},
			"isActive": true, "exportType": "csv", "reportId": "rpt-1", "reportType": "report_template",
			"recipients": []any{fakejc.Item{"channelType": "email", "value": []any{"sec@example.com"}}},
		},
		want: map[string]string{"display_name": "Weekly users", "time_zone": "America/Edmonton"},
	},
	{
		name: "approval flow", newDS: NewApprovalFlowDataSource, typeName: "jumpcloud_approval_flow",
		collection: "/approvalflows",
		seed: fakejc.Item{"name": "Prod access", "description": "Prod", "approvalType": "manual",
			"resourceId": "ug-1", "resourceType": "user_group", "status": "active"},
		want: map[string]string{"name": "Prod access", "status": "active"},
	},
	{
		name: "command", newDS: NewCommandDataSource, typeName: "jumpcloud_command",
		collection: "/commands",
		seed:       fakejc.Item{"name": "uptime", "command": "uptime\n", "commandType": "linux", "user": "root", "shell": "bash", "template": "", "templatingRequired": true, "description": "Shows uptime"},
		want:       map[string]string{"name": "uptime", "command_type": "linux", "template": "", "description": "Shows uptime"},
	},
	{
		name: "automation variable", newDS: NewAutomationVariableDataSource, typeName: "jumpcloud_automation_variable",
		collection: "/automation-variables", nameAttr: "name",
		seed: fakejc.Item{"configPayload": fakejc.Item{
			"meta":    fakejc.Item{"key": "PACKAGE_NAME", "description": "Package to install", "scope": "ORGANIZATION", "variableKind": "SCALAR"},
			"entries": []any{fakejc.Item{"key": "PACKAGE_NAME", "dataType": "STRING", "isSecret": false, "value": "example"}},
		}},
		want: map[string]string{"name": "PACKAGE_NAME", "description": "Package to install", "scope": "ORGANIZATION", "data_type": "STRING", "value": "example"},
	},
	{
		name: "policy", newDS: NewPolicyDataSource, typeName: "jumpcloud_policy",
		collection: "/policies",
		seed: fakejc.Item{"name": "Disable USB", "template": fakejc.Item{"id": "tmpl-usb"}, "notes": "n",
			"values": []any{fakejc.Item{"configFieldID": "f1", "value": true}}},
		want: map[string]string{"name": "Disable USB", "template_id": "tmpl-usb"},
	},
	{
		name: "policy template", newDS: NewPolicyTemplateDataSource, typeName: "jumpcloud_policy_template",
		collection: "/policytemplates",
		seed:       fakejc.Item{"name": "usb_storage", "description": "USB storage", "osFamily": "windows"},
		want:       map[string]string{"name": "usb_storage", "os_family": "windows"},
	},
	{
		name: "ip list", newDS: NewIPListDataSource, typeName: "jumpcloud_ip_list",
		collection: "/iplists",
		seed:       fakejc.Item{"name": "office", "description": "Office egress", "ips": []any{"203.0.113.10"}},
		want:       map[string]string{"name": "office", "description": "Office egress"},
	},
	{
		name: "role", newDS: NewRoleDataSource, typeName: "jumpcloud_role",
		collection: "/roles",
		seed: fakejc.Item{"name": "Auditor", "description": "Read-only", "scopes": []any{"users.readonly", "systems"},
			"scope": fakejc.Item{"type": "all"}},
		want: map[string]string{"name": "Auditor", "description": "Read-only"},
	},
	{
		name: "authentication policy", newDS: NewAuthenticationPolicyDataSource, typeName: "jumpcloud_authentication_policy",
		collection: "/authn/policies",
		seed: fakejc.Item{
			"name": "MFA off-network", "type": "user_portal", "disabled": false,
			"conditions": fakejc.Item{"not": fakejc.Item{"ipAddressIn": []any{"ipl-office"}}},
			"effect":     fakejc.Item{"action": "allow", "obligations": fakejc.Item{"mfa": fakejc.Item{"required": true}}},
			"targets":    fakejc.Item{"userGroups": fakejc.Item{"inclusions": []any{"ug-1"}}},
		},
		want: map[string]string{"name": "MFA off-network", "type": "user_portal"},
	},
	{
		name: "application", newDS: NewApplicationDataSource, typeName: "jumpcloud_application",
		collection: "/applications",
		seed: fakejc.Item{"name": "custom-saml", "displayLabel": "Custom SAML", "logo": fakejc.Item{"url": "https://img.example.com/a.png"},
			"sso":         fakejc.Item{"type": "saml", "url": "https://sso.jumpcloud.com/saml2/custom"},
			"description": "Finance portal", "beta": false, "learnMore": "https://docs.example.com/saml", "color": nil,
			"config": fakejc.Item{
				"spEntityId":             fakejc.Item{"label": "SP Entity ID", "type": "text", "value": "finance-sp", "visible": true},
				"acsUrl":                 fakejc.Item{"label": "ACS URL", "type": "text", "value": "https://finance.example.com/acs"},
				"signResponse":           fakejc.Item{"type": "boolean", "value": true},
				"authClaimConfiguration": fakejc.Item{"type": "authClaim", "visible": false},
			}},
		want: map[string]string{"name": "custom-saml", "display_label": "Custom SAML", "sso_url": "https://sso.jumpcloud.com/saml2/custom",
			"description": "Finance portal", "learn_more": "https://docs.example.com/saml",
			"config": `{"acsUrl":"https://finance.example.com/acs","signResponse":true,"spEntityId":"finance-sp"}`},
	},
}

func TestDataSources_Read(t *testing.T) {
	for _, tc := range dataSourceCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			fake := fakejc.New(t)
			ds := newConfiguredDataSource(t, tc.newDS(), fake)

			var meta datasource.MetadataResponse
			ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "jumpcloud"}, &meta)
			if meta.TypeName != tc.typeName {
				t.Errorf("expected type name %q, got %q", tc.typeName, meta.TypeName)
			}

			id := fake.Seed(tc.collection, tc.seed)

			t.Run("by id", func(t *testing.T) {
				state, diags := readDataSource(t, ds, map[string]string{"id": id})
				requireNoDiags(t, diags)
				assertAttrs(t, state, mergeWant(tc.want, "id", id))
			})

			if tc.nameAttr != "" {
				t.Run("by name", func(t *testing.T) {
					fake.Seed(tc.collection, fakejc.Item{tc.nameAttr: "decoy", "name": "decoy", "displayName": "decoy"})
					state, diags := readDataSource(t, ds, map[string]string{tc.nameAttr: tc.want[tc.nameAttr]})
					requireNoDiags(t, diags)
					assertAttrs(t, state, mergeWant(tc.want, "id", id))
				})

				t.Run("unknown name", func(t *testing.T) {
					_, diags := readDataSource(t, ds, map[string]string{tc.nameAttr: "does-not-exist"})
					requireErrorDiag(t, diags)
				})

				t.Run("id and name", func(t *testing.T) {
					_, diags := readDataSource(t, ds, map[string]string{"id": id, tc.nameAttr: "x"})
					requireErrorDiag(t, diags)
				})

				t.Run("neither id nor name", func(t *testing.T) {
					_, diags := readDataSource(t, ds, map[string]string{})
					requireErrorDiag(t, diags)
				})
			}

			t.Run("missing id", func(t *testing.T) {
				_, diags := readDataSource(t, ds, map[string]string{"id": "does-not-exist"})
				requireErrorDiag(t, diags)
			})
		})
	}
}

func TestDataSources_ConfigureRejectsWrongProviderData(t *testing.T) {
	for _, tc := range dataSourceCases {
		t.Run(tc.name, func(t *testing.T) {
			dsc, ok := tc.newDS().(datasource.DataSourceWithConfigure)
			if !ok {
				t.Fatal("data source does not implement DataSourceWithConfigure")
			}

			var resp datasource.ConfigureResponse
			dsc.Configure(context.Background(), datasource.ConfigureRequest{}, &resp)
			requireNoDiags(t, resp.Diagnostics)

			dsc.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: "not a client"}, &resp)
			requireErrorDiag(t, resp.Diagnostics)
		})
	}
}

func newConfiguredDataSource(t *testing.T, ds datasource.DataSource, fake *fakejc.Server) datasource.DataSource {
	t.Helper()
	dsc, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not implement DataSourceWithConfigure")
	}
	var resp datasource.ConfigureResponse
	dsc.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: fake.Client()}, &resp)
	requireNoDiags(t, resp.Diagnostics)
	return ds
}

// readDataSource runs Read with a config in which only the given string
// attributes are set.
func readDataSource(t *testing.T, ds datasource.DataSource, set map[string]string) (tfsdk.State, diag.Diagnostics) {
	t.Helper()
	ctx := context.Background()

	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	requireNoDiags(t, schemaResp.Diagnostics)
	s := schemaResp.Schema

	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not an object")
	}
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	for name, v := range set {
		if _, ok := attrs[name]; !ok {
			t.Fatalf("schema has no attribute %q", name)
		}
		attrs[name] = tftypes.NewValue(tftypes.String, v)
	}
	raw := tftypes.NewValue(objType, attrs)

	resp := datasource.ReadResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, nil)}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: raw}}, &resp)
	return resp.State, resp.Diagnostics
}

func assertAttrs(t *testing.T, state tfsdk.State, want map[string]string) {
	t.Helper()
	for name, expected := range want {
		var got types.String
		if diags := state.GetAttribute(context.Background(), path.Root(name), &got); diags.HasError() {
			t.Errorf("reading %q: %v", name, diags)
			continue
		}
		if got.ValueString() != expected {
			t.Errorf("expected %s %q, got %q", name, expected, got.ValueString())
		}
	}
}

func mergeWant(want map[string]string, key, value string) map[string]string {
	out := make(map[string]string, len(want)+1)
	for k, v := range want {
		out[k] = v
	}
	out[key] = value
	return out
}

func requireNoDiags(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func requireErrorDiag(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	if !diags.HasError() {
		t.Fatal("expected an error diagnostic")
	}
}
