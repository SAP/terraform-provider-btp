package resources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestResourceSubaccountSubscription(t *testing.T) {
	t.Run("happy path - simple subscription", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccount("uut", "integration-test-services-static", "auditlog-viewer", "free"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "auditlog-viewer"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_id", "auditlog-viewer!t49"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "state", "SUBSCRIBED"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "quota", "1"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "customer_developed", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "authentication_provider", "XSUAA"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
				},
				{
					ResourceName:      "btp_subaccount_subscription.uut",
					ImportStateIdFunc: getSubscriptionImportStateId("btp_subaccount_subscription.uut", "auditlog-viewer", "free"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - import by resource identity", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription.import_by_resource_identity")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_12_0),
			},
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccount("uut", "integration-test-services-static", "auditlog-viewer", "free"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "auditlog-viewer"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_id", "auditlog-viewer!t49"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "state", "SUBSCRIBED"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "quota", "1"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "customer_developed", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "authentication_provider", "XSUAA"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity("btp_subaccount_subscription.uut", map[string]knownvalue.Check{
							"subaccount_id": knownvalue.NotNull(),
							"app_name":      knownvalue.StringExact("auditlog-viewer"),
							"plan_name":     knownvalue.StringExact("free"),
						}),
					},
				},
				{
					ResourceName:    "btp_subaccount_subscription.uut",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})

	t.Run("happy path - simple subscription with timeouts", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription_with_timeouts")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "auditlog-viewer", "free", "25m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "auditlog-viewer"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_id", "auditlog-viewer!t49"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "state", "SUBSCRIBED"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "quota", "1"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "customer_developed", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "authentication_provider", "XSUAA"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.create", "25m"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.delete", "15m"),
					),
				},
				{
					ResourceName:      "btp_subaccount_subscription.uut",
					ImportStateIdFunc: getSubscriptionImportStateId("btp_subaccount_subscription.uut", "auditlog-viewer", "free"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - subscription with technical app name", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription_techapp_name")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccount("uut", "integration-test-services-static", "SAPLaunchpadSMS", "free"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "SAPLaunchpadSMS"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "app_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "state", "SUBSCRIBED"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "quota", "1"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "customer_developed", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "authentication_provider", "IAS"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
				},
				{
					ResourceName:      "btp_subaccount_subscription.uut",
					ImportStateIdFunc: getSubscriptionImportStateId("btp_subaccount_subscription.uut", "SAPLaunchpadSMS", "free"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - subscription with commercial app name", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription_commercialapp_name")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccount("uut", "integration-test-services-static", "SAPLaunchpadSMS", "free"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "SAPLaunchpadSMS"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "app_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "state", "SUBSCRIBED"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "quota", "1"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "customer_developed", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "authentication_provider", "IAS"),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
				},
				{
					ResourceName:      "btp_subaccount_subscription.uut",
					ImportStateIdFunc: getSubscriptionImportStateId("btp_subaccount_subscription.uut", "SAPLaunchpadSMS", "free"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - subscription without plan_name for mtx", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription.no_plan_mtx")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionNoPlan("uut", "mtx-app-demo", "incident-management-terraform-demo-canary_mtx-app-demo-a8jwid1l-app"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "incident-management-terraform-demo-canary_mtx-app-demo-a8jwid1l-app"),
						resource.TestCheckNoResourceAttr("btp_subaccount_subscription.uut", "plan_name"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "state", "SUBSCRIBED"),
					),
				},
				{
					ResourceName:      "btp_subaccount_subscription.uut",
					ImportStateIdFunc: getSubscriptionImportStateIdWoPlan("btp_subaccount_subscription.uut", "incident-management-terraform-demo-canary_mtx-app-demo-a8jwid1l-app"),
					ImportState:       true,
					ImportStateVerify: true,
				},
				{
					ResourceName:    "btp_subaccount_subscription.uut",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})

	t.Run("error path - subacount_id mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceSubaccountSubscriptionNoSubaccountId("uut", "auditlog-viewer", "free"),
					ExpectError: regexp.MustCompile(`The argument "subaccount_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - service name mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceSubaccountSubscriptionNoAppName("uut", "auditlog-viewer", "free"),
					ExpectError: regexp.MustCompile(`The argument "app_name" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - import failure", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription.import_error")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccount("uut", "integration-test-services-static", "auditlog-viewer", "free"),
				},
				{
					ResourceName:      "btp_subaccount_subscription.uut",
					ImportStateIdFunc: getSubscriptionImportStateIdNoAppNameNoPlanName("btp_subaccount_subscription.uut"),
					ImportState:       true,
					ImportStateVerify: true,
					ExpectError:       regexp.MustCompile(`Unexpected Import Identifier`),
				},
			},
		})
	})

	t.Run("happy path - update subscription", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription_update")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "SAPLaunchpadSMS", "free", "25m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "SAPLaunchpadSMS"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.create", "25m"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.delete", "15m"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "SAPLaunchpadSMS", "standard", "25m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "SAPLaunchpadSMS"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.create", "25m"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.delete", "15m"),
					),
				},
			},
		})
	})

	t.Run("happy path - update subscription timeouts only", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription_update_timeouts")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "SAPLaunchpadSMS", "free", "25m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "SAPLaunchpadSMS"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.create", "25m"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.delete", "15m"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "SAPLaunchpadSMS", "free", "35m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "SAPLaunchpadSMS"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.create", "35m"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "timeouts.delete", "15m"),
					),
				},
			},
		})
	})

	t.Run("error path - subscription plan update not supported", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_subscription_update_plan.update_error")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "auditlog-viewer", "free", "25m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_subscription.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "app_name", "auditlog-viewer"),
						resource.TestCheckResourceAttr("btp_subaccount_subscription.uut", "plan_name", "free"),
					),
				},
				{
					Config:      testhelpers.HclProviderFor(user) + hclResourceSubaccountSubscriptionBySubaccountWithTimeout("uut", "integration-test-services-static", "auditlog-viewer", "default", "25m"),
					ExpectError: regexp.MustCompile(`Plan name is not supposed to be updated for this resource`),
				},
			},
		})
	})

}

