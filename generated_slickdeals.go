// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SlickdealsDealInput is the request body for Slickdeals Deal (slickdeals.deal).
type SlickdealsDealInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Slickdeals deal page URL, e.g. https://slickdeals.net/f/20177112-lg-55-c6-series-oled-evo-ai-4k-smart-webos-tv-2026-best-buy-amazon-999-99.
	URL string `json:"url"`
}

// SlickdealsDealData is the data payload for Slickdeals Deal (slickdeals.deal).
type SlickdealsDealData struct {
	// Items: Deal detail records (one per requested deal URL). Populated whenever the provider has data for the entity.
	Items []SlickdealsDealItem `json:"items"`
}

// SlickdealsDealItem is a generated object type.
type SlickdealsDealItem struct {
	// ASIN: Amazon ASIN of the product when the deal links to Amazon, or null otherwise.
	ASIN *string `json:"asin,omitempty"`
	// Author: Username of the member who posted the deal, or null when not shown.
	Author *string `json:"author,omitempty"`
	// Brand: Brand Slickdeals files the deal under, or null when none.
	Brand *string `json:"brand,omitempty"`
	// Category: Slickdeals category, e.g. "4K TVs", or null when none.
	Category *string `json:"category,omitempty"`
	// CommentsCount: Number of comments on the deal, or null when not reported.
	CommentsCount *int64 `json:"commentsCount,omitempty"`
	// CouponCode: Coupon code the deal needs, or null when it needs none.
	CouponCode *string `json:"couponCode,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the deal was posted; null when not reported. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is posted.
	Currency *string `json:"currency,omitempty"`
	// DealID: Slickdeals deal id. Populated whenever the provider has data for the entity.
	DealID string `json:"dealId"`
	// DealLink: Slickdeals' "Get Deal" link, which redirects to the store's offer, or null when the deal has none.
	DealLink *string `json:"dealLink,omitempty"`
	// Description: Deal description as posted, or null when it has none.
	Description *string `json:"description,omitempty"`
	// Image: Primary deal image URL.
	Image *string `json:"image,omitempty"`
	// Images: Deal image URLs.
	Images []string `json:"images,omitempty"`
	// IsExpired: True when the community marked the deal expired, or null when not reported.
	IsExpired *bool `json:"isExpired,omitempty"`
	// ListPrice: List price the deal compares against, or null when not posted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Price: Deal price in USD, or null when the deal has no numeric price.
	Price *float64 `json:"price,omitempty"`
	// PriceIsFrom: True when the price is a starting ("from") price, false when it is the price, or null when not reported.
	PriceIsFrom *bool `json:"priceIsFrom,omitempty"`
	// PriceType: How Slickdeals qualifies the price, e.g. "fixed" for a plain price, or null when the deal has no numeric price.
	PriceType *string `json:"priceType,omitempty"`
	// Score: Net community thumbs score, or null when not reported.
	Score *int64 `json:"score,omitempty"`
	// Store: Store selling the deal, e.g. "Best Buy", or null when not posted.
	Store *string `json:"store,omitempty"`
	// Title: Deal title as posted. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Slickdeals deal page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// ViewsCount: Number of views of the deal, or null when not reported.
	ViewsCount *int64 `json:"viewsCount,omitempty"`
}

// SlickdealsSearchInput is the request body for Slickdeals Search (slickdeals.search).
type SlickdealsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// HideExpired: Optional; true leaves out deals the community marked expired.
	HideExpired *bool `json:"hideExpired,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum deal price in USD; deals without a numeric price are left out.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinDiscount: Optional; keep only deals at least this many percent off the list price, e.g. 50.
	MinDiscount *int64 `json:"minDiscount,omitempty"`
	// MinPrice: Optional minimum deal price in USD; deals without a numeric price are left out.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based page of 40 deals; Slickdeals stops at page 25. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "airpods" or "laptop".
	Query string `json:"query"`
	// Sort: Result order; omit for Slickdeals' relevance order (e.g. new for the most recently posted deals first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SlickdealsSearchData is the data payload for Slickdeals Search (slickdeals.search).
type SlickdealsSearchData struct {
	// HasMore: True when another page of deals follows this one (request it with page + 1), or null when not reported.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Matching Slickdeals deal records for the requested page. Populated whenever the provider has data for the entity.
	Items []SlickdealsSearchItem `json:"items"`
	// TotalResults: Total number of matching deals Slickdeals reports (it stops counting at 1000), or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// SlickdealsSearchItem is a generated object type.
type SlickdealsSearchItem struct {
	// Author: Username of the member who posted the deal, or null when not shown.
	Author *string `json:"author,omitempty"`
	// CommentsCount: Number of comments on the deal, or null when not reported.
	CommentsCount *int64 `json:"commentsCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the deal was posted; null when not reported. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is posted.
	Currency *string `json:"currency,omitempty"`
	// DealID: Slickdeals deal id; use the deal URL with the Slickdeals Deal SKU. Populated whenever the provider has data for the entity.
	DealID string `json:"dealId"`
	// DiscountPercent: Percent off the list price, e.g. 21.9, or null when no list price is posted.
	DiscountPercent *float64 `json:"discountPercent,omitempty"`
	// Image: Deal thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// IsExpired: True when the community marked the deal expired, or null when not reported.
	IsExpired *bool `json:"isExpired,omitempty"`
	// ListPrice: List price the deal compares against, or null when not posted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Price: Deal price in USD, or null when the deal has no numeric price.
	Price *float64 `json:"price,omitempty"`
	// PriceIsFrom: True when the price is a starting ("from") price, false when it is the price, or null when not reported.
	PriceIsFrom *bool `json:"priceIsFrom,omitempty"`
	// PriceType: How Slickdeals qualifies the price, e.g. "fixed" for a plain price, or null when the deal has no numeric price.
	PriceType *string `json:"priceType,omitempty"`
	// Score: Net community thumbs score, or null when not reported.
	Score *int64 `json:"score,omitempty"`
	// Store: Store selling the deal, e.g. "Amazon", or null when not posted.
	Store *string `json:"store,omitempty"`
	// Title: Deal title as posted. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Slickdeals deal page URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// ViewsCount: Number of views of the deal, or null when not reported.
	ViewsCount *int64 `json:"viewsCount,omitempty"`
}

// SlickdealsNamespace exposes typed methods for the slickdeals platform.
type SlickdealsNamespace struct {
	client *Client
}

// Deal calls Slickdeals Deal (slug "slickdeals.deal").
//
// Fetch one Slickdeals deal by URL and get title, price, list price, store, coupon code, score, views, comments, and description in one normalized response.
func (n *SlickdealsNamespace) Deal(ctx context.Context, input SlickdealsDealInput, opts ...RequestOption) (*RunResult[SlickdealsDealData], error) {
	return runTyped[SlickdealsDealData](ctx, n.client, "slickdeals.deal", input, opts...)
}

// Search calls Slickdeals Search (slug "slickdeals.search").
//
// Search Slickdeals deals by keyword with optional sort, price, discount, and page filters and get title, price, list price, store, score, and comment count for each deal in one normalized response.
func (n *SlickdealsNamespace) Search(ctx context.Context, input SlickdealsSearchInput, opts ...RequestOption) (*RunResult[SlickdealsSearchData], error) {
	return runTyped[SlickdealsSearchData](ctx, n.client, "slickdeals.search", input, opts...)
}
