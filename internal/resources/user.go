// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ resource.Resource = &UserResource{}
var _ resource.ResourceWithImportState = &UserResource{}

type UserResource struct {
	client *client.Client
}

type UserResourceModel struct {
	ID       types.String `tfsdk:"id"`
	Username types.String `tfsdk:"username"`
	Email    types.String `tfsdk:"email"`

	Firstname      types.String `tfsdk:"firstname"`
	Middlename     types.String `tfsdk:"middlename"`
	Lastname       types.String `tfsdk:"lastname"`
	Displayname    types.String `tfsdk:"displayname"`
	AlternateEmail types.String `tfsdk:"alternate_email"`
	ManagedAppleID types.String `tfsdk:"managed_apple_id"`

	Company            types.String `tfsdk:"company"`
	Department         types.String `tfsdk:"department"`
	CostCenter         types.String `tfsdk:"cost_center"`
	JobTitle           types.String `tfsdk:"job_title"`
	EmployeeIdentifier types.String `tfsdk:"employee_identifier"`
	EmployeeType       types.String `tfsdk:"employee_type"`
	Location           types.String `tfsdk:"location"`
	Manager            types.String `tfsdk:"manager"`
	Description        types.String `tfsdk:"description"`

	Sudo                          types.Bool  `tfsdk:"sudo"`
	PasswordlessSudo              types.Bool  `tfsdk:"passwordless_sudo"`
	AllowPublicKey                types.Bool  `tfsdk:"allow_public_key"`
	EnableManagedUID              types.Bool  `tfsdk:"enable_managed_uid"`
	UnixUID                       types.Int64 `tfsdk:"unix_uid"`
	UnixGUID                      types.Int64 `tfsdk:"unix_guid"`
	LdapBindingUser               types.Bool  `tfsdk:"ldap_binding_user"`
	SambaServiceUser              types.Bool  `tfsdk:"samba_service_user"`
	PasswordNeverExpires          types.Bool  `tfsdk:"password_never_expires"`
	EnableUserPortalMultifactor   types.Bool  `tfsdk:"enable_user_portal_multifactor"`
	DisableDeviceMaxLoginAttempts types.Bool  `tfsdk:"disable_device_max_login_attempts"`

	State types.String `tfsdk:"state"`

	PasswordWO        types.String `tfsdk:"password_wo"`
	PasswordWOVersion types.Int64  `tfsdk:"password_wo_version"`

	Attributes   types.Set `tfsdk:"attributes"`
	Addresses    types.Set `tfsdk:"addresses"`
	PhoneNumbers types.Set `tfsdk:"phone_numbers"`
}

var userAttributeType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}}

var userAddressType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"type":             types.StringType,
	"street_address":   types.StringType,
	"extended_address": types.StringType,
	"po_box":           types.StringType,
	"locality":         types.StringType,
	"region":           types.StringType,
	"postal_code":      types.StringType,
	"country":          types.StringType,
}}

var userPhoneNumberType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"type":   types.StringType,
	"number": types.StringType,
}}

func NewUserResource() resource.Resource {
	return &UserResource{}
}

func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

// userOptionalString is an optional string attribute. When it is removed
// from the configuration, the provider clears the value in JumpCloud.
func userOptionalString(description string) schema.StringAttribute {
	return schema.StringAttribute{Description: description, Optional: true}
}

// userKeptBool is an optional boolean that keeps the value JumpCloud holds
// when it is left out of the configuration.
func userKeptBool(description string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Description: description + " " + userKeepsValue,
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.Bool{
			boolplanmodifier.UseStateForUnknown(),
		},
	}
}

func userKeptInt64(description string) schema.Int64Attribute {
	return schema.Int64Attribute{
		Description: description + " " + userKeepsValue,
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.Int64{
			int64planmodifier.UseStateForUnknown(),
		},
	}
}

const userKeepsValue = "When left out, a new user gets JumpCloud's default and an existing user keeps the value JumpCloud holds."

