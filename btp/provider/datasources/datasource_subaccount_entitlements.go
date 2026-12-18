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
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis_entitlements"
)

func NewSubaccountEntitlementsDataSource() datasource.DataSource {
	return &subaccountEntitlementsDataSource{}
}

type subaccountEntitlementsDataSourceConfig struct {
	/* INPUT */
	SubaccountId types.String `tfsdk:"subaccount_id"`
	Id           types.String `tfsdk:"id"`
	/* OUTPUT */
	Values types.Map `tfsdk:"values"`
}

type subaccountEntitlementsDataSource struct {
	cli *btpcli.ClientFacade
}

func (ds *subaccountEntitlementsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount_entitlements", req.ProviderTypeName)
}

func (ds *subaccountEntitlementsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	ds.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (ds *subaccountEntitlementsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Gets all the entitlements and quota assignments for a subaccount.

The assignment of a plan may be visible in the subaccount only and not in the global account. For such an assignment, the remaining quota of the parent (` + "`" + `quota_remaining` + "`" + `) is unknown and therefore empty.

__Tip:__
You must be assigned to the admin or viewer role of the subaccount. Additionally you must be a Global Account Administrator or Viewer.`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{ // required by hashicorps terraform plugin testing framework
				DeprecationMessage:  "Use the `subaccount_id` attribute instead",
				MarkdownDescription: "The ID of the subaccount.",
				Computed:            true,
			}, "subaccount_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
			},
			"values": schema.MapNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"service_name": schema.StringAttribute{
							MarkdownDescription: "The name of the entitled service.",
							Computed:            true,
						},
						"service_display_name": schema.StringAttribute{
							MarkdownDescription: "The display name of the entitled service.",
							Computed:            true,
						},
						"plan_name": schema.StringAttribute{
							MarkdownDescription: "The name of the entitled service plan.",
							Computed:            true,
						},
						"plan_display_name": schema.StringAttribute{
							MarkdownDescription: "The display name of the entitled service plan.",
							Computed:            true,
						},
						"plan_description": schema.StringAttribute{
							MarkdownDescription: "The description of the entitled service plan.",
							Computed:            true,
						},
						"plan_unique_identifier": schema.StringAttribute{
							MarkdownDescription: "The unique identifier of the entitled service plan.",
							Computed:            true,
						},
						"quota_assigned": schema.Float64Attribute{
							MarkdownDescription: "The overall quota assigned.",
							Computed:            true,
						},
						"quota_remaining": schema.Float64Attribute{
							MarkdownDescription: "The quota, which is not used. Empty if the assignment is visible in the subaccount only (legacy subaccounts), as the remaining quota of the parent is unknown.",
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
					},
				},
				Computed: true,
			},
		},
	}
}

func (ds *subaccountEntitlementsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data subaccountEntitlementsDataSourceConfig

	diags := req.Config.Get(ctx, &data)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Determine the parent of the subaccount
	// In case of a directory with feature "ENTITLEMENTS" enabled we must hand over the ID in the "List" call
	subaccountData, _, err := ds.cli.Accounts.Subaccount.Get(ctx, data.SubaccountId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Resource Entitlements (Subaccount)", fmt.Sprintf("Failed to retrieve subaccount details: %s", err))
		return
	}

	parentId, isParentGlobalAccount, err := model.DetermineParentIdForEntitlement(ds.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for entitlements", fmt.Sprintf("%s", err))
		return
	}

	// For subaccounts the relevant information is in the assignments of the subaccount. The global account view can miss
	// assignment records of legacy subaccounts (issue #1814), therefore the assignments are completed with the ones from the
	// subaccount view, see btpcli.MergeSubaccountAssignments. The global account response is still needed for the plan descriptions.
	cliRes, assignments, _, err := ds.cli.Accounts.Entitlement.ListAssignmentsBySubaccount(ctx, data.SubaccountId.ValueString(), isParentGlobalAccount, parentId)
	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Resource Entitlements (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	values := map[string]entitledService{}

	for _, assignment := range assignments {
		entitledServiceFromList := determineServiceFromEntitledList(assignment.Service.Name, cliRes.EntitledServices)
		servicePlanDescription := determineServicePlanDescription(assignment.Plan.Name, assignment.Plan.DisplayName, entitledServiceFromList.ServicePlans)

		// Without an assignment record in the global account view the remaining quota of the parent is unknown: leave it empty.
		quotaRemaining := types.Float64Null()
		if !assignment.Synthetic {
			quotaRemaining = types.Float64Value(assignment.Assignment.ParentRemainingAmount)
		}

		values[fmt.Sprintf("%s:%s", assignment.Service.Name, assignment.Plan.Name)] = entitledService{
			ServiceName:        types.StringValue(assignment.Service.Name),
			ServiceDisplayName: types.StringValue(assignment.Service.DisplayName),
			PlanName:           types.StringValue(assignment.Plan.Name),
			PlanDisplayName:    types.StringValue(assignment.Plan.DisplayName),
			PlanDescription:    types.StringValue(servicePlanDescription),
			// The unique identifier and the category are empty if the catalog has several plans with the same name (ambiguous): leave them empty.
			PlanUniqueIdentifier: stringValueOrNull(assignment.Plan.UniqueIdentifier),
			QuotaAssigned:        types.Float64Value(assignment.Assignment.Amount),
			QuotaRemaining:       quotaRemaining,
			Category:             stringValueOrNull(assignment.Plan.Category),
		}
	}

	data.Id = data.SubaccountId
	data.Values, diags = types.MapValueFrom(ctx, types.ObjectType{AttrTypes: entitledServiceType()}, values)
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// stringValueOrNull maps an empty string to null, e.g. for values that are unknown for plans whose unique identifier is ambiguous in the catalog.
func stringValueOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}

	return types.StringValue(value)
}

func determineServicePlanDescription(servicePlanName string, servicePlanDisplayName string, servicePlans []cis_entitlements.ServicePlanResponseObject) (servicePlanDescription string) {

	servicePlanDescription = servicePlanDisplayName

	for _, servicePlan := range servicePlans {
		if servicePlan.Name == servicePlanName {
			servicePlanDescription = servicePlan.Description
			return
		}
	}

	return
}

func determineServiceFromEntitledList(serviceName string, serviceEntitlements []cis_entitlements.EntitledServicesResponseObject) (entitledService cis_entitlements.EntitledServicesResponseObject) {
	for _, service := range serviceEntitlements {
		if service.Name == serviceName {
			return service
		}
	}

	return
}
