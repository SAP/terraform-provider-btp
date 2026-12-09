package model

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis"
)

const (
	DirectoryFeatureDefault        = "DEFAULT"
	DirectoryFeatureAuthorizations = "ENTITLEMENTS"
	DirectoryFeatureEntitlements   = "AUTHORIZATIONS"
)

type DirectoryType struct {
	ID           types.String `tfsdk:"id"`
	CreatedBy    types.String `tfsdk:"created_by"`
	CreatedDate  types.String `tfsdk:"created_date"`
	Description  types.String `tfsdk:"description"`
	Features     types.Set    `tfsdk:"features"`
	Labels       types.Map    `tfsdk:"labels"`
	LastModified types.String `tfsdk:"last_modified"`
	Name         types.String `tfsdk:"name"`
	ParentID     types.String `tfsdk:"parent_id"`
	State        types.String `tfsdk:"state"`
	Subdomain    types.String `tfsdk:"subdomain"`
}

func DirectoryValueFrom(ctx context.Context, value cis.DirectoryResponseObject) (DirectoryType, diag.Diagnostics) {
	directory := DirectoryType{
		ID:           types.StringValue(value.Guid),
		CreatedBy:    types.StringValue(value.CreatedBy),
		CreatedDate:  helpers.TimeToValue(value.CreatedDate.Time()),
		Description:  types.StringValue(value.Description),
		LastModified: helpers.TimeToValue(value.ModifiedDate.Time()),
		Name:         types.StringValue(value.DisplayName),
		ParentID:     types.StringValue(value.ParentGUID),
		State:        types.StringValue(value.EntityState),
		Subdomain:    types.StringValue(value.Subdomain),
	}

	var summary, diags diag.Diagnostics

	directory.Features, diags = types.SetValueFrom(ctx, types.StringType, value.DirectoryFeatures)
	summary.Append(diags...)

	directory.Labels, diags = types.MapValueFrom(ctx, types.SetType{ElemType: types.StringType}, value.Labels)
	summary.Append(diags...)

	return directory, summary
}

func GetAllDirectories(ctx context.Context, resp *datasource.ReadResponse, dirResponses []cis.DirectoryResponseObject) []DirectoryType {
	dirs := []DirectoryType{}
	return RecursivelyMapDirectories(ctx, resp, dirs, dirResponses)
}

func RecursivelyMapDirectories(ctx context.Context, resp *datasource.ReadResponse, dirs []DirectoryType, dirResponses []cis.DirectoryResponseObject) []DirectoryType {
	for _, dirRes := range dirResponses {
		dir, diags := DirectoryValueFrom(ctx, dirRes)
		resp.Diagnostics.Append(diags...)
		dirs = append(dirs, dir)
		if len(dirRes.Children) > 0 {
			dirs = RecursivelyMapDirectories(ctx, resp, dirs, dirRes.Children)
		}
	}
	return dirs
}
