package btpcli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/cis_entitlements"
)

const (
	subaccountEntityType = "SUBACCOUNT"
	directoryEntityType  = "DIRECTORY"
)

type DirectoryAssignmentInput struct {
	DirectoryId          string
	ServiceName          string
	ServicePlanName      string
	PlanUniqueIdentifier string
	Amount               int
	Distribute           bool
	AutoAssign           bool
	AutoDistributeAmount int
}

func newAccountsEntitlementFacade(cliClient *v2Client) accountsEntitlementFacade {
	return accountsEntitlementFacade{cliClient: cliClient}
}

type accountsEntitlementFacade struct {
	cliClient *v2Client
}

func (f *accountsEntitlementFacade) getCommand() string {
	return "accounts/entitlement"
}

func (f *accountsEntitlementFacade) ListByGlobalAccount(ctx context.Context) (cis_entitlements.EntitledAndAssignedServicesResponseObject, CommandResponse, error) {
	return doExecute[cis_entitlements.EntitledAndAssignedServicesResponseObject](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"globalAccount": f.cliClient.GetGlobalAccountSubdomain(),
	}))
}

func (f *accountsEntitlementFacade) ListBySubaccount(ctx context.Context, subaccountId string) (cis_entitlements.EntitledAndAssignedServicesResponseObject, CommandResponse, error) {
	return doExecute[cis_entitlements.EntitledAndAssignedServicesResponseObject](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"globalAccount":    f.cliClient.GetGlobalAccountSubdomain(),
		"subaccountFilter": subaccountId,
	}))
}

func (f *accountsEntitlementFacade) ListBySubaccountWithDirectoryParent(ctx context.Context, subaccountId string, directoryId string) (cis_entitlements.EntitledAndAssignedServicesResponseObject, CommandResponse, error) {
	return doExecute[cis_entitlements.EntitledAndAssignedServicesResponseObject](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"globalAccount":    f.cliClient.GetGlobalAccountSubdomain(),
		"subaccountFilter": subaccountId,
		"directory":        directoryId,
	}))
}

// ListQuotasBySubaccount reads the quotas of a subaccount from the subaccount view of the CLI server.
//
// Background (issue #1814): for some legacy subaccounts the global account view used by ListBySubaccount
// (CLI backend "directory-entitlements") only returns a part of the assignment records. The subaccount view
// (CLI backend "entitlements-subaccount") is complete, but has a different and much poorer response shape,
// see SubaccountQuotasResponseObject. It is therefore only used to find assignments that are missing in
// the global account view, never as the primary source.
//
// Only the "subaccount" parameter must be sent: the command constraint is "ONE OF subaccount, (directory OR globalAccount)",
// sending the global account or a directory would route the call to the global account view again.
func (f *accountsEntitlementFacade) ListQuotasBySubaccount(ctx context.Context, subaccountId string) (cis_entitlements.SubaccountQuotasResponseObject, CommandResponse, error) {
	return doExecute[cis_entitlements.SubaccountQuotasResponseObject](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"subaccount": subaccountId,
	}))
}

// ListAssignmentsBySubaccount returns all assignments of a subaccount: the records of the global account view plus
// the assignments that exist only in the subaccount view (see ListQuotasBySubaccount and MergeSubaccountAssignments).
// The global account response is returned as well, as it contains the catalog ("EntitledServices") with the plan descriptions.
func (f *accountsEntitlementFacade) ListAssignmentsBySubaccount(ctx context.Context, subaccountId string, isParentGlobalAccount bool, parentId string) (cis_entitlements.EntitledAndAssignedServicesResponseObject, []UnfoldedAssignment, CommandResponse, error) {
	cliRes, comRes, err := f.listBySubaccountOfParent(ctx, subaccountId, isParentGlobalAccount, parentId)
	if err != nil {
		return cliRes, nil, comRes, err
	}

	quotas, comRes, err := f.ListQuotasBySubaccount(ctx, subaccountId)
	if err != nil {
		return cliRes, nil, comRes, err
	}

	return cliRes, MergeSubaccountAssignments(cliRes, quotas, subaccountId), comRes, nil
}

func (f *accountsEntitlementFacade) listBySubaccountOfParent(ctx context.Context, subaccountId string, isParentGlobalAccount bool, parentId string) (cis_entitlements.EntitledAndAssignedServicesResponseObject, CommandResponse, error) {
	if isParentGlobalAccount {
		return f.ListBySubaccount(ctx, subaccountId)
	}

	return f.ListBySubaccountWithDirectoryParent(ctx, subaccountId, parentId)
}

