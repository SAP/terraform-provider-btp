package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis_entitlements"
	"github.com/SAP/terraform-provider-btp/internal/tfutils"
)

func NewSubaccountEntitlementResource() resource.Resource {
	return &subaccountEntitlementResource{}
}

type subaccountEntitlementResource struct {
	cli *btpcli.ClientFacade
}

func (rs *subaccountEntitlementResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount_entitlement", req.ProviderTypeName)
}

func (rs *subaccountEntitlementResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	rs.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (rs *subaccountEntitlementResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Assigns the entitlement plan of a service, multitenant application, or environment, to a subaccount. Note that some environments, such as Cloud Foundry, are available by default to all global accounts and their subaccounts, and therefore are not made available as entitlements.

__Tip:__
You must be assigned to the admin role of the global account. Additionally, for assignments that are visible in the subaccount only, you must be assigned to the admin or viewer role of the subaccount.

__Note:__
The assignment of a plan may be visible in the subaccount only and not in the global account. For such an assignment, ` + "`" + `state` + "`" + ` is ` + "`" + `OK` + "`" + `, and ` + "`" + `created_date` + "`" + ` and ` + "`" + `last_modified` + "`" + ` are not available and therefore empty.

__Further documentation:__
<https://help.sap.com/docs/btp/sap-business-technology-platform/entitlements-and-quotas>`,
		Attributes: map[string]schema.Attribute{
			"subaccount_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the entitled service plan.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"service_name": schema.StringAttribute{
				MarkdownDescription: "The name of the entitled service.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"plan_name": schema.StringAttribute{
				MarkdownDescription: "The name of the entitled service plan.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"plan_unique_identifier": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the service plan. The unique identifier for service plans is required only if you need to differentiate between identical plans that have different pricing.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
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
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"plan_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the entitled service plan.",
				Computed:            true,
			},
			"amount": schema.Int64Attribute{
				MarkdownDescription: "The quota assigned to the subaccount. Only applicable for plans with a numeric quota (category `SERVICE`, `QUOTA_BASED_APPLICATION`, `PLATFORM`, or `ENVIRONMENT`). Setting this attribute for plans that do not support numeric quota (category `ELASTIC_SERVICE`, `ELASTIC_LIMITED`, or `APPLICATION`) will result in an error.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 2000000000),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "The current state of the entitlement. Possible values are: \n " +
					helpers.GetFormattedValueAsTableRow("state", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`OK`", "The CRUD operation or series of operations completed successfully.") +
					helpers.GetFormattedValueAsTableRow("`STARTED`", "The processing operation started") +
					helpers.GetFormattedValueAsTableRow("`PROCESSING`", "The processing operation is in progress") +
					helpers.GetFormattedValueAsTableRow("`PROCESSING_FAILED`", "The processing operation failed"),
				Computed: true,
			},
			"last_modified": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was last modified in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},
			"created_date": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was created in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},
		},
		Version: 1,
	}
}

type SubaccountEntitlementResourceIdentityModel struct {
	SubaccountId types.String `tfsdk:"subaccount_id"`
	ServiceName  types.String `tfsdk:"service_name"`
	PlanName     types.String `tfsdk:"plan_name"`
}

