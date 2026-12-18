package anyapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClientOptionsAndEnv(t *testing.T) {
	t.Setenv("ANYAPI_API_KEY", "")
	if _, err := NewClient(); err == nil {
		t.Fatal("expected missing API key error")
	} else {
		var apiErr *AnyAPIError
		if !errors.As(err, &apiErr) || !strings.Contains(apiErr.Message, "no API key") {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	t.Setenv("ANYAPI_API_KEY", "env-key")
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient env key: %v", err)
	}
	if client.cfg.apiKey != "env-key" {
		t.Fatalf("apiKey = %q", client.cfg.apiKey)
	}
	client, err = NewClient(WithAPIKey("option-key"))
	if err != nil {
		t.Fatalf("NewClient option key: %v", err)
	}
	if client.cfg.apiKey != "option-key" {
		t.Fatalf("apiKey = %q", client.cfg.apiKey)
	}
	if client.cfg.timeout != DefaultTimeout || client.cfg.maxRetries != DefaultMaxRetries {
		t.Fatalf("unexpected defaults: %+v", client.cfg)
	}
	if client.cfg.baseURL != DefaultBaseURL || client.cfg.httpClient == nil {
		t.Fatalf("unexpected default base/http client")
	}

	invalid := []ClientOption{
		WithBaseURL("  "),
		WithHTTPClient(nil),
		WithTimeout(0),
		WithMaxRetries(-1),
		WithMaxInProgressWait(-time.Second),
		WithIdempotency("invalid"),
	}
	for i, opt := range invalid {
		if _, err := NewClient(WithAPIKey("k"), opt); err == nil {
			t.Fatalf("invalid option %d accepted", i)
		}
	}
}

func TestGeneratedMethodRequestShapeAndResult(t *testing.T) {
	var captured *http.Request
	var body map[string]any
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		captured = r
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		writeTestJSON(w, http.StatusOK, map[string]any{
			"output": map[string]any{
				"found": true,
				"data": map[string]any{
					"items": []map[string]any{{
						"urlFrom":      "https://example.com/page",
						"urlTo":        "https://ahrefs.com",
						"domainRating": 82,
					}},
				},
			},
			"provider": "AnyAPI",
			"costUsd":  0.02,
			"items":    1,
			"replayed": false,
			"resultId": "res-1",
		})
	})

	result, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{
		URL:  "ahrefs.com",
		Mode: ptr("exact"),
	},
		WithFields("title", "link"),
		WithMaxItems(3),
		WithSummary(true),
	)
	if err != nil {
		t.Fatalf("Backlinks: %v", err)
	}
	if captured == nil {
		t.Fatal("handler was not called")
	}
	if captured.Method != http.MethodPost {
		t.Fatalf("method = %s", captured.Method)
	}
	if captured.URL.Path != "/v1/run/ahrefs.backlinks" {
		t.Fatalf("path = %s", captured.URL.Path)
	}
	query := captured.URL.Query()
	if query.Get("fields") != "title,link" || query.Get("max_items") != "3" || query.Get("summary") != "true" {
		t.Fatalf("query = %v", query)
	}
	if got := captured.Header.Get("Authorization"); got != "Bearer test-key" {
		t.Fatalf("Authorization = %q", got)
	}
	if got := captured.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := captured.Header.Get("Accept"); got != "application/json" {
		t.Fatalf("Accept = %q", got)
	}
	if got := captured.Header.Get("User-Agent"); got != "anyapi-go/"+Version {
		t.Fatalf("User-Agent = %q", got)
	}
	if got := captured.Header.Get("Idempotency-Key"); got == "" {
		t.Fatal("missing Idempotency-Key")
	} else if err := validateIdempotencyKey(got); err != nil {
		t.Fatalf("invalid generated key %q: %v", got, err)
	}
	if body["url"] != "ahrefs.com" || body["mode"] != "exact" {
		t.Fatalf("body = %v", body)
	}
	if result.Provider != "AnyAPI" || result.CostUSD != 0.02 || result.Items != 1 || result.ResultID != "res-1" {
		t.Fatalf("unexpected metadata: %+v", result)
	}
	if result.Output == nil || !result.Output.Found || len(result.Output.Data.Items) != 1 {
		t.Fatalf("unexpected output: %+v", result.Output)
	}
	item := result.Output.Data.Items[0]
	if item.URLFrom != "https://example.com/page" || item.DomainRating == nil || *item.DomainRating != 82 {
		t.Fatalf("unexpected item: %+v", item)
	}
	data, err := result.Unwrap()
	if err != nil || len(data.Items) != 1 {
		t.Fatalf("Unwrap = %+v, %v", data, err)
	}
}

