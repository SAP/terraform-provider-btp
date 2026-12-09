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

func TestDataSourceSubaccountRoleCollection(t *testing.T) {
	t.Parallel()
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_role_collection")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountRoleCollection("uut", "integration-test-acc-static", "Subaccount Viewer"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_role_collection.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "name", "Subaccount Viewer"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "description", "Read-only access to the subaccount"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "read_only", "true"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "roles.#", "8"),
					),
				},
			},
		})
	})
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_role_collection_with_attribute_mappings")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountRoleCollectionWithAttributeMappings("uut", "integration-test-acc-static", "Subaccount Viewer"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_role_collection.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "name", "Subaccount Viewer"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "description", "Read-only access to the subaccount"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "read_only", "true"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "roles.#", "8"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "show_attribute_mappings", "true"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "attribute_mappings.#", "2"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "attribute_mappings.0.attribute", "Groups"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "attribute_mappings.0.identity_provider", "terraformint-platform"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "attribute_mappings.0.operator", "equals"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "attribute_mappings.0.value", "CI/CD"),
					),
				},
			},
		})
	})
	t.Run("happy path - with user assignments", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_subaccount_role_collection_with_user_assignments")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceSubaccountRoleCollectionWithUserAssignments("uut", "integration-test-acc-static", "Subaccount Viewer"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("data.btp_subaccount_role_collection.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "name", "Subaccount Viewer"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "show_user_assignments", "true"),
						resource.TestCheckResourceAttr("data.btp_subaccount_role_collection.uut", "user_assignments.#", "1"),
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
					Config:      `data "btp_subaccount_role_collections" "uut" {}`,
					ExpectError: regexp.MustCompile(`The argument "subaccount_id" is required, but no definition was found`),
				},
			},
		})
	})

	t.Run("error path - name must not be empty", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclDatasourceSubaccountRoleCollectionBySubaccountId("uut", "this-is-not-a-uuid", ""),
					ExpectError: regexp.MustCompile(`Attribute name string length must be at least 1, got: 0`),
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
					Config:      testhelpers.HclProviderForCLIServerAt(srv.URL) + hclDatasourceSubaccountRoleCollectionBySubaccountId("uut", "00000000-0000-0000-0000-000000000000", "Subaccount Viewer"),
					ExpectError: regexp.MustCompile(`received response with unexpected status: 404 \[Status: 404; Correlation ID:\s+[a-f0-9\-]+\]`),
				},
			},
		})
	})
}

func hclDatasourceSubaccountRoleCollectionBySubaccountId(resourceName string, subaccountId string, name string) string {
	template := `
data "btp_subaccount_role_collection" "%s" {
    subaccount_id = "%s"
    name          = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountId, name)
}

func hclDatasourceSubaccountRoleCollection(resourceName string, subaccountName string, name string) string {
	template := `
data "btp_subaccounts" "all" {}
data "btp_subaccount_role_collection" "%s" {
    subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
    name          = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountName, name)
}

func hclDatasourceSubaccountRoleCollectionWithAttributeMappings(resourceName string, subaccountName string, name string) string {
	template := `
data "btp_subaccounts" "all" {}
data "btp_subaccount_role_collection" "%s" {
    subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
    name          = "%s"
	show_attribute_mappings = true
}`
	return fmt.Sprintf(template, resourceName, subaccountName, name)
}

func hclDatasourceSubaccountRoleCollectionWithUserAssignments(resourceName string, subaccountName string, name string) string {
	template := `
data "btp_subaccounts" "all" {}
data "btp_subaccount_role_collection" "%s" {
    subaccount_id = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
    name          = "%s"
    show_user_assignments = true
}`
	return fmt.Sprintf(template, resourceName, subaccountName, name)
}
