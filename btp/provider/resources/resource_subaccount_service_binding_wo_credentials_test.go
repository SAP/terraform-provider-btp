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

func TestResourceSubaccountServiceBindingWoCredentials(t *testing.T) {
	// Using the alert notification service as ID for the service instance
	t.Run("happy path - simple service_binding_wo_credentials", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_service_binding_wo_credentials")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountServiceBindingWoCredentialsByServiceInstanceBySubaccount("uut", "integration-test-services-static", "tf-testacc-alertnotification-instance", "tfint-test-alert-sb-wo-creds"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
				},
				{
					ResourceName:      "btp_subaccount_service_binding_wo_credentials.uut",
					ImportStateIdFunc: getServiceBindingWoCredentialsImportStateId("btp_subaccount_service_binding_wo_credentials.uut"),
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - simple service_binding_wo_credentials with import", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_service_binding_wo_credentials_with_import")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountServiceBindingWoCredentialsByServiceInstanceBySubaccount("uut", "integration-test-services-static", "tf-testacc-alertnotification-instance", "tfint-test-alert-sb-wo-creds-imp"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity(
							"btp_subaccount_service_binding_wo_credentials.uut",
							map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								"id":            knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
				{
					ResourceName:      "btp_subaccount_service_binding_wo_credentials.uut",
					ImportStateIdFunc: getServiceBindingWoCredentialsImportStateId("btp_subaccount_service_binding_wo_credentials.uut"),
					ImportState:       true,
					ImportStateKind:   resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})

	t.Run("happy path - simple service_binding_wo_credentials with labels", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_service_binding_wo_credentials.with_labels")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountServiceBindingWoCredentialsWithLabelsByServiceInstanceBySubaccount("uut", "integration-test-services-static", "tf-testacc-alertnotification-instance", "tfint-test-alert-sb-wo-creds-lbl"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_service_binding_wo_credentials.uut", "labels.foo.0", "bar"),
					),
				},
			},
		})
	})

	t.Run("error path - subaccount_id mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceSubaccountServiceBindingWoCredentialsNoSubaccountId("uut", "00000000-0000-0000-0000-000000000000", "tfint-test-alert-sb-wo-creds"),
					ExpectError: regexp.MustCompile(`The argument "subaccount_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - service_instance_id mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceSubaccountServiceBindingWoCredentialsNoServiceInstanceId("uut", "00000000-0000-0000-0000-000000000000", "tfint-test-alert-sb-wo-creds"),
					ExpectError: regexp.MustCompile(`The argument "service_instance_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - name mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceSubaccountServiceBindingWoCredentialsNoName("uut", "00000000-0000-0000-0000-00000000000", "00000000-0000-0000-0000-00000000000"),
					ExpectError: regexp.MustCompile(`The argument "name" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - import failure", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_service_binding_wo_credentials.import_error")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountServiceBindingWoCredentialsByServiceInstanceBySubaccount("uut", "integration-test-services-static", "tf-testacc-alertnotification-instance", "tfint-test-alert-sb-wo-creds-err"),
				},
				{
					ResourceName:      "btp_subaccount_service_binding_wo_credentials.uut",
					ImportStateIdFunc: getServiceBindingWoCredentialsImportStateIdNoServiceBindingId("btp_subaccount_service_binding_wo_credentials.uut"),
					ImportState:       true,
					ImportStateVerify: true,
					ExpectError:       regexp.MustCompile(`Unexpected Import Identifier`),
				},
			},
		})
	})
}

func hclResourceSubaccountServiceBindingWoCredentialsByServiceInstanceBySubaccount(resourceName string, subaccountName string, serviceInstanceName string, name string) string {
	return fmt.Sprintf(`
		data "btp_subaccounts" "all" {}
		data "btp_subaccount_service_instances" "all" {
			subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%[2]s"][0]
		}
		resource "btp_subaccount_service_binding_wo_credentials" "%[1]s" {
		    subaccount_id       = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%[2]s"][0]
			service_instance_id = [for ssi in data.btp_subaccount_service_instances.all.values : ssi.id if ssi.name == "%[3]s"][0]
			name                = "%[4]s"
		}`, resourceName, subaccountName, serviceInstanceName, name)
}

func hclResourceSubaccountServiceBindingWoCredentialsWithLabelsByServiceInstanceBySubaccount(resourceName string, subaccountName string, serviceInstanceName string, name string) string {
	return fmt.Sprintf(`
		data "btp_subaccounts" "all" {}
		data "btp_subaccount_service_instances" "all" {
			subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%[2]s"][0]
		}
		resource "btp_subaccount_service_binding_wo_credentials" "%[1]s" {
		    subaccount_id       = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%[2]s"][0]
			service_instance_id = [for ssi in data.btp_subaccount_service_instances.all.values : ssi.id if ssi.name == "%[3]s"][0]
			name                = "%[4]s"
			labels              = {"foo" = ["bar"]}
		}`, resourceName, subaccountName, serviceInstanceName, name)
}

func hclResourceSubaccountServiceBindingWoCredentialsNoSubaccountId(resourceName string, serviceInstanceId string, name string) string {
	return fmt.Sprintf(`
		resource "btp_subaccount_service_binding_wo_credentials" "%s" {
			service_instance_id = "%s"
			name                = "%s"
		}`, resourceName, serviceInstanceId, name)
}

func hclResourceSubaccountServiceBindingWoCredentialsNoServiceInstanceId(resourceName string, subaccountId string, name string) string {
	return fmt.Sprintf(`
		resource "btp_subaccount_service_binding_wo_credentials" "%s" {
		    subaccount_id = "%s"
			name          = "%s"
		}`, resourceName, subaccountId, name)
}

func hclResourceSubaccountServiceBindingWoCredentialsNoName(resourceName string, subaccountId string, serviceInstanceId string) string {
	return fmt.Sprintf(`
		resource "btp_subaccount_service_binding_wo_credentials" "%s" {
		    subaccount_id       = "%s"
			service_instance_id = "%s"
		}`, resourceName, subaccountId, serviceInstanceId)
}

func getServiceBindingWoCredentialsImportStateId(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return fmt.Sprintf("%s,%s", rs.Primary.Attributes["subaccount_id"], rs.Primary.ID), nil
	}
}

func getServiceBindingWoCredentialsImportStateIdNoServiceBindingId(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return rs.Primary.Attributes["subaccount_id"], nil
	}
}
