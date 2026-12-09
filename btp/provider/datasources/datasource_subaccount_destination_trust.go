package datasources

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/internal/btpcli"
)

func NewSubaccountDestinationTrustDataSource() datasource.DataSource {
	return &subaccountDestinationTrustDataSource{}
}

type subaccountDestinationTrustType struct {
	/* INPUT */
	SubaccountID types.String `tfsdk:"subaccount_id"`
	TrustType    types.String `tfsdk:"trust_type"`
	/* OUTPUT */
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	BaseURL             types.String `tfsdk:"base_url"`
	Expiration          types.String `tfsdk:"expiration"`
	Owner               types.Object `tfsdk:"owner"`
	GeneratedOn         types.String `tfsdk:"generated_on"`
	X509PublicKeyBase64 types.String `tfsdk:"x509_public_key_base64"`
}

func destinationTrustDatasourceOwnerObjectType() map[string]attr.Type {
	return map[string]attr.Type{
		"instance_id":   types.StringType,
		"subaccount_id": types.StringType,
	}
}

type subaccountDestinationTrustDataSource struct {
	cli *btpcli.ClientFacade
}

func (ds *subaccountDestinationTrustDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_subaccount_destination_trust", req.ProviderTypeName)
}

func (ds *subaccountDestinationTrustDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	ds.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (ds *subaccountDestinationTrustDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Gets details about a specific subaccount destination trust.

__Tip:__
You must have the appropriate connectivity and destination permissions, such as:
- Subaccount Administrator  
- Destination Administrator  
- Destination Viewer  
- Connectivity and Destination Administrator`,
		Attributes: map[string]schema.Attribute{
			"subaccount_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the subaccount.",
				Required:            true,
			},
			"id": schema.StringAttribute{ // required by hashicorps terraform plugin testing framework
				DeprecationMessage:  "Use the `subaccount_id` attribute instead",
				MarkdownDescription: "The ID of the subaccount.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the destination trust.",
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "The base URL of the destination trust.",
				Computed:            true,
			},
			"trust_type": schema.StringAttribute{
				MarkdownDescription: "Shows whether the destination trust is active or passive. If not provided, defaults to ACTIVE.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("ACTIVE", "PASSIVE"),
				},
			},
			"expiration": schema.StringAttribute{
				MarkdownDescription: "The expiration timestamp of the destination trust.",
				Computed:            true,
			},
			"owner": schema.SingleNestedAttribute{
				MarkdownDescription: "The owner of the destination trust.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"instance_id": schema.StringAttribute{
						MarkdownDescription: "The instance ID of the owner.",
						Computed:            true,
					},
					"subaccount_id": schema.StringAttribute{
						MarkdownDescription: "The subaccount ID of the owner.",
						Computed:            true,
					},
				},
			},
			"generated_on": schema.StringAttribute{
				MarkdownDescription: "The generation timestamp of the destination trust.",
				Computed:            true,
			},
			"x509_public_key_base64": schema.StringAttribute{
				MarkdownDescription: "The base64 encoded public certificate, enabling the establishment of trust at the target system for SAML flows.",
				Computed:            true,
			},
		},
	}
}

func (ds *subaccountDestinationTrustDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data subaccountDestinationTrustType
	diags := req.Config.Get(ctx, &data)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	active := true // if not provided, default to active destination trust certificate
	if !data.TrustType.IsNull() && !data.TrustType.IsUnknown() {
		trustTypeValue := data.TrustType.ValueString()
		if trustTypeValue == "PASSIVE" {
			active = false
		}
	}

	destinationTrustDetails, _, err := ds.cli.Connectivity.DestinationTrust.GetBySubaccount(ctx, data.SubaccountID.ValueString(), active)
	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Destination Trust", fmt.Sprintf("%s", err))
		return
	}

	data.ID = data.SubaccountID
	data.Name = types.StringValue(destinationTrustDetails.Name)
	data.BaseURL = types.StringValue(destinationTrustDetails.BaseURL)
	data.GeneratedOn = types.StringValue(destinationTrustDetails.GeneratedOn)
	data.X509PublicKeyBase64 = types.StringValue(destinationTrustDetails.X509PublicKeyBase64)

	if destinationTrustDetails.Active {
		data.TrustType = types.StringValue("ACTIVE")
	} else {
		data.TrustType = types.StringValue("PASSIVE")
	}

	expTime := time.UnixMilli(destinationTrustDetails.Expiration).UTC().Format(time.RFC3339Nano)
	data.Expiration = types.StringValue(expTime)

	// Owner
	if destinationTrustDetails.Owner != nil {
		ownerAttrs := map[string]attr.Value{
			"instance_id":   types.StringValue(destinationTrustDetails.Owner.InstanceID),
			"subaccount_id": types.StringValue(destinationTrustDetails.Owner.SubaccountID),
		}
		ownerObj, diags := types.ObjectValue(destinationTrustDatasourceOwnerObjectType(), ownerAttrs)
		resp.Diagnostics.Append(diags...)
		data.Owner = ownerObj
	} else {
		ownerObj, diags := types.ObjectValue(destinationTrustDatasourceOwnerObjectType(), map[string]attr.Value{
			"instance_id":   types.StringNull(),
			"subaccount_id": types.StringNull(),
		})
		resp.Diagnostics.Append(diags...)
		data.Owner = ownerObj
	}

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}
