package cis_entitlements

// SubaccountQuotasResponseObject is the response of the subaccount view of the entitlements command
// (CLI server backend "entitlements-subaccount", requested with the "subaccount" parameter only).
//
// It has a different shape than EntitledAndAssignedServicesResponseObject: a flat list of the quotas
// of a subaccount without display names, descriptions, categories, unique identifiers (always "NA"),
// remaining quotas or assignment states.
type SubaccountQuotasResponseObject struct {
	Quotas []SubaccountQuotaResponseObject `json:"quotas,omitempty"`
}

type SubaccountQuotaResponseObject struct {
	// The name of the service.
	Service string `json:"service,omitempty"`
	// The name of the service plan.
	Plan string `json:"plan,omitempty"`
	// Always "NA" in this view, i.e. it cannot be used to tell plans with the same name apart.
	UniqueIdentifier string `json:"uniqueIdentifier,omitempty"`
	// The quota assigned to the subaccount.
	Quota              float64 `json:"quota,omitempty"`
	Unlimited          bool    `json:"unlimited,omitempty"`
	ProvisioningMethod string  `json:"provisioningMethod,omitempty"`
	ServiceCategory    string  `json:"serviceCategory,omitempty"`
}
