package anyapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the AnyAPI gateway base URL.
	DefaultBaseURL = "https://api.getanyapi.com"
	// DefaultTimeout matches the gateway's own 5-minute execution budget.
	DefaultTimeout = 5 * time.Minute
	// DefaultMaxRetries is the default number of retries after the initial attempt.
	DefaultMaxRetries = 2
	// DefaultMaxInProgressWait caps total time spent waiting out 409 idempotency_in_progress.
	DefaultMaxInProgressWait = 60 * time.Second
)

// IdempotencyMode controls automatic Idempotency-Key headers on billed POST requests.
type IdempotencyMode string

const (
	// IdempotencyAuto sends a generated key on every billed POST (default).
	IdempotencyAuto IdempotencyMode = "auto"
	// IdempotencyOff disables the header even if a request option supplies a key.
	IdempotencyOff IdempotencyMode = "off"
)

type clientConfig struct {
	apiKey            string
	baseURL           string
	httpClient        *http.Client
	timeout           time.Duration
	maxRetries        int
	maxInProgressWait time.Duration
	idempotency       IdempotencyMode
}

// ClientOption configures NewClient.
type ClientOption func(*clientConfig) error

// WithAPIKey sets the AnyAPI key. When omitted, NewClient reads ANYAPI_API_KEY from the
// environment.
func WithAPIKey(key string) ClientOption {
	return func(cfg *clientConfig) error {
		cfg.apiKey = key
		return nil
	}
}

// WithBaseURL overrides the gateway base URL. The default is DefaultBaseURL.
func WithBaseURL(baseURL string) ClientOption {
	return func(cfg *clientConfig) error {
		trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
		if trimmed == "" {
			return &AnyAPIError{Message: "base URL must not be empty", Status: 0}
		}
		cfg.baseURL = trimmed
		return nil
	}
}

// WithHTTPClient uses a caller-provided HTTP client. The default is &http.Client{} with
// per-request context timeouts.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(cfg *clientConfig) error {
		if client == nil {
			return &AnyAPIError{Message: "HTTP client must not be nil", Status: 0}
		}
		cfg.httpClient = client
		return nil
	}
}

// WithTimeout sets the per-request timeout. Default is DefaultTimeout (5 minutes).
func WithTimeout(timeout time.Duration) ClientOption {
	return func(cfg *clientConfig) error {
		if timeout <= 0 {
			return &AnyAPIError{Message: "timeout must be greater than zero", Status: 0}
		}
		cfg.timeout = timeout
		return nil
	}
}

// WithMaxRetries sets the maximum retries after the initial attempt. Default is 2.
func WithMaxRetries(maxRetries int) ClientOption {
	return func(cfg *clientConfig) error {
		if maxRetries < 0 {
			return &AnyAPIError{Message: "maxRetries must not be negative", Status: 0}
		}
		cfg.maxRetries = maxRetries
		return nil
	}
}

// WithMaxInProgressWait sets the whole-call budget for waiting out 409
// idempotency_in_progress responses. Default is 60 seconds; zero surfaces the 409 at once.
func WithMaxInProgressWait(wait time.Duration) ClientOption {
	return func(cfg *clientConfig) error {
		if wait < 0 {
			return &AnyAPIError{Message: "maxInProgressWait must not be negative", Status: 0}
		}
		cfg.maxInProgressWait = wait
		return nil
	}
}

// WithIdempotency enables or disables automatic Idempotency-Key headers on billed POSTs.
func WithIdempotency(mode IdempotencyMode) ClientOption {
	return func(cfg *clientConfig) error {
		if mode != IdempotencyAuto && mode != IdempotencyOff {
			return &AnyAPIError{Message: `idempotency mode must be "auto" or "off"`, Status: 0}
		}
		cfg.idempotency = mode
		return nil
	}
}

type requestOptions struct {
	fields            []string
	maxItems          *int
	summary           bool
	timeout           *time.Duration
	maxRetries        *int
	maxInProgressWait *time.Duration
	idempotencyKey    *string
}

// RequestOption customizes one generated method call or Client.Run call.
type RequestOption func(*requestOptions)