func (f *accountsEntitlementFacade) ListByDirectory(ctx context.Context, directoryId string) (cis_entitlements.EntitledAndAssignedServicesResponseObject, CommandResponse, error) {
	return doExecute[cis_entitlements.EntitledAndAssignedServicesResponseObject](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"globalAccount": f.cliClient.GetGlobalAccountSubdomain(),
		"directory":     directoryId,
	}))
}

func (f *accountsEntitlementFacade) FilterBySubaccount(ctx context.Context, subaccountID string) (cis_entitlements.EntitledAndAssignedServicesResponseObject, CommandResponse, error) {
	return doExecute[cis_entitlements.EntitledAndAssignedServicesResponseObject](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"globalAccount":    f.cliClient.GetGlobalAccountSubdomain(),
		"subaccountFilter": subaccountID,
	}))
}

func (f *accountsEntitlementFacade) AssignToSubaccount(ctx context.Context, directoryId string, subaccountId string, serviceName string, servicePlanName string, planUniqueIdentifier string, amount int) (CommandResponse, error) {

	params := map[string]string{
		"globalAccount":   f.cliClient.GetGlobalAccountSubdomain(),
		"subaccount":      subaccountId,
		"serviceName":     serviceName,
		"servicePlanName": servicePlanName,
		"amount":          fmt.Sprintf("%d", amount),
	}

	if len(directoryId) > 0 {
		params["directoryID"] = directoryId
	}

	if planUniqueIdentifier != "" {
		params["planUniqueIdentifier"] = planUniqueIdentifier
	}
	_, res, err := doExecute[cis_entitlements.EntitlementAssignmentResponseObject](f.cliClient, ctx, NewAssignRequest(f.getCommand(), params))

	return res, err
}

func (f *accountsEntitlementFacade) EnableInSubaccount(ctx context.Context, directoryId string, subaccountId string, serviceName string, servicePlanName string, planUniqueIdentifier string) (CommandResponse, error) {

	params := map[string]string{
		"globalAccount":   f.cliClient.GetGlobalAccountSubdomain(),
		"subaccount":      subaccountId,
		"serviceName":     serviceName,
		"servicePlanName": servicePlanName,
		"enable":          "true",
	}

	if len(directoryId) > 0 {
		params["directoryID"] = directoryId
	}

	if planUniqueIdentifier != "" {
		params["planUniqueIdentifier"] = planUniqueIdentifier
	}

	_, res, err := doExecute[cis_entitlements.EntitlementAssignmentResponseObject](f.cliClient, ctx, NewAssignRequest(f.getCommand(), params))
	return res, err
}

func (f *accountsEntitlementFacade) DisableInSubaccount(ctx context.Context, directoryId string, subaccountId string, serviceName string, servicePlanName string, planUniqueIdentifier string) (CommandResponse, error) {

	params := map[string]string{
		"globalAccount":   f.cliClient.GetGlobalAccountSubdomain(),
		"subaccount":      subaccountId,
		"serviceName":     serviceName,
		"servicePlanName": servicePlanName,
		"enable":          "false",
	}

	if len(directoryId) > 0 {
		params["directoryID"] = directoryId
	}

	if planUniqueIdentifier != "" {
		params["planUniqueIdentifier"] = planUniqueIdentifier
	}

	_, res, err := doExecute[cis_entitlements.EntitlementAssignmentResponseObject](f.cliClient, ctx, NewAssignRequest(f.getCommand(), params))

	return res, err
}

type UnfoldedAssignment struct {
	Service    cis_entitlements.AssignedServiceResponseObject
	Plan       cis_entitlements.AssignedServicePlanResponseObject
	Assignment cis_entitlements.AssignedServicePlanSubaccountDto
	// Synthetic is true if there is no assignment record in the global account view for this plan and the
	// assignment was derived from the subaccount view instead (see ListQuotasBySubaccount).
	// Such an assignment has no state, no dates and no remaining quota of the parent.
	Synthetic bool
}

type UnfoldedEntitlement struct {
	Service cis_entitlements.EntitledServicesResponseObject
	Plan    cis_entitlements.ServicePlanResponseObject
}

