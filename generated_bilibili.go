// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// BilibiliProfileInput is the request body for Bilibili Profile (bilibili.profile).
type BilibiliProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `likes`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Bilibili user id (mid), the number in https://space.bilibili.com/<mid>.
	UserID string `json:"userId"`
}

// BilibiliProfileData is the data payload for Bilibili Profile (bilibili.profile).
type BilibiliProfileData struct {
	// Bio: Profile signature (bio).
	Bio *string `json:"bio,omitempty"`
	// Followers: Follower count. Populated whenever the provider has data for the entity.
	Followers int64 `json:"followers"`
	// Following: Following count.
	Following int64 `json:"following"`
	// Image: Avatar image URL. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// Level: Bilibili account level, 0 to 6.
	Level int64 `json:"level"`
	// Likes: Total likes received across videos, posts and articles, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Name: Display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ProfileURL: Canonical URL of the Bilibili profile. Populated whenever the provider has data for the entity.
	ProfileURL string `json:"profileUrl"`
	// UserID: Bilibili user id (mid). Populated whenever the provider has data for the entity.
	UserID string `json:"userId"`
	// Verified: Whether the account carries Bilibili's personal or organization verification.
	Verified bool `json:"verified"`
	// VerifiedReason: Verification title shown on the profile.
	VerifiedReason *string `json:"verifiedReason,omitempty"`
	// Videos: Number of published videos, or null when the serving source does not report it.
	Videos *int64 `json:"videos,omitempty"`
}

