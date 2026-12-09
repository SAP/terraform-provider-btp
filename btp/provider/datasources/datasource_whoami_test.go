package datasources_test

import (
	"fmt"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataSourceWhoami(t *testing.T) {
	t.Parallel()
	t.Run("happy path with default idp", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_whoami")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceWhoami("uut"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.btp_whoami.uut", "id", user.Username),
						resource.TestCheckResourceAttr("data.btp_whoami.uut", "email", user.Username),
						resource.TestCheckResourceAttr("data.btp_whoami.uut", "issuer", user.Issuer),
					),
				},
			},
		})
	})
}

func hclDatasourceWhoami(resourceName string) string {
	return fmt.Sprintf(`data "btp_whoami" "%s" {}`, resourceName)
}
