package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/avassa-systems/terraform-provider-avassa/internal/provider/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &avassaSystemSiteProfileResource{}
var _ resource.ResourceWithImportState = &avassaSystemSiteProfileResource{}
var _ resource.ResourceWithConfigure = &avassaSystemSiteProfileResource{}

var siteProfileWindowAttrTypes = map[string]attr.Type{
	"days_of_week": types.ListType{ElemType: types.StringType},
	"start_time":   types.StringType,
	"timezone":     types.StringType,
	"duration":     types.StringType,
}

var siteProfileWindowObjectType = types.ObjectType{ //nolint:gochecknoglobals
	AttrTypes: siteProfileWindowAttrTypes,
}

var siteProfileStartTimePattern = regexp.MustCompile(`^(?:[01]\d|2[0-3]):[0-5]\d$`) //nolint:gochecknoglobals

type siteProfileModel struct {
	Name                      types.String `tfsdk:"name"`
	MaintenanceWindows        types.List   `tfsdk:"maintenance_window"`
	ApplicationUpgradeWindows types.List   `tfsdk:"application_upgrade_window"`
}

type siteProfileWindowModel struct {
	DaysOfWeek types.List   `tfsdk:"days_of_week"`
	StartTime  types.String `tfsdk:"start_time"`
	Timezone   types.String `tfsdk:"timezone"`
	Duration   types.String `tfsdk:"duration"`
}

func NewAvassaSystemSiteProfileResource() resource.Resource {
	return &avassaSystemSiteProfileResource{}
}

type avassaSystemSiteProfileResource struct {
	client *clients.Client
}

func (r *avassaSystemSiteProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_site_profile"
}

func (r *avassaSystemSiteProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *avassaSystemSiteProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Avassa system site profile resources.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique site profile identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"maintenance_window": schema.ListNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Maintenance windows that control when system upgrades are allowed.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"days_of_week": schema.ListAttribute{
							ElementType:         types.StringType,
							Required:            true,
							MarkdownDescription: "Days of the week when the window is active.",
							Validators: []validator.List{
								listvalidator.SizeAtLeast(1),
								listvalidator.UniqueValues(),
								listvalidator.ValueStringsAre(
									stringvalidator.OneOfCaseInsensitive("monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"),
								),
							},
						},
						"start_time": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Start time in hh:mm format.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(siteProfileStartTimePattern, "start_time must be in hh:mm format"),
							},
						},
						"timezone": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Timezone for the start time (UTC or site-local).",
							Validators: []validator.String{
								stringvalidator.OneOf("UTC", "site-local"),
							},
						},
						"duration": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Duration of the window.",
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
							Validators: []validator.String{
								durationString(),
							},
						},
					},
				},
			},
			"application_upgrade_window": schema.ListNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Windows that control when application upgrades are allowed.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"days_of_week": schema.ListAttribute{
							ElementType:         types.StringType,
							Required:            true,
							MarkdownDescription: "Days of the week when the window is active.",
							Validators: []validator.List{
								listvalidator.SizeAtLeast(1),
								listvalidator.UniqueValues(),
								listvalidator.ValueStringsAre(
									stringvalidator.OneOfCaseInsensitive("monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"),
								),
							},
						},
						"start_time": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Start time in hh:mm format.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(siteProfileStartTimePattern, "start_time must be in hh:mm format"),
							},
						},
						"timezone": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Timezone for the start time (UTC or site-local).",
							Validators: []validator.String{
								stringvalidator.OneOf("UTC", "site-local"),
							},
						},
						"duration": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Duration of the window.",
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
							Validators: []validator.String{
								durationString(),
							},
						},
					},
				},
			},
		},
	}
}

func (r *avassaSystemSiteProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan siteProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	profile, payloadDiags := buildSiteProfileModel(ctx, &plan)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.CreateSiteProfile(ctx, r.client, profile)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaSystemSiteProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state siteProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.GetSiteProfile(ctx, r.client, state.Name.ValueString())
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	if result.NotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	state.Name = types.StringValue(result.SiteProfile.Name)

	maintenanceWindows, diags := flattenSiteProfileWindows(ctx, result.SiteProfile.MaintenanceWindows)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.MaintenanceWindows = maintenanceWindows

	appUpgradeWindows, diags := flattenSiteProfileWindows(ctx, result.SiteProfile.ApplicationUpgradeWindows)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.ApplicationUpgradeWindows = appUpgradeWindows

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *avassaSystemSiteProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan siteProfileModel
	var prior siteProfileModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	profile, payloadDiags := buildSiteProfileModel(ctx, &plan)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))

	result, err := clients.UpdateSiteProfile(ctx, r.client, profile, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaSystemSiteProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state siteProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))

	_, err := clients.DeleteSiteProfile(ctx, r.client, state.Name.ValueString(), ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, "", &resp.Diagnostics)
}

