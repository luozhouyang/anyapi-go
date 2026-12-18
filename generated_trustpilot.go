// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TrustpilotCompanyInput is the request body for Trustpilot Company (trustpilot.company).
type TrustpilotCompanyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: The company's website domain or its Trustpilot review-page URL (e.g. stripe.com or https://www.trustpilot.com/review/stripe.com).
	Company string `json:"company"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `phone`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a company that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TrustpilotCompanyData is the data payload for Trustpilot Company (trustpilot.company).
//
// A Trustpilot company page: TrustScore, star rating, review counts and distribution, categories, contact details and claim status.
type TrustpilotCompanyData struct {
	// Address: Street address, or null when not given or the source does not report it.
	Address *string `json:"address,omitempty"`
	// Categories: Trustpilot categories the company is listed in, or null when not given.
	Categories []string `json:"categories,omitempty"`
	// City: City, or null when not given or the source does not report it.
	City *string `json:"city,omitempty"`
	// Claimed: Whether the company has claimed its Trustpilot page, or null when not given.
	Claimed *bool `json:"claimed,omitempty"`
	// ClaimedUtc: When the page was claimed. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when not claimed or the source does not report it.
	ClaimedUtc *float64 `json:"claimedUtc,omitempty"`
	// Closed: Whether Trustpilot marks the business closed, or null when the source does not report it.
	Closed *bool `json:"closed,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code, or null when not given or the source does not report it.
	Country *string `json:"country,omitempty"`
	// Domain: The domain Trustpilot files the company under. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Email: Contact email or contact page the company lists, or null when not given or the source does not report it.
	Email *string `json:"email,omitempty"`
	// ID: Trustpilot business unit id, or null when the source does not report it.
	ID *string `json:"id,omitempty"`
	// Name: Company name as Trustpilot shows it. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Contact phone, or null when not given or the source does not report it.
	Phone *string `json:"phone,omitempty"`
	// PostalCode: Postal code, or null when not given or the source does not report it.
	PostalCode *string `json:"postalCode,omitempty"`
	// RatingDistribution: Number of reviews at each star rating, or null when the source does not report it.
	RatingDistribution *TrustpilotCompanyDataRatingDistribution `json:"ratingDistribution,omitempty"`
	// ReviewCount: Total Trustpilot reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// ReviewCountLast12Months: Reviews in the last 12 months, or null when the source does not report it.
	ReviewCountLast12Months *int64 `json:"reviewCountLast12Months,omitempty"`
	// Stars: Star rating shown, rounded to the half star, or null when the company has none.
	Stars *float64 `json:"stars,omitempty"`
	// TrustScore: TrustScore from 1 to 5, or null when the company has none.
	TrustScore *float64 `json:"trustScore,omitempty"`
	// URL: Trustpilot review page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Company website, or null when not given or the source does not report it.
	Website *string `json:"website,omitempty"`
}

// TrustpilotCompanyDataRatingDistribution is a generated object type.
//
// Number of reviews at each star rating, or null when the source does not report it.
type TrustpilotCompanyDataRatingDistribution struct {
	// FiveStar: 5-star reviews.
	FiveStar *int64 `json:"fiveStar,omitempty"`
	// FourStar: 4-star reviews.
	FourStar *int64 `json:"fourStar,omitempty"`
	// OneStar: 1-star reviews.
	OneStar *int64 `json:"oneStar,omitempty"`
	// ThreeStar: 3-star reviews.
	ThreeStar *int64 `json:"threeStar,omitempty"`
	// TwoStar: 2-star reviews.
	TwoStar *int64 `json:"twoStar,omitempty"`
}

// TrustpilotReviewsInput is the request body for Trustpilot Reviews (trustpilot.reviews).
type TrustpilotReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Brand name or Trustpilot review-page URL to fetch reviews for (e.g. nike or https://www.trustpilot.com/review/nike.com).
	Company string `json:"company"`
	// Countries: Only return reviews from reviewers in these ISO 3166-1 alpha-2 countries (e.g. ["US", "GB"]). Omit this field for all countries and to stay on the cheapest price; a country filter routes to the dearest source.
	Countries []string `json:"countries,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Languages: Only return reviews in these ISO 639-1 languages (e.g. ["en", "de"]). Omit this field for all languages and to stay on the cheapest price; a language filter routes to the dearest source.
	Languages []string `json:"languages,omitempty"`
	// Limit: Maximum number of results to return (1-200, default 200). Trustpilot serves at most 200 reviews per company.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `avatarUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a review whose reviewer has no photo.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Review ordering: auto, relevancy, or recent (e.g. recent).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Stars: Limit reviews to a single star rating from 1 to 5 (e.g. 5).
	Stars *string `json:"stars,omitempty"`
	// StartDate: Only return reviews on or after this date, inclusive, in YYYY-MM-DD format (e.g. 2026-01-01). Omit this field to stay on the cheapest price; a date floor routes to the dearest source.
	StartDate *string `json:"startDate,omitempty"`
	// VerifiedOnly: Set true to return only verified reviews (e.g. true). Omit this field, or send false, to stay on the cheapest price; true routes to a dearer source.
	VerifiedOnly *bool `json:"verifiedOnly,omitempty"`
}

