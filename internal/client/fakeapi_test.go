// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

func requireNoError(t *testing.T, step string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", step, err)
	}
}

func requireNotFound(t *testing.T, step string, err error) {
	t.Helper()
	if !client.IsNotFound(err) {
		t.Fatalf("%s: expected a not-found error, got %v", step, err)
	}
}

func TestApplications_RoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreateApplication(ctx, &client.Application{Name: "custom-saml", DisplayLabel: "Custom"})
	requireNoError(t, "create", err)

	got, err := c.GetApplication(ctx, created.ID)
	requireNoError(t, "get", err)
	if got.DisplayLabel != "Custom" {
		t.Errorf("expected display label 'Custom', got %q", got.DisplayLabel)
	}

	_, err = c.UpdateApplication(ctx, created.ID, &client.Application{Name: "custom-saml", DisplayLabel: "Custom SAML"})
	requireNoError(t, "update", err)

	apps, err := c.ListApplications(ctx, &client.PaginationParams{Limit: 10})
	requireNoError(t, "list", err)
	if len(apps) != 1 || apps[0].DisplayLabel != "Custom SAML" {
		t.Errorf("unexpected list result: %+v", apps)
	}

	assoc := &client.ApplicationAssociation{ID: "ug-1", Type: "user_group"}
	requireNoError(t, "add association", c.AddApplicationAssociation(ctx, created.ID, assoc))
	assocs, err := c.GetApplicationAssociations(ctx, created.ID, "user_group")
	requireNoError(t, "get associations", err)
	if len(assocs) != 1 || assocs[0].ID != "ug-1" {
		t.Errorf("unexpected associations: %+v", assocs)
	}
	requireNoError(t, "remove association", c.RemoveApplicationAssociation(ctx, created.ID, assoc))

	requireNoError(t, "delete", c.DeleteApplication(ctx, created.ID))
	_, err = c.GetApplication(ctx, created.ID)
	requireNotFound(t, "get after delete", err)
}

func TestApplication_UnmarshalsUnderscoreID(t *testing.T) {
	var app client.Application
	data := `{"_id":"app-1","name":"slack","displayLabel":"Slack","logo":{"url":"https://img"},
		"sso":{"type":"oidc","url":"https://sso","oidc":{"clientId":"cid"}},"provision":{"type":"scim"}}`
	requireNoError(t, "unmarshal", json.Unmarshal([]byte(data), &app))
	if app.ID != "app-1" {
		t.Errorf("expected ID from _id, got %q", app.ID)
	}
	if app.SsoURL != "https://sso" {
		t.Errorf("expected SSO URL from sso.url, got %q", app.SsoURL)
	}
	if app.SSO == nil || app.SSO.ClientID != "cid" {
		t.Errorf("expected OIDC client ID from sso.oidc.clientId, got %+v", app.SSO)
	}
	if app.Provision == nil || !app.Provision.Enabled || app.Provision.Type != "scim" {
		t.Errorf("expected provisioning to be enabled with type scim, got %+v", app.Provision)
	}
}

func TestApprovalFlows_ListAndSettings(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	_, err := c.CreateApprovalFlow(ctx, &client.ApprovalFlow{Name: "Prod"})
	requireNoError(t, "create flow", err)
	flows, err := c.ListApprovalFlows(ctx, nil)
	requireNoError(t, "list flows", err)
	if len(flows) != 1 {
		t.Errorf("expected 1 flow, got %d", len(flows))
	}

	_, err = c.GetApprovalFlowSettings(ctx)
	requireNotFound(t, "get settings before create", err)

	_, err = c.CreateApprovalFlowSettings(ctx, &client.ApprovalFlowSettings{AdminApprovalEmail: true})
	requireNoError(t, "create settings", err)
	_, err = c.UpdateApprovalFlowSettings(ctx, &client.ApprovalFlowSettings{ResourceRequest: true})
	requireNoError(t, "update settings", err)
	settings, err := c.GetApprovalFlowSettings(ctx)
	requireNoError(t, "get settings", err)
	if !settings.ResourceRequest {
		t.Error("expected resource_request to be true after update")
	}
}

