// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PlaystoreAppInput is the request body for Google Play App Details (playstore.app).
type PlaystoreAppInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AppID: Android app package name, the id parameter of the app's Google Play URL (e.g. com.supercell.brawlstars).
	AppID string `json:"appId"`
	// Country: Two-letter Google Play store country code to read the listing from (e.g. gb); price and currency follow that country. Text is returned in English.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `reviewCount` or `developerEmail`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an app that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PlaystoreAppData is the data payload for Google Play App Details (playstore.app).
type PlaystoreAppData struct {
	// AppID: Android package name. Populated whenever the provider has data for the entity.
	AppID string `json:"appId"`
	// Category: Google Play category name (e.g. Music & Audio). Populated whenever the provider has data for the entity.
	Category *string `json:"category,omitempty"`
	// CategoryID: Google Play category ID (e.g. MUSIC_AND_AUDIO). Populated whenever the provider has data for the entity.
	CategoryID *string `json:"categoryId,omitempty"`
	// ContainsAds: True when the listing says the app contains ads.
	ContainsAds *bool `json:"containsAds,omitempty"`
	// ContentRating: Content rating as shown (e.g. Teen). Populated whenever the provider has data for the entity.
	ContentRating *string `json:"contentRating,omitempty"`
	// Currency: ISO 4217 currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// DataSafety: The Data safety section: what the developer says the app shares and collects.
	DataSafety []PlaystoreAppDataSafety `json:"dataSafety,omitempty"`
	// Description: Full app description as plain text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Developer: Developer name as listed. Populated whenever the provider has data for the entity.
	Developer *string `json:"developer,omitempty"`
	// DeveloperAddress: Developer postal address.
	DeveloperAddress *string `json:"developerAddress,omitempty"`
	// DeveloperEmail: Developer support email address.
	DeveloperEmail *string `json:"developerEmail,omitempty"`
	// DeveloperID: Google Play developer ID.
	DeveloperID *string `json:"developerId,omitempty"`
	// DeveloperPhone: Developer phone number.
	DeveloperPhone *string `json:"developerPhone,omitempty"`
	// DeveloperWebsite: Developer website URL.
	DeveloperWebsite *string `json:"developerWebsite,omitempty"`
	// EditorsChoice: True when the app carries the Editors' Choice badge.
	EditorsChoice *bool `json:"editorsChoice,omitempty"`
	// HeaderImage: Feature graphic image URL.
	HeaderImage *string `json:"headerImage,omitempty"`
	// Image: App icon image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// InAppPurchaseRange: Price range of in-app purchases as shown (e.g. $4.99 - $203.88 per item); null when the app has none.
	InAppPurchaseRange *string `json:"inAppPurchaseRange,omitempty"`
	// InstallCount: Install count Google Play holds behind the bracket.
	InstallCount *int64 `json:"installCount,omitempty"`
	// Installs: Install count bracket as Google Play shows it (e.g. 1,000,000,000+). Populated whenever the provider has data for the entity.
	Installs *string `json:"installs,omitempty"`
	// MinAndroidVersion: Minimum Android version required; null when it varies with device.
	MinAndroidVersion *string `json:"minAndroidVersion,omitempty"`
	// MinInstalls: Lower bound of the install bracket (e.g. 1000000000). Populated whenever the provider has data for the entity.
	MinInstalls *int64 `json:"minInstalls,omitempty"`
	// MoreByDeveloper: Other apps by the same developer, from the listing's More by section.
	MoreByDeveloper []PlaystoreAppMoreByDeveloper `json:"moreByDeveloper,omitempty"`
	// Permissions: Android permissions the app requests, grouped.
	Permissions []PlaystoreAppPermission `json:"permissions,omitempty"`
	// Price: Price to install in the country's currency; 0 for a free app. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// PrivacyPolicyURL: Privacy policy URL.
	PrivacyPolicyURL *string `json:"privacyPolicyUrl,omitempty"`
	// Rating: Average star rating, 0 to 5. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCount: Number of star ratings the app has (ratings, not written reviews). Populated whenever the provider has data for the entity.
	RatingCount *int64 `json:"ratingCount,omitempty"`
	// RatingHistogram: Number of ratings at each star level.
	RatingHistogram *PlaystoreAppDataRatingHistogram `json:"ratingHistogram,omitempty"`
	// RecentChanges: What's new in the latest update.
	RecentChanges *string `json:"recentChanges,omitempty"`
	// ReleasedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the app was first released. Populated whenever the provider has data for the entity.
	ReleasedUtc *float64 `json:"releasedUtc,omitempty"`
	// ReviewCount: Number of written reviews, a subset of the ratings.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// ReviewSamples: A few reviews shown on the listing page; use playstore.reviews for the full list.
	ReviewSamples []PlaystoreAppReviewSample `json:"reviewSamples,omitempty"`
	// Screenshots: Screenshot image URLs. Populated whenever the provider has data for the entity.
	Screenshots []string `json:"screenshots,omitempty"`
	// SimilarApps: Apps from the listing's Similar apps (or Similar games) section.
	SimilarApps []PlaystoreAppSimilarApp `json:"similarApps,omitempty"`
	// Summary: Short description shown under the app name.
	Summary *string `json:"summary,omitempty"`
	// Title: App name as listed. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the app was last updated. Populated whenever the provider has data for the entity.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Google Play page URL for the app. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Version: Current version number; null when the listing says it varies with device.
	Version *string `json:"version,omitempty"`
}

