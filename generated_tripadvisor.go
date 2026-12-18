// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TripadvisorReviewsInput is the request body for Tripadvisor Reviews (tripadvisor.reviews).
type TripadvisorReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Languages: Only return reviews originally written in these ISO 639-1 languages (e.g. ["en", "es"]); omit for all languages. Reviews filtered this way are never translated; without the filter, see `language` in the result. Each page is filtered after it is fetched, so a page can hold fewer than `limit` reviews, or none, while nextCursor still leads to more.
	Languages []string `json:"languages,omitempty"`
	// Limit: Reviews per page (1-20, default 20). Sources that page return one page of up to `limit` reviews, newest first, with a nextCursor for the next page; sources that cannot page return up to `limit` reviews in one call with no nextCursor.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Ratings: Only return reviews whose bubble rating is in this set (e.g. ["5", "4"] for 4 and 5 star reviews); omit for all ratings.
	Ratings []string `json:"ratings,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. nextCursor is null on the last page. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Since: Only return reviews newer than this date, YYYY-MM-DD or a relative window like '3 months' (e.g. 2026-01-01).
	Since *string `json:"since,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Tripadvisor page URL of the hotel, restaurant, or attraction, carrying its -d<id>- place id (e.g. https://www.tripadvisor.com/Hotel_Review-g60763-d93450-Reviews-The_Plaza-New_York_City_New_York.html). Any other link, such as a city listing page or a site that is not Tripadvisor, is refused as invalid input, with no charge; find the place's page with tripadvisor.search.
	URL string `json:"url"`
}

