package anyapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func TestPaginatorNextAndPages(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	var idempotencyKeys []string
	var maxItemsQueries []string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		mu.Lock()
		bodies = append(bodies, body)
		idempotencyKeys = append(idempotencyKeys, r.Header.Get("Idempotency-Key"))
		maxItemsQueries = append(maxItemsQueries, r.URL.Query().Get("max_items"))
		mu.Unlock()
		if body["cursor"] == nil {
			writeTestJSON(w, http.StatusOK, map[string]any{
				"output": map[string]any{"found": true, "data": map[string]any{
					"items":      []map[string]any{{"id": "1"}, {"id": "2"}},
					"nextCursor": "cursor-2",
				}},
				"provider": "AnyAPI", "costUsd": 0.01, "items": 2, "replayed": false,
			})
			return
		}
		if body["cursor"] != "cursor-2" {
			t.Errorf("unexpected cursor %v", body["cursor"])
		}
		writeTestJSON(w, http.StatusOK, map[string]any{
			"output": map[string]any{"found": true, "data": map[string]any{
				"items":      []map[string]any{{"id": "3"}},
				"nextCursor": "",
			}},
			"provider": "AnyAPI", "costUsd": 0.02, "items": 1, "replayed": false,
		})
	})

	options := []RequestOption{
		WithIdempotencyKey("key"),
		WithMaxItems(10),
	}
	paginator := newPaginator[map[string]any, map[string]any](
		client, "demo.page", map[string]any{"q": "coffee"}, "items", "nextCursor", options...,
	)
	var ids []string
	for {
		item, ok, err := paginator.Next(context.Background())
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if !ok {
			break
		}
		ids = append(ids, item["id"].(string))
	}
	if strings.Join(ids, ",") != "1,2,3" {
		t.Fatalf("ids = %v", ids)
	}
	mu.Lock()
	if len(bodies) != 2 {
		t.Fatalf("request count = %d", len(bodies))
	}
	if bodies[0]["q"] != "coffee" || bodies[1]["q"] != "coffee" {
		t.Fatalf("bodies = %v", bodies)
	}
	if bodies[1]["cursor"] != "cursor-2" {
		t.Fatalf("page 2 body = %v", bodies[1])
	}
	if idempotencyKeys[0] != "key-p1" || idempotencyKeys[1] != "key-p2" {
		t.Fatalf("keys = %v", idempotencyKeys)
	}
	if maxItemsQueries[0] != "" || maxItemsQueries[1] != "" {
		t.Fatalf("max_items should not be sent: %v", maxItemsQueries)
	}
	for _, body := range bodies {
		if _, exists := body["max_items"]; exists {
			t.Fatalf("max_items leaked into body: %v", body)
		}
	}
	mu.Unlock()

	// Pages is an independent whole-page walk from page 1.
	pages := newPaginator[map[string]any, map[string]any](
		client, "demo.page", map[string]any{"q": "coffee"}, "items", "nextCursor",
	).Pages()
	page1, ok, err := pages.Next(context.Background())
	if err != nil || !ok || page1.CostUSD != 0.01 || len(page1.Output.Data["items"].([]any)) != 2 {
		t.Fatalf("page1 = %+v, ok=%v, err=%v", page1, ok, err)
	}
	page2, ok, err := pages.Next(context.Background())
	if err != nil || !ok || page2.CostUSD != 0.02 {
		t.Fatalf("page2 = %+v, ok=%v, err=%v", page2, ok, err)
	}
	page3, ok, err := pages.Next(context.Background())
	if err != nil || ok || page3 != nil {
		t.Fatalf("page3 = %+v, ok=%v, err=%v", page3, ok, err)
	}
}

func TestPaginatorMaxItemsAndStopOnNotFound(t *testing.T) {
	var calls int
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["cursor"] != nil {
			t.Fatalf("unexpected page 2 request; maxItems should stop before it")
		}
		writeTestJSON(w, http.StatusOK, map[string]any{
			"output": map[string]any{"found": true, "data": map[string]any{
				"items":      []map[string]any{{"id": "1"}, {"id": "2"}},
				"nextCursor": "more",
			}},
			"provider": "AnyAPI", "costUsd": 0.01, "items": 2, "replayed": false,
		})
	})
	paginator := newPaginator[map[string]any, map[string]any](
		client, "demo.page", map[string]any{}, "items", "nextCursor", WithMaxItems(2),
	)
	all, err := paginator.All(context.Background())
	if err != nil || len(all) != 2 {
		t.Fatalf("All = %v, %v", all, err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d", calls)
	}

	notFoundClient := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeTestJSON(w, http.StatusOK, runEnvelope(false, nil, 0.01))
	})
	p := newPaginator[map[string]any, map[string]any](
		notFoundClient, "demo.page", map[string]any{}, "items", "nextCursor",
	)
	if _, ok, err := p.Next(context.Background()); err != nil || ok {
		t.Fatalf("not found Next: ok=%v err=%v", ok, err)
	}
	pages := newPaginator[map[string]any, map[string]any](
		notFoundClient, "demo.page", map[string]any{}, "items", "nextCursor",
	).Pages()
	result, ok, err := pages.Next(context.Background())
	if err != nil || !ok || result.Output.Found {
		t.Fatalf("not found page: %+v ok=%v err=%v", result, ok, err)
	}
	if _, ok, err := pages.Next(context.Background()); err != nil || ok {
		t.Fatalf("expected pages exhausted: ok=%v err=%v", ok, err)
	}
}

func TestPaginatorInvalidOptionSurfacesOnNext(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent")
	})
	p := newPaginator[map[string]any, map[string]any](
		client, "demo.page", map[string]any{}, "items", "nextCursor", WithMaxItems(-1),
	)
	if _, ok, err := p.Next(context.Background()); err == nil || ok {
		t.Fatalf("expected option error, ok=%v err=%v", ok, err)
	} else {
		var apiErr *AnyAPIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("err = %T", err)
		}
	}
	if _, ok, err := p.Pages().Next(context.Background()); err == nil || ok {
		t.Fatalf("expected page option error, ok=%v err=%v", ok, err)
	}
}

func TestPageIdempotencyKeyTruncates(t *testing.T) {
	key := strings.Repeat("a", 255)
	derived, err := pageIdempotencyKey(key, 12)
	if err != nil {
		t.Fatalf("pageIdempotencyKey: %v", err)
	}
	if len(derived) != 255 || !strings.HasSuffix(derived, "-p12") {
		t.Fatalf("derived key length=%d suffix=%q", len(derived), derived[len(derived)-4:])
	}
	if _, err := pageIdempotencyKey("bad key", 1); err == nil {
		t.Fatal("expected validation error")
	}
}