// BilibiliSearchInput is the request body for Bilibili Search (bilibili.search).
type BilibiliSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Duration: Video length filter: any, under 10 minutes, 10 to 30, 30 to 60, or over 60 minutes.
	Duration *string `json:"duration,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search Bilibili videos for, in Chinese or any other language.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `aid`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result order: relevance (Bilibili's default ranking), newest, most-viewed, most-commented, or most-saved (most favorited).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BilibiliSearchData is the data payload for Bilibili Search (bilibili.search).
type BilibiliSearchData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Matching Bilibili videos. Populated whenever the provider has data for the entity.
	Videos []BilibiliSearchVideo `json:"videos"`
}

// BilibiliSearchVideo is a generated object type.
type BilibiliSearchVideo struct {
	// Aid: Numeric av id of the video, or null when the serving source does not report it.
	Aid *string `json:"aid,omitempty"`
	// AuthorImage: Uploader avatar image URL, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Uploader display name. Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorUserID: Uploader user id (mid). Populated whenever the provider has data for the entity.
	AuthorUserID string `json:"authorUserId"`
	// Category: Bilibili category name, or null when the serving source does not report it.
	Category *string `json:"category,omitempty"`
	// Comments: Comment count. Populated whenever the provider has data for the entity.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Danmaku: Danmaku (on-screen bullet comment) count. Populated whenever the provider has data for the entity.
	Danmaku int64 `json:"danmaku"`
	// Description: Video description, or null when the serving source does not report it.
	Description *string `json:"description,omitempty"`
	// DurationSeconds: Video duration in seconds. Populated whenever the provider has data for the entity.
	DurationSeconds int64 `json:"durationSeconds"`
	// ID: BV id of the video. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Video cover image URL. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// Likes: Like count, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Saves: Favorite (saved) count. Populated whenever the provider has data for the entity.
	Saves int64 `json:"saves"`
	// Tags: Tags on the video.
	Tags []string `json:"tags,omitempty"`
	// Title: Video title as plain text. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical Bilibili video URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Play count. Populated whenever the provider has data for the entity.
	Views int64 `json:"views"`
}

// BilibiliUserVideosInput is the request body for Bilibili User Videos (bilibili.user_videos).
type BilibiliUserVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `aid`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Bilibili user id (mid), the number in https://space.bilibili.com/<mid>.
	UserID string `json:"userId"`
}

// BilibiliUserVideosData is the data payload for Bilibili User Videos (bilibili.user_videos).
type BilibiliUserVideosData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: The creator's uploaded videos, newest first. Populated whenever the provider has data for the entity.
	Videos []BilibiliUserVideosVideo `json:"videos"`
}

// BilibiliUserVideosVideo is a generated object type.
type BilibiliUserVideosVideo struct {
	// Aid: Numeric av id of the video, or null when the serving source does not report it.
	Aid *string `json:"aid,omitempty"`
	// AuthorName: Uploader display name. Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorUserID: Uploader user id (mid), or null when the serving source does not report it.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// Category: Bilibili category name, or null when the serving source does not report it.
	Category *string `json:"category,omitempty"`
	// Comments: Comment count, or null when the serving source does not report it.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Danmaku: Danmaku (on-screen bullet comment) count. Populated whenever the provider has data for the entity.
	Danmaku int64 `json:"danmaku"`
	// Description: Video description, or null when the serving source does not report it.
	Description *string `json:"description,omitempty"`
	// DurationSeconds: Video duration in seconds. Populated whenever the provider has data for the entity.
	DurationSeconds int64 `json:"durationSeconds"`
	// ID: BV id of the video. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Video cover image URL. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// Likes: Like count, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Saves: Favorite (saved) count, or null when the serving source does not report it.
	Saves *int64 `json:"saves,omitempty"`
	// Title: Video title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical Bilibili video URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Play count. Populated whenever the provider has data for the entity.
	Views int64 `json:"views"`
}

// BilibiliVideoInput is the request body for Bilibili Video (bilibili.video).
type BilibiliVideoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `aid`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Bilibili video URL carrying its BV id (https://www.bilibili.com/video/BV1...), or the bare BV id. A b23.tv short link or an av-number URL is refused as invalid input.
	URL string `json:"url"`
}

// BilibiliVideoData is the data payload for Bilibili Video (bilibili.video).
type BilibiliVideoData struct {
	// Aid: Numeric av id of the video, or null when the serving source does not report it.
	Aid *string `json:"aid,omitempty"`
	// AuthorImage: Uploader avatar image URL, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Uploader display name. Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorUserID: Uploader user id (mid). Populated whenever the provider has data for the entity.
	AuthorUserID string `json:"authorUserId"`
	// Coins: Coins given to the video. Populated whenever the provider has data for the entity.
	Coins int64 `json:"coins"`
	// Comments: Comment count. Populated whenever the provider has data for the entity.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Danmaku: Danmaku (on-screen bullet comment) count. Populated whenever the provider has data for the entity.
	Danmaku int64 `json:"danmaku"`
	// Description: Video description.
	Description *string `json:"description,omitempty"`
	// DurationSeconds: Video duration in seconds, all parts together for a multi-part video. Populated whenever the provider has data for the entity.
	DurationSeconds int64 `json:"durationSeconds"`
	// Height: Pixel height of the video, or null when the serving source does not report it.
	Height *int64 `json:"height,omitempty"`
	// ID: BV id of the video. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Video cover image URL. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// Likes: Like count. Populated whenever the provider has data for the entity.
	Likes int64 `json:"likes"`
	// Saves: Favorite (saved) count. Populated whenever the provider has data for the entity.
	Saves int64 `json:"saves"`
	// Shares: Share count. Populated whenever the provider has data for the entity.
	Shares int64 `json:"shares"`
	// Tags: Tags the uploader set on the video, or null when the serving source does not report them.
	Tags []string `json:"tags,omitempty"`
	// Title: Video title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical Bilibili video URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Play count. Populated whenever the provider has data for the entity.
	Views int64 `json:"views"`
	// Width: Pixel width of the video, or null when the serving source does not report it.
	Width *int64 `json:"width,omitempty"`
}

// BilibiliVideoCommentsInput is the request body for Bilibili Video Comments (bilibili.video_comments).
type BilibiliVideoCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorImage`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a comment that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Bilibili video URL carrying its BV id (https://www.bilibili.com/video/BV1...), or the bare BV id. A b23.tv short link or an av-number URL is refused as invalid input.
	URL string `json:"url"`
}

