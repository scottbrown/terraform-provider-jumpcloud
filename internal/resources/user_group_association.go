// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &UserGroupAssociationResource{}
var _ resource.ResourceWithImportState = &UserGroupAssociationResource{}

type UserGroupAssociationResource struct {
	client *client.Client
}

type UserGroupAssociationResourceModel struct {
	ID          types.String `tfsdk:"id"`
	UserGroupID types.String `tfsdk:"user_group_id"`
	TargetType  types.String `tfsdk:"target_type"`
	TargetID    types.String `tfsdk:"target_id"`
}

func NewUserGroupAssociationResource() resource.Resource {
	return &UserGroupAssociationResource{}
}

func (r *UserGroupAssociationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_group_association"
}

func (r *UserGroupAssociationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Associates a JumpCloud user group with a system, system group, directory, LDAP or RADIUS server, application, IdP routing policy or password manager item. Every member of the group gets access to the target.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite ID in the format user_group_id/target_type/target_id.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"user_group_id": schema.StringAttribute{
				Description: "The ID of the user group.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"target_type": schema.StringAttribute{
				Description: "The type of target: " + strings.Join(userGraphTargetTypes, ", ") + ".",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					oneOfValidator{values: userGraphTargetTypes},
				},
			},
			"target_id": schema.StringAttribute{
				Description: "The ID of the target.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *UserGroupAssociationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *UserGroupAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserGroupAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	assoc := &client.GraphAssociation{
		ID:   plan.TargetID.ValueString(),
		Type: plan.TargetType.ValueString(),
	}
	if err := r.client.AddUserGroupAssociation(ctx, plan.UserGroupID.ValueString(), assoc); err != nil {
		resp.Diagnostics.AddError("Error creating user group association", err.Error())
		return
	}

	plan.ID = types.StringValue(fmt.Sprintf("%s/%s/%s", plan.UserGroupID.ValueString(), plan.TargetType.ValueString(), plan.TargetID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserGroupAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserGroupAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	assocs, err := r.client.GetUserGroupAssociations(ctx, state.UserGroupID.ValueString(), state.TargetType.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading user group association", err.Error())
		return
	}

	if findGraphAssociation(assocs, state.TargetType.ValueString(), state.TargetID.ValueString()) == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *UserGroupAssociationResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update not supported", "User group associations cannot be updated in place. Delete and recreate instead.")
}

func (r *UserGroupAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserGroupAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	assoc := &client.GraphAssociation{
		ID:   state.TargetID.ValueString(),
		Type: state.TargetType.ValueString(),
	}
	if err := r.client.RemoveUserGroupAssociation(ctx, state.UserGroupID.ValueString(), assoc); err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error removing user group association", err.Error())
	}
}

func (r *UserGroupAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	groupID, targetType, targetID, err := parseAssociationID(req.ID, "user_group_id", userGraphTargetTypes)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}

	state := UserGroupAssociationResourceModel{
		ID:          types.StringValue(req.ID),
		UserGroupID: types.StringValue(groupID),
		TargetType:  types.StringValue(targetType),
		TargetID:    types.StringValue(targetID),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// findGraphAssociation returns the association with targetType and targetID,
// or nil when there is none.
func findGraphAssociation(assocs []client.GraphAssociation, targetType, targetID string) *client.GraphAssociation {
	for i := range assocs {
		if assocs[i].ID == targetID && assocs[i].Type == targetType {
			return &assocs[i]
		}
	}
	return nil
}
