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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &avassaSystemSiteResource{}
var _ resource.ResourceWithImportState = &avassaSystemSiteResource{}

func NewAvassaSystemSiteResource() resource.Resource {
	return &avassaSystemSiteResource{}
}

type avassaSystemSiteResource struct {
	client *clients.Client
}

type avassaSystemSiteModel struct {
	Name                          types.String                    `tfsdk:"name"`
	DescriptiveName               types.String                    `tfsdk:"descriptive_name"`
	Type                          types.String                    `tfsdk:"type"`
	ParentSite                    types.String                    `tfsdk:"parent_site"`
	WhenDisconnected              types.String                    `tfsdk:"when_disconnected"`
	Location                      *siteLocationModel              `tfsdk:"location"`
	Description                   types.String                    `tfsdk:"description"`
	Labels                        types.Map                       `tfsdk:"labels"`
	SystemVolumes                 []siteSystemVolumeModel         `tfsdk:"system_volumes"`
	DeviceLabels                  []siteDeviceLabelModel          `tfsdk:"device_labels"`
	GPULabels                     []siteGPULabelModel             `tfsdk:"gpu_labels"`
	Quarantined                   types.Bool                      `tfsdk:"quarantined"`
	ApplicationUpgradesBlocked    types.Bool                      `tfsdk:"application_upgrades_blocked"`
	AllowLocalUnseal              types.Bool                      `tfsdk:"allow_local_unseal"`
	SyncTime                      types.Bool                      `tfsdk:"sync_time"`
	InterClusterAddress           *siteAddressModel               `tfsdk:"inter_cluster_address"`
	ParentClusterAddress          *siteParentClusterAddressModel  `tfsdk:"parent_cluster_address"`
	Cluster                       *siteClusterModel               `tfsdk:"cluster"`
	ResourceProfile               types.String                    `tfsdk:"resource_profile"`
	IngressAllocationMethod       types.String                    `tfsdk:"ingress_allocation_method"`
	IngressIPv4AddressRanges      []siteIngressIPv4RangeModel     `tfsdk:"ingress_ipv4_address_ranges"`
	IngressDHCPClientIDSitePrefix types.String                    `tfsdk:"ingress_dhcp_client_id_site_prefix"`
	IngressDHCPClientFQDNOption   *siteIngressDHCPFQDNOptionModel `tfsdk:"ingress_dhcp_client_fqdn_option"`
	ManagementIPv4AccessList      types.List                      `tfsdk:"management_ipv4_access_list"`
	SiteProfiles                  types.List                      `tfsdk:"site_profiles"`
	Hosts                         []siteHostModel                 `tfsdk:"hosts"`
}

type siteLocationModel struct {
	Latitude    types.Float64 `tfsdk:"latitude"`
	Longitude   types.Float64 `tfsdk:"longitude"`
	Description types.String  `tfsdk:"description"`
}

type siteSystemVolumeModel struct {
	Name types.String `tfsdk:"name"`
	Path types.String `tfsdk:"path"`
	Mode types.String `tfsdk:"mode"`
}

type siteDeviceLabelModel struct {
	Label        types.String `tfsdk:"label"`
	UdevPatterns types.List   `tfsdk:"udev_patterns"`
}

type siteGPULabelModel struct {
	Label         types.String `tfsdk:"label"`
	MaxNumberGPUs types.Int32  `tfsdk:"max_number_gpus"`
	All           types.Bool   `tfsdk:"all"`
	GPUPatterns   types.List   `tfsdk:"gpu_patterns"`
}

type siteAddressModel struct {
	DNSName types.String `tfsdk:"dnsname"`
	IP      types.List   `tfsdk:"ip"`
}

type siteParentClusterAddressModel struct {
	DNSName types.String `tfsdk:"dnsname"`
	IP      types.List   `tfsdk:"ip"`
	CACert  types.String `tfsdk:"ca_cert"`
}

type siteClusterModel struct {
	SiteNetworks types.List `tfsdk:"site_networks"`
}

type siteIngressIPv4RangeModel struct {
	Range               types.String `tfsdk:"range"`
	NetworkPrefixLength types.Int64  `tfsdk:"network_prefix_length"`
	Labels              types.Map    `tfsdk:"labels"`
}

type siteIngressDHCPFQDNOptionModel struct {
	Enabled        types.Bool   `tfsdk:"enabled"`
	LegacyEncoding types.Bool   `tfsdk:"legacy_encoding"`
	DomainSuffix   types.String `tfsdk:"domain_suffix"`
}

type siteHostModel struct {
	HostID            types.String                    `tfsdk:"host_id"`
	Controller        types.Bool                      `tfsdk:"controller"`
	Proxy             *siteHostProxyModel             `tfsdk:"proxy"`
	Labels            types.Map                       `tfsdk:"labels"`
	ResourceProfile   types.String                    `tfsdk:"resource_profile"`
	LocalVolumes      []siteHostLocalVolumeModel      `tfsdk:"local_volumes"`
	NetworkInterfaces []siteHostNetworkInterfaceModel `tfsdk:"network_interfaces"`
	MaintenanceMode   types.String                    `tfsdk:"maintenance_mode"`
	Quarantined       types.Bool                      `tfsdk:"quarantined"`
}

