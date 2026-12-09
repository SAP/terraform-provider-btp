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

func TestDataSourceGlobalaccountRoleCollection(t *testing.T) {
	t.Parallel()
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_globalaccount_role_collection.role_collection_exists")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceGlobalaccountRoleCollection("uut", "Global Account Administrator"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "description", "Administrative access to the global account"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "read_only", "true"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "roles.#", "6"),
					),
				},
			},
		})
	})
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_globalaccount_role_collection.role_collection_exists_with_attribute_mappings")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceGlobalaccountRoleCollectionWithAttributeMappings("uut", "Global Account Administrator"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "description", "Administrative access to the global account"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "read_only", "true"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "roles.#", "6"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "show_attribute_mappings", "true"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "attribute_mappings.#", "4"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "attribute_mappings.0.attribute", "Groups"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "attribute_mappings.0.identity_provider", "iasprovidertestblr.accounts400.ondemand.com (platform users)"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "attribute_mappings.0.operator", "equals"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "attribute_mappings.0.value", "CI/CD"),
					),
				},
			},
		})
	})
	t.Run("happy path - with user assignments", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_globalaccount_role_collection.role_collection_exists_with_user_assignments")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclDatasourceGlobalaccountRoleCollectionWithUserAssignments("uut", "Global Account Administrator"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "name", "Global Account Administrator"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "show_user_assignments", "true"),
						resource.TestCheckResourceAttr("data.btp_globalaccount_role_collection.uut", "user_assignments.#", "14"),
					),
				},
			},
		})
	})
	t.Run("error path - role collection not available", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/datasource_globalaccount_role_collection.role_collection_not_available")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config:      testhelpers.HclProviderFor(user) + hclDatasourceGlobalaccountRoleCollection("uut", "fuh"),
					ExpectError: regexp.MustCompile(`API Error Reading Resource Role Collection \(Global Account\)`),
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
					Config:      hclDatasourceGlobalaccountRoleCollection("uut", ""),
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
					Config:      testhelpers.HclProviderForCLIServerAt(srv.URL) + hclDatasourceGlobalaccountRoleCollection("uut", "Global Account Administrator"),
					ExpectError: regexp.MustCompile(`received response with unexpected status: 404 \[Status: 404; Correlation ID:\s+[a-f0-9\-]+\]`),
				},
			},
		})
	})
}

func hclDatasourceGlobalaccountRoleCollection(resourceName string, name string) string {
	template := `data "btp_globalaccount_role_collection" "%s" { name = "%s" }`

	return fmt.Sprintf(template, resourceName, name)
}

func hclDatasourceGlobalaccountRoleCollectionWithAttributeMappings(resourceName string, name string) string {
	template := `data "btp_globalaccount_role_collection" "%s" {
	name = "%s"
	show_attribute_mappings = true
	}`

	return fmt.Sprintf(template, resourceName, name)
}

func hclDatasourceGlobalaccountRoleCollectionWithUserAssignments(resourceName string, name string) string {
	template := `data "btp_globalaccount_role_collection" "%s" {
	name = "%s"
	show_user_assignments = true
	}`

	return fmt.Sprintf(template, resourceName, name)
}
