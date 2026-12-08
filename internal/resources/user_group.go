// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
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
	// CustomAttributes is a map of string to string. Null or unknown means
	// "not set in the configuration": the values JumpCloud holds are kept.
	CustomAttributes types.Map `tfsdk:"custom_attributes"`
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
					"`{\"queryType\":\"Filter\",\"filters\":[\"department:$eq:Engineering\"]}`. " +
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
					"custom_attributes": schema.MapAttribute{
						Description: "Custom attributes of the group, for example a role that feeds a SAML attribute statement. " +
							"Keys are the attribute names as JumpCloud stores them. " +
							"When left out, the custom attributes that JumpCloud holds are kept and shown here. " +
							"When set, the string-valued custom attributes of the group are replaced with this map; " +
							"set it to `{}` to remove them. Custom attributes whose value is not a string are never changed.",
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						// The non-null variant keeps the value unknown when the
						// attributes block is new, where the prior state is null.
						PlanModifiers: []planmodifier.Map{
							mapplanmodifier.UseNonNullStateForUnknown(),
						},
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

	group, diags := userGroupModelToAPI(&plan, nil)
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

	// The PUT body replaces the attributes object, so read the group first
	// and carry over the attribute keys that the plan does not manage.
	current, err := r.client.GetUserGroup(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading user group before update", err.Error())
		return
	}

	group, diags := userGroupModelToAPI(&plan, current.Attributes)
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

// userGroupModelToAPI builds the request body for model. current holds the
// attributes of the group as JumpCloud has them, or nil on create; its custom
// attributes are carried over unless the model replaces them.
func userGroupModelToAPI(model *UserGroupResourceModel, current *client.UserGroupAttributes) (*client.UserGroup, diag.Diagnostics) {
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

	var custom types.Map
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
		custom = a.CustomAttributes
	}

	extra, extraDiags := userGroupExtraAttributes(custom, current)
	diags.Append(extraDiags...)
	if diags.HasError() {
		return nil, diags
	}
	if len(extra) > 0 {
		if group.Attributes == nil {
			group.Attributes = &client.UserGroupAttributes{}
		}
		group.Attributes.Extra = extra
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
	out.CustomAttributes = userGroupCustomAttributesFromAPI(attrs.Extra)
	return out
}

// userGroupExtraAttributes returns the non-built-in attribute keys to send.
// It starts from the keys JumpCloud holds. When custom is set in the
// configuration, it replaces the string-valued keys; a key whose value is not
// a string cannot be modelled and is always kept.
func userGroupExtraAttributes(custom types.Map, current *client.UserGroupAttributes) (map[string]json.RawMessage, diag.Diagnostics) {
	var diags diag.Diagnostics
	extra := map[string]json.RawMessage{}
	if current != nil {
		for key, value := range current.Extra {
			extra[key] = value
		}
	}
	if custom.IsNull() || custom.IsUnknown() {
		return extra, diags
	}

	for key, value := range extra {
		if _, ok := jsonString(value); ok {
			delete(extra, key)
		}
	}
	for key, value := range custom.Elements() {
		if client.IsBuiltinUserGroupAttribute(key) {
			diags.AddAttributeError(pathCustomAttributes, "Invalid custom attribute name",
				fmt.Sprintf("%q is a built-in attribute of a user group and cannot be set as a custom attribute.", key))
			continue
		}
		str, ok := value.(types.String)
		if !ok || str.IsNull() || str.IsUnknown() {
			diags.AddAttributeError(pathCustomAttributes, "Invalid custom attribute value",
				fmt.Sprintf("The value of custom attribute %q must be a known string.", key))
			continue
		}
		encoded, err := json.Marshal(str.ValueString())
		if err != nil {
			diags.AddAttributeError(pathCustomAttributes, "Invalid custom attribute value", err.Error())
			continue
		}
		extra[key] = encoded
	}
	return extra, diags
}

// userGroupCustomAttributesFromAPI returns the string-valued custom
// attributes. The result is never null, so that a configuration that leaves
// custom_attributes out plans no change.
func userGroupCustomAttributesFromAPI(extra map[string]json.RawMessage) types.Map {
	keys := make([]string, 0, len(extra))
	for key := range extra {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	elems := map[string]attr.Value{}
	for _, key := range keys {
		if value, ok := jsonString(extra[key]); ok {
			elems[key] = types.StringValue(value)
		}
	}
	return types.MapValueMust(types.StringType, elems)
}

// jsonString decodes raw when it is a JSON string.
func jsonString(raw json.RawMessage) (string, bool) {
	var value *string
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		return "", false
	}
	return *value, true
}

var pathCustomAttributes = path.Root("attributes").AtName("custom_attributes")
