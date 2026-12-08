// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &ApprovalFlowResource{}
var _ resource.ResourceWithImportState = &ApprovalFlowResource{}
var _ resource.ResourceWithUpgradeState = &ApprovalFlowResource{}
var _ resource.ResourceWithValidateConfig = &ApprovalFlowResource{}

// iso8601Duration matches the ISO 8601 durations the JumpCloud API uses for
// time-based access, such as PT1H, P1D or P1DT12H.
var iso8601Duration = regexp.MustCompile(`^P(\d+W|(\d+Y)?(\d+M)?(\d+D)?(T(\d+H)?(\d+M)?(\d+S)?)?)$`)

func isISO8601Duration(s string) bool {
	return iso8601Duration.MatchString(s) && s != "P" && !strings.HasSuffix(s, "T")
}

var approvalFlowApproverAttrTypes = map[string]attr.Type{
	"resource_type": types.StringType,
	"resource_id":   types.StringType,
	"order":         types.Int64Type,
	"require_all":   types.BoolType,
}

var approvalFlowApproverType = types.ObjectType{AttrTypes: approvalFlowApproverAttrTypes}

type ApprovalFlowResource struct {
	client *client.Client
}

type ApprovalFlowResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	ApprovalType         types.String `tfsdk:"approval_type"`
	ApproverRequirement  types.String `tfsdk:"approver_requirement"`
	Category             types.String `tfsdk:"category"`
	ResourceID           types.String `tfsdk:"resource_id"`
	ResourceType         types.String `tfsdk:"resource_type"`
	Status               types.String `tfsdk:"status"`
	TimeBasedAccess      types.Bool   `tfsdk:"time_based_access"`
	TTLConfig            types.String `tfsdk:"ttl_config"`
	FixedDuration        types.String `tfsdk:"fixed_duration"`
	MultiSelectDurations types.List   `tfsdk:"multi_select_durations"`
	NonAdminApproval     types.Bool   `tfsdk:"non_admin_approval"`
	SlackEnabled         types.Bool   `tfsdk:"slack_enabled"`
	VisibleTo            types.List   `tfsdk:"visible_to"`
	Approvers            types.List   `tfsdk:"approvers"`
}

type approvalFlowApproverModel struct {
	ResourceType types.String `tfsdk:"resource_type"`
	ResourceID   types.String `tfsdk:"resource_id"`
	Order        types.Int64  `tfsdk:"order"`
	RequireAll   types.Bool   `tfsdk:"require_all"`
}

func NewApprovalFlowResource() resource.Resource {
	return &ApprovalFlowResource{}
}

func (r *ApprovalFlowResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_approval_flow"
}

func (r *ApprovalFlowResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:     1,
		Description: "Manages a JumpCloud access request approval flow.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the approval flow.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the approval flow.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the approval flow.",
				Optional:    true,
			},
			"approval_type": schema.StringAttribute{
				Description: "The type of approval: manual or auto.",
				Required:    true,
			},
			"approver_requirement": schema.StringAttribute{
				Description: "Approver requirement: at_least_one or all.",
				Optional:    true,
				Computed:    true,
			},
			"category": schema.StringAttribute{
				Description: "The category of the approval flow.",
				Optional:    true,
				Computed:    true,
			},
			"resource_id": schema.StringAttribute{
				Description: "The ID of the resource this flow grants access to (e.g. a user group ID).",
				Required:    true,
			},
			"resource_type": schema.StringAttribute{
				Description: "The type of the resource (e.g. user_group).",
				Required:    true,
			},
			"status": schema.StringAttribute{
				Description: "Status of the approval flow: active or inactive.",
				Optional:    true,
			},
			"time_based_access": schema.BoolAttribute{
				Description: "Whether access is time-limited.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"ttl_config": schema.StringAttribute{
				Description: "How the access duration is chosen when `time_based_access` is true, as the JumpCloud API names it (for example `TTL_CONFIG_FIXED_DURATION`). Omit to keep the value JumpCloud holds.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"fixed_duration": schema.StringAttribute{
				Description: "How long access is granted for, as an ISO 8601 duration (for example `PT1H` for one hour or `P1D` for one day). Omit to keep the value JumpCloud holds.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"multi_select_durations": schema.ListAttribute{
				Description: "The durations a requester can choose from, as ISO 8601 durations. Omit to keep the value JumpCloud holds.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"non_admin_approval": schema.BoolAttribute{
				Description: "Whether non-admin users can approve requests.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"slack_enabled": schema.BoolAttribute{
				Description: "Whether Slack notifications are enabled.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"visible_to": schema.ListAttribute{
				Description: "List of group IDs that can see and submit this approval flow.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"approvers": schema.ListNestedAttribute{
				Description: "Who approves requests made through this flow. Omit to keep the approvers JumpCloud holds.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"resource_type": schema.StringAttribute{
							Description: "The type of approver, as the JumpCloud API names it (for example a user or a user group).",
							Required:    true,
						},
						"resource_id": schema.StringAttribute{
							Description: "The ID of the approving user or user group. Leave unset for approver types that have no ID, such as the requester's manager.",
							Optional:    true,
						},
						"order": schema.Int64Attribute{
							Description: "The position of this approver in the approval sequence.",
							Optional:    true,
							Computed:    true,
							Default:     int64default.StaticInt64(0),
						},
						"require_all": schema.BoolAttribute{
							Description: "Whether every member of an approving group must approve.",
							Optional:    true,
							Computed:    true,
							Default:     booldefault.StaticBool(false),
						},
					},
				},
			},
		},
	}
}

