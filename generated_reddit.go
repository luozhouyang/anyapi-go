// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// RedditAvatarInput is the request body for Reddit Avatar (reddit.avatar).
type RedditAvatarInput struct {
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
	// Username: Reddit username, without the u/ prefix. Example: "spez".
	Username string `json:"username"`
}

// RedditAvatarData is the data payload for Reddit Avatar (reddit.avatar).
type RedditAvatarData struct {
	// AvatarURL: URL of the profile avatar image, with sizing and signing query params stripped. Populated whenever the provider has data for the entity.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CommentKarma: Karma earned from comments. Populated whenever the provider has data for the entity.
	CommentKarma *int64 `json:"commentKarma,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Reddit account ID (base-36, without the t2_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Karma: Total karma across the account, as Reddit reports it. The postKarma and commentKarma fields below are the split it is composed of. Populated whenever the provider has data for the entity.
	Karma *int64 `json:"karma,omitempty"`
	// PostKarma: Karma earned from posts. Populated whenever the provider has data for the entity.
	PostKarma *int64 `json:"postKarma,omitempty"`
	// ProfileURL: Absolute reddit.com URL of the profile page. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Username: Account username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// RedditCommentInput is the request body for Reddit Comment (reddit.comment).
type RedditCommentInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `parentId` or `postId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Reddit comment permalink, e.g. "https://www.reddit.com/r/pics/comments/1xwxo1e/comment/19sogasefdc5g/".
	URL string `json:"url"`
}

// RedditCommentData is the data payload for Reddit Comment (reddit.comment).
type RedditCommentData struct {
	// Author: Commenter's username. Null or [deleted] when the account is gone. Populated whenever the provider has data for the entity.
	Author *string `json:"author"`
	// Body: Comment text. Populated whenever the provider has data for the entity.
	Body string `json:"body"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Comment ID (without the t1_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ParentID: ID of the comment this one replies to; null for a top-level comment or when this source does not report it.
	ParentID *string `json:"parentId,omitempty"`
	// PostID: ID of the post the comment is on (without t3_). Null when this source does not report it.
	PostID *string `json:"postId,omitempty"`
	// PostTitle: Title of the post the comment is on. Null when this source does not report it.
	PostTitle *string `json:"postTitle,omitempty"`
	// Score: Score (upvotes minus downvotes) as Reddit shows it.
	Score *int64 `json:"score,omitempty"`
	// Subreddit: Subreddit name, without r/.
	Subreddit *string `json:"subreddit,omitempty"`
	// URL: The comment's permalink. Null when this source does not report it.
	URL *string `json:"url,omitempty"`
}

// RedditCommentRepliesInput is the request body for Reddit Comment Replies (reddit.comment_replies).
type RedditCommentRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: nextCursor from a previous response, for the rest of the replies.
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
	// URL: Reddit comment permalink, e.g. "https://www.reddit.com/r/IAmA/comments/z1c9z/comment/c60qyyu/". The classic form with the post's title slug (/comments/<post>/<slug>/<comment>/) works too.
	URL string `json:"url"`
}

// RedditCommentRepliesData is the data payload for Reddit Comment Replies (reddit.comment_replies).
type RedditCommentRepliesData struct {
	// NextCursor: Opaque cursor for the rest of the replies, or null when every reply under the comment has been returned. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Replies: Every reply under the comment, breadth first: the comment's direct replies in Reddit's order, then their replies, and so on down. An empty list means the comment has no replies. Populated whenever the provider has data for the entity.
	Replies []RedditCommentRepliesReplie `json:"replies"`
}

// RedditCommentRepliesReplie is a generated object type.
type RedditCommentRepliesReplie struct {
	// Author: Commenter's username. Null or [deleted] when the account is gone. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// Body: Comment text. Populated whenever the provider has data for the entity.
	Body string `json:"body"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Depth: How deep the reply sits under the requested comment: 1 for a direct reply, 2 for a reply to one, and so on.
	Depth *int64 `json:"depth,omitempty"`
	// ID: Comment ID (without the t1_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ParentID: ID of the comment this one replies to: the requested comment for a direct reply.
	ParentID *string `json:"parentId,omitempty"`
	// Score: Score (upvotes minus downvotes) as Reddit shows it.
	Score *int64 `json:"score,omitempty"`
	// URL: The comment's permalink. Null when this source does not report it.
	URL *string `json:"url,omitempty"`
}

// RedditPopularPostsInput is the request body for Reddit Popular Feeds (reddit.popular_posts).
type RedditPopularPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Feed: Which Reddit feed: popular (r/popular), the only one served.
	Feed *string `json:"feed,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Sort order, as on Reddit: hot (the default), new, top, rising or controversial.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: Time window for top and controversial: hour, day, week, month, year or all.
	Timeframe *string `json:"timeframe,omitempty"`
}

// RedditPopularPostsData is the data payload for Reddit Popular Feeds (reddit.popular_posts).
type RedditPopularPostsData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of posts, about 25, in the feed's order. Populated whenever the provider has data for the entity.
	Posts []RedditPopularPostsPost `json:"posts"`
}

// RedditPopularPostsPost is a generated object type.
type RedditPopularPostsPost struct {
	// Author: Poster's username. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Post ID (without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// NumComments: Comment count.
	NumComments *int64 `json:"numComments,omitempty"`
	// Permalink: Path of the post on reddit.com, e.g. /r/comics/comments/1yf88d5/not_like_this/. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Score as Reddit shows it.
	Score *int64 `json:"score,omitempty"`
	// Selftext: Text of a text post. Null or empty for a link, image or video post.
	Selftext *string `json:"selftext,omitempty"`
	// Subreddit: Subreddit name, without r/. Populated whenever the provider has data for the entity.
	Subreddit string `json:"subreddit"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: The link the post points to: the external page, image or video, or the post itself for a text post.
	URL *string `json:"url,omitempty"`
}

// RedditPostInput is the request body for Reddit Post (reddit.post).
type RedditPostInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Reddit post ID, as reddit.search_comments and reddit.search return it in postId or id, with or without the t3_ prefix, e.g. "z1c9z". Use it when you have the ID and no URL. Send url or id.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Subreddit: Subreddit the post is in, without r/, e.g. "IAmA". Optional, used only with id.
	Subreddit *string `json:"subreddit,omitempty"`
	// URL: Reddit post URL on reddit.com, e.g. "https://www.reddit.com/r/IAmA/comments/z1c9z/i_am_barack_obama_president_of_the_united_states/". The /r/<subreddit>/comments/<id>/, /user/<name>/comments/<id>/, /comments/<id>/ and /gallery/<id> forms are accepted. Any other link, such as a share link or a link to another site, is refused as invalid input, with no charge.
	URL *string `json:"url,omitempty"`
}

