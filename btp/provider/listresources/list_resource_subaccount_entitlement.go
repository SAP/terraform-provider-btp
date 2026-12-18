package listresources

import (
	"context"
	"fmt"

	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ list.ListResourceWithConfigure = &subaccountEntitlementListResource{}

type subaccountEntitlementListResource struct {
	client *btpcli.ClientFacade
}

type subaccountEntitlementFilterType struct {
	SubaccountID types.String `tfsdk:"subaccount_id"`
}

func NewSubaccountEntitlementListResource() list.ListResource {
	return &subaccountEntitlementListResource{}
}

func (r *subaccountEntitlementListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subaccount_entitlement" // must match managed resource
}

func (r *subaccountEntitlementListResource) Configure(_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*btpcli.ClientFacade)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *btpcli.ClientFacade, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *subaccountEntitlementListResource) ListResourceConfigSchema(
	_ context.Context,
	req list.ListResourceSchemaRequest,
	resp *list.ListResourceSchemaResponse,
) {
	// This list resource takes the subaccount ID as input to filter entitlements.
	resp.Schema = schema.Schema{
		MarkdownDescription: "This list resource allows you to discover all entitlements available within a specific BTP subaccount. It requires the subaccount ID as input.\n\n" +
			"__Tip:__\nYou must be assigned to the admin or viewer role of the subaccount. Additionally you must be a Global Account Administrator or Viewer.\n\n" +
			"The assignment of a plan may be visible in the subaccount only and not in the global account. For such an assignment, the remaining quota of the parent is unknown, `state` is `OK`, and the dates are not available. ",
		Attributes: map[string]schema.Attribute{
			"subaccount_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
			},
		},
	}
}

// List streams subaccount entitlements from the API
func (r *subaccountEntitlementListResource) List(
	ctx context.Context,
	req list.ListRequest,
	stream *list.ListResultsStream,
) {

	var filter subaccountEntitlementFilterType

	if diags := req.Config.Get(ctx, &filter); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	// Determine the parent of the subaccount
	// In case of a directory with feature "ENTITLEMENTS" enabled we must hand over the ID in the "List" call
	subaccountData, _, err := r.client.Accounts.Subaccount.Get(ctx, filter.SubaccountID.ValueString())
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError(
			"API Error Reading Resource Entitlement (Subaccount)",
			fmt.Sprintf("Failed to retrieve subaccount details: %s", err),
		)
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	parentId, isParentGlobalAccount, err := model.DetermineParentIdForEntitlement(r.client, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError(
			"API Error Reading Resource Entitlement (Subaccount)",
			fmt.Sprintf("Failed to list subaccount entitlements: %s", err),
		)

		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	// The global account view can miss assignment records of legacy subaccounts (issue #1814), therefore the assignments
	// are completed with the ones from the subaccount view, see btpcli.MergeSubaccountAssignments.
	_, assignments, _, err := r.client.Accounts.Entitlement.ListAssignmentsBySubaccount(ctx, filter.SubaccountID.ValueString(), isParentGlobalAccount, parentId)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError(
			"API Error Reading Resource Entitlement (Subaccount)",
			fmt.Sprintf("Failed to list subaccount entitlements: %s", err),
		)

		stream.Results = list.ListResultsStreamDiagnostics(diags)

		return
	}

	stream.Results = func(push func(list.ListResult) bool) {

		// Only the assignments of the subaccount are relevant, the catalog ("EntitledServices") of the parent contains everything
		// that is entitled to it. Assignments taken from the subaccount view (see above) have no dates and no real state.
		for _, assignment := range assignments {
			result := req.NewListResult(ctx)

			result.Identity.SetAttribute(ctx, path.Root("subaccount_id"), filter.SubaccountID)
			result.Identity.SetAttribute(ctx, path.Root("service_name"), types.StringValue(assignment.Service.Name))
			result.Identity.SetAttribute(ctx, path.Root("plan_name"), types.StringValue(assignment.Plan.Name))

			if req.IncludeResource {
				resEnt, diags := model.SubaccountEntitlementValueFrom(ctx, assignment)
				result.Diagnostics.Append(diags...)

				// Set the resource information on the result
				result.Diagnostics.Append(result.Resource.Set(ctx, &resEnt)...)
			}

			if !push(result) {
				return
			}
		}
	}
}
