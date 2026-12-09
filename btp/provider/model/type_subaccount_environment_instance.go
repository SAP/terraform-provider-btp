package model

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/provisioning"
	"github.com/SAP/terraform-provider-btp/internal/tfutils"
)

type SubaccountEnvironmentInstanceType struct {
	SubaccountId    types.String         `tfsdk:"subaccount_id"`
	Id              types.String         `tfsdk:"id"`
	BrokerId        types.String         `tfsdk:"broker_id"`
	CreatedDate     types.String         `tfsdk:"created_date"`
	CustomLabels    types.Map            `tfsdk:"custom_labels"`
	DashboardUrl    types.String         `tfsdk:"dashboard_url"`
	Description     types.String         `tfsdk:"description"`
	EnvironmentType types.String         `tfsdk:"environment_type"`
	Labels          types.String         `tfsdk:"labels"`
	LandscapeLabel  types.String         `tfsdk:"landscape_label"`
	LastModified    types.String         `tfsdk:"last_modified"`
	Name            types.String         `tfsdk:"name"`
	Operation       types.String         `tfsdk:"operation"`
	Parameters      jsontypes.Normalized `tfsdk:"parameters"`
	PlanId          types.String         `tfsdk:"plan_id"`
	PlanName        types.String         `tfsdk:"plan_name"`
	PlatformId      types.String         `tfsdk:"platform_id"`
	ServiceId       types.String         `tfsdk:"service_id"`
	ServiceName     types.String         `tfsdk:"service_name"`
	State           types.String         `tfsdk:"state"`
	TenantId        types.String         `tfsdk:"tenant_id"`
	Type_           types.String         `tfsdk:"type"`
	Timeouts        timeouts.Value       `tfsdk:"timeouts"`
}

func SubaccountEnvironmentInstanceValueFrom(ctx context.Context, value provisioning.EnvironmentInstanceResponseObject) (SubaccountEnvironmentInstanceType, diag.Diagnostics) {
	environmentInstance := SubaccountEnvironmentInstanceType{
		Id:              types.StringValue(value.Id),
		BrokerId:        types.StringValue(value.BrokerId),
		CreatedDate:     helpers.TimeToValue(value.CreatedDate.Time()),
		DashboardUrl:    types.StringValue(value.DashboardUrl),
		Description:     types.StringValue(value.Description),
		EnvironmentType: types.StringValue(value.EnvironmentType),
		Labels:          types.StringValue(value.Labels),
		LandscapeLabel:  types.StringValue(value.LandscapeLabel),
		LastModified:    helpers.TimeToValue(value.ModifiedDate.Time()),
		Name:            types.StringValue(value.Name),
		Operation:       types.StringValue(value.Operation),
		PlanId:          types.StringValue(value.PlanId),
		PlanName:        types.StringValue(value.PlanName),
		PlatformId:      types.StringValue(value.PlatformId),
		ServiceId:       types.StringValue(value.ServiceId),
		ServiceName:     types.StringValue(value.ServiceName),
		SubaccountId:    types.StringValue(value.SubaccountGUID),
		State:           types.StringValue(value.State),
		TenantId:        types.StringValue(value.TenantId),
		Type_:           types.StringValue(value.Type_),
	}

	var diags, diagnostics diag.Diagnostics

	normalized, err := tfutils.NormalizeJSON(value.Parameters)
	if err != nil {
		diags.AddError(
			"Invalid JSON in Environment Instance Parameters",
			"Could not normalize the JSON string found in the Environment Instance Parameters attribute: "+err.Error(),
		)
		diagnostics.Append(diags...)
		return environmentInstance, diagnostics
	}
	environmentInstance.Parameters = jsontypes.NewNormalizedValue(normalized)

	environmentInstance.CustomLabels, diags = types.MapValueFrom(ctx, types.SetType{ElemType: types.StringType}, value.CustomLabels)
	diagnostics.Append(diags...)

	return environmentInstance, diagnostics
}

