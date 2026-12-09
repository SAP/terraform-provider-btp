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

func TestSubaccountListResource(t *testing.T) {
	t.Parallel()

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount")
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
					Config: testhelpers.HclProviderFor(user) + listSubaccountQueryConfig(
						"subaccount_list",
						"btp",
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount.subaccount_list", 17),

						querycheck.ExpectIdentity(
							"btp_subaccount.subaccount_list",
							map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
				{
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountQueryConfigWithFilter(
						"subaccount_list",
						"btp",
						"eu12",
					),
					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount.subaccount_list", 14),

						querycheck.ExpectIdentity(
							"btp_subaccount.subaccount_list",
							map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
				{
					// List Query with include_resource = true
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountQueryConfigWithIncludeResource(
						"subaccount_list",
						"btp",
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount.subaccount_list", 17),

						// Verify full resource data is populated
						querycheck.ExpectResourceKnownValues(
							"btp_subaccount.subaccount_list",
							queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringExact("4e981c0f-de50-4442-a26e-54798120f141"),
							}),
							[]querycheck.KnownValueCheck{
								{
									Path:       tfjsonpath.New("name"),
									KnownValue: knownvalue.StringExact("integration-test-acc-entitlements-stacked"),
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
									KnownValue: knownvalue.StringExact("integration-test-acc-entitlements-stacked-gddtpz5i"),
								},
								{
									Path:       tfjsonpath.New("region"),
									KnownValue: knownvalue.StringExact("eu12"),
								},
								{
									Path:       tfjsonpath.New("usage"),
									KnownValue: knownvalue.StringExact("NOT_USED_FOR_PRODUCTION"),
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

	t.Run("error path - bad request", func(t *testing.T) {
		t.Parallel()
		badRequestLablesFilter := "a"
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_bad_request")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_14_0),
			},
			Steps: []resource.TestStep{
				{
					Query:  true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountQueryConfigWithLableFilter("bad_request", "btp", badRequestLablesFilter),

					ExpectError: regexp.MustCompile(`API Error Reading Resource Subaccount.*Detail:Failed to list subaccounts:.*\[Error: .*/400\]`)},
			},
		})
	})

	t.Run("error path - configure", func(t *testing.T) {
		t.Parallel()
		r := btplistresources.NewSubaccountListResource().(list.ListResourceWithConfigure)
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

func listSubaccountQueryConfig(label, providerName string) string {
	return fmt.Sprintf(`
list "btp_subaccount" "%s" {
  provider = "%s"
}`, label, providerName)
}

func listSubaccountQueryConfigWithFilter(label, providerName, region string) string {
	return fmt.Sprintf(`
list "btp_subaccount" "%s" {
  provider = "%s"
  config {
   region = "%s"
  }
}`, label, providerName, region)
}

func listSubaccountQueryConfigWithLableFilter(label, providerName, labelsFilter string) string {
	return fmt.Sprintf(`
list "btp_subaccount" "%s" {
  provider = "%s"
  config {
   labels_filter = "%s"
  }
}`, label, providerName, labelsFilter)
}

func listSubaccountQueryConfigWithIncludeResource(label, providerName string) string {
	return fmt.Sprintf(`
list "btp_subaccount" "%s" {
  provider = "%s"
  include_resource = true
}`, label, providerName)
}
