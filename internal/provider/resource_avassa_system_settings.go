package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/avassa-systems/terraform-provider-avassa/internal/provider/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &avassaSystemSettingsResource{}
var _ resource.ResourceWithConfigure = &avassaSystemSettingsResource{}

func NewAvassaSystemSettingsResource() resource.Resource {
	return &avassaSystemSettingsResource{}
}

type avassaSystemSettingsResource struct {
	client *clients.Client
}

func (r *avassaSystemSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_settings"
}

func (r *avassaSystemSettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *avassaSystemSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Avassa system settings.",
		Attributes: map[string]schema.Attribute{
			"resource_profile": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource profile applied across all sites.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"sites_disconnected_grace_period": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Maximum duration a site may stay offline (for example 90d).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					durationString(),
				},
			},
			"sites_application_owner_location_resolution": schema.Int32Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Number of decimals exposed in site coordinates to application owners.",
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
			"sites_location_publish_interval": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Minimum interval between site location updates.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					durationString(),
				},
			},
			"sites_location_persist_interval": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Minimum interval for persisting site locations at the control tower.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					durationString(),
				},
			},
			"system_volumes": schema.ListNestedAttribute{
				MarkdownDescription: "System volumes available to containers.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Unique volume identifier.",
						},
						"path": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Absolute host filesystem path to expose.",
						},
						"mode": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Mount mode (read-only or read-write).",
							Validators: []validator.String{
								stringvalidator.OneOf("read-only", "read-write"),
							},
						},
					},
				},
			},
			"device_labels": schema.ListNestedAttribute{
				MarkdownDescription: "Device labels exposed to applications.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"label": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Device label name.",
						},
						"udev_patterns": schema.ListAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: "Udev match patterns (== or !=).",
						},
					},
				},
			},
			"gpu_labels": schema.ListNestedAttribute{
				MarkdownDescription: "GPU labels exposed to applications.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"label": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "GPU label name.",
						},
						"max_number_gpus": schema.Int32Attribute{
							Optional:            true,
							MarkdownDescription: "Maximum GPUs per container under this label.",
						},
						"all": schema.BoolAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Select all GPUs on each host when true.",
							Validators: []validator.Bool{
								boolvalidator.ConflictsWith(
									path.MatchRelative().AtParent().AtName("gpu_patterns"),
								),
							},
						},
						"gpu_patterns": schema.ListAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: "GPU match expressions.",
						},
					},
				},
			},
		},
	}
}

type systemSettingsModel struct {
	ResourceProfile                         types.String `tfsdk:"resource_profile"`
	SitesDisconnectedGracePeriod            types.String `tfsdk:"sites_disconnected_grace_period"`
	SitesApplicationOwnerLocationResolution types.Int32  `tfsdk:"sites_application_owner_location_resolution"`
	SitesLocationPublishInterval            types.String `tfsdk:"sites_location_publish_interval"`
	SitesLocationPersistInterval            types.String `tfsdk:"sites_location_persist_interval"`
	SystemVolumes                           types.List   `tfsdk:"system_volumes"`
	DeviceLabels                            types.List   `tfsdk:"device_labels"`
	GPULabels                               types.List   `tfsdk:"gpu_labels"`
}

type systemVolumeModel struct {
	Name types.String `tfsdk:"name"`
	Path types.String `tfsdk:"path"`
	Mode types.String `tfsdk:"mode"`
}

type deviceLabelModel struct {
	Label        types.String `tfsdk:"label"`
	UdevPatterns types.List   `tfsdk:"udev_patterns"`
}

type gpuLabelModel struct {
	Label         types.String `tfsdk:"label"`
	MaxNumberGPUs types.Int32  `tfsdk:"max_number_gpus"`
	All           types.Bool   `tfsdk:"all"`
	GPUPatterns   types.List   `tfsdk:"gpu_patterns"`
}

func (r *avassaSystemSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan systemSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, diags := buildSystemSettingsModel(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := clients.UpdateSystemSettings(ctx, r.client, settings, "")
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	result, err := clients.GetSystemSettings(ctx, r.client)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	plan.SitesDisconnectedGracePeriod = types.StringPointerValue(result.Settings.Sites.DisconnectedGracePeriod)
	if result.Settings.Sites.ApplicationOwnerLocationResolution != nil {
		plan.SitesApplicationOwnerLocationResolution = types.Int32Value(int32(*result.Settings.Sites.ApplicationOwnerLocationResolution))
	} else {
		plan.SitesApplicationOwnerLocationResolution = types.Int32Null()
	}
	plan.SitesLocationPublishInterval = types.StringPointerValue(result.Settings.Sites.LocationPublishInterval)
	plan.SitesLocationPersistInterval = types.StringPointerValue(result.Settings.Sites.LocationPersistInterval)
	plan.GPULabels, _ = common.ListValueFromGPULabels(result.Settings.GPULabels)

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaSystemSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state systemSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.GetSystemSettings(ctx, r.client)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	if result.NotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	updated, diags := buildStateFromSystemSettings(ctx, state, result.Settings)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

func (r *avassaSystemSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan systemSettingsModel
	var prior systemSettingsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, payloadDiags := buildSystemSettingsModel(ctx, &plan)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))

	result, err := clients.UpdateSystemSettings(ctx, r.client, settings, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaSystemSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))

	_, err := clients.DeleteSystemSettings(ctx, r.client, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, "", &resp.Diagnostics)
}

