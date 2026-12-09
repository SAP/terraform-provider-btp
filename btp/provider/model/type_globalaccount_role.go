package model

import (
	"context"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/xsuaa_authz"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type GlobalaccountRoleType struct {
	Name              types.String `tfsdk:"name"`
	RoleTemplateAppId types.String `tfsdk:"app_id"`
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
	Description       types.String `tfsdk:"description"`
	IsReadOnly        types.Bool   `tfsdk:"read_only"`
}

func GlobalaccountRoleFromValue(ctx context.Context, value xsuaa_authz.Role) (GlobalaccountRoleType, diag.Diagnostics) {
	var globalaccountRole GlobalaccountRoleType

	globalaccountRole.Description = types.StringValue(value.Description)
	globalaccountRole.IsReadOnly = types.BoolValue(value.IsReadOnly)
	globalaccountRole.Name = types.StringValue(value.Name)
	globalaccountRole.RoleTemplateName = types.StringValue(value.RoleTemplateName)
	globalaccountRole.RoleTemplateAppId = types.StringValue(value.RoleTemplateAppId)

	return globalaccountRole, diag.Diagnostics{}
}
