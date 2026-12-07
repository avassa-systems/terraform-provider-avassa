package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
)

var _ provider.Provider = &AvassaProvider{}
var _ provider.ProviderWithEphemeralResources = &AvassaProvider{}

// AvassaProvider is the Terraform provider for the Avassa API.
type AvassaProvider struct {
	// version is set at build time ("dev" for local builds, "test" in tests).
	version string
}

// AvassaProviderModel is the provider configuration block.
type AvassaProviderModel struct {
	APIURL      types.String `tfsdk:"api_url"`
	AuthToken   types.String `tfsdk:"auth_token"`
	Profile     types.String `tfsdk:"profile"`
	ProfilePath types.String `tfsdk:"profile_path"`
	Timeout     types.String `tfsdk:"timeout"`
}

// New returns a constructor for the provider, as expected by providerserver.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AvassaProvider{version: version}
	}
}

func (p *AvassaProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "avassa"
	resp.Version = p.version
}

func (p *AvassaProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Provider for managing Avassa resources. Credentials are taken from " +
			"`profile`, from `api_url` and `auth_token`, or from the environment variables " +
			"`AVASSA_PROFILE` or `AVASSA_API_URL` and `AVASSA_AUTH_TOKEN`, in that order.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Avassa API. Can also be set with the `AVASSA_API_URL` " +
					"environment variable. Cannot be used with `profile`.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ConflictsWith(path.MatchRoot("profile")),
				},
			},
			"auth_token": schema.StringAttribute{
				MarkdownDescription: "Bearer token used to authenticate to the Avassa API. Can also be set " +
					"with the `AVASSA_AUTH_TOKEN` environment variable. Cannot be used with `profile`.",
				Optional:  true,
				Sensitive: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ConflictsWith(path.MatchRoot("profile")),
				},
			},
			"profile": schema.StringAttribute{
				MarkdownDescription: "Name of a `supctl` profile to read the API URL and token from. Can also " +
					"be set with the `AVASSA_PROFILE` environment variable. Cannot be used with `api_url` or `auth_token`.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("api_url")),
					stringvalidator.ConflictsWith(path.MatchRoot("auth_token")),
				},
			},
			"profile_path": schema.StringAttribute{
				MarkdownDescription: "Directory containing `supctl` profiles. Defaults to `AVASSA_PROFILE_DIR`, " +
					"`SUPCTL_PROFILE_DIR` or `$XDG_CONFIG_HOME/supctl/profiles` (`~/.config/supctl/profiles`). " +
					"Only used with `profile`.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("api_url")),
					stringvalidator.ConflictsWith(path.MatchRoot("auth_token")),
				},
			},
			"timeout": schema.StringAttribute{
				MarkdownDescription: "Timeout for each Avassa API request, as a Go duration (for example `30s`). An empty string is treated as unset. Defaults to `30s`.",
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

	// All settings are needed to build the client, so values that are only
	// known after apply cannot be used.
	for _, a := range []struct {
		name  string
		value types.String
	}{
		{"api_url", data.APIURL},
		{"auth_token", data.AuthToken},
		{"profile", data.Profile},
		{"profile_path", data.ProfilePath},
		{"timeout", data.Timeout},
	} {
		if a.value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root(a.name),
				"Unknown provider configuration value",
				fmt.Sprintf("The provider cannot be configured because %q is unknown until apply.", a.name),
			)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// Zero means the SDK default.
	var timeout time.Duration
	if !data.Timeout.IsNull() && data.Timeout.ValueString() != "" {
		parsed, err := time.ParseDuration(data.Timeout.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("timeout"), "Invalid timeout",
				fmt.Sprintf("Unable to parse timeout %q: %s", data.Timeout.ValueString(), err))
			return
		}
		if parsed <= 0 {
			resp.Diagnostics.AddAttributeError(path.Root("timeout"), "Invalid timeout",
				"Timeout must be greater than zero.")
			return
		}
		timeout = parsed
	}

	// Null values become "", and the SDK falls back to the environment.
	client, err := clients.NewClient(clients.ClientConfig{
		BaseURL:     data.APIURL.ValueString(),
		Token:       data.AuthToken.ValueString(),
		Profile:     data.Profile.ValueString(),
		ProfilePath: data.ProfilePath.ValueString(),
		Timeout:     timeout,
		UserAgent:   userAgent(p.version, req.TerraformVersion),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Avassa client", err.Error())
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
	resp.EphemeralResourceData = client
}

// Resources returns all resources; the list is generated (see registry.go).
func (p *AvassaProvider) Resources(_ context.Context) []func() resource.Resource {
	return generatedResources()
}

// DataSources returns all data sources; the list is generated (see registry.go).
func (p *AvassaProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return generatedDataSources()
}

// EphemeralResources returns all ephemeral resources; the list is generated
// (see registry.go).
func (p *AvassaProvider) EphemeralResources(_ context.Context) []func() ephemeral.EphemeralResource {
	return generatedEphemeralResources()
}

// userAgent identifies the provider and the Terraform (or OpenTofu) version
// that runs it, for example
// "terraform-provider-avassa/0.1.0 (+https://github.com/avassa-systems/terraform-provider-avassa) Terraform/1.11.0".
func userAgent(providerVersion, terraformVersion string) string {
	ua := fmt.Sprintf("terraform-provider-avassa/%s (+https://github.com/avassa-systems/terraform-provider-avassa)", providerVersion)
	if terraformVersion != "" {
		ua += " Terraform/" + terraformVersion
	}
	return ua
}
