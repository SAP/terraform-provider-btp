package datasources_test

import (
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataSourceGlobalaccountIdentityProviders(t *testing.T) {
	t.Parallel()
	t.Run("happy path - list all global idps", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_globalaccount_identity_providers.list_all")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + `data "btp_globalaccount_identity_providers" "uut" {}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.btp_globalaccount_identity_providers.uut", "values.#", "14"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_identity_providers.uut", "values.0.status", "ACTIVE"),
					),
				},
			},
		})
	})
}