// GetAssignedBySubaccount returns the assignment of a plan to a subaccount.
//
// The global account view is the primary source as it contains the state and the dates of the assignment.
// If it has no assignment record and useSubaccountViewFallback is set, the subaccount view is consulted (issue #1814):
// legacy subaccounts can lack assignment records in the global account view although the plan is assigned.
// In that case a synthetic assignment is returned (UnfoldedAssignment.Synthetic), provided the plan is part of the catalog
// of the global account response. Plans that are unknown to the catalog are not returned, as they cannot be mapped to a
// complete resource (e.g. no unique identifier).
//
// Limitation: the subaccount view has no unique identifiers (always "NA"). If several plans share the same name, it cannot
// be told which of them is assigned, the fallback then relies on the plan name only.
func (f *accountsEntitlementFacade) GetAssignedBySubaccount(ctx context.Context, subaccountId, serviceName string, servicePlanName string, planUniqueIdentifier string, isParentGlobalAccount bool, parentId string, useSubaccountViewFallback bool) (*UnfoldedAssignment, CommandResponse, error) {
	cliRes, comRes, err := f.listBySubaccountOfParent(ctx, subaccountId, isParentGlobalAccount, parentId)
	if err != nil {
		return nil, comRes, err
	}

	for _, assignedService := range cliRes.AssignedServices {
		if assignedService.Name != serviceName {
			continue
		}

		servicePlan, assignment := f.searchPlansAndAssignments(assignedService.ServicePlans, servicePlanName, planUniqueIdentifier, subaccountEntityType, subaccountId)
		if assignment != nil {
			return &UnfoldedAssignment{
				Service:    assignedService,
				Plan:       *servicePlan,
				Assignment: *assignment,
			}, comRes, nil
		}
	}

	if !useSubaccountViewFallback {
		return nil, comRes, nil
	}

	quotas, comRes, err := f.ListQuotasBySubaccount(ctx, subaccountId)
	if err != nil {
		return nil, comRes, err
	}

	for _, quota := range quotas.Quotas {
		if quota.Service != serviceName || quota.Plan != servicePlanName {
			continue
		}

		// The unique identifier is checked against the catalog, not against the quota (which only contains "NA")
		if assignment := syntheticAssignmentFromCatalog(cliRes.EntitledServices, quota, subaccountId, planUniqueIdentifier); assignment != nil {
			return assignment, comRes, nil
		}
	}

	return nil, comRes, nil
}

// MergeSubaccountAssignments combines the global account view and the subaccount view of a subaccount (issue #1814).
//
//  1. All assignment records of the subaccount in the global account view are taken as they are.
//  2. Every quota of the subaccount view that has no such record is added as synthetic assignment, with the names,
//     the category and the unique identifier taken from the catalog of the global account view ("EntitledServices").
//     Quotas whose plan is not part of the catalog are skipped: the subaccount view also lists platform-internal plans
//     (e.g. metering-service, lps-service, saas-registry) that every subaccount has, that are not entitlements and that
//     cannot be managed (no unique identifier, category or description).
//
// The quota of a synthetic assignment is the quota of the subaccount view. The remaining quota of the parent is unknown.
func MergeSubaccountAssignments(central cis_entitlements.EntitledAndAssignedServicesResponseObject, quotas cis_entitlements.SubaccountQuotasResponseObject, subaccountId string) []UnfoldedAssignment {
	var merged []UnfoldedAssignment
	covered := map[string]bool{}

	for _, service := range central.AssignedServices {
		for _, plan := range service.ServicePlans {
			if assignment := FindSubaccountAssignment(plan, subaccountId); assignment != nil {
				merged = append(merged, UnfoldedAssignment{Service: service, Plan: plan, Assignment: *assignment})
				covered[service.Name+":"+plan.Name] = true
			}
		}
	}

	for _, quota := range quotas.Quotas {
		if covered[quota.Service+":"+quota.Plan] {
			continue
		}
		covered[quota.Service+":"+quota.Plan] = true

		if assignment := syntheticAssignmentFromCatalog(central.EntitledServices, quota, subaccountId, ""); assignment != nil {
			merged = append(merged, *assignment)
		}
	}

	return merged
}