func (rs *subaccountEntitlementResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"subaccount_id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
			"service_name": identityschema.StringAttribute{
				RequiredForImport: true,
			},
			"plan_name": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// subaccountViewFallbackAfterPolls is the number of polls after which Create/Update also looks into the subaccount view
// of the entitlements if the global account view does not show the assignment (issue #1814).
const subaccountViewFallbackAfterPolls = 3

func (rs *subaccountEntitlementResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state model.SubaccountEntitlementType

	diags := req.State.Get(ctx, &state)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Determine the parent of the subaccount
	// In case of a directory with feature "ENTITLEMENTS" enabled we must hand over the ID in the GetAssignedBySubaccount call
	subaccountData, _, err := rs.cli.Accounts.Subaccount.Get(ctx, state.SubaccountId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Resource Entitlement (Subaccount) Read", fmt.Sprintf("Failed to retrieve subaccount details: %s", err))
		return
	}

	parentId, isParentGlobalAccount, err := model.DetermineParentIdForEntitlement(rs.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for entitlements", fmt.Sprintf("%s", err))
		return
	}

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	readStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis_entitlements.StateStarted, cis_entitlements.StateProcessing},
		Target:  []string{cis_entitlements.StateOK, cis_entitlements.StateProcessingFailed},
		Refresh: func() (any, string, error) {

			entitlement, _, err := rs.cli.Accounts.Entitlement.GetAssignedBySubaccount(ctx, state.SubaccountId.ValueString(), state.ServiceName.ValueString(), state.PlanName.ValueString(), state.PlanUniqueIdentifier.ValueString(), isParentGlobalAccount, parentId, true)

			if tfutils.IsRetriableErrorForEntitlement(err) {
				return nil, cis_entitlements.StateProcessing, nil
			}

			if err != nil {
				return nil, "", err
			}

			if entitlement == nil {
				return nil, cis_entitlements.StateProcessing, nil
			}

			return *entitlement, entitlement.Assignment.EntityState, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      10 * time.Second,
		MinTimeout: 10 * time.Second,
	}

	entitlement, err := readStateConf.WaitForStateContext(ctx)

	if err != nil {
		if notFoundErr(err) {
			// Treat "Not Found" as a signal to recreate resource see https://developer.hashicorp.com/terraform/plugin/framework/resources/read#recommendations
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(("API Error Resource Entitlement (Subaccount) Read"), fmt.Sprintf("%s", err))
		return
	}

	if entitlement == nil {
		// Treat "Not Found" as a signal to recreate resource see https://developer.hashicorp.com/terraform/plugin/framework/resources/read#recommendations
		resp.State.RemoveResource(ctx)
		return
	}

	updatedState, diags := model.SubaccountEntitlementValueFrom(ctx, entitlement.(btpcli.UnfoldedAssignment))
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &updatedState)
	resp.Diagnostics.Append(diags...)

	var identity SubaccountEntitlementResourceIdentityModel

	diags = req.Identity.Get(ctx, &identity)
	if diags.HasError() {
		identity = SubaccountEntitlementResourceIdentityModel{
			SubaccountId: types.StringValue(state.SubaccountId.ValueString()),
			ServiceName:  types.StringValue(updatedState.ServiceName.ValueString()),
			PlanName:     types.StringValue(updatedState.PlanName.ValueString()),
		}

		diags = resp.Identity.Set(ctx, identity)
		resp.Diagnostics.Append(diags...)
	}
}

func (rs *subaccountEntitlementResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	rs.createOrUpdate(ctx, req.Plan, &resp.Diagnostics, &resp.State, &resp.Identity, "Creating")
}

func (rs *subaccountEntitlementResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	rs.createOrUpdate(ctx, req.Plan, &resp.Diagnostics, &resp.State, &resp.Identity, "Updating")
}

