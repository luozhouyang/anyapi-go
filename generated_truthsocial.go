// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TruthsocialPostInput is the request body for Truth Social Post (truthsocial.post).
type TruthsocialPostInput struct {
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
	// URL: Full Truth Social post URL, e.g. "https://truthsocial.com/@realDonaldTrump/posts/116824551176646175".
	URL string `json:"url"`
}

// TruthsocialPostData is the data payload for Truth Social Post (truthsocial.post).
type TruthsocialPostData struct {
	// AvatarURL: Avatar URL of the account that posted.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Comments: Number of comments on the post.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the author. Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Preview image URL for the post.
	Image *string `json:"image,omitempty"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// MediaURLs: URLs of media attached to the post.
	MediaURLs []string `json:"mediaUrls,omitempty"`
	// Shares: Number of reblogs of the post.
	Shares int64 `json:"shares"`
	// Text: Post text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Username: Username of the author. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the posting account is verified on Truth Social.
	Verified *bool `json:"verified,omitempty"`
}

// TruthsocialProfileInput is the request body for Truth Social Profile (truthsocial.profile).
type TruthsocialProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Truth Social handle without the @, e.g. "realDonaldTrump".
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

// TruthsocialProfileData is the data payload for Truth Social Profile (truthsocial.profile).
type TruthsocialProfileData struct {
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: Populated whenever the provider has data for the entity.
	Bio string `json:"bio"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	Followers   int64  `json:"followers"`
	Following   int64  `json:"following"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// JoinedAt: Populated whenever the provider has data for the entity.
	JoinedAt   string `json:"joinedAt"`
	PostsCount int64  `json:"postsCount"`
	Private    bool   `json:"private"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	Verified bool   `json:"verified"`
}

// TruthsocialUserPostsInput is the request body for Truth Social User Posts (truthsocial.user_posts).
type TruthsocialUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; a page holds 20 posts.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Truth Social handle without the @, e.g. "realDonaldTrump".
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

// TruthsocialUserPostsData is the data payload for Truth Social User Posts (truthsocial.user_posts).
type TruthsocialUserPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null/empty when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: The user's recent posts. Populated whenever the provider has data for the entity.
	Posts []TruthsocialUserPostsPost `json:"posts"`
}

// TruthsocialUserPostsPost is a generated object type.
type TruthsocialUserPostsPost struct {
	// AvatarURL: Avatar URL of the account that posted.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Comments: Number of comments on the post.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the account that posted.
	DisplayName *string `json:"displayName,omitempty"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// Shares: Number of reblogs of the post.
	Shares int64 `json:"shares"`
	// Text: Post text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Handle of the account that posted.
	Username *string `json:"username,omitempty"`
	// Verified: Whether the posting account is verified on Truth Social.
	Verified *bool `json:"verified,omitempty"`
}

// TruthsocialNamespace exposes typed methods for the truthsocial platform.
type TruthsocialNamespace struct {
	client *Client
}

// Post calls Truth Social Post (slug "truthsocial.post").
//
// Get a single Truth Social post by its URL - text, author, engagement (likes, comments, shares), and timestamp as clean JSON.
func (n *TruthsocialNamespace) Post(ctx context.Context, input TruthsocialPostInput, opts ...RequestOption) (*RunResult[TruthsocialPostData], error) {
	return runTyped[TruthsocialPostData](ctx, n.client, "truthsocial.post", input, opts...)
}

// Profile calls Truth Social Profile (slug "truthsocial.profile").
//
// Get a Truth Social account's public profile by handle - display name, bio, follower/following counts, and post count as clean JSON.
func (n *TruthsocialNamespace) Profile(ctx context.Context, input TruthsocialProfileInput, opts ...RequestOption) (*RunResult[TruthsocialProfileData], error) {
	return runTyped[TruthsocialProfileData](ctx, n.client, "truthsocial.profile", input, opts...)
}

// UserPosts calls Truth Social User Posts (slug "truthsocial.user_posts").
//
// List a Truth Social account's recent posts by handle - text, engagement (likes, comments, shares), and timestamps as clean JSON.
func (n *TruthsocialNamespace) UserPosts(ctx context.Context, input TruthsocialUserPostsInput, opts ...RequestOption) (*RunResult[TruthsocialUserPostsData], error) {
	return runTyped[TruthsocialUserPostsData](ctx, n.client, "truthsocial.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for Truth Social User Posts (slug "truthsocial.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Truth Social account's recent posts by handle - text, engagement (likes, comments, shares), and timestamps as clean JSON.
func (n *TruthsocialNamespace) IterUserPosts(ctx context.Context, input TruthsocialUserPostsInput, opts ...RequestOption) *Paginator[TruthsocialUserPostsPost, TruthsocialUserPostsData] {
	return newPaginator[TruthsocialUserPostsPost, TruthsocialUserPostsData](n.client, "truthsocial.user_posts", input, "posts", "nextCursor", opts...)
}