// BilibiliVideoCommentsData is the data payload for Bilibili Video Comments (bilibili.video_comments).
type BilibiliVideoCommentsData struct {
	// Comments: Top-level comments on the video, hottest first. Populated whenever the provider has data for the entity.
	Comments []BilibiliVideoCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// BilibiliVideoCommentsComment is a generated object type.
type BilibiliVideoCommentsComment struct {
	// AuthorImage: Comment author avatar image URL, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Comment author display name. Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorUserID: Comment author user id (mid). Populated whenever the provider has data for the entity.
	AuthorUserID string `json:"authorUserId"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Comment identifier (rpid). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Comment like count. Populated whenever the provider has data for the entity.
	Likes int64 `json:"likes"`
	// ReplyCount: Number of replies to the comment. Populated whenever the provider has data for the entity.
	ReplyCount int64 `json:"replyCount"`
	// Text: Comment text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// VideoID: BV id of the commented video. Populated whenever the provider has data for the entity.
	VideoID string `json:"videoId"`
}

// BilibiliNamespace exposes typed methods for the bilibili platform.
type BilibiliNamespace struct {
	client *Client
}

// Profile calls Bilibili Profile (slug "bilibili.profile").
//
// Fetch a public Bilibili creator profile by user id with follower, following, video and like counts.
func (n *BilibiliNamespace) Profile(ctx context.Context, input BilibiliProfileInput, opts ...RequestOption) (*RunResult[BilibiliProfileData], error) {
	return runTyped[BilibiliProfileData](ctx, n.client, "bilibili.profile", input, opts...)
}

// Search calls Bilibili Search (slug "bilibili.search").
//
// Search public Bilibili videos by keyword with sort and duration filters, returning title, uploader, duration, cover, publish time and view, comment, danmaku and favorite counts, one page of up to 20 per call.
func (n *BilibiliNamespace) Search(ctx context.Context, input BilibiliSearchInput, opts ...RequestOption) (*RunResult[BilibiliSearchData], error) {
	return runTyped[BilibiliSearchData](ctx, n.client, "bilibili.search", input, opts...)
}

// IterSearch iterates items across pages for Bilibili Search (slug "bilibili.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Bilibili videos by keyword with sort and duration filters, returning title, uploader, duration, cover, publish time and view, comment, danmaku and favorite counts, one page of up to 20 per call.
func (n *BilibiliNamespace) IterSearch(ctx context.Context, input BilibiliSearchInput, opts ...RequestOption) *Paginator[BilibiliSearchVideo, BilibiliSearchData] {
	return newPaginator[BilibiliSearchVideo, BilibiliSearchData](n.client, "bilibili.search", input, "videos", "nextCursor", opts...)
}

// UserVideos calls Bilibili User Videos (slug "bilibili.user_videos").
//
// List a Bilibili creator's uploaded videos, newest first, with title, duration, cover, publish time and view and danmaku counts, one page of 20 per call.
func (n *BilibiliNamespace) UserVideos(ctx context.Context, input BilibiliUserVideosInput, opts ...RequestOption) (*RunResult[BilibiliUserVideosData], error) {
	return runTyped[BilibiliUserVideosData](ctx, n.client, "bilibili.user_videos", input, opts...)
}

// IterUserVideos iterates items across pages for Bilibili User Videos (slug "bilibili.user_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Bilibili creator's uploaded videos, newest first, with title, duration, cover, publish time and view and danmaku counts, one page of 20 per call.
func (n *BilibiliNamespace) IterUserVideos(ctx context.Context, input BilibiliUserVideosInput, opts ...RequestOption) *Paginator[BilibiliUserVideosVideo, BilibiliUserVideosData] {
	return newPaginator[BilibiliUserVideosVideo, BilibiliUserVideosData](n.client, "bilibili.user_videos", input, "videos", "nextCursor", opts...)
}

// Video calls Bilibili Video (slug "bilibili.video").
//
// Fetch one public Bilibili video by URL or BV id with title, description, uploader, duration, cover and view, like, comment, danmaku, favorite, coin and share counts.
func (n *BilibiliNamespace) Video(ctx context.Context, input BilibiliVideoInput, opts ...RequestOption) (*RunResult[BilibiliVideoData], error) {
	return runTyped[BilibiliVideoData](ctx, n.client, "bilibili.video", input, opts...)
}

// VideoComments calls Bilibili Video Comments (slug "bilibili.video_comments").
//
// List the top-level comments on a public Bilibili video, hottest first, with text, author, publish time, likes and reply count, one page of up to 20 per call.
func (n *BilibiliNamespace) VideoComments(ctx context.Context, input BilibiliVideoCommentsInput, opts ...RequestOption) (*RunResult[BilibiliVideoCommentsData], error) {
	return runTyped[BilibiliVideoCommentsData](ctx, n.client, "bilibili.video_comments", input, opts...)
}

// IterVideoComments iterates items across pages for Bilibili Video Comments (slug "bilibili.video_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the top-level comments on a public Bilibili video, hottest first, with text, author, publish time, likes and reply count, one page of up to 20 per call.
func (n *BilibiliNamespace) IterVideoComments(ctx context.Context, input BilibiliVideoCommentsInput, opts ...RequestOption) *Paginator[BilibiliVideoCommentsComment, BilibiliVideoCommentsData] {
	return newPaginator[BilibiliVideoCommentsComment, BilibiliVideoCommentsData](n.client, "bilibili.video_comments", input, "comments", "nextCursor", opts...)
}
