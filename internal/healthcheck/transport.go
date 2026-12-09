package healthcheck

import "net/http"

// connectionCloseTransport sets "Connection: close" on every request,
// disabling HTTP keep-alives without touching the underlying transport's TLS config.
type connectionCloseTransport struct {
	http.RoundTripper
}

func (t *connectionCloseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Close = true

	return t.RoundTripper.RoundTrip(req)
}
