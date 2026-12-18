// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// FacebookAdDetailsInput is the request body for Facebook Ad Details (facebook.ad_details).
type FacebookAdDetailsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Meta Ad Library ad ID (e.g. "702369045530963"). Provide either id or url.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Meta Ad Library ad URL (e.g. "https://www.facebook.com/ads/library?id=1185617869915074"). Provide either id or url.
	URL *string `json:"url,omitempty"`
}

// FacebookAdDetailsData is the data payload for Facebook Ad Details (facebook.ad_details).
type FacebookAdDetailsData struct {
	// Active: Whether the ad is currently running.
	Active *bool `json:"active,omitempty"`
	// AdArchiveID: Ad Library archive ID (stable identity). Populated whenever the provider has data for the entity.
	AdArchiveID string `json:"adArchiveId"`
	// Caption: Caption line of the ad creative, usually the advertiser's display domain.
	Caption *string `json:"caption,omitempty"`
	// Categories: Ad Library categories the ad is filed under.
	Categories []string `json:"categories,omitempty"`
	// Creatives: One entry per card of a carousel, dynamic-product, or dynamic-creative ad, in the order Meta returns them, each with its own text and destination. Single-creative ads return an empty array. The same card images and videos also appear in media. Meta CDN media URLs are signed and expire.
	Creatives []FacebookAdDetailsCreative `json:"creatives,omitempty"`
	// CtaText: Call-to-action label. Populated whenever the provider has data for the entity.
	CtaText *string `json:"ctaText,omitempty"`
	// Currency: Spend currency, may be empty.
	Currency *string `json:"currency,omitempty"`
	// DisplayFormat: Ad creative format. Populated whenever the provider has data for the entity.
	DisplayFormat *string `json:"displayFormat,omitempty"`
	// EndDate: Run end, epoch seconds.
	EndDate *int64 `json:"endDate,omitempty"`
	// IsReshared: Whether the ad creative is a reshare of another post.
	IsReshared *bool `json:"isReshared,omitempty"`
	// LinkDescription: Description text shown under the ad's link.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Creative destination URL. Populated whenever the provider has data for the entity.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Media: Creative attached to the ad: one element per image, video, or carousel card, in the order the ad presents them. Empty when the ad has none.
	Media []FacebookAdDetailsMedia `json:"media,omitempty"`
	// PageCategories: Categories Facebook lists the advertising page under.
	PageCategories []string `json:"pageCategories,omitempty"`
	// PageDeleted: Whether the advertising page has been deleted.
	PageDeleted *bool `json:"pageDeleted,omitempty"`
	// PageID: Advertiser page ID (stable identity). Populated whenever the provider has data for the entity.
	PageID string `json:"pageId"`
	// PageLikes: Like count of the advertising page.
	PageLikes *int64 `json:"pageLikes,omitempty"`
	// PageName: Advertiser page name. Populated whenever the provider has data for the entity.
	PageName *string `json:"pageName,omitempty"`
	// PageProfilePicture: Profile picture of the advertising page. This is the advertiser's identity image, not ad creative.
	PageProfilePicture *string `json:"pageProfilePicture,omitempty"`
	// PageURL: Canonical Facebook URL of the advertising page.
	PageURL *string `json:"pageUrl,omitempty"`
	// Platforms: Publisher platforms the ad runs on. Populated whenever the provider has data for the entity.
	Platforms []string `json:"platforms,omitempty"`
	// SourceURL: Inspectable Meta Ad Library URL for this ad. Populated whenever the provider has data for the entity.
	SourceURL string `json:"sourceUrl"`
	// StartDate: Run start, epoch seconds. Populated whenever the provider has data for the entity.
	StartDate *int64 `json:"startDate,omitempty"`
	// Text: Ad body text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// Title: Creative title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
}

