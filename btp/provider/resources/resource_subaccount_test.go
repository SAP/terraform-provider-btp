package resources_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
)

func TestResourceSubaccount(t *testing.T) {
	t.Parallel()
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccount("uut", "integration-test-acc-dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "UNSET"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccount("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "UNSET"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
					),
				},
				{
					ResourceName:      "btp_subaccount.uut",
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})
	t.Run("happy path with import", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_with_import")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccount("uut", "integration-test-acc-dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "UNSET"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity(
							"btp_subaccount.uut",
							map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
				{
					ResourceName:    "btp_subaccount.uut",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithResourceIdentity,
				},
			},
		})
	})
	t.Run("happy path used for prod", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount.used_for_production")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountUsedForProd("uut", "integration-test-acc-dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
				{
					// Update name wo change of usage but provide usage explicitly again
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountUsedForProd("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
				{
					ResourceName:      "btp_subaccount.uut",
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path change to used for prod", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount.change_to_used_for_production")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccount("uut", "integration-test-acc-dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "UNSET"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
				{
					//Update name wo change of usage but provide usage explicitly again
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountUsedForProd("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
			},
		})
	})

	t.Run("happy path full config with update", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount.full_config")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountAll("uut", "integration-test-acc-dyn", "eu12", "integration-test-acc-dyn", "My subaccount description", "NOT_USED_FOR_PRODUCTION", true),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", "My subaccount description"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "NOT_USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "true"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "labels.foo.0", "bar"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
				{
					// Update name wo change of usage but omit optional parameters
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccount("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", "My subaccount description"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "NOT_USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "true"),
						resource.TestCheckNoResourceAttr("btp_subaccount.uut", "labels"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
				{
					ResourceName:      "btp_subaccount.uut",
					ImportState:       true,
					ImportStateVerify: true,
				},
			},
		})
	})

	t.Run("happy path with parent hierarchy", func(t *testing.T) {
		t.Parallel(
		// When recroding this test, make sure that your are not Global Account Admin, but Directory Admin of the parent directory
		)

		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount.with_parent_hierarchy")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountUsedForProdWithParent("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn", "2613212d-a51e-4e7e-858c-7f96c15d67e7"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "parent_id", "2613212d-a51e-4e7e-858c-7f96c15d67e7"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
			},
		})
	})

	t.Run("happy path with managed parent", func(t *testing.T) {
		t.Parallel(
		// When recroding this test, make sure that your are not Global Account Admin, but Directory Admin of the parent directory
		)

		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount.with_managed_parent")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountUsedForProdWithParent("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn", "a9546df7-214e-4414-9191-3d6adfc9cb53"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "USED_FOR_PRODUCTION"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "parent_id", "a9546df7-214e-4414-9191-3d6adfc9cb53"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
			},
		})
	})

	t.Run("happy path with skipped entitlement provisioning", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount.skip_entitlements")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountWithSkippedEntitlements("uut", "integration-test-acc-dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "UNSET"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "skip_auto_entitlement", "true"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountWithSkippedEntitlements("uut", "Integration Test Acc Dyn", "eu12", "integration-test-acc-dyn"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount.uut", "id", testhelpers.RegexpValidUUID),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "name", "Integration Test Acc Dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "description", ""),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "subdomain", "integration-test-acc-dyn"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "created_by", user.Username),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "state", "OK"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "usage", "UNSET"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "beta_enabled", "false"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "skip_auto_entitlement", "true"),
						resource.TestCheckResourceAttr("btp_subaccount.uut", "contract_status", "ACTIVE"),
					),
				},
			},
		})
	})

	t.Run("error path - name must not contain slashes", func(t *testing.T) {
		t.Parallel()
		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(nil),
			Steps: []resource.TestStep{
				{
					Config:      hclResourceSubaccount("uut", "a/subaccount", "eu12", "a-subaccount"),
					ExpectError: regexp.MustCompile(`Attribute name must not contain '/', not be empty and not exceed 255`),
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
					Config:      testhelpers.HclProviderForCLIServerAt(srv.URL) + hclResourceSubaccount("uut", "a-subaccount", "eu12", "a-subaccount"),
					ExpectError: regexp.MustCompile(`received response with unexpected status: 404 \[Status: 404; Correlation ID:\s+[a-f0-9\-]+\]`),
				},
			},
		})
	})
}

func hclResourceSubaccount(resourceName string, displayName string, region string, subdomain string) string {
	template := `
resource "btp_subaccount" "%s" {
    name      = "%s"
    region    = "%s"
    subdomain = "%s"
}`

	return fmt.Sprintf(template, resourceName, displayName, region, subdomain)
}

func hclResourceSubaccountAll(resourceName string, displayName string, region string, subdomain string, description string, usage string, betaEnabled bool) string {
	template := `
resource "btp_subaccount" "%s" {
    name         = "%s"
    region       = "%s"
    subdomain    = "%s"
	description  = "%s"
	usage        = "%s"
	beta_enabled = %t
	labels	     = {"foo" = ["bar"]}
}`

	result := fmt.Sprintf(template, resourceName, displayName, region, subdomain, description, usage, betaEnabled)
	return result
}

func hclResourceSubaccountUsedForProd(resourceName string, displayName string, region string, subdomain string) string {
	template := `
resource "btp_subaccount" "%s" {
    name      = "%s"
    region    = "%s"
    subdomain = "%s"
	usage     = "USED_FOR_PRODUCTION"
}`

	return fmt.Sprintf(template, resourceName, displayName, region, subdomain)
}

func hclResourceSubaccountUsedForProdWithParent(resourceName string, displayName string, region string, subdomain string, parentId string) string {
	template := `
resource "btp_subaccount" "%s" {
    name      = "%s"
    region    = "%s"
    subdomain = "%s"
		parent_id = "%s"
	usage     = "USED_FOR_PRODUCTION"
}`

	return fmt.Sprintf(template, resourceName, displayName, region, subdomain, parentId)
}

func hclResourceSubaccountWithSkippedEntitlements(resourceName string, displayName string, region string, subdomain string) string {
	template := `
resource "btp_subaccount" "%s" {
    name      = "%s"
    region    = "%s"
    subdomain = "%s"
	  skip_auto_entitlement = true
}`

	return fmt.Sprintf(template, resourceName, displayName, region, subdomain)
}
