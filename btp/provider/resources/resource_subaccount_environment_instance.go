package resources

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/provisioning"
	"github.com/SAP/terraform-provider-btp/internal/tfutils"
)

func NewSubaccountEnvironmentInstanceResource() resource.Resource {
	return &subaccountEnvironmentInstanceResource{}
}

type subaccountEnvironmentInstanceResource struct {
	cli *btpcli.ClientFacade
}

func (rs *subaccountEnvironmentInstanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount_environment_instance", req.ProviderTypeName)
}

func (rs *subaccountEnvironmentInstanceResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	rs.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (rs *subaccountEnvironmentInstanceResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Creates an environment instance, such as a Cloud Foundry org, in a subaccount.

__Tips:__
* You must be assigned to the admin role of the subaccount.
* Quota-based environments, such as Kyma, must first be assigned as entitlements to the subaccount.

__Further documentation:__
* Cloud Foundry: <https://help.sap.com/docs/btp/sap-business-technology-platform/org-management-using-sap-btp-command-line-interface-btp-cli>
* Kyma: <https://help.sap.com/docs/btp/sap-business-technology-platform/available-plans-in-kyma-environment>
* Concept: <https://help.sap.com/docs/btp/sap-business-technology-platform/environments>`,
		Attributes: map[string]schema.Attribute{
			"subaccount_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the environment instance.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_type": schema.StringAttribute{
				MarkdownDescription: "The type of the environment instance that is used.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"plan_name": schema.StringAttribute{
				MarkdownDescription: "The name of the service plan for the environment instance in the corresponding service broker's catalog.",
				Required:            true,
			},
			"service_name": schema.StringAttribute{
				MarkdownDescription: "The name of the service for the environment instance in the corresponding service broker's catalog.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"parameters": schema.StringAttribute{
				MarkdownDescription: "The configuration parameters for the environment instance.",
				Required:            true,
				CustomType:          jsontypes.NormalizedType{},
			},
			"landscape_label": schema.StringAttribute{
				MarkdownDescription: "The name of the landscape within the logged in region on which the environment instance is created.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create:            true,
				CreateDescription: "Timeout for creating the environment instance.",
				Update:            true,
				UpdateDescription: "Timeout for updating the environment instance.",
				Delete:            true,
				DeleteDescription: "Timeout for deleting the environment instance.",
			}),
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the environment instance.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"broker_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the associated environment broker.",
				Computed:            true,
			},
			"created_date": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was created in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},
			"custom_labels": schema.MapAttribute{
				ElementType: types.SetType{
					ElemType: types.StringType,
				},
				MarkdownDescription: "The set of words or phrases assigned to the environment instance.",
				Computed:            true,
			},
			"dashboard_url": schema.StringAttribute{
				MarkdownDescription: "The URL of the service dashboard, which is a web-based management user interface for the service instances.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the environment instance.",
				Computed:            true,
			},
			"labels": schema.StringAttribute{
				MarkdownDescription: "The Broker-specified key-value pairs that specify attributes of an environment instance.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_modified": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was last modified in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},
			"operation": schema.StringAttribute{
				MarkdownDescription: "An identifier that represents the last operation. This ID is returned by the environment brokers.",
				Computed:            true,
			},
			"plan_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the service plan for the environment instance in the corresponding service broker's catalog.",
				Computed:            true,
			},
			"platform_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the platform for the environment instance in the corresponding service broker's catalog.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"service_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the service for the environment instance in the corresponding service broker's catalog.",
				Computed:            true,
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "The current state of the environment instance. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("state", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`OK`", "The CRUD operation or series of operations completed successfully.") +
					helpers.GetFormattedValueAsTableRow("`CREATING`", "Creating of the environment instance is in progress.") +
					helpers.GetFormattedValueAsTableRow("`CREATION_FAILED`", "The creation of the environment instance failed, and the environment instance was not created or was created but cannot be used.") +
					helpers.GetFormattedValueAsTableRow("`UPDATING`", "Updating of the environment instance is in progress.") +
					helpers.GetFormattedValueAsTableRow("`UPDATE_FAILED`", "The update of the environment instance failed, and  the environment instance was not updated.") +
					helpers.GetFormattedValueAsTableRow("`DELETING`", "Deleting of the environment instance is in progress.") +
					helpers.GetFormattedValueAsTableRow("`DELETION_FAILED`", "The deletion of the environment instance failed, and the environment instance was not deleted."), Computed: true,
			},
			"tenant_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the tenant that owns the environment instance.",
				Computed:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The last provisioning operation on the environment instance. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("type", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`Provision`", "The environment instance is created.") +
					helpers.GetFormattedValueAsTableRow("`Update`", "The environment instance is changed.") +
					helpers.GetFormattedValueAsTableRow("`Deprovision`", "The environment instance is deleted."),
				Computed: true,
			},
		},
	}
}

