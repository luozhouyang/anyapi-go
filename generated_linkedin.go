// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// LinkedinAdInput is the request body for LinkedIn Ad Details (linkedin.ad).
type LinkedinAdInput struct {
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
	// URL: LinkedIn Ad Library ad URL (e.g. "https://www.linkedin.com/ad-library/detail/666281156").
	URL string `json:"url"`
}

// LinkedinAdData is the data payload for LinkedIn Ad Details (linkedin.ad).
type LinkedinAdData struct {
	// AdType: Populated whenever the provider has data for the entity.
	AdType string `json:"adType"`
	// Advertiser: Populated whenever the provider has data for the entity.
	Advertiser string `json:"advertiser"`
	// AdvertiserLinkedinPage: Populated whenever the provider has data for the entity.
	AdvertiserLinkedinPage string `json:"advertiserLinkedinPage"`
	// AdvertiserLogo: Advertiser logo image URL. The query string is a signed token, so keep the URL intact.
	AdvertiserLogo *string `json:"advertiserLogo,omitempty"`
	// Cta: Populated whenever the provider has data for the entity.
	Cta string `json:"cta"`
	// Description: Populated whenever the provider has data for the entity.
	Description    string `json:"description"`
	DestinationURL string `json:"destinationUrl"`
	// EndDate: ISO 8601 date.
	EndDate string `json:"endDate"`
	// Headline: Populated whenever the provider has data for the entity.
	Headline string `json:"headline"`
	ID       string `json:"id"`
	Image    string `json:"image"`
	// StartDate: ISO 8601 date.
	StartDate        string `json:"startDate"`
	TotalImpressions string `json:"totalImpressions"`
	// URL: Canonical LinkedIn Ad Library URL for this ad.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL for a video ad, or empty string. The query string is a signed token, so keep the URL intact.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// LinkedinAdsInput is the request body for LinkedIn Ads Library (linkedin.ads).
type LinkedinAdsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: LinkedIn Ad Library search URL or a LinkedIn company URL (e.g. https://www.linkedin.com/ad-library/search?companyIds=1035).
	URL string `json:"url"`
}

// LinkedinAdsData is the data payload for LinkedIn Ads Library (linkedin.ads).
type LinkedinAdsData struct {
	// Items: Ad records from the LinkedIn Ad Library. Populated whenever the provider has data for the entity.
	Items []LinkedinAdsItem `json:"items"`
}

// LinkedinAdsItem is a generated object type.
//
// A LinkedIn ad: advertiser, creative text, format, and ad library URL.
type LinkedinAdsItem struct {
	// Advertiser: Advertiser (company) name. Populated whenever the provider has data for the entity.
	Advertiser *string `json:"advertiser,omitempty"`
	// AdvertiserLogo: Advertiser logo image URL.
	AdvertiserLogo *string `json:"advertiserLogo,omitempty"`
	// Format: Ad format (e.g. SINGLE_IMAGE, VIDEO).
	Format *string `json:"format,omitempty"`
	// ID: LinkedIn ad id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Ad creative image URL.
	Image *string `json:"image,omitempty"`
	// Text: Ad creative body text.
	Text *string `json:"text,omitempty"`
	// URL: Canonical LinkedIn Ad Library detail URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinAdsSearchInput is the request body for LinkedIn Ad Search (linkedin.ads_search).
//
// LinkedIn accepts dates from one year ago through yesterday in UTC. Dates outside that window are adjusted only when your range overlaps it; the response hint names the adjusted dates. Reversed ranges and ranges with no accepted day are rejected before the search.
type LinkedinAdsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Company name to search (e.g. "microsoft").
	Company *string `json:"company,omitempty"`
	// CompanyID: LinkedIn company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// Countries: Comma-separated two-letter country codes (e.g. "US,CA,MX").
	Countries *string `json:"countries,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's `nextCursor`; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// EndDate: Search end date in YYYY-MM-DD format. Today or a later date is moved back to yesterday in UTC when your range overlaps LinkedIn's accepted dates. When you send startDate without endDate, the search ends yesterday in UTC, the latest day LinkedIn accepts.
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Keyword term for the ad search.
	Keyword *string `json:"keyword,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PaginationToken: Legacy pagination alias. Prefer `cursor`; omit both fields for the first page.
	PaginationToken *string `json:"paginationToken,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Search start date in YYYY-MM-DD format. An earlier date is moved up to one year ago in UTC when your range overlaps LinkedIn's accepted dates.
	StartDate *string `json:"startDate,omitempty"`
}

// LinkedinAdsSearchData is the data payload for LinkedIn Ad Search (linkedin.ads_search).
type LinkedinAdsSearchData struct {
	// Ads: Populated whenever the provider has data for the entity.
	Ads        []LinkedinAdsSearchAd `json:"ads"`
	NextCursor *string               `json:"nextCursor"`
	// TotalAds: Total matching ads LinkedIn reports for the search. LinkedIn gives it on the first page only; on later pages it is 0, meaning not given, so keep the first page's total.
	TotalAds int64 `json:"totalAds"`
}

// LinkedinAdsSearchAd is a generated object type.
type LinkedinAdsSearchAd struct {
	// AdType: Populated whenever the provider has data for the entity.
	AdType string `json:"adType"`
	// Advertiser: Populated whenever the provider has data for the entity.
	Advertiser             string `json:"advertiser"`
	AdvertiserLinkedinPage string `json:"advertiserLinkedinPage"`
	// AdvertiserLogo: Advertiser logo image URL. The query string is a signed token, so keep the URL intact.
	AdvertiserLogo *string `json:"advertiserLogo,omitempty"`
	Cta            string  `json:"cta"`
	// Description: Ad text. LinkedIn's search results show a preview cut at about 120 characters ending in "..." on some ads; linkedin.ad returns the full text.
	Description    string `json:"description"`
	DestinationURL string `json:"destinationUrl"`
	EndDate        string `json:"endDate"`
	Headline       string `json:"headline"`
	// ID: Populated whenever the provider has data for the entity.
	ID               string `json:"id"`
	StartDate        string `json:"startDate"`
	TotalImpressions string `json:"totalImpressions"`
	// URL: Canonical LinkedIn Ad Library URL for this ad.
	URL *string `json:"url,omitempty"`
}

// LinkedinArticleInput is the request body for LinkedIn Article (linkedin.article).
type LinkedinArticleInput struct {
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
	// URL: Public LinkedIn article or newsletter issue URL, e.g. https://www.linkedin.com/pulse/your-article-slug. Pair it with the attachmentUrl returned by linkedin.search_posts_full to read the article behind a post.
	URL string `json:"url"`
}

// LinkedinArticleData is the data payload for LinkedIn Article (linkedin.article).
type LinkedinArticleData struct {
	// Author: Display name of the person or organization that published the article. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// AuthorFollowers: Follower count of the author at capture time.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorURL: Canonical LinkedIn profile or company URL of the author.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Body: Full body text of the article as plain text. Populated whenever the provider has data for the entity.
	Body string `json:"body"`
	// Comments: Total comments on the article.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Short summary of the article, as LinkedIn presents it in previews.
	Description *string `json:"description,omitempty"`
	// Image: Cover image URL of the article.
	Image *string `json:"image,omitempty"`
	// Reactions: Total reactions on the article.
	Reactions *int64 `json:"reactions,omitempty"`
	// Title: Title of the article. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Type: Kind of LinkedIn publication, e.g. article or issue (a newsletter edition).
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical URL of the article. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinCommentReactionsInput is the request body for LinkedIn Comment Reactions (linkedin.comment_reactions).
type LinkedinCommentReactionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Which page of up to 100 reactions to return, starting at 1 (default 1). Each page is billed as one request; totalPages in the response says how many there are.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: LinkedIn comment URL, as returned in the url field of linkedin.post_comments or copied with "Copy link to comment" (a /feed/update/... link carrying commentUrn and dashCommentUrn). A post URL without dashCommentUrn, or a reply's URL (carrying replyUrn), is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// LinkedinCommentReactionsData is the data payload for LinkedIn Comment Reactions (linkedin.comment_reactions).
type LinkedinCommentReactionsData struct {
	// Items: Reactions on the comment, one record per reactor, newest first.
	Items []LinkedinCommentReactionsItem `json:"items"`
	// Page: The page this response holds, starting at 1.
	Page *int64 `json:"page,omitempty"`
	// TotalPages: How many pages of up to 100 reactions the comment has.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: How many reactions the comment has in total, across every page.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// LinkedinCommentReactionsItem is a generated object type.
type LinkedinCommentReactionsItem struct {
	// Actor: The reactor - the person or company that reacted.
	Actor LinkedinCommentReactionsItemActor `json:"actor"`
	// CommentUrn: LinkedIn URN of the comment that was reacted to, naming its post and the comment id (e.g. urn:li:comment:(activity:7510715600319467520,7510768837462745088)).
	CommentUrn *string `json:"commentUrn,omitempty"`
	// ID: LinkedIn identifier of the reaction.
	ID *string `json:"id,omitempty"`
	// ReactionType: Reaction kind (e.g. LIKE, PRAISE, EMPATHY, INTEREST, APPRECIATION, ENTERTAINMENT).
	ReactionType string `json:"reactionType"`
}

// LinkedinCommentReactionsItemActor is a generated object type.
//
// The reactor - the person or company that reacted.
type LinkedinCommentReactionsItemActor struct {
	// ID: LinkedIn member or company id of the reactor. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL of the reactor.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Canonical LinkedIn profile or company URL of the reactor. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Full name of the reactor (or company name). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Position: Reactor's current job title / headline (or follower count for a company). Populated whenever the provider has data for the entity.
	Position *string `json:"position,omitempty"`
}

// LinkedinCommentRepliesInput is the request body for LinkedIn Comment Replies (linkedin.comment_replies).
type LinkedinCommentRepliesInput struct {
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
	// URL: LinkedIn comment URL, as returned in the url field of linkedin.post_comments or copied with "Copy link to comment" (a /feed/update/... link carrying commentUrn and dashCommentUrn). A reply's URL returns the thread it belongs to. A post URL without dashCommentUrn is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// LinkedinCommentRepliesData is the data payload for LinkedIn Comment Replies (linkedin.comment_replies).
type LinkedinCommentRepliesData struct {
	// Items: Up to the 10 newest replies to the comment, newest first. Populated whenever the provider has data for the entity.
	Items []LinkedinCommentRepliesItem `json:"items"`
}

// LinkedinCommentRepliesItem is a generated object type.
type LinkedinCommentRepliesItem struct {
	// Actor: The person or company that replied.
	Actor *LinkedinCommentRepliesItemActor `json:"actor,omitempty"`
	// Commentary: Full text of the reply. Populated whenever the provider has data for the entity.
	Commentary string `json:"commentary"`
	// ContentAnnotations: Structured mentions and links embedded in the reply text.
	ContentAnnotations []LinkedinCommentRepliesItemContentAnnotation `json:"contentAnnotations,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Edited: Whether the reply has been edited.
	Edited *bool `json:"edited,omitempty"`
	// Engagement: Engagement metrics for the reply.
	Engagement *LinkedinCommentRepliesItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the reply. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// PostID: Identifier of the post the comment belongs to (e.g. activity:7510715600319467520).
	PostID *string `json:"postId,omitempty"`
	// URL: Canonical permalink URL of the reply. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinkedinCommentRepliesItemActor is a generated object type.
//
// The person or company that replied.
type LinkedinCommentRepliesItemActor struct {
	// ID: LinkedIn identifier of the replier.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL of the replier. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Canonical LinkedIn URL of the replier. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Display name of the replier. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Position: Replier's headline or job title as displayed. Populated whenever the provider has data for the entity.
	Position *string `json:"position,omitempty"`
	// Type: Replier kind, e.g. 'profile' or 'company'.
	Type *string `json:"type,omitempty"`
}

// LinkedinCommentRepliesItemContentAnnotation is a generated object type.
type LinkedinCommentRepliesItemContentAnnotation struct {
	// Hyperlink: Canonical hyperlink attached to the annotation, when present.
	Hyperlink *string `json:"hyperlink,omitempty"`
	// Length: Length of the annotated text span.
	Length *int64 `json:"length,omitempty"`
	// ProfileFirstName: First name of a mentioned profile, when present.
	ProfileFirstName *string `json:"profileFirstName,omitempty"`
	// ProfileHandle: Public LinkedIn handle of a mentioned profile, when present.
	ProfileHandle *string `json:"profileHandle,omitempty"`
	// ProfileID: LinkedIn identifier of a mentioned profile, when present.
	ProfileID *string `json:"profileId,omitempty"`
	// ProfileLastName: Last name of a mentioned profile, when present.
	ProfileLastName *string `json:"profileLastName,omitempty"`
	// ProfileURL: Canonical LinkedIn URL of a mentioned profile, when present.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Start: Zero-based start offset of the annotation in the reply text.
	Start *int64 `json:"start,omitempty"`
	// TextLink: Canonical text link attached to the annotation, when present.
	TextLink *string `json:"textLink,omitempty"`
	// Type: Kind of content annotation.
	Type *string `json:"type,omitempty"`
}

// LinkedinCommentRepliesItemEngagement is a generated object type.
//
// Engagement metrics for the reply.
type LinkedinCommentRepliesItemEngagement struct {
	// Likes: Number of reactions on the reply.
	Likes *int64 `json:"likes,omitempty"`
	// Reactions: Per-reaction-type breakdown of the reactions on the reply.
	Reactions []LinkedinCommentRepliesItemEngagementReaction `json:"reactions,omitempty"`
}

// LinkedinCommentRepliesItemEngagementReaction is a generated object type.
type LinkedinCommentRepliesItemEngagementReaction struct {
	// Count: Number of reactions of this type.
	Count *int64 `json:"count,omitempty"`
	// Type: Reaction type, e.g. LIKE, PRAISE, EMPATHY, INTEREST, APPRECIATION.
	Type *string `json:"type,omitempty"`
}

// LinkedinCompanyInput is the request body for LinkedIn Company (linkedin.company).
type LinkedinCompanyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `city` or `postalCode`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn company page URL.
	URL string `json:"url"`
}

// LinkedinCompanyData is the data payload for LinkedIn Company (linkedin.company).
type LinkedinCompanyData struct {
	// CompanyType: Company type, e.g. Privately Held, Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Company about/description text. Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// EmployeeCount: Reported total employee count. Populated whenever the provider has data for the entity.
	EmployeeCount int64 `json:"employeeCount"`
	// EmployeeCountRange: LinkedIn size bucket the company falls in.
	EmployeeCountRange *LinkedinCompanyDataEmployeeCountRange `json:"employeeCountRange,omitempty"`
	// FollowerCount: LinkedIn page follower count. Populated whenever the provider has data for the entity.
	FollowerCount int64 `json:"followerCount"`
	// FoundedOn: Founding date (year populated when known).
	FoundedOn *LinkedinCompanyDataFoundedOn `json:"foundedOn,omitempty"`
	// FundingData: Funding summary sourced from Crunchbase, when available.
	FundingData *LinkedinCompanyDataFundingData `json:"fundingData,omitempty"`
	// ID: LinkedIn's numeric company id, as a string.
	ID *string `json:"id,omitempty"`
	// Industry: Primary industry.
	Industry string `json:"industry"`
	// LinkedinURL: Canonical LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Locations: Company office locations, including headquarters.
	Locations []LinkedinCompanyLocation `json:"locations,omitempty"`
	// LogoURL: Company logo image URL.
	LogoURL string `json:"logoUrl"`
	// Name: Company name.
	Name string `json:"name"`
	// PageVerified: Whether LinkedIn has verified the company page.
	PageVerified *bool `json:"pageVerified,omitempty"`
	// SimilarOrganizations: Similar organizations surfaced by LinkedIn.
	SimilarOrganizations []any `json:"similarOrganizations,omitempty"`
	// Specialities: Company-declared specialities.
	Specialities []any `json:"specialities,omitempty"`
	// Tagline: Company tagline/slogan.
	Tagline string `json:"tagline"`
	// UniversalName: LinkedIn universal (vanity) name for the company.
	UniversalName *string `json:"universalName,omitempty"`
	// Website: Company website URL.
	Website string `json:"website"`
}

// LinkedinCompanyDataEmployeeCountRange is a generated object type.
//
// LinkedIn size bucket the company falls in.
type LinkedinCompanyDataEmployeeCountRange struct {
	// End: Upper bound of the employee-count bucket; null when the source does not report it.
	End *int64 `json:"end,omitempty"`
	// Start: Lower bound of the employee-count bucket; null when the source does not report it.
	Start *int64 `json:"start,omitempty"`
}

// LinkedinCompanyDataFoundedOn is a generated object type.
//
// Founding date (year populated when known).
type LinkedinCompanyDataFoundedOn struct {
	// Year: Year the company was founded.
	Year *int64 `json:"year,omitempty"`
}

// LinkedinCompanyDataFundingData is a generated object type.
//
// Funding summary sourced from Crunchbase, when available.
type LinkedinCompanyDataFundingData struct {
	// CompanyCrunchbaseURL: Crunchbase profile URL for the company.
	CompanyCrunchbaseURL *string `json:"companyCrunchbaseUrl,omitempty"`
	// LastFundingType: Type of the most recent funding round.
	LastFundingType *string `json:"lastFundingType,omitempty"`
	// NumFundingRounds: Total number of funding rounds; null when the source does not report it.
	NumFundingRounds *int64 `json:"numFundingRounds,omitempty"`
}

// LinkedinCompanyLocation is a generated object type.
type LinkedinCompanyLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: ISO country code.
	Country *string `json:"country,omitempty"`
	// Headquarter: True when this location is the headquarters.
	Headquarter *bool `json:"headquarter,omitempty"`
	// Line1: Street address line.
	Line1 *string `json:"line1,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
}

// LinkedinCompanyEmployeesInput is the request body for LinkedIn Company Employees (linkedin.company_employees).
type LinkedinCompanyEmployeesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Company name or LinkedIn company URL (e.g. google or https://www.linkedin.com/company/google/).
	Company string `json:"company"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// JobTitle: Optional job-title filter supporting boolean operators (e.g. CEO OR CTO).
	JobTitle *string `json:"jobTitle,omitempty"`
	// Limit: Maximum number of results to return (1-10, default 10).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `openToWork` or `premium`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an employee who genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinCompanyEmployeesData is the data payload for LinkedIn Company Employees (linkedin.company_employees).
type LinkedinCompanyEmployeesData struct {
	// Items: Employee records for the company. Populated whenever the provider has data for the entity.
	Items []LinkedinCompanyEmployeesItem `json:"items"`
}

// LinkedinCompanyEmployeesItem is a generated object type.
//
// An employee: name, headline, location, handle, and LinkedIn profile URL.
type LinkedinCompanyEmployeesItem struct {
	// City: City of the member, as LinkedIn words it.
	City *string `json:"city,omitempty"`
	// CompanyID: LinkedIn's numeric id of the member's current company, as a string.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyURL: Canonical LinkedIn URL of the member's current company.
	CompanyURL *string `json:"companyUrl,omitempty"`
	// Country: Country name of the member.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the member.
	CountryCode *string `json:"countryCode,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) when the profile was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Creator: Whether the member is in LinkedIn creator mode.
	Creator *bool `json:"creator,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// Handle: Public profile identifier (the vanity slug in the URL). Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// Image: Profile picture URL.
	Image *string `json:"image,omitempty"`
	// Influencer: Whether LinkedIn marks the member as an influencer.
	Influencer *bool `json:"influencer,omitempty"`
	// JobTitle: The employee's current role or headline.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// Location: The employee's location as a single string (city, region, country).
	Location *string `json:"location,omitempty"`
	// Name: Full name. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// OpenToWork: Whether the member shows the Open To Work badge.
	OpenToWork *bool `json:"openToWork,omitempty"`
	// Premium: Whether the member has LinkedIn Premium.
	Premium *bool `json:"premium,omitempty"`
	// URL: Canonical LinkedIn profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinCompanyPostsInput is the request body for LinkedIn Company Posts (linkedin.company_posts).
type LinkedinCompanyPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeQuotePosts: Include quote posts (posts shared with an added comment). Defaults to true; set false to exclude them.
	IncludeQuotePosts *bool `json:"includeQuotePosts,omitempty"`
	// IncludeReposts: Include reposts (posts shared without an added comment). Defaults to true; set false to exclude them.
	IncludeReposts *bool `json:"includeReposts,omitempty"`
	// Limit: Maximum number of posts to return.
	Limit *int64 `json:"limit,omitempty"`
	// PostedLimit: Only return posts published within this window (default any).
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn company page URL.
	URL string `json:"url"`
}

// LinkedinCompanyPostsData is the data payload for LinkedIn Company Posts (linkedin.company_posts).
type LinkedinCompanyPostsData struct {
	// Items: The company's recent posts. Populated whenever the provider has data for the entity.
	Items []LinkedinCompanyPostsItem `json:"items"`
}

// LinkedinCompanyPostsItem is a generated object type.
type LinkedinCompanyPostsItem struct {
	// ArticleImage: Cover image URL of the attached article. The query string is a signed token, so keep the URL intact.
	ArticleImage *string `json:"articleImage,omitempty"`
	// ArticleLinkLabel: Accessible link label LinkedIn renders for the attached article.
	ArticleLinkLabel *string `json:"articleLinkLabel,omitempty"`
	// ArticleSubtitle: Subtitle or source domain of the attached article.
	ArticleSubtitle *string `json:"articleSubtitle,omitempty"`
	// ArticleTitle: Title of the article attached to the post.
	ArticleTitle *string `json:"articleTitle,omitempty"`
	// ArticleURL: Destination URL of the attached article.
	ArticleURL *string `json:"articleUrl,omitempty"`
	// Author: The post author (a company or a profile).
	Author *LinkedinCompanyPostsItemAuthor `json:"author,omitempty"`
	// ContentAttributes: Inline mentions and entity references in the post text.
	ContentAttributes []map[string]any `json:"contentAttributes,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Engagement: Engagement metrics for the post.
	Engagement *LinkedinCompanyPostsItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the post. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// PostImages: Images attached to the post.
	PostImages []map[string]any `json:"postImages,omitempty"`
	// PostVideo: Video attached to the post, or null when absent.
	PostVideo map[string]any `json:"postVideo,omitempty"`
	// RepostAuthorName: Display name of the account that reposted this post.
	RepostAuthorName *string `json:"repostAuthorName,omitempty"`
	// RepostAuthorUniversalName: URL-safe handle of the account that reposted this post.
	RepostAuthorUniversalName *string `json:"repostAuthorUniversalName,omitempty"`
	// RepostAuthorURL: Canonical LinkedIn URL of the account that reposted this post.
	RepostAuthorURL *string `json:"repostAuthorUrl,omitempty"`
	// RepostCreatedUtc: UTC epoch timestamp in seconds (Unix time) of the repost. Multiply by 1000 for a JS Date in milliseconds.
	RepostCreatedUtc *float64 `json:"repostCreatedUtc,omitempty"`
	// ShareURL: Shareable LinkedIn URL for the post.
	ShareURL *string `json:"shareUrl,omitempty"`
	// Text: Full text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinCompanyPostsItemAuthor is a generated object type.
//
// The post author (a company or a profile).
type LinkedinCompanyPostsItemAuthor struct {
	// Followers: Author follower count as displayed text (e.g. '1,543,793 followers'). Absent when the author is a person, whose card shows a headline instead.
	Followers *string `json:"followers,omitempty"`
	// Handle: Public identifier (vanity handle) of the author.
	Handle *string `json:"handle,omitempty"`
	// ID: LinkedIn identifier of the author.
	ID *string `json:"id,omitempty"`
	// Image: Author avatar or company logo image URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Canonical LinkedIn URL of the author. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Display name of the author. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Type: Author kind, e.g. 'company' or 'profile'.
	Type *string `json:"type,omitempty"`
	// UniversalName: URL-safe company/profile handle, when present. Populated whenever the provider has data for the entity.
	UniversalName *string `json:"universalName,omitempty"`
}

// LinkedinCompanyPostsItemEngagement is a generated object type.
//
// Engagement metrics for the post.
type LinkedinCompanyPostsItemEngagement struct {
	// Comments: Number of comments on the post.
	Comments *int64 `json:"comments,omitempty"`
	// Likes: Total reaction count on the post. Populated whenever the provider has data for the entity.
	Likes *int64 `json:"likes,omitempty"`
	// Reactions: Per-reaction-type breakdown of the reaction total.
	Reactions []LinkedinCompanyPostsItemEngagementReaction `json:"reactions,omitempty"`
	// Shares: Number of shares/reposts of the post.
	Shares *int64 `json:"shares,omitempty"`
}

// LinkedinCompanyPostsItemEngagementReaction is a generated object type.
type LinkedinCompanyPostsItemEngagementReaction struct {
	// Count: Number of reactions of this type.
	Count *int64 `json:"count,omitempty"`
	// Type: Reaction type, e.g. LIKE, PRAISE, EMPATHY, INTEREST, APPRECIATION.
	Type *string `json:"type,omitempty"`
}

// LinkedinCompanyPostsThinInput is the request body for LinkedIn Company Posts (basic) (linkedin.company_posts_thin).
type LinkedinCompanyPostsThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Page number for pagination.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn company page URL.
	URL string `json:"url"`
}

// LinkedinCompanyPostsThinData is the data payload for LinkedIn Company Posts (basic) (linkedin.company_posts_thin).
type LinkedinCompanyPostsThinData struct {
	// Items: The company's recent posts. Populated whenever the provider has data for the entity.
	Items []LinkedinCompanyPostsThinItem `json:"items"`
}

// LinkedinCompanyPostsThinItem is a generated object type.
type LinkedinCompanyPostsThinItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Unique identifier of the post. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Text: Text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinCompanyThinInput is the request body for LinkedIn Company (basic) (linkedin.company_thin).
type LinkedinCompanyThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `companyType` or `coverImage`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a company page that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn company page URL.
	URL string `json:"url"`
}

// LinkedinCompanyThinData is the data payload for LinkedIn Company (basic) (linkedin.company_thin).
type LinkedinCompanyThinData struct {
	// CompanyType: Company type, e.g. Privately Held, Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CoverImage: Company page cover image URL. The query string is a signed token, so keep the URL intact.
	CoverImage *string `json:"coverImage,omitempty"`
	// Description: Company about/description text. Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// EmployeeCount: Reported employee count.
	EmployeeCount int64 `json:"employeeCount"`
	// FollowerCount: LinkedIn page follower count.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// FoundedYear: Year the company was founded, or 0 when unknown.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// ID: LinkedIn's numeric company id, as a string.
	ID *string `json:"id,omitempty"`
	// Industry: Primary industry. Populated whenever the provider has data for the entity.
	Industry string `json:"industry"`
	// LinkedinURL: Canonical LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// LogoURL: Company logo image URL. Populated whenever the provider has data for the entity.
	LogoURL string `json:"logoUrl"`
	// Name: Company name.
	Name string `json:"name"`
	// Tagline: Company tagline/slogan. Populated whenever the provider has data for the entity.
	Tagline string `json:"tagline"`
	// UniversalName: LinkedIn universal (vanity) name for the company.
	UniversalName *string `json:"universalName,omitempty"`
	// Website: Company website URL. Populated whenever the provider has data for the entity.
	Website string `json:"website"`
}

// LinkedinEmailInput is the request body for LinkedIn Email Finder (linkedin.email).
type LinkedinEmailInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProfileURL: LinkedIn profile URL or public identifier (the last part of the URL) to find the deliverability-validated work email for.
	ProfileURL string `json:"profileUrl"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinEmailData is the data payload for LinkedIn Email Finder (linkedin.email).
type LinkedinEmailData struct {
	// About: About/summary text of the profile.
	About *string `json:"about,omitempty"`
	// AvatarURL: URL of the profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// City: City of the profile owner.
	City *string `json:"city,omitempty"`
	// ConnectionsCount: Number of connections on the profile.
	ConnectionsCount *int64 `json:"connectionsCount,omitempty"`
	// Country: Country of the profile owner.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the profile owner.
	CountryCode *string `json:"countryCode,omitempty"`
	// CoverImage: Profile cover (banner) image URL. The query string is a signed token, so keep the URL intact.
	CoverImage *string `json:"coverImage,omitempty"`
	// Creator: Whether the member is in LinkedIn creator mode.
	Creator *bool `json:"creator,omitempty"`
	// Emails: Deliverability-validated work emails discovered for the profile. Populated whenever the provider has data for the entity.
	Emails []LinkedinEmailEmail `json:"emails"`
	// FirstName: First name on the LinkedIn profile.
	FirstName *string `json:"firstName,omitempty"`
	// FollowerCount: Number of followers of the profile.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// Handle: Public identifier (vanity handle) of the profile.
	Handle *string `json:"handle,omitempty"`
	// Headline: Profile headline.
	Headline *string `json:"headline,omitempty"`
	// Hiring: Whether the member shows the Hiring badge.
	Hiring *bool `json:"hiring,omitempty"`
	// ID: LinkedIn member identifier.
	ID *string `json:"id,omitempty"`
	// Influencer: Whether LinkedIn marks the member as an influencer.
	Influencer *bool `json:"influencer,omitempty"`
	// LastName: Last name on the LinkedIn profile.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: Canonical LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Location as LinkedIn displays it.
	Location *string `json:"location,omitempty"`
	// OpenToWork: Whether the member shows the Open To Work badge.
	OpenToWork *bool `json:"openToWork,omitempty"`
	// Premium: Whether the member has LinkedIn Premium.
	Premium *bool `json:"premium,omitempty"`
	// State: State or region of the profile owner.
	State *string `json:"state,omitempty"`
	// Verified: Whether LinkedIn has verified the member's identity.
	Verified *bool `json:"verified,omitempty"`
}

// LinkedinEmailEmail is a generated object type.
//
// A discovered email with its deliverability and validation signals.
type LinkedinEmailEmail struct {
	// Deliverable: True when the email passed deliverability checks (including SMTP).
	Deliverable *bool `json:"deliverable,omitempty"`
	// Email: Discovered work email address. Populated whenever the provider has data for the entity.
	Email string `json:"email"`
	// QualityScore: Confidence score for the email, 0-100.
	QualityScore *int64 `json:"qualityScore,omitempty"`
	// Status: Validation status of the email (e.g. valid). Populated whenever the provider has data for the entity.
	Status *string `json:"status,omitempty"`
	// ValidEmailServer: True when the domain has a valid mail server.
	ValidEmailServer *bool `json:"validEmailServer,omitempty"`
}

// LinkedinGroupInput is the request body for LinkedIn Group (linkedin.group).
type LinkedinGroupInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// GroupID: Numeric LinkedIn group id (e.g. 1898033), the number in the group URL. Send this or url.
	GroupID *string `json:"groupId,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: LinkedIn group URL (e.g. https://www.linkedin.com/groups/1898033). Send this or groupId.
	URL *string `json:"url,omitempty"`
}

// LinkedinGroupData is the data payload for LinkedIn Group (linkedin.group).
//
// A LinkedIn group: identity, about text, size, images, settings, and admins.
type LinkedinGroupData struct {
	// AdminCount: Total number of group admins.
	AdminCount *int64 `json:"adminCount"`
	// Admins: Group admins LinkedIn shows on the group page.
	Admins []LinkedinGroupAdmin `json:"admins"`
	// CoverImage: Group cover (hero) image URL. The query string is a signed token, so keep the URL intact.
	CoverImage *string `json:"coverImage"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc"`
	// Description: Group about text.
	Description *string `json:"description"`
	// ID: Numeric LinkedIn group id, as a string.
	ID string `json:"id"`
	// Image: Group logo image URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image"`
	// InvitationLevel: Who may invite new members, as LinkedIn reports it (e.g. ADMIN, ALL).
	InvitationLevel *string `json:"invitationLevel"`
	// MemberCount: Number of group members.
	MemberCount *int64 `json:"memberCount"`
	// Name: Group name.
	Name string `json:"name"`
	// PostApprovalEnabled: True when admins must approve posts before they appear.
	PostApprovalEnabled *bool `json:"postApprovalEnabled"`
	// PublicVisibility: True when the group is publicly visible (listed in search), false when unlisted.
	PublicVisibility *bool `json:"publicVisibility"`
	// Rules: Group rules as written by its admins.
	Rules *string `json:"rules"`
	// URL: Canonical LinkedIn group URL.
	URL string `json:"url"`
}

// LinkedinGroupAdmin is a generated object type.
//
// One group admin.
type LinkedinGroupAdmin struct {
	// FirstName: Admin first name.
	FirstName *string `json:"firstName,omitempty"`
	// Headline: Admin profile headline.
	Headline *string `json:"headline,omitempty"`
	// ID: LinkedIn member id of the admin.
	ID *string `json:"id,omitempty"`
	// Image: Admin profile picture URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// LastName: Admin last name.
	LastName *string `json:"lastName,omitempty"`
	// URL: Canonical LinkedIn profile URL of the admin.
	URL *string `json:"url,omitempty"`
}

// LinkedinGroupPostsInput is the request body for LinkedIn Group Posts (linkedin.group_posts).
type LinkedinGroupPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Which page of about 100 posts to return, starting at 1 (default 1). Page 2 continues where page 1 ended, going further back in time. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PostedLimit: Only return posts published within this window (default any). The window is applied to the page, so a page can come back with fewer posts or none.
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn group URL (e.g. https://www.linkedin.com/groups/1898033).
	URL string `json:"url"`
}

// LinkedinGroupPostsData is the data payload for LinkedIn Group Posts (linkedin.group_posts).
type LinkedinGroupPostsData struct {
	// Items: Posts in the group, newest first. A post the group admins pinned can come first on page 1. Populated whenever the provider has data for the entity.
	Items []LinkedinGroupPostsItem `json:"items"`
}

// LinkedinGroupPostsItem is a generated object type.
type LinkedinGroupPostsItem struct {
	// ArticleDescription: Description excerpt of the attached article, when present.
	ArticleDescription *string `json:"articleDescription,omitempty"`
	// ArticleImage: Cover image URL of the attached article. The query string is a signed token, so keep the URL intact.
	ArticleImage *string `json:"articleImage,omitempty"`
	// ArticleLinkLabel: Accessible link label LinkedIn renders for the attached article.
	ArticleLinkLabel *string `json:"articleLinkLabel,omitempty"`
	// ArticleSubtitle: Subtitle or source domain of the attached article.
	ArticleSubtitle *string `json:"articleSubtitle,omitempty"`
	// ArticleTitle: Title of the article attached to the post.
	ArticleTitle *string `json:"articleTitle,omitempty"`
	// ArticleURL: Destination URL of the attached article.
	ArticleURL *string `json:"articleUrl,omitempty"`
	// Author: The member who posted in the group.
	Author *LinkedinGroupPostsItemAuthor `json:"author,omitempty"`
	// ContentAttributes: Inline links, mentions and entity references in the post text, each with its character offset.
	ContentAttributes []map[string]any `json:"contentAttributes,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DocumentImage: Cover image URL of the attached document's first page, when present. The query string is a signed token, so keep the URL intact.
	DocumentImage *string `json:"documentImage,omitempty"`
	// DocumentPageCount: Number of pages in the attached document, when present.
	DocumentPageCount *int64 `json:"documentPageCount,omitempty"`
	// DocumentTitle: Title of the document (PDF carousel) attached to the post, when present.
	DocumentTitle *string `json:"documentTitle,omitempty"`
	// DocumentURL: Download URL of the attached document as a PDF, when present. The query string is a signed token that expires, so keep the URL intact.
	DocumentURL *string `json:"documentUrl,omitempty"`
	// Edited: Whether the post was edited after it was published.
	Edited *bool `json:"edited,omitempty"`
	// Engagement: Engagement metrics for the post.
	Engagement *LinkedinGroupPostsItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the post. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// NewsletterTitle: Title of the LinkedIn newsletter associated with the post, when present.
	NewsletterTitle *string `json:"newsletterTitle,omitempty"`
	// NewsletterURL: Canonical URL of the LinkedIn newsletter associated with the post, when present.
	NewsletterURL *string `json:"newsletterUrl,omitempty"`
	// Pinned: Whether the group admins pinned the post to the top of the group.
	Pinned *bool `json:"pinned,omitempty"`
	// PollClosed: Whether the attached poll is closed.
	PollClosed *bool `json:"pollClosed,omitempty"`
	// PollOptions: Options and public vote counts for an attached poll.
	PollOptions []LinkedinGroupPostsItemPollOption `json:"pollOptions,omitempty"`
	// PollQuestion: Question asked by an attached LinkedIn poll.
	PollQuestion *string `json:"pollQuestion,omitempty"`
	// PollTotalVotes: Total votes recorded by the attached poll.
	PollTotalVotes *int64 `json:"pollTotalVotes,omitempty"`
	// PostImages: Images attached to the post.
	PostImages []map[string]any `json:"postImages,omitempty"`
	// PostVideo: Video attached to the post, or null when absent.
	PostVideo map[string]any `json:"postVideo,omitempty"`
	// RepostArticleDescription: Description excerpt of the reposted post's article, when present.
	RepostArticleDescription *string `json:"repostArticleDescription,omitempty"`
	// RepostArticleImage: Image URL of the reposted post's article, when present.
	RepostArticleImage *string `json:"repostArticleImage,omitempty"`
	// RepostArticleLinkLabel: Accessible display label for the reposted post's article link, when present.
	RepostArticleLinkLabel *string `json:"repostArticleLinkLabel,omitempty"`
	// RepostArticleSubtitle: Subtitle or publisher label of the reposted post's article, when present.
	RepostArticleSubtitle *string `json:"repostArticleSubtitle,omitempty"`
	// RepostArticleTitle: Title of the article attached to the reposted post, when present.
	RepostArticleTitle *string `json:"repostArticleTitle,omitempty"`
	// RepostArticleURL: Canonical URL of the reposted post's article, when present.
	RepostArticleURL *string `json:"repostArticleUrl,omitempty"`
	// RepostAuthorHandle: Public LinkedIn profile handle of the reposted post's author, when present.
	RepostAuthorHandle *string `json:"repostAuthorHandle,omitempty"`
	// RepostAuthorHeadline: Headline or follower summary of the reposted post's author, when present.
	RepostAuthorHeadline *string `json:"repostAuthorHeadline,omitempty"`
	// RepostAuthorID: Stable LinkedIn identifier of the reposted post's author, when present.
	RepostAuthorID *string `json:"repostAuthorId,omitempty"`
	// RepostAuthorImage: Image URL of the reposted post's author, when present.
	RepostAuthorImage *string `json:"repostAuthorImage,omitempty"`
	// RepostAuthorName: Display name of the reposted post's author, when present.
	RepostAuthorName *string `json:"repostAuthorName,omitempty"`
	// RepostAuthorType: Author kind for the reposted post, when present.
	RepostAuthorType *string `json:"repostAuthorType,omitempty"`
	// RepostAuthorUniversalName: Universal LinkedIn name of the reposted post's company author, when present.
	RepostAuthorUniversalName *string `json:"repostAuthorUniversalName,omitempty"`
	// RepostAuthorURL: Canonical LinkedIn URL of the reposted post's author, when present.
	RepostAuthorURL *string `json:"repostAuthorUrl,omitempty"`
	// RepostCreatedUtc: UTC epoch timestamp in seconds (Unix time) when the reposted post was published. Multiply by 1000 for a JS Date in milliseconds.
	RepostCreatedUtc *float64 `json:"repostCreatedUtc,omitempty"`
	// RepostEngagement: Engagement metrics for the reposted post, when present.
	RepostEngagement *LinkedinGroupPostsItemRepostEngagement `json:"repostEngagement,omitempty"`
	// RepostID: Unique identifier of the reposted post, when present.
	RepostID *string `json:"repostId,omitempty"`
	// RepostImages: Images attached to the reposted post.
	RepostImages []LinkedinGroupPostsItemRepostImage `json:"repostImages,omitempty"`
	// RepostText: Text content of the reposted post, when present.
	RepostText *string `json:"repostText,omitempty"`
	// RepostURL: Canonical URL of the reposted post, when present.
	RepostURL *string `json:"repostUrl,omitempty"`
	// RepostVideoThumbnail: Video thumbnail image URL of the reposted post, when present.
	RepostVideoThumbnail *string `json:"repostVideoThumbnail,omitempty"`
	// RepostVideoURL: Video stream URL of the reposted post, when present. The query string is a signed token, so keep the URL intact.
	RepostVideoURL *string `json:"repostVideoUrl,omitempty"`
	// ShareURL: Shareable LinkedIn URL for the post.
	ShareURL *string `json:"shareUrl,omitempty"`
	// Text: Full text content of the post. Empty for a repost shared without added text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinGroupPostsItemAuthor is a generated object type.
//
// The member who posted in the group.
type LinkedinGroupPostsItemAuthor struct {
	// GroupAdmin: Whether LinkedIn labels the author as an admin of this group.
	GroupAdmin *bool `json:"groupAdmin,omitempty"`
	// Handle: Public identifier (vanity handle) of the author.
	Handle *string `json:"handle,omitempty"`
	// Headline: Profile headline of the author (the tagline under the name).
	Headline *string `json:"headline,omitempty"`
	// ID: LinkedIn identifier of the author.
	ID *string `json:"id,omitempty"`
	// Image: Author profile picture URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: LinkedIn profile URL of the author, with tracking query params stripped. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Display name of the author. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Type: Author kind, e.g. profile.
	Type *string `json:"type,omitempty"`
	// Website: Website URL the author shows on their profile, when present.
	Website *string `json:"website,omitempty"`
}

// LinkedinGroupPostsItemEngagement is a generated object type.
//
// Engagement metrics for the post.
type LinkedinGroupPostsItemEngagement struct {
	// Comments: Number of comments on the post.
	Comments *int64 `json:"comments,omitempty"`
	// Likes: Total reaction count on the post. Populated whenever the provider has data for the entity.
	Likes *int64 `json:"likes,omitempty"`
	// Reactions: Per-reaction-type breakdown of the reaction total.
	Reactions []LinkedinGroupPostsItemEngagementReaction `json:"reactions,omitempty"`
	// Shares: Number of shares/reposts of the post.
	Shares *int64 `json:"shares,omitempty"`
}

// LinkedinGroupPostsItemEngagementReaction is a generated object type.
type LinkedinGroupPostsItemEngagementReaction struct {
	// Count: Number of reactions of this type.
	Count *int64 `json:"count,omitempty"`
	// Type: Reaction type, e.g. LIKE, PRAISE, EMPATHY, INTEREST, APPRECIATION.
	Type *string `json:"type,omitempty"`
}

// LinkedinGroupPostsItemPollOption is a generated object type.
type LinkedinGroupPostsItemPollOption struct {
	// Text: Poll option text.
	Text string `json:"text"`
	// Votes: Votes recorded for this option.
	Votes int64 `json:"votes"`
}

// LinkedinGroupPostsItemRepostEngagement is a generated object type.
//
// Engagement metrics for the reposted post, when present.
type LinkedinGroupPostsItemRepostEngagement struct {
	// Comments: Number of comments on the reposted post.
	Comments *int64 `json:"comments,omitempty"`
	// Likes: Total reaction count on the reposted post.
	Likes *int64 `json:"likes,omitempty"`
	// Shares: Number of shares/reposts of the reposted post.
	Shares *int64 `json:"shares,omitempty"`
}

// LinkedinGroupPostsItemRepostImage is a generated object type.
type LinkedinGroupPostsItemRepostImage struct {
	// Height: Height of the reposted image in pixels.
	Height *int64 `json:"height,omitempty"`
	// URL: URL of an image attached to the reposted post.
	URL string `json:"url"`
	// Width: Width of the reposted image in pixels.
	Width *int64 `json:"width,omitempty"`
}

// LinkedinJobInput is the request body for LinkedIn Job (linkedin.job).
type LinkedinJobInput struct {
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
	// URL: Full LinkedIn job posting URL, e.g. https://www.linkedin.com/jobs/view/4431721875/.
	URL string `json:"url"`
}

// LinkedinJobData is the data payload for LinkedIn Job (linkedin.job).
//
// A single LinkedIn job posting with full detail: title, description, salary, applicant count, seniority, apply links, hiring team, and the hiring company.
type LinkedinJobData struct {
	// ApplicantTrackingSystem: Applicant tracking system behind the posting (e.g. Workday, Lever, Greenhouse), when LinkedIn reports one.
	ApplicantTrackingSystem *string `json:"applicantTrackingSystem,omitempty"`
	// Applicants: Number of applicants reported by LinkedIn. Populated whenever the provider has data for the entity.
	Applicants *int64 `json:"applicants,omitempty"`
	// ApplyURL: External company apply URL when the job applies off-site.
	ApplyURL *string `json:"applyUrl,omitempty"`
	// Benefits: Listed benefits.
	Benefits []string `json:"benefits,omitempty"`
	// City: City of the job location.
	City *string `json:"city,omitempty"`
	// Company: Hiring company details.
	Company *LinkedinJobDataCompany `json:"company,omitempty"`
	// Country: Country of the job location.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the job location.
	CountryCode *string `json:"countryCode,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the job was posted. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DescriptionText: Full job description as plain text. Populated whenever the provider has data for the entity.
	DescriptionText *string `json:"descriptionText,omitempty"`
	// EasyApplyURL: LinkedIn Easy Apply URL when available.
	EasyApplyURL *string `json:"easyApplyUrl,omitempty"`
	// EmploymentType: Employment type (e.g. full_time, contract, part_time).
	EmploymentType *string `json:"employmentType,omitempty"`
	// ExperienceLevel: Seniority / experience level (e.g. Mid-Senior level, Entry level).
	ExperienceLevel *string `json:"experienceLevel,omitempty"`
	// ExpireUtc: UTC epoch timestamp in seconds (Unix time) the posting expires. Multiply by 1000 for a JS Date in milliseconds.
	ExpireUtc *float64 `json:"expireUtc,omitempty"`
	// HiringTeam: LinkedIn members named on the posting as the hiring contacts.
	HiringTeam []LinkedinJobHiringTeam `json:"hiringTeam,omitempty"`
	// ID: LinkedIn job posting id.
	ID *string `json:"id,omitempty"`
	// Industries: Industries associated with the role.
	Industries []string `json:"industries,omitempty"`
	// JobState: Posting state reported by LinkedIn (e.g. LISTED, CLOSED).
	JobState *string `json:"jobState,omitempty"`
	// Location: Job location (city, region, or country).
	Location *string `json:"location,omitempty"`
	// Remote: Whether LinkedIn flags the role as remote-allowed.
	Remote *bool `json:"remote,omitempty"`
	// Salary: Salary range when disclosed by the poster.
	Salary *LinkedinJobDataSalary `json:"salary,omitempty"`
	// State: State or region of the job location.
	State *string `json:"state,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical LinkedIn job posting URL.
	URL string `json:"url"`
	// Views: Number of views LinkedIn reports for the posting.
	Views *int64 `json:"views,omitempty"`
	// WorkplaceType: Workplace type (e.g. remote, on_site, hybrid).
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// LinkedinJobDataCompany is a generated object type.
//
// Hiring company details.
type LinkedinJobDataCompany struct {
	// Description: Company About text.
	Description *string `json:"description,omitempty"`
	// EmployeeCount: Number of employees LinkedIn reports for the company.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// FollowerCount: Number of followers of the company page.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// ID: LinkedIn's numeric company id, as a string.
	ID *string `json:"id,omitempty"`
	// LinkedinURL: Canonical LinkedIn company URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Logo: Company logo image URL.
	Logo *string `json:"logo,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// UniversalName: Company LinkedIn universal (vanity) name.
	UniversalName *string `json:"universalName,omitempty"`
	// Website: Company website.
	Website *string `json:"website,omitempty"`
}

// LinkedinJobHiringTeam is a generated object type.
//
// One named hiring contact.
type LinkedinJobHiringTeam struct {
	// LinkedinURL: Canonical LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Member name.
	Name *string `json:"name,omitempty"`
	// Position: Member headline or job title.
	Position *string `json:"position,omitempty"`
}

// LinkedinJobDataSalary is a generated object type.
//
// Salary range when disclosed by the poster.
type LinkedinJobDataSalary struct {
	// Max: Maximum salary.
	Max *float64 `json:"max,omitempty"`
	// Min: Minimum salary.
	Min *float64 `json:"min,omitempty"`
	// Text: Salary as displayed (e.g. '300,000 - 330,000 USD').
	Text *string `json:"text,omitempty"`
}

// LinkedinJobsInput is the request body for LinkedIn Jobs (linkedin.jobs).
type LinkedinJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Filter to a specific company by name (e.g. Google).
	Company *string `json:"company,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of job listings.
	Cursor *string `json:"cursor,omitempty"`
	// EasyApply: When true, only return jobs offering LinkedIn Easy Apply.
	EasyApply *bool `json:"easyApply,omitempty"`
	// EmploymentType: Filter by employment type.
	EmploymentType *string `json:"employmentType,omitempty"`
	// ExperienceLevel: Filter by required seniority/experience level.
	ExperienceLevel *string `json:"experienceLevel,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Accepted for compatibility and ignored: each call returns one full page of up to 25 jobs at one flat price per call; follow nextCursor for more.
	Limit *int64 `json:"limit,omitempty"`
	// Location: City, region, or country to search within (e.g. United States, San Francisco).
	Location *string `json:"location,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PostedLimit: Only jobs posted within this window (past hour, 24 hours, week, or month).
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Job title or keywords to search. Supports LinkedIn boolean operators.
	Query string `json:"query"`
	// Salary: Filter by minimum base salary band (US dollars).
	Salary *string `json:"salary,omitempty"`
	// SortBy: Sort order: most recent (date) or best match (relevance).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Under10Applicants: When true, only return jobs with fewer than 10 applicants (lower competition).
	Under10Applicants *bool `json:"under10Applicants,omitempty"`
	// WorkplaceType: Filter by workplace type (remote, hybrid, or onsite).
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// LinkedinJobsData is the data payload for LinkedIn Jobs (linkedin.jobs).
type LinkedinJobsData struct {
	// Items: Full job listing records for the search. Populated whenever the provider has data for the entity.
	Items []LinkedinJobsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of job listings, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// LinkedinJobsItem is a generated object type.
//
// A LinkedIn job listing with full detail: title, description, salary, applicant count, seniority, company, and benefits.
type LinkedinJobsItem struct {
	// ApplicantTrackingSystem: Applicant tracking system behind the external apply link (e.g. Greenhouse).
	ApplicantTrackingSystem *string `json:"applicantTrackingSystem,omitempty"`
	// Applicants: Number of applicants reported by LinkedIn. Populated whenever the provider has data for the entity.
	Applicants *int64 `json:"applicants,omitempty"`
	// ApplyURL: External company apply URL when the job applies off-site.
	ApplyURL *string `json:"applyUrl,omitempty"`
	// Benefits: Listed benefits.
	Benefits []string `json:"benefits,omitempty"`
	// City: City of the job location.
	City *string `json:"city,omitempty"`
	// Company: Hiring company details.
	Company *LinkedinJobsItemCompany `json:"company,omitempty"`
	// Country: Country of the job location.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the job location.
	CountryCode *string `json:"countryCode,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the job was posted. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DescriptionText: Full job description as plain text. Populated whenever the provider has data for the entity.
	DescriptionText *string `json:"descriptionText,omitempty"`
	// EasyApplyURL: LinkedIn Easy Apply URL when available.
	EasyApplyURL *string `json:"easyApplyUrl,omitempty"`
	// EmploymentType: Employment type (e.g. full_time, contract, part_time).
	EmploymentType *string `json:"employmentType,omitempty"`
	// ExperienceLevel: Seniority / experience level (e.g. Mid-Senior level, Entry level).
	ExperienceLevel *string `json:"experienceLevel,omitempty"`
	// ExpireUtc: UTC epoch timestamp in seconds (Unix time) the posting expires. Multiply by 1000 for a JS Date in milliseconds.
	ExpireUtc *float64 `json:"expireUtc,omitempty"`
	// ID: LinkedIn job listing id.
	ID *string `json:"id,omitempty"`
	// Industries: Industries associated with the role.
	Industries []string `json:"industries,omitempty"`
	// JobState: Posting state reported by LinkedIn (e.g. LISTED, CLOSED).
	JobState *string `json:"jobState,omitempty"`
	// Location: Job location (city, region, or country).
	Location *string `json:"location,omitempty"`
	// Remote: Whether LinkedIn flags the role as remote-allowed.
	Remote *bool `json:"remote,omitempty"`
	// Salary: Salary range when disclosed by the poster.
	Salary *LinkedinJobsItemSalary `json:"salary,omitempty"`
	// State: State or region of the job location.
	State *string `json:"state,omitempty"`
	// Title: Job title.
	Title string `json:"title"`
	// URL: Canonical LinkedIn job listing URL.
	URL string `json:"url"`
	// Views: Number of views LinkedIn reports for the posting.
	Views *int64 `json:"views,omitempty"`
	// WorkplaceType: Workplace type (e.g. remote, on_site, hybrid).
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// LinkedinJobsItemCompany is a generated object type.
//
// Hiring company details.
type LinkedinJobsItemCompany struct {
	// Description: Company About text.
	Description *string `json:"description,omitempty"`
	// EmployeeCount: Number of employees LinkedIn reports for the company.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// FollowerCount: Number of followers of the company page.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// ID: LinkedIn's numeric company id, as a string.
	ID *string `json:"id,omitempty"`
	// LinkedinURL: Canonical LinkedIn company URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Logo: Company logo image URL.
	Logo *string `json:"logo,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// UniversalName: Company LinkedIn universal (vanity) name.
	UniversalName *string `json:"universalName,omitempty"`
	// Website: Company website.
	Website *string `json:"website,omitempty"`
}

// LinkedinJobsItemSalary is a generated object type.
//
// Salary range when disclosed by the poster.
type LinkedinJobsItemSalary struct {
	// Max: Maximum salary; null when the posting shows none.
	Max *float64 `json:"max,omitempty"`
	// Min: Minimum salary; null when the posting shows none.
	Min *float64 `json:"min,omitempty"`
	// Text: Salary as displayed (e.g. '300,000 - 330,000 USD').
	Text *string `json:"text,omitempty"`
}

// LinkedinJobsThinInput is the request body for LinkedIn Jobs (index) (linkedin.jobs_thin).
type LinkedinJobsThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Filter to a specific company by its LinkedIn numeric company id.
	CompanyID *string `json:"companyId,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of job listings.
	Cursor *string `json:"cursor,omitempty"`
	// EmploymentType: Filter by employment type.
	EmploymentType *string `json:"employmentType,omitempty"`
	// ExperienceLevel: Filter by required seniority/experience level.
	ExperienceLevel *string `json:"experienceLevel,omitempty"`
	// GeoID: LinkedIn geo id to target a precise location (e.g. 103644278 for the United States); more exact than the free-text location.
	GeoID *string `json:"geoId,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Accepted for compatibility and ignored: each call returns one full source page (10 or 25 jobs depending on source); follow nextCursor for more.
	Limit *int64 `json:"limit,omitempty"`
	// Location: City, region, or country to search within.
	Location *string `json:"location,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PostedLimit: Only jobs posted within this window (past 24 hours, week, or month).
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Job title or keywords to search.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `logoUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// WorkplaceType: Filter by workplace type (remote, hybrid, or onsite).
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// LinkedinJobsThinData is the data payload for LinkedIn Jobs (index) (linkedin.jobs_thin).
type LinkedinJobsThinData struct {
	// Items: Job listing index records for the search. Populated whenever the provider has data for the entity.
	Items []LinkedinJobsThinItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of job listings, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// LinkedinJobsThinItem is a generated object type.
//
// A LinkedIn job listing index entry: title, company, location, posting date, and the listing URL.
type LinkedinJobsThinItem struct {
	// Company: Hiring company name. Populated whenever the provider has data for the entity.
	Company *string `json:"company,omitempty"`
	// CompanyURL: Canonical LinkedIn company URL.
	CompanyURL *string `json:"companyUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: LinkedIn job listing id.
	ID *string `json:"id,omitempty"`
	// Location: Job location (city, region). Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// LogoURL: Hiring company logo image URL.
	LogoURL *string `json:"logoUrl,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical LinkedIn job listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinPostInput is the request body for LinkedIn Post (linkedin.post).
type LinkedinPostInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `image`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn post or article URL.
	URL string `json:"url"`
}

// LinkedinPostData is the data payload for LinkedIn Post (linkedin.post).
type LinkedinPostData struct {
	// Author: Name of the post author. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorImage: Author avatar or company logo image URL, or null when the serving source does not carry one. The query string is a signed token, so keep the URL intact.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorURL: LinkedIn URL of the post author.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Comments: Number of comments on the post.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Image: First image attached to the post, or null when the serving source does not carry one. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// Text: Text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Title of the post.
	Title string `json:"title"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinPostCommentsInput is the request body for LinkedIn Post Comments (linkedin.post_comments).
type LinkedinPostCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of comments to return.
	Limit *int64 `json:"limit,omitempty"`
	// PostedLimit: Only return comments posted within this window (default any).
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the LinkedIn post to list comments for.
	URL string `json:"url"`
}

// LinkedinPostCommentsData is the data payload for LinkedIn Post Comments (linkedin.post_comments).
type LinkedinPostCommentsData struct {
	// Items: The post's comments. Populated whenever the provider has data for the entity.
	Items []LinkedinPostCommentsItem `json:"items"`
}

// LinkedinPostCommentsItem is a generated object type.
type LinkedinPostCommentsItem struct {
	// Actor: The commenter (a profile or a company).
	Actor *LinkedinPostCommentsItemActor `json:"actor,omitempty"`
	// Commentary: Full text of the comment. Populated whenever the provider has data for the entity.
	Commentary string `json:"commentary"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Edited: Whether the comment has been edited.
	Edited *bool `json:"edited,omitempty"`
	// Engagement: Engagement metrics for the comment.
	Engagement *LinkedinPostCommentsItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the comment. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Pinned: Whether the comment is pinned on the post.
	Pinned *bool `json:"pinned,omitempty"`
	// URL: Canonical permalink URL of the comment. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinkedinPostCommentsItemActor is a generated object type.
//
// The commenter (a profile or a company).
type LinkedinPostCommentsItemActor struct {
	// ID: LinkedIn identifier of the commenter.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL of the commenter. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Canonical LinkedIn URL of the commenter. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Display name of the commenter. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Position: Commenter's headline or job title as displayed. Populated whenever the provider has data for the entity.
	Position *string `json:"position,omitempty"`
	// Type: Commenter kind, e.g. 'profile' or 'company'.
	Type *string `json:"type,omitempty"`
}

// LinkedinPostCommentsItemEngagement is a generated object type.
//
// Engagement metrics for the comment.
type LinkedinPostCommentsItemEngagement struct {
	// Comments: Number of replies to the comment.
	Comments *int64 `json:"comments,omitempty"`
	// Likes: Number of likes on the comment.
	Likes *int64 `json:"likes,omitempty"`
}

// LinkedinPostReactionsInput is the request body for LinkedIn Post Reactions (linkedin.post_reactions).
type LinkedinPostReactionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of reactions to return (1-100, default 100).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `postId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: URL of the LinkedIn post to list reactions for (a /posts/...-activity-... or /feed/update/urn:li:activity:... link).
	URL string `json:"url"`
}

// LinkedinPostReactionsData is the data payload for LinkedIn Post Reactions (linkedin.post_reactions).
type LinkedinPostReactionsData struct {
	// Items: Reactions on the post, one record per reactor.
	Items []LinkedinPostReactionsItem `json:"items"`
}

// LinkedinPostReactionsItem is a generated object type.
type LinkedinPostReactionsItem struct {
	// Actor: The reactor - the person or company that reacted.
	Actor LinkedinPostReactionsItemActor `json:"actor"`
	// ID: LinkedIn identifier of the reaction.
	ID *string `json:"id,omitempty"`
	// PostID: LinkedIn URN of the post that was reacted to.
	PostID *string `json:"postId,omitempty"`
	// ReactionType: Reaction kind (e.g. LIKE, PRAISE, EMPATHY, INTEREST, APPRECIATION, ENTERTAINMENT).
	ReactionType string `json:"reactionType"`
}

// LinkedinPostReactionsItemActor is a generated object type.
//
// The reactor - the person or company that reacted.
type LinkedinPostReactionsItemActor struct {
	// ID: LinkedIn member or company id of the reactor. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// LinkedinURL: Canonical LinkedIn profile or company URL of the reactor. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Full name of the reactor (or company name). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PictureURL: Profile picture URL of the reactor.
	PictureURL *string `json:"pictureUrl,omitempty"`
	// Position: Reactor's current job title / headline (or follower count for a company). Populated whenever the provider has data for the entity.
	Position *string `json:"position,omitempty"`
}

// LinkedinPostTranscriptInput is the request body for LinkedIn Post Transcript (linkedin.post_transcript).
type LinkedinPostTranscriptInput struct {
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
	// URL: The full URL of the LinkedIn post to get the video transcript from.
	URL string `json:"url"`
}

// LinkedinPostTranscriptData is the data payload for LinkedIn Post Transcript (linkedin.post_transcript).
type LinkedinPostTranscriptData struct {
	// Transcript: Populated whenever the provider has data for the entity.
	Transcript             string `json:"transcript"`
	TranscriptNotAvailable bool   `json:"transcriptNotAvailable"`
	URL                    string `json:"url"`
}

// LinkedinProfileInput is the request body for LinkedIn Profile (linkedin.profile).
type LinkedinProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `topSkills` or `workplaceType`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn profile URL.
	URL string `json:"url"`
}