func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a JumpCloud user. " +
			"The optional string attributes and lists are managed by the configuration: removing one clears it in JumpCloud. " +
			"The optional booleans, `unix_uid`, `unix_guid` and `state` keep the value JumpCloud holds when they are left out.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the user.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"username": schema.StringAttribute{
				Description: "The username of the user.",
				Required:    true,
			},
			"email": schema.StringAttribute{
				Description: "The email address of the user.",
				Required:    true,
			},

			"firstname":        userOptionalString("The first name of the user."),
			"middlename":       userOptionalString("The middle name of the user."),
			"lastname":         userOptionalString("The last name of the user."),
			"displayname":      userOptionalString("The display name of the user."),
			"alternate_email":  userOptionalString("An alternate email address for the user."),
			"managed_apple_id": userOptionalString("The Managed Apple ID of the user."),

			"company":             userOptionalString("The company of the user."),
			"department":          userOptionalString("The department of the user."),
			"cost_center":         userOptionalString("The cost center of the user."),
			"job_title":           userOptionalString("The job title of the user."),
			"employee_identifier": userOptionalString("The employee identifier of the user. JumpCloud requires it to be unique."),
			"employee_type":       userOptionalString("The employee type of the user."),
			"location":            userOptionalString("The location of the user."),
			"manager":             userOptionalString("The ID of the user's manager, another JumpCloud user."),
			"description":         userOptionalString("A description of the user."),

			"sudo":                              userKeptBool("Whether the user has administrator (sudo) rights on the devices bound to them."),
			"passwordless_sudo":                 userKeptBool("Whether the user can use sudo without a password."),
			"allow_public_key":                  userKeptBool("Whether the user can sign in to devices with an SSH public key."),
			"enable_managed_uid":                userKeptBool("Whether JumpCloud sets the user's UID and GID on Linux and macOS devices from `unix_uid` and `unix_guid`."),
			"unix_uid":                          userKeptInt64("The UID of the user on Linux and macOS devices."),
			"unix_guid":                         userKeptInt64("The GID of the user on Linux and macOS devices."),
			"ldap_binding_user":                 userKeptBool("Whether the user can bind to JumpCloud LDAP."),
			"samba_service_user":                userKeptBool("Whether the user is a Samba service user."),
			"password_never_expires":            userKeptBool("Whether the user's password never expires."),
			"enable_user_portal_multifactor":    userKeptBool("Whether the user must use MFA to sign in to the User Portal."),
			"disable_device_max_login_attempts": userKeptBool("Whether failed device sign-ins are excluded from the account lockout count."),

			"state": schema.StringAttribute{
				Description: "The state of the user: `STAGED`, `ACTIVATED` or `SUSPENDED`. " + userKeepsValue,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},

			"password_wo": schema.StringAttribute{
				Description: "The password of the user. It is write-only: Terraform sends it to JumpCloud and never stores it in the plan or state. " +
					"It is sent when the user is created and when `password_wo_version` changes. Requires Terraform 1.11 or later.",
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
			},
			"password_wo_version": schema.Int64Attribute{
				Description: "Change this number to send a new `password_wo` to JumpCloud. Terraform cannot see a change to a write-only value, so nothing else triggers the update when only the password changes.",
				Optional:    true,
			},

			"attributes": schema.SetNestedAttribute{
				Description: "Custom attributes of the user, as name and value pairs.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Description: "The name of the attribute.", Required: true},
						"value": schema.StringAttribute{Description: "The value of the attribute.", Required: true},
					},
				},
			},
			"addresses": schema.SetNestedAttribute{
				Description: "Postal addresses of the user.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type":             schema.StringAttribute{Description: "The type of address, such as `work` or `home`.", Optional: true},
						"street_address":   schema.StringAttribute{Description: "The street address.", Optional: true},
						"extended_address": schema.StringAttribute{Description: "The second address line.", Optional: true},
						"po_box":           schema.StringAttribute{Description: "The post office box.", Optional: true},
						"locality":         schema.StringAttribute{Description: "The city or locality.", Optional: true},
						"region":           schema.StringAttribute{Description: "The state, province or region.", Optional: true},
						"postal_code":      schema.StringAttribute{Description: "The postal code.", Optional: true},
						"country":          schema.StringAttribute{Description: "The country.", Optional: true},
					},
				},
			},
			"phone_numbers": schema.SetNestedAttribute{
				Description: "Phone numbers of the user.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type":   schema.StringAttribute{Description: "The type of number, such as `work` or `mobile`.", Optional: true},
						"number": schema.StringAttribute{Description: "The phone number.", Required: true},
					},
				},
			},
		},
	}
}

