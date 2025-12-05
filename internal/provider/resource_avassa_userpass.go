package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi/sdk"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	"github.com/avassa-systems/terraform-provider-avassa/internal/provider/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &avassaUserPassResource{}
var _ resource.ResourceWithImportState = &avassaUserPassResource{}
var _ resource.ResourceWithConfigure = &avassaUserPassResource{}
var _ resource.ResourceWithConfigValidators = &avassaUserPassResource{}

func NewAvassaUserPassResource() resource.Resource {
	return &avassaUserPassResource{}
}

type avassaUserPassResource struct {
	client *clients.Client
}

func (r *avassaUserPassResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_userpass"
}

func (r *avassaUserPassResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *avassaUserPassResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("distribute").AtName("to"),
			path.MatchRoot("distribute").AtName("sites"),
			path.MatchRoot("distribute").AtName("deployments"),
		),
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("password"),
			path.MatchRoot("password_wo"),
		),
	}
}

func (r *avassaUserPassResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Avassa userpass resources.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique userpass identifier (email address).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"fullname": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Full name description of the user.",
			},
			"password_min_length": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Minimal length of password. Max length is 255.",
				Validators: []validator.Int64{
					int64validator.Between(1, 255),
				},
			},
			"enforce_password_policy": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "If set to true, meaning the password must meet at least 3 of the following conditions: uppercase letter, lowercase letter, numeric character, symbolic character.",
			},
			"password": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "The password is stored bcrypt encoded and cannot be retrieved.",
				Validators: []validator.String{
					stringvalidator.PreferWriteOnlyAttribute(
						path.MatchRoot("password_wo"),
					),
				},
			},
			"password_wo": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
				MarkdownDescription: "The password is stored bcrypt encoded and cannot be retrieved.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(8, 255),
					stringvalidator.AlsoRequires(path.MatchRoot("password_wo_version")),
				},
			},
			"password_wo_version": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Version of write-only password. Used to force password update.",
			},
			"totp": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "An optional totp service may be specified.",
			},
			"metadata": schema.MapAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Metadata such as email, phone number, office etc can be associated with a user.",
			},
			"no_totp_token_policies": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Policies used in place of token-policies until the user is authenticated together with a TOTP OTP.",
			},
			"no_passkey_token_policies": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Policies used in place of token-policies until the user is authenticated using a passkey.",
			},
			"token_ttl": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Initial time-to-live (TTL) for the token.",
				Validators: []validator.String{
					durationString(),
				},
			},
			"token_max_ttl": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Maximum TTL allowed at issuance or refresh.",
				Validators: []validator.String{
					durationString(),
				},
			},
			"token_policies": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "These policies are associated with the token that results from successful login.",
			},
			"token_auto_bound_cidrs": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Automatically set bound-cidrs of token to the host or network from where the token was created.",
				Validators: []validator.String{
					stringvalidator.OneOf("none", "host", "network"),
				},
			},
			"token_bound_cidrs": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Limit the use of the token to the specified CIDR blocks.",
			},
			"token_explicit_max_ttl": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Absolute lifetime cap since creation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					durationString(),
				},
			},
			"token_no_default_policy": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Do not add the default policy to the token if this is set to true.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"token_num_uses": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Limit the number of times the token can be used.",
			},
			"token_period": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Periodic token setting.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					durationString(),
				},
			},
			"token_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Token type.",
				Validators: []validator.String{
					stringvalidator.OneOf("default", "service"),
				},
				Default: stringdefault.StaticString("default"),
			},
			"token_renewable": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Controls if refresh is allowed.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"distribute": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Controls where the userpass is distributed.",
				Attributes: map[string]schema.Attribute{
					"to": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Distribute to all sites.",
						Validators: []validator.String{
							stringvalidator.OneOf("all", "none", "inherit"),
						},
					},
					"sites": schema.ListAttribute{
						Optional:            true,
						ElementType:         types.StringType,
						MarkdownDescription: "List of sites to distribute to.",
					},
					"deployments": schema.ListAttribute{
						Optional:            true,
						ElementType:         types.StringType,
						MarkdownDescription: "List of deployments to distribute to.",
					},
				},
			},
		},
	}
}

