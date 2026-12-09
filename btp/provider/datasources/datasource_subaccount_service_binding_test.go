package datasources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataSourceSubaccountServiceBinding(t *testing.T) {

	t.Parallel()
	t.Run("happy path - service bindings by id", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_service_binding.by_id")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountServiceBindingBySubaccountNameByBindingName("uut", "integration-test-services-static", "test-service-binding"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_subaccount_service_binding.uut", "name", "test-service-binding"),
						resource.TestCheckResourceAttr("data.btp_subaccount_service_binding.uut", "ready", "true"),
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
					),
				},
			},
		})

	})

	t.Run("happy path - service bindings by name", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_service_binding.by_name")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountServiceBindingByNameBySubaccountNameByBindingName("uut", "integration-test-services-static", "test-service-binding-two"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_subaccount_service_binding.uut", "name", "test-service-binding-two"),
						resource.TestCheckResourceAttr("data.btp_subaccount_service_binding.uut", "ready", "true"),
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("data.btp_subaccount_service_binding.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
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
					Config:      hclDatasourceSubaccountServiceBindingNoSubaccount("uut", "any-sb-name"),
					ExpectError: regexp.MustCompile(`The argument "subaccount_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - no ID or name", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclDatasourceSubaccountServiceBindingNoIdOrName("uut", "00000000-0000-0000-0000-000000000000"),
					ExpectError: regexp.MustCompile(`Error: Invalid Attribute Combination`),
				},
			},
		})
	})

}

func hclDatasourceSubaccountServiceBindingBySubaccountNameByBindingName(resourceName string, subaccountName string, bindingName string) string {
	template := `
data "btp_subaccounts" "allsas" {}
data "btp_subaccount_service_bindings" "allsbs" {
  subaccount_id = [for sa in data.btp_subaccounts.allsas.values : sa.id if sa.name == "%[2]s"][0]
}
data "btp_subaccount_service_binding" "%[1]s" {
	subaccount_id = [for sa in data.btp_subaccounts.allsas.values : sa.id if sa.name == "%[2]s"][0]
	id            = [for sb in data.btp_subaccount_service_bindings.allsbs.values : sb.id if sb.name == "%[3]s"][0]
}`
	return fmt.Sprintf(template, resourceName, subaccountName, bindingName)
}

func hclDatasourceSubaccountServiceBindingByNameBySubaccountNameByBindingName(resourceName string, subaccountName string, bindingName string) string {
	template := `
data "btp_subaccounts" "all" {}
data "btp_subaccount_service_binding" "%s" {
	subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
	name          = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountName, bindingName)
}

func hclDatasourceSubaccountServiceBindingNoSubaccount(resourceName string, bindingName string) string {
	template := `data "btp_subaccount_service_binding" "%s" {
	name          = "%s"
}`
	return fmt.Sprintf(template, resourceName, bindingName)
}

func hclDatasourceSubaccountServiceBindingNoIdOrName(resourceName string, subaccountId string) string {
	template := `data "btp_subaccount_service_binding" "%s" {
	subaccount_id = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountId)
}