// TrustpilotReviewsData is the data payload for Trustpilot Reviews (trustpilot.reviews).
type TrustpilotReviewsData struct {
	// Items: Review records: star rating, review title and text, date, reviewer name and country, and company reply when present. Populated whenever the provider has data for the entity.
	Items []TrustpilotReviewsItem `json:"items"`
}

// TrustpilotReviewsItem is a generated object type.
type TrustpilotReviewsItem struct {
	// Author: Display name of the reviewer.
	Author *string `json:"author,omitempty"`
	// AuthorCountry: Two-letter country code of the reviewer.
	AuthorCountry *string `json:"authorCountry,omitempty"`
	// AvatarURL: URL of the reviewer's avatar image, or null when the reviewer has no photo.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Language: Language code of the review text, e.g. en.
	Language *string `json:"language,omitempty"`
	// OwnerResponseText: The company's public reply to the review. Absent when the company has not replied.
	OwnerResponseText *string `json:"ownerResponseText,omitempty"`
	// OwnerResponseUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the company replied; absent when it has not.
	OwnerResponseUtc *float64 `json:"ownerResponseUtc,omitempty"`
	// Rating: Star rating (1-5).
	Rating float64 `json:"rating"`
	// ReviewerReviewsCount: Number of reviews the reviewer has written on Trustpilot.
	ReviewerReviewsCount *int64 `json:"reviewerReviewsCount,omitempty"`
	// Text: Review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review title or headline. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Canonical review URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the reviewer is verified.
	Verified *bool `json:"verified,omitempty"`
}

// TrustpilotSearchInput is the request body for Trustpilot Search (trustpilot.search).
type TrustpilotSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Page of results, 10 to a page, counting from 1; omit for the first page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Company name or keyword to search for (e.g. coffee).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TrustpilotSearchData is the data payload for Trustpilot Search (trustpilot.search).
type TrustpilotSearchData struct {
	// HasMore: True when another page of results follows this one (request it with page + 1), or null when not reported.
	HasMore *bool `json:"hasMore"`
	// Items: Matching companies on this page, in Trustpilot's order. Populated whenever the provider has data for the entity.
	Items []TrustpilotSearchItem `json:"items"`
}

// TrustpilotSearchItem is a generated object type.
//
// One company on Trustpilot that matches the search.
type TrustpilotSearchItem struct {
	// Categories: Trustpilot categories the company is listed in, or null when not given.
	Categories []string `json:"categories,omitempty"`
	// City: City, or null when not given.
	City *string `json:"city,omitempty"`
	// Country: Country name, or null when not given.
	Country *string `json:"country,omitempty"`
	// Domain: The domain Trustpilot files the company under; pass it to trustpilot.company or trustpilot.reviews. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Email: Contact email, or null when not given.
	Email *string `json:"email,omitempty"`
	// ID: Trustpilot business unit id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Company logo URL, or null when there is none.
	Image *string `json:"image,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Contact phone, or null when not given.
	Phone *string `json:"phone,omitempty"`
	// ReviewCount: Total Trustpilot reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Stars: Star rating shown, or null when the company has none.
	Stars *float64 `json:"stars,omitempty"`
	// TrustScore: TrustScore from 1 to 5, or null when the company has none.
	TrustScore *float64 `json:"trustScore,omitempty"`
	// URL: Trustpilot review page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Company website, or null when not given.
	Website *string `json:"website,omitempty"`
}

// TrustpilotNamespace exposes typed methods for the trustpilot platform.
type TrustpilotNamespace struct {
	client *Client
}

// Company calls Trustpilot Company (slug "trustpilot.company").
//
// Fetch a company's Trustpilot page by domain or URL: TrustScore, star rating, total and last-12-months review counts, the count at each star, categories, contact details and whether the page is claimed.
func (n *TrustpilotNamespace) Company(ctx context.Context, input TrustpilotCompanyInput, opts ...RequestOption) (*RunResult[TrustpilotCompanyData], error) {
	return runTyped[TrustpilotCompanyData](ctx, n.client, "trustpilot.company", input, opts...)
}

// Reviews calls Trustpilot Reviews (slug "trustpilot.reviews").
//
// Pull Trustpilot reviews for any company by brand name: star ratings, review text, dates, and reviewer details as clean JSON.
func (n *TrustpilotNamespace) Reviews(ctx context.Context, input TrustpilotReviewsInput, opts ...RequestOption) (*RunResult[TrustpilotReviewsData], error) {
	return runTyped[TrustpilotReviewsData](ctx, n.client, "trustpilot.reviews", input, opts...)
}

// Search calls Trustpilot Search (slug "trustpilot.search").
//
// Search Trustpilot for companies by name or keyword and get each match's domain, TrustScore, star rating, review count, categories and contact details, 10 to a page. Page by number with page.
func (n *TrustpilotNamespace) Search(ctx context.Context, input TrustpilotSearchInput, opts ...RequestOption) (*RunResult[TrustpilotSearchData], error) {
	return runTyped[TrustpilotSearchData](ctx, n.client, "trustpilot.search", input, opts...)
}