// TripadvisorReviewsData is the data payload for Tripadvisor Reviews (tripadvisor.reviews).
type TripadvisorReviewsData struct {
	// Items: Review records for the place: rating, title, review text, publish date, trip type, and reviewer details. Populated whenever the provider has data for the entity.
	Items []TripadvisorReviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of reviews, or null when there are no more. Pass it back as cursor to continue. Absent on sources that cannot page.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TripadvisorReviewsItem is a generated object type.
type TripadvisorReviewsItem struct {
	// Author: Reviewer display name.
	Author *string `json:"author,omitempty"`
	// AuthorAvatarURL: Reviewer profile photo URL.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorID: Tripadvisor member identifier of the reviewer.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Tripadvisor profile URL of the reviewer.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorVerified: Whether Tripadvisor marks the reviewer as verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of helpful votes the review received.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// ID: Tripadvisor review identifier.
	ID *string `json:"id,omitempty"`
	// Language: ISO 639-1 code of the language the review was originally written in (e.g. en, es). On some requests `title` and `text` are Tripadvisor's English machine translation of a review written in another language; this code still names the original language. A request with `languages` always returns the original text.
	Language *string `json:"language,omitempty"`
	// OwnerResponseText: Reply the place owner posted to this review.
	OwnerResponseText *string `json:"ownerResponseText,omitempty"`
	// OwnerResponseUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the owner replied.
	OwnerResponseUtc *float64 `json:"ownerResponseUtc,omitempty"`
	// PlaceID: Tripadvisor location identifier of the reviewed place.
	PlaceID *string `json:"placeId,omitempty"`
	// PlaceName: Name of the reviewed place.
	PlaceName *string `json:"placeName,omitempty"`
	// Rating: Star rating (typically 1-5).
	Rating float64 `json:"rating"`
	// StayUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the reviewer stayed or visited.
	StayUtc *float64 `json:"stayUtc,omitempty"`
	// Text: Review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review title or headline. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// TripType: Trip type the reviewer selected (e.g. FAMILY, BUSINESS, COUPLES, NONE).
	TripType *string `json:"tripType,omitempty"`
	// URL: Canonical review URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// TripadvisorSearchInput is the request body for Tripadvisor Search (tripadvisor.search).
type TripadvisorSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Currency: ISO currency code for prices (e.g. USD, EUR).
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeAttractions: Include attractions and things to do in the results; set false to exclude them (e.g. false). Defaults to true.
	IncludeAttractions *bool `json:"includeAttractions,omitempty"`
	// IncludeHotels: Include hotels in the results; set false to exclude them (e.g. false). Defaults to true.
	IncludeHotels *bool `json:"includeHotels,omitempty"`
	// IncludeRestaurants: Include restaurants in the results; set false to exclude them (e.g. false). Defaults to true.
	IncludeRestaurants *bool `json:"includeRestaurants,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Destination or keyword to search for (e.g. Barcelona).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `phone` or `website`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a place that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TripadvisorSearchData is the data payload for Tripadvisor Search (tripadvisor.search).
type TripadvisorSearchData struct {
	// Items: Matching Tripadvisor place records (hotels, restaurants, attractions). Populated whenever the provider has data for the entity.
	Items []TripadvisorSearchItem `json:"items"`
}

// TripadvisorSearchItem is a generated object type.
type TripadvisorSearchItem struct {
	// Address: Full formatted street address.
	Address *string `json:"address,omitempty"`
	// Category: High-level category: hotel, restaurant, attraction, or geo for a destination such as a city.
	Category *string `json:"category,omitempty"`
	// City: City the place is in.
	City *string `json:"city,omitempty"`
	// Country: Country the place is in.
	Country *string `json:"country,omitempty"`
	// Email: Business contact email, when listed.
	Email *string `json:"email,omitempty"`
	// HotelClass: Star rating / hotel class, when applicable.
	HotelClass *string `json:"hotelClass,omitempty"`
	// ID: Tripadvisor location id (stable identifier for the place).
	ID *string `json:"id,omitempty"`
	// Image: Primary place photo URL.
	Image *string `json:"image,omitempty"`
	// Latitude: Latitude of the place in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the place in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// Phone: Business phone number, when listed.
	Phone *string `json:"phone,omitempty"`
	// PostalCode: Postal code of the place.
	PostalCode *string `json:"postalCode,omitempty"`
	// PriceLevel: Relative price level indicator (e.g. $$, $$$$).
	PriceLevel *string `json:"priceLevel,omitempty"`
	// PriceRange: Nightly or per-visit price range in the requested currency.
	PriceRange *string `json:"priceRange,omitempty"`
	// Ranking: Ranking string within its location (e.g. "#2 of 1,885 hotels in Paris").
	Ranking *string `json:"ranking,omitempty"`
	// Rating: Average traveler rating out of 5; null for a place Tripadvisor has not rated (such as a city). Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating"`
	// ReviewCount: Total number of traveler reviews; null when the source does not report it.
	ReviewCount *float64 `json:"reviewCount,omitempty"`
	// Title: Place name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Type: Tripadvisor place type: HOTEL, RESTAURANT, ATTRACTION, or GEO for a destination such as a city.
	Type *string `json:"type,omitempty"`
	// URL: Canonical Tripadvisor listing page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The place's own website URL, when listed.
	Website *string `json:"website,omitempty"`
}

// TripadvisorNamespace exposes typed methods for the tripadvisor platform.
type TripadvisorNamespace struct {
	client *Client
}

// Reviews calls Tripadvisor Reviews (slug "tripadvisor.reviews").
//
// Fetch the latest reviews for any Tripadvisor hotel, restaurant, or attraction by its page URL: rating, text, date, and trip details as normalized JSON.
func (n *TripadvisorNamespace) Reviews(ctx context.Context, input TripadvisorReviewsInput, opts ...RequestOption) (*RunResult[TripadvisorReviewsData], error) {
	return runTyped[TripadvisorReviewsData](ctx, n.client, "tripadvisor.reviews", input, opts...)
}

// IterReviews iterates items across pages for Tripadvisor Reviews (slug "tripadvisor.reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the latest reviews for any Tripadvisor hotel, restaurant, or attraction by its page URL: rating, text, date, and trip details as normalized JSON.
func (n *TripadvisorNamespace) IterReviews(ctx context.Context, input TripadvisorReviewsInput, opts ...RequestOption) *Paginator[TripadvisorReviewsItem, TripadvisorReviewsData] {
	return newPaginator[TripadvisorReviewsItem, TripadvisorReviewsData](n.client, "tripadvisor.reviews", input, "items", "nextCursor", opts...)
}

// Search calls Tripadvisor Search (slug "tripadvisor.search").
//
// Search Tripadvisor for hotels, restaurants, and attractions in any destination and get rich place records (ratings, review counts, contact details, pricing) as normalized JSON.
func (n *TripadvisorNamespace) Search(ctx context.Context, input TripadvisorSearchInput, opts ...RequestOption) (*RunResult[TripadvisorSearchData], error) {
	return runTyped[TripadvisorSearchData](ctx, n.client, "tripadvisor.search", input, opts...)
}
