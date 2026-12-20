# anyapi-go

Go SDK for [AnyAPI](https://getanyapi.com): any API, one wallet, USD, no subscriptions. Reach hundreds of scraping and data APIs through one interface and one key, and pay per request in real US dollars.

- Zero third-party runtime dependencies (Go standard library only)
- Typed inputs and outputs for **622 SKUs across 107 platform namespaces**
- Context-aware requests, typed errors, retries, idempotency keys, timeouts, and response shaping
- Cursor pagination with item and whole-page iterators
- Catalog, ranked search, API description, account, and agent signup helpers
- Generated code is committed; the upstream `openapi.json` and `catalog.json` are not part of this module

## Documentation

Full documentation: **<https://luozhouyang.com/anyapi-go>**

The docs source lives in the unified [`luozhouyang.com`](https://github.com/luozhouyang/luozhouyang.com/tree/main/src/content/docs/anyapi-go) documentation site, built with [Cloudflare Nimbus](https://nimbus-docs.com).

```bash
go get github.com/luozhouyang/anyapi-go@v1.0.0
```

Requires Go 1.22 or newer.

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/luozhouyang/anyapi-go"
)

func main() {
	// Reads ANYAPI_API_KEY from the environment when WithAPIKey is omitted.
	client, err := anyapi.NewClient(anyapi.WithAPIKey(os.Getenv("ANYAPI_API_KEY")))
	if err != nil {
		panic(err)
	}

	result, err := client.Ahrefs.Backlinks(context.Background(), anyapi.AhrefsBacklinksInput{
		URL: "ahrefs.com",
	})
	if err != nil {
		panic(err)
	}

	data, err := result.Unwrap()
	if err != nil {
		// result.Unwrap returns *anyapi.ResultNotFoundError when output.found is false.
		panic(err)
	}
	for _, item := range data.Items {
		fmt.Println(item.URLFrom, item.DomainRating)
	}
	fmt.Println("charged", result.CostUSD, "USD")
}
```

Every SKU has a typed method under its platform namespace, such as `client.Amazon.Reviews`, `client.Google.Search`, or `client.Reddit.Search`. Call any SKU generically by slug with raw JSON output via `client.Run`:

```go
result, err := client.Run(ctx, "ahrefs.backlinks", map[string]any{"url": "ahrefs.com"})
rawData, err := result.Unwrap() // json.RawMessage
```

## Results: found, empty, and errors

Most calls return `*anyapi.RunResult[T]`. A successful call always has an HTTP 200 result, even when the upstream had no matching entity. Use `Unwrap` to get the typed `data` payload or an error:

```go
data, err := result.Unwrap()
var notFound *anyapi.ResultNotFoundError
if errors.As(err, &notFound) {
	// output.found was false; this is not an HTTP error.
}
```

`ResultNotFoundError` unwraps to `*anyapi.NotFoundError`, so `errors.As(err, &notFoundHTTP)` catches both HTTP 404 and empty results. If a metadata-only idempotent replay outlived its stored payload (`output: null`), `Output` is nil and `Unwrap` returns `*anyapi.AnyAPIError` with status 200 rather than returning a zero value.

Errors map to typed values, all of which unwrap to `*anyapi.AnyAPIError` with `Status`, `RequestID`, and `Code`:

| Type | HTTP | Meaning |
| --- | --- | --- |
| `*BadRequestError` | 400 | Input failed validation |
| `*AuthenticationError` | 401 | Missing or invalid API key |
| `*InsufficientBalanceError` | 402 | Wallet balance or per-key cap exceeded |
| `*NotFoundError` | 404 | Unknown slug or resource |
| `*ResultNotFoundError` | - | `Unwrap` on an empty found-data result |
| `*RateLimitedError` | 429 | Too many requests; see `RetryAfter` |
| `*UpstreamError` | 502 | Upstream backend failed |
| `*ConnectionError` | 0 | Network/transport failure or caller cancellation |
| `*TimeoutError` | 0 | Request exceeded its timeout (never retried) |
| `*RequestPendingError` | 0 | Durable work is still running; resume via `Requests` |

## Options

Construct a client with functional options:

```go
client, err := anyapi.NewClient(
	anyapi.WithAPIKey(key),
	anyapi.WithBaseURL(anyapi.DefaultBaseURL), // default
	anyapi.WithHTTPClient(httpClient),         // default &http.Client{}
	anyapi.WithTimeout(5*time.Minute),         // default DefaultTimeout
	anyapi.WithMaxRetries(2),                  // default 2
	anyapi.WithMaxInProgressWait(60*time.Second),
	anyapi.WithIdempotency(anyapi.IdempotencyAuto), // or IdempotencyOff
)
```

Pass per-call options to any generated method or `Run`:

```go
result, err := client.Google.Search(ctx, input,
	anyapi.WithFields("title", "link"), // response shaping; does not change cost
	anyapi.WithMaxItems(5),
	anyapi.WithSummary(true),
	anyapi.WithRequestTimeout(90*time.Second),
	anyapi.WithRequestMaxRetries(1),
	anyapi.WithRequestMaxInProgressWait(30*time.Second),
	anyapi.WithIdempotencyKey("my-request-key"),
)
```

- **Idempotency**: By default, every billed POST gets a generated visible-ASCII key (and retries reuse that exact key). Validation rejects keys outside 1-255 bytes of `0x21-0x7e`.
- **Retries**: 429 retries honor `Retry-After` when the delay is 8 seconds or less; longer delays are returned immediately as `*RateLimitedError` with `RetryAfter`. A `409` with `code: "idempotency_in_progress"` waits within the whole-call `MaxInProgressWait` budget; other 409s are terminal.
- **Billed POST network failures**: Only failures proven to occur before the request was sent (DNS or dial/proxy-connect) are retried automatically. Ambiguous transport failures are never retried for billed POSTs.
- **Timeouts**: Each attempt has its own timeout. Timeouts are never retried.

## Pagination

Paginated SKUs expose an `Iter<Action>` method returning `*anyapi.Paginator[Item, Data]`:

```go
iter := client.Appstore.IterReviews(ctx, anyapi.AppstoreReviewsInput{AppID: "310633997"})
for {
	item, ok, err := iter.Next(ctx)
	if err != nil {
		return err
	}
	if !ok {
		break
	}
	fmt.Println(item)
}

// Or collect everything (WithMaxItems caps the total across pages):
items, err := client.Appstore.IterReviews(ctx, input, anyapi.WithMaxItems(100)).All(ctx)

// Walk whole pages instead; each page carries its own CostUSD:
pages := client.Appstore.IterReviews(ctx, input).Pages()
for {
	page, ok, err := pages.Next(ctx)
	if err != nil {
		return err
	}
	if !ok {
		break
	}
	fmt.Println(page.CostUSD, len(page.Output.Data.Items))
}
```

`WithMaxItems` on an iterator caps the total items yielded client-side and is not sent as the wire `max_items` query parameter. Explicit idempotency keys are derived per page (`key-p1`, `key-p2`, ...). A paginator is intentionally not safe for concurrent use; call `Pages()` for a fresh independent page walk.

## Discovery and account

```go
apis, err := client.Catalog(ctx, anyapi.WithCategory("search"))
matches, err := client.Search(ctx, anyapi.SearchOptions{
	Query:    "web search",
	Platform: "google",
	Limit:    10,
})
api, err := client.Describe(ctx, matches.Results[0].Slug)
fmt.Println(api.Pricing.From.MaxUSD, api.InputSchema, api.Latency)

balance, err := client.Balance(ctx)
profile, err := client.Me(ctx)
```

Discovery responses are safety-scanned and projected by the SDK: fields containing `credit` in their key and non-`AnyAPI` providers are rejected as malformed, and known fields are type-checked.

Durable helpers:

```go
started, err := client.Start(ctx, "some.slug", input)
if started.IsSnapshot() {
	// Persist started.Snapshot.RequestID and resume later:
	snapshot, err := client.Requests.Get(ctx, started.Snapshot.RequestID)
	result, err := client.Requests.Wait(ctx, started.Snapshot.RequestID)
	_, _, _ = snapshot, result, err
} else {
	result := started.Result
	_ = result
}
```

`Run` automatically follows a 202 durable snapshot until it reaches a terminal result, or returns `*anyapi.RequestPendingError` (which carries `DurableRequestID`) when the call deadline elapses.

Agent self-signup starts a trial key without an existing account and sends no auth header:

```go
signup, err := anyapi.AgentSignup(ctx, anyapi.AgentSignupOptions{
	Label: "my-agent",
})
client, err := anyapi.NewClient(anyapi.WithAPIKey(signup.Secret))
```

## Generated code and regeneration

Generated files (`generated_*.go`) are produced from the upstream `getanyapi-com/sdks` `openapi.json` and `catalog.json` snapshots. The raw JSON snapshots are intentionally not committed and are not shipped in the Go module; the code generator lives in its own nested Go module under [`generator/`](generator/README.md), which is excluded from the published root module. To regenerate:

```bash
cd generator
go run . -out ..                       # fetches openapi.json + catalog.json from upstream main
go run . -source /path/to/sdks -out .. # or use local snapshots
go run . -source /path/to/sdks -out .. -check
```

The generated code is committed and covered by CI tests. See [generator/README.md](generator/README.md) for details.

## License

MIT