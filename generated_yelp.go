// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// YelpBusinessInput is the request body for Yelp Business (yelp.business).
type YelpBusinessInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Business: Yelp business URL or alias (e.g. https://www.yelp.com/biz/gary-danko-san-francisco or gary-danko-san-francisco).
	Business string `json:"business"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `closed`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a business that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YelpBusinessData is the data payload for Yelp Business (yelp.business).
//
// A Yelp business page: rating, review count, price level, categories, address, phone, website and opening hours.
type YelpBusinessData struct {
	// Address: Full address as the source formats it (one source separates lines with newlines), or null when not given.
	Address *string `json:"address,omitempty"`
	// Alias: Yelp business alias, as in yelp.com/biz/<alias>. Populated whenever the provider has data for the entity.
	Alias string `json:"alias"`
	// Categories: Yelp category titles, or null when not given.
	Categories []string `json:"categories,omitempty"`
	// Claimed: Whether the owner has claimed the page, or null when the source does not report it.
	Claimed *bool `json:"claimed,omitempty"`
	// Closed: Whether Yelp marks the business closed, or null when the source does not report it.
	Closed *bool `json:"closed,omitempty"`
	// Hours: Opening hours by weekday, or null when Yelp shows none.
	Hours []YelpBusinessHour `json:"hours,omitempty"`
	// ID: Yelp business id (encid). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Name: Business name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Phone number, or null when not given.
	Phone *string `json:"phone,omitempty"`
	// Price: Price level, from $ to $$$$, or null when Yelp shows none.
	Price *string `json:"price,omitempty"`
	// Rating: Average star rating out of 5, or null when it has none. One source rounds it to the half star; name rating in requireFields to get the unrounded value.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of Yelp reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// URL: Yelp business page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Business website, or null when not given.
	Website *string `json:"website,omitempty"`
}

// YelpBusinessHour is a generated object type.
//
// One weekday's opening hours.
type YelpBusinessHour struct {
	// Day: Three-letter weekday, for example Mon.
	Day string `json:"day"`
	// Hours: Hours that day as Yelp shows them, for example "5:00 PM - 10:00 PM" or "Closed".
	Hours string `json:"hours"`
}

// YelpReviewsInput is the request body for Yelp Reviews (yelp.reviews).
type YelpReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BusinessID: Yelp's 22-character business id, e.g. DXwSYgiXqIVNdO9dazel6w. The Yelp Search SKU returns it as id. A business alias from the URL (pequods-pizza-chicago-3) is not accepted.
	BusinessID string `json:"businessId"`
	// Cursor: Opaque cursor from a previous response's nextCursor; omit it for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Review order: relevance (Yelp's default), newest, oldest, highest (rating first) or lowest.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YelpReviewsData is the data payload for Yelp Reviews (yelp.reviews).
type YelpReviewsData struct {
	// Items: Reviews on this page, in the requested order. A page holds 10 to 49 reviews depending on the source that serves it. Populated whenever the provider has data for the entity.
	Items []YelpReviewsItem `json:"items"`
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more pages.
	NextCursor *string `json:"nextCursor,omitempty"`
	// TotalResults: Total reviews Yelp reports for the business in this view, or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// YelpReviewsItem is a generated object type.
type YelpReviewsItem struct {
	// Author: Reviewer display name, e.g. "Henry K.", or null when not shown. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// AuthorFriendCount: Number of Yelp friends the reviewer has, or null when not shown.
	AuthorFriendCount *int64 `json:"authorFriendCount,omitempty"`
	// AuthorID: Yelp user id of the reviewer, or null when not shown.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorLocation: Reviewer's home location, e.g. "Chicago, IL", or null when not shown.
	AuthorLocation *string `json:"authorLocation,omitempty"`
	// AuthorReviewCount: Number of reviews the reviewer has written, or null when not shown.
	AuthorReviewCount *int64 `json:"authorReviewCount,omitempty"`
	// AuthorURL: Reviewer's Yelp profile URL, or null when not shown.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Language: Review language code, e.g. "en", or null when not shown.
	Language *string `json:"language,omitempty"`
	// Rating: Star rating, 1-5. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// ReviewID: Yelp review id. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Text: Review text, or null when the review has none. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// URL: Link to the review on Yelp, or null when not shown.
	URL *string `json:"url,omitempty"`
}

// YelpSearchInput is the request body for Yelp Search (yelp.search).
type YelpSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1 to 20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Location: City and state defining the search area (e.g. San Francisco, CA).
	Location string `json:"location"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search term or category to look for (e.g. sushi).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `is_closed` or `price`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a place that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YelpSearchData is the data payload for Yelp Search (yelp.search).
type YelpSearchData struct {
	// Items: Business listing records: name, categories, rating, review count, address, and core business info. Populated whenever the provider has data for the entity.
	Items []YelpSearchItem `json:"items"`
}

// YelpSearchItem is a generated object type.
type YelpSearchItem struct {
	// Address1: Primary street address line.
	Address1 *string `json:"address1,omitempty"`
	// Address2: Secondary address line.
	Address2 *string `json:"address2,omitempty"`
	// Address3: Tertiary address line.
	Address3 *string `json:"address3,omitempty"`
	// Alias: URL slug for the business. Populated whenever the provider has data for the entity.
	Alias string `json:"alias"`
	// AvgRating: Rounded average star rating.
	AvgRating *float64 `json:"avg_rating,omitempty"`
	// Categories: Business category tags.
	Categories []map[string]any `json:"categories,omitempty"`
	// City: City name.
	City *string `json:"city,omitempty"`
	// Country: ISO country code.
	Country *string `json:"country,omitempty"`
	// DialablePhone: Dialable phone number.
	DialablePhone *string `json:"dialable_phone,omitempty"`
	// ID: Stable Yelp business identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsClosed: Whether the business is permanently closed.
	IsClosed *bool `json:"is_closed,omitempty"`
	// Latitude: Latitude of the business.
	Latitude *float64 `json:"latitude,omitempty"`
	// LocalizedPhone: Formatted local phone number.
	LocalizedPhone *string `json:"localized_phone,omitempty"`
	// LocalizedPrice: Localized price tier (e.g. $$).
	LocalizedPrice *string `json:"localized_price,omitempty"`
	// Longitude: Longitude of the business.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Business display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Neighborhoods: Neighborhood labels for the location.
	Neighborhoods []string `json:"neighborhoods,omitempty"`
	// Phone: Raw phone number.
	Phone *string `json:"phone,omitempty"`
	// PhotoCount: Total photo count.
	PhotoCount *int64 `json:"photo_count,omitempty"`
	// PhotoURL: Primary photo URL. Populated whenever the provider has data for the entity.
	PhotoURL *string `json:"photo_url,omitempty"`
	// Price: Numeric price tier.
	Price *int64 `json:"price,omitempty"`
	// ReviewCount: Number of reviews.
	ReviewCount *int64 `json:"review_count,omitempty"`
	// State: State or region code.
	State *string `json:"state,omitempty"`
	// UnroundedAvgRating: Unrounded average star rating.
	UnroundedAvgRating *float64 `json:"unrounded_avg_rating,omitempty"`
	// URL: Public Yelp business page URL.
	URL *string `json:"url,omitempty"`
	// Zip: Postal code.
	Zip *string `json:"zip,omitempty"`
}

// YelpNamespace exposes typed methods for the yelp platform.
type YelpNamespace struct {
	client *Client
}

// Business calls Yelp Business (slug "yelp.business").
//
// Fetch a Yelp business page by URL or alias: star rating, review count, price level, categories, address, phone, website and opening hours.
func (n *YelpNamespace) Business(ctx context.Context, input YelpBusinessInput, opts ...RequestOption) (*RunResult[YelpBusinessData], error) {
	return runTyped[YelpBusinessData](ctx, n.client, "yelp.business", input, opts...)
}

// Reviews calls Yelp Reviews (slug "yelp.reviews").
//
// Get a business's Yelp reviews by Yelp business id, a page at a time, with rating, text, date, language and reviewer name, location and review count in one normalized response.
func (n *YelpNamespace) Reviews(ctx context.Context, input YelpReviewsInput, opts ...RequestOption) (*RunResult[YelpReviewsData], error) {
	return runTyped[YelpReviewsData](ctx, n.client, "yelp.reviews", input, opts...)
}

// IterReviews iterates items across pages for Yelp Reviews (slug "yelp.reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get a business's Yelp reviews by Yelp business id, a page at a time, with rating, text, date, language and reviewer name, location and review count in one normalized response.
func (n *YelpNamespace) IterReviews(ctx context.Context, input YelpReviewsInput, opts ...RequestOption) *Paginator[YelpReviewsItem, YelpReviewsData] {
	return newPaginator[YelpReviewsItem, YelpReviewsData](n.client, "yelp.reviews", input, "items", "nextCursor", opts...)
}

// Search calls Yelp Search (slug "yelp.search").
//
// Search Yelp for businesses by keyword and location: up to 20 listings with ratings, categories, and core business info per request.
func (n *YelpNamespace) Search(ctx context.Context, input YelpSearchInput, opts ...RequestOption) (*RunResult[YelpSearchData], error) {
	return runTyped[YelpSearchData](ctx, n.client, "yelp.search", input, opts...)
}
