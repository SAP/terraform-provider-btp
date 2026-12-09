package resources

import "github.com/hashicorp/terraform-plugin-framework/resource"

// All returns all resource constructors.
func All() []func() resource.Resource {
	return []func() resource.Resource{
		NewDirectoryApiCredentialResource,
		NewDirectoryEntitlementResource,
		NewDirectoryResource,
		NewDirectoryRoleCollectionResource,
		NewDirectoryRoleResource,
		NewDirectoryRoleCollectionAssignmentResource,
		NewDisasterRecoverySubaccountPairResource,
		NewGlobalaccountApiCredentialResource,
		NewGlobalaccountResourceProviderResource,
		NewGlobalaccountRoleResource,
		NewGlobalaccountRoleCollectionResource,
		NewGlobalaccountRoleCollectionAssignmentResource,
		NewGlobalaccountSecuritySettingsResource,
		NewGlobalaccountTrustConfigurationResource,
		NewSubaccountApiCredentialResource,
		NewSubaccountDestinationCertificateResource,
		NewSubaccountDestinationFragmentResource,
		NewSubaccountDestinationGenericResource,
		NewSubaccountDestinationResource,
		NewSubaccountEntitlementResource,
		NewSubaccountEnvironmentInstanceResource,
		NewSubaccountResource,
		NewSubaccountRoleCollectionAssignmentResource,
		NewSubaccountRoleCollectionBaseResource,
		NewSubaccountRoleCollectionResource,
		NewSubaccountRoleCollectionRoleResource,
		NewSubaccountRoleResource,
		NewSubaccountSecuritySettingsResource,
		NewSubaccountServiceBindingResource,
		NewSubaccountServiceBindingWoCredentialsResource,
		NewSubaccountServiceBrokerResource,
		NewSubaccountServiceInstanceResource,
		NewSubaccountSubscriptionResource,
		NewSubaccountTrustConfigurationResource,
	}
}