// FacebookAdDetailsCreative is a generated object type.
type FacebookAdDetailsCreative struct {
	// Body: Card body text.
	Body *string `json:"body,omitempty"`
	// Caption: Card display caption, usually the destination domain.
	Caption *string `json:"caption,omitempty"`
	// CtaText: Card call-to-action label (e.g. "Shop Now").
	CtaText *string `json:"ctaText,omitempty"`
	// CtaType: Card call-to-action type (e.g. "SHOP_NOW").
	CtaType *string `json:"ctaType,omitempty"`
	// Image: Card image URL. For a video card this is the poster frame.
	Image *string `json:"image,omitempty"`
	// LinkDescription: Card secondary description line.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Card destination URL.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Title: Card headline.
	Title *string `json:"title,omitempty"`
	// VideoURL: Card video file URL (HD when supplied, otherwise SD). Present only on video cards.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// FacebookAdDetailsMedia is a generated object type.
type FacebookAdDetailsMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// FacebookAdDetailsFullInput is the request body for Facebook Ad Creative Details (facebook.ad_details_full).
type FacebookAdDetailsFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Meta Ad Library ad ID - the numeric id in an Ad Library URL (e.g. "962050096457659" from https://www.facebook.com/ads/library/?id=962050096457659).
	ID string `json:"id"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookAdDetailsFullData is the data payload for Facebook Ad Creative Details (facebook.ad_details_full).
type FacebookAdDetailsFullData struct {
	// Active: Whether the ad is currently running.
	Active *bool `json:"active,omitempty"`
	// AdArchiveID: Ad Library archive ID (stable identity). Populated whenever the provider has data for the entity.
	AdArchiveID string `json:"adArchiveId"`
	// Body: Ad body text. Populated whenever the provider has data for the entity.
	Body *string `json:"body,omitempty"`
	// Caption: Display caption, usually the destination domain.
	Caption *string `json:"caption,omitempty"`
	// Categories: Ad Library categories the ad is filed under.
	Categories []string `json:"categories,omitempty"`
	// Creatives: One entry per creative variant of a carousel or dynamic ad, in the order Meta returns them. Single-creative ads return an empty array and carry their media in images/videos. Meta CDN media URLs are signed and expire, so fetch what you need at read time.
	Creatives []FacebookAdDetailsFullCreative `json:"creatives,omitempty"`
	// CtaText: Call-to-action label (e.g. "Shop now").
	CtaText *string `json:"ctaText,omitempty"`
	// CtaType: Call-to-action type (e.g. "SHOP_NOW").
	CtaType *string `json:"ctaType,omitempty"`
	// DisplayFormat: Ad creative format (e.g. "DPA", "VIDEO", "IMAGE"). Populated whenever the provider has data for the entity.
	DisplayFormat *string `json:"displayFormat,omitempty"`
	// EndedUtc: Run end, or last-seen date while the ad is still running. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// Images: Standalone creative images for a single-image ad. Meta CDN media URLs are signed and expire.
	Images []FacebookAdDetailsFullImage `json:"images,omitempty"`
	// IsReshared: Whether the ad creative is a reshare of another post.
	IsReshared *bool `json:"isReshared,omitempty"`
	// LinkDescription: Secondary link description line.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Creative destination URL.
	LinkURL *string `json:"linkUrl,omitempty"`
	// PageCategories: Categories Facebook lists the advertising page under.
	PageCategories []string `json:"pageCategories,omitempty"`
	// PageDeleted: Whether the advertising page has been deleted.
	PageDeleted *bool `json:"pageDeleted,omitempty"`
	// PageID: Advertiser page ID (stable identity). Populated whenever the provider has data for the entity.
	PageID string `json:"pageId"`
	// PageImage: Advertiser page profile picture URL. Meta CDN URLs are signed and expire.
	PageImage *string `json:"pageImage,omitempty"`
	// PageLikes: Like count of the advertising page.
	PageLikes *int64 `json:"pageLikes,omitempty"`
	// PageName: Advertiser page name. Populated whenever the provider has data for the entity.
	PageName *string `json:"pageName,omitempty"`
	// PageURL: Advertiser page URL.
	PageURL *string `json:"pageUrl,omitempty"`
	// Platforms: Publisher platforms the ad runs on.
	Platforms []string `json:"platforms,omitempty"`
	// SourceURL: Inspectable Meta Ad Library URL for this ad. Populated whenever the provider has data for the entity.
	SourceURL string `json:"sourceUrl"`
	// StartedUtc: Run start. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
	// Title: Creative headline. Dynamic-product ads return a template such as "{{product.name}}".
	Title *string `json:"title,omitempty"`
	// Videos: Standalone creative videos for a single-video ad. Meta CDN media URLs are signed and expire.
	Videos []FacebookAdDetailsFullVideo `json:"videos,omitempty"`
}

// FacebookAdDetailsFullCreative is a generated object type.
type FacebookAdDetailsFullCreative struct {
	// Body: Variant body text.
	Body *string `json:"body,omitempty"`
	// Caption: Variant display caption.
	Caption *string `json:"caption,omitempty"`
	// CtaText: Variant call-to-action label.
	CtaText *string `json:"ctaText,omitempty"`
	// CtaType: Variant call-to-action type.
	CtaType *string `json:"ctaType,omitempty"`
	// Image: Original creative image URL.
	Image *string `json:"image,omitempty"`
	// ImageResized: Resized creative image URL.
	ImageResized *string `json:"imageResized,omitempty"`
	// LinkDescription: Variant secondary description.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Variant destination URL.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Title: Variant headline.
	Title *string `json:"title,omitempty"`
	// VideoPreviewImage: Poster frame for the creative video.
	VideoPreviewImage *string `json:"videoPreviewImage,omitempty"`
	// VideoURL: Creative video URL (HD when supplied, otherwise SD).
	VideoURL *string `json:"videoUrl,omitempty"`
}

// FacebookAdDetailsFullImage is a generated object type.
type FacebookAdDetailsFullImage struct {
	// Image: Original creative image URL.
	Image *string `json:"image,omitempty"`
	// ImageResized: Resized creative image URL.
	ImageResized *string `json:"imageResized,omitempty"`
}

// FacebookAdDetailsFullVideo is a generated object type.
type FacebookAdDetailsFullVideo struct {
	// VideoPreviewImage: Poster frame for the creative video.
	VideoPreviewImage *string `json:"videoPreviewImage,omitempty"`
	// VideoURL: Creative video URL (HD when supplied, otherwise SD).
	VideoURL *string `json:"videoUrl,omitempty"`
}

// FacebookAdTranscriptInput is the request body for Facebook Ad Transcript (facebook.ad_transcript).
type FacebookAdTranscriptInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Meta Ad Library ad ID (e.g. "3152243841584775"). Provide either id or url.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Meta Ad Library ad URL (e.g. "https://www.facebook.com/ads/library?id=3152243841584775"). Provide either id or url.
	URL *string `json:"url,omitempty"`
}

// FacebookAdTranscriptData is the data payload for Facebook Ad Transcript (facebook.ad_transcript).
type FacebookAdTranscriptData struct {
	// AdID: Populated whenever the provider has data for the entity.
	AdID string `json:"adId"`
	// Transcript: Transcribed ad audio text.
	Transcript          string `json:"transcript"`
	TranscriptAvailable bool   `json:"transcriptAvailable"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookAdsSearchInput is the request body for Facebook Ad Search (facebook.ads_search).
type FacebookAdsSearchInput struct {
	// AdType: Restrict to all ads (default) or only political and issue ads.
	AdType *string `json:"adType,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter country code to scope results. Omit for all countries.
	Country *string `json:"country,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// EndDate: Filter to ads with impressions on or before this date, in YYYY-MM-DD format.
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MediaType: Creative media type filter.
	MediaType *string `json:"mediaType,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search the Meta Ad Library for (e.g. "protein powder").
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `totalResults`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an ad that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SearchType: Match mode for the query: loose keyword match (keyword_unordered, the default) or exact phrase (keyword_exact_phrase).
	SearchType *string `json:"searchType,omitempty"`
	// SortBy: Sort order: impressions (highest first, the default) or recent (most recent).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Filter to ads with impressions on or after this date, in YYYY-MM-DD format.
	StartDate *string `json:"startDate,omitempty"`
	// Status: Ad status filter.
	Status *string `json:"status,omitempty"`
}

// FacebookAdsSearchData is the data payload for Facebook Ad Search (facebook.ads_search).
type FacebookAdsSearchData struct {
	Ads []FacebookAdsSearchAd `json:"ads"`
	// NextCursor: Opaque cursor for the next page of ads, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// TotalResults: Total number of ads matching the search. Null when the source cannot report an exact count.
	TotalResults *int64 `json:"totalResults"`
}

// FacebookAdsSearchAd is a generated object type.
type FacebookAdsSearchAd struct {
	Active bool `json:"active"`
	// AdCount: Number of ads in this campaign (collation count). Null when the source does not report it.
	AdCount *int64 `json:"adCount"`
	// Caption: Caption line of the ad creative, usually the advertiser's display domain.
	Caption *string `json:"caption,omitempty"`
	// Categories: Ad Library categories the ad is filed under.
	Categories []string `json:"categories,omitempty"`
	// Creatives: One entry per card of a carousel, dynamic-product, or dynamic-creative ad, in the order Meta returns them, each with its own text and destination. Single-creative ads return an empty array. The same card images and videos also appear in media. Meta CDN media URLs are signed and expire.
	Creatives []FacebookAdsSearchAdCreative `json:"creatives,omitempty"`
	// CtaText: Populated whenever the provider has data for the entity.
	CtaText string `json:"ctaText"`
	// CtaType: Populated whenever the provider has data for the entity.
	CtaType string `json:"ctaType"`
	// DisplayFormat: Populated whenever the provider has data for the entity.
	DisplayFormat string `json:"displayFormat"`
	// EndDate: Epoch seconds.
	EndDate int64 `json:"endDate"`
	// ID: Ad Library archive ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsReshared: Whether the ad creative is a reshare of another post.
	IsReshared *bool `json:"isReshared,omitempty"`
	// LinkDescription: Description text shown under the ad's link.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Populated whenever the provider has data for the entity.
	LinkURL string `json:"linkUrl"`
	// Media: Creative attached to the ad: one element per image, video, or carousel card, in the order the ad presents them. Empty when the ad has none.
	Media []FacebookAdsSearchAdMedia `json:"media,omitempty"`
	// PageCategories: Categories Facebook lists the advertising page under.
	PageCategories []string `json:"pageCategories,omitempty"`
	// PageDeleted: Whether the advertising page has been deleted.
	PageDeleted *bool `json:"pageDeleted,omitempty"`
	// PageID: Populated whenever the provider has data for the entity.
	PageID string `json:"pageId"`
	// PageLikes: Like count of the advertising page.
	PageLikes *int64 `json:"pageLikes,omitempty"`
	// PageName: Populated whenever the provider has data for the entity.
	PageName string `json:"pageName"`
	// PageProfilePicture: Profile picture of the advertising page. This is the advertiser's identity image, not ad creative.
	PageProfilePicture *string `json:"pageProfilePicture,omitempty"`
	// PageURL: Canonical Facebook URL of the advertising page.
	PageURL *string `json:"pageUrl,omitempty"`
	// Platforms: Populated whenever the provider has data for the entity.
	Platforms []string `json:"platforms"`
	// SourceURL: Inspectable Meta Ad Library URL for this ad. Populated whenever the provider has data for the entity.
	SourceURL string `json:"sourceUrl"`
	// StartDate: Epoch seconds. Populated whenever the provider has data for the entity.
	StartDate int64 `json:"startDate"`
	// Text: Ad body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// FacebookAdsSearchAdCreative is a generated object type.
type FacebookAdsSearchAdCreative struct {
	// Body: Card body text.
	Body *string `json:"body,omitempty"`
	// Caption: Card display caption, usually the destination domain.
	Caption *string `json:"caption,omitempty"`
	// CtaText: Card call-to-action label (e.g. "Shop Now").
	CtaText *string `json:"ctaText,omitempty"`
	// CtaType: Card call-to-action type (e.g. "SHOP_NOW").
	CtaType *string `json:"ctaType,omitempty"`
	// Image: Card image URL. For a video card this is the poster frame.
	Image *string `json:"image,omitempty"`
	// LinkDescription: Card secondary description line.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Card destination URL.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Title: Card headline.
	Title *string `json:"title,omitempty"`
	// VideoURL: Card video file URL (HD when supplied, otherwise SD). Present only on video cards.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// FacebookAdsSearchAdMedia is a generated object type.
type FacebookAdsSearchAdMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// FacebookCommentRepliesInput is the request body for Facebook Comment Replies (facebook.comment_replies).
type FacebookCommentRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// ExpansionToken: The expansion_token of the comment, from the post comments endpoint.
	ExpansionToken string `json:"expansionToken"`
	// FeedbackID: The feedback_id of the comment (not the comment id).
	FeedbackID string `json:"feedbackId"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookCommentRepliesData is the data payload for Facebook Comment Replies (facebook.comment_replies).
type FacebookCommentRepliesData struct {
	// HasNextPage: True when more replies are available beyond this page.
	HasNextPage bool `json:"hasNextPage"`
	// NextCursor: Opaque cursor for the next page of replies, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Replies: Replies to the comment. Populated whenever the provider has data for the entity.
	Replies []FacebookCommentRepliesReplie `json:"replies"`
}

// FacebookCommentRepliesReplie is a generated object type.
type FacebookCommentRepliesReplie struct {
	// AuthorID: Identifier of the reply author. Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorName: Display name of the reply author. Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorProfilePicture: URL of the author's profile picture.
	AuthorProfilePicture string `json:"authorProfilePicture"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ExpansionToken: Token used to expand nested replies, when present.
	ExpansionToken *string `json:"expansionToken,omitempty"`
	// FeedbackID: Facebook feedback identifier for the reply. Populated whenever the provider has data for the entity.
	FeedbackID string `json:"feedbackId"`
	// ID: Reply identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ReactionCount: Number of reactions on the reply.
	ReactionCount int64 `json:"reactionCount"`
	// ReplyCount: Number of replies nested under this reply.
	ReplyCount int64 `json:"replyCount"`
	// Text: Reply text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// FacebookCompanyAdsInput is the request body for Facebook Company Ads (facebook.company_ads).
type FacebookCompanyAdsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyName: Company name to search (e.g. "nike"). Exact-match and case-sensitive against the Meta Ad Library index; an advertiser with no indexed page returns found:false.
	CompanyName *string `json:"companyName,omitempty"`
	// Country: Two-letter country code to scope results. Defaults to all countries.
	Country *string `json:"country,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// EndDate: Filter to ads with impressions on or before this date, in YYYY-MM-DD format.
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code to filter ads (e.g. "EN", "ES", "FR").
	Language *string `json:"language,omitempty"`
	// MediaType: Creative media type filter.
	MediaType *string `json:"mediaType,omitempty"`
	// PageID: Company's Ad Library page ID. Provide either pageId or companyName.
	PageID *string `json:"pageId,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `extraLinks`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be empty on an ad that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order: impressions (highest first, the default) or recent (most recent).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Filter to ads with impressions on or after this date, in YYYY-MM-DD format.
	StartDate *string `json:"startDate,omitempty"`
	// Status: Ad status filter. Defaults to ACTIVE.
	Status *string `json:"status,omitempty"`
}

// FacebookCompanyAdsData is the data payload for Facebook Company Ads (facebook.company_ads).
type FacebookCompanyAdsData struct {
	Ads []FacebookCompanyAdsAd `json:"ads"`
	// NextCursor: Opaque cursor for the next page of ads, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// TotalResults: Total number of ads Facebook reports for the page.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// FacebookCompanyAdsAd is a generated object type.
type FacebookCompanyAdsAd struct {
	Active bool `json:"active"`
	// AdCount: Number of ads in this campaign (collation count). Null when the source does not report it.
	AdCount *int64 `json:"adCount"`
	// Caption: Caption line of the ad creative, usually the advertiser's display domain.
	Caption *string `json:"caption,omitempty"`
	// Categories: Ad Library categories the ad is filed under.
	Categories []string `json:"categories,omitempty"`
	// Creatives: One entry per card of a carousel, dynamic-product, or dynamic-creative ad, in the order Meta returns them, each with its own text and destination. Single-creative ads return an empty array. The same card images and videos also appear in media. Meta CDN media URLs are signed and expire.
	Creatives []FacebookCompanyAdsAdCreative `json:"creatives,omitempty"`
	// CtaText: Call-to-action button label on the ad.
	CtaText *string `json:"ctaText,omitempty"`
	// CtaType: Call-to-action button type on the ad, e.g. "SHOP_NOW".
	CtaType *string `json:"ctaType,omitempty"`
	// Currency: Currency code of the ad's reported spend, such as USD or EUR. Null when the source does not report one, which is the case for most ads.
	Currency *string `json:"currency,omitempty"`
	// DisplayFormat: Populated whenever the provider has data for the entity.
	DisplayFormat string `json:"displayFormat"`
	// EndDate: Epoch seconds.
	EndDate int64 `json:"endDate"`
	// ExtraLinks: Further destination links the ad carries beyond linkUrl, for example one per variant. Empty when it has none; absent when the source that served this request does not report them.
	ExtraLinks []string `json:"extraLinks,omitempty"`
	// ExtraVideos: Further video variants of the ad beyond those in media. Empty when it has none; absent when the source that served this request does not report them.
	ExtraVideos []FacebookCompanyAdsAdExtraVideo `json:"extraVideos,omitempty"`
	// ID: Ad Library archive ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsReshared: Whether the ad creative is a reshare of another post.
	IsReshared *bool `json:"isReshared,omitempty"`
	// LinkDescription: Description text shown under the ad's link.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Destination URL the ad links to.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Media: Creative attached to the ad: one element per image, video, or carousel card, in the order the ad presents them. Empty when the ad has none.
	Media []FacebookCompanyAdsAdMedia `json:"media,omitempty"`
	// PageCategories: Categories Facebook lists the advertising page under.
	PageCategories []string `json:"pageCategories,omitempty"`
	// PageDeleted: Whether the advertising page has been deleted.
	PageDeleted *bool `json:"pageDeleted,omitempty"`
	// PageID: Populated whenever the provider has data for the entity.
	PageID string `json:"pageId"`
	// PageLikes: Like count of the advertising page.
	PageLikes *int64 `json:"pageLikes,omitempty"`
	// PageName: Populated whenever the provider has data for the entity.
	PageName string `json:"pageName"`
	// PageProfilePicture: Profile picture of the advertising page. This is the advertiser's identity image, not ad creative.
	PageProfilePicture *string `json:"pageProfilePicture,omitempty"`
	// PageURL: Canonical Facebook URL of the advertising page.
	PageURL *string `json:"pageUrl,omitempty"`
	// Platforms: Populated whenever the provider has data for the entity.
	Platforms []string `json:"platforms"`
	// StartDate: Epoch seconds. Populated whenever the provider has data for the entity.
	StartDate int64 `json:"startDate"`
	// Text: Ad body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Headline of the ad creative.
	Title *string `json:"title,omitempty"`
}

// FacebookCompanyAdsAdCreative is a generated object type.
type FacebookCompanyAdsAdCreative struct {
	// Body: Card body text.
	Body *string `json:"body,omitempty"`
	// Caption: Card display caption, usually the destination domain.
	Caption *string `json:"caption,omitempty"`
	// CtaText: Card call-to-action label (e.g. "Shop Now").
	CtaText *string `json:"ctaText,omitempty"`
	// CtaType: Card call-to-action type (e.g. "SHOP_NOW").
	CtaType *string `json:"ctaType,omitempty"`
	// Image: Card image URL. For a video card this is the poster frame.
	Image *string `json:"image,omitempty"`
	// LinkDescription: Card secondary description line.
	LinkDescription *string `json:"linkDescription,omitempty"`
	// LinkURL: Card destination URL.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Title: Card headline.
	Title *string `json:"title,omitempty"`
	// VideoURL: Card video file URL (HD when supplied, otherwise SD). Present only on video cards.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// FacebookCompanyAdsAdExtraVideo is a generated object type.
type FacebookCompanyAdsAdExtraVideo struct {
	// VideoURL: Playable video file URL, at the highest quality the source gives.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// FacebookCompanyAdsAdMedia is a generated object type.
type FacebookCompanyAdsAdMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// FacebookEventDetailsInput is the request body for Facebook Event Details (facebook.event_details).
type FacebookEventDetailsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: The event's numeric identifier.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The event's Facebook URL.
	URL *string `json:"url,omitempty"`
}

// FacebookEventDetailsData is the data payload for Facebook Event Details (facebook.event_details).
type FacebookEventDetailsData struct {
	// Address: Street address of the event venue.
	Address *string `json:"address,omitempty"`
	// AttendanceCount: Number of people Facebook reports as attending.
	AttendanceCount *int64 `json:"attendanceCount,omitempty"`
	// CanViewMembers: Whether the event's member list is publicly viewable.
	CanViewMembers *bool `json:"canViewMembers,omitempty"`
	// City: Populated whenever the provider has data for the entity.
	City string `json:"city"`
	// CityID: Numeric Facebook id of the event's city page, as a string.
	CityID *string `json:"cityId,omitempty"`
	// CoverPhotoURL: Populated whenever the provider has data for the entity.
	CoverPhotoURL string `json:"coverPhotoUrl"`
	// CreatorID: Numeric Facebook id of the event's creator, as a string.
	CreatorID *string `json:"creatorId,omitempty"`
	// CreatorName: Display name of the event's creator.
	CreatorName *string `json:"creatorName,omitempty"`
	// DayTimeSentence: Populated whenever the provider has data for the entity.
	DayTimeSentence string `json:"dayTimeSentence"`
	// Description: Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// Duration: Human-readable event duration, e.g. "2 days".
	Duration *string `json:"duration,omitempty"`
	EndTime  string  `json:"endTime"`
	// EventKind: Event kind Facebook reports, e.g. "PUBLIC_TYPE".
	EventKind  *string `json:"eventKind,omitempty"`
	GoingCount int64   `json:"goingCount"`
	// HostContextText: Host line Facebook shows for the event, e.g. "Event by Kansas Comic Con".
	HostContextText *string `json:"hostContextText,omitempty"`
	// HostNames: Names of the event's hosts.
	HostNames []string `json:"hostNames,omitempty"`
	// Hosts: Pages or profiles hosting the event.
	Hosts []FacebookEventDetailsHost `json:"hosts,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID              string `json:"id"`
	InterestedCount int64  `json:"interestedCount"`
	IsCanceled      bool   `json:"isCanceled"`
	IsOnline        bool   `json:"isOnline"`
	// IsPast: Whether the event has already finished.
	IsPast *bool `json:"isPast,omitempty"`
	// Latitude: Latitude of the event venue.
	Latitude *float64 `json:"latitude,omitempty"`
	// LocationName: Populated whenever the provider has data for the entity.
	LocationName string `json:"locationName"`
	// Longitude: Longitude of the event venue.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PlaceID: Numeric Facebook id of the event's place, as a string.
	PlaceID *string `json:"placeId,omitempty"`
	// Privacy: Privacy setting of the event, e.g. "public".
	Privacy *string `json:"privacy,omitempty"`
	// RsvpStyle: RSVP style of the event, e.g. "PUBLIC_RSVP_STYLE".
	RsvpStyle *string `json:"rsvpStyle,omitempty"`
	StartTime string  `json:"startTime"`
	// StartTimeFormatted: Human-readable start time Facebook shows, e.g. "Sat, Oct 31 - Nov 1".
	StartTimeFormatted *string `json:"startTimeFormatted,omitempty"`
	// StartTimestamp: UTC epoch timestamp in seconds (Unix time) the event starts. Multiply by 1000 for a JS Date in milliseconds.
	StartTimestamp *int64 `json:"startTimestamp,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookEventDetailsHost is a generated object type.
type FacebookEventDetailsHost struct {
	// ID: Numeric Facebook id of the host, as a string.
	ID *string `json:"id,omitempty"`
	// Image: Profile picture URL of the host.
	Image *string `json:"image,omitempty"`
	// Name: Display name of the host.
	Name *string `json:"name,omitempty"`
	// Type: Kind of Facebook entity the host is, e.g. "User" or "Page".
	Type *string `json:"type,omitempty"`
	// URL: Canonical Facebook URL of the host.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the host carries a Facebook verification badge.
	Verified *bool `json:"verified,omitempty"`
}

// FacebookEventsInput is the request body for Facebook Events (facebook.events).
type FacebookEventsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Time: Timeframe filter for the returned events. Defaults to all time.
	Time *string `json:"time,omitempty"`
	// URL: URL of a city's or place's Facebook Events page (e.g. https://www.facebook.com/events/explore/saint-petersburg-florida/111326725552547).
	URL string `json:"url"`
}

// FacebookEventsData is the data payload for Facebook Events (facebook.events).
type FacebookEventsData struct {
	Events []FacebookEventsEvent `json:"events"`
	// NextCursor: Opaque cursor for the next page of events, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// FacebookEventsEvent is a generated object type.
type FacebookEventsEvent struct {
	// CoverImage: Cover photo image URL of the event.
	CoverImage *string `json:"coverImage,omitempty"`
	// DayTimeSentence: Populated whenever the provider has data for the entity.
	DayTimeSentence string `json:"dayTimeSentence"`
	// EventKind: Event kind Facebook reports, e.g. "PUBLIC_TYPE".
	EventKind  *string `json:"eventKind,omitempty"`
	GoingCount int64   `json:"goingCount"`
	// ID: Populated whenever the provider has data for the entity.
	ID              string `json:"id"`
	InterestedCount int64  `json:"interestedCount"`
	// IsHappeningNow: Whether the event is happening right now.
	IsHappeningNow *bool `json:"isHappeningNow,omitempty"`
	IsOnline       bool  `json:"isOnline"`
	// IsPast: Whether the event has already finished.
	IsPast *bool `json:"isPast,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PlaceID: Numeric Facebook id of the event's place, as a string.
	PlaceID *string `json:"placeId,omitempty"`
	// PlaceName: Populated whenever the provider has data for the entity.
	PlaceName string `json:"placeName"`
	// StartTimestamp: Populated whenever the provider has data for the entity.
	StartTimestamp int64 `json:"startTimestamp"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookEventsSearchInput is the request body for Facebook Events Search (facebook.events_search).
type FacebookEventsSearchInput struct {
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
	// Query: The query to search events for.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookEventsSearchData is the data payload for Facebook Events Search (facebook.events_search).
type FacebookEventsSearchData struct {
	Events []FacebookEventsSearchEvent `json:"events"`
	// NextCursor: Opaque cursor for the next page of events, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// FacebookEventsSearchEvent is a generated object type.
type FacebookEventsSearchEvent struct {
	// CoverImage: Populated whenever the provider has data for the entity.
	CoverImage string `json:"coverImage"`
	// DayTimeSentence: Populated whenever the provider has data for the entity.
	DayTimeSentence string `json:"dayTimeSentence"`
	// EventKind: Event kind Facebook reports, e.g. "PUBLIC_TYPE".
	EventKind  *string `json:"eventKind,omitempty"`
	GoingCount int64   `json:"goingCount"`
	// ID: Populated whenever the provider has data for the entity.
	ID              string `json:"id"`
	InterestedCount int64  `json:"interestedCount"`
	IsOnline        bool   `json:"isOnline"`
	IsPast          bool   `json:"isPast"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PlaceID: Numeric Facebook id of the event's place, as a string.
	PlaceID *string `json:"placeId,omitempty"`
	// PlaceName: Populated whenever the provider has data for the entity.
	PlaceName      string `json:"placeName"`
	PriceRangeText string `json:"priceRangeText"`
	// StartTimestamp: Populated whenever the provider has data for the entity.
	StartTimestamp int64 `json:"startTimestamp"`
	// Type: Entity type of the record, e.g. "Event".
	Type *string `json:"type,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookFollowersInput is the request body for Facebook Followers (facebook.followers).
type FacebookFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// FollowType: Which relation to fetch: 'follower' or 'following' (e.g. follower).
	FollowType *string `json:"followType,omitempty"`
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
	// URL: Facebook page or profile URL to list follows for (e.g. https://www.facebook.com/nasa).
	URL string `json:"url"`
}

// FacebookFollowersData is the data payload for Facebook Followers (facebook.followers).
type FacebookFollowersData struct {
	// Items: Follower or following records for the target page/profile. Populated whenever the provider has data for the entity.
	Items []FacebookFollowersItem `json:"items"`
}

// FacebookFollowersItem is a generated object type.
type FacebookFollowersItem struct {
	// ID: The account's numeric Facebook ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the account's profile picture, a signed CDN URL whose query must be kept. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Name: The account's public display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Type: Kind of Facebook entity the record is, e.g. "User" or "Page".
	Type *string `json:"type,omitempty"`
	// URL: Canonical URL of the account's Facebook profile, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookGroupPostsInput is the request body for Facebook Group Posts (facebook.group_posts).
type FacebookGroupPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `sharedPostText`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Ordering for the returned posts (e.g. TOP_POSTS).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The URL of a public Facebook group to fetch posts from (e.g. https://www.facebook.com/groups/instantpotcommunity/). Any other Facebook link inside a group, such as a link to one post, a permalink, a member or the group's media, is read as that group's address.
	URL string `json:"url"`
}

// FacebookGroupPostsData is the data payload for Facebook Group Posts (facebook.group_posts).
type FacebookGroupPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []FacebookGroupPostsPost `json:"posts"`
}

// FacebookGroupPostsPost is a generated object type.
type FacebookGroupPostsPost struct {
	// AuthorID: Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorName: Populated whenever the provider has data for the entity.
	AuthorName   string `json:"authorName"`
	CommentCount int64  `json:"commentCount"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the post's first image. Absent when the post has no image.
	Image *string `json:"image,omitempty"`
	// PublishTime: When the post was published, as a UTC epoch timestamp in seconds. On a post that shares another post, a source that cannot tell a share apart returns the shared post's time here; name `sharedPostText` in `requireFields` to be served by a source that returns the sharing post's own time. Populated whenever the provider has data for the entity.
	PublishTime   int64 `json:"publishTime"`
	ReactionCount int64 `json:"reactionCount"`
	// Reactions: Reaction counts on the post, broken down by reaction type.
	Reactions FacebookGroupPostsPostReactions `json:"reactions"`
	// SharedPostText: Text of the post this post shares. Null when the post shares nothing, when the shared post has no readable text, or when the serving source does not report it. To be served by a source that reports it, name `sharedPostText` in `requireFields` from the first page.
	SharedPostText *string `json:"sharedPostText,omitempty"`
	// Text: Text of the post. On a post that shares another post, some sources return the shared post's text here instead of the words its author added; name `sharedPostText` in `requireFields` to be served by a source that returns the author's own words here and the shared post's text in `sharedPostText`. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookGroupPostsPostReactions is a generated object type.
//
// Reaction counts on the post, broken down by reaction type.
type FacebookGroupPostsPostReactions struct {
	// Angry: Angry reactions.
	Angry *int64 `json:"angry,omitempty"`
	// Care: Care reactions.
	Care *int64 `json:"care,omitempty"`
	// Haha: Haha reactions.
	Haha *int64 `json:"haha,omitempty"`
	// Like: Like reactions.
	Like *int64 `json:"like,omitempty"`
	// Love: Love reactions.
	Love *int64 `json:"love,omitempty"`
	// Sad: Sad reactions.
	Sad *int64 `json:"sad,omitempty"`
	// Wow: Wow reactions.
	Wow *int64 `json:"wow,omitempty"`
}

// FacebookMarketplaceInput is the request body for Facebook Marketplace (facebook.marketplace).
type FacebookMarketplaceInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Availability: Filter by availability: available (default), sold, or all (e.g. sold).
	Availability *string `json:"availability,omitempty"`
	// Condition: Only return listings in this condition (e.g. used_good).
	Condition *string `json:"condition,omitempty"`
	// Cursor: Pagination cursor from a previous response to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// DateListed: Only return listings posted within this window (e.g. last_7_days).
	DateListed *string `json:"dateListed,omitempty"`
	// DeliveryMethod: Only return listings offering this delivery method (e.g. shipping).
	DeliveryMethod *string `json:"deliveryMethod,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Lat: Latitude of the search location (e.g. '30.2677').
	Lat string `json:"lat"`
	// Lng: Longitude of the search location (e.g. '-97.7475').
	Lng string `json:"lng"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PriceMax: Maximum listing price in whole currency units, e.g. 500 for $500. Facebook may mix in a few suggested listings outside the range.
	PriceMax *int64 `json:"priceMax,omitempty"`
	// PriceMin: Minimum listing price in whole currency units, e.g. 100 for $100. Facebook may mix in a few suggested listings outside the range.
	PriceMin *int64 `json:"priceMin,omitempty"`
	// Query: Search keyword for Marketplace listings (e.g. 'bike').
	Query string `json:"query"`
	// Sort: Sort order for the returned listings (e.g. price_ascend).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookMarketplaceData is the data payload for Facebook Marketplace (facebook.marketplace).
type FacebookMarketplaceData struct {
	HasNextPage bool                         `json:"hasNextPage"`
	Listings    []FacebookMarketplaceListing `json:"listings"`
	// NextCursor: Opaque cursor for the next page of listings, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// FacebookMarketplaceListing is a generated object type.
type FacebookMarketplaceListing struct {
	// CategoryID: Numeric Facebook Marketplace category id, as a string.
	CategoryID *string `json:"categoryId,omitempty"`
	// City: City the listing is located in.
	City *string `json:"city,omitempty"`
	// CityPageID: Numeric Facebook id of the city page, as a string.
	CityPageID *string `json:"cityPageId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the listing was created. Multiply by 1000 for a JS Date in milliseconds. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DeliveryTypes: Delivery options the seller offers, e.g. "IN_PERSON" or "SHIPPING".
	DeliveryTypes []string `json:"deliveryTypes,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsHidden: Whether the listing is hidden.
	IsHidden *bool `json:"isHidden,omitempty"`
	// IsLive: Whether the listing is currently live.
	IsLive *bool `json:"isLive,omitempty"`
	// IsPending: Whether the listing is marked pending.
	IsPending *bool `json:"isPending,omitempty"`
	IsSold    bool  `json:"isSold"`
	// ListingDateText: Human-readable listing age Facebook shows, e.g. "Listed 2 weeks ago".
	ListingDateText *string `json:"listingDateText,omitempty"`
	// LocationName: Populated whenever the provider has data for the entity.
	LocationName string `json:"locationName"`
	// PhotoID: Numeric Facebook id of the listing's primary photo, as a string.
	PhotoID *string `json:"photoId,omitempty"`
	// PhotoURL: Populated whenever the provider has data for the entity.
	PhotoURL string `json:"photoUrl"`
	// PriceAmount: Populated whenever the provider has data for the entity.
	PriceAmount float64 `json:"priceAmount"`
	// PriceFormatted: Populated whenever the provider has data for the entity.
	PriceFormatted string `json:"priceFormatted"`
	// State: State or region the listing is located in.
	State *string `json:"state,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookMarketplaceItemInput is the request body for Facebook Marketplace Item (facebook.marketplace_item).
type FacebookMarketplaceItemInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Facebook Marketplace item ID.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Facebook Marketplace item URL.
	URL *string `json:"url,omitempty"`
}

// FacebookMarketplaceItemData is the data payload for Facebook Marketplace Item (facebook.marketplace_item).
type FacebookMarketplaceItemData struct {
	// Attributes: Item specifics Facebook publishes for the listing.
	Attributes []FacebookMarketplaceItemAttribute `json:"attributes,omitempty"`
	// CategoryID: Populated whenever the provider has data for the entity.
	CategoryID string `json:"categoryId"`
	// CreationTime: Populated whenever the provider has data for the entity.
	CreationTime string `json:"creationTime"`
	// Currency: Populated whenever the provider has data for the entity.
	Currency string `json:"currency"`
	// DeliveryTypes: Delivery options the seller offers, e.g. "IN_PERSON" or "SHIPPING".
	DeliveryTypes []string `json:"deliveryTypes,omitempty"`
	// Description: Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsBuyNowEnabled: Whether buy-now checkout is enabled on the listing.
	IsBuyNowEnabled *bool `json:"isBuyNowEnabled,omitempty"`
	// IsHidden: Whether the listing is hidden.
	IsHidden *bool `json:"isHidden,omitempty"`
	IsLive   bool  `json:"isLive"`
	// IsPending: Whether the listing is marked pending.
	IsPending *bool `json:"isPending,omitempty"`
	// IsShippingOffered: Whether the seller offers shipping.
	IsShippingOffered *bool `json:"isShippingOffered,omitempty"`
	IsSold            bool  `json:"isSold"`
	// Latitude: Latitude of the listing's location.
	Latitude *float64 `json:"latitude,omitempty"`
	// ListingDateText: Human-readable listing age Facebook shows, e.g. "Listed 4 months ago".
	ListingDateText *string `json:"listingDateText,omitempty"`
	// LocationText: Populated whenever the provider has data for the entity.
	LocationText string `json:"locationText"`
	// Longitude: Longitude of the listing's location.
	Longitude *float64 `json:"longitude,omitempty"`
	// MessagingEnabled: Whether buyers can message the seller about the listing.
	MessagingEnabled *bool `json:"messagingEnabled,omitempty"`
	// Photos: Photos attached to the listing.
	Photos []FacebookMarketplaceItemPhoto `json:"photos,omitempty"`
	// PriceAmount: Populated whenever the provider has data for the entity.
	PriceAmount float64 `json:"priceAmount"`
	// PriceFormatted: Populated whenever the provider has data for the entity.
	PriceFormatted string `json:"priceFormatted"`
	// Seller: The person or business selling the item. Empty when Facebook does not show the seller on the listing.
	Seller FacebookMarketplaceItemDataSeller `json:"seller"`
	// ShareURL: Canonical shareable Marketplace URL of the listing.
	ShareURL *string `json:"shareUrl,omitempty"`
	// StrikethroughPriceFormatted: Previous price shown struck through, formatted for display.
	StrikethroughPriceFormatted *string `json:"strikethroughPriceFormatted,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookMarketplaceItemAttribute is a generated object type.
type FacebookMarketplaceItemAttribute struct {
	// Label: Display label for the value, e.g. "Used - Good".
	Label *string `json:"label,omitempty"`
	// Name: Attribute name, e.g. "Condition".
	Name *string `json:"name,omitempty"`
	// Value: Raw attribute value, e.g. "used_good".
	Value *string `json:"value,omitempty"`
}

// FacebookMarketplaceItemPhoto is a generated object type.
type FacebookMarketplaceItemPhoto struct {
	// Caption: Accessibility caption Facebook generated for the photo.
	Caption *string `json:"caption,omitempty"`
	// Height: Pixel height of the photo.
	Height *int64 `json:"height,omitempty"`
	// ID: Numeric Facebook id of the photo, as a string.
	ID *string `json:"id,omitempty"`
	// URL: Image URL of the photo.
	URL *string `json:"url,omitempty"`
	// Width: Pixel width of the photo.
	Width *int64 `json:"width,omitempty"`
}

// FacebookMarketplaceItemDataSeller is a generated object type.
//
// The person or business selling the item. Empty when Facebook does not show the seller on the listing.
type FacebookMarketplaceItemDataSeller struct {
	// ID: Facebook id of the seller, as a string.
	ID *string `json:"id,omitempty"`
	// Image: URL of the seller's profile picture.
	Image *string `json:"image,omitempty"`
	// JoinedUtc: UTC epoch timestamp in seconds (Unix time) the seller joined Facebook. Multiply by 1000 for a JS Date in milliseconds.
	JoinedUtc *float64 `json:"joinedUtc,omitempty"`
	// Name: The seller's display name.
	Name *string `json:"name,omitempty"`
	// Rating: The seller's average rating as a seller, out of 5. Absent when the seller has no ratings or keeps them private.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCount: Number of ratings the seller has received as a seller. Absent when the seller has no ratings or keeps them private.
	RatingCount *int64 `json:"ratingCount,omitempty"`
}

// FacebookMarketplaceLocationSearchInput is the request body for Facebook Marketplace Location Search (facebook.marketplace_location_search).
type FacebookMarketplaceLocationSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Location search query (e.g. a city name).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookMarketplaceLocationSearchData is the data payload for Facebook Marketplace Location Search (facebook.marketplace_location_search).
type FacebookMarketplaceLocationSearchData struct {
	Locations []FacebookMarketplaceLocationSearchLocation `json:"locations"`
}

// FacebookMarketplaceLocationSearchLocation is a generated object type.
type FacebookMarketplaceLocationSearchLocation struct {
	// City: Populated whenever the provider has data for the entity.
	City string `json:"city"`
	// Latitude: Populated whenever the provider has data for the entity.
	Latitude float64 `json:"latitude"`
	// Longitude: Populated whenever the provider has data for the entity.
	Longitude float64 `json:"longitude"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PageID: Populated whenever the provider has data for the entity.
	PageID string `json:"pageId"`
	// PostalCode: Populated whenever the provider has data for the entity.
	PostalCode string `json:"postalCode"`
	// Subtitle: Populated whenever the provider has data for the entity.
	Subtitle string `json:"subtitle"`
}

// FacebookPageContactInput is the request body for Facebook Page Contact Info (facebook.page_contact).
type FacebookPageContactInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Locale code for the returned data (e.g. en-US).
	Language *string `json:"language,omitempty"`
	// Page: Facebook Page URL or page ID to look up (e.g. https://www.facebook.com/nasa). A link to a post, video, photo or reels tab on a page is read as that page. A link to Facebook's own business, about, marketplace, fb-answers, videos, photos or reels section, a pages link without the page's id, or profile.php without its id= names no page and is refused as invalid input, with no charge.
	Page string `json:"page"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc` or `adStatus`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a page that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookPageContactData is the data payload for Facebook Page Contact Info (facebook.page_contact).
type FacebookPageContactData struct {
	// Items: Contact record for the requested Facebook Page (one item). Populated whenever the provider has data for the entity.
	Items []FacebookPageContactItem `json:"items"`
}

// FacebookPageContactItem is a generated object type.
type FacebookPageContactItem struct {
	// About: The page's intro text.
	About *string `json:"about,omitempty"`
	// AdLibraryPageID: The page's Facebook Ad Library id, the `pageId` facebook.company_ads takes. It differs from `id`. Absent when Facebook shows none.
	AdLibraryPageID *string `json:"adLibraryPageId,omitempty"`
	// AdStatus: Facebook Ad Library status sentence for the page, or null when the source does not report it.
	AdStatus *string `json:"adStatus,omitempty"`
	// Address: The page's public physical address. Empty when the page lists none.
	Address *string `json:"address,omitempty"`
	// Category: The page's primary category (e.g. "Seafood Restaurant"). Populated whenever the provider has data for the entity.
	Category *string `json:"category,omitempty"`
	// CoverPhotoURL: Cover photo image URL of the page.
	CoverPhotoURL *string `json:"coverPhotoUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the page was created, or null when the source does not report it. Absent when Facebook shows no creation date, as on age-restricted Pages. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Email: The page's public contact email. Empty when the page lists none.
	Email *string `json:"email,omitempty"`
	// Followers: The page's follower count, or null when the source does not report it. Some sources read it from Facebook's rounded label, so "474K followers" comes back as 474000; name it in requireFields for the exact count.
	Followers *int64 `json:"followers,omitempty"`
	// ID: Numeric Facebook id of the page, as a string.
	ID *string `json:"id,omitempty"`
	// Image: URL of the page's profile picture, a signed CDN URL whose query must be kept. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Links: Other social profiles the page links to, such as its Instagram account, as URLs. Empty when the page links none.
	Links []string `json:"links,omitempty"`
	// Phone: The page's public phone number. Empty when the page lists none.
	Phone *string `json:"phone,omitempty"`
	// PriceRange: Price range the page advertises, e.g. "$$".
	PriceRange *string `json:"priceRange,omitempty"`
	// Rating: Recommendation summary Facebook shows for the page, e.g. "94% recommend (14,553 reviews)", or null when the source does not report it.
	Rating *string `json:"rating,omitempty"`
	// Services: Services the page lists, e.g. dine-in or online booking.
	Services *string `json:"services,omitempty"`
	// Title: The page's public name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical URL of the Facebook Page, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The page's public website URL. Empty when the page lists none.
	Website *string `json:"website,omitempty"`
}

// FacebookPageLookupInput is the request body for Facebook Page Lookup (facebook.page_lookup).
type FacebookPageLookupInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of matches to return (1-7, default 7). Facebook's quick search answers a name with at most 7 matches.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Name to look up, as you would type it into Facebook's search box (e.g. NASA or plumber chicago).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookPageLookupData is the data payload for Facebook Page Lookup (facebook.page_lookup).
type FacebookPageLookupData struct {
	// Items: Pages and profiles whose name matches the query, in Facebook's order. Matches can include personal profiles as well as Pages.
	Items []FacebookPageLookupItem `json:"items"`
}

// FacebookPageLookupItem is a generated object type.
type FacebookPageLookupItem struct {
	// ID: Numeric Facebook id of the Page or profile, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Profile picture URL. Facebook signs it in the query string, so it works only as returned and expires. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsVerified: Whether Facebook shows the verified badge on this Page or profile.
	IsVerified *bool `json:"isVerified,omitempty"`
	// Name: Display name of the Page or profile. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// URL: Facebook URL of the Page or profile. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookPageReviewsInput is the request body for Facebook Page Reviews (facebook.page_reviews).
type FacebookPageReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of reviews to return, newest first (1-100, default 100). You are billed per review returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Since: Only return reviews newer than this date, YYYY-MM-DD or a relative window like '3 months' (e.g. 2026-01-01).
	Since *string `json:"since,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Facebook page URL, with or without /reviews (e.g. https://www.facebook.com/portosbakery). A profile.php?id= page link also works.
	URL string `json:"url"`
}

// FacebookPageReviewsData is the data payload for Facebook Page Reviews (facebook.page_reviews).
type FacebookPageReviewsData struct {
	// Reviews: The page's reviews, newest first. Populated whenever the provider has data for the entity.
	Reviews []FacebookPageReviewsReview `json:"reviews"`
}

// FacebookPageReviewsReview is a generated object type.
type FacebookPageReviewsReview struct {
	// Author: Reviewer display name.
	Author *string `json:"author,omitempty"`
	// AuthorID: Reviewer's Facebook id.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Reviewer's Facebook profile URL, when Facebook shows it.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AvatarURL: Reviewer's profile picture URL.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Comments: Comments on the review.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Facebook review (post) id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Photo URLs attached to the review.
	Images []string `json:"images,omitempty"`
	// Likes: Reactions on the review.
	Likes *int64 `json:"likes,omitempty"`
	// Recommended: True when the reviewer recommends the page, false when they do not.
	Recommended *bool `json:"recommended,omitempty"`
	// Tags: Tags the reviewer picked, e.g. Cosy atmosphere.
	Tags []string `json:"tags,omitempty"`
	// Text: Review text; empty when the reviewer left none.
	Text *string `json:"text,omitempty"`
	// URL: Link to the review on Facebook.
	URL *string `json:"url,omitempty"`
}

// FacebookPhotosInput is the request body for Facebook Page Photos (facebook.photos).
type FacebookPhotosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `imageWidth`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a photo that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: URL of the public Facebook page or profile to fetch photos from (e.g. https://www.facebook.com/Spurs).
	URL string `json:"url"`
}

// FacebookPhotosData is the data payload for Facebook Page Photos (facebook.photos).
type FacebookPhotosData struct {
	// NextCursor: Opaque cursor for the next page of photos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// NextPageID: Facebook's own id for the next page of photos. Null when the serving source does not report it; pass nextCursor back as cursor to continue either way.
	NextPageID *string `json:"nextPageId"`
	// Photos: Populated whenever the provider has data for the entity.
	Photos []FacebookPhotosPhoto `json:"photos"`
}

// FacebookPhotosPhoto is a generated object type.
type FacebookPhotosPhoto struct {
	// Caption: Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ImageHeight: Height of imageUrl in pixels. Null when the serving source does not report it.
	ImageHeight *int64 `json:"imageHeight"`
	// ImageURL: Populated whenever the provider has data for the entity.
	ImageURL string `json:"imageUrl"`
	// ImageWidth: Width of imageUrl in pixels. Null when the serving source does not report it.
	ImageWidth *int64 `json:"imageWidth"`
	// PhotoID: Populated whenever the provider has data for the entity.
	PhotoID string `json:"photoId"`
	// Thumbnail: Populated whenever the provider has data for the entity.
	Thumbnail string `json:"thumbnail"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookPostInput is the request body for Facebook Post (facebook.post).
type FacebookPostInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `videoUrl` or `views`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Facebook post URL.
	URL string `json:"url"`
}

// FacebookPostData is the data payload for Facebook Post (facebook.post).
type FacebookPostData struct {
	// AudioID: Facebook id of the audio track on the post. Null when the post has no audio track or the serving source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AuthorHandle: Facebook username of the page or profile that posted, the name in its facebook.com/<username> address. Null when the account has no username or the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric Facebook id of the page or profile that posted.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Profile picture URL of the page or profile that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the page or profile that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Facebook profile or page URL of the account that posted. Null when the serving source does not report it.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorVerified: Whether the posting page or profile carries a Facebook verification badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	Comments       int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Length of the post's video in seconds, 0 when the post carries no video.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FeedbackID: Facebook feedback id of the post; pass it to facebook.post_comments as feedbackId to fetch its comments. Null when this source cannot read it.
	FeedbackID *string `json:"feedbackId,omitempty"`
	// ID: Facebook post id. For a reel or video post this is NOT the id in the /reel/ URL; that one is videoId. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Preview image or video thumbnail URL for the post.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// Reactions: Reaction counts on the post, broken down by reaction type. Null when this source reports only the total.
	Reactions *FacebookPostDataReactions `json:"reactions,omitempty"`
	// SharedPostText: Text of the post this post shares. Null when the post shares nothing, when the shared post has no readable text, or when the serving source does not report it. To be served by a source that reports it, name `sharedPostText` in `requireFields`.
	SharedPostText *string `json:"sharedPostText,omitempty"`
	Shares         int64   `json:"shares"`
	// SoundTitle: Name of the audio track on the post, for example "Nike · Original audio" for the creator's own audio. Null when the post has no audio track or the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// Text: Text of the post. On a post that shares another post, some sources return the shared post's text here instead of the words its author added; name `sharedPostText` in `requireFields` to be served by a source that returns the author's own words here and the shared post's text in `sharedPostText`. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical Facebook URL of the post.
	URL *string `json:"url,omitempty"`
	// VideoID: Facebook video id of the post's reel or video, the id that appears in its /reel/<id> URL. Null when the post carries no video or this lane cannot read it.
	VideoID *string `json:"videoId,omitempty"`
	// VideoURL: Playable video file URL of the post's reel or video. Null when the post carries no video or this source cannot read it.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Number of views on the post's video. Some sources give only a rounded figure such as 3.6M, served as 3600000, so the count can be approximate. Null when the source does not report it.
	Views *int64 `json:"views"`
}

// FacebookPostDataReactions is a generated object type.
//
// Reaction counts on the post, broken down by reaction type. Null when this source reports only the total.
type FacebookPostDataReactions struct {
	// Angry: Angry reactions.
	Angry *int64 `json:"angry,omitempty"`
	// Care: Care reactions.
	Care *int64 `json:"care,omitempty"`
	// Haha: Haha reactions.
	Haha *int64 `json:"haha,omitempty"`
	// Like: Like reactions.
	Like *int64 `json:"like,omitempty"`
	// Love: Love reactions.
	Love *int64 `json:"love,omitempty"`
	// Sad: Sad reactions.
	Sad *int64 `json:"sad,omitempty"`
	// Wow: Wow reactions.
	Wow *int64 `json:"wow,omitempty"`
}

// FacebookPostCommentsInput is the request body for Facebook Post Comments (facebook.post_comments).
type FacebookPostCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// FeedbackID: Facebook feedback id for the post (alternative to url).
	FeedbackID *string `json:"feedbackId,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `feedbackId` or `hasNextPage`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a comment that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Facebook post URL.
	URL *string `json:"url,omitempty"`
}

// FacebookPostCommentsData is the data payload for Facebook Post Comments (facebook.post_comments).
type FacebookPostCommentsData struct {
	// Comments: Comments on the post. Populated whenever the provider has data for the entity.
	Comments []FacebookPostCommentsComment `json:"comments"`
	// HasNextPage: Whether more comments are available after this page.
	HasNextPage *bool `json:"hasNextPage,omitempty"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// FacebookPostCommentsComment is a generated object type.
type FacebookPostCommentsComment struct {
	// Author: Display name of the comment author. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: Facebook id of the commenter, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Profile picture URL of the commenter.
	AuthorImage *string `json:"authorImage,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ExpansionToken: Facebook expansion token for paging the comment's replies.
	ExpansionToken *string `json:"expansionToken,omitempty"`
	// FeedbackID: Facebook feedback id of the comment, used to fetch its replies.
	FeedbackID *string `json:"feedbackId,omitempty"`
	// ID: Comment identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Reactions: Number of reactions on the comment.
	Reactions int64 `json:"reactions"`
	// Replies: Number of replies to the comment.
	Replies int64 `json:"replies"`
	// Text: Comment text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// FacebookPostTranscriptInput is the request body for Facebook Post Transcript (facebook.post_transcript).
type FacebookPostTranscriptInput struct {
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
	// URL: The Facebook post or video URL.
	URL string `json:"url"`
}

// FacebookPostTranscriptData is the data payload for Facebook Post Transcript (facebook.post_transcript).
type FacebookPostTranscriptData struct {
	// DurationSeconds: Length of the video in seconds, with fractional seconds. Absent when the post has no transcribable video.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// PostID: Numeric Facebook id of the transcribed post, as a string.
	PostID     *string `json:"postId,omitempty"`
	Transcript string  `json:"transcript"`
}

// FacebookProfileInput is the request body for Facebook Profile (facebook.profile).
type FacebookProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Facebook page handle/username.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Facebook page URL. profile.php without an id value names no page and is refused as invalid input, with no charge.
	URL *string `json:"url,omitempty"`
}

// FacebookProfileData is the data payload for Facebook Profile (facebook.profile).
type FacebookProfileData struct {
	About string `json:"about"`
	// AdLibraryPageID: The page's Facebook Ad Library id, the `pageId` facebook.company_ads takes. It differs from `id`. Absent when Facebook shows none.
	AdLibraryPageID *string `json:"adLibraryPageId,omitempty"`
	// AdStatus: Facebook Ad Library status sentence for the page, e.g. whether it is currently running ads. Absent when Facebook shows none.
	AdStatus *string `json:"adStatus,omitempty"`
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Category: Populated whenever the provider has data for the entity.
	Category string `json:"category"`
	// CoverPhotoURL: Cover photo image URL of the page or profile.
	CoverPhotoURL *string `json:"coverPhotoUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the page was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: Follower count, or null when Facebook does not show it (age-restricted Pages).
	Followers *int64 `json:"followers"`
	// ID: Numeric Facebook id of the page or profile.
	ID    *string `json:"id,omitempty"`
	Likes int64   `json:"likes"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PageActive: Whether the page is an active business page.
	PageActive *bool `json:"pageActive,omitempty"`
	// Phone: Public phone number listed on the page.
	Phone *string `json:"phone,omitempty"`
	// TalkingAboutCount: Number of people talking about the page.
	TalkingAboutCount *int64 `json:"talkingAboutCount,omitempty"`
	// URL: Canonical Facebook URL of the page or profile.
	URL *string `json:"url,omitempty"`
	// Website: Website listed on the page.
	Website *string `json:"website,omitempty"`
}

// FacebookProfileEventsInput is the request body for Facebook Page Events (facebook.profile_events).
type FacebookProfileEventsInput struct {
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
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The Facebook page link whose events to list, e.g. https://www.facebook.com/brickyardoldtown. Accepted: facebook.com/<name>, /p/<name>-<id>, /pages/<name>/<id>, /pg/<name>, /people/<name>/<id> and profile.php?id=<id>, on facebook.com or fb.com with or without www, m, mbasic, web, business or a language subdomain. Anything after the page, such as a tab, is fine: only the page is read. Any other Facebook link, such as a single event, group, share link, reel, video, hashtag, search or login page, is refused as invalid input, with no charge; facebook.event_details reads one event.
	URL string `json:"url"`
}

// FacebookProfileEventsData is the data payload for Facebook Page Events (facebook.profile_events).
type FacebookProfileEventsData struct {
	// Events: Populated whenever the provider has data for the entity.
	Events      []FacebookProfileEventsEvent `json:"events"`
	HasNextPage bool                         `json:"hasNextPage"`
	// NextCursor: Opaque cursor for the next page of events, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	TotalCount int64   `json:"totalCount"`
}

// FacebookProfileEventsEvent is a generated object type.
type FacebookProfileEventsEvent struct {
	City string `json:"city"`
	// CreatorName: Populated whenever the provider has data for the entity.
	CreatorName     string `json:"creatorName"`
	DayTimeSentence string `json:"dayTimeSentence"`
	// ID: Populated whenever the provider has data for the entity.
	ID         string `json:"id"`
	IsCanceled bool   `json:"isCanceled"`
	IsOnline   bool   `json:"isOnline"`
	IsPast     bool   `json:"isPast"`
	// Name: Populated whenever the provider has data for the entity.
	Name           string `json:"name"`
	PlaceName      string `json:"placeName"`
	StartTimestamp int64  `json:"startTimestamp"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookProfilePostsInput is the request body for Facebook Profile Posts (facebook.profile_posts).
type FacebookProfilePostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PageID: Facebook page id.
	PageID *string `json:"pageId,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `shares`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Facebook page or profile link, e.g. https://www.facebook.com/nike. Accepted: facebook.com/<name>, /p/<name>-<id>, /pages/<name>/<id>, /pg/<name>, /people/<name>/<id>, profile.php?id=<id>, and share links to a page (/share/<id> or /share/p/<id>), on facebook.com or fb.com with or without www, m, mbasic, web, business or a language subdomain. Anything after the page, such as a tab, is fine. Any other Facebook link, such as a single event, group, reel, video, video or reel share link (/share/v/ or /share/r/), hashtag, search, login, about or fb-answers page, is refused as invalid input, with no charge; facebook.event_details reads one event and facebook.post reads one post.
	URL *string `json:"url,omitempty"`
}

// FacebookProfilePostsData is the data payload for Facebook Profile Posts (facebook.profile_posts).
type FacebookProfilePostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []FacebookProfilePostsPost `json:"posts"`
}

// FacebookProfilePostsPost is a generated object type.
type FacebookProfilePostsPost struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: Numeric Facebook id of the page or profile that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// Comments: Comment count on the post.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Preview image or video thumbnail URL for the post.
	Image *string `json:"image,omitempty"`
	// Likes: Total reaction count on the post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []FacebookProfilePostsPostMedia `json:"media,omitempty"`
	// Reactions: Reaction counts on the post, broken down by reaction type.
	Reactions FacebookProfilePostsPostReactions `json:"reactions"`
	// SharedPostText: Text of the post this post shares. Null when the post shares nothing, when the shared post has no readable text, or when the serving source does not report it. To be served by a source that reports it, name `sharedPostText` in `requireFields` from the first page.
	SharedPostText *string `json:"sharedPostText,omitempty"`
	// Shares: Number of times the post was shared. Null when this source does not report it.
	Shares *int64 `json:"shares,omitempty"`
	// Text: Text of the post as the page or profile wrote it. On a post that shares another post, this is the words the sharer added. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookProfilePostsPostMedia is a generated object type.
type FacebookProfilePostsPostMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// FacebookProfilePostsPostReactions is a generated object type.
//
// Reaction counts on the post, broken down by reaction type.
type FacebookProfilePostsPostReactions struct {
	// Angry: Angry reactions.
	Angry *int64 `json:"angry,omitempty"`
	// Care: Care reactions.
	Care *int64 `json:"care,omitempty"`
	// Haha: Haha reactions.
	Haha *int64 `json:"haha,omitempty"`
	// Like: Like reactions.
	Like *int64 `json:"like,omitempty"`
	// Love: Love reactions.
	Love *int64 `json:"love,omitempty"`
	// Sad: Sad reactions.
	Sad *int64 `json:"sad,omitempty"`
	// Wow: Wow reactions.
	Wow *int64 `json:"wow,omitempty"`
}

// FacebookProfileReelsInput is the request body for Facebook Profile Reels (facebook.profile_reels).
type FacebookProfileReelsInput struct {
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
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `feedbackId` or `authorVerified`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a reel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Facebook page/profile URL.
	URL string `json:"url"`
}

// FacebookProfileReelsData is the data payload for Facebook Profile Reels (facebook.profile_reels).
type FacebookProfileReelsData struct {
	// NextCursor: Opaque cursor for the next page of reels, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Reels: The profile's reels. Populated whenever the provider has data for the entity.
	Reels []FacebookProfileReelsReel `json:"reels"`
}

// FacebookProfileReelsReel is a generated object type.
type FacebookProfileReelsReel struct {
	// AudioID: Facebook id of the audio track on the reel. Null when the reel has no audio track or the serving source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AuthorHandle: Facebook username of the page or profile that posted the reel, the name in its facebook.com/<username> address. Null when the account has no username or the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric Facebook id of the page or profile that posted the reel, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Profile picture URL of the page or profile that posted the reel.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the page or profile that posted the reel.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Facebook profile or page URL of the account that posted the reel. Null when the serving source does not report it.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorVerified: Whether the posting page or profile carries a Facebook verification badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Reel caption text. Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// Comments: Comment count on the reel. Null when this source does not report it.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Length of the reel in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FeedbackID: Facebook feedback id of the reel, used to fetch its comments.
	FeedbackID *string `json:"feedbackId,omitempty"`
	// ID: Facebook post id of the reel, the same id facebook.post returns for it. This is NOT the id in the reel's /reel/ URL; that one is videoId. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Total reaction count on the reel. Null when this source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Shares: Number of times the reel was shared. Null when this source does not report it.
	Shares *int64 `json:"shares,omitempty"`
	// SoundTitle: Name of the audio track on the reel, for example "Nike · Original audio" for the creator's own audio. Null when the reel has no audio track or the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// Thumbnail: URL of the reel thumbnail image. Populated whenever the provider has data for the entity.
	Thumbnail string `json:"thumbnail"`
	// URL: Canonical URL of the reel. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoID: Facebook video id of the reel, the id that appears in its /reel/<id> URL.
	VideoID string `json:"videoId"`
	// VideoURL: Playable video file URL of the reel. Null when this source cannot read it.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Number of views on the reel.
	Views int64 `json:"views"`
}

// FacebookSearchCompaniesInput is the request body for Facebook Company Search (facebook.search_companies).
type FacebookSearchCompaniesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search advertiser pages for (e.g. "nike").
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookSearchCompaniesData is the data payload for Facebook Company Search (facebook.search_companies).
type FacebookSearchCompaniesData struct {
	Companies []FacebookSearchCompaniesCompanie `json:"companies"`
}

// FacebookSearchCompaniesCompanie is a generated object type.
type FacebookSearchCompaniesCompanie struct {
	// Category: Populated whenever the provider has data for the entity.
	Category string `json:"category"`
	Country  string `json:"country"`
	// EntityType: Populated whenever the provider has data for the entity.
	EntityType string `json:"entityType"`
	// IgFollowers: Populated whenever the provider has data for the entity.
	IgFollowers int64 `json:"igFollowers"`
	// IgUsername: Populated whenever the provider has data for the entity.
	IgUsername string `json:"igUsername"`
	// IgVerified: Whether the page's linked Instagram account is verified.
	IgVerified *bool `json:"igVerified,omitempty"`
	// ImageURL: Populated whenever the provider has data for the entity.
	ImageURL string `json:"imageUrl"`
	Likes    int64  `json:"likes"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PageAlias: Populated whenever the provider has data for the entity.
	PageAlias string `json:"pageAlias"`
	// PageDeleted: Whether the Facebook Page has been deleted.
	PageDeleted *bool `json:"pageDeleted,omitempty"`
	// PageID: Populated whenever the provider has data for the entity.
	PageID string `json:"pageId"`
	// Verification: Populated whenever the provider has data for the entity.
	Verification string `json:"verification"`
}

// FacebookSearchPagesInput is the request body for Facebook Page Search (facebook.search_pages).
type FacebookSearchPagesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-10, default 10). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Optional free-text location to narrow the search: a city, province, or country (e.g. 'Berlin').
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search Facebook Pages for (e.g. 'coffee roasters').
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// FacebookSearchPagesData is the data payload for Facebook Page Search (facebook.search_pages).
type FacebookSearchPagesData struct {
	// Items: Matching Facebook Page records for the query. Populated whenever the provider has data for the entity.
	Items []FacebookSearchPagesItem `json:"items"`
}

// FacebookSearchPagesItem is a generated object type.
type FacebookSearchPagesItem struct {
	// About: The page's intro text.
	About *string `json:"about,omitempty"`
	// AdLibraryPageID: The page's Facebook Ad Library id, the `pageId` facebook.company_ads takes. It differs from `id`. Absent when Facebook shows none.
	AdLibraryPageID *string `json:"adLibraryPageId,omitempty"`
	// AdStatus: Facebook Ad Library status sentence for the page, e.g. whether it is currently running ads.
	AdStatus *string `json:"adStatus,omitempty"`
	// Categories: Categories Facebook lists the page under.
	Categories []string `json:"categories,omitempty"`
	// Category: The page's primary category (e.g. "Sportswear Store"). Empty when the upstream omits it.
	Category *string `json:"category,omitempty"`
	// CoverPhotoURL: Cover photo image URL of the page.
	CoverPhotoURL *string `json:"coverPhotoUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the page was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: The page's follower count.
	Followers *int64 `json:"followers,omitempty"`
	// ID: The page's numeric Facebook ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the page's profile picture, a signed CDN URL whose query must be kept. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Likes: The page's like count.
	Likes *int64 `json:"likes,omitempty"`
	// Owner: Confirmed owner of the page, when Facebook publishes one.
	Owner *string `json:"owner,omitempty"`
	// PageAlias: The page's vanity URL alias, e.g. "nikesportswear".
	PageAlias *string `json:"pageAlias,omitempty"`
	// Phone: The page's public phone number. Empty when the upstream omits it.
	Phone *string `json:"phone,omitempty"`
	// Title: The page's public name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical URL of the Facebook Page, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The page's public website URL. Empty when the upstream omits it.
	Website *string `json:"website,omitempty"`
}

// FacebookSearchPostsInput is the request body for Facebook Post Search (facebook.search_posts).
type FacebookSearchPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// EndDate: Only return posts published on or before this date, format YYYY-MM-DD (e.g. 2024-12-31).
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Location: Optional place name; include both city and country for best matches (e.g. 'Paris, France'). Uses Facebook's place filter, which favors posts tagged at that place rather than every post by people who live there, and can still return some posts from elsewhere.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword or phrase to search Facebook posts for (e.g. 'product launch').
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `imagesCount` or `albumPreview`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Only return posts published on or after this date, format YYYY-MM-DD (e.g. 2024-01-01).
	StartDate *string `json:"startDate,omitempty"`
}

// FacebookSearchPostsData is the data payload for Facebook Post Search (facebook.search_posts).
type FacebookSearchPostsData struct {
	// AlbumPreview: Preview of the photos attached to the post.
	AlbumPreview []FacebookSearchPostsAlbumPreview `json:"albumPreview,omitempty"`
	// AuthorID: Numeric Facebook id of the page or profile that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Profile picture URL of the page or profile that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// ImagesCount: Number of images attached to the post. Null when the source does not report it.
	ImagesCount *int64 `json:"imagesCount,omitempty"`
	// Items: Matching public Facebook post records for the query. Populated whenever the provider has data for the entity.
	Items []FacebookSearchPostsItem `json:"items"`
	// Reactions: Reaction counts on the post, broken down by reaction type.
	Reactions *FacebookSearchPostsDataReactions `json:"reactions,omitempty"`
	// Type: Kind of record Facebook returned, e.g. "post".
	Type *string `json:"type,omitempty"`
}

// FacebookSearchPostsAlbumPreview is a generated object type.
type FacebookSearchPostsAlbumPreview struct {
	// ID: Numeric Facebook id of the photo, as a string.
	ID *string `json:"id,omitempty"`
	// Image: Image URL of the photo.
	Image *string `json:"image,omitempty"`
	// Type: Kind of attachment, e.g. "photo".
	Type *string `json:"type,omitempty"`
	// URL: Canonical Facebook URL of the photo.
	URL *string `json:"url,omitempty"`
}

// FacebookSearchPostsItem is a generated object type.
type FacebookSearchPostsItem struct {
	// AuthorName: Display name of the post's author. Empty when the upstream omits it.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical profile URL of the post's author, with tracking query params stripped. Empty when the upstream omits it.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// CommentCount: Total number of comments on the post.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric Facebook ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the post's primary image, a signed CDN URL whose query must be kept. Empty for text-only or video posts.
	Image *string `json:"image,omitempty"`
	// ReactionCount: Total number of reactions on the post.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// ShareCount: Total number of shares/reshares of the post.
	ShareCount *int64 `json:"shareCount,omitempty"`
	// Text: The post's text/message. Empty for media-only posts with no caption.
	Text string `json:"text"`
	// URL: Canonical URL of the post. A post with no page path keeps the query that identifies it (permalink.php?story_fbid=...&id=...). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// FacebookSearchPostsDataReactions is a generated object type.
//
// Reaction counts on the post, broken down by reaction type.
type FacebookSearchPostsDataReactions struct {
	// Angry: Angry reactions.
	Angry *int64 `json:"angry,omitempty"`
	// Care: Care reactions.
	Care *int64 `json:"care,omitempty"`
	// Haha: Haha reactions.
	Haha *int64 `json:"haha,omitempty"`
	// Like: Like reactions.
	Like *int64 `json:"like,omitempty"`
	// Love: Love reactions.
	Love *int64 `json:"love,omitempty"`
	// Sad: Sad reactions.
	Sad *int64 `json:"sad,omitempty"`
	// Wow: Wow reactions.
	Wow *int64 `json:"wow,omitempty"`
}

// FacebookNamespace exposes typed methods for the facebook platform.
type FacebookNamespace struct {
	client *Client
}

// AdDetails calls Facebook Ad Details (slug "facebook.ad_details").
//
// Look up a single Meta Ad Library ad by ID or URL and get the advertiser, creative text, call-to-action, platforms, and run dates as clean JSON.
func (n *FacebookNamespace) AdDetails(ctx context.Context, input FacebookAdDetailsInput, opts ...RequestOption) (*RunResult[FacebookAdDetailsData], error) {
	return runTyped[FacebookAdDetailsData](ctx, n.client, "facebook.ad_details", input, opts...)
}

// AdDetailsFull calls Facebook Ad Creative Details (slug "facebook.ad_details_full").
//
// Pull one Meta Ad Library ad with its creative: every carousel variant, image and video URL, headline, body, and call to action.
func (n *FacebookNamespace) AdDetailsFull(ctx context.Context, input FacebookAdDetailsFullInput, opts ...RequestOption) (*RunResult[FacebookAdDetailsFullData], error) {
	return runTyped[FacebookAdDetailsFullData](ctx, n.client, "facebook.ad_details_full", input, opts...)
}

// AdTranscript calls Facebook Ad Transcript (slug "facebook.ad_transcript").
//
// Get the spoken-word transcript of a Meta Ad Library video ad by ad ID or URL.
func (n *FacebookNamespace) AdTranscript(ctx context.Context, input FacebookAdTranscriptInput, opts ...RequestOption) (*RunResult[FacebookAdTranscriptData], error) {
	return runTyped[FacebookAdTranscriptData](ctx, n.client, "facebook.ad_transcript", input, opts...)
}

// AdsSearch calls Facebook Ad Search (slug "facebook.ads_search").
//
// Search Facebook and Instagram ads in the Meta Ad Library by keyword: advertiser, ad text, call to action, platforms, and run dates.
func (n *FacebookNamespace) AdsSearch(ctx context.Context, input FacebookAdsSearchInput, opts ...RequestOption) (*RunResult[FacebookAdsSearchData], error) {
	return runTyped[FacebookAdsSearchData](ctx, n.client, "facebook.ads_search", input, opts...)
}

// IterAdsSearch iterates items across pages for Facebook Ad Search (slug "facebook.ads_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Facebook and Instagram ads in the Meta Ad Library by keyword: advertiser, ad text, call to action, platforms, and run dates.
func (n *FacebookNamespace) IterAdsSearch(ctx context.Context, input FacebookAdsSearchInput, opts ...RequestOption) *Paginator[FacebookAdsSearchAd, FacebookAdsSearchData] {
	return newPaginator[FacebookAdsSearchAd, FacebookAdsSearchData](n.client, "facebook.ads_search", input, "ads", "nextCursor", opts...)
}

// CommentReplies calls Facebook Comment Replies (slug "facebook.comment_replies").
//
// List the replies to a Facebook post comment (text, author, reactions, and timestamps) as normalized JSON.
func (n *FacebookNamespace) CommentReplies(ctx context.Context, input FacebookCommentRepliesInput, opts ...RequestOption) (*RunResult[FacebookCommentRepliesData], error) {
	return runTyped[FacebookCommentRepliesData](ctx, n.client, "facebook.comment_replies", input, opts...)
}

// IterCommentReplies iterates items across pages for Facebook Comment Replies (slug "facebook.comment_replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the replies to a Facebook post comment (text, author, reactions, and timestamps) as normalized JSON.
func (n *FacebookNamespace) IterCommentReplies(ctx context.Context, input FacebookCommentRepliesInput, opts ...RequestOption) *Paginator[FacebookCommentRepliesReplie, FacebookCommentRepliesData] {
	return newPaginator[FacebookCommentRepliesReplie, FacebookCommentRepliesData](n.client, "facebook.comment_replies", input, "replies", "nextCursor", opts...)
}

// CompanyAds calls Facebook Company Ads (slug "facebook.company_ads").
//
// Get the Facebook and Instagram ads a company is running, from the Meta Ad Library by page ID or company name: ad text, format, platforms, and run dates.
func (n *FacebookNamespace) CompanyAds(ctx context.Context, input FacebookCompanyAdsInput, opts ...RequestOption) (*RunResult[FacebookCompanyAdsData], error) {
	return runTyped[FacebookCompanyAdsData](ctx, n.client, "facebook.company_ads", input, opts...)
}

// IterCompanyAds iterates items across pages for Facebook Company Ads (slug "facebook.company_ads").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the Facebook and Instagram ads a company is running, from the Meta Ad Library by page ID or company name: ad text, format, platforms, and run dates.
func (n *FacebookNamespace) IterCompanyAds(ctx context.Context, input FacebookCompanyAdsInput, opts ...RequestOption) *Paginator[FacebookCompanyAdsAd, FacebookCompanyAdsData] {
	return newPaginator[FacebookCompanyAdsAd, FacebookCompanyAdsData](n.client, "facebook.company_ads", input, "ads", "nextCursor", opts...)
}

// EventDetails calls Facebook Event Details (slug "facebook.event_details").
//
// Fetch full details for a single Facebook event by ID or URL (name, schedule, venue, hosts, and attendance) as normalized JSON.
func (n *FacebookNamespace) EventDetails(ctx context.Context, input FacebookEventDetailsInput, opts ...RequestOption) (*RunResult[FacebookEventDetailsData], error) {
	return runTyped[FacebookEventDetailsData](ctx, n.client, "facebook.event_details", input, opts...)
}

// Events calls Facebook Events (slug "facebook.events").
//
// List public Facebook events for a city or place by its events-page URL (event name, date, venue, and attendance) as normalized JSON.
func (n *FacebookNamespace) Events(ctx context.Context, input FacebookEventsInput, opts ...RequestOption) (*RunResult[FacebookEventsData], error) {
	return runTyped[FacebookEventsData](ctx, n.client, "facebook.events", input, opts...)
}

// IterEvents iterates items across pages for Facebook Events (slug "facebook.events").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List public Facebook events for a city or place by its events-page URL (event name, date, venue, and attendance) as normalized JSON.
func (n *FacebookNamespace) IterEvents(ctx context.Context, input FacebookEventsInput, opts ...RequestOption) *Paginator[FacebookEventsEvent, FacebookEventsData] {
	return newPaginator[FacebookEventsEvent, FacebookEventsData](n.client, "facebook.events", input, "events", "nextCursor", opts...)
}

// EventsSearch calls Facebook Events Search (slug "facebook.events_search").
//
// Search public Facebook events by keyword and get structured event records (name, schedule, venue, pricing, and attendance) as normalized JSON.
func (n *FacebookNamespace) EventsSearch(ctx context.Context, input FacebookEventsSearchInput, opts ...RequestOption) (*RunResult[FacebookEventsSearchData], error) {
	return runTyped[FacebookEventsSearchData](ctx, n.client, "facebook.events_search", input, opts...)
}

// IterEventsSearch iterates items across pages for Facebook Events Search (slug "facebook.events_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Facebook events by keyword and get structured event records (name, schedule, venue, pricing, and attendance) as normalized JSON.
func (n *FacebookNamespace) IterEventsSearch(ctx context.Context, input FacebookEventsSearchInput, opts ...RequestOption) *Paginator[FacebookEventsSearchEvent, FacebookEventsSearchData] {
	return newPaginator[FacebookEventsSearchEvent, FacebookEventsSearchData](n.client, "facebook.events_search", input, "events", "nextCursor", opts...)
}

// Followers calls Facebook Followers (slug "facebook.followers").
//
// List the public followers (or accounts followed) of any Facebook page or profile URL as normalized JSON records.
func (n *FacebookNamespace) Followers(ctx context.Context, input FacebookFollowersInput, opts ...RequestOption) (*RunResult[FacebookFollowersData], error) {
	return runTyped[FacebookFollowersData](ctx, n.client, "facebook.followers", input, opts...)
}

// GroupPosts calls Facebook Group Posts (slug "facebook.group_posts").
//
// Fetch recent posts from any public Facebook group by URL: text, author, reactions, and comment counts.
func (n *FacebookNamespace) GroupPosts(ctx context.Context, input FacebookGroupPostsInput, opts ...RequestOption) (*RunResult[FacebookGroupPostsData], error) {
	return runTyped[FacebookGroupPostsData](ctx, n.client, "facebook.group_posts", input, opts...)
}

// IterGroupPosts iterates items across pages for Facebook Group Posts (slug "facebook.group_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch recent posts from any public Facebook group by URL: text, author, reactions, and comment counts.
func (n *FacebookNamespace) IterGroupPosts(ctx context.Context, input FacebookGroupPostsInput, opts ...RequestOption) *Paginator[FacebookGroupPostsPost, FacebookGroupPostsData] {
	return newPaginator[FacebookGroupPostsPost, FacebookGroupPostsData](n.client, "facebook.group_posts", input, "posts", "nextCursor", opts...)
}

// Marketplace calls Facebook Marketplace (slug "facebook.marketplace").
//
// Search Facebook Marketplace listings by keyword near a location, filter by price, condition, delivery, recency, and availability, and get title, price, location, and image as normalized JSON.
func (n *FacebookNamespace) Marketplace(ctx context.Context, input FacebookMarketplaceInput, opts ...RequestOption) (*RunResult[FacebookMarketplaceData], error) {
	return runTyped[FacebookMarketplaceData](ctx, n.client, "facebook.marketplace", input, opts...)
}

// IterMarketplace iterates items across pages for Facebook Marketplace (slug "facebook.marketplace").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Facebook Marketplace listings by keyword near a location, filter by price, condition, delivery, recency, and availability, and get title, price, location, and image as normalized JSON.
func (n *FacebookNamespace) IterMarketplace(ctx context.Context, input FacebookMarketplaceInput, opts ...RequestOption) *Paginator[FacebookMarketplaceListing, FacebookMarketplaceData] {
	return newPaginator[FacebookMarketplaceListing, FacebookMarketplaceData](n.client, "facebook.marketplace", input, "listings", "nextCursor", opts...)
}

// MarketplaceItem calls Facebook Marketplace Item (slug "facebook.marketplace_item").
//
// Fetch full details for a single Facebook Marketplace listing by ID or URL (title, price, location, photos, and attributes) as normalized JSON.
func (n *FacebookNamespace) MarketplaceItem(ctx context.Context, input FacebookMarketplaceItemInput, opts ...RequestOption) (*RunResult[FacebookMarketplaceItemData], error) {
	return runTyped[FacebookMarketplaceItemData](ctx, n.client, "facebook.marketplace_item", input, opts...)
}

// MarketplaceLocationSearch calls Facebook Marketplace Location Search (slug "facebook.marketplace_location_search").
//
// Resolve a place name to Facebook Marketplace locations with coordinates and metadata as normalized JSON.
func (n *FacebookNamespace) MarketplaceLocationSearch(ctx context.Context, input FacebookMarketplaceLocationSearchInput, opts ...RequestOption) (*RunResult[FacebookMarketplaceLocationSearchData], error) {
	return runTyped[FacebookMarketplaceLocationSearchData](ctx, n.client, "facebook.marketplace_location_search", input, opts...)
}

// PageContact calls Facebook Page Contact Info (slug "facebook.page_contact").
//
// Look up a Facebook Page's public contact details (email, phone, website, and address) by page URL or ID.
func (n *FacebookNamespace) PageContact(ctx context.Context, input FacebookPageContactInput, opts ...RequestOption) (*RunResult[FacebookPageContactData], error) {
	return runTyped[FacebookPageContactData](ctx, n.client, "facebook.page_contact", input, opts...)
}

// PageLookup calls Facebook Page Lookup (slug "facebook.page_lookup").
//
// Look up Facebook Pages and profiles by name with Facebook's own quick search. A name lookup that returns basic identity fields only: name, URL, profile image, Facebook id, and verified status. Matches can include personal profiles as well as Pages. For full Page details (category, followers, phone, website), use facebook.search_pages.
func (n *FacebookNamespace) PageLookup(ctx context.Context, input FacebookPageLookupInput, opts ...RequestOption) (*RunResult[FacebookPageLookupData], error) {
	return runTyped[FacebookPageLookupData](ctx, n.client, "facebook.page_lookup", input, opts...)
}

// PageReviews calls Facebook Page Reviews (slug "facebook.page_reviews").
//
// List a Facebook page's public reviews (recommendations), newest first: whether the reviewer recommends the page, review text, tags, reviewer, date, likes and comments.
func (n *FacebookNamespace) PageReviews(ctx context.Context, input FacebookPageReviewsInput, opts ...RequestOption) (*RunResult[FacebookPageReviewsData], error) {
	return runTyped[FacebookPageReviewsData](ctx, n.client, "facebook.page_reviews", input, opts...)
}

// Photos calls Facebook Page Photos (slug "facebook.photos").
//
// Fetch recent photos posted by any public Facebook page or profile (image URLs, captions, and dimensions) as normalized JSON.
func (n *FacebookNamespace) Photos(ctx context.Context, input FacebookPhotosInput, opts ...RequestOption) (*RunResult[FacebookPhotosData], error) {
	return runTyped[FacebookPhotosData](ctx, n.client, "facebook.photos", input, opts...)
}

// IterPhotos iterates items across pages for Facebook Page Photos (slug "facebook.photos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch recent photos posted by any public Facebook page or profile (image URLs, captions, and dimensions) as normalized JSON.
func (n *FacebookNamespace) IterPhotos(ctx context.Context, input FacebookPhotosInput, opts ...RequestOption) *Paginator[FacebookPhotosPhoto, FacebookPhotosData] {
	return newPaginator[FacebookPhotosPhoto, FacebookPhotosData](n.client, "facebook.photos", input, "photos", "nextCursor", opts...)
}

// Post calls Facebook Post (slug "facebook.post").
//
// Fetch a single Facebook post by URL with its text and engagement counts (likes, comments, shares, views).
func (n *FacebookNamespace) Post(ctx context.Context, input FacebookPostInput, opts ...RequestOption) (*RunResult[FacebookPostData], error) {
	return runTyped[FacebookPostData](ctx, n.client, "facebook.post", input, opts...)
}

// PostComments calls Facebook Post Comments (slug "facebook.post_comments").
//
// List the comments on a Facebook post by URL with cursor pagination (text, author, reactions, reply count).
func (n *FacebookNamespace) PostComments(ctx context.Context, input FacebookPostCommentsInput, opts ...RequestOption) (*RunResult[FacebookPostCommentsData], error) {
	return runTyped[FacebookPostCommentsData](ctx, n.client, "facebook.post_comments", input, opts...)
}

// IterPostComments iterates items across pages for Facebook Post Comments (slug "facebook.post_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the comments on a Facebook post by URL with cursor pagination (text, author, reactions, reply count).
func (n *FacebookNamespace) IterPostComments(ctx context.Context, input FacebookPostCommentsInput, opts ...RequestOption) *Paginator[FacebookPostCommentsComment, FacebookPostCommentsData] {
	return newPaginator[FacebookPostCommentsComment, FacebookPostCommentsData](n.client, "facebook.post_comments", input, "comments", "nextCursor", opts...)
}

// PostTranscript calls Facebook Post Transcript (slug "facebook.post_transcript").
//
// Get the spoken-word transcript of any public Facebook video post by URL as normalized JSON.
func (n *FacebookNamespace) PostTranscript(ctx context.Context, input FacebookPostTranscriptInput, opts ...RequestOption) (*RunResult[FacebookPostTranscriptData], error) {
	return runTyped[FacebookPostTranscriptData](ctx, n.client, "facebook.post_transcript", input, opts...)
}

// Profile calls Facebook Profile (slug "facebook.profile").
//
// Fetch a Facebook page's public profile (likes, followers, category, about) by URL or handle.
func (n *FacebookNamespace) Profile(ctx context.Context, input FacebookProfileInput, opts ...RequestOption) (*RunResult[FacebookProfileData], error) {
	return runTyped[FacebookProfileData](ctx, n.client, "facebook.profile", input, opts...)
}

// ProfileEvents calls Facebook Page Events (slug "facebook.profile_events").
//
// List upcoming and past events hosted by any public Facebook page by URL (name, schedule, venue, and host) as normalized JSON.
func (n *FacebookNamespace) ProfileEvents(ctx context.Context, input FacebookProfileEventsInput, opts ...RequestOption) (*RunResult[FacebookProfileEventsData], error) {
	return runTyped[FacebookProfileEventsData](ctx, n.client, "facebook.profile_events", input, opts...)
}

// IterProfileEvents iterates items across pages for Facebook Page Events (slug "facebook.profile_events").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List upcoming and past events hosted by any public Facebook page by URL (name, schedule, venue, and host) as normalized JSON.
func (n *FacebookNamespace) IterProfileEvents(ctx context.Context, input FacebookProfileEventsInput, opts ...RequestOption) *Paginator[FacebookProfileEventsEvent, FacebookProfileEventsData] {
	return newPaginator[FacebookProfileEventsEvent, FacebookProfileEventsData](n.client, "facebook.profile_events", input, "events", "nextCursor", opts...)
}

// ProfilePosts calls Facebook Profile Posts (slug "facebook.profile_posts").
//
// List a Facebook page's recent posts by URL or page id with cursor pagination (text, author, publication time, permalink).
func (n *FacebookNamespace) ProfilePosts(ctx context.Context, input FacebookProfilePostsInput, opts ...RequestOption) (*RunResult[FacebookProfilePostsData], error) {
	return runTyped[FacebookProfilePostsData](ctx, n.client, "facebook.profile_posts", input, opts...)
}

// IterProfilePosts iterates items across pages for Facebook Profile Posts (slug "facebook.profile_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Facebook page's recent posts by URL or page id with cursor pagination (text, author, publication time, permalink).
func (n *FacebookNamespace) IterProfilePosts(ctx context.Context, input FacebookProfilePostsInput, opts ...RequestOption) *Paginator[FacebookProfilePostsPost, FacebookProfilePostsData] {
	return newPaginator[FacebookProfilePostsPost, FacebookProfilePostsData](n.client, "facebook.profile_posts", input, "posts", "nextCursor", opts...)
}

// ProfileReels calls Facebook Profile Reels (slug "facebook.profile_reels").
//
// List a Facebook page's reels by URL with cursor pagination (caption, view count, permalink, thumbnail).
func (n *FacebookNamespace) ProfileReels(ctx context.Context, input FacebookProfileReelsInput, opts ...RequestOption) (*RunResult[FacebookProfileReelsData], error) {
	return runTyped[FacebookProfileReelsData](ctx, n.client, "facebook.profile_reels", input, opts...)
}

// IterProfileReels iterates items across pages for Facebook Profile Reels (slug "facebook.profile_reels").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Facebook page's reels by URL with cursor pagination (caption, view count, permalink, thumbnail).
func (n *FacebookNamespace) IterProfileReels(ctx context.Context, input FacebookProfileReelsInput, opts ...RequestOption) *Paginator[FacebookProfileReelsReel, FacebookProfileReelsData] {
	return newPaginator[FacebookProfileReelsReel, FacebookProfileReelsData](n.client, "facebook.profile_reels", input, "reels", "nextCursor", opts...)
}

// SearchCompanies calls Facebook Company Search (slug "facebook.search_companies").
//
// Search the Meta Ad Library for advertisers by keyword and get matching pages: page ID, category, verification, follower counts, and linked Instagram.
func (n *FacebookNamespace) SearchCompanies(ctx context.Context, input FacebookSearchCompaniesInput, opts ...RequestOption) (*RunResult[FacebookSearchCompaniesData], error) {
	return runTyped[FacebookSearchCompaniesData](ctx, n.client, "facebook.search_companies", input, opts...)
}

// SearchPages calls Facebook Page Search (slug "facebook.search_pages").
//
// Search Facebook Pages by keyword, optionally narrowed to a location, and get structured page profiles (name, category, followers, contact details).
func (n *FacebookNamespace) SearchPages(ctx context.Context, input FacebookSearchPagesInput, opts ...RequestOption) (*RunResult[FacebookSearchPagesData], error) {
	return runTyped[FacebookSearchPagesData](ctx, n.client, "facebook.search_pages", input, opts...)
}

// SearchPosts calls Facebook Post Search (slug "facebook.search_posts").
//
// Search public Facebook posts by keyword, optionally filtered by location, and get structured post records (text, author, engagement).
func (n *FacebookNamespace) SearchPosts(ctx context.Context, input FacebookSearchPostsInput, opts ...RequestOption) (*RunResult[FacebookSearchPostsData], error) {
	return runTyped[FacebookSearchPostsData](ctx, n.client, "facebook.search_posts", input, opts...)
}