func TestAuthenticationPolicies_RoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreateAuthenticationPolicy(ctx, &client.AuthenticationPolicy{Name: "mfa", Type: "user_portal", Disabled: true})
	requireNoError(t, "create", err)

	_, err = c.UpdateAuthenticationPolicy(ctx, created.ID, &client.AuthenticationPolicy{Name: "mfa", Type: "user_portal", Disabled: false})
	requireNoError(t, "update", err)
	got, err := c.GetAuthenticationPolicy(ctx, created.ID)
	requireNoError(t, "get", err)
	if got.Disabled {
		t.Error("expected the PATCH to re-enable the policy")
	}

	policies, err := c.ListAuthenticationPolicies(ctx, nil)
	requireNoError(t, "list", err)
	if len(policies) != 1 {
		t.Errorf("expected 1 policy, got %d", len(policies))
	}

	requireNoError(t, "delete", c.DeleteAuthenticationPolicy(ctx, created.ID))
	_, err = c.GetAuthenticationPolicy(ctx, created.ID)
	requireNotFound(t, "get after delete", err)
}

func TestCommands_UpdateAndAssociations(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreateCommand(ctx, &client.Command{Name: "uptime", Command: "uptime", CommandType: "linux"})
	requireNoError(t, "create", err)
	updated, err := c.UpdateCommand(ctx, created.ID, &client.Command{Name: "uptime", Command: "uptime -p", CommandType: "linux"})
	requireNoError(t, "update", err)
	if updated.Command != "uptime -p" {
		t.Errorf("expected updated command, got %q", updated.Command)
	}

	assoc := &client.CommandAssociation{ID: "sys-1", Type: "system"}
	requireNoError(t, "add association", c.AddCommandAssociation(ctx, created.ID, assoc))
	assocs, err := c.GetCommandAssociations(ctx, created.ID, "system")
	requireNoError(t, "get associations", err)
	if len(assocs) != 1 {
		t.Errorf("expected 1 association, got %d", len(assocs))
	}
	requireNoError(t, "remove association", c.RemoveCommandAssociation(ctx, created.ID, assoc))
	if got := fake.Edges("/commands/" + created.ID + "/associations"); len(got) != 0 {
		t.Errorf("expected association to be removed, got %+v", got)
	}
}

func TestIPLists_RoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreateIPList(ctx, &client.IPList{Name: "office", IPs: []string{"203.0.113.10"}})
	requireNoError(t, "create", err)
	_, err = c.UpdateIPList(ctx, created.ID, &client.IPList{Name: "office", IPs: []string{"203.0.113.10", "203.0.113.11"}})
	requireNoError(t, "update", err)
	got, err := c.GetIPList(ctx, created.ID)
	requireNoError(t, "get", err)
	if len(got.IPs) != 2 {
		t.Errorf("expected 2 IPs, got %v", got.IPs)
	}
	lists, err := c.ListIPLists(ctx, nil)
	requireNoError(t, "list", err)
	if len(lists) != 1 {
		t.Errorf("expected 1 list, got %d", len(lists))
	}
	requireNoError(t, "delete", c.DeleteIPList(ctx, created.ID))
	_, err = c.GetIPList(ctx, created.ID)
	requireNotFound(t, "get after delete", err)
}

func TestPasswordPolicies_Update(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreatePasswordPolicy(ctx, &client.PasswordPolicy{Name: "strong", MinLength: 12})
	requireNoError(t, "create", err)
	updated, err := c.UpdatePasswordPolicy(ctx, created.ID, &client.PasswordPolicy{Name: "strong", MinLength: 16})
	requireNoError(t, "update", err)
	if updated.ID != created.ID || updated.MinLength != 16 {
		t.Errorf("unexpected update result: %+v", updated)
	}
}

