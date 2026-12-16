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

	if !assert.Len(t, merged, 3) {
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

	t.Run("shows plans that exist only in the subaccount view with their own names", func(t *testing.T) {
		assert.True(t, merged[2].Synthetic)
		assert.Equal(t, "local-only", merged[2].Service.DisplayName)
		assert.Equal(t, "plan", merged[2].Plan.DisplayName)
		assert.Empty(t, merged[2].Plan.UniqueIdentifier) // "NA" is not a real identifier
		assert.Empty(t, merged[2].Plan.Category)
		assert.Equal(t, float64(5), merged[2].Assignment.Amount)
	})
}
