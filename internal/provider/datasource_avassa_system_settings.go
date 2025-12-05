package provider

import (
	"context"
	"fmt"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &avassaSystemSettingsDataSource{}
var _ datasource.DataSourceWithConfigure = &avassaSystemSettingsDataSource{}

func NewAvassaSystemSettingsDataSource() datasource.DataSource {
	return &avassaSystemSettingsDataSource{}
}

type avassaSystemSettingsDataSource struct {
	client *clients.Client
}

func (d *avassaSystemSettingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_settings"
}

func (d *avassaSystemSettingsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *avassaSystemSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Data source for Avassa system settings.",
		Attributes: map[string]schema.Attribute{
			"resource_profile": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Resource profile applied across all sites.",
			},
			"sites_disconnected_grace_period": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Maximum duration a site may stay offline (for example 90d).",
			},
			"sites_application_owner_location_resolution": schema.Int32Attribute{
				Computed:            true,
				MarkdownDescription: "Number of decimals exposed in site coordinates to application owners.",
			},
			"sites_location_publish_interval": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Minimum interval between site location updates.",
			},
			"sites_location_persist_interval": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Minimum interval for persisting site locations at the control tower.",
			},
			"system_volumes": schema.ListNestedAttribute{
				MarkdownDescription: "System volumes available to containers.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Unique volume identifier.",
						},
						"path": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Absolute host filesystem path to expose.",
						},
						"mode": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Mount mode (read-only or read-write).",
						},
					},
				},
			},
			"device_labels": schema.ListNestedAttribute{
				MarkdownDescription: "Device labels exposed to applications.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"label": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Device label name.",
						},
						"udev_patterns": schema.ListAttribute{
							ElementType:         types.StringType,
							Computed:            true,
							MarkdownDescription: "Udev match patterns (== or !=).",
						},
					},
				},
			},
			"gpu_labels": schema.ListNestedAttribute{
				MarkdownDescription: "GPU labels exposed to applications.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"label": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "GPU label name.",
						},
						"max_number_gpus": schema.Int32Attribute{
							Computed:            true,
							MarkdownDescription: "Maximum GPUs per container under this label.",
						},
						"all": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Select all GPUs on each host when true.",
						},
						"gpu_patterns": schema.ListAttribute{
							ElementType:         types.StringType,
							Computed:            true,
							MarkdownDescription: "GPU match expressions.",
						},
					},
				},
			},
		},
	}
}

func (d *avassaSystemSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data systemSettingsModel

	result, err := clients.GetSystemSettings(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read system settings, got error: %s", err))
		return
	}

	if result.NotFound {
		resp.Diagnostics.AddError("Resource Not Found", "System settings not found")
		return
	}

	updated, stateDiags := buildStateFromSystemSettings(ctx, data, result.Settings)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}
