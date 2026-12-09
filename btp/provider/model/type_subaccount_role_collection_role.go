package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type SubaccountRoleAssignmentType struct {
	SubaccountId      types.String `tfsdk:"subaccount_id"`
	Name              types.String `tfsdk:"name"`
	ID                types.String `tfsdk:"id"`
	RoleName          types.String `tfsdk:"role_name"`
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
	RoleTemplateAppID types.String `tfsdk:"role_template_app_id"`
}
