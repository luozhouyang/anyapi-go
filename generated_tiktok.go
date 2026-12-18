// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TiktokAdLibraryAdInput is the request body for TikTok Ad Library Ad (tiktok.ad_library_ad).
type TiktokAdLibraryAdInput struct {
	// AdID: TikTok Top Ads material/ad ID, or a Top Ads detail URL (e.g. 7648493525660270600).
	AdID string `json:"adId"`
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
}

// TiktokAdLibraryAdData is the data payload for TikTok Ad Library Ad (tiktok.ad_library_ad).
type TiktokAdLibraryAdData struct {
	// AdID: Populated whenever the provider has data for the entity.
	AdID string `json:"adId"`
	// AdTitle: Populated whenever the provider has data for the entity.
	AdTitle   string  `json:"adTitle"`
	BrandName string  `json:"brandName"`
	Comments  int64   `json:"comments"`
	Cost      float64 `json:"cost"`
	// Countries: Countries the ad ran in, as two-letter country codes. Populated whenever the provider has data for the entity.
	Countries []string `json:"countries,omitempty"`
	// CoverURL: Populated whenever the provider has data for the entity.
	CoverURL string  `json:"coverUrl"`
	Ctr      float64 `json:"ctr"`
	// DurationSeconds: Ad creative duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Height: Pixel height of the ad video.
	Height *int64 `json:"height,omitempty"`
	// Industry: Populated whenever the provider has data for the entity.
	Industry string `json:"industry"`
	// LandingPage: Populated whenever the provider has data for the entity.
	LandingPage string `json:"landingPage"`
	Likes       int64  `json:"likes"`
	// Objective: Populated whenever the provider has data for the entity.
	Objective string `json:"objective"`
	Shares    int64  `json:"shares"`
	// VideoURL: Populated whenever the provider has data for the entity.
	VideoURL string `json:"videoUrl"`
	// Width: Pixel width of the ad video.
	Width *int64 `json:"width,omitempty"`
}