func TestPolicies_UpdateAssociationsAndTemplates(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreatePolicy(ctx, &client.Policy{Name: "usb", TemplateID: "tmpl-1"})
	requireNoError(t, "create", err)
	updated, err := c.UpdatePolicy(ctx, created.ID, &client.Policy{Name: "usb storage", TemplateID: "tmpl-1"})
	requireNoError(t, "update", err)
	if updated.Name != "usb storage" || updated.TemplateID != "tmpl-1" {
		t.Errorf("unexpected update result: %+v", updated)
	}

	assoc := &client.PolicyAssociation{ID: "sg-1", Type: "system_group"}
	requireNoError(t, "add association", c.AddPolicyAssociation(ctx, created.ID, assoc))
	assocs, err := c.GetPolicyAssociations(ctx, created.ID, "system_group")
	requireNoError(t, "get associations", err)
	if len(assocs) != 1 {
		t.Errorf("expected 1 association, got %d", len(assocs))
	}
	requireNoError(t, "remove association", c.RemovePolicyAssociation(ctx, created.ID, assoc))

	templateID := fake.Seed("/policytemplates", fakejc.Item{"name": "usb_storage", "osFamily": "windows"})
	tmpl, err := c.GetPolicyTemplate(ctx, templateID)
	requireNoError(t, "get template", err)
	if tmpl.OSFamily != "windows" {
		t.Errorf("expected os family 'windows', got %q", tmpl.OSFamily)
	}
	templates, err := c.ListPolicyTemplates(ctx, &client.PaginationParams{Limit: 5})
	requireNoError(t, "list templates", err)
	if len(templates) != 1 {
		t.Errorf("expected 1 template, got %d", len(templates))
	}
}

func TestPolicyGroups_UpdateMembersAndAssociations(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreatePolicyGroup(ctx, &client.PolicyGroup{Name: "baseline"})
	requireNoError(t, "create", err)
	_, err = c.UpdatePolicyGroup(ctx, created.ID, &client.PolicyGroup{Name: "baseline-v2"})
	requireNoError(t, "update", err)

	requireNoError(t, "add member", c.AddPolicyGroupMember(ctx, created.ID, &client.PolicyGroupMembership{ID: "pol-1", Type: "policy"}))
	members, err := c.GetPolicyGroupMembers(ctx, created.ID)
	requireNoError(t, "get members", err)
	if len(members) != 1 {
		t.Errorf("expected 1 member, got %d", len(members))
	}

	assoc := &client.PolicyGroupAssociation{ID: "sys-1", Type: "system"}
	requireNoError(t, "add association", c.AddPolicyGroupAssociation(ctx, created.ID, assoc))
	assocs, err := c.GetPolicyGroupAssociations(ctx, created.ID, "system")
	requireNoError(t, "get associations", err)
	if len(assocs) != 1 {
		t.Errorf("expected 1 association, got %d", len(assocs))
	}
	requireNoError(t, "remove association", c.RemovePolicyGroupAssociation(ctx, created.ID, assoc))
}

func TestRoles_RoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	role := &client.Role{
		Name: "Auditor",
		Permissions: []client.RolePermission{
			{ResourceType: "users", Action: "readonly"},
			{ResourceType: "systems", Action: "manage"},
		},
	}
	created, err := c.CreateRole(ctx, role)
	requireNoError(t, "create", err)

	scopes, _ := fake.Get("/roles", created.ID)["scopes"].([]any)
	if len(scopes) != 2 || scopes[0] != "users.readonly" || scopes[1] != "systems" {
		t.Errorf("expected permissions to be sent as flat scopes, got %v", scopes)
	}

	got, err := c.GetRole(ctx, created.ID)
	requireNoError(t, "get", err)
	if len(got.Permissions) != 2 || got.Permissions[1].Action != "manage" {
		t.Errorf("expected scopes to round-trip into permissions, got %+v", got.Permissions)
	}

	_, err = c.UpdateRole(ctx, created.ID, &client.Role{Name: "Auditor v2"})
	requireNoError(t, "update", err)
	roles, err := c.ListRoles(ctx, nil)
	requireNoError(t, "list", err)
	if len(roles) != 1 || roles[0].Name != "Auditor v2" {
		t.Errorf("unexpected list result: %+v", roles)
	}

	requireNoError(t, "delete", c.DeleteRole(ctx, created.ID))
	_, err = c.GetRole(ctx, created.ID)
	requireNotFound(t, "get after delete", err)
}

