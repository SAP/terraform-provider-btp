package datasources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/xsuaa_authz"
)

func NewGlobalaccountRoleCollectionDataSource() datasource.DataSource {
	return &globalaccountRoleCollectionDataSource{}
}

type globalaccountRoleCollectionRoleType struct {
	RoleTemplateName  types.String `tfsdk:"role_template_name"`
	RoleTemplateAppId types.String `tfsdk:"role_template_app_id"`
	Description       types.String `tfsdk:"description"`
	Name              types.String `tfsdk:"name"`
}

type globalaccountRoleCollectionAttributeMappingsType struct {
	/* OUTPUT */
	IdentityProvider types.String `tfsdk:"identity_provider"`
	Attribute        types.String `tfsdk:"attribute"`
	Operator         types.String `tfsdk:"operator"`
	Value            types.String `tfsdk:"value"`
}

type globalaccountRoleCollectionUserAssignmentType struct {
	/* OUTPUT */
	Id         types.String `tfsdk:"id"`
	ZoneId     types.String `tfsdk:"zone_id"`
	Username   types.String `tfsdk:"username"`
	Email      types.String `tfsdk:"email"`
	GivenName  types.String `tfsdk:"given_name"`
	FamilyName types.String `tfsdk:"family_name"`
	Origin     types.String `tfsdk:"origin"`
}

type globalaccountRoleCollectionDataSourceConfig struct {
	Id types.String `tfsdk:"id"`

	/* OUTPUT */
	Name                  types.String                                       `tfsdk:"name"`
	IsReadOnly            types.Bool                                         `tfsdk:"read_only"`
	Description           types.String                                       `tfsdk:"description"`
	Roles                 []globalaccountRoleCollectionRoleType              `tfsdk:"roles"`
	ShowAttributeMappings types.Bool                                         `tfsdk:"show_attribute_mappings"`
	AttributeMappings     []globalaccountRoleCollectionAttributeMappingsType `tfsdk:"attribute_mappings"`
	ShowUserAssignments   types.Bool                                         `tfsdk:"show_user_assignments"`
	UserAssignments       []globalaccountRoleCollectionUserAssignmentType    `tfsdk:"user_assignments"`
}

type globalaccountRoleCollectionDataSource struct {
	cli *btpcli.ClientFacade
}

func (ds *globalaccountRoleCollectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_globalaccount_role_collection", req.ProviderTypeName)
}

func (ds *globalaccountRoleCollectionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	ds.cli = req.ProviderData.(*btpcli.ClientFacade)
}

