package model

import "github.com/hashicorp/terraform-plugin-framework/types"

type SubaccountDestinationFragmentResourceConfig struct {
	SubaccountID        types.String `tfsdk:"subaccount_id"`
	Name                types.String `tfsdk:"name"`
	ServiceInstanceID   types.String `tfsdk:"service_instance_id"`
	ExtensionLandscape  types.String `tfsdk:"extension_landscape"`
	ID                  types.String `tfsdk:"id"`
	DestinationFragment types.Map    `tfsdk:"fragment_content"`
}
