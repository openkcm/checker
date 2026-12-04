package healthcheck

import "net/http"

const (
	OK                            = "OK"
	OK_TOLERATED_FAILURE_ON_RETRY = "OK [FAILURE TOLERATED ON RETRY]"
	NOTOK                         = "NOT OK"
	ERR_BAD_REQUEST               = "Bad Request"
	ERR_READING_RESPONSE_BODY     = "Reading Response Body"
)

type Response struct {
	Name   string          `json:"name,omitempty"`
	URL    string          `json:"url,omitempty"`
	Errors []ErrorResponse `json:"errors,omitempty"`
	Status string          `json:"status,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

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
