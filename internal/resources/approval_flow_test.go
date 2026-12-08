// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/fakejc"
)

func TestApprovalFlowResource_Metadata(t *testing.T) {
	r := NewApprovalFlowResource()
	req := resource.MetadataRequest{ProviderTypeName: "jumpcloud"}
	var resp resource.MetadataResponse
	r.Metadata(context.Background(), req, &resp)

	if resp.TypeName != "jumpcloud_approval_flow" {
		t.Errorf("expected type name 'jumpcloud_approval_flow', got %q", resp.TypeName)
	}
}

func TestApprovalFlowResource_Schema(t *testing.T) {
	r := NewApprovalFlowResource()
	req := resource.SchemaRequest{}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), req, &resp)

	attrs := resp.Schema.Attributes
	required := []string{"name", "approval_type", "resource_id", "resource_type"}
	for _, name := range required {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsRequired() {
			t.Errorf("expected attribute %q to be required", name)
		}
	}

	optional := []string{"description", "status", "time_based_access", "ttl_config", "fixed_duration", "multi_select_durations", "non_admin_approval", "visible_to", "approvers"}
	for _, name := range optional {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("expected attribute %q to exist", name)
			continue
		}
		if !attr.IsOptional() {
			t.Errorf("expected attribute %q to be optional", name)
		}
	}

	if attrs["fixed_duration"].GetType() != types.StringType {
		t.Errorf("expected fixed_duration to be a string, got %v", attrs["fixed_duration"].GetType())
	}
	if resp.Schema.Version != 1 {
		t.Errorf("expected schema version 1, got %d", resp.Schema.Version)
	}
}

