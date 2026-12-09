package healthcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConnectionCloseTransport(t *testing.T) {
	var gotClose bool

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotClose = r.Close
	}))
	defer srv.Close()

	wrapped := &connectionCloseTransport{http.DefaultTransport}
	client := &http.Client{Transport: wrapped}

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	resp.Body.Close()

	if !gotClose {
		t.Error("connectionCloseTransport did not set req.Close=true")
	}
}