func hclResourceSubaccountSubscriptionBySubaccount(resourceName string, subaccountName string, appName string, planName string) string {
	return fmt.Sprintf(`
		data "btp_subaccounts" "all" {}
		resource "btp_subaccount_subscription" "%s"{
			subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
			app_name         = "%s"
			plan_name        = "%s"
		}`, resourceName, subaccountName, appName, planName)
}

func hclResourceSubaccountSubscriptionBySubaccountWithTimeout(resourceName string, subaccountName string, appName string, planName string, createTimeout string) string {
	return fmt.Sprintf(`
		data "btp_subaccounts" "all" {}
		resource "btp_subaccount_subscription" "%s"{
			subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
			app_name         = "%s"
			plan_name        = "%s"
			timeouts = {
				create = "%s"
				delete = "15m"
			  }
		}`, resourceName, subaccountName, appName, planName, createTimeout)
}

func hclResourceSubaccountSubscriptionNoSubaccountId(resourceName string, appName string, planName string) string {

	return fmt.Sprintf(`
		resource "btp_subaccount_subscription" "%s"{
		    app_name         = "%s"
			plan_name        = "%s"
		}`, resourceName, appName, planName)
}

func hclResourceSubaccountSubscriptionNoAppName(resourceName string, subaccountId string, planName string) string {

	return fmt.Sprintf(`
		resource "btp_subaccount_subscription" "%s"{
		    subaccount_id    = "%s"
			plan_name        = "%s"
		}`, resourceName, subaccountId, planName)
}

func hclResourceSubaccountSubscriptionNoPlan(resourceName string, subaccountId string, appName string) string {

	return fmt.Sprintf(`
	  data "btp_subaccounts" "all" {}
		resource "btp_subaccount_subscription" "%s"{
		    subaccount_id    = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
			app_name         = "%s"
		}`, resourceName, subaccountId, appName)
}

func getSubscriptionImportStateId(resourceName string, appName string, planName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return fmt.Sprintf("%s,%s,%s", rs.Primary.Attributes["subaccount_id"], appName, planName), nil
	}
}

func getSubscriptionImportStateIdWoPlan(resourceName string, appName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return fmt.Sprintf("%s,%s", rs.Primary.Attributes["subaccount_id"], appName), nil
	}
}

func getSubscriptionImportStateIdNoAppNameNoPlanName(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return rs.Primary.Attributes["subaccount_id"], nil
	}
}
