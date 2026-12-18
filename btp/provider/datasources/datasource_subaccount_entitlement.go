package datasources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
)

func NewSubaccountEntitlementDataSource() datasource.DataSource {
	return &subaccountEntitlementDataSource{}
}

type subaccountEntitlementDataSource struct {
	cli *btpcli.ClientFacade
}

type subaccountEntitlementDataSourceModel struct {
	SubaccountId         types.String  `tfsdk:"subaccount_id"`
	ServiceName          types.String  `tfsdk:"service_name"`
	PlanName             types.String  `tfsdk:"plan_name"`
	PlanUniqueIdentifier types.String  `tfsdk:"plan_unique_identifier"`
	PlanId               types.String  `tfsdk:"plan_id"`
	QuotaAssigned        types.Float64 `tfsdk:"quota_assigned"`
	QuotaRemaining       types.Float64 `tfsdk:"quota_remaining"`
	Category             types.String  `tfsdk:"category"`
	Id                   types.String  `tfsdk:"id"`
}

func (ds *subaccountEntitlementDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount_entitlement", req.ProviderTypeName)
}

func (ds *subaccountEntitlementDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		ds.cli = req.ProviderData.(*btpcli.ClientFacade)
	}
}

func (ds *subaccountEntitlementDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Returns entitlement details for a specific plan of a given service that is assigned to a subaccount.

__Tip:__
You must be assigned to the admin or viewer role of the subaccount. Additionally you must be a Global Account Administrator or Viewer.`,
		Attributes: map[string]schema.Attribute{
			"subaccount_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
			},
			"service_name": schema.StringAttribute{
				MarkdownDescription: "The name of the entitled service.",
				Required:            true,
			},
			"plan_name": schema.StringAttribute{
				MarkdownDescription: "The name of the entitled service plan.",
				Required:            true,
			},
			"plan_id": schema.StringAttribute{
				MarkdownDescription: "The internal ID of the entitled service plan. Alias for plan_unique_identifier.",
				Computed:            true,
			},
			"plan_unique_identifier": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the entitled service plan. When multiple plans share the same plan_name, specify this to select a specific variant.",
				Optional:            true,
				Computed:            true,
			},
			"quota_assigned": schema.Float64Attribute{
				MarkdownDescription: "The overall quota assigned.",
				Computed:            true,
			},
			"quota_remaining": schema.Float64Attribute{
				MarkdownDescription: "The quota, which is not used. Empty if the assignment is visible in the subaccount only, as the remaining quota of the parent is unknown.",
				Computed:            true,
			},
			"category": schema.StringAttribute{
				MarkdownDescription: "The current state of the entitlement. Possible values are: \n " +
					helpers.GetFormattedValueAsTableRow("value", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`PLATFORM`", " A service required for using a specific platform; for example, Application Runtime is required for the Cloud Foundry platform.") +
					helpers.GetFormattedValueAsTableRow("`SERVICE`", "A commercial or technical service. that has a numeric quota (amount) when entitled or assigned to a resource. When assigning entitlements of this type, use the 'amount' option.") +
					helpers.GetFormattedValueAsTableRow("`ELASTIC_SERVICE`", "A commercial or technical service that has no numeric quota (amount) when entitled or assigned to a resource. Generally this type of service can be as many times as needed when enabled, but may in some cases be restricted by the service owner.") +
					helpers.GetFormattedValueAsTableRow("`ELASTIC_LIMITED`", "An elastic service that can be enabled for only one subaccount per global account.") +
					helpers.GetFormattedValueAsTableRow("`APPLICATION`", "A multitenant application to which consumers can subscribe. As opposed to applications defined as a 'QUOTA_BASED_APPLICATION', these applications do not have a numeric quota and are simply enabled or disabled as entitlements per subaccount.") +
					helpers.GetFormattedValueAsTableRow("`QUOTA_BASED_APPLICATION`", "A multitenant application to which consumers can subscribe. As opposed to applications defined as 'APPLICATION', these applications have an numeric quota that limits consumer usage of the subscribed application per subaccount.") +
					helpers.GetFormattedValueAsTableRow("`ENVIRONMENT`", " An environment service; for example, Cloud Foundry."),
				Computed: true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Synthetic ID combining subaccount ID, service name, and plan name.",
				Computed:            true,
			},
		},
	}
}

func (ds *subaccountEntitlementDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// Note: plan_name must be specified. Only exact matches will be returned.
	var data subaccountEntitlementDataSourceModel

	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	subaccountId := data.SubaccountId.ValueString()
	serviceName := data.ServiceName.ValueString()
	planFilter := data.PlanName.ValueString()
	uidFilter := data.PlanUniqueIdentifier.ValueString()

	subaccountData, _, err := ds.cli.Accounts.Subaccount.Get(ctx, subaccountId)
	if err != nil {
		resp.Diagnostics.AddError("Failed to get subaccount", err.Error())
		return
	}

	parentId, isParentGlobalAccount, err := model.DetermineParentIdForEntitlement(ds.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for entitlement", fmt.Sprintf("%s", err))
		return
	}

	// Only the assignments of the subaccount are relevant, the catalog ("EntitledServices") of the parent contains plans that are
	// not assigned to it. The global account view can miss assignment records of legacy subaccounts (issue #1814), therefore the
	// assignments are completed with the ones from the subaccount view, see btpcli.MergeSubaccountAssignments.
	_, assignments, _, err := ds.cli.Accounts.Entitlement.ListAssignmentsBySubaccount(ctx, subaccountId, isParentGlobalAccount, parentId)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list entitlements", err.Error())
		return
	}

	for _, assignment := range assignments {
		if assignment.Service.Name != serviceName {
			continue
		}
		if planFilter != "" && assignment.Plan.Name != planFilter {
			continue
		}
		if uidFilter != "" && assignment.Plan.UniqueIdentifier != uidFilter {
			continue
		}

		// Without an assignment record in the global account view the remaining quota of the parent is unknown: leave it empty.
		quotaRemaining := types.Float64Null()
		if !assignment.Synthetic {
			quotaRemaining = types.Float64Value(assignment.Assignment.ParentRemainingAmount)
		}

		data.PlanName = types.StringValue(assignment.Plan.Name)
		// The unique identifier and the category are empty if the catalog has several plans with the same name (ambiguous): leave them empty.
		data.PlanId = stringValueOrNull(assignment.Plan.UniqueIdentifier)
		data.PlanUniqueIdentifier = stringValueOrNull(assignment.Plan.UniqueIdentifier)
		data.QuotaAssigned = types.Float64Value(assignment.Assignment.Amount)
		data.QuotaRemaining = quotaRemaining
		data.Category = stringValueOrNull(assignment.Plan.Category)
		data.Id = types.StringValue(fmt.Sprintf("%s:%s:%s", subaccountId, serviceName, assignment.Plan.Name))
		diags = resp.State.Set(ctx, &data)
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.AddError("Plan Not Found", fmt.Sprintf(
		"No plan found for service '%s' with plan_name = '%s' in subaccount '%s'.",
		serviceName, planFilter, subaccountId,
	))
}
