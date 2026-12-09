package datasources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataSourceSubaccountEnvironmentInstance(t *testing.T) {
	t.Parallel()
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_environment_instance")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountEnvironmentInstanceByInstanceId("uut", "integration-test-services-static", "C4C4387E-6CBC-4ABF-B2D3-97997BB22207"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("data.btp_subaccount_environment_instance.uut", "id", testhelpers.RegexpValidUUID),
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
					Config: `
					data "btp_subaccount_environment_instance" "instance" {
						id = "C98B138A-6DE4-4E87-AB78-491D1CF9691E"
					}`,
					ExpectError: regexp.MustCompile(`The argument "subaccount_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - id mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config: `
					data "btp_subaccounts" "all" {}
					data "btp_subaccount_environment_instance" "instance" {
						subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "integration-test-acc-static"][0]
					}`,
					ExpectError: regexp.MustCompile(`The argument "id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - id not a valid UUID", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclDatasourceSubaccountEnvironmentInstanceByInstanceId("uut", "integration-test-acc-static", "this-is-not-a-uuid"),
					ExpectError: regexp.MustCompile(`Attribute id value must be a valid UUID, got: this-is-not-a-uuid`),
				},
			},
		})
	})
}

func hclDatasourceSubaccountEnvironmentInstanceByInstanceId(resourceName string, subaccountName string, instanceId string) string {
	template := `
data "btp_subaccounts" "all" {}
data "btp_subaccount_environment_instance" "%s" {
	subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
	id = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountName, instanceId)
}
