// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &AutomationVariableAssociationResource{}
var _ resource.ResourceWithImportState = &AutomationVariableAssociationResource{}

// automationVariableTargetCommand is the target type in the composite ID.
// Commands are the only target the API supports.
const automationVariableTargetCommand = "command"

type AutomationVariableAssociationResource struct {
	client *client.Client
}

type AutomationVariableAssociationResourceModel struct {
	ID         types.String `tfsdk:"id"`
	VariableID types.String `tfsdk:"variable_id"`
	CommandID  types.String `tfsdk:"command_id"`
}

func NewAutomationVariableAssociationResource() resource.Resource {
	return &AutomationVariableAssociationResource{}
}

func (r *AutomationVariableAssociationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation_variable_association"
}

func (r *AutomationVariableAssociationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Associates a JumpCloud automation variable with a command. " +
			"JumpCloud does not create the association from the `{{name}}` placeholders in the command's script.\n\n" +
			"~> This resource uses an API that JumpCloud has not published. It may change without notice.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite ID in the format variable_id/command/command_id.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"variable_id": schema.StringAttribute{
				Description: "The ID of the automation variable.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"command_id": schema.StringAttribute{
				Description: "The ID of the command.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *AutomationVariableAssociationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AutomationVariableAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AutomationVariableAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.AddAutomationVariableCommand(ctx, plan.VariableID.ValueString(), plan.CommandID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating automation variable association", err.Error())
		return
	}

	plan.ID = types.StringValue(fmt.Sprintf("%s/%s/%s", plan.VariableID.ValueString(), automationVariableTargetCommand, plan.CommandID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AutomationVariableAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AutomationVariableAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	commandIDs, err := r.client.GetAutomationVariableCommandIDs(ctx, state.VariableID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading automation variable association", err.Error())
		return
	}

	if !slices.Contains(commandIDs, state.CommandID.ValueString()) {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AutomationVariableAssociationResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update not supported", "Automation variable associations cannot be updated in place. Delete and recreate instead.")
}

func (r *AutomationVariableAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AutomationVariableAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.RemoveAutomationVariableCommand(ctx, state.VariableID.ValueString(), state.CommandID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error removing automation variable association", err.Error())
		return
	}
}

func (r *AutomationVariableAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] != automationVariableTargetCommand || parts[2] == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected format: variable_id/command/command_id, got: %s", req.ID))
		return
	}

	state := AutomationVariableAssociationResourceModel{
		ID:         types.StringValue(req.ID),
		VariableID: types.StringValue(parts[0]),
		CommandID:  types.StringValue(parts[2]),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
