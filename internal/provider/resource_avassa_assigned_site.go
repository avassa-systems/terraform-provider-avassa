package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/avassa-systems/terraform-provider-avassa/internal/provider/common"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &avassaAssignedSiteResource{}
var _ resource.ResourceWithImportState = &avassaAssignedSiteResource{}

func NewAvassaAssignedSiteResource() resource.Resource {
	return &avassaAssignedSiteResource{}
}

type avassaAssignedSiteResource struct {
	client *clients.Client
}

type avassaAssignedSiteModel struct {
	Site         types.String `tfsdk:"site"`
	Tenant       types.String `tfsdk:"tenant"`
	Labels       types.Map    `tfsdk:"labels"`
	SiteProfiles types.List   `tfsdk:"site_profiles"`
}

func (r *avassaAssignedSiteResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_assigned_site"
}

func (r *avassaAssignedSiteResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *avassaAssignedSiteResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Avassa assigned site configuration.",
		Attributes: map[string]schema.Attribute{
			"site": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the assigned site.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tenant": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The tenant the site is assigned to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"labels": schema.MapAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "Labels assigned to the site.",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
			"site_profiles": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "Site profiles applied to this site.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *avassaAssignedSiteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan avassaAssignedSiteModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	siteModel, modelDiags := buildAssignedSiteModel(ctx, &plan)
	resp.Diagnostics.Append(modelDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.CreateAssignedSite(ctx, r.client, siteModel)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaAssignedSiteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state avassaAssignedSiteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	site := state.Site.ValueString()
	tenant := state.Tenant.ValueString()
	if site == "" || tenant == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	readResp, err := clients.GetAssignedSite(ctx, r.client, tenant, site)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	if readResp.NotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, readResp.ETag, &resp.Diagnostics)

	updated, stateDiags := buildStateFromAssignedSite(ctx, state, readResp.AssignedSite)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

func (r *avassaAssignedSiteResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Since all attributes are RequiresReplace, Update should technically not be called.
}

func (r *avassaAssignedSiteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state avassaAssignedSiteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	site := state.Site.ValueString()
	tenant := state.Tenant.ValueString()
	if site == "" || tenant == "" {
		return
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))
	_, err := clients.DeleteAssignedSite(ctx, r.client, tenant, site, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, "", &resp.Diagnostics)
}

func (r *avassaAssignedSiteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, "/")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: tenant/site. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("tenant"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("site"), idParts[1])...)
}

func buildAssignedSiteModel(ctx context.Context, model *avassaAssignedSiteModel) (*sdk.AssignedSite, diag.Diagnostics) {
	var diags diag.Diagnostics

	site := &sdk.AssignedSite{
		Site:   model.Site.ValueString(),
		Tenant: model.Tenant.ValueString(),
	}

	if !model.Labels.IsNull() {
		labels := make(map[string]string)
		diags.Append(model.Labels.ElementsAs(ctx, &labels, false)...)
		site.Labels = labels
	}

	if !model.SiteProfiles.IsNull() {
		var list []string
		diags.Append(model.SiteProfiles.ElementsAs(ctx, &list, false)...)
		site.SiteProfiles = list
	}

	return site, diags
}

func buildStateFromAssignedSite(ctx context.Context, state avassaAssignedSiteModel, site *sdk.AssignedSite) (avassaAssignedSiteModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	state.Site = types.StringValue(site.Site)
	// Tenant is not returned in the body usually, but we keep it from state/plan
	// If the API returned it, we would update it here.
	// state.Tenant = types.StringValue(site.Tenant)

	if len(site.Labels) > 0 {
		labels, d := types.MapValueFrom(ctx, types.StringType, site.Labels)
		diags.Append(d...)
		state.Labels = labels
	} else {
		state.Labels = types.MapNull(types.StringType)
	}

	if len(site.SiteProfiles) > 0 {
		l, d := types.ListValueFrom(ctx, types.StringType, site.SiteProfiles)
		diags.Append(d...)
		state.SiteProfiles = l
	} else {
		state.SiteProfiles = types.ListNull(types.StringType)
	}

	return state, diags
}
