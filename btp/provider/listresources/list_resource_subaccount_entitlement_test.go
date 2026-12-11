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

func TestSubaccountEntitlementListResource(t *testing.T) {
	t.Parallel()

	subaccountID := "77395f6a-a601-4c9e-8cd0-c1fcefc7f60f"

	t.Run("happy path - simple", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_entitlement")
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
					Config: testhelpers.HclProviderFor(user) + listSubaccountEntitlementQueryConfig(
						"entitlement_list",
						"btp",
						subaccountID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount_entitlement.entitlement_list", 33),

						querycheck.ExpectIdentity(
							"btp_subaccount_entitlement.entitlement_list",
							map[string]knownvalue.Check{
								"plan_name":     knownvalue.StringExact("default"),
								"service_name":  knownvalue.StringExact("auditlog-api"),
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
			},
		})
	})

	t.Run("happy path - with include_resource", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_entitlement_incl_resource")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_14_0),
			},
			Steps: []resource.TestStep{
				{
					// List Query with include_resource = true
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountEntitlementQueryConfigWithIncludeResource(
						"entitlement_list",
						"btp",
						subaccountID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount_entitlement.entitlement_list", 33),

						// Verify full resource data is populated
						querycheck.ExpectResourceKnownValues(
							"btp_subaccount_entitlement.entitlement_list",
							queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
								"plan_name":     knownvalue.StringExact("default"),
								"service_name":  knownvalue.StringExact("auditlog-api"),
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							}),
							[]querycheck.KnownValueCheck{
								{
									Path:       tfjsonpath.New("id"),
									KnownValue: knownvalue.StringExact("auditlog-api-default"),
								},
								{
									Path:       tfjsonpath.New("category"),
									KnownValue: knownvalue.StringExact("ELASTIC_SERVICE"),
								},
								{
									Path:       tfjsonpath.New("plan_id"),
									KnownValue: knownvalue.StringExact("auditlog-api-default"),
								},
								{
									Path:       tfjsonpath.New("plan_name"),
									KnownValue: knownvalue.StringExact("default"),
								},
								{
									Path:       tfjsonpath.New("plan_unique_identifier"),
									KnownValue: knownvalue.StringExact("auditlog-api-default"),
								},
								{
									Path:       tfjsonpath.New("service_name"),
									KnownValue: knownvalue.StringExact("auditlog-api"),
								},
								{
									Path:       tfjsonpath.New("subaccount_id"),
									KnownValue: knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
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
		r := btplistresources.NewSubaccountEntitlementListResource().(list.ListResourceWithConfigure)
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

func listSubaccountEntitlementQueryConfig(label, providerName, subaccountID string) string {
	return fmt.Sprintf(`
list "btp_subaccount_entitlement" "%s" {
  provider = "%s"
  config {
   subaccount_id = "%s"
  }
}`, label, providerName, subaccountID)
}

func listSubaccountEntitlementQueryConfigWithIncludeResource(label, providerName, subaccountID string) string {
	return fmt.Sprintf(`
list "btp_subaccount_entitlement" "%s" {
  provider = "%s"
  include_resource = true
   config {
   subaccount_id = "%s"
  }
}`, label, providerName, subaccountID)
}
