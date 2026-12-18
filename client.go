package anyapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	retryBaseDelay            = 500 * time.Millisecond
	retryMaxDelay             = 8 * time.Second
	idempotencyInProgressCode = "idempotency_in_progress"
)

// Client is the AnyAPI SDK client. Platform namespaces are available as promoted fields
// such as client.Ahrefs and client.Google; account and discovery helpers are methods.
type Client struct {
	cfg        *clientConfig
	httpClient *http.Client

	// Requests exposes durable request inspection and waiting helpers.
	Requests *RequestsService

	generatedNamespaces
}

// RequestsService inspects and waits for durable requests.
type RequestsService struct {
	client *Client
}

// NewClient constructs a Client. The API key comes from WithAPIKey or, when omitted, the
// ANYAPI_API_KEY environment variable.
func NewClient(opts ...ClientOption) (*Client, error) {
	cfg := defaultClientConfig()
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv("ANYAPI_API_KEY")
	}
	if cfg.apiKey == "" {
		return nil, &AnyAPIError{Message: "no API key: pass WithAPIKey or set ANYAPI_API_KEY", Status: 0}
	}
	cfg.baseURL = strings.TrimRight(cfg.baseURL, "/")
	if err := cfg.validate(); err != nil {
		return nil, &AnyAPIError{Message: err.Error(), Status: 0}
	}
	c := &Client{cfg: &cfg, httpClient: cfg.httpClient}
	c.Requests = &RequestsService{client: c}
	c.generatedNamespaces = newGeneratedNamespaces(c)
	return c, nil
}

// Run executes any SKU by slug and returns its raw data payload as JSON. Generated
// per-platform methods return the typed payload instead.
func (c *Client) Run(ctx context.Context, slug string, input any, opts ...RequestOption) (*RunResult[json.RawMessage], error) {
	ro, err := resolveRequestOptions(opts)
	if err != nil {
		return nil, err
	}
	return c.runRawResult(ctx, slug, input, ro)
}

func runTyped[T any](ctx context.Context, c *Client, slug string, input any, opts ...RequestOption) (*RunResult[T], error) {
	ro, err := resolveRequestOptions(opts)
	if err != nil {
		return nil, err
	}
	raw, err := c.runRawResult(ctx, slug, input, ro)
	if err != nil {
		return nil, err
	}
	return convertRunResult[T](raw)
}

// Start begins durable work. An HTTP 200 response returns Result immediately (completed or
// replayed); an HTTP 202 response returns Snapshot with a durable request id.
func (c *Client) Start(ctx context.Context, slug string, input any, opts ...RequestOption) (*StartResult[json.RawMessage], error) {
	ro, err := resolveRequestOptions(opts)
	if err != nil {
		return nil, err
	}
	body, err := marshalInput(input)
	if err != nil {
		return nil, err
	}
	rawURL := buildRunURL(c.cfg.baseURL, slug, ro)
	resp, err := c.doRaw(ctx, http.MethodPost, rawURL, body, ro, map[string]string{"Prefer": "respond-async"}, true)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusAccepted {
		snapshot, err := decodeJSON[RequestSnapshot[json.RawMessage]](resp.body, resp.header)
		if err != nil {
			return nil, err
		}
		return &StartResult[json.RawMessage]{Snapshot: &snapshot}, nil
	}
	result, err := decodeJSON[RunResult[json.RawMessage]](resp.body, resp.header)
	if err != nil {
		return nil, err
	}
	return &StartResult[json.RawMessage]{Result: &result}, nil
}

