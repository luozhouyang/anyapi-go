package anyapi

import "net/http"

// NotFoundReason explains why a successful call carried found: false. Known values are
// constants below; the field is a string so new gateway values remain readable.
type NotFoundReason = string

const (
	NotFoundReasonNotFound    NotFoundReason = "not_found"
	NotFoundReasonSuspended   NotFoundReason = "suspended"
	NotFoundReasonUnavailable NotFoundReason = "unavailable"
	NotFoundReasonTooLong     NotFoundReason = "too_long"
	NotFoundReasonBanned      NotFoundReason = "banned"
	NotFoundReasonPrivate     NotFoundReason = "private"
)

const outputNotRetainedMessage = "the run output was not retained: this response is an idempotent replay whose stored " +
	"payload has expired or was too large to store, so only the run metadata came back. " +
	"Re-run the request without the idempotency key (or with a fresh one) to fetch the data again."

// Output is the discriminated found-data envelope. When Found is true, Data carries the
// payload. When Found is false, Data is the zero value and Reason says why (when present).
type Output[T any] struct {
	Found  bool           `json:"found"`
	Data   T              `json:"data"`
	Reason NotFoundReason `json:"reason,omitempty"`
}

// RunResult is the normalized run envelope returned by /v1/run/{slug}. Output is nil when
// the gateway returns a metadata-only idempotent replay whose stored payload has expired,
// or when JSON output was explicitly null.
type RunResult[T any] struct {
	Output   *Output[T] `json:"output"`
	Provider string     `json:"provider"`
	CostUSD  float64    `json:"costUsd"`
	Items    int64      `json:"items"`
	Replayed bool       `json:"replayed"`
	ResultID string     `json:"resultId,omitempty"`
	JQError  string     `json:"jqError,omitempty"`
	Hint     string     `json:"hint,omitempty"`
}

// Unwrap returns the typed data payload when found, or an error when the result is empty
// or a metadata-only replay. A found: false result returns *ResultNotFoundError (which
// unwraps to *NotFoundError); a nil Output returns *AnyAPIError with status 200.
func (r *RunResult[T]) Unwrap() (T, error) {
	var zero T
	if r == nil || r.Output == nil {
		return zero, &AnyAPIError{Message: outputNotRetainedMessage, Status: 200}
	}
	if r.Output.Found {
		return r.Output.Data, nil
	}
	return zero, newResultNotFound()
}

// RequestStatus is the lifecycle state of durable work.
type RequestStatus string

const (
	RequestStatusQueued    RequestStatus = "queued"
	RequestStatusRunning   RequestStatus = "running"
	RequestStatusSucceeded RequestStatus = "succeeded"
	RequestStatusFailed    RequestStatus = "failed"
	RequestStatusExpired   RequestStatus = "expired"
)

// RequestError is the stable error code stored on a failed request snapshot.
type RequestError struct {
	Code string `json:"code"`
}

// RequestSnapshot is the durable request state returned by 202 responses and
// GET /v1/requests/{id}.
type RequestSnapshot[T any] struct {
	RequestID         string        `json:"requestId"`
	SKU               string        `json:"sku"`
	Status            RequestStatus `json:"status"`
	CreatedAt         string        `json:"createdAt"`
	CompletedAt       *string       `json:"completedAt,omitempty"`
	ExpiresAt         *string       `json:"expiresAt,omitempty"`
	RetryAfterSeconds *int64        `json:"retryAfterSeconds,omitempty"`
	Result            *RunResult[T] `json:"result,omitempty"`
	Error             *RequestError `json:"error,omitempty"`
	ResultExpired     bool          `json:"resultExpired,omitempty"`
}

// StartResult is the result of Start: either Snapshot (HTTP 202, work continues) or Result
// (HTTP 200, immediately completed or replayed).
type StartResult[T any] struct {
	Snapshot *RequestSnapshot[T]
	Result   *RunResult[T]
}

// IsSnapshot reports whether Start returned an asynchronous snapshot.
func (s *StartResult[T]) IsSnapshot() bool {
	return s != nil && s.Snapshot != nil
}

// AccountProfile is the customer-safe account profile returned by Me.
type AccountProfile struct {
	ID                 string `json:"id"`
	Email              string `json:"email,omitempty"`
	Status             string `json:"status"`
	CreatedAt          string `json:"createdAt"`
	OnboardingComplete bool   `json:"onboardingComplete"`
}

// Balance is the current wallet balance in USD.
type Balance struct {
	USD float64 `json:"usd"`
}

// RateOffer is the per-unit USD price at each value of one input field.
type RateOffer struct {
	Field            string             `json:"field"`
	PerUnitUSD       map[string]float64 `json:"perUnitUsd"`
	BilledUnit       string             `json:"billedUnit"`
	BilledPerUnit    int64              `json:"billedPerUnit"`
	AddedBilledUnits int64              `json:"addedBilledUnits"`
}

// FilePrice is an alternative per-file charge.
type FilePrice struct {
	BaseUSD  float64 `json:"baseUsd"`
	PerGBUSD float64 `json:"perGbUsd"`
}