// WithFields keeps only the named keys on each result item. Dotted paths descend. It
// shrinks the response, not the cost.
func WithFields(fields ...string) RequestOption {
	return func(o *requestOptions) {
		o.fields = append([]string(nil), fields...)
	}
}

// WithMaxItems caps result rows returned on the wire. On generated Iter methods it caps
// the total number of items yielded across all pages and is not sent as a query parameter.
func WithMaxItems(maxItems int) RequestOption {
	return func(o *requestOptions) {
		v := maxItems
		o.maxItems = &v
	}
}

// WithSummary requests a structural outline instead of full data. It does not change cost.
func WithSummary(enabled bool) RequestOption {
	return func(o *requestOptions) {
		o.summary = enabled
	}
}

// WithRequestTimeout overrides the client timeout for one call.
func WithRequestTimeout(timeout time.Duration) RequestOption {
	return func(o *requestOptions) {
		v := timeout
		o.timeout = &v
	}
}

// WithRequestMaxRetries overrides the client max retries for one call.
func WithRequestMaxRetries(maxRetries int) RequestOption {
	return func(o *requestOptions) {
		v := maxRetries
		o.maxRetries = &v
	}
}

// WithRequestMaxInProgressWait overrides the client in-progress wait budget for one call.
func WithRequestMaxInProgressWait(wait time.Duration) RequestOption {
	return func(o *requestOptions) {
		v := wait
		o.maxInProgressWait = &v
	}
}

// WithIdempotencyKey overrides the generated Idempotency-Key for one billed POST. The key
// must be 1-255 bytes of visible ASCII (0x21-0x7e).
func WithIdempotencyKey(key string) RequestOption {
	return func(o *requestOptions) {
		v := key
		o.idempotencyKey = &v
	}
}

func resolveRequestOptions(opts []RequestOption) (requestOptions, error) {
	var ro requestOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&ro)
		}
	}
	if ro.maxItems != nil && *ro.maxItems < 0 {
		return ro, &AnyAPIError{Message: "maxItems must not be negative", Status: 0}
	}
	if ro.timeout != nil && *ro.timeout <= 0 {
		return ro, &AnyAPIError{Message: "timeout must be greater than zero", Status: 0}
	}
	if ro.maxRetries != nil && *ro.maxRetries < 0 {
		return ro, &AnyAPIError{Message: "maxRetries must not be negative", Status: 0}
	}
	if ro.maxInProgressWait != nil && *ro.maxInProgressWait < 0 {
		return ro, &AnyAPIError{Message: "maxInProgressWait must not be negative", Status: 0}
	}
	return ro, nil
}

func defaultClientConfig() clientConfig {
	return clientConfig{
		baseURL:           DefaultBaseURL,
		httpClient:        &http.Client{},
		timeout:           DefaultTimeout,
		maxRetries:        DefaultMaxRetries,
		maxInProgressWait: DefaultMaxInProgressWait,
		idempotency:       IdempotencyAuto,
	}
}

func (cfg clientConfig) validate() error {
	if cfg.baseURL == "" {
		return fmt.Errorf("base URL must not be empty")
	}
	if cfg.httpClient == nil {
		return fmt.Errorf("HTTP client must not be nil")
	}
	if cfg.timeout <= 0 {
		return fmt.Errorf("timeout must be greater than zero")
	}
	if cfg.maxRetries < 0 {
		return fmt.Errorf("maxRetries must not be negative")
	}
	if cfg.maxInProgressWait < 0 {
		return fmt.Errorf("maxInProgressWait must not be negative")
	}
	if cfg.idempotency != IdempotencyAuto && cfg.idempotency != IdempotencyOff {
		return fmt.Errorf("idempotency mode must be %q or %q", IdempotencyAuto, IdempotencyOff)
	}
	return nil
}

func effectiveTimeout(defaultTimeout time.Duration, override *time.Duration) time.Duration {
	if override != nil {
		return *override
	}
	return defaultTimeout
}

func effectiveMaxRetries(defaultRetries int, override *int) int {
	if override != nil {
		return *override
	}
	return defaultRetries
}

func effectiveMaxInProgressWait(defaultWait time.Duration, override *time.Duration) time.Duration {
	if override != nil {
		return *override
	}
	return defaultWait
}