func (r *avassaSystemSiteProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

// Helper functions

func buildSiteProfileModel(ctx context.Context, model *siteProfileModel) (*sdk.SiteProfile, diag.Diagnostics) {
	var diags diag.Diagnostics

	profile := &sdk.SiteProfile{
		Name: model.Name.ValueString(),
	}

	items, listDiags := expandSiteProfileWindows(ctx, model.MaintenanceWindows)
	diags.Append(listDiags...)
	if diags.HasError() {
		return nil, diags
	}
	if len(items) > 0 {
		profile.MaintenanceWindows = items
	}

	items, listDiags = expandSiteProfileWindows(ctx, model.ApplicationUpgradeWindows)
	diags.Append(listDiags...)
	if diags.HasError() {
		return nil, diags
	}
	if len(items) > 0 {
		profile.ApplicationUpgradeWindows = items
	}

	return profile, diags
}

func expandSiteProfileWindows(ctx context.Context, value types.List) ([]sdk.SiteProfileWindow, diag.Diagnostics) {
	var diags diag.Diagnostics

	if value.IsNull() || value.IsUnknown() {
		return nil, diags
	}

	var items []siteProfileWindowModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil, diags
	}

	result := make([]sdk.SiteProfileWindow, 0, len(items))

	for _, item := range items {
		var rawDays []string
		dayDiags := item.DaysOfWeek.ElementsAs(ctx, &rawDays, false)
		diags.Append(dayDiags...)
		if dayDiags.HasError() {
			continue
		}

		filteredDays := make([]string, 0, len(rawDays))
		for _, day := range rawDays {
			day = strings.ToUpper(string(day[0])) + strings.ToLower(day[1:])
			filteredDays = append(filteredDays, day)
		}

		window := sdk.SiteProfileWindow{
			DaysOfWeek: strings.Join(filteredDays, ", "),
			StartTime:  item.StartTime.ValueString(),
			Timezone:   item.Timezone.ValueString(),
		}

		if !item.Duration.IsNull() {
			v := item.Duration.ValueString()
			window.Duration = &v
		}

		result = append(result, window)
	}

	return result, diags
}

func flattenSiteProfileWindows(_ context.Context, windows []sdk.SiteProfileWindow) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics

	if len(windows) == 0 {
		return types.ListNull(siteProfileWindowObjectType), diags
	}

	values := make([]attr.Value, 0, len(windows))
	for _, window := range windows {
		daysValue := types.ListNull(types.ListType{ElemType: types.StringType})
		dayValues := buildWeekdayList(window.DaysOfWeek)
		if len(dayValues) > 0 {
			listValue, listDiags := types.ListValue(types.StringType, dayValues)
			diags.Append(listDiags...)
			if listDiags.HasError() {
				return types.ListNull(siteProfileWindowObjectType), diags
			}

			daysValue = listValue
		}

		obj, objDiags := types.ObjectValue(siteProfileWindowAttrTypes, map[string]attr.Value{
			"days_of_week": daysValue,
			"start_time":   types.StringValue(window.StartTime),
			"timezone":     types.StringValue(window.Timezone),
			"duration":     types.StringPointerValue(window.Duration),
		})
		diags.Append(objDiags...)
		if diags.HasError() {
			return types.ListNull(siteProfileWindowObjectType), diags
		}

		values = append(values, obj)
	}

	listValue, listDiags := types.ListValue(siteProfileWindowObjectType, values)
	diags.Append(listDiags...)

	if diags.HasError() {
		return types.ListNull(siteProfileWindowObjectType), diags
	}

	return listValue, diags
}

func buildWeekdayList(raw string) []attr.Value {
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ", ")
	if len(parts) == 1 {
		parts = strings.Split(raw, ",")
	}
	values := make([]attr.Value, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}

		values = append(values, types.StringValue(part))
	}

	return values
}
