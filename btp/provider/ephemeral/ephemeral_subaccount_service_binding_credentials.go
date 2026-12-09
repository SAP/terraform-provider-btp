package ephemeral

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	epschema "github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/internal/btpcli"
)

func NewSubaccountServiceBindingCredentialsEphemeral() ephemeral.EphemeralResource {
	return &subaccountServiceBindingCredentialsEphemeral{}
}

type subaccountServiceBindingCredentialsEphemeral struct {
	cli *btpcli.ClientFacade
}

type subaccountServiceBindingCredentialsModel struct {
	SubaccountId     types.String `tfsdk:"subaccount_id"`
	ServiceBindingId types.String `tfsdk:"service_binding_id"`
	Credentials      types.String `tfsdk:"credentials"`
}

var _ ephemeral.EphemeralResource = &subaccountServiceBindingCredentialsEphemeral{}
var _ ephemeral.EphemeralResourceWithConfigure = &subaccountServiceBindingCredentialsEphemeral{}

func (r *subaccountServiceBindingCredentialsEphemeral) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount_service_binding_credentials", req.ProviderTypeName)
}

func (r *subaccountServiceBindingCredentialsEphemeral) Configure(_ context.Context, req ephemeral.ConfigureRequest, _ *ephemeral.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (r *subaccountServiceBindingCredentialsEphemeral) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = epschema.Schema{
		MarkdownDescription: `Retrieves the credentials of a service binding without persisting them in Terraform state.

__Tip:__
You must be assigned to the admin or the service administrator role of the subaccount.

__Further documentation:__
<https://developer.hashicorp.com/terraform/language/manage-sensitive-data#use-the-ephemeral-block>`,
		Attributes: map[string]epschema.Attribute{
			"subaccount_id": epschema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
			},
			"service_binding_id": epschema.StringAttribute{
				MarkdownDescription: "The ID of the service binding.",
				Required:            true,
			},
			"credentials": epschema.StringAttribute{
				MarkdownDescription: "The credentials to access the binding.",
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}

func (r *subaccountServiceBindingCredentialsEphemeral) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var config subaccountServiceBindingCredentialsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cliRes, _, err := r.cli.Services.Binding.GetById(ctx, config.SubaccountId.ValueString(), config.ServiceBindingId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Ephemeral Service Binding Credentials (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	result := subaccountServiceBindingCredentialsModel{
		SubaccountId:     config.SubaccountId,
		ServiceBindingId: config.ServiceBindingId,
		Credentials:      types.StringValue(string(cliRes.Credentials)),
	}

	resp.Diagnostics.Append(resp.Result.Set(ctx, &result)...)
}