// syntheticAssignmentFromCatalog builds an assignment for a quota of the subaccount view from the plan in the catalog
// of the global account view. It returns nil if the catalog does not contain the plan (with the given unique identifier, if any).
// If no unique identifier is given and the catalog has several plans with the same service and plan name, the plan
// can't be told apart: the names are taken from the first match, but the unique identifier and category stay empty
// instead of guessing.
func syntheticAssignmentFromCatalog(catalog []cis_entitlements.EntitledServicesResponseObject, quota cis_entitlements.SubaccountQuotaResponseObject, subaccountId string, planUniqueIdentifier string) *UnfoldedAssignment {
	var result *UnfoldedAssignment
	matches := 0

	for _, entitledService := range catalog {
		if entitledService.Name != quota.Service {
			continue
		}

		for _, plan := range entitledService.ServicePlans {
			if plan.Name != quota.Plan {
				continue
			}
			if planUniqueIdentifier != "" && plan.UniqueIdentifier != planUniqueIdentifier {
				continue
			}

			matches++
			if result != nil {
				continue
			}

			result = &UnfoldedAssignment{
				Service: cis_entitlements.AssignedServiceResponseObject{Name: entitledService.Name, DisplayName: entitledService.DisplayName},
				Plan: cis_entitlements.AssignedServicePlanResponseObject{
					Name:             plan.Name,
					DisplayName:      plan.DisplayName,
					UniqueIdentifier: plan.UniqueIdentifier,
					Category:         plan.Category,
					Unlimited:        plan.Unlimited,
				},
				Assignment: syntheticAssignmentDto(quota, subaccountId),
				Synthetic:  true,
			}
		}
	}

	if matches > 1 {
		result.Plan.UniqueIdentifier = ""
		result.Plan.Category = ""
	}

	return result
}

// syntheticAssignmentDto describes the assignment of a quota of the subaccount view. The state is "OK" because the
// subaccount view only lists quotas that are effective; the remaining quota of the parent and the dates are unknown.
func syntheticAssignmentDto(quota cis_entitlements.SubaccountQuotaResponseObject, subaccountId string) cis_entitlements.AssignedServicePlanSubaccountDto {
	return cis_entitlements.AssignedServicePlanSubaccountDto{
		Amount:      quota.Quota,
		EntityId:    subaccountId,
		EntityType:  subaccountEntityType,
		EntityState: cis_entitlements.StateOK,
	}
}

// FindSubaccountAssignment returns the assignment of the plan to the given subaccount, or nil if the plan is not assigned to it.
func FindSubaccountAssignment(plan cis_entitlements.AssignedServicePlanResponseObject, subaccountID string) *cis_entitlements.AssignedServicePlanSubaccountDto {
	for _, assignment := range plan.AssignmentInfo {
		if assignment.EntityType == subaccountEntityType && assignment.EntityId == subaccountID {
			return &assignment
		}
	}

	return nil
}

func (f *accountsEntitlementFacade) searchPlansAndAssignments(servicePlans []cis_entitlements.AssignedServicePlanResponseObject, servicePlanName string, planUniqueIdentifier string, entityType string, entityId string) (*cis_entitlements.AssignedServicePlanResponseObject, *cis_entitlements.AssignedServicePlanSubaccountDto) {
	for _, servicePlan := range servicePlans {
		if servicePlan.Name != servicePlanName {
			continue
		}
		if planUniqueIdentifier != "" && servicePlan.UniqueIdentifier != planUniqueIdentifier {
			continue
		}

		for _, assignment := range servicePlan.AssignmentInfo {
			if assignment.EntityType == entityType && assignment.EntityId == entityId {
				return &servicePlan, &assignment
			}
		}
	}
	return nil, nil
}

func (f *accountsEntitlementFacade) searchPlansForEntitlement(servicePlans []cis_entitlements.ServicePlanResponseObject, servicePlanName string, planUniqueIdentifier string, entityType string, entityId string) *cis_entitlements.ServicePlanResponseObject {
	for _, servicePlan := range servicePlans {
		if servicePlan.Name != servicePlanName {
			continue
		}
		if planUniqueIdentifier != "" && servicePlan.UniqueIdentifier != planUniqueIdentifier {
			continue
		}
		return &servicePlan
	}
	return nil
}

