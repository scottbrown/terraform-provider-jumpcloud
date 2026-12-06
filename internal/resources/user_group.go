// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &UserGroupResource{}
var _ resource.ResourceWithImportState = &UserGroupResource{}

type UserGroupResource struct {
	client *client.Client
}

type UserGroupResourceModel struct {
	ID                      types.String              `tfsdk:"id"`
	Name                    types.String              `tfsdk:"name"`
	Description             types.String              `tfsdk:"description"`
	Email                   types.String              `tfsdk:"email"`
	MembershipMethod        types.String              `tfsdk:"membership_method"`
	MemberQuery             types.String              `tfsdk:"member_query"`
	MemberQueryExemptions   []graphObjectModel        `tfsdk:"member_query_exemptions"`
	MemberSuggestionsNotify types.Bool                `tfsdk:"member_suggestions_notify"`
	Attributes              *userGroupAttributesModel `tfsdk:"attributes"`
}

type userGroupAttributesModel struct {
	Sudo         *sudoModel         `tfsdk:"sudo"`
	PosixGroups  []posixGroupModel  `tfsdk:"posix_groups"`
	LdapGroups   []string           `tfsdk:"ldap_groups"`
	RadiusReply  []radiusReplyModel `tfsdk:"radius_reply"`
	SambaEnabled types.Bool         `tfsdk:"samba_enabled"`
}

type sudoModel struct {
	Enabled         types.Bool `tfsdk:"enabled"`
	WithoutPassword types.Bool `tfsdk:"without_password"`
}