// RedditPostData is the data payload for Reddit Post (reddit.post).
type RedditPostData struct {
	// Author: Author username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: Reddit account ID of the author, without the t2_ prefix.
	AuthorID *string `json:"authorId,omitempty"`
	// Body: The post's own body text (selftext), as Markdown. Empty for link posts, which carry no body. Populated whenever the provider has data for the entity.
	Body *string `json:"body,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// Domain: Domain the post links to, for example "self.IAmA" for a text post.
	Domain *string `json:"domain,omitempty"`
	// EditedUtc: UTC epoch timestamp in seconds (Unix time) of the last edit. Multiply by 1000 for a JS Date in milliseconds.
	EditedUtc *float64 `json:"editedUtc,omitempty"`
	// ID: Reddit post ID (base-36, without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Preview image for the post, when Reddit generated one. Reddit signs this URL and it is time-limited, so fetch it promptly rather than storing it; the query string carries the signature and must be kept intact. Empty when the post has no preview image.
	Image *string `json:"image,omitempty"`
	// IsArchived: True when Reddit has archived the thread, which blocks new comments and votes. Archiving is a per-community setting, so an old thread is not necessarily archived. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsArchived *bool `json:"isArchived,omitempty"`
	// IsLocked: True when a moderator has locked the thread, which blocks new comments. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsLocked *bool `json:"isLocked,omitempty"`
	// IsNsfw: True when the post is marked NSFW (over 18).
	IsNsfw *bool `json:"isNsfw,omitempty"`
	// NumComments: Total number of comments on the post.
	NumComments int64 `json:"numComments"`
	// Permalink: Canonical reddit.com thread path for the post (e.g. "/r/golang/comments/abc123/..."). Differs from url, which is the destination link. Empty if the upstream omits it. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score int64 `json:"score"`
	// Subreddit: Subreddit name, without the r/ prefix. Populated whenever the provider has data for the entity.
	Subreddit string `json:"subreddit"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpvoteRatio: Fraction of votes that are upvotes, between 0 and 1. Zero when the upstream does not report it.
	UpvoteRatio *float64 `json:"upvoteRatio,omitempty"`
	// URL: The post's destination link: the external URL for a link post, the media URL for an image, gallery or video post, or the thread URL for a text post. A text post that also carries an image may give either its thread URL or the image URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// RedditPostCommentsInput is the request body for Reddit Post Comments (reddit.post_comments).
type RedditPostCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Cursor from a previous response for more comments.
	Cursor *string `json:"cursor,omitempty"`
	// ID: Reddit post ID, as reddit.search_comments and reddit.search return it in postId or id, with or without the t3_ prefix, e.g. "z1c9z". Use it when you have the ID and no URL. Send url or id.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `media`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Subreddit: Subreddit the post is in, without r/, e.g. "IAmA". Optional, used only with id. Send it with id whenever you have it: one source needs the subreddit in the post URL, so an id without it is served by every source but that one.
	Subreddit *string `json:"subreddit,omitempty"`
	// URL: Full Reddit post URL on reddit.com. A gallery link (https://www.reddit.com/gallery/<id>) is read as the post it belongs to, and a relative permalink (/r/<subreddit>/comments/<id>/...) as the same path on https://www.reddit.com.
	URL *string `json:"url,omitempty"`
}

// RedditPostCommentsData is the data payload for Reddit Post Comments (reddit.post_comments).
type RedditPostCommentsData struct {
	// Comments: Populated whenever the provider has data for the entity.
	Comments []RedditPostCommentsComment `json:"comments"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none; null when the serving source does not report attachments.
	Media []RedditPostCommentsMedia `json:"media,omitempty"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Post: The post these comments belong to. Each member is absent when the source that served this request does not report it; null when the source reports none of the post.
	Post *RedditPostCommentsDataPost `json:"post,omitempty"`
}

// RedditPostCommentsComment is a generated object type.
type RedditPostCommentsComment struct {
	// Author: Commenter username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorAvatar: Avatar image of the commenter. Absent when the source that served this request does not report it.
	AuthorAvatar *string `json:"authorAvatar,omitempty"`
	// AuthorID: Reddit account ID of the commenter, without the t2_ prefix. Absent when the source that served this request does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// Body: Comment text, as Markdown. Populated whenever the provider has data for the entity.
	Body string `json:"body"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// EditedUtc: UTC epoch timestamp in seconds (Unix time) of the comment's last edit. Multiply by 1000 for a JS Date in milliseconds. Absent when the comment was never edited or the source that served this request does not report it.
	EditedUtc *float64 `json:"editedUtc,omitempty"`
	// ID: Reddit comment ID (base-36, without the t1_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ParentID: ID of the comment this one replies to (base-36, without the t1_ prefix). Empty for a top-level comment that replies to the post itself.
	ParentID *string `json:"parentId,omitempty"`
	// Score: Net score (upvotes minus downvotes) on the comment at fetch time.
	Score *int64 `json:"score,omitempty"`
	// URL: Permalink to the comment on reddit.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// RedditPostCommentsMedia is a generated object type.
type RedditPostCommentsMedia struct {
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// RedditPostCommentsDataPost is a generated object type.
//
// The post these comments belong to. Each member is absent when the source that served this request does not report it; null when the source reports none of the post.
type RedditPostCommentsDataPost struct {
	// Author: Author username, without the u/ prefix.
	Author *string `json:"author,omitempty"`
	// ID: Reddit post ID (base-36, without the t3_ prefix).
	ID *string `json:"id,omitempty"`
	// NumComments: Total number of comments on the post.
	NumComments *int64 `json:"numComments,omitempty"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score *int64 `json:"score,omitempty"`
	// Title: Post title.
	Title *string `json:"title,omitempty"`
	// URL: The post's thread on reddit.com.
	URL *string `json:"url,omitempty"`
}

// RedditPostTranscriptInput is the request body for Reddit Post Transcript (reddit.post_transcript).
type RedditPostTranscriptInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Optional two-letter language code (defaults to en).
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Reddit post URL or direct v.redd.it video URL to transcribe.
	URL string `json:"url"`
}

// RedditPostTranscriptData is the data payload for Reddit Post Transcript (reddit.post_transcript).
type RedditPostTranscriptData struct {
	// Language: Populated whenever the provider has data for the entity.
	Language string `json:"language"`
	// PostID: Populated whenever the provider has data for the entity.
	PostID                 string `json:"postId"`
	Transcript             string `json:"transcript"`
	TranscriptNotAvailable bool   `json:"transcriptNotAvailable"`
	// URL: Canonical URL of the post the transcript belongs to.
	URL *string `json:"url,omitempty"`
}

// RedditProfileInput is the request body for Reddit Profile (reddit.profile).
type RedditProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `verified`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: Reddit username, without the u/ prefix. Example: "spez".
	Username string `json:"username"`
}