type siteHostProxyModel struct {
	ActProxy      types.Bool                       `tfsdk:"act_proxy"`
	NetworkAccess *siteHostProxyNetworkAccessModel `tfsdk:"network_access"`
	APIPort       types.Int64                      `tfsdk:"api_port"`
	RegistryPort  types.Int64                      `tfsdk:"registry_port"`
	VolgaPort     types.Int64                      `tfsdk:"volga_port"`
}

type siteHostProxyNetworkAccessModel struct {
	AllowAll      types.Bool   `tfsdk:"allow_all"`
	DenyAll       types.Bool   `tfsdk:"deny_all"`
	DefaultAction types.String `tfsdk:"default_action"`
	Rules         types.Map    `tfsdk:"rules"`
}

type siteHostLocalVolumeModel struct {
	Name   types.String `tfsdk:"name"`
	Path   types.String `tfsdk:"path"`
	Size   types.String `tfsdk:"size"`
	Labels types.Map    `tfsdk:"labels"`
}

type siteHostNetworkInterfaceModel struct {
	Name                        types.String                `tfsdk:"name"`
	HostInterfaceName           types.String                `tfsdk:"host_interface_name"`
	HostInterfaceByDefaultRoute types.Bool                  `tfsdk:"host_interface_by_default_route"`
	HostInterfaceByDestination  types.String                `tfsdk:"host_interface_by_destination"`
	IngressIPv4AddressRanges    []siteIngressIPv4RangeModel `tfsdk:"ingress_ipv4_address_ranges"`
	Labels                      types.Map                   `tfsdk:"labels"`
}

func (r *avassaSystemSiteResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_site"
}

