package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type DirectoryRoleCollectionRoleRefType struct {
	Name              types.String `tfsdk:"name"`
	RoleTemplateAppId types.String `tfsdk:"role_template_app_id"`
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
}

type DirectoryRoleCollectionTypeConfig struct {
	Id          types.String                         `tfsdk:"id"`
	DirectoryId types.String                         `tfsdk:"directory_id"`
	Name        types.String                         `tfsdk:"name"`
	Description types.String                         `tfsdk:"description"`
	Roles       []DirectoryRoleCollectionRoleRefType `tfsdk:"roles"`
}
