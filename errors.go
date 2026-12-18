package anyapi

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// AnyAPIError is the base error for all SDK failures. Status is the HTTP status code, or
// 0 for transport and client-side failures. RequestID is the gateway support request id
// when present. Code is the stable gateway error code when the JSON body includes one.
type AnyAPIError struct {
	Message   string
	Status    int
	RequestID string
	Code      string
}

func (e *AnyAPIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Status != 0 {
		return "anyapi request failed with status " + strconv.Itoa(e.Status)
	}
	return "anyapi request failed"
}

// BadRequestError is returned for HTTP 400 responses (input failed validation).
type BadRequestError struct{ AnyAPIError }

func (e *BadRequestError) Unwrap() error { return &e.AnyAPIError }

// AuthenticationError is returned for HTTP 401 responses (missing or invalid API key).
type AuthenticationError struct{ AnyAPIError }

func (e *AuthenticationError) Unwrap() error { return &e.AnyAPIError }

// InsufficientBalanceError is returned for HTTP 402 responses (balance or per-key cap exceeded).
type InsufficientBalanceError struct{ AnyAPIError }

func (e *InsufficientBalanceError) Unwrap() error { return &e.AnyAPIError }

// NotFoundError is returned for HTTP 404 responses (unknown slug or resource).
type NotFoundError struct{ AnyAPIError }

func (e *NotFoundError) Unwrap() error { return &e.AnyAPIError }

// ResultNotFoundError is returned by RunResult.Unwrap when a successful call carried
// found: false (the upstream had no matching result). It unwraps to *NotFoundError, so
// errors.As(err, &notFound) catches both HTTP 404s and empty results.
type ResultNotFoundError struct{ AnyAPIError }

func (e *ResultNotFoundError) Unwrap() error {
	return &NotFoundError{AnyAPIError: e.AnyAPIError}
}

// RateLimitedError is returned for HTTP 429 responses. RetryAfter is the parsed Retry-After
// delay when the response carried one and is zero otherwise. Code "rate_limited" on a run
// means the account reached its per-minute new-request limit for that API; nothing was run
// or charged.
type RateLimitedError struct {
	AnyAPIError
	RetryAfter time.Duration
}

func (e *RateLimitedError) Unwrap() error { return &e.AnyAPIError }

// UpstreamError is returned for HTTP 502 responses (an upstream backend failed).
type UpstreamError struct{ AnyAPIError }

func (e *UpstreamError) Unwrap() error { return &e.AnyAPIError }

// ConnectionError is returned when the network or transport fails, or the caller cancels
// the request before a response arrives.
type ConnectionError struct{ AnyAPIError }

func (e *ConnectionError) Unwrap() error { return &e.AnyAPIError }

// TimeoutError is returned when one request attempt exceeds its timeout. Timeouts are not
// retried.
type TimeoutError struct{ AnyAPIError }

func (e *TimeoutError) Unwrap() error { return &e.AnyAPIError }

// RequestPendingError is returned when the SDK deadline elapsed while durable work was
// still resumable. Use Requests.Get or Requests.Wait with DurableRequestID to continue.
type RequestPendingError struct {
	TimeoutError
	DurableRequestID string
}

func (e *RequestPendingError) Error() string {
	if e == nil {
		return ""
	}
	return "request is still running; resume with Requests.Get or Requests.Wait: " + e.DurableRequestID
}

func (e *RequestPendingError) Unwrap() error { return &e.TimeoutError }

func newRequestPending(requestID string) *RequestPendingError {
	return &RequestPendingError{
		TimeoutError: TimeoutError{AnyAPIError: AnyAPIError{
			Message:   "request is still running; resume with Requests.Get or Requests.Wait: " + requestID,
			Status:    0,
			RequestID: requestID,
		}},
		DurableRequestID: requestID,
	}
}

func newResultNotFound() *ResultNotFoundError {
	return &ResultNotFoundError{AnyAPIError: AnyAPIError{
		Message: "no matching result was found",
		Status:  404,
	}}
}

func requestIDFromHeader(headers http.Header) string {
	for _, name := range []string{"X-Anyapi-Request-Id", "X-Request-Id"} {
		if value := headers.Get(name); value != "" {
			return value
		}
	}
	return ""
}

func messageFromBody(body []byte, status int) (string, string) {
	fallback := "request failed with status " + strconv.Itoa(status)
	if len(body) == 0 {
		return fallback, ""
	}
	var parsed struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fallback, ""
	}
	message := parsed.Error
	if message == "" {
		message = fallback
	}
	return message, parsed.Code
}

// parseRetryAfter parses delta-seconds or an HTTP-date Retry-After header. The returned
// duration is clamped to be non-negative. ok is false when the header is absent or invalid.
func parseRetryAfter(headers http.Header) (time.Duration, bool) {
	raw := strings.TrimSpace(headers.Get("Retry-After"))
	if raw == "" {
		return 0, false
	}
	if seconds, err := strconv.ParseFloat(raw, 64); err == nil {
		if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
			return 0, false
		}
		if seconds < 0 {
			seconds = 0
		}
		return time.Duration(seconds * float64(time.Second)), true
	}
	when, err := http.ParseTime(raw)
	if err != nil {
		return 0, false
	}
	delay := time.Until(when)
	if delay < 0 {
		delay = 0
	}
	return delay, true
}

func errorFromStatus(status int, message, requestID, code string, retryAfter time.Duration, hasRetryAfter bool) error {
	base := AnyAPIError{Message: message, Status: status, RequestID: requestID, Code: code}
	switch status {
	case 400:
		return &BadRequestError{AnyAPIError: base}
	case 401:
		return &AuthenticationError{AnyAPIError: base}
	case 402:
		return &InsufficientBalanceError{AnyAPIError: base}
	case 404:
		return &NotFoundError{AnyAPIError: base}
	case 429:
		err := &RateLimitedError{AnyAPIError: base}
		if hasRetryAfter {
			err.RetryAfter = retryAfter
		}
		return err
	case 502:
		return &UpstreamError{AnyAPIError: base}
	default:
		return &AnyAPIError{Message: message, Status: status, RequestID: requestID, Code: code}
	}
}
