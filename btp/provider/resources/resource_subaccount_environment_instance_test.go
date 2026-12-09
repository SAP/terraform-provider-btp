package resources_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type cfUsers struct {
	Id    string `json:"id"`
	Email string `json:"email"`
}

type cfOrgParameters struct {
	InstanceName string    `json:"instance_name"`
	Users        []cfUsers `json:"users,omitempty"`
}

func TestResourceSubaccountEnvironmentInstance(t *testing.T) {
	t.Parallel()
	t.Run("happy path - simple CF creation", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_environment_instance")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCF("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						"cf-eu12-001",
						"cf-terraform-org",
						"john.doe@int.test"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Provision"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"id":"john.doe@int.test"`)),
					),
				},
				{
					ResourceName:            "btp_subaccount_environment_instance.uut",
					ImportStateIdFunc:       getEnvironmentInstanceIdForImport("btp_subaccount_environment_instance.uut"),
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"parameters"},
				},
			},
		})
	})
	t.Run("happy path - CF creation with timeout import", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_environment_instance_import.with_timeout")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCFTimeout("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						"cf-eu12-001",
						"cf-terraform-org",
						"john.doe@int.test",
						"60m",
						"20m",
						"30m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Provision"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"id":"john.doe@int.test"`)),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.create", "60m"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.update", "20m"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.delete", "30m"),
					),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectIdentity(
							"btp_subaccount_environment_instance.uut",
							map[string]knownvalue.Check{
								"subaccount_id": knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
								"id":            knownvalue.StringRegexp(testhelpers.RegexpValidUUID),
							},
						),
					},
				},
			},
		})
	})

	t.Run("happy path - CF creation with timeout", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_environment_instance.with_timeout")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCFTimeout("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						"cf-eu12-001",
						"cf-terraform-org",
						"john.doe@int.test",
						"60m",
						"20m",
						"30m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Provision"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"id":"john.doe@int.test"`)),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.create", "60m"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.update", "20m"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.delete", "30m"),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCFTimeout("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						"cf-eu12-001",
						"cf-terraform-org-updated",
						"john.doe@int.test",
						"60m",
						"20m",
						"30m"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Update"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org-updated"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"id":"john.doe@int.test"`)),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.create", "60m"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.update", "20m"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "timeouts.delete", "30m"),
					),
				},
			},
		})
	})
	t.Run("happy path - update", func(t *testing.T) {
		t.Parallel()
		rec, user := testhelpers.SetupVCR(t, "fixtures/resource_subaccount_environment_instance.update")
		defer testhelpers.StopQuietly(rec)

		resource.Test(t, resource.TestCase{
			IsUnitTest:               true,
			ProtoV6ProviderFactories: getProviders(rec.GetDefaultClient()),
			Steps: []resource.TestStep{
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCF("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						"cf-eu12-001",
						"cf-terraform-org",
						"john.doe@int.test"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Provision"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"id":"john.doe@int.test"`)),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCF("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						"cf-eu12-001",
						"cf-terraform-org",
						"jane.doe@int.test"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Update"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.NotContainsCheckFunc(`"id":"john.doe@int.test"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"id":"jane.doe@int.test"`)),
					),
				},
				{
					Config: testhelpers.HclProviderFor(user) + hclResourceSubaccountEnvironmentInstanceCFWithOrgParamsWoLandscapeLabel("uut",
						"integration-test-acc-static",
						"cloudFoundry-from-terraform",
						"standard",
						cfOrgParameters{
							InstanceName: "cf-terraform-org",
						}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "subaccount_id", testhelpers.RegexpValidUUID),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "created_date", testhelpers.RegexpValidRFC3999Format),
						resource.TestMatchResourceAttr("btp_subaccount_environment_instance.uut", "last_modified", testhelpers.RegexpValidRFC3999Format),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "type", "Update"),
						resource.TestCheckResourceAttr("btp_subaccount_environment_instance.uut", "landscape_label", "cf-eu12-001"),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "labels", testhelpers.ContainsCheckFunc(`"API Endpoint":"https://api.cf.eu12-001.hana.ondemand.com"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.ContainsCheckFunc(`"instance_name":"cf-terraform-org"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.NotContainsCheckFunc(`"id":"john.doe@int.test"`)),
						resource.TestCheckResourceAttrWith("btp_subaccount_environment_instance.uut", "parameters", testhelpers.NotContainsCheckFunc(`"id":"jane.doe@int.test"`)),
					),
				},
			},
		})
	})

	// Error cases for CREATE lead to errors as no resource was created, but plugin test framework tries to delete the non existent resources
	// See also: https://github.com/hashicorp/terraform-plugin-testing/issues/85
}

