package ephemeral

import "github.com/hashicorp/terraform-plugin-framework/ephemeral"

// All returns all ephemeral resource constructors registered in the provider.
func All() []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		NewSubaccountServiceBindingCredentialsEphemeral,
	}
}