func (c *Client) runRawResult(ctx context.Context, slug string, input any, ro requestOptions) (*RunResult[json.RawMessage], error) {
	body, err := marshalInput(input)
	if err != nil {
		return nil, err
	}
	rawURL := buildRunURL(c.cfg.baseURL, slug, ro)
	startedAt := time.Now()
	totalTimeout := effectiveTimeout(c.cfg.timeout, ro.timeout)
	resp, err := c.doRaw(ctx, http.MethodPost, rawURL, body, ro, nil, true)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusAccepted {
		snapshot, err := decodeJSON[RequestSnapshot[json.RawMessage]](resp.body, resp.header)
		if err != nil {
			return nil, err
		}
		deadline := startedAt.Add(totalTimeout)
		return c.waitRaw(ctx, snapshot.RequestID, &snapshot, deadline, ro)
	}
	result, err := decodeJSON[RunResult[json.RawMessage]](resp.body, resp.header)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func marshalInput(input any) ([]byte, error) {
	if input == nil {
		return []byte("{}"), nil
	}
	body, err := json.Marshal(input)
	if err != nil {
		return nil, &AnyAPIError{Message: "marshal input: " + err.Error(), Status: 0}
	}
	return body, nil
}

func buildRunURL(baseURL, slug string, ro requestOptions) string {
	base := strings.TrimRight(baseURL, "/")
	u := base + "/v1/run/" + url.PathEscape(slug)
	query := url.Values{}
	if len(ro.fields) > 0 {
		query.Set("fields", strings.Join(ro.fields, ","))
	}
	if ro.maxItems != nil {
		query.Set("max_items", strconv.Itoa(*ro.maxItems))
	}
	if ro.summary {
		query.Set("summary", "true")
	}
	if encoded := query.Encode(); encoded != "" {
		u += "?" + encoded
	}
	return u
}

type httpResponse struct {
	status int
	header http.Header
	body   []byte
}

type sendOutcome struct {
	status      int
	header      http.Header
	body        []byte
	err         error
	timedOut    bool
	aborted     bool
	buildFailed bool
}

func (c *Client) send(ctx context.Context, method, rawURL string, body []byte, headers http.Header, timeout time.Duration) sendOutcome {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(reqCtx, method, rawURL, reader)
	if err != nil {
		return sendOutcome{err: err, buildFailed: true}
	}
	req.Header = headers.Clone()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		out := sendOutcome{err: err}
		if errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
			out.timedOut = true
		} else if ctx.Err() != nil {
			out.aborted = true
		}
		return out
	}
	data, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if readErr != nil {
		out := sendOutcome{err: readErr, status: resp.StatusCode, header: resp.Header}
		if errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
			out.timedOut = true
		} else if ctx.Err() != nil {
			out.aborted = true
		}
		return out
	}
	return sendOutcome{status: resp.StatusCode, header: resp.Header, body: data}
}

func (c *Client) doRaw(ctx context.Context, method, rawURL string, body []byte, ro requestOptions, extraHeaders map[string]string, accept202 bool) (*httpResponse, error) {
	timeout := effectiveTimeout(c.cfg.timeout, ro.timeout)
	maxRetries := effectiveMaxRetries(c.cfg.maxRetries, ro.maxRetries)
	maxInProgressWait := effectiveMaxInProgressWait(c.cfg.maxInProgressWait, ro.maxInProgressWait)

	headers := make(http.Header)
	headers.Set("Accept", "application/json")
	if body != nil {
		headers.Set("Content-Type", "application/json")
	}
	headers.Set("Authorization", "Bearer "+c.cfg.apiKey)
	for name, value := range extraHeaders {
		headers.Set(name, value)
	}
	headers.Set("User-Agent", defaultUserAgent)

	billedPost := method == http.MethodPost && body != nil
	if billedPost && c.cfg.idempotency == IdempotencyAuto {
		key := ""
		if ro.idempotencyKey != nil {
			key = *ro.idempotencyKey
		} else {
			generated, err := generateIdempotencyKey()
			if err != nil {
				return nil, err
			}
			key = generated
		}
		if err := validateIdempotencyKey(key); err != nil {
			return nil, err
		}
		headers.Set("Idempotency-Key", key)
	}

	attempt := 0
	inProgressWaited := time.Duration(0)
	for {
		outcome := c.send(ctx, method, rawURL, body, headers, timeout)
		if outcome.err != nil {
			if outcome.buildFailed {
				return nil, &AnyAPIError{Message: "build request: " + outcome.err.Error(), Status: 0}
			}
			if outcome.timedOut {
				return nil, &TimeoutError{AnyAPIError: AnyAPIError{Message: "request timed out", Status: 0}}
			}
			if outcome.aborted {
				return nil, &ConnectionError{AnyAPIError: AnyAPIError{Message: "request aborted", Status: 0}}
			}
			connErr := &ConnectionError{AnyAPIError: AnyAPIError{Message: outcome.err.Error(), Status: 0}}
			safeToRetry := method != http.MethodPost || body == nil || isDefinitelyPreSendConnectionError(outcome.err)
			if safeToRetry && attempt < maxRetries {
				if err := sleepContext(ctx, backoffDelay(attempt)); err != nil {
					return nil, err
				}
				attempt++
				continue
			}
			return nil, connErr
		}

		if outcome.status == http.StatusOK || (accept202 && outcome.status == http.StatusAccepted) {
			return &httpResponse{status: outcome.status, header: outcome.header, body: outcome.body}, nil
		}

		message, code := messageFromBody(outcome.body, outcome.status)
		requestID := requestIDFromHeader(outcome.header)
		retryAfter, hasRetryAfter := parseRetryAfter(outcome.header)

		if outcome.status == http.StatusTooManyRequests && attempt < maxRetries && (!hasRetryAfter || retryAfter <= retryMaxDelay) {
			delay := backoffDelay(attempt)
			if hasRetryAfter {
				delay = retryAfter
			}
			if err := sleepContext(ctx, delay); err != nil {
				return nil, err
			}
			attempt++
			continue
		}

		if billedPost && outcome.status == http.StatusConflict && code == idempotencyInProgressCode && attempt < maxRetries {
			delay := backoffDelay(attempt)
			if hasRetryAfter {
				delay = retryAfter
			}
			if inProgressWaited+delay <= maxInProgressWait {
				if err := sleepContext(ctx, delay); err != nil {
					return nil, err
				}
				inProgressWaited += delay
				attempt++
				continue
			}
		}

		return nil, errorFromStatus(outcome.status, message, requestID, code, retryAfter, hasRetryAfter)
	}
}

