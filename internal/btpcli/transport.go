package btpcli

import (
	"errors"
	"net/http"
	"net/url"
)

var errCrossOriginRedirect = errors.New("refusing BTP CLI redirect to a different origin")

// injectBTPCLITransport copies the client and restricts redirects to the BTP CLI server origin.
func injectBTPCLITransport(client *http.Client, serverURL *url.URL) *http.Client {
	wrapped := *client
	parentTransport := http.DefaultTransport

	if client.Transport != nil {
		parentTransport = client.Transport
	}

	wrapped.Transport = &btpcliTransport{transport: parentTransport, serverURL: serverURL}
	checkRedirect := client.CheckRedirect
	wrapped.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		// Reject the request entirely: 307/308 redirects can also replay login credentials in the body.
		if serverURL == nil || !sameOrigin(req.URL, serverURL) {
			return errCrossOriginRedirect
		}
		if checkRedirect != nil {
			return checkRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	return &wrapped
}

// btpcliTransport implements the http.RoundTripper interface. Its purpose is to copy headers from parent
// responses (in case of redirects) to the actual request, but only when the redirect target shares the
// same origin (scheme + host) as the configured BTP CLI server to prevent credential leakage.
type btpcliTransport struct {
	transport http.RoundTripper
	serverURL *url.URL
}

// sameOrigin returns true when a and b share the same scheme and host (including port).
func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && a.Host == b.Host
}

// copyResponseHeaderToRequestHeader copies a header from the parent response (source) to the request (target).
func (bt *btpcliTransport) copyResponseHeaderToRequestHeader(req *http.Request, source string, target string) {
	if req.Response == nil {
		return
	}

	if value := req.Response.Header.Get(source); len(value) > 0 {
		req.Header.Set(target, value)
	}
}

func (bt *btpcliTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Only forward BTP credential headers to the original server origin; a cross-origin redirect
	// must not receive session or identity material (CWE-200, CWE-601).
	if bt.serverURL != nil && sameOrigin(req.URL, bt.serverURL) {
		bt.copyResponseHeaderToRequestHeader(req, HeaderCLISubdomain, HeaderCLISubdomain)
		bt.copyResponseHeaderToRequestHeader(req, HeaderIDToken, HeaderIDToken)
	}

	return bt.transport.RoundTrip(req)
}
