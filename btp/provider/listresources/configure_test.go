package listresources_test

import (
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	btpprovider "github.com/SAP/terraform-provider-btp/btp/provider"
)

func getProviders(httpClient *http.Client) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"btp": providerserver.NewProtocol6WithError(btpprovider.NewWithBetaFeatures(httpClient)),
	}
}
