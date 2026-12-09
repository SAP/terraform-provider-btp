// Package testhelpers provides shared test infrastructure for provider subpackage tests.
package testhelpers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	testingResource "github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	btpprovider "github.com/SAP/terraform-provider-btp/btp/provider"
	"github.com/SAP/terraform-provider-btp/internal/btpcli"
	"github.com/SAP/terraform-provider-btp/internal/validation/uuidvalidator"

	"gopkg.in/dnaeon/go-vcr.v3/cassette"
	"gopkg.in/dnaeon/go-vcr.v3/recorder"
)

var (
	RegexpValidRFC3999Format = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(Z|[+-]\d{2}:\d{2})`)
	RegexpValidUUID          = uuidvalidator.UuidRegexp
)

// TestUser holds credentials for integration / VCR tests.
type TestUser struct {
	Username  string
	Password  string
	Idp       string
	Issuer    string
	Firstname string
	Lastname  string
}

var RedactedTestUser = TestUser{
	Username:  "john.doe@int.test",
	Password:  "testUserPassword",
	Idp:       "identityProvider",
	Issuer:    "identity.provider.test",
	Firstname: "John",
	Lastname:  "Doe",
}

var TestGlobalAccount = Getenv("BTP_GLOBALACCOUNT", "terraformintcanary")

// GetProviders returns the provider factory map for acceptance tests using beta features.
func GetProviders(httpClient *http.Client) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"btp": providerserver.NewProtocol6WithError(btpprovider.NewWithBetaFeatures(httpClient)),
	}
}

func Getenv(key, fallback string) string {
	value := os.Getenv(key)
	if len(value) == 0 {
		return fallback
	}
	return value
}

func HclDatasourceSubaccountRole(resourceName string, subaccountName string, name string, roleTemplateName string, appId string) string {
	template := `
data "btp_subaccounts" "all" {}
data "btp_subaccount_role" "%s" {
    subaccount_id       = [for sa in data.btp_subaccounts.all.values : sa.id if sa.name == "%s"][0]
    name                = "%s"
    role_template_name  = "%s"
    app_id              = "%s"
}`
	return fmt.Sprintf(template, resourceName, subaccountName, name, roleTemplateName, appId)
}

func HclProviderFor(user TestUser) string {
	return hclProvider("https://canary.cli.btp.int.sap", user)
}

func HclProviderForCLIServerAt(cliServerURL string) string {
	return hclProvider(cliServerURL, RedactedTestUser)
}

func hclProvider(cliServerURL string, user TestUser) string {
	return fmt.Sprintf(`
provider "btp" {
    cli_server_url = "%s"
    globalaccount  = "%s"
    username       = "%s"
    password       = "%s"
    idp            = "%s"
}
    `, cliServerURL, TestGlobalAccount, user.Username, user.Password, user.Idp)
}

// SetupVCR creates a VCR recorder for the given cassette and returns it with the test user.
func SetupVCR(t *testing.T, cassetteName string) (*recorder.Recorder, TestUser) {
	t.Helper()

	mode := recorder.ModeRecordOnce
	if force, _ := strconv.ParseBool(os.Getenv("TEST_FORCE_REC")); force {
		mode = recorder.ModeRecordOnly
	}

	rec, err := recorder.NewWithOptions(&recorder.Options{
		CassetteName:       cassetteName,
		Mode:               mode,
		SkipRequestLatency: true,
		RealTransport:      http.DefaultTransport,
	})

	user := RedactedTestUser
	if rec.IsRecording() {
		t.Logf("ATTENTION: Recording '%s'", cassetteName)
		user.Username = os.Getenv("BTP_USERNAME")
		user.Password = os.Getenv("BTP_PASSWORD")
		if len(user.Username) == 0 || len(user.Password) == 0 {
			t.Fatal("Env vars BTP_USERNAME and BTP_PASSWORD are required when recording test fixtures")
		}

		user.Idp = os.Getenv("BTP_IDP")
		if len(user.Idp) == 0 {
			user.Issuer = "accounts.sap.com"
		} else if strings.Contains(user.Idp, ".") {
			user.Issuer = user.Idp
		} else {
			user.Issuer = user.Idp + ".accounts400.ondemand.com"
		}
		user.Firstname, user.Lastname = getNameFromEmail(user.Username)
	} else {
		t.Logf("Replaying '%s'", cassetteName)
	}

	if err != nil {
		t.Fatal()
	}

	rec.SetMatcher(cliServerRequestMatcher(t))
	rec.AddHook(hookRedactIntegrationUserCredentials(user), recorder.BeforeSaveHook)
	rec.AddHook(hookRedactTokensAndSessionIds(), recorder.BeforeSaveHook)

	return rec, user
}

func cliServerRequestMatcher(t *testing.T) func(r *http.Request, i cassette.Request) bool {
	return func(r *http.Request, i cassette.Request) bool {
		if r.Method != i.Method || r.URL.String() != i.URL {
			return false
		}

		subdomainHeaderKey := http.CanonicalHeaderKey(btpcli.HeaderCLISubdomain)
		if r.Header.Get(subdomainHeaderKey) != i.Headers.Get(subdomainHeaderKey) {
			return false
		}

		idpHeaderKey := http.CanonicalHeaderKey(btpcli.HeaderCLICustomIDP)
		if r.Header.Get(idpHeaderKey) != i.Headers.Get(idpHeaderKey) {
			return false
		}

		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal("Unable to read body from request")
		}
		r.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))
		return string(bodyBytes) == i.Body
	}
}

func hookRedactIntegrationUserCredentials(user TestUser) func(i *cassette.Interaction) error {
	return func(i *cassette.Interaction) error {
		if strings.Contains(i.Request.URL, "/login/") {
			reUserPwd := regexp.MustCompile(`"password":"(.*?)"`)
			i.Request.Body = reUserPwd.ReplaceAllString(i.Request.Body, `"password":"`+RedactedTestUser.Password+`"`)
			reCustomIdp := regexp.MustCompile(`"customIdp":"(.*?)"`)
			i.Request.Body = reCustomIdp.ReplaceAllString(i.Request.Body, `"customIdp":"`+RedactedTestUser.Idp+`"`)
			reIssuer := regexp.MustCompile(`"issuer":"(.*?)"`)
			i.Response.Body = reIssuer.ReplaceAllString(i.Response.Body, `"issuer":"`+RedactedTestUser.Issuer+`"`)
		}

		if _, exists := i.Request.Headers[btpcli.HeaderCLICustomIDP]; exists {
			i.Request.Headers.Set(btpcli.HeaderCLICustomIDP, RedactedTestUser.Idp)
		}

		reUserSAP := regexp.MustCompile(`[a-zA-Z0-9.!#$%&'*+/=?^_ ` + "`" + `{|}~-]+@(?:sap\.com|global\.corp\.sap)`)
		i.Request.Body = reUserSAP.ReplaceAllString(i.Request.Body, RedactedTestUser.Username)
		i.Response.Body = strings.ReplaceAll(i.Response.Body, user.Username, RedactedTestUser.Username)
		index := 0
		i.Response.Body = reUserSAP.ReplaceAllStringFunc(i.Response.Body, func(string) string {
			index++
			return strings.ReplaceAll(RedactedTestUser.Username, "@", "+"+strconv.Itoa(index)+"@")
		})

		if strings.Contains(i.Response.Body, "givenName") {
			i.Response.Body = strings.ReplaceAll(i.Response.Body, user.Firstname, RedactedTestUser.Firstname)
		}

		if strings.Contains(i.Response.Body, "familyName") {
			i.Response.Body = strings.ReplaceAll(i.Response.Body, user.Lastname, RedactedTestUser.Lastname)
		}

		if strings.Contains(i.Response.Body, "externalId") {
			indexOfExternalId := strings.Index(i.Response.Body, "\"externalId\":")
			i.Response.Body = i.Response.Body[:indexOfExternalId+14] + "I000000" + i.Response.Body[indexOfExternalId+21:]
		}

		if strings.Contains(i.Response.Body, "clientid") {
			reClientSecretVariant1 := regexp.MustCompile(`"clientid":"(.*?)"`)
			i.Response.Body = reClientSecretVariant1.ReplaceAllString(i.Response.Body, `"clientid":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "clientsecret") {
			reClientSecretVariant1 := regexp.MustCompile(`"clientsecret":"(.*?)"`)
			i.Response.Body = reClientSecretVariant1.ReplaceAllString(i.Response.Body, `"clientsecret":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "client_id") {
			reClientSecretVariant2 := regexp.MustCompile(`"client_id":"(.*?)"`)
			i.Response.Body = reClientSecretVariant2.ReplaceAllString(i.Response.Body, `"client_id":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "client_secret") {
			reClientSecretVariant2 := regexp.MustCompile(`"client_secret":"(.*?)"`)
			i.Response.Body = reClientSecretVariant2.ReplaceAllString(i.Response.Body, `"client_secret":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "username") {
			reBindingSecret := regexp.MustCompile(`"username":"(.*?)"`)
			i.Response.Body = reBindingSecret.ReplaceAllString(i.Response.Body, `"username":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "password") {
			reBindingSecret := regexp.MustCompile(`"password":"(.*?)"`)
			i.Response.Body = reBindingSecret.ReplaceAllString(i.Response.Body, `"password":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "key") {
			reBindingSecret := regexp.MustCompile(`"key":"(.*?)"`)
			i.Response.Body = reBindingSecret.ReplaceAllString(i.Response.Body, `"key":"redacted"`)
		}

		if strings.Contains(i.Response.Body, "certificate") {
			reBindingSecret := regexp.MustCompile(`"certificate":"(.*?)"`)
			i.Response.Body = reBindingSecret.ReplaceAllString(i.Response.Body, `"certificate":"redacted"`)
		}

		if strings.Contains(i.Request.Body, "certificate") {
			reBindingSecret := regexp.MustCompile(`"certificate":"(.*?)"`)
			i.Request.Body = reBindingSecret.ReplaceAllString(i.Request.Body, `"certificate":"redacted"`)
		}

		if strings.Contains(i.Request.Body, `\"value\"`) {
			reBindingSecret := regexp.MustCompile(`\\"value\\":\\"[^\\"]*\\"`)
			i.Request.Body = reBindingSecret.ReplaceAllString(i.Request.Body, `\"value\":\"redacted\"`)
		}

		return nil
	}
}

func hookRedactTokensAndSessionIds() func(i *cassette.Interaction) error {
	return func(i *cassette.Interaction) error {
		redact := func(headers map[string][]string) {
			for key := range headers {
				if strings.Contains(strings.ToLower(key), "token") ||
					strings.Contains(strings.ToLower(key), "session") {
					headers[key] = []string{"redacted"}
				}
			}
		}

		redact(i.Request.Headers)
		redact(i.Response.Headers)

		re := regexp.MustCompile(`"refreshToken":"(.*?)"`)
		i.Request.Body = re.ReplaceAllString(i.Request.Body, `"refreshToken":"redacted"`)
		i.Response.Body = re.ReplaceAllString(i.Response.Body, `"refreshToken":"redacted"`)

		return nil
	}
}

// StopQuietly stops the VCR recorder and panics on error.
func StopQuietly(rec *recorder.Recorder) {
	if err := rec.Stop(); err != nil {
		panic(err)
	}
}

func getNameFromEmail(email string) (firstName, lastName string) {
	before, _, _ := strings.Cut(email, "@")
	names := strings.Split(before, ".")

	emailFirstName := " "
	emailLastName := " "

	for i, name := range names {
		if i > 1 {
			break
		}
		switch i {
		case 0:
			emailFirstName = name
		case 1:
			emailLastName = name
		}
	}

	firstName = convertFirstLetterToUpperCase(emailFirstName)
	lastName = convertFirstLetterToUpperCase(emailLastName)
	return
}

func convertFirstLetterToUpperCase(stringToConvert string) (convertedString string) {
	runes := []rune(stringToConvert)
	runes[0] = unicode.ToUpper(runes[0])
	convertedString = string(runes)
	return
}

// ContainsCheckFunc returns a check function verifying that a resource attribute contains the given substring.
func ContainsCheckFunc(expectedSubString string) testingResource.CheckResourceAttrWithFunc {
	return func(value string) error {
		if !strings.Contains(value, expectedSubString) {
			return fmt.Errorf("expected value containing '%s', got: %s", expectedSubString, value)
		}
		return nil
	}
}

// NotContainsCheckFunc returns a check function verifying that a resource attribute does NOT contain the given substring.
func NotContainsCheckFunc(unexpectedSubString string) testingResource.CheckResourceAttrWithFunc {
	return func(value string) error {
		if strings.Contains(value, unexpectedSubString) {
			return fmt.Errorf("expected value NOT containing '%s', got: %s", unexpectedSubString, value)
		}
		return nil
	}
}