func buildSystemSettingsModel(ctx context.Context, model *systemSettingsModel) (*sdk.SystemSettings, diag.Diagnostics) {
	var diags diag.Diagnostics

	settings := &sdk.SystemSettings{
		Sites: &sdk.SystemSettingsSites{},
	}

	settings.ResourceProfile = model.ResourceProfile.ValueStringPointer()
	settings.Sites.DisconnectedGracePeriod = model.SitesDisconnectedGracePeriod.ValueStringPointer()
	if !model.SitesApplicationOwnerLocationResolution.IsNull() && !model.SitesApplicationOwnerLocationResolution.IsUnknown() {
		v := int(model.SitesApplicationOwnerLocationResolution.ValueInt32())
		settings.Sites.ApplicationOwnerLocationResolution = &v
	}
	settings.Sites.LocationPublishInterval = model.SitesLocationPublishInterval.ValueStringPointer()
	settings.Sites.LocationPersistInterval = model.SitesLocationPersistInterval.ValueStringPointer()

	var volumes []systemVolumeModel
	diags.Append(model.SystemVolumes.ElementsAs(ctx, &volumes, false)...)
	if diags.HasError() {
		return nil, diags
	}

	for _, volume := range volumes {
		name := volume.Name.ValueString()
		path := volume.Path.ValueString()
		svol := sdk.SystemVolume{
			Name: name,
			Path: path,
		}
		svol.Mode = volume.Mode.ValueStringPointer()
		settings.SystemVolumes = append(settings.SystemVolumes, svol)
	}

	var deviceLabels []deviceLabelModel
	diags.Append(model.DeviceLabels.ElementsAs(ctx, &deviceLabels, false)...)
	if diags.HasError() {
		return nil, diags
	}

	for _, deviceLabel := range deviceLabels {
		var patterns []string
		diags.Append(deviceLabel.UdevPatterns.ElementsAs(ctx, &patterns, false)...)
		if diags.HasError() {
			return nil, diags
		}
		dlabel := sdk.DeviceLabel{
			Label:        deviceLabel.Label.ValueString(),
			UdevPatterns: patterns,
		}

		settings.DeviceLabels = append(settings.DeviceLabels, dlabel)
	}

	var gpuLabels []gpuLabelModel
	diags.Append(model.GPULabels.ElementsAs(ctx, &gpuLabels, false)...)
	if diags.HasError() {
		return nil, diags
	}

	for _, gpuLabel := range gpuLabels {
		glabel := sdk.GPULabel{
			Label: gpuLabel.Label.ValueString(),
		}
		if !gpuLabel.All.IsNull() && !gpuLabel.All.IsUnknown() {
			glabel.All = gpuLabel.All.ValueBoolPointer()
		}

		glabel.MaxNumberGPUs = gpuLabel.MaxNumberGPUs.ValueInt32Pointer()

		var patterns []string
		diags.Append(gpuLabel.GPUPatterns.ElementsAs(ctx, &patterns, false)...)
		if diags.HasError() {
			return nil, diags
		}
		if len(patterns) > 0 {
			glabel.GPUPatterns = patterns
		}

		settings.GPULabels = append(settings.GPULabels, glabel)
	}

	return settings, diags
}

func buildStateFromSystemSettings(ctx context.Context, state systemSettingsModel, settings *sdk.SystemSettings) (systemSettingsModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	state.ResourceProfile = types.StringPointerValue(settings.ResourceProfile)

	state.SitesDisconnectedGracePeriod = types.StringPointerValue(settings.Sites.DisconnectedGracePeriod)
	if settings.Sites.ApplicationOwnerLocationResolution != nil {
		state.SitesApplicationOwnerLocationResolution = types.Int32Value(int32(*settings.Sites.ApplicationOwnerLocationResolution))
	} else {
		state.SitesApplicationOwnerLocationResolution = types.Int32Null()
	}
	state.SitesLocationPublishInterval = types.StringPointerValue(settings.Sites.LocationPublishInterval)
	state.SitesLocationPersistInterval = types.StringPointerValue(settings.Sites.LocationPersistInterval)

	systemVolumes, systemVolumesDiags := common.ListValueFromSystemVolumes(settings.SystemVolumes)
	diags.Append(systemVolumesDiags...)
	if !diags.HasError() {
		state.SystemVolumes = systemVolumes
	}

	deviceLabels, deviceLabelsDiags := common.ListValueFromDeviceLabels(settings.DeviceLabels)
	diags.Append(deviceLabelsDiags...)
	if !diags.HasError() {
		state.DeviceLabels = deviceLabels
	}

	gpuLabels, gpuLabelsDiags := common.ListValueFromGPULabels(settings.GPULabels)
	diags.Append(gpuLabelsDiags...)
	if !diags.HasError() {
		state.GPULabels = gpuLabels
	}

	return state, diags
}
