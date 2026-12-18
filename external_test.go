package anyapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/luozhouyang/anyapi-go"
)

func TestExternalGeneratedNamespaceAccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/run/ahrefs.backlinks" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"output": map[string]any{"found": true, "data": map[string]any{
				"items": []map[string]any{{"urlFrom": "https://example.com", "domainRating": 50}},
			}},
			"provider": "AnyAPI", "costUsd": 0.01, "items": 1, "replayed": false,
		})
	}))
	defer server.Close()

	client, err := anyapi.NewClient(
		anyapi.WithAPIKey("external-key"),
		anyapi.WithBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	result, err := client.Ahrefs.Backlinks(context.Background(), anyapi.AhrefsBacklinksInput{URL: "ahrefs.com"})
	if err != nil {
		t.Fatalf("Backlinks: %v", err)
	}
	data, err := result.Unwrap()
	if err != nil {
		t.Fatalf("Unwrap: %v", err)
	}
	if len(data.Items) != 1 || data.Items[0].URLFrom != "https://example.com" {
		t.Fatalf("unexpected data: %+v", data)
	}

	// A paginated namespace method must be callable and return the generic paginator.
	paginator := client.Appstore.IterReviews(context.Background(), anyapi.AppstoreReviewsInput{AppID: "123"})
	if paginator == nil {
		t.Fatal("nil paginator")
	}
	if anyapi.Version == "" {
		t.Fatal("empty Version")
	}
}
