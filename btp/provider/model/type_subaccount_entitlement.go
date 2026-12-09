package model

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis_entitlements"
)

// Only the category SERVICE and QUOTA_BASED_APPLICATION have a numeric quota (amount)
const entitlementCategoryService = "SERVICE"
const entitlementCategoryQuotaBasedApplication = "QUOTA_BASED_APPLICATION"
const entitlementCategoryPlatformBasedApplication = "PLATFORM"
const entitlementCategoryEnvironment = "ENVIRONMENT"

type SubaccountEntitlementType struct {
	SubaccountId         types.String `tfsdk:"subaccount_id"`
	Id                   types.String `tfsdk:"id"`
	ServiceName          types.String `tfsdk:"service_name"`
	PlanName             types.String `tfsdk:"plan_name"`
	Category             types.String `tfsdk:"category"`
	PlanId               types.String `tfsdk:"plan_id"`
	Amount               types.Int64  `tfsdk:"amount"`
	PlanUniqueIdentifier types.String `tfsdk:"plan_unique_identifier"`
	State                types.String `tfsdk:"state"`
	CreatedDate          types.String `tfsdk:"created_date"`
	LastModified         types.String `tfsdk:"last_modified"`
}

func SubaccountEntitlementValueFrom(ctx context.Context, value btpcli.UnfoldedAssignment) (SubaccountEntitlementType, diag.Diagnostics) {
	var subaccountEntitlement SubaccountEntitlementType

	subaccountEntitlement.SubaccountId = types.StringValue(value.Assignment.EntityId)
	subaccountEntitlement.Id = types.StringValue(value.Plan.UniqueIdentifier)
	subaccountEntitlement.ServiceName = types.StringValue(value.Service.Name)
	subaccountEntitlement.PlanName = types.StringValue(value.Plan.Name)
	subaccountEntitlement.Category = types.StringValue(value.Plan.Category)
	subaccountEntitlement.PlanId = types.StringValue(value.Plan.UniqueIdentifier)
	subaccountEntitlement.PlanUniqueIdentifier = types.StringValue(value.Plan.UniqueIdentifier)

	if IsTransferAmountRequired(subaccountEntitlement.Category.ValueString()) {
		subaccountEntitlement.Amount = types.Int64Value(int64(value.Assignment.Amount))
	}

	subaccountEntitlement.State = types.StringValue(value.Assignment.EntityState)
	subaccountEntitlement.LastModified = helpers.TimeToValue(value.Assignment.ModifiedDate.Time())
	subaccountEntitlement.CreatedDate = helpers.TimeToValue(value.Assignment.CreatedDate.Time())

	return subaccountEntitlement, diag.Diagnostics{}
}

func IsTransferAmountRequired(category string) bool {
	// Check if Amount needs to be mapped - only true if the entitlement has a numeric quota
	return category == entitlementCategoryService || category == entitlementCategoryQuotaBasedApplication || category == entitlementCategoryPlatformBasedApplication || category == entitlementCategoryEnvironment
}

func MapSupportedPlatforms(supportedPlatforms []string) []types.String {
	var list []types.String
	for _, platform := range supportedPlatforms {
		var platformValue string

		switch platform {
		case "kubernetes":
			platformValue = "KYMA"
		case "sapcp", "sapbtp":
			platformValue = "OTHER"
		default:
			platformValue = strings.ToUpper(platform)
		}

		list = append(list, types.StringValue(platformValue))
	}
	return list
}

func SubaccountEntitlementListValueFrom(service cis_entitlements.EntitledServicesResponseObject, servicePlan cis_entitlements.ServicePlanResponseObject, subaccountID string) *SubaccountEntitlementType {
	resEnt := &SubaccountEntitlementType{
		SubaccountId:         types.StringValue(subaccountID),
		Id:                   types.StringValue(servicePlan.UniqueIdentifier),
		ServiceName:          types.StringValue(service.Name),
		PlanName:             types.StringValue(servicePlan.Name),
		PlanUniqueIdentifier: types.StringValue(servicePlan.UniqueIdentifier),
		Category:             types.StringValue(servicePlan.Category),
		PlanId:               types.StringValue(servicePlan.UniqueIdentifier),
	}

	if IsTransferAmountRequired(resEnt.Category.ValueString()) {
		resEnt.Amount = types.Int64Value(int64(servicePlan.Amount))
	}

	return resEnt
}
