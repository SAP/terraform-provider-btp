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

var _ list.ListResourceWithConfigure = &GlobalaccountResourceProviderListResource{}

type GlobalaccountResourceProviderListResource struct {
	client *btpcli.ClientFacade
}

func NewGlobalaccountResourceProviderListResource() list.ListResource {
	return &GlobalaccountResourceProviderListResource{}
}

func (r *GlobalaccountResourceProviderListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_globalaccount_resource_provider" // must match managed resource
}

func (r *GlobalaccountResourceProviderListResource) Configure(_ context.Context,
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

func (r *GlobalaccountResourceProviderListResource) ListResourceConfigSchema(
	_ context.Context,
	req list.ListResourceSchemaRequest,
	resp *list.ListResourceSchemaResponse,
) {
	// This list resource takes no input configurations (e.g. filters)
	// from the HCL, so the schema remains empty.
	resp.Schema = schema.Schema{
		MarkdownDescription: "This list resource allows you to discover all resource providers available within the configured BTP Global Account. It does not require any input configuration filters.",
	}
}

// List streams all global account resource providers from the API
func (r *GlobalaccountResourceProviderListResource) List(
	ctx context.Context,
	req list.ListRequest,
	stream *list.ListResultsStream,
) {

	cliRes, _, err := r.client.Accounts.ResourceProvider.List(ctx)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError(
			"API Error Reading Resource Provider (Global Account)",
			fmt.Sprintf("Failed to list resource providers: %s", err),
		)

		stream.Results = list.ListResultsStreamDiagnostics(diags)

		return
	}

	stream.Results = func(push func(list.ListResult) bool) {

		for _, value := range cliRes {

			result := req.NewListResult(ctx)

			result.Identity.SetAttribute(ctx, path.Root("technical_name"), types.StringValue(value.TechnicalName))
			result.Identity.SetAttribute(ctx, path.Root("provider_type"), types.StringValue(value.ResourceProvider))

			if req.IncludeResource {
				resourceProvider := model.GlobalaccountResourceProviderType{
					Provider:      types.StringValue(value.ResourceProvider),
					TechnicalName: types.StringValue(value.TechnicalName),
					Id:            types.StringValue(value.TechnicalName),
					DisplayName:   types.StringValue(value.DisplayName),
					Description:   types.StringValue(value.Description),
				}

				if value.AdditionalInfo == nil {
					resourceProvider.Configuration = types.StringNull()
				} else {
					resourceProvider.Configuration = types.StringValue(string(*value.AdditionalInfo))
				}

				// Set the resource information on the result
				result.Diagnostics.Append(result.Resource.Set(ctx, resourceProvider)...)
			}

			if !push(result) {
				return
			}
		}
	}
}
