package btpcli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis_entitlements"
)

func TestAccountsEntitlementFacade_ListByGlobalAccount(t *testing.T) {
	command := "accounts/entitlement"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionList, map[string]string{
				"globalAccount": "795b53bb-a3f0-4769-adf0-26173282a975",
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.ListByGlobalAccount(context.TODO())

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_ListBySubaccount(t *testing.T) {
	command := "accounts/entitlement"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionList, map[string]string{
				"globalAccount":    "795b53bb-a3f0-4769-adf0-26173282a975",
				"subaccountFilter": "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f",
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.ListBySubaccount(context.TODO(), "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_ListBySubaccountWithDirectoryParent(t *testing.T) {
	command := "accounts/entitlement"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionList, map[string]string{
				"globalAccount":    "795b53bb-a3f0-4769-adf0-26173282a975",
				"subaccountFilter": "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f",
				"directory":        "8ab64c2f-38c1-49a9-b2e8-cf9fea769b7f",
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.ListBySubaccountWithDirectoryParent(context.TODO(), "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f", "8ab64c2f-38c1-49a9-b2e8-cf9fea769b7f")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_ListByDirectory(t *testing.T) {
	command := "accounts/entitlement"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionList, map[string]string{
				"globalAccount": "795b53bb-a3f0-4769-adf0-26173282a975",
				"directory":     "f6c7137d-c5a0-48c2-b2a4-fd64e6b35d3d",
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.ListByDirectory(context.TODO(), "f6c7137d-c5a0-48c2-b2a4-fd64e6b35d3d")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_AssignToSubaccount(t *testing.T) {
	command := "accounts/entitlement"

	directoryId := "my-directory-id"
	subaccountId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"
	amount := 10

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":   "795b53bb-a3f0-4769-adf0-26173282a975",
				"directoryID":     directoryId,
				"subaccount":      subaccountId,
				"serviceName":     serviceName,
				"servicePlanName": planName,
				"amount":          "10",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.AssignToSubaccount(context.TODO(), directoryId, subaccountId, serviceName, planName, "", amount)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})

	t.Run("constructs the CLI params correctly with plan unique identifier", func(t *testing.T) {
		var srvCalled bool
		planUniqueIdentifier := "alert-notification-free"

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":        "795b53bb-a3f0-4769-adf0-26173282a975",
				"directoryID":          directoryId,
				"subaccount":           subaccountId,
				"serviceName":          serviceName,
				"servicePlanName":      planName,
				"amount":               fmt.Sprintf("%d", amount),
				"planUniqueIdentifier": planUniqueIdentifier,
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.AssignToSubaccount(context.TODO(), directoryId, subaccountId, serviceName, planName, planUniqueIdentifier, amount)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_EnableInSubaccount(t *testing.T) {
	command := "accounts/entitlement"

	directoryId := "my-directory-id"
	subaccountId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":   "795b53bb-a3f0-4769-adf0-26173282a975",
				"directoryID":     directoryId,
				"subaccount":      subaccountId,
				"serviceName":     serviceName,
				"servicePlanName": planName,
				"enable":          "true",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.EnableInSubaccount(context.TODO(), directoryId, subaccountId, serviceName, planName, "")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})

	t.Run("constructs the CLI params correctly with plan unique identifier", func(t *testing.T) {
		var srvCalled bool
		planUniqueIdentifier := "alert-notification-free"

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":        "795b53bb-a3f0-4769-adf0-26173282a975",
				"directoryID":          directoryId,
				"subaccount":           subaccountId,
				"serviceName":          serviceName,
				"servicePlanName":      planName,
				"enable":               "true",
				"planUniqueIdentifier": planUniqueIdentifier,
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.EnableInSubaccount(context.TODO(), directoryId, subaccountId, serviceName, planName, planUniqueIdentifier)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_DisableInSubaccount(t *testing.T) {
	command := "accounts/entitlement"

	directoryId := "my-directory-id"
	subaccountId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":   "795b53bb-a3f0-4769-adf0-26173282a975",
				"directoryID":     directoryId,
				"subaccount":      subaccountId,
				"serviceName":     serviceName,
				"servicePlanName": planName,
				"enable":          "false",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.DisableInSubaccount(context.TODO(), directoryId, subaccountId, serviceName, planName, "")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_AssignToDirectory(t *testing.T) {
	command := "accounts/entitlement"

	dirAssignmentInput := DirectoryAssignmentInput{
		DirectoryId:     "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f",
		ServiceName:     "alert-notification",
		ServicePlanName: "free",
		Amount:          10,
	}

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":        "795b53bb-a3f0-4769-adf0-26173282a975",
				"directory":            dirAssignmentInput.DirectoryId,
				"serviceName":          dirAssignmentInput.ServiceName,
				"servicePlanName":      dirAssignmentInput.ServicePlanName,
				"amount":               fmt.Sprintf("%d", dirAssignmentInput.Amount),
				"distribute":           "false",
				"autoAssign":           "false",
				"autoDistributeAmount": "0",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.AssignToDirectory(context.TODO(), dirAssignmentInput)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})

	t.Run("constructs the CLI params correctly with plan unique identifier", func(t *testing.T) {
		var srvCalled bool
		dirAssignmentInput.PlanUniqueIdentifier = "alert-notification-free"

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":        "795b53bb-a3f0-4769-adf0-26173282a975",
				"directory":            dirAssignmentInput.DirectoryId,
				"serviceName":          dirAssignmentInput.ServiceName,
				"servicePlanName":      dirAssignmentInput.ServicePlanName,
				"amount":               fmt.Sprintf("%d", dirAssignmentInput.Amount),
				"planUniqueIdentifier": dirAssignmentInput.PlanUniqueIdentifier,
				"distribute":           "false",
				"autoAssign":           "false",
				"autoDistributeAmount": "0",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.AssignToDirectory(context.TODO(), dirAssignmentInput)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_EnableInDirectory(t *testing.T) {
	command := "accounts/entitlement"

	directoryId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":   "795b53bb-a3f0-4769-adf0-26173282a975",
				"directory":       directoryId,
				"serviceName":     serviceName,
				"servicePlanName": planName,
				"enable":          "true",
				"distribute":      "false",
				"autoAssign":      "false",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.EnableInDirectory(context.TODO(), directoryId, serviceName, planName, false, false, "")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})

	t.Run("constructs the CLI params correctly with plan unique identifier", func(t *testing.T) {
		var srvCalled bool
		planUniqueIdentifier := "alert-notification-free"

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":        "795b53bb-a3f0-4769-adf0-26173282a975",
				"directory":            directoryId,
				"serviceName":          serviceName,
				"servicePlanName":      planName,
				"enable":               "true",
				"distribute":           "false",
				"autoAssign":           "false",
				"planUniqueIdentifier": planUniqueIdentifier,
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.EnableInDirectory(context.TODO(), directoryId, serviceName, planName, false, false, planUniqueIdentifier)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_DisableInDirectory(t *testing.T) {
	command := "accounts/entitlement"

	directoryId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionAssign, map[string]string{
				"globalAccount":   "795b53bb-a3f0-4769-adf0-26173282a975",
				"directory":       directoryId,
				"serviceName":     serviceName,
				"servicePlanName": planName,
				"enable":          "false",
				"distribute":      "false",
				"autoAssign":      "false",
			})
		}))
		defer srv.Close()

		res, err := uut.Accounts.Entitlement.DisableInDirectory(context.TODO(), directoryId, serviceName, planName, false, false, "")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_GetAssignedBySubaccount(t *testing.T) {
	command := "accounts/entitlement"

	subaccountId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionList, map[string]string{
				"directory":        "",
				"globalAccount":    "795b53bb-a3f0-4769-adf0-26173282a975",
				"subaccountFilter": subaccountId,
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.GetAssignedBySubaccount(context.TODO(), subaccountId, serviceName, planName, "", false, "", false)

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_GetEntitledByDirectory(t *testing.T) {
	command := "accounts/entitlement"

	directoryId := "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	serviceName := "alert-notification"
	planName := "free"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			assertCall(t, r, command, ActionList, map[string]string{
				"directory":     directoryId,
				"globalAccount": "795b53bb-a3f0-4769-adf0-26173282a975",
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.GetEntitledByDirectory(context.TODO(), directoryId, serviceName, planName, "")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_ListQuotasBySubaccount(t *testing.T) {
	command := "accounts/entitlement"

	t.Run("constructs the CLI params correctly", func(t *testing.T) {
		var srvCalled bool

		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srvCalled = true

			// Only the subaccount may be sent, otherwise the call is routed to the global account view
			assertCall(t, r, command, ActionList, map[string]string{
				"subaccount": "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f",
			})
		}))
		defer srv.Close()

		_, res, err := uut.Accounts.Entitlement.ListQuotasBySubaccount(context.TODO(), "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f")

		if assert.True(t, srvCalled) && assert.NoError(t, err) {
			assert.Equal(t, 200, res.StatusCode)
		}
	})
}

func TestAccountsEntitlementFacade_GetAssignedBySubaccount_SubaccountViewFallback(t *testing.T) {
	const subaccountId = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"

	// The global account view has the plan in the catalog, but no assignment record (legacy subaccount, issue #1814)
	centralResponse := `{"entitledServices":[{"name":"svc","displayName":"Service","servicePlans":[` +
		`{"name":"plan","displayName":"Plan","uniqueIdentifier":"svc-plan-a","category":"SERVICE"},` +
		`{"name":"plan","displayName":"Plan","uniqueIdentifier":"svc-plan-b","category":"SERVICE"}]}],"assignedServices":[]}`
	quotasResponse := `{"quotas":[{"service":"svc","plan":"plan","uniqueIdentifier":"NA","quota":3}]}`

	newFacade := func(quotaCalls *int) (*ClientFacade, func()) {
		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload struct {
				ParamValues map[string]string `json:"paramValues"`
			}
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))

			if _, isSubaccountView := payload.ParamValues["subaccount"]; isSubaccountView {
				*quotaCalls++
				_, _ = w.Write([]byte(quotasResponse))
				return
			}
			_, _ = w.Write([]byte(centralResponse))
		}))

		return uut, srv.Close
	}

	t.Run("returns a synthetic assignment taken from the catalog", func(t *testing.T) {
		var quotaCalls int
		uut, closeFn := newFacade(&quotaCalls)
		defer closeFn()

		res, _, err := uut.Accounts.Entitlement.GetAssignedBySubaccount(context.TODO(), subaccountId, "svc", "plan", "svc-plan-b", true, "", true)

		if assert.NoError(t, err) && assert.NotNil(t, res) {
			assert.True(t, res.Synthetic)
			assert.Equal(t, "svc-plan-b", res.Plan.UniqueIdentifier)
			assert.Equal(t, "SERVICE", res.Plan.Category)
			assert.Equal(t, float64(3), res.Assignment.Amount)
			assert.Equal(t, "OK", res.Assignment.EntityState)
			assert.Equal(t, subaccountId, res.Assignment.EntityId)
		}
	})

	t.Run("does not call the subaccount view if the fallback is disabled", func(t *testing.T) {
		var quotaCalls int
		uut, closeFn := newFacade(&quotaCalls)
		defer closeFn()

		res, _, err := uut.Accounts.Entitlement.GetAssignedBySubaccount(context.TODO(), subaccountId, "svc", "plan", "", true, "", false)

		assert.NoError(t, err)
		assert.Nil(t, res)
		assert.Equal(t, 0, quotaCalls)
	})

	t.Run("returns nothing if the plan is unknown to the catalog", func(t *testing.T) {
		var quotaCalls int
		uut, closeFn := newFacade(&quotaCalls)
		defer closeFn()

		res, _, err := uut.Accounts.Entitlement.GetAssignedBySubaccount(context.TODO(), subaccountId, "svc", "plan", "unknown-unique-identifier", true, "", true)

		assert.NoError(t, err)
		assert.Nil(t, res)
	})
}

func TestMergeSubaccountAssignments(t *testing.T) {
	const subaccountId = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"

	central := cis_entitlements.EntitledAndAssignedServicesResponseObject{
		AssignedServices: []cis_entitlements.AssignedServiceResponseObject{{
			Name: "assigned", DisplayName: "Assigned",
			ServicePlans: []cis_entitlements.AssignedServicePlanResponseObject{{
				Name: "plan", UniqueIdentifier: "assigned-plan",
				AssignmentInfo: []cis_entitlements.AssignedServicePlanSubaccountDto{
					{EntityType: "SUBACCOUNT", EntityId: subaccountId, Amount: 1, EntityState: "OK", ParentRemainingAmount: 4},
					{EntityType: "SUBACCOUNT", EntityId: "another-subaccount", Amount: 7},
				},
			}},
		}},
		EntitledServices: []cis_entitlements.EntitledServicesResponseObject{{
			Name: "catalog", DisplayName: "Catalog",
			ServicePlans: []cis_entitlements.ServicePlanResponseObject{{Name: "plan", DisplayName: "Plan", UniqueIdentifier: "catalog-plan", Category: "ELASTIC_SERVICE"}},
		}},
	}
	quotas := cis_entitlements.SubaccountQuotasResponseObject{Quotas: []cis_entitlements.SubaccountQuotaResponseObject{
		{Service: "assigned", Plan: "plan", UniqueIdentifier: "NA", Quota: 99},
		{Service: "catalog", Plan: "plan", UniqueIdentifier: "NA", Quota: 2},
		{Service: "local-only", Plan: "plan", UniqueIdentifier: "NA", Quota: 5},
	}}

	merged := MergeSubaccountAssignments(central, quotas, subaccountId)

	if !assert.Len(t, merged, 2) {
		return
	}

	t.Run("keeps the record of the global account view", func(t *testing.T) {
		assert.False(t, merged[0].Synthetic)
		assert.Equal(t, float64(1), merged[0].Assignment.Amount) // not the quota of the subaccount view
		assert.Equal(t, float64(4), merged[0].Assignment.ParentRemainingAmount)
	})

	t.Run("derives a missing assignment from the catalog", func(t *testing.T) {
		assert.True(t, merged[1].Synthetic)
		assert.Equal(t, "Catalog", merged[1].Service.DisplayName)
		assert.Equal(t, "catalog-plan", merged[1].Plan.UniqueIdentifier)
		assert.Equal(t, "ELASTIC_SERVICE", merged[1].Plan.Category)
		assert.Equal(t, float64(2), merged[1].Assignment.Amount)
		assert.Equal(t, float64(0), merged[1].Assignment.ParentRemainingAmount)
	})

	t.Run("skips platform-internal plans that are unknown to the catalog", func(t *testing.T) {
		for _, m := range merged {
			assert.NotEqual(t, "local-only", m.Service.Name)
		}
	})
}

func TestMergeSubaccountAssignments_LegacySubaccount(t *testing.T) {
	const subaccountId = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"

	// Shape of the customer data of issue #1814: 29 quotas in the subaccount view, 3 assignment records in the global account view,
	// 29 plans in the catalog (APPLICATION_RUNTIME/MEMORY three times, the assigned one is "applicationruntime").
	type planKey struct{ service, plan string }
	assignedKeys := []planKey{{"APPLICATION_RUNTIME", "MEMORY"}, {"cis", "central"}, {"cloudfoundry", "standard"}}
	otherKeys := make([]planKey, 0, 26)
	for i := range 26 {
		otherKeys = append(otherKeys, planKey{fmt.Sprintf("service-%d", i), "plan"})
	}

	var central cis_entitlements.EntitledAndAssignedServicesResponseObject
	var quotas cis_entitlements.SubaccountQuotasResponseObject

	for _, k := range assignedKeys {
		central.AssignedServices = append(central.AssignedServices, cis_entitlements.AssignedServiceResponseObject{
			Name: k.service,
			ServicePlans: []cis_entitlements.AssignedServicePlanResponseObject{{
				Name:             k.plan,
				UniqueIdentifier: map[bool]string{true: "applicationruntime", false: k.service + "-" + k.plan}[k.service == "APPLICATION_RUNTIME"],
				AssignmentInfo:   []cis_entitlements.AssignedServicePlanSubaccountDto{{EntityType: "SUBACCOUNT", EntityId: subaccountId, Amount: 1}},
			}},
		})
	}
	for _, k := range append(append([]planKey{}, assignedKeys...), otherKeys...) {
		quotas.Quotas = append(quotas.Quotas, cis_entitlements.SubaccountQuotaResponseObject{Service: k.service, Plan: k.plan, UniqueIdentifier: "NA", Quota: 1})
	}
	for _, k := range append(append([]planKey{}, assignedKeys...), otherKeys...) {
		ids := []string{k.service + "-" + k.plan}
		if k.service == "APPLICATION_RUNTIME" {
			ids = []string{"8005899", "8005780", "applicationruntime"}
		}
		var plans []cis_entitlements.ServicePlanResponseObject
		for _, id := range ids {
			plans = append(plans, cis_entitlements.ServicePlanResponseObject{Name: k.plan, UniqueIdentifier: id})
		}
		central.EntitledServices = append(central.EntitledServices, cis_entitlements.EntitledServicesResponseObject{Name: k.service, ServicePlans: plans})
	}

	// A regular subaccount also lists platform-internal plans that are not in the catalog: they must not show up
	quotas.Quotas = append(quotas.Quotas,
		cis_entitlements.SubaccountQuotaResponseObject{Service: "metering-service", Plan: "default", UniqueIdentifier: "NA", Quota: 1},
		cis_entitlements.SubaccountQuotaResponseObject{Service: "saas-registry", Plan: "service", UniqueIdentifier: "NA", Quota: 1},
	)

	merged := MergeSubaccountAssignments(central, quotas, subaccountId)

	if !assert.Len(t, merged, 29) {
		return
	}

	synthetic := 0
	for _, m := range merged {
		assert.NotEmpty(t, m.Plan.UniqueIdentifier, "%s/%s", m.Service.Name, m.Plan.Name)
		if m.Synthetic {
			synthetic++
		}
		if m.Service.Name == "APPLICATION_RUNTIME" {
			assert.False(t, m.Synthetic)
			assert.Equal(t, "applicationruntime", m.Plan.UniqueIdentifier)
		}
	}
	assert.Equal(t, 26, synthetic)
}

func TestMergeSubaccountAssignments_AmbiguousCatalogPlan(t *testing.T) {
	central := cis_entitlements.EntitledAndAssignedServicesResponseObject{
		EntitledServices: []cis_entitlements.EntitledServicesResponseObject{{
			Name: "svc", DisplayName: "Service",
			ServicePlans: []cis_entitlements.ServicePlanResponseObject{
				{Name: "plan", DisplayName: "Plan", UniqueIdentifier: "first", Category: "SERVICE"},
				{Name: "plan", DisplayName: "Plan", UniqueIdentifier: "second", Category: "SERVICE"},
			},
		}},
	}
	quotas := cis_entitlements.SubaccountQuotasResponseObject{Quotas: []cis_entitlements.SubaccountQuotaResponseObject{{Service: "svc", Plan: "plan", Quota: 2}}}

	merged := MergeSubaccountAssignments(central, quotas, "sub")

	if assert.Len(t, merged, 1) {
		assert.True(t, merged[0].Synthetic)
		assert.Equal(t, "Service", merged[0].Service.DisplayName)
		assert.Empty(t, merged[0].Plan.UniqueIdentifier) // not guessed
		assert.Equal(t, float64(2), merged[0].Assignment.Amount)
	}
}

func TestFindSubaccountAssignment(t *testing.T) {
	plan := cis_entitlements.AssignedServicePlanResponseObject{AssignmentInfo: []cis_entitlements.AssignedServicePlanSubaccountDto{
		{EntityType: "DIRECTORY", EntityId: "sub", Amount: 1},
		{EntityType: "SUBACCOUNT", EntityId: "other", Amount: 2},
		{EntityType: "SUBACCOUNT", EntityId: "sub", Amount: 3},
	}}

	t.Run("returns the assignment of the subaccount", func(t *testing.T) {
		res := FindSubaccountAssignment(plan, "sub")

		if assert.NotNil(t, res) {
			assert.Equal(t, float64(3), res.Amount) // not the directory record with the same id
		}
	})

	t.Run("returns nil if the plan is not assigned to the subaccount", func(t *testing.T) {
		assert.Nil(t, FindSubaccountAssignment(plan, "unknown"))
		assert.Nil(t, FindSubaccountAssignment(cis_entitlements.AssignedServicePlanResponseObject{}, "sub"))
	})
}

func TestAccountsEntitlementFacade_ListAssignmentsBySubaccount(t *testing.T) {
	const subaccountId = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	const directoryId = "9bca3a50-883a-40a0-8231-ecbf37fac29c"

	centralResponse := `{"entitledServices":[{"name":"svc","displayName":"Service","servicePlans":[{"name":"plan","displayName":"Plan","uniqueIdentifier":"svc-plan","category":"SERVICE"}]}],` +
		`"assignedServices":[{"name":"assigned","servicePlans":[{"name":"plan","uniqueIdentifier":"assigned-plan","assignmentInfo":[{"entityType":"SUBACCOUNT","entityId":"` + subaccountId + `","amount":1,"entityState":"OK"}]}]}]}`
	quotasResponse := `{"quotas":[{"service":"assigned","plan":"plan","quota":9},{"service":"svc","plan":"plan","quota":3},{"service":"metering-service","plan":"default","quota":1}]}`

	newFacade := func(globalParams *map[string]string, status int) (*ClientFacade, func()) {
		uut, srv := prepareClientFacadeForTest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload struct {
				ParamValues map[string]string `json:"paramValues"`
			}
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))

			if _, isSubaccountView := payload.ParamValues["subaccount"]; isSubaccountView {
				w.WriteHeader(status)
				if status == http.StatusOK {
					_, _ = w.Write([]byte(quotasResponse))
				}
				return
			}

			*globalParams = payload.ParamValues
			_, _ = w.Write([]byte(centralResponse))
		}))

		return uut, srv.Close
	}

	t.Run("merges both views for a global account parent", func(t *testing.T) {
		var globalParams map[string]string
		uut, closeFn := newFacade(&globalParams, http.StatusOK)
		defer closeFn()

		central, merged, _, err := uut.Accounts.Entitlement.ListAssignmentsBySubaccount(context.TODO(), subaccountId, true, "")

		if assert.NoError(t, err) && assert.Len(t, merged, 2) {
			assert.NotContains(t, globalParams, "directory")
			assert.Equal(t, subaccountId, globalParams["subaccountFilter"])
			assert.Len(t, central.EntitledServices, 1)

			assert.False(t, merged[0].Synthetic)
			assert.Equal(t, float64(1), merged[0].Assignment.Amount)
			assert.True(t, merged[1].Synthetic)
			assert.Equal(t, "svc-plan", merged[1].Plan.UniqueIdentifier)
			assert.Equal(t, float64(3), merged[1].Assignment.Amount)
		}
	})

	t.Run("uses the directory for the global account view of a directory parent", func(t *testing.T) {
		var globalParams map[string]string
		uut, closeFn := newFacade(&globalParams, http.StatusOK)
		defer closeFn()

		_, merged, _, err := uut.Accounts.Entitlement.ListAssignmentsBySubaccount(context.TODO(), subaccountId, false, directoryId)

		if assert.NoError(t, err) {
			assert.Len(t, merged, 2)
			assert.Equal(t, directoryId, globalParams["directory"])
		}
	})

	t.Run("returns the error of the subaccount view", func(t *testing.T) {
		var globalParams map[string]string
		uut, closeFn := newFacade(&globalParams, http.StatusForbidden)
		defer closeFn()

		_, merged, _, err := uut.Accounts.Entitlement.ListAssignmentsBySubaccount(context.TODO(), subaccountId, true, "")

		assert.Error(t, err)
		assert.Nil(t, merged)
	})
}