func (f *accountsEntitlementFacade) AssignToDirectory(ctx context.Context, dirAssignmentInput DirectoryAssignmentInput) (CommandResponse, error) {
	params := map[string]string{
		"globalAccount":        f.cliClient.GetGlobalAccountSubdomain(),
		"directory":            dirAssignmentInput.DirectoryId,
		"serviceName":          dirAssignmentInput.ServiceName,
		"servicePlanName":      dirAssignmentInput.ServicePlanName,
		"amount":               fmt.Sprintf("%d", dirAssignmentInput.Amount),
		"distribute":           strconv.FormatBool(dirAssignmentInput.Distribute),
		"autoAssign":           strconv.FormatBool(dirAssignmentInput.AutoAssign),
		"autoDistributeAmount": fmt.Sprintf("%d", dirAssignmentInput.AutoDistributeAmount),
	}

	if dirAssignmentInput.PlanUniqueIdentifier != "" {
		params["planUniqueIdentifier"] = dirAssignmentInput.PlanUniqueIdentifier
	}

	_, res, err := doExecute[cis_entitlements.EntitlementAssignmentResponseObject](f.cliClient, ctx, NewAssignRequest(f.getCommand(), params))
	return res, err
}

func (f *accountsEntitlementFacade) EnableInDirectory(ctx context.Context, directoryId string, serviceName string, servicePlanName string, distribute bool, autoAssign bool, planUniqueIdentifier string) (CommandResponse, error) {
	params := map[string]string{
		"globalAccount":   f.cliClient.GetGlobalAccountSubdomain(),
		"directory":       directoryId,
		"serviceName":     serviceName,
		"servicePlanName": servicePlanName,
		"enable":          "true",
		"distribute":      strconv.FormatBool(distribute),
		"autoAssign":      strconv.FormatBool(autoAssign),
	}
	if planUniqueIdentifier != "" {
		params["planUniqueIdentifier"] = planUniqueIdentifier
	}

	_, res, err := doExecute[cis_entitlements.EntitlementAssignmentResponseObject](f.cliClient, ctx, NewAssignRequest(f.getCommand(), params))
	return res, err
}

func (f *accountsEntitlementFacade) DisableInDirectory(ctx context.Context, directoryId string, serviceName string, servicePlanName string, distribute bool, autoAssign bool, planUniqueIdentifier string) (CommandResponse, error) {
	params := map[string]string{
		"globalAccount":   f.cliClient.GetGlobalAccountSubdomain(),
		"directory":       directoryId,
		"serviceName":     serviceName,
		"servicePlanName": servicePlanName,
		"enable":          "false",
		"distribute":      strconv.FormatBool(distribute),
		"autoAssign":      strconv.FormatBool(autoAssign),
	}

	if planUniqueIdentifier != "" {
		params["planUniqueIdentifier"] = planUniqueIdentifier
	}

	_, res, err := doExecute[cis_entitlements.EntitlementAssignmentResponseObject](f.cliClient, ctx, NewAssignRequest(f.getCommand(), params))

	return res, err
}

func (f *accountsEntitlementFacade) GetEntitledByDirectory(ctx context.Context, directoryId, serviceName string, servicePlanName string, planUniqueIdentifier string) (*UnfoldedEntitlement, CommandResponse, error) {
	cliRes, comRes, err := f.ListByDirectory(ctx, directoryId)

	if err != nil {
		return nil, comRes, err
	}

	for _, entitledService := range cliRes.EntitledServices {
		if entitledService.Name != serviceName {
			continue
		}

		servicePlan := f.searchPlansForEntitlement(entitledService.ServicePlans, servicePlanName, planUniqueIdentifier, directoryEntityType, directoryId)
		if servicePlan != nil {
			return &UnfoldedEntitlement{
				Service: entitledService,
				Plan:    *servicePlan,
			}, comRes, nil
		}
	}

	return nil, comRes, nil
}

func (f *accountsEntitlementFacade) GetEntitledBySubaccount(ctx context.Context, subaccountId, serviceName string, servicePlanName string, planUniqueIdentifier string) (*UnfoldedEntitlement, CommandResponse, error) {
	cliRes, comRes, err := f.FilterBySubaccount(ctx, subaccountId)

	if err != nil {
		return nil, comRes, err
	}

	for _, entitledService := range cliRes.EntitledServices {
		if entitledService.Name != serviceName {
			continue
		}

		servicePlan := f.searchPlansForEntitlement(entitledService.ServicePlans, servicePlanName, planUniqueIdentifier, subaccountEntityType, subaccountId)
		if servicePlan != nil {
			return &UnfoldedEntitlement{
				Service: entitledService,
				Plan:    *servicePlan,
			}, comRes, nil
		}
	}

	return nil, comRes, nil
}
