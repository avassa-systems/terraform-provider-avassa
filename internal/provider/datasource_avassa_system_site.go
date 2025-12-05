package provider

import (
	"context"
	"fmt"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &avassaSystemSiteDataSource{}
var _ datasource.DataSourceWithConfigure = &avassaSystemSiteDataSource{}

func NewAvassaSystemSiteDataSource() datasource.DataSource {
	return &avassaSystemSiteDataSource{}
}

type avassaSystemSiteDataSource struct {
	client *clients.Client
}

func (d *avassaSystemSiteDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_site"
}

func (d *avassaSystemSiteDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *avassaSystemSiteDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Data source for Avassa system site.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique site identifier.",
			},
			"descriptive_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Free form name of the site.",
			},
			"type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Site type.",
			},
			"parent_site": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Parent site configured under topology.",
			},
			"when_disconnected": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Action to take when the site loses connectivity.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Description of the site.",
			},
			"resource_profile": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Resource profile applied to the site.",
			},
			"ingress_allocation_method": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Ingress allocation method used by the site.",
			},
			"ingress_dhcp_client_id_site_prefix": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Prefix appended to DHCP client identifiers for the site.",
			},
			"labels": schema.MapAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Labels assigned to the site.",
			},
			"system_volumes": schema.ListNestedAttribute{
				MarkdownDescription: "System volumes available to containers on this site.",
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
				MarkdownDescription: "Device labels exposed to applications at this site.",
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
							MarkdownDescription: "Udev match patterns.",
						},
					},
				},
			},
			"gpu_labels": schema.ListNestedAttribute{
				MarkdownDescription: "GPU labels exposed to applications at this site.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"label": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "GPU label name.",
						},
						"max_number_gpus": schema.Int32Attribute{
							Computed:            true,
							MarkdownDescription: "Maximum number of GPUs per container.",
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
			"quarantined": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Indicates whether the site is quarantined.",
			},
			"application_upgrades_blocked": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Block application upgrades on the site when true.",
			},
			"allow_local_unseal": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Allow hosts to unseal locally when true.",
			},
			"sync_time": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Sync host time with the control plane when true.",
			},
			"management_ipv4_access_list": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "IPv4 addresses allowed to access the site management interfaces.",
			},
			"site_profiles": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Site profiles applied to this site.",
			},
			"ingress_ipv4_address_ranges": schema.ListNestedAttribute{
				MarkdownDescription: "Ingress IPv4 address ranges allocated to the site.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"range": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "CIDR range for ingress addresses.",
						},
						"network_prefix_length": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Network prefix length for the range.",
						},
						"labels": schema.MapAttribute{
							ElementType:         types.StringType,
							Computed:            true,
							MarkdownDescription: "Labels attached to the ingress range.",
						},
					},
				},
			},
			"location": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Geographical information about the site.",
				Attributes: map[string]schema.Attribute{
					"latitude": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Latitude coordinate.",
					},
					"longitude": schema.Float64Attribute{
						Computed:            true,
						MarkdownDescription: "Longitude coordinate.",
					},
					"description": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Location description.",
					},
				},
			},
			"inter_cluster_address": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Inter-cluster address exposed by the site.",
				Attributes: map[string]schema.Attribute{
					"dnsname": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "DNS name of the inter-cluster endpoint.",
					},
					"ip": schema.ListAttribute{
						ElementType:         types.StringType,
						Computed:            true,
						MarkdownDescription: "IP addresses of the inter-cluster endpoint.",
					},
				},
			},
			"parent_cluster_address": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Address of the parent cluster used for peering.",
				Attributes: map[string]schema.Attribute{
					"dnsname": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "DNS name of the parent cluster endpoint.",
					},
					"ip": schema.ListAttribute{
						ElementType:         types.StringType,
						Computed:            true,
						MarkdownDescription: "IP addresses of the parent cluster endpoint.",
					},
					"ca_cert": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "CA certificate used to trust the parent cluster.",
					},
				},
			},
			"cluster": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Cluster configuration for the site.",
				Attributes: map[string]schema.Attribute{
					"site_networks": schema.ListAttribute{
						ElementType:         types.StringType,
						Computed:            true,
						MarkdownDescription: "Site networks available to the cluster.",
					},
				},
			},
			"ingress_dhcp_client_fqdn_option": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "DHCP client FQDN option configuration for ingress interfaces.",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Computed:            true,
						MarkdownDescription: "Enable the DHCP client FQDN option.",
					},
					"legacy_encoding": schema.BoolAttribute{
						Computed:            true,
						MarkdownDescription: "Use legacy encoding for the DHCP client FQDN option.",
					},
					"domain_suffix": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Domain suffix appended to DHCP client FQDNs.",
					},
				},
			},
			"hosts": schema.ListNestedAttribute{
				MarkdownDescription: "Hosts configured for the site.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"host_id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Unique host identifier.",
						},
						"controller": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Mark host as controller when true.",
						},
						"proxy": schema.SingleNestedAttribute{
							Computed:            true,
							MarkdownDescription: "Proxy configuration for the host.",
							Attributes: map[string]schema.Attribute{
								"act_proxy": schema.BoolAttribute{
									Computed:            true,
									MarkdownDescription: "Enable Act proxy functionality.",
								},
								"network_access": schema.SingleNestedAttribute{
									Computed:            true,
									MarkdownDescription: "Network access configuration for the proxy.",
									Attributes: map[string]schema.Attribute{
										"allow_all": schema.BoolAttribute{
											Computed:            true,
											MarkdownDescription: "Allow all outbound traffic when true.",
										},
										"deny_all": schema.BoolAttribute{
											Computed:            true,
											MarkdownDescription: "Deny all outbound traffic when true.",
										},
										"default_action": schema.StringAttribute{
											Computed:            true,
											MarkdownDescription: "Default action applied to unmatched traffic.",
										},
										"rules": schema.MapAttribute{
											ElementType:         types.StringType,
											Computed:            true,
											MarkdownDescription: "Proxy ACL rules keyed by name.",
										},
									},
								},
								"api_port": schema.Int64Attribute{
									Computed:            true,
									MarkdownDescription: "Override API proxy port.",
								},
								"registry_port": schema.Int64Attribute{
									Computed:            true,
									MarkdownDescription: "Override registry proxy port.",
								},
								"volga_port": schema.Int64Attribute{
									Computed:            true,
									MarkdownDescription: "Override Volga proxy port.",
								},
							},
						},
						"labels": schema.MapAttribute{
							ElementType:         types.StringType,
							Computed:            true,
							MarkdownDescription: "Labels applied to the host.",
						},
						"resource_profile": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Resource profile assigned to the host.",
						},
						"local_volumes": schema.ListNestedAttribute{
							MarkdownDescription: "Local volumes available on the host.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:            true,
										MarkdownDescription: "Unique volume identifier.",
									},
									"path": schema.StringAttribute{
										Computed:            true,
										MarkdownDescription: "Directory exposed inside containers.",
									},
									"size": schema.StringAttribute{
										Computed:            true,
										MarkdownDescription: "Volume size hint.",
									},
									"labels": schema.MapAttribute{
										ElementType:         types.StringType,
										Computed:            true,
										MarkdownDescription: "Labels applied to the volume.",
									},
								},
							},
						},
						"network_interfaces": schema.ListNestedAttribute{
							MarkdownDescription: "Network interfaces configured on the host.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:            true,
										MarkdownDescription: "Unique interface identifier.",
									},
									"host_interface_name": schema.StringAttribute{
										Computed:            true,
										MarkdownDescription: "Host network interface to bind.",
									},
									"host_interface_by_default_route": schema.BoolAttribute{
										Computed:            true,
										MarkdownDescription: "Select interface using default route when true.",
									},
									"host_interface_by_destination": schema.StringAttribute{
										Computed:            true,
										MarkdownDescription: "Select interface matching this destination.",
									},
									"ingress_ipv4_address_ranges": schema.ListNestedAttribute{
										MarkdownDescription: "Ingress IPv4 address ranges bound to the interface.",
										Computed:            true,
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"range": schema.StringAttribute{
													Computed:            true,
													MarkdownDescription: "CIDR range for ingress addresses.",
												},
												"network_prefix_length": schema.Int64Attribute{
													Computed:            true,
													MarkdownDescription: "Network prefix length for the range.",
												},
												"labels": schema.MapAttribute{
													ElementType:         types.StringType,
													Computed:            true,
													MarkdownDescription: "Labels attached to the ingress range.",
												},
											},
										},
									},
									"labels": schema.MapAttribute{
										ElementType:         types.StringType,
										Computed:            true,
										MarkdownDescription: "Labels applied to the network interface.",
									},
								},
							},
						},
						"maintenance_mode": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Maintenance mode for the host.",
						},
						"quarantined": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Quarantine the host when true.",
						},
					},
				},
			},
		},
	}
}

func (d *avassaSystemSiteDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data avassaSystemSiteModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()

	readResp, err := clients.GetSite(ctx, d.client, name)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read site, got error: %s", err))
		return
	}

	if readResp.NotFound {
		resp.Diagnostics.AddError("Resource Not Found", fmt.Sprintf("Site %s not found", name))
		return
	}

	updated, stateDiags := buildStateFromSite(ctx, data, readResp.Site)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}
