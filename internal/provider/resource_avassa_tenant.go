package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/avassa-systems/terraform-provider-avassa/internal/provider/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &avassaTenantResource{}
var _ resource.ResourceWithImportState = &avassaTenantResource{}
var _ resource.ResourceWithConfigure = &avassaTenantResource{}

func NewAvassaTenantResource() resource.Resource {
	return &avassaTenantResource{}
}

type avassaTenantResource struct {
	client *clients.Client
}

func (r *avassaTenantResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (r *avassaTenantResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*clients.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *clients.Client, got %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *avassaTenantResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Avassa tenant resources.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique tenant identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"descriptive_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Free form name of the tenant.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"kind": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Tenant kind (system, site-provider, application-owner).",
				Validators: []validator.String{
					stringvalidator.OneOf("system", "site-provider", "application-owner"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"policies": schema.ListAttribute{
				Required:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Policies assigned to the tenant.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
			},
			"resource_profile": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource profile applied to the tenant. If set, must be between 1-63 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

type tenantModel struct {
	Name            types.String `tfsdk:"name"`
	DescriptiveName types.String `tfsdk:"descriptive_name"`
	Kind            types.String `tfsdk:"kind"`
	Policies        types.List   `tfsdk:"policies"`
	ResourceProfile types.String `tfsdk:"resource_profile"`
}

func (r *avassaTenantResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan tenantModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tenant, diags := buildTenantModel(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.CreateTenant(ctx, r.client, tenant)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaTenantResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state tenantModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.GetTenant(ctx, r.client, state.Name.ValueString())
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	if result.NotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	state.Name = types.StringValue(result.Tenant.Name)
	state.Kind = types.StringValue(result.Tenant.Kind)

	state.DescriptiveName = types.StringPointerValue(result.Tenant.DescriptiveName)
	state.ResourceProfile = types.StringPointerValue(result.Tenant.ResourceProfile)

	listValue, listDiags := types.ListValueFrom(ctx, types.StringType, result.Tenant.Policies)
	resp.Diagnostics.Append(listDiags...)
	if !resp.Diagnostics.HasError() {
		state.Policies = listValue
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *avassaTenantResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan tenantModel
	var prior tenantModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tenant, expandDiags := buildTenantModel(ctx, &plan)
	resp.Diagnostics.Append(expandDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))

	result, err := clients.UpdateTenant(ctx, r.client, tenant, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaTenantResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state tenantModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics)

	_, err := clients.DeleteTenant(ctx, r.client, state.Name.ValueString(), ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, "", &resp.Diagnostics)
}

func (r *avassaTenantResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func buildTenantModel(ctx context.Context, model *tenantModel) (*sdk.Tenant, diag.Diagnostics) {
	var diags diag.Diagnostics

	strPolicies := []string{}
	diags = model.Policies.ElementsAs(ctx, &strPolicies, false)
	if diags.HasError() {
		return nil, diags
	}

	tenant := &sdk.Tenant{
		Name:     model.Name.ValueString(),
		Kind:     model.Kind.ValueString(),
		Policies: strPolicies,
	}
	if !model.DescriptiveName.IsNull() {
		v := model.DescriptiveName.ValueString()
		tenant.DescriptiveName = &v
	}
	if !model.ResourceProfile.IsNull() {
		v := model.ResourceProfile.ValueString()
		tenant.ResourceProfile = &v
	}

	return tenant, diags
}
