// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &AutomationVariableResource{}
var _ resource.ResourceWithImportState = &AutomationVariableResource{}
var _ resource.ResourceWithValidateConfig = &AutomationVariableResource{}

type AutomationVariableResource struct {
	client *client.Client
}

type AutomationVariableResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Secret         types.Bool   `tfsdk:"secret"`
	Value          types.String `tfsdk:"value"`
	ValueWO        types.String `tfsdk:"value_wo"`
	ValueWOVersion types.Int64  `tfsdk:"value_wo_version"`
	Scope          types.String `tfsdk:"scope"`
	DataType       types.String `tfsdk:"data_type"`
}

func NewAutomationVariableResource() resource.Resource {
	return &AutomationVariableResource{}
}

func (r *AutomationVariableResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation_variable"
}

func (r *AutomationVariableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a JumpCloud automation variable (a command variable): the value JumpCloud substitutes for a " +
			"`{{name}}` placeholder when a templated command runs. " +
			"New variables are created with the organization scope and the string data type.\n\n" +
			"~> This resource uses an API that JumpCloud has not published. It may change without notice.\n\n" +
			"~> JumpCloud never returns the value of a secret variable and needs the value on every update. " +
			"Changing any attribute of a secret variable therefore needs `value_wo` at apply time, " +
			"and a change made to the value outside Terraform is not detected.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the automation variable.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the variable, used in a command as `{{name}}`. Changing it replaces the variable, which also removes its command associations.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Description: "A description of the variable.",
				Optional:    true,
			},
			"secret": schema.BoolAttribute{
				Description: "Whether the value is a secret. JumpCloud encrypts a secret and never returns it. " +
					"A secret variable takes its value from `value_wo`; any other variable takes it from `value`. " +
					"Defaults to `false`. Changing it replaces the variable.",
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Description: "The value of a variable that is not a secret. It is stored in state.",
				Optional:    true,
			},
			"value_wo": schema.StringAttribute{
				Description: "The value of a secret variable. It is write-only: Terraform sends it to JumpCloud and never stores it in the plan or state. Requires Terraform 1.11 or later.",
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
			},
			"value_wo_version": schema.Int64Attribute{
				Description: "Change this number to send a new `value_wo` to JumpCloud. Terraform cannot see a change to a write-only value, so nothing else triggers the update when only the secret changes.",
				Optional:    true,
			},
			"scope": schema.StringAttribute{
				Description: "The scope of the variable: `ORGANIZATION` or `LOCAL`. The provider creates variables with the `ORGANIZATION` scope.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"data_type": schema.StringAttribute{
				Description: "The data type of the value. The provider creates variables with the `STRING` data type.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *AutomationVariableResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AutomationVariableResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config AutomationVariableResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.Secret.IsUnknown() {
		return
	}

	// An unknown value counts as set: it will be known at apply time.
	hasValue := !config.Value.IsNull()
	hasValueWO := !config.ValueWO.IsNull()

	if config.Secret.ValueBool() {
		if hasValue {
			resp.Diagnostics.AddAttributeError(path.Root("value"), "Conflicting attribute",
				"A secret variable takes its value from value_wo. JumpCloud never returns a secret, so value would always show a difference.")
		}
		if !hasValueWO {
			resp.Diagnostics.AddAttributeError(path.Root("value_wo"), "Missing attribute",
				"value_wo is required when secret is true.")
		}
		return
	}

	if hasValueWO {
		resp.Diagnostics.AddAttributeError(path.Root("value_wo"), "Conflicting attribute",
			"value_wo is only for a secret variable. Set secret to true, or use value.")
	}
	if !hasValue {
		resp.Diagnostics.AddAttributeError(path.Root("value"), "Missing attribute",
			"value is required when secret is false.")
	}
}

func (r *AutomationVariableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config AutomationVariableResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateAutomationVariable(ctx, &client.AutomationVariable{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
		Scope:       client.AutomationVariableScopeOrganization,
		Kind:        client.AutomationVariableKindScalar,
		DataType:    client.AutomationVariableDataTypeString,
		Secret:      plan.Secret.ValueBool(),
		Value:       variableValue(&plan, &config),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating automation variable", err.Error())
		return
	}

	plan.ID = types.StringValue(created.ID)
	plan.Scope = types.StringValue(created.Scope)
	plan.DataType = types.StringValue(created.DataType)
	plan.ValueWO = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AutomationVariableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AutomationVariableResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	v, err := r.client.GetAutomationVariable(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading automation variable", err.Error())
		return
	}

	state.Name = types.StringValue(v.Name)
	if v.Description != "" {
		state.Description = types.StringValue(v.Description)
	} else {
		state.Description = types.StringNull()
	}
	state.Secret = types.BoolValue(v.Secret)
	state.Scope = types.StringValue(v.Scope)
	state.DataType = types.StringValue(v.DataType)
	// The API returns a mask in place of a secret, so there is nothing to
	// store or compare for one.
	if v.Secret {
		state.Value = types.StringNull()
	} else {
		state.Value = types.StringValue(v.Value)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AutomationVariableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, config, state AutomationVariableResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API replaces the whole variable. Read it first and send back the
	// fields the provider does not manage, so that an imported variable keeps
	// its scope, kind and data type.
	current, err := r.client.GetAutomationVariable(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading automation variable before update", err.Error())
		return
	}
	current.Name = plan.Name.ValueString()
	current.Description = plan.Description.ValueString()
	current.Secret = plan.Secret.ValueBool()
	current.Value = variableValue(&plan, &config)

	updated, err := r.client.UpdateAutomationVariable(ctx, state.ID.ValueString(), current)
	if err != nil {
		resp.Diagnostics.AddError("Error updating automation variable", err.Error())
		return
	}

	plan.ID = state.ID
	plan.Scope = types.StringValue(updated.Scope)
	plan.DataType = types.StringValue(updated.DataType)
	plan.ValueWO = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AutomationVariableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AutomationVariableResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAutomationVariable(ctx, state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting automation variable", err.Error())
		return
	}
}

func (r *AutomationVariableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// variableValue returns the value to send to the API. A write-only value is
// only present in the configuration, never in the plan.
func variableValue(plan, config *AutomationVariableResourceModel) string {
	if plan.Secret.ValueBool() {
		return config.ValueWO.ValueString()
	}
	return plan.Value.ValueString()
}
