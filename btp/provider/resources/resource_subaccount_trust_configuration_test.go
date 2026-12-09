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
)

func TestResourceSubaccountTrustConfiguration(t *testing.T) {
	var testIdp = testhelpers.Getenv("BTP_TEST_IDP", "btpterraform.accounts400.ondemand.com")

	t.Parallel()

	t.Run("happy path - complete configuration with update", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_trust_configuration.complete")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationCompleteBySubaccount("uut", "integration-test-trust-settings", testIdp, testIdp, "Custom IAS tenant for apps", "Description for "+testIdp, "custom link text", false, false, "inactive"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_trust_configuration.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "identity_provider", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "domain", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "name", "Custom IAS tenant for apps"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "description", "Description for "+testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "link_text", "custom link text"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "available_for_user_logon", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "auto_create_shadow_users", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "origin", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "id", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "type", "Application"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "protocol", "OpenID Connect"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "status", "inactive"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "read_only", "false"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationMinimalBySubaccount("uut", "integration-test-trust-settings", testIdp),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_trust_configuration.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "identity_provider", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "domain", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "name", "Custom IAS tenant for apps"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "description", "Description for "+testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "link_text", "custom link text"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "available_for_user_logon", "true"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "auto_create_shadow_users", "true"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "origin", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "id", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "type", "Application"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "protocol", "OpenID Connect"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "status", "active"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "read_only", "false"),
					),
				},
				{
					ResourceName:      "btp_subaccount_trust_configuration.uut",
					ImportStateIdFunc: getTrustConfigIdForImport("btp_subaccount_trust_configuration.uut"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})
	t.Run("happy path - Importing via identity ", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_trust_configuration_with_import_block")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationMinimalBySubaccount("uut", "integration-test-trust-settings", testIdp),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_trust_configuration.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "identity_provider", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "name", "Custom IAS tenant"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "description", "IAS tenant btpterraform.accounts400.ondemand.com (OpenID Connect)"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "link_text", "btpterraform.accounts400.ondemand.com"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "available_for_user_logon", "true"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "auto_create_shadow_users", "true"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "origin", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "id", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "type", "Application"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "protocol", "OpenID Connect"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "status", "active"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "read_only", "false"),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity(
							"btp_subaccount_trust_configuration.uut",
							map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								"origin":        knownvalue.StringExact("sap.custom"),
							},
						),
					},
				},
				{
					ResourceName:      "btp_subaccount_trust_configuration.uut",
					ImportStateIdFunc: getTrustConfigIdForImport("btp_subaccount_trust_configuration.uut"),
					ImportState:       true,
					ImportStateKind:   resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})
	t.Run("happy path - minimal configuration with update", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_trust_configuration.minimal")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationMinimalBySubaccount("uut", "integration-test-trust-settings", testIdp),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_trust_configuration.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "identity_provider", testIdp),
						resource.TestCheckNoResourceAttr("btp_subaccount_trust_configuration.uut", "domain"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "name", "Custom IAS tenant"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "description", "IAS tenant "+testIdp+" (OpenID Connect)"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "link_text", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "available_for_user_logon", "true"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "auto_create_shadow_users", "true"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "origin", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "id", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "type", "Application"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "protocol", "OpenID Connect"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "status", "active"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "read_only", "false"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationCompleteBySubaccount("uut", "integration-test-trust-settings", testIdp, testIdp, "Custom IAS tenant for apps", "Description for "+testIdp, "custom link text", false, false, "inactive"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_trust_configuration.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "identity_provider", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "domain", testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "name", "Custom IAS tenant for apps"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "description", "Description for "+testIdp),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "link_text", "custom link text"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "available_for_user_logon", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "auto_create_shadow_users", "false"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "origin", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "id", "sap.custom"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "type", "Application"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "protocol", "OpenID Connect"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "status", "inactive"),
						resource.TestCheckResourceAttr("btp_subaccount_trust_configuration.uut", "read_only", "false"),
					),
				},
				{
					ResourceName:      "btp_subaccount_trust_configuration.uut",
					ImportStateIdFunc: getTrustConfigIdForImport("btp_subaccount_trust_configuration.uut"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("error path - import failure", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_trust_configuration.import_error")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationMinimalBySubaccount("uut", "integration-test-trust-settings", testIdp),
				},
				{
					ResourceName:      "btp_subaccount_trust_configuration.uut",
					ImportStateIdFunc: getTrustConfigIdForImportNoTrustConfigId("btp_subaccount_trust_configuration.uut"),
					ImportState:       true,
					ImportStateVerify: true,
					ExpectError:       regexp.MustCompile(`Unexpected Import Identifier`),
				},
			},
		})
	})

	t.Run("error path - missing identity provider", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_trust_configuration.error_missing_identityprovider")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config:      testhelpers.HclProviderFor(user) + hclResourceSubaccountTrustConfigurationMinimalBySubaccountId("uut", "00000000-0000-0000-0000-000000000000", ""),
					ExpectError: regexp.MustCompile(`Empty Identity Provider`),
				},
			},
		})
	})
}

func hclResourceSubaccountTrustConfigurationCompleteBySubaccount(resourceName string, subaccountName string, identityProvider string, domain string, name string, description string, linkText string, availableForUserLogin bool, autoCreateShadowUsers bool, status string) string {
	template := `
data "btp_subaccounts" "all" {}
resource "btp_subaccount_trust_configuration" "%s" {
    subaccount_id            = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
    identity_provider        = "%s"
    domain                   = "%s"
    name                     = "%s"
    description              = "%s"
    link_text                = "%s"
    available_for_user_logon = %t
    auto_create_shadow_users = %t
    status                   = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountName, identityProvider, domain, name, description, linkText, availableForUserLogin, autoCreateShadowUsers, status)
}

func hclResourceSubaccountTrustConfigurationMinimalBySubaccountId(resourceName string, subaccountId string, identityProvider string) string {
	template := `
resource "btp_subaccount_trust_configuration" "%s" {
    subaccount_id 		= "%s"
    identity_provider  	= "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountId, identityProvider)
}

func hclResourceSubaccountTrustConfigurationMinimalBySubaccount(resourceName string, subaccountId string, identityProvider string) string {
	template := `
data "btp_subaccounts" "all" {}
resource "btp_subaccount_trust_configuration" "%s" {
    subaccount_id 		= [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
    identity_provider  	= "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountId, identityProvider)
}

func getTrustConfigIdForImport(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}

		return fmt.Sprintf("%s,%s", rs.Primary.Attributes["subaccount_id"], rs.Primary.ID), nil
	}
}

func getTrustConfigIdForImportNoTrustConfigId(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}

		return rs.Primary.Attributes["subaccount_id"], nil
	}
}
