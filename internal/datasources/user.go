// Copyright (c) 2026 Scott Brown
// SPDX-License-Identifier: MPL-2.0

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scottbrown/terraform-provider-jumpcloud/internal/client"
)

var _ datasource.DataSource = &UserDataSource{}

type UserDataSource struct {
	client *client.Client
}

type UserDataSourceModel struct {
	ID       types.String `tfsdk:"id"`
	Username types.String `tfsdk:"username"`
	Email    types.String `tfsdk:"email"`

	Firstname          types.String `tfsdk:"firstname"`
	Middlename         types.String `tfsdk:"middlename"`
	Lastname           types.String `tfsdk:"lastname"`
	Displayname        types.String `tfsdk:"displayname"`
	AlternateEmail     types.String `tfsdk:"alternate_email"`
	Company            types.String `tfsdk:"company"`
	Department         types.String `tfsdk:"department"`
	CostCenter         types.String `tfsdk:"cost_center"`
	JobTitle           types.String `tfsdk:"job_title"`
	EmployeeIdentifier types.String `tfsdk:"employee_identifier"`
	EmployeeType       types.String `tfsdk:"employee_type"`
	Location           types.String `tfsdk:"location"`
	Manager            types.String `tfsdk:"manager"`
	Description        types.String `tfsdk:"description"`

	State            types.String `tfsdk:"state"`
	Activated        types.Bool   `tfsdk:"activated"`
	Suspended        types.Bool   `tfsdk:"suspended"`
	AccountLocked    types.Bool   `tfsdk:"account_locked"`
	Sudo             types.Bool   `tfsdk:"sudo"`
	PasswordlessSudo types.Bool   `tfsdk:"passwordless_sudo"`
	UnixUID          types.Int64  `tfsdk:"unix_uid"`
	UnixGUID         types.Int64  `tfsdk:"unix_guid"`
	Created          types.String `tfsdk:"created"`
}

func NewUserDataSource() datasource.DataSource {
	return &UserDataSource{}
}

func (d *UserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *UserDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	computedString := func(description string) schema.StringAttribute {
		return schema.StringAttribute{Description: description, Computed: true}
	}
	computedBool := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{Description: description, Computed: true}
	}
	resp.Schema = schema.Schema{
		Description: "Use this data source to read a JumpCloud user by ID, username or email address.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the user. Exactly one of id, username or email must be specified.",
				Optional:    true,
				Computed:    true,
			},
			"username": schema.StringAttribute{
				Description: "The username of the user. Exactly one of id, username or email must be specified. The match ignores case.",
				Optional:    true,
				Computed:    true,
			},
			"email": schema.StringAttribute{
				Description: "The email address of the user. Exactly one of id, username or email must be specified. The match ignores case.",
				Optional:    true,
				Computed:    true,
			},
			"firstname":           computedString("The first name of the user."),
			"middlename":          computedString("The middle name of the user."),
			"lastname":            computedString("The last name of the user."),
			"displayname":         computedString("The display name of the user."),
			"alternate_email":     computedString("An alternate email address for the user."),
			"company":             computedString("The company of the user."),
			"department":          computedString("The department of the user."),
			"cost_center":         computedString("The cost center of the user."),
			"job_title":           computedString("The job title of the user."),
			"employee_identifier": computedString("The employee identifier of the user."),
			"employee_type":       computedString("The employee type of the user."),
			"location":            computedString("The location of the user."),
			"manager":             computedString("The ID of the user's manager."),
			"description":         computedString("The description of the user."),
			"state":               computedString("The state of the user: `STAGED`, `ACTIVATED` or `SUSPENDED`."),
			"activated":           computedBool("Whether the user has activated their account."),
			"suspended":           computedBool("Whether the user is suspended."),
			"account_locked":      computedBool("Whether the user's account is locked."),
			"sudo":                computedBool("Whether the user has administrator (sudo) rights on the devices bound to them."),
			"passwordless_sudo":   computedBool("Whether the user can use sudo without a password."),
			"unix_uid": schema.Int64Attribute{
				Description: "The UID of the user on Linux and macOS devices.",
				Computed:    true,
			},
			"unix_guid": schema.Int64Attribute{
				Description: "The GID of the user on Linux and macOS devices.",
				Computed:    true,
			},
			"created": computedString("When the user was created."),
		},
	}
}

func (d *UserDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", "Expected *client.Client")
		return
	}
	d.client = c
}

func (d *UserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config UserDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	isSet := func(v types.String) bool { return !v.IsNull() && !v.IsUnknown() }
	count := 0
	for _, v := range []types.String{config.ID, config.Username, config.Email} {
		if isSet(v) {
			count++
		}
	}
	if count != 1 {
		resp.Diagnostics.AddError("Invalid attributes", "Exactly one of 'id', 'username' or 'email' must be specified.")
		return
	}

	var user *client.SystemUser
	var err error
	switch {
	case isSet(config.ID):
		user, err = d.client.GetSystemUser(ctx, config.ID.ValueString())
	case isSet(config.Username):
		user, err = d.client.GetSystemUserByUsername(ctx, config.Username.ValueString())
	default:
		user, err = d.client.GetSystemUserByEmail(ctx, config.Email.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading user", err.Error())
		return
	}

	str := func(p *string) types.String {
		if p == nil {
			return types.StringValue("")
		}
		return types.StringValue(*p)
	}
	boolean := func(p *bool) types.Bool { return types.BoolValue(p != nil && *p) }
	integer := func(p *int64) types.Int64 {
		if p == nil {
			return types.Int64Value(0)
		}
		return types.Int64Value(*p)
	}

	state := UserDataSourceModel{
		ID:                 types.StringValue(user.ID),
		Username:           types.StringValue(user.Username),
		Email:              types.StringValue(user.Email),
		Firstname:          str(user.Firstname),
		Middlename:         str(user.Middlename),
		Lastname:           str(user.Lastname),
		Displayname:        str(user.Displayname),
		AlternateEmail:     str(user.AlternateEmail),
		Company:            str(user.Company),
		Department:         str(user.Department),
		CostCenter:         str(user.CostCenter),
		JobTitle:           str(user.JobTitle),
		EmployeeIdentifier: str(user.EmployeeIdentifier),
		EmployeeType:       str(user.EmployeeType),
		Location:           str(user.Location),
		Manager:            str(user.Manager),
		Description:        str(user.Description),
		State:              types.StringValue(user.State),
		Activated:          types.BoolValue(user.Activated),
		Suspended:          types.BoolValue(user.Suspended),
		AccountLocked:      types.BoolValue(user.AccountLocked),
		Sudo:               boolean(user.Sudo),
		PasswordlessSudo:   boolean(user.PasswordlessSudo),
		UnixUID:            integer(user.UnixUID),
		UnixGUID:           integer(user.UnixGUID),
		Created:            types.StringValue(user.Created),
	}

	// Terraform rejects a change to a configured value, so a username or
	// email that matched in a different case keeps the configured spelling.
	if isSet(config.Username) {
		state.Username = config.Username
	}
	if isSet(config.Email) {
		state.Email = config.Email
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
