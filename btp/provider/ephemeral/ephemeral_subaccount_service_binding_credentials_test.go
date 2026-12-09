package ephemeral_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestEphemeralSubaccountServiceBindingCredentials(t *testing.T) {
	t.Run("happy path - retrieve credentials via ephemeral resource", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/ephemeral_subaccount_service_binding_credentials")
		defer testhelpers.StopQuietly(rec)

		providerFactories := getProviders(rec.GetDefaultClient())
		providerFactories["echo"] = echoprovider.NewProviderServer()

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: providerFactories,
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_10_0),
			},
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclEphemeralSubaccountServiceBindingCredentials("uut", "integration-test-services-static", "tf-testacc-alertnotification-instance", "tfint-test-alert-eph-creds"),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(
							"echo.test",
							tfjsonpath.New("data").AtMapKey("subaccount_id"),
							knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
						),
						statecheck.ExpectKnownValue(
							"echo.test",
							tfjsonpath.New("data").AtMapKey("service_binding_id"),
							knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
						),
						statecheck.ExpectKnownValue(
							"echo.test",
							tfjsonpath.New("data").AtMapKey("credentials"),
							knownvalue.NotNull(),
						),
					},
				},
			},
		})
	})

	t.Run("error path - subaccount_id mandatory", func(t *testing.T) {
		t.Parallel()
		providerFactories := getProviders(nil)
		providerFactories["echo"] = echoprovider.NewProviderServer()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: providerFactories,
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_10_0),
			},
			Steps: []resource.TestStep{
				{
					Config:      hclEphemeralSubaccountServiceBindingCredentialsNoSubaccountId("test", "00000000-0000-0000-0000-000000000000"),
					ExpectError: regexp.MustCompile(`The argument "subaccount_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - service_binding_id mandatory", func(t *testing.T) {
		t.Parallel()
		providerFactories := getProviders(nil)
		providerFactories["echo"] = echoprovider.NewProviderServer()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: providerFactories,
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.SkipBelow(tfversion.Version1_10_0),
			},
			Steps: []resource.TestStep{
				{
					Config:      hclEphemeralSubaccountServiceBindingCredentialsNoServiceBindingId("test", "00000000-0000-0000-0000-000000000000"),
					ExpectError: regexp.MustCompile(`The argument "service_binding_id" is required, but no definition was found`),
				},
			},
		})
	})
}

// hclEphemeralSubaccountServiceBindingCredentials creates a wo_credentials binding and immediately
// opens the ephemeral resource against it. The echo provider pipes the ephemeral result into state
// so assertions can be made via statecheck.
func hclEphemeralSubaccountServiceBindingCredentials(resourceName, subaccountName, serviceInstanceName, bindingName string) string {
	return fmt.Sprintf(`
		data "btp_subaccounts" "all" {}
		data "btp_subaccount_service_instances" "all" {
			subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%[2]s"][0]
		}
		resource "btp_subaccount_service_binding_wo_credentials" "%[1]s" {
			subaccount_id       = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%[2]s"][0]
			service_instance_id = [for ssi in data.btp_subaccount_service_instances.all.values : ssi.id if ssi.name == "%[3]s"][0]
			name                = "%[4]s"
		}
		ephemeral "btp_subaccount_service_binding_credentials" "test" {
			subaccount_id      = btp_subaccount_service_binding_wo_credentials.%[1]s.subaccount_id
			service_binding_id = btp_subaccount_service_binding_wo_credentials.%[1]s.id
		}
		provider "echo" {
			data = ephemeral.btp_subaccount_service_binding_credentials.test
		}
		resource "echo" "test" {}
		`, resourceName, subaccountName, serviceInstanceName, bindingName)
}

func hclEphemeralSubaccountServiceBindingCredentialsNoSubaccountId(resourceName, serviceBindingId string) string {
	return fmt.Sprintf(`
		ephemeral "btp_subaccount_service_binding_credentials" "%s" {
			service_binding_id = "%s"
		}
		provider "echo" {
			data = ephemeral.btp_subaccount_service_binding_credentials.%[1]s
		}
		resource "echo" "test" {}
		`, resourceName, serviceBindingId)
}

func hclEphemeralSubaccountServiceBindingCredentialsNoServiceBindingId(resourceName, subaccountId string) string {
	return fmt.Sprintf(`
		ephemeral "btp_subaccount_service_binding_credentials" "%s" {
			subaccount_id = "%s"
		}
		provider "echo" {
			data = ephemeral.btp_subaccount_service_binding_credentials.%[1]s
		}
		resource "echo" "test" {}
		`, resourceName, subaccountId)
}
