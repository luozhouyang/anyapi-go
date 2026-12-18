package anyapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func sampleCatalogEntry() map[string]any {
	return map[string]any{
		"id":          "demo.search",
		"slug":        "demo.search",
		"name":        "Demo Search",
		"category":    "search",
		"description": "Search the web.",
		"method":      "POST",
		"path":        "/v1/run/demo.search",
		"execution":   map[string]any{"mode": "sync"},
		"provider":    "AnyAPI",
		"pricing": map[string]any{
			"from": map[string]any{
				"model": "linear", "unit": "item", "baseUsd": 0.0, "perUnitUsd": 0.001,
				"maxUsd": 0.5, "maxPer1kUsd": 500.0,
				"rates": map[string]any{
					"field": "results", "perUnitUsd": map[string]any{"1": 0.001},
					"billedUnit": "item", "billedPerUnit": 1.0, "addedBilledUnits": 0.0,
				},
				"filePrice": map[string]any{"baseUsd": 0.0, "perGbUsd": 0.0},
			},
			"failoverMaxUsd": 1.0, "failoverMaxPer1kUsd": 1000.0,
		},
		"lanes": []any{
			map[string]any{
				"pricing": map[string]any{"model": "flat", "unit": "request", "maxUsd": 0.01, "maxPer1kUsd": 10.0},
				"source":  map[string]any{"id": "src", "name": "Source", "kind": "brand", "artworkKey": "src"},
				"health": map[string]any{
					"window": "30d", "uptimePct": 99.5, "latencyP50Ms": 1200.0,
					"uptimeSample": 10.0, "latencySample": 20.0, "requests": 30.0, "servedRequests": 29.0,
				},
			},
		},
		"heavy":               false,
		"tryEligible":         true,
		"tryMaxItems":         3.0,
		"failover":            true,
		"excludesCallerDelay": false,
		"inputSchema":         map[string]any{"type": "object"},
		"outputSchema":        map[string]any{"type": "object"},
		"latency": map[string]any{
			"window": "30d", "p50Ms": 1100.0, "p95Ms": 2200.0, "p99Ms": 3000.0,
			"sample": 50.0, "basis": "service_time_excludes_caller_requested_delay",
		},
	}
}

func sampleSearchResult() map[string]any {
	return map[string]any{
		"slug": "demo.search", "platformId": "demo", "name": "Demo Search",
		"description": "Search the web.", "category": "search", "method": "POST",
		"path": "/v1/run/demo.search", "execution": map[string]any{"mode": "sync"},
		"provider": "AnyAPI",
		"pricing": map[string]any{
			"from":           map[string]any{"model": "flat", "unit": "request", "maxUsd": 0.01, "maxPer1kUsd": 10.0},
			"failoverMaxUsd": 0.02, "failoverMaxPer1kUsd": 20.0,
		},
		"tryEligible": true, "failover": true, "relevance": 0.92,
		"highlightFields": []any{map[string]any{"path": "description", "type": "text", "why": "match"}},
	}
}

func TestCatalogSearchDescribeMapping(t *testing.T) {
	var paths []string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.RequestURI())
		switch r.URL.Path {
		case "/v1/apis":
			if r.URL.Query().Get("category") != "search" {
				t.Errorf("category query = %q", r.URL.RawQuery)
			}
			writeTestJSON(w, http.StatusOK, map[string]any{"apis": []any{sampleCatalogEntry()}})
		case "/v1/apis/demo.search":
			writeTestJSON(w, http.StatusOK, sampleCatalogEntry())
		case "/catalog/search":
			if r.URL.Query().Get("q") != "web search" || r.URL.Query().Get("limit") != "5" {
				t.Errorf("search query = %q", r.URL.RawQuery)
			}
			writeTestJSON(w, http.StatusOK, map[string]any{
				"results": []any{sampleSearchResult()}, "total": 1.0, "ranking": "semantic",
			})
		default:
			http.NotFound(w, r)
		}
	})

	entries, err := client.Catalog(context.Background(), WithCategory("search"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("Catalog = %+v, %v", entries, err)
	}
	entry := entries[0]
	if entry.Slug != "demo.search" || entry.Provider != "AnyAPI" || entry.Pricing.From.Model != "linear" ||
		entry.Pricing.From.BaseUSD != 0 || entry.Pricing.From.PerUnitUSD != 0.001 ||
		entry.Pricing.From.Rates == nil || entry.Pricing.From.Rates.PerUnitUSD["1"] != 0.001 ||
		entry.Pricing.From.FilePrice == nil || len(entry.Lanes) != 1 ||
		entry.Lanes[0].Pricing.Model != "flat" || entry.Lanes[0].Health == nil ||
		entry.Lanes[0].Health.LatencyP50Ms != 1200 || entry.TryMaxItems == nil || *entry.TryMaxItems != 3 {
		t.Fatalf("unexpected entry: %+v", entry)
	}

	detail, err := client.Describe(context.Background(), "demo.search")
	if err != nil || detail.Latency == nil || detail.Latency.P99Ms != 3000 || detail.InputSchema == nil {
		t.Fatalf("Describe = %+v, %v", detail, err)
	}

	results, err := client.Search(context.Background(), SearchOptions{Query: "web search", Limit: 5})
	if err != nil || results.Total != 1 || results.Ranking != "semantic" || len(results.Results) != 1 {
		t.Fatalf("Search = %+v, %v", results, err)
	}
	hit := results.Results[0]
	if hit.Relevance != 0.92 || !hit.Failover || len(hit.HighlightFields) != 1 || hit.HighlightFields[0].Why != "match" {
		t.Fatalf("unexpected search hit: %+v", hit)
	}
	if len(paths) != 3 {
		t.Fatalf("paths = %v", paths)
	}

	if _, err := client.Search(context.Background(), SearchOptions{}); !errors.Is(err, ErrSearchScope) {
		t.Fatalf("empty search err = %v", err)
	}
	if _, err := client.Search(context.Background(), SearchOptions{Query: "x", Limit: -1}); err == nil {
		t.Fatal("negative limit accepted")
	}
}

