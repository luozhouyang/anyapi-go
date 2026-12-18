// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// WeiboHotSearchInput is the request body for Weibo Hot Search (weibo.hot_search).
type WeiboHotSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `pinned`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a topic that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WeiboHotSearchData is the data payload for Weibo Hot Search (weibo.hot_search).
type WeiboHotSearchData struct {
	// Topics: Ranked hot-search topics. Populated whenever the provider has data for the entity.
	Topics []WeiboHotSearchTopic `json:"topics"`
	// Total: Total topics.
	Total int64 `json:"total"`
}

// WeiboHotSearchTopic is a generated object type.
type WeiboHotSearchTopic struct {
	// Heat: Topic popularity value.
	Heat *string `json:"heat,omitempty"`
	// Keyword: Hot-search keyword. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// Pinned: Whether the topic is pinned.
	Pinned *bool `json:"pinned,omitempty"`
	// Rank: Ranking position; zero may indicate pinned content. Populated whenever the provider has data for the entity.
	Rank int64 `json:"rank"`
	// Tag: Hot-search label.
	Tag *string `json:"tag,omitempty"`
}

// WeiboPostInput is the request body for Weibo Post (weibo.post).
type WeiboPostInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeLongText: Whether to include the full text of long posts.
	IncludeLongText *string `json:"includeLongText,omitempty"`
	// PostID: Weibo post identifier.
	PostID string `json:"postId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `region`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WeiboPostData is the data payload for Weibo Post (weibo.post).
type WeiboPostData struct {
	// AuthorImage: Author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical URL of the author's Weibo profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ImageCount: Attached image count.
	ImageCount *int64 `json:"imageCount,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Region label reported by Weibo.
	Region *string `json:"region,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// ShortID: Short Weibo post identifier. Populated whenever the provider has data for the entity.
	ShortID *string `json:"shortId,omitempty"`
	// Text: Plain post text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
}

// WeiboPostCommentsInput is the request body for Weibo Post Comments (weibo.post_comments).
type WeiboPostCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor returned as nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Requested comment count.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PostID: Weibo post identifier.
	PostID string `json:"postId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WeiboPostCommentsData is the data payload for Weibo Post Comments (weibo.post_comments).
type WeiboPostCommentsData struct {
	// Comments: Normalized first-level comments. Populated whenever the provider has data for the entity.
	Comments []WeiboPostCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Total: Total comments reported by Weibo.
	Total int64 `json:"total"`
}

// WeiboPostCommentsComment is a generated object type.
type WeiboPostCommentsComment struct {
	// AuthorImage: Comment author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Comment author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical URL of the author's Weibo profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUserID: Comment author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the comment author is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Comment identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ImageCount: Number of images attached to the comment.
	ImageCount *int64 `json:"imageCount,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Replies: Number of replies to the comment.
	Replies *int64 `json:"replies,omitempty"`
	// Text: Plain comment text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
}

// WeiboProfileInput is the request body for Weibo Profile (weibo.profile).
type WeiboProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `customName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Weibo user identifier.
	UserID string `json:"userId"`
}

// WeiboProfileData is the data payload for Weibo Profile (weibo.profile).
type WeiboProfileData struct {
	// Bio: Profile biography.
	Bio *string `json:"bio,omitempty"`
	// CustomName: Custom Weibo username when configured.
	CustomName *string `json:"customName,omitempty"`
	// ExternalURL: External profile URL.
	ExternalURL *string `json:"externalUrl,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Following count.
	Following *int64 `json:"following,omitempty"`
	// Gender: Gender code reported by Weibo.
	Gender *string `json:"gender,omitempty"`
	// Image: Profile image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Location: Profile location.
	Location *string `json:"location,omitempty"`
	// Name: Display name. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Posts: Published post count.
	Posts *int64 `json:"posts,omitempty"`
	// ProfileURL: Canonical URL of the Weibo profile.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// UserID: User identifier. Populated whenever the provider has data for the entity.
	UserID string `json:"userId"`
	// Verified: Whether the account is verified.
	Verified *bool `json:"verified,omitempty"`
	// VerifiedReason: Verification reason.
	VerifiedReason *string `json:"verifiedReason,omitempty"`
}

// WeiboSearchInput is the request body for Weibo Advanced Search (weibo.search).
type WeiboSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeType: Media filter, such as all, pic, video, music, or link.
	IncludeType *string `json:"includeType,omitempty"`
	// Page: Page number starting at 1.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword.
	Query string `json:"query"`
	// SearchType: Search type, such as all, hot, original, verified, media, or viewpoint.
	SearchType *string `json:"searchType,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// TimeScope: Custom time range in the API's custom:start:end format.
	TimeScope *string `json:"timeScope,omitempty"`
}

// WeiboSearchData is the data payload for Weibo Advanced Search (weibo.search).
type WeiboSearchData struct {
	// HasMore: Whether another result page is available.
	HasMore bool `json:"hasMore"`
	// Posts: Normalized Weibo search results. Populated whenever the provider has data for the entity.
	Posts []WeiboSearchPost `json:"posts"`
	// ResultCount: Result count reported for this page.
	ResultCount int64 `json:"resultCount"`
}

