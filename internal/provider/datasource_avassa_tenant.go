package provider

import (
	"context"
	"fmt"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &avassaTenantDataSource{}
var _ datasource.DataSourceWithConfigure = &avassaTenantDataSource{}

func NewAvassaTenantDataSource() datasource.DataSource {
	return &avassaTenantDataSource{}
}

type avassaTenantDataSource struct {
	client *clients.Client
}

func (d *avassaTenantDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (d *avassaTenantDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*clients.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected DataSource Configure Type",
			fmt.Sprintf("Expected *clients.Client, got %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *avassaTenantDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Data source for Avassa tenant.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique tenant identifier.",
			},
			"descriptive_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Free form name of the tenant.",
			},
			"kind": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Tenant kind (system, site-provider, application-owner).",
			},
			"policies": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Policies assigned to the tenant.",
			},
			"resource_profile": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Resource profile applied to the tenant.",
			},
		},
	}
}

type tenantDataSourceModel struct {
	Name            types.String `tfsdk:"name"`
	DescriptiveName types.String `tfsdk:"descriptive_name"`
	Kind            types.String `tfsdk:"kind"`
	Policies        types.List   `tfsdk:"policies"`
	ResourceProfile types.String `tfsdk:"resource_profile"`
}

func (d *avassaTenantDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data tenantDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.GetTenant(ctx, d.client, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read tenant, got error: %s", err))
		return
	}

	if result.NotFound {
		resp.Diagnostics.AddError("Resource Not Found", fmt.Sprintf("Tenant %s not found", data.Name.ValueString()))
		return
	}

	data.Name = types.StringValue(result.Tenant.Name)
	data.Kind = types.StringValue(result.Tenant.Kind)

	data.DescriptiveName = types.StringPointerValue(result.Tenant.DescriptiveName)
	data.ResourceProfile = types.StringPointerValue(result.Tenant.ResourceProfile)

	listValue, listDiags := types.ListValueFrom(ctx, types.StringType, result.Tenant.Policies)
	resp.Diagnostics.Append(listDiags...)
	if !resp.Diagnostics.HasError() {
		data.Policies = listValue
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
