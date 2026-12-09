package model

import (
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/xsuaa_authz"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type IdpModel struct {
	TenantId     types.String `tfsdk:"tenant_id"`
	TenantType   types.String `tfsdk:"tenant_type"`
	DisplayName  types.String `tfsdk:"display_name"`
	CommonHost   types.String `tfsdk:"common_host"`
	Description  types.String `tfsdk:"description"`
	CustomHost   types.String `tfsdk:"custom_host"`
	CustomerName types.String `tfsdk:"customer_name"`
	CostCenterId types.Int64  `tfsdk:"cost_center_id"`
	DataCenterId types.String `tfsdk:"data_center_id"`
	Host         types.String `tfsdk:"host"`
	CustomerId   types.String `tfsdk:"customer_id"`
	Region       types.String `tfsdk:"region"`
	Status       types.String `tfsdk:"status"`
}

type GlobalaccountIdentityProviderDataSourceModel struct {
	IdpModel
}

type SubaccountIdentityProviderDataSourceModel struct {
	SubaccountId types.String `tfsdk:"subaccount_id"`
	IdpModel
}

type GlobalaccountIdentityProvidersDataSourceModel struct {
	Values []IdpModel `tfsdk:"values"`
}

type SubaccountIdentityProvidersDataSourceModel struct {
	SubaccountId types.String `tfsdk:"subaccount_id"`
	Values       []IdpModel   `tfsdk:"values"`
}

func MapIdpToModel(val xsuaa_authz.Idp) IdpModel {
	return IdpModel{
		TenantId:     types.StringValue(val.TenantId),
		TenantType:   types.StringValue(val.TenantType),
		DisplayName:  types.StringPointerValue(val.DisplayName),
		CommonHost:   types.StringValue(val.CommonHost),
		Description:  types.StringValue(val.Description),
		CustomHost:   types.StringPointerValue(val.CustomHost),
		CustomerName: types.StringPointerValue(val.CustomerName),
		CostCenterId: types.Int64Value(int64(val.CostCenterId)),
		DataCenterId: types.StringValue(val.DataCenterId),
		Host:         types.StringValue(val.Host),
		CustomerId:   types.StringPointerValue(val.CustomerId),
		Region:       types.StringValue(val.Region),
		Status:       types.StringValue(val.Status),
	}
}

func GlobalaccountIdentityProvidersDataSourceValueFrom(value []xsuaa_authz.Idp) (GlobalaccountIdentityProvidersDataSourceModel, diag.Diagnostics) {
	data := GlobalaccountIdentityProvidersDataSourceModel{Values: make([]IdpModel, 0, len(value))}
	for _, val := range value {
		data.Values = append(data.Values, MapIdpToModel(val))
	}
	return data, nil
}

func SubaccountIdentityProvidersDataSourceValueFrom(value []xsuaa_authz.Idp) (SubaccountIdentityProvidersDataSourceModel, diag.Diagnostics) {
	data := SubaccountIdentityProvidersDataSourceModel{Values: make([]IdpModel, 0, len(value))}
	for _, val := range value {
		data.Values = append(data.Values, MapIdpToModel(val))
	}
	return data, nil
}

func GlobalaccountIdentityProviderDataSourceValueFrom(val xsuaa_authz.Idp) (GlobalaccountIdentityProviderDataSourceModel, diag.Diagnostics) {
	return GlobalaccountIdentityProviderDataSourceModel{IdpModel: MapIdpToModel(val)}, nil
}

func SubaccountIdentityProviderDataSourceValueFrom(val xsuaa_authz.Idp) (SubaccountIdentityProviderDataSourceModel, diag.Diagnostics) {
	return SubaccountIdentityProviderDataSourceModel{IdpModel: MapIdpToModel(val)}, nil
}