// RedditProfileData is the data payload for Reddit Profile (reddit.profile).
type RedditProfileData struct {
	// AvatarURL: URL of the profile avatar image, with sizing and signing query params stripped. Populated whenever the provider has data for the entity.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: Public profile description text. Populated whenever the provider has data for the entity.
	Bio *string `json:"bio,omitempty"`
	// CommentKarma: Karma earned from comments. Populated whenever the provider has data for the entity.
	CommentKarma *int64 `json:"commentKarma,omitempty"`
	// Comments: Number of comments the account has contributed. Populated whenever the provider has data for the entity.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Profile display title. Reddit defaults it to the username when the account has not set one. Populated whenever the provider has data for the entity.
	DisplayName *string `json:"displayName,omitempty"`
	// Employee: True when the account belongs to a Reddit employee.
	Employee *bool `json:"employee,omitempty"`
	// Followers: Number of profile subscribers. Reddit reports 0 for accounts that do not expose a follower count.
	Followers *int64 `json:"followers,omitempty"`
	// ID: Reddit account ID (base-36, without the t2_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Karma: Total karma across the account, as Reddit reports it. The postKarma and commentKarma fields below are the split it is composed of. Populated whenever the provider has data for the entity.
	Karma *int64 `json:"karma,omitempty"`
	// Nsfw: True when the profile is marked NSFW (over 18).
	Nsfw *bool `json:"nsfw,omitempty"`
	// PostKarma: Karma earned from posts. Populated whenever the provider has data for the entity.
	PostKarma *int64 `json:"postKarma,omitempty"`
	// Posts: Number of posts the account has contributed. Populated whenever the provider has data for the entity.
	Posts *int64 `json:"posts,omitempty"`
	// ProfileURL: Absolute reddit.com URL of the profile page. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Trophies: Number of trophies unlocked in the account's trophy case. Populated whenever the provider has data for the entity.
	Trophies *int64 `json:"trophies,omitempty"`
	// Username: Account username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the account is verified by Reddit. Null when the serving source does not report it.
	Verified *bool `json:"verified,omitempty"`
}

// RedditSearchInput is the request body for Reddit Search (reddit.search).
type RedditSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of results. Include `nextCursor` in requireFields on the first request to make sure a source that supports pagination serves it.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Free-text search across all of Reddit. The words are searched exactly as given: Reddit's default spelling correction is not applied. Reddit's field operators are supported inside the string: subreddit:<name> to scope to one subreddit, author:<user>, title:<text>, selftext:<text>, self:yes|no, nsfw:yes|no, and boolean AND/OR/NOT. To restrict to a single subreddit you can use subreddit:<name> here, or use the reddit.subreddit_posts SKU for a plain subreddit listing.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor` or `media`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Name `nextCursor` only if you will fetch more than the first page: when you leave it out, a cheaper source that cannot paginate may serve the request, and its nextCursor is null, so there is no next page to ask for. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result sort order.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: Time window for results.
	Timeframe *string `json:"timeframe,omitempty"`
}

// RedditSearchData is the data payload for Reddit Search (reddit.search).
type RedditSearchData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []RedditSearchPost `json:"posts"`
}

// RedditSearchPost is a generated object type.
type RedditSearchPost struct {
	// Author: Author username, without the u/ prefix. Empty when the upstream omits it.
	Author string `json:"author"`
	// AuthorAvatar: Avatar image of the post's author. Absent when the source that served this request does not report it.
	AuthorAvatar *string `json:"authorAvatar,omitempty"`
	// AuthorID: Reddit account ID of the author, without the t2_ prefix.
	AuthorID *string `json:"authorId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// EditedUtc: UTC epoch timestamp in seconds (Unix time) of the post's last edit. Multiply by 1000 for a JS Date in milliseconds. Absent when the post was never edited or the source that served this request does not report it.
	EditedUtc *float64 `json:"editedUtc,omitempty"`
	// Flair: The post's flair label as the community shows it, for example "Discussion". A flair with an emoji carries the emoji's code, as in ":hardware: Need Help!". Absent when the post has no flair or the source that served this request does not report it.
	Flair *string `json:"flair,omitempty"`
	// ID: Reddit post ID (base-36, without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsArchived: True when Reddit has archived the thread, which blocks new comments and votes. Archiving is a per-community setting, so an old thread is not necessarily archived. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsArchived *bool `json:"isArchived,omitempty"`
	// IsLocked: True when a moderator has locked the thread, which blocks new comments. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsLocked *bool `json:"isLocked,omitempty"`
	// Language: Language code Reddit detected for the post, for example "en". Absent when the source that served this request does not report it.
	Language *string `json:"language,omitempty"`
	// Media: Photo, video, and GIF attachments on the post: one photo per gallery image, at full size where the source gives it, and a video's playable file in videoUrl. Empty when the post has none.
	Media []RedditSearchPostMedia `json:"media,omitempty"`
	// Nsfw: Whether the post is marked not-safe-for-work.
	Nsfw *bool `json:"nsfw,omitempty"`
	// NumComments: Total number of comments on the post.
	NumComments int64 `json:"numComments"`
	// Permalink: Canonical reddit.com thread path for the post (e.g. "/r/golang/comments/abc123/..."). Differs from url, which is the destination link. Empty if the upstream omits it. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score int64 `json:"score"`
	// Selftext: Body text the author wrote: Reddit Markdown, or plain text with the formatting lost, depending on the source. A link, image, video or gallery post can carry body text too. Empty when the post has none, and on a crosspost, which has no body of its own; some sources return it empty on every post that is not a text post, and some give a crosspost the original post's body.
	Selftext *string `json:"selftext,omitempty"`
	// Subreddit: Subreddit name, without the r/ prefix. Populated whenever the provider has data for the entity.
	Subreddit string `json:"subreddit"`
	// SubredditSubscribers: Number of members of the subreddit the post is in, at fetch time. Absent when the source that served this request does not report it.
	SubredditSubscribers *int64 `json:"subredditSubscribers,omitempty"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpvoteRatio: Share of votes on the post that are upvotes, between 0 and 1. Absent when the source that served this request does not report it.
	UpvoteRatio *float64 `json:"upvoteRatio,omitempty"`
	// URL: The post's destination link: the external URL for a link post, the media URL for an image, gallery or video post, or the thread URL for a text post. On a crosspost a source may give the original post's destination, its thread, its media file or its gallery page. Some sources give a video post's thread URL instead of its v.redd.it link. A text post that also carries an image may give either its thread URL or the image URL. permalink always holds this post's own thread. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// RedditSearchPostMedia is a generated object type.
type RedditSearchPostMedia struct {
	// DurationSeconds: Length of a video item in seconds. Absent on photos and GIFs, and when the source that served this request does not report it.
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	Height          *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// RedditSearchCommentsInput is the request body for Reddit Comment Search (reddit.search_comments).
type RedditSearchCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Words to search for in comments, e.g. "coffee".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RedditSearchCommentsData is the data payload for Reddit Comment Search (reddit.search_comments).
type RedditSearchCommentsData struct {
	// Comments: One page of matching comments, best match first. Populated whenever the provider has data for the entity.
	Comments []RedditSearchCommentsComment `json:"comments"`
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// RedditSearchCommentsComment is a generated object type.
type RedditSearchCommentsComment struct {
	// Author: Commenter's username. Null or [deleted] when the account is gone. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// Body: Comment text. Populated whenever the provider has data for the entity.
	Body string `json:"body"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Comment ID (without the t1_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// PostID: ID of the post the comment is on (without t3_). Null when this source does not report it.
	PostID *string `json:"postId,omitempty"`
	// PostTitle: Title of the post the comment is on. Null when this source does not report it.
	PostTitle *string `json:"postTitle,omitempty"`
	// PostURL: Link to the post the comment is on, with its subreddit, ready to pass as url to reddit.post or reddit.post_comments. Null when this source does not report it.
	PostURL *string `json:"postUrl,omitempty"`
	// Score: Score (upvotes minus downvotes) as Reddit shows it.
	Score *int64 `json:"score,omitempty"`
	// Subreddit: Subreddit name, without r/.
	Subreddit *string `json:"subreddit,omitempty"`
	// URL: The comment's permalink. Null when this source does not report it.
	URL *string `json:"url,omitempty"`
}