var distributeAttrTypes = map[string]attr.Type{
	"to":          types.StringType,
	"sites":       types.ListType{ElemType: types.StringType},
	"deployments": types.ListType{ElemType: types.StringType},
}

type userPassModel struct {
	Name                   types.String `tfsdk:"name"`
	Fullname               types.String `tfsdk:"fullname"`
	PasswordMinLength      types.Int64  `tfsdk:"password_min_length"`
	EnforcePasswordPolicy  types.Bool   `tfsdk:"enforce_password_policy"`
	Password               types.String `tfsdk:"password"`
	PasswordWO             types.String `tfsdk:"password_wo"`
	PasswordWOVersion      types.Int64  `tfsdk:"password_wo_version"`
	TOTP                   types.String `tfsdk:"totp"`
	Metadata               types.Map    `tfsdk:"metadata"`
	NoTOTPTokenPolicies    types.List   `tfsdk:"no_totp_token_policies"`
	NoPasskeyTokenPolicies types.List   `tfsdk:"no_passkey_token_policies"`
	TokenTTL               types.String `tfsdk:"token_ttl"`
	TokenMaxTTL            types.String `tfsdk:"token_max_ttl"`
	TokenPolicies          types.List   `tfsdk:"token_policies"`
	TokenAutoBoundCIDRs    types.String `tfsdk:"token_auto_bound_cidrs"`
	TokenBoundCIDRs        types.List   `tfsdk:"token_bound_cidrs"`
	TokenExplicitMaxTTL    types.String `tfsdk:"token_explicit_max_ttl"`
	TokenNoDefaultPolicy   types.Bool   `tfsdk:"token_no_default_policy"`
	TokenNumUses           types.Int64  `tfsdk:"token_num_uses"`
	TokenPeriod            types.String `tfsdk:"token_period"`
	TokenType              types.String `tfsdk:"token_type"`
	TokenRenewable         types.Bool   `tfsdk:"token_renewable"`
	Distribute             types.Object `tfsdk:"distribute"`
}

type distributeModel struct {
	To          types.String `tfsdk:"to"`
	Sites       types.List   `tfsdk:"sites"`
	Deployments types.List   `tfsdk:"deployments"`
}

