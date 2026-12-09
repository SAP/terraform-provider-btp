package datasources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/btp/provider/helpers"
	"github.com/SAP/terraform-provider-btp/btp/provider/model"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
)

func NewSubaccountDataSource() datasource.DataSource {
	return &subaccountDataSource{}
}

type subaccountDataSource struct {
	cli *btpcli.ClientFacade
}

func (ds *subaccountDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount", req.ProviderTypeName)
}

func (ds *subaccountDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	ds.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (ds *subaccountDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Gets details about a subaccount.

__Tip:__
You must be assigned to the admin or viewer role of the global account, directory, or subaccount.`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("region"), path.MatchRoot("subdomain")),
					stringvalidator.AtLeastOneOf(path.MatchRoot("id"), path.MatchRoot("subdomain")),
				},
			},
			"beta_enabled": schema.BoolAttribute{
				MarkdownDescription: "Shows whether the subaccount can use beta services and applications.",
				Computed:            true,
			},
			"created_by": schema.StringAttribute{
				MarkdownDescription: "The details of the user that created the subaccount.",
				Computed:            true,
			},
			"created_date": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was created in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the subaccount.",
				Computed:            true,
			},
			"labels": schema.MapAttribute{
				ElementType: types.SetType{
					ElemType: types.StringType,
				},
				MarkdownDescription: "Set of words or phrases assigned to the subaccount.",
				Computed:            true,
			},
			"last_modified": schema.StringAttribute{
				MarkdownDescription: "The date and time when the resource was last modified in [RFC3339](https://www.ietf.org/rfc/rfc3339.txt) format.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "A descriptive name of the subaccount for customer-facing UIs.",
				Computed:            true,
			},
			"parent_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount’s parent entity. If the subaccount is located directly in the global account (not in a directory), then this is the ID of the global account.",
				Computed:            true,
			},
			"parent_features": schema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "The features of parent entity of the subaccount.",
				Computed:            true,
			},
			"region": schema.StringAttribute{
				MarkdownDescription: "The region in which the subaccount was created.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("subdomain")),
				},
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "The current state of the subaccount. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("state", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`OK`", "The CRUD operation or series of operations completed successfully.") +
					helpers.GetFormattedValueAsTableRow("`STARTED`", "CRUD operation on the subaccount has started.") +
					helpers.GetFormattedValueAsTableRow("`CANCELED`", "The operation or processing was canceled by the operator.") +
					helpers.GetFormattedValueAsTableRow("`PROCESSING`", "A series of operations related to the subaccount are in progress.") +
					helpers.GetFormattedValueAsTableRow("`PROCESSING_FAILED`", "The processing operations failed.") +
					helpers.GetFormattedValueAsTableRow("`CREATING`", "Creating the subaccount is in progress.") +
					helpers.GetFormattedValueAsTableRow("`CREATION_FAILED`", "The creation operation failed, and the subaccount was not created or was created but cannot be used.") +
					helpers.GetFormattedValueAsTableRow("`UPDATING`", "Updating the subaccount is in progress.") +
					helpers.GetFormattedValueAsTableRow("`UPDATE_FAILED`", "The update operation failed, and the subaccount was not updated.") +
					helpers.GetFormattedValueAsTableRow("`UPDATE_DIRECTORY_TYPE_FAILED`", "The update of the directory type failed.") +
					helpers.GetFormattedValueAsTableRow("`UPDATE_ACCOUNT_TYPE_FAILED`", "The update of the account type failed.") +
					helpers.GetFormattedValueAsTableRow("`DELETING`", "Deleting the subaccount is in progress.") +
					helpers.GetFormattedValueAsTableRow("`DELETION_FAILED`", "The deletion of the subaccount failed, and the subaccount was not deleted.") +
					helpers.GetFormattedValueAsTableRow("`MOVING`", "Moving the subaccount is in progress.") +
					helpers.GetFormattedValueAsTableRow("`MOVE_FAILED`", "The moving of the subaccount failed.") +
					helpers.GetFormattedValueAsTableRow("`MOVING_TO_OTHER_GA`", "Moving the subaccount to another global account is in progress.") +
					helpers.GetFormattedValueAsTableRow("`MOVE_TO_OTHER_GA_FAILED`", "Moving the subaccount to another global account failed.") +
					helpers.GetFormattedValueAsTableRow("`PENDING_REVIEW`", "The processing operation has been stopped for reviewing and can be restarted by the operator.") +
					helpers.GetFormattedValueAsTableRow("`MIGRATING`", "Migrating the subaccount from Neo to Cloud Foundry.") +
					helpers.GetFormattedValueAsTableRow("`MIGRATED`", "The migration of the subaccount completed.") +
					helpers.GetFormattedValueAsTableRow("`MIGRATION_FAILED`", "The migration of the subaccount failed and the subaccount was not migrated.") +
					helpers.GetFormattedValueAsTableRow("`ROLLBACK_MIGRATION_PROCESSING`", "The migration of the subaccount was rolled back and the subaccount is not migrated.") +
					helpers.GetFormattedValueAsTableRow("`SUSPENSION_FAILED`", "The suspension operations failed."),
				Computed: true,
			},
			"subdomain": schema.StringAttribute{
				MarkdownDescription: "The subdomain that becomes part of the path used to access the authorization tenant of the subaccount. Must be unique within the defined region. Use only letters (a-z), digits (0-9), and hyphens (not at the start or end). Maximum length is 63 characters. Cannot be changed after the subaccount has been created.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("region")),
				},
			},
			"usage": schema.StringAttribute{
				MarkdownDescription: "Shows whether the subaccount is used for production purposes. This flag can help your cloud operator to take appropriate action when handling incidents that are related to mission-critical accounts in production systems. Do not apply for subaccounts that are used for nonproduction purposes, such as development, testing, and demos. Applying this setting this does not modify the subaccount. Possible values are: \n" +
					helpers.GetFormattedValueAsTableRow("value", "description") +
					helpers.GetFormattedValueAsTableRow("---", "---") +
					helpers.GetFormattedValueAsTableRow("`UNSET`", "Global account or subaccount admin has not set the production-relevancy flag (default value).") +
					helpers.GetFormattedValueAsTableRow("`NOT_USED_FOR_PRODUCTION`", "The subaccount is not used for production purposes.") +
					helpers.GetFormattedValueAsTableRow("`USED_FOR_PRODUCTION`", "The subaccount is used for production purposes."),
				Computed: true,
			},
			"contract_status": schema.StringAttribute{
				MarkdownDescription: "Shows the contract status of the subaccount.",
				Computed:            true,
			},
		},
	}
}

func (ds *subaccountDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data model.SubaccountDataSourceType

	diags := req.Config.Get(ctx, &data)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if len(data.ID.ValueString()) > 0 {
		data, _ = ds.getSubaccountById(ctx, data.ID.ValueString(), resp)
		diags = resp.State.Set(ctx, &data)
		resp.Diagnostics.Append(diags...)
		return
	}

	if !data.Subdomain.IsNull() && !data.Region.IsNull() {

		cachedData := data

		data, accountFound, _ := ds.getSubbacountByRegionSubdomain(ctx, data.Region.ValueString(), data.Subdomain.ValueString(), resp)

		if !accountFound {
			resp.Diagnostics.AddError("API Error Reading Resource Subaccount : Please provide correct value for subdomain and region", fmt.Sprintf("Subaccount not found with subdomain %q in region %q", cachedData.Subdomain.ValueString(), cachedData.Region.ValueString()))
			return
		}

		diags = resp.State.Set(ctx, &data)
		resp.Diagnostics.Append(diags...)
	}
}

func (ds *subaccountDataSource) getSubaccountById(ctx context.Context, subaccountId string, resp *datasource.ReadResponse) (model.SubaccountDataSourceType, diag.Diagnostics) {
	var data model.SubaccountDataSourceType
	var diags diag.Diagnostics

	cliRes, _, err := ds.cli.Accounts.Subaccount.Get(ctx, subaccountId)
	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Resource Subaccount", fmt.Sprintf("%s", err))
		return data, diags
	}

	data, diags = model.SubaccountDataSourceValueFrom(ctx, cliRes)
	resp.Diagnostics.Append(diags...)

	return data, diags
}

func (ds *subaccountDataSource) getSubbacountByRegionSubdomain(ctx context.Context, region string, subdomain string, resp *datasource.ReadResponse) (model.SubaccountDataSourceType, bool, diag.Diagnostics) {
	var data model.SubaccountDataSourceType
	var diags diag.Diagnostics
	var accountFound bool

	var labelsFilter string

	cliRes, _, err := ds.cli.Accounts.Subaccount.List(ctx, labelsFilter)

	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Resource Subaccounts", fmt.Sprintf("%s", err))
		return data, accountFound, diags
	}

	for _, subaccountRes := range cliRes.Value {

		if region == subaccountRes.Region && subdomain == subaccountRes.Subdomain {
			accountFound = true

			data, diags = ds.getSubaccountById(ctx, subaccountRes.Guid, resp)

			return data, accountFound, diags
		}
	}

	return data, accountFound, diags
}
