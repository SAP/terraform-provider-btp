package resources_test

import (
	"fmt"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
)

func TestResourceDirectory(t *testing.T) {
	t.Parallel()
	t.Run("happy path - parent directory", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectory("uut", "my-new-directory", "This is a new directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-new-directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a new directory"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectory("uut", "my-updated-directory", "This is a updated directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-updated-directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a updated directory"),
					),
				},
				{
					ResourceName:      "btp_directory.uut",
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - parent directory import block", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory_import_block")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectory("uut", "my-new-directory", "This is a new directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-new-directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a new directory"),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity(
							"btp_directory.uut",
							map[string]knownvalue.Check{
								"directory_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
				{
					ResourceName:    "btp_directory.uut",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})

	t.Run("happy path - directory with features", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory.with_features")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryWithFeatures("uut", "my-new-directory-feat", "This is a new directory with features"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-new-directory-feat"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a new directory with features"),
						resource.TestCheckResourceAttr("btp_directory.uut", "features.#", "3"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryWithFeatures("uut", "my-updated-directory-feat", "This is a updated directory with features"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-updated-directory-feat"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a updated directory with features"),
						resource.TestCheckResourceAttr("btp_directory.uut", "features.#", "3"),
					),
				},

				{
					ResourceName:      "btp_directory.uut",
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path full config with update", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory.full_config")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryAll("uut", "my-new-directory-full-config", "This is a new directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-new-directory-full-config"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a new directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "labels.foo.0", "bar"),
						resource.TestCheckResourceAttr("btp_directory.uut", "features.#", "3"),
					),
				},
				{
					// Update name wo change of usage but omit optional parameters
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectory("uut", "my-updated-directory-full-config", "This is a updated directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-updated-directory-full-config"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a updated directory"),
						resource.TestCheckNoResourceAttr("btp_directory.uut", "labels"),
						resource.TestCheckResourceAttr("btp_directory.uut", "features.#", "3"),
					),
				},
				{
					ResourceName:      "btp_directory.uut",
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path - change directory features", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory.change_with_features")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectory("uut", "my-new-directory-features", "This is a new directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-new-directory-features"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a new directory"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryWithFeatures("uut", "my-updated-directory-features", "This is an updated directory"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-updated-directory-features"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is an updated directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "features.#", "3"),
					),
				},
			},
		})
	})

	t.Run("happy path - directory hierarchy", func(t *testing.T) {
		t.Parallel(
		// When recroding this test, make sure that your are not Global Account Admin, but Directory Admin of the parent directory
		)

		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_directory.with_hierarchy")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceDirectoryWithParent("uut", "my-new-directory", "This is a new directory", "2613212d-a51e-4e7e-858c-7f96c15d67e7"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_directory.uut", "name", "my-new-directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "description", "This is a new directory"),
						resource.TestCheckResourceAttr("btp_directory.uut", "parent_id", "2613212d-a51e-4e7e-858c-7f96c15d67e7"),
					),
				},
			},
		})
	})

}

func hclResourceDirectory(resourceName string, displayName string, description string) string {
	return fmt.Sprintf(`resource "btp_directory" "%s" {
        name        = "%s"
        description = "%s"
    }`, resourceName, displayName, description)
}

func hclResourceDirectoryWithParent(resourceName string, displayName string, description string, parentId string) string {
	return fmt.Sprintf(`resource "btp_directory" "%s" {
        name        = "%s"
        description = "%s"
				parent_id   = "%s"
    }`, resourceName, displayName, description, parentId)
}

func hclResourceDirectoryWithFeatures(resourceName string, displayName string, description string) string {
	return fmt.Sprintf(`resource "btp_directory" "%s" {
        name        = "%s"
        description = "%s"
		features    = ["DEFAULT","ENTITLEMENTS","AUTHORIZATIONS"]
    }`, resourceName, displayName, description)
}

func hclResourceDirectoryAll(resourceName string, displayName string, description string) string {
	return fmt.Sprintf(`resource "btp_directory" "%s" {
        name        = "%s"
        description = "%s"
		features    = ["DEFAULT","ENTITLEMENTS","AUTHORIZATIONS"]
		labels = {"foo" = ["bar"]}
    }`, resourceName, displayName, description)
}