type subaccountEnvironmentInstanceIdentityModel struct {
	SubaccountID types.String `tfsdk:"subaccount_id"`
	Id           types.String `tfsdk:"id"`
}

func (rs *subaccountEnvironmentInstanceResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"subaccount_id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

func (rs *subaccountEnvironmentInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state model.SubaccountEnvironmentInstanceType

	diags := req.State.Get(ctx, &state)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	timeoutsLocal := state.Timeouts

	cliRes, rawRes, err := rs.cli.Accounts.EnvironmentInstance.Get(ctx, state.SubaccountId.ValueString(), state.Id.ValueString())
	if err != nil {
		helpers.HandleReadErrors(ctx, rawRes, cliRes, resp, err, "Resource Environment Instance (Subaccount)")
		return
	}

	updatedState, diags := model.SubaccountEnvironmentInstanceValueFrom(ctx, cliRes)
	updatedState.Timeouts = timeoutsLocal

	if !state.Parameters.IsNull() {
		updatedState.Parameters = state.Parameters
	} else {
		//When importing a resource the state is empty.
		//The "parameter" string contains a status field that needs to be omitted as it is not a parameter that can be defined by the caller
		// This way we stay consistent between CREATE and IMPORT of environment instances via Terraform
		reStatus := regexp.MustCompile(`,"status":"(.*?)"`)
		updatedState.Parameters = jsontypes.NewNormalizedValue(reStatus.ReplaceAllString(updatedState.Parameters.ValueString(), ""))
	}

	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &updatedState)
	resp.Diagnostics.Append(diags...)

	var identity subaccountEnvironmentInstanceIdentityModel

	diags = req.Identity.Get(ctx, &identity)
	if diags.HasError() {
		identity = subaccountEnvironmentInstanceIdentityModel{
			SubaccountID: state.SubaccountId,
			Id:           updatedState.Id,
		}

		diags = resp.Identity.Set(ctx, identity)
		resp.Diagnostics.Append(diags...)
	}
}

