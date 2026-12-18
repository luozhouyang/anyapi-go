package anyapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func writeTestJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func runEnvelope(found bool, data any, costUSD float64) map[string]any {
	out := map[string]any{"found": found, "data": data}
	if !found {
		out["reason"] = "not_found"
	}
	return map[string]any{
		"output":   out,
		"provider": "AnyAPI",
		"costUsd":  costUSD,
		"items":    0,
		"replayed": false,
	}
}

func newTestClient(t *testing.T, handler http.HandlerFunc, opts ...ClientOption) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	base := []ClientOption{
		WithAPIKey("test-key"),
		WithBaseURL(server.URL),
		WithMaxRetries(0),
	}
	base = append(base, opts...)
	client, err := NewClient(base...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}
