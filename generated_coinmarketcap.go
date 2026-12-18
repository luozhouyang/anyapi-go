// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// CoinmarketcapListingsInput is the request body for CoinMarketCap Listings (coinmarketcap.listings).
type CoinmarketcapListingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-25, default 25). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `active` or `createdUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a coin that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CoinmarketcapListingsData is the data payload for CoinMarketCap Listings (coinmarketcap.listings).
type CoinmarketcapListingsData struct {
	// Items: Cryptocurrency listing records: rank, name, symbol, price, market cap, trading volume, and 24h price change. Populated whenever the provider has data for the entity.
	Items []CoinmarketcapListingsItem `json:"items"`
}

// CoinmarketcapListingsItem is a generated object type.
type CoinmarketcapListingsItem struct {
	// Active: Whether CoinMarketCap still tracks the coin as active.
	Active *bool `json:"active,omitempty"`
	// Ath: All-time high price in USD.
	Ath *float64 `json:"ath,omitempty"`
	// Atl: All-time low price in USD.
	Atl *float64 `json:"atl,omitempty"`
	// CirculatingSupply: Circulating supply (coin count).
	CirculatingSupply *float64 `json:"circulatingSupply,omitempty"`
	// CreatedUtc: When CoinMarketCap first listed the coin. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Dominance: Share of total crypto market capitalization, in percent.
	Dominance *float64 `json:"dominance,omitempty"`
	// FullyDilutedMarketCap: Fully diluted market capitalization in USD (total supply at the current price).
	FullyDilutedMarketCap *float64 `json:"fullyDilutedMarketCap,omitempty"`
	// High24h: 24h high price in USD.
	High24h *float64 `json:"high24h,omitempty"`
	// ID: CoinMarketCap identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// LastUpdated: Populated whenever the provider has data for the entity.
	LastUpdated *string `json:"lastUpdated,omitempty"`
	// Low24h: 24h low price in USD.
	Low24h *float64 `json:"low24h,omitempty"`
	// MarketCap: Market capitalization in USD.
	MarketCap *float64 `json:"marketCap,omitempty"`
	// MarketPairCount: Number of exchange market pairs trading this coin.
	MarketPairCount *int64 `json:"marketPairCount,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PercentChange1h: Price change over the last hour, in percent.
	PercentChange1h *float64 `json:"percentChange1h,omitempty"`
	// PercentChange1y: Price change over the last year, in percent.
	PercentChange1y *float64 `json:"percentChange1y,omitempty"`
	// PercentChange24h: Price change over the last 24 hours, in percent.
	PercentChange24h *float64 `json:"percentChange24h,omitempty"`
	// PercentChange30d: Price change over the last 30 days, in percent.
	PercentChange30d *float64 `json:"percentChange30d,omitempty"`
	// PercentChange60d: Price change over the last 60 days, in percent.
	PercentChange60d *float64 `json:"percentChange60d,omitempty"`
	// PercentChange7d: Price change over the last 7 days, in percent.
	PercentChange7d *float64 `json:"percentChange7d,omitempty"`
	// PercentChange90d: Price change over the last 90 days, in percent.
	PercentChange90d *float64 `json:"percentChange90d,omitempty"`
	// PercentChangeYtd: Price change year to date, in percent.
	PercentChangeYtd *float64 `json:"percentChangeYtd,omitempty"`
	// Price: Latest price in USD.
	Price *float64 `json:"price,omitempty"`
	// SelfReportedCirculatingSupply: Circulating supply as reported by the project itself (coin count).
	SelfReportedCirculatingSupply *float64 `json:"selfReportedCirculatingSupply,omitempty"`
	// Slug: Populated whenever the provider has data for the entity.
	Slug *string `json:"slug,omitempty"`
	// Symbol: Populated whenever the provider has data for the entity.
	Symbol string `json:"symbol"`
	// TotalSupply: Total supply (coin count).
	TotalSupply *float64 `json:"totalSupply,omitempty"`
	// Turnover: 24h trading volume divided by market capitalization.
	Turnover *float64 `json:"turnover,omitempty"`
	// Volume24h: 24h trading volume in USD.
	Volume24h *float64 `json:"volume24h,omitempty"`
	// Volume30d: 30-day trading volume in USD.
	Volume30d *float64 `json:"volume30d,omitempty"`
	// Volume7d: 7-day trading volume in USD.
	Volume7d *float64 `json:"volume7d,omitempty"`
}

// CoinmarketcapNamespace exposes typed methods for the coinmarketcap platform.
type CoinmarketcapNamespace struct {
	client *Client
}

// Listings calls CoinMarketCap Listings (slug "coinmarketcap.listings").
//
// Get the current top cryptocurrencies from CoinMarketCap (rank, price, market cap, volume, and 24h change) as normalized JSON.
func (n *CoinmarketcapNamespace) Listings(ctx context.Context, input CoinmarketcapListingsInput, opts ...RequestOption) (*RunResult[CoinmarketcapListingsData], error) {
	return runTyped[CoinmarketcapListingsData](ctx, n.client, "coinmarketcap.listings", input, opts...)
}
