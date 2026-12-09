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

func TestDirectoryRoleCollectionListResource(t *testing.T) {
	t.Parallel()

	directoryID := "79a7e7e7-fbf2-4b18-95b3-856fcc935b54"

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_directory_role_collection")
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
					Config: testhelpers.HclProviderFor(user) + listDirectoryRoleCollectionQueryConfig(
						"directory_role_collection_list",
						"btp",
						directoryID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_directory_role_collection.directory_role_collection_list", 2),

						querycheck.ExpectIdentity(
							"btp_directory_role_collection.directory_role_collection_list",
							map[string]knownvalue.Check{
								"name":         knownvalue.StringExact("Directory Viewer"),
								"directory_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
				{
					// List Query with include_resource = true
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listDirectoryRoleCollectionQueryConfigWithIncludeResource(
						"directory_role_collection_list",
						"btp",
						directoryID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_directory_role_collection.directory_role_collection_list", 2),

						// Verify full resource data is populated
						querycheck.ExpectResourceKnownValues(
							"btp_directory_role_collection.directory_role_collection_list",
							queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
								"name":         knownvalue.StringExact("Directory Viewer"),
								"directory_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							}),
							[]querycheck.KnownValueCheck{
								{
									Path:       tfjsonpath.New("description"),
									KnownValue: knownvalue.StringExact("Read-only access to the directory"),
								},
								{
									Path:       tfjsonpath.New("name"),
									KnownValue: knownvalue.StringExact("Directory Viewer"),
								},
								{
									Path:       tfjsonpath.New("id"),
									KnownValue: knownvalue.StringExact("79a7e7e7-fbf2-4b18-95b3-856fcc935b54,Directory Viewer"),
								},
								{
									Path:       tfjsonpath.New("directory_id"),
									KnownValue: knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								},
								{
									Path:       tfjsonpath.New("roles"),
									KnownValue: knownvalue.ListSizeExact(3),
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
		notFoundDirectoryID := "00000000-0000-0000-0000-000000000000"

		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_directory_role_collection_access_forbidden")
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
					Config: testhelpers.HclProviderFor(user) + listDirectoryRoleCollectionQueryConfig(
						"not_found_test",
						"btp",
						notFoundDirectoryID,
					),

					ExpectError: regexp.MustCompile(`Access forbidden due to insufficient authorization|403`),
				},
			},
		})
	})

	t.Run("error path - configure", func(t *testing.T) {
		t.Parallel()
		r := btplistresources.NewDirectoryRoleCollectionListResource().(list.ListResourceWithConfigure)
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

func listDirectoryRoleCollectionQueryConfig(label, providerName, directoryID string) string {
	return fmt.Sprintf(`
		list "btp_directory_role_collection" "%s" {
		provider = "%s"
		config {
		directory_id = "%s"
		}
		}`, label, providerName, directoryID)
}

func listDirectoryRoleCollectionQueryConfigWithIncludeResource(label, providerName, directoryID string) string {
	return fmt.Sprintf(`	
		list "btp_directory_role_collection" "%s" {
		provider = "%s"
		include_resource = true
		config {
		directory_id = "%s"
		}
		}`, label, providerName, directoryID)
}
