package listresources_test

import (
	"context"
	"fmt"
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

func TestDirectoryListResource(t *testing.T) {
	t.Parallel()

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_directory")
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
					Config: testhelpers.HclProviderFor(user) + listDirectoryQueryConfig(
						"directory_list",
						"btp",
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_directory.directory_list", 7),

						querycheck.ExpectIdentity(
							"btp_directory.directory_list",
							map[string]knownvalue.Check{
								"directory_id": knownvalue.StringExact("14870944-4832-4e76-83f7-d2913661cf6d"),
							},
						),
					},
				},

				{
					// List Query with include_resource = true
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listDirectoryQueryConfigWithIncludeResource(
						"directory_list",
						"btp",
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_directory.directory_list", 7),

						// Verify full resource data is populated
						querycheck.ExpectResourceKnownValues(
							"btp_directory.directory_list",
							queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
								"directory_id": knownvalue.StringExact("14870944-4832-4e76-83f7-d2913661cf6d"),
							}),
							[]querycheck.KnownValueCheck{
								{
									Path:       tfjsonpath.New("name"),
									KnownValue: knownvalue.StringExact("integration-test-dir-se-static"),
								},
								{
									Path:       tfjsonpath.New("id"),
									KnownValue: knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								},
								{
									Path:       tfjsonpath.New("parent_id"),
									KnownValue: knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								},
								{
									Path:       tfjsonpath.New("subdomain"),
									KnownValue: knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								},
								{
									Path:       tfjsonpath.New("features"),
									KnownValue: knownvalue.NotNull(),
								},
								{
									Path:       tfjsonpath.New("labels"),
									KnownValue: knownvalue.NotNull(),
								},
								{
									Path:       tfjsonpath.New("description"),
									KnownValue: knownvalue.StringExact("Please don't modify. This is used for integration tests."),
								},
								{
									Path:       tfjsonpath.New("state"),
									KnownValue: knownvalue.StringExact("OK"),
								},
							},
						),
					},
				},
			},
		})
	})

	t.Run("error path - configure", func(t *testing.T) {
		t.Parallel()
		r := btplistresources.NewDirectoryListResource().(list.ListResourceWithConfigure)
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

func listDirectoryQueryConfig(label, providerName string) string {
	return fmt.Sprintf(`
list "btp_directory" "%s" {
  provider = "%s"
}`, label, providerName)
}

func listDirectoryQueryConfigWithIncludeResource(label, providerName string) string {
	return fmt.Sprintf(`
list "btp_directory" "%s" {
  provider = "%s"
  include_resource = true
}`, label, providerName)
}