func hclResourceSubaccountEnvironmentInstanceCF(resourceName string, subaccountName string, name string, planName string, landscapeLabel string, orgName string, user string) string {
	cfParameters := cfOrgParameters{
		InstanceName: orgName,
		Users: []cfUsers{
			{
				Email: user,
				Id:    user,
			},
		},
	}
	return hclResourceSubaccountEnvironmentInstanceCFWithOrgParamsBySubaccount(resourceName, subaccountName, name, planName, landscapeLabel, cfParameters)
}

func hclResourceSubaccountEnvironmentInstanceCFWithOrgParamsBySubaccount(resourceName string, subaccountName string, name string, planName string, landscapeLabel string, cfParameters cfOrgParameters) string {
	jsonCfParameters, _ := json.Marshal(cfParameters)

	return fmt.Sprintf(`
data "btp_subaccounts" "all" {}
resource "btp_subaccount_environment_instance" "%s"{
    subaccount_id    = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
	name             = "%s"
	environment_type = "cloudfoundry"
	plan_name        = "%s"
	service_name     = "cloudfoundry"
	landscape_label  = "%s"
	parameters       = %q
}`, resourceName, subaccountName, name, planName, landscapeLabel, string(jsonCfParameters))
}

func hclResourceSubaccountEnvironmentInstanceCFWithOrgParamsWoLandscapeLabel(resourceName string, subaccountName string, name string, planName string, cfParameters cfOrgParameters) string {
	jsonCfParameters, _ := json.Marshal(cfParameters)

	return fmt.Sprintf(`
data "btp_subaccounts" "all" {}
resource "btp_subaccount_environment_instance" "%s"{
    subaccount_id    = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
	name             = "%s"
	environment_type = "cloudfoundry"
	plan_name        = "%s"
	service_name     = "cloudfoundry"
	parameters       = %q
}`, resourceName, subaccountName, name, planName, string(jsonCfParameters))
}

func hclResourceSubaccountEnvironmentInstanceCFTimeout(resourceName string, subaccountName string, name string, planName string, landscapeLabel string, orgName string, user string, createTimeout string, updateTimeout string, deleteTimeout string) string {
	cfParameters := cfOrgParameters{
		InstanceName: orgName,
		Users: []cfUsers{
			{
				Email: user,
				Id:    user,
			},
		},
	}

	jsonCfParameters, _ := json.Marshal(cfParameters)

	return fmt.Sprintf(`
data "btp_subaccounts" "all" {}
resource "btp_subaccount_environment_instance" "%s"{
    subaccount_id    = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
	name             = "%s"
	environment_type = "cloudfoundry"
	plan_name        = "%s"
	service_name     = "cloudfoundry"
	landscape_label  = "%s"
	parameters       = %q
	timeouts = {
		create = "%s"
		update = "%s"
		delete = "%s"
	  }
}`, resourceName, subaccountName, name, planName, landscapeLabel, string(jsonCfParameters), createTimeout, updateTimeout, deleteTimeout)
}

func getEnvironmentInstanceIdForImport(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}
		return fmt.Sprintf("%s,%s", rs.Primary.Attributes["subaccount_id"], rs.Primary.ID), nil
	}
}