// ValidateConfig rejects durations that are not ISO 8601. Terraform converts a
// leftover `fixed_duration = true` from schema version 0 to the string "true",
// which would otherwise reach the API.
func (r *ApprovalFlowResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config ApprovalFlowResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	const detail = "%q is not an ISO 8601 duration. Use a value such as \"PT1H\" (one hour) or \"P1D\" (one day)."

	if !config.FixedDuration.IsNull() && !config.FixedDuration.IsUnknown() {
		if v := config.FixedDuration.ValueString(); !isISO8601Duration(v) {
			resp.Diagnostics.AddAttributeError(path.Root("fixed_duration"), "Invalid duration", fmt.Sprintf(detail, v))
		}
	}

	if config.MultiSelectDurations.IsNull() || config.MultiSelectDurations.IsUnknown() {
		return
	}
	for i, elem := range config.MultiSelectDurations.Elements() {
		s, ok := elem.(types.String)
		if !ok || s.IsNull() || s.IsUnknown() {
			continue
		}
		if !isISO8601Duration(s.ValueString()) {
			resp.Diagnostics.AddAttributeError(path.Root("multi_select_durations").AtListIndex(i), "Invalid duration", fmt.Sprintf(detail, s.ValueString()))
		}
	}
}

// approvalFlowResourceModelV0 is the state written by schema version 0, in
// which fixed_duration was a boolean.
type approvalFlowResourceModelV0 struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	ApprovalType        types.String `tfsdk:"approval_type"`
	ApproverRequirement types.String `tfsdk:"approver_requirement"`
	Category            types.String `tfsdk:"category"`
	ResourceID          types.String `tfsdk:"resource_id"`
	ResourceType        types.String `tfsdk:"resource_type"`
	Status              types.String `tfsdk:"status"`
	TimeBasedAccess     types.Bool   `tfsdk:"time_based_access"`
	FixedDuration       types.Bool   `tfsdk:"fixed_duration"`
	NonAdminApproval    types.Bool   `tfsdk:"non_admin_approval"`
	SlackEnabled        types.Bool   `tfsdk:"slack_enabled"`
	VisibleTo           types.List   `tfsdk:"visible_to"`
}

func (r *ApprovalFlowResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &schema.Schema{
				Attributes: map[string]schema.Attribute{
					"id":                   schema.StringAttribute{Computed: true},
					"name":                 schema.StringAttribute{Required: true},
					"description":          schema.StringAttribute{Optional: true},
					"approval_type":        schema.StringAttribute{Required: true},
					"approver_requirement": schema.StringAttribute{Optional: true, Computed: true},
					"category":             schema.StringAttribute{Optional: true, Computed: true},
					"resource_id":          schema.StringAttribute{Required: true},
					"resource_type":        schema.StringAttribute{Required: true},
					"status":               schema.StringAttribute{Optional: true},
					"time_based_access":    schema.BoolAttribute{Optional: true, Computed: true},
					"fixed_duration":       schema.BoolAttribute{Optional: true, Computed: true},
					"non_admin_approval":   schema.BoolAttribute{Optional: true, Computed: true},
					"slack_enabled":        schema.BoolAttribute{Optional: true, Computed: true},
					"visible_to":           schema.ListAttribute{Optional: true, ElementType: types.StringType},
				},
			},
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var prior approvalFlowResourceModelV0
				resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
				if resp.Diagnostics.HasError() {
					return
				}

				// The old boolean never recorded the real duration, so the new
				// attributes start out null and the next refresh fills them in
				// from the API.
				upgraded := ApprovalFlowResourceModel{
					ID:                   prior.ID,
					Name:                 prior.Name,
					Description:          prior.Description,
					ApprovalType:         prior.ApprovalType,
					ApproverRequirement:  prior.ApproverRequirement,
					Category:             prior.Category,
					ResourceID:           prior.ResourceID,
					ResourceType:         prior.ResourceType,
					Status:               prior.Status,
					TimeBasedAccess:      prior.TimeBasedAccess,
					TTLConfig:            types.StringNull(),
					FixedDuration:        types.StringNull(),
					MultiSelectDurations: types.ListNull(types.StringType),
					NonAdminApproval:     prior.NonAdminApproval,
					SlackEnabled:         prior.SlackEnabled,
					VisibleTo:            prior.VisibleTo,
					Approvers:            types.ListNull(approvalFlowApproverType),
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, &upgraded)...)
			},
		},
	}
}