func TestDiscoveryRejectsUnsafeOrMalformedResponses(t *testing.T) {
	unsafe := sampleCatalogEntry()
	unsafe["creditBalance"] = 1.0
	if _, err := mapCatalogList(map[string]any{"apis": []any{unsafe}}); err == nil {
		t.Fatal("credit field was accepted")
	} else {
		var apiErr *AnyAPIError
		if !errors.As(err, &apiErr) || !containsSubstring(apiErr.Message, "malformed discovery response") {
			t.Fatalf("err = %#v", err)
		}
	}

	wrongProvider := sampleCatalogEntry()
	wrongProvider["provider"] = "Other"
	if _, err := mapCatalogList(map[string]any{"apis": []any{wrongProvider}}); err == nil {
		t.Fatal("non-AnyAPI provider was accepted")
	}

	badRelevance := map[string]any{
		"results": []any{func() map[string]any { r := sampleSearchResult(); r["relevance"] = 0.0; return r }()},
		"total":   1.0, "ranking": "semantic",
	}
	if _, err := mapCatalogSearch(badRelevance); err == nil {
		t.Fatal("zero relevance was accepted")
	}

	missingSchema := sampleCatalogEntry()
	delete(missingSchema, "inputSchema")
	if _, err := mapCatalogDetail(missingSchema); err == nil {
		t.Fatal("detail without inputSchema was accepted")
	}

	var badMode any
	if err := json.Unmarshal([]byte(`{"mode":"weird"}`), &badMode); err != nil {
		t.Fatal(err)
	}
}

func containsSubstring(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestMeAndAgentSignup(t *testing.T) {
	meClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/me" {
			http.NotFound(w, r)
			return
		}
		writeTestJSON(w, http.StatusOK, map[string]any{
			"id": "user-1", "email": "a@example.com", "status": "active",
			"createdAt": "2026-01-01T00:00:00Z", "onboardingComplete": true,
			"clerkUserId": "internal", "signupGrantApplied": true,
		})
	})
	profile, err := meClient.Me(context.Background())
	if err != nil || profile.ID != "user-1" || profile.Email != "a@example.com" || !profile.OnboardingComplete {
		t.Fatalf("Me = %+v, %v", profile, err)
	}

	var signupBody map[string]any
	var authHeader string
	signupClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/agent/signup" || r.Method != http.MethodPost {
			t.Fatalf("signup request = %s %s", r.Method, r.URL.Path)
		}
		authHeader = r.Header.Get("Authorization")
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		_ = json.NewDecoder(r.Body).Decode(&signupBody)
		writeTestJSON(w, http.StatusOK, map[string]any{"secret": "sk-agent", "capUsd": 2.5})
	})
	opts := AgentSignupOptions{BaseURL: signupClient.cfg.baseURL, HTTPClient: signupClient.httpClient, SponsorEmail: "sponsor@example.com", Label: "agent"}
	result, err := AgentSignup(context.Background(), opts)
	if err != nil || result.Secret != "sk-agent" || result.CapUSD != 2.5 {
		t.Fatalf("AgentSignup = %+v, %v", result, err)
	}
	if authHeader != "" {
		t.Fatalf("AgentSignup sent Authorization = %q", authHeader)
	}
	if signupBody["sponsorEmail"] != "sponsor@example.com" || signupBody["label"] != "agent" {
		t.Fatalf("signup body = %v", signupBody)
	}

	errorClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeTestJSON(w, http.StatusPaymentRequired, map[string]any{"error": "cap reached", "code": "cap_exceeded"})
	})
	_, err = AgentSignup(context.Background(), AgentSignupOptions{BaseURL: errorClient.cfg.baseURL, HTTPClient: errorClient.httpClient})
	var payErr *InsufficientBalanceError
	if !errors.As(err, &payErr) || payErr.Code != "cap_exceeded" {
		t.Fatalf("AgentSignup error = %#v", err)
	}
}