func TestSoftwareApps_UpdateAndAssociations(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreateSoftwareApp(ctx, &client.SoftwareApp{DisplayName: "Firefox"})
	requireNoError(t, "create", err)
	_, err = c.UpdateSoftwareApp(ctx, created.ID, &client.SoftwareApp{DisplayName: "Mozilla Firefox"})
	requireNoError(t, "update", err)

	assoc := &client.SoftwareAppAssociation{ID: "sg-1", Type: "system_group"}
	requireNoError(t, "add association", c.AddSoftwareAppAssociation(ctx, created.ID, assoc))
	assocs, err := c.GetSoftwareAppAssociations(ctx, created.ID, "system_group")
	requireNoError(t, "get associations", err)
	if len(assocs) != 1 {
		t.Errorf("expected 1 association, got %d", len(assocs))
	}
}

func TestUserGroups_UpdateAndMembers(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	created, err := c.CreateUserGroup(ctx, &client.UserGroup{Name: "engineers"})
	requireNoError(t, "create", err)
	_, err = c.UpdateUserGroup(ctx, created.ID, &client.UserGroup{Name: "engineering"})
	requireNoError(t, "update", err)

	requireNoError(t, "add member", c.AddUserGroupMember(ctx, created.ID, &client.UserGroupMembership{ID: "user-1", Type: "user"}))
	members, err := c.GetUserGroupMembers(ctx, created.ID)
	requireNoError(t, "get members", err)
	if len(members) != 1 || members[0].ID != "user-1" {
		t.Errorf("unexpected members: %+v", members)
	}
	requireNoError(t, "remove member", c.RemoveUserGroupMember(ctx, created.ID, "user-1"))
	members, err = c.GetUserGroupMembers(ctx, created.ID)
	requireNoError(t, "get members after remove", err)
	if len(members) != 0 {
		t.Errorf("expected no members after remove, got %+v", members)
	}
}