func TestApprovalFlowResource_ModelToAPI(t *testing.T) {
	r := &ApprovalFlowResource{}

	t.Run("basic fields", func(t *testing.T) {
		model := &ApprovalFlowResourceModel{
			Name:                types.StringValue("Access Request"),
			Description:         types.StringValue("Request access to resources"),
			ApprovalType:        types.StringValue("manual"),
			ApproverRequirement: types.StringValue("at_least_one"),
			Category:            types.StringValue("general"),
			ResourceID:          types.StringValue("grp-123"),
			ResourceType:        types.StringValue("user_group"),
			Status:              types.StringValue("active"),
			TimeBasedAccess:     types.BoolValue(true),
			NonAdminApproval:    types.BoolValue(true),
			SlackEnabled:        types.BoolValue(false),
			VisibleTo:           types.ListNull(types.StringType),
		}

		flow, diags := r.modelToAPI(context.Background(), model)
		requireNoDiags(t, "modelToAPI", diags)

		if flow.Name != "Access Request" {
			t.Errorf("expected name 'Access Request', got %q", flow.Name)
		}
		if flow.ApprovalType != "manual" {
			t.Errorf("expected approval_type 'manual', got %q", flow.ApprovalType)
		}
		if flow.ApproverRequirement != "at_least_one" {
			t.Errorf("expected approver_requirement 'at_least_one', got %q", flow.ApproverRequirement)
		}
		if flow.ResourceID != "grp-123" {
			t.Errorf("expected resource_id 'grp-123', got %q", flow.ResourceID)
		}
		if !flow.TimeBasedAccess {
			t.Error("expected time_based_access to be true")
		}
		if !flow.NonAdminApproval {
			t.Error("expected non_admin_approval to be true")
		}
		if flow.FixedDuration != "" {
			t.Errorf("expected empty fixed_duration, got %q", flow.FixedDuration)
		}
	})

	t.Run("durations are sent unchanged", func(t *testing.T) {
		durations, _ := types.ListValueFrom(context.Background(), types.StringType, []string{"PT1H", "PT8H"})
		model := &ApprovalFlowResourceModel{
			Name:                 types.StringValue("Test"),
			ApprovalType:         types.StringValue("auto"),
			ResourceID:           types.StringValue("grp-1"),
			ResourceType:         types.StringValue("user_group"),
			TimeBasedAccess:      types.BoolValue(true),
			TTLConfig:            types.StringValue("TTL_CONFIG_FIXED_DURATION"),
			FixedDuration:        types.StringValue("PT1H"),
			MultiSelectDurations: durations,
			VisibleTo:            types.ListNull(types.StringType),
		}

		flow, diags := r.modelToAPI(context.Background(), model)
		requireNoDiags(t, "modelToAPI", diags)
		if flow.FixedDuration != "PT1H" {
			t.Errorf("expected fixed_duration 'PT1H', got %q", flow.FixedDuration)
		}
		if flow.TTLConfig != "TTL_CONFIG_FIXED_DURATION" {
			t.Errorf("expected ttl_config 'TTL_CONFIG_FIXED_DURATION', got %q", flow.TTLConfig)
		}
		if len(flow.MultiSelectDuration) != 2 || flow.MultiSelectDuration[0] != "PT1H" || flow.MultiSelectDuration[1] != "PT8H" {
			t.Errorf("unexpected multi_select_durations: %v", flow.MultiSelectDuration)
		}
	})

	t.Run("unknown durations are left out", func(t *testing.T) {
		model := &ApprovalFlowResourceModel{
			Name:                 types.StringValue("Test"),
			ApprovalType:         types.StringValue("auto"),
			ResourceID:           types.StringValue("grp-1"),
			ResourceType:         types.StringValue("user_group"),
			TTLConfig:            types.StringUnknown(),
			FixedDuration:        types.StringUnknown(),
			MultiSelectDurations: types.ListUnknown(types.StringType),
			Approvers:            types.ListUnknown(approvalFlowApproverType),
		}

		flow, diags := r.modelToAPI(context.Background(), model)
		requireNoDiags(t, "modelToAPI", diags)
		if flow.FixedDuration != "" || flow.TTLConfig != "" || flow.MultiSelectDuration != nil || flow.ApproverResources != nil {
			t.Errorf("expected unknown attributes to be left out, got %+v", flow)
		}
	})

	t.Run("approvers", func(t *testing.T) {
		model := &ApprovalFlowResourceModel{
			Name:         types.StringValue("Test"),
			ApprovalType: types.StringValue("manual"),
			ResourceID:   types.StringValue("grp-1"),
			ResourceType: types.StringValue("user_group"),
			Approvers: testApprovers(
				approvalFlowApproverModel{ResourceType: types.StringValue("user_group"), ResourceID: types.StringValue("ug-approvers"), Order: types.Int64Value(1), RequireAll: types.BoolValue(true)},
				approvalFlowApproverModel{ResourceType: types.StringValue("manager"), ResourceID: types.StringNull(), Order: types.Int64Value(2), RequireAll: types.BoolValue(false)},
			),
		}

		flow, diags := r.modelToAPI(context.Background(), model)
		requireNoDiags(t, "modelToAPI", diags)
		want := []client.ApproverResource{
			{ResourceID: "ug-approvers", ResourceType: "user_group", ResourceOrder: 1, RequireAll: true},
			{ResourceType: "manager", ResourceOrder: 2},
		}
		if len(flow.ApproverResources) != len(want) {
			t.Fatalf("expected %d approvers, got %d", len(want), len(flow.ApproverResources))
		}
		for i := range want {
			if flow.ApproverResources[i] != want[i] {
				t.Errorf("approver %d: expected %+v, got %+v", i, want[i], flow.ApproverResources[i])
			}
		}
	})

	t.Run("visible_to list", func(t *testing.T) {
		elems := []attr.Value{
			types.StringValue("grp-aaa"),
			types.StringValue("grp-bbb"),
		}
		visibleTo, _ := types.ListValue(types.StringType, elems)

		model := &ApprovalFlowResourceModel{
			Name:             types.StringValue("Test"),
			ApprovalType:     types.StringValue("manual"),
			ResourceID:       types.StringValue("grp-1"),
			ResourceType:     types.StringValue("user_group"),
			TimeBasedAccess:  types.BoolValue(false),
			NonAdminApproval: types.BoolValue(false),
			SlackEnabled:     types.BoolValue(false),
			VisibleTo:        visibleTo,
		}

		flow, diags := r.modelToAPI(context.Background(), model)
		requireNoDiags(t, "modelToAPI", diags)
		if len(flow.VisibleTo) != 2 {
			t.Fatalf("expected 2 visible_to entries, got %d", len(flow.VisibleTo))
		}
		if flow.VisibleTo[0].ID != "grp-aaa" {
			t.Errorf("expected first visible_to id 'grp-aaa', got %q", flow.VisibleTo[0].ID)
		}
		if flow.VisibleTo[1].ID != "grp-bbb" {
			t.Errorf("expected second visible_to id 'grp-bbb', got %q", flow.VisibleTo[1].ID)
		}
	})
}