// RedditSearchUsersInput is the request body for Reddit User Search (reddit.search_users).
type RedditSearchUsersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Words to match against usernames, e.g. "coffee".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `description`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RedditSearchUsersData is the data payload for Reddit User Search (reddit.search_users).
type RedditSearchUsersData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Users: One page of matching accounts, best match first. Populated whenever the provider has data for the entity.
	Users []RedditSearchUsersUser `json:"users"`
}

// RedditSearchUsersUser is a generated object type.
type RedditSearchUsersUser struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the account was created.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Profile description. Null when empty or the source does not report it.
	Description *string `json:"description,omitempty"`
	// ID: Account ID (without the t2_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Avatar image URL.
	Image *string `json:"image,omitempty"`
	// Karma: Total karma, as Reddit's profile API reports it. Null when the source does not report it.
	Karma *int64 `json:"karma,omitempty"`
	// URL: Profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Username, without u/. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// RedditSubredditDetailsInput is the request body for Reddit Subreddit Details (reddit.subreddit_details).
type RedditSubredditDetailsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `weeklyActiveUsers` or `advertiserCategory`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a subreddit that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Subreddit: Subreddit name without the r/ prefix. Case-sensitive (e.g. "AskReddit", not "askreddit").
	Subreddit string `json:"subreddit"`
}

// RedditSubredditDetailsData is the data payload for Reddit Subreddit Details (reddit.subreddit_details).
type RedditSubredditDetailsData struct {
	// AdvertiserCategory: Reddit advertiser category for the subreddit, or null when the serving source does not publish it.
	AdvertiserCategory *string `json:"advertiserCategory"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Description: Subreddit description text. Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// IconURL: URL of the subreddit icon. Populated whenever the provider has data for the entity.
	IconURL string `json:"iconUrl"`
	// ID: Reddit fullname, e.g. "t5_2qh1i". Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Name: Subreddit name (without the r/ prefix). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// WeeklyActiveUsers: Number of users active in the past week, or null when the serving source does not publish it.
	WeeklyActiveUsers *int64 `json:"weeklyActiveUsers"`
}

// RedditSubredditPostsInput is the request body for Reddit Subreddit Posts (reddit.subreddit_posts).
type RedditSubredditPostsInput struct {
	// After: Legacy pagination alias. Prefer `cursor`; omit both fields for the first page.
	After *string `json:"after,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's `nextCursor`; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Page size to ask for (up to 100). Some sources honor it; others always return their whole page of about 25 posts. A page is never trimmed after the call, so pass nextCursor back as cursor to continue exactly where this response ended.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isArchived`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Listing sort order.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Subreddit: Subreddit name without the leading r/ (e.g. "golang").
	Subreddit string `json:"subreddit"`
	// Timeframe: Time window, applied when sort is "top" (e.g. "year" for the year's top posts). Ignored for hot/new. Omit to default to the current day for top.
	Timeframe *string `json:"timeframe,omitempty"`
}

// RedditSubredditPostsData is the data payload for Reddit Subreddit Posts (reddit.subreddit_posts).
type RedditSubredditPostsData struct {
	// NextCursor: Cursor for the next page of results; pass it back as the `cursor` input to fetch the following page. Null when there are no more results.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []RedditSubredditPostsPost `json:"posts"`
}

// RedditSubredditPostsPost is a generated object type.
type RedditSubredditPostsPost struct {
	// Author: Author username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorAvatar: Avatar image of the post's author. Absent when the source that served this request does not report it.
	AuthorAvatar *string `json:"authorAvatar,omitempty"`
	// AuthorID: Reddit account ID of the author, without the t2_ prefix.
	AuthorID *string `json:"authorId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// EditedUtc: UTC epoch timestamp in seconds (Unix time) of the post's last edit. Multiply by 1000 for a JS Date in milliseconds. Absent when the post was never edited or the source that served this request does not report it.
	EditedUtc *float64 `json:"editedUtc,omitempty"`
	// Flair: The post's flair label as the community shows it, for example "Discussion". A flair with an emoji carries the emoji's code, as in ":hardware: Need Help!". Absent when the post has no flair or the source that served this request does not report it.
	Flair *string `json:"flair,omitempty"`
	// ID: Reddit post ID (base-36, without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsArchived: True when Reddit has archived the thread, which blocks new comments and votes. Archiving is a per-community setting, so an old thread is not necessarily archived. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsArchived *bool `json:"isArchived,omitempty"`
	// IsLocked: True when a moderator has locked the thread, which blocks new comments. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsLocked *bool `json:"isLocked,omitempty"`
	// Language: Language code Reddit detected for the post, for example "en". Absent when the source that served this request does not report it.
	Language *string `json:"language,omitempty"`
	// Media: Photo, video, and GIF attachments on the post: one photo per gallery image, at full size where the source gives it, and a video's playable file in videoUrl. Empty when the post has none. Some sources give only an image post's image, with no gallery images or video files; name media in requireFields to be served by a source that gives them. Absent when the source that served this request does not report it.
	Media []RedditSubredditPostsPostMedia `json:"media,omitempty"`
	// Nsfw: Whether the post is marked not-safe-for-work.
	Nsfw *bool `json:"nsfw,omitempty"`
	// NumComments: Total number of comments on the post.
	NumComments int64 `json:"numComments"`
	// Permalink: Canonical reddit.com thread path for the post (e.g. "/r/golang/comments/abc123/..."). Differs from url, which is the destination link. Empty if the upstream omits it. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score int64 `json:"score"`
	// Selftext: Body text the author wrote: Reddit Markdown, or plain text with the formatting lost, depending on the source. A link, image, video or gallery post can carry body text too. Empty when the post has none, and on a crosspost, which has no body of its own; some sources return it empty on every post that is not a text post, and some give a crosspost the original post's body.
	Selftext *string `json:"selftext,omitempty"`
	// ShareCount: Number of times the post was shared. Absent when the source that served this request does not report it.
	ShareCount *int64 `json:"shareCount,omitempty"`
	// Subreddit: Subreddit name, without the r/ prefix. Populated whenever the provider has data for the entity.
	Subreddit string `json:"subreddit"`
	// SubredditSubscribers: Number of members of the subreddit the post is in, at fetch time. Absent when the source that served this request does not report it.
	SubredditSubscribers *int64 `json:"subredditSubscribers,omitempty"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpvoteRatio: Share of votes on the post that are upvotes, between 0 and 1.
	UpvoteRatio *float64 `json:"upvoteRatio,omitempty"`
	// URL: The post's destination link: the external URL for a link post, the media URL for an image, gallery or video post, or the thread URL for a text post. On a crosspost a source may give the original post's destination, its thread, its media file or its gallery page. Some sources give a video post's thread URL instead of its v.redd.it link. A text post that also carries an image may give either its thread URL or the image URL. permalink always holds this post's own thread. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// RedditSubredditPostsPostMedia is a generated object type.
type RedditSubredditPostsPostMedia struct {
	// DurationSeconds: Length of a video item in seconds. Absent on photos and GIFs, and when the source that served this request does not report it.
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	Height          *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// RedditSubredditRulesInput is the request body for Reddit Subreddit Rules (reddit.subreddit_rules).
type RedditSubredditRulesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `kind`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Subreddit: Subreddit name without r/ (e.g. "python"), or its reddit.com link.
	Subreddit string `json:"subreddit"`
}

// RedditSubredditRulesData is the data payload for Reddit Subreddit Rules (reddit.subreddit_rules).
type RedditSubredditRulesData struct {
	// Rules: The subreddit's rules in the order it lists them. Populated whenever the provider has data for the entity.
	Rules []RedditSubredditRulesRule `json:"rules"`
}

// RedditSubredditRulesRule is a generated object type.
type RedditSubredditRulesRule struct {
	// Description: The rule's full explanation. Empty when the subreddit gives none. Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// Kind: What the rule applies to as Reddit labels it: link (posts), comment or all. Null when the source does not report it.
	Kind *string `json:"kind,omitempty"`
	// Title: The rule's short title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// RedditSubredditSearchInput is the request body for Reddit Subreddit Search (reddit.subreddit_search).
type RedditSubredditSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Optional pagination token from a previous response. Include `nextCursor` in requireFields on the first request to make sure a source that supports pagination serves it.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Optional search query to match posts (e.g. 'push ups').
	Query *string `json:"query,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor` or `selftext`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Name `nextCursor` only if you will fetch more than the first page: when you leave it out, a cheaper source that cannot paginate may serve the request, and its nextCursor is null, so there is no next page to ask for. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Optional sort order: relevance, hot, top, new, comments.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Subreddit: Subreddit name without the r/ prefix (e.g. 'Fitness').
	Subreddit string `json:"subreddit"`
	// Timeframe: Optional time filter: all, year, month, week, day, hour.
	Timeframe *string `json:"timeframe,omitempty"`
}

// RedditSubredditSearchData is the data payload for Reddit Subreddit Search (reddit.subreddit_search).
type RedditSubredditSearchData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []RedditSubredditSearchPost `json:"posts"`
}