func TestClient_ReturnsAPIErrors(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	fake.Fail("", "/", http.StatusInternalServerError)
	c := fake.Client()

	calls := map[string]func() error{
		"CreateApplication":            func() error { _, err := c.CreateApplication(ctx, &client.Application{}); return err },
		"GetApplication":               func() error { _, err := c.GetApplication(ctx, "x"); return err },
		"UpdateApplication":            func() error { _, err := c.UpdateApplication(ctx, "x", &client.Application{}); return err },
		"DeleteApplication":            func() error { return c.DeleteApplication(ctx, "x") },
		"ListApplications":             func() error { _, err := c.ListApplications(ctx, nil); return err },
		"GetApplicationAssociations":   func() error { _, err := c.GetApplicationAssociations(ctx, "x", "user_group"); return err },
		"AddApplicationAssociation":    func() error { return c.AddApplicationAssociation(ctx, "x", &client.ApplicationAssociation{}) },
		"RemoveApplicationAssociation": func() error { return c.RemoveApplicationAssociation(ctx, "x", &client.ApplicationAssociation{}) },
		"CreateApprovalFlow":           func() error { _, err := c.CreateApprovalFlow(ctx, &client.ApprovalFlow{}); return err },
		"GetApprovalFlow":              func() error { _, err := c.GetApprovalFlow(ctx, "x"); return err },
		"UpdateApprovalFlow":           func() error { _, err := c.UpdateApprovalFlow(ctx, "x", &client.ApprovalFlow{}); return err },
		"DeleteApprovalFlow":           func() error { return c.DeleteApprovalFlow(ctx, "x") },
		"ListApprovalFlows":            func() error { _, err := c.ListApprovalFlows(ctx, nil); return err },
		"GetApprovalFlowSettings":      func() error { _, err := c.GetApprovalFlowSettings(ctx); return err },
		"CreateApprovalFlowSettings": func() error {
			_, err := c.CreateApprovalFlowSettings(ctx, &client.ApprovalFlowSettings{})
			return err
		},
		"UpdateApprovalFlowSettings": func() error {
			_, err := c.UpdateApprovalFlowSettings(ctx, &client.ApprovalFlowSettings{})
			return err
		},
		"CreateAuthenticationPolicy": func() error {
			_, err := c.CreateAuthenticationPolicy(ctx, &client.AuthenticationPolicy{})
			return err
		},
		"GetAuthenticationPolicy": func() error { _, err := c.GetAuthenticationPolicy(ctx, "x"); return err },
		"UpdateAuthenticationPolicy": func() error {
			_, err := c.UpdateAuthenticationPolicy(ctx, "x", &client.AuthenticationPolicy{})
			return err
		},
		"DeleteAuthenticationPolicy":   func() error { return c.DeleteAuthenticationPolicy(ctx, "x") },
		"ListAuthenticationPolicies":   func() error { _, err := c.ListAuthenticationPolicies(ctx, nil); return err },
		"CreateCommand":                func() error { _, err := c.CreateCommand(ctx, &client.Command{}); return err },
		"GetCommand":                   func() error { _, err := c.GetCommand(ctx, "x"); return err },
		"UpdateCommand":                func() error { _, err := c.UpdateCommand(ctx, "x", &client.Command{}); return err },
		"DeleteCommand":                func() error { return c.DeleteCommand(ctx, "x") },
		"ListCommands":                 func() error { _, err := c.ListCommands(ctx, nil); return err },
		"GetCommandAssociations":       func() error { _, err := c.GetCommandAssociations(ctx, "x", "system"); return err },
		"AddCommandAssociation":        func() error { return c.AddCommandAssociation(ctx, "x", &client.CommandAssociation{}) },
		"RemoveCommandAssociation":     func() error { return c.RemoveCommandAssociation(ctx, "x", &client.CommandAssociation{}) },
		"CreateIPList":                 func() error { _, err := c.CreateIPList(ctx, &client.IPList{}); return err },
		"GetIPList":                    func() error { _, err := c.GetIPList(ctx, "x"); return err },
		"UpdateIPList":                 func() error { _, err := c.UpdateIPList(ctx, "x", &client.IPList{}); return err },
		"DeleteIPList":                 func() error { return c.DeleteIPList(ctx, "x") },
		"ListIPLists":                  func() error { _, err := c.ListIPLists(ctx, nil); return err },
		"CreateNotificationChannel":    func() error { _, err := c.CreateNotificationChannel(ctx, &client.NotificationChannel{}); return err },
		"GetNotificationChannel":       func() error { _, err := c.GetNotificationChannel(ctx, "x"); return err },
		"GetNotificationChannelByName": func() error { _, err := c.GetNotificationChannelByName(ctx, "x"); return err },
		"UpdateNotificationChannel": func() error {
			_, err := c.UpdateNotificationChannel(ctx, "x", &client.NotificationChannel{})
			return err
		},
		"DeleteNotificationChannel":    func() error { return c.DeleteNotificationChannel(ctx, "x") },
		"ListNotificationChannels":     func() error { _, err := c.ListNotificationChannels(ctx, nil); return err },
		"CreatePasswordPolicy":         func() error { _, err := c.CreatePasswordPolicy(ctx, &client.PasswordPolicy{}); return err },
		"GetPasswordPolicy":            func() error { _, err := c.GetPasswordPolicy(ctx, "x"); return err },
		"GetPasswordPolicyByName":      func() error { _, err := c.GetPasswordPolicyByName(ctx, "x"); return err },
		"UpdatePasswordPolicy":         func() error { _, err := c.UpdatePasswordPolicy(ctx, "x", &client.PasswordPolicy{}); return err },
		"DeletePasswordPolicy":         func() error { return c.DeletePasswordPolicy(ctx, "x") },
		"ListPasswordPolicies":         func() error { _, err := c.ListPasswordPolicies(ctx, nil); return err },
		"CreatePolicy":                 func() error { _, err := c.CreatePolicy(ctx, &client.Policy{}); return err },
		"GetPolicy":                    func() error { _, err := c.GetPolicy(ctx, "x"); return err },
		"UpdatePolicy":                 func() error { _, err := c.UpdatePolicy(ctx, "x", &client.Policy{}); return err },
		"DeletePolicy":                 func() error { return c.DeletePolicy(ctx, "x") },
		"ListPolicies":                 func() error { _, err := c.ListPolicies(ctx, nil); return err },
		"GetPolicyAssociations":        func() error { _, err := c.GetPolicyAssociations(ctx, "x", "system"); return err },
		"AddPolicyAssociation":         func() error { return c.AddPolicyAssociation(ctx, "x", &client.PolicyAssociation{}) },
		"RemovePolicyAssociation":      func() error { return c.RemovePolicyAssociation(ctx, "x", &client.PolicyAssociation{}) },
		"GetPolicyTemplate":            func() error { _, err := c.GetPolicyTemplate(ctx, "x"); return err },
		"ListPolicyTemplates":          func() error { _, err := c.ListPolicyTemplates(ctx, nil); return err },
		"CreatePolicyGroup":            func() error { _, err := c.CreatePolicyGroup(ctx, &client.PolicyGroup{}); return err },
		"GetPolicyGroup":               func() error { _, err := c.GetPolicyGroup(ctx, "x"); return err },
		"GetPolicyGroupByName":         func() error { _, err := c.GetPolicyGroupByName(ctx, "x"); return err },
		"UpdatePolicyGroup":            func() error { _, err := c.UpdatePolicyGroup(ctx, "x", &client.PolicyGroup{}); return err },
		"DeletePolicyGroup":            func() error { return c.DeletePolicyGroup(ctx, "x") },
		"ListPolicyGroups":             func() error { _, err := c.ListPolicyGroups(ctx, nil); return err },
		"GetPolicyGroupMembers":        func() error { _, err := c.GetPolicyGroupMembers(ctx, "x"); return err },
		"AddPolicyGroupMember":         func() error { return c.AddPolicyGroupMember(ctx, "x", &client.PolicyGroupMembership{}) },
		"RemovePolicyGroupMember":      func() error { return c.RemovePolicyGroupMember(ctx, "x", "y") },
		"GetPolicyGroupAssociations":   func() error { _, err := c.GetPolicyGroupAssociations(ctx, "x", "system"); return err },
		"AddPolicyGroupAssociation":    func() error { return c.AddPolicyGroupAssociation(ctx, "x", &client.PolicyGroupAssociation{}) },
		"RemovePolicyGroupAssociation": func() error { return c.RemovePolicyGroupAssociation(ctx, "x", &client.PolicyGroupAssociation{}) },
		"CreateRole":                   func() error { _, err := c.CreateRole(ctx, &client.Role{}); return err },
		"GetRole":                      func() error { _, err := c.GetRole(ctx, "x"); return err },
		"UpdateRole":                   func() error { _, err := c.UpdateRole(ctx, "x", &client.Role{}); return err },
		"DeleteRole":                   func() error { return c.DeleteRole(ctx, "x") },
		"ListRoles":                    func() error { _, err := c.ListRoles(ctx, nil); return err },
		"CreateScheduledReport":        func() error { _, err := c.CreateScheduledReport(ctx, &client.ScheduledReport{}); return err },
		"GetScheduledReport":           func() error { _, err := c.GetScheduledReport(ctx, "x"); return err },
		"GetScheduledReportByName":     func() error { _, err := c.GetScheduledReportByName(ctx, "x"); return err },
		"UpdateScheduledReport":        func() error { _, err := c.UpdateScheduledReport(ctx, "x", &client.ScheduledReport{}); return err },
		"DeleteScheduledReport":        func() error { return c.DeleteScheduledReport(ctx, "x") },
		"ListScheduledReports":         func() error { _, err := c.ListScheduledReports(ctx); return err },
		"CreateSoftwareApp":            func() error { _, err := c.CreateSoftwareApp(ctx, &client.SoftwareApp{}); return err },
		"GetSoftwareApp":               func() error { _, err := c.GetSoftwareApp(ctx, "x"); return err },
		"GetSoftwareAppByName":         func() error { _, err := c.GetSoftwareAppByName(ctx, "x"); return err },
		"UpdateSoftwareApp":            func() error { _, err := c.UpdateSoftwareApp(ctx, "x", &client.SoftwareApp{}); return err },
		"DeleteSoftwareApp":            func() error { return c.DeleteSoftwareApp(ctx, "x") },
		"ListSoftwareApps":             func() error { _, err := c.ListSoftwareApps(ctx, nil); return err },
		"GetSoftwareAppAssociations":   func() error { _, err := c.GetSoftwareAppAssociations(ctx, "x", "system"); return err },
		"AddSoftwareAppAssociation":    func() error { return c.AddSoftwareAppAssociation(ctx, "x", &client.SoftwareAppAssociation{}) },
		"RemoveSoftwareAppAssociation": func() error { return c.RemoveSoftwareAppAssociation(ctx, "x", &client.SoftwareAppAssociation{}) },
		"CreateSystemGroup":            func() error { _, err := c.CreateSystemGroup(ctx, &client.SystemGroup{}); return err },
		"GetSystemGroup":               func() error { _, err := c.GetSystemGroup(ctx, "x"); return err },
		"GetSystemGroupByName":         func() error { _, err := c.GetSystemGroupByName(ctx, "x"); return err },
		"UpdateSystemGroup":            func() error { _, err := c.UpdateSystemGroup(ctx, "x", &client.SystemGroup{}); return err },
		"DeleteSystemGroup":            func() error { return c.DeleteSystemGroup(ctx, "x") },
		"ListSystemGroups":             func() error { _, err := c.ListSystemGroups(ctx, nil); return err },
		"GetSystemGroupMembers":        func() error { _, err := c.GetSystemGroupMembers(ctx, "x"); return err },
		"AddSystemGroupMember":         func() error { return c.AddSystemGroupMember(ctx, "x", &client.SystemGroupMembership{}) },
		"RemoveSystemGroupMember":      func() error { return c.RemoveSystemGroupMember(ctx, "x", "y") },
		"CreateUserGroup":              func() error { _, err := c.CreateUserGroup(ctx, &client.UserGroup{}); return err },
		"GetUserGroup":                 func() error { _, err := c.GetUserGroup(ctx, "x"); return err },
		"GetUserGroupByName":           func() error { _, err := c.GetUserGroupByName(ctx, "x"); return err },
		"UpdateUserGroup":              func() error { _, err := c.UpdateUserGroup(ctx, "x", &client.UserGroup{}); return err },
		"DeleteUserGroup":              func() error { return c.DeleteUserGroup(ctx, "x") },
		"ListUserGroups":               func() error { _, err := c.ListUserGroups(ctx, nil); return err },
		"GetUserGroupMembers":          func() error { _, err := c.GetUserGroupMembers(ctx, "x"); return err },
		"AddUserGroupMember":           func() error { return c.AddUserGroupMember(ctx, "x", &client.UserGroupMembership{}) },
		"RemoveUserGroupMember":        func() error { return c.RemoveUserGroupMember(ctx, "x", "y") },
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()
			var apiErr *client.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
				t.Errorf("expected a wrapped 500 APIError, got %v", err)
			}
		})
	}
}