func TestRawRunAndUnwrapErrors(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/run/raw.demo":
			writeTestJSON(w, http.StatusOK, map[string]any{
				"output":   map[string]any{"found": true, "data": map[string]any{"ok": true}},
				"provider": "AnyAPI", "costUsd": 0.01, "items": 1, "replayed": false,
			})
		case "/v1/run/empty.demo":
			writeTestJSON(w, http.StatusOK, runEnvelope(false, nil, 0.01))
		case "/v1/run/replay.demo":
			writeTestJSON(w, http.StatusOK, map[string]any{
				"output": nil, "provider": "AnyAPI", "costUsd": 0.01, "items": 0, "replayed": true,
			})
		default:
			http.NotFound(w, r)
		}
	})

	raw, err := client.Run(context.Background(), "raw.demo", map[string]any{"x": 1})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	rawData, err := raw.Unwrap()
	if err != nil || string(rawData) != `{"ok":true}` {
		t.Fatalf("raw Unwrap = %s, %v", rawData, err)
	}

	emptyResult, err := runTyped[map[string]any](context.Background(), client, "empty.demo", map[string]any{})
	if err != nil {
		t.Fatalf("empty run: %v", err)
	}
	if _, err := emptyResult.Unwrap(); err == nil {
		t.Fatal("expected empty unwrap error")
	} else {
		var resultNotFound *ResultNotFoundError
		var notFound *NotFoundError
		if !errors.As(err, &resultNotFound) || !errors.As(err, &notFound) {
			t.Fatalf("expected ResultNotFoundError/NotFoundError, got %T (%v)", err, err)
		}
	}

	replayResult, err := runTyped[map[string]any](context.Background(), client, "replay.demo", map[string]any{})
	if err != nil {
		t.Fatalf("replay run: %v", err)
	}
	if replayResult.Output != nil || !replayResult.Replayed {
		t.Fatalf("unexpected replay result: %+v", replayResult)
	}
	if _, err := replayResult.Unwrap(); err == nil {
		t.Fatal("expected replay unwrap error")
	} else {
		var apiErr *AnyAPIError
		if !errors.As(err, &apiErr) || apiErr.Status != 200 || !strings.Contains(apiErr.Message, "not retained") {
			t.Fatalf("unexpected replay error: %#v", err)
		}
	}
}

func TestErrorStatusMapping(t *testing.T) {
	type checkFn func(t *testing.T, err error, base *AnyAPIError)
	cases := []struct {
		status int
		body   map[string]any
		header map[string]string
		check  checkFn
	}{
		{400, map[string]any{"error": "bad input", "code": "invalid_input"}, nil, func(t *testing.T, err error, base *AnyAPIError) {
			var target *BadRequestError
			if !errors.As(err, &target) {
				t.Fatalf("got %T", err)
			}
		}},
		{401, map[string]any{"error": "no auth", "code": "unauthorized"}, nil, func(t *testing.T, err error, _ *AnyAPIError) {
			var target *AuthenticationError
			if !errors.As(err, &target) {
				t.Fatalf("got %T", err)
			}
		}},
		{402, map[string]any{"error": "pay", "code": "insufficient_balance"}, nil, func(t *testing.T, err error, _ *AnyAPIError) {
			var target *InsufficientBalanceError
			if !errors.As(err, &target) {
				t.Fatalf("got %T", err)
			}
		}},
		{404, map[string]any{"error": "missing"}, nil, func(t *testing.T, err error, _ *AnyAPIError) {
			var target *NotFoundError
			if !errors.As(err, &target) {
				t.Fatalf("got %T", err)
			}
		}},
		{429, map[string]any{"error": "slow", "code": "rate_limited"}, map[string]string{"Retry-After": "60"}, func(t *testing.T, err error, _ *AnyAPIError) {
			var target *RateLimitedError
			if !errors.As(err, &target) {
				t.Fatalf("got %T", err)
			}
			if target.RetryAfter != 60*time.Second {
				t.Fatalf("RetryAfter = %v", target.RetryAfter)
			}
		}},
		{502, map[string]any{"error": "upstream", "code": "upstream_failed"}, nil, func(t *testing.T, err error, _ *AnyAPIError) {
			var target *UpstreamError
			if !errors.As(err, &target) {
				t.Fatalf("got %T", err)
			}
		}},
		{409, map[string]any{"error": "conflict", "code": "idempotency_conflict"}, nil, func(t *testing.T, err error, base *AnyAPIError) {
			var target *AnyAPIError
			if !errors.As(err, &target) || target.Code != "idempotency_conflict" {
				t.Fatalf("got %T", err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Anyapi-Request-Id", "req-123")
				for k, v := range tc.header {
					w.Header().Set(k, v)
				}
				writeTestJSON(w, tc.status, tc.body)
			})
			_, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
			if err == nil {
				t.Fatal("expected error")
			}
			var base *AnyAPIError
			if !errors.As(err, &base) {
				t.Fatalf("errors.As AnyAPIError failed for %T", err)
			}
			if base.Status != tc.status || base.RequestID != "req-123" {
				t.Fatalf("base = %+v", base)
			}
			tc.check(t, err, base)
		})
	}
}

