// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// ThreadsPostInput is the request body for Threads Post (threads.post).
type ThreadsPostInput struct {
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
	// URL: The full URL of the Threads post to fetch (e.g. https://www.threads.com/@zuck/post/C8yKXdRxKqK).
	URL string `json:"url"`
}

// ThreadsPostData is the data payload for Threads Post (threads.post).
type ThreadsPostData struct {
	// Code: Threads post shortcode.
	Code string `json:"code"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// FullName: Display name of the author. Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsVerified: True when the author's account carries a verified badge.
	IsVerified *bool `json:"isVerified,omitempty"`
	// LikeCount: Number of likes on the post.
	LikeCount int64 `json:"likeCount"`
	// ProfilePicURL: Profile picture URL of the author.
	ProfilePicURL *string `json:"profilePicUrl,omitempty"`
	// QuoteCount: Number of quote posts. Null when the source does not report it.
	QuoteCount *int64 `json:"quoteCount"`
	// ReplyCount: Number of replies to the post. Null when the source does not report it.
	ReplyCount *int64 `json:"replyCount"`
	// RepostCount: Number of reposts of the post. Null when the source does not report it.
	RepostCount *int64 `json:"repostCount"`
	// Text: Post text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post.
	URL *string `json:"url,omitempty"`
	// Username: Username of the author. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// ThreadsProfileInput is the request body for Threads Profile (threads.profile).
type ThreadsProfileInput struct {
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
	// Username: The Threads username to look up, without the @ prefix (e.g. zuck).
	Username string `json:"username"`
}

// ThreadsProfileData is the data payload for Threads Profile (threads.profile).
type ThreadsProfileData struct {
	// Biography: Populated whenever the provider has data for the entity.
	Biography     string `json:"biography"`
	FollowerCount int64  `json:"followerCount"`
	// FullName: Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// ID: Populated whenever the provider has data for the entity.
	ID         string `json:"id"`
	IsPrivate  bool   `json:"isPrivate"`
	IsVerified bool   `json:"isVerified"`
	// ProfilePicURL: Populated whenever the provider has data for the entity.
	ProfilePicURL string `json:"profilePicUrl"`
	// Username: Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// ThreadsSearchInput is the request body for Threads Search (threads.search).
type ThreadsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// EndDate: Only return posts published on or before this date, format YYYY-MM-DD (e.g. 2026-08-07). Threads pages backwards in time from here, so narrowing this is how you walk older results.
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword or #hashtag to search public Threads posts for (e.g. Widgetable). A #hashtag can return different posts than the plain word, so if a tag returns nothing, try the word without #. Single words and brand names return the most; quotes around the whole query are removed, since quoted searches return nothing. Search a brand or topic rather than a URL - a query that is only a domain is searched by its name (wander.com is searched as wander).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Only return posts published on or after this date, format YYYY-MM-DD (e.g. 2026-08-01). Without dates, results lean toward popular posts of any age, so set startDate (e.g. a week ago) to get recent posts; there is no sort option.
	StartDate *string `json:"startDate,omitempty"`
}

// ThreadsSearchData is the data payload for Threads Search (threads.search).
type ThreadsSearchData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this source has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: Matching public post records: text, author, engagement counts, timestamp, and URL. Without date filters, results tend to favor popular posts of any age. Use startDate or endDate to narrow the results; neither guarantees newest-first order. Populated whenever the provider has data for the entity.
	Posts []ThreadsSearchPost `json:"posts"`
}

// ThreadsSearchPost is a generated object type.
type ThreadsSearchPost struct {
	// Code: Threads post shortcode.
	Code string `json:"code"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// FullName: Display name of the author. Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsVerified: True when the author's account carries a verified badge.
	IsVerified *bool `json:"isVerified,omitempty"`
	// LikeCount: Number of likes on the post.
	LikeCount int64 `json:"likeCount"`
	// ProfilePicURL: Profile picture URL of the author.
	ProfilePicURL *string `json:"profilePicUrl,omitempty"`
	// QuoteCount: Number of quote posts.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Number of replies to the post.
	ReplyCount int64 `json:"replyCount"`
	// RepostCount: Number of reposts of the post.
	RepostCount int64 `json:"repostCount"`
	// Text: Post text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Username of the author. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// ThreadsSearchUsersInput is the request body for Threads User Search (threads.search_users).
type ThreadsSearchUsersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The name or username to search Threads users for.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ThreadsSearchUsersData is the data payload for Threads User Search (threads.search_users).
type ThreadsSearchUsersData struct {
	// Users: Populated whenever the provider has data for the entity.
	Users []ThreadsSearchUsersUser `json:"users"`
}

// ThreadsSearchUsersUser is a generated object type.
type ThreadsSearchUsersUser struct {
	// FullName: Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// ID: Populated whenever the provider has data for the entity.
	ID         string `json:"id"`
	IsVerified bool   `json:"isVerified"`
	// ProfilePicURL: Populated whenever the provider has data for the entity.
	ProfilePicURL string `json:"profilePicUrl"`
	// Username: Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// ThreadsUserPostsInput is the request body for Threads User Posts (threads.user_posts).
type ThreadsUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: The Threads username to list posts for, without the @ prefix.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ThreadsUserPostsData is the data payload for Threads User Posts (threads.user_posts).
type ThreadsUserPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this source has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of recent public posts (typically 10 to 15). An older pinned post may appear first. Populated whenever the provider has data for the entity.
	Posts []ThreadsUserPostsPost `json:"posts"`
}

// ThreadsUserPostsPost is a generated object type.
type ThreadsUserPostsPost struct {
	// Code: Threads post shortcode.
	Code string `json:"code"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsVerified: True when the author's account carries a verified badge.
	IsVerified *bool `json:"isVerified,omitempty"`
	// LikeCount: Number of likes on the post.
	LikeCount int64 `json:"likeCount"`
	// ProfilePicURL: Profile picture URL of the author.
	ProfilePicURL *string `json:"profilePicUrl,omitempty"`
	// QuoteCount: Number of quote posts.
	QuoteCount int64 `json:"quoteCount"`
	// ReplyCount: Number of replies to the post.
	ReplyCount int64 `json:"replyCount"`
	// RepostCount: Number of reposts of the post.
	RepostCount int64 `json:"repostCount"`
	// Text: Post text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Username of the author. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// ThreadsNamespace exposes typed methods for the threads platform.
type ThreadsNamespace struct {
	client *Client
}

// Post calls Threads Post (slug "threads.post").
//
// Fetch a single Threads post by URL: text, author, engagement counts, and timestamp.
func (n *ThreadsNamespace) Post(ctx context.Context, input ThreadsPostInput, opts ...RequestOption) (*RunResult[ThreadsPostData], error) {
	return runTyped[ThreadsPostData](ctx, n.client, "threads.post", input, opts...)
}

// Profile calls Threads Profile (slug "threads.profile").
//
// Fetch a Threads user's public profile (bio, follower count, verification, profile picture) by username.
func (n *ThreadsNamespace) Profile(ctx context.Context, input ThreadsProfileInput, opts ...RequestOption) (*RunResult[ThreadsProfileData], error) {
	return runTyped[ThreadsProfileData](ctx, n.client, "threads.profile", input, opts...)
}

// Search calls Threads Search (slug "threads.search").
//
// Search public Threads posts by keyword or hashtag and get normalized post records: text, author, and engagement.
func (n *ThreadsNamespace) Search(ctx context.Context, input ThreadsSearchInput, opts ...RequestOption) (*RunResult[ThreadsSearchData], error) {
	return runTyped[ThreadsSearchData](ctx, n.client, "threads.search", input, opts...)
}

// IterSearch iterates items across pages for Threads Search (slug "threads.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Threads posts by keyword or hashtag and get normalized post records: text, author, and engagement.
func (n *ThreadsNamespace) IterSearch(ctx context.Context, input ThreadsSearchInput, opts ...RequestOption) *Paginator[ThreadsSearchPost, ThreadsSearchData] {
	return newPaginator[ThreadsSearchPost, ThreadsSearchData](n.client, "threads.search", input, "posts", "nextCursor", opts...)
}

// SearchUsers calls Threads User Search (slug "threads.search_users").
//
// Search Threads users by name or username and get normalized profile records: username, full name, verification, and picture.
func (n *ThreadsNamespace) SearchUsers(ctx context.Context, input ThreadsSearchUsersInput, opts ...RequestOption) (*RunResult[ThreadsSearchUsersData], error) {
	return runTyped[ThreadsSearchUsersData](ctx, n.client, "threads.search_users", input, opts...)
}

// UserPosts calls Threads User Posts (slug "threads.user_posts").
//
// List a Threads user's recent public posts by username, one page per call (typically 10 to 15): text, engagement counts, and post URLs. Pass nextCursor back as cursor for older posts when it is not null. There is no date filter, and an older pinned post may appear first.
func (n *ThreadsNamespace) UserPosts(ctx context.Context, input ThreadsUserPostsInput, opts ...RequestOption) (*RunResult[ThreadsUserPostsData], error) {
	return runTyped[ThreadsUserPostsData](ctx, n.client, "threads.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for Threads User Posts (slug "threads.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Threads user's recent public posts by username, one page per call (typically 10 to 15): text, engagement counts, and post URLs. Pass nextCursor back as cursor for older posts when it is not null. There is no date filter, and an older pinned post may appear first.
func (n *ThreadsNamespace) IterUserPosts(ctx context.Context, input ThreadsUserPostsInput, opts ...RequestOption) *Paginator[ThreadsUserPostsPost, ThreadsUserPostsData] {
	return newPaginator[ThreadsUserPostsPost, ThreadsUserPostsData](n.client, "threads.user_posts", input, "posts", "nextCursor", opts...)
}