// TiktokAdLibrarySearchInput is the request body for TikTok Ad Library Search (tiktok.ad_library_search).
type TiktokAdLibrarySearchInput struct {
	// AdvertiserName: Advertiser name to list ads for (e.g. Spotify). Provide advertiserName or query, never both.
	AdvertiserName *string `json:"advertiserName,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque cursor from a previous response's nextCursor. Omit it for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Days: Number of days of library history to search, from 1 to 365.
	Days *int64 `json:"days,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search ad titles and content (e.g. spotify). Provide query or advertiserName, never both.
	Query *string `json:"query,omitempty"`
	// Region: Two-letter region code for TikTok's Commercial Content Library, such as DE, FR, GB or IT. Each region holds a different set of ads. Omit it to take the library's own default region, DE. Coverage is the EU and EEA; a non-EU code such as US is not served.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `status`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an ad that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokAdLibrarySearchData is the data payload for TikTok Ad Library Search (tiktok.ad_library_search).
type TiktokAdLibrarySearchData struct {
	// Ads: Populated whenever the provider has data for the entity.
	Ads     []TiktokAdLibrarySearchAd `json:"ads"`
	HasMore bool                      `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of ads, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	Total      int64   `json:"total"`
}

// TiktokAdLibrarySearchAd is a generated object type.
type TiktokAdLibrarySearchAd struct {
	// AdID: TikTok ad id. Populated whenever the provider has data for the entity.
	AdID string `json:"adId"`
	// AdTitle: Ad title as shown in TikTok's ad library. Populated whenever the provider has data for the entity.
	AdTitle string `json:"adTitle"`
	// BrandName: Advertiser name on the ad.
	BrandName string `json:"brandName"`
	// CoverURL: Cover image URL of the ad's first video. Populated whenever the provider has data for the entity.
	CoverURL string `json:"coverUrl"`
	// EstimatedAudience: Audience size band TikTok publishes for the ad, for example "100K-200K".
	EstimatedAudience string `json:"estimatedAudience"`
	// FirstShownUtc: UTC epoch timestamp in seconds (Unix time) when TikTok first showed the ad. Multiply by 1000 for a JS Date in milliseconds.
	FirstShownUtc *int64 `json:"firstShownUtc,omitempty"`
	// Format: TikTok's creative format code for the ad, as the ad library reports it. Null when the serving source does not report it.
	Format *string `json:"format,omitempty"`
	// LastShownUtc: UTC epoch timestamp in seconds (Unix time) when TikTok last showed the ad. Multiply by 1000 for a JS Date in milliseconds.
	LastShownUtc *int64 `json:"lastShownUtc,omitempty"`
	// Status: TikTok's audit status code for the ad, as the ad library reports it. Null when the serving source does not report it.
	Status *string `json:"status,omitempty"`
	// URL: Link to the ad's detail page in TikTok's public Ads Library.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable URL of the ad's first video. Populated whenever the provider has data for the entity.
	VideoURL string `json:"videoUrl"`
}

// TiktokAdTransparencySearchInput is the request body for TikTok Ad Transparency Search (tiktok.ad_transparency_search).
type TiktokAdTransparencySearchInput struct {
	// AdvertiserID: TikTok Commercial Content Library advertiser ID. Provide advertiserId or query.
	AdvertiserID *string `json:"advertiserId,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Search cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Days: Number of days of Commercial Content Library history to search, from 1 to 365. Defaults to 30.
	Days *int64 `json:"days,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of ads to return, from 1 to 50. Defaults to 50. Billing is flat per request.
	Limit *int64 `json:"limit,omitempty"`
	// Offset: Zero-based result offset. Defaults to 0.
	Offset *int64 `json:"offset,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search in TikTok's EU Commercial Content Library. Provide query or advertiserId.
	Query *string `json:"query,omitempty"`
	// Region: Region code for the transparency search. Defaults to DE.
	Region *string `json:"region,omitempty"`
	// Sort: Upstream sort expression. Defaults to last_shown_date,desc.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokAdTransparencySearchData is the data payload for TikTok Ad Transparency Search (tiktok.ad_transparency_search).
type TiktokAdTransparencySearchData struct {
	// Ads: Commercial Content Library ad records returned for the search. Populated whenever the provider has data for the entity.
	Ads []TiktokAdTransparencySearchAd `json:"ads"`
	// HasMore: Whether the Commercial Content Library reports more matching ads. Populated whenever the provider has data for the entity.
	HasMore bool `json:"hasMore"`
	// NextCursor: Search cursor to pass as cursor on a subsequent request, or null when there is no next page. Populated whenever the provider has data for the entity.
	NextCursor *string `json:"nextCursor"`
	// Offset: Zero-based result offset reported for this page.
	Offset int64 `json:"offset"`
	// Region: Region code applied to this transparency search. Populated whenever the provider has data for the entity.
	Region string `json:"region"`
	// Total: Total number of matching ads reported by the Commercial Content Library. Populated whenever the provider has data for the entity.
	Total int64 `json:"total"`
}

// TiktokAdTransparencySearchAd is a generated object type.
type TiktokAdTransparencySearchAd struct {
	// AdTitle: Ad title as shown in TikTok's ad library.
	AdTitle *string `json:"adTitle,omitempty"`
	// AdvertiserName: Advertiser display name associated with the ad. Populated whenever the provider has data for the entity.
	AdvertiserName *string `json:"advertiserName,omitempty"`
	// EstimatedAudience: Estimated audience size band the ad reached, as a range string.
	EstimatedAudience *string `json:"estimatedAudience,omitempty"`
	// FirstShownUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the ad was first shown. Populated whenever the provider has data for the entity.
	FirstShownUtc *float64 `json:"firstShownUtc,omitempty"`
	// Format: Commercial Content Library creative format code for the ad. Populated whenever the provider has data for the entity.
	Format *string `json:"format,omitempty"`
	// ID: TikTok Commercial Content Library ad identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Signed cover image URL exactly as returned by the Commercial Content Library. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LastShownUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the ad was last shown. Populated whenever the provider has data for the entity.
	LastShownUtc *float64 `json:"lastShownUtc,omitempty"`
	// Status: Commercial Content Library audit status code for the ad. Populated whenever the provider has data for the entity.
	Status *string `json:"status,omitempty"`
	// VideoURL: Signed video asset URL exactly as returned by the Commercial Content Library. Populated whenever the provider has data for the entity.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// TiktokAudienceDemographicsInput is the request body for TikTok Audience Demographics (tiktok.audience_demographics).
type TiktokAudienceDemographicsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok username without the leading @ (e.g. "shakira").
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokAudienceDemographicsData is the data payload for TikTok Audience Demographics (tiktok.audience_demographics).
type TiktokAudienceDemographicsData struct {
	AudienceLocations []TiktokAudienceDemographicsAudienceLocation `json:"audienceLocations"`
}

// TiktokAudienceDemographicsAudienceLocation is a generated object type.
type TiktokAudienceDemographicsAudienceLocation struct {
	Count int64 `json:"count"`
	// Country: Populated whenever the provider has data for the entity.
	Country string `json:"country"`
	// CountryCode: Populated whenever the provider has data for the entity.
	CountryCode string `json:"countryCode"`
	// Percentage: Populated whenever the provider has data for the entity.
	Percentage string `json:"percentage"`
}

// TiktokCommentRepliesInput is the request body for TikTok Comment Replies (tiktok.comment_replies).
type TiktokCommentRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CommentID: TikTok comment ID (the comment's cid from the comments endpoint).
	CommentID string `json:"commentId"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorUserId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a reply that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok video URL the comment belongs to, on tiktok.com: a video or photo post (https://www.tiktok.com/@<user>/video/<id> or /photo/<id>) or a vm.tiktok.com, vt.tiktok.com or tiktok.com/t/ share link. A /video/ or /photo/ link without the post's numeric id, a profile link (https://www.tiktok.com/@<user>), a /@<user>/<id> link without /video/, a video file link (tiktokcdn.com) or a link to any other site is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// TiktokCommentRepliesData is the data payload for TikTok Comment Replies (tiktok.comment_replies).
type TiktokCommentRepliesData struct {
	Comments []TiktokCommentRepliesComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// TiktokCommentRepliesComment is a generated object type.
type TiktokCommentRepliesComment struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorImage: Reply author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Reply author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Reply author's numeric TikTok user id. Null when the serving source does not report it.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Populated whenever the provider has data for the entity.
	ID    string `json:"id"`
	Likes int64  `json:"likes"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// VideoID: Identifier of the video the reply belongs to.
	VideoID *string `json:"videoId,omitempty"`
}

// TiktokFollowersInput is the request body for TikTok Followers (tiktok.followers).
type TiktokFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor, to fetch the next page of followers.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: TikTok username whose followers to list, without the @ prefix (e.g. stoolpresidente).
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `secUid`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a follower that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokFollowersData is the data payload for TikTok Followers (tiktok.followers).
type TiktokFollowersData struct {
	Followers []TiktokFollowersFollower `json:"followers"`
	// NextCursor: Opaque cursor for the next page of followers, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	Total      int64   `json:"total"`
}

// TiktokFollowersFollower is a generated object type.
type TiktokFollowersFollower struct {
	AvatarURL string `json:"avatarUrl"`
	// Bio: Account bio text.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc     *float64 `json:"createdUtc,omitempty"`
	FollowerCount  int64    `json:"followerCount"`
	FollowingCount int64    `json:"followingCount"`
	// LikeCount: Total likes the account has received. Null when the serving source does not report it.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Nickname: Populated whenever the provider has data for the entity.
	Nickname string `json:"nickname"`
	// Region: Populated whenever the provider has data for the entity.
	Region string `json:"region"`
	// SecUID: TikTok's sec_uid for the account. Pass it to tiktok.profile_reposts or tiktok.profile_playlists. Null when the serving source does not report it.
	SecUID *string `json:"secUid,omitempty"`
	// UserID: Populated whenever the provider has data for the entity.
	UserID string `json:"userId"`
	// Username: Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// VideoCount: Number of videos the account has posted. Null when the serving source does not report it.
	VideoCount *int64 `json:"videoCount,omitempty"`
}

// TiktokFollowingInput is the request body for TikTok Following (tiktok.following).
type TiktokFollowingInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: TikTok username without the leading @ (e.g. "stoolpresidente").
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireCursor: Deprecated; send `requireFields: ["nextCursor"]` instead, which does exactly the same thing. Set true if you intend to page through results, so the request is only served by a source that can return a nextCursor. Omit it and routing is unchanged, with the cheapest source serving. This can raise your price: when the cheapest source cannot page, a source that can serves, and you are quoted and charged its price. It stays accepted so callers that already send it keep working.
	RequireCursor *bool `json:"requireCursor,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `secUid` or `instagramUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokFollowingData is the data payload for TikTok Following (tiktok.following).
type TiktokFollowingData struct {
	Following []TiktokFollowingFollowing `json:"following"`
	// NextCursor: Opaque cursor for the next page of followed accounts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TiktokFollowingFollowing is a generated object type.
type TiktokFollowingFollowing struct {
	// AvatarURL: Account avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	Bio       string  `json:"bio"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	Followers   int64  `json:"followers"`
	// Following: Number of accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// InstagramURL: Instagram profile the account links on TikTok. Null when it links none or the serving source does not report it.
	InstagramURL *string `json:"instagramUrl,omitempty"`
	// Likes: Total likes the account has received.
	Likes *int64 `json:"likes,omitempty"`
	// Private: Whether the account is private.
	Private *bool `json:"private,omitempty"`
	// Region: Populated whenever the provider has data for the entity.
	Region string `json:"region"`
	// SecUID: TikTok's sec_uid for the account. Pass it to tiktok.profile_reposts or tiktok.profile_playlists. Null when the serving source does not report it.
	SecUID *string `json:"secUid,omitempty"`
	Videos int64   `json:"videos"`
	// YoutubeURL: YouTube channel the account links on TikTok. Null when it links none or the serving source does not report it.
	YoutubeURL *string `json:"youtubeUrl,omitempty"`
}

// TiktokHashtagVideosInput is the request body for TikTok Hashtag Videos (tiktok.hashtag_videos).
type TiktokHashtagVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of videos.
	Cursor *string `json:"cursor,omitempty"`
	// Hashtag: TikTok hashtag to fetch videos for, without the # prefix (e.g. booktok).
	Hashtag string `json:"hashtag"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `playCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. A source that returns only a rounded or shortened value for a field does not count as returning it. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokHashtagVideosData is the data payload for TikTok Hashtag Videos (tiktok.hashtag_videos).
type TiktokHashtagVideosData struct {
	// Items: Recent TikTok video records for the hashtag. Populated whenever the provider has data for the entity.
	Items []TiktokHashtagVideosItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of videos, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TiktokHashtagVideosItem is a generated object type.
type TiktokHashtagVideosItem struct {
	// AuthorFollowers: The author's follower count at the time of the request; the serving source may round large counts. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorHandle: Username of the video's creator, without the @ prefix. Empty when the upstream omits it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// CollectCount: Number of times the video was saved.
	CollectCount *int64 `json:"collectCount,omitempty"`
	// CommentCount: Number of comments on the video. Some sources round large counts (27.7M instead of 27,712,408); name the field in requireFields to be served only by a source that returns the exact count.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: The video's numeric TikTok ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover/thumbnail image. Signed and short-lived, so the query string is load-bearing and kept intact. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// LikeCount: Number of likes on the video. Some sources round large counts (27.7M instead of 27,712,408); name the field in requireFields to be served only by a source that returns the exact count.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// PlayCount: Number of views/plays of the video. Some sources round large counts (27.7M instead of 27,712,408); name the field in requireFields to be served only by a source that returns the exact count.
	PlayCount *int64 `json:"playCount,omitempty"`
	// ShareCount: Number of shares of the video. Some sources round large counts (27.7M instead of 27,712,408); name the field in requireFields to be served only by a source that returns the exact count.
	ShareCount *int64 `json:"shareCount,omitempty"`
	// SoundAuthor: Credited author of the sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Null when the serving source does not report it.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// Text: The video caption text. Empty for videos with no caption.
	Text *string `json:"text,omitempty"`
	// URL: Canonical tiktok.com URL of the video, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// TiktokLiveInput is the request body for TikTok Live (tiktok.live).
type TiktokLiveInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok username without the leading @ (e.g. "thejustalex").
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `followers` or `following`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a creator that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokLiveData is the data payload for TikTok Live (tiktok.live).
type TiktokLiveData struct {
	// AvatarURL: Host's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: Host's bio text.
	Bio *string `json:"bio,omitempty"`
	// CoverURL: Populated whenever the provider has data for the entity.
	CoverURL string `json:"coverUrl"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	EnterCount  int64  `json:"enterCount"`
	// Followers: Host's follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Number of accounts the host follows.
	Following *int64 `json:"following,omitempty"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Private: Whether the host's account is private.
	Private *bool `json:"private,omitempty"`
	// RoomID: Populated whenever the provider has data for the entity.
	RoomID string `json:"roomId"`
	// SecUID: Host's opaque secondary TikTok user id.
	SecUID    *string `json:"secUid,omitempty"`
	StartTime int64   `json:"startTime"`
	Status    int64   `json:"status"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UserID: Host's numeric TikTok user id.
	UserID *string `json:"userId,omitempty"`
	// Verified: Whether the host's account carries a TikTok verification badge.
	Verified *bool `json:"verified,omitempty"`
	Viewers  int64 `json:"viewers"`
}

// TiktokPhotosInput is the request body for TikTok Photos (tiktok.photos).
type TiktokPhotosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorFollowers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. A source that returns only a rounded value for a count, such as 1.6M views reported as 1600000, does not count as returning it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full TikTok photo-mode post URL. TikTok serves slideshow posts under the same /video/<id> path as videos, so the normal share link works.
	URL string `json:"url"`
}

// TiktokPhotosData is the data payload for TikTok Photos (tiktok.photos).
type TiktokPhotosData struct {
	// AuthorFollowers: The author's follower count at the time of the request. Null when the serving source does not report it. Some sources round it for large accounts; name it in requireFields when you need the exact count.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorHandle: Author's TikTok handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// Caption: Post caption.
	Caption *string `json:"caption,omitempty"`
	// Comments: Comment count. Exact on some sources; others report the rounded figure TikTok shows on the web for counts of 10,000 or more (1,643,868 as 1600000). Name it in requireFields when you need the exact count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: TikTok post id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Every image in the post, in the order the creator arranged them. Populated whenever the provider has data for the entity.
	Images []TiktokPhotosImage `json:"images"`
	// Likes: Like count. Exact on some sources; others report the rounded figure TikTok shows on the web for counts of 10,000 or more (1,643,868 as 1600000). Name it in requireFields when you need the exact count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Two-letter region code the post was published from.
	Region *string `json:"region,omitempty"`
	// Saves: Save count.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Share count. Exact on some sources; others report the rounded figure TikTok shows on the web for counts of 10,000 or more (1,643,868 as 1600000). Name it in requireFields when you need the exact count.
	Shares *int64 `json:"shares,omitempty"`
	// SoundAuthor: Credited author of the sound. Populated whenever the provider has data for the entity.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the post uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Populated whenever the provider has data for the entity.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Canonical TikTok URL of the photo post.
	URL *string `json:"url,omitempty"`
	// Views: View count. Exact on some sources; others report the rounded figure TikTok shows on the web for counts of 10,000 or more (1,643,868 as 1600000). Name it in requireFields when you need the exact count.
	Views *int64 `json:"views,omitempty"`
}

// TiktokPhotosImage is a generated object type.
type TiktokPhotosImage struct {
	// Height: Pixel height of the image.
	Height *int64 `json:"height,omitempty"`
	// Image: The image without TikTok's watermark or the creator's handle. A signed, short-lived TikTok CDN URL, so fetch it promptly; the query params are the signature and must be kept intact. Despite the .jpeg in the path this is often served as HEIC, so transcode if you need broad browser support. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// WatermarkedImage: The same image carrying TikTok's watermark and the creator's handle. Signed and short-lived on the same terms as image. Absent when the serving source does not return it.
	WatermarkedImage *string `json:"watermarkedImage,omitempty"`
	// Width: Pixel width of the image.
	Width *int64 `json:"width,omitempty"`
}

// TiktokPlaylistVideosInput is the request body for TikTok Playlist Videos (tiktok.playlist_videos).
type TiktokPlaylistVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// ID: TikTok playlist id. Use it when tiktok.profile_playlists handed you the id.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Requested page size (1-30, default 20). Some sources ignore it: each call then returns one full page of up to 30 videos, never trimmed; follow nextCursor for more.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full TikTok playlist URL. The playlist id is the numeric run at the end.
	URL *string `json:"url,omitempty"`
}

// TiktokPlaylistVideosData is the data payload for TikTok Playlist Videos (tiktok.playlist_videos).
type TiktokPlaylistVideosData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Videos in the playlist, in the order TikTok lists them.
	Videos []TiktokPlaylistVideosVideo `json:"videos"`
}

// TiktokPlaylistVideosVideo is a generated object type.
type TiktokPlaylistVideosVideo struct {
	// Author: Handle of the account that posted the video, without the leading @. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorFollowers: The author's follower count at the time of the request. TikTok rounds this for large accounts.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: The author's display name, which is not the handle and can contain any characters.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorSecUID: The author's TikTok sec_uid. Pass it straight to tiktok.profile_reposts or tiktok.profile_playlists to pivot to that creator without a tiktok.profile lookup.
	AuthorSecUID *string `json:"authorSecUid,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id. Populated whenever the provider has data for the entity.
	AuthorUserID   *string `json:"authorUserId,omitempty"`
	AuthorVerified *bool   `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption  string `json:"caption"`
	Comments int64  `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Video length in seconds.
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: TikTok video id. Pass it to tiktok.video as id for the full record. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover image. A signed, short-lived TikTok CDN URL - the query params are load-bearing, so keep the URL intact. Absent when the upstream provides no cover.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// Mentions: Accounts @mentioned in the caption, each as the handle with its leading @. Empty when the post mentions none.
	Mentions []string `json:"mentions,omitempty"`
	Saves    *int64   `json:"saves,omitempty"`
	Shares   int64    `json:"shares"`
	// SoundAuthor: Credited author of the sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the post uses. Pass it to tiktok.song or tiktok.song_videos as clipId.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Canonical TikTok URL of the video. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL, or null when TikTok returns none. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokProfileInput is the request body for TikTok Profile (tiktok.profile).
type TiktokProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok username without the leading @ (e.g. "stoolpresidente").
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokProfileData is the data payload for TikTok Profile (tiktok.profile).
type TiktokProfileData struct {
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: Populated whenever the provider has data for the entity.
	Bio string `json:"bio"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	// ExternalURL: The single link the account publishes in its bio, normalized to an absolute URL. Absent when the account publishes no link. Populated whenever the provider has data for the entity.
	ExternalURL *string `json:"externalUrl,omitempty"`
	Followers   int64   `json:"followers"`
	Following   int64   `json:"following"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	Likes  int64  `json:"likes"`
	// Private: Whether the account is private.
	Private *bool `json:"private,omitempty"`
	// SecUID: TikTok's sec_uid: the opaque account identifier TikTok's own web and app endpoints key on, and the id most third-party TikTok tools ask for.
	SecUID *string `json:"secUid,omitempty"`
	// UserID: TikTok's numeric internal user id for the account. Unlike the handle it never changes, so store it as the account's key. Populated whenever the provider has data for the entity.
	UserID   *string `json:"userId,omitempty"`
	Verified bool    `json:"verified"`
	Videos   int64   `json:"videos"`
}

// TiktokProfileContactInput is the request body for TikTok Profile Contact Info (tiktok.profile_contact).
type TiktokProfileContactInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `domain` or `sourceUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokProfileContactData is the data payload for TikTok Profile Contact Info (tiktok.profile_contact).
type TiktokProfileContactData struct {
	// AvatarURL: Profile picture URL. TikTok signs this URL, so it expires; re-fetch rather than storing it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: Profile biography text.
	Bio *string `json:"bio,omitempty"`
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// Emails: Every public email the source publishes for the creator, each labelled with where it came from. Some sources report only the address they judge best, so a single entry does not mean a single address exists. Never empty: a creator with no public email returns found false instead. Populated whenever the provider has data for the entity.
	Emails []TiktokProfileContactEmail `json:"emails"`
	// ExternalURL: The single link the account publishes in its bio. Absent when the account publishes no link.
	ExternalURL *string `json:"externalUrl,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Number of accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// Handle: TikTok username without the leading @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Likes: Total likes across the account's videos.
	Likes *int64 `json:"likes,omitempty"`
	// PrimaryEmail: The address the upstream considers the creator's best contact, chosen from emails. Absent when no email was found.
	PrimaryEmail *string `json:"primaryEmail,omitempty"`
	// Private: Whether the account is private. Null when the source that served the request does not report it.
	Private *bool `json:"private,omitempty"`
	// ProfileURL: Canonical URL of the TikTok profile.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Seller: Whether the account sells through TikTok Shop.
	Seller *bool `json:"seller,omitempty"`
	// SocialLinks: Other social accounts found for the creator. Empty when none were found.
	SocialLinks []TiktokProfileContactSocialLink `json:"socialLinks,omitempty"`
	// UserID: TikTok's numeric internal user id for the account. Unlike the handle it never changes, so store it as the account's key.
	UserID *string `json:"userId,omitempty"`
	// Verified: Whether the account carries TikTok's verified badge.
	Verified *bool `json:"verified,omitempty"`
	// Videos: Number of videos the account has published.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokProfileContactEmail is a generated object type.
type TiktokProfileContactEmail struct {
	// Domain: The email address's own domain. Absent when the source that served the request does not report it.
	Domain *string `json:"domain,omitempty"`
	// DomainHealth: The source's verdict on whether the address can receive mail: healthy or unhealthy from a domain-level check, deliverable, risky or missing from a mailbox-level one. Which vocabulary you get varies with the source that served the request. Absent when the source gives no verdict for the address.
	DomainHealth *string `json:"domainHealth,omitempty"`
	// Email: The email address as published.
	Email string `json:"email"`
	// SourceType: Where the address was read: the TikTok bio itself (tiktok_bio) or a page the profile links to (linked_page, website). An address read off a linked page may belong to a brand or a partner rather than the creator. The exact word varies with the source that served the request. Absent when the source lists the address without its origin.
	SourceType *string `json:"sourceType,omitempty"`
	// SourceURL: The page the address was read from. Absent for an address read from the TikTok bio itself.
	SourceURL *string `json:"sourceUrl,omitempty"`
}

// TiktokProfileContactSocialLink is a generated object type.
type TiktokProfileContactSocialLink struct {
	// Platform: The platform the link points at, for example instagram, youtube, facebook.
	Platform string `json:"platform"`
	// URL: The account URL on that platform.
	URL string `json:"url"`
}

// TiktokProfilePlaylistsInput is the request body for TikTok Profile Playlists (tiktok.profile_playlists).
type TiktokProfilePlaylistsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Requested page size (1-30, default 20). Some sources ignore it: each call then returns one full page of up to 30 playlists, never trimmed; follow nextCursor for more.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SecUID: TikTok's opaque sec_uid for the account. TikTok's own endpoint keys on it and will not accept a handle; call tiktok.profile with the handle first and read secUid off its response.
	SecUID string `json:"secUid"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokProfilePlaylistsData is the data payload for TikTok Profile Playlists (tiktok.profile_playlists).
type TiktokProfilePlaylistsData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string                          `json:"nextCursor"`
	Playlists  []TiktokProfilePlaylistsPlaylist `json:"playlists"`
}

// TiktokProfilePlaylistsPlaylist is a generated object type.
type TiktokProfilePlaylistsPlaylist struct {
	// CoverURL: Playlist cover image. A signed, short-lived TikTok CDN URL - the query params are load-bearing, so keep the URL intact.
	CoverURL *string `json:"coverUrl,omitempty"`
	// CreatorHandle: Handle of the account that owns the playlist, without the leading @. Useful because this SKU is keyed by secUid rather than handle.
	CreatorHandle *string `json:"creatorHandle,omitempty"`
	// ID: Playlist id. Pass it to tiktok.playlist_videos as id to list the videos in it. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// VideoCount: Number of videos TikTok reports in the playlist.
	VideoCount int64 `json:"videoCount"`
}

// TiktokProfileRegionInput is the request body for TikTok Profile Region (tiktok.profile_region).
type TiktokProfileRegionInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok username without the leading @ (e.g. "stoolpresidente").
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokProfileRegionData is the data payload for TikTok Profile Region (tiktok.profile_region).
type TiktokProfileRegionData struct {
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ProfileURL: Populated whenever the provider has data for the entity.
	ProfileURL string `json:"profileUrl"`
	// Region: Populated whenever the provider has data for the entity.
	Region string `json:"region"`
}

// TiktokProfileRepostsInput is the request body for TikTok Profile Reposts (tiktok.profile_reposts).
type TiktokProfileRepostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Requested page size (1-30, default 30). Some sources ignore it: each call then returns one full page of up to 30 reposts, never trimmed; follow nextCursor for more.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SecUID: TikTok's opaque sec_uid for the account. TikTok's own endpoint keys on it and will not accept a handle; call tiktok.profile with the handle first and read secUid off its response.
	SecUID string `json:"secUid"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokProfileRepostsData is the data payload for TikTok Profile Reposts (tiktok.profile_reposts).
type TiktokProfileRepostsData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Videos the creator reposted, newest first. Reposts are other accounts' videos, so author is usually not the creator you asked about.
	Videos []TiktokProfileRepostsVideo `json:"videos"`
}

// TiktokProfileRepostsVideo is a generated object type.
type TiktokProfileRepostsVideo struct {
	// Author: Handle of the account that posted the video, without the leading @. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorFollowers: The author's follower count at the time of the request. TikTok rounds this for large accounts.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: The author's display name, which is not the handle and can contain any characters.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorSecUID: The author's TikTok sec_uid. Pass it straight to tiktok.profile_reposts or tiktok.profile_playlists to pivot to that creator without a tiktok.profile lookup.
	AuthorSecUID *string `json:"authorSecUid,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id. Populated whenever the provider has data for the entity.
	AuthorUserID   *string `json:"authorUserId,omitempty"`
	AuthorVerified *bool   `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption  string `json:"caption"`
	Comments int64  `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Video length in seconds.
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: TikTok video id. Pass it to tiktok.video as id for the full record. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover image. A signed, short-lived TikTok CDN URL - the query params are load-bearing, so keep the URL intact. Absent when the upstream provides no cover.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// LocationName: Name of the place the post is tagged at, or null when it has no location tag.
	LocationName *string `json:"locationName,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each as the handle with its leading @. Empty when the post mentions none.
	Mentions []string `json:"mentions,omitempty"`
	Saves    *int64   `json:"saves,omitempty"`
	Shares   int64    `json:"shares"`
	// SoundAuthor: Credited author of the sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the post uses. Pass it to tiktok.song or tiktok.song_videos as clipId.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Canonical TikTok URL of the video. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL, or null when TikTok returns none. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokProfileVideosInput is the request body for TikTok Profile Videos (tiktok.profile_videos).
type TiktokProfileVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: TikTok username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `locationName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokProfileVideosData is the data payload for TikTok Profile Videos (tiktok.profile_videos).
type TiktokProfileVideosData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string                    `json:"nextCursor"`
	Videos     []TiktokProfileVideosVideo `json:"videos"`
}

// TiktokProfileVideosVideo is a generated object type.
type TiktokProfileVideosVideo struct {
	// AuthorFollowers: The author's follower count at the time of the request. Some sources round large counts; name `authorFollowers` in requireFields to be served only by a source that returns the exact count. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorHandle: Author's TikTok handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge. Null when the serving source does not report it.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption  string `json:"caption"`
	Comments int64  `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Downloads: Number of times the video was downloaded. Null when the serving source does not report it.
	Downloads *int64 `json:"downloads,omitempty"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover/thumbnail image. A signed, short-lived TikTok CDN URL (typically expires within about a day; query params are load-bearing and kept intact), often served as HEIC rather than JPEG, so fetch it promptly and transcode if you need broad browser support. Absent when the upstream provides no cover.
	Image *string `json:"image,omitempty"`
	// IsPinned: Whether the video is pinned to the top of the creator's profile grid.
	IsPinned *bool `json:"isPinned,omitempty"`
	Likes    int64 `json:"likes"`
	// LocationAddress: Address of the place the video is tagged at, as TikTok gives it, such as 300 E Green St, Pasadena, CA 91101, USA. For a city or region tag it can be the region alone. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationLat: Latitude of the tagged place, in decimal degrees. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged place, in decimal degrees. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the place the video is tagged at. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// PaidPartnership: Whether the video is labeled as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// Region: Two-letter code of the region the video was posted from, such as US. Absent when the source sends none for the video. Null when the serving source does not report it.
	Region *string `json:"region,omitempty"`
	Saves  *int64  `json:"saves,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// SoundAuthor: Credited author of the sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// SoundURL: Audio file URL of the sound. Signed and short-lived, so keep the query string. Null when the serving source does not report it.
	SoundURL *string `json:"soundUrl,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokSearchHashtagInput is the request body for TikTok Hashtag Search (tiktok.search_hashtag).
type TiktokSearchHashtagInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Hashtag or keyword to search for (without the leading #).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `locationName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSearchHashtagData is the data payload for TikTok Hashtag Search (tiktok.search_hashtag).
type TiktokSearchHashtagData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Populated whenever the provider has data for the entity.
	Videos []TiktokSearchHashtagVideo `json:"videos"`
}

// TiktokSearchHashtagVideo is a generated object type.
type TiktokSearchHashtagVideo struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption  string `json:"caption"`
	Comments int64  `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover image. Signed and short-lived, so the query string is load-bearing and kept intact.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// LocationName: Name of the place the video is tagged at, or null when it has no location tag or the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Saves: Save count.
	Saves  *int64 `json:"saves,omitempty"`
	Shares int64  `json:"shares"`
	// SoundAuthor: Credited author of the sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Canonical TikTok URL of the video.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokSearchKeywordInput is the request body for TikTok Keyword Search (tiktok.search_keyword).
type TiktokSearchKeywordInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// DatePosted: Time frame filter, in days back from now. Use a canonical JSON integer that is nonnegative: 0 for any time, 1 for the past 24 hours, 7 for the past week, 30 for the past month, 90 for the past three months, or 180 for the past six months. Any other number is not guaranteed to filter anything. Legacy numeric strings remain accepted.
	DatePosted any `json:"datePosted,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The keyword to search TikTok for.
	Query string `json:"query"`
	// RequireCursor: Deprecated: name `nextCursor` in `requireFields` instead, which is the field this flag is translated into. It stays accepted so callers that already send it keep working. Sending it routes you to a source that returns a pagination cursor, which can raise your price when the cheapest source cannot page.
	RequireCursor *bool `json:"requireCursor,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a record that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order: relevance, most-liked, date-posted.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSearchKeywordData is the data payload for TikTok Keyword Search (tiktok.search_keyword).
type TiktokSearchKeywordData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Videos: Populated whenever the provider has data for the entity.
	Videos []TiktokSearchKeywordVideo `json:"videos"`
}

// TiktokSearchKeywordVideo is a generated object type.
type TiktokSearchKeywordVideo struct {
	// AiGenerated: Whether TikTok labels the video as AI-generated content. Null when the serving source does not report it.
	AiGenerated *bool `json:"aiGenerated,omitempty"`
	// Author: Username (handle) of the account that posted, without the @ prefix.
	Author *string `json:"author,omitempty"`
	// AuthorFollowers: The author's follower count at the time of the request. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge. Null when the serving source does not report it.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// CaptionLanguage: Language TikTok detected for the caption, as a code such as en. Absent when TikTok could not determine it. Null when the serving source does not report it.
	CaptionLanguage *string `json:"captionLanguage,omitempty"`
	Comments        int64   `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Downloads: Number of times the video was downloaded. Null when the serving source does not report it.
	Downloads *int64 `json:"downloads,omitempty"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover/thumbnail image. A signed, short-lived TikTok CDN URL (typically expires within about a day; query params are load-bearing and kept intact), often served as HEIC rather than JPEG, so fetch it promptly and transcode if you need broad browser support. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// LocationAddress: Address of the place the video is tagged at, as TikTok gives it, such as 300 E Green St, Pasadena, CA 91101, USA. For a city or region tag it can be the region alone. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationLat: Latitude of the tagged place, in decimal degrees. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged place, in decimal degrees. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the place the video is tagged at. Absent when the video has no location tag. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// PaidPartnership: Whether the video is labeled as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool  `json:"paidPartnership,omitempty"`
	Region          string `json:"region"`
	Saves           *int64 `json:"saves,omitempty"`
	Shares          int64  `json:"shares"`
	// SoundAuthor: Credited author of the sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// SoundURL: Audio file URL of the sound. Signed and short-lived, so keep the query string. Null when the serving source does not report it.
	SoundURL *string `json:"soundUrl,omitempty"`
	// URL: Canonical TikTok URL of the video. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokSearchPhotosInput is the request body for TikTok Photo Search (tiktok.search_photos).
type TiktokSearchPhotosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: How many posts to ask for per page (1-30, default 30). This is a request, not a cap: a page can hold more or fewer posts than this, depending on the source that serves it. Follow nextCursor for more.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSearchPhotosData is the data payload for TikTok Photo Search (tiktok.search_photos).
type TiktokSearchPhotosData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Photo-mode posts matching the keyword.
	Posts []TiktokSearchPhotosPost `json:"posts"`
}

// TiktokSearchPhotosPost is a generated object type.
type TiktokSearchPhotosPost struct {
	// Author: Handle of the account that posted the video, without the leading @. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorFollowers: The author's follower count at the time of the request. TikTok rounds this for large accounts.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: The author's display name, which is not the handle and can contain any characters.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorSecUID: The author's TikTok sec_uid. Pass it straight to tiktok.profile_reposts or tiktok.profile_playlists to pivot to that creator without a tiktok.profile lookup.
	AuthorSecUID *string `json:"authorSecUid,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id. Populated whenever the provider has data for the entity.
	AuthorUserID   *string `json:"authorUserId,omitempty"`
	AuthorVerified *bool   `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption  string `json:"caption"`
	Comments int64  `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: TikTok video id. Pass it to tiktok.video as id for the full record. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: The slideshow's images in order.
	Images []TiktokSearchPhotosPostImage `json:"images,omitempty"`
	Likes  int64                         `json:"likes"`
	// LocationName: Name of the place the post is tagged at, or null when it has no location tag.
	LocationName *string `json:"locationName,omitempty"`
	Saves        *int64  `json:"saves,omitempty"`
	Shares       int64   `json:"shares"`
	// SoundAuthor: Credited author of the sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the post uses. Pass it to tiktok.song or tiktok.song_videos as clipId.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// Title: The slideshow's own title, which TikTok stores separately from the caption. Absent when the creator set none.
	Title *string `json:"title,omitempty"`
	// URL: Canonical TikTok URL of the photo post. Populated whenever the provider has data for the entity.
	URL   *string `json:"url,omitempty"`
	Views int64   `json:"views"`
}

// TiktokSearchPhotosPostImage is a generated object type.
type TiktokSearchPhotosPostImage struct {
	Height *int64 `json:"height,omitempty"`
	// Image: Image URL. A signed, short-lived TikTok CDN URL - the query params are load-bearing, so keep the URL intact. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	Width *int64 `json:"width,omitempty"`
}

// TiktokSearchSuggestionsInput is the request body for TikTok Search Suggestions (tiktok.search_suggestions).
type TiktokSearchSuggestionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Seed keyword to expand.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSearchSuggestionsData is the data payload for TikTok Search Suggestions (tiktok.search_suggestions).
type TiktokSearchSuggestionsData struct {
	// Suggestions: Suggested searches, most relevant first.
	Suggestions []TiktokSearchSuggestionsSuggestion `json:"suggestions"`
}

// TiktokSearchSuggestionsSuggestion is a generated object type.
type TiktokSearchSuggestionsSuggestion struct {
	// Language: BCP-47 language code TikTok assigns the suggestion, e.g. en.
	Language *string `json:"language,omitempty"`
	// Score: TikTok's relative weight for the suggestion. Comparable within one response only; it is not a search volume.
	Score *float64 `json:"score,omitempty"`
	// Text: The suggested search term. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// TiktokSearchTopInput is the request body for TikTok Top Search (tiktok.search_top).
type TiktokSearchTopInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PublishTime: Time-frame filter: yesterday, this-week, this-month, last-3-months, last-6-months, all-time.
	PublishTime *string `json:"publishTime,omitempty"`
	// Query: Keyword to search for (e.g. "funny").
	Query string `json:"query"`
	// Region: 2-letter country code for the proxy location (e.g. US, GB, FR).
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `soundClipId` or `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a record that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order: relevance, most-liked, date-posted.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSearchTopData is the data payload for TikTok Top Search (tiktok.search_top).
type TiktokSearchTopData struct {
	// Items: Populated whenever the provider has data for the entity.
	Items []TiktokSearchTopItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of results, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// TiktokSearchTopItem is a generated object type.
type TiktokSearchTopItem struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorFollowers: The author's follower count at the time of the request. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption  string `json:"caption"`
	Comments int64  `json:"comments"`
	// ContentType: TikTok's own label for the post format, such as video, or null when the serving source does not report it.
	ContentType *string `json:"contentType"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Media duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the item's cover image. Signed and short-lived, so the query string is load-bearing and kept intact.
	Image  *string `json:"image,omitempty"`
	Likes  int64   `json:"likes"`
	Saves  *int64  `json:"saves,omitempty"`
	Shares int64   `json:"shares"`
	// SoundAuthor: Credited author of the sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Null when the serving source does not report it.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokSearchUsersInput is the request body for TikTok User Search (tiktok.search_users).
type TiktokSearchUsersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The keyword to search TikTok accounts for.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `secUid` or `bio`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a record that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSearchUsersData is the data payload for TikTok User Search (tiktok.search_users).
type TiktokSearchUsersData struct {
	// NextCursor: Opaque cursor for the next page of users, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Users: Populated whenever the provider has data for the entity.
	Users []TiktokSearchUsersUser `json:"users"`
}

// TiktokSearchUsersUser is a generated object type.
type TiktokSearchUsersUser struct {
	// AvatarURL: Account avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: Profile biography text. Null when the serving source does not report it.
	Bio       *string `json:"bio,omitempty"`
	Followers int64   `json:"followers"`
	Following int64   `json:"following"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// InstagramURL: Instagram profile the account links on TikTok. Null when it links none or the serving source does not report it.
	InstagramURL *string `json:"instagramUrl,omitempty"`
	// Likes: Total likes the account has received.
	Likes *int64 `json:"likes,omitempty"`
	// Nickname: Populated whenever the provider has data for the entity.
	Nickname string `json:"nickname"`
	// Region: Two-letter country code TikTok assigns the account. Null when the serving source does not report it.
	Region *string `json:"region,omitempty"`
	// SecUID: TikTok's sec_uid for the account. Pass it to tiktok.profile_reposts or tiktok.profile_playlists. Null when the serving source does not report it.
	SecUID *string `json:"secUid,omitempty"`
	// UserID: Populated whenever the provider has data for the entity.
	UserID string `json:"userId"`
	// Verified: Whether the account carries a TikTok verification badge.
	Verified *bool `json:"verified,omitempty"`
	// Videos: Number of videos the account has posted.
	Videos *int64 `json:"videos,omitempty"`
	// YoutubeURL: YouTube channel the account links on TikTok. Null when it links none or the serving source does not report it.
	YoutubeURL *string `json:"youtubeUrl,omitempty"`
}

// TiktokSongInput is the request body for TikTok Song (tiktok.song).
type TiktokSongInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ClipID: The clip identifier for the song, found in TikTok music URLs (e.g. 7439295283975702544).
	ClipID string `json:"clipId"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSongData is the data payload for TikTok Song (tiktok.song).
type TiktokSongData struct {
	// Album: Populated whenever the provider has data for the entity.
	Album string `json:"album"`
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// CoverURL: Populated whenever the provider has data for the entity.
	CoverURL string `json:"coverUrl"`
	// Duration: Populated whenever the provider has data for the entity.
	Duration   int64 `json:"duration"`
	IsOriginal bool  `json:"isOriginal"`
	// ShareURL: Populated whenever the provider has data for the entity.
	ShareURL string `json:"shareUrl"`
	// SongID: Populated whenever the provider has data for the entity.
	SongID string `json:"songId"`
	// Title: Populated whenever the provider has data for the entity.
	Title      string `json:"title"`
	VideoCount int64  `json:"videoCount"`
}

// TiktokSongVideosInput is the request body for TikTok Song Videos (tiktok.song_videos).
type TiktokSongVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ClipID: The song ID found in TikTok music URLs (e.g. 7439295283975702544).
	ClipID string `json:"clipId"`
	// Cursor: Pagination cursor for retrieving the next page of results.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `playCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokSongVideosData is the data payload for TikTok Song Videos (tiktok.song_videos).
type TiktokSongVideosData struct {
	HasMore int64 `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Populated whenever the provider has data for the entity.
	Videos []TiktokSongVideosVideo `json:"videos"`
}

// TiktokSongVideosVideo is a generated object type.
type TiktokSongVideosVideo struct {
	// AuthorHandle: Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CollectCount: Number of times the video was saved.
	CollectCount *int64 `json:"collectCount,omitempty"`
	CommentCount int64  `json:"commentCount"`
	CreateTime   int64  `json:"createTime"`
	Description  string `json:"description"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// Image: URL of the video's cover image. Signed and short-lived, so the query string is load-bearing and kept intact.
	Image      *string `json:"image,omitempty"`
	LikeCount  int64   `json:"likeCount"`
	PlayCount  int64   `json:"playCount"`
	ShareCount int64   `json:"shareCount"`
	// URL: Canonical TikTok URL of the video.
	URL *string `json:"url,omitempty"`
	// VideoID: Populated whenever the provider has data for the entity.
	VideoID string `json:"videoId"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// TiktokTopAdsSearchInput is the request body for TikTok Top Ads Search (tiktok.top_ads_search).
type TiktokTopAdsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of ads requested for this page, from 1 through 20 (default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Objective: Campaign objective filter. Omit it to search every objective.
	Objective *string `json:"objective,omitempty"`
	// Page: One-based provider page number (default 1).
	Page *int64 `json:"page,omitempty"`
	// PerformanceRank: Ad performance percentile bucket, where top_1_20 is the highest-performing 20 percent. Omit it to search every bucket.
	PerformanceRank *string `json:"performanceRank,omitempty"`
	// Period: Lookback period in days (default 180).
	Period *int64 `json:"period,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search in TikTok Creative Center top video ads.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokTopAdsSearchData is the data payload for TikTok Top Ads Search (tiktok.top_ads_search).
type TiktokTopAdsSearchData struct {
	// Ads: TikTok Creative Center top-ad records returned for this page. Populated whenever the provider has data for the entity.
	Ads []TiktokTopAdsSearchAd `json:"ads"`
	// HasMore: Whether TikTok Creative Center reports another page of matching ads. Populated whenever the provider has data for the entity.
	HasMore bool `json:"hasMore"`
	// Page: One-based page number reported by TikTok Creative Center. Populated whenever the provider has data for the entity.
	Page int64 `json:"page"`
	// PageSize: Page size reported by TikTok Creative Center. Populated whenever the provider has data for the entity.
	PageSize int64 `json:"pageSize"`
	// Total: Total number of matching top ads reported by TikTok Creative Center. Populated whenever the provider has data for the entity.
	Total int64 `json:"total"`
}

// TiktokTopAdsSearchAd is a generated object type.
type TiktokTopAdsSearchAd struct {
	// AdID: TikTok Creative Center ad material identifier. Populated whenever the provider has data for the entity.
	AdID string `json:"adId"`
	// AdTitle: Title or primary copy shown for the ad. Populated whenever the provider has data for the entity.
	AdTitle *string `json:"adTitle,omitempty"`
	// BrandName: Advertiser brand name when supplied by TikTok Creative Center. Populated whenever the provider has data for the entity.
	BrandName *string `json:"brandName,omitempty"`
	// Cost: TikTok Creative Center's relative cost ranking value for the ad. Populated whenever the provider has data for the entity.
	Cost *float64 `json:"cost,omitempty"`
	// Ctr: TikTok Creative Center's click-through rate value for the ad. Populated whenever the provider has data for the entity.
	Ctr *float64 `json:"ctr,omitempty"`
	// DurationSeconds: Video duration in seconds. Populated whenever the provider has data for the entity.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Height: Video height in pixels. Populated whenever the provider has data for the entity.
	Height *int64 `json:"height,omitempty"`
	// Image: Signed video cover image URL exactly as returned by TikTok Creative Center. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Industry: TikTok Creative Center industry classification key. Populated whenever the provider has data for the entity.
	Industry *string `json:"industry,omitempty"`
	// Likes: Number of likes reported for the ad. Populated whenever the provider has data for the entity.
	Likes *int64 `json:"likes,omitempty"`
	// Objective: TikTok Creative Center campaign objective key. Populated whenever the provider has data for the entity.
	Objective *string `json:"objective,omitempty"`
	// VideoURL: Signed 720p video asset URL exactly as returned by TikTok Creative Center. Populated whenever the provider has data for the entity.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Video width in pixels. Populated whenever the provider has data for the entity.
	Width *int64 `json:"width,omitempty"`
}

// TiktokTrendingFeedInput is the request body for TikTok Trending Feed (tiktok.trending_feed).
type TiktokTrendingFeedInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: 2-letter country code for the proxy location (e.g. "US").
	Region string `json:"region"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Trim: Set to true to return a simplified response.
	Trim *string `json:"trim,omitempty"`
}

// TiktokTrendingFeedData is the data payload for TikTok Trending Feed (tiktok.trending_feed).
type TiktokTrendingFeedData struct {
	// Videos: Populated whenever the provider has data for the entity.
	Videos []TiktokTrendingFeedVideo `json:"videos"`
}

// TiktokTrendingFeedVideo is a generated object type.
type TiktokTrendingFeedVideo struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	Caption      string  `json:"caption"`
	Comments     int64   `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover image. Signed and short-lived, so the query string is load-bearing and kept intact.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// Region: Populated whenever the provider has data for the entity.
	Region string `json:"region"`
	// Saves: Save count.
	Saves  *int64 `json:"saves,omitempty"`
	Shares int64  `json:"shares"`
	// SoundAuthor: Credited author of the sound. Populated whenever the provider has data for the entity.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Populated whenever the provider has data for the entity.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: Playable video URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	Views    int64   `json:"views"`
}

// TiktokTrendingHashtagsInput is the request body for TikTok Trending Hashtags (tiktok.trending_hashtags).
type TiktokTrendingHashtagsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Industry: Restrict the ranking to one industry. Omit for the all-industries board.
	Industry *string `json:"industry,omitempty"`
	// Limit: Maximum number of ranked hashtags to return, from 1 through 100 (default 3), counted from the top of the board.
	Limit *int64 `json:"limit,omitempty"`
	// Period: Lookback window in days that the ranking and the popularity curve cover (default 7).
	Period *int64 `json:"period,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Two-letter country code of the market whose hashtag ranking to read (default US). Each market is ranked independently, so US and DE return different boards.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `industryIds`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a hashtag that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokTrendingHashtagsData is the data payload for TikTok Trending Hashtags (tiktok.trending_hashtags).
type TiktokTrendingHashtagsData struct {
	// Items: Hashtags in the market's own ranking order, best first. Populated whenever the provider has data for the entity.
	Items []TiktokTrendingHashtagsItem `json:"items"`
}

// TiktokTrendingHashtagsItem is a generated object type.
type TiktokTrendingHashtagsItem struct {
	// Hashtag: Hashtag name without the leading #. Populated whenever the provider has data for the entity.
	Hashtag string `json:"hashtag"`
	// HashtagID: Stable TikTok hashtag identifier. Populated whenever the provider has data for the entity.
	HashtagID string `json:"hashtagId"`
	// IndustryIDs: TikTok industry identifiers the hashtag is classified under, matching the ids behind the `industry` input. Empty when TikTok classifies the hashtag under none.
	IndustryIDs []int64 `json:"industryIds,omitempty"`
	// Popularity: Daily popularity curve across the requested period, oldest first. Values are normalized 0-100 within this hashtag's own window, where 100 is its peak day, so they compare days of one hashtag rather than two hashtags. Populated whenever the provider has data for the entity.
	Popularity []TiktokTrendingHashtagsItemPopularity `json:"popularity,omitempty"`
	// Posts: Number of videos published with the hashtag during the period. Populated whenever the provider has data for the entity.
	Posts *int64 `json:"posts,omitempty"`
	// Rank: One-based position in this market's ranking for the requested period. Populated whenever the provider has data for the entity.
	Rank int64 `json:"rank"`
	// TopCreators: Creators TikTok surfaces as leading the hashtag, in its own order.
	TopCreators []TiktokTrendingHashtagsItemTopCreator `json:"topCreators,omitempty"`
	// Views: Total video views the hashtag drew during the period. Populated whenever the provider has data for the entity.
	Views *int64 `json:"views,omitempty"`
}

// TiktokTrendingHashtagsItemPopularity is a generated object type.
type TiktokTrendingHashtagsItemPopularity struct {
	// AtUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AtUtc float64 `json:"atUtc"`
	// Value: Normalized popularity for that day, 0 through 100.
	Value float64 `json:"value"`
}

// TiktokTrendingHashtagsItemTopCreator is a generated object type.
type TiktokTrendingHashtagsItemTopCreator struct {
	// CountryCode: Two-letter country code TikTok reports for the creator.
	CountryCode *string `json:"countryCode,omitempty"`
	// Followers: Creator's follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Handle: Creator's TikTok username without the leading @.
	Handle *string `json:"handle,omitempty"`
	// Image: Creator's avatar image URL.
	Image *string `json:"image,omitempty"`
	// Nickname: Creator's display name.
	Nickname *string `json:"nickname,omitempty"`
	// Rank: One-based position among the hashtag's top creators.
	Rank *int64 `json:"rank,omitempty"`
	// UserID: Creator's stable TikTok user id.
	UserID *string `json:"userId,omitempty"`
}

// TiktokUserStoriesInput is the request body for TikTok User Stories (tiktok.user_stories).
type TiktokUserStoriesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok username, without the @ (e.g. "jasonderulo").
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `expiresUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a story that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokUserStoriesData is the data payload for TikTok User Stories (tiktok.user_stories).
type TiktokUserStoriesData struct {
	// HasMore: True when TikTok reports more active stories than the ones returned; they cannot be fetched with another call.
	HasMore *bool `json:"hasMore,omitempty"`
	// Stories: The account's active public stories, up to 20, oldest first. Populated whenever the provider has data for the entity.
	Stories []TiktokUserStoriesStorie `json:"stories"`
	// TotalCount: How many active stories TikTok reports for the account, which can exceed the stories returned. Null when this source does not report it.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// TiktokUserStoriesStorie is a generated object type.
type TiktokUserStoriesStorie struct {
	// AuthorHandle: Author's TikTok handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so keep the query string.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge. Null when this source does not report it.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Caption text; usually empty on stories.
	Caption *string `json:"caption,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Video length in seconds; 0 for a photo story.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ExpiresUtc: When the story stops being visible. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when this source does not report it.
	ExpiresUtc *float64 `json:"expiresUtc,omitempty"`
	// ID: Story (video or photo post) id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Cover image URL. Signed and short-lived, so keep the query string. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ImageURLs: Photo URLs for a photo story; empty for a video story. Signed and short-lived.
	ImageURLs []string `json:"imageUrls,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Photos: The photos of a photo story with their pixel dimensions; empty for a video story. Null when this source does not report dimensions; imageUrls still lists the photos.
	Photos []TiktokUserStoriesStoriePhoto `json:"photos,omitempty"`
	// Reposts: Repost count. Null when this source does not report it.
	Reposts *int64 `json:"reposts,omitempty"`
	// Saves: Save (favorite) count.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// SoundAuthor: Credited author of the sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the story uses. Pass it to tiktok.song or tiktok.song_videos as clipId.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound the story uses; null when it has none.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// SoundURL: Audio file URL of the sound. Signed and short-lived, so keep the query string.
	SoundURL *string `json:"soundUrl,omitempty"`
	// URL: The story on tiktok.com. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL for a video story; null for a photo story. Signed and short-lived, so keep the query string.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Play count.
	Views *int64 `json:"views,omitempty"`
}

// TiktokUserStoriesStoriePhoto is a generated object type.
type TiktokUserStoriesStoriePhoto struct {
	// Height: Photo height in pixels.
	Height *int64 `json:"height,omitempty"`
	// URL: Photo URL. Signed and short-lived, so keep the query string.
	URL *string `json:"url,omitempty"`
	// Width: Photo width in pixels.
	Width *int64 `json:"width,omitempty"`
}

// TiktokVideoInput is the request body for TikTok Video (tiktok.video).
type TiktokVideoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: TikTok video ID, the numeric run at the end of a video URL. Use it when a listing SKU handed you an id and no URL.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `views`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. A source that returns only a rounded or shortened value for a field does not count as returning it.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full TikTok video URL.
	URL *string `json:"url,omitempty"`
}

// TiktokVideoData is the data payload for TikTok Video (tiktok.video).
type TiktokVideoData struct {
	// AuthorFollowers: The author's follower count at the time of the request. Some sources round large counts; name `authorFollowers` in requireFields to be served only by a source that returns the exact count. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorHandle: Author's TikTok handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge. Null when the serving source does not report it.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// Comments: Number of comments. Some sources round large counts (48.5K instead of 48,536); name `comments` in requireFields to be served only by a source that returns the exact count.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video's cover/thumbnail image. A signed, short-lived TikTok CDN URL (typically expires within about a day; query params are load-bearing and kept intact), often served as HEIC rather than JPEG, so fetch it promptly and transcode if you need broad browser support. Absent when the upstream provides no cover.
	Image *string `json:"image,omitempty"`
	// Likes: Number of likes. Some sources round large counts (2.9M instead of 2,884,604); name `likes` in requireFields to be served only by a source that returns the exact count.
	Likes  int64  `json:"likes"`
	Region string `json:"region"`
	Saves  int64  `json:"saves"`
	// SdVideoURL: Standard-resolution H.264 video URL without the watermark (often 720p), playable in every browser; the same file as videoUrl when the source has no higher-resolution file. Signed and short-lived, so the query string is load-bearing and kept intact.
	SdVideoURL *string `json:"sdVideoUrl,omitempty"`
	// Shares: Number of shares. Some sources round large counts (35.9K instead of 35,923); name `shares` in requireFields to be served only by a source that returns the exact count.
	Shares int64 `json:"shares"`
	// SoundAuthor: Credited author of the sound. Populated whenever the provider has data for the entity.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Populated whenever the provider has data for the entity.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Canonical TikTok URL of the video.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL without the watermark, at the highest resolution the source has: often 1080p and often encoded as H.265 (HEVC), which some browsers such as Firefox cannot play; use sdVideoUrl for those. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Number of plays. Some sources round large counts (32.7M instead of 32,736,400); name `views` in requireFields to be served only by a source that returns the exact count.
	Views int64 `json:"views"`
}

// TiktokVideoAnalyticsInput is the request body for TikTok Video Analytics (tiktok.video_analytics).
type TiktokVideoAnalyticsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: TikTok video ID, the long number at the end of a video URL. Use it when you have the video ID but no URL.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full TikTok video URL.
	URL *string `json:"url,omitempty"`
}

// TiktokVideoAnalyticsData is the data payload for TikTok Video Analytics (tiktok.video_analytics).
type TiktokVideoAnalyticsData struct {
	// Comments: Lifetime number of comments.
	Comments *int64 `json:"comments,omitempty"`
	// CommentsTimeline: Comments gained in each interval of the post's first 14 days, oldest first: one point per hour while the post is young, one per day after that (see `interval`). A point's value is the change in that interval, so it can be negative when people take back more than they add. Points are evenly spaced at the interval; a point's value is null when TikTok reported no figure for that interval. Empty when TikTok publishes no timeline, as for posts older than 14 days.
	CommentsTimeline []TiktokVideoAnalyticsCommentsTimeline `json:"commentsTimeline"`
	// ID: TikTok video ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Interval: Spacing of the timeline points: `hour` while the post is young, `day` after that. Null when TikTok publishes no timeline.
	Interval *string `json:"interval"`
	// Likes: Lifetime number of likes.
	Likes *int64 `json:"likes,omitempty"`
	// LikesTimeline: Likes gained in each interval of the post's first 14 days, oldest first: one point per hour while the post is young, one per day after that (see `interval`). A point's value is the change in that interval, so it can be negative when people take back more than they add. Points are evenly spaced at the interval; a point's value is null when TikTok reported no figure for that interval. Empty when TikTok publishes no timeline, as for posts older than 14 days.
	LikesTimeline []TiktokVideoAnalyticsLikesTimeline `json:"likesTimeline"`
	// Saves: Lifetime number of times the video was saved to favorites.
	Saves *int64 `json:"saves,omitempty"`
	// SavesTimeline: Saves gained in each interval of the post's first 14 days, oldest first: one point per hour while the post is young, one per day after that (see `interval`). A point's value is the change in that interval, so it can be negative when people take back more than they add. Points are evenly spaced at the interval; a point's value is null when TikTok reported no figure for that interval. Empty when TikTok publishes no timeline, as for posts older than 14 days.
	SavesTimeline []TiktokVideoAnalyticsSavesTimeline `json:"savesTimeline"`
	// Summary: TikTok's one-line overview of how the post performed, for example that it drew more comments per view than most posts. Absent when TikTok gives none.
	Summary *string `json:"summary,omitempty"`
	// Views: Lifetime number of plays. Populated whenever the provider has data for the entity.
	Views int64 `json:"views"`
	// ViewsTimeline: Views gained in each interval of the post's first 14 days, oldest first: one point per hour while the post is young, one per day after that (see `interval`). A point's value is the change in that interval, so it can be negative when people take back more than they add. Points are evenly spaced at the interval; a point's value is null when TikTok reported no figure for that interval. Empty when TikTok publishes no timeline, as for posts older than 14 days.
	ViewsTimeline []TiktokVideoAnalyticsViewsTimeline `json:"viewsTimeline"`
}

// TiktokVideoAnalyticsCommentsTimeline is a generated object type.
type TiktokVideoAnalyticsCommentsTimeline struct {
	// AtUtc: Start of the interval. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AtUtc float64 `json:"atUtc"`
	// Value: Comments gained in that interval; negative when more were taken back than added. Null when TikTok reported no figure for that interval.
	Value *int64 `json:"value"`
}

// TiktokVideoAnalyticsLikesTimeline is a generated object type.
type TiktokVideoAnalyticsLikesTimeline struct {
	// AtUtc: Start of the interval. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AtUtc float64 `json:"atUtc"`
	// Value: Likes gained in that interval; negative when more were taken back than added. Null when TikTok reported no figure for that interval.
	Value *int64 `json:"value"`
}

// TiktokVideoAnalyticsSavesTimeline is a generated object type.
type TiktokVideoAnalyticsSavesTimeline struct {
	// AtUtc: Start of the interval. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AtUtc float64 `json:"atUtc"`
	// Value: Saves gained in that interval; negative when more were taken back than added. Null when TikTok reported no figure for that interval.
	Value *int64 `json:"value"`
}

// TiktokVideoAnalyticsViewsTimeline is a generated object type.
type TiktokVideoAnalyticsViewsTimeline struct {
	// AtUtc: Start of the interval. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AtUtc float64 `json:"atUtc"`
	// Value: Views gained in that interval; negative when more were taken back than added. Null when TikTok reported no figure for that interval.
	Value *int64 `json:"value"`
}

// TiktokVideoCommentsInput is the request body for TikTok Video Comments (tiktok.video_comments).
type TiktokVideoCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorUserId` or `language`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a comment that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok post URL on tiktok.com: a video or photo post (https://www.tiktok.com/@<user>/video/<id> or /photo/<id>) or a vm.tiktok.com or vt.tiktok.com short link. A profile link (https://www.tiktok.com/@<user>), a video file link (tiktokcdn.com) or a link to any other site is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// TiktokVideoCommentsData is the data payload for TikTok Video Comments (tiktok.video_comments).
type TiktokVideoCommentsData struct {
	Comments []TiktokVideoCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// TiktokVideoCommentsComment is a generated object type.
type TiktokVideoCommentsComment struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorImage: Comment author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Comment author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorRegion: Two-letter country code TikTok assigns the commenter's account, such as PH. Null when the serving source does not report it.
	AuthorRegion *string `json:"authorRegion,omitempty"`
	// AuthorUserID: Comment author's numeric TikTok user id. Null when the serving source does not report it.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Images attached to the comment, as URLs. Signed and short-lived, so keep the query string. Empty when the comment has none. Null when the serving source does not report it.
	Images []string `json:"images,omitempty"`
	// Language: Language TikTok detected for the comment text, as a code such as en. Null when the serving source does not report it.
	Language *string `json:"language,omitempty"`
	Likes    int64   `json:"likes"`
	Replies  int64   `json:"replies"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// VideoID: Identifier of the video the comment belongs to.
	VideoID *string `json:"videoId,omitempty"`
}

// TiktokVideoDownloadInput is the request body for TikTok Video Download (tiktok.video_download).
type TiktokVideoDownloadInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `height` or `width`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full TikTok video URL. Share links and tracking query params are fine.
	URL string `json:"url"`
}

// TiktokVideoDownloadData is the data payload for TikTok Video Download (tiktok.video_download).
type TiktokVideoDownloadData struct {
	// AuthorFollowers: The author's follower count at the time of the request. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorHandle: Author's TikTok handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Author's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUserID: Author's numeric TikTok user id.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account carries a TikTok verification badge. Null when the serving source does not report it.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Post caption.
	Caption *string `json:"caption,omitempty"`
	// Comments: Number of comments. Some sources round large counts (48.5K instead of 48,536); name `comments` in requireFields to be served only by a source that returns the exact count. Absent when the serving source does not report it.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Downloads: Number of times the video was downloaded. Null when the serving source does not report it.
	Downloads *int64 `json:"downloads,omitempty"`
	// DurationSeconds: Length of the video in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Hashtags: Hashtags carried in the caption, without the leading #. Empty when the post uses none; @-mentions are excluded.
	Hashtags []string `json:"hashtags,omitempty"`
	// Height: Pixel height of the file in videoUrl.
	Height *int64 `json:"height,omitempty"`
	// ID: TikTok video id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Cover image for the video. A signed, short-lived TikTok CDN URL, often served as HEIC rather than JPEG, so fetch it promptly and transcode if you need broad browser support.
	Image *string `json:"image,omitempty"`
	// Likes: Number of likes. Some sources round large counts (2.9M instead of 2,884,604); name `likes` in requireFields to be served only by a source that returns the exact count. Absent when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// PaidPartnership: Whether the video is labeled as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// Region: Two-letter region code the video was published from.
	Region *string `json:"region,omitempty"`
	// Saves: Number of times the video was saved to favorites. Absent when the serving source does not report it.
	Saves *int64 `json:"saves,omitempty"`
	// SdVideoURL: Standard-resolution H.264 MP4 without the watermark (often 720p), playable in every browser; the same file as videoUrl when the source has no higher-resolution file. On a photo-mode post, the post's music. Signed and short-lived on the same terms as videoUrl.
	SdVideoURL *string `json:"sdVideoUrl,omitempty"`
	// Shares: Number of shares. Some sources round large counts (35.9K instead of 35,923); name `shares` in requireFields to be served only by a source that returns the exact count. Absent when the serving source does not report it.
	Shares *int64 `json:"shares,omitempty"`
	// SoundAuthor: Credited author of the sound. Populated whenever the provider has data for the entity.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundClipID: Id of the sound the video uses. Pass it to tiktok.song or tiktok.song_videos as clipId. Populated whenever the provider has data for the entity.
	SoundClipID *string `json:"soundClipId,omitempty"`
	// SoundTitle: Name of the sound. "original sound" means the creator's own audio rather than a licensed track. Some sources answer in another language ("原声" for original sound). Populated whenever the provider has data for the entity.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// SoundURL: Audio file URL of the sound. Signed and short-lived, so keep the query string. Null when the serving source does not report it.
	SoundURL *string `json:"soundUrl,omitempty"`
	// URL: Canonical TikTok URL of the video.
	URL *string `json:"url,omitempty"`
	// VideoURL: Direct MP4 without the TikTok watermark or handle overlay, at the highest resolution the source has: often 1080p and often encoded as H.265 (HEVC), which some browsers such as Firefox cannot play; use sdVideoUrl for those. On a photo-mode post it is the post's music, an audio file (MP4 or MP3), not a video. A signed, short-lived TikTok CDN URL, so fetch it promptly; the query params are the signature and must be kept intact. Send no cookies with the request - a tt_chain_token cookie makes the CDN answer 403. Still returned when the creator has turned off downloads: it is then the clean file TikTok streams for playback. Populated whenever the provider has data for the entity.
	VideoURL string `json:"videoUrl"`
	// Views: Number of plays. Some sources round large counts (32.7M instead of 32,736,400); name `views` in requireFields to be served only by a source that returns the exact count. Absent when the serving source does not report it.
	Views *int64 `json:"views,omitempty"`
	// WatermarkedURL: Direct MP4 carrying TikTok's watermark and the creator's handle, the same file TikTok's own save button produces. Signed and short-lived on the same terms as videoUrl. Absent when the creator has turned off downloads, because TikTok then publishes no watermarked file. Usually absent on a photo-mode post.
	WatermarkedURL *string `json:"watermarkedUrl,omitempty"`
	// Width: Pixel width of the file in videoUrl.
	Width *int64 `json:"width,omitempty"`
}

// TiktokVideoTranscriptInput is the request body for TikTok Video Transcript (native captions) (tiktok.video_transcript).
type TiktokVideoTranscriptInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `language`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok video URL on tiktok.com: a video or photo post (https://www.tiktok.com/@<user>/video/<id> or /photo/<id>) or a vm.tiktok.com, vt.tiktok.com or tiktok.com/t/ share link. A profile link (https://www.tiktok.com/@<user>), a /@<user>/<id> link without /video/ (TikTok sends it to the For You feed, not a video), a video file link (tiktokcdn.com) or a link to any other site is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// TiktokVideoTranscriptData is the data payload for TikTok Video Transcript (native captions) (tiktok.video_transcript).
type TiktokVideoTranscriptData struct {
	// ID: TikTok video id the transcript belongs to.
	ID *string `json:"id,omitempty"`
	// Language: Language of the caption track, or null when the serving source does not report it.
	Language *string `json:"language,omitempty"`
	// Transcript: Populated whenever the provider has data for the entity.
	Transcript string `json:"transcript"`
	// URL: Canonical TikTok URL of the video.
	URL *string `json:"url,omitempty"`
}

// TiktokVideoTranscriptFullInput is the request body for TikTok Video Transcript (AnyAPI speech to text) (tiktok.video_transcript_full).
type TiktokVideoTranscriptFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// HostVideo: Also store the video and return a hosted MP4 link that plays without TikTok's signed CDN URL. Charged as an extra on top of the transcript.
	HostVideo *bool `json:"hostVideo,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok video URL (e.g. "https://www.tiktok.com/@user/video/1234567890").
	URL string `json:"url"`
	// WordTimestamps: Return per-word timings inside each segment. Words carry timings only; the recognizer scores a phrase rather than a word, so there is no per-word confidence to report.
	WordTimestamps *bool `json:"wordTimestamps,omitempty"`
}

// TiktokVideoTranscriptFullData is the data payload for TikTok Video Transcript (AnyAPI speech to text) (tiktok.video_transcript_full).
type TiktokVideoTranscriptFullData struct {
	// Bytes: Size of the hosted MP4 in bytes.
	Bytes *int64 `json:"bytes,omitempty"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ExpiresUtc: When the hosted link stops working. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	ExpiresUtc *float64 `json:"expiresUtc,omitempty"`
	// HostedURL: Hosted MP4 link, returned only when the request set hostVideo. It plays without TikTok's signed CDN URL and without any cookie, and it stops working at expiresUtc.
	HostedURL *string `json:"hostedUrl,omitempty"`
	// ID: TikTok video id.
	ID *string `json:"id,omitempty"`
	// Language: Detected spoken language of the audio (BCP-47 style code, e.g. "en").
	Language *string `json:"language,omitempty"`
	// OwnerUsername: Creator handle, without the leading @.
	OwnerUsername *string `json:"ownerUsername,omitempty"`
	// Segments: Timed transcript segments in playback order, one per sentence, so a segment locates a specific line in the video rather than a whole speaker turn. Populated whenever the provider has data for the entity.
	Segments []TiktokVideoTranscriptFullSegment `json:"segments,omitempty"`
	// Source: How the text was produced. "audio_asr" means the words come from speech recognition over the video's audio, never from a caption track TikTok published - for TikTok's own captions, use tiktok.video_transcript. "transcript_unavailable" means recognition did not complete for this video, so the transcript is empty for that reason rather than because the video has no speech in it; the rest of the record is still what we resolved, and no audio time is charged. "no_audio" means there was nothing to listen to: the video has no audio track, or the post has no video. The transcript is empty because that is the answer, the rest of the record is still what we resolved, and only the request price is charged, with no audio time. Populated whenever the provider has data for the entity.
	Source string `json:"source"`
	// ThumbnailURL: Cover image for the video. A signed, short-lived TikTok CDN URL, often served as HEIC rather than JPEG, so fetch it promptly and transcode if you need broad browser support.
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	// Transcript: Full spoken-word transcript, recognized from the video's audio track. Populated whenever the provider has data for the entity.
	Transcript string `json:"transcript"`
	// URL: Canonical URL of the video this transcript came from.
	URL *string `json:"url,omitempty"`
}

// TiktokVideoTranscriptFullSegment is a generated object type.
type TiktokVideoTranscriptFullSegment struct {
	// EndSeconds: Segment end offset in seconds, taken from the last word it contains.
	EndSeconds float64 `json:"endSeconds"`
	// Language: Detected language for this segment.
	Language *string `json:"language,omitempty"`
	// Speaker: Speaker label for this segment, stable within one response and meaningless across responses. Telling voices apart is a guess, not an identification, and the label is not a name.
	Speaker *string `json:"speaker,omitempty"`
	// StartSeconds: Segment start offset in seconds, taken from the first word it contains.
	StartSeconds float64 `json:"startSeconds"`
	// Text: Text of this segment.
	Text string `json:"text"`
	// Words: Per-word timings for this segment, returned only when the request set wordTimestamps. Words carry no confidence score: the recognizer scores a phrase rather than a word.
	Words []TiktokVideoTranscriptFullSegmentWord `json:"words,omitempty"`
}

// TiktokVideoTranscriptFullSegmentWord is a generated object type.
type TiktokVideoTranscriptFullSegmentWord struct {
	// EndSeconds: Word end offset in seconds.
	EndSeconds *float64 `json:"endSeconds,omitempty"`
	// StartSeconds: Word start offset in seconds.
	StartSeconds *float64 `json:"startSeconds,omitempty"`
	// Text: The recognized word, in display form with its own punctuation.
	Text string `json:"text"`
}

// TiktokNamespace exposes typed methods for the tiktok platform.
type TiktokNamespace struct {
	client *Client
}

// AdLibraryAd calls TikTok Ad Library Ad (slug "tiktok.ad_library_ad").
//
// Fetch full details for a single TikTok ad (brand, title, spend, CTR, objectives, landing page, and video info).
func (n *TiktokNamespace) AdLibraryAd(ctx context.Context, input TiktokAdLibraryAdInput, opts ...RequestOption) (*RunResult[TiktokAdLibraryAdData], error) {
	return runTyped[TiktokAdLibraryAdData](ctx, n.client, "tiktok.ad_library_ad", input, opts...)
}

// AdLibrarySearch calls TikTok Ad Library Search (slug "tiktok.ad_library_search").
//
// Search TikTok's public Ads Library by keyword or advertiser (advertiser, title, audience band, run dates, library link, and video).
func (n *TiktokNamespace) AdLibrarySearch(ctx context.Context, input TiktokAdLibrarySearchInput, opts ...RequestOption) (*RunResult[TiktokAdLibrarySearchData], error) {
	return runTyped[TiktokAdLibrarySearchData](ctx, n.client, "tiktok.ad_library_search", input, opts...)
}

// IterAdLibrarySearch iterates items across pages for TikTok Ad Library Search (slug "tiktok.ad_library_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok's public Ads Library by keyword or advertiser (advertiser, title, audience band, run dates, library link, and video).
func (n *TiktokNamespace) IterAdLibrarySearch(ctx context.Context, input TiktokAdLibrarySearchInput, opts ...RequestOption) *Paginator[TiktokAdLibrarySearchAd, TiktokAdLibrarySearchData] {
	return newPaginator[TiktokAdLibrarySearchAd, TiktokAdLibrarySearchData](n.client, "tiktok.ad_library_search", input, "ads", "nextCursor", opts...)
}

// AdTransparencySearch calls TikTok Ad Transparency Search (slug "tiktok.ad_transparency_search").
//
// Search TikTok's EU Commercial Content Library by keyword or advertiser ID.
func (n *TiktokNamespace) AdTransparencySearch(ctx context.Context, input TiktokAdTransparencySearchInput, opts ...RequestOption) (*RunResult[TiktokAdTransparencySearchData], error) {
	return runTyped[TiktokAdTransparencySearchData](ctx, n.client, "tiktok.ad_transparency_search", input, opts...)
}

// IterAdTransparencySearch iterates items across pages for TikTok Ad Transparency Search (slug "tiktok.ad_transparency_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok's EU Commercial Content Library by keyword or advertiser ID.
func (n *TiktokNamespace) IterAdTransparencySearch(ctx context.Context, input TiktokAdTransparencySearchInput, opts ...RequestOption) *Paginator[TiktokAdTransparencySearchAd, TiktokAdTransparencySearchData] {
	return newPaginator[TiktokAdTransparencySearchAd, TiktokAdTransparencySearchData](n.client, "tiktok.ad_transparency_search", input, "ads", "nextCursor", opts...)
}

// AudienceDemographics calls TikTok Audience Demographics (slug "tiktok.audience_demographics").
//
// Get the audience country breakdown (follower count and share per country) for a TikTok creator by handle.
func (n *TiktokNamespace) AudienceDemographics(ctx context.Context, input TiktokAudienceDemographicsInput, opts ...RequestOption) (*RunResult[TiktokAudienceDemographicsData], error) {
	return runTyped[TiktokAudienceDemographicsData](ctx, n.client, "tiktok.audience_demographics", input, opts...)
}

// CommentReplies calls TikTok Comment Replies (slug "tiktok.comment_replies").
//
// List the replies to a TikTok comment with cursor pagination (text, author, likes).
func (n *TiktokNamespace) CommentReplies(ctx context.Context, input TiktokCommentRepliesInput, opts ...RequestOption) (*RunResult[TiktokCommentRepliesData], error) {
	return runTyped[TiktokCommentRepliesData](ctx, n.client, "tiktok.comment_replies", input, opts...)
}

// IterCommentReplies iterates items across pages for TikTok Comment Replies (slug "tiktok.comment_replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the replies to a TikTok comment with cursor pagination (text, author, likes).
func (n *TiktokNamespace) IterCommentReplies(ctx context.Context, input TiktokCommentRepliesInput, opts ...RequestOption) *Paginator[TiktokCommentRepliesComment, TiktokCommentRepliesData] {
	return newPaginator[TiktokCommentRepliesComment, TiktokCommentRepliesData](n.client, "tiktok.comment_replies", input, "comments", "nextCursor", opts...)
}

// Followers calls TikTok Followers (slug "tiktok.followers").
//
// List the followers of a TikTok account by username, returning each follower's profile basics.
func (n *TiktokNamespace) Followers(ctx context.Context, input TiktokFollowersInput, opts ...RequestOption) (*RunResult[TiktokFollowersData], error) {
	return runTyped[TiktokFollowersData](ctx, n.client, "tiktok.followers", input, opts...)
}

// IterFollowers iterates items across pages for TikTok Followers (slug "tiktok.followers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the followers of a TikTok account by username, returning each follower's profile basics.
func (n *TiktokNamespace) IterFollowers(ctx context.Context, input TiktokFollowersInput, opts ...RequestOption) *Paginator[TiktokFollowersFollower, TiktokFollowersData] {
	return newPaginator[TiktokFollowersFollower, TiktokFollowersData](n.client, "tiktok.followers", input, "followers", "nextCursor", opts...)
}

// Following calls TikTok Following (slug "tiktok.following").
//
// List the accounts a TikTok user follows (handle, display name, follower count, bio) by username.
func (n *TiktokNamespace) Following(ctx context.Context, input TiktokFollowingInput, opts ...RequestOption) (*RunResult[TiktokFollowingData], error) {
	return runTyped[TiktokFollowingData](ctx, n.client, "tiktok.following", input, opts...)
}

// IterFollowing iterates items across pages for TikTok Following (slug "tiktok.following").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts a TikTok user follows (handle, display name, follower count, bio) by username.
func (n *TiktokNamespace) IterFollowing(ctx context.Context, input TiktokFollowingInput, opts ...RequestOption) *Paginator[TiktokFollowingFollowing, TiktokFollowingData] {
	return newPaginator[TiktokFollowingFollowing, TiktokFollowingData](n.client, "tiktok.following", input, "following", "nextCursor", opts...)
}

// HashtagVideos calls TikTok Hashtag Videos (slug "tiktok.hashtag_videos").
//
// List recent TikTok videos for a hashtag (creator, caption, views, likes, shares).
func (n *TiktokNamespace) HashtagVideos(ctx context.Context, input TiktokHashtagVideosInput, opts ...RequestOption) (*RunResult[TiktokHashtagVideosData], error) {
	return runTyped[TiktokHashtagVideosData](ctx, n.client, "tiktok.hashtag_videos", input, opts...)
}

// IterHashtagVideos iterates items across pages for TikTok Hashtag Videos (slug "tiktok.hashtag_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List recent TikTok videos for a hashtag (creator, caption, views, likes, shares).
func (n *TiktokNamespace) IterHashtagVideos(ctx context.Context, input TiktokHashtagVideosInput, opts ...RequestOption) *Paginator[TiktokHashtagVideosItem, TiktokHashtagVideosData] {
	return newPaginator[TiktokHashtagVideosItem, TiktokHashtagVideosData](n.client, "tiktok.hashtag_videos", input, "items", "nextCursor", opts...)
}

// Live calls TikTok Live (slug "tiktok.live").
//
// Check whether a TikTok creator is live and get the current live room (title, viewers, start time) by handle.
func (n *TiktokNamespace) Live(ctx context.Context, input TiktokLiveInput, opts ...RequestOption) (*RunResult[TiktokLiveData], error) {
	return runTyped[TiktokLiveData](ctx, n.client, "tiktok.live", input, opts...)
}

// Photos calls TikTok Photos (slug "tiktok.photos").
//
// Get every image in a TikTok photo-mode (slideshow) post by URL, in order, with pixel dimensions. Every image comes without TikTok's watermark, and the watermarked version of each is included too when the serving source has it. Videos carry no images - use tiktok.video_download for those.
func (n *TiktokNamespace) Photos(ctx context.Context, input TiktokPhotosInput, opts ...RequestOption) (*RunResult[TiktokPhotosData], error) {
	return runTyped[TiktokPhotosData](ctx, n.client, "tiktok.photos", input, opts...)
}

// PlaylistVideos calls TikTok Playlist Videos (slug "tiktok.playlist_videos").
//
// List the videos inside one TikTok playlist by playlist URL or id, in playlist order, with view, like and comment counts.
func (n *TiktokNamespace) PlaylistVideos(ctx context.Context, input TiktokPlaylistVideosInput, opts ...RequestOption) (*RunResult[TiktokPlaylistVideosData], error) {
	return runTyped[TiktokPlaylistVideosData](ctx, n.client, "tiktok.playlist_videos", input, opts...)
}

// IterPlaylistVideos iterates items across pages for TikTok Playlist Videos (slug "tiktok.playlist_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the videos inside one TikTok playlist by playlist URL or id, in playlist order, with view, like and comment counts.
func (n *TiktokNamespace) IterPlaylistVideos(ctx context.Context, input TiktokPlaylistVideosInput, opts ...RequestOption) *Paginator[TiktokPlaylistVideosVideo, TiktokPlaylistVideosData] {
	return newPaginator[TiktokPlaylistVideosVideo, TiktokPlaylistVideosData](n.client, "tiktok.playlist_videos", input, "videos", "nextCursor", opts...)
}

// Profile calls TikTok Profile (slug "tiktok.profile").
//
// Get a TikTok profile and user info by username: followers, following, likes, video count, bio, and verified status for any public account.
func (n *TiktokNamespace) Profile(ctx context.Context, input TiktokProfileInput, opts ...RequestOption) (*RunResult[TiktokProfileData], error) {
	return runTyped[TiktokProfileData](ctx, n.client, "tiktok.profile", input, opts...)
}

// ProfileContact calls TikTok Profile Contact Info (slug "tiktok.profile_contact").
//
// Find the public contact email behind a TikTok creator's profile: the address written into the bio plus any published on the site the profile links to, each labelled with where it came from. Returns the creator's profile stats and linked social accounts alongside.
func (n *TiktokNamespace) ProfileContact(ctx context.Context, input TiktokProfileContactInput, opts ...RequestOption) (*RunResult[TiktokProfileContactData], error) {
	return runTyped[TiktokProfileContactData](ctx, n.client, "tiktok.profile_contact", input, opts...)
}

// ProfilePlaylists calls TikTok Profile Playlists (slug "tiktok.profile_playlists").
//
// List the playlists a TikTok creator has published on their profile, with each playlist's name, video count and cover image.
func (n *TiktokNamespace) ProfilePlaylists(ctx context.Context, input TiktokProfilePlaylistsInput, opts ...RequestOption) (*RunResult[TiktokProfilePlaylistsData], error) {
	return runTyped[TiktokProfilePlaylistsData](ctx, n.client, "tiktok.profile_playlists", input, opts...)
}

// IterProfilePlaylists iterates items across pages for TikTok Profile Playlists (slug "tiktok.profile_playlists").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the playlists a TikTok creator has published on their profile, with each playlist's name, video count and cover image.
func (n *TiktokNamespace) IterProfilePlaylists(ctx context.Context, input TiktokProfilePlaylistsInput, opts ...RequestOption) *Paginator[TiktokProfilePlaylistsPlaylist, TiktokProfilePlaylistsData] {
	return newPaginator[TiktokProfilePlaylistsPlaylist, TiktokProfilePlaylistsData](n.client, "tiktok.profile_playlists", input, "playlists", "nextCursor", opts...)
}

// ProfileRegion calls TikTok Profile Region (slug "tiktok.profile_region").
//
// Resolve the home region (country) of a TikTok creator by handle.
func (n *TiktokNamespace) ProfileRegion(ctx context.Context, input TiktokProfileRegionInput, opts ...RequestOption) (*RunResult[TiktokProfileRegionData], error) {
	return runTyped[TiktokProfileRegionData](ctx, n.client, "tiktok.profile_region", input, opts...)
}

// ProfileReposts calls TikTok Profile Reposts (slug "tiktok.profile_reposts").
//
// List the videos a TikTok creator has reposted to their profile, with view, like and comment counts and cursor pagination.
func (n *TiktokNamespace) ProfileReposts(ctx context.Context, input TiktokProfileRepostsInput, opts ...RequestOption) (*RunResult[TiktokProfileRepostsData], error) {
	return runTyped[TiktokProfileRepostsData](ctx, n.client, "tiktok.profile_reposts", input, opts...)
}

// IterProfileReposts iterates items across pages for TikTok Profile Reposts (slug "tiktok.profile_reposts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the videos a TikTok creator has reposted to their profile, with view, like and comment counts and cursor pagination.
func (n *TiktokNamespace) IterProfileReposts(ctx context.Context, input TiktokProfileRepostsInput, opts ...RequestOption) *Paginator[TiktokProfileRepostsVideo, TiktokProfileRepostsData] {
	return newPaginator[TiktokProfileRepostsVideo, TiktokProfileRepostsData](n.client, "tiktok.profile_reposts", input, "videos", "nextCursor", opts...)
}

// ProfileVideos calls TikTok Profile Videos (slug "tiktok.profile_videos").
//
// Get a TikTok user's videos by username: a creator's recent videos with view, like, and comment counts.
func (n *TiktokNamespace) ProfileVideos(ctx context.Context, input TiktokProfileVideosInput, opts ...RequestOption) (*RunResult[TiktokProfileVideosData], error) {
	return runTyped[TiktokProfileVideosData](ctx, n.client, "tiktok.profile_videos", input, opts...)
}

// IterProfileVideos iterates items across pages for TikTok Profile Videos (slug "tiktok.profile_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get a TikTok user's videos by username: a creator's recent videos with view, like, and comment counts.
func (n *TiktokNamespace) IterProfileVideos(ctx context.Context, input TiktokProfileVideosInput, opts ...RequestOption) *Paginator[TiktokProfileVideosVideo, TiktokProfileVideosData] {
	return newPaginator[TiktokProfileVideosVideo, TiktokProfileVideosData](n.client, "tiktok.profile_videos", input, "videos", "nextCursor", opts...)
}

// SearchHashtag calls TikTok Hashtag Search (slug "tiktok.search_hashtag").
//
// Search TikTok by hashtag and get matching videos (caption, views, likes, comments, shares) as normalized JSON.
func (n *TiktokNamespace) SearchHashtag(ctx context.Context, input TiktokSearchHashtagInput, opts ...RequestOption) (*RunResult[TiktokSearchHashtagData], error) {
	return runTyped[TiktokSearchHashtagData](ctx, n.client, "tiktok.search_hashtag", input, opts...)
}

// IterSearchHashtag iterates items across pages for TikTok Hashtag Search (slug "tiktok.search_hashtag").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok by hashtag and get matching videos (caption, views, likes, comments, shares) as normalized JSON.
func (n *TiktokNamespace) IterSearchHashtag(ctx context.Context, input TiktokSearchHashtagInput, opts ...RequestOption) *Paginator[TiktokSearchHashtagVideo, TiktokSearchHashtagData] {
	return newPaginator[TiktokSearchHashtagVideo, TiktokSearchHashtagData](n.client, "tiktok.search_hashtag", input, "videos", "nextCursor", opts...)
}

// SearchKeyword calls TikTok Keyword Search (slug "tiktok.search_keyword").
//
// Search TikTok by keyword and get matching videos (caption, views, likes, comments, shares) as normalized JSON.
func (n *TiktokNamespace) SearchKeyword(ctx context.Context, input TiktokSearchKeywordInput, opts ...RequestOption) (*RunResult[TiktokSearchKeywordData], error) {
	return runTyped[TiktokSearchKeywordData](ctx, n.client, "tiktok.search_keyword", input, opts...)
}

// IterSearchKeyword iterates items across pages for TikTok Keyword Search (slug "tiktok.search_keyword").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok by keyword and get matching videos (caption, views, likes, comments, shares) as normalized JSON.
func (n *TiktokNamespace) IterSearchKeyword(ctx context.Context, input TiktokSearchKeywordInput, opts ...RequestOption) *Paginator[TiktokSearchKeywordVideo, TiktokSearchKeywordData] {
	return newPaginator[TiktokSearchKeywordVideo, TiktokSearchKeywordData](n.client, "tiktok.search_keyword", input, "videos", "nextCursor", opts...)
}

// SearchPhotos calls TikTok Photo Search (slug "tiktok.search_photos").
//
// Search TikTok for photo-mode (slideshow) posts by keyword, with every image in each post plus view, like and comment counts. tiktok.search_keyword returns videos and drops these.
func (n *TiktokNamespace) SearchPhotos(ctx context.Context, input TiktokSearchPhotosInput, opts ...RequestOption) (*RunResult[TiktokSearchPhotosData], error) {
	return runTyped[TiktokSearchPhotosData](ctx, n.client, "tiktok.search_photos", input, opts...)
}

// IterSearchPhotos iterates items across pages for TikTok Photo Search (slug "tiktok.search_photos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok for photo-mode (slideshow) posts by keyword, with every image in each post plus view, like and comment counts. tiktok.search_keyword returns videos and drops these.
func (n *TiktokNamespace) IterSearchPhotos(ctx context.Context, input TiktokSearchPhotosInput, opts ...RequestOption) *Paginator[TiktokSearchPhotosPost, TiktokSearchPhotosData] {
	return newPaginator[TiktokSearchPhotosPost, TiktokSearchPhotosData](n.client, "tiktok.search_photos", input, "posts", "nextCursor", opts...)
}

// SearchSuggestions calls TikTok Search Suggestions (slug "tiktok.search_suggestions").
//
// Get the search terms TikTok suggests for a keyword, each with its language and relative weight - the queries real TikTok users type around your topic.
func (n *TiktokNamespace) SearchSuggestions(ctx context.Context, input TiktokSearchSuggestionsInput, opts ...RequestOption) (*RunResult[TiktokSearchSuggestionsData], error) {
	return runTyped[TiktokSearchSuggestionsData](ctx, n.client, "tiktok.search_suggestions", input, opts...)
}

// SearchTop calls TikTok Top Search (slug "tiktok.search_top").
//
// Search TikTok's top results for a keyword (caption, views, likes, comments, shares) with cursor pagination.
func (n *TiktokNamespace) SearchTop(ctx context.Context, input TiktokSearchTopInput, opts ...RequestOption) (*RunResult[TiktokSearchTopData], error) {
	return runTyped[TiktokSearchTopData](ctx, n.client, "tiktok.search_top", input, opts...)
}

// IterSearchTop iterates items across pages for TikTok Top Search (slug "tiktok.search_top").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok's top results for a keyword (caption, views, likes, comments, shares) with cursor pagination.
func (n *TiktokNamespace) IterSearchTop(ctx context.Context, input TiktokSearchTopInput, opts ...RequestOption) *Paginator[TiktokSearchTopItem, TiktokSearchTopData] {
	return newPaginator[TiktokSearchTopItem, TiktokSearchTopData](n.client, "tiktok.search_top", input, "items", "nextCursor", opts...)
}

// SearchUsers calls TikTok User Search (slug "tiktok.search_users").
//
// Search TikTok accounts by keyword (handle, nickname, follower count) with cursor pagination.
func (n *TiktokNamespace) SearchUsers(ctx context.Context, input TiktokSearchUsersInput, opts ...RequestOption) (*RunResult[TiktokSearchUsersData], error) {
	return runTyped[TiktokSearchUsersData](ctx, n.client, "tiktok.search_users", input, opts...)
}

// IterSearchUsers iterates items across pages for TikTok User Search (slug "tiktok.search_users").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search TikTok accounts by keyword (handle, nickname, follower count) with cursor pagination.
func (n *TiktokNamespace) IterSearchUsers(ctx context.Context, input TiktokSearchUsersInput, opts ...RequestOption) *Paginator[TiktokSearchUsersUser, TiktokSearchUsersData] {
	return newPaginator[TiktokSearchUsersUser, TiktokSearchUsersData](n.client, "tiktok.search_users", input, "users", "nextCursor", opts...)
}

// Song calls TikTok Song (slug "tiktok.song").
//
// Fetch details for a TikTok song or sound (title, author, duration, cover art, and how many videos use it).
func (n *TiktokNamespace) Song(ctx context.Context, input TiktokSongInput, opts ...RequestOption) (*RunResult[TiktokSongData], error) {
	return runTyped[TiktokSongData](ctx, n.client, "tiktok.song", input, opts...)
}

// SongVideos calls TikTok Song Videos (slug "tiktok.song_videos").
//
// List TikTok videos that use a given song or sound (with descriptions, authors, and engagement stats).
func (n *TiktokNamespace) SongVideos(ctx context.Context, input TiktokSongVideosInput, opts ...RequestOption) (*RunResult[TiktokSongVideosData], error) {
	return runTyped[TiktokSongVideosData](ctx, n.client, "tiktok.song_videos", input, opts...)
}

// IterSongVideos iterates items across pages for TikTok Song Videos (slug "tiktok.song_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List TikTok videos that use a given song or sound (with descriptions, authors, and engagement stats).
func (n *TiktokNamespace) IterSongVideos(ctx context.Context, input TiktokSongVideosInput, opts ...RequestOption) *Paginator[TiktokSongVideosVideo, TiktokSongVideosData] {
	return newPaginator[TiktokSongVideosVideo, TiktokSongVideosData](n.client, "tiktok.song_videos", input, "videos", "nextCursor", opts...)
}

// TopAdsSearch calls TikTok Top Ads Search (slug "tiktok.top_ads_search").
//
// Search TikTok Creative Center top video ads by keyword, with campaign objective, performance percentile, and time-window filters.
func (n *TiktokNamespace) TopAdsSearch(ctx context.Context, input TiktokTopAdsSearchInput, opts ...RequestOption) (*RunResult[TiktokTopAdsSearchData], error) {
	return runTyped[TiktokTopAdsSearchData](ctx, n.client, "tiktok.top_ads_search", input, opts...)
}

// TrendingFeed calls TikTok Trending Feed (slug "tiktok.trending_feed").
//
// Sample TikTok's For You feed as served to a viewer in one country (caption, views, likes, comments, author). Returns a rotating sample, not a ranked chart.
func (n *TiktokNamespace) TrendingFeed(ctx context.Context, input TiktokTrendingFeedInput, opts ...RequestOption) (*RunResult[TiktokTrendingFeedData], error) {
	return runTyped[TiktokTrendingFeedData](ctx, n.client, "tiktok.trending_feed", input, opts...)
}

// TrendingHashtags calls TikTok Trending Hashtags (slug "tiktok.trending_hashtags").
//
// Rank TikTok's trending hashtags for one country and industry, with each hashtag's daily popularity curve, post count, video views, and leading creators. Ranks 15 industry categories, or omit industry for the all-industries board. Returns up to the top 100 hashtags of a board in one call. Covers 27 markets: AE, AR, AU, BR, CA, CO, DE, EG, ES, FR, GB, ID, IL, IT, JP, KR, MX, MY, PH, SA, SG, TH, TR, TW, US, VN, ZA.
func (n *TiktokNamespace) TrendingHashtags(ctx context.Context, input TiktokTrendingHashtagsInput, opts ...RequestOption) (*RunResult[TiktokTrendingHashtagsData], error) {
	return runTyped[TiktokTrendingHashtagsData](ctx, n.client, "tiktok.trending_hashtags", input, opts...)
}

// UserStories calls TikTok User Stories (slug "tiktok.user_stories").
//
// Get a TikTok creator's active public stories by username: video or photo links, cover, posting and expiry times, and view, like, share and save counts.
func (n *TiktokNamespace) UserStories(ctx context.Context, input TiktokUserStoriesInput, opts ...RequestOption) (*RunResult[TiktokUserStoriesData], error) {
	return runTyped[TiktokUserStoriesData](ctx, n.client, "tiktok.user_stories", input, opts...)
}

// Video calls TikTok Video (slug "tiktok.video").
//
// Fetch a single TikTok video by URL with its caption and engagement counts (views, likes, comments, shares, saves).
func (n *TiktokNamespace) Video(ctx context.Context, input TiktokVideoInput, opts ...RequestOption) (*RunResult[TiktokVideoData], error) {
	return runTyped[TiktokVideoData](ctx, n.client, "tiktok.video", input, opts...)
}

// VideoAnalytics calls TikTok Video Analytics (slug "tiktok.video_analytics").
//
// TikTok video analytics by URL: how one post performed over time. Returns views, likes, comments and saves per hour while the post is young and per day after that, covering its first 14 days from posting, plus the lifetime totals and TikTok's one-line overview of the post's performance. Posts older than 14 days return the totals with empty timelines. For the totals alone, tiktok.video is the cheaper lookup.
func (n *TiktokNamespace) VideoAnalytics(ctx context.Context, input TiktokVideoAnalyticsInput, opts ...RequestOption) (*RunResult[TiktokVideoAnalyticsData], error) {
	return runTyped[TiktokVideoAnalyticsData](ctx, n.client, "tiktok.video_analytics", input, opts...)
}

// VideoComments calls TikTok Video Comments (slug "tiktok.video_comments").
//
// Get TikTok comments: list the comments on a TikTok video by URL, with text, author, likes, and reply count.
func (n *TiktokNamespace) VideoComments(ctx context.Context, input TiktokVideoCommentsInput, opts ...RequestOption) (*RunResult[TiktokVideoCommentsData], error) {
	return runTyped[TiktokVideoCommentsData](ctx, n.client, "tiktok.video_comments", input, opts...)
}

// IterVideoComments iterates items across pages for TikTok Video Comments (slug "tiktok.video_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get TikTok comments: list the comments on a TikTok video by URL, with text, author, likes, and reply count.
func (n *TiktokNamespace) IterVideoComments(ctx context.Context, input TiktokVideoCommentsInput, opts ...RequestOption) *Paginator[TiktokVideoCommentsComment, TiktokVideoCommentsData] {
	return newPaginator[TiktokVideoCommentsComment, TiktokVideoCommentsData](n.client, "tiktok.video_comments", input, "comments", "nextCursor", opts...)
}

// VideoDownload calls TikTok Video Download (slug "tiktok.video_download").
//
// Get the playable media files behind a TikTok video URL: the clean no-watermark MP4 and the cover image, with duration and pixel dimensions, plus the watermarked MP4 TikTok's own save button produces when the serving source has it. A photo-mode post has no video: for one, videoUrl and sdVideoUrl carry the post's music (an audio file) and watermarkedUrl is usually absent, or the call may answer not found; use tiktok.photos for its images.
func (n *TiktokNamespace) VideoDownload(ctx context.Context, input TiktokVideoDownloadInput, opts ...RequestOption) (*RunResult[TiktokVideoDownloadData], error) {
	return runTyped[TiktokVideoDownloadData](ctx, n.client, "tiktok.video_download", input, opts...)
}

// VideoTranscript calls TikTok Video Transcript (native captions) (slug "tiktok.video_transcript").
//
// Fetch the caption track TikTok itself published for a video, as TikTok wrote it. It is the cheapest way to get the words, and it is only as good as TikTok's own transcription: it mishears names and uncommon words, and many videos - especially non-English ones - have no caption track at all, which comes back as not found. When you need the words to be right, or there is no track to read, tiktok.video_transcript_full transcribes the audio with AnyAPI's own speech-to-text instead.
func (n *TiktokNamespace) VideoTranscript(ctx context.Context, input TiktokVideoTranscriptInput, opts ...RequestOption) (*RunResult[TiktokVideoTranscriptData], error) {
	return runTyped[TiktokVideoTranscriptData](ctx, n.client, "tiktok.video_transcript", input, opts...)
}

// VideoTranscriptFull calls TikTok Video Transcript (AnyAPI speech to text) (slug "tiktok.video_transcript_full").
//
// Transcribe the spoken audio of a TikTok video with AnyAPI's own speech-to-text: timed sentence-level segments, speaker labels, detected language, and optional per-word timings, for videos TikTok publishes no caption track for and for videos whose caption track gets the words wrong. AnyAPI downloads the video and runs the audio through MAI-Transcribe-2 rather than reading anything TikTok wrote, which is why it handles non-English speech and hears words the native captions mishear. The answer also carries the video's id, URL, creator handle, and cover image. Turn on hostVideo to also get the MP4 on a hosted link that plays without TikTok's signed, short-lived CDN URL expiring on you. If you only want whatever TikTok itself published and you want it for a tenth of the price, tiktok.video_transcript is that.
func (n *TiktokNamespace) VideoTranscriptFull(ctx context.Context, input TiktokVideoTranscriptFullInput, opts ...RequestOption) (*RunResult[TiktokVideoTranscriptFullData], error) {
	return runTyped[TiktokVideoTranscriptFullData](ctx, n.client, "tiktok.video_transcript_full", input, opts...)
}