type posixGroupModel struct {
	ID   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type radiusReplyModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

func NewUserGroupResource() resource.Resource {
	return &UserGroupResource{}
}

func (r *UserGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_group"
}

func (r *UserGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a JumpCloud user group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the user group.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the user group.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "The description of the user group.",
				Optional:    true,
			},
			"email": schema.StringAttribute{
				Description: "The email address of the user group.",
				Optional:    true,
			},
			"membership_method": schema.StringAttribute{
				Description: "Membership method: NOTSET, STATIC, DYNAMIC_REVIEW_REQUIRED, or DYNAMIC_AUTOMATED.",
				Optional:    true,
			},
			"member_query": schema.StringAttribute{
				Description: "JSON-encoded dynamic membership query, for example " +
					"`{\"queryType\":\"FilterQuery\",\"filters\":[\"department:$eq:Engineering\"]}`. " +
					"Required when membership_method is DYNAMIC_REVIEW_REQUIRED or DYNAMIC_AUTOMATED.",
				Optional: true,
			},
			"member_query_exemptions": schema.SetNestedAttribute{
				Description: "Objects that are exempt from the dynamic membership query.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The ID of the exempt object.",
							Required:    true,
						},
						"type": schema.StringAttribute{
							Description: "The type of the exempt object, for example user.",
							Required:    true,
						},
					},
				},
			},
			"member_suggestions_notify": schema.BoolAttribute{
				Description: "Send notification emails for membership suggestions. Defaults to false.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"attributes": schema.SingleNestedAttribute{
				Description: "Graph attributes that apply when the group is bound to a resource.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"sudo": schema.SingleNestedAttribute{
						Description: "Administrator (sudo) permissions on bound systems.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Grant sudo.",
								Required:    true,
							},
							"without_password": schema.BoolAttribute{
								Description: "Allow sudo without a password. Requires enabled to be true.",
								Required:    true,
							},
						},
					},
					"posix_groups": schema.ListNestedAttribute{
						Description: "POSIX groups to provision on bound resources.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.Int64Attribute{
									Description: "The POSIX group ID (GID).",
									Required:    true,
								},
								"name": schema.StringAttribute{
									Description: "The POSIX group name.",
									Required:    true,
								},
							},
						},
					},
					"ldap_groups": schema.ListAttribute{
						Description: "Names of LDAP groups to provision on a bound LDAP instance.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"radius_reply": schema.ListNestedAttribute{
						Description: "RADIUS reply attributes returned in Access-Accept messages.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Description: "The RADIUS attribute name.",
									Required:    true,
								},
								"value": schema.StringAttribute{
									Description: "The RADIUS attribute value.",
									Required:    true,
								},
							},
						},
					},
					"samba_enabled": schema.BoolAttribute{
						Description: "Enable Samba attributes for LDAP users.",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (r *UserGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *UserGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	group, diags := userGroupModelToAPI(&plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateUserGroup(ctx, group)
	if err != nil {
		resp.Diagnostics.AddError("Error creating user group", err.Error())
		return
	}

	userGroupAPIToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	group, err := r.client.GetUserGroup(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading user group", err.Error())
		return
	}

	userGroupAPIToModel(group, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *UserGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan UserGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state UserGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	group, diags := userGroupModelToAPI(&plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateUserGroup(ctx, state.ID.ValueString(), group)
	if err != nil {
		resp.Diagnostics.AddError("Error updating user group", err.Error())
		return
	}

	userGroupAPIToModel(updated, &plan)
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteUserGroup(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting user group", err.Error())
		return
	}
}

func (r *UserGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	group, err := r.client.GetUserGroup(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing user group", fmt.Sprintf("Cannot read user group %s: %s", req.ID, err))
		return
	}

	state := UserGroupResourceModel{
		Description:      types.StringNull(),
		Email:            types.StringNull(),
		MembershipMethod: types.StringNull(),
		MemberQuery:      types.StringNull(),
	}
	userGroupAPIToModel(group, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func userGroupModelToAPI(model *UserGroupResourceModel) (*client.UserGroup, diag.Diagnostics) {
	var diags diag.Diagnostics
	group := &client.UserGroup{
		Name:                    model.Name.ValueString(),
		Description:             model.Description.ValueString(),
		Email:                   model.Email.ValueString(),
		MembershipMethod:        model.MembershipMethod.ValueString(),
		MemberQueryExemptions:   graphObjectsToAPI(model.MemberQueryExemptions),
		MemberSuggestionsNotify: model.MemberSuggestionsNotify.ValueBool(),
	}

	if !model.MemberQuery.IsNull() && !model.MemberQuery.IsUnknown() {
		var mq client.MemberQuery
		if err := json.Unmarshal([]byte(model.MemberQuery.ValueString()), &mq); err != nil {
			diags.AddAttributeError(pathMemberQuery, "Invalid member_query", "member_query must be a JSON-encoded member query object: "+err.Error())
			return nil, diags
		}
		group.MemberQuery = &mq
	}

	if a := model.Attributes; a != nil {
		attrs := &client.UserGroupAttributes{}
		if a.Sudo != nil {
			attrs.Sudo = &client.SudoAttribute{
				Enabled:         a.Sudo.Enabled.ValueBool(),
				WithoutPassword: a.Sudo.WithoutPassword.ValueBool(),
			}
		}
		for _, pg := range a.PosixGroups {
			attrs.PosixGroups = append(attrs.PosixGroups, client.PosixGroup{ID: pg.ID.ValueInt64(), Name: pg.Name.ValueString()})
		}
		for _, name := range a.LdapGroups {
			attrs.LdapGroups = append(attrs.LdapGroups, client.LdapGroup{Name: name})
		}
		if len(a.RadiusReply) > 0 {
			attrs.Radius = &client.RadiusAttribute{}
			for _, rr := range a.RadiusReply {
				attrs.Radius.Reply = append(attrs.Radius.Reply, client.RadiusReply{Name: rr.Name.ValueString(), Value: rr.Value.ValueString()})
			}
		}
		if !a.SambaEnabled.IsNull() && !a.SambaEnabled.IsUnknown() {
			v := a.SambaEnabled.ValueBool()
			attrs.SambaEnabled = &v
		}
		group.Attributes = attrs
	}

	return group, diags
}

// userGroupAPIToModel copies an API user group into model. Values that the
// API returns empty stay null unless the prior model set them, so that
// unset optional attributes do not show drift.
func userGroupAPIToModel(group *client.UserGroup, model *UserGroupResourceModel) {
	model.ID = types.StringValue(group.ID)
	model.Name = types.StringValue(group.Name)
	model.Description = optionalString(group.Description, model.Description)
	model.Email = optionalString(group.Email, model.Email)
	if group.MembershipMethod != "" {
		model.MembershipMethod = types.StringValue(group.MembershipMethod)
	}
	model.MemberSuggestionsNotify = types.BoolValue(group.MemberSuggestionsNotify)
	model.MemberQueryExemptions = graphObjectsFromAPI(group.MemberQueryExemptions, model.MemberQueryExemptions)

	if group.MemberQuery != nil && (len(group.MemberQuery.Filters) > 0 || group.MemberQuery.SearchFilters != "") {
		if mqJSON, err := json.Marshal(group.MemberQuery); err == nil {
			model.MemberQuery = jsonStateValue(model.MemberQuery, mqJSON)
		}
	} else {
		model.MemberQuery = types.StringNull()
	}

	model.Attributes = userGroupAttributesFromAPI(group.Attributes, model.Attributes)
}

func userGroupAttributesFromAPI(attrs *client.UserGroupAttributes, prior *userGroupAttributesModel) *userGroupAttributesModel {
	priorSet := prior != nil
	if prior == nil {
		prior = &userGroupAttributesModel{SambaEnabled: types.BoolNull()}
	}
	if attrs == nil {
		attrs = &client.UserGroupAttributes{}
	}
	out := &userGroupAttributesModel{SambaEnabled: types.BoolNull()}
	set := false

	if s := attrs.Sudo; s != nil && (s.Enabled || s.WithoutPassword || prior.Sudo != nil) {
		out.Sudo = &sudoModel{Enabled: types.BoolValue(s.Enabled), WithoutPassword: types.BoolValue(s.WithoutPassword)}
		set = true
	}

	if len(attrs.PosixGroups) > 0 {
		for _, pg := range attrs.PosixGroups {
			out.PosixGroups = append(out.PosixGroups, posixGroupModel{ID: types.Int64Value(pg.ID), Name: types.StringValue(pg.Name)})
		}
		set = true
	} else if prior.PosixGroups != nil {
		out.PosixGroups = []posixGroupModel{}
	}

	if len(attrs.LdapGroups) > 0 {
		for _, lg := range attrs.LdapGroups {
			out.LdapGroups = append(out.LdapGroups, lg.Name)
		}
		set = true
	} else if prior.LdapGroups != nil {
		out.LdapGroups = []string{}
	}

	if attrs.Radius != nil && len(attrs.Radius.Reply) > 0 {
		for _, rr := range attrs.Radius.Reply {
			out.RadiusReply = append(out.RadiusReply, radiusReplyModel{Name: types.StringValue(rr.Name), Value: types.StringValue(rr.Value)})
		}
		set = true
	} else if prior.RadiusReply != nil {
		out.RadiusReply = []radiusReplyModel{}
	}

	if attrs.SambaEnabled != nil && (*attrs.SambaEnabled || !prior.SambaEnabled.IsNull()) {
		out.SambaEnabled = types.BoolValue(*attrs.SambaEnabled)
		set = true
	}

	if !set && !priorSet {
		return nil
	}
	return out
}