func TestSystemUsers_RoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	dept := "IT"
	created, err := c.CreateSystemUser(ctx, &client.SystemUser{Username: "jdoe", Email: "jdoe@example.com", Department: &dept, Password: "s3cret"})
	requireNoError(t, "create", err)
	if created.ID == "" {
		t.Fatal("expected an ID from _id")
	}
	if created.Password != "" {
		t.Error("expected the API not to return the password")
	}
	if got := fake.Get("/systemusers", created.ID); got["password"] != "s3cret" {
		t.Errorf("expected the password to reach the API, got %v", got["password"])
	}

	// PUT changes only the fields it is sent.
	title := "Analyst"
	_, err = c.UpdateSystemUser(ctx, created.ID, &client.SystemUser{Username: "jdoe", Email: "jdoe@example.com", JobTitle: &title})
	requireNoError(t, "update", err)
	got, err := c.GetSystemUser(ctx, created.ID)
	requireNoError(t, "get", err)
	if got.Department == nil || *got.Department != "IT" || got.JobTitle == nil || *got.JobTitle != "Analyst" {
		t.Errorf("expected department kept and job title set, got %v and %v", got.Department, got.JobTitle)
	}

	byEmail, err := c.GetSystemUserByEmail(ctx, "JDOE@example.com")
	requireNoError(t, "get by email", err)
	if byEmail.ID != created.ID {
		t.Errorf("expected %q by email, got %q", created.ID, byEmail.ID)
	}
	listed, err := c.ListSystemUsers(ctx, &client.PaginationParams{Limit: 10})
	requireNoError(t, "list", err)
	if len(listed) != 1 {
		t.Errorf("expected 1 user, got %d", len(listed))
	}

	requireNoError(t, "delete", c.DeleteSystemUser(ctx, created.ID))
	_, err = c.GetSystemUser(ctx, created.ID)
	requireNotFound(t, "get after delete", err)
}