// PricingOffer is a discovery pricing offer. Model is "flat" or "linear"; Unit is
// "request" for flat offers. BaseUSD and PerUnitUSD apply to linear offers.
type PricingOffer struct {
	Model       string     `json:"model"`
	Unit        string     `json:"unit"`
	BaseUSD     float64    `json:"baseUsd,omitempty"`
	PerUnitUSD  float64    `json:"perUnitUsd,omitempty"`
	MaxUSD      float64    `json:"maxUsd"`
	MaxPer1KUSD float64    `json:"maxPer1kUsd"`
	Rates       *RateOffer `json:"rates,omitempty"`
	FilePrice   *FilePrice `json:"filePrice,omitempty"`
}

// DiscoveryPricing is the pricing summary on a catalog entry.
type DiscoveryPricing struct {
	From                PricingOffer `json:"from"`
	FailoverMaxUSD      float64      `json:"failoverMaxUsd"`
	FailoverMaxPer1KUSD float64      `json:"failoverMaxPer1kUsd"`
}

// DiscoveryExecution describes whether an API runs synchronously or durably.
type DiscoveryExecution struct {
	Mode string `json:"mode"`
}

// DiscoverySource identifies a serving lane's public source.
type DiscoverySource struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	ArtworkKey string `json:"artworkKey"`
}

// LaneHealth is a lane's trailing-window health sample.
type LaneHealth struct {
	Window         string  `json:"window"`
	UptimePct      float64 `json:"uptimePct"`
	LatencyP50Ms   int64   `json:"latencyP50Ms"`
	UptimeSample   int64   `json:"uptimeSample"`
	LatencySample  int64   `json:"latencySample"`
	Requests       int64   `json:"requests"`
	ServedRequests int64   `json:"servedRequests"`
}

// DiscoveryLane is one source lane for an API.
type DiscoveryLane struct {
	Pricing PricingOffer    `json:"pricing"`
	Source  DiscoverySource `json:"source"`
	Health  *LaneHealth     `json:"health,omitempty"`
}

// DiscoveryLatency is the detail-only successful end-to-end latency distribution.
type DiscoveryLatency struct {
	Window string `json:"window"`
	P50Ms  int64  `json:"p50Ms"`
	P95Ms  int64  `json:"p95Ms"`
	P99Ms  int64  `json:"p99Ms"`
	Sample int64  `json:"sample"`
	Basis  string `json:"basis"`
}

// CatalogEntry is one customer-safe API returned by Catalog, Describe, or Search
// (Describe adds schema and latency details).
type CatalogEntry struct {
	ID                  string             `json:"id"`
	Slug                string             `json:"slug"`
	Name                string             `json:"name"`
	Category            string             `json:"category"`
	Description         string             `json:"description"`
	Method              string             `json:"method"`
	Path                string             `json:"path"`
	Execution           DiscoveryExecution `json:"execution"`
	Provider            string             `json:"provider"`
	Pricing             DiscoveryPricing   `json:"pricing"`
	Lanes               []DiscoveryLane    `json:"lanes"`
	Heavy               bool               `json:"heavy"`
	TryEligible         bool               `json:"tryEligible"`
	TryMaxItems         *int64             `json:"tryMaxItems,omitempty"`
	Failover            *bool              `json:"failover,omitempty"`
	ExcludesCallerDelay *bool              `json:"excludesCallerDelay,omitempty"`
	InputSchema         map[string]any     `json:"inputSchema,omitempty"`
	OutputSchema        map[string]any     `json:"outputSchema,omitempty"`
	Latency             *DiscoveryLatency  `json:"latency,omitempty"`
}

// SearchOptions are the ranked catalog search filters. At least one of Query, Category,
// and Platform must be non-empty. Limit is omitted on the wire when zero.
type SearchOptions struct {
	Query    string
	Category string
	Platform string
	Limit    int
}

// HighlightField describes a field matched by catalog search.
type HighlightField struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Why  string `json:"why,omitempty"`
}

// CatalogSearchResult is one ranked catalog search hit.
type CatalogSearchResult struct {
	Slug                string             `json:"slug"`
	PlatformID          string             `json:"platformId"`
	Name                string             `json:"name"`
	Description         string             `json:"description"`
	Category            string             `json:"category"`
	Method              string             `json:"method"`
	Path                string             `json:"path"`
	Execution           DiscoveryExecution `json:"execution"`
	Provider            string             `json:"provider"`
	Pricing             DiscoveryPricing   `json:"pricing"`
	TryMaxItems         *int64             `json:"tryMaxItems,omitempty"`
	Failover            bool               `json:"failover"`
	ExcludesCallerDelay *bool              `json:"excludesCallerDelay,omitempty"`
	Relevance           float64            `json:"relevance"`
	HighlightFields     []HighlightField   `json:"highlightFields,omitempty"`
}

// CatalogSearchResults is the ranked search envelope returned by Search.
type CatalogSearchResults struct {
	Results []CatalogSearchResult `json:"results"`
	Total   int64                 `json:"total"`
	Ranking string                `json:"ranking"`
}

// AgentSignupOptions configures AgentSignup.
type AgentSignupOptions struct {
	BaseURL      string
	HTTPClient   *http.Client
	SponsorEmail string
	Label        string
}

// AgentSignupResult is the one-time API key and per-key cap returned by AgentSignup.
type AgentSignupResult struct {
	Secret string  `json:"secret"`
	CapUSD float64 `json:"capUsd"`
}
