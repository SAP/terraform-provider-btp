package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/validation/jsonvalidator"
)

func NewGlobalaccountResourceProviderResource() resource.Resource {
	return &resourceGlobalaccountProviderResource{}
}

type resourceGlobalaccountProviderResource struct {
	cli *btpcli.ClientFacade
}

func (rs *resourceGlobalaccountProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_globalaccount_resource_provider", req.ProviderTypeName)
}

func (rs *resourceGlobalaccountProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	rs.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (rs *resourceGlobalaccountProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Creates a resource provider instance to allow your global account to connect to your provider account on a non-SAP cloud vendor. Through this channel, you can consume remote service resources that you already own and are supported by SAP BTP.
For example, if you are subscribed to Amazon Web Services (AWS) and have already purchased services, such as PostgreSQL, you can register the vendor as a resource provider in SAP BTP and consume this service across your subaccounts together with other services offered by SAP.

The use of this functionality is subject to the availability of the supported non-SAP cloud vendors in your country/region.

__Tips:__
* You must be assigned to the global account admin role.
* You can create more than one instance of a given resource provider, each with its unique configuration properties. In such cases, the display name and technical name should be descriptive enough so that you and developers can easily differentiate between each instance.
* After you configure a new resource provider instance, its supported services are added as entitlements in your global account.

__Further documentation:__
<https://help.sap.com/docs/btp/sap-business-technology-platform/managing-resource-providers>`,
		Attributes: map[string]schema.Attribute{
			"provider_type": schema.StringAttribute{
				MarkdownDescription: "The cloud vendor from which to consume services through your subscribed account. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("value", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`AWS`", "Amazon Web Services") +
					helpers.GetFormattedValueAsTableRow("`AZURE`", "Microsoft Azure"),
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"technical_name": schema.StringAttribute{
				MarkdownDescription: "The unique technical name of the resource provider.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				DeprecationMessage:  "Use the `technical_name` attribute instead",
				MarkdownDescription: "The unique technical name of the resource provider.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "The descriptive name of the resource provider.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the resource provider.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"configuration": schema.StringAttribute{
				MarkdownDescription: "The configuration properties for the resource provider as required by the vendor.",
				Required:            true,
				Sensitive:           true,
				Validators: []validator.String{
					jsonvalidator.ValidJSON(),
				},
			},
		},
	}
}

type GlobalaccountResourceProviderIdentityModel struct {
	TechnicalName types.String `tfsdk:"technical_name"`
	ProviderType  types.String `tfsdk:"provider_type"`
}

func (rs *resourceGlobalaccountProviderResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"technical_name": identityschema.StringAttribute{
				RequiredForImport: true,
			},
			"provider_type": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

func (rs *resourceGlobalaccountProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state model.GlobalaccountResourceProviderType

	diags := req.State.Get(ctx, &state)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	cliRes, rawRes, err := rs.cli.Accounts.ResourceProvider.Get(ctx, state.Provider.ValueString(), state.TechnicalName.ValueString())
	if err != nil {
		helpers.HandleReadErrors(ctx, rawRes, cliRes, resp, err, "Resource Resource Provider (Global Account)")
		return
	}

	state, diags = model.GlobalaccountResourceProviderValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	var identity GlobalaccountResourceProviderIdentityModel

	diags = req.Identity.Get(ctx, &identity)
	if diags.HasError() {
		identity = GlobalaccountResourceProviderIdentityModel{
			TechnicalName: state.TechnicalName,
			ProviderType:  state.Provider,
		}

		diags = resp.Identity.Set(ctx, identity)
		resp.Diagnostics.Append(diags...)
	}
}

func (rs *resourceGlobalaccountProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan model.GlobalaccountResourceProviderType
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	cliRes, _, err := rs.cli.Accounts.ResourceProvider.Create(ctx, btpcli.GlobalaccountResourceProviderCreateUpdateInput{
		Provider:      plan.Provider.ValueString(),
		TechnicalName: plan.TechnicalName.ValueString(),
		DisplayName:   plan.DisplayName.ValueString(),
		Description:   plan.Description.ValueString(),
		Configuration: plan.Configuration.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("API Error Creating Resource Resource Provider (Global Account)", fmt.Sprintf("%s", err))
		return
	}

	state, diags := model.GlobalaccountResourceProviderValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	identity := GlobalaccountResourceProviderIdentityModel{
		TechnicalName: state.TechnicalName,
		ProviderType:  state.Provider,
	}

	diags = resp.Identity.Set(ctx, identity)
	resp.Diagnostics.Append(diags...)
}

func (rs *resourceGlobalaccountProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan model.GlobalaccountResourceProviderType
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	cliRes, _, err := rs.cli.Accounts.ResourceProvider.Update(ctx, btpcli.GlobalaccountResourceProviderCreateUpdateInput{
		Provider:      plan.Provider.ValueString(),
		TechnicalName: plan.TechnicalName.ValueString(),
		DisplayName:   plan.DisplayName.ValueString(),
		Description:   plan.Description.ValueString(),
		Configuration: plan.Configuration.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("API Error Updating Resource Resource Provider (Global Account)", fmt.Sprintf("%s", err))
		return
	}

	state, diags := model.GlobalaccountResourceProviderValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	// WORKAROUND for OpenTofu compatibility
	// see https://github.com/SAP/terraform-provider-btp/issues/1383
	identity := GlobalaccountResourceProviderIdentityModel{
		TechnicalName: state.TechnicalName,
		ProviderType:  state.Provider,
	}

	diags = resp.Identity.Set(ctx, identity)
	resp.Diagnostics.Append(diags...)
	// END WORKAROUND
}

func (rs *resourceGlobalaccountProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state model.GlobalaccountResourceProviderType
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, _, err := rs.cli.Accounts.ResourceProvider.Delete(ctx, state.Provider.ValueString(), state.TechnicalName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Deleting Resource Resource Provider (Global Account)", fmt.Sprintf("%s", err))
		return
	}
}

func (rs *resourceGlobalaccountProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "" {
		idParts := strings.Split(req.ID, ",")

		if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
			resp.Diagnostics.AddError(
				"Unexpected Import Identifier",
				fmt.Sprintf("Expected import identifier with format: resource_provider,unique_technical_name. Got: %q", req.ID),
			)
			return
		}

		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("provider_type"), idParts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("technical_name"), idParts[1])...)
		return
	}

	var identityData GlobalaccountResourceProviderIdentityModel
	resp.Diagnostics.Append(req.Identity.Get(ctx, &identityData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("provider_type"), identityData.ProviderType)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("technical_name"), identityData.TechnicalName)...)
}