// PlaystoreAppDataSafety is a generated object type.
type PlaystoreAppDataSafety struct {
	// Description: Data types it covers.
	Description *string `json:"description,omitempty"`
	// Title: Statement (e.g. This app may collect these data types).
	Title string `json:"title"`
}

// PlaystoreAppMoreByDeveloper is a generated object type.
type PlaystoreAppMoreByDeveloper struct {
	// AppID: Android package name.
	AppID string `json:"appId"`
	// Developer: Developer name.
	Developer *string `json:"developer,omitempty"`
	// Image: App icon image URL.
	Image *string `json:"image,omitempty"`
	// Rating: Average star rating, 0 to 5.
	Rating *float64 `json:"rating,omitempty"`
	// Title: App name.
	Title *string `json:"title,omitempty"`
	// URL: Google Play page URL.
	URL *string `json:"url,omitempty"`
}

// PlaystoreAppPermission is a generated object type.
type PlaystoreAppPermission struct {
	// Group: Permission group (e.g. Location).
	Group string `json:"group"`
	// Permissions: Individual permissions in the group.
	Permissions []string `json:"permissions,omitempty"`
}

// PlaystoreAppDataRatingHistogram is a generated object type.
//
// Number of ratings at each star level.
type PlaystoreAppDataRatingHistogram struct {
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

// PlaystoreAppReviewSample is a generated object type.
type PlaystoreAppReviewSample struct {
	// Author: Reviewer name.
	Author *string `json:"author,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the review was posted.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of people who found the review helpful.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// ID: Review identifier.
	ID *string `json:"id,omitempty"`
	// Rating: Star rating, 1 to 5.
	Rating float64 `json:"rating"`
	// Text: Review text.
	Text *string `json:"text,omitempty"`
	// Version: App version the review was left on.
	Version *string `json:"version,omitempty"`
}

// PlaystoreAppSimilarApp is a generated object type.
type PlaystoreAppSimilarApp struct {
	// AppID: Android package name.
	AppID string `json:"appId"`
	// Developer: Developer name.
	Developer *string `json:"developer,omitempty"`
	// Image: App icon image URL.
	Image *string `json:"image,omitempty"`
	// Rating: Average star rating, 0 to 5.
	Rating *float64 `json:"rating,omitempty"`
	// Title: App name.
	Title *string `json:"title,omitempty"`
	// URL: Google Play page URL.
	URL *string `json:"url,omitempty"`
}

// PlaystorePublisherAppsInput is the request body for Google Play Publisher Apps (playstore.publisher_apps).
type PlaystorePublisherAppsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pass nextCursor from the previous response with the same developerId and limit. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// DeveloperID: Numeric publisher ID from the id parameter of a Google Play developer page (for example, 4837874412965097235 for Playdigious). Send it as a string to preserve every digit.
	DeveloperID string `json:"developerId"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Apps to request per page (1 to 50, default 50).
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PlaystorePublisherAppsData is the data payload for Google Play Publisher Apps (playstore.publisher_apps).
type PlaystorePublisherAppsData struct {
	// Developer: Publisher name from the page header. Later pages can omit the header, but each app still lists its developer.
	Developer *string `json:"developer,omitempty"`
	// DeveloperCoverImage: Publisher cover image URL.
	DeveloperCoverImage *string `json:"developerCoverImage,omitempty"`
	// DeveloperDescription: Publisher introduction from the page header.
	DeveloperDescription *string `json:"developerDescription,omitempty"`
	// DeveloperID: Numeric Google Play publisher ID.
	DeveloperID string `json:"developerId"`
	// DeveloperImage: Publisher icon URL.
	DeveloperImage *string `json:"developerImage,omitempty"`
	// DeveloperURL: Google Play publisher page URL.
	DeveloperURL *string `json:"developerUrl,omitempty"`
	// Items: Apps and games in Google Play listing order. Populated whenever the provider has data for the entity.
	Items []PlaystorePublisherAppsItem `json:"items"`
	// NextCursor: Pass this value as cursor to get the next page. Null after the last page.
	NextCursor *string `json:"nextCursor"`
}

// PlaystorePublisherAppsItem is a generated object type.
type PlaystorePublisherAppsItem struct {
	// AppID: Android package name. Use it with playstore.app for the full listing. Populated whenever the provider has data for the entity.
	AppID string `json:"appId"`
	// Category: Google Play category.
	Category string `json:"category"`
	// ContentDescriptors: Content warnings that accompany the age rating.
	ContentDescriptors *string `json:"contentDescriptors,omitempty"`
	// ContentRating: Age rating, for example Everyone 10+.
	ContentRating string `json:"contentRating"`
	// Currency: ISO 4217 currency code of the listed price.
	Currency *string `json:"currency,omitempty"`
	// Description: App description from Google Play.
	Description string `json:"description"`
	// Developer: Developer name on this app's listing. Populated whenever the provider has data for the entity.
	Developer string `json:"developer"`
	// HeaderImage: App feature graphic URL.
	HeaderImage *string `json:"headerImage,omitempty"`
	// Image: App icon URL.
	Image string `json:"image"`
	// InAppPurchaseRange: Price or price range for in-app purchases as shown.
	InAppPurchaseRange *string `json:"inAppPurchaseRange,omitempty"`
	// Installs: Install bracket as shown on Google Play, for example 500,000+.
	Installs *string `json:"installs,omitempty"`
	// InteractiveElements: Interactive features listed with the rating, such as in-game purchases.
	InteractiveElements *string `json:"interactiveElements,omitempty"`
	// IsFree: Whether the app is free to install.
	IsFree *bool `json:"isFree,omitempty"`
	// OriginalPrice: Price in USD before a discount, when shown.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// OriginalPriceText: Original price as displayed before a discount.
	OriginalPriceText *string `json:"originalPriceText,omitempty"`
	// Price: Price to install in USD, zero for a free app.
	Price *float64 `json:"price,omitempty"`
	// PriceMicros: Price to install in millionths of a US dollar.
	PriceMicros *int64 `json:"priceMicros,omitempty"`
	// PriceText: Price as displayed, often absent on free apps.
	PriceText *string `json:"priceText,omitempty"`
	// Rank: Position reported for this app on the page.
	Rank int64 `json:"rank"`
	// Rating: Average star rating out of 5, when rated.
	Rating *float64 `json:"rating,omitempty"`
	// RatingText: Rounded star rating as displayed.
	RatingText *string `json:"ratingText,omitempty"`
	// Screenshots: Screenshot URLs in listing order.
	Screenshots []string `json:"screenshots,omitempty"`
	// Title: App name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Google Play app page URL.
	URL string `json:"url"`
}

// PlaystoreReviewsInput is the request body for Google Play Reviews (playstore.reviews).
type PlaystoreReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AppID: Android app package name or full Google Play store URL (e.g. com.supercell.brawlstars).
	AppID string `json:"appId"`
	// AppVersion: Only return reviews left on these app versions (e.g. ["2.24.1", "2.24.2"]).
	AppVersion []string `json:"appVersion,omitempty"`
	// DeviceType: Only return reviews from this device type (e.g. "tablet"); omit for the provider default.
	DeviceType *string `json:"deviceType,omitempty"`
	// EndDate: Only return reviews on or before this date, inclusive, in YYYY-MM-DD format (e.g. 2026-06-30).
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: Only return reviews whose text contains one of these keywords (e.g. ["crash", "login"]).
	Keywords []string `json:"keywords,omitempty"`
	// Languages: Only return reviews in these ISO 639-1 languages (e.g. ["en", "es"]).
	Languages []string `json:"languages,omitempty"`
	// Limit: Maximum number of results to return (1-100, default 100).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Rating: Only return reviews with this exact star rating from 1 to 5 (e.g. 1); omit for all ratings.
	Rating *int64 `json:"rating,omitempty"`
	// RecentDays: Only return reviews from the last N days (e.g. 30); omit for no time limit.
	RecentDays *int64 `json:"recentDays,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `title` or `appId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a review that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Review ordering: mostRelevant, newest, or rating (e.g. newest).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PlaystoreReviewsData is the data payload for Google Play Reviews (playstore.reviews).
type PlaystoreReviewsData struct {
	// Items: Review records: star rating, review text, reviewer name, app version, helpfulness votes, and review date. Populated whenever the provider has data for the entity.
	Items []PlaystoreReviewsItem `json:"items"`
}

// PlaystoreReviewsItem is a generated object type.
type PlaystoreReviewsItem struct {
	// AppID: Google Play package name the review belongs to.
	AppID *string `json:"appId,omitempty"`
	// Author: Reviewer display name. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// AuthorAvatarURL: Reviewer profile photo URL.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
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
	// Title: Review title, when the store provides one.
	Title *string `json:"title,omitempty"`
	// Version: App version the review was left on.
	Version *string `json:"version,omitempty"`
}

// PlaystoreSearchInput is the request body for Google Play Search (playstore.search).
type PlaystoreSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter Google Play store country code to search (e.g. gb); results, prices, and currency follow that country. Text is returned in English.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of apps to return in items (1-30, default 30). Google Play shows about 30 apps per search, so fewer may come back. The app Google Play features above the results comes back separately in featuredApps and does not count toward this limit.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, as typed into the Google Play search box (e.g. budget tracker).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PlaystoreSearchData is the data payload for Google Play Search (playstore.search).
type PlaystoreSearchData struct {
	// FeaturedApps: The app Google Play features above the results, usually the exact app the query names (e.g. Minecraft for minecraft); empty when the search shows none.
	FeaturedApps []PlaystoreSearchFeaturedApp `json:"featuredApps,omitempty"`
	// Items: Matching apps in Google Play search order, including the Similar apps shelf Google Play shows under a search for one app. Populated whenever the provider has data for the entity.
	Items []PlaystoreSearchItem `json:"items"`
}

// PlaystoreSearchFeaturedApp is a generated object type.
type PlaystoreSearchFeaturedApp struct {
	// AppID: Android package name.
	AppID string `json:"appId"`
	// Currency: ISO 4217 currency code of the price.
	Currency *string `json:"currency,omitempty"`
	// Description: Short app description.
	Description *string `json:"description,omitempty"`
	// Developer: Developer name.
	Developer *string `json:"developer,omitempty"`
	// Image: App icon image URL.
	Image *string `json:"image,omitempty"`
	// Installs: Install bracket as the featured card shows it (e.g. 50M+).
	Installs *string `json:"installs,omitempty"`
	// Price: Price to install in the country's currency; 0 for a free app.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, 0 to 5.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCount: Number of star ratings (ratings, not written reviews).
	RatingCount *int64 `json:"ratingCount,omitempty"`
	// Title: App name.
	Title string `json:"title"`
	// URL: Google Play page URL.
	URL *string `json:"url,omitempty"`
}

// PlaystoreSearchItem is a generated object type.
type PlaystoreSearchItem struct {
	// AppID: Android package name; pass it to playstore.app for the full listing. Populated whenever the provider has data for the entity.
	AppID string `json:"appId"`
	// Category: Google Play category name. Populated whenever the provider has data for the entity.
	Category *string `json:"category,omitempty"`
	// Currency: ISO 4217 currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// Description: App description.
	Description *string `json:"description,omitempty"`
	// Developer: Developer name. Populated whenever the provider has data for the entity.
	Developer *string `json:"developer,omitempty"`
	// Image: App icon image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Installs: Install count bracket as Google Play shows it (e.g. 1,000,000+). Populated whenever the provider has data for the entity.
	Installs *string `json:"installs,omitempty"`
	// Price: Price to install in the country's currency; 0 for a free app; absent for an app with no listed price, such as a pre-registration game.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, 0 to 5; absent for an app with too few ratings. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// Screenshots: Screenshot image URLs.
	Screenshots []string `json:"screenshots,omitempty"`
	// Title: App name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Google Play page URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// PlaystoreNamespace exposes typed methods for the playstore platform.
type PlaystoreNamespace struct {
	client *Client
}

// App calls Google Play App Details (slug "playstore.app").
//
// Get an Android app's Google Play listing by package name, in any store country: title, developer and contact details, rating, ratings count, installs, price, description, screenshots, and more.
func (n *PlaystoreNamespace) App(ctx context.Context, input PlaystoreAppInput, opts ...RequestOption) (*RunResult[PlaystoreAppData], error) {
	return runTyped[PlaystoreAppData](ctx, n.client, "playstore.app", input, opts...)
}

// PublisherApps calls Google Play Publisher Apps (slug "playstore.publisher_apps").
//
// List a developer's Android apps on the US Google Play Store in English by numeric publisher ID. Get package names, ratings, installs, prices and screenshots, one page at a time.
func (n *PlaystoreNamespace) PublisherApps(ctx context.Context, input PlaystorePublisherAppsInput, opts ...RequestOption) (*RunResult[PlaystorePublisherAppsData], error) {
	return runTyped[PlaystorePublisherAppsData](ctx, n.client, "playstore.publisher_apps", input, opts...)
}

// IterPublisherApps iterates items across pages for Google Play Publisher Apps (slug "playstore.publisher_apps").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a developer's Android apps on the US Google Play Store in English by numeric publisher ID. Get package names, ratings, installs, prices and screenshots, one page at a time.
func (n *PlaystoreNamespace) IterPublisherApps(ctx context.Context, input PlaystorePublisherAppsInput, opts ...RequestOption) *Paginator[PlaystorePublisherAppsItem, PlaystorePublisherAppsData] {
	return newPaginator[PlaystorePublisherAppsItem, PlaystorePublisherAppsData](n.client, "playstore.publisher_apps", input, "items", "nextCursor", opts...)
}

// Reviews calls Google Play Reviews (slug "playstore.reviews").
//
// Fetch Google Play reviews for any Android app by package name or store URL: ratings, review text, dates, and helpfulness votes.
func (n *PlaystoreNamespace) Reviews(ctx context.Context, input PlaystoreReviewsInput, opts ...RequestOption) (*RunResult[PlaystoreReviewsData], error) {
	return runTyped[PlaystoreReviewsData](ctx, n.client, "playstore.reviews", input, opts...)
}

// Search calls Google Play Search (slug "playstore.search").
//
// Search Google Play for Android apps by keyword, in any store country: package name, title, developer, rating, installs, price, and category for each result.
func (n *PlaystoreNamespace) Search(ctx context.Context, input PlaystoreSearchInput, opts ...RequestOption) (*RunResult[PlaystoreSearchData], error) {
	return runTyped[PlaystoreSearchData](ctx, n.client, "playstore.search", input, opts...)
}
