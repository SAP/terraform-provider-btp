package btpcli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestV2Client_CrossOriginRedirect(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		for _, destination := range []string{"different host", "different port", "HTTPS downgrade"} {
			t.Run(fmt.Sprintf("%d/%s", status, destination), func(t *testing.T) {
				var targetCalls, originCalls atomic.Int32
				target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					targetCalls.Add(1)
					w.WriteHeader(http.StatusOK)
				}))
				defer target.Close()
				targetURL := target.URL
				if destination == "different host" {
					targetURL = strings.Replace(targetURL, "127.0.0.1", "localhost", 1)
				}
				handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					originCalls.Add(1)
					http.Redirect(w, r, targetURL, status)
				})
				origin := httptest.NewUnstartedServer(handler)
				if destination == "HTTPS downgrade" {
					origin.StartTLS()
				} else {
					origin.Start()
				}
				defer origin.Close()
				serverURL, err := url.Parse(origin.URL)
				if err != nil {
					t.Fatal(err)
				}
				if destination == "different port" {
					redirectURL, err := url.Parse(targetURL)
					if err != nil {
						t.Fatal(err)
					}
					if serverURL.Scheme != redirectURL.Scheme || serverURL.Hostname() != redirectURL.Hostname() || serverURL.Port() == redirectURL.Port() {
						t.Fatalf("different port setup: origin = %s, target = %s; want matching schemes and hostnames with distinct ports", serverURL, redirectURL)
					}
				}
				// A permissive caller policy must not bypass the origin restriction.
				httpClient := origin.Client()
				httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return nil }
				client := NewV2ClientWithHttpClient(httpClient, serverURL, &RetryConfig{Enabled: true, RetryMax: 2})
				req, err := http.NewRequest(http.MethodPost, origin.URL, strings.NewReader("synthetic-login-secret"))
				if err != nil {
					t.Fatal(err)
				}
				for _, header := range []string{HeaderIDToken, HeaderCLISessionId, HeaderCLISubdomain} {
					req.Header.Set(header, "synthetic-credential")
				}
				res, err := client.httpClient.Do(req)
				if res != nil {
					if closeErr := res.Body.Close(); closeErr != nil {
						t.Errorf("close response body: %v", closeErr)
					}
				}
				if !errors.Is(err, errCrossOriginRedirect) {
					t.Errorf("cross-origin redirect error = %v, want origin rejection", err)
				}
				if got := targetCalls.Load(); got != 0 {
					t.Errorf("cross-origin requests = %d, want 0", got)
				}
				if got := originCalls.Load(); got != 1 {
					t.Errorf("origin requests = %d, want 1 (no retry after rejection)", got)
				}
			})
		}
	}
}

func TestV2Client_SameOriginRedirect(t *testing.T) {
	var finalCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			w.Header().Set(HeaderIDToken, "response-token")
			w.Header().Set(HeaderCLISubdomain, "redirect-account")
			http.Redirect(w, r, "/finish", http.StatusTemporaryRedirect)
			return
		}
		for header, want := range map[string]string{
			HeaderCLISessionId: "session",
			HeaderIDToken:      "response-token",
			HeaderCLISubdomain: "redirect-account",
		} {
			if got := r.Header.Get(header); got != want {
				t.Errorf("redirect header %s = %q, want %q", header, got, want)
			}
		}
		if r.Method != http.MethodPost {
			t.Errorf("redirect method = %s, want POST", r.Method)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "\"command\"\n" {
			t.Errorf("redirect body = %q, error = %v, want JSON command", body, err)
		}
		if finalCalls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := NewV2ClientWithHttpClient(server.Client(), serverURL, &RetryConfig{Enabled: true, RetryMax: 1})
	client.storeSession(&Session{SessionId: "session", GlobalAccountSubdomain: "account"})
	res, err := client.doPostRequest(context.Background(), "/start", "command")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	if res.StatusCode != http.StatusOK || finalCalls.Load() != 2 {
		t.Errorf("redirect status = %d, attempts = %d, want 200 and 2", res.StatusCode, finalCalls.Load())
	}
}

func TestV2Client_RedirectPolicy(t *testing.T) {
	for _, stopEarly := range []bool{false, true} {
		t.Run(fmt.Sprintf("caller stops redirects=%t", stopEarly), func(t *testing.T) {
			var calls, policyCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				http.Redirect(w, r, "/loop", http.StatusFound)
			}))
			defer server.Close()
			serverURL, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			httpClient := server.Client()
			if stopEarly {
				httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
					policyCalls.Add(1)
					return http.ErrUseLastResponse
				}
			}
			originalTransport := httpClient.Transport
			client := NewV2ClientWithHttpClient(httpClient, serverURL, &RetryConfig{Enabled: false})
			if httpClient.Transport != originalTransport || (httpClient.CheckRedirect == nil) == stopEarly {
				t.Fatal("constructor modified the caller's HTTP client")
			}
			res, err := client.doGetRequest(context.Background(), "/start")
			if res != nil {
				defer func() {
					if err := res.Body.Close(); err != nil {
						t.Errorf("close response body: %v", err)
					}
				}()
			}
			if stopEarly {
				if got := policyCalls.Load(); got != 1 {
					t.Errorf("redirect policy calls = %d, want 1", got)
				}
				if err != nil || res == nil || res.StatusCode != http.StatusFound || calls.Load() != 1 {
					t.Fatalf("caller redirect policy: response = %v, error = %v, calls = %d; want 302, nil, 1", res, err, calls.Load())
				}
				return
			}
			if err == nil || calls.Load() != 10 {
				t.Errorf("redirect loop: error = %v, calls = %d; want error and 10", err, calls.Load())
			}
		})
	}
}
