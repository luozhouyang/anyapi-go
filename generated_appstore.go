// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AppstoreAppInput is the request body for App Store App Details (appstore.app).
type AppstoreAppInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AppID: Numeric App Store app ID, the digits at the end of the app's store URL without the 'id' prefix (e.g. 310633997).
	AppID string `json:"appId"`
	// Country: Two-letter App Store storefront country code to read the listing from (e.g. gb); price and currency follow that storefront.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `ratingCount` or `screenshots`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an app that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AppstoreAppData is the data payload for App Store App Details (appstore.app).
type AppstoreAppData struct {
	// AppID: Numeric App Store app ID. Populated whenever the provider has data for the entity.
	AppID string `json:"appId"`
	// BundleID: The app's bundle identifier (e.g. com.burbn.instagram).
	BundleID *string `json:"bundleId,omitempty"`
	// Category: Primary App Store category (e.g. Photo & Video).
	Category *string `json:"category,omitempty"`
	// ContentRating: Age rating as shown on the listing (e.g. 13+). Populated whenever the provider has data for the entity.
	ContentRating *string `json:"contentRating,omitempty"`
	// Currency: ISO 4217 currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// CurrentVersionRating: Average star rating of the current version.
	CurrentVersionRating *float64 `json:"currentVersionRating,omitempty"`
	// CurrentVersionRatingCount: Number of star ratings of the current version.
	CurrentVersionRatingCount *int64 `json:"currentVersionRatingCount,omitempty"`
	// Description: Full app description. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Developer: Developer name as listed. Populated whenever the provider has data for the entity.
	Developer *string `json:"developer,omitempty"`
	// DeveloperID: Numeric App Store developer ID. Populated whenever the provider has data for the entity.
	DeveloperID *string `json:"developerId,omitempty"`
	// DeveloperURL: The developer's App Store page URL. Populated whenever the provider has data for the entity.
	DeveloperURL *string `json:"developerUrl,omitempty"`
	// Genres: All App Store categories the app is listed in.
	Genres []string `json:"genres,omitempty"`
	// HasInAppPurchases: True when the listing offers in-app purchases; null when the source does not say.
	HasInAppPurchases *bool `json:"hasInAppPurchases,omitempty"`
	// Image: App icon image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Languages: Two-letter codes of the languages the app supports (e.g. EN).
	Languages []string `json:"languages,omitempty"`
	// MinimumOsVersion: Minimum iOS version required (e.g. 16.3).
	MinimumOsVersion *string `json:"minimumOsVersion,omitempty"`
	// MoreByDeveloper: Other apps by the same developer.
	MoreByDeveloper []AppstoreAppMoreByDeveloper `json:"moreByDeveloper,omitempty"`
	// Price: Price to download in the storefront's currency; 0 for a free app. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// PrivacyTypes: The App Privacy label: each kind of data use the developer declared, with the data categories it covers.
	PrivacyTypes []AppstoreAppPrivacyType `json:"privacyTypes,omitempty"`
	// Rating: Average star rating, 0 to 5. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCount: Number of star ratings the app has in this storefront (ratings, not written reviews).
	RatingCount *int64 `json:"ratingCount,omitempty"`
	// RatingHistogram: Number of ratings at each star level. A star level is null when the serving source leaves it out, even if the app has ratings at it.
	RatingHistogram *AppstoreAppDataRatingHistogram `json:"ratingHistogram,omitempty"`
	// ReleaseNotes: What's new in the current version. Populated whenever the provider has data for the entity.
	ReleaseNotes *string `json:"releaseNotes,omitempty"`
	// ReleasedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the app was first released.
	ReleasedUtc *float64 `json:"releasedUtc,omitempty"`
	// ReviewSamples: A few reviews shown on the listing page; use appstore.reviews for the full list.
	ReviewSamples []AppstoreAppReviewSample `json:"reviewSamples,omitempty"`
	// Screenshots: iPhone screenshot image URLs.
	Screenshots []string `json:"screenshots,omitempty"`
	// SimilarApps: Apps shown under You Might Also Like.
	SimilarApps []AppstoreAppSimilarApp `json:"similarApps,omitempty"`
	// SizeBytes: Download size in bytes.
	SizeBytes *int64 `json:"sizeBytes,omitempty"`
	// Subtitle: Short subtitle shown under the app name.
	Subtitle *string `json:"subtitle,omitempty"`
	// SupportedDevices: Apple device model codes the app runs on.
	SupportedDevices []string `json:"supportedDevices,omitempty"`
	// Title: App name as listed. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the current version was released. Populated whenever the provider has data for the entity.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: App Store page URL for the app in the requested storefront. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Version: Current version number (e.g. 451.0.0). Populated whenever the provider has data for the entity.
	Version *string `json:"version,omitempty"`
	// Website: The seller's own website, when listed.
	Website *string `json:"website,omitempty"`
}