func TestUserAndUserGroupAssociations_RoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := fakejc.New(t)
	c := fake.Client()

	requireNoError(t, "add group association", c.AddUserGroupAssociation(ctx, "ug-1", &client.GraphAssociation{ID: "ldap-1", Type: "ldap_server"}))
	requireNoError(t, "add user association", c.AddUserAssociation(ctx, "u-1", &client.GraphAssociation{
		ID: "sys-1", Type: "system", Sudo: &client.AssociationSudo{Enabled: true, WithoutPassword: true},
	}))

	groupAssocs, err := c.GetUserGroupAssociations(ctx, "ug-1", "ldap_server")
	requireNoError(t, "get group associations", err)
	if len(groupAssocs) != 1 || groupAssocs[0].ID != "ldap-1" || groupAssocs[0].Type != "ldap_server" {
		t.Errorf("unexpected group associations: %+v", groupAssocs)
	}
	none, err := c.GetUserGroupAssociations(ctx, "ug-1", "system")
	requireNoError(t, "get group associations of another type", err)
	if len(none) != 0 {
		t.Errorf("expected no system associations, got %+v", none)
	}

	userAssocs, err := c.GetUserAssociations(ctx, "u-1", "system")
	requireNoError(t, "get user associations", err)
	if len(userAssocs) != 1 || userAssocs[0].Sudo == nil || !userAssocs[0].Sudo.WithoutPassword {
		t.Errorf("expected one system association with sudo, got %+v", userAssocs)
	}

	requireNoError(t, "remove user association", c.RemoveUserAssociation(ctx, "u-1", &client.GraphAssociation{ID: "sys-1", Type: "system"}))
	if edges := fake.Edges("/users/u-1/associations"); len(edges) != 0 {
		t.Errorf("expected no edges after remove, got %+v", edges)
	}
}