func Test429RetryHonorsRetryAfterCeiling(t *testing.T) {
	t.Run("zero delay retries with same key", func(t *testing.T) {
		var attempts int32
		var mu sync.Mutex
		var keys []string
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			keys = append(keys, r.Header.Get("Idempotency-Key"))
			mu.Unlock()
			n := atomic.AddInt32(&attempts, 1)
			if n == 1 {
				w.Header().Set("Retry-After", "0")
				writeTestJSON(w, http.StatusTooManyRequests, map[string]any{"error": "slow", "code": "rate_limited"})
				return
			}
			writeTestJSON(w, http.StatusOK, runEnvelope(true, map[string]any{"items": []any{}}, 0.01))
		}, WithMaxRetries(1), WithTimeout(2*time.Second))
		result, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
		if err != nil {
			t.Fatalf("Backlinks: %v", err)
		}
		if result.Provider != "AnyAPI" || atomic.LoadInt32(&attempts) != 2 {
			t.Fatalf("attempts = %d", attempts)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
			t.Fatalf("idempotency keys = %v", keys)
		}
	})

	t.Run("long delay returns immediately", func(t *testing.T) {
		var attempts int32
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&attempts, 1)
			w.Header().Set("Retry-After", "9")
			writeTestJSON(w, http.StatusTooManyRequests, map[string]any{"error": "slow", "code": "rate_limited"})
		}, WithMaxRetries(3))
		_, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
		var target *RateLimitedError
		if !errors.As(err, &target) || target.RetryAfter != 9*time.Second {
			t.Fatalf("err = %#v", err)
		}
		if atomic.LoadInt32(&attempts) != 1 {
			t.Fatalf("attempts = %d", attempts)
		}
	})
}

func TestIdempotencyInProgressBudget(t *testing.T) {
	t.Run("retries when delay fits", func(t *testing.T) {
		var attempts int32
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			n := atomic.AddInt32(&attempts, 1)
			if n == 1 {
				w.Header().Set("Retry-After", "0")
				writeTestJSON(w, http.StatusConflict, map[string]any{"error": "running", "code": "idempotency_in_progress"})
				return
			}
			writeTestJSON(w, http.StatusOK, runEnvelope(true, map[string]any{"items": []any{}}, 0.01))
		}, WithMaxRetries(2), WithMaxInProgressWait(0))
		if _, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"}); err != nil {
			t.Fatalf("Backlinks: %v", err)
		}
		if atomic.LoadInt32(&attempts) != 2 {
			t.Fatalf("attempts = %d", attempts)
		}
	})

	t.Run("does not truncate wait beyond budget", func(t *testing.T) {
		var attempts int32
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&attempts, 1)
			w.Header().Set("Retry-After", "30")
			writeTestJSON(w, http.StatusConflict, map[string]any{"error": "running", "code": "idempotency_in_progress"})
		}, WithMaxRetries(2), WithMaxInProgressWait(time.Second))
		start := time.Now()
		_, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
		if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
			t.Fatalf("waited too long: %v", elapsed)
		}
		var apiErr *AnyAPIError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict || apiErr.Code != "idempotency_in_progress" {
			t.Fatalf("err = %#v", err)
		}
		if atomic.LoadInt32(&attempts) != 1 {
			t.Fatalf("attempts = %d", attempts)
		}
	})
}

