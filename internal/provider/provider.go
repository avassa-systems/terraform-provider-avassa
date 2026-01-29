package provider

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &AvassaProvider{}

type AvassaProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

type AvassaProviderModel struct {
	APIURL      types.String `tfsdk:"api_url"`
	AuthToken   types.String `tfsdk:"auth_token"`
	Profile     types.String `tfsdk:"profile"`
	ProfilePath types.String `tfsdk:"profile_path"`
	Timeout     types.String `tfsdk:"timeout"`
}

func (p *AvassaProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "avassa"
	resp.Version = p.version
}

func (p *AvassaProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Provider for managing Avassa resources.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				MarkdownDescription: "Base URL for the Avassa API (for example, https://api.<avassa-environment-url>). Cannot be used with profile.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.AlsoRequires(path.MatchRoot("auth_token")),
					stringvalidator.ConflictsWith(path.MatchRoot("profile")),
				},
			},
			"auth_token": schema.StringAttribute{
				MarkdownDescription: "Bearer token used to authenticate to the Avassa API. Cannot be used with profile.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.AlsoRequires(path.MatchRoot("api_url")),
					stringvalidator.ConflictsWith(path.MatchRoot("profile")),
				},
			},
			"profile": schema.StringAttribute{
				MarkdownDescription: "Named profile to use for configuration. Loads configuration from $XDG_CONFIG_HOME/supctl/profiles/{profile}/ (defaults to ~/.config/supctl/profiles/{profile}/ if XDG_CONFIG_HOME is not set) or the directory specified by profile_path. Defaults to \"default\" when direct configuration is not provided. Cannot be used with api_url or auth_token. Can also be set with the AVASSA_PROFILE environment variable.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("api_url")),
					stringvalidator.ConflictsWith(path.MatchRoot("auth_token")),
				},
			},
			"profile_path": schema.StringAttribute{
				MarkdownDescription: "Custom path to the configuration directory. Defaults to $XDG_CONFIG_HOME/supctl/profiles/ (or ~/.config/supctl/profiles/ if XDG_CONFIG_HOME is not set). Only used with profile. Can also be set with the AVASSA_PROFILE_DIR or SUPCTL_PROFILE_DIR environment variables (AVASSA_PROFILE_DIR takes precedence).",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("api_url")),
					stringvalidator.ConflictsWith(path.MatchRoot("auth_token")),
				},
			},
			"timeout": schema.StringAttribute{
				MarkdownDescription: "Timeout applied to Avassa API requests (for example, 30s).",
				Optional:            true,
			},
		},
	}
}

func (p *AvassaProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data AvassaProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read Terraform configuration values (environment variables and profile loading
	// are intentionally handled inside the avassaapi package).
	profileName := ""
	if data.Profile.IsUnknown() {
		resp.Diagnostics.AddError("Unknown Profile", "The provider cannot determine the profile configuration value.")
		return
	}
	if !data.Profile.IsNull() {
		profileName = strings.TrimSpace(data.Profile.ValueString())
	}

	profilePath := ""
	if data.ProfilePath.IsUnknown() {
		resp.Diagnostics.AddError("Unknown Profile Path", "The provider cannot determine the profile_path configuration value.")
		return
	}
	if !data.ProfilePath.IsNull() {
		profilePath = strings.TrimSpace(data.ProfilePath.ValueString())
	}

	apiURL := ""
	if data.APIURL.IsUnknown() {
		resp.Diagnostics.AddError("Unknown API URL", "The provider cannot determine the api_url configuration value.")
		return
	}
	if !data.APIURL.IsNull() {
		apiURL = strings.TrimSpace(data.APIURL.ValueString())
	}

	authToken := ""
	if data.AuthToken.IsUnknown() {
		resp.Diagnostics.AddError("Unknown Auth Token", "The provider cannot determine the auth_token configuration value.")
		return
	}
	if !data.AuthToken.IsNull() {
		authToken = strings.TrimSpace(data.AuthToken.ValueString())
	}

	timeoutValue := 30 * time.Second
	if !data.Timeout.IsUnknown() && !data.Timeout.IsNull() {
		parsedDuration, err := time.ParseDuration(data.Timeout.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Invalid Timeout", fmt.Sprintf("Unable to parse timeout %q: %s", data.Timeout.ValueString(), err))
			return
		}

		if parsedDuration <= 0 {
			resp.Diagnostics.AddError("Invalid Timeout", "Timeout must be greater than zero.")
			return
		}

		timeoutValue = parsedDuration
	}

	wrappedClient, err := clients.NewClient(clients.ClientConfig{
		BaseURL:     apiURL,
		Token:       authToken,
		Profile:     profileName,
		ProfilePath: profilePath,
		Timeout:     timeoutValue,
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Client initialization failed",
			fmt.Sprintf("Unable to construct Avassa client wrapper: %s", err),
		)
		return
	}

	resp.DataSourceData = wrappedClient
	resp.ResourceData = wrappedClient
}

func (p *AvassaProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAvassaSystemSiteResource,
		NewAvassaSystemSiteProfileResource,
		NewAvassaTenantResource,
		NewAvassaSystemSettingsResource,
		NewAvassaUserPassResource,
		NewAvassaAssignedSiteResource,
	}
}

func (p *AvassaProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAvassaSystemSiteDataSource,
		NewAvassaTenantDataSource,
		NewAvassaSystemSettingsDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AvassaProvider{
			version: version,
		}
	}
}
