package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type SubaccountRoleCollectionBaseType struct {
	SubaccountId types.String `tfsdk:"subaccount_id"`
	Name         types.String `tfsdk:"name"`
	ID           types.String `tfsdk:"id"`
	Description  types.String `tfsdk:"description"`
}