func TestApprovalFlowResource_APIToModel(t *testing.T) {
	r := &ApprovalFlowResource{}

	t.Run("full response", func(t *testing.T) {
		flow := &client.ApprovalFlow{
			ID:                  "flow-1",
			Name:                "Deploy Access",
			Description:         "Access for deploys",
			ApprovalType:        "manual",
			ApproverRequirement: "all",
			Category:            "engineering",
			Status:              "active",
			TimeBasedAccess:     true,
			TTLConfig:           "TTL_CONFIG_FIXED_DURATION",
			FixedDuration:       "PT1H",
			NonAdminApproval:    false,
			ApproverResources: []client.ApproverResource{
				{ResourceID: "ug-approvers", ResourceType: "user_group", ResourceName: "Approvers", ResourceOrder: 1, RequireAll: true},
			},
			SlackEnabled: true,
			Resources: []client.ApprovalFlowResource{
				{ResourceID: "grp-deploy", ResourceType: "user_group"},
			},
			VisibleTo: []client.VisibleToEntry{
				{ID: "grp-vis-1"},
				{ID: "grp-vis-2"},
			},
		}

		var model ApprovalFlowResourceModel
		r.apiToModel(flow, &model)

		if model.Name.ValueString() != "Deploy Access" {
			t.Errorf("expected name 'Deploy Access', got %q", model.Name.ValueString())
		}
		if model.Description.ValueString() != "Access for deploys" {
			t.Errorf("expected description 'Access for deploys', got %q", model.Description.ValueString())
		}
		if model.ResourceID.ValueString() != "grp-deploy" {
			t.Errorf("expected resource_id 'grp-deploy', got %q", model.ResourceID.ValueString())
		}
		if model.ResourceType.ValueString() != "user_group" {
			t.Errorf("expected resource_type 'user_group', got %q", model.ResourceType.ValueString())
		}
		if !model.TimeBasedAccess.ValueBool() {
			t.Error("expected time_based_access true")
		}
		if got := model.FixedDuration.ValueString(); got != "PT1H" {
			t.Errorf("expected fixed_duration 'PT1H', got %q", got)
		}
		if got := model.TTLConfig.ValueString(); got != "TTL_CONFIG_FIXED_DURATION" {
			t.Errorf("expected ttl_config 'TTL_CONFIG_FIXED_DURATION', got %q", got)
		}
		if model.MultiSelectDurations.IsNull() || len(model.MultiSelectDurations.Elements()) != 0 {
			t.Errorf("expected an empty multi_select_durations list, got %v", model.MultiSelectDurations)
		}
		var approvers []approvalFlowApproverModel
		requireNoDiags(t, "approvers", model.Approvers.ElementsAs(context.Background(), &approvers, false))
		if len(approvers) != 1 {
			t.Fatalf("expected 1 approver, got %d", len(approvers))
		}
		if approvers[0].ResourceID.ValueString() != "ug-approvers" || approvers[0].ResourceType.ValueString() != "user_group" ||
			approvers[0].Order.ValueInt64() != 1 || !approvers[0].RequireAll.ValueBool() {
			t.Errorf("unexpected approver: %+v", approvers[0])
		}
		if !model.SlackEnabled.ValueBool() {
			t.Error("expected slack_enabled true")
		}

		var visibleIDs []string
		model.VisibleTo.ElementsAs(context.Background(), &visibleIDs, false)
		if len(visibleIDs) != 2 {
			t.Fatalf("expected 2 visible_to ids, got %d", len(visibleIDs))
		}
		if visibleIDs[0] != "grp-vis-1" || visibleIDs[1] != "grp-vis-2" {
			t.Errorf("unexpected visible_to ids: %v", visibleIDs)
		}
	})

	t.Run("empty description becomes null", func(t *testing.T) {
		flow := &client.ApprovalFlow{
			ID:           "flow-2",
			Name:         "Minimal",
			ApprovalType: "auto",
			Status:       "active",
			Resources: []client.ApprovalFlowResource{
				{ResourceID: "grp-1", ResourceType: "user_group"},
			},
		}

		var model ApprovalFlowResourceModel
		r.apiToModel(flow, &model)

		if !model.Description.IsNull() {
			t.Errorf("expected description to be null, got %q", model.Description.ValueString())
		}
		if !model.FixedDuration.IsNull() || !model.TTLConfig.IsNull() {
			t.Errorf("expected unset durations to be null, got fixed_duration %v, ttl_config %v", model.FixedDuration, model.TTLConfig)
		}
	})

	t.Run("empty visible_to becomes null list", func(t *testing.T) {
		flow := &client.ApprovalFlow{
			ID:           "flow-3",
			Name:         "No Visibility",
			ApprovalType: "manual",
			Status:       "active",
			Resources: []client.ApprovalFlowResource{
				{ResourceID: "grp-1", ResourceType: "user_group"},
			},
		}

		var model ApprovalFlowResourceModel
		r.apiToModel(flow, &model)

		if !model.VisibleTo.IsNull() {
			t.Error("expected visible_to to be null list when empty")
		}
	})
}

