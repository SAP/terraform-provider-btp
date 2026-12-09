package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type GlobalaccountRoleCollectionRoleRefType struct {
	Name              types.String `tfsdk:"name"`
	RoleTemplateAppId types.String `tfsdk:"role_template_app_id"`
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
}

type GlobalaccountRoleCollectionType struct {
	Id          types.String                             `tfsdk:"id"`
	Name        types.String                             `tfsdk:"name"`
	Description types.String                             `tfsdk:"description"`
	Roles       []GlobalaccountRoleCollectionRoleRefType `tfsdk:"roles"`
}
