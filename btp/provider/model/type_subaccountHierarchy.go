package model

import (
	"context"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SubaccountHierarchyType struct {
	ID           types.String `tfsdk:"id"`
	CreatedBy    types.String `tfsdk:"created_by"`
	CreatedDate  types.String `tfsdk:"created_date"`
	ModifiedDate types.String `tfsdk:"last_modified"`
	Name         types.String `tfsdk:"name"`
	ParentID     types.String `tfsdk:"parent_id"`
	ParentName   types.String `tfsdk:"parent_name"`
	ParentType   types.String `tfsdk:"parent_type"`
	Region       types.String `tfsdk:"region"`
	State        types.String `tfsdk:"state"`
	Subdomain    types.String `tfsdk:"subdomain"`
	Type         types.String `tfsdk:"type"`
}

var subaccountObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"id":            types.StringType,
		"created_by":    types.StringType,
		"created_date":  types.StringType,
		"last_modified": types.StringType,
		"name":          types.StringType,
		"parent_id":     types.StringType,
		"parent_name":   types.StringType,
		"parent_type":   types.StringType,
		"region":        types.StringType,
		"state":         types.StringType,
		"subdomain":     types.StringType,
		"type":          types.StringType,
	},
}

func SubaccountHierarchyValueFrom(ctx context.Context, subRes cis.SubaccountResponseObject) SubaccountHierarchyType {
	subaccount := SubaccountHierarchyType{
		ID:           types.StringValue(subRes.Guid),
		CreatedBy:    types.StringValue(subRes.CreatedBy),
		CreatedDate:  helpers.TimeToValue(subRes.CreatedDate.Time()),
		ModifiedDate: helpers.TimeToValue(subRes.ModifiedDate.Time()),
		Name:         types.StringValue(subRes.DisplayName),
		ParentID:     types.StringValue(subRes.ParentGUID),
		Region:       types.StringValue(subRes.Region),
		State:        types.StringValue(subRes.State),
		Subdomain:    types.StringValue(subRes.Subdomain),
		Type:         types.StringValue("Subaccount"),
	}
	return subaccount
}

func SubaccountsHierarchyValueFrom(ctx context.Context, subResponses []cis.SubaccountResponseObject, parentName types.String, parentType types.String) []SubaccountHierarchyType {

	var subaccounts = []SubaccountHierarchyType{}

	for _, subRes := range subResponses {
		subaccount := SubaccountHierarchyValueFrom(ctx, subRes)
		subaccount.ParentName = parentName
		subaccount.ParentType = parentType
		subaccounts = append(subaccounts, subaccount)
	}

	return subaccounts
}
