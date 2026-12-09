package model

import (
	"context"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/xsuaa_authz"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DirectoryScopeObjType is the object type for directory role scopes.
var DirectoryScopeObjType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"name":        types.StringType,
		"description": types.StringType,
		"custom_grant_as_authority_to_apps": types.SetType{
			ElemType: types.StringType,
		},
		"custom_granted_apps": types.SetType{
			ElemType: types.StringType,
		},
		"grant_as_authority_to_apps": types.SetType{
			ElemType: types.StringType,
		},
		"granted_apps": types.SetType{
			ElemType: types.StringType,
		},
	},
}

type DirectoryRoleScope struct {
	Name                         types.String `tfsdk:"name"`
	Description                  types.String `tfsdk:"description"`
	CustomGrantAsAuthorityToApps types.Set    `tfsdk:"custom_grant_as_authority_to_apps"`
	CustomGrantedApps            types.Set    `tfsdk:"custom_granted_apps"`
	GrantAsAuthorityToApps       types.Set    `tfsdk:"grant_as_authority_to_apps"`
	GrantedApps                  types.Set    `tfsdk:"granted_apps"`
}

type DirectoryRoleType struct {
	/* INPUT */
	DirectoryId       types.String `tfsdk:"directory_id"`
	Id                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	RoleTemplateAppId types.String `tfsdk:"app_id"`
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
	/* OUTPUT */
	Description types.String `tfsdk:"description"`
	IsReadOnly  types.Bool   `tfsdk:"read_only"`
	Scopes      types.List   `tfsdk:"scopes"`
}

func DirectoryRoleFromValue(ctx context.Context, value xsuaa_authz.Role) (DirectoryRoleType, diag.Diagnostics) {
	var dirRole DirectoryRoleType

	dirRole.Description = types.StringValue(value.Description)
	dirRole.IsReadOnly = types.BoolValue(value.IsReadOnly)
	dirRole.Name = types.StringValue(value.Name)
	dirRole.RoleTemplateName = types.StringValue(value.RoleTemplateName)
	dirRole.RoleTemplateAppId = types.StringValue(value.RoleTemplateAppId)

	// dirRole.Scopes = []DirectoryRoleScope{}

	dirRoleScopes := []DirectoryRoleScope{}

	var summary, diags diag.Diagnostics

	for _, scope := range value.Scopes {
		scopeVal := DirectoryRoleScope{
			Name:        types.StringValue(scope.Name),
			Description: types.StringValue(scope.Description),
		}

		scopeVal.CustomGrantAsAuthorityToApps, diags = types.SetValueFrom(ctx, types.StringType, scope.CustomGrantAsAuthorityToApps)
		summary.Append(diags...)

		scopeVal.CustomGrantedApps, diags = types.SetValueFrom(ctx, types.StringType, scope.CustomGrantedApps)
		summary.Append(diags...)

		scopeVal.GrantAsAuthorityToApps, diags = types.SetValueFrom(ctx, types.StringType, scope.GrantAsAuthorityToApps)
		summary.Append(diags...)

		scopeVal.GrantedApps, diags = types.SetValueFrom(ctx, types.StringType, scope.GrantedApps)
		summary.Append(diags...)

		dirRoleScopes = append(dirRoleScopes, scopeVal)
	}

	dirRole.Scopes, diags = types.ListValueFrom(ctx, DirectoryScopeObjType, dirRoleScopes)
	summary.Append(diags...)

	return dirRole, summary
}
