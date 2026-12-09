package listresources_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	btplistresources "github.com/SAP/terraform-provider-btp/btp/provider/listresources"
	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-framework/list"
	res "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestSubaccountRoleCollectionListResource(t *testing.T) {
	t.Parallel()

	subaccountID := "ba268910-81e6-4ac1-9016-cae7ed196889"

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_role_collection")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_14_0),
			},
			Steps: []resource.TestStep{
				{
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountRoleCollectionQueryConfig(
						"subaccount_role_collection_list",
						"btp",
						subaccountID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount_role_collection.subaccount_role_collection_list", 7),

						querycheck.ExpectIdentity(
							"btp_subaccount_role_collection.subaccount_role_collection_list",
							map[string]knownvalue.Check{
								"name":          knownvalue.StringExact("Subaccount Administrator"),
								"subaccount_id": knownvalue.StringExact("ba268910-81e6-4ac1-9016-cae7ed196889"),
							},
						),
					},
				},
				{
					// List Query with include_resource = true
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountRoleCollectionQueryConfigWithIncludeResource(
						"subaccount_role_collection_list",
						"btp",
						subaccountID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount_role_collection.subaccount_role_collection_list", 7),

						querycheck.ExpectResourceKnownValues(
							"btp_subaccount_role_collection.subaccount_role_collection_list",
							queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
								"name":          knownvalue.StringExact("Subaccount Administrator"),
								"subaccount_id": knownvalue.StringExact("ba268910-81e6-4ac1-9016-cae7ed196889"),
							}),
							[]querycheck.KnownValueCheck{
								{
									Path:       tfjsonpath.New("description"),
									KnownValue: knownvalue.StringExact("Administrative access to the subaccount"),
								},
								{
									Path:       tfjsonpath.New("name"),
									KnownValue: knownvalue.StringExact("Subaccount Administrator"),
								},
								{
									Path:       tfjsonpath.New("id"),
									KnownValue: knownvalue.StringRegexp(regexp.MustCompile(`.+,Subaccount Administrator`)),
								},
								{
									Path:       tfjsonpath.New("subaccount_id"),
									KnownValue: knownvalue.StringExact("ba268910-81e6-4ac1-9016-cae7ed196889"),
								},
								{
									Path:       tfjsonpath.New("roles"),
									KnownValue: knownvalue.ListSizeExact(9),
								},
							},
						),
					},
				},
			},
		})
	})

	t.Run("error path - Access forbidden", func(t *testing.T) {
		t.Parallel()
		notFoundSubaccountID := "00000000-0000-0000-0000-000000000000"

		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_role_collection_access_forbidden")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_14_0),
			},
			Steps: []resource.TestStep{
				{
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountRoleCollectionQueryConfig(
						"not_found_test",
						"btp",
						notFoundSubaccountID,
					),

					ExpectError: regexp.MustCompile(`Access forbidden due to insufficient authorization|403`),
				},
			},
		})
	})

	t.Run("error path - configure", func(t *testing.T) {
		t.Parallel()
		r := btplistresources.NewSubaccountRoleCollectionListResource().(list.ListResourceWithConfigure)
		resp := &res.ConfigureResponse{}
		req := res.ConfigureRequest{
			ProviderData: struct{}{}, // Wrong type
		}

		r.Configure(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Error("Expected error for invalid provider data type")
		}
	})
}

func listSubaccountRoleCollectionQueryConfig(label, providerName, subaccountID string) string {
	return fmt.Sprintf(`
list "btp_subaccount_role_collection" "%s" {
  provider = "%s"
  config {
    subaccount_id = "%s"
  }
}`, label, providerName, subaccountID)
}

func listSubaccountRoleCollectionQueryConfigWithIncludeResource(label, providerName, subaccountID string) string {
	return fmt.Sprintf(`
list "btp_subaccount_role_collection" "%s" {
  provider = "%s"
  include_resource = true
  config {
    subaccount_id = "%s"
  }
}`, label, providerName, subaccountID)
}
