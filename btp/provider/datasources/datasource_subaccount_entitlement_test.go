package datasources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataSourceSubaccountEntitlement(t *testing.T) {
	t.Parallel()

	t.Run("happy path - plan_unique_identifier found", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_entitlement")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountEntitlement("uut", "integration-test-acc-static", "alert-notification", "standard"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_entitlement.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_subaccount_entitlement.uut", "service_name", "alert-notification"),
						resource.TestCheckResourceAttr("data.btp_subaccount_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttrSet("data.btp_subaccount_entitlement.uut", "plan_unique_identifier"),
						resource.TestCheckResourceAttrSet("data.btp_subaccount_entitlement.uut", "plan_id"),
						resource.TestCheckResourceAttrSet("data.btp_subaccount_entitlement.uut", "quota_assigned"),
						resource.TestCheckResourceAttrSet("data.btp_subaccount_entitlement.uut", "quota_remaining"),
						resource.TestCheckResourceAttrSet("data.btp_subaccount_entitlement.uut", "category"),
					),
				},
			},
		})
	})

	t.Run("error path - subaccount_id is required", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_entitlement_required")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + `
						data "btp_subaccount_entitlement" "uut" {
						  service_name = "hana-cloud"
						  plan_name    = "hana"
						}
					`,
					ExpectError: regexp.MustCompile(`The argument \"subaccount_id\" is required`),
				},
			},
		})
	})

	t.Run("error path - plan not found", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_entitlement_invalid")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountEntitlement("uut", "integration-test-acc-static", "invalid-service", "invalid-plan"),
					ExpectError: regexp.MustCompile(
						`No plan found for service 'invalid-service' with plan_name = 'invalid-plan'`),
				},
			},
		})
	})
	t.Run("error path - invalid subaccount ID", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_entitlement.subacount_id_invalid")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config:      testhelpers.HclProviderFor(user) + hclDatasourceSubaccountEntitlementById("uut", "00000000-0000-0000-0000-000000000000", "invalid-service", "invalid-plan"),
					ExpectError: regexp.MustCompile(`Error: Failed to get subaccount`),
				},
			},
		})
	})
}

func hclDatasourceSubaccountEntitlement(resourceName, subaccountName, serviceName, planName string) string {
	return fmt.Sprintf(`
	data "btp_subaccounts" "all" {}

	data "btp_subaccount_entitlement" "%s" {
	  subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
	  service_name  = "%s"
	  plan_name     = "%s"
	}
	`, resourceName, subaccountName, serviceName, planName)
}

func hclDatasourceSubaccountEntitlementById(resourceName, subaccountId, serviceName, planName string) string {
	return fmt.Sprintf(`
	data "btp_subaccounts" "all" {}

	data "btp_subaccount_entitlement" "%s" {
	  subaccount_id = "%s"
	  service_name  = "%s"
	  plan_name     = "%s"
	}
	`, resourceName, subaccountId, serviceName, planName)
}