func (ds *globalaccountRoleCollectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Gets details about a specific global account role collection.

__Tip:__
You must be assigned to the admin or viewer role of the global account.`,
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the role collection.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"id": schema.StringAttribute{ // required by hashicorps terraform plugin testing framework
				DeprecationMessage:  "Use the `btp_globalaccount` datasource instead",
				MarkdownDescription: "The ID of the global account.",
				Computed:            true,
			},
			"read_only": schema.BoolAttribute{
				MarkdownDescription: "Shows whether the role collection is read-only.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the role collection.",
				Computed:            true,
			},
			"roles": schema.SetNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"role_template_name": schema.StringAttribute{
							MarkdownDescription: "The name of the referenced role template.",
							Computed:            true,
						},
						"role_template_app_id": schema.StringAttribute{
							MarkdownDescription: "The name of the referenced template app id",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description of the referenced role",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "The name of the referenced role.",
							Computed:            true,
						},
					},
				},
				Computed: true,
			},
			"show_attribute_mappings": schema.BoolAttribute{
				MarkdownDescription: "If set to true, the data source will also return which user attributes and user groups provided by an identity provider effectively grant this role collection.",
				Optional:            true,
			},
			"attribute_mappings": schema.SetNestedAttribute{
				MarkdownDescription: "List of user attributes and user groups from identity providers that effectively grant this role collection.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"identity_provider": schema.StringAttribute{
							MarkdownDescription: "The display name of the identity provider from which the attribute or group mapping originates.",
							Computed:            true,
						},
						"attribute": schema.StringAttribute{
							MarkdownDescription: "The user attribute or group name used in the mapping.",
							Computed:            true,
						},
						"operator": schema.StringAttribute{
							MarkdownDescription: "The operator applied in the attribute mapping. Only `equals` is currently supported.",
							Computed:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("EQUALS, equals"),
							},
						},
						"value": schema.StringAttribute{
							MarkdownDescription: "The value of the user attribute or group that grants the role collection.",
							Computed:            true,
						},
					},
				},
			},
			"show_user_assignments": schema.BoolAttribute{
				MarkdownDescription: "If set to true, the data source will also return all users (including those assigned via groups) who have been granted this role collection.",
				Optional:            true,
			},
			"user_assignments": schema.SetNestedAttribute{
				MarkdownDescription: "List of all users who have been granted this role collection, including those assigned via groups.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The unique ID of the user in the identity provider.",
							Computed:            true,
						},
						"zone_id": schema.StringAttribute{
							MarkdownDescription: "The zone ID of the identity provider the user belongs to.",
							Computed:            true,
						},
						"username": schema.StringAttribute{
							MarkdownDescription: "The username of the user.",
							Computed:            true,
						},
						"email": schema.StringAttribute{
							MarkdownDescription: "The email address of the user.",
							Computed:            true,
						},
						"given_name": schema.StringAttribute{
							MarkdownDescription: "The given name of the user.",
							Computed:            true,
						},
						"family_name": schema.StringAttribute{
							MarkdownDescription: "The family name of the user.",
							Computed:            true,
						},
						"origin": schema.StringAttribute{
							MarkdownDescription: "The identity provider origin of the user.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (ds *globalaccountRoleCollectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data globalaccountRoleCollectionDataSourceConfig
	var roleCollectionDetails, roleCollectionAttributeMappings xsuaa_authz.RoleCollection
	diags := req.Config.Get(ctx, &data)

	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	roleCollectionDetails, _, err := ds.cli.Security.RoleCollection.GetByGlobalAccount(ctx, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error Reading Resource Role Collection (Global Account)", fmt.Sprintf("%s", err))
		return
	}

	if data.ShowAttributeMappings.ValueBool() {
		roleCollectionAttributeMappings, _, err = ds.cli.Security.RoleCollection.GetByGlobalAccountWithAttributeMapings(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("API Error Reading Resource Role Collection (Global Account) Attribute Mappings", fmt.Sprintf("%s", err))
			return
		}
	}

	data.Id = types.StringValue(ds.cli.GetGlobalAccountSubdomain())
	data.Name = types.StringValue(roleCollectionDetails.Name)
	data.Description = types.StringValue(roleCollectionDetails.Description)
	data.IsReadOnly = types.BoolValue(roleCollectionDetails.IsReadOnly)

	data.Roles = []globalaccountRoleCollectionRoleType{}
	for _, ref := range roleCollectionDetails.RoleReferences {
		data.Roles = append(data.Roles, globalaccountRoleCollectionRoleType{
			RoleTemplateName:  types.StringValue(ref.RoleTemplateName),
			RoleTemplateAppId: types.StringValue(ref.RoleTemplateAppId),
			Description:       types.StringValue(ref.Description),
			Name:              types.StringValue(ref.Name),
		})
	}

	if data.ShowAttributeMappings.ValueBool() {
		// Attribute mappings
		for _, am := range roleCollectionAttributeMappings.SamlAttributeAssignment {
			data.AttributeMappings = append(data.AttributeMappings, globalaccountRoleCollectionAttributeMappingsType{
				IdentityProvider: types.StringValue(am.IdentityProvider),
				Attribute:        types.StringValue(am.AttributeName),
				Operator:         types.StringValue(am.ComparisonOperator),
				Value:            types.StringValue(am.AttributeValue),
			})
		}
	}

	if data.ShowUserAssignments.ValueBool() {
		userAssignments, _, err := ds.cli.Security.RoleCollection.GetUserAssignmentsByGlobalAccount(ctx, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("API Error Reading Role Collection User Assignments (Global Account)", fmt.Sprintf("%s", err))
			return
		}
		data.UserAssignments = []globalaccountRoleCollectionUserAssignmentType{}
		for _, u := range userAssignments {
			data.UserAssignments = append(data.UserAssignments, globalaccountRoleCollectionUserAssignmentType{
				Id:         types.StringValue(u.Id),
				ZoneId:     types.StringValue(u.ZoneId),
				Username:   types.StringValue(u.Username),
				Email:      types.StringValue(u.Email),
				GivenName:  types.StringValue(u.GivenName),
				FamilyName: types.StringValue(u.FamilyName),
				Origin:     types.StringValue(u.Origin),
			})
		}
	}

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}
