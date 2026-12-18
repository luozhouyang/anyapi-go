// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// BlueskyFeedPostsInput is the request body for Bluesky Feed Posts (bluesky.feed_posts).
type BlueskyFeedPostsInput struct {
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
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Bluesky feed URL, e.g. "https://bsky.app/profile/did:plc:z72i7hdynmk6r22z27h6tvur/feed/whats-hot", or its at:// URI.
	URL string `json:"url"`
}

// BlueskyFeedPostsData is the data payload for Bluesky Feed Posts (bluesky.feed_posts).
type BlueskyFeedPostsData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of the feed's posts, in the feed's order, up to 100. Populated whenever the provider has data for the entity.
	Posts []BlueskyFeedPostsPost `json:"posts"`
}

// BlueskyFeedPostsPost is a generated object type.
type BlueskyFeedPostsPost struct {
	// AuthorHandle: Author's handle. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Author's DID, their permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorImage: Author's avatar URL. Null when they have none.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name. Null when they have none.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: The post's record key, the last part of its URL. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Quotes: Quote count.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Reply count.
	Replies *int64 `json:"replies,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// Text: Post text. Empty when the post is only media. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// BlueskyFollowersInput is the request body for Bluesky Followers (bluesky.followers).
type BlueskyFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Bluesky handle, e.g. "bsky.app" or "jay.bsky.team", with or without the @, a DID, or a bsky.app profile link.
	Handle string `json:"handle"`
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

// BlueskyFollowersData is the data payload for Bluesky Followers (bluesky.followers).
type BlueskyFollowersData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Users: One page of accounts, newest first. Most sources return up to 100 a page, some 30. Populated whenever the provider has data for the entity.
	Users []BlueskyFollowersUser `json:"users"`
}

// BlueskyFollowersUser is a generated object type.
type BlueskyFollowersUser struct {
	// AvatarURL: Avatar image URL. Null when the account has none.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the account was created. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Profile bio. Null when the account has none or the source does not report it.
	Description *string `json:"description,omitempty"`
	// DisplayName: Display name. Null when the account has none.
	DisplayName *string `json:"displayName,omitempty"`
	// Handle: The account's handle, e.g. bsky.app. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The account's DID, its permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
}

// BlueskyFollowingInput is the request body for Bluesky Following (bluesky.following).
type BlueskyFollowingInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Bluesky handle, e.g. "bsky.app" or "jay.bsky.team", with or without the @, a DID, or a bsky.app profile link.
	Handle string `json:"handle"`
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

// BlueskyFollowingData is the data payload for Bluesky Following (bluesky.following).
type BlueskyFollowingData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Users: One page of accounts, newest first. Most sources return up to 100 a page, some 30. Populated whenever the provider has data for the entity.
	Users []BlueskyFollowingUser `json:"users"`
}

// BlueskyFollowingUser is a generated object type.
type BlueskyFollowingUser struct {
	// AvatarURL: Avatar image URL. Null when the account has none.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the account was created. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Profile bio. Null when the account has none or the source does not report it.
	Description *string `json:"description,omitempty"`
	// DisplayName: Display name. Null when the account has none.
	DisplayName *string `json:"displayName,omitempty"`
	// Handle: The account's handle, e.g. bsky.app. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The account's DID, its permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
}

// BlueskyPostInput is the request body for Bluesky Post (bluesky.post).
type BlueskyPostInput struct {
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
	// URL: Bluesky post URL, e.g. "https://bsky.app/profile/bsky.app/post/3l6oveex3ii2l".
	URL string `json:"url"`
}

// BlueskyPostData is the data payload for Bluesky Post (bluesky.post).
type BlueskyPostData struct {
	// AuthorHandle: Handle of the account that authored the post. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorImage: Avatar URL of the account that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Bluesky record key of the post.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// Replies: Number of replies to the post.
	Replies int64 `json:"replies"`
	// Reposts: Number of reposts of the post.
	Reposts int64 `json:"reposts"`
	// Text: The post's text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// BlueskyPostLikesInput is the request body for Bluesky Post Likes (bluesky.post_likes).
type BlueskyPostLikesInput struct {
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
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Bluesky post URL, e.g. "https://bsky.app/profile/bsky.app/post/3l6oveex3ii2l", or its at:// URI.
	URL string `json:"url"`
}

// BlueskyPostLikesData is the data payload for Bluesky Post Likes (bluesky.post_likes).
type BlueskyPostLikesData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Users: One page of accounts that liked the post, most recent first, up to 100. Populated whenever the provider has data for the entity.
	Users []BlueskyPostLikesUser `json:"users"`
}

// BlueskyPostLikesUser is a generated object type.
type BlueskyPostLikesUser struct {
	// AvatarURL: Avatar image URL. Null when the account has none.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the account was created. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Profile bio. Null when the account has none or the source does not report it.
	Description *string `json:"description,omitempty"`
	// DisplayName: Display name. Null when the account has none.
	DisplayName *string `json:"displayName,omitempty"`
	// Handle: The account's handle, e.g. bsky.app. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The account's DID, its permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
}

// BlueskyPostQuotesInput is the request body for Bluesky Post Quotes (bluesky.post_quotes).
type BlueskyPostQuotesInput struct {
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
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Bluesky post URL, e.g. "https://bsky.app/profile/bsky.app/post/3l6oveex3ii2l", or its at:// URI.
	URL string `json:"url"`
}

// BlueskyPostQuotesData is the data payload for Bluesky Post Quotes (bluesky.post_quotes).
type BlueskyPostQuotesData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of quoting posts, most recent first, up to 100. Populated whenever the provider has data for the entity.
	Posts []BlueskyPostQuotesPost `json:"posts"`
}

// BlueskyPostQuotesPost is a generated object type.
type BlueskyPostQuotesPost struct {
	// AuthorHandle: Author's handle. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Author's DID, their permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorImage: Author's avatar URL. Null when they have none.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name. Null when they have none.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: The post's record key, the last part of its URL. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Quotes: Quote count.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Reply count.
	Replies *int64 `json:"replies,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// Text: Post text. Empty when the post is only media. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// BlueskyPostRepliesInput is the request body for Bluesky Post Replies (bluesky.post_replies).
type BlueskyPostRepliesInput struct {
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
	// URL: Bluesky post URL, e.g. "https://bsky.app/profile/bsky.app/post/3l6oveex3ii2l", or its at:// URI.
	URL string `json:"url"`
}

// BlueskyPostRepliesData is the data payload for Bluesky Post Replies (bluesky.post_replies).
type BlueskyPostRepliesData struct {
	// Posts: Direct replies to the post, in Bluesky's order. Populated whenever the provider has data for the entity.
	Posts []BlueskyPostRepliesPost `json:"posts"`
}

// BlueskyPostRepliesPost is a generated object type.
type BlueskyPostRepliesPost struct {
	// AuthorHandle: Author's handle. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Author's DID, their permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorImage: Author's avatar URL. Null when they have none.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name. Null when they have none.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: The post's record key, the last part of its URL. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Quotes: Quote count.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Reply count.
	Replies *int64 `json:"replies,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// Text: Post text. Empty when the post is only media. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// BlueskyPostRepostsInput is the request body for Bluesky Post Reposts (bluesky.post_reposts).
type BlueskyPostRepostsInput struct {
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
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Bluesky post URL, e.g. "https://bsky.app/profile/bsky.app/post/3l6oveex3ii2l", or its at:// URI.
	URL string `json:"url"`
}

// BlueskyPostRepostsData is the data payload for Bluesky Post Reposts (bluesky.post_reposts).
type BlueskyPostRepostsData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Users: One page of accounts that reposted the post, most recent first, up to 100. Populated whenever the provider has data for the entity.
	Users []BlueskyPostRepostsUser `json:"users"`
}

// BlueskyPostRepostsUser is a generated object type.
type BlueskyPostRepostsUser struct {
	// AvatarURL: Avatar image URL. Null when the account has none.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the account was created. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Profile bio. Null when the account has none or the source does not report it.
	Description *string `json:"description,omitempty"`
	// DisplayName: Display name. Null when the account has none.
	DisplayName *string `json:"displayName,omitempty"`
	// Handle: The account's handle, e.g. bsky.app. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The account's DID, its permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
}

// BlueskyProfileInput is the request body for Bluesky Profile (bluesky.profile).
type BlueskyProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Bluesky handle, e.g. "bsky.app" or "jay.bsky.team".
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BlueskyProfileData is the data payload for Bluesky Profile (bluesky.profile).
type BlueskyProfileData struct {
	// AvatarURL: Avatar URL of the account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	Followers   int64  `json:"followers"`
	Following   int64  `json:"following"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Bluesky decentralized identifier (DID) of the account.
	ID         *string `json:"id,omitempty"`
	PostsCount int64   `json:"postsCount"`
}

// BlueskySearchInput is the request body for Bluesky Post Search (bluesky.search).
type BlueskySearchInput struct {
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
	// Query: Words to search for in posts, e.g. "coffee".
	Query string `json:"query"`
	// Sort: latest (newest first, the default) or top (Bluesky's ranking).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BlueskySearchData is the data payload for Bluesky Post Search (bluesky.search).
type BlueskySearchData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of matching posts, up to 100. Populated whenever the provider has data for the entity.
	Posts []BlueskySearchPost `json:"posts"`
}

// BlueskySearchPost is a generated object type.
type BlueskySearchPost struct {
	// AuthorHandle: Author's handle. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Author's DID, their permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorImage: Author's avatar URL. Null when they have none.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author's display name. Null when they have none.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: The post's record key, the last part of its URL. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Quotes: Quote count.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Reply count.
	Replies *int64 `json:"replies,omitempty"`
	// Reposts: Repost count.
	Reposts *int64 `json:"reposts,omitempty"`
	// Text: Post text. Empty when the post is only media. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// BlueskySearchUsersInput is the request body for Bluesky User Search (bluesky.search_users).
type BlueskySearchUsersInput struct {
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
	// Query: Words to match against account names, handles and bios, e.g. "coffee".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BlueskySearchUsersData is the data payload for Bluesky User Search (bluesky.search_users).
type BlueskySearchUsersData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Users: One page of matching accounts, best match first. Populated whenever the provider has data for the entity.
	Users []BlueskySearchUsersUser `json:"users"`
}

// BlueskySearchUsersUser is a generated object type.
type BlueskySearchUsersUser struct {
	// AvatarURL: Avatar image URL. Null when the account has none.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the account was created. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Profile bio. Null when the account has none or the source does not report it.
	Description *string `json:"description,omitempty"`
	// DisplayName: Display name. Null when the account has none.
	DisplayName *string `json:"displayName,omitempty"`
	// Handle: The account's handle, e.g. bsky.app. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The account's DID, its permanent id (did:plc:...). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
}

// BlueskyUserPostsInput is the request body for Bluesky User Posts (bluesky.user_posts).
type BlueskyUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; a page holds up to 50 posts.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Bluesky handle, e.g. "bsky.app" or "jay.bsky.team".
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isRepost`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BlueskyUserPostsData is the data payload for Bluesky User Posts (bluesky.user_posts).
type BlueskyUserPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: The account's recent posts. Populated whenever the provider has data for the entity.
	Posts []BlueskyUserPostsPost `json:"posts"`
}

// BlueskyUserPostsPost is a generated object type.
type BlueskyUserPostsPost struct {
	// AuthorHandle: Handle of the account that authored the post. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorImage: Avatar URL of the account that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Bluesky record key of the post.
	ID *string `json:"id,omitempty"`
	// IsRepost: True when the account reposted this post rather than posting it, false for the account's own post, and null when the serving source does not report it.
	IsRepost *bool `json:"isRepost,omitempty"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// Replies: Number of replies to the post.
	Replies int64 `json:"replies"`
	// Reposts: Number of reposts of the post.
	Reposts int64 `json:"reposts"`
	// Text: The post's text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// BlueskyNamespace exposes typed methods for the bluesky platform.
type BlueskyNamespace struct {
	client *Client
}

// FeedPosts calls Bluesky Feed Posts (slug "bluesky.feed_posts").
//
// List the posts in a public Bluesky custom feed (for example Discover), in the feed's own order, by feed URL.
func (n *BlueskyNamespace) FeedPosts(ctx context.Context, input BlueskyFeedPostsInput, opts ...RequestOption) (*RunResult[BlueskyFeedPostsData], error) {
	return runTyped[BlueskyFeedPostsData](ctx, n.client, "bluesky.feed_posts", input, opts...)
}

// IterFeedPosts iterates items across pages for Bluesky Feed Posts (slug "bluesky.feed_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the posts in a public Bluesky custom feed (for example Discover), in the feed's own order, by feed URL.
func (n *BlueskyNamespace) IterFeedPosts(ctx context.Context, input BlueskyFeedPostsInput, opts ...RequestOption) *Paginator[BlueskyFeedPostsPost, BlueskyFeedPostsData] {
	return newPaginator[BlueskyFeedPostsPost, BlueskyFeedPostsData](n.client, "bluesky.feed_posts", input, "posts", "nextCursor", opts...)
}

// Followers calls Bluesky Followers (slug "bluesky.followers").
//
// List the accounts that follow a Bluesky account, newest first, by handle: handle, DID, display name, bio and avatar.
func (n *BlueskyNamespace) Followers(ctx context.Context, input BlueskyFollowersInput, opts ...RequestOption) (*RunResult[BlueskyFollowersData], error) {
	return runTyped[BlueskyFollowersData](ctx, n.client, "bluesky.followers", input, opts...)
}

// IterFollowers iterates items across pages for Bluesky Followers (slug "bluesky.followers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts that follow a Bluesky account, newest first, by handle: handle, DID, display name, bio and avatar.
func (n *BlueskyNamespace) IterFollowers(ctx context.Context, input BlueskyFollowersInput, opts ...RequestOption) *Paginator[BlueskyFollowersUser, BlueskyFollowersData] {
	return newPaginator[BlueskyFollowersUser, BlueskyFollowersData](n.client, "bluesky.followers", input, "users", "nextCursor", opts...)
}

// Following calls Bluesky Following (slug "bluesky.following").
//
// List the accounts a Bluesky account follows, newest first, by handle: handle, DID, display name, bio and avatar.
func (n *BlueskyNamespace) Following(ctx context.Context, input BlueskyFollowingInput, opts ...RequestOption) (*RunResult[BlueskyFollowingData], error) {
	return runTyped[BlueskyFollowingData](ctx, n.client, "bluesky.following", input, opts...)
}

// IterFollowing iterates items across pages for Bluesky Following (slug "bluesky.following").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts a Bluesky account follows, newest first, by handle: handle, DID, display name, bio and avatar.
func (n *BlueskyNamespace) IterFollowing(ctx context.Context, input BlueskyFollowingInput, opts ...RequestOption) *Paginator[BlueskyFollowingUser, BlueskyFollowingData] {
	return newPaginator[BlueskyFollowingUser, BlueskyFollowingData](n.client, "bluesky.following", input, "users", "nextCursor", opts...)
}

// Post calls Bluesky Post (slug "bluesky.post").
//
// Get a single Bluesky post by URL - text, author handle, like, reply, and repost counts as clean JSON.
func (n *BlueskyNamespace) Post(ctx context.Context, input BlueskyPostInput, opts ...RequestOption) (*RunResult[BlueskyPostData], error) {
	return runTyped[BlueskyPostData](ctx, n.client, "bluesky.post", input, opts...)
}

// PostLikes calls Bluesky Post Likes (slug "bluesky.post_likes").
//
// List the accounts that liked a Bluesky post, by post URL: handle, DID, display name and avatar.
func (n *BlueskyNamespace) PostLikes(ctx context.Context, input BlueskyPostLikesInput, opts ...RequestOption) (*RunResult[BlueskyPostLikesData], error) {
	return runTyped[BlueskyPostLikesData](ctx, n.client, "bluesky.post_likes", input, opts...)
}

// IterPostLikes iterates items across pages for Bluesky Post Likes (slug "bluesky.post_likes").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts that liked a Bluesky post, by post URL: handle, DID, display name and avatar.
func (n *BlueskyNamespace) IterPostLikes(ctx context.Context, input BlueskyPostLikesInput, opts ...RequestOption) *Paginator[BlueskyPostLikesUser, BlueskyPostLikesData] {
	return newPaginator[BlueskyPostLikesUser, BlueskyPostLikesData](n.client, "bluesky.post_likes", input, "users", "nextCursor", opts...)
}

// PostQuotes calls Bluesky Post Quotes (slug "bluesky.post_quotes").
//
// List the posts that quote a Bluesky post, by post URL: text, author and engagement counts.
func (n *BlueskyNamespace) PostQuotes(ctx context.Context, input BlueskyPostQuotesInput, opts ...RequestOption) (*RunResult[BlueskyPostQuotesData], error) {
	return runTyped[BlueskyPostQuotesData](ctx, n.client, "bluesky.post_quotes", input, opts...)
}

// IterPostQuotes iterates items across pages for Bluesky Post Quotes (slug "bluesky.post_quotes").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the posts that quote a Bluesky post, by post URL: text, author and engagement counts.
func (n *BlueskyNamespace) IterPostQuotes(ctx context.Context, input BlueskyPostQuotesInput, opts ...RequestOption) *Paginator[BlueskyPostQuotesPost, BlueskyPostQuotesData] {
	return newPaginator[BlueskyPostQuotesPost, BlueskyPostQuotesData](n.client, "bluesky.post_quotes", input, "posts", "nextCursor", opts...)
}

// PostReplies calls Bluesky Post Replies (slug "bluesky.post_replies").
//
// List the direct replies to a Bluesky post, by post URL: text, author and engagement counts. Bluesky returns one sample of a large thread with no further pages.
func (n *BlueskyNamespace) PostReplies(ctx context.Context, input BlueskyPostRepliesInput, opts ...RequestOption) (*RunResult[BlueskyPostRepliesData], error) {
	return runTyped[BlueskyPostRepliesData](ctx, n.client, "bluesky.post_replies", input, opts...)
}

// PostReposts calls Bluesky Post Reposts (slug "bluesky.post_reposts").
//
// List the accounts that reposted a Bluesky post, by post URL: handle, DID, display name and avatar.
func (n *BlueskyNamespace) PostReposts(ctx context.Context, input BlueskyPostRepostsInput, opts ...RequestOption) (*RunResult[BlueskyPostRepostsData], error) {
	return runTyped[BlueskyPostRepostsData](ctx, n.client, "bluesky.post_reposts", input, opts...)
}

// IterPostReposts iterates items across pages for Bluesky Post Reposts (slug "bluesky.post_reposts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts that reposted a Bluesky post, by post URL: handle, DID, display name and avatar.
func (n *BlueskyNamespace) IterPostReposts(ctx context.Context, input BlueskyPostRepostsInput, opts ...RequestOption) *Paginator[BlueskyPostRepostsUser, BlueskyPostRepostsData] {
	return newPaginator[BlueskyPostRepostsUser, BlueskyPostRepostsData](n.client, "bluesky.post_reposts", input, "users", "nextCursor", opts...)
}

// Profile calls Bluesky Profile (slug "bluesky.profile").
//
// Get a Bluesky user's public profile by handle - display name, bio, follower and post counts as clean JSON.
func (n *BlueskyNamespace) Profile(ctx context.Context, input BlueskyProfileInput, opts ...RequestOption) (*RunResult[BlueskyProfileData], error) {
	return runTyped[BlueskyProfileData](ctx, n.client, "bluesky.profile", input, opts...)
}

// Search calls Bluesky Post Search (slug "bluesky.search").
//
// Search public Bluesky posts by keyword, newest or top first: text, author, like, reply, repost and quote counts.
func (n *BlueskyNamespace) Search(ctx context.Context, input BlueskySearchInput, opts ...RequestOption) (*RunResult[BlueskySearchData], error) {
	return runTyped[BlueskySearchData](ctx, n.client, "bluesky.search", input, opts...)
}

// IterSearch iterates items across pages for Bluesky Post Search (slug "bluesky.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Bluesky posts by keyword, newest or top first: text, author, like, reply, repost and quote counts.
func (n *BlueskyNamespace) IterSearch(ctx context.Context, input BlueskySearchInput, opts ...RequestOption) *Paginator[BlueskySearchPost, BlueskySearchData] {
	return newPaginator[BlueskySearchPost, BlueskySearchData](n.client, "bluesky.search", input, "posts", "nextCursor", opts...)
}

// SearchUsers calls Bluesky User Search (slug "bluesky.search_users").
//
// Search Bluesky accounts by name, handle or words in their bio: handle, DID, display name, bio and avatar.
func (n *BlueskyNamespace) SearchUsers(ctx context.Context, input BlueskySearchUsersInput, opts ...RequestOption) (*RunResult[BlueskySearchUsersData], error) {
	return runTyped[BlueskySearchUsersData](ctx, n.client, "bluesky.search_users", input, opts...)
}

// IterSearchUsers iterates items across pages for Bluesky User Search (slug "bluesky.search_users").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Bluesky accounts by name, handle or words in their bio: handle, DID, display name, bio and avatar.
func (n *BlueskyNamespace) IterSearchUsers(ctx context.Context, input BlueskySearchUsersInput, opts ...RequestOption) *Paginator[BlueskySearchUsersUser, BlueskySearchUsersData] {
	return newPaginator[BlueskySearchUsersUser, BlueskySearchUsersData](n.client, "bluesky.search_users", input, "users", "nextCursor", opts...)
}

// UserPosts calls Bluesky User Posts (slug "bluesky.user_posts").
//
// List a Bluesky account's recent posts (text, author handle, like, reply, and repost counts) by handle as clean JSON.
func (n *BlueskyNamespace) UserPosts(ctx context.Context, input BlueskyUserPostsInput, opts ...RequestOption) (*RunResult[BlueskyUserPostsData], error) {
	return runTyped[BlueskyUserPostsData](ctx, n.client, "bluesky.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for Bluesky User Posts (slug "bluesky.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Bluesky account's recent posts (text, author handle, like, reply, and repost counts) by handle as clean JSON.
func (n *BlueskyNamespace) IterUserPosts(ctx context.Context, input BlueskyUserPostsInput, opts ...RequestOption) *Paginator[BlueskyUserPostsPost, BlueskyUserPostsData] {
	return newPaginator[BlueskyUserPostsPost, BlueskyUserPostsData](n.client, "bluesky.user_posts", input, "posts", "nextCursor", opts...)
}