func (r *UserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user, diags := userModelToAPI(ctx, &plan, &config, nil)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	user.Password = config.PasswordWO.ValueString()

	created, err := r.client.CreateSystemUser(ctx, user)
	if err != nil {
		resp.Diagnostics.AddError("Error creating user", err.Error())
		return
	}

	plan.ID = types.StringValue(created.ID)
	setUserUnknownFromAPI(&plan, created)
	plan.PasswordWO = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user, err := r.client.GetSystemUser(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading user", err.Error())
		return
	}

	resp.Diagnostics.Append(userAPIToModel(user, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, config, state UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user, diags := userModelToAPI(ctx, &plan, &config, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The password is sent only when its version changes, so that an
	// unrelated change does not reset a password the user has since changed.
	if !plan.PasswordWOVersion.Equal(state.PasswordWOVersion) {
		user.Password = config.PasswordWO.ValueString()
	}

	updated, err := r.client.UpdateSystemUser(ctx, state.ID.ValueString(), user)
	if err != nil {
		resp.Diagnostics.AddError("Error updating user", err.Error())
		return
	}

	plan.ID = state.ID
	setUserUnknownFromAPI(&plan, updated)
	plan.PasswordWO = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteSystemUser(ctx, state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting user", err.Error())
		return
	}
}

func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	user, err := r.client.GetSystemUser(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing user", fmt.Sprintf("Cannot read user %s: %s", req.ID, err))
		return
	}

	state := UserResourceModel{
		ID:                types.StringValue(user.ID),
		PasswordWO:        types.StringNull(),
		PasswordWOVersion: types.Int64Null(),
		Attributes:        types.SetNull(userAttributeType),
		Addresses:         types.SetNull(userAddressType),
		PhoneNumbers:      types.SetNull(userPhoneNumberType),
	}
	resp.Diagnostics.Append(userAPIToModel(user, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// userStringField pairs a model string attribute with its API field.
type userStringField struct {
	model *types.String
	api   **string
}

func userStringFields(m *UserResourceModel, u *client.SystemUser) []userStringField {
	return []userStringField{
		{&m.Firstname, &u.Firstname},
		{&m.Middlename, &u.Middlename},
		{&m.Lastname, &u.Lastname},
		{&m.Displayname, &u.Displayname},
		{&m.AlternateEmail, &u.AlternateEmail},
		{&m.ManagedAppleID, &u.ManagedAppleID},
		{&m.Company, &u.Company},
		{&m.Department, &u.Department},
		{&m.CostCenter, &u.CostCenter},
		{&m.JobTitle, &u.JobTitle},
		{&m.EmployeeIdentifier, &u.EmployeeIdentifier},
		{&m.EmployeeType, &u.EmployeeType},
		{&m.Location, &u.Location},
		{&m.Manager, &u.Manager},
		{&m.Description, &u.Description},
	}
}

type userBoolField struct {
	model *types.Bool
	api   **bool
}

func userBoolFields(m *UserResourceModel, u *client.SystemUser) []userBoolField {
	return []userBoolField{
		{&m.Sudo, &u.Sudo},
		{&m.PasswordlessSudo, &u.PasswordlessSudo},
		{&m.AllowPublicKey, &u.AllowPublicKey},
		{&m.EnableManagedUID, &u.EnableManagedUID},
		{&m.LdapBindingUser, &u.LdapBindingUser},
		{&m.SambaServiceUser, &u.SambaServiceUser},
		{&m.PasswordNeverExpires, &u.PasswordNeverExpires},
		{&m.EnableUserPortalMultifactor, &u.EnableUserPortalMultifactor},
		{&m.DisableDeviceMaxLoginAttempts, &u.DisableDeviceMaxLoginAttempts},
	}
}

type userInt64Field struct {
	model *types.Int64
	api   **int64
}

func userInt64Fields(m *UserResourceModel, u *client.SystemUser) []userInt64Field {
	return []userInt64Field{
		{&m.UnixUID, &u.UnixUID},
		{&m.UnixGUID, &u.UnixGUID},
	}
}

// userModelToAPI builds the request body. The v1 PUT endpoint changes only
// the fields it is sent, so:
//   - an optional string or list is sent when the plan sets it, and sent
//     empty when the plan removes a value that state holds;
//   - an attribute that keeps JumpCloud's value is sent only when the
//     configuration sets it.
//
// state is nil on create. The password is not set here.
func userModelToAPI(ctx context.Context, plan, config, state *UserResourceModel) (*client.SystemUser, diag.Diagnostics) {
	var diags diag.Diagnostics
	user := &client.SystemUser{
		Username: plan.Username.ValueString(),
		Email:    plan.Email.ValueString(),
	}
	prior := &UserResourceModel{}
	if state != nil {
		prior = state
	}

	planFields := userStringFields(plan, user)
	priorFields := userStringFields(prior, &client.SystemUser{})
	for i, f := range planFields {
		switch {
		case !f.model.IsNull() && !f.model.IsUnknown():
			*f.api = f.model.ValueStringPointer()
		case !priorFields[i].model.IsNull() && !priorFields[i].model.IsUnknown():
			empty := ""
			*f.api = &empty
		}
	}

	for _, f := range userBoolFields(config, user) {
		if !f.model.IsNull() && !f.model.IsUnknown() {
			*f.api = f.model.ValueBoolPointer()
		}
	}
	for _, f := range userInt64Fields(config, user) {
		if !f.model.IsNull() && !f.model.IsUnknown() {
			*f.api = f.model.ValueInt64Pointer()
		}
	}
	if !config.State.IsNull() && !config.State.IsUnknown() {
		user.State = config.State.ValueString()
	}

	user.Attributes, diags = userListToAPI(ctx, plan.Attributes, prior.Attributes, diags, func(o userAttributeModel) client.SystemUserAttribute {
		return client.SystemUserAttribute{Name: o.Name.ValueString(), Value: o.Value.ValueString()}
	})
	user.Addresses, diags = userListToAPI(ctx, plan.Addresses, prior.Addresses, diags, func(o userAddressModel) client.SystemUserAddress {
		return client.SystemUserAddress{
			Type:            o.Type.ValueString(),
			StreetAddress:   o.StreetAddress.ValueString(),
			ExtendedAddress: o.ExtendedAddress.ValueString(),
			PoBox:           o.PoBox.ValueString(),
			Locality:        o.Locality.ValueString(),
			Region:          o.Region.ValueString(),
			PostalCode:      o.PostalCode.ValueString(),
			Country:         o.Country.ValueString(),
		}
	})
	user.PhoneNumbers, diags = userListToAPI(ctx, plan.PhoneNumbers, prior.PhoneNumbers, diags, func(o userPhoneNumberModel) client.SystemUserPhoneNumber {
		return client.SystemUserPhoneNumber{Type: o.Type.ValueString(), Number: o.Number.ValueString()}
	})

	return user, diags
}

// userListToAPI converts a set of nested objects. It returns nil (leave the
// field out) when neither the plan nor state holds any, and an empty slice
// when the plan removes the elements that state holds.
func userListToAPI[M any, A any](ctx context.Context, plan, prior types.Set, diags diag.Diagnostics, convert func(M) A) (*[]A, diag.Diagnostics) {
	if plan.IsNull() || plan.IsUnknown() {
		if !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) > 0 {
			return &[]A{}, diags
		}
		return nil, diags
	}
	var models []M
	diags.Append(plan.ElementsAs(ctx, &models, false)...)
	out := make([]A, 0, len(models))
	for _, m := range models {
		out = append(out, convert(m))
	}
	return &out, diags
}

type userAttributeModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

type userAddressModel struct {
	Type            types.String `tfsdk:"type"`
	StreetAddress   types.String `tfsdk:"street_address"`
	ExtendedAddress types.String `tfsdk:"extended_address"`
	PoBox           types.String `tfsdk:"po_box"`
	Locality        types.String `tfsdk:"locality"`
	Region          types.String `tfsdk:"region"`
	PostalCode      types.String `tfsdk:"postal_code"`
	Country         types.String `tfsdk:"country"`
}

type userPhoneNumberModel struct {
	Type   types.String `tfsdk:"type"`
	Number types.String `tfsdk:"number"`
}

// setUserUnknownFromAPI fills the attributes the plan left unknown with the
// values JumpCloud returned.
func setUserUnknownFromAPI(m *UserResourceModel, u *client.SystemUser) {
	for _, f := range userBoolFields(m, u) {
		if f.model.IsUnknown() {
			*f.model = types.BoolValue(derefBool(*f.api))
		}
	}
	for _, f := range userInt64Fields(m, u) {
		if f.model.IsUnknown() {
			*f.model = types.Int64Value(derefInt64(*f.api))
		}
	}
	if m.State.IsUnknown() {
		m.State = types.StringValue(u.State)
	}
}

// userAPIToModel copies the user into the model. Optional strings and lists
// that JumpCloud reports empty stay null unless the model held an empty
// value. A username or email that differs from the model only in case keeps
// the model's spelling, because JumpCloud may store it in lower case.
func userAPIToModel(u *client.SystemUser, m *UserResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	m.ID = types.StringValue(u.ID)
	m.Username = caseInsensitiveValue(m.Username, u.Username)
	m.Email = caseInsensitiveValue(m.Email, u.Email)

	for _, f := range userStringFields(m, u) {
		*f.model = optionalString(derefString(*f.api), *f.model)
	}
	for _, f := range userBoolFields(m, u) {
		*f.model = types.BoolValue(derefBool(*f.api))
	}
	for _, f := range userInt64Fields(m, u) {
		*f.model = types.Int64Value(derefInt64(*f.api))
	}
	m.State = types.StringValue(u.State)

	var attrs []attr.Value
	if u.Attributes != nil {
		for _, a := range *u.Attributes {
			attrs = append(attrs, types.ObjectValueMust(userAttributeType.AttrTypes, map[string]attr.Value{
				"name":  types.StringValue(a.Name),
				"value": types.StringValue(a.Value),
			}))
		}
	}
	m.Attributes = userSetValue(userAttributeType, attrs, m.Attributes, &diags)

	var addrs []attr.Value
	if u.Addresses != nil {
		for _, a := range *u.Addresses {
			addrs = append(addrs, types.ObjectValueMust(userAddressType.AttrTypes, map[string]attr.Value{
				"type":             stringOrNull(a.Type),
				"street_address":   stringOrNull(a.StreetAddress),
				"extended_address": stringOrNull(a.ExtendedAddress),
				"po_box":           stringOrNull(a.PoBox),
				"locality":         stringOrNull(a.Locality),
				"region":           stringOrNull(a.Region),
				"postal_code":      stringOrNull(a.PostalCode),
				"country":          stringOrNull(a.Country),
			}))
		}
	}
	m.Addresses = userSetValue(userAddressType, addrs, m.Addresses, &diags)

	var phones []attr.Value
	if u.PhoneNumbers != nil {
		for _, p := range *u.PhoneNumbers {
			phones = append(phones, types.ObjectValueMust(userPhoneNumberType.AttrTypes, map[string]attr.Value{
				"type":   stringOrNull(p.Type),
				"number": types.StringValue(p.Number),
			}))
		}
	}
	m.PhoneNumbers = userSetValue(userPhoneNumberType, phones, m.PhoneNumbers, &diags)

	return diags
}

// userSetValue returns a set of the elements. With no elements it returns
// null, or an empty set when prior was an empty set.
func userSetValue(elemType types.ObjectType, elems []attr.Value, prior types.Set, diags *diag.Diagnostics) types.Set {
	if len(elems) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() {
			return types.SetValueMust(elemType, []attr.Value{})
		}
		return types.SetNull(elemType)
	}
	set, d := types.SetValue(elemType, elems)
	diags.Append(d...)
	return set
}

func caseInsensitiveValue(prior types.String, apiValue string) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && strings.EqualFold(prior.ValueString(), apiValue) {
		return prior
	}
	return types.StringValue(apiValue)
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func derefBool(p *bool) bool {
	return p != nil && *p
}

func derefInt64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