func SubaccountEnvironmentInstanceListValueFrom(ctx context.Context, value provisioning.EnvironmentInstanceResponseObject) (SubaccountEnvironmentInstanceType, diag.Diagnostics) {
	timeoutAttrTypes := map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
		"update": types.StringType,
	}

	environmentInstance := SubaccountEnvironmentInstanceType{
		Id:              types.StringValue(value.Id),
		BrokerId:        types.StringValue(value.BrokerId),
		CreatedDate:     helpers.TimeToValue(value.CreatedDate.Time()),
		DashboardUrl:    types.StringValue(value.DashboardUrl),
		Description:     types.StringValue(value.Description),
		EnvironmentType: types.StringValue(value.EnvironmentType),
		Labels:          types.StringValue(value.Labels),
		LandscapeLabel:  types.StringValue(value.LandscapeLabel),
		LastModified:    helpers.TimeToValue(value.ModifiedDate.Time()),
		Name:            types.StringValue(value.Name),
		Operation:       types.StringValue(value.Operation),
		PlanId:          types.StringValue(value.PlanId),
		PlanName:        types.StringValue(value.PlanName),
		PlatformId:      types.StringValue(value.PlatformId),
		ServiceId:       types.StringValue(value.ServiceId),
		ServiceName:     types.StringValue(value.ServiceName),
		SubaccountId:    types.StringValue(value.SubaccountGUID),
		State:           types.StringValue(value.State),
		TenantId:        types.StringValue(value.TenantId),
		Type_:           types.StringValue(value.Type_),
		Timeouts: timeouts.Value{
			Object: types.ObjectNull(timeoutAttrTypes),
		},
	}

	var diags, diagnostics diag.Diagnostics

	normalized, err := tfutils.NormalizeJSON(value.Parameters)
	if err != nil {
		diags.AddError(
			"Invalid JSON in Environment Instance Parameters",
			"Could not normalize the JSON string found in the Environment Instance Parameters attribute: "+err.Error(),
		)
		diagnostics.Append(diags...)
		return environmentInstance, diagnostics
	}
	environmentInstance.Parameters = jsontypes.NewNormalizedValue(normalized)

	environmentInstance.CustomLabels, diags = types.MapValueFrom(ctx, types.SetType{ElemType: types.StringType}, value.CustomLabels)
	diagnostics.Append(diags...)

	return environmentInstance, diagnostics
}

type SubaccountEnvironmentInstanceDataSourceType struct {
	SubaccountId    types.String `tfsdk:"subaccount_id"`
	Id              types.String `tfsdk:"id"`
	BrokerId        types.String `tfsdk:"broker_id"`
	CreatedDate     types.String `tfsdk:"created_date"`
	CustomLabels    types.Map    `tfsdk:"custom_labels"`
	DashboardUrl    types.String `tfsdk:"dashboard_url"`
	Description     types.String `tfsdk:"description"`
	EnvironmentType types.String `tfsdk:"environment_type"`
	Labels          types.String `tfsdk:"labels"`
	LandscapeLabel  types.String `tfsdk:"landscape_label"`
	LastModified    types.String `tfsdk:"last_modified"`
	Name            types.String `tfsdk:"name"`
	Operation       types.String `tfsdk:"operation"`
	Parameters      types.String `tfsdk:"parameters"`
	PlanId          types.String `tfsdk:"plan_id"`
	PlanName        types.String `tfsdk:"plan_name"`
	PlatformId      types.String `tfsdk:"platform_id"`
	ServiceId       types.String `tfsdk:"service_id"`
	ServiceName     types.String `tfsdk:"service_name"`
	State           types.String `tfsdk:"state"`
	TenantId        types.String `tfsdk:"tenant_id"`
	Type_           types.String `tfsdk:"type"`
}

func SubaccountEnvironmentInstanceDataSourceValueFrom(ctx context.Context, value provisioning.EnvironmentInstanceResponseObject) (SubaccountEnvironmentInstanceDataSourceType, diag.Diagnostics) {
	environmentInstanceDataSource := SubaccountEnvironmentInstanceDataSourceType{
		Id:              types.StringValue(value.Id),
		BrokerId:        types.StringValue(value.BrokerId),
		CreatedDate:     helpers.TimeToValue(value.CreatedDate.Time()),
		DashboardUrl:    types.StringValue(value.DashboardUrl),
		Description:     types.StringValue(value.Description),
		EnvironmentType: types.StringValue(value.EnvironmentType),
		Labels:          types.StringValue(value.Labels),
		LandscapeLabel:  types.StringValue(value.LandscapeLabel),
		LastModified:    helpers.TimeToValue(value.ModifiedDate.Time()),
		Name:            types.StringValue(value.Name),
		Operation:       types.StringValue(value.Operation),
		Parameters:      types.StringValue(value.Parameters),
		PlanId:          types.StringValue(value.PlanId),
		PlanName:        types.StringValue(value.PlanName),
		PlatformId:      types.StringValue(value.PlatformId),
		ServiceId:       types.StringValue(value.ServiceId),
		ServiceName:     types.StringValue(value.ServiceName),
		SubaccountId:    types.StringValue(value.SubaccountGUID),
		State:           types.StringValue(value.State),
		TenantId:        types.StringValue(value.TenantId),
		Type_:           types.StringValue(value.Type_),
	}

	var diags, diagnostics diag.Diagnostics

	environmentInstanceDataSource.CustomLabels, diags = types.MapValueFrom(ctx, types.SetType{ElemType: types.StringType}, value.CustomLabels)
	diagnostics.Append(diags...)

	return environmentInstanceDataSource, diagnostics
}