// RedditSubredditSearchPost is a generated object type.
type RedditSubredditSearchPost struct {
	// Author: Author username, without the u/ prefix. Empty when the upstream omits it.
	Author string `json:"author"`
	// AuthorID: Reddit account ID of the author, without the t2_ prefix.
	AuthorID *string `json:"authorId,omitempty"`
	// CreatedUtc: Post creation time as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Reddit post ID (base-36, without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsArchived: True when Reddit has archived the thread, which blocks new comments and votes. Archiving is a per-community setting, so an old thread is not necessarily archived. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsArchived *bool `json:"isArchived,omitempty"`
	// IsLocked: True when a moderator has locked the thread, which blocks new comments. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsLocked *bool `json:"isLocked,omitempty"`
	// Nsfw: Whether the post is marked NSFW (over 18).
	Nsfw bool `json:"nsfw"`
	// NumComments: Total number of comments on the post.
	NumComments int64 `json:"numComments"`
	// Permalink: Canonical reddit.com thread path for the post (e.g. "/r/golang/comments/abc123/..."). Differs from url, which is the destination link. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score int64 `json:"score"`
	// Selftext: Body text the author wrote: Reddit Markdown, or plain text with the formatting lost, depending on the source. A link, image, video or gallery post can carry body text too. Empty when the post has none, and on a crosspost, which has no body of its own; some sources return it empty on every post that is not a text post, and some give a crosspost the original post's body.
	Selftext *string `json:"selftext,omitempty"`
	// Subreddit: Subreddit name, without the r/ prefix. Populated whenever the provider has data for the entity.
	Subreddit string `json:"subreddit"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: The post's destination link: the external URL for a link post, the media URL for an image, gallery or video post, or the thread URL for a text post. On a crosspost a source may give the original post's destination, its thread, its media file or its gallery page. Some sources give a video post's thread URL instead of its v.redd.it link. A text post that also carries an image may give either its thread URL or the image URL. permalink always holds this post's own thread. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// RedditTrendingPostsInput is the request body for Reddit Trending Posts (reddit.trending_posts).
type RedditTrendingPostsInput struct {
	// After: Pagination cursor from a previous response's nextCursor. Omit for the first page.
	After *string `json:"after,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of trending posts to return (1-100, default 100).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RedditTrendingPostsData is the data payload for Reddit Trending Posts (reddit.trending_posts).
type RedditTrendingPostsData struct {
	// NextCursor: Cursor for the next page; pass it back as after. Null when no more results exist.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []RedditTrendingPostsPost `json:"posts"`
}

// RedditTrendingPostsPost is a generated object type.
type RedditTrendingPostsPost struct {
	// Author: Author username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: Reddit account ID of the author, without the t2_ prefix.
	AuthorID *string `json:"authorId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Domain: Domain the post links to, for example "self.IAmA" for a text post.
	Domain *string `json:"domain,omitempty"`
	// ID: Reddit post ID (base-36, without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsArchived: True when Reddit has archived the thread, which blocks new comments and votes. Archiving is a per-community setting, so an old thread is not necessarily archived. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsArchived *bool `json:"isArchived,omitempty"`
	// IsLocked: True when a moderator has locked the thread, which blocks new comments. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsLocked *bool `json:"isLocked,omitempty"`
	// Nsfw: Whether the post is marked not-safe-for-work.
	Nsfw *bool `json:"nsfw,omitempty"`
	// NumComments: Total number of comments on the post.
	NumComments int64 `json:"numComments"`
	// Permalink: Canonical reddit.com thread path for the post. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score int64 `json:"score"`
	// Selftext: Body text of a self post, as Markdown. Empty on a link post, which has no body.
	Selftext *string `json:"selftext,omitempty"`
	// Subreddit: Subreddit name, without the r/ prefix. Populated whenever the provider has data for the entity.
	Subreddit string `json:"subreddit"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpvoteRatio: Share of votes on the post that are upvotes, between 0 and 1.
	UpvoteRatio *float64 `json:"upvoteRatio,omitempty"`
	// URL: The post's destination link: the external URL for a link post, the media URL for an image, gallery or video post, or the thread URL for a text post. A text post that also carries an image may give either its thread URL or the image URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// RedditTrendingSearchesInput is the request body for Reddit Trending Searches (reddit.trending_searches).
type RedditTrendingSearchesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `url`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RedditTrendingSearchesData is the data payload for Reddit Trending Searches (reddit.trending_searches).
type RedditTrendingSearchesData struct {
	// Searches: Trending searches, top first. Populated whenever the provider has data for the entity.
	Searches []RedditTrendingSearchesSearche `json:"searches"`
}

// RedditTrendingSearchesSearche is a generated object type.
type RedditTrendingSearchesSearche struct {
	// Query: The trending search phrase. Populated whenever the provider has data for the entity.
	Query string `json:"query"`
	// URL: Link to Reddit's results for the phrase. Null when the source does not report it.
	URL *string `json:"url,omitempty"`
}

// RedditUserCommentsInput is the request body for Reddit User Comments (reddit.user_comments).
type RedditUserCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it back to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Page size to ask for (up to 100, default 100). Some sources honor it; others always return their whole page of about 25 comments. A page is never trimmed after the call, so pass nextCursor back as cursor to continue exactly where this response ended.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Sort order for the user's comments. Defaults to new (most recent first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: Reddit username, without the u/ prefix. Example: "spez".
	Username string `json:"username"`
}

// RedditUserCommentsData is the data payload for Reddit User Comments (reddit.user_comments).
type RedditUserCommentsData struct {
	// Comments: The user's comments in feed order (newest first by default). Each item carries the comment text, which may be truncated to a preview, plus the parent post it was made on; there is no per-comment permalink available from this endpoint. Populated whenever the provider has data for the entity.
	Comments []RedditUserCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of this user's comments; pass it back as the `cursor` input to fetch the following page. Null when there are no more pages.
	NextCursor *string `json:"nextCursor"`
}

// RedditUserCommentsComment is a generated object type.
type RedditUserCommentsComment struct {
	// Author: Commenter username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// BodyPreview: The comment text. Depending on the source it is either the full comment body in Markdown or a plain-text preview truncated to roughly 300 characters, cut mid-word. It is empty on the occasional comment for which the upstream returns no text at all. For guaranteed full comment bodies and comment permalinks, use the reddit.post_comments SKU against the parent post.
	BodyPreview *string `json:"bodyPreview,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Reddit comment ID (base-36, without the t1_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// PostID: Reddit post ID of the thread the comment was made on (base-36, without the t3_ prefix). Pass it to reddit.post or reddit.post_comments for the full thread. Populated whenever the provider has data for the entity.
	PostID *string `json:"postId,omitempty"`
	// PostTitle: Title of the thread the comment was made on. Populated whenever the provider has data for the entity.
	PostTitle *string `json:"postTitle,omitempty"`
	// Score: Net score (upvotes minus downvotes) on the comment at fetch time.
	Score *int64 `json:"score,omitempty"`
	// Subreddit: Subreddit name of the parent thread, without the r/ prefix. Empty when the comment is on a post hosted on a user's own profile (r/u_<name>), which has no subreddit.
	Subreddit *string `json:"subreddit,omitempty"`
}

// RedditUserPostsInput is the request body for Reddit User Posts (reddit.user_posts).
type RedditUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it back to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isArchived` or `isLocked`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Sort order for the user's posts. Defaults to new (most recent first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: Reddit username without the leading u/ prefix (e.g. "spez").
	Username string `json:"username"`
}

// RedditUserPostsData is the data payload for Reddit User Posts (reddit.user_posts).
type RedditUserPostsData struct {
	// NextCursor: Opaque cursor for the next page of this user's posts; pass it back as the `cursor` input to fetch the following page. Null when there are no more pages.
	NextCursor *string `json:"nextCursor"`
	// Posts: The user's posts in feed order. Posts hosted on the user's own profile (r/u_<name>) are included and carry an empty subreddit. Populated whenever the provider has data for the entity.
	Posts []RedditUserPostsPost `json:"posts"`
}

// RedditUserPostsPost is a generated object type.
type RedditUserPostsPost struct {
	// Author: Author username, without the u/ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: Reddit account ID of the author, without the t2_ prefix.
	AuthorID *string `json:"authorId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Reddit post ID (base-36, without the t3_ prefix). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsArchived: True when Reddit has archived the thread, which blocks new comments and votes. Archiving is a per-community setting, so an old thread is not necessarily archived. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsArchived *bool `json:"isArchived,omitempty"`
	// IsLocked: True when a moderator has locked the thread, which blocks new comments. Absent when the source that served this request does not report it, which means unknown rather than false.
	IsLocked *bool `json:"isLocked,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []RedditUserPostsPostMedia `json:"media,omitempty"`
	// Nsfw: Whether the post is marked not-safe-for-work.
	Nsfw *bool `json:"nsfw,omitempty"`
	// NumComments: Total number of comments on the post.
	NumComments *int64 `json:"numComments,omitempty"`
	// Permalink: Canonical reddit.com thread path for the post (e.g. "/r/golang/comments/abc123/..."). Differs from url, which is the destination link. Empty if the upstream omits it. Populated whenever the provider has data for the entity.
	Permalink string `json:"permalink"`
	// Score: Net score (upvotes minus downvotes) at fetch time.
	Score *int64 `json:"score,omitempty"`
	// Selftext: Body text the author wrote: Reddit Markdown, or plain text with the formatting lost, depending on the source. A link, image, video or gallery post can carry body text too. Empty when the post has none, and on a crosspost, which has no body of its own; some sources return it empty on every post that is not a text post, and some give a crosspost the original post's body.
	Selftext *string `json:"selftext,omitempty"`
	// Subreddit: Subreddit name, without the r/ prefix. Populated whenever the provider has data for the entity.
	Subreddit *string `json:"subreddit,omitempty"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpvoteRatio: Share of votes on the post that are upvotes, between 0 and 1.
	UpvoteRatio *float64 `json:"upvoteRatio,omitempty"`
	// URL: The post's destination link: the external URL for a link post, the media URL for an image, gallery or video post, or the thread URL for a text post. On a crosspost a source may give the original post's destination, its thread, its media file or its gallery page. Some sources give a video post's thread URL instead of its v.redd.it link. A text post that also carries an image may give either its thread URL or the image URL. permalink always holds this post's own thread. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// RedditUserPostsPostMedia is a generated object type.
type RedditUserPostsPostMedia struct {
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif, or null when the serving source wraps a thumbnail it cannot classify.
	Type *string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// RedditNamespace exposes typed methods for the reddit platform.
type RedditNamespace struct {
	client *Client
}

// Avatar calls Reddit Avatar (slug "reddit.avatar").
//
// Get a Reddit user's profile picture URL, karma, and account age by username. The cheapest Reddit user lookup; use reddit.profile for bio, trophies, and post and comment counts.
func (n *RedditNamespace) Avatar(ctx context.Context, input RedditAvatarInput, opts ...RequestOption) (*RunResult[RedditAvatarData], error) {
	return runTyped[RedditAvatarData](ctx, n.client, "reddit.avatar", input, opts...)
}

// Comment calls Reddit Comment (slug "reddit.comment").
//
// Get one Reddit comment by its permalink: text, author, score, time, subreddit and the post it is on.
func (n *RedditNamespace) Comment(ctx context.Context, input RedditCommentInput, opts ...RequestOption) (*RunResult[RedditCommentData], error) {
	return runTyped[RedditCommentData](ctx, n.client, "reddit.comment", input, opts...)
}

// CommentReplies calls Reddit Comment Replies (slug "reddit.comment_replies").
//
// List the replies under one Reddit comment, by the comment's permalink: text, author, score, time and depth.
func (n *RedditNamespace) CommentReplies(ctx context.Context, input RedditCommentRepliesInput, opts ...RequestOption) (*RunResult[RedditCommentRepliesData], error) {
	return runTyped[RedditCommentRepliesData](ctx, n.client, "reddit.comment_replies", input, opts...)
}

// IterCommentReplies iterates items across pages for Reddit Comment Replies (slug "reddit.comment_replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the replies under one Reddit comment, by the comment's permalink: text, author, score, time and depth.
func (n *RedditNamespace) IterCommentReplies(ctx context.Context, input RedditCommentRepliesInput, opts ...RequestOption) *Paginator[RedditCommentRepliesReplie, RedditCommentRepliesData] {
	return newPaginator[RedditCommentRepliesReplie, RedditCommentRepliesData](n.client, "reddit.comment_replies", input, "replies", "nextCursor", opts...)
}

// PopularPosts calls Reddit Popular Feeds (slug "reddit.popular_posts").
//
// List posts from r/popular, Reddit's own feed, sorted hot, new, top, rising or controversial.
func (n *RedditNamespace) PopularPosts(ctx context.Context, input RedditPopularPostsInput, opts ...RequestOption) (*RunResult[RedditPopularPostsData], error) {
	return runTyped[RedditPopularPostsData](ctx, n.client, "reddit.popular_posts", input, opts...)
}

// IterPopularPosts iterates items across pages for Reddit Popular Feeds (slug "reddit.popular_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List posts from r/popular, Reddit's own feed, sorted hot, new, top, rising or controversial.
func (n *RedditNamespace) IterPopularPosts(ctx context.Context, input RedditPopularPostsInput, opts ...RequestOption) *Paginator[RedditPopularPostsPost, RedditPopularPostsData] {
	return newPaginator[RedditPopularPostsPost, RedditPopularPostsData](n.client, "reddit.popular_posts", input, "posts", "nextCursor", opts...)
}

// Post calls Reddit Post (slug "reddit.post").
//
// Fetch a single Reddit post by URL, including its full body text, score, comment count, upvote ratio, and subreddit, as normalized JSON.
func (n *RedditNamespace) Post(ctx context.Context, input RedditPostInput, opts ...RequestOption) (*RunResult[RedditPostData], error) {
	return runTyped[RedditPostData](ctx, n.client, "reddit.post", input, opts...)
}

// PostComments calls Reddit Post Comments (slug "reddit.post_comments").
//
// List the comments on a Reddit post by URL (author, body, score, timestamp, parent comment), page by page. Pages go through the post's top-level comments in Reddit's order, and nextCursor is null only once every top-level comment has been returned. Some replies may come inline, carrying the parentId of the comment they answer; for all replies under a comment, use reddit.comment_replies.
func (n *RedditNamespace) PostComments(ctx context.Context, input RedditPostCommentsInput, opts ...RequestOption) (*RunResult[RedditPostCommentsData], error) {
	return runTyped[RedditPostCommentsData](ctx, n.client, "reddit.post_comments", input, opts...)
}

// IterPostComments iterates items across pages for Reddit Post Comments (slug "reddit.post_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the comments on a Reddit post by URL (author, body, score, timestamp, parent comment), page by page. Pages go through the post's top-level comments in Reddit's order, and nextCursor is null only once every top-level comment has been returned. Some replies may come inline, carrying the parentId of the comment they answer; for all replies under a comment, use reddit.comment_replies.
func (n *RedditNamespace) IterPostComments(ctx context.Context, input RedditPostCommentsInput, opts ...RequestOption) *Paginator[RedditPostCommentsComment, RedditPostCommentsData] {
	return newPaginator[RedditPostCommentsComment, RedditPostCommentsData](n.client, "reddit.post_comments", input, "comments", "nextCursor", opts...)
}

// PostTranscript calls Reddit Post Transcript (slug "reddit.post_transcript").
//
// Extract the spoken transcript from a Reddit video post by URL.
func (n *RedditNamespace) PostTranscript(ctx context.Context, input RedditPostTranscriptInput, opts ...RequestOption) (*RunResult[RedditPostTranscriptData], error) {
	return runTyped[RedditPostTranscriptData](ctx, n.client, "reddit.post_transcript", input, opts...)
}

// Profile calls Reddit Profile (slug "reddit.profile").
//
// Fetch a Reddit user's public profile (karma split, post and comment counts, bio, avatar, account age) by username.
func (n *RedditNamespace) Profile(ctx context.Context, input RedditProfileInput, opts ...RequestOption) (*RunResult[RedditProfileData], error) {
	return runTyped[RedditProfileData](ctx, n.client, "reddit.profile", input, opts...)
}

// Search calls Reddit Search (slug "reddit.search").
//
// Search Reddit posts across all subreddits by query.
func (n *RedditNamespace) Search(ctx context.Context, input RedditSearchInput, opts ...RequestOption) (*RunResult[RedditSearchData], error) {
	return runTyped[RedditSearchData](ctx, n.client, "reddit.search", input, opts...)
}

// IterSearch iterates items across pages for Reddit Search (slug "reddit.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Reddit posts across all subreddits by query.
func (n *RedditNamespace) IterSearch(ctx context.Context, input RedditSearchInput, opts ...RequestOption) *Paginator[RedditSearchPost, RedditSearchData] {
	return newPaginator[RedditSearchPost, RedditSearchData](n.client, "reddit.search", input, "posts", "nextCursor", opts...)
}

// SearchComments calls Reddit Comment Search (slug "reddit.search_comments").
//
// Search Reddit comments across all subreddits by keyword: text, author, score, time, subreddit and the post each is on.
func (n *RedditNamespace) SearchComments(ctx context.Context, input RedditSearchCommentsInput, opts ...RequestOption) (*RunResult[RedditSearchCommentsData], error) {
	return runTyped[RedditSearchCommentsData](ctx, n.client, "reddit.search_comments", input, opts...)
}

// IterSearchComments iterates items across pages for Reddit Comment Search (slug "reddit.search_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Reddit comments across all subreddits by keyword: text, author, score, time, subreddit and the post each is on.
func (n *RedditNamespace) IterSearchComments(ctx context.Context, input RedditSearchCommentsInput, opts ...RequestOption) *Paginator[RedditSearchCommentsComment, RedditSearchCommentsData] {
	return newPaginator[RedditSearchCommentsComment, RedditSearchCommentsData](n.client, "reddit.search_comments", input, "comments", "nextCursor", opts...)
}

// SearchUsers calls Reddit User Search (slug "reddit.search_users").
//
// Search Reddit accounts by keyword: username, profile link, karma, account age and avatar.
func (n *RedditNamespace) SearchUsers(ctx context.Context, input RedditSearchUsersInput, opts ...RequestOption) (*RunResult[RedditSearchUsersData], error) {
	return runTyped[RedditSearchUsersData](ctx, n.client, "reddit.search_users", input, opts...)
}

// IterSearchUsers iterates items across pages for Reddit User Search (slug "reddit.search_users").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Reddit accounts by keyword: username, profile link, karma, account age and avatar.
func (n *RedditNamespace) IterSearchUsers(ctx context.Context, input RedditSearchUsersInput, opts ...RequestOption) *Paginator[RedditSearchUsersUser, RedditSearchUsersData] {
	return newPaginator[RedditSearchUsersUser, RedditSearchUsersData](n.client, "reddit.search_users", input, "users", "nextCursor", opts...)
}

// SubredditDetails calls Reddit Subreddit Details (slug "reddit.subreddit_details").
//
// Fetch a subreddit's metadata (weekly active users, description, and category).
func (n *RedditNamespace) SubredditDetails(ctx context.Context, input RedditSubredditDetailsInput, opts ...RequestOption) (*RunResult[RedditSubredditDetailsData], error) {
	return runTyped[RedditSubredditDetailsData](ctx, n.client, "reddit.subreddit_details", input, opts...)
}

// SubredditPosts calls Reddit Subreddit Posts (slug "reddit.subreddit_posts").
//
// Fetch posts from a subreddit listing (hot, new, or top).
func (n *RedditNamespace) SubredditPosts(ctx context.Context, input RedditSubredditPostsInput, opts ...RequestOption) (*RunResult[RedditSubredditPostsData], error) {
	return runTyped[RedditSubredditPostsData](ctx, n.client, "reddit.subreddit_posts", input, opts...)
}

// IterSubredditPosts iterates items across pages for Reddit Subreddit Posts (slug "reddit.subreddit_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch posts from a subreddit listing (hot, new, or top).
func (n *RedditNamespace) IterSubredditPosts(ctx context.Context, input RedditSubredditPostsInput, opts ...RequestOption) *Paginator[RedditSubredditPostsPost, RedditSubredditPostsData] {
	return newPaginator[RedditSubredditPostsPost, RedditSubredditPostsData](n.client, "reddit.subreddit_posts", input, "posts", "nextCursor", opts...)
}

// SubredditRules calls Reddit Subreddit Rules (slug "reddit.subreddit_rules").
//
// Get a subreddit's posting rules by name: each rule's title, full explanation and whether it covers posts or comments.
func (n *RedditNamespace) SubredditRules(ctx context.Context, input RedditSubredditRulesInput, opts ...RequestOption) (*RunResult[RedditSubredditRulesData], error) {
	return runTyped[RedditSubredditRulesData](ctx, n.client, "reddit.subreddit_rules", input, opts...)
}

// SubredditSearch calls Reddit Subreddit Search (slug "reddit.subreddit_search").
//
// Search posts within a single subreddit by query, sort, and timeframe.
func (n *RedditNamespace) SubredditSearch(ctx context.Context, input RedditSubredditSearchInput, opts ...RequestOption) (*RunResult[RedditSubredditSearchData], error) {
	return runTyped[RedditSubredditSearchData](ctx, n.client, "reddit.subreddit_search", input, opts...)
}

// IterSubredditSearch iterates items across pages for Reddit Subreddit Search (slug "reddit.subreddit_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search posts within a single subreddit by query, sort, and timeframe.
func (n *RedditNamespace) IterSubredditSearch(ctx context.Context, input RedditSubredditSearchInput, opts ...RequestOption) *Paginator[RedditSubredditSearchPost, RedditSubredditSearchData] {
	return newPaginator[RedditSubredditSearchPost, RedditSubredditSearchData](n.client, "reddit.subreddit_search", input, "posts", "nextCursor", opts...)
}

// TrendingPosts calls Reddit Trending Posts (slug "reddit.trending_posts").
//
// Get currently trending Reddit posts across all subreddits with stable cursor pagination.
func (n *RedditNamespace) TrendingPosts(ctx context.Context, input RedditTrendingPostsInput, opts ...RequestOption) (*RunResult[RedditTrendingPostsData], error) {
	return runTyped[RedditTrendingPostsData](ctx, n.client, "reddit.trending_posts", input, opts...)
}

// TrendingSearches calls Reddit Trending Searches (slug "reddit.trending_searches").
//
// Get the searches trending on Reddit right now, as shown under Reddit's search box.
func (n *RedditNamespace) TrendingSearches(ctx context.Context, input RedditTrendingSearchesInput, opts ...RequestOption) (*RunResult[RedditTrendingSearchesData], error) {
	return runTyped[RedditTrendingSearchesData](ctx, n.client, "reddit.trending_searches", input, opts...)
}

// UserComments calls Reddit User Comments (slug "reddit.user_comments").
//
// List a Reddit user's comments by username, sorted by new, top, hot, or controversial, with the parent post title and subreddit on every item and cursor pagination. Comment text may be truncated to a roughly 300-character preview, and this endpoint carries no per-comment permalink; use reddit.post_comments for full comment bodies and comment URLs on a given post.
func (n *RedditNamespace) UserComments(ctx context.Context, input RedditUserCommentsInput, opts ...RequestOption) (*RunResult[RedditUserCommentsData], error) {
	return runTyped[RedditUserCommentsData](ctx, n.client, "reddit.user_comments", input, opts...)
}

// IterUserComments iterates items across pages for Reddit User Comments (slug "reddit.user_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Reddit user's comments by username, sorted by new, top, hot, or controversial, with the parent post title and subreddit on every item and cursor pagination. Comment text may be truncated to a roughly 300-character preview, and this endpoint carries no per-comment permalink; use reddit.post_comments for full comment bodies and comment URLs on a given post.
func (n *RedditNamespace) IterUserComments(ctx context.Context, input RedditUserCommentsInput, opts ...RequestOption) *Paginator[RedditUserCommentsComment, RedditUserCommentsData] {
	return newPaginator[RedditUserCommentsComment, RedditUserCommentsData](n.client, "reddit.user_comments", input, "comments", "nextCursor", opts...)
}

// UserPosts calls Reddit User Posts (slug "reddit.user_posts").
//
// List a Reddit user's posts by username, sorted by new, top, hot, or controversial, with cursor pagination.
func (n *RedditNamespace) UserPosts(ctx context.Context, input RedditUserPostsInput, opts ...RequestOption) (*RunResult[RedditUserPostsData], error) {
	return runTyped[RedditUserPostsData](ctx, n.client, "reddit.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for Reddit User Posts (slug "reddit.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Reddit user's posts by username, sorted by new, top, hot, or controversial, with cursor pagination.
func (n *RedditNamespace) IterUserPosts(ctx context.Context, input RedditUserPostsInput, opts ...RequestOption) *Paginator[RedditUserPostsPost, RedditUserPostsData] {
	return newPaginator[RedditUserPostsPost, RedditUserPostsData](n.client, "reddit.user_posts", input, "posts", "nextCursor", opts...)
}
