package functions

import "github.com/hashicorp/terraform-plugin-framework/function"

// All returns all provider function constructors.
func All() []func() function.Function {
	return []func() function.Function{
		NewExtractCfApiUrlFunction,
		NewExtractCfOrgIdFunction,
		NewExtractKymaApiServerUrlFunction,
		NewExtractKymaKubeconfigUrlFunction,
		NewDownloadKymaKubeconfigFunction,
	}
}