func TestApprovalFlowResource_Lifecycle(t *testing.T) {
	ctx := context.Background()
	h := newHarness[ApprovalFlowResourceModel](t, NewApprovalFlowResource())
	visibleTo, _ := types.ListValueFrom(ctx, types.StringType, []string{"ug-1"})

	model := ApprovalFlowResourceModel{
		Name:                types.StringValue("Prod access"),
		Description:         types.StringValue("Request production access"),
		ApprovalType:        types.StringValue("manual"),
		ApproverRequirement: types.StringValue("at_least_one"),
		Category:            types.StringValue("general"),
		ResourceID:          types.StringValue("ug-prod"),
		ResourceType:        types.StringValue("user_group"),
		Status:              types.StringValue("active"),
		TimeBasedAccess:     types.BoolValue(true),
		TTLConfig:           types.StringValue("TTL_CONFIG_FIXED_DURATION"),
		FixedDuration:       types.StringValue("PT1H"),
		// Left to the API, as a configuration that omits it would.
		MultiSelectDurations: types.ListNull(types.StringType),
		NonAdminApproval:     types.BoolValue(false),
		SlackEnabled:         types.BoolValue(false),
		VisibleTo:            visibleTo,
		Approvers: testApprovers(approvalFlowApproverModel{
			ResourceType: types.StringValue("user_group"),
			ResourceID:   types.StringValue("ug-approvers"),
			Order:        types.Int64Value(1),
			RequireAll:   types.BoolValue(false),
		}),
	}
	state := h.create(model)
	id := h.decode(state).ID.ValueString()

	if got := str(h.fake.Get("/approvalflows", id)["fixedDuration"]); got != "PT1H" {
		t.Errorf("expected the API to receive fixedDuration 'PT1H', got %q", got)
	}

	state = h.read(state)
	if got := h.decode(state).ResourceID.ValueString(); got != "ug-prod" {
		t.Errorf("expected resource_id 'ug-prod' after read, got %q", got)
	}
	var gotVisibleTo []string
	h.decode(state).VisibleTo.ElementsAs(ctx, &gotVisibleTo, false)
	if len(gotVisibleTo) != 1 || gotVisibleTo[0] != "ug-1" {
		t.Errorf("expected visible_to [ug-1] after read, got %v", gotVisibleTo)
	}

	model.Status = types.StringValue("inactive")
	state = h.update(state, model)

	imported := h.decode(h.importState(id))
	if got := imported.Status.ValueString(); got != "inactive" {
		t.Errorf("expected imported status 'inactive', got %q", got)
	}
	if got := imported.FixedDuration.ValueString(); got != "PT1H" {
		t.Errorf("expected imported fixed_duration 'PT1H', got %q", got)
	}
	if got := len(imported.Approvers.Elements()); got != 1 {
		t.Errorf("expected 1 imported approver, got %d", got)
	}

	h.delete(state)
	h.requireRemovedAfterDelete(state)
}