func isDefinitelyPreSendConnectionError(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return opErr.Op == "dial" || opErr.Op == "proxyconnect"
	}
	return false
}

func backoffDelay(attempt int) time.Duration {
	base := retryBaseDelay
	for i := 0; i < attempt && base < retryMaxDelay; i++ {
		base *= 2
	}
	if base > retryMaxDelay {
		base = retryMaxDelay
	}
	factor := 0.5 + rand.Float64()
	return time.Duration(float64(base) * factor)
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		if ctx.Err() != nil {
			return &ConnectionError{AnyAPIError: AnyAPIError{Message: "request aborted", Status: 0}}
		}
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return &ConnectionError{AnyAPIError: AnyAPIError{Message: "request aborted", Status: 0}}
	case <-timer.C:
		return nil
	}
}

func decodeJSON[T any](body []byte, headers http.Header) (T, error) {
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		return value, &AnyAPIError{
			Message:   "failed to parse response JSON",
			Status:    200,
			RequestID: requestIDFromHeader(headers),
		}
	}
	return value, nil
}

func convertRunResult[T any](raw *RunResult[json.RawMessage]) (*RunResult[T], error) {
	if raw == nil {
		return nil, &AnyAPIError{Message: "failed to parse response JSON", Status: 200}
	}
	out := &RunResult[T]{
		Provider: raw.Provider,
		CostUSD:  raw.CostUSD,
		Items:    raw.Items,
		Replayed: raw.Replayed,
		ResultID: raw.ResultID,
		JQError:  raw.JQError,
		Hint:     raw.Hint,
	}
	if raw.Output != nil {
		var data T
		if raw.Output.Found && len(raw.Output.Data) > 0 && string(raw.Output.Data) != "null" {
			if err := json.Unmarshal(raw.Output.Data, &data); err != nil {
				return nil, &AnyAPIError{Message: "failed to parse response JSON", Status: 200}
			}
		}
		out.Output = &Output[T]{Found: raw.Output.Found, Data: data, Reason: raw.Output.Reason}
	}
	return out, nil
}

func convertRawPageResult[T any](raw *RunResult[json.RawMessage]) (*RunResult[T], error) {
	return convertRunResult[T](raw)
}

func (c *Client) waitRaw(ctx context.Context, requestID string, initial *RequestSnapshot[json.RawMessage], deadline time.Time, ro requestOptions) (*RunResult[json.RawMessage], error) {
	inspect := func() (*RequestSnapshot[json.RawMessage], error) {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, newRequestPending(requestID)
		}
		getRO := requestOptions{timeout: &remaining}
		rawURL := strings.TrimRight(c.cfg.baseURL, "/") + "/v1/requests/" + url.PathEscape(requestID)
		resp, err := c.doRaw(ctx, http.MethodGet, rawURL, nil, getRO, nil, false)
		if err != nil {
			var timeoutErr *TimeoutError
			if errors.As(err, &timeoutErr) {
				return nil, newRequestPending(requestID)
			}
			return nil, err
		}
		snapshot, err := decodeJSON[RequestSnapshot[json.RawMessage]](resp.body, resp.header)
		if err != nil {
			return nil, err
		}
		return &snapshot, nil
	}

	snapshot := initial
	if snapshot == nil {
		var err error
		snapshot, err = inspect()
		if err != nil {
			return nil, err
		}
	}
	for snapshot.Status == RequestStatusQueued || snapshot.Status == RequestStatusRunning {
		waitSeconds := int64(2)
		if snapshot.RetryAfterSeconds != nil {
			waitSeconds = *snapshot.RetryAfterSeconds
		}
		if waitSeconds < 1 {
			waitSeconds = 1
		}
		wait := time.Duration(waitSeconds) * time.Second
		if time.Now().Add(wait).After(deadline) {
			return nil, newRequestPending(requestID)
		}
		if err := sleepContext(ctx, wait); err != nil {
			return nil, err
		}
		var err error
		snapshot, err = inspect()
		if err != nil {
			return nil, err
		}
	}
	if snapshot.Status == RequestStatusSucceeded && snapshot.Result != nil {
		return snapshot.Result, nil
	}
	if snapshot.ResultExpired {
		return nil, &AnyAPIError{Message: "request result expired", Status: 410, RequestID: requestID, Code: "result_expired"}
	}
	code := ""
	if snapshot.Error != nil {
		code = snapshot.Error.Code
	}
	reason := string(snapshot.Status)
	if code != "" {
		reason = code
	}
	return nil, &AnyAPIError{Message: "request ended with " + reason, Status: 502, RequestID: requestID, Code: code}
}

