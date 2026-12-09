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

func TestResourceDirectoryEntitlement(t *testing.T) {
	t.Parallel()
	t.Run("happy path - no amount", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.no_amount")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementPlanUniqueIdentifierWithAmount("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "hana-cloud-hana"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_unique_identifier", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					ResourceName:      "btp_directory_entitlement.uut",
					ImportStateIdFunc: getDirectoryEntitlementImportStateId("btp_directory_entitlement.uut", "hana-cloud", "hana"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - import with resource identity", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.import_by_resource_identity")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_12_0),
			},
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementPlanUniqueIdentifierWithAmount("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "hana-cloud-hana"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_unique_identifier", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity("btp_directory_entitlement.uut", map[string]knownvalue.Check{
							"directory_id": knownvalue.NotNull(),
							"service_name": knownvalue.StringExact("hana-cloud"),
							"plan_name":    knownvalue.StringExact("hana"),
						}),
					},
				},
				{
					ResourceName:    "btp_directory_entitlement.uut",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})

	t.Run("happy path - no amount with distribution", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.no_amount_with_flags")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithFlagsAndPlanUniqueIdentifierByDirectory("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "false", "true", "0", "hana-cloud-hana"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_unique_identifier", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "true"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					ResourceName:      "btp_directory_entitlement.uut",
					ImportStateIdFunc: getDirectoryEntitlementImportStateId("btp_directory_entitlement.uut", "hana-cloud", "hana"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - with amount", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.amount_set")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "3"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "3"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					ResourceName:      "btp_directory_entitlement.uut",
					ImportStateIdFunc: getDirectoryEntitlementImportStateId("btp_directory_entitlement.uut", "data-privacy-integration-service", "standard"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - update", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.update")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "1"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "1"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "2"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "2"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
			},
		})
	})

	t.Run("happy path - update with flags", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.update_with_flags")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "2"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "2"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountAndFlagsByDirectory("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "2", "false", "true", "1"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "2"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "true"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "1"),
					),
				},
				{
					// Check that use state for unknown attributes does not cause side effects
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "1"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "1"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "true"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "1"),
					),
				},
			},
		})
	})

	t.Run("happy path - with PlanUniqueIdentifier", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.plan_unique_identifier")
		defer testhelpers.StopQuietly(rec)
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementPlanUniqueIdentifierWithAmount("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "hana-cloud-hana"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_unique_identifier", "hana-cloud-hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					ResourceName:      "btp_directory_entitlement.uut",
					ImportStateIdFunc: getDirectoryEntitlementImportStateId("btp_directory_entitlement.uut", "hana-cloud", "hana"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})
	t.Run("happy path - with PlanUniqueIdentifier with amount", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.plan_unique_identifier.amount_set")
		defer testhelpers.StopQuietly(rec)
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithPlanUniqueIdentifier("uut", "integration-test-dir-se-static", "data-privacy-integration-service", "standard", "data-privacy-integration-service-standard", "3"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.uut", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_name", "standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_id", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "data-privacy-integration-service"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "plan_unique_identifier", "data-privacy-integration-service-standard"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "amount", "3"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "distribute", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_assign", "false"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "auto_distribute_amount", "0"),
					),
				},
				{
					ResourceName:      "btp_directory_entitlement.uut",
					ImportStateIdFunc: getDirectoryEntitlementImportStateId("btp_directory_entitlement.uut", "data-privacy-integration-service", "standard"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - with PlanUniqueIdentifier for duplicate plan names (issue 1587)", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.plan_unique_identifier.duplicate_plans")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					// Regression test for issue #1587: two resources with the same
					// service_name+plan_name but different plan_unique_identifier.
					// Verifies that each resource resolves and deletes the correct plan variant.
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementDuplicatePlansByDirectory("integration-test-dir-se-static", "hana-cloud", "hana", "hana-cloud-hana", "hana-cloud-hana-sap_eu-de-1"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory_entitlement.hana_1", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.hana_1", "plan_name", "hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.hana_1", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.hana_1", "plan_unique_identifier", "hana-cloud-hana"),
						resource.TestMatchResourceAttr("btp_directory_entitlement.hana_2", "directory_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_directory_entitlement.hana_2", "plan_name", "hana"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.hana_2", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.hana_2", "plan_unique_identifier", "hana-cloud-hana-sap_eu-de-1"),
					),
				},
			},
		})
	})

	t.Run("error path - zero amount", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "00000000-0000-0000-0000-000000000000", "data-privacy-integration-service", "standard", "0"),
					ExpectError: regexp.MustCompile(`Attribute amount value must be between 1 and 2000000000, got: 0`),
				},
			},
		})
	})

	t.Run("error path - amount set on elastic service (create)", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.error_amount_on_elastic_service")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					// hana-cloud/hana is ELASTIC_SERVICE — amount is not supported.
					// plan_unique_identifier is required here because the environment has
					// duplicate plans for hana-cloud/hana; without it GetEntitledByDirectory
					// returns nil and the pre-flight check cannot determine the category.
					Config:      testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithPlanUniqueIdentifier("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "hana-cloud-hana", "1"),
					ExpectError: regexp.MustCompile(`The 'amount' attribute is not supported for service 'hana-cloud' plan 'hana'|setting a quota is not`),
				},
			},
		})
	})

	t.Run("error path - amount set on elastic service (update)", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_entitlement.error_amount_on_elastic_service_update")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					// Step 1: create without amount — succeeds, category = ELASTIC_SERVICE stored in state
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementPlanUniqueIdentifierWithAmount("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "hana-cloud-hana"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "service_name", "hana-cloud"),
						resource.TestCheckResourceAttr("btp_directory_entitlement.uut", "category", "ELASTIC_SERVICE"),
					),
				},
				{
					// Step 2: add amount=1 — category known from state as ELASTIC_SERVICE, should fail immediately
					Config:      testhelpers.HclProviderFor(user) + hclResourceDirectoryEntitlementWithAmountByDirectory("uut", "integration-test-dir-se-static", "hana-cloud", "hana", "1"),
					ExpectError: regexp.MustCompile(`The 'amount' attribute is not supported for service 'hana-cloud' plan 'hana'`),
				},
			},
		})
	})
}

