package actions

import "github.com/hashicorp/terraform-plugin-framework/action"

// All returns all action constructors registered in the provider.
func All() []func() action.Action {
	return []func() action.Action{
		NewRestoreSubaccountAction,
		NewAddMeAsSubaccountAdminAction,
		NewUpdateGlobalAccountAction,
	}
}
