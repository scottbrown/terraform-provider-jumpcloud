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

var _ datasource.DataSource = &AutomationVariableDataSource{}

type AutomationVariableDataSource struct {
	client *client.Client
}

type AutomationVariableDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Secret      types.Bool   `tfsdk:"secret"`
	Value       types.String `tfsdk:"value"`
	Scope       types.String `tfsdk:"scope"`
	DataType    types.String `tfsdk:"data_type"`
}

func NewAutomationVariableDataSource() datasource.DataSource {
	return &AutomationVariableDataSource{}
}

func (d *AutomationVariableDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation_variable"
}

func (d *AutomationVariableDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to read a JumpCloud automation variable (a command variable).\n\n" +
			"~> This data source uses an API that JumpCloud has not published. It may change without notice.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the automation variable. Exactly one of id or name must be specified.",
				Optional:    true,
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the automation variable. Exactly one of id or name must be specified.",
				Optional:    true,
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "The description of the variable.",
				Computed:    true,
			},
			"secret": schema.BoolAttribute{
				Description: "Whether the value is a secret.",
				Computed:    true,
			},
			"value": schema.StringAttribute{
				Description: "The value of the variable. It is null for a secret, which JumpCloud never returns.",
				Computed:    true,
			},
			"scope": schema.StringAttribute{
				Description: "The scope of the variable: `ORGANIZATION` or `LOCAL`.",
				Computed:    true,
			},
			"data_type": schema.StringAttribute{
				Description: "The data type of the value.",
				Computed:    true,
			},
		},
	}
}

func (d *AutomationVariableDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *AutomationVariableDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AutomationVariableDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasID := !config.ID.IsNull() && !config.ID.IsUnknown()
	hasName := !config.Name.IsNull() && !config.Name.IsUnknown()

	if !hasID && !hasName {
		resp.Diagnostics.AddError("Missing attribute", "Exactly one of 'id' or 'name' must be specified.")
		return
	}
	if hasID && hasName {
		resp.Diagnostics.AddError("Conflicting attributes", "Only one of 'id' or 'name' may be specified.")
		return
	}

	var v *client.AutomationVariable
	var err error

	if hasID {
		v, err = d.client.GetAutomationVariable(ctx, config.ID.ValueString())
	} else {
		v, err = d.client.GetAutomationVariableByName(ctx, config.Name.ValueString())
	}

	if err != nil {
		resp.Diagnostics.AddError("Error reading automation variable", err.Error())
		return
	}

	config.ID = types.StringValue(v.ID)
	config.Name = types.StringValue(v.Name)
	if v.Description != "" {
		config.Description = types.StringValue(v.Description)
	} else {
		config.Description = types.StringNull()
	}
	config.Secret = types.BoolValue(v.Secret)
	config.Scope = types.StringValue(v.Scope)
	config.DataType = types.StringValue(v.DataType)
	if v.Secret {
		config.Value = types.StringNull()
	} else {
		config.Value = types.StringValue(v.Value)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
