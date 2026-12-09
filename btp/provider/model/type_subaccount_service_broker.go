package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type SubaccountServiceBrokerResourceType struct {
	SubaccountId types.String `tfsdk:"subaccount_id"`
	Id           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	Url          types.String `tfsdk:"url"`
	Username     types.String `tfsdk:"username"`
	Password     types.String `tfsdk:"password"`
	Cert         types.String `tfsdk:"cert"`
	Key          types.String `tfsdk:"key"`
	Ready        types.Bool   `tfsdk:"ready"`
	CreatedDate  types.String `tfsdk:"created_date"`
	LastModified types.String `tfsdk:"last_modified"`
}