func (rs *subaccountEntitlementResource) createOrUpdate(ctx context.Context, requestPlan tfsdk.Plan, responseDiagnostics *diag.Diagnostics, responseState *tfsdk.State, responseIdentity **tfsdk.ResourceIdentity, action string) {
	var plan model.SubaccountEntitlementType
	diags := requestPlan.Get(ctx, &plan)
	responseDiagnostics.Append(diags...)
	if responseDiagnostics.HasError() {
		return
	}

	// Determine the parent of the subaccount
	subaccountData, _, err := rs.cli.Accounts.Subaccount.Get(ctx, plan.SubaccountId.ValueString())
	if err != nil {
		responseDiagnostics.AddError(fmt.Sprintf("API Error %s Resource Entitlement (Subaccount)", action), fmt.Sprintf("Failed to retrieve subaccount details: %s", err))
		return
	}

	//Determine if the parent is a directory and if it has authorization enabled
	parentId, isParentGlobalAccount, err := model.DetermineParentIdForAuthorization(rs.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		responseDiagnostics.AddError("API Error determining parent features for authorization", fmt.Sprintf("%s", err))
		return
	}

	var directoryId string
	if !isParentGlobalAccount {
		directoryId = parentId
	}

	// Pre-flight: if amount is set but category is unknown (create path), look up the plan
	// category before making any assignment call. On update the category is already known
	// from state, so we check it directly. This prevents sending amount to a non-quota plan
	// and waiting 10 minutes for a timeout instead of a clear error.
	if !plan.Amount.IsNull() && plan.Amount.ValueInt64() > 0 {
		category := plan.Category.ValueString()
		if category == "" {
			// create path: category not yet known, fetch it
			entitlement, _, lookupErr := rs.cli.Accounts.Entitlement.GetEntitledBySubaccount(
				ctx,
				plan.SubaccountId.ValueString(),
				plan.ServiceName.ValueString(),
				plan.PlanName.ValueString(),
				plan.PlanUniqueIdentifier.ValueString(),
			)
			if lookupErr == nil && entitlement != nil {
				category = entitlement.Plan.Category
			}
		}
		if category != "" && !model.IsTransferAmountRequired(category) {
			responseDiagnostics.AddError(
				fmt.Sprintf("API Error %s Resource Entitlement (Subaccount)", action),
				fmt.Sprintf("The 'amount' attribute is not supported for service '%s' plan '%s' (category: %s). Remove the 'amount' attribute from your configuration.",
					plan.ServiceName.ValueString(), plan.PlanName.ValueString(), category),
			)
			return
		}
	}

	if !hasPlanQuota(plan) {
		_, err = rs.cli.Accounts.Entitlement.EnableInSubaccount(ctx, directoryId, plan.SubaccountId.ValueString(), plan.ServiceName.ValueString(), plan.PlanName.ValueString(), plan.PlanUniqueIdentifier.ValueString())
	} else {
		_, err = rs.cli.Accounts.Entitlement.AssignToSubaccount(ctx, directoryId, plan.SubaccountId.ValueString(), plan.ServiceName.ValueString(), plan.PlanName.ValueString(), plan.PlanUniqueIdentifier.ValueString(), int(plan.Amount.ValueInt64()))
	}

	if err != nil {
		responseDiagnostics.AddError(fmt.Sprintf("API Error %s Resource Entitlement (Subaccount)", action), fmt.Sprintf("%s", err))
		return
	}

	// In case of a directory with feature "ENTITLEMENTS" enabled we must hand over the ID in the GetAssignedBySubaccount call
	parentId, isParentGlobalAccount, err = model.DetermineParentIdForEntitlement(rs.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		responseDiagnostics.AddError("API Error determining parent features for entitlements", fmt.Sprintf("%s", err))
		return
	}

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	//
	// Legacy subaccounts can lack the assignment record in the global account view (issue #1814), so the assignment would never show up
	// there. After the global account view stayed empty for a few polls the assignment is also searched in the subaccount view.
	// The grace period avoids that a normal subaccount is considered done based on the subaccount view alone, which has no state.
	emptyPolls := 0

	createStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis_entitlements.StateStarted, cis_entitlements.StateProcessing},
		Target:  []string{cis_entitlements.StateOK},
		Refresh: func() (any, string, error) {

			entitlement, _, err := rs.cli.Accounts.Entitlement.GetAssignedBySubaccount(ctx, plan.SubaccountId.ValueString(), plan.ServiceName.ValueString(), plan.PlanName.ValueString(), plan.PlanUniqueIdentifier.ValueString(), isParentGlobalAccount, parentId, emptyPolls >= subaccountViewFallbackAfterPolls)

			if tfutils.IsRetriableErrorForEntitlement(err) {
				return nil, cis_entitlements.StateProcessing, nil
			}

			if err != nil {
				return nil, "", err
			}

			if entitlement == nil {
				emptyPolls++
				return nil, cis_entitlements.StateProcessing, nil
			}

			// The subaccount view has no state: wait until it reflects the requested amount, otherwise the old amount would be stored
			if entitlement.Synthetic && !plan.Amount.IsNull() && model.IsTransferAmountRequired(entitlement.Plan.Category) && int64(entitlement.Assignment.Amount) != plan.Amount.ValueInt64() {
				return nil, cis_entitlements.StateProcessing, nil
			}

			// No error returned even if operation failed
			if entitlement.Assignment.EntityState == cis_entitlements.StateProcessingFailed {
				return *entitlement, entitlement.Assignment.EntityState, errors.New("undefined API error during entitlement processing")
			}

			return *entitlement, entitlement.Assignment.EntityState, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      10 * time.Second,
		MinTimeout: 10 * time.Second,
	}

	entitlement, err := createStateConf.WaitForStateContext(ctx)
	if err != nil {
		responseDiagnostics.AddError(fmt.Sprintf("API Error %s Resource Entitlement (Subaccount)", action), fmt.Sprintf("%s", err))
		return
	}

	// The amount field is always set, even if not specified. Distinguish between operations via category
	updatedState, diags := model.SubaccountEntitlementValueFrom(ctx, entitlement.(btpcli.UnfoldedAssignment))
	responseDiagnostics.Append(diags...)

	diags = responseState.Set(ctx, &updatedState)
	responseDiagnostics.Append(diags...)

	identity := SubaccountEntitlementResourceIdentityModel{
		SubaccountId: types.StringValue(plan.SubaccountId.ValueString()),
		ServiceName:  types.StringValue(updatedState.ServiceName.ValueString()),
		PlanName:     types.StringValue(updatedState.PlanName.ValueString()),
	}

	// Set Identity for OpenTofu compatibility also during Update
	// see https://github.com/SAP/terraform-provider-btp/issues/1383
	diags = (*responseIdentity).Set(ctx, identity)
	responseDiagnostics.Append(diags...)
}

