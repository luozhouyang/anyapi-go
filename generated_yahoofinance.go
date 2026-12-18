// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// YahooFinanceQuoteInput is the request body for Yahoo Finance Quote (yahoo_finance.quote).
type YahooFinanceQuoteInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `dayHigh` or `dayLow`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a quote that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Ticker: The ticker symbol to look up.
	Ticker string `json:"ticker"`
}

// YahooFinanceQuoteData is the data payload for Yahoo Finance Quote (yahoo_finance.quote).
type YahooFinanceQuoteData struct {
	// Items: Quote records for the ticker: current price, day range, volume, and market cap. Populated whenever the provider has data for the entity.
	Items []YahooFinanceQuoteItem `json:"items"`
}

// YahooFinanceQuoteItem is a generated object type.
type YahooFinanceQuoteItem struct {
	// AsOfUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AsOfUtc *float64 `json:"asOfUtc,omitempty"`
	// AssetType: Instrument type Yahoo classifies the symbol as (e.g. EQUITY, ETF).
	AssetType *string `json:"assetType,omitempty"`
	// Change: Absolute price change from the previous close.
	Change *float64 `json:"change,omitempty"`
	// ChangePercent: Percent price change from the previous close (e.g. 3.14 means +3.14%).
	ChangePercent *float64 `json:"changePercent,omitempty"`
	// DayHigh: Highest trade price during the current session.
	DayHigh *float64 `json:"dayHigh,omitempty"`
	// DayLow: Lowest trade price during the current session.
	DayLow *float64 `json:"dayLow,omitempty"`
	// Industry: Industry the issuer belongs to.
	Industry *string `json:"industry,omitempty"`
	// MarketCap: Total market capitalization in the security's native currency.
	MarketCap *int64 `json:"marketCap,omitempty"`
	// Name: The security's display name, e.g. "Apple Inc.". Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// PreviousClose: The previous session's closing price.
	PreviousClose *float64 `json:"previousClose,omitempty"`
	// Price: The latest trade price in the security's native currency. Populated whenever the provider has data for the entity.
	Price float64 `json:"price"`
	// Sector: Sector the issuer belongs to.
	Sector *string `json:"sector,omitempty"`
	// Symbol: The resolved ticker symbol for the quote, e.g. "AAPL". Populated whenever the provider has data for the entity.
	Symbol *string `json:"symbol,omitempty"`
	// Volume: Number of shares traded during the current session.
	Volume *int64 `json:"volume,omitempty"`
}

// YahooFinanceNamespace exposes typed methods for the yahooFinance platform.
type YahooFinanceNamespace struct {
	client *Client
}

// Quote calls Yahoo Finance Quote (slug "yahoo_finance.quote").
//
// Look up a stock or ETF by ticker symbol and get its Yahoo Finance quote (price, market cap, volume, and key stats) as normalized JSON.
func (n *YahooFinanceNamespace) Quote(ctx context.Context, input YahooFinanceQuoteInput, opts ...RequestOption) (*RunResult[YahooFinanceQuoteData], error) {
	return runTyped[YahooFinanceQuoteData](ctx, n.client, "yahoo_finance.quote", input, opts...)
}
