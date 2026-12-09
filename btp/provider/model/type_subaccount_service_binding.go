package model

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/servicemanager"
	"github.com/SAP/terraform-provider-btp/internal/tfutils"
)

type SubaccountServiceBindingType struct {
	SubaccountId      types.String         `tfsdk:"subaccount_id"`
	ServiceInstanceId types.String         `tfsdk:"service_instance_id"`
	Name              types.String         `tfsdk:"name"`
	Parameters        jsontypes.Normalized `tfsdk:"parameters"`
	Id                types.String         `tfsdk:"id"`
	Ready             types.Bool           `tfsdk:"ready"`
	Context           types.String         `tfsdk:"context"`
	BindResource      types.Map            `tfsdk:"bind_resource"`
	Credentials       types.String         `tfsdk:"credentials"`
	State             types.String         `tfsdk:"state"`
	CreatedDate       types.String         `tfsdk:"created_date"`
	LastModified      types.String         `tfsdk:"last_modified"`
	Labels            types.Map            `tfsdk:"labels"`
}

func SubaccountServiceBindingValueFrom(ctx context.Context, value servicemanager.ServiceBindingResponseObject) (SubaccountServiceBindingType, diag.Diagnostics) {
	serviceBinding := SubaccountServiceBindingType{
		SubaccountId:      types.StringValue(value.SubaccountId),
		Id:                types.StringValue(value.Id),
		Name:              types.StringValue(value.Name),
		Ready:             types.BoolValue(value.Ready),
		ServiceInstanceId: types.StringValue(value.ServiceInstanceId),
		Context:           types.StringValue(string(value.Context)),
		Credentials:       types.StringValue(string(value.Credentials)),
		CreatedDate:       helpers.TimeToValue(value.CreatedAt),
		LastModified:      helpers.TimeToValue(value.UpdatedAt),
	}

	// CREATE and GET repsonses might differ - safeguarding nil reference of LastOperation
	if value.LastOperation != nil {
		serviceBinding.State = types.StringValue(value.LastOperation.State)
	}

	var diags, diagnostics diag.Diagnostics

	serviceBinding.BindResource, diags = types.MapValueFrom(ctx, types.StringType, value.BindResource)
	diagnostics.Append(diags...)

	//Remove computed labels to avoid state inconsistencies
	value.Labels = tfutils.RemoveComputedlabels(value.Labels)

	serviceBinding.Labels, diags = types.MapValueFrom(ctx, types.SetType{ElemType: types.StringType}, value.Labels)
	diagnostics.Append(diags...)

	return serviceBinding, diagnostics
}

// SubaccountServiceBindingWoCredentialsType is the state model for this resource.
// It is intentionally identical to SubaccountServiceBindingType minus the Credentials field
// so that credentials are never written to Terraform state.
type SubaccountServiceBindingWoCredentialsType struct {
	SubaccountId      types.String         `tfsdk:"subaccount_id"`
	ServiceInstanceId types.String         `tfsdk:"service_instance_id"`
	Name              types.String         `tfsdk:"name"`
	Parameters        jsontypes.Normalized `tfsdk:"parameters"`
	Id                types.String         `tfsdk:"id"`
	Ready             types.Bool           `tfsdk:"ready"`
	Context           types.String         `tfsdk:"context"`
	BindResource      types.Map            `tfsdk:"bind_resource"`
	State             types.String         `tfsdk:"state"`
	CreatedDate       types.String         `tfsdk:"created_date"`
	LastModified      types.String         `tfsdk:"last_modified"`
	Labels            types.Map            `tfsdk:"labels"`
}

func SubaccountServiceBindingWoCredentialsValueFrom(ctx context.Context, value servicemanager.ServiceBindingResponseObject) (SubaccountServiceBindingWoCredentialsType, diag.Diagnostics) {
	serviceBinding := SubaccountServiceBindingWoCredentialsType{
		SubaccountId:      types.StringValue(value.SubaccountId),
		Id:                types.StringValue(value.Id),
		Name:              types.StringValue(value.Name),
		Ready:             types.BoolValue(value.Ready),
		ServiceInstanceId: types.StringValue(value.ServiceInstanceId),
		Context:           types.StringValue(string(value.Context)),
		CreatedDate:       helpers.TimeToValue(value.CreatedAt),
		LastModified:      helpers.TimeToValue(value.UpdatedAt),
	}

	if value.LastOperation != nil {
		serviceBinding.State = types.StringValue(value.LastOperation.State)
	}

	var diags, diagnostics diag.Diagnostics

	serviceBinding.BindResource, diags = types.MapValueFrom(ctx, types.StringType, value.BindResource)
	diagnostics.Append(diags...)

	value.Labels = tfutils.RemoveComputedlabels(value.Labels)

	serviceBinding.Labels, diags = types.MapValueFrom(ctx, types.SetType{ElemType: types.StringType}, value.Labels)
	diagnostics.Append(diags...)

	return serviceBinding, diagnostics
}