func (r *avassaUserPassResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userPassModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userPass, diags := buildUserPassModel(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var password types.String
	diags = req.Config.GetAttribute(ctx, path.Root("password_wo"), &password)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if password.IsNull() {
		diags = req.Config.GetAttribute(ctx, path.Root("password"), &password)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	userPass.Password = password.ValueString()

	_, err := clients.CreateUserPass(ctx, r.client, userPass)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	result, err := clients.GetUserPass(ctx, r.client, plan.Name.ValueString())
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	plan.TokenMaxTTL = types.StringPointerValue(result.UserPass.TokenMaxTTL)
	plan.TokenExplicitMaxTTL = types.StringPointerValue(result.UserPass.TokenExplicitMaxTTL)
	plan.TokenPeriod = types.StringPointerValue(result.UserPass.TokenPeriod)
	plan.TokenType = types.StringPointerValue(result.UserPass.TokenType)
	plan.TokenRenewable = types.BoolPointerValue(result.UserPass.TokenRenewable)
	plan.TokenNoDefaultPolicy = types.BoolPointerValue(result.UserPass.TokenNoDefaultPolicy)
	if result.UserPass.Distribute != nil {
		dist := distributeModel{}
		dist.To = types.StringPointerValue(result.UserPass.Distribute.To)
		listValue, listDiags := types.ListValueFrom(ctx, types.StringType, result.UserPass.Distribute.Sites)
		resp.Diagnostics.Append(listDiags...)
		dist.Sites = listValue
		listValue, listDiags = types.ListValueFrom(ctx, types.StringType, result.UserPass.Distribute.Deployments)
		resp.Diagnostics.Append(listDiags...)
		dist.Deployments = listValue

		distObj, diags := types.ObjectValueFrom(ctx, distributeAttrTypes, dist)
		resp.Diagnostics.Append(diags...)
		plan.Distribute = distObj
	} else {
		plan.Distribute = types.ObjectNull(distributeAttrTypes)
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaUserPassResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userPassModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := clients.GetUserPass(ctx, r.client, state.Name.ValueString())
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	if result.NotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	state.Name = types.StringValue(result.UserPass.Name)
	state.Fullname = types.StringPointerValue(result.UserPass.Fullname)
	if result.UserPass.PasswordMinLength != nil {
		state.PasswordMinLength = types.Int64Value(int64(*result.UserPass.PasswordMinLength))
	} else {
		state.PasswordMinLength = types.Int64Null()
	}
	state.EnforcePasswordPolicy = types.BoolPointerValue(result.UserPass.EnforcePasswordPolicy)

	state.TOTP = types.StringPointerValue(result.UserPass.TOTP)

	if len(result.UserPass.Metadata) > 0 {
		mapValue, diags := types.MapValueFrom(ctx, types.StringType, result.UserPass.Metadata)
		resp.Diagnostics.Append(diags...)
		state.Metadata = mapValue
	} else {
		state.Metadata = types.MapNull(types.StringType)
	}

	listValue, listDiags := types.ListValueFrom(ctx, types.StringType, result.UserPass.NoTOTPTokenPolicies)
	resp.Diagnostics.Append(listDiags...)
	state.NoTOTPTokenPolicies = listValue

	listValue, listDiags = types.ListValueFrom(ctx, types.StringType, result.UserPass.NoPasskeyTokenPolicies)
	resp.Diagnostics.Append(listDiags...)
	state.NoPasskeyTokenPolicies = listValue

	state.TokenTTL = types.StringPointerValue(result.UserPass.TokenTTL)
	state.TokenMaxTTL = types.StringPointerValue(result.UserPass.TokenMaxTTL)

	listValue, listDiags = types.ListValueFrom(ctx, types.StringType, result.UserPass.TokenPolicies)
	resp.Diagnostics.Append(listDiags...)
	state.TokenPolicies = listValue

	state.TokenAutoBoundCIDRs = types.StringPointerValue(result.UserPass.TokenAutoBoundCIDRs)

	listValue, listDiags = types.ListValueFrom(ctx, types.StringType, result.UserPass.TokenBoundCIDRs)
	resp.Diagnostics.Append(listDiags...)
	state.TokenBoundCIDRs = listValue

	state.TokenExplicitMaxTTL = types.StringPointerValue(result.UserPass.TokenExplicitMaxTTL)
	state.TokenNoDefaultPolicy = types.BoolPointerValue(result.UserPass.TokenNoDefaultPolicy)
	if result.UserPass.TokenNumUses != nil {
		state.TokenNumUses = types.Int64Value(int64(*result.UserPass.TokenNumUses))
	} else {
		state.TokenNumUses = types.Int64Null()
	}
	state.TokenPeriod = types.StringPointerValue(result.UserPass.TokenPeriod)
	state.TokenType = types.StringPointerValue(result.UserPass.TokenType)
	state.TokenRenewable = types.BoolPointerValue(result.UserPass.TokenRenewable)

	if result.UserPass.Distribute != nil {
		dist := distributeModel{}
		dist.To = types.StringPointerValue(result.UserPass.Distribute.To)

		listValue, listDiags := types.ListValueFrom(ctx, types.StringType, result.UserPass.Distribute.Sites)
		resp.Diagnostics.Append(listDiags...)
		dist.Sites = listValue

		listValue, listDiags = types.ListValueFrom(ctx, types.StringType, result.UserPass.Distribute.Deployments)
		resp.Diagnostics.Append(listDiags...)
		dist.Deployments = listValue

		distObj, diags := types.ObjectValueFrom(ctx, distributeAttrTypes, dist)
		resp.Diagnostics.Append(diags...)
		state.Distribute = distObj
	} else {
		state.Distribute = types.ObjectNull(distributeAttrTypes)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *avassaUserPassResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan userPassModel
	var prior userPassModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userPass, diags := buildUserPassModel(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.PasswordWOVersion.ValueInt64() != prior.PasswordWOVersion.ValueInt64() || !plan.Password.Equal(prior.Password) {
		var password types.String
		diags = req.Config.GetAttribute(ctx, path.Root("password_wo"), &password)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if password.IsNull() {
			diags = req.Config.GetAttribute(ctx, path.Root("password"), &password)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		userPass.Password = password.ValueString()
	}

	ifMatch := strings.TrimSpace(common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics))

	result, err := clients.UpdateUserPass(ctx, r.client, userPass, ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)

	if result.UserPass == nil {
		result, err = clients.GetUserPass(ctx, r.client, plan.Name.ValueString())
		if err != nil {
			common.AppendAPIError(&resp.Diagnostics, err)
			return
		}
		common.WriteETagToPrivate(ctx, resp.Private, result.ETag, &resp.Diagnostics)
	}

	plan.TokenMaxTTL = types.StringPointerValue(result.UserPass.TokenMaxTTL)
	plan.TokenExplicitMaxTTL = types.StringPointerValue(result.UserPass.TokenExplicitMaxTTL)
	plan.TokenPeriod = types.StringPointerValue(result.UserPass.TokenPeriod)
	plan.TokenType = types.StringPointerValue(result.UserPass.TokenType)
	plan.TokenRenewable = types.BoolPointerValue(result.UserPass.TokenRenewable)
	plan.TokenNoDefaultPolicy = types.BoolPointerValue(result.UserPass.TokenNoDefaultPolicy)

	if result.UserPass.Distribute != nil {
		dist := distributeModel{}
		dist.To = types.StringPointerValue(result.UserPass.Distribute.To)

		listValue, listDiags := types.ListValueFrom(ctx, types.StringType, result.UserPass.Distribute.Sites)
		resp.Diagnostics.Append(listDiags...)
		dist.Sites = listValue

		listValue, listDiags = types.ListValueFrom(ctx, types.StringType, result.UserPass.Distribute.Deployments)
		resp.Diagnostics.Append(listDiags...)
		dist.Deployments = listValue

		distObj, diags := types.ObjectValueFrom(ctx, distributeAttrTypes, dist)
		resp.Diagnostics.Append(diags...)
		plan.Distribute = distObj
	} else {
		plan.Distribute = types.ObjectNull(distributeAttrTypes)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *avassaUserPassResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userPassModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ifMatch := common.ReadETagFromPrivate(ctx, req.Private, &resp.Diagnostics)

	_, err := clients.DeleteUserPass(ctx, r.client, state.Name.ValueString(), ifMatch)
	if err != nil {
		common.AppendAPIError(&resp.Diagnostics, err)
		return
	}

	common.WriteETagToPrivate(ctx, resp.Private, "", &resp.Diagnostics)
}

func (r *avassaUserPassResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func buildUserPassModel(ctx context.Context, model *userPassModel) (*sdk.UserPass, diag.Diagnostics) {
	var diags diag.Diagnostics

	userPass := &sdk.UserPass{
		Name:     model.Name.ValueString(),
		Password: model.PasswordWO.ValueString(),
	}

	if !model.Fullname.IsNull() {
		v := model.Fullname.ValueString()
		userPass.Fullname = &v
	}
	if !model.PasswordMinLength.IsNull() {
		v := int(model.PasswordMinLength.ValueInt64())
		userPass.PasswordMinLength = &v
	}
	if !model.EnforcePasswordPolicy.IsNull() {
		v := model.EnforcePasswordPolicy.ValueBool()
		userPass.EnforcePasswordPolicy = &v
	}
	if !model.TOTP.IsNull() {
		v := model.TOTP.ValueString()
		userPass.TOTP = &v
	}
	if !model.Metadata.IsNull() {
		var metadata map[string]string
		diags.Append(model.Metadata.ElementsAs(ctx, &metadata, false)...)
		userPass.Metadata = metadata
	}
	if !model.NoTOTPTokenPolicies.IsNull() {
		var policies []string
		diags.Append(model.NoTOTPTokenPolicies.ElementsAs(ctx, &policies, false)...)
		userPass.NoTOTPTokenPolicies = policies
	}
	if !model.NoPasskeyTokenPolicies.IsNull() {
		var policies []string
		diags.Append(model.NoPasskeyTokenPolicies.ElementsAs(ctx, &policies, false)...)
		userPass.NoPasskeyTokenPolicies = policies
	}
	if !model.TokenTTL.IsNull() {
		v := model.TokenTTL.ValueString()
		userPass.TokenTTL = &v
	}
	if !model.TokenMaxTTL.IsNull() {
		v := model.TokenMaxTTL.ValueString()
		userPass.TokenMaxTTL = &v
	}
	if !model.TokenPolicies.IsNull() {
		var policies []string
		diags.Append(model.TokenPolicies.ElementsAs(ctx, &policies, false)...)
		userPass.TokenPolicies = policies
	}
	if !model.TokenAutoBoundCIDRs.IsNull() {
		v := model.TokenAutoBoundCIDRs.ValueString()
		userPass.TokenAutoBoundCIDRs = &v
	}
	if !model.TokenBoundCIDRs.IsNull() {
		var cidrs []string
		diags.Append(model.TokenBoundCIDRs.ElementsAs(ctx, &cidrs, false)...)
		userPass.TokenBoundCIDRs = cidrs
	}
	if !model.TokenExplicitMaxTTL.IsNull() {
		v := model.TokenExplicitMaxTTL.ValueString()
		userPass.TokenExplicitMaxTTL = &v
	}
	if !model.TokenNoDefaultPolicy.IsNull() {
		v := model.TokenNoDefaultPolicy.ValueBool()
		userPass.TokenNoDefaultPolicy = &v
	}
	if !model.TokenNumUses.IsNull() {
		v := int(model.TokenNumUses.ValueInt64())
		userPass.TokenNumUses = &v
	}
	if !model.TokenPeriod.IsNull() {
		v := model.TokenPeriod.ValueString()
		userPass.TokenPeriod = &v
	}
	if !model.TokenType.IsNull() {
		v := model.TokenType.ValueString()
		userPass.TokenType = &v
	}
	if !model.TokenRenewable.IsNull() {
		v := model.TokenRenewable.ValueBool()
		userPass.TokenRenewable = &v
	}

	if !model.Distribute.IsNull() && !model.Distribute.IsUnknown() {
		var dist distributeModel
		diags.Append(model.Distribute.As(ctx, &dist, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil, diags
		}

		userPass.Distribute = &sdk.Distribute{}
		if !dist.To.IsNull() {
			v := dist.To.ValueString()
			userPass.Distribute.To = &v
		}
		if !dist.Sites.IsNull() {
			var sites []string
			diags.Append(dist.Sites.ElementsAs(ctx, &sites, false)...)
			userPass.Distribute.Sites = sites
		}
		if !dist.Deployments.IsNull() {
			var deployments []string
			diags.Append(dist.Deployments.ElementsAs(ctx, &deployments, false)...)
			userPass.Distribute.Deployments = deployments
		}
	}

	userPassJSON, _ := json.MarshalIndent(userPass, "", "  ")
	tflog.Debug(ctx, "Updating Avassa userpass", map[string]interface{}{
		"payload": string(userPassJSON),
	})

	return userPass, diags
}
