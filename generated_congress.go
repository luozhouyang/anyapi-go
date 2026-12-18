// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// CongressTradesInput is the request body for Congress Stock Trades (congress.trades).
type CongressTradesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// EndDate: Latest transaction date to include, inclusive, in YYYY-MM-DD format (e.g. 2026-06-01).
	EndDate *string `json:"endDate,omitempty"`
	// FirstName: Filter by the congressional member's first name, case-insensitive partial match (e.g. Nancy).
	FirstName *string `json:"firstName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Filter by the congressional member's last name, case-insensitive partial match (e.g. Pelosi).
	LastName *string `json:"lastName,omitempty"`
	// Limit: Maximum number of results to return (1-25, default 25). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Earliest transaction date to include, inclusive, in YYYY-MM-DD format (e.g. 2026-01-01).
	StartDate *string `json:"startDate,omitempty"`
	// Ticker: Filter to transactions involving this stock ticker symbol (e.g. NVDA).
	Ticker *string `json:"ticker,omitempty"`
}

// CongressTradesData is the data payload for Congress Stock Trades (congress.trades).
type CongressTradesData struct {
	// Items: Disclosure records: member name and chamber, stock ticker, transaction type, amount range, and transaction/report dates. Populated whenever the provider has data for the entity.
	Items []CongressTradesItem `json:"items"`
}

// CongressTradesItem is a generated object type.
type CongressTradesItem struct {
	// AmountRange: Disclosed dollar amount range for the transaction.
	AmountRange *string `json:"amountRange,omitempty"`
	// AssetName: Full name of the traded asset. Populated whenever the provider has data for the entity.
	AssetName *string `json:"assetName,omitempty"`
	// AssetType: House disclosure asset class code, e.g. ST for stock or OP for option.
	AssetType *string `json:"assetType,omitempty"`
	// Chamber: Congressional chamber, e.g. House or Senate.
	Chamber *string `json:"chamber,omitempty"`
	// FirstName: Member's first name. Populated whenever the provider has data for the entity.
	FirstName *string `json:"firstName,omitempty"`
	// ID: Stable disclosure record identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// LastName: Member's last name. Populated whenever the provider has data for the entity.
	LastName *string `json:"lastName,omitempty"`
	// Owner: Trade owner code, e.g. SP (spouse), JT (joint), DC (dependent child).
	Owner *string `json:"owner,omitempty"`
	// ReportedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Date the transaction was reported/disclosed.
	ReportedUtc *float64 `json:"reportedUtc,omitempty"`
	// StateDistrict: Member's state and district, e.g. PA11.
	StateDistrict *string `json:"stateDistrict,omitempty"`
	// Symbol: Stock ticker symbol of the traded asset. Populated whenever the provider has data for the entity.
	Symbol string `json:"symbol"`
	// TradedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Date the transaction occurred.
	TradedUtc *float64 `json:"tradedUtc,omitempty"`
	// TransactionType: Transaction type code, e.g. P (purchase), S (sale).
	TransactionType *string `json:"transactionType,omitempty"`
	// Year: Calendar year of the disclosure filing.
	Year *int64 `json:"year,omitempty"`
}

// CongressNamespace exposes typed methods for the congress platform.
type CongressNamespace struct {
	client *Client
}

// Trades calls Congress Stock Trades (slug "congress.trades").
//
// Get US Congress members' financial disclosures and stock trades (member, ticker, transaction type, amount range, and dates), filterable by member, ticker, or date range. Results come newest filing first (by reportedUtc, not tradedUtc), so a recent filing can list trades made years earlier.
func (n *CongressNamespace) Trades(ctx context.Context, input CongressTradesInput, opts ...RequestOption) (*RunResult[CongressTradesData], error) {
	return runTyped[CongressTradesData](ctx, n.client, "congress.trades", input, opts...)
}