// TestApprovalFlowResource_UpdateKeepsUnmanagedFields covers issue #64: an
// edit to one attribute must not change the duration, the approvers, or the
// fields the resource does not model.
func TestApprovalFlowResource_UpdateKeepsUnmanagedFields(t *testing.T) {
	h := newHarness[ApprovalFlowResourceModel](t, NewApprovalFlowResource())

	id := h.fake.Seed("/approvalflows", fakejc.Item{
		"name":                "Prod access",
		"description":         "Before",
		"approvalType":        "manual",
		"approverRequirement": "at_least_one",
		"category":            "general",
		"status":              "active",
		"timeBasedAccess":     true,
		"ttlConfig":           "TTL_CONFIG_FIXED_DURATION",
		"fixedDuration":       "PT1H",
		"multiSelectDuration": []any{},
		"resources":           []any{fakejc.Item{"resourceId": "ug-prod", "resourceType": "user_group"}},
		"approverResources": []any{
			fakejc.Item{"resourceId": "ug-approvers", "resourceType": "user_group", "resourceName": "Approvers", "resourceOrder": 1, "requireAll": true},
		},
		"slackDmEnabled":        true,
		"slackConfig":           []any{fakejc.Item{"slackResourceId": "C123"}},
		"deviceLevelPermission": fakejc.Item{"enabled": true},
	})

	state := h.importState(id)
	if got := h.decode(state).FixedDuration.ValueString(); got != "PT1H" {
		t.Fatalf("expected imported fixed_duration 'PT1H', got %q", got)
	}

	// A configuration that sets only the required attributes and a description.
	model := ApprovalFlowResourceModel{
		Name:                 types.StringValue("Prod access"),
		Description:          types.StringValue("After"),
		ApprovalType:         types.StringValue("manual"),
		ResourceID:           types.StringValue("ug-prod"),
		ResourceType:         types.StringValue("user_group"),
		Status:               types.StringValue("active"),
		TimeBasedAccess:      types.BoolValue(true),
		MultiSelectDurations: types.ListNull(types.StringType),
		VisibleTo:            types.ListNull(types.StringType),
		Approvers:            types.ListNull(approvalFlowApproverType),
	}
	state = h.update(state, model)

	if got := h.decode(state).FixedDuration.ValueString(); got != "PT1H" {
		t.Errorf("expected fixed_duration 'PT1H' in state after update, got %q", got)
	}

	got := h.fake.Get("/approvalflows", id)
	if str(got["description"]) != "After" {
		t.Errorf("expected description 'After', got %v", got["description"])
	}
	if str(got["fixedDuration"]) != "PT1H" {
		t.Errorf("expected fixedDuration to stay 'PT1H', got %v", got["fixedDuration"])
	}
	if str(got["ttlConfig"]) != "TTL_CONFIG_FIXED_DURATION" {
		t.Errorf("expected ttlConfig to be kept, got %v", got["ttlConfig"])
	}
	approvers, _ := got["approverResources"].([]any)
	if len(approvers) != 1 {
		t.Fatalf("expected the approver to be kept, got %v", got["approverResources"])
	}
	if approver, _ := approvers[0].(map[string]any); str(approver["resourceId"]) != "ug-approvers" || approver["requireAll"] != true {
		t.Errorf("unexpected approver after update: %v", approvers[0])
	}
	if got["slackDmEnabled"] != true {
		t.Errorf("expected slackDmEnabled to be kept, got %v", got["slackDmEnabled"])
	}
	if got["slackConfig"] == nil {
		t.Error("expected slackConfig to be kept")
	}
	if got["deviceLevelPermission"] == nil {
		t.Error("expected deviceLevelPermission to be kept")
	}
}