// WeiboSearchPost is a generated object type.
type WeiboSearchPost struct {
	// AuthorImage: Author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical URL of the author's Weibo profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HasImage: Whether the result contains an image.
	HasImage *bool `json:"hasImage,omitempty"`
	// HasVideo: Whether the result contains a video.
	HasVideo *bool `json:"hasVideo,omitempty"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// Text: Post text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// Type: Post type.
	Type *string `json:"type,omitempty"`
	// URL: Canonical post URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// WeiboUserPostsInput is the request body for Weibo User Posts (weibo.user_posts).
type WeiboUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination identifier returned as nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Feature: Response detail feature: 0 basic, 1 extended, 2 image-oriented, or 3 video-oriented.
	Feature *int64 `json:"feature,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Page number starting at 1.
	Page *int64 `json:"page,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `region`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Weibo user identifier.
	UserID string `json:"userId"`
}

// WeiboUserPostsData is the data payload for Weibo User Posts (weibo.user_posts).
type WeiboUserPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Normalized Weibo posts. Populated whenever the provider has data for the entity.
	Posts []WeiboUserPostsPost `json:"posts"`
}

// WeiboUserPostsPost is a generated object type.
type WeiboUserPostsPost struct {
	// AuthorImage: Author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical URL of the author's Weibo profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Post preview image URL.
	Image *string `json:"image,omitempty"`
	// ImageCount: Number of images attached to the post.
	ImageCount *int64 `json:"imageCount,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Region the post was published from, as Weibo reports it.
	Region *string `json:"region,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// ShortID: Short Weibo post identifier. Populated whenever the provider has data for the entity.
	ShortID *string `json:"shortId,omitempty"`
	// Text: Plain post text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
}

// WeiboNamespace exposes typed methods for the weibo platform.
type WeiboNamespace struct {
	client *Client
}

// HotSearch calls Weibo Hot Search (slug "weibo.hot_search").
//
// Get the complete current Weibo hot-search ranking with labels and heat values.
func (n *WeiboNamespace) HotSearch(ctx context.Context, input WeiboHotSearchInput, opts ...RequestOption) (*RunResult[WeiboHotSearchData], error) {
	return runTyped[WeiboHotSearchData](ctx, n.client, "weibo.hot_search", input, opts...)
}

// Post calls Weibo Post (slug "weibo.post").
//
// Fetch a public Weibo post by ID with normalized author and engagement data.
func (n *WeiboNamespace) Post(ctx context.Context, input WeiboPostInput, opts ...RequestOption) (*RunResult[WeiboPostData], error) {
	return runTyped[WeiboPostData](ctx, n.client, "weibo.post", input, opts...)
}

// PostComments calls Weibo Post Comments (slug "weibo.post_comments").
//
// List first-level comments on a public Weibo post with pagination.
func (n *WeiboNamespace) PostComments(ctx context.Context, input WeiboPostCommentsInput, opts ...RequestOption) (*RunResult[WeiboPostCommentsData], error) {
	return runTyped[WeiboPostCommentsData](ctx, n.client, "weibo.post_comments", input, opts...)
}

// IterPostComments iterates items across pages for Weibo Post Comments (slug "weibo.post_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List first-level comments on a public Weibo post with pagination.
func (n *WeiboNamespace) IterPostComments(ctx context.Context, input WeiboPostCommentsInput, opts ...RequestOption) *Paginator[WeiboPostCommentsComment, WeiboPostCommentsData] {
	return newPaginator[WeiboPostCommentsComment, WeiboPostCommentsData](n.client, "weibo.post_comments", input, "comments", "nextCursor", opts...)
}

// Profile calls Weibo Profile (slug "weibo.profile").
//
// Fetch a public Weibo profile by user ID with normalized audience and account data.
func (n *WeiboNamespace) Profile(ctx context.Context, input WeiboProfileInput, opts ...RequestOption) (*RunResult[WeiboProfileData], error) {
	return runTyped[WeiboProfileData](ctx, n.client, "weibo.profile", input, opts...)
}

// Search calls Weibo Advanced Search (slug "weibo.search").
//
// Search public Weibo posts with optional result, media, and time filters.
func (n *WeiboNamespace) Search(ctx context.Context, input WeiboSearchInput, opts ...RequestOption) (*RunResult[WeiboSearchData], error) {
	return runTyped[WeiboSearchData](ctx, n.client, "weibo.search", input, opts...)
}

// UserPosts calls Weibo User Posts (slug "weibo.user_posts").
//
// List public posts from a Weibo user with normalized author and engagement data.
func (n *WeiboNamespace) UserPosts(ctx context.Context, input WeiboUserPostsInput, opts ...RequestOption) (*RunResult[WeiboUserPostsData], error) {
	return runTyped[WeiboUserPostsData](ctx, n.client, "weibo.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for Weibo User Posts (slug "weibo.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List public posts from a Weibo user with normalized author and engagement data.
func (n *WeiboNamespace) IterUserPosts(ctx context.Context, input WeiboUserPostsInput, opts ...RequestOption) *Paginator[WeiboUserPostsPost, WeiboUserPostsData] {
	return newPaginator[WeiboUserPostsPost, WeiboUserPostsData](n.client, "weibo.user_posts", input, "posts", "nextCursor", opts...)
}
