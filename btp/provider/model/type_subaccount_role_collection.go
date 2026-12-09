package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type SubaccountRoleCollectionRoleRefType struct {
	Name              types.String `tfsdk:"name"`
	RoleTemplateAppId types.String `tfsdk:"role_template_app_id"`
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
}

type SubaccountRoleCollectionType struct {
	SubaccountId types.String                          `tfsdk:"subaccount_id"`
	Name         types.String                          `tfsdk:"name"`
	Id           types.String                          `tfsdk:"id"`
	Description  types.String                          `tfsdk:"description"`
	Roles        []SubaccountRoleCollectionRoleRefType `tfsdk:"roles"`
}