func (rs *subaccountEntitlementResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state model.SubaccountEntitlementType
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Determine the parent of the subaccount
	subaccountData, _, err := rs.cli.Accounts.Subaccount.Get(ctx, state.SubaccountId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Deleting Resource Entitlement (Subaccount)", fmt.Sprintf("Failed to retrieve subaccount details: %s", err))
		return
	}

	//Determine if the parent is a directory and if it has authoization enabled
	parentId, isParentGlobalAccount, err := model.DetermineParentIdForAuthorization(rs.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for authorization", fmt.Sprintf("%s", err))
		return
	}

	var directoryId string

	if !isParentGlobalAccount {
		directoryId = parentId
	}

	if !hasPlanQuota(state) {
		_, err = rs.cli.Accounts.Entitlement.DisableInSubaccount(ctx, directoryId, state.SubaccountId.ValueString(), state.ServiceName.ValueString(), state.PlanName.ValueString(), state.PlanUniqueIdentifier.ValueString())
	} else {
		_, err = rs.cli.Accounts.Entitlement.AssignToSubaccount(ctx, directoryId, state.SubaccountId.ValueString(), state.ServiceName.ValueString(), state.PlanName.ValueString(), state.PlanUniqueIdentifier.ValueString(), 0)
	}

	if err != nil {
		resp.Diagnostics.AddError("API Error Deleting Resource Entitlement (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	// In case of a directory with feature "ENTITLEMENTS" enabled we must hand over the ID in the GetAssignedBySubaccount call
	parentId, isParentGlobalAccount, err = model.DetermineParentIdForEntitlement(rs.cli, ctx, subaccountData.ParentGUID, subaccountData.ClosestEntitlementManagedParentGUID)
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for entitlements", fmt.Sprintf("%s", err))
		return
	}

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	deleteStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis_entitlements.StateStarted, cis_entitlements.StateProcessing},
		Target:  []string{"DELETED"},
		Refresh: func() (any, string, error) {

			entitlement, _, err := rs.cli.Accounts.Entitlement.GetAssignedBySubaccount(ctx, state.SubaccountId.ValueString(), state.ServiceName.ValueString(), state.PlanName.ValueString(), state.PlanUniqueIdentifier.ValueString(), isParentGlobalAccount, parentId, true)

			if tfutils.IsRetriableErrorForEntitlement(err) {
				return nil, cis_entitlements.StateProcessing, nil
			}

			// Check the error before the nil check: a failed list call must not be reported as "DELETED"
			if err != nil {
				return entitlement, cis_entitlements.StateProcessingFailed, err
			}

			// The subaccount view is included in the lookup (issue #1814): the assignment is only gone if both views are empty
			if reflect.ValueOf(entitlement).IsNil() {
				return entitlement, "DELETED", nil
			}

			// No error returned even if operation failed
			if entitlement.Assignment.EntityState == cis_entitlements.StateProcessingFailed {
				return *entitlement, entitlement.Assignment.EntityState, errors.New(entitlement.Assignment.StateMessage)
			}

			return entitlement, cis_entitlements.StateProcessing, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      10 * time.Second,
		MinTimeout: 10 * time.Second,
	}

	_, err = deleteStateConf.WaitForStateContext(ctx)

	if err != nil {
		resp.Diagnostics.AddError("API Error Deleting Resource Entitlement (Subaccount)", fmt.Sprintf("%s", err))
		return
	}
}

