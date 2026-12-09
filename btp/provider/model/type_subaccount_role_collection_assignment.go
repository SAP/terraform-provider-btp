package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type SubaccountRoleCollectionAssignmentType struct {
	SubaccountId       types.String `tfsdk:"subaccount_id"`
	Id                 types.String `tfsdk:"id"`
	RoleCollectionName types.String `tfsdk:"role_collection_name"`
	Username           types.String `tfsdk:"user_name"`
	Groupname          types.String `tfsdk:"group_name"`
	AttributeName      types.String `tfsdk:"attribute_name"`
	AttributeValue     types.String `tfsdk:"attribute_value"`
	Origin             types.String `tfsdk:"origin"`
}