func (rs *subaccountEnvironmentInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan model.SubaccountEnvironmentInstanceType
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	parameters := plan.Parameters.ValueString()

	cliRes, _, err := rs.cli.Accounts.EnvironmentInstance.Create(ctx, &btpcli.SubaccountEnvironmentInstanceCreateInput{
		SubaccountID:    plan.SubaccountId.ValueString(),
		DisplayName:     plan.Name.ValueString(),
		Service:         plan.ServiceName.ValueString(),
		Plan:            plan.PlanName.ValueString(),
		EnvironmentType: plan.EnvironmentType.ValueString(),
		Landscape:       plan.LandscapeLabel.ValueString(),
		Parameters:      parameters,
	})
	if err != nil {
		resp.Diagnostics.AddError("API Error Creating Resource Environment Instance (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	timeoutsLocal := plan.Timeouts
	plan, diags = model.SubaccountEnvironmentInstanceValueFrom(ctx, cliRes)
	plan.Parameters = jsontypes.NewNormalizedValue(parameters)
	resp.Diagnostics.Append(diags...)

	createTimeout, diags := timeoutsLocal.Create(ctx, tfutils.DefaultTimeout)
	resp.Diagnostics.Append(diags...)
	delay, minTimeout := tfutils.CalculateDelayAndMinTimeOut(createTimeout)

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	// Update due to change of API response: Even upon CREATE the status might change to "UPDATING" before it reaches the final "OK" state.
	// Therefore, the pending states now include both "CREATING" and "UPDATING" as well as the target states "OK", "CREATION_FAILED", and "UPDATE_FAILED".
	createStateConf := &tfutils.StateChangeConf{
		Pending: []string{provisioning.StateCreating, provisioning.StateUpdating},
		Target:  []string{provisioning.StateOK, provisioning.StateCreationFailed, provisioning.StateUpdateFailed},
		Refresh: func() (any, string, error) {
			subRes, _, err := rs.cli.Accounts.EnvironmentInstance.Get(ctx, plan.SubaccountId.ValueString(), cliRes.Id)

			if tfutils.IsRetriableErrorForEnvInstance(err) {
				return nil, provisioning.StateCreating, nil
			}

			if err != nil {
				return subRes, "", err
			}

			return subRes, subRes.State, nil
		},
		Timeout:    createTimeout,
		Delay:      delay,
		MinTimeout: minTimeout,
	}

	updatedRes, err := createStateConf.WaitForStateContext(ctx)
	if err != nil {
		resp.Diagnostics.AddError("API Error Creating Resource Environment Instance (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	// return an error if the environment instance is in a failed state to avoid inconsistent state in Terraform and to surface the error to the user
	if updatedRes.(provisioning.EnvironmentInstanceResponseObject).State == provisioning.StateCreationFailed || updatedRes.(provisioning.EnvironmentInstanceResponseObject).State == provisioning.StateUpdateFailed {
		resp.Diagnostics.AddError("API Error Creating Resource Environment Instance (Subaccount)", fmt.Sprintf("environment instance is in failed state: %s", updatedRes.(provisioning.EnvironmentInstanceResponseObject).State))
		return
	}

	plan, diags = model.SubaccountEnvironmentInstanceValueFrom(ctx, updatedRes.(provisioning.EnvironmentInstanceResponseObject))
	plan.Parameters = jsontypes.NewNormalizedValue(parameters)
	plan.Timeouts = timeoutsLocal
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	identity := subaccountEnvironmentInstanceIdentityModel{
		SubaccountID: plan.SubaccountId,
		Id:           plan.Id,
	}

	diags = resp.Identity.Set(ctx, identity)
	resp.Diagnostics.Append(diags...)
}

func (rs *subaccountEnvironmentInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan model.SubaccountEnvironmentInstanceType
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, _, err := rs.cli.Accounts.EnvironmentInstance.Update(ctx, &btpcli.SubaccountEnvironmentInstanceUpdateInput{
		EnvironmentID: plan.Id.ValueString(),
		Parameters:    plan.Parameters.ValueString(),
		Plan:          plan.PlanName.ValueString(),
		SubaccountID:  plan.SubaccountId.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("API Error Updating Resource Environment Instance (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	timeoutsLocal := plan.Timeouts
	updateTimeout, diags := timeoutsLocal.Update(ctx, tfutils.DefaultTimeout)
	resp.Diagnostics.Append(diags...)
	delay, minTimeout := tfutils.CalculateDelayAndMinTimeOut(updateTimeout)

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	updateStateConf := &tfutils.StateChangeConf{
		Pending: []string{provisioning.StateUpdating},
		Target:  []string{provisioning.StateOK, provisioning.StateUpdateFailed},
		Refresh: func() (any, string, error) {
			subRes, _, err := rs.cli.Accounts.EnvironmentInstance.Get(ctx, plan.SubaccountId.ValueString(), plan.Id.ValueString())

			if tfutils.IsRetriableErrorForEnvInstance(err) {
				return nil, provisioning.StateUpdating, nil
			}

			if err != nil {
				return subRes, "", err
			}

			return subRes, subRes.State, nil
		},
		Timeout:    updateTimeout,
		Delay:      delay,
		MinTimeout: minTimeout,
	}

	updatedRes, err := updateStateConf.WaitForStateContext(ctx)
	if err != nil {
		resp.Diagnostics.AddError("API Error Updating Resource Environment Instance (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	// return an error if the environment instance is in a failed state to avoid inconsistent state in Terraform and to surface the error to the user
	if updatedRes.(provisioning.EnvironmentInstanceResponseObject).State == provisioning.StateUpdateFailed {
		resp.Diagnostics.AddError("API Error Updating Resource Environment Instance (Subaccount)", fmt.Sprintf("environment instance is in failed state: %s", updatedRes.(provisioning.EnvironmentInstanceResponseObject).State))
		return
	}

	state, diags := model.SubaccountEnvironmentInstanceValueFrom(ctx, updatedRes.(provisioning.EnvironmentInstanceResponseObject))
	// TODO: this temporary workaround ignores the actual "parameters" value which is diverging from the planned state by an additional "status" attribute
	state.Parameters = plan.Parameters
	state.Timeouts = timeoutsLocal
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	// WORKAROUND for OpenTofu compatibility
	// see https://github.com/SAP/terraform-provider-btp/issues/1383
	identity := subaccountEnvironmentInstanceIdentityModel{
		SubaccountID: state.SubaccountId,
		Id:           state.Id,
	}

	diags = resp.Identity.Set(ctx, identity)
	resp.Diagnostics.Append(diags...)
	// END WORKAROUND

}

func (rs *subaccountEnvironmentInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state model.SubaccountEnvironmentInstanceType
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	cliRes, _, err := rs.cli.Accounts.EnvironmentInstance.Delete(ctx, state.SubaccountId.ValueString(), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Deleting Resource Environment Instance (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	deleteTimeout, diags := state.Timeouts.Delete(ctx, tfutils.DefaultTimeout)
	resp.Diagnostics.Append(diags...)
	delay, minTimeout := tfutils.CalculateDelayAndMinTimeOut(deleteTimeout)

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	deleteStateConf := &tfutils.StateChangeConf{
		Pending: []string{provisioning.StateDeleting},
		Target:  []string{"DELETED", provisioning.StateDeletionFailed},
		Refresh: func() (any, string, error) {
			subRes, comRes, err := rs.cli.Accounts.EnvironmentInstance.Get(ctx, state.SubaccountId.ValueString(), cliRes.Id)

			if comRes.StatusCode == http.StatusNotFound {
				return subRes, "DELETED", nil
			}

			if tfutils.IsRetriableErrorForEnvInstance(err) {
				return nil, provisioning.StateDeleting, nil
			}

			if err != nil {
				return subRes, subRes.State, err
			}

			return subRes, subRes.State, nil
		},
		Timeout:    deleteTimeout,
		Delay:      delay,
		MinTimeout: minTimeout,
	}

	updatedRes, err := deleteStateConf.WaitForStateContext(ctx)

	if err != nil {
		resp.Diagnostics.AddError("API Error Deleting Resource Environment Instance (Subaccount)", fmt.Sprintf("%s", err))
		return
	}

	// return an error if the environment instance is in a failed state to avoid inconsistent state in Terraform and to surface the error to the user
	if updatedRes.(provisioning.EnvironmentInstanceResponseObject).State == provisioning.StateDeletionFailed {
		resp.Diagnostics.AddError("API Error Deleting Resource Environment Instance (Subaccount)", fmt.Sprintf("environment instance is in failed state: %s", updatedRes.(provisioning.EnvironmentInstanceResponseObject).State))
		return
	}

}

func (rs *subaccountEnvironmentInstanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {

	if req.ID != "" {
		idParts := strings.Split(req.ID, ",")

		if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
			resp.Diagnostics.AddError(
				"Unexpected Import Identifier",
				fmt.Sprintf("Expected import identifier with format: subaccount_id,environment_instance_id. Got: %q", req.ID),
			)
			return
		}

		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subaccount_id"), idParts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idParts[1])...)
		return
	}

	var identity subaccountEnvironmentInstanceIdentityModel
	diags := resp.Identity.Get(ctx, &identity)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subaccount_id"), identity.SubaccountID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), identity.Id)...)
}