// LinkedinProfileData is the data payload for LinkedIn Profile (linkedin.profile).
type LinkedinProfileData struct {
	// About: About/summary text of the profile.
	About *string `json:"about,omitempty"`
	// Certifications: Licenses and certifications.
	Certifications []LinkedinProfileCertification `json:"certifications,omitempty"`
	// City: City of the profile owner.
	City *string `json:"city,omitempty"`
	// ConnectionsCount: Number of connections.
	ConnectionsCount *int64 `json:"connectionsCount,omitempty"`
	// Country: Country of the profile owner.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the profile owner.
	CountryCode *string `json:"countryCode,omitempty"`
	// CoverImage: Profile cover (banner) image URL. The query string is a signed token, so keep the URL intact.
	CoverImage *string `json:"coverImage,omitempty"`
	// Creator: Whether the member is in LinkedIn creator mode.
	Creator *bool `json:"creator,omitempty"`
	// CreatorHashtags: Hashtags the member lists as the topics they post about in creator mode, for example "#ai". Null when the serving source does not report them.
	CreatorHashtags []string `json:"creatorHashtags,omitempty"`
	// CurrentPosition: The member's current role(s).
	CurrentPosition []LinkedinProfileCurrentPosition `json:"currentPosition,omitempty"`
	// Education: Education entries.
	Education []LinkedinProfileEducation `json:"education,omitempty"`
	// Experience: Full work experience with titles, descriptions, dates, and per-role skills. Populated whenever the provider has data for the entity.
	Experience []LinkedinProfileExperience `json:"experience,omitempty"`
	// FirstName: First name of the profile owner.
	FirstName string `json:"firstName"`
	// FollowerCount: Number of followers.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// Headline: Professional headline shown under the name. Populated whenever the provider has data for the entity.
	Headline string `json:"headline"`
	// Hiring: Whether the member shows the Hiring badge.
	Hiring *bool `json:"hiring,omitempty"`
	// HonorsAndAwards: Honors and awards.
	HonorsAndAwards []LinkedinProfileHonorsAndAward `json:"honorsAndAwards,omitempty"`
	// ID: LinkedIn member identifier.
	ID *string `json:"id,omitempty"`
	// Industry: Industry the member lists on their profile, for example "Research". Sources name some industries differently ("Research" or "Research Services"). Null when the member lists none or the serving source does not report it.
	Industry *string `json:"industry,omitempty"`
	// Influencer: Whether LinkedIn marks the member as an influencer.
	Influencer *bool `json:"influencer,omitempty"`
	// Interests: What the member follows on LinkedIn, grouped by kind as the profile shows it (for example Top Voices, Companies or Groups). Null when the serving source does not report it.
	Interests []LinkedinProfileInterest `json:"interests,omitempty"`
	// Languages: Languages, as returned by LinkedIn when present.
	Languages []any `json:"languages,omitempty"`
	// LastName: Last name of the profile owner.
	LastName string `json:"lastName"`
	// Location: Location of the profile owner.
	Location *string `json:"location,omitempty"`
	// MemberSince: Year and month the member joined LinkedIn. Null when the serving source does not report it.
	MemberSince *LinkedinProfileDataMemberSince `json:"memberSince,omitempty"`
	// OpenToWork: Whether the member is open to work.
	OpenToWork *bool `json:"openToWork,omitempty"`
	// Photo: URL of the profile photo.
	Photo *string `json:"photo,omitempty"`
	// Premium: Whether the member has LinkedIn Premium.
	Premium *bool `json:"premium,omitempty"`
	// PrimaryLanguage: Language code of the profile's primary language, for example "en". Null when the serving source does not report it.
	PrimaryLanguage *string `json:"primaryLanguage,omitempty"`
	// Projects: Projects, as returned by LinkedIn when present.
	Projects []LinkedinProfileProject `json:"projects,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (the /in/ handle).
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// Publications: Publications.
	Publications []LinkedinProfilePublication `json:"publications,omitempty"`
	// RecommendationsGiven: Recommendations the member has written for other people. Null when the serving source does not report them.
	RecommendationsGiven []LinkedinProfileRecommendationsGiven `json:"recommendationsGiven,omitempty"`
	// SimilarProfiles: Profiles LinkedIn shows beside this one as similar (people also viewed). Null when the serving source does not report them.
	SimilarProfiles []LinkedinProfileSimilarProfile `json:"similarProfiles,omitempty"`
	// Skills: The member's skills: an object per skill, or a bare skill name when LinkedIn shows no endorsed-skills section.
	Skills []LinkedinProfileSkill `json:"skills,omitempty"`
	// State: State or region of the profile owner.
	State *string `json:"state,omitempty"`
	// TopSkills: The member's top skills, as free-form strings when present.
	TopSkills []any `json:"topSkills,omitempty"`
	// URL: Canonical LinkedIn profile URL.
	URL string `json:"url"`
	// Verified: Whether the profile is identity-verified.
	Verified *bool `json:"verified,omitempty"`
	// Websites: Websites the member lists on their profile. Null when the member lists none or the serving source does not report them.
	Websites []string `json:"websites,omitempty"`
}

// LinkedinProfileCertification is a generated object type.
type LinkedinProfileCertification struct {
	// IssuedAt: Issue date text.
	IssuedAt *string `json:"issuedAt,omitempty"`
	// IssuedBy: Issuing organization.
	IssuedBy *string `json:"issuedBy,omitempty"`
	// Title: Certification title.
	Title *string `json:"title,omitempty"`
}

// LinkedinProfileCurrentPosition is a generated object type.
type LinkedinProfileCurrentPosition struct {
	// CompanyID: LinkedIn's numeric company id, as a string.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Company LinkedIn URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name.
	CompanyName *string `json:"companyName,omitempty"`
	// Duration: Human-readable tenure, e.g. '12 yrs 6 mos'.
	Duration *string `json:"duration,omitempty"`
	// Location: Role location.
	Location *string `json:"location,omitempty"`
	// Position: Job title.
	Position *string `json:"position,omitempty"`
}

// LinkedinProfileEducation is a generated object type.
type LinkedinProfileEducation struct {
	// Degree: Degree earned.
	Degree *string `json:"degree,omitempty"`
	// EndDate: End date text.
	EndDate *string `json:"endDate,omitempty"`
	// FieldOfStudy: Field of study.
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	// School: School name.
	School string `json:"school"`
	// SchoolID: LinkedIn's numeric school id, as a string.
	SchoolID *string `json:"schoolId,omitempty"`
	// SchoolLogo: School logo URL. The query string is a signed token, so keep the URL intact. Null when the school has no logo or the serving source does not report it.
	SchoolLogo *string `json:"schoolLogo,omitempty"`
	// SchoolURL: School LinkedIn URL.
	SchoolURL *string `json:"schoolUrl,omitempty"`
	// StartDate: Start date text.
	StartDate *string `json:"startDate,omitempty"`
}

// LinkedinProfileExperience is a generated object type.
type LinkedinProfileExperience struct {
	// CompanyID: LinkedIn's numeric company id, as a string.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Company LinkedIn URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyLogo: Company logo URL. The query string is a signed token, so keep the URL intact. Null when the company has no logo or the serving source does not report it.
	CompanyLogo *string `json:"companyLogo,omitempty"`
	// CompanyName: Company name.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Role description.
	Description *string `json:"description,omitempty"`
	// Duration: Human-readable tenure, e.g. '3 yrs 2 mos'.
	Duration *string `json:"duration,omitempty"`
	// EmploymentType: Employment type, e.g. 'Full-time'.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndDate: End date text, e.g. 'Present'.
	EndDate *string `json:"endDate,omitempty"`
	// Location: Role location.
	Location *string `json:"location,omitempty"`
	// Position: Job title. Populated whenever the provider has data for the entity.
	Position string `json:"position"`
	// Skills: Skills associated with this role.
	Skills []any `json:"skills,omitempty"`
	// StartDate: Start date text, e.g. 'Feb 2014'.
	StartDate *string `json:"startDate,omitempty"`
	// WorkplaceType: Workplace type, e.g. 'Remote' or 'On-site'.
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// LinkedinProfileHonorsAndAward is a generated object type.
type LinkedinProfileHonorsAndAward struct {
	// Description: Award description.
	Description *string `json:"description,omitempty"`
	// IssuedAt: Issue date text.
	IssuedAt *string `json:"issuedAt,omitempty"`
	// IssuedBy: Issuing organization.
	IssuedBy *string `json:"issuedBy,omitempty"`
	// Title: Award title.
	Title *string `json:"title,omitempty"`
}

// LinkedinProfileInterest is a generated object type.
type LinkedinProfileInterest struct {
	// Category: Kind of interest, for example "Top Voices".
	Category *string `json:"category,omitempty"`
	// Items: The people, companies or groups followed in this category.
	Items []LinkedinProfileInterestItem `json:"items,omitempty"`
}

// LinkedinProfileInterestItem is a generated object type.
type LinkedinProfileInterestItem struct {
	// Caption: Caption LinkedIn shows, for example "10,364,506 followers".
	Caption *string `json:"caption,omitempty"`
	// Image: Image URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// Name: Name of the person, company or group.
	Name *string `json:"name,omitempty"`
	// Subtitle: Headline or description shown under the name.
	Subtitle *string `json:"subtitle,omitempty"`
	// URL: LinkedIn URL of the person, company or group.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileDataMemberSince is a generated object type.
//
// Year and month the member joined LinkedIn. Null when the serving source does not report it.
type LinkedinProfileDataMemberSince struct {
	// Month: Month the member joined LinkedIn, 1 for January.
	Month *int64 `json:"month,omitempty"`
	// Year: Year the member joined LinkedIn.
	Year *int64 `json:"year,omitempty"`
}

// LinkedinProfileProject is a generated object type.
type LinkedinProfileProject struct {
	// Contributors: People listed as working on the project. Null when the serving source does not report them.
	Contributors []LinkedinProfileProjectContributor `json:"contributors,omitempty"`
	// URL: Link the member attached to the project. Null when there is none or the serving source does not report it.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileProjectContributor is a generated object type.
type LinkedinProfileProjectContributor struct {
	// Headline: Profile headline, or null when LinkedIn shows none.
	Headline *string `json:"headline,omitempty"`
	// Name: Full name.
	Name *string `json:"name,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (the /in/ handle), or null when LinkedIn shows none.
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// URL: LinkedIn profile URL, or null when LinkedIn links none.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfilePublication is a generated object type.
type LinkedinProfilePublication struct {
	// Authors: Co-authors listed on the publication, the member included. Null when the serving source does not report them.
	Authors []LinkedinProfilePublicationAuthor `json:"authors,omitempty"`
	// Description: Publication description.
	Description *string `json:"description,omitempty"`
	// PublishedText: Publisher and/or date text as shown on LinkedIn.
	PublishedText *string `json:"publishedText,omitempty"`
	// Title: Publication title.
	Title *string `json:"title,omitempty"`
	// URL: Link to the publication. Null when there is none or the serving source does not report it.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfilePublicationAuthor is a generated object type.
type LinkedinProfilePublicationAuthor struct {
	// Headline: Profile headline, or null when LinkedIn shows none.
	Headline *string `json:"headline,omitempty"`
	// Name: Full name.
	Name *string `json:"name,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (the /in/ handle), or null when LinkedIn shows none.
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// URL: LinkedIn profile URL, or null when LinkedIn links none.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileRecommendationsGiven is a generated object type.
type LinkedinProfileRecommendationsGiven struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, so the time of day is then midnight UTC.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// RecipientHeadline: Headline of the person recommended.
	RecipientHeadline *string `json:"recipientHeadline,omitempty"`
	// RecipientName: Full name of the person recommended.
	RecipientName *string `json:"recipientName,omitempty"`
	// RecipientURL: LinkedIn profile URL of the person recommended.
	RecipientURL *string `json:"recipientUrl,omitempty"`
	// Text: Text of the recommendation.
	Text *string `json:"text,omitempty"`
}

// LinkedinProfileSimilarProfile is a generated object type.
type LinkedinProfileSimilarProfile struct {
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// Headline: Headline or current role, for example "CTO at Anthropic".
	Headline *string `json:"headline,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (the /in/ handle).
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// URL: LinkedIn profile URL.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileSkill is a generated object type.
type LinkedinProfileSkill struct {
	// Endorsements: Endorsement count as LinkedIn shows it, e.g. '23 endorsements'. Null from a source that does not read endorsements; name it in requireFields to be served by one that does.
	Endorsements *string `json:"endorsements,omitempty"`
	// Name: Skill name.
	Name *string `json:"name,omitempty"`
	// Positions: Where the skill was used or who endorsed it, as LinkedIn shows it, e.g. 'Endorsed by 3 colleagues at Rippling'. Null from a source that does not read them; name it in requireFields to be served by one that does.
	Positions []string `json:"positions,omitempty"`
}

// LinkedinProfileCommentsInput is the request body for LinkedIn Profile Comments (linkedin.profile_comments).
type LinkedinProfileCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of comments to return.
	Limit *int64 `json:"limit,omitempty"`
	// PostedLimit: Only return comments posted within this window (default any).
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `edited` or `isAuthor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a comment that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the LinkedIn member profile whose comments on other people's posts should be listed.
	URL string `json:"url"`
}

// LinkedinProfileCommentsData is the data payload for LinkedIn Profile Comments (linkedin.profile_comments).
type LinkedinProfileCommentsData struct {
	// Items: Comments this member left on other people's posts, newest first, each with the post it was left on. Populated whenever the provider has data for the entity.
	Items []LinkedinProfileCommentsItem `json:"items"`
}

// LinkedinProfileCommentsItem is a generated object type.
type LinkedinProfileCommentsItem struct {
	// Actor: The member who left the comment (a profile or a company).
	Actor *LinkedinProfileCommentsItemActor `json:"actor,omitempty"`
	// Commentary: Full text of the comment the member left. Populated whenever the provider has data for the entity.
	Commentary string `json:"commentary"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Edited: Whether the comment has been edited. Null when the serving source does not report it.
	Edited *bool `json:"edited,omitempty"`
	// Engagement: Engagement metrics for the comment.
	Engagement *LinkedinProfileCommentsItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the comment. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsAuthor: Whether the commenter is also the author of the post. Null when the serving source does not report it.
	IsAuthor *bool `json:"isAuthor,omitempty"`
	// Post: The post the comment was left on, so the comment can be read in context. Populated whenever the provider has data for the entity.
	Post *LinkedinProfileCommentsItemPost `json:"post,omitempty"`
	// URL: Canonical permalink URL of the comment. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileCommentsItemActor is a generated object type.
//
// The member who left the comment (a profile or a company).
type LinkedinProfileCommentsItemActor struct {
	// ID: LinkedIn identifier of the commenter.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL of the commenter. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Canonical LinkedIn URL of the commenter. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Display name of the commenter. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Position: Commenter's headline or job title as displayed. Populated whenever the provider has data for the entity.
	Position *string `json:"position,omitempty"`
	// Type: Commenter kind, e.g. 'profile' or 'company'.
	Type *string `json:"type,omitempty"`
}

// LinkedinProfileCommentsItemEngagement is a generated object type.
//
// Engagement metrics for the comment.
type LinkedinProfileCommentsItemEngagement struct {
	// Comments: Number of replies to the comment.
	Comments *int64 `json:"comments,omitempty"`
	// Likes: Number of likes on the comment.
	Likes *int64 `json:"likes,omitempty"`
	// Shares: Number of shares of the comment.
	Shares *int64 `json:"shares,omitempty"`
}

// LinkedinProfileCommentsItemPost is a generated object type.
//
// The post the comment was left on, so the comment can be read in context. Populated whenever the provider has data for the entity.
type LinkedinProfileCommentsItemPost struct {
	// Author: Author of the post that was commented on.
	Author *LinkedinProfileCommentsItemPostAuthor `json:"author,omitempty"`
	// Engagement: Public engagement totals on the post that was commented on.
	Engagement *LinkedinProfileCommentsItemPostEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the LinkedIn post that was commented on.
	ID *string `json:"id,omitempty"`
	// PostedUtc: UTC epoch timestamp in seconds (Unix time) when the post was published. Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	PostedUtc *float64 `json:"postedUtc,omitempty"`
	// Text: Text content of the post that was commented on. Empty when the post carries no commentary of its own, such as a bare reshare or an image-only post. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// URL: Canonical LinkedIn URL of the post that was commented on. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileCommentsItemPostAuthor is a generated object type.
//
// Author of the post that was commented on.
type LinkedinProfileCommentsItemPostAuthor struct {
	// Headline: Public headline or company follower summary for the post author.
	Headline *string `json:"headline,omitempty"`
	// Image: Profile or company image URL of the post author. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Name: Display name of the post author. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// ProfileURL: Canonical LinkedIn profile or company URL of the post author. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (vanity slug) of the post author, for example "williamhgates". Stable across lanes, unlike the raw id.
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
}

// LinkedinProfileCommentsItemPostEngagement is a generated object type.
//
// Public engagement totals on the post that was commented on.
type LinkedinProfileCommentsItemPostEngagement struct {
	// Comments: Total comment count on the post.
	Comments *int64 `json:"comments,omitempty"`
	// Reactions: Total reaction count on the post.
	Reactions *int64 `json:"reactions,omitempty"`
	// Reposts: Total repost or share count on the post.
	Reposts *int64 `json:"reposts,omitempty"`
}

// LinkedinProfilePostsFullInput is the request body for LinkedIn Profile Posts (full) (linkedin.profile_posts_full).
type LinkedinProfilePostsFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ContextCountry: Regional LinkedIn context used when retrieving posts.
	ContextCountry *string `json:"contextCountry,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeQuotePosts: Whether to include quote posts that add commentary to shared content.
	IncludeQuotePosts *bool `json:"includeQuotePosts,omitempty"`
	// IncludeReposts: Whether to include reposts that share content without added commentary.
	IncludeReposts *bool `json:"includeReposts,omitempty"`
	// Limit: Most posts to return (1-100, default 10). Ignored on sources that page: each call returns one full page of 50 posts; follow nextCursor for more. Sources that cannot page return up to `limit` posts in one call with no nextCursor.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PostedLimit: Only return posts published within this relative time window.
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PostedLimitDate: Only return posts published on or after this date or timestamp, using a JavaScript-compatible date-time string.
	PostedLimitDate *string `json:"postedLimitDate,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the public LinkedIn profile whose posts should be returned.
	URL string `json:"url"`
}

// LinkedinProfilePostsFullData is the data payload for LinkedIn Profile Posts (full) (linkedin.profile_posts_full).
type LinkedinProfilePostsFullData struct {
	// Items: Recent enriched posts published by the profile. Populated whenever the provider has data for the entity.
	Items []LinkedinProfilePostsFullItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of posts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// LinkedinProfilePostsFullItem is a generated object type.
type LinkedinProfilePostsFullItem struct {
	// ArticleDescription: Description excerpt of the attached article, when present.
	ArticleDescription *string `json:"articleDescription,omitempty"`
	// ArticleImage: Image URL of the attached article, when present.
	ArticleImage *string `json:"articleImage,omitempty"`
	// ArticleImageHeight: Height of the attached article image in pixels.
	ArticleImageHeight *int64 `json:"articleImageHeight,omitempty"`
	// ArticleImageWidth: Width of the attached article image in pixels.
	ArticleImageWidth *int64 `json:"articleImageWidth,omitempty"`
	// ArticleLinkLabel: Accessible display label for the attached article link, when present.
	ArticleLinkLabel *string `json:"articleLinkLabel,omitempty"`
	// ArticleSubtitle: Subtitle or publisher label of the attached article, when present.
	ArticleSubtitle *string `json:"articleSubtitle,omitempty"`
	// ArticleTitle: Title of the attached article, when present.
	ArticleTitle *string `json:"articleTitle,omitempty"`
	// ArticleURL: Canonical URL of the attached article, when present.
	ArticleURL *string `json:"articleUrl,omitempty"`
	// Author: Detailed identity and publication information for the post author. Populated whenever the provider has data for the entity.
	Author *LinkedinProfilePostsFullItemAuthor `json:"author,omitempty"`
	// ContentAnnotations: Structured mentions and links embedded in the post text.
	ContentAnnotations []LinkedinProfilePostsFullItemContentAnnotation `json:"contentAnnotations,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Engagement: Engagement totals and reaction breakdown for the post. Populated whenever the provider has data for the entity.
	Engagement *LinkedinProfilePostsFullItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the LinkedIn post. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Images attached to the post.
	Images []LinkedinProfilePostsFullItemImage `json:"images,omitempty"`
	// NewsletterTitle: Title of the LinkedIn newsletter associated with the post, when present.
	NewsletterTitle *string `json:"newsletterTitle,omitempty"`
	// NewsletterURL: Canonical URL of the LinkedIn newsletter associated with the post, when present.
	NewsletterURL *string `json:"newsletterUrl,omitempty"`
	// PublicationURL: Canonical LinkedIn feed publication URL for the post. Populated whenever the provider has data for the entity.
	PublicationURL *string `json:"publicationUrl,omitempty"`
	// RepostArticleDescription: Description excerpt of the reposted post's article, when present.
	RepostArticleDescription *string `json:"repostArticleDescription,omitempty"`
	// RepostArticleImage: Image URL of the reposted post's article, when present.
	RepostArticleImage *string `json:"repostArticleImage,omitempty"`
	// RepostArticleImageHeight: Height of the reposted post's article image in pixels.
	RepostArticleImageHeight *int64 `json:"repostArticleImageHeight,omitempty"`
	// RepostArticleImageWidth: Width of the reposted post's article image in pixels.
	RepostArticleImageWidth *int64 `json:"repostArticleImageWidth,omitempty"`
	// RepostArticleLinkLabel: Accessible display label for the reposted post's article link, when present.
	RepostArticleLinkLabel *string `json:"repostArticleLinkLabel,omitempty"`
	// RepostArticleSubtitle: Subtitle or publisher label of the reposted post's article, when present.
	RepostArticleSubtitle *string `json:"repostArticleSubtitle,omitempty"`
	// RepostArticleTitle: Title of the article attached to the reposted post, when present.
	RepostArticleTitle *string `json:"repostArticleTitle,omitempty"`
	// RepostArticleURL: Canonical URL of the reposted post's article, when present.
	RepostArticleURL *string `json:"repostArticleUrl,omitempty"`
	// RepostAuthorHandle: Public LinkedIn profile handle of the reposted post's author, when present.
	RepostAuthorHandle *string `json:"repostAuthorHandle,omitempty"`
	// RepostAuthorHeadline: Headline or follower summary of the reposted post's author, when present.
	RepostAuthorHeadline *string `json:"repostAuthorHeadline,omitempty"`
	// RepostAuthorID: Stable LinkedIn identifier of the reposted post's author, when present.
	RepostAuthorID *string `json:"repostAuthorId,omitempty"`
	// RepostAuthorImage: Image URL of the reposted post's author, when present.
	RepostAuthorImage *string `json:"repostAuthorImage,omitempty"`
	// RepostAuthorName: Display name of the reposted post's author, when present.
	RepostAuthorName *string `json:"repostAuthorName,omitempty"`
	// RepostAuthorType: Author kind for the reposted post, when present.
	RepostAuthorType *string `json:"repostAuthorType,omitempty"`
	// RepostAuthorUniversalName: Universal LinkedIn name of the reposted post's company author, when present.
	RepostAuthorUniversalName *string `json:"repostAuthorUniversalName,omitempty"`
	// RepostAuthorURL: Canonical LinkedIn URL of the reposted post's author, when present.
	RepostAuthorURL *string `json:"repostAuthorUrl,omitempty"`
	// RepostCreatedUtc: UTC epoch timestamp in seconds (Unix time) when the reposted post was published. Multiply by 1000 for a JS Date in milliseconds.
	RepostCreatedUtc *float64 `json:"repostCreatedUtc,omitempty"`
	// RepostID: Unique identifier of the reposted post, when present.
	RepostID *string `json:"repostId,omitempty"`
	// RepostImages: Images attached to the reposted post.
	RepostImages []LinkedinProfilePostsFullItemRepostImage `json:"repostImages,omitempty"`
	// RepostText: Text content of the reposted post, when present.
	RepostText *string `json:"repostText,omitempty"`
	// RepostURL: Canonical URL of the reposted post, when present.
	RepostURL *string `json:"repostUrl,omitempty"`
	// SocialContent: LinkedIn visibility and action flags for the post.
	SocialContent *LinkedinProfilePostsFullItemSocialContent `json:"socialContent,omitempty"`
	// Text: Text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Type: LinkedIn record type reported for the post.
	Type *string `json:"type,omitempty"`
	// URL: Canonical LinkedIn URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoThumbnail: Thumbnail URL of the attached video, when present.
	VideoThumbnail *string `json:"videoThumbnail,omitempty"`
	// VideoURL: URL of the attached video, when present.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// LinkedinProfilePostsFullItemAuthor is a generated object type.
//
// Detailed identity and publication information for the post author. Populated whenever the provider has data for the entity.
type LinkedinProfilePostsFullItemAuthor struct {
	// Handle: Public LinkedIn profile handle of the author. Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// Headline: Professional headline or follower summary displayed for the author. Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// ID: Stable LinkedIn identifier of the author. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// Image: Profile or company image URL of the author. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ImageHeight: Height of the author image in pixels.
	ImageHeight *int64 `json:"imageHeight,omitempty"`
	// ImageWidth: Width of the author image in pixels.
	ImageWidth *int64 `json:"imageWidth,omitempty"`
	// Name: Display name of the author. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// ProfileURL: Canonical LinkedIn profile or company URL of the author. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Type: Author kind, such as profile or company. Populated whenever the provider has data for the entity.
	Type *string `json:"type,omitempty"`
	// UniversalName: Universal LinkedIn name used for company authors, when present.
	UniversalName *string `json:"universalName,omitempty"`
	// Website: Publication or website URL displayed by the author.
	Website *string `json:"website,omitempty"`
	// WebsiteLabel: Display label for the author's publication or website link.
	WebsiteLabel *string `json:"websiteLabel,omitempty"`
}

// LinkedinProfilePostsFullItemContentAnnotation is a generated object type.
type LinkedinProfilePostsFullItemContentAnnotation struct {
	// CompanyID: LinkedIn identifier of a mentioned company, when present.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyName: Display name of a mentioned company, when present.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyURL: Canonical LinkedIn URL of a mentioned company, when present.
	CompanyURL *string `json:"companyUrl,omitempty"`
	// Hyperlink: Canonical hyperlink attached to the annotation, when present.
	Hyperlink *string `json:"hyperlink,omitempty"`
	// Length: Length of the annotated text span.
	Length *int64 `json:"length,omitempty"`
	// ProfileFirstName: First name of a mentioned profile, when present.
	ProfileFirstName *string `json:"profileFirstName,omitempty"`
	// ProfileHandle: Public LinkedIn handle of a mentioned profile, when present.
	ProfileHandle *string `json:"profileHandle,omitempty"`
	// ProfileID: LinkedIn identifier of a mentioned profile, when present.
	ProfileID *string `json:"profileId,omitempty"`
	// ProfileLastName: Last name of a mentioned profile, when present.
	ProfileLastName *string `json:"profileLastName,omitempty"`
	// ProfileURL: Canonical LinkedIn URL of a mentioned profile, when present.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Start: Zero-based start offset of the annotation in the post text.
	Start *int64 `json:"start,omitempty"`
	// TextLink: Canonical text link attached to the annotation, when present.
	TextLink *string `json:"textLink,omitempty"`
	// Type: Kind of content annotation.
	Type *string `json:"type,omitempty"`
}

// LinkedinProfilePostsFullItemEngagement is a generated object type.
//
// Engagement totals and reaction breakdown for the post. Populated whenever the provider has data for the entity.
type LinkedinProfilePostsFullItemEngagement struct {
	// Breakdown: Counts grouped by LinkedIn reaction type.
	Breakdown []LinkedinProfilePostsFullItemEngagementBreakdown `json:"breakdown,omitempty"`
	// Comments: Total number of comments on the post. Populated whenever the provider has data for the entity.
	Comments *int64 `json:"comments,omitempty"`
	// Reactions: Total number of reactions on the post. Populated whenever the provider has data for the entity.
	Reactions *int64 `json:"reactions,omitempty"`
	// Reposts: Total number of reposts or shares of the post. Populated whenever the provider has data for the entity.
	Reposts *int64 `json:"reposts,omitempty"`
}

// LinkedinProfilePostsFullItemEngagementBreakdown is a generated object type.
type LinkedinProfilePostsFullItemEngagementBreakdown struct {
	// Count: Number of reactions of this type.
	Count int64 `json:"count"`
	// Type: LinkedIn reaction type.
	Type string `json:"type"`
}

// LinkedinProfilePostsFullItemImage is a generated object type.
type LinkedinProfilePostsFullItemImage struct {
	// Height: Height of the image in pixels.
	Height *int64 `json:"height,omitempty"`
	// URL: URL of the attached image.
	URL string `json:"url"`
	// Width: Width of the image in pixels.
	Width *int64 `json:"width,omitempty"`
}

// LinkedinProfilePostsFullItemRepostImage is a generated object type.
type LinkedinProfilePostsFullItemRepostImage struct {
	// Height: Height of the reposted image in pixels.
	Height *int64 `json:"height,omitempty"`
	// URL: URL of an image attached to the reposted post.
	URL string `json:"url"`
	// Width: Width of the reposted image in pixels.
	Width *int64 `json:"width,omitempty"`
}

// LinkedinProfilePostsFullItemSocialContent is a generated object type.
//
// LinkedIn visibility and action flags for the post.
type LinkedinProfilePostsFullItemSocialContent struct {
	// HideCommentAction: Whether LinkedIn hides the comment action.
	HideCommentAction *bool `json:"hideCommentAction,omitempty"`
	// HideCommentsCount: Whether LinkedIn hides the comment count.
	HideCommentsCount *bool `json:"hideCommentsCount,omitempty"`
	// HideReactAction: Whether LinkedIn hides the react action.
	HideReactAction *bool `json:"hideReactAction,omitempty"`
	// HideReactionsCount: Whether LinkedIn hides the reaction count.
	HideReactionsCount *bool `json:"hideReactionsCount,omitempty"`
	// HideRepostsCount: Whether LinkedIn hides the repost count.
	HideRepostsCount *bool `json:"hideRepostsCount,omitempty"`
	// HideSendAction: Whether LinkedIn hides the send action.
	HideSendAction *bool `json:"hideSendAction,omitempty"`
	// HideShareAction: Whether LinkedIn hides the share action.
	HideShareAction *bool `json:"hideShareAction,omitempty"`
	// HideSocialActivityCounts: Whether LinkedIn hides social activity counts.
	HideSocialActivityCounts *bool `json:"hideSocialActivityCounts,omitempty"`
	// HideViewsCount: Whether LinkedIn hides the view count.
	HideViewsCount *bool `json:"hideViewsCount,omitempty"`
	// ShareURL: Canonical LinkedIn share URL for the post.
	ShareURL *string `json:"shareUrl,omitempty"`
	// ShowContributionExperience: Whether LinkedIn enables the contribution experience.
	ShowContributionExperience *bool `json:"showContributionExperience,omitempty"`
	// ShowSocialDetail: Whether LinkedIn shows social detail.
	ShowSocialDetail *bool `json:"showSocialDetail,omitempty"`
}

// LinkedinProfilePostsThinInput is the request body for LinkedIn Profile Posts (basic) (linkedin.profile_posts_thin).
type LinkedinProfilePostsThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Most posts to return (10-100, default 10). Ignored on sources that page: each call returns one full page of 50 posts; follow nextCursor for more. Sources that cannot page return up to `limit` posts in one call with no nextCursor.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the public LinkedIn profile whose posts should be returned.
	URL string `json:"url"`
}

// LinkedinProfilePostsThinData is the data payload for LinkedIn Profile Posts (basic) (linkedin.profile_posts_thin).
type LinkedinProfilePostsThinData struct {
	// Items: Recent posts published by the profile. Populated whenever the provider has data for the entity.
	Items []LinkedinProfilePostsThinItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of posts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// LinkedinProfilePostsThinItem is a generated object type.
type LinkedinProfilePostsThinItem struct {
	// ArticleImage: Image URL of the attached article, when present.
	ArticleImage *string `json:"articleImage,omitempty"`
	// ArticleSubtitle: Subtitle or publisher label of the attached article, when present.
	ArticleSubtitle *string `json:"articleSubtitle,omitempty"`
	// ArticleTitle: Title of the attached article, when present.
	ArticleTitle *string `json:"articleTitle,omitempty"`
	// ArticleURL: Canonical URL of the attached article, when present.
	ArticleURL *string `json:"articleUrl,omitempty"`
	// Author: Portable details about the post author. Populated whenever the provider has data for the entity.
	Author *LinkedinProfilePostsThinItemAuthor `json:"author,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Engagement: Portable engagement totals for the post. Populated whenever the provider has data for the entity.
	Engagement *LinkedinProfilePostsThinItemEngagement `json:"engagement,omitempty"`
	// ID: Unique identifier of the LinkedIn post. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Images attached to the post.
	Images []LinkedinProfilePostsThinItemImage `json:"images,omitempty"`
	// RepostArticleImage: Cover image URL of the article attached to the reposted post. The query string is a signed token, so keep the URL intact.
	RepostArticleImage *string `json:"repostArticleImage,omitempty"`
	// RepostArticleSubtitle: Subtitle or source domain of the article attached to the reposted post.
	RepostArticleSubtitle *string `json:"repostArticleSubtitle,omitempty"`
	// RepostArticleTitle: Title of the article attached to the reposted post, when present.
	RepostArticleTitle *string `json:"repostArticleTitle,omitempty"`
	// RepostArticleURL: Canonical URL of the article attached to the reposted post, when present.
	RepostArticleURL *string `json:"repostArticleUrl,omitempty"`
	// RepostAuthorHeadline: Headline or follower line of the author of the reposted post.
	RepostAuthorHeadline *string `json:"repostAuthorHeadline,omitempty"`
	// RepostAuthorImage: Avatar or logo image URL of the author of the reposted post. The query string is a signed token, so keep the URL intact.
	RepostAuthorImage *string `json:"repostAuthorImage,omitempty"`
	// RepostAuthorURL: Canonical LinkedIn URL of the author of the reposted post.
	RepostAuthorURL *string `json:"repostAuthorUrl,omitempty"`
	// RepostCreatedUtc: UTC epoch timestamp in seconds (Unix time) when the reposted post was published. Multiply by 1000 for a JS Date in milliseconds.
	RepostCreatedUtc *float64 `json:"repostCreatedUtc,omitempty"`
	// RepostID: Unique identifier of the reposted post, when present.
	RepostID *string `json:"repostId,omitempty"`
	// RepostText: Text content of the reposted post, when present.
	RepostText *string `json:"repostText,omitempty"`
	// RepostURL: Canonical URL of the reposted post, when present.
	RepostURL *string `json:"repostUrl,omitempty"`
	// Text: Text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical LinkedIn URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoThumbnail: Thumbnail URL of the attached video, when present.
	VideoThumbnail *string `json:"videoThumbnail,omitempty"`
	// VideoURL: URL of the attached video, when present.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// LinkedinProfilePostsThinItemAuthor is a generated object type.
//
// Portable details about the post author. Populated whenever the provider has data for the entity.
type LinkedinProfilePostsThinItemAuthor struct {
	// Handle: Public LinkedIn handle of the author. Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// Headline: Professional headline displayed for the author. Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// Image: Profile image URL of the author. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ProfileURL: Canonical LinkedIn profile URL of the author. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
}

// LinkedinProfilePostsThinItemEngagement is a generated object type.
//
// Portable engagement totals for the post. Populated whenever the provider has data for the entity.
type LinkedinProfilePostsThinItemEngagement struct {
	// Comments: Total number of comments on the post. Populated whenever the provider has data for the entity.
	Comments *int64 `json:"comments,omitempty"`
	// Reactions: Total number of reactions on the post. Populated whenever the provider has data for the entity.
	Reactions *int64 `json:"reactions,omitempty"`
	// Reposts: Total number of reposts or shares of the post. Populated whenever the provider has data for the entity.
	Reposts *int64 `json:"reposts,omitempty"`
}

// LinkedinProfilePostsThinItemImage is a generated object type.
type LinkedinProfilePostsThinItemImage struct {
	// URL: URL of an attached image.
	URL string `json:"url"`
}

// LinkedinProfileReactionsInput is the request body for LinkedIn Profile Reactions (linkedin.profile_reactions).
type LinkedinProfileReactionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of reactions to return. One upstream page holds 100.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the LinkedIn member profile whose reactions to list, for example https://www.linkedin.com/in/williamhgates.
	URL string `json:"url"`
}

// LinkedinProfileReactionsData is the data payload for LinkedIn Profile Reactions (linkedin.profile_reactions).
type LinkedinProfileReactionsData struct {
	// Items: Posts the member has reacted to, newest first. One record per reaction, carrying both the reaction itself and the post it was made on. Populated whenever the provider has data for the entity.
	Items []LinkedinProfileReactionsItem `json:"items"`
}

// LinkedinProfileReactionsItem is a generated object type.
type LinkedinProfileReactionsItem struct {
	// Action: LinkedIn's own display sentence for the reaction, for example "Bill Gates likes this" or "Ali Abdaal liked Tobi Odutola's comment on this". It is the only place the reaction kind appears on this endpoint, it names the member and sometimes a third party, and it distinguishes a reaction on the post from a reaction on a comment. It is free English text, not an enum: parse it only if you accept that LinkedIn may reword it. Populated whenever the provider has data for the entity.
	Action string `json:"action"`
	// Actor: The member who reacted - the profile that was asked about. Populated whenever the provider has data for the entity.
	Actor *LinkedinProfileReactionsItemActor `json:"actor,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: LinkedIn activity identifier of the reaction event itself. This is not the identifier of the post that was reacted to - that is post.id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Post: The post the member reacted to. Populated whenever the provider has data for the entity.
	Post *LinkedinProfileReactionsItemPost `json:"post,omitempty"`
	// URL: Canonical LinkedIn feed URL of the reaction event. Use post.url for the post itself. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileReactionsItemActor is a generated object type.
//
// The member who reacted - the profile that was asked about. Populated whenever the provider has data for the entity.
type LinkedinProfileReactionsItemActor struct {
	// ID: LinkedIn member identifier of the reactor.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL of the reactor.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Canonical LinkedIn profile URL of the reactor. Populated whenever the provider has data for the entity.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
}

// LinkedinProfileReactionsItemPost is a generated object type.
//
// The post the member reacted to. Populated whenever the provider has data for the entity.
type LinkedinProfileReactionsItemPost struct {
	// Author: Public author identity attached to the post. Populated whenever the provider has data for the entity.
	Author *LinkedinProfileReactionsItemPostAuthor `json:"author,omitempty"`
	// Engagement: Public engagement totals attached to the post. Populated whenever the provider has data for the entity.
	Engagement *LinkedinProfileReactionsItemPostEngagement `json:"engagement,omitempty"`
	// ID: LinkedIn activity identifier of the post that was reacted to. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// PostedUtc: UTC epoch timestamp in seconds (Unix time) the post was published. Multiply by 1000 for a JS Date in milliseconds.
	PostedUtc *float64 `json:"postedUtc,omitempty"`
	// RepostID: Unique identifier of the post this one reshares, when it is a reshare.
	RepostID *string `json:"repostId,omitempty"`
	// Text: Text content of the post. Empty string when the post carries no commentary of its own, such as a bare reshare or an image-only post. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// URL: Canonical LinkedIn URL of the post. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileReactionsItemPostAuthor is a generated object type.
//
// Public author identity attached to the post. Populated whenever the provider has data for the entity.
type LinkedinProfileReactionsItemPostAuthor struct {
	// Headline: Public headline for a person, or the follower summary for a company. Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// ID: LinkedIn identifier for the author.
	ID *string `json:"id,omitempty"`
	// Image: Public profile or company image URL for the author.
	Image *string `json:"image,omitempty"`
	// Name: Display name of the author. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// ProfileURL: Canonical LinkedIn profile or company URL for the author. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (vanity slug) for the author, for example "williamhgates". Absent for company authors, which carry universalName instead.
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// Type: Author kind, such as profile or company.
	Type *string `json:"type,omitempty"`
	// UniversalName: Universal LinkedIn name used for company authors, when present.
	UniversalName *string `json:"universalName,omitempty"`
}

// LinkedinProfileReactionsItemPostEngagement is a generated object type.
//
// Public engagement totals attached to the post. Populated whenever the provider has data for the entity.
type LinkedinProfileReactionsItemPostEngagement struct {
	// Breakdown: Reaction counts on the post grouped by LinkedIn reaction type.
	Breakdown []LinkedinProfileReactionsItemPostEngagementBreakdown `json:"breakdown,omitempty"`
	// Comments: Total comment count.
	Comments *int64 `json:"comments,omitempty"`
	// Reactions: Total reaction count.
	Reactions *int64 `json:"reactions,omitempty"`
	// Reposts: Total repost or share count.
	Reposts *int64 `json:"reposts,omitempty"`
}

// LinkedinProfileReactionsItemPostEngagementBreakdown is a generated object type.
type LinkedinProfileReactionsItemPostEngagementBreakdown struct {
	// Count: Number of reactions of this type.
	Count int64 `json:"count"`
	// Type: LinkedIn reaction type.
	Type string `json:"type"`
}

// LinkedinProfileThinInput is the request body for LinkedIn Profile (basic) (linkedin.profile_thin).
type LinkedinProfileThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `headline` or `recentPosts`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full LinkedIn person profile URL, carrying the profile id after /in/, for example https://www.linkedin.com/in/williamhgates. Any other LinkedIn URL names no person, so it is rejected instead of charged: send a company page to linkedin.company_thin or linkedin.company, and a post to linkedin.post.
	URL string `json:"url"`
}

// LinkedinProfileThinData is the data payload for LinkedIn Profile (basic) (linkedin.profile_thin).
type LinkedinProfileThinData struct {
	// About: About/summary text of the profile.
	About *string `json:"about,omitempty"`
	// Articles: The profile's published articles, or null when the serving source does not publish them.
	Articles []LinkedinProfileThinArticle `json:"articles,omitempty"`
	// AvatarURL: URL of the profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Connections: Connections count as LinkedIn's public label shows it, capped at "500+" (for example "8" or "500+"). Null when the serving source does not publish it.
	Connections *string `json:"connections,omitempty"`
	// CountryCode: Two-letter country code of the profile owner's location, for example "US". Null when the serving source does not report it.
	CountryCode *string `json:"countryCode,omitempty"`
	// CurrentPosition: The member's current role as the serving source reports it: one entry, or an empty list when the source returned no current role, which does not always mean the member has none. Null when the serving source does not publish it.
	CurrentPosition []LinkedinProfileThinCurrentPosition `json:"currentPosition,omitempty"`
	// Education: Education entries.
	Education []LinkedinProfileThinEducation `json:"education,omitempty"`
	// Experience: Work experience entries: company and dates, plus the job title and whether the role is current when the serving source publishes them. Populated whenever the provider has data for the entity.
	Experience []LinkedinProfileThinExperience `json:"experience,omitempty"`
	// Followers: Number of followers.
	Followers *int64 `json:"followers,omitempty"`
	// Headline: Profile headline, or null when the serving source does not publish it.
	Headline *string `json:"headline,omitempty"`
	// Location: Location of the profile owner.
	Location *string `json:"location,omitempty"`
	// Name: Full name of the profile owner.
	Name string `json:"name"`
	// PublicIdentifier: LinkedIn public identifier (the /in/ handle), or null when the serving source does not publish it.
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// RecentPosts: The profile's recent posts, or null when the serving source does not publish them.
	RecentPosts []LinkedinProfileThinRecentPost `json:"recentPosts,omitempty"`
}

// LinkedinProfileThinArticle is a generated object type.
type LinkedinProfileThinArticle struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Headline: Headline of the article.
	Headline string `json:"headline"`
	// URL: Canonical URL of the article.
	URL *string `json:"url,omitempty"`
}

// LinkedinProfileThinCurrentPosition is a generated object type.
type LinkedinProfileThinCurrentPosition struct {
	// CompanyLinkedinURL: Company LinkedIn URL, or null when the serving source does not publish it.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name.
	CompanyName string `json:"companyName"`
	// Position: Job title, or null when the serving source does not publish it or the profile hides it.
	Position *string `json:"position,omitempty"`
}

// LinkedinProfileThinEducation is a generated object type.
type LinkedinProfileThinEducation struct {
	// EndDate: End date of study.
	EndDate *string `json:"endDate,omitempty"`
	// School: Name of the school.
	School string `json:"school"`
	// SchoolURL: URL of the school page.
	SchoolURL *string `json:"schoolUrl,omitempty"`
	// StartDate: Start date of study.
	StartDate *string `json:"startDate,omitempty"`
}

// LinkedinProfileThinExperience is a generated object type.
type LinkedinProfileThinExperience struct {
	// Company: Name of the company.
	Company string `json:"company"`
	// CompanyURL: URL of the company page.
	CompanyURL *string `json:"companyUrl,omitempty"`
	// Current: Whether this is a current role, or null when the serving source does not say.
	Current *bool `json:"current,omitempty"`
	// EndDate: End date of the role.
	EndDate *string `json:"endDate,omitempty"`
	// Position: Job title, or null when the serving source does not publish it or the profile hides it.
	Position *string `json:"position,omitempty"`
	// StartDate: Start date of the role.
	StartDate *string `json:"startDate,omitempty"`
}

// LinkedinProfileThinRecentPost is a generated object type.
type LinkedinProfileThinRecentPost struct {
	// ActivityType: Type of activity for the post.
	ActivityType *string `json:"activityType,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Unique identifier of the post.
	ID string `json:"id"`
	// Text: Text content of the post.
	Text *string `json:"text,omitempty"`
	// URL: Canonical URL of the post.
	URL *string `json:"url,omitempty"`
}

// LinkedinSearchAccountsInput is the request body for LinkedIn Sales Navigator Account Search (linkedin.search_accounts).
//
// At least one filter is required: industry, location, companyHeadcount, followers, excludeIndustries, or excludeLocations.
type LinkedinSearchAccountsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyHeadcount: Filter by LinkedIn's headcount band for the company. Codes: B=1-10, C=11-50, D=51-200, E=201-500, F=501-1,000, G=1,001-5,000, H=5,001-10,000, I=10,001+ (the same codes as linkedin.search_leads; there is no Self-Employed code for companies). The band is LinkedIn's own, so a result's employeeCountRange or employeesOnLinkedInText can fall outside it.
	CompanyHeadcount []string `json:"companyHeadcount,omitempty"`
	// ExcludeIndustries: Exclude companies in any of these LinkedIn industries, by name (same names as industry). Up to 70 values.
	ExcludeIndustries []string `json:"excludeIndustries,omitempty"`
	// ExcludeLocations: Exclude companies headquartered in any of these locations, by place name. Best effort: companies headquartered in an excluded location can still appear. Commas are not allowed in a value. Up to 70 values.
	ExcludeLocations []string `json:"excludeLocations,omitempty"`
	// Followers: Filter by how many LinkedIn followers the company page has, as one or more ranges: 1-50, 51-100, 101-1000, 1001-5000, 5001+.
	Followers []string `json:"followers,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Industry: Filter to companies in any of these LinkedIn industries, by name (e.g. ['Software Development']). A broad industry also matches its sub-industries (Software Development includes Computer Games). Up to 70 values.
	Industry []string `json:"industry,omitempty"`
	// Location: Filter by where the company is headquartered, by place name (e.g. 'United States', 'Berlin'). Commas are not allowed in a value.
	Location *string `json:"location,omitempty"`
	// Page: Which page of up to 25 companies to return, starting at 1 (1-100, default 1). Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinSearchAccountsData is the data payload for LinkedIn Sales Navigator Account Search (linkedin.search_accounts).
type LinkedinSearchAccountsData struct {
	// Items: Matching companies, up to 25 per page. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchAccountsItem `json:"items"`
	// Page: The page this response holds, starting at 1.
	Page *int64 `json:"page,omitempty"`
	// TotalPages: How many pages of up to 25 companies the search has, at most 100.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: How many companies match the search in total, across every page.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// LinkedinSearchAccountsItem is a generated object type.
//
// A LinkedIn company: name, industry, size, description, and logo, plus a company page URL you can pass to linkedin.company for the full record.
type LinkedinSearchAccountsItem struct {
	// Description: Company description from its LinkedIn page, when it has one. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// EmployeeCountRange: Company size as stated on its LinkedIn page, one of 1-10, 11-50, 51-200, 201-500, 501-1000, 1001-5000, 5001-10000, 10001+. It can differ from employeesOnLinkedInText, which counts members. Populated whenever the provider has data for the entity.
	EmployeeCountRange *string `json:"employeeCountRange,omitempty"`
	// EmployeesOnLinkedInText: How many LinkedIn members list the company as their employer, as LinkedIn displays the number (e.g. '144' or '220K+'). Text, not an integer, because large counts are rounded. It can fall outside the companyHeadcount band searched for.
	EmployeesOnLinkedInText *string `json:"employeesOnLinkedInText,omitempty"`
	// ID: LinkedIn company id, the last segment of `url`. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Company logo image URL. The query string is a signed token, so keep the URL intact. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry, as a LinkedIn industry name. Populated whenever the provider has data for the entity.
	Industry *string `json:"industry,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// URL: LinkedIn company page URL in its numeric-id form (https://www.linkedin.com/company/1035). It opens the company page on LinkedIn, and passing it as `url` to linkedin.company returns the full record. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinSearchCompaniesInput is the request body for LinkedIn Company Search (linkedin.search_companies).
type LinkedinSearchCompaniesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Location: Optional location filter, written out in full (e.g. United Kingdom or San Francisco).
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search LinkedIn companies for (e.g. marketing agency).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinSearchCompaniesData is the data payload for LinkedIn Company Search (linkedin.search_companies).
type LinkedinSearchCompaniesData struct {
	// Items: Matching company records. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchCompaniesItem `json:"items"`
}

// LinkedinSearchCompaniesItem is a generated object type.
//
// A LinkedIn company: name, URL, industry, location, follower count, and description.
type LinkedinSearchCompaniesItem struct {
	// Description: Company summary / about text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// FollowersText: Follower count as a display string (e.g. 105K followers). Populated whenever the provider has data for the entity.
	FollowersText *string `json:"followersText,omitempty"`
	// Handle: Company universal name (the vanity slug in the URL). Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// ID: LinkedIn company id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Company logo image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry. Populated whenever the provider has data for the entity.
	Industry *string `json:"industry,omitempty"`
	// Location: Company location as a single string (city, region). Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// URL: Canonical LinkedIn company URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinSearchGroupsInput is the request body for LinkedIn Group Search (linkedin.search_groups).
type LinkedinSearchGroupsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Which page of up to 10 groups to return, starting at 1 (1-100, default 1). Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search LinkedIn groups for (e.g. python or sales).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinSearchGroupsData is the data payload for LinkedIn Group Search (linkedin.search_groups).
type LinkedinSearchGroupsData struct {
	// Items: Matching group records. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchGroupsItem `json:"items"`
	// Page: The page this response holds, starting at 1.
	Page *int64 `json:"page"`
	// TotalPages: How many pages of up to 10 groups the search can reach.
	TotalPages *int64 `json:"totalPages"`
	// TotalResults: How many groups match the search in total, including those past the last reachable page.
	TotalResults *int64 `json:"totalResults"`
}

// LinkedinSearchGroupsItem is a generated object type.
//
// A LinkedIn group: name, URL, member count, summary, and logo.
type LinkedinSearchGroupsItem struct {
	// Description: Group summary text.
	Description *string `json:"description,omitempty"`
	// ID: Numeric LinkedIn group id, as a string. Pass it to the LinkedIn Group API as groupId for the full record. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Group logo image URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// MembersText: Member count as a display string (e.g. 648K members).
	MembersText *string `json:"membersText,omitempty"`
	// Name: Group name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// URL: Canonical LinkedIn group URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinSearchLeadsInput is the request body for LinkedIn Sales Navigator Lead Search (linkedin.search_leads).
type LinkedinSearchLeadsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyHeadcount: Filter by current company size (employee count). Codes: A=Self-Employed, B=1-10, C=11-50, D=51-200, E=201-500, F=501-1,000, G=1,001-5,000, H=5,001-10,000, I=10,001+.
	CompanyHeadcount []string `json:"companyHeadcount,omitempty"`
	// CompanyHeadquarterLocations: Filter by the location of the person's current company headquarters, by place name (e.g. ['United States']). Commas are not allowed in a value. Up to 70 values.
	CompanyHeadquarterLocations []string `json:"companyHeadquarterLocations,omitempty"`
	// CurrentCompanies: Filter to people who currently work at any of these companies, by name (e.g. ['Google','Meta']). Multiple names widen the match (OR). Commas are not allowed in a value. Up to 50 values.
	CurrentCompanies []string `json:"currentCompanies,omitempty"`
	// ExcludeCompanyHeadquarterLocations: Exclude people whose current company is headquartered in any of these locations. Commas are not allowed in a value. Up to 70 values.
	ExcludeCompanyHeadquarterLocations []string `json:"excludeCompanyHeadquarterLocations,omitempty"`
	// ExcludeCurrentCompanies: Exclude people who currently work at any of these companies, by name. Commas are not allowed in a value. Up to 50 values.
	ExcludeCurrentCompanies []string `json:"excludeCurrentCompanies,omitempty"`
	// ExcludeCurrentJobTitles: Exclude people whose current job title matches any of these. Commas are not allowed in a value. Up to 70 values.
	ExcludeCurrentJobTitles []string `json:"excludeCurrentJobTitles,omitempty"`
	// ExcludeFunctionIDs: Exclude these job functions (same codes as functionIds). Up to 30 values.
	ExcludeFunctionIDs []string `json:"excludeFunctionIds,omitempty"`
	// ExcludeLocations: Exclude people in any of these locations, by place name. Commas are not allowed in a value. Up to 70 values.
	ExcludeLocations []string `json:"excludeLocations,omitempty"`
	// ExcludePastCompanies: Exclude people who previously worked at any of these companies, by name. Commas are not allowed in a value. Up to 50 values.
	ExcludePastCompanies []string `json:"excludePastCompanies,omitempty"`
	// ExcludePastJobTitles: Exclude people who held any of these past job titles. Commas are not allowed in a value. Up to 70 values.
	ExcludePastJobTitles []string `json:"excludePastJobTitles,omitempty"`
	// ExcludeSchools: Exclude people who attended any of these schools, by name. Commas are not allowed in a value. Up to 50 values.
	ExcludeSchools []string `json:"excludeSchools,omitempty"`
	// ExcludeSeniorityLevelIDs: Exclude these seniority levels (same codes as seniorityLevelIds). Up to 20 values.
	ExcludeSeniorityLevelIDs []string `json:"excludeSeniorityLevelIds,omitempty"`
	// FirstNames: Filter to people whose first name matches any of these. Commas are not allowed in a value. Up to 70 values.
	FirstNames []string `json:"firstNames,omitempty"`
	// FunctionIDs: Filter by job function. Codes: 1=Accounting, 2=Administrative, 3=Arts and Design, 4=Business Development, 5=Community and Social Services, 6=Consulting, 7=Education, 8=Engineering, 9=Entrepreneurship, 10=Finance, 11=Healthcare Services, 12=Human Resources, 13=Information Technology, 14=Legal, 15=Marketing, 16=Media and Communication, 17=Military and Protective Services, 18=Operations, 19=Product Management, 20=Program and Project Management, 21=Purchasing, 22=Quality Assurance, 23=Real Estate, 24=Research, 25=Sales, 26=Customer Success and Support.
	FunctionIDs []string `json:"functionIds,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// JobTitle: Optional current job title filter (e.g. 'Software Engineer'). Commas are not allowed in a value.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastNames: Filter to people whose last name matches any of these. Commas are not allowed in a value. Up to 70 values.
	LastNames []string `json:"lastNames,omitempty"`
	// Location: Optional location filter (e.g. 'San Francisco'). Commas are not allowed in a value.
	Location *string `json:"location,omitempty"`
	// Page: Which page of up to 25 leads to return, starting at 1 (1-100, default 1). Also pages through a salesNavUrl search. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PastCompanies: Filter to people who previously worked at any of these companies, by name. Commas are not allowed in a value. Up to 50 values.
	PastCompanies []string `json:"pastCompanies,omitempty"`
	// PastJobTitles: Filter by a past job title the person held (e.g. ['Product Manager']). Commas are not allowed in a value. Up to 70 values.
	PastJobTitles []string `json:"pastJobTitles,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProfileLanguages: Filter by the profile's primary language.
	ProfileLanguages []string `json:"profileLanguages,omitempty"`
	// Query: Search keywords for LinkedIn leads: a role, name, or keywords (e.g. 'Marketing Manager'). Provide this or salesNavUrl.
	Query *string `json:"query,omitempty"`
	// RecentlyChangedJobs: When true, only return people who recently changed jobs (a strong sales/recruiting signal).
	RecentlyChangedJobs *bool `json:"recentlyChangedJobs,omitempty"`
	// RecentlyPostedOnLinkedIn: When true, only return people who recently posted on LinkedIn (an activity signal).
	RecentlyPostedOnLinkedIn *bool `json:"recentlyPostedOnLinkedIn,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged. Name the output fields this request must be able to return, for example `premium`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a lead who genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SalesNavURL: Alternatively, a LinkedIn Sales Navigator lead-search URL you built in Sales Navigator (e.g. https://www.linkedin.com/sales/search/people?query=(keywords%3Aengineer)). When set it overrides query and every other filter on this request; only page still applies.
	SalesNavURL *string `json:"salesNavUrl,omitempty"`
	// Schools: Filter to people who attended any of these schools, by name. Commas are not allowed in a value. Up to 50 values.
	Schools []string `json:"schools,omitempty"`
	// SeniorityLevelIDs: Filter by seniority level. Codes: 100=In Training, 110=Entry Level, 120=Senior, 130=Strategic, 200=Entry Level Manager, 210=Experienced Manager, 220=Director, 300=Vice President, 310=CXO, 320=Owner/Partner.
	SeniorityLevelIDs []string `json:"seniorityLevelIds,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// YearsAtCurrentCompanyIDs: Filter by tenure at the current company. Codes: 1=Less than 1 year, 2=1 to 2 years, 3=3 to 5 years, 4=6 to 10 years, 5=More than 10 years.
	YearsAtCurrentCompanyIDs []string `json:"yearsAtCurrentCompanyIds,omitempty"`
	// YearsOfExperienceIDs: Filter by total years of experience. Codes: 1=Less than 1 year, 2=1 to 2 years, 3=3 to 5 years, 4=6 to 10 years, 5=More than 10 years.
	YearsOfExperienceIDs []string `json:"yearsOfExperienceIds,omitempty"`
}

// LinkedinSearchLeadsData is the data payload for LinkedIn Sales Navigator Lead Search (linkedin.search_leads).
type LinkedinSearchLeadsData struct {
	// Items: Matching leads, up to 25 per page. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchLeadsItem `json:"items"`
	// Page: The page this response holds, starting at 1.
	Page *int64 `json:"page,omitempty"`
	// TotalPages: How many pages of up to 25 leads the search has.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: How many leads match the search in total, across every page.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// LinkedinSearchLeadsItem is a generated object type.
//
// A LinkedIn lead: name, current positions, location, and photo, plus a profile URL you can pass to linkedin.profile for the full record.
type LinkedinSearchLeadsItem struct {
	// About: Profile summary text, when the source serving the request provides it.
	About *string `json:"about,omitempty"`
	// CurrentPositions: Current roles. Populated whenever the provider has data for the entity.
	CurrentPositions []LinkedinSearchLeadsItemCurrentPosition `json:"currentPositions,omitempty"`
	// FirstName: Member's first name. Populated whenever the provider has data for the entity.
	FirstName *string `json:"firstName,omitempty"`
	// ID: LinkedIn member id, the last segment of `url`.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL. The query string is a signed token, so keep the URL intact. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LastName: Member's last name. Populated whenever the provider has data for the entity.
	LastName *string `json:"lastName,omitempty"`
	// Location: Member's location as a single string (city, region, country). Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// OpenProfile: Whether the member accepts messages from people outside their network.
	OpenProfile *bool `json:"openProfile,omitempty"`
	// Premium: Whether the member has a LinkedIn Premium subscription. Absent when the serving source does not report it.
	Premium *bool `json:"premium,omitempty"`
	// URL: LinkedIn profile URL in its member-id form (https://www.linkedin.com/in/ACwAAA...). It opens the profile on LinkedIn, and passing it as `url` to linkedin.profile returns the full record. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinSearchLeadsItemCurrentPosition is a generated object type.
//
// One current role.
type LinkedinSearchLeadsItemCurrentPosition struct {
	// CompanyID: LinkedIn company id.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name.
	CompanyName *string `json:"companyName,omitempty"`
	// StartedOn: When the role started, as `month` (1-12, when shown) and `year`.
	StartedOn map[string]any `json:"startedOn,omitempty"`
	// TenureAtCompany: Time at this company, as `numYears` and `numMonths`.
	TenureAtCompany map[string]any `json:"tenureAtCompany,omitempty"`
	// TenureAtPosition: Time in this role, as `numYears` and `numMonths`.
	TenureAtPosition map[string]any `json:"tenureAtPosition,omitempty"`
	// Title: Job title.
	Title *string `json:"title,omitempty"`
}

// LinkedinSearchPostsInput is the request body for LinkedIn Post Search (linkedin.search_posts).
type LinkedinSearchPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// DatePosted: Filter by recency. One of last-hour, last-day, last-week, last-month, last-year.
	DatePosted *string `json:"datePosted,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The post search query.
	Query string `json:"query"`
	// RequireCursor: Deprecated. Every source for this search returns a nextCursor, so this changes nothing about the price or which source serves you; it stays accepted so callers that already send it keep working. Name output fields in requireFields instead.
	RequireCursor *bool `json:"requireCursor,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `images` or `authorFollowers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinSearchPostsData is the data payload for LinkedIn Post Search (linkedin.search_posts).
type LinkedinSearchPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: Posts matching the search query. Populated whenever the provider has data for the entity.
	Posts []LinkedinSearchPostsPost `json:"posts"`
}

// LinkedinSearchPostsPost is a generated object type.
type LinkedinSearchPostsPost struct {
	// AuthorFollowers: Follower count of the post's author at capture time. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorName: Display name of the post's author. Empty when the upstream omits it.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical profile URL of the post's author, with tracking query params stripped. Empty when the upstream omits it.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AvatarURL: URL of the post author's profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CommentCount: Total number of comments on the post.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's LinkedIn activity ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Images attached to the post, a document post's page images included. Null when the serving source does not report them.
	Images []LinkedinSearchPostsPostImage `json:"images,omitempty"`
	// PollOptions: Options and public vote counts for an attached poll, empty when the post has no poll. Null when the serving source does not report polls.
	PollOptions []LinkedinSearchPostsPostPollOption `json:"pollOptions,omitempty"`
	// PollQuestion: Question asked by an attached LinkedIn poll. Null when the post has no poll or the serving source does not report it.
	PollQuestion *string `json:"pollQuestion,omitempty"`
	// PollTotalVotes: Total votes recorded by the attached poll. Null when the post has no poll or the serving source does not report it.
	PollTotalVotes *int64 `json:"pollTotalVotes,omitempty"`
	// ReactionCount: Total number of reactions on the post.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// Text: Text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// TopComments: A few of the post's top comments as the serving source returns them, not every comment. Null when the serving source does not report them.
	TopComments []LinkedinSearchPostsPostTopComment `json:"topComments,omitempty"`
	// Transcript: Transcript of the post's video. Null when the post has no video, no transcript is available, or the serving source does not report it.
	Transcript *string `json:"transcript,omitempty"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: URL of the attached video file, when the post has one. The query string is a signed token, so keep the URL intact. Null when the post has no video or the serving source does not report it.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// LinkedinSearchPostsPostImage is a generated object type.
type LinkedinSearchPostsPostImage struct {
	// URL: URL of an attached image. The query string is a signed token, so keep the URL intact.
	URL string `json:"url"`
}

// LinkedinSearchPostsPostPollOption is a generated object type.
type LinkedinSearchPostsPostPollOption struct {
	// Text: Poll option text.
	Text string `json:"text"`
	// Votes: Votes recorded for this option.
	Votes int64 `json:"votes"`
}

// LinkedinSearchPostsPostTopComment is a generated object type.
type LinkedinSearchPostsPostTopComment struct {
	// AuthorName: Display name of the commenter.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: LinkedIn profile URL of the commenter.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Text: Text of the comment.
	Text *string `json:"text,omitempty"`
}

// LinkedinSearchPostsFullInput is the request body for LinkedIn Post Search (full) (linkedin.search_posts_full).
type LinkedinSearchPostsFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AuthorCompanyNames: Only return posts by people associated with these company names.
	AuthorCompanyNames []string `json:"authorCompanyNames,omitempty"`
	// AuthorIndustryIDs: Only return posts by authors associated with these LinkedIn industry IDs.
	AuthorIndustryIDs []string `json:"authorIndustryIds,omitempty"`
	// AuthorKeywords: Only return posts whose author headline or job title contains these keywords. To match any of several words, join them with OR (psicologa OR psicologo); spaces or commas between words do not do that. If an accented word returns no results, try it without accents.
	AuthorKeywords *string `json:"authorKeywords,omitempty"`
	// AuthorURLs: Only return posts authored by these LinkedIn profile or company URLs.
	AuthorURLs []string `json:"authorUrls,omitempty"`
	// ContentType: Only return posts carrying this content type.
	ContentType *string `json:"contentType,omitempty"`
	// DatePosted: Only return posts published within this relative time window. Last-hour and windows beyond one month route to the provider that supports them.
	DatePosted *string `json:"datePosted,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of posts to return (1-100, default 10). The upper bound is one LinkedIn search page.
	Limit *int64 `json:"limit,omitempty"`
	// MentioningMemberURLs: Only return posts mentioning these LinkedIn member profile URLs.
	MentioningMemberURLs []string `json:"mentioningMemberUrls,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: LinkedIn post search query, including quoted terms or Boolean operators accepted by LinkedIn search.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `attachmentType` or `pollOptions`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Order results by search relevance or publication date.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinSearchPostsFullData is the data payload for LinkedIn Post Search (full) (linkedin.search_posts_full).
type LinkedinSearchPostsFullData struct {
	// Posts: LinkedIn posts matching the search query. Populated whenever the provider has data for the entity.
	Posts []LinkedinSearchPostsFullPost `json:"posts"`
}

// LinkedinSearchPostsFullPost is a generated object type.
type LinkedinSearchPostsFullPost struct {
	// AttachmentDescription: Short description of the attached content, as LinkedIn shows it on the preview card. Best effort on article attachments: depending on the search it may be absent, so treat it as optional. To read an article's content reliably, pass attachmentUrl to the linkedin.article endpoint.
	AttachmentDescription *string `json:"attachmentDescription,omitempty"`
	// AttachmentImage: Image URL associated with the attachment.
	AttachmentImage *string `json:"attachmentImage,omitempty"`
	// AttachmentSubtitle: Subtitle of the attached structured content.
	AttachmentSubtitle *string `json:"attachmentSubtitle,omitempty"`
	// AttachmentTitle: Title of the attached article, job, or other structured content.
	AttachmentTitle *string `json:"attachmentTitle,omitempty"`
	// AttachmentType: Kind of structured content attached to the post, such as article, job, poll, video, or document.
	AttachmentType *string `json:"attachmentType,omitempty"`
	// AttachmentURL: Destination URL of the attachment with tracking parameters removed; a video keeps the signed query it needs to play, and a YouTube link keeps its video id. When attachmentType is article, pass this URL to the linkedin.article endpoint to read the article's full body text.
	AttachmentURL *string `json:"attachmentUrl,omitempty"`
	// Author: Public author identity attached to the post. Populated whenever the provider has data for the entity.
	Author LinkedinSearchPostsFullPostAuthor `json:"author"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Engagement: Public engagement totals attached to the post. Populated whenever the provider has data for the entity.
	Engagement LinkedinSearchPostsFullPostEngagement `json:"engagement"`
	// ID: Stable LinkedIn activity identifier for the post. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// PollClosed: Whether the attached poll is closed.
	PollClosed *bool `json:"pollClosed,omitempty"`
	// PollOptions: Options and public vote counts for an attached poll.
	PollOptions []LinkedinSearchPostsFullPostPollOption `json:"pollOptions,omitempty"`
	// PollQuestion: Question asked by an attached LinkedIn poll.
	PollQuestion *string `json:"pollQuestion,omitempty"`
	// PollTotalVotes: Total votes recorded by the attached poll.
	PollTotalVotes *int64 `json:"pollTotalVotes,omitempty"`
	// Text: Text content of the post. Empty string when the post carries no commentary of its own, such as a bare article share or an image-only post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the LinkedIn post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinSearchPostsFullPostAuthor is a generated object type.
//
// Public author identity attached to the post. Populated whenever the provider has data for the entity.
type LinkedinSearchPostsFullPostAuthor struct {
	// Headline: Public headline or company follower summary for the author.
	Headline *string `json:"headline,omitempty"`
	// ID: LinkedIn identifier for the author.
	ID *string `json:"id,omitempty"`
	// Image: Public profile or company image URL for the author.
	Image *string `json:"image,omitempty"`
	// Name: Display name of the author.
	Name *string `json:"name,omitempty"`
	// ProfileURL: Canonical LinkedIn profile or company URL for the author.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// PublicIdentifier: LinkedIn public identifier (vanity slug) for the author, for example "williamhgates". Stable across lanes, unlike the raw id.
	PublicIdentifier *string `json:"publicIdentifier,omitempty"`
	// Type: Kind of LinkedIn entity that authored the post, derived from the author URL.
	Type *string `json:"type,omitempty"`
}

// LinkedinSearchPostsFullPostEngagement is a generated object type.
//
// Public engagement totals attached to the post. Populated whenever the provider has data for the entity.
type LinkedinSearchPostsFullPostEngagement struct {
	// Breakdown: Reaction counts grouped by LinkedIn reaction type.
	Breakdown []LinkedinSearchPostsFullPostEngagementBreakdown `json:"breakdown,omitempty"`
	// Comments: Total comment count.
	Comments *int64 `json:"comments,omitempty"`
	// Reactions: Total reaction count.
	Reactions *int64 `json:"reactions,omitempty"`
	// Reposts: Total repost or share count.
	Reposts *int64 `json:"reposts,omitempty"`
}

// LinkedinSearchPostsFullPostEngagementBreakdown is a generated object type.
type LinkedinSearchPostsFullPostEngagementBreakdown struct {
	// Count: Number of reactions of this type.
	Count int64 `json:"count"`
	// Type: LinkedIn reaction type.
	Type string `json:"type"`
}

// LinkedinSearchPostsFullPostPollOption is a generated object type.
type LinkedinSearchPostsFullPostPollOption struct {
	// Text: Poll option text.
	Text string `json:"text"`
	// Votes: Votes recorded for this option.
	Votes int64 `json:"votes"`
}

// LinkedinSearchProfilesInput is the request body for LinkedIn Profile Search (linkedin.search_profiles).
type LinkedinSearchProfilesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyHeadcount: Filter by current company size (employee count). Codes: A=Self-Employed, B=1-10, C=11-50, D=51-200, E=201-500, F=501-1,000, G=1,001-5,000, H=5,001-10,000, I=10,001+.
	CompanyHeadcount []string `json:"companyHeadcount,omitempty"`
	// CompanyHeadquarterLocations: Filter by the location of the person's current company headquarters, by place name (e.g. ['United States']).
	CompanyHeadquarterLocations []string `json:"companyHeadquarterLocations,omitempty"`
	// CurrentCompanies: Filter to people who currently work at any of these companies, by name (e.g. ['Google','Meta']). Multiple names widen the match (OR).
	CurrentCompanies []string `json:"currentCompanies,omitempty"`
	// ExcludeCompanyHeadquarterLocations: Exclude people whose current company is headquartered in any of these locations.
	ExcludeCompanyHeadquarterLocations []string `json:"excludeCompanyHeadquarterLocations,omitempty"`
	// ExcludeCurrentCompanies: Exclude people who currently work at any of these companies, by name.
	ExcludeCurrentCompanies []string `json:"excludeCurrentCompanies,omitempty"`
	// ExcludeCurrentJobTitles: Exclude people whose current job title matches any of these.
	ExcludeCurrentJobTitles []string `json:"excludeCurrentJobTitles,omitempty"`
	// ExcludeFunctionIDs: Exclude these job functions (same codes as functionIds).
	ExcludeFunctionIDs []string `json:"excludeFunctionIds,omitempty"`
	// ExcludeLocations: Exclude people in any of these locations, by place name.
	ExcludeLocations []string `json:"excludeLocations,omitempty"`
	// ExcludePastCompanies: Exclude people who previously worked at any of these companies, by name.
	ExcludePastCompanies []string `json:"excludePastCompanies,omitempty"`
	// ExcludePastJobTitles: Exclude people who held any of these past job titles.
	ExcludePastJobTitles []string `json:"excludePastJobTitles,omitempty"`
	// ExcludeSchools: Exclude people who attended any of these schools, by name.
	ExcludeSchools []string `json:"excludeSchools,omitempty"`
	// ExcludeSeniorityLevelIDs: Exclude these seniority levels (same codes as seniorityLevelIds).
	ExcludeSeniorityLevelIDs []string `json:"excludeSeniorityLevelIds,omitempty"`
	// FirstNames: Filter to people whose first name matches any of these.
	FirstNames []string `json:"firstNames,omitempty"`
	// FunctionIDs: Filter by job function. Codes: 1=Accounting, 2=Administrative, 3=Arts and Design, 4=Business Development, 5=Community and Social Services, 6=Consulting, 7=Education, 8=Engineering, 9=Entrepreneurship, 10=Finance, 11=Healthcare Services, 12=Human Resources, 13=Information Technology, 14=Legal, 15=Marketing, 16=Media and Communication, 17=Military and Protective Services, 18=Operations, 19=Product Management, 20=Program and Project Management, 21=Purchasing, 22=Quality Assurance, 23=Real Estate, 24=Research, 25=Sales, 26=Customer Success and Support.
	FunctionIDs []string `json:"functionIds,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// JobTitle: Optional current job title filter (e.g. 'Software Engineer').
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastNames: Filter to people whose last name matches any of these.
	LastNames []string `json:"lastNames,omitempty"`
	// Limit: Maximum number of full profiles to return (1-25, default 10). You are billed per profile returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Optional location filter (e.g. 'San Francisco').
	Location *string `json:"location,omitempty"`
	// PastCompanies: Filter to people who previously worked at any of these companies, by name.
	PastCompanies []string `json:"pastCompanies,omitempty"`
	// PastJobTitles: Filter by a past job title the person held (e.g. ['Product Manager']).
	PastJobTitles []string `json:"pastJobTitles,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProfileLanguages: Filter by the profile's primary language.
	ProfileLanguages []string `json:"profileLanguages,omitempty"`
	// Query: Search query for LinkedIn profiles: a role, name, or keywords (e.g. 'Marketing Manager').
	Query string `json:"query"`
	// RecentlyChangedJobs: When true, only return people who recently changed jobs (a strong sales/recruiting signal).
	RecentlyChangedJobs *bool `json:"recentlyChangedJobs,omitempty"`
	// RecentlyPostedOnLinkedIn: When true, only return people who recently posted on LinkedIn (an activity signal).
	RecentlyPostedOnLinkedIn *bool `json:"recentlyPostedOnLinkedIn,omitempty"`
	// Schools: Filter to people who attended any of these schools, by name.
	Schools []string `json:"schools,omitempty"`
	// SeniorityLevelIDs: Filter by seniority level. Codes: 100=In Training, 110=Entry Level, 120=Senior, 130=Strategic, 200=Entry Level Manager, 210=Experienced Manager, 220=Director, 300=Vice President, 310=CXO, 320=Owner/Partner.
	SeniorityLevelIDs []string `json:"seniorityLevelIds,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// YearsAtCurrentCompanyIDs: Filter by tenure at the current company. Codes: 1=Less than 1 year, 2=1 to 2 years, 3=3 to 5 years, 4=6 to 10 years, 5=More than 10 years.
	YearsAtCurrentCompanyIDs []string `json:"yearsAtCurrentCompanyIds,omitempty"`
	// YearsOfExperienceIDs: Filter by total years of experience. Codes: 1=Less than 1 year, 2=1 to 2 years, 3=3 to 5 years, 4=6 to 10 years, 5=More than 10 years.
	YearsOfExperienceIDs []string `json:"yearsOfExperienceIds,omitempty"`
}

// LinkedinSearchProfilesData is the data payload for LinkedIn Profile Search (linkedin.search_profiles).
type LinkedinSearchProfilesData struct {
	// Items: Matched profile records. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchProfilesItem `json:"items"`
}

// LinkedinSearchProfilesItem is a generated object type.
//
// A full LinkedIn profile: name, headline, location, about, current position, work experience, education, and skills, plus the profile URL, handle, and id.
type LinkedinSearchProfilesItem struct {
	// About: Profile about / summary text. Populated whenever the provider has data for the entity.
	About *string `json:"about,omitempty"`
	// City: City of the member.
	City *string `json:"city,omitempty"`
	// ConnectionsCount: Number of connections on the profile.
	ConnectionsCount *int64 `json:"connectionsCount,omitempty"`
	// Country: Country of the member.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the member.
	CountryCode *string `json:"countryCode,omitempty"`
	// CoverImage: Profile cover (banner) image URL. The query string is a signed token, so keep the URL intact.
	CoverImage *string `json:"coverImage,omitempty"`
	// Creator: Whether the member is in LinkedIn creator mode.
	Creator *bool `json:"creator,omitempty"`
	// CurrentPosition: Current role(s). Each entry is an open object with the position title, company, dates, and location; shape can vary by profile.
	CurrentPosition []map[string]any `json:"currentPosition,omitempty"`
	// Education: Education history. Each entry is an open object with school, degree, and field of study; shape can vary by profile.
	Education []map[string]any `json:"education,omitempty"`
	// Experience: Full work history. Each entry is an open object with the position title, company, dates, and location; shape can vary by profile. Populated whenever the provider has data for the entity.
	Experience []map[string]any `json:"experience,omitempty"`
	// FirstName: Member's first name. Populated whenever the provider has data for the entity.
	FirstName *string `json:"firstName,omitempty"`
	// FollowerCount: Number of followers of the profile.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// Handle: Public profile identifier (the vanity slug in the URL). Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// Headline: Profile headline (the tagline under the name). Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// Hiring: Whether the member shows the Hiring badge.
	Hiring *bool `json:"hiring,omitempty"`
	// ID: LinkedIn member URN id for the profile.
	ID string `json:"id"`
	// Image: Profile picture URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Influencer: Whether LinkedIn marks the member as an influencer.
	Influencer *bool `json:"influencer,omitempty"`
	// LastName: Member's last name. Populated whenever the provider has data for the entity.
	LastName *string `json:"lastName,omitempty"`
	// Location: Member's location as a single string (city, region, country). Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// OpenToWork: Whether the member has the Open to Work flag set.
	OpenToWork *bool `json:"openToWork,omitempty"`
	// Premium: Whether the member has a LinkedIn Premium subscription.
	Premium *bool `json:"premium,omitempty"`
	// Skills: Listed skills, one object per skill with its name and, when the source has them, the endorsements label and related positions.
	Skills []any `json:"skills,omitempty"`
	// State: State or region of the member.
	State *string `json:"state,omitempty"`
	// URL: Canonical LinkedIn profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: Whether LinkedIn has verified the member's identity.
	Verified *bool `json:"verified,omitempty"`
}

// LinkedinSearchProfilesEmailInput is the request body for LinkedIn Profile Search + Email (linkedin.search_profiles_email).
type LinkedinSearchProfilesEmailInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyHeadcount: Filter by current company size (employee count). Codes: A=Self-Employed, B=1-10, C=11-50, D=51-200, E=201-500, F=501-1,000, G=1,001-5,000, H=5,001-10,000, I=10,001+.
	CompanyHeadcount []string `json:"companyHeadcount,omitempty"`
	// CompanyHeadquarterLocations: Filter by the location of the person's current company headquarters, by place name (e.g. ['United States']).
	CompanyHeadquarterLocations []string `json:"companyHeadquarterLocations,omitempty"`
	// CurrentCompanies: Filter to people who currently work at any of these companies, by name (e.g. ['Google','Meta']). Multiple names widen the match (OR).
	CurrentCompanies []string `json:"currentCompanies,omitempty"`
	// ExcludeCompanyHeadquarterLocations: Exclude people whose current company is headquartered in any of these locations.
	ExcludeCompanyHeadquarterLocations []string `json:"excludeCompanyHeadquarterLocations,omitempty"`
	// ExcludeCurrentCompanies: Exclude people who currently work at any of these companies, by name.
	ExcludeCurrentCompanies []string `json:"excludeCurrentCompanies,omitempty"`
	// ExcludeCurrentJobTitles: Exclude people whose current job title matches any of these.
	ExcludeCurrentJobTitles []string `json:"excludeCurrentJobTitles,omitempty"`
	// ExcludeFunctionIDs: Exclude these job functions (same codes as functionIds).
	ExcludeFunctionIDs []string `json:"excludeFunctionIds,omitempty"`
	// ExcludeLocations: Exclude people in any of these locations, by place name.
	ExcludeLocations []string `json:"excludeLocations,omitempty"`
	// ExcludePastCompanies: Exclude people who previously worked at any of these companies, by name.
	ExcludePastCompanies []string `json:"excludePastCompanies,omitempty"`
	// ExcludePastJobTitles: Exclude people who held any of these past job titles.
	ExcludePastJobTitles []string `json:"excludePastJobTitles,omitempty"`
	// ExcludeSchools: Exclude people who attended any of these schools, by name.
	ExcludeSchools []string `json:"excludeSchools,omitempty"`
	// ExcludeSeniorityLevelIDs: Exclude these seniority levels (same codes as seniorityLevelIds).
	ExcludeSeniorityLevelIDs []string `json:"excludeSeniorityLevelIds,omitempty"`
	// FirstNames: Filter to people whose first name matches any of these.
	FirstNames []string `json:"firstNames,omitempty"`
	// FunctionIDs: Filter by job function. Codes: 1=Accounting, 2=Administrative, 3=Arts and Design, 4=Business Development, 5=Community and Social Services, 6=Consulting, 7=Education, 8=Engineering, 9=Entrepreneurship, 10=Finance, 11=Healthcare Services, 12=Human Resources, 13=Information Technology, 14=Legal, 15=Marketing, 16=Media and Communication, 17=Military and Protective Services, 18=Operations, 19=Product Management, 20=Program and Project Management, 21=Purchasing, 22=Quality Assurance, 23=Real Estate, 24=Research, 25=Sales, 26=Customer Success and Support.
	FunctionIDs []string `json:"functionIds,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// JobTitle: Optional current job title filter (e.g. 'Software Engineer').
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastNames: Filter to people whose last name matches any of these.
	LastNames []string `json:"lastNames,omitempty"`
	// Limit: Maximum number of full profiles (with email) to return (1-25, default 10). You are billed per profile returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Optional location filter (e.g. 'San Francisco').
	Location *string `json:"location,omitempty"`
	// PastCompanies: Filter to people who previously worked at any of these companies, by name.
	PastCompanies []string `json:"pastCompanies,omitempty"`
	// PastJobTitles: Filter by a past job title the person held (e.g. ['Product Manager']).
	PastJobTitles []string `json:"pastJobTitles,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProfileLanguages: Filter by the profile's primary language.
	ProfileLanguages []string `json:"profileLanguages,omitempty"`
	// Query: Search query for LinkedIn profiles: a role, name, or keywords (e.g. 'Marketing Manager').
	Query string `json:"query"`
	// RecentlyChangedJobs: When true, only return people who recently changed jobs (a strong sales/recruiting signal).
	RecentlyChangedJobs *bool `json:"recentlyChangedJobs,omitempty"`
	// RecentlyPostedOnLinkedIn: When true, only return people who recently posted on LinkedIn (an activity signal).
	RecentlyPostedOnLinkedIn *bool `json:"recentlyPostedOnLinkedIn,omitempty"`
	// Schools: Filter to people who attended any of these schools, by name.
	Schools []string `json:"schools,omitempty"`
	// SeniorityLevelIDs: Filter by seniority level. Codes: 100=In Training, 110=Entry Level, 120=Senior, 130=Strategic, 200=Entry Level Manager, 210=Experienced Manager, 220=Director, 300=Vice President, 310=CXO, 320=Owner/Partner.
	SeniorityLevelIDs []string `json:"seniorityLevelIds,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// YearsAtCurrentCompanyIDs: Filter by tenure at the current company. Codes: 1=Less than 1 year, 2=1 to 2 years, 3=3 to 5 years, 4=6 to 10 years, 5=More than 10 years.
	YearsAtCurrentCompanyIDs []string `json:"yearsAtCurrentCompanyIds,omitempty"`
	// YearsOfExperienceIDs: Filter by total years of experience. Codes: 1=Less than 1 year, 2=1 to 2 years, 3=3 to 5 years, 4=6 to 10 years, 5=More than 10 years.
	YearsOfExperienceIDs []string `json:"yearsOfExperienceIds,omitempty"`
}

// LinkedinSearchProfilesEmailData is the data payload for LinkedIn Profile Search + Email (linkedin.search_profiles_email).
type LinkedinSearchProfilesEmailData struct {
	// Items: Matched profile records, each with a discovered work email. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchProfilesEmailItem `json:"items"`
}

// LinkedinSearchProfilesEmailItem is a generated object type.
//
// A full LinkedIn profile: name, headline, location, about, current position, work experience, education, and skills, plus the profile URL, handle, id, and a discovered work email with deliverability.
type LinkedinSearchProfilesEmailItem struct {
	// About: Profile about / summary text. Populated whenever the provider has data for the entity.
	About *string `json:"about,omitempty"`
	// City: City of the member.
	City *string `json:"city,omitempty"`
	// ConnectionsCount: Number of connections on the profile.
	ConnectionsCount *int64 `json:"connectionsCount,omitempty"`
	// Country: Country of the member.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code of the member.
	CountryCode *string `json:"countryCode,omitempty"`
	// CoverImage: Profile cover (banner) image URL. The query string is a signed token, so keep the URL intact.
	CoverImage *string `json:"coverImage,omitempty"`
	// Creator: Whether the member is in LinkedIn creator mode.
	Creator *bool `json:"creator,omitempty"`
	// CurrentPosition: Current role(s). Each entry is an open object with the position title, company, dates, and location; shape can vary by profile.
	CurrentPosition []map[string]any `json:"currentPosition,omitempty"`
	// Education: Education history. Each entry is an open object with school, degree, and field of study; shape can vary by profile.
	Education []map[string]any `json:"education,omitempty"`
	// Emails: Discovered work email(s) for the member. Each entry is an open object with the email address plus deliverability signals (deliverable, disposable, catchAllDomain, validEmailServer, qualityScore, status); may be empty when no email could be verified. Populated whenever the provider has data for the entity.
	Emails []map[string]any `json:"emails,omitempty"`
	// Experience: Full work history. Each entry is an open object with the position title, company, dates, and location; shape can vary by profile. Populated whenever the provider has data for the entity.
	Experience []map[string]any `json:"experience,omitempty"`
	// FirstName: Member's first name. Populated whenever the provider has data for the entity.
	FirstName *string `json:"firstName,omitempty"`
	// FollowerCount: Number of followers of the profile; null when the source does not report it.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// Handle: Public profile identifier (the vanity slug in the URL). Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// Headline: Profile headline (the tagline under the name). Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// Hiring: Whether the member shows the Hiring badge.
	Hiring *bool `json:"hiring,omitempty"`
	// ID: LinkedIn member URN id for the profile.
	ID string `json:"id"`
	// Image: Profile picture URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Influencer: Whether LinkedIn marks the member as an influencer.
	Influencer *bool `json:"influencer,omitempty"`
	// LastName: Member's last name. Populated whenever the provider has data for the entity.
	LastName *string `json:"lastName,omitempty"`
	// Location: Member's location as a single string (city, region, country). Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// OpenToWork: Whether the member has the Open to Work flag set.
	OpenToWork *bool `json:"openToWork,omitempty"`
	// Premium: Whether the member has a LinkedIn Premium subscription.
	Premium *bool `json:"premium,omitempty"`
	// Skills: Listed skills, as free-form strings when present.
	Skills []any `json:"skills,omitempty"`
	// State: State or region of the member.
	State *string `json:"state,omitempty"`
	// URL: Canonical LinkedIn profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: Whether LinkedIn has verified the member's identity.
	Verified *bool `json:"verified,omitempty"`
}

// LinkedinSearchProfilesThinInput is the request body for LinkedIn Profile Search (basic) (linkedin.search_profiles_thin).
type LinkedinSearchProfilesThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CurrentCompanyID: Filter by current employer, using a numeric LinkedIn company id. Comma-separate for several.
	CurrentCompanyID *string `json:"currentCompanyId,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; a page holds 10 profiles.
	Cursor *string `json:"cursor,omitempty"`
	// FirstName: Filter by first name (e.g. Jane).
	FirstName *string `json:"firstName,omitempty"`
	// FollowerOfUrn: Return only people who follow this member, given the member's LinkedIn URN.
	FollowerOfUrn *string `json:"followerOfUrn,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IndustryID: Filter by industry, using a LinkedIn industry id.
	IndustryID *string `json:"industryId,omitempty"`
	// LastName: Filter by last name (e.g. Okafor).
	LastName *string `json:"lastName,omitempty"`
	// LocationID: Filter by location, using a LinkedIn geocode id.
	LocationID *string `json:"locationId,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PastCompanyID: Filter by a previous employer, using a numeric LinkedIn company id.
	PastCompanyID *string `json:"pastCompanyId,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProfileLanguage: Filter by the language the profile is written in (ISO 2-letter code, e.g. en).
	ProfileLanguage *string `json:"profileLanguage,omitempty"`
	// Query: Search query for LinkedIn profiles - a role, name, or keywords (e.g. 'Marketing Manager').
	Query string `json:"query"`
	// SchoolID: Filter by school, using a LinkedIn school id.
	SchoolID *string `json:"schoolId,omitempty"`
	// ServiceCategoryID: Filter by service category, using a numeric service-category id.
	ServiceCategoryID *string `json:"serviceCategoryId,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Title: Filter by job title or headline (e.g. Head of Talent).
	Title *string `json:"title,omitempty"`
}

// LinkedinSearchProfilesThinData is the data payload for LinkedIn Profile Search (basic) (linkedin.search_profiles_thin).
type LinkedinSearchProfilesThinData struct {
	// Items: Matched profile records (basic fields only). Populated whenever the provider has data for the entity.
	Items []LinkedinSearchProfilesThinItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of profiles, or null/empty when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// LinkedinSearchProfilesThinItem is a generated object type.
//
// A basic LinkedIn profile record: name, handle, headline, vanity profile URL, and location.
type LinkedinSearchProfilesThinItem struct {
	// Handle: Public profile identifier (the vanity slug in the URL). Populated whenever the provider has data for the entity.
	Handle *string `json:"handle,omitempty"`
	// Headline: Profile headline (the tagline under the name). Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// ID: LinkedIn member URN id for the profile.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL.
	Image *string `json:"image,omitempty"`
	// Location: Member's location as a single string (city, region, country).
	Location *string `json:"location,omitempty"`
	// Name: Member's display name.
	Name *string `json:"name,omitempty"`
	// Premium: Whether the member has LinkedIn Premium.
	Premium *bool `json:"premium,omitempty"`
	// URL: Canonical LinkedIn vanity profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: Whether LinkedIn has verified the member's identity.
	Verified *bool `json:"verified,omitempty"`
}

// LinkedinSearchServicesInput is the request body for LinkedIn Service Provider Search (linkedin.search_services).
type LinkedinSearchServicesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// GeoID: LinkedIn geo id to target a precise location (e.g. 103644278 for the United States); more exact than the free-text location, and overrides it when both are sent.
	GeoID *string `json:"geoId,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Location: Optional location filter as a place name (e.g. 'Australia', 'New York'). LinkedIn picks its closest location match, so a short or ambiguous name can land elsewhere; use geoId for an exact place.
	Location *string `json:"location,omitempty"`
	// Page: Which page of up to 10 people to return, starting at 1 (1-100, default 1). Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The service to search for, as keywords (e.g. 'Web Development', 'Accounting', 'Photography').
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinSearchServicesData is the data payload for LinkedIn Service Provider Search (linkedin.search_services).
type LinkedinSearchServicesData struct {
	// Items: People offering a matching service, in LinkedIn's order. Populated whenever the provider has data for the entity.
	Items []LinkedinSearchServicesItem `json:"items"`
	// Page: The page this response holds, starting at 1, or null when not reported.
	Page *int64 `json:"page"`
	// TotalPages: Number of result pages LinkedIn will serve for this search (at most 100), or null when not reported. Stop paging after this page.
	TotalPages *int64 `json:"totalPages"`
	// TotalResults: How many people match the search in total, including those past the last reachable page, or null when not reported.
	TotalResults *int64 `json:"totalResults"`
}

// LinkedinSearchServicesItem is a generated object type.
type LinkedinSearchServicesItem struct {
	// About: Profile about / summary text, when the member has one.
	About *string `json:"about,omitempty"`
	// Headline: Profile headline (the tagline under the name). Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// ID: LinkedIn member URN id for the profile. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Profile picture URL. The query string is a signed token, so keep the URL intact.
	Image *string `json:"image,omitempty"`
	// Location: Member's location as a single string (city, region, country). Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// Name: Member's display name. Some members show only a last-name initial (e.g. 'Chris S.'). Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// ServiceURL: URL of the member's LinkedIn service page. Populated whenever the provider has data for the entity.
	ServiceURL *string `json:"serviceUrl,omitempty"`
	// Services: Names of the services the member offers (e.g. 'Web Development', 'Web Design'). Populated whenever the provider has data for the entity.
	Services []string `json:"services,omitempty"`
	// URL: LinkedIn profile URL built from the member id (https://www.linkedin.com/in/<id>). It opens the profile and can be passed to linkedin.profile. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// LinkedinWebSearchPostsInput is the request body for LinkedIn Post Web Search (linkedin.web_search_posts).
type LinkedinWebSearchPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// DatePosted: Filter by recency. One of last-hour, last-day, last-week, last-month, last-year.
	DatePosted *string `json:"datePosted,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The post search query.
	Query string `json:"query"`
	// RequireCursor: Deprecated. Every source for this search returns a nextCursor, so this changes nothing about the price or which source serves you; it stays accepted so callers that already send it keep working. Name output fields in requireFields instead.
	RequireCursor *bool `json:"requireCursor,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `transcript` or `authorFollowers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LinkedinWebSearchPostsData is the data payload for LinkedIn Post Web Search (linkedin.web_search_posts).
type LinkedinWebSearchPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: Posts matching the search query. Populated whenever the provider has data for the entity.
	Posts []LinkedinWebSearchPostsPost `json:"posts"`
}

// LinkedinWebSearchPostsPost is a generated object type.
type LinkedinWebSearchPostsPost struct {
	// AuthorFollowers: Follower count of the post's author at capture time. Null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorName: Display name of the post's author. Empty when the upstream omits it.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical profile URL of the post's author, with tracking query params stripped. Empty when the upstream omits it.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AvatarURL: URL of the post author's profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CommentCount: Total number of comments on the post.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's LinkedIn activity ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Images attached to the post, a document post's page images included. Null when the serving source does not report them.
	Images []LinkedinWebSearchPostsPostImage `json:"images,omitempty"`
	// PollOptions: Options and public vote counts for an attached poll, empty when the post has no poll. Null when the serving source does not report polls.
	PollOptions []LinkedinWebSearchPostsPostPollOption `json:"pollOptions,omitempty"`
	// PollQuestion: Question asked by an attached LinkedIn poll. Null when the post has no poll or the serving source does not report it.
	PollQuestion *string `json:"pollQuestion,omitempty"`
	// PollTotalVotes: Total votes recorded by the attached poll. Null when the post has no poll or the serving source does not report it.
	PollTotalVotes *int64 `json:"pollTotalVotes,omitempty"`
	// ReactionCount: Total number of reactions on the post.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// Text: Text content of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// TopComments: A few of the post's top comments as the serving source returns them, not every comment. Null when the serving source does not report them.
	TopComments []LinkedinWebSearchPostsPostTopComment `json:"topComments,omitempty"`
	// Transcript: Transcript of the post's video. Null when the post has no video, no transcript is available, or the serving source does not report it.
	Transcript *string `json:"transcript,omitempty"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: URL of the attached video file, when the post has one. The query string is a signed token, so keep the URL intact. Null when the post has no video or the serving source does not report it.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// LinkedinWebSearchPostsPostImage is a generated object type.
type LinkedinWebSearchPostsPostImage struct {
	// URL: URL of an attached image. The query string is a signed token, so keep the URL intact.
	URL string `json:"url"`
}

// LinkedinWebSearchPostsPostPollOption is a generated object type.
type LinkedinWebSearchPostsPostPollOption struct {
	// Text: Poll option text.
	Text string `json:"text"`
	// Votes: Votes recorded for this option.
	Votes int64 `json:"votes"`
}

// LinkedinWebSearchPostsPostTopComment is a generated object type.
type LinkedinWebSearchPostsPostTopComment struct {
	// AuthorName: Display name of the commenter.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: LinkedIn profile URL of the commenter.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Text: Text of the comment.
	Text *string `json:"text,omitempty"`
}

// LinkedinNamespace exposes typed methods for the linkedin platform.
type LinkedinNamespace struct {
	client *Client
}

// Ad calls LinkedIn Ad Details (slug "linkedin.ad").
//
// Look up a single LinkedIn Ad Library ad by URL and get the advertiser, headline, creative text, format, CTA, run dates, and impressions as clean JSON.
func (n *LinkedinNamespace) Ad(ctx context.Context, input LinkedinAdInput, opts ...RequestOption) (*RunResult[LinkedinAdData], error) {
	return runTyped[LinkedinAdData](ctx, n.client, "linkedin.ad", input, opts...)
}

// Ads calls LinkedIn Ads Library (slug "linkedin.ads").
//
// Search the LinkedIn Ad Library by search URL and list the matching ads (advertiser, creative text, format).
func (n *LinkedinNamespace) Ads(ctx context.Context, input LinkedinAdsInput, opts ...RequestOption) (*RunResult[LinkedinAdsData], error) {
	return runTyped[LinkedinAdsData](ctx, n.client, "linkedin.ads", input, opts...)
}

// AdsSearch calls LinkedIn Ad Search (slug "linkedin.ads_search").
//
// Search the LinkedIn Ad Library by company or keyword and list matching ads (advertiser, headline, creative text, format, CTA, and run dates) with pagination.
func (n *LinkedinNamespace) AdsSearch(ctx context.Context, input LinkedinAdsSearchInput, opts ...RequestOption) (*RunResult[LinkedinAdsSearchData], error) {
	return runTyped[LinkedinAdsSearchData](ctx, n.client, "linkedin.ads_search", input, opts...)
}

// IterAdsSearch iterates items across pages for LinkedIn Ad Search (slug "linkedin.ads_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search the LinkedIn Ad Library by company or keyword and list matching ads (advertiser, headline, creative text, format, CTA, and run dates) with pagination.
func (n *LinkedinNamespace) IterAdsSearch(ctx context.Context, input LinkedinAdsSearchInput, opts ...RequestOption) *Paginator[LinkedinAdsSearchAd, LinkedinAdsSearchData] {
	return newPaginator[LinkedinAdsSearchAd, LinkedinAdsSearchData](n.client, "linkedin.ads_search", input, "ads", "nextCursor", opts...)
}

// Article calls LinkedIn Article (slug "linkedin.article").
//
// Read a public LinkedIn article or newsletter issue by URL, including its full body text, author, publication time, and engagement counts.
func (n *LinkedinNamespace) Article(ctx context.Context, input LinkedinArticleInput, opts ...RequestOption) (*RunResult[LinkedinArticleData], error) {
	return runTyped[LinkedinArticleData](ctx, n.client, "linkedin.article", input, opts...)
}

// CommentReactions calls LinkedIn Comment Reactions (slug "linkedin.comment_reactions").
//
// List who reacted to a comment on a LinkedIn post - reactor name, profile URL, job title, and reaction type, 100 per page.
func (n *LinkedinNamespace) CommentReactions(ctx context.Context, input LinkedinCommentReactionsInput, opts ...RequestOption) (*RunResult[LinkedinCommentReactionsData], error) {
	return runTyped[LinkedinCommentReactionsData](ctx, n.client, "linkedin.comment_reactions", input, opts...)
}

// CommentReplies calls LinkedIn Comment Replies (slug "linkedin.comment_replies").
//
// List up to the 10 newest replies to a comment on a LinkedIn post - reply text, replier name/URL/job title, timestamps, and likes.
func (n *LinkedinNamespace) CommentReplies(ctx context.Context, input LinkedinCommentRepliesInput, opts ...RequestOption) (*RunResult[LinkedinCommentRepliesData], error) {
	return runTyped[LinkedinCommentRepliesData](ctx, n.client, "linkedin.comment_replies", input, opts...)
}

// Company calls LinkedIn Company (slug "linkedin.company").
//
// Look up a company on LinkedIn by company page URL: industry, employee count, headquarters, founded year, website, and description.
func (n *LinkedinNamespace) Company(ctx context.Context, input LinkedinCompanyInput, opts ...RequestOption) (*RunResult[LinkedinCompanyData], error) {
	return runTyped[LinkedinCompanyData](ctx, n.client, "linkedin.company", input, opts...)
}

// CompanyEmployees calls LinkedIn Company Employees (slug "linkedin.company_employees").
//
// List the employees of a LinkedIn company by name or company URL, with optional job-title filtering.
func (n *LinkedinNamespace) CompanyEmployees(ctx context.Context, input LinkedinCompanyEmployeesInput, opts ...RequestOption) (*RunResult[LinkedinCompanyEmployeesData], error) {
	return runTyped[LinkedinCompanyEmployeesData](ctx, n.client, "linkedin.company_employees", input, opts...)
}

// CompanyPosts calls LinkedIn Company Posts (slug "linkedin.company_posts").
//
// List a LinkedIn company page's recent posts by URL: full text, canonical link, publish date, author, engagement counts with a per-reaction breakdown, and attached media.
func (n *LinkedinNamespace) CompanyPosts(ctx context.Context, input LinkedinCompanyPostsInput, opts ...RequestOption) (*RunResult[LinkedinCompanyPostsData], error) {
	return runTyped[LinkedinCompanyPostsData](ctx, n.client, "linkedin.company_posts", input, opts...)
}

// CompanyPostsThin calls LinkedIn Company Posts (basic) (slug "linkedin.company_posts_thin").
//
// Post text and link only. No engagement counts, author details, media, or reaction breakdown - for those use linkedin.company_posts.
func (n *LinkedinNamespace) CompanyPostsThin(ctx context.Context, input LinkedinCompanyPostsThinInput, opts ...RequestOption) (*RunResult[LinkedinCompanyPostsThinData], error) {
	return runTyped[LinkedinCompanyPostsThinData](ctx, n.client, "linkedin.company_posts_thin", input, opts...)
}

// CompanyThin calls LinkedIn Company (basic) (slug "linkedin.company_thin").
//
// Basic company: name, description, employee count, industry, logo, website, tagline, plus follower count and founded year when available. No office locations or funding data - for those use linkedin.company.
func (n *LinkedinNamespace) CompanyThin(ctx context.Context, input LinkedinCompanyThinInput, opts ...RequestOption) (*RunResult[LinkedinCompanyThinData], error) {
	return runTyped[LinkedinCompanyThinData](ctx, n.client, "linkedin.company_thin", input, opts...)
}

// Email calls LinkedIn Email Finder (slug "linkedin.email").
//
// Find the deliverability-validated work email behind a LinkedIn profile URL or public ID. Returns each discovered email with its deliverability, validation status, and quality score, plus the person's name and headline.
func (n *LinkedinNamespace) Email(ctx context.Context, input LinkedinEmailInput, opts ...RequestOption) (*RunResult[LinkedinEmailData], error) {
	return runTyped[LinkedinEmailData](ctx, n.client, "linkedin.email", input, opts...)
}

// Group calls LinkedIn Group (slug "linkedin.group").
//
// Fetch one LinkedIn group by URL or id: name, description, rules, member count, logo and cover image, creation date, visibility and join settings, and its admins.
func (n *LinkedinNamespace) Group(ctx context.Context, input LinkedinGroupInput, opts ...RequestOption) (*RunResult[LinkedinGroupData], error) {
	return runTyped[LinkedinGroupData](ctx, n.client, "linkedin.group", input, opts...)
}

// GroupPosts calls LinkedIn Group Posts (slug "linkedin.group_posts").
//
// List the posts in a LinkedIn group by group URL, newest first: full text, canonical link, publish date, author, engagement counts with a per-reaction breakdown, and attached media. One call returns a page of about 100 posts; pass page to go further back.
func (n *LinkedinNamespace) GroupPosts(ctx context.Context, input LinkedinGroupPostsInput, opts ...RequestOption) (*RunResult[LinkedinGroupPostsData], error) {
	return runTyped[LinkedinGroupPostsData](ctx, n.client, "linkedin.group_posts", input, opts...)
}

// Job calls LinkedIn Job (slug "linkedin.job").
//
// Fetch one LinkedIn job posting by URL: title, full description, location, salary when disclosed, applicant count, employment and workplace type, seniority, benefits, industries, apply links, posting and expiry dates, the hiring team, the applicant tracking system behind it, and the hiring company with its size, follower count, website and description.
func (n *LinkedinNamespace) Job(ctx context.Context, input LinkedinJobInput, opts ...RequestOption) (*RunResult[LinkedinJobData], error) {
	return runTyped[LinkedinJobData](ctx, n.client, "linkedin.job", input, opts...)
}

// Jobs calls LinkedIn Jobs (slug "linkedin.jobs").
//
// Search LinkedIn jobs by title and location: full job listings with description, salary, seniority, applicant count, and company, up to 25 per call.
func (n *LinkedinNamespace) Jobs(ctx context.Context, input LinkedinJobsInput, opts ...RequestOption) (*RunResult[LinkedinJobsData], error) {
	return runTyped[LinkedinJobsData](ctx, n.client, "linkedin.jobs", input, opts...)
}

// IterJobs iterates items across pages for LinkedIn Jobs (slug "linkedin.jobs").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search LinkedIn jobs by title and location: full job listings with description, salary, seniority, applicant count, and company, up to 25 per call.
func (n *LinkedinNamespace) IterJobs(ctx context.Context, input LinkedinJobsInput, opts ...RequestOption) *Paginator[LinkedinJobsItem, LinkedinJobsData] {
	return newPaginator[LinkedinJobsItem, LinkedinJobsData](n.client, "linkedin.jobs", input, "items", "nextCursor", opts...)
}

// JobsThin calls LinkedIn Jobs (index) (slug "linkedin.jobs_thin").
//
// Cheap job index: title, company, location, posted date, URL. No description, salary, applicant counts, or seniority - for those use linkedin.jobs.
func (n *LinkedinNamespace) JobsThin(ctx context.Context, input LinkedinJobsThinInput, opts ...RequestOption) (*RunResult[LinkedinJobsThinData], error) {
	return runTyped[LinkedinJobsThinData](ctx, n.client, "linkedin.jobs_thin", input, opts...)
}

// IterJobsThin iterates items across pages for LinkedIn Jobs (index) (slug "linkedin.jobs_thin").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Cheap job index: title, company, location, posted date, URL. No description, salary, applicant counts, or seniority - for those use linkedin.jobs.
func (n *LinkedinNamespace) IterJobsThin(ctx context.Context, input LinkedinJobsThinInput, opts ...RequestOption) *Paginator[LinkedinJobsThinItem, LinkedinJobsThinData] {
	return newPaginator[LinkedinJobsThinItem, LinkedinJobsThinData](n.client, "linkedin.jobs_thin", input, "items", "nextCursor", opts...)
}

// Post calls LinkedIn Post (slug "linkedin.post").
//
// Fetch a single LinkedIn post or article by URL (title, text, author, like and comment counts, publish date).
func (n *LinkedinNamespace) Post(ctx context.Context, input LinkedinPostInput, opts ...RequestOption) (*RunResult[LinkedinPostData], error) {
	return runTyped[LinkedinPostData](ctx, n.client, "linkedin.post", input, opts...)
}

// PostComments calls LinkedIn Post Comments (slug "linkedin.post_comments").
//
// List comments on a LinkedIn post - full text, commenter name/URL/job title, timestamps, and engagement.
func (n *LinkedinNamespace) PostComments(ctx context.Context, input LinkedinPostCommentsInput, opts ...RequestOption) (*RunResult[LinkedinPostCommentsData], error) {
	return runTyped[LinkedinPostCommentsData](ctx, n.client, "linkedin.post_comments", input, opts...)
}

// PostReactions calls LinkedIn Post Reactions (slug "linkedin.post_reactions").
//
// List who reacted to a LinkedIn post - reactor name, profile URL, job title, and reaction type. Lead-gen grade.
func (n *LinkedinNamespace) PostReactions(ctx context.Context, input LinkedinPostReactionsInput, opts ...RequestOption) (*RunResult[LinkedinPostReactionsData], error) {
	return runTyped[LinkedinPostReactionsData](ctx, n.client, "linkedin.post_reactions", input, opts...)
}

// PostTranscript calls LinkedIn Post Transcript (slug "linkedin.post_transcript").
//
// Get the spoken transcript of a LinkedIn video post by URL.
func (n *LinkedinNamespace) PostTranscript(ctx context.Context, input LinkedinPostTranscriptInput, opts ...RequestOption) (*RunResult[LinkedinPostTranscriptData], error) {
	return runTyped[LinkedinPostTranscriptData](ctx, n.client, "linkedin.post_transcript", input, opts...)
}

// Profile calls LinkedIn Profile (slug "linkedin.profile").
//
// Get a LinkedIn profile by URL: name, headline, location, current job, full work experience, education, and skills for any LinkedIn member.
func (n *LinkedinNamespace) Profile(ctx context.Context, input LinkedinProfileInput, opts ...RequestOption) (*RunResult[LinkedinProfileData], error) {
	return runTyped[LinkedinProfileData](ctx, n.client, "linkedin.profile", input, opts...)
}

// ProfileComments calls LinkedIn Profile Comments (slug "linkedin.profile_comments").
//
// List the comments a LinkedIn member has left on other people's posts - the comment text, its permalink and timestamp, plus the post it was left on and that post's author and engagement.
func (n *LinkedinNamespace) ProfileComments(ctx context.Context, input LinkedinProfileCommentsInput, opts ...RequestOption) (*RunResult[LinkedinProfileCommentsData], error) {
	return runTyped[LinkedinProfileCommentsData](ctx, n.client, "linkedin.profile_comments", input, opts...)
}

// ProfilePostsFull calls LinkedIn Profile Posts (full) (slug "linkedin.profile_posts_full").
//
// Fetch recent public LinkedIn profile posts with enriched author, engagement, article, newsletter, media, annotation, repost, and social activity details.
func (n *LinkedinNamespace) ProfilePostsFull(ctx context.Context, input LinkedinProfilePostsFullInput, opts ...RequestOption) (*RunResult[LinkedinProfilePostsFullData], error) {
	return runTyped[LinkedinProfilePostsFullData](ctx, n.client, "linkedin.profile_posts_full", input, opts...)
}

// IterProfilePostsFull iterates items across pages for LinkedIn Profile Posts (full) (slug "linkedin.profile_posts_full").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch recent public LinkedIn profile posts with enriched author, engagement, article, newsletter, media, annotation, repost, and social activity details.
func (n *LinkedinNamespace) IterProfilePostsFull(ctx context.Context, input LinkedinProfilePostsFullInput, opts ...RequestOption) *Paginator[LinkedinProfilePostsFullItem, LinkedinProfilePostsFullData] {
	return newPaginator[LinkedinProfilePostsFullItem, LinkedinProfilePostsFullData](n.client, "linkedin.profile_posts_full", input, "items", "nextCursor", opts...)
}

// ProfilePostsThin calls LinkedIn Profile Posts (basic) (slug "linkedin.profile_posts_thin").
//
// Fetch recent public LinkedIn profile posts with portable identity, author, engagement, article, image, video, and repost fields.
func (n *LinkedinNamespace) ProfilePostsThin(ctx context.Context, input LinkedinProfilePostsThinInput, opts ...RequestOption) (*RunResult[LinkedinProfilePostsThinData], error) {
	return runTyped[LinkedinProfilePostsThinData](ctx, n.client, "linkedin.profile_posts_thin", input, opts...)
}

// IterProfilePostsThin iterates items across pages for LinkedIn Profile Posts (basic) (slug "linkedin.profile_posts_thin").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch recent public LinkedIn profile posts with portable identity, author, engagement, article, image, video, and repost fields.
func (n *LinkedinNamespace) IterProfilePostsThin(ctx context.Context, input LinkedinProfilePostsThinInput, opts ...RequestOption) *Paginator[LinkedinProfilePostsThinItem, LinkedinProfilePostsThinData] {
	return newPaginator[LinkedinProfilePostsThinItem, LinkedinProfilePostsThinData](n.client, "linkedin.profile_posts_thin", input, "items", "nextCursor", opts...)
}

// ProfileReactions calls LinkedIn Profile Reactions (slug "linkedin.profile_reactions").
//
// List the posts a LinkedIn member has reacted to - the reaction, its timestamp, and the full post it was made on with author and engagement.
func (n *LinkedinNamespace) ProfileReactions(ctx context.Context, input LinkedinProfileReactionsInput, opts ...RequestOption) (*RunResult[LinkedinProfileReactionsData], error) {
	return runTyped[LinkedinProfileReactionsData](ctx, n.client, "linkedin.profile_reactions", input, opts...)
}

// ProfileThin calls LinkedIn Profile (basic) (slug "linkedin.profile_thin").
//
// Lightweight profile: name, avatar, location, about text, followers, public id, current company, and a basic experience/education list (company + dates; headline, job titles, the current-role flag and the connections label only where the source and the profile show them, so name headline or currentPosition in requireFields when you need them; no per-role descriptions or skills; past companies may be redacted). How much work history comes back varies by source and may be only the latest role. For the full work history, skills, certifications, and verified flags use linkedin.profile.
func (n *LinkedinNamespace) ProfileThin(ctx context.Context, input LinkedinProfileThinInput, opts ...RequestOption) (*RunResult[LinkedinProfileThinData], error) {
	return runTyped[LinkedinProfileThinData](ctx, n.client, "linkedin.profile_thin", input, opts...)
}

// SearchAccounts calls LinkedIn Sales Navigator Account Search (slug "linkedin.search_accounts").
//
// LinkedIn company search with Sales Navigator's account filters: one call returns a page of up to 25 companies matching filters on industry, headquarters location, headcount, and follower count, with industries and headquarters locations to exclude. Each company comes with name, industry, size, description, and logo, and its url opens the company page and can be passed to linkedin.company for the full record. To search companies by keyword use linkedin.search_companies; to find people at matching companies use linkedin.search_leads.
func (n *LinkedinNamespace) SearchAccounts(ctx context.Context, input LinkedinSearchAccountsInput, opts ...RequestOption) (*RunResult[LinkedinSearchAccountsData], error) {
	return runTyped[LinkedinSearchAccountsData](ctx, n.client, "linkedin.search_accounts", input, opts...)
}

// SearchCompanies calls LinkedIn Company Search (slug "linkedin.search_companies").
//
// Search LinkedIn companies by keyword with optional location filtering, returning normalized company records.
func (n *LinkedinNamespace) SearchCompanies(ctx context.Context, input LinkedinSearchCompaniesInput, opts ...RequestOption) (*RunResult[LinkedinSearchCompaniesData], error) {
	return runTyped[LinkedinSearchCompaniesData](ctx, n.client, "linkedin.search_companies", input, opts...)
}

// SearchGroups calls LinkedIn Group Search (slug "linkedin.search_groups").
//
// Search LinkedIn groups by keyword, 10 per page: group name, URL, member count, summary, and logo.
func (n *LinkedinNamespace) SearchGroups(ctx context.Context, input LinkedinSearchGroupsInput, opts ...RequestOption) (*RunResult[LinkedinSearchGroupsData], error) {
	return runTyped[LinkedinSearchGroupsData](ctx, n.client, "linkedin.search_groups", input, opts...)
}

// SearchLeads calls LinkedIn Sales Navigator Lead Search (slug "linkedin.search_leads").
//
// LinkedIn lead search with Sales Navigator's search and filters: one call returns a page of up to 25 people matching a keyword and Sales Navigator lead filters (location, job title, current and past company, school, seniority, function, company size, and more), or the results of a Sales Navigator lead-search URL you built yourself. Each lead comes with name, current positions, location, and photo, and its url opens the profile and can be passed to linkedin.profile for the full record. For full profiles in one call use linkedin.search_profiles.
func (n *LinkedinNamespace) SearchLeads(ctx context.Context, input LinkedinSearchLeadsInput, opts ...RequestOption) (*RunResult[LinkedinSearchLeadsData], error) {
	return runTyped[LinkedinSearchLeadsData](ctx, n.client, "linkedin.search_leads", input, opts...)
}

// SearchPosts calls LinkedIn Post Search (slug "linkedin.search_posts").
//
// Search public LinkedIn posts by keyword with LinkedIn's own post search: text, link, author, engagement and publish date. For web search results with top comments, video links and transcripts, use linkedin.web_search_posts.
func (n *LinkedinNamespace) SearchPosts(ctx context.Context, input LinkedinSearchPostsInput, opts ...RequestOption) (*RunResult[LinkedinSearchPostsData], error) {
	return runTyped[LinkedinSearchPostsData](ctx, n.client, "linkedin.search_posts", input, opts...)
}

// IterSearchPosts iterates items across pages for LinkedIn Post Search (slug "linkedin.search_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public LinkedIn posts by keyword with LinkedIn's own post search: text, link, author, engagement and publish date. For web search results with top comments, video links and transcripts, use linkedin.web_search_posts.
func (n *LinkedinNamespace) IterSearchPosts(ctx context.Context, input LinkedinSearchPostsInput, opts ...RequestOption) *Paginator[LinkedinSearchPostsPost, LinkedinSearchPostsData] {
	return newPaginator[LinkedinSearchPostsPost, LinkedinSearchPostsData](n.client, "linkedin.search_posts", input, "posts", "nextCursor", opts...)
}

// SearchPostsFull calls LinkedIn Post Search (full) (slug "linkedin.search_posts_full").
//
// Search public LinkedIn posts with rich author, engagement, attachment, and poll details.
func (n *LinkedinNamespace) SearchPostsFull(ctx context.Context, input LinkedinSearchPostsFullInput, opts ...RequestOption) (*RunResult[LinkedinSearchPostsFullData], error) {
	return runTyped[LinkedinSearchPostsFullData](ctx, n.client, "linkedin.search_posts_full", input, opts...)
}

// SearchProfiles calls LinkedIn Profile Search (slug "linkedin.search_profiles").
//
// Search LinkedIn profiles by keyword with optional location and job-title filters. Each match returns a full profile record: name, headline, location, current position, work experience, education, and skills, plus the profile URL, handle, and id. For a cheaper name/headline/URL-only search use linkedin.search_profiles_thin; add emails with linkedin.search_profiles_email.
func (n *LinkedinNamespace) SearchProfiles(ctx context.Context, input LinkedinSearchProfilesInput, opts ...RequestOption) (*RunResult[LinkedinSearchProfilesData], error) {
	return runTyped[LinkedinSearchProfilesData](ctx, n.client, "linkedin.search_profiles", input, opts...)
}

// SearchProfilesEmail calls LinkedIn Profile Search + Email (slug "linkedin.search_profiles_email").
//
// People search returning a full profile AND a verified work email for each hit. Search LinkedIn profiles by keyword with optional location and job-title filters; each match returns the full profile record (name, headline, location, current position, work experience, education, and skills, plus the profile URL, handle, and id) together with an emails array carrying the discovered work email and its deliverability. Email discovery is best effort and needs the profile to expose a resolvable company domain, so on a broad search many matches return an empty emails array while still billing the email rate. If you already have names and company domains, email.find, email_finding.icypeas, and email_finding.dropleads resolve addresses directly for less, and linkedin.email enriches a single known profile URL. For a full profile without email use linkedin.search_profiles; for a cheaper name/headline/URL-only search use linkedin.search_profiles_thin.
func (n *LinkedinNamespace) SearchProfilesEmail(ctx context.Context, input LinkedinSearchProfilesEmailInput, opts ...RequestOption) (*RunResult[LinkedinSearchProfilesEmailData], error) {
	return runTyped[LinkedinSearchProfilesEmailData](ctx, n.client, "linkedin.search_profiles_email", input, opts...)
}

// SearchProfilesThin calls LinkedIn Profile Search (basic) (slug "linkedin.search_profiles_thin").
//
// Cheap people search: name/handle, headline, VANITY profile URL, location. No full profile or email - for full profiles per hit use linkedin.search_profiles, add emails with linkedin.search_profiles_email.
func (n *LinkedinNamespace) SearchProfilesThin(ctx context.Context, input LinkedinSearchProfilesThinInput, opts ...RequestOption) (*RunResult[LinkedinSearchProfilesThinData], error) {
	return runTyped[LinkedinSearchProfilesThinData](ctx, n.client, "linkedin.search_profiles_thin", input, opts...)
}

// IterSearchProfilesThin iterates items across pages for LinkedIn Profile Search (basic) (slug "linkedin.search_profiles_thin").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Cheap people search: name/handle, headline, VANITY profile URL, location. No full profile or email - for full profiles per hit use linkedin.search_profiles, add emails with linkedin.search_profiles_email.
func (n *LinkedinNamespace) IterSearchProfilesThin(ctx context.Context, input LinkedinSearchProfilesThinInput, opts ...RequestOption) *Paginator[LinkedinSearchProfilesThinItem, LinkedinSearchProfilesThinData] {
	return newPaginator[LinkedinSearchProfilesThinItem, LinkedinSearchProfilesThinData](n.client, "linkedin.search_profiles_thin", input, "items", "nextCursor", opts...)
}

// SearchServices calls LinkedIn Service Provider Search (slug "linkedin.search_services").
//
// Find freelancers and service providers on LinkedIn by the service they offer (e.g. 'Web Development'), optionally in a location. One call returns a page of up to 10 people, each with name, headline, location, about text, photo, profile URL, service page URL, and the list of services they offer. The profile URL can be passed to linkedin.profile for the full record.
func (n *LinkedinNamespace) SearchServices(ctx context.Context, input LinkedinSearchServicesInput, opts ...RequestOption) (*RunResult[LinkedinSearchServicesData], error) {
	return runTyped[LinkedinSearchServicesData](ctx, n.client, "linkedin.search_services", input, opts...)
}

// WebSearchPosts calls LinkedIn Post Web Search (slug "linkedin.web_search_posts").
//
// Search public LinkedIn posts by keyword through web search results: text, link, author, engagement, publish date, top comments, video and transcript. Results are the posts a search engine has indexed, not LinkedIn's own post search, and work best with English keywords. For LinkedIn's own post search, use linkedin.search_posts.
func (n *LinkedinNamespace) WebSearchPosts(ctx context.Context, input LinkedinWebSearchPostsInput, opts ...RequestOption) (*RunResult[LinkedinWebSearchPostsData], error) {
	return runTyped[LinkedinWebSearchPostsData](ctx, n.client, "linkedin.web_search_posts", input, opts...)
}

// IterWebSearchPosts iterates items across pages for LinkedIn Post Web Search (slug "linkedin.web_search_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public LinkedIn posts by keyword through web search results: text, link, author, engagement, publish date, top comments, video and transcript. Results are the posts a search engine has indexed, not LinkedIn's own post search, and work best with English keywords. For LinkedIn's own post search, use linkedin.search_posts.
func (n *LinkedinNamespace) IterWebSearchPosts(ctx context.Context, input LinkedinWebSearchPostsInput, opts ...RequestOption) *Paginator[LinkedinWebSearchPostsPost, LinkedinWebSearchPostsData] {
	return newPaginator[LinkedinWebSearchPostsPost, LinkedinWebSearchPostsData](n.client, "linkedin.web_search_posts", input, "posts", "nextCursor", opts...)
}
