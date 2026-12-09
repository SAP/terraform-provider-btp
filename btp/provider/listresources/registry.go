package listresources

import "github.com/hashicorp/terraform-plugin-framework/list"

// All returns all list resource constructors registered in the provider.
func All() []func() list.ListResource {
	return []func() list.ListResource{
		NewGlobalaccountRoleListResource,
		NewGlobalaccountResourceProviderListResource,
		NewGlobalaccountRoleCollectionListResource,
		NewDirectoryEntitlementListResource,
		NewDirectoryRoleCollectionListResource,
		NewSubaccountServiceBrokerListResource,
		NewSubaccountServiceInstanceListResource,
		NewSubaccountEnvironmentInstanceListResource,
		NewSubaccountListResource,
		NewGlobalaccountTrustConfigurationListResource,
		NewSubaccountTrustConfigurationListResource,
		NewSubaccountServiceBindingListResource,
		NewSubaccountSecuritySettingsListResource,
		NewGlobalaccountSecuritySettingsListResource,
		NewDirectoryListResource,
		NewDirectoryRoleListResource,
		NewSubaccountDestinationGenericListResource,
		NewSubaccountSubscriptionListResource,
		NewSubaccountRoleCollectionListResource,
		NewSubaccountRoleListResource,
		NewSubaccountDestinationFragmentListResource,
		NewSubaccountEntitlementListResource,
		NewSubaccountRoleCollectionRoleListResource,
		NewSubaccountRoleCollectionBaseListResource,
		NewSubaccountRoleCollectionAssignmentListResource,
	}
}