func (rs *subaccountEntitlementResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "" {
		idParts := strings.Split(req.ID, ",")

		if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
			resp.Diagnostics.AddError(
				"Unexpected Import Identifier",
				fmt.Sprintf("Expected import identifier with format: subaccount,service_name,plan_name. Got: %q", req.ID),
			)
			return
		}

		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subaccount_id"), idParts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_name"), idParts[1])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("plan_name"), idParts[2])...)
		return
	}
	var identityData SubaccountEntitlementResourceIdentityModel
	resp.Diagnostics.Append(req.Identity.Get(ctx, &identityData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subaccount_id"), identityData.SubaccountId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_name"), identityData.ServiceName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("plan_name"), identityData.PlanName)...)
}

func hasPlanQuota(state model.SubaccountEntitlementType) bool {

	// Case 1: CREATE with a explicitly non-specified amount by caller
	if state.Amount.ValueInt64() == 0 {
		return false
	}

	// Case 2: Categories that allow enabling/disabling only
	planCategory := state.Category.ValueString()
	if planCategory == "ELASTIC_SERVICE" || planCategory == "ELASTIC_LIMITED" || planCategory == "APPLICATION" {
		return false
	}

	return true
}

func notFoundErr(err error) bool {
	if err.Error() != "" && strings.Contains(err.Error(), "couldn't find resource") {
		return true
	}
	return false
}

func (rs *subaccountEntitlementResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		// State upgrade implementation from 0 (prior state version) to 1 (Schema.Version)
		0: {
			PriorSchema: &schema.Schema{
				Attributes: map[string]schema.Attribute{
					"subaccount_id": schema.StringAttribute{
						Required: true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"id": schema.StringAttribute{
						Computed: true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"service_name": schema.StringAttribute{
						Required: true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"plan_name": schema.StringAttribute{
						Required: true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"plan_unique_identifier": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},

					"category": schema.StringAttribute{
						Computed: true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"plan_id": schema.StringAttribute{
						Computed: true,
					},
					"amount": schema.Int64Attribute{
						Optional: true,
						Computed: true,
						Validators: []validator.Int64{
							int64validator.Between(1, 2000000000),
						},
						PlanModifiers: []planmodifier.Int64{
							int64planmodifier.UseStateForUnknown(),
						},
					},
					"state": schema.StringAttribute{
						Computed: true,
					},
					"last_modified": schema.StringAttribute{
						Computed: true,
					},
					"created_date": schema.StringAttribute{
						Computed: true,
					},
				},
			},
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var priorStateData model.SubaccountEntitlementType

				resp.Diagnostics.Append(req.State.Get(ctx, &priorStateData)...)

				if resp.Diagnostics.HasError() {
					return
				}

				upgradedStateData := model.SubaccountEntitlementType{
					SubaccountId:         priorStateData.SubaccountId,
					Id:                   priorStateData.Id,
					ServiceName:          priorStateData.ServiceName,
					PlanName:             priorStateData.PlanName,
					Category:             priorStateData.Category,
					PlanId:               priorStateData.PlanId,
					PlanUniqueIdentifier: priorStateData.PlanUniqueIdentifier,
					State:                priorStateData.State,
					CreatedDate:          priorStateData.CreatedDate,
					LastModified:         priorStateData.LastModified,
				}

				if model.IsTransferAmountRequired(priorStateData.Category.ValueString()) {
					// Transfer Amount only if the entitlement has a numeric quota
					upgradedStateData.Amount = priorStateData.Amount
				} else {
					// Set value explicitly to null if not applicable to ensure that the value is not unkown.
					// See https://developer.hashicorp.com/terraform/plugin/framework/resources/state-upgrade#caveats
					upgradedStateData.Amount = types.Int64Null()
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, upgradedStateData)...)
			},
		},
	}
}
