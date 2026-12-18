// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &UserAssociationResource{}
var _ resource.ResourceWithImportState = &UserAssociationResource{}
var _ resource.ResourceWithValidateConfig = &UserAssociationResource{}

type UserAssociationResource struct {
	client *client.Client
}

type UserAssociationResourceModel struct {
	ID         types.String              `tfsdk:"id"`
	UserID     types.String              `tfsdk:"user_id"`
	TargetType types.String              `tfsdk:"target_type"`
	TargetID   types.String              `tfsdk:"target_id"`
	Sudo       *UserAssociationSudoModel `tfsdk:"sudo"`
}

type UserAssociationSudoModel struct {
	Enabled         types.Bool `tfsdk:"enabled"`
	WithoutPassword types.Bool `tfsdk:"without_password"`
}

// sudoTargetTypes are the target types that take the sudo attribute.
var sudoTargetTypes = []string{"system", "system_group"}

func NewUserAssociationResource() resource.Resource {
	return &UserAssociationResource{}
}

func (r *UserAssociationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_association"
}

func (r *UserAssociationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Associates a single JumpCloud user directly, without a user group, with a system, system group, directory, LDAP or RADIUS server, application, IdP routing policy or password manager item.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite ID in the format user_id/target_type/target_id.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"user_id": schema.StringAttribute{
				Description: "The ID of the user.",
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
			"sudo": schema.SingleNestedAttribute{
				Description: "Administrator (sudo) permissions for the user on the target. Only for a system or system_group target. Changing it replaces the association, which removes the user's access to the target and then grants it again.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Description: "Whether the user has sudo permissions on the target.",
						Required:    true,
					},
					"without_password": schema.BoolAttribute{
						Description: "Whether sudo works without a password. Requires enabled to be true.",
						Required:    true,
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *UserAssociationResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config UserAssociationResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.Sudo == nil {
		return
	}

	if !config.TargetType.IsUnknown() && !config.TargetType.IsNull() {
		targetType := config.TargetType.ValueString()
		if !slices.Contains(sudoTargetTypes, targetType) {
			resp.Diagnostics.AddAttributeError(path.Root("sudo"), "sudo not allowed for this target type",
				fmt.Sprintf("sudo can be set only when target_type is system or system_group, got %q.", targetType))
		}
	}

	if config.Sudo.WithoutPassword.ValueBool() && !config.Sudo.Enabled.IsUnknown() && !config.Sudo.Enabled.ValueBool() {
		resp.Diagnostics.AddAttributeError(path.Root("sudo").AtName("without_password"), "without_password requires enabled",
			"sudo.without_password can be true only when sudo.enabled is true.")
	}
}

func (r *UserAssociationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *UserAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	assoc := &client.GraphAssociation{
		ID:   plan.TargetID.ValueString(),
		Type: plan.TargetType.ValueString(),
	}
	if plan.Sudo != nil {
		assoc.Sudo = &client.AssociationSudo{
			Enabled:         plan.Sudo.Enabled.ValueBool(),
			WithoutPassword: plan.Sudo.WithoutPassword.ValueBool(),
		}
	}
	if err := r.client.AddUserAssociation(ctx, plan.UserID.ValueString(), assoc); err != nil {
		resp.Diagnostics.AddError("Error creating user association", err.Error())
		return
	}

	plan.ID = types.StringValue(fmt.Sprintf("%s/%s/%s", plan.UserID.ValueString(), plan.TargetType.ValueString(), plan.TargetID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	assocs, err := r.client.GetUserAssociations(ctx, state.UserID.ValueString(), state.TargetType.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading user association", err.Error())
		return
	}

	found := findGraphAssociation(assocs, state.TargetType.ValueString(), state.TargetID.ValueString())
	if found == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Sudo = sudoFromAPI(found.Sudo, state.Sudo)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// sudoFromAPI returns the sudo value to store after a read. When the API
// returns no sudo attribute, the prior value is kept, because the read cannot
// tell it apart from an attribute the API leaves out. A sudo attribute with
// both flags false is the same as none, so it stays null when it was null.
func sudoFromAPI(api *client.AssociationSudo, prior *UserAssociationSudoModel) *UserAssociationSudoModel {
	if api == nil {
		return prior
	}
	if !api.Enabled && !api.WithoutPassword && prior == nil {
		return nil
	}
	return &UserAssociationSudoModel{
		Enabled:         types.BoolValue(api.Enabled),
		WithoutPassword: types.BoolValue(api.WithoutPassword),
	}
}

func (r *UserAssociationResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update not supported", "User associations cannot be updated in place. Delete and recreate instead.")
}

func (r *UserAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	assoc := &client.GraphAssociation{
		ID:   state.TargetID.ValueString(),
		Type: state.TargetType.ValueString(),
	}
	if err := r.client.RemoveUserAssociation(ctx, state.UserID.ValueString(), assoc); err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error removing user association", err.Error())
	}
}

func (r *UserAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	userID, targetType, targetID, err := parseAssociationID(req.ID, "user_id", userGraphTargetTypes)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}

	state := UserAssociationResourceModel{
		ID:         types.StringValue(req.ID),
		UserID:     types.StringValue(userID),
		TargetType: types.StringValue(targetType),
		TargetID:   types.StringValue(targetID),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
