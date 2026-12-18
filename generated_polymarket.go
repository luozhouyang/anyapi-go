// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PolymarketMarketsInput is the request body for Polymarket Markets (polymarket.markets).
type PolymarketMarketsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (10-25, default 25). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search term for markets (e.g. election, bitcoin, super bowl).
	Query string `json:"query"`
	// SortBy: How discovered markets are ordered before results are returned (e.g. volume_24hr for recent momentum).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Status: Return "active" markets for current prices and volume, or "resolved" markets for historical outcomes.
	Status *string `json:"status,omitempty"`
}

// PolymarketMarketsData is the data payload for Polymarket Markets (polymarket.markets).
type PolymarketMarketsData struct {
	// Items: Prediction-market records: market question, outcomes with current prices, volume, liquidity, and end date. Populated whenever the provider has data for the entity.
	Items []PolymarketMarketsItem `json:"items"`
}

// PolymarketMarketsItem is a generated object type.
type PolymarketMarketsItem struct {
	// BestAsk: Best ask currently on the order book (0 to 1).
	BestAsk *float64 `json:"bestAsk,omitempty"`
	// BestBid: Best bid currently on the order book (0 to 1).
	BestBid *float64 `json:"bestBid,omitempty"`
	// CommentCount: Number of comments on the event.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// ConditionID: On-chain condition identifier for the market.
	ConditionID *string `json:"conditionId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the market was created.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Resolution rules for the market.
	Description *string `json:"description,omitempty"`
	// EndsUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the market resolves/ends.
	EndsUtc *float64 `json:"endsUtc,omitempty"`
	// EventID: Identifier of the parent event grouping this market.
	EventID *string `json:"eventId,omitempty"`
	// EventTitle: Title of the parent event grouping this market.
	EventTitle *string `json:"eventTitle,omitempty"`
	// ID: Polymarket market identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Event image URL.
	Image *string `json:"image,omitempty"`
	// LastTradePrice: Price of the most recent trade (0 to 1).
	LastTradePrice *float64 `json:"lastTradePrice,omitempty"`
	// LiquidityUSD: Available liquidity in USD.
	LiquidityUSD *float64 `json:"liquidityUsd,omitempty"`
	// OpenInterestUSD: Open interest in USD.
	OpenInterestUSD *float64 `json:"openInterestUsd,omitempty"`
	// Outcomes: Market outcomes with their current implied prices.
	Outcomes []PolymarketMarketsItemOutcome `json:"outcomes,omitempty"`
	// Slug: URL slug of the market.
	Slug *string `json:"slug,omitempty"`
	// Spread: Difference between the best ask and the best bid.
	Spread *float64 `json:"spread,omitempty"`
	// StartsUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When trading opened.
	StartsUtc *float64 `json:"startsUtc,omitempty"`
	// Status: Market status, e.g. active or closed.
	Status *string `json:"status,omitempty"`
	// Tags: Polymarket topic tags for the event.
	Tags []PolymarketMarketsItemTag `json:"tags,omitempty"`
	// Title: The market question. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the market was last updated.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Polymarket URL for the market event. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Volume1mUSD: Traded volume in USD over the past month.
	Volume1mUSD *float64 `json:"volume1mUsd,omitempty"`
	// Volume1wUSD: Traded volume in USD over the past week.
	Volume1wUSD *float64 `json:"volume1wUsd,omitempty"`
	// Volume24hUSD: Traded volume in USD over the past 24 hours.
	Volume24hUSD *float64 `json:"volume24hUsd,omitempty"`
	// VolumeUSD: Total traded volume in USD.
	VolumeUSD *float64 `json:"volumeUsd,omitempty"`
}

// PolymarketMarketsItemOutcome is a generated object type.
type PolymarketMarketsItemOutcome struct {
	// Name: Outcome label, e.g. Yes or No.
	Name *string `json:"name,omitempty"`
	// Price: Current implied probability price for the outcome (0 to 1).
	Price *float64 `json:"price,omitempty"`
}

// PolymarketMarketsItemTag is a generated object type.
type PolymarketMarketsItemTag struct {
	// Name: Tag label, e.g. Politics.
	Name *string `json:"name,omitempty"`
	// Slug: Tag slug.
	Slug *string `json:"slug,omitempty"`
}

// PolymarketNamespace exposes typed methods for the polymarket platform.
type PolymarketNamespace struct {
	client *Client
}

// Markets calls Polymarket Markets (slug "polymarket.markets").
//
// Discover Polymarket prediction markets (question, outcome prices, volume, liquidity, and end dates) by keyword or sorted by activity, as normalized JSON.
func (n *PolymarketNamespace) Markets(ctx context.Context, input PolymarketMarketsInput, opts ...RequestOption) (*RunResult[PolymarketMarketsData], error) {
	return runTyped[PolymarketMarketsData](ctx, n.client, "polymarket.markets", input, opts...)
}
