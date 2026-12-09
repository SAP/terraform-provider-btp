package datasources_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataSourceDirectory(t *testing.T) {
	t.Parallel()
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_directory")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{ // normal directory
					Config: testhelpers.HclProviderFor(user) + hclDatasourceDirectory("uut", "integration-test-dir-static"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_directory.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttrSet("data.btp_directory.uut", "created_by"),
						resource.TestMatchResourceAttr("data.btp_directory.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("data.btp_directory.uut", "description", "Please don't modify. This is used for integration tests."),
						resource.TestCheckResourceAttr("data.btp_directory.uut", "labels.#", "0"),
						resource.TestMatchResourceAttr("data.btp_directory.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("data.btp_directory.uut", "name", "integration-test-dir-static"),
						resource.TestMatchResourceAttr("data.btp_directory.uut", "parent_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_directory.uut", "state", "OK"),
						resource.TestMatchResourceAttr("data.btp_directory.uut", "subdomain", testhelpers.RegexpValidUUID),
					),
				},
				{ // security enabled directory
					Config: testhelpers.HclProviderFor(user) + hclDatasourceDirectory("uut_security_enabled", "integration-test-dir-se-static"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_directory.uut_security_enabled", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttrSet("data.btp_directory.uut_security_enabled", "created_by"),
						resource.TestMatchResourceAttr("data.btp_directory.uut_security_enabled", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("data.btp_directory.uut_security_enabled", "description", "Please don't modify. This is used for integration tests."),
						resource.TestCheckResourceAttr("data.btp_directory.uut_security_enabled", "labels.#", "0"),
						resource.TestMatchResourceAttr("data.btp_directory.uut_security_enabled", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("data.btp_directory.uut_security_enabled", "name", "integration-test-dir-se-static"),
						resource.TestMatchResourceAttr("data.btp_directory.uut_security_enabled", "parent_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_directory.uut_security_enabled", "state", "OK"),
						resource.TestMatchResourceAttr("data.btp_directory.uut_security_enabled", "subdomain", testhelpers.RegexpValidUUID),
					),
				},
			},
		})
	})

	t.Run("error path - invalid directory ID", func(t *testing.T) {
		t.Parallel(
		// See: https://github.com/SAP/terraform-provider-btp/issues/1210
		)

		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_directory.invalid_id")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{ // normal directory
					Config:      testhelpers.HclProviderFor(user) + hclDatasourceDirectoryById("uut", "00000000-0000-0000-0000-000000000000"),
					ExpectError: regexp.MustCompile(`Error: API Error determining parent features for authorization`),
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
					Config:      `data "btp_directory" "uut" {}`,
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
					Config:      hclDatasourceDirectoryById("uut", "this-is-not-a-uuid"),
					ExpectError: regexp.MustCompile(`Attribute id value must be a valid UUID, got: this-is-not-a-uuid`),
				},
			},
		})
	})
	t.Run("error path - cli server returns error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/login/") {
				_, _ = fmt.Fprintf(w, "{}")
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(srv.Client()),
			Steps: []resource.TestStep{
				{
					Config:      testhelpers.HclProviderForCLIServerAt(srv.URL) + hclDatasourceDirectoryById("uut", "00000000-0000-0000-0000-000000000000"),
					ExpectError: regexp.MustCompile(`invalid parent ID: 00000000-0000-0000-0000-000000000000`),
				},
			},
		})
	})
}

func hclDatasourceDirectoryById(resourceName string, id string) string {
	return fmt.Sprintf(`data "btp_directory" "%s" { id = "%s" }`, resourceName, id)
}

func hclDatasourceDirectory(resourceName string, directoryName string) string {
	template := `
data "btp_directories" "all" {}
data "btp_directory" "%s" {
    id = [for dir in data.btp_directories.all.values : dir.id if dir.name == "%s"][0]
}`
	return fmt.Sprintf(template, resourceName, directoryName)
}