func hclResourceDirectoryEntitlementWithAmountByDirectory(resourceName string, directoryName string, serviceName string, planName string, amount string) string {
	return fmt.Sprintf(`
	data "btp_directories" "all" {}
	resource "btp_directory_entitlement" "%s" {
        directory_id = [for dir in data.btp_directories.all.values : dir.id if dir.name == "%s"][0]
        service_name = "%s"
        plan_name    = "%s"
        amount       = %s
    }`, resourceName, directoryName, serviceName, planName, amount)
}

func hclResourceDirectoryEntitlementWithAmountAndFlagsByDirectory(resourceName string, directoryName string, serviceName string, planName string, amount string, distribute string, autoAssign string, autoDistributeAmount string) string {
	return fmt.Sprintf(`
	data "btp_directories" "all" {}
	resource "btp_directory_entitlement" "%s" {
        directory_id           = [for dir in data.btp_directories.all.values : dir.id if dir.name == "%s"][0]
        service_name           = "%s"
        plan_name              = "%s"
        amount                 = %s
		distribute             = "%s"
		auto_assign            = "%s"
		auto_distribute_amount = "%s"
    }`, resourceName, directoryName, serviceName, planName, amount, distribute, autoAssign, autoDistributeAmount)
}

func hclResourceDirectoryEntitlementPlanUniqueIdentifierWithAmount(resourceName, directoryName, serviceName, planName, planUniqueIdentifier string) string {
	return fmt.Sprintf(`
data "btp_directories" "all" {}

resource "btp_directory_entitlement" "%s" {
  directory_id            = [for d in data.btp_directories.all.values : d.id if d.name == "%s"][0]
  service_name            = "%s"
  plan_name               = "%s"
  plan_unique_identifier  = "%s"
}
`, resourceName, directoryName, serviceName, planName, planUniqueIdentifier)
}

func hclResourceDirectoryEntitlementWithPlanUniqueIdentifier(resourceName, directoryName, serviceName, planName, planUniqueIdentifier string, amount string) string {
	return fmt.Sprintf(`
data "btp_directories" "all" {}

resource "btp_directory_entitlement" "%s" {
  directory_id            = [for d in data.btp_directories.all.values : d.id if d.name == "%s"][0]
  service_name            = "%s"
  plan_name               = "%s"
  plan_unique_identifier  = "%s"
  amount                =  %s
}
`, resourceName, directoryName, serviceName, planName, planUniqueIdentifier, amount)
}

func hclResourceDirectoryEntitlementDuplicatePlansByDirectory(directoryName, serviceName, planName, planUniqueIdentifier1, planUniqueIdentifier2 string) string {
	return fmt.Sprintf(`
data "btp_directories" "all" {}
resource "btp_directory_entitlement" "hana_1" {
  directory_id           = [for d in data.btp_directories.all.values : d.id if d.name == "%s"][0]
  service_name           = "%s"
  plan_name              = "%s"
  plan_unique_identifier = "%s"
}
resource "btp_directory_entitlement" "hana_2" {
  directory_id           = [for d in data.btp_directories.all.values : d.id if d.name == "%s"][0]
  service_name           = "%s"
  plan_name              = "%s"
  plan_unique_identifier = "%s"
}
`, directoryName, serviceName, planName, planUniqueIdentifier1,
		directoryName, serviceName, planName, planUniqueIdentifier2)
}

func hclResourceDirectoryEntitlementWithFlagsAndPlanUniqueIdentifierByDirectory(resourceName string, directoryName string, serviceName string, planName string, distribute string, autoAssign string, autoDistributeAmount string, planUniqueIdentifier string) string {
	template := `
data "btp_directories" "all" {}
resource "btp_directory_entitlement" "%s" {
    directory_id = [for dir in data.btp_directories.all.values : dir.id if dir.name == "%s"][0]
    service_name           = "%s"
    plan_name              = "%s"
    plan_unique_identifier = "%s"
	distribute             = "%s"
	auto_assign            = "%s"
	auto_distribute_amount = "%s"
}`
	return fmt.Sprintf(template, resourceName, directoryName, serviceName, planName, planUniqueIdentifier, distribute, autoAssign, autoDistributeAmount)
}

func getDirectoryEntitlementImportStateId(resourceName string, serviceName string, planName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return fmt.Sprintf("%s,%s,%s", rs.Primary.Attributes["directory_id"], serviceName, planName), nil
	}
}