func (r *ApprovalFlowResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "Expected *client.Client")
		return
	}
	r.client = c
}

func (r *ApprovalFlowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ApprovalFlowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	flow, diags := r.modelToAPI(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateApprovalFlow(ctx, flow)
	if err != nil {
		resp.Diagnostics.AddError("Error creating approval flow", err.Error())
		return
	}

	plan.ID = types.StringValue(created.ID)
	r.fillUnknowns(&plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ApprovalFlowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ApprovalFlowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	flow, err := r.client.GetApprovalFlow(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading approval flow", err.Error())
		return
	}

	r.apiToModel(flow, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ApprovalFlowResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ApprovalFlowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state ApprovalFlowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The PUT replaces the whole flow. Read it first so that attributes the
	// configuration leaves to JumpCloud, and fields this resource does not
	// model, are sent back unchanged instead of being dropped.
	current, err := r.client.GetApprovalFlow(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating approval flow", fmt.Sprintf("Cannot read the current approval flow: %s", err))
		return
	}
	r.fillUnknowns(&plan, current)

	flow, diags := r.modelToAPI(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	flow.DeviceLevelPerm = current.DeviceLevelPerm
	flow.IconColor = current.IconColor
	flow.IconURL = current.IconURL
	flow.SlackConfig = current.SlackConfig
	flow.SlackDMEnabled = current.SlackDMEnabled

	_, err = r.client.UpdateApprovalFlow(ctx, state.ID.ValueString(), flow)
	if err != nil {
		resp.Diagnostics.AddError("Error updating approval flow", err.Error())
		return
	}

	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ApprovalFlowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ApprovalFlowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteApprovalFlow(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting approval flow", err.Error())
		return
	}
}

func (r *ApprovalFlowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	flow, err := r.client.GetApprovalFlow(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing approval flow", fmt.Sprintf("Cannot read approval flow %s: %s", req.ID, err))
		return
	}

	var state ApprovalFlowResourceModel
	state.ID = types.StringValue(flow.ID)
	r.apiToModel(flow, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// fillUnknowns replaces the computed attributes the plan left unknown with the
// values the API holds for flow.
func (r *ApprovalFlowResource) fillUnknowns(plan *ApprovalFlowResourceModel, flow *client.ApprovalFlow) {
	var api ApprovalFlowResourceModel
	r.apiToModel(flow, &api)

	if plan.ApproverRequirement.IsUnknown() {
		plan.ApproverRequirement = api.ApproverRequirement
	}
	if plan.Category.IsUnknown() {
		plan.Category = api.Category
	}
	if plan.TTLConfig.IsUnknown() {
		plan.TTLConfig = api.TTLConfig
	}
	if plan.FixedDuration.IsUnknown() {
		plan.FixedDuration = api.FixedDuration
	}
	if plan.MultiSelectDurations.IsUnknown() {
		plan.MultiSelectDurations = api.MultiSelectDurations
	}
	if plan.Approvers.IsUnknown() {
		plan.Approvers = api.Approvers
	}
}

func (r *ApprovalFlowResource) modelToAPI(ctx context.Context, model *ApprovalFlowResourceModel) (*client.ApprovalFlow, diag.Diagnostics) {
	var diags diag.Diagnostics
	flow := &client.ApprovalFlow{
		Name:                model.Name.ValueString(),
		Description:         model.Description.ValueString(),
		ApprovalType:        model.ApprovalType.ValueString(),
		ApproverRequirement: model.ApproverRequirement.ValueString(),
		Category:            model.Category.ValueString(),
		ResourceID:          model.ResourceID.ValueString(),
		ResourceType:        model.ResourceType.ValueString(),
		Status:              model.Status.ValueString(),
		TimeBasedAccess:     model.TimeBasedAccess.ValueBool(),
		TTLConfig:           model.TTLConfig.ValueString(),
		FixedDuration:       model.FixedDuration.ValueString(),
		NonAdminApproval:    model.NonAdminApproval.ValueBool(),
		SlackEnabled:        model.SlackEnabled.ValueBool(),
	}

	if !model.MultiSelectDurations.IsNull() && !model.MultiSelectDurations.IsUnknown() {
		diags.Append(model.MultiSelectDurations.ElementsAs(ctx, &flow.MultiSelectDuration, false)...)
	}

	if !model.Approvers.IsNull() && !model.Approvers.IsUnknown() {
		var approvers []approvalFlowApproverModel
		diags.Append(model.Approvers.ElementsAs(ctx, &approvers, false)...)
		flow.ApproverResources = make([]client.ApproverResource, len(approvers))
		for i, a := range approvers {
			flow.ApproverResources[i] = client.ApproverResource{
				ResourceID:    a.ResourceID.ValueString(),
				ResourceType:  a.ResourceType.ValueString(),
				ResourceOrder: int(a.Order.ValueInt64()),
				RequireAll:    a.RequireAll.ValueBool(),
			}
		}
	}

	if !model.VisibleTo.IsNull() {
		var visibleToIDs []string
		diags.Append(model.VisibleTo.ElementsAs(ctx, &visibleToIDs, false)...)
		entries := make(client.VisibleToEntries, len(visibleToIDs))
		for i, id := range visibleToIDs {
			entries[i] = client.VisibleToEntry{ID: id}
		}
		flow.VisibleTo = entries
	}

	return flow, diags
}

func (r *ApprovalFlowResource) apiToModel(flow *client.ApprovalFlow, model *ApprovalFlowResourceModel) {
	model.Name = types.StringValue(flow.Name)
	if flow.Description != "" {
		model.Description = types.StringValue(flow.Description)
	} else {
		model.Description = types.StringNull()
	}
	model.ApprovalType = types.StringValue(flow.ApprovalType)
	if flow.ApproverRequirement != "" {
		model.ApproverRequirement = types.StringValue(flow.ApproverRequirement)
	}
	if flow.Category != "" {
		model.Category = types.StringValue(flow.Category)
	}
	model.ResourceID = types.StringValue(flow.GetResourceID())
	model.ResourceType = types.StringValue(flow.GetResourceType())
	model.Status = types.StringValue(flow.Status)
	model.TimeBasedAccess = types.BoolValue(flow.TimeBasedAccess)
	model.TTLConfig = stringOrNull(flow.TTLConfig)
	model.FixedDuration = stringOrNull(flow.FixedDuration)

	durations := make([]attr.Value, len(flow.MultiSelectDuration))
	for i, d := range flow.MultiSelectDuration {
		durations[i] = types.StringValue(d)
	}
	model.MultiSelectDurations = types.ListValueMust(types.StringType, durations)

	approvers := make([]attr.Value, len(flow.ApproverResources))
	for i, a := range flow.ApproverResources {
		approvers[i] = types.ObjectValueMust(approvalFlowApproverAttrTypes, map[string]attr.Value{
			"resource_type": types.StringValue(a.ResourceType),
			"resource_id":   stringOrNull(a.ResourceID),
			"order":         types.Int64Value(int64(a.ResourceOrder)),
			"require_all":   types.BoolValue(a.RequireAll),
		})
	}
	model.Approvers = types.ListValueMust(approvalFlowApproverType, approvers)
	model.NonAdminApproval = types.BoolValue(flow.NonAdminApproval)
	model.SlackEnabled = types.BoolValue(flow.SlackEnabled)

	visibleIDs := flow.GetVisibleToIDs()
	if len(visibleIDs) > 0 {
		elems := make([]attr.Value, len(visibleIDs))
		for i, v := range visibleIDs {
			elems[i] = types.StringValue(v)
		}
		model.VisibleTo, _ = types.ListValue(types.StringType, elems)
	} else {
		model.VisibleTo = types.ListNull(types.StringType)
	}
}
