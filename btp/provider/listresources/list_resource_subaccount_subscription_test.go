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

func TestSubaccountSubscriptionListResource(t *testing.T) {
	t.Parallel()

	subaccountID := "59cd458e-e66e-4b60-b6d8-8f219379f9a5"

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_subscription")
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
					Config: testhelpers.HclProviderFor(user) + listSubaccountSubscriptionQueryConfig(
						"subscription_list",
						"btp",
						subaccountID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount_subscription.subscription_list", 2),

						querycheck.ExpectIdentity(
							"btp_subaccount_subscription.subscription_list",
							map[string]knownvalue.Check{
								"app_name":      knownvalue.StringExact("SAPLaunchpadSMS"),
								"subaccount_id": knownvalue.StringExact(subaccountID),
								"plan_name":     knownvalue.StringExact("free"),
							},
						),
					},
				},
				{
					// List Query with include_resource = true
					Query: true,
					Config: testhelpers.HclProviderFor(user) + listSubaccountSubscriptionQueryConfigWithIncludeResource(
						"subscription_list",
						"btp",
						subaccountID,
					),

					QueryResultChecks: []querycheck.QueryResultCheck{
						querycheck.ExpectLength("btp_subaccount_subscription.subscription_list", 2),

						// Verify full resource data is populated
						querycheck.ExpectResourceKnownValues(
							"btp_subaccount_subscription.subscription_list",
							queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
								"app_name":      knownvalue.StringExact("SAPLaunchpadSMS"),
								"subaccount_id": knownvalue.StringExact(subaccountID),
								"plan_name":     knownvalue.StringExact("free"),
							}),
							[]querycheck.KnownValueCheck{
								{
									Path:       tfjsonpath.New("app_id"),
									KnownValue: knownvalue.StringExact("ab2dc547-eb19-4689-adbb-1dfa5f9da6fd"),
								},
								{
									Path:       tfjsonpath.New("app_name"),
									KnownValue: knownvalue.StringExact("SAPLaunchpadSMS"),
								},
								{
									Path:       tfjsonpath.New("commercial_app_name"),
									KnownValue: knownvalue.StringExact("SAPLaunchpad"),
								},
								{
									Path:       tfjsonpath.New("category"),
									KnownValue: knownvalue.StringExact("SaaS Applications"),
								},
								{
									Path:       tfjsonpath.New("description"),
									KnownValue: knownvalue.NotNull(),
								},
								{
									Path:       tfjsonpath.New("state"),
									KnownValue: knownvalue.StringExact("SUBSCRIBED"),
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
		badRequestSubaccountID := ""
		rec, user := testhelpers.SetupVCR(t, "fixtures/list_resource_subaccount_subscription_bad_request")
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
					Config: testhelpers.HclProviderFor(user) + listSubaccountSubscriptionQueryConfig("bad_request", "btp", badRequestSubaccountID),

					ExpectError: regexp.MustCompile(`API Error Reading Resource Subscription \(SubAccount\).*Detail:Failed to list subscriptions: received response with unexpected status: 400`)},
			},
		})
	})

	t.Run("error path - configure", func(t *testing.T) {
		t.Parallel()
		r := btplistresources.NewSubaccountSubscriptionListResource().(list.ListResourceWithConfigure)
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

func listSubaccountSubscriptionQueryConfig(label, providerName, subaccountID string) string {
	return fmt.Sprintf(`
list "btp_subaccount_subscription" "%s" {
  provider = "%s"
  config {
   subaccount_id = "%s"
  }
}`, label, providerName, subaccountID)
}

func listSubaccountSubscriptionQueryConfigWithIncludeResource(label, providerName, subaccountID string) string {
	return fmt.Sprintf(`
list "btp_subaccount_subscription" "%s" {
  provider = "%s"
  include_resource = true
   config {
   subaccount_id = "%s"
  }
}`, label, providerName, subaccountID)
}