func TestTimeoutIsNotRetried(t *testing.T) {
	var attempts int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	}, WithMaxRetries(3), WithTimeout(25*time.Millisecond))
	start := time.Now()
	_, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
	if elapsed := time.Since(start); elapsed > 250*time.Millisecond {
		t.Fatalf("timeout took too long: %v", elapsed)
	}
	var target *TimeoutError
	if !errors.As(err, &target) || target.Status != 0 {
		t.Fatalf("err = %#v", err)
	}
	if atomic.LoadInt32(&attempts) != 1 {
		t.Fatalf("attempts = %d", attempts)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonHTTPResponse(req *http.Request, body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func customTransportClient(t *testing.T, rt roundTripFunc, opts ...ClientOption) *Client {
	t.Helper()
	base := []ClientOption{
		WithAPIKey("test-key"),
		WithBaseURL("https://example.invalid"),
		WithHTTPClient(&http.Client{Transport: rt}),
	}
	base = append(base, opts...)
	client, err := NewClient(base...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func TestNetworkRetryRules(t *testing.T) {
	billedEnvelope := `{"output":{"found":true,"data":{"items":[]}},"provider":"AnyAPI","costUsd":0,"items":0,"replayed":false}`

	t.Run("billed POST retries proven pre-send dial failure", func(t *testing.T) {
		var attempts int32
		client := customTransportClient(t, func(r *http.Request) (*http.Response, error) {
			if atomic.AddInt32(&attempts, 1) == 1 {
				return nil, &url.Error{Op: "Post", URL: r.URL.String(), Err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("refused")}}
			}
			return jsonHTTPResponse(r, billedEnvelope), nil
		}, WithMaxRetries(1), WithTimeout(2*time.Second))
		if _, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"}); err != nil {
			t.Fatalf("Backlinks: %v", err)
		}
		if atomic.LoadInt32(&attempts) != 2 {
			t.Fatalf("attempts = %d", attempts)
		}
	})

	t.Run("billed POST does not retry ambiguous failure", func(t *testing.T) {
		var attempts int32
		client := customTransportClient(t, func(r *http.Request) (*http.Response, error) {
			atomic.AddInt32(&attempts, 1)
			return nil, &url.Error{Op: "Post", URL: r.URL.String(), Err: errors.New("connection reset")}
		}, WithMaxRetries(2))
		_, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
		var target *ConnectionError
		if !errors.As(err, &target) {
			t.Fatalf("err = %#v", err)
		}
		if atomic.LoadInt32(&attempts) != 1 {
			t.Fatalf("attempts = %d", attempts)
		}
	})

	t.Run("GET retries a network failure", func(t *testing.T) {
		var attempts int32
		client := customTransportClient(t, func(r *http.Request) (*http.Response, error) {
			if atomic.AddInt32(&attempts, 1) == 1 {
				return nil, errors.New("temporary")
			}
			return jsonHTTPResponse(r, `{"usd":12.5}`), nil
		}, WithMaxRetries(1), WithTimeout(2*time.Second))
		balance, err := client.Balance(context.Background())
		if err != nil || balance.USD != 12.5 {
			t.Fatalf("Balance = %+v, %v", balance, err)
		}
		if atomic.LoadInt32(&attempts) != 2 {
			t.Fatalf("attempts = %d", attempts)
		}
	})
}

func TestDurableRunStartAndRequests(t *testing.T) {
	t.Run("Run waits from 202 succeeded snapshot", func(t *testing.T) {
		var calls int32
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			switch r.URL.Path {
			case "/v1/run/ahrefs.backlinks":
				writeTestJSON(w, http.StatusAccepted, map[string]any{
					"requestId": "req-1",
					"sku":       "ahrefs.backlinks",
					"status":    "succeeded",
					"createdAt": "2026-01-01T00:00:00Z",
					"result":    runEnvelope(true, map[string]any{"items": []any{}}, 0.01),
				})
			default:
				http.NotFound(w, r)
			}
		})
		result, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
		if err != nil || result.Provider != "AnyAPI" {
			t.Fatalf("Backlinks = %+v, %v", result, err)
		}
		if atomic.LoadInt32(&calls) != 1 {
			t.Fatalf("calls = %d", calls)
		}
	})

	t.Run("Run returns RequestPendingError when wait exceeds deadline", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeTestJSON(w, http.StatusAccepted, map[string]any{
				"requestId":         "req-pending",
				"sku":               "ahrefs.backlinks",
				"status":            "running",
				"createdAt":         "2026-01-01T00:00:00Z",
				"retryAfterSeconds": 2,
			})
		}, WithTimeout(40*time.Millisecond))
		_, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"})
		var pending *RequestPendingError
		if !errors.As(err, &pending) || pending.DurableRequestID != "req-pending" {
			t.Fatalf("err = %#v", err)
		}
		var timeoutErr *TimeoutError
		if !errors.As(err, &timeoutErr) {
			t.Fatalf("RequestPendingError should unwrap to TimeoutError: %v", err)
		}
	})

	t.Run("Start and Requests Get Wait", func(t *testing.T) {
		var startCalls int32
		var mu sync.Mutex
		var paths []string
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			paths = append(paths, r.Method+" "+r.URL.Path)
			mu.Unlock()
			switch r.URL.Path {
			case "/v1/run/ahrefs.backlinks":
				if r.Header.Get("Prefer") != "respond-async" {
					t.Errorf("Prefer = %q", r.Header.Get("Prefer"))
				}
				atomic.AddInt32(&startCalls, 1)
				writeTestJSON(w, http.StatusAccepted, map[string]any{
					"requestId": "req-start",
					"sku":       "ahrefs.backlinks",
					"status":    "running",
					"createdAt": "2026-01-01T00:00:00Z",
				})
			case "/v1/requests/req-start":
				writeTestJSON(w, http.StatusOK, map[string]any{
					"requestId": "req-start",
					"sku":       "ahrefs.backlinks",
					"status":    "succeeded",
					"createdAt": "2026-01-01T00:00:00Z",
					"result":    runEnvelope(true, map[string]any{"items": []any{}}, 0.01),
				})
			default:
				http.NotFound(w, r)
			}
		})
		started, err := client.Start(context.Background(), "ahrefs.backlinks", AhrefsBacklinksInput{URL: "x"})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		if !started.IsSnapshot() || started.Snapshot.RequestID != "req-start" || started.Result != nil {
			t.Fatalf("unexpected StartResult: %+v", started)
		}
		snapshot, err := client.Requests.Get(context.Background(), "req-start")
		if err != nil || snapshot.Status != RequestStatusSucceeded || snapshot.Result == nil {
			t.Fatalf("Requests.Get = %+v, %v", snapshot, err)
		}
		waited, err := client.Requests.Wait(context.Background(), "req-start")
		if err != nil || waited.Provider != "AnyAPI" {
			t.Fatalf("Requests.Wait = %+v, %v", waited, err)
		}
		if atomic.LoadInt32(&startCalls) != 1 {
			t.Fatalf("Start calls = %d", startCalls)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(paths) < 3 || paths[0] != "POST /v1/run/ahrefs.backlinks" {
			t.Fatalf("paths = %v", paths)
		}
	})

	t.Run("Start returns immediate 200 result", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeTestJSON(w, http.StatusOK, runEnvelope(true, map[string]any{"items": []any{}}, 0.01))
		})
		started, err := client.Start(context.Background(), "ahrefs.backlinks", AhrefsBacklinksInput{URL: "x"})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		if started.IsSnapshot() || started.Result == nil || started.Result.Provider != "AnyAPI" {
			t.Fatalf("unexpected StartResult: %+v", started)
		}
	})
}

func TestIdempotencyOffAndExplicitKeyValidation(t *testing.T) {
	var gotKey string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Idempotency-Key")
		writeTestJSON(w, http.StatusOK, runEnvelope(true, map[string]any{"items": []any{}}, 0.01))
	}, WithIdempotency(IdempotencyOff))
	if _, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"}, WithIdempotencyKey("ignored")); err != nil {
		t.Fatalf("Backlinks: %v", err)
	}
	if gotKey != "" {
		t.Fatalf("Idempotency-Key = %q with idempotency off", gotKey)
	}

	client = newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeTestJSON(w, http.StatusOK, runEnvelope(true, map[string]any{"items": []any{}}, 0.01))
	})
	if _, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"}, WithIdempotencyKey("bad key")); err == nil {
		t.Fatal("expected invalid idempotency key error")
	}
	if _, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"}, WithMaxItems(-1)); err == nil {
		t.Fatal("expected invalid maxItems error")
	}
	if _, err := client.Ahrefs.Backlinks(context.Background(), AhrefsBacklinksInput{URL: "x"}, WithRequestTimeout(0)); err == nil {
		t.Fatal("expected invalid timeout error")
	}
}

func ptr[T any](v T) *T { return &v }
