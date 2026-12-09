package resources

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis"
	"github.com/SAP/terraform-provider-btp/internal/tfutils"
)

func NewDirectoryResource() resource.Resource {
	return &directoryResource{}
}

type directoryResource struct {
	cli *btpcli.ClientFacade
}

func (rs *directoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_directory", req.ProviderTypeName)
}

func (rs *directoryResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	rs.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (rs *directoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Directories allow you to organize and manage your subaccounts according to your technical and business needs. The use of directories is optional.

You can create up to five levels of directories in your account hierarchy. If you have directories, you can still create subaccounts directly under your global account.

__Tips:__
* You must be assigned to the global account admin role, or the directory admin if the directory is configured to manage its authorizations.
* A directory path in the account hierarchy can have only one directory that is enabled with the ` + "`ENTITLEMENTS`" + ` or ` + "`AUTHORIZATIONS`" + ` features. If such a directory exists, other directories in that path can only be enabled with the ` + "`DEFAULT`" + ` features.

__Further documentation:__
<https://help.sap.com/docs/btp/sap-business-technology-platform/account-model>`,
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The display name of the directory.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[^\/]{1,255}$`), "must not contain '/', not be empty and not exceed 255 characters"),
				},
			},
			"features": schema.SetAttribute{
				ElementType: types.StringType,
				MarkdownDescription: "The features that are enabled for the directory. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("value", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`DEFAULT (D)`", "All directories have the following basic feature enabled:"+
						"<br> 1. Group and filter subaccounts for reports and filters "+
						"<br> 2. Monitor usage and costs on a directory level (costs only available for contracts that use the consumption-based commercial model)"+
						"<br> 3. Set custom properties and tags to the directory for identification and reporting purposes.") +
					helpers.GetFormattedValueAsTableRow("`ENTITLEMENTS (E)`", "Allows the assignment of a quota for services and applications to the directory from the global account quota for distribution to the subaccounts under this directory.") +
					helpers.GetFormattedValueAsTableRow("`AUTHORIZATIONS (A)`", "Allows the assignment of users as administrators or viewers of this directory. You must apply this feature in combination with the `ENTITLEMENTS` feature."),
				Optional: true,
				Computed: true,
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.OneOf([]string{"DEFAULT", "ENTITLEMENTS", "AUTHORIZATIONS", "D", "E", "A"}...)),
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the directory.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(300),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"parent_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the directory's parent entity. Typically this is the global account.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subdomain": schema.StringAttribute{
				MarkdownDescription: "Applies only to directories that have the user authorization management feature enabled. The subdomain becomes part of the path used to access the authorization tenant of the directory. It has to be unique within the defined region.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile("^[a-z0-9](?:[a-z0-9|-]{0,61}[a-z0-9])?$"), "must only contain letters (a-z), digits (0-9), and hyphens (not at the start or end)"),
				},
			},
			"labels": schema.MapAttribute{
				ElementType: types.SetType{
					ElemType: types.StringType,
				},
				MarkdownDescription: "Contains information about the labels assigned to a specified global account. Labels are represented in a JSON array of key-value pairs; each key has up to 10 corresponding values.",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the directory.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_by": schema.StringAttribute{
				MarkdownDescription: "The details of the user that created the directory.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_date": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was created in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_modified": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was last modified in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},

			"state": schema.StringAttribute{
				MarkdownDescription: "The current state of the directory. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("value", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`OK`", "The CRUD operation or series of operations completed successfully.") +
					helpers.GetFormattedValueAsTableRow("`STARTED`", "CRUD operation on an entity has started.") +
					helpers.GetFormattedValueAsTableRow("`CREATING`", "Creating entity operation is in progress.") +
					helpers.GetFormattedValueAsTableRow("`UPDATING`", "Updating entity operation is in progress.") +
					helpers.GetFormattedValueAsTableRow("`MOVING`", "Moving entity operation is in progress.") +
					helpers.GetFormattedValueAsTableRow("`PROCESSING`", "A series of operations related to the entity is in progress.") +
					helpers.GetFormattedValueAsTableRow("`DELETING`", "Deleting entity operation is in progress.") +
					helpers.GetFormattedValueAsTableRow("`PENDING REVIEW`", "The processing operation has been stopped for reviewing and can be restarted by the operator.") +
					helpers.GetFormattedValueAsTableRow("`CANCELLED`", "The operation or processing was canceled by the operator.") +
					helpers.GetFormattedValueAsTableRow("`CREATION_FAILED`", "The creation operation failed, and the entity was not created or was created but cannot be used.") +
					helpers.GetFormattedValueAsTableRow("`UPDATE_FAILED`", "The update operation failed, and the entity was not updated.") +
					helpers.GetFormattedValueAsTableRow("`PROCESSING_FAILED`", "The processing operations failed.") +
					helpers.GetFormattedValueAsTableRow("`DELETION_FAILED`", "The delete operation failed, and the entity was not deleted.") +
					helpers.GetFormattedValueAsTableRow("`MOVE_FAILED`", "Entity could not be moved to a different location.") +
					helpers.GetFormattedValueAsTableRow("`MIGRATING`", "Migrating entity from Neo to Cloud Foundry."),
				Computed: true,
			},
		},
	}
}

type directoryResourceIdentityModel struct {
	DirectoryId types.String `tfsdk:"directory_id"`
}

func (rs *directoryResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"directory_id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

func (rs *directoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state model.DirectoryType

	diags := req.State.Get(ctx, &state)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var adminDirectoryId string
	parentId, isParentGlobalAccount, err := model.DetermineParentIdForAuthorization(rs.cli, ctx, state.ParentID.ValueString(), "")
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for authorization", fmt.Sprintf("%s", err))
		return
	}

	if !isParentGlobalAccount && parentId != "" {
		//if the parent is a managed directory, the directoryId must be set to make sure the right authorizations are validated
		adminDirectoryId = parentId
	}

	cliRes, rawRes, err := rs.cli.Accounts.Directory.Get(ctx, state.ID.ValueString(), adminDirectoryId)
	if err != nil {
		helpers.HandleReadErrors(ctx, rawRes, cliRes, resp, err, "Resource Directory")
		return
	}

	state, diags = model.DirectoryValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	var identity directoryResourceIdentityModel

	diags = req.Identity.Get(ctx, &identity)
	if diags.HasError() {
		identity = directoryResourceIdentityModel{
			DirectoryId: state.ID,
		}

		diags = resp.Identity.Set(ctx, identity)
		resp.Diagnostics.Append(diags...)
	}
}

func (rs *directoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	const createErrorHeader = "API Error Creating Resource Directory"

	var plan model.DirectoryType
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	args := btpcli.DirectoryCreateInput{
		DisplayName: plan.Name.ValueString(),
	}

	if !plan.Description.IsUnknown() {
		description := plan.Description.ValueString()
		args.Description = &description
	}

	var adminDirectoryId string
	if !plan.ParentID.IsUnknown() {
		parentID := plan.ParentID.ValueString()
		args.ParentID = &parentID
		//Check which parent ID needs to be used for authorization
		adminDirectoryId, isParentGlobalAccount, err := setAdminDirectoryId(rs.cli, ctx, parentID)
		if err != nil {
			resp.Diagnostics.AddError("API Error determining parent features for authorization", fmt.Sprintf("%s", err))
			return
		}

		if !isParentGlobalAccount && adminDirectoryId != "" {
			//if the parent is a managed directory, the directoryId must be set to make sure the right authorizations are validated
			args.AdminDirectoryId = adminDirectoryId
		}
	}

	if !plan.Subdomain.IsUnknown() {
		subdomain := plan.Subdomain.ValueString()
		args.Subdomain = &subdomain
	}

	var labels map[string][]string
	plan.Labels.ElementsAs(ctx, &labels, false)
	args.Labels = map[string][]string{}
	maps.Copy(args.Labels, labels)

	if !plan.Features.IsUnknown() {
		var features []string
		plan.Features.ElementsAs(ctx, &features, false)
		args.Features = sortDiretoryFeatures(features)
	}

	cliRes, _, err := rs.cli.Accounts.Directory.Create(ctx, &args)
	if err != nil {
		resp.Diagnostics.AddError(createErrorHeader, fmt.Sprintf("%s", err))
		return
	}

	plan, diags = model.DirectoryValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	createStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis.StateCreating, cis.StateStarted},
		Target:  []string{cis.StateOK, cis.StateCreationFailed, cis.StateCanceled},
		Refresh: func() (any, string, error) {
			subRes, _, err := rs.cli.Accounts.Directory.Get(ctx, cliRes.Guid, adminDirectoryId)

			if err != nil {
				return subRes, "", err
			}

			return subRes, subRes.EntityState, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      5 * time.Second,
		MinTimeout: 5 * time.Second,
	}

	updatedRes, err := createStateConf.WaitForStateContext(ctx)
	if err != nil {
		resp.Diagnostics.AddError(createErrorHeader, fmt.Sprintf("%s", err))
	}

	plan, diags = model.DirectoryValueFrom(ctx, updatedRes.(cis.DirectoryResponseObject))
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	identity := directoryResourceIdentityModel{
		DirectoryId: plan.ID,
	}

	diags = resp.Identity.Set(ctx, identity)
	resp.Diagnostics.Append(diags...)
}

func (rs *directoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	//This method makes two distinct calls: one to support features update using the BTP CLI "enable" command, and another for name, description and labels update.
	//The methods are only called if the corresponding change should be triggered
	var plan model.DirectoryType
	var state model.DirectoryType

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var planFeatures []string
	var stateFeatures []string

	plan.Features.ElementsAs(ctx, &planFeatures, false)
	state.Features.ElementsAs(ctx, &stateFeatures, false)

	//Check which parent ID needs to be used for authorization
	adminDirectoryId, _, err := setAdminDirectoryId(rs.cli, ctx, state.ParentID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for authorization", fmt.Sprintf("%s", err))
		return
	}

	if strings.Join(planFeatures, ",") != strings.Join(stateFeatures, ",") {
		//There is a diff in the features, so the features need to be updated
		rs.enableDirectory(ctx, plan, adminDirectoryId, resp)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var planLabels map[string][]string
	plan.Labels.ElementsAs(ctx, &planLabels, false)
	var stateLabels map[string][]string
	state.Labels.ElementsAs(ctx, &stateLabels, false)

	if (plan.Name.ValueString() != state.Name.ValueString()) || (plan.Description.ValueString() != state.Description.ValueString()) || !(reflect.DeepEqual(planLabels, stateLabels)) {
		//There is a diff in the directory attributes, so the directory attributes needs to be updated
		rs.updateDirectory(ctx, plan, adminDirectoryId, resp)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// WORKAROUND for OpenTofu compatibility
	// see https://github.com/SAP/terraform-provider-btp/issues/1383
	identity := directoryResourceIdentityModel{
		DirectoryId: state.ID,
	}

	diags = resp.Identity.Set(ctx, identity)
	resp.Diagnostics.Append(diags...)
	// END WORKAROUND
}

func (rs *directoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	const deleteErrorHeader = "API Error Deleting Resource Directory"

	var state model.DirectoryType
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	adminDirectoryId, _, err := setAdminDirectoryId(rs.cli, ctx, state.ParentID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error determining parent features for authorization", fmt.Sprintf("%s", err))
		return
	}

	cliRes, _, err := rs.cli.Accounts.Directory.Delete(ctx, state.ID.ValueString(), adminDirectoryId)
	if err != nil {
		resp.Diagnostics.AddError(deleteErrorHeader, fmt.Sprintf("%s", err))
		return
	}

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	deleteStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis.StateDeleting, cis.StateStarted},
		Target:  []string{cis.StateOK, cis.StateDeletionFailed, cis.StateCanceled, "DELETED"},
		Refresh: func() (any, string, error) {
			subRes, comRes, err := rs.cli.Accounts.Directory.Get(ctx, cliRes.Guid, adminDirectoryId)

			if comRes.StatusCode == http.StatusNotFound || comRes.StatusCode == http.StatusForbidden {
				return subRes, "DELETED", nil
			}

			if err != nil {
				return subRes, subRes.EntityState, err
			}

			return subRes, subRes.EntityState, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      5 * time.Second,
		MinTimeout: 5 * time.Second,
	}

	_, err = deleteStateConf.WaitForStateContext(ctx)

	if err != nil {
		resp.Diagnostics.AddError(deleteErrorHeader, fmt.Sprintf("%s", err))
		return
	}
}

func (rs *directoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "" {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}
	resource.ImportStatePassthroughWithIdentity(ctx, path.Root("id"), path.Root("directory_id"), req, resp)
}

func sortDiretoryFeatures(directoryFeatures []string) []string {

	//Directory Features must be handed to the CLI in a well defined order.
	//In case Terraform sorts the entries alphabetically or they are handed over in the wrong sequence, we make sure
	//that they are handed over correctly
	directoryFeaturesSorted := []string{}

	if slices.Contains(directoryFeatures, model.DirectoryFeatureDefault) {
		directoryFeaturesSorted = append(directoryFeaturesSorted, model.DirectoryFeatureDefault)
	}

	if slices.Contains(directoryFeatures, model.DirectoryFeatureEntitlements) {
		directoryFeaturesSorted = append(directoryFeaturesSorted, model.DirectoryFeatureEntitlements)
	}

	if slices.Contains(directoryFeatures, model.DirectoryFeatureAuthorizations) {
		directoryFeaturesSorted = append(directoryFeaturesSorted, model.DirectoryFeatureAuthorizations)
	}

	return directoryFeaturesSorted
}

func (rs *directoryResource) enableDirectory(ctx context.Context, plan model.DirectoryType, adminDirectoryId string, resp *resource.UpdateResponse) {
	// This function is responsible to update the features in case of an update

	const updateErrorHeader = "API Error Updating Resource Directory"
	enableArgs := btpcli.DirectoryEnableInput{
		DirectoryId: plan.ID.ValueString(),
	}

	if !plan.Subdomain.IsUnknown() {
		subdomain := plan.Subdomain.ValueString()
		enableArgs.Subdomain = &subdomain
	}
	if !plan.Features.IsUnknown() {
		var features []string
		plan.Features.ElementsAs(ctx, &features, false)
		enableArgs.Features = sortDiretoryFeatures(features)
	}

	cliRes, _, err := rs.cli.Accounts.Directory.Enable(ctx, &enableArgs)

	if err != nil {
		resp.Diagnostics.AddError(updateErrorHeader, fmt.Sprintf("%s", err))
		return
	}

	plan, diags := model.DirectoryValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	enableStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis.StateUpdating, cis.StateStarted, cis.StateDeleting, cis.StateCreating},
		Target:  []string{cis.StateOK, cis.StateUpdateFailed, cis.StateCanceled},
		Refresh: func() (any, string, error) {
			subRes, _, err := rs.cli.Accounts.Directory.Get(ctx, cliRes.Guid, adminDirectoryId)

			if err != nil {
				return subRes, "", err
			}

			return subRes, subRes.EntityState, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      5 * time.Second,
		MinTimeout: 5 * time.Second,
	}

	enabledRes, err := enableStateConf.WaitForStateContext(ctx)
	if err != nil {
		resp.Diagnostics.AddError(updateErrorHeader, fmt.Sprintf("%s", err))
	}

	plan, diags = model.DirectoryValueFrom(ctx, enabledRes.(cis.DirectoryResponseObject))
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (rs *directoryResource) updateDirectory(ctx context.Context, plan model.DirectoryType, adminDirectoryId string, resp *resource.UpdateResponse) {
	// This function is responsible to update the display name, description, and labels of directory resource
	const updateErrorHeader = "API Error Updating Resource Directory"

	args := btpcli.DirectoryUpdateInput{
		DirectoryId: plan.ID.ValueString(),
	}

	if adminDirectoryId != "" {
		args.AdminDirectoryId = adminDirectoryId
	}

	if !plan.Name.IsUnknown() {
		displayName := plan.Name.ValueString()
		args.DisplayName = &displayName
	}

	if !plan.Description.IsUnknown() {
		description := plan.Description.ValueString()
		args.Description = &description
	}

	var planLabels map[string][]string
	plan.Labels.ElementsAs(ctx, &planLabels, false)
	args.Labels = map[string][]string{}
	maps.Copy(args.Labels, planLabels)

	cliRes, _, err := rs.cli.Accounts.Directory.Update(ctx, &args)
	if err != nil {
		resp.Diagnostics.AddError(updateErrorHeader, fmt.Sprintf("%s", err))
		return
	}

	plan, diags := model.DirectoryValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	// The retryable HTTP client already handles transient network and HTTP errors.
	// However, the BTP API may still respond with "not ready" or "processing" errors after a successful request.
	// Keeping this check ensures Terraform continues polling until the resource reaches a stable state.
	updateStateConf := &tfutils.StateChangeConf{
		Pending: []string{cis.StateUpdating, cis.StateStarted},
		Target:  []string{cis.StateOK, cis.StateUpdateFailed, cis.StateCanceled},
		Refresh: func() (any, string, error) {
			subRes, _, err := rs.cli.Accounts.Directory.Get(ctx, cliRes.Guid, adminDirectoryId)

			if err != nil {
				return subRes, "", err
			}

			return subRes, subRes.EntityState, nil
		},
		Timeout:    10 * time.Minute,
		Delay:      5 * time.Second,
		MinTimeout: 5 * time.Second,
	}

	updatedRes, err := updateStateConf.WaitForStateContext(ctx)
	if err != nil {
		resp.Diagnostics.AddError(updateErrorHeader, fmt.Sprintf("%s", err))
	}

	plan, diags = model.DirectoryValueFrom(ctx, updatedRes.(cis.DirectoryResponseObject))
	resp.Diagnostics.Append(diags...)

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func setAdminDirectoryId(cli *btpcli.ClientFacade, ctx context.Context, parentIdToVerify string) (adminDirectoryId string, isParentGlobalaccount bool, err error) {

	parentId, isParentGlobalAccount, err := model.DetermineParentIdForAuthorization(cli, ctx, parentIdToVerify, "")
	if err != nil {
		return "", false, err
	}

	if !isParentGlobalAccount && parentId != "" {
		//if the parent is a managed directory, the directoryId must be set to make sure the right authorizations are validated
		adminDirectoryId = parentId
	}

	return adminDirectoryId, isParentGlobalAccount, nil
}