// TestApprovalFlowResource_UpdateWithUnknownDuration covers an update planned
// without a refresh after the state upgrade, when the new attributes are still
// null in state and therefore unknown in the plan.
func TestApprovalFlowResource_UpdateWithUnknownDuration(t *testing.T) {
	h := newHarness[ApprovalFlowResourceModel](t, NewApprovalFlowResource())

	id := h.fake.Seed("/approvalflows", fakejc.Item{
		"name": "Prod access", "approvalType": "manual", "status": "active",
		"timeBasedAccess": true, "ttlConfig": "TTL_CONFIG_FIXED_DURATION", "fixedDuration": "PT1H",
		"resources": []any{fakejc.Item{"resourceId": "ug-prod", "resourceType": "user_group"}},
	})

	model := ApprovalFlowResourceModel{
		ID:                   types.StringValue(id),
		Name:                 types.StringValue("Prod access"),
		Description:          types.StringValue("After"),
		ApprovalType:         types.StringValue("manual"),
		ResourceID:           types.StringValue("ug-prod"),
		ResourceType:         types.StringValue("user_group"),
		Status:               types.StringValue("active"),
		TimeBasedAccess:      types.BoolValue(true),
		TTLConfig:            types.StringUnknown(),
		FixedDuration:        types.StringUnknown(),
		MultiSelectDurations: types.ListUnknown(types.StringType),
		NonAdminApproval:     types.BoolValue(false),
		SlackEnabled:         types.BoolValue(false),
		VisibleTo:            types.ListNull(types.StringType),
		Approvers:            types.ListUnknown(approvalFlowApproverType),
	}
	plan := tfsdk.Plan{Schema: h.schema, Raw: h.raw(model)}
	prior := tfsdk.State{Schema: h.schema, Raw: h.raw(ApprovalFlowResourceModel{
		ID:                   types.StringValue(id),
		MultiSelectDurations: types.ListNull(types.StringType),
		VisibleTo:            types.ListNull(types.StringType),
		Approvers:            types.ListNull(approvalFlowApproverType),
	})}

	resp := resource.UpdateResponse{State: prior}
	h.r.Update(h.ctx, resource.UpdateRequest{Plan: plan, State: prior}, &resp)
	requireNoDiags(t, "update", resp.Diagnostics)
	requireFullyKnown(t, "update", resp.State)

	if got := h.decode(resp.State).FixedDuration.ValueString(); got != "PT1H" {
		t.Errorf("expected fixed_duration 'PT1H' in state, got %q", got)
	}
	if got := str(h.fake.Get("/approvalflows", id)["fixedDuration"]); got != "PT1H" {
		t.Errorf("expected fixedDuration to stay 'PT1H', got %q", got)
	}
}

func TestApprovalFlowResource_CreateWithDefaults(t *testing.T) {
	h := newHarness[ApprovalFlowResourceModel](t, NewApprovalFlowResource())

	// Every optional computed attribute is left out, so each is unknown in the
	// plan and has to be known once Create returns.
	state := h.create(ApprovalFlowResourceModel{
		Name:                 types.StringValue("Minimal"),
		ApprovalType:         types.StringValue("auto"),
		ResourceID:           types.StringValue("ug-1"),
		ResourceType:         types.StringValue("user_group"),
		MultiSelectDurations: types.ListNull(types.StringType),
		VisibleTo:            types.ListNull(types.StringType),
		Approvers:            types.ListNull(approvalFlowApproverType),
	})

	got := h.decode(state)
	if !got.FixedDuration.IsNull() {
		t.Errorf("expected fixed_duration to be null, got %q", got.FixedDuration.ValueString())
	}
	if _, sent := h.fake.Get("/approvalflows", got.ID.ValueString())["fixedDuration"]; sent {
		t.Error("expected no fixedDuration to be sent when none is configured")
	}
}

func TestApprovalFlowResource_ValidateConfig(t *testing.T) {
	h := newHarness[ApprovalFlowResourceModel](t, NewApprovalFlowResource())
	r, ok := h.r.(resource.ResourceWithValidateConfig)
	if !ok {
		t.Fatal("resource does not implement ResourceWithValidateConfig")
	}

	tests := []struct {
		name      string
		fixed     types.String
		durations []string
		wantError bool
	}{
		{name: "unset", fixed: types.StringNull()},
		{name: "one hour", fixed: types.StringValue("PT1H")},
		{name: "one day", fixed: types.StringValue("P1D")},
		{name: "day and time", fixed: types.StringValue("P1DT12H30M")},
		{name: "weeks", fixed: types.StringValue("P2W")},
		{name: "valid choices", fixed: types.StringNull(), durations: []string{"PT1H", "PT8H"}},
		{name: "leftover boolean", fixed: types.StringValue("true"), wantError: true},
		{name: "empty", fixed: types.StringValue(""), wantError: true},
		{name: "designator only", fixed: types.StringValue("P"), wantError: true},
		{name: "dangling time designator", fixed: types.StringValue("P1DT"), wantError: true},
		{name: "plain number", fixed: types.StringValue("3600"), wantError: true},
		{name: "invalid choice", fixed: types.StringNull(), durations: []string{"PT1H", "1h"}, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			durations := types.ListNull(types.StringType)
			if tt.durations != nil {
				durations, _ = types.ListValueFrom(h.ctx, types.StringType, tt.durations)
			}
			config := h.config(ApprovalFlowResourceModel{
				Name:                 types.StringValue("Test"),
				ApprovalType:         types.StringValue("auto"),
				ResourceID:           types.StringValue("ug-1"),
				ResourceType:         types.StringValue("user_group"),
				FixedDuration:        tt.fixed,
				MultiSelectDurations: durations,
				VisibleTo:            types.ListNull(types.StringType),
				Approvers:            types.ListNull(approvalFlowApproverType),
			})

			var resp resource.ValidateConfigResponse
			r.ValidateConfig(h.ctx, resource.ValidateConfigRequest{Config: config}, &resp)
			if got := resp.Diagnostics.HasError(); got != tt.wantError {
				t.Errorf("expected error %v, got %v: %v", tt.wantError, got, resp.Diagnostics)
			}
		})
	}
}

