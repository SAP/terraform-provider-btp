package resources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
)

func TestResourceGlobalaccountResourceProvider(t *testing.T) {
	t.Parallel()
	t.Run("happy path - create", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_globalaccount_resource_provider.create")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceGlobalaccountResourceProvider("uut",
						"AWS",
						"my_aws_resource_provider",
						"My AWS Resource Provider",
						"My description",
						"{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "provider_type", "AWS"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "technical_name", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "id", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "display_name", "My AWS Resource Provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "description", "My description"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "configuration", "{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceGlobalaccountResourceProviderNoDesc("uut",
						"AWS",
						"another_aws_resource_provider",
						"Another AWS Resource Provider",
						"{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "provider_type", "AWS"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "technical_name", "another_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "display_name", "Another AWS Resource Provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "configuration", "{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}"),
					),
				},
			},
		})
	})

	t.Run("happy path - update with import", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_globalaccount_resource_provider.update_with_import")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceGlobalaccountResourceProvider("uut",
						"AWS",
						"my_aws_resource_provider",
						"My AWS Resource Provider",
						"My description",
						"{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "provider_type", "AWS"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "technical_name", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "id", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "display_name", "My AWS Resource Provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "description", "My description"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "configuration", "{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceGlobalaccountResourceProvider("uut",
						"AWS",
						"my_aws_resource_provider",
						"My New Display Name",
						"",
						"{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"us-east-1\"}",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "provider_type", "AWS"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "technical_name", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "display_name", "My New Display Name"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "configuration", "{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"us-east-1\"}"),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity(
							"btp_globalaccount_resource_provider.uut",
							map[string]knownvalue.Check{
								"technical_name": knownvalue.StringExact("my_aws_resource_provider"),
								"provider_type":  knownvalue.StringExact("AWS"),
							},
						),
					},
				},
				{
					ResourceName:    "btp_globalaccount_resource_provider.uut",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})

	t.Run("happy path - update omitting description", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_globalaccount_resource_provider.update_wo_description")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceGlobalaccountResourceProvider("uut",
						"AWS",
						"my_aws_resource_provider",
						"My AWS Resource Provider",
						"My description",
						"{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "provider_type", "AWS"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "technical_name", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "id", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "display_name", "My AWS Resource Provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "description", "My description"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "configuration", "{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"eu-central-1\"}"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceGlobalaccountResourceProviderNoDesc("uut",
						"AWS",
						"my_aws_resource_provider",
						"My New Display Name",
						"{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"us-east-1\"}",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "provider_type", "AWS"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "technical_name", "my_aws_resource_provider"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "display_name", "My New Display Name"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "description", "My description"),
						resource.TestCheckResourceAttr("btp_globalaccount_resource_provider.uut", "configuration", "{\"access_key_id\":\"AWSACCESSKEY\",\"secret_access_key\":\"AWSSECRETKEY\",\"vpc_id\":\"vpc-test\",\"region\":\"us-east-1\"}"),
					),
				},
			},
		})
	})

	t.Run("error path - provider_type is mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config: `
resource "btp_globalaccount_resource_provider" "uut" {
	technical_name = "technical_name"
	display_name = "display_name"
	configuration = "configuration"
}`,
					ExpectError: regexp.MustCompile(`The argument "provider_type" is required, but no definition was found.`),
				},
			},
		})
	})

	t.Run("error path - technical_name is mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config: `
resource "btp_globalaccount_resource_provider" "uut" {
	provider_type = "provider_type"
	display_name = "display_name"
	configuration = "configuration"
}`,
					ExpectError: regexp.MustCompile(`The argument "technical_name" is required, but no definition was found.`),
				},
			},
		})
	})

	t.Run("error path - display_name is mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config: `
resource "btp_globalaccount_resource_provider" "uut" {
	provider_type = "provider_type"
	technical_name = "technical_name"
	configuration = "configuration"
}`,
					ExpectError: regexp.MustCompile(`The argument "display_name" is required, but no definition was found.`),
				},
			},
		})
	})

	t.Run("error path - configuration is mandatory", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config: `
resource "btp_globalaccount_resource_provider" "uut" {
	provider_type = "provider_type"
	technical_name = "technical_name"
	display_name = "display_name"
}`,
					ExpectError: regexp.MustCompile(`The argument "configuration" is required, but no definition was found.`),
				},
			},
		})
	})

}

func hclResourceGlobalaccountResourceProvider(resourceName string, provider string, technicalName string, displayName string, description string, configuration string) string {
	return fmt.Sprintf(`
resource "btp_globalaccount_resource_provider" "%s" {
	provider_type = "%s"
	technical_name = "%s"
	display_name = "%s"
	description = "%s"
	configuration = %q
}`, resourceName, provider, technicalName, displayName, description, configuration)
}

func hclResourceGlobalaccountResourceProviderNoDesc(resourceName string, provider string, technicalName string, displayName string, configuration string) string {
	return fmt.Sprintf(`
resource "btp_globalaccount_resource_provider" "%s" {
	provider_type = "%s"
	technical_name = "%s"
	display_name = "%s"
	configuration = %q
}`, resourceName, provider, technicalName, displayName, configuration)
}