// AppstoreAppMoreByDeveloper is a generated object type.
type AppstoreAppMoreByDeveloper struct {
	// AppID: Numeric App Store app ID.
	AppID string `json:"appId"`
	// Image: App icon image URL.
	Image *string `json:"image,omitempty"`
	// Title: App name.
	Title *string `json:"title,omitempty"`
	// URL: App Store page URL.
	URL *string `json:"url,omitempty"`
}

// AppstoreAppPrivacyType is a generated object type.
type AppstoreAppPrivacyType struct {
	// Categories: Data categories it covers (e.g. Contact Info).
	Categories []string `json:"categories,omitempty"`
	// Title: Kind of data use (e.g. Data Linked to You).
	Title string `json:"title"`
}

// AppstoreAppDataRatingHistogram is a generated object type.
//
// Number of ratings at each star level. A star level is null when the serving source leaves it out, even if the app has ratings at it.
type AppstoreAppDataRatingHistogram struct {
	// FiveStar: Number of 5-star ratings.
	FiveStar *int64 `json:"fiveStar,omitempty"`
	// FourStar: Number of 4-star ratings.
	FourStar *int64 `json:"fourStar,omitempty"`
	// OneStar: Number of 1-star ratings.
	OneStar *int64 `json:"oneStar,omitempty"`
	// ThreeStar: Number of 3-star ratings.
	ThreeStar *int64 `json:"threeStar,omitempty"`
	// TwoStar: Number of 2-star ratings.
	TwoStar *int64 `json:"twoStar,omitempty"`
}