func (r *avassaSystemSiteResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *avassaSystemSiteResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Avassa system site resources.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique site identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"descriptive_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Free form name of the site.",
			},
			"type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Site type.",
				Default:             stringdefault.StaticString("edge"),
				Validators: []validator.String{
					stringvalidator.OneOf("edge", "top"),
				},
			},
			"parent_site": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Parent site configured under topology.",
				Default:             stringdefault.StaticString("control-tower"),
			},
			"when_disconnected": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Action to take when the site loses connectivity.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Description of the site.",
			},
			"resource_profile": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource profile applied to the site.",
			},
			"ingress_allocation_method": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Ingress allocation method used by the site.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ingress_dhcp_client_id_site_prefix": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Prefix appended to DHCP client identifiers for the site.",
			},
			"labels": schema.MapAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "Labels assigned to the site.",
			},
			"system_volumes": schema.ListNestedAttribute{
				MarkdownDescription: "System volumes available to containers on this site.",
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
							MarkdownDescription: "Mount mode (read-only or read-write).",
							Validators: []validator.String{
								stringvalidator.OneOf("read-only", "read-write"),
							},
						},
					},
				},
			},
			"device_labels": schema.ListNestedAttribute{
				MarkdownDescription: "Device labels exposed to applications at this site.",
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
							MarkdownDescription: "Udev match patterns.",
						},
					},
				},
			},
			"gpu_labels": schema.ListNestedAttribute{
				MarkdownDescription: "GPU labels exposed to applications at this site.",
				Optional:            true,

				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"label": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "GPU label name.",
						},
						"max_number_gpus": schema.Int32Attribute{
							Optional:            true,
							MarkdownDescription: "Maximum number of GPUs per container.",
						},
						"all": schema.BoolAttribute{
							Optional:            true,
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
			"quarantined": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Indicates whether the site is quarantined.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"application_upgrades_blocked": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Block application upgrades on the site when true.",
			},
			"allow_local_unseal": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Allow hosts to unseal locally when true.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"sync_time": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Sync host time with the control plane when true.",
			},
			"management_ipv4_access_list": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "IPv4 addresses allowed to access the site management interfaces.",
			},
			"site_profiles": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "Site profiles applied to this site.",
			},
			"ingress_ipv4_address_ranges": schema.ListNestedAttribute{
				MarkdownDescription: "Ingress IPv4 address ranges allocated to the site.",
				Optional:            true,

				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"range": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "CIDR range for ingress addresses.",
						},
						"network_prefix_length": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Network prefix length for the range.",
						},
						"labels": schema.MapAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: "Labels attached to the ingress range.",
						},
					},
				},
			},
			"location": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Geographical information about the site.",
				Attributes: map[string]schema.Attribute{
					"latitude": schema.Float64Attribute{
						Required:            true,
						MarkdownDescription: "Latitude coordinate.",
					},
					"longitude": schema.Float64Attribute{
						Required:            true,
						MarkdownDescription: "Longitude coordinate.",
					},
					"description": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Location description.",
					},
				},
			},
			"inter_cluster_address": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Inter-cluster address exposed by the site.",
				Attributes: map[string]schema.Attribute{
					"dnsname": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "DNS name of the inter-cluster endpoint.",
					},
					"ip": schema.ListAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "IP addresses of the inter-cluster endpoint.",
					},
				},
			},
			"parent_cluster_address": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Address of the parent cluster used for peering.",
				Attributes: map[string]schema.Attribute{
					"dnsname": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "DNS name of the parent cluster endpoint.",
					},
					"ip": schema.ListAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "IP addresses of the parent cluster endpoint.",
					},
					"ca_cert": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "CA certificate used to trust the parent cluster.",
					},
				},
			},
			"cluster": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Cluster configuration for the site.",
				Attributes: map[string]schema.Attribute{
					"site_networks": schema.ListAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "Site networks available to the cluster.",
					},
				},
			},
			"ingress_dhcp_client_fqdn_option": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "DHCP client FQDN option configuration for ingress interfaces.",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Optional:            true,
						MarkdownDescription: "Enable the DHCP client FQDN option.",
					},
					"legacy_encoding": schema.BoolAttribute{
						Optional:            true,
						MarkdownDescription: "Use legacy encoding for the DHCP client FQDN option.",
					},
					"domain_suffix": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Domain suffix appended to DHCP client FQDNs.",
					},
				},
			},
			"hosts": schema.ListNestedAttribute{
				MarkdownDescription: "Hosts configured for the site.",
				Optional:            true,

				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"host_id": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Unique host identifier.",
						},
						"controller": schema.BoolAttribute{
							Optional:            true,
							MarkdownDescription: "Mark host as controller when true.",
						},
						"proxy": schema.SingleNestedAttribute{
							Optional:            true,
							MarkdownDescription: "Proxy configuration for the host.",
							Attributes: map[string]schema.Attribute{
								"act_proxy": schema.BoolAttribute{
									Optional:            true,
									MarkdownDescription: "Enable Act proxy functionality.",
								},
								"network_access": schema.SingleNestedAttribute{
									Optional:            true,
									MarkdownDescription: "Network access configuration for the proxy.",
									Attributes: map[string]schema.Attribute{
										"allow_all": schema.BoolAttribute{
											Optional:            true,
											MarkdownDescription: "Allow all outbound traffic when true.",
										},
										"deny_all": schema.BoolAttribute{
											Optional:            true,
											MarkdownDescription: "Deny all outbound traffic when true.",
										},
										"default_action": schema.StringAttribute{
											Optional:            true,
											MarkdownDescription: "Default action applied to unmatched traffic.",
										},
										"rules": schema.MapAttribute{
											ElementType:         types.StringType,
											Optional:            true,
											MarkdownDescription: "Proxy ACL rules keyed by name.",
										},
									},
								},
								"api_port": schema.Int64Attribute{
									Optional:            true,
									MarkdownDescription: "Override API proxy port.",
								},
								"registry_port": schema.Int64Attribute{
									Optional:            true,
									MarkdownDescription: "Override registry proxy port.",
								},
								"volga_port": schema.Int64Attribute{
									Optional:            true,
									MarkdownDescription: "Override Volga proxy port.",
								},
							},
						},
						"labels": schema.MapAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: "Labels applied to the host.",
						},
						"resource_profile": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "Resource profile assigned to the host.",
						},
						"local_volumes": schema.ListNestedAttribute{
							MarkdownDescription: "Local volumes available on the host.",
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Required:            true,
										MarkdownDescription: "Unique volume identifier.",
									},
									"path": schema.StringAttribute{
										Required:            true,
										MarkdownDescription: "Directory exposed inside containers.",
									},
									"size": schema.StringAttribute{
										Optional:            true,
										MarkdownDescription: "Volume size hint.",
									},
									"labels": schema.MapAttribute{
										ElementType:         types.StringType,
										Optional:            true,
										MarkdownDescription: "Labels applied to the volume.",
									},
								},
							},
						},
						"network_interfaces": schema.ListNestedAttribute{
							MarkdownDescription: "Network interfaces configured on the host.",
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Required:            true,
										MarkdownDescription: "Unique interface identifier.",
									},
									"host_interface_name": schema.StringAttribute{
										Optional:            true,
										MarkdownDescription: "Host network interface to bind.",
									},
									"host_interface_by_default_route": schema.BoolAttribute{
										Optional:            true,
										MarkdownDescription: "Select interface using default route when true.",
									},
									"host_interface_by_destination": schema.StringAttribute{
										Optional:            true,
										MarkdownDescription: "Select interface matching this destination.",
									},
									"ingress_ipv4_address_ranges": schema.ListNestedAttribute{
										MarkdownDescription: "Ingress IPv4 address ranges bound to the interface.",
										Optional:            true,
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"range": schema.StringAttribute{
													Required:            true,
													MarkdownDescription: "CIDR range for ingress addresses.",
												},
												"network_prefix_length": schema.Int64Attribute{
													Required:            true,
													MarkdownDescription: "Network prefix length for the range.",
												},
												"labels": schema.MapAttribute{
													ElementType:         types.StringType,
													Optional:            true,
													MarkdownDescription: "Labels attached to the ingress range.",
												},
											},
										},
									},
									"labels": schema.MapAttribute{
										ElementType:         types.StringType,
										Optional:            true,
										MarkdownDescription: "Labels applied to the network interface.",
									},
								},
							},
						},
						"maintenance_mode": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "Maintenance mode for the host.",
						},
						"quarantined": schema.BoolAttribute{
							Optional:            true,
							MarkdownDescription: "Quarantine the host when true.",
						},
					},
				},
			},
		},
	}
}