func TestApprovalFlowResource_UpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	h := newHarness[ApprovalFlowResourceModel](t, NewApprovalFlowResource())
	r, ok := h.r.(resource.ResourceWithUpgradeState)
	if !ok {
		t.Fatal("resource does not implement ResourceWithUpgradeState")
	}
	upgrader, ok := r.UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("expected a state upgrader for schema version 0")
	}

	prior := tfsdk.State{
		Schema: *upgrader.PriorSchema,
		Raw:    tftypes.NewValue(upgrader.PriorSchema.Type().TerraformType(ctx), nil),
	}
	visibleTo, _ := types.ListValueFrom(ctx, types.StringType, []string{"ug-1"})
	requireNoDiags(t, "encode prior state", prior.Set(ctx, &approvalFlowResourceModelV0{
		ID:                  types.StringValue("flow-1"),
		Name:                types.StringValue("Prod access"),
		Description:         types.StringNull(),
		ApprovalType:        types.StringValue("manual"),
		ApproverRequirement: types.StringValue("at_least_one"),
		Category:            types.StringValue("general"),
		ResourceID:          types.StringValue("ug-prod"),
		ResourceType:        types.StringValue("user_group"),
		Status:              types.StringValue("active"),
		TimeBasedAccess:     types.BoolValue(true),
		FixedDuration:       types.BoolValue(true),
		NonAdminApproval:    types.BoolValue(false),
		SlackEnabled:        types.BoolValue(true),
		VisibleTo:           visibleTo,
	}))

	resp := resource.UpgradeStateResponse{State: h.emptyState()}
	upgrader.StateUpgrader(ctx, resource.UpgradeStateRequest{State: &prior}, &resp)
	requireNoDiags(t, "upgrade state", resp.Diagnostics)

	got := h.decode(resp.State)
	if got.ID.ValueString() != "flow-1" || got.Name.ValueString() != "Prod access" || got.ResourceID.ValueString() != "ug-prod" {
		t.Errorf("expected existing attributes to be carried over, got %+v", got)
	}
	if !got.TimeBasedAccess.ValueBool() || !got.SlackEnabled.ValueBool() {
		t.Errorf("expected booleans to be carried over, got %+v", got)
	}
	if len(got.VisibleTo.Elements()) != 1 {
		t.Errorf("expected visible_to to be carried over, got %v", got.VisibleTo)
	}
	// The old boolean says nothing about the real duration; a refresh fills it in.
	if !got.FixedDuration.IsNull() {
		t.Errorf("expected fixed_duration to be null after upgrade, got %q", got.FixedDuration.ValueString())
	}
	if !got.TTLConfig.IsNull() || !got.MultiSelectDurations.IsNull() || !got.Approvers.IsNull() {
		t.Errorf("expected the new attributes to be null after upgrade, got %+v", got)
	}

	// The refresh that follows the upgrade reads the real duration.
	h.fake.Seed("/approvalflows", fakejc.Item{
		"id": "flow-1", "name": "Prod access", "approvalType": "manual", "status": "active",
		"timeBasedAccess": true, "fixedDuration": "PT1H",
		"resources": []any{fakejc.Item{"resourceId": "ug-prod", "resourceType": "user_group"}},
	})
	if got := h.decode(h.read(resp.State)).FixedDuration.ValueString(); got != "PT1H" {
		t.Errorf("expected fixed_duration 'PT1H' after refresh, got %q", got)
	}
}

func testApprovers(approvers ...approvalFlowApproverModel) types.List {
	l, diags := types.ListValueFrom(context.Background(), approvalFlowApproverType, approvers)
	if diags.HasError() {
		panic(diags)
	}
	return l
}

func str(v any) string {
	s, _ := v.(string)
	return s
}
