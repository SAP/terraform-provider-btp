package model

import (
	"context"
	"strings"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/xsuaa_settings"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SubaccountSecuritySettingsType struct {
	SubaccountId                      types.String `tfsdk:"subaccount_id"`
	Id                                types.String `tfsdk:"id"`
	CustomEmailDomains                types.Set    `tfsdk:"custom_email_domains"`
	DefaultIdentityProvider           types.String `tfsdk:"default_identity_provider"`
	TreatUsersWithSameEmailAsSameUser types.Bool   `tfsdk:"treat_users_with_same_email_as_same_user"`
	HomeRedirectUrl                   types.String `tfsdk:"home_redirect_url"`
	AccessTokenValidity               types.Int64  `tfsdk:"access_token_validity"`
	RefreshTokenValidity              types.Int64  `tfsdk:"refresh_token_validity"`
	IframeDomains                     types.String `tfsdk:"iframe_domains"`
	IframeDomainsList                 types.List   `tfsdk:"iframe_domains_list"`
	UseIdpUserNameInTokens            types.Bool   `tfsdk:"use_idp_user_name_in_tokens"`
	AutoRotateSigningKey              types.Bool   `tfsdk:"auto_rotate_signing_key"`
}

func SubaccountSecuritySettingsValueFrom(ctx context.Context, value xsuaa_settings.TenantSettingsResp, transferIframestring bool) (tenantSettings SubaccountSecuritySettingsType, diags diag.Diagnostics) {
	tenantSettings.TreatUsersWithSameEmailAsSameUser = types.BoolValue(value.TreatUsersWithSameEmailAsSameUser)

	if len(value.DefaultIdp) > 0 {
		tenantSettings.DefaultIdentityProvider = types.StringValue(value.DefaultIdp)
	} else {
		tenantSettings.DefaultIdentityProvider = types.StringNull()
	}

	if value.TokenPolicySettings != nil {
		tenantSettings.AccessTokenValidity = types.Int64Value(int64(value.TokenPolicySettings.AccessTokenValidity))
		tenantSettings.RefreshTokenValidity = types.Int64Value(int64(value.TokenPolicySettings.RefreshTokenValidity))
	}

	if len(value.CustomEmailDomains) > 0 {
		tenantSettings.CustomEmailDomains, diags = types.SetValueFrom(ctx, types.StringType, value.CustomEmailDomains)
	} else {
		tenantSettings.CustomEmailDomains, diags = types.SetValueFrom(ctx, types.StringType, []string{})
	}

	if transferIframestring {
		// Transfer of deprecated attribute to the structure only if needed
		tenantSettings.IframeDomains = types.StringValue(value.IframeDomains)
	}

	iframeDomainsList := []string{}
	if value.IframeDomains != "" {
		iframeDomainsList = strings.Fields(value.IframeDomains)
	}

	if value.Links != nil && len(value.Links.HomeRedirect) > 0 {
		tenantSettings.HomeRedirectUrl = types.StringValue(value.Links.HomeRedirect)
	} else {
		tenantSettings.HomeRedirectUrl = types.StringNull()
	}

	tenantSettings.IframeDomainsList, _ = types.ListValueFrom(ctx, types.StringType, iframeDomainsList)
	tenantSettings.UseIdpUserNameInTokens = types.BoolValue(value.UseIdpUserNameInTokens)
	tenantSettings.AutoRotateSigningKey = types.BoolValue(value.RotateSigningKeyAutomatically)

	return
}

type SubaccountSecuritySettingsDataSourceType struct {
	SubaccountId                      types.String `tfsdk:"subaccount_id"`
	CustomEmailDomains                types.Set    `tfsdk:"custom_email_domains"`
	DefaultIdentityProvider           types.String `tfsdk:"default_identity_provider"`
	TreatUsersWithSameEmailAsSameUser types.Bool   `tfsdk:"treat_users_with_same_email_as_same_user"`
	AccessTokenValidity               types.Int64  `tfsdk:"access_token_validity"`
	RefreshTokenValidity              types.Int64  `tfsdk:"refresh_token_validity"`
	IframeDomains                     types.String `tfsdk:"iframe_domains"`
	IframeDomainsList                 types.List   `tfsdk:"iframe_domains_list"`
	UseIdpUserNameInTokens            types.Bool   `tfsdk:"use_idp_user_name_in_tokens"`
	AutoRotateSigningKey              types.Bool   `tfsdk:"auto_rotate_signing_key"`
	HomeRedirectUrl                   types.String `tfsdk:"home_redirect_url"`
}

func SubaccountSecuritySettingsDataSourceValueFrom(ctx context.Context, value xsuaa_settings.TenantSettingsResp) (tenantSettings SubaccountSecuritySettingsDataSourceType, diags diag.Diagnostics) {
	tenantSettings.TreatUsersWithSameEmailAsSameUser = types.BoolValue(value.TreatUsersWithSameEmailAsSameUser)

	if len(value.DefaultIdp) > 0 {
		tenantSettings.DefaultIdentityProvider = types.StringValue(value.DefaultIdp)
	} else {
		tenantSettings.DefaultIdentityProvider = types.StringNull()
	}

	if value.TokenPolicySettings != nil {
		tenantSettings.AccessTokenValidity = types.Int64Value(int64(value.TokenPolicySettings.AccessTokenValidity))
		tenantSettings.RefreshTokenValidity = types.Int64Value(int64(value.TokenPolicySettings.RefreshTokenValidity))
	}

	if len(value.CustomEmailDomains) > 0 {
		tenantSettings.CustomEmailDomains, diags = types.SetValueFrom(ctx, types.StringType, value.CustomEmailDomains)
	} else {
		tenantSettings.CustomEmailDomains, diags = types.SetValueFrom(ctx, types.StringType, []string{})
	}

	tenantSettings.IframeDomains = types.StringValue(value.IframeDomains)

	iframeDomainsList := []string{}
	if value.IframeDomains != "" {
		iframeDomainsList = strings.Fields(value.IframeDomains)
	}

	if value.Links != nil && len(value.Links.HomeRedirect) > 0 {
		tenantSettings.HomeRedirectUrl = types.StringValue(value.Links.HomeRedirect)
	} else {
		tenantSettings.HomeRedirectUrl = types.StringNull()
	}

	tenantSettings.IframeDomainsList, _ = types.ListValueFrom(ctx, types.StringType, iframeDomainsList)
	tenantSettings.UseIdpUserNameInTokens = types.BoolValue(value.UseIdpUserNameInTokens)
	tenantSettings.AutoRotateSigningKey = types.BoolValue(value.RotateSigningKeyAutomatically)

	return
}

func IsIFrameDomainsSet(iFrameDomains types.String) bool {
	if iFrameDomains.IsUnknown() {
		// The value is  unkown, so no value is available
		return false
	}

	if iFrameDomains.IsNull() {
		// The value is null, so no value is available
		return false
	}

	return true
}