func (r *avassaSystemSiteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan avassaSystemSiteModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	siteModel, modelDiags := buildSiteModel(ctx, &plan)
	resp.Diagnostics.Append(modelDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := clients.CreateSite(ctx, r.client, siteModel)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	result, err := clients.GetSite(ctx, r.client, plan.Name.ValueString())
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	plan.AllowLocalUnseal = types.BoolValue(result.Site.AllowLocalUnseal)
	plan.Quarantined = types.BoolValue(result.Site.Quarantined)
	plan.WhenDisconnected = types.StringPointerValue(result.Site.WhenDisconnected)
	plan.IngressAllocationMethod = types.StringPointerValue(result.Site.IngressAllocationMethod)

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaSystemSiteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state avassaSystemSiteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	if name == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	readResp, err := clients.GetSite(ctx, r.client, name)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	if readResp.NotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, readResp.ETag, &resp.Diagnostics)

	updated, stateDiags := buildStateFromSite(ctx, state, readResp.Site)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

func (r *avassaSystemSiteResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan avassaSystemSiteModel
	var prior avassaSystemSiteModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	siteModel, modelDiags := buildSiteModel(ctx, &plan)
	resp.Diagnostics.Append(modelDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics)

	updateResp, err := clients.UpdateSite(ctx, r.client, siteModel, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, updateResp.ETag, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaSystemSiteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state avassaSystemSiteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	if name == "" {
		return
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))
	_, err := clients.DeleteSite(ctx, r.client, name, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, "", &resp.Diagnostics)
}

func (r *avassaSystemSiteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func buildSiteModel(ctx context.Context, model *avassaSystemSiteModel) (*sdk.Site, diag.Diagnostics) {
	var diags diag.Diagnostics

	topology := &sdk.SiteTopology{
		ParentSite: model.ParentSite.ValueString(),
	}

	site := &sdk.Site{
		Name:             model.Name.ValueString(),
		Type:             model.Type.ValueString(),
		AllowLocalUnseal: model.AllowLocalUnseal.ValueBool(),
		Quarantined:      model.Quarantined.ValueBool(),
		Topology:         topology,
		DescriptiveName:  model.DescriptiveName.ValueStringPointer(),
	}

	if !model.IngressAllocationMethod.IsNull() && !model.IngressAllocationMethod.IsUnknown() {
		site.IngressAllocationMethod = model.IngressAllocationMethod.ValueStringPointer()
	}

	if !model.Description.IsNull() {
		site.Description = model.Description.ValueStringPointer()
	}
	if !model.WhenDisconnected.IsNull() && !model.WhenDisconnected.IsUnknown() {
		site.WhenDisconnected = model.WhenDisconnected.ValueStringPointer()
	}
	if !model.ResourceProfile.IsNull() {
		site.ResourceProfile = model.ResourceProfile.ValueStringPointer()
	}
	if !model.IngressDHCPClientIDSitePrefix.IsNull() {
		site.IngressDHCPClientIDSitePrefix = model.IngressDHCPClientIDSitePrefix.ValueStringPointer()
	}
	if !model.ApplicationUpgradesBlocked.IsNull() {
		site.ApplicationUpgradesBlocked = model.ApplicationUpgradesBlocked.ValueBoolPointer()
	}
	if !model.SyncTime.IsNull() {
		site.SyncTime = model.SyncTime.ValueBoolPointer()
	}

	if model.Location != nil {
		loc := &sdk.SiteLocation{}
		if !model.Location.Latitude.IsNull() {
			loc.Latitude = model.Location.Latitude.ValueFloat64Pointer()
		}
		if !model.Location.Longitude.IsNull() {
			loc.Longitude = model.Location.Longitude.ValueFloat64Pointer()
		}
		if !model.Location.Description.IsNull() {
			loc.Description = model.Location.Description.ValueStringPointer()
		}
		site.Location = loc
	}

	if !model.Labels.IsNull() {
		labels := make(map[string]string)
		diags.Append(model.Labels.ElementsAs(ctx, &labels, false)...)
		site.Labels = labels
	}

	for _, sv := range model.SystemVolumes {
		vol := sdk.SystemVolume{
			Name: sv.Name.ValueString(),
			Path: sv.Path.ValueString(),
		}
		if !sv.Mode.IsNull() {
			v := sv.Mode.ValueString()
			vol.Mode = &v
		}
		site.SystemVolumes = append(site.SystemVolumes, vol)
	}

	for _, dl := range model.DeviceLabels {
		dev := sdk.DeviceLabel{
			Label: dl.Label.ValueString(),
		}
		if !dl.UdevPatterns.IsNull() {
			var patterns []string
			diags.Append(dl.UdevPatterns.ElementsAs(ctx, &patterns, false)...)
			dev.UdevPatterns = patterns
		}
		site.DeviceLabels = append(site.DeviceLabels, dev)
	}

	for _, gl := range model.GPULabels {
		gpu := sdk.GPULabel{
			Label: gl.Label.ValueString(),
		}
		gpu.MaxNumberGPUs = gl.MaxNumberGPUs.ValueInt32Pointer()
		if !gl.All.IsNull() {
			gpu.All = gl.All.ValueBoolPointer()
		}
		if !gl.GPUPatterns.IsNull() {
			var patterns []string
			diags.Append(gl.GPUPatterns.ElementsAs(ctx, &patterns, false)...)
			gpu.GPUPatterns = patterns
		}
		site.GPULabels = append(site.GPULabels, gpu)
	}

	if model.InterClusterAddress != nil {
		ica := &sdk.SiteAddress{}
		if !model.InterClusterAddress.DNSName.IsNull() {
			v := model.InterClusterAddress.DNSName.ValueString()
			ica.DNSName = &v
		}
		if !model.InterClusterAddress.IP.IsNull() {
			var ips []string
			diags.Append(model.InterClusterAddress.IP.ElementsAs(ctx, &ips, false)...)
			ica.IP = ips
		}
		site.InterClusterAddress = ica
	}

	if model.ParentClusterAddress != nil {
		pca := &sdk.SiteParentClusterAddress{}
		if !model.ParentClusterAddress.DNSName.IsNull() {
			pca.DNSName = model.ParentClusterAddress.DNSName.ValueStringPointer()
		}
		if !model.ParentClusterAddress.IP.IsNull() {
			var ips []string
			diags.Append(model.ParentClusterAddress.IP.ElementsAs(ctx, &ips, false)...)
			pca.IP = ips
		}
		if !model.ParentClusterAddress.CACert.IsNull() {
			pca.CACert = model.ParentClusterAddress.CACert.ValueStringPointer()
		}
		site.ParentClusterAddress = pca
	}

	if model.Cluster != nil {
		c := &sdk.SiteCluster{}
		if !model.Cluster.SiteNetworks.IsNull() {
			var nets []string
			diags.Append(model.Cluster.SiteNetworks.ElementsAs(ctx, &nets, false)...)
			c.SiteNetworks = nets
		}
		site.Cluster = c
	}

	for _, r := range model.IngressIPv4AddressRanges {
		rng := sdk.IngressIPv4Range{
			Range: r.Range.ValueString(),
		}
		if !r.NetworkPrefixLength.IsNull() {
			v := int(r.NetworkPrefixLength.ValueInt64())
			rng.NetworkPrefixLength = &v
		}
		if !r.Labels.IsNull() {
			labels := make(map[string]string)
			diags.Append(r.Labels.ElementsAs(ctx, &labels, false)...)
			rng.Labels = labels
		}
		site.IngressIPv4AddressRanges = append(site.IngressIPv4AddressRanges, rng)
	}

	if model.IngressDHCPClientFQDNOption != nil {
		opt := &sdk.IngressDHCPFQDNOption{}
		if !model.IngressDHCPClientFQDNOption.Enabled.IsNull() {
			opt.Enabled = model.IngressDHCPClientFQDNOption.Enabled.ValueBoolPointer()
		}
		if !model.IngressDHCPClientFQDNOption.LegacyEncoding.IsNull() {
			opt.LegacyEncoding = model.IngressDHCPClientFQDNOption.LegacyEncoding.ValueBoolPointer()
		}
		if !model.IngressDHCPClientFQDNOption.DomainSuffix.IsNull() {
			opt.DomainSuffix = model.IngressDHCPClientFQDNOption.DomainSuffix.ValueStringPointer()
		}
		site.IngressDHCPClientFQDNOption = opt
	}

	if !model.ManagementIPv4AccessList.IsNull() {
		var list []string
		diags.Append(model.ManagementIPv4AccessList.ElementsAs(ctx, &list, false)...)
		site.ManagementIPv4AccessList = list
	}

	if !model.SiteProfiles.IsNull() {
		var list []string
		diags.Append(model.SiteProfiles.ElementsAs(ctx, &list, false)...)
		site.SiteProfiles = list
	}

	for _, h := range model.Hosts {
		host := sdk.SiteHost{
			HostID: h.HostID.ValueString(),
		}
		if !h.Controller.IsNull() {
			v := h.Controller.ValueBool()
			host.Controller = &v
		}
		if h.Proxy != nil {
			p := &sdk.SiteHostProxy{}
			if !h.Proxy.ActProxy.IsNull() {
				p.ActProxy = h.Proxy.ActProxy.ValueBoolPointer()
			}
			if !h.Proxy.APIPort.IsNull() {
				v := int(h.Proxy.APIPort.ValueInt64())
				p.APIPort = &v
			}
			if !h.Proxy.RegistryPort.IsNull() {
				v := int(h.Proxy.RegistryPort.ValueInt64())
				p.RegistryPort = &v
			}
			if !h.Proxy.VolgaPort.IsNull() {
				v := int(h.Proxy.VolgaPort.ValueInt64())
				p.VolgaPort = &v
			}
			if h.Proxy.NetworkAccess != nil {
				na := &sdk.SiteHostProxyNetworkAccess{}
				if !h.Proxy.NetworkAccess.AllowAll.IsNull() {
					v := h.Proxy.NetworkAccess.AllowAll.ValueBool()
					na.AllowAll = &v
				}
				if !h.Proxy.NetworkAccess.DenyAll.IsNull() {
					v := h.Proxy.NetworkAccess.DenyAll.ValueBool()
					na.DenyAll = &v
				}
				if !h.Proxy.NetworkAccess.DefaultAction.IsNull() {
					v := h.Proxy.NetworkAccess.DefaultAction.ValueString()
					na.DefaultAction = &v
				}
				if !h.Proxy.NetworkAccess.Rules.IsNull() {
					rules := make(map[string]string)
					diags.Append(h.Proxy.NetworkAccess.Rules.ElementsAs(ctx, &rules, false)...)
					na.Rules = rules
				}
				p.NetworkAccess = na
			}
			host.Proxy = p
		}
		if !h.Labels.IsNull() {
			labels := make(map[string]string)
			diags.Append(h.Labels.ElementsAs(ctx, &labels, false)...)
			host.Labels = labels
		}
		if !h.ResourceProfile.IsNull() {
			v := h.ResourceProfile.ValueString()
			host.ResourceProfile = &v
		}
		if !h.MaintenanceMode.IsNull() {
			v := h.MaintenanceMode.ValueString()
			host.MaintenanceMode = &v
		}
		if !h.Quarantined.IsNull() {
			v := h.Quarantined.ValueBool()
			host.Quarantined = &v
		}

		for _, lv := range h.LocalVolumes {
			vol := sdk.SiteHostLocalVolume{
				Name: lv.Name.ValueString(),
				Path: lv.Path.ValueString(),
			}
			if !lv.Size.IsNull() {
				v := lv.Size.ValueString()
				vol.Size = &v
			}
			if !lv.Labels.IsNull() {
				labels := make(map[string]string)
				diags.Append(lv.Labels.ElementsAs(ctx, &labels, false)...)
				vol.Labels = labels
			}
			host.LocalVolumes = append(host.LocalVolumes, vol)
		}

		for _, ni := range h.NetworkInterfaces {
			iface := sdk.SiteHostNetworkInterface{
				Name: ni.Name.ValueString(),
			}
			if !ni.HostInterfaceName.IsNull() {
				v := ni.HostInterfaceName.ValueString()
				iface.HostInterfaceName = &v
			}
			if !ni.HostInterfaceByDefaultRoute.IsNull() {
				v := ni.HostInterfaceByDefaultRoute.ValueBool()
				iface.HostInterfaceByDefaultRoute = &v
			}
			if !ni.HostInterfaceByDestination.IsNull() {
				v := ni.HostInterfaceByDestination.ValueString()
				iface.HostInterfaceByDestination = &v
			}
			if !ni.Labels.IsNull() {
				labels := make(map[string]string)
				diags.Append(ni.Labels.ElementsAs(ctx, &labels, false)...)
				iface.Labels = labels
			}
			for _, r := range ni.IngressIPv4AddressRanges {
				rng := sdk.IngressIPv4Range{
					Range: r.Range.ValueString(),
				}
				if !r.NetworkPrefixLength.IsNull() {
					v := int(r.NetworkPrefixLength.ValueInt64())
					rng.NetworkPrefixLength = &v
				}
				if !r.Labels.IsNull() {
					labels := make(map[string]string)
					diags.Append(r.Labels.ElementsAs(ctx, &labels, false)...)
					rng.Labels = labels
				}
				iface.IngressIPv4AddressRanges = append(iface.IngressIPv4AddressRanges, rng)
			}
			host.NetworkInterfaces = append(host.NetworkInterfaces, iface)
		}

		site.Hosts = append(site.Hosts, host)
	}

	return site, diags
}

func buildStateFromSite(ctx context.Context, state avassaSystemSiteModel, site *sdk.Site) (avassaSystemSiteModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	state.Name = types.StringValue(site.Name)
	state.DescriptiveName = types.StringPointerValue(site.DescriptiveName)
	state.Description = types.StringPointerValue(site.Description)
	state.Type = types.StringValue(site.Type)
	state.WhenDisconnected = types.StringPointerValue(site.WhenDisconnected)
	state.AllowLocalUnseal = types.BoolValue(site.AllowLocalUnseal)
	state.IngressAllocationMethod = types.StringPointerValue(site.IngressAllocationMethod)
	state.Quarantined = types.BoolValue(site.Quarantined)

	if site.Topology != nil {
		state.ParentSite = types.StringValue(site.Topology.ParentSite)
	}

	state.ResourceProfile = types.StringPointerValue(site.ResourceProfile)

	state.IngressDHCPClientIDSitePrefix = types.StringPointerValue(site.IngressDHCPClientIDSitePrefix)

	state.ApplicationUpgradesBlocked = types.BoolPointerValue(site.ApplicationUpgradesBlocked)
	state.SyncTime = types.BoolPointerValue(site.SyncTime)

	if site.Location != nil {
		loc := &siteLocationModel{}
		loc.Latitude = types.Float64PointerValue(site.Location.Latitude)
		loc.Longitude = types.Float64PointerValue(site.Location.Longitude)
		loc.Description = types.StringPointerValue(site.Location.Description)
		state.Location = loc
	}

	if len(site.Labels) > 0 {
		labels, d := types.MapValueFrom(ctx, types.StringType, site.Labels)
		diags.Append(d...)
		state.Labels = labels
	} else {
		state.Labels = types.MapNull(types.StringType)
	}

	// SystemVolumes
	var sysVols []siteSystemVolumeModel
	for _, sv := range site.SystemVolumes {
		vol := siteSystemVolumeModel{
			Name: types.StringValue(sv.Name),
			Path: types.StringValue(sv.Path),
		}
		vol.Mode = types.StringPointerValue(sv.Mode)
		sysVols = append(sysVols, vol)
	}
	state.SystemVolumes = sysVols

	// DeviceLabels
	var devLabels []siteDeviceLabelModel
	for _, dl := range site.DeviceLabels {
		dev := siteDeviceLabelModel{
			Label: types.StringValue(dl.Label),
		}
		if len(dl.UdevPatterns) > 0 {
			l, d := types.ListValueFrom(ctx, types.StringType, dl.UdevPatterns)
			diags.Append(d...)
			dev.UdevPatterns = l
		} else {
			dev.UdevPatterns = types.ListNull(types.StringType)
		}
		devLabels = append(devLabels, dev)
	}
	state.DeviceLabels = devLabels

	// GPULabels
	var gpuLabels []siteGPULabelModel
	for _, gl := range site.GPULabels {
		gpu := siteGPULabelModel{
			Label:         types.StringValue(gl.Label),
			MaxNumberGPUs: types.Int32PointerValue(gl.MaxNumberGPUs),
		}
		gpu.All = types.BoolPointerValue(gl.All)
		if len(gl.GPUPatterns) > 0 {
			l, d := types.ListValueFrom(ctx, types.StringType, gl.GPUPatterns)
			diags.Append(d...)
			gpu.GPUPatterns = l
		} else {
			gpu.GPUPatterns = types.ListNull(types.StringType)
		}
		gpuLabels = append(gpuLabels, gpu)
	}
	state.GPULabels = gpuLabels

	// InterClusterAddress
	if site.InterClusterAddress != nil {
		ica := &siteAddressModel{}
		ica.DNSName = types.StringPointerValue(site.InterClusterAddress.DNSName)
		if len(site.InterClusterAddress.IP) > 0 {
			l, d := types.ListValueFrom(ctx, types.StringType, site.InterClusterAddress.IP)
			diags.Append(d...)
			ica.IP = l
		} else {
			ica.IP = types.ListNull(types.StringType)
		}
		state.InterClusterAddress = ica
	}

	// ParentClusterAddress
	if site.ParentClusterAddress != nil {
		pca := &siteParentClusterAddressModel{}
		pca.DNSName = types.StringPointerValue(site.ParentClusterAddress.DNSName)
		if len(site.ParentClusterAddress.IP) > 0 {
			l, d := types.ListValueFrom(ctx, types.StringType, site.ParentClusterAddress.IP)
			diags.Append(d...)
			pca.IP = l
		} else {
			pca.IP = types.ListNull(types.StringType)
		}
		pca.CACert = types.StringPointerValue(site.ParentClusterAddress.CACert)
		state.ParentClusterAddress = pca
	}

	// Cluster
	if site.Cluster != nil {
		c := &siteClusterModel{}
		if len(site.Cluster.SiteNetworks) > 0 {
			l, d := types.ListValueFrom(ctx, types.StringType, site.Cluster.SiteNetworks)
			diags.Append(d...)
			c.SiteNetworks = l
		} else {
			c.SiteNetworks = types.ListNull(types.StringType)
		}
		state.Cluster = c
	}

	// IngressIPv4AddressRanges
	var ranges []siteIngressIPv4RangeModel
	for _, r := range site.IngressIPv4AddressRanges {
		rng := siteIngressIPv4RangeModel{
			Range: types.StringValue(r.Range),
		}
		if r.NetworkPrefixLength != nil {
			rng.NetworkPrefixLength = types.Int64Value(int64(*r.NetworkPrefixLength))
		} else {
			rng.NetworkPrefixLength = types.Int64Null()
		}
		if len(r.Labels) > 0 {
			l, d := types.MapValueFrom(ctx, types.StringType, r.Labels)
			diags.Append(d...)
			rng.Labels = l
		} else {
			rng.Labels = types.MapNull(types.StringType)
		}
		ranges = append(ranges, rng)
	}
	state.IngressIPv4AddressRanges = ranges

	// IngressDHCPClientFQDNOption
	if site.IngressDHCPClientFQDNOption != nil {
		opt := &siteIngressDHCPFQDNOptionModel{}
		opt.Enabled = types.BoolPointerValue(site.IngressDHCPClientFQDNOption.Enabled)
		opt.LegacyEncoding = types.BoolPointerValue(site.IngressDHCPClientFQDNOption.LegacyEncoding)
		opt.DomainSuffix = types.StringPointerValue(site.IngressDHCPClientFQDNOption.DomainSuffix)
		state.IngressDHCPClientFQDNOption = opt
	}

	// ManagementIPv4AccessList
	if len(site.ManagementIPv4AccessList) > 0 {
		l, d := types.ListValueFrom(ctx, types.StringType, site.ManagementIPv4AccessList)
		diags.Append(d...)
		state.ManagementIPv4AccessList = l
	} else {
		state.ManagementIPv4AccessList = types.ListNull(types.StringType)
	}

	// SiteProfiles
	if len(site.SiteProfiles) > 0 {
		l, d := types.ListValueFrom(ctx, types.StringType, site.SiteProfiles)
		diags.Append(d...)
		state.SiteProfiles = l
	} else {
		state.SiteProfiles = types.ListNull(types.StringType)
	}

	// Hosts
	var hosts []siteHostModel
	for _, h := range site.Hosts {
		host := siteHostModel{
			HostID: types.StringValue(h.HostID),
		}
		host.Controller = types.BoolPointerValue(h.Controller)
		if h.Proxy != nil {
			p := &siteHostProxyModel{}
			p.ActProxy = types.BoolPointerValue(h.Proxy.ActProxy)
			if h.Proxy.APIPort != nil {
				p.APIPort = types.Int64Value(int64(*h.Proxy.APIPort))
			}
			if h.Proxy.RegistryPort != nil {
				p.RegistryPort = types.Int64Value(int64(*h.Proxy.RegistryPort))
			}
			if h.Proxy.VolgaPort != nil {
				p.VolgaPort = types.Int64Value(int64(*h.Proxy.VolgaPort))
			}
			if h.Proxy.NetworkAccess != nil {
				na := &siteHostProxyNetworkAccessModel{}
				na.AllowAll = types.BoolPointerValue(h.Proxy.NetworkAccess.AllowAll)
				na.DenyAll = types.BoolPointerValue(h.Proxy.NetworkAccess.DenyAll)
				na.DefaultAction = types.StringPointerValue(h.Proxy.NetworkAccess.DefaultAction)
				if len(h.Proxy.NetworkAccess.Rules) > 0 {
					l, d := types.MapValueFrom(ctx, types.StringType, h.Proxy.NetworkAccess.Rules)
					diags.Append(d...)
					na.Rules = l
				} else {
					na.Rules = types.MapNull(types.StringType)
				}
				p.NetworkAccess = na
			}
			host.Proxy = p
		}
		if len(h.Labels) > 0 {
			l, d := types.MapValueFrom(ctx, types.StringType, h.Labels)
			diags.Append(d...)
			host.Labels = l
		} else {
			host.Labels = types.MapNull(types.StringType)
		}
		host.ResourceProfile = types.StringPointerValue(h.ResourceProfile)
		host.MaintenanceMode = types.StringPointerValue(h.MaintenanceMode)
		host.Quarantined = types.BoolPointerValue(h.Quarantined)

		var localVols []siteHostLocalVolumeModel
		for _, lv := range h.LocalVolumes {
			vol := siteHostLocalVolumeModel{
				Name: types.StringValue(lv.Name),
				Path: types.StringValue(lv.Path),
			}
			vol.Size = types.StringPointerValue(lv.Size)
			if len(lv.Labels) > 0 {
				l, d := types.MapValueFrom(ctx, types.StringType, lv.Labels)
				diags.Append(d...)
				vol.Labels = l
			} else {
				vol.Labels = types.MapNull(types.StringType)
			}
			localVols = append(localVols, vol)
		}
		host.LocalVolumes = localVols

		var netIfaces []siteHostNetworkInterfaceModel
		for _, ni := range h.NetworkInterfaces {
			iface := siteHostNetworkInterfaceModel{
				Name: types.StringValue(ni.Name),
			}
			iface.HostInterfaceName = types.StringPointerValue(ni.HostInterfaceName)
			iface.HostInterfaceByDefaultRoute = types.BoolPointerValue(ni.HostInterfaceByDefaultRoute)
			iface.HostInterfaceByDestination = types.StringPointerValue(ni.HostInterfaceByDestination)
			if len(ni.Labels) > 0 {
				l, d := types.MapValueFrom(ctx, types.StringType, ni.Labels)
				diags.Append(d...)
				iface.Labels = l
			} else {
				iface.Labels = types.MapNull(types.StringType)
			}

			var ranges []siteIngressIPv4RangeModel
			for _, r := range ni.IngressIPv4AddressRanges {
				rng := siteIngressIPv4RangeModel{
					Range: types.StringValue(r.Range),
				}
				if r.NetworkPrefixLength != nil {
					rng.NetworkPrefixLength = types.Int64Value(int64(*r.NetworkPrefixLength))
				} else {
					rng.NetworkPrefixLength = types.Int64Null()
				}
				if len(r.Labels) > 0 {
					l, d := types.MapValueFrom(ctx, types.StringType, r.Labels)
					diags.Append(d...)
					rng.Labels = l
				} else {
					rng.Labels = types.MapNull(types.StringType)
				}
				ranges = append(ranges, rng)
			}
			iface.IngressIPv4AddressRanges = ranges
			netIfaces = append(netIfaces, iface)
		}
		host.NetworkInterfaces = netIfaces

		hosts = append(hosts, host)
	}
	state.Hosts = hosts

	return state, diags
}