// AppstoreAppReviewSample is a generated object type.
type AppstoreAppReviewSample struct {
	// Author: Reviewer nickname.
	Author *string `json:"author,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the review was posted.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Rating: Star rating, 1 to 5.
	Rating float64 `json:"rating"`
	// Text: Review text.
	Text *string `json:"text,omitempty"`
	// Title: Review title.
	Title *string `json:"title,omitempty"`
}

// AppstoreAppSimilarApp is a generated object type.
type AppstoreAppSimilarApp struct {
	// AppID: Numeric App Store app ID.
	AppID string `json:"appId"`
	// Image: App icon image URL.
	Image *string `json:"image,omitempty"`
	// Title: App name.
	Title *string `json:"title,omitempty"`
	// URL: App Store page URL.
	URL *string `json:"url,omitempty"`
}

// AppstoreReviewsInput is the request body for App Store Reviews (appstore.reviews).
type AppstoreReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AppID: Numeric App Store app ID, the digits at the end of the app's store URL without the 'id' prefix (e.g. 310633997).
	AppID string `json:"appId"`
	// Country: Two-letter App Store storefront country code to read reviews from.
	Country *string `json:"country,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of reviews.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Reviews to fetch (1-100, default 100). Sources that page return one full page of reviews (up to 20 or 50, depending on the source), newest first, with a nextCursor for the next page, and `limit` does not shrink that page; sources that cannot page return up to `limit` reviews in one call with no nextCursor.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `helpfulVotes` or `version`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a review that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AppstoreReviewsData is the data payload for App Store Reviews (appstore.reviews).
type AppstoreReviewsData struct {
	// Items: Review records: star rating, review title and text, reviewer nickname, app version, and review date. Populated whenever the provider has data for the entity.
	Items []AppstoreReviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of reviews, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// AppstoreReviewsItem is a generated object type.
type AppstoreReviewsItem struct {
	// AppID: App Store numeric app identifier the review belongs to.
	AppID *string `json:"appId,omitempty"`
	// Author: Reviewer nickname. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the review was posted. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of helpful votes on the review.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// ID: Review identifier. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// Rating: Star rating, 1 to 5. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// Text: Review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review title.
	Title *string `json:"title,omitempty"`
	// URL: Public App Store page for this review, when supplied by the serving lane.
	URL *string `json:"url,omitempty"`
	// Version: App version the review was left on.
	Version *string `json:"version,omitempty"`
}

// AppstoreSearchInput is the request body for App Store Search (appstore.search).
type AppstoreSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter App Store storefront country code to search (e.g. gb); results, prices, and currency follow that storefront.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of apps to return (1-50, default 50).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, as typed into the App Store search box (e.g. budget tracker).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `sizeBytes` or `updatedUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an app that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AppstoreSearchData is the data payload for App Store Search (appstore.search).
type AppstoreSearchData struct {
	// Items: Matching apps in App Store search order. Populated whenever the provider has data for the entity.
	Items []AppstoreSearchItem `json:"items"`
}

// AppstoreSearchItem is a generated object type.
type AppstoreSearchItem struct {
	// AppID: Numeric App Store app ID; pass it to appstore.app for the full listing. Populated whenever the provider has data for the entity.
	AppID string `json:"appId"`
	// BundleID: The app's bundle identifier.
	BundleID *string `json:"bundleId,omitempty"`
	// ContentRating: Age rating (e.g. 4+). Populated whenever the provider has data for the entity.
	ContentRating *string `json:"contentRating,omitempty"`
	// Currency: ISO 4217 currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// Description: App description. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Developer: Developer name. Populated whenever the provider has data for the entity.
	Developer *string `json:"developer,omitempty"`
	// DeveloperID: Numeric App Store developer ID. Populated whenever the provider has data for the entity.
	DeveloperID *string `json:"developerId,omitempty"`
	// Genres: App Store categories, primary first. Populated whenever the provider has data for the entity.
	Genres []string `json:"genres,omitempty"`
	// Image: App icon image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Languages: Two-letter codes of the languages the app supports. Populated whenever the provider has data for the entity.
	Languages []string `json:"languages,omitempty"`
	// MinimumOsVersion: Minimum iOS version required. Populated whenever the provider has data for the entity.
	MinimumOsVersion *string `json:"minimumOsVersion,omitempty"`
	// Price: Price to download in the storefront's currency; 0 for a free app; absent for an app with no listed price, such as an Apple Arcade title.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, 0 to 5. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCount: Number of star ratings (ratings, not written reviews). Populated whenever the provider has data for the entity.
	RatingCount *int64 `json:"ratingCount,omitempty"`
	// ReleasedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the app was first released. Populated whenever the provider has data for the entity.
	ReleasedUtc *float64 `json:"releasedUtc,omitempty"`
	// Screenshots: iPhone screenshot image URLs.
	Screenshots []string `json:"screenshots,omitempty"`
	// SizeBytes: Download size in bytes.
	SizeBytes *int64 `json:"sizeBytes,omitempty"`
	// Title: App name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the current version was released.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: App Store page URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Version: Current version number. Populated whenever the provider has data for the entity.
	Version *string `json:"version,omitempty"`
}

// AppstoreNamespace exposes typed methods for the appstore platform.
type AppstoreNamespace struct {
	client *Client
}

// App calls App Store App Details (slug "appstore.app").
//
// Get an iOS app's App Store listing by app ID, in any storefront country: title, developer, rating, price, version, description, screenshots, and more.
func (n *AppstoreNamespace) App(ctx context.Context, input AppstoreAppInput, opts ...RequestOption) (*RunResult[AppstoreAppData], error) {
	return runTyped[AppstoreAppData](ctx, n.client, "appstore.app", input, opts...)
}

// Reviews calls App Store Reviews (slug "appstore.reviews").
//
// Get App Store reviews for any iOS app by app ID, in any storefront country: ratings, titles, and review text.
func (n *AppstoreNamespace) Reviews(ctx context.Context, input AppstoreReviewsInput, opts ...RequestOption) (*RunResult[AppstoreReviewsData], error) {
	return runTyped[AppstoreReviewsData](ctx, n.client, "appstore.reviews", input, opts...)
}

// IterReviews iterates items across pages for App Store Reviews (slug "appstore.reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get App Store reviews for any iOS app by app ID, in any storefront country: ratings, titles, and review text.
func (n *AppstoreNamespace) IterReviews(ctx context.Context, input AppstoreReviewsInput, opts ...RequestOption) *Paginator[AppstoreReviewsItem, AppstoreReviewsData] {
	return newPaginator[AppstoreReviewsItem, AppstoreReviewsData](n.client, "appstore.reviews", input, "items", "nextCursor", opts...)
}

// Search calls App Store Search (slug "appstore.search").
//
// Search the App Store for iOS apps by keyword, in any storefront country: app ID, title, developer, rating, ratings count, price, version, and more for each result.
func (n *AppstoreNamespace) Search(ctx context.Context, input AppstoreSearchInput, opts ...RequestOption) (*RunResult[AppstoreSearchData], error) {
	return runTyped[AppstoreSearchData](ctx, n.client, "appstore.search", input, opts...)
}