// Get fetches the current snapshot of one durable request.
func (s *RequestsService) Get(ctx context.Context, requestID string) (*RequestSnapshot[json.RawMessage], error) {
	rawURL := strings.TrimRight(s.client.cfg.baseURL, "/") + "/v1/requests/" + url.PathEscape(requestID)
	resp, err := s.client.doRaw(ctx, http.MethodGet, rawURL, nil, requestOptions{}, nil, false)
	if err != nil {
		return nil, err
	}
	snapshot, err := decodeJSON[RequestSnapshot[json.RawMessage]](resp.body, resp.header)
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// Wait polls a durable request until it completes, fails, or the call deadline elapses.
func (s *RequestsService) Wait(ctx context.Context, requestID string, opts ...RequestOption) (*RunResult[json.RawMessage], error) {
	ro, err := resolveRequestOptions(opts)
	if err != nil {
		return nil, err
	}
	timeout := effectiveTimeout(s.client.cfg.timeout, ro.timeout)
	deadline := time.Now().Add(timeout)
	return s.client.waitRaw(ctx, requestID, nil, deadline, ro)
}

func httpGetJSON[T any](ctx context.Context, c *Client, path string) (T, error) {
	var zero T
	rawURL := strings.TrimRight(c.cfg.baseURL, "/") + path
	resp, err := c.doRaw(ctx, http.MethodGet, rawURL, nil, requestOptions{}, nil, false)
	if err != nil {
		return zero, err
	}
	value, err := decodeJSON[T](resp.body, resp.header)
	if err != nil {
		return zero, err
	}
	return value, nil
}

// Balance returns the current wallet balance in USD.
func (c *Client) Balance(ctx context.Context) (*Balance, error) {
	value, err := httpGetJSON[Balance](ctx, c, "/v1/balance")
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// Me returns the authenticated account profile, dropping internal-only server fields.
func (c *Client) Me(ctx context.Context) (*AccountProfile, error) {
	raw, err := httpGetJSON[profileResponse](ctx, c, "/v1/me")
	if err != nil {
		return nil, err
	}
	profile := mapProfile(raw)
	return &profile, nil
}

// ErrSearchScope is returned by Search when query, category, and platform are all empty.
var ErrSearchScope = &AnyAPIError{Message: "search needs at least one of query, category, or platform", Status: 0}

// Catalog browses APIs, optionally scoped by category. It never accepts a query.
func (c *Client) Catalog(ctx context.Context, opts ...CatalogOption) ([]CatalogEntry, error) {
	var co catalogOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&co)
		}
	}
	path := "/v1/apis"
	if co.category != "" {
		query := url.Values{}
		query.Set("category", co.category)
		path += "?" + query.Encode()
	}
	raw, err := httpGetJSON[any](ctx, c, path)
	if err != nil {
		return nil, err
	}
	return mapCatalogList(raw)
}

// Search performs ranked catalog search. Browse never accepts a query; at least one of
// Query, Category, or Platform is required. Limit must be non-negative when set.
func (c *Client) Search(ctx context.Context, options SearchOptions) (*CatalogSearchResults, error) {
	if options.Query == "" && options.Category == "" && options.Platform == "" {
		return nil, ErrSearchScope
	}
	if options.Limit < 0 {
		return nil, &AnyAPIError{Message: "search limit must not be negative", Status: 0}
	}
	query := url.Values{}
	if options.Query != "" {
		query.Set("q", options.Query)
	}
	if options.Category != "" {
		query.Set("category", options.Category)
	}
	if options.Platform != "" {
		query.Set("platform", options.Platform)
	}
	if options.Limit > 0 {
		query.Set("limit", strconv.Itoa(options.Limit))
	}
	raw, err := httpGetJSON[any](ctx, c, "/catalog/search?"+query.Encode())
	if err != nil {
		return nil, err
	}
	return mapCatalogSearch(raw)
}

// Describe returns one API's full catalog detail including schemas and latency.
func (c *Client) Describe(ctx context.Context, slug string) (*CatalogEntry, error) {
	raw, err := httpGetJSON[any](ctx, c, "/v1/apis/"+url.PathEscape(slug))
	if err != nil {
		return nil, err
	}
	entry, err := mapCatalogDetail(raw)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}
