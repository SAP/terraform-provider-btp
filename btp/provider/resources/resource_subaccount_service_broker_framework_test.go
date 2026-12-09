package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	testingResource "github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/SAP/terraform-provider-btp/btp/provider/testhelpers"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/servicemanager"
)

const (
	brokerSubaccountID = "6aa64c2f-38c1-49a9-b2e8-cf9fea769b7f"
	brokerID           = "9ff44f1b-b2a8-43ae-9072-32bd1dce60e4"
	brokerName         = "unit-test-broker"
	brokerURL          = "https://unit-test-broker.example.com"
	brokerDesc         = "Unit test service broker"
	brokerUser         = "broker-user"
	brokerPwd          = "broker-password"
)

func newSuccessBrokerResponse() servicemanager.ServiceBrokerResponseObject {
	return servicemanager.ServiceBrokerResponseObject{
		Id:          brokerID,
		Name:        brokerName,
		Description: brokerDesc,
		BrokerUrl:   brokerURL,
		Ready:       true,
		LastOperation: &servicemanager.OperationResponseObject{
			State: servicemanager.StateSucceeded,
			Type_: servicemanager.TypeCreate,
		},
	}
}

// newServiceBrokerFakeServer returns a TLS test server handling login and broker operations.
func newServiceBrokerFakeServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/login/v2.106.1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"email":  "unit-test@example.com",
			"issuer": "accounts.sap.com",
		})
	})

	mux.HandleFunc("/command/v2.106.1/services/broker", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set(btpcli.HeaderCLIBackendStatus, "200")

		action := r.URL.RawQuery
		switch action {
		case "register", "get", "update":
			_ = json.NewEncoder(w).Encode(newSuccessBrokerResponse())
		case "unregister":
			_ = json.NewEncoder(w).Encode(map[string]string{})
		default:
			http.Error(w, "unknown action", http.StatusBadRequest)
		}
	})

	return httptest.NewTLSServer(mux)
}

// newServiceBrokerFakeServerWithRegisterError returns a server that fails broker API calls.
func newServiceBrokerFakeServerWithRegisterError(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/login/v2.106.1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"email":  "unit-test@example.com",
			"issuer": "accounts.sap.com",
		})
	})

	mux.HandleFunc("/command/v2.106.1/services/broker", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set(btpcli.HeaderCLIBackendStatus, "500")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "service broker registration failed",
		})
	})

	return httptest.NewTLSServer(mux)
}

func hclServiceBrokerResourceWithUsernamePassword(subaccountID, password string) string {
	return fmt.Sprintf(`
resource "btp_subaccount_service_broker" "test" {
  subaccount_id = %q
  name          = %q
  url           = %q
  username      = %q
  password      = %q
}
`, subaccountID, brokerName, brokerURL, brokerUser, password)
}

func TestSubaccountServiceBrokerCreate_Success(t *testing.T) {
	srv := newServiceBrokerFakeServer(t)
	defer srv.Close()

	testingResource.Test(t, testingResource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testhelpers.GetProviders(srv.Client()),
		Steps: []testingResource.TestStep{
			{
				Config: testhelpers.HclProviderForCLIServerAt(srv.URL) +
					hclServiceBrokerResourceWithUsernamePassword(brokerSubaccountID, brokerPwd),
				Check: testingResource.ComposeAggregateTestCheckFunc(
					testingResource.TestCheckResourceAttr("btp_subaccount_service_broker.test", "id", brokerID),
					testingResource.TestCheckResourceAttr("btp_subaccount_service_broker.test", "name", brokerName),
					testingResource.TestCheckResourceAttr("btp_subaccount_service_broker.test", "url", brokerURL),
					testingResource.TestCheckResourceAttr("btp_subaccount_service_broker.test", "subaccount_id", brokerSubaccountID),
					testingResource.TestCheckResourceAttr("btp_subaccount_service_broker.test", "ready", "true"),
					testingResource.TestCheckResourceAttr("btp_subaccount_service_broker.test", "description", brokerDesc),
				),
			},
		},
	})
}

func TestSubaccountServiceBrokerUpdate_Success(t *testing.T) {
	srv := newServiceBrokerFakeServer(t)
	defer srv.Close()

	testingResource.Test(t, testingResource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testhelpers.GetProviders(srv.Client()),
		Steps: []testingResource.TestStep{
			{
				Config: testhelpers.HclProviderForCLIServerAt(srv.URL) +
					hclServiceBrokerResourceWithUsernamePassword(brokerSubaccountID, brokerPwd),
				Check: testingResource.TestCheckResourceAttr(
					"btp_subaccount_service_broker.test", "id", brokerID,
				),
			},
			{
				Config: testhelpers.HclProviderForCLIServerAt(srv.URL) +
					hclServiceBrokerResourceWithUsernamePassword(brokerSubaccountID, "updated-password"),
				Check: testingResource.TestCheckResourceAttr(
					"btp_subaccount_service_broker.test", "id", brokerID,
				),
			},
		},
	})
}

func TestSubaccountServiceBrokerImportState_Success(t *testing.T) {
	srv := newServiceBrokerFakeServer(t)
	defer srv.Close()

	testingResource.Test(t, testingResource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testhelpers.GetProviders(srv.Client()),
		Steps: []testingResource.TestStep{
			{
				Config: testhelpers.HclProviderForCLIServerAt(srv.URL) +
					hclServiceBrokerResourceWithUsernamePassword(brokerSubaccountID, brokerPwd),
			},
			{
				ResourceName:      "btp_subaccount_service_broker.test",
				ImportState:       true,
				ImportStateVerify: false,
				ImportStateId:     fmt.Sprintf("%s,%s", brokerSubaccountID, brokerID),
			},
		},
	})
}

func TestSubaccountServiceBrokerImportState_ErrorWrongFormat(t *testing.T) {
	srv := newServiceBrokerFakeServer(t)
	defer srv.Close()

	testingResource.Test(t, testingResource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testhelpers.GetProviders(srv.Client()),
		Steps: []testingResource.TestStep{
			{
				Config: testhelpers.HclProviderForCLIServerAt(srv.URL) +
					hclServiceBrokerResourceWithUsernamePassword(brokerSubaccountID, brokerPwd),
			},
			{
				ResourceName:  "btp_subaccount_service_broker.test",
				ImportState:   true,
				ImportStateId: "wrong-format-no-comma",
				ExpectError:   regexp.MustCompile(`Unexpected Import Identifier`),
			},
		},
	})
}

func TestSubaccountServiceBrokerCreate_ApiError(t *testing.T) {
	srv := newServiceBrokerFakeServerWithRegisterError(t)
	defer srv.Close()

	testingResource.Test(t, testingResource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testhelpers.GetProviders(srv.Client()),
		Steps: []testingResource.TestStep{
			{
				Config: testhelpers.HclProviderForCLIServerAt(srv.URL) +
					hclServiceBrokerResourceWithUsernamePassword(brokerSubaccountID, brokerPwd),
				ExpectError: regexp.MustCompile(`API Error Creating Resource Service Broker`),
			},
		},
	})
}
