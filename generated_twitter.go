// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TwitterAccountStatusInput is the request body for X / Twitter Account Status (twitter.account_status).
type TwitterAccountStatusInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `protected`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The X (Twitter) username, without the @ prefix (e.g. nasa).
	Username string `json:"username"`
}

// TwitterAccountStatusData is the data payload for X / Twitter Account Status (twitter.account_status).
type TwitterAccountStatusData struct {
	// ID: Numeric X user id of the account, as a string; null when the serving source does not report it or there is no account.
	ID *string `json:"id,omitempty"`
	// Protected: For an active account, whether its posts are protected (visible only to approved followers); null when the serving source does not report it.
	Protected *bool `json:"protected,omitempty"`
	// Status: active: the account exists and can be viewed or followed. suspended: X has suspended it. not_found: no account uses this username now (never created, deactivated, or renamed). Populated whenever the provider has data for the entity.
	Status string `json:"status"`
	// Username: The username that was checked, as sent.
	Username string `json:"username"`
}

// TwitterAffiliatesInput is the request body for X / Twitter Affiliates (twitter.affiliates).
type TwitterAffiliatesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Handle of the organization account, without the leading @ (e.g. X).
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `bio`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterAffiliatesData is the data payload for X / Twitter Affiliates (twitter.affiliates).
type TwitterAffiliatesData struct {
	// Items: Accounts affiliated with the organization, as listed on its Affiliates tab. Empty when the account has no affiliates. Populated whenever the provider has data for the entity.
	Items []TwitterAffiliatesItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of affiliates, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterAffiliatesItem is a generated object type.
type TwitterAffiliatesItem struct {
	// AvatarURL: URL of the affiliated account's profile image, or null when the serving source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The affiliated account's profile bio (some sources leave links in it shortened to t.co), or null when the serving source does not report it.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the affiliated account was created. Multiply by 1000 for a JS Date in milliseconds. Null when the serving source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers the affiliated account has, or null when the serving source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts the affiliated account follows, or null when the serving source does not report it.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the affiliated account, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: The affiliated account's self-reported location, or null when the serving source does not report it.
	Location *string `json:"location,omitempty"`
	// Name: The affiliated account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Tweets: How many posts the affiliated account has made, or null when the serving source does not report it.
	Tweets *int64 `json:"tweets,omitempty"`
	// Username: The affiliated account's handle, without the @. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the affiliated account has a blue (paid) verification checkmark, or null when the serving source does not report it.
	Verified *bool `json:"verified,omitempty"`
}

// TwitterArticleInput is the request body for X / Twitter Article (twitter.article).
type TwitterArticleInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `entities` or `height`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an article that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Canonical x.com or twitter.com URL of the public wrapper post for an X Article.
	URL string `json:"url"`
}

// TwitterArticleData is the data payload for X / Twitter Article (twitter.article).
type TwitterArticleData struct {
	// Author: Article author profile at retrieval time. Populated whenever the provider has data for the entity.
	Author TwitterArticleDataAuthor `json:"author"`
	// ContentBlocks: Ordered, explicitly normalized article blocks. Unknown future block types remain representable through type and optional fields. Populated whenever the provider has data for the entity.
	ContentBlocks []TwitterArticleContentBlock `json:"contentBlocks"`
	// CoverImage: Canonical article cover image URL when available.
	CoverImage *string `json:"coverImage,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Stable X Article entity ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Wrapper post like count at retrieval time.
	Likes *int64 `json:"likes,omitempty"`
	// PreviewText: Preview text supplied by X.
	PreviewText *string `json:"previewText,omitempty"`
	// Quotes: Wrapper post quote count at retrieval time.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Wrapper post reply count at retrieval time.
	Replies *int64 `json:"replies,omitempty"`
	// Title: Article title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Views: Wrapper post view count at retrieval time.
	Views *int64 `json:"views,omitempty"`
}

// TwitterArticleDataAuthor is a generated object type.
//
// Article author profile at retrieval time. Populated whenever the provider has data for the entity.
type TwitterArticleDataAuthor struct {
	// AvatarURL: Profile avatar image URL.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: Profile biography.
	Bio *string `json:"bio,omitempty"`
	// BlueVerified: Whether the account has X blue verification.
	BlueVerified *bool `json:"blueVerified,omitempty"`
	// CoverURL: Profile cover image URL when available.
	CoverURL *string `json:"coverUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: Follower count at retrieval time.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Following count at retrieval time.
	Following *int64 `json:"following,omitempty"`
	// Handle: Current X handle without @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Stable numeric X user ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: Self-reported profile location.
	Location *string `json:"location,omitempty"`
	// MediaCount: Number of media items the author has published.
	MediaCount *int64 `json:"mediaCount,omitempty"`
	// Name: Profile display name.
	Name *string `json:"name,omitempty"`
	// Posts: Number of posts the author has published.
	Posts *int64 `json:"posts,omitempty"`
	// URL: Canonical public X profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: Whether the account has legacy verification.
	Verified *bool `json:"verified,omitempty"`
}

// TwitterArticleContentBlock is a generated object type.
type TwitterArticleContentBlock struct {
	// Entities: Entity references within the block text.
	Entities []TwitterArticleContentBlockEntitie `json:"entities,omitempty"`
	// Height: Image height in pixels when supplied.
	Height *int64 `json:"height,omitempty"`
	// Image: Canonical image URL for an image block.
	Image *string `json:"image,omitempty"`
	// InlineStyles: Formatting ranges within the block text.
	InlineStyles []TwitterArticleContentBlockInlineStyle `json:"inlineStyles,omitempty"`
	// Text: Text content for a text-bearing block.
	Text *string `json:"text,omitempty"`
	// Type: Block type reported by X, such as unstyled, header-two, image, divider, blockquote, or list item. Populated whenever the provider has data for the entity.
	Type string `json:"type"`
	// Width: Image width in pixels when supplied.
	Width *int64 `json:"width,omitempty"`
}

// TwitterArticleContentBlockEntitie is a generated object type.
type TwitterArticleContentBlockEntitie struct {
	// Key: Upstream entity table key.
	Key int64 `json:"key"`
	// Length: Entity character length.
	Length int64 `json:"length"`
	// Offset: Zero-based character offset.
	Offset int64 `json:"offset"`
}

// TwitterArticleContentBlockInlineStyle is a generated object type.
type TwitterArticleContentBlockInlineStyle struct {
	// Length: Formatted character length.
	Length int64 `json:"length"`
	// Offset: Zero-based character offset.
	Offset int64 `json:"offset"`
	// Style: Inline style name reported by X.
	Style string `json:"style"`
}

// TwitterCommunityInput is the request body for Twitter Community (twitter.community).
type TwitterCommunityInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a community that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Community URL (e.g. https://x.com/i/communities/1926186499399139650).
	URL string `json:"url"`
}

// TwitterCommunityData is the data payload for Twitter Community (twitter.community).
type TwitterCommunityData struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day.
	CreatedUtc float64 `json:"createdUtc"`
	// CreatorHandle: Handle of the account that created the community. Populated whenever the provider has data for the entity.
	CreatorHandle string `json:"creatorHandle"`
	// Description: Community description text. Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// ID: Community identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// JoinPolicy: How members join, e.g. "open" or "restricted". Populated whenever the provider has data for the entity.
	JoinPolicy string `json:"joinPolicy"`
	// MemberCount: Number of members in the community.
	MemberCount int64 `json:"memberCount"`
	// Name: Community name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Nsfw: Whether the community is marked not-safe-for-work.
	Nsfw *bool `json:"nsfw,omitempty"`
	// Rules: Rules the community publishes.
	Rules []TwitterCommunityRule `json:"rules,omitempty"`
}

// TwitterCommunityRule is a generated object type.
type TwitterCommunityRule struct {
	// Name: Name of the rule.
	Name *string `json:"name,omitempty"`
}

// TwitterCommunityMediaInput is the request body for X / Twitter Community Media (twitter.community_media).
type TwitterCommunityMediaInput struct {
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
	// URL: Community URL (e.g. https://x.com/i/communities/1926186499399139650).
	URL string `json:"url"`
}

// TwitterCommunityMediaData is the data payload for X / Twitter Community Media (twitter.community_media).
type TwitterCommunityMediaData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Tweets: Posts on the community's Media tab, newest first. A post whose only media is a link preview card is included with an empty media list. Populated whenever the provider has data for the entity.
	Tweets []TwitterCommunityMediaTweet `json:"tweets"`
}

// TwitterCommunityMediaTweet is a generated object type.
type TwitterCommunityMediaTweet struct {
	// AuthorHandle: Handle of the account that posted, without the @ prefix. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Numeric X user id of the account that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Bookmark count.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Numeric post id, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Lang: Language code X detected for the post.
	Lang *string `json:"lang,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post; empty for a post whose only media is a link preview card. Populated whenever the provider has data for the entity.
	Media []TwitterCommunityMediaTweetMedia `json:"media,omitempty"`
	// Quotes: Quote count.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Reply count.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Repost count.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Link to the post on x.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count.
	Views *int64 `json:"views,omitempty"`
}

// TwitterCommunityMediaTweetMedia is a generated object type.
type TwitterCommunityMediaTweetMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterCommunityMembersInput is the request body for X / Twitter Community Members (twitter.community_members).
type TwitterCommunityMembersInput struct {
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
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `followers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Community URL (e.g. https://x.com/i/communities/1926186499399139650).
	URL string `json:"url"`
}

// TwitterCommunityMembersData is the data payload for X / Twitter Community Members (twitter.community_members).
type TwitterCommunityMembersData struct {
	// Items: The community's members. Populated whenever the provider has data for the entity.
	Items []TwitterCommunityMembersItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterCommunityMembersItem is a generated object type.
type TwitterCommunityMembersItem struct {
	// AvatarURL: URL of the account's profile image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio. Null when the serving source does not report it.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: When the account was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day. Null when the serving source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has. Null when the serving source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts this account follows. Null when the serving source does not report it.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location. Null when the serving source does not report it.
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// TwitterCommunityModeratorsInput is the request body for X / Twitter Community Moderators (twitter.community_moderators).
type TwitterCommunityModeratorsInput struct {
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
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `followers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Community URL (e.g. https://x.com/i/communities/1926186499399139650).
	URL string `json:"url"`
}

// TwitterCommunityModeratorsData is the data payload for X / Twitter Community Moderators (twitter.community_moderators).
type TwitterCommunityModeratorsData struct {
	// Items: The community's moderators. Populated whenever the provider has data for the entity.
	Items []TwitterCommunityModeratorsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterCommunityModeratorsItem is a generated object type.
type TwitterCommunityModeratorsItem struct {
	// AvatarURL: URL of the account's profile image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio. Null when the serving source does not report it.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: When the account was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day. Null when the serving source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has. Null when the serving source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts this account follows. Null when the serving source does not report it.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location. Null when the serving source does not report it.
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// TwitterCommunityNotesInput is the request body for X / Twitter Community Note (twitter.community_notes).
type TwitterCommunityNotesInput struct {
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
	// URL: Full URL of the X (Twitter) post to read the community note of (e.g. https://x.com/Polymarket/status/2127786720607265240).
	URL string `json:"url"`
}

// TwitterCommunityNotesData is the data payload for X / Twitter Community Note (twitter.community_notes).
type TwitterCommunityNotesData struct {
	// HasNote: Whether X shows a community note on the post.
	HasNote bool `json:"hasNote"`
	// Links: Full URLs of the links the note cites, in the order they appear. Empty when the post has no note or the note cites none.
	Links []string `json:"links,omitempty"`
	// PostID: The post's numeric id, as a string. Populated whenever the provider has data for the entity.
	PostID string `json:"postId"`
	// Text: The note's text as X shows it, with long links shortened. Null when the post has no note.
	Text *string `json:"text,omitempty"`
}

// TwitterCommunityTweetsInput is the request body for Twitter Community Tweets (twitter.community_tweets).
type TwitterCommunityTweetsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: top returns ranked tweets chosen by the source; the time window they cover varies by source. latest returns the newest tweets first; fewer sources serve it and it can cost more.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Community URL (e.g. https://x.com/i/communities/1926186499399139650).
	URL string `json:"url"`
}

// TwitterCommunityTweetsData is the data payload for Twitter Community Tweets (twitter.community_tweets).
type TwitterCommunityTweetsData struct {
	// Tweets: Populated whenever the provider has data for the entity.
	Tweets []TwitterCommunityTweetsTweet `json:"tweets"`
}

// TwitterCommunityTweetsTweet is a generated object type.
type TwitterCommunityTweetsTweet struct {
	// AuthorHandle: Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorVerified: Whether the posting account carries an X blue verification badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc    float64 `json:"createdUtc"`
	FavoriteCount int64   `json:"favoriteCount"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Lang: Two-letter language code X detected for the post.
	Lang         *string `json:"lang,omitempty"`
	QuoteCount   int64   `json:"quoteCount"`
	ReplyCount   int64   `json:"replyCount"`
	RetweetCount int64   `json:"retweetCount"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Views: View count of the post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterFollowRelationshipInput is the request body for X / Twitter Follow Relationship (twitter.follow_relationship).
type TwitterFollowRelationshipInput struct {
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
	// SourceUsername: The first account's X username, without the @ prefix (e.g. elonmusk).
	SourceUsername string `json:"sourceUsername"`
	// TargetUsername: The second account's X username, without the @ prefix (e.g. nasa).
	TargetUsername string `json:"targetUsername"`
}

// TwitterFollowRelationshipData is the data payload for X / Twitter Follow Relationship (twitter.follow_relationship).
type TwitterFollowRelationshipData struct {
	// SourceFollowsTarget: Whether the source account follows the target account.
	SourceFollowsTarget bool `json:"sourceFollowsTarget"`
	// SourceUsername: The first account's username as X spells it. Populated whenever the provider has data for the entity.
	SourceUsername string `json:"sourceUsername"`
	// TargetFollowsSource: Whether the target account follows the source account.
	TargetFollowsSource bool `json:"targetFollowsSource"`
	// TargetUsername: The second account's username as X spells it. Populated whenever the provider has data for the entity.
	TargetUsername string `json:"targetUsername"`
}

// TwitterFollowerIdsInput is the request body for X / Twitter Follower IDs (twitter.follower_ids).
type TwitterFollowerIdsInput struct {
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
	// Username: The X (Twitter) username, without the @ prefix (e.g. nasa).
	Username string `json:"username"`
}

// TwitterFollowerIdsData is the data payload for X / Twitter Follower IDs (twitter.follower_ids).
type TwitterFollowerIdsData struct {
	// IDs: Numeric X user ids of the accounts that follow the account, as strings, newest first; up to 5,000 per page. Populated whenever the provider has data for the entity.
	IDs []string `json:"ids"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterFollowersInput is the request body for X / Twitter Followers (twitter.followers).
type TwitterFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of followers.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Accepted but does not change the page: every call returns one full native page of followers (up to 200, depending on the source), never trimmed, so follow nextCursor to continue exactly where this response ended.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `bio`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The X (Twitter) username to fetch followers for, without the @ prefix (e.g. elonmusk).
	Username string `json:"username"`
	// VerifiedOnly: Set true to list only followers with a verified badge, from X's Verified followers tab. Default false lists every follower.
	VerifiedOnly *bool `json:"verifiedOnly,omitempty"`
}

// TwitterFollowersData is the data payload for X / Twitter Followers (twitter.followers).
type TwitterFollowersData struct {
	// Items: Follower records, normalized to a compact shape. Populated whenever the provider has data for the entity.
	Items []TwitterFollowersItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of followers, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterFollowersItem is a generated object type.
type TwitterFollowersItem struct {
	// AvatarURL: URL of the account's profile image (may be empty). Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: The account's profile bio/description.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has.
	Followers int64 `json:"followers"`
	// Following: How many accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// ListedCount: Number of public lists the account appears on. Null when the serving source does not report it.
	ListedCount *int64 `json:"listedCount,omitempty"`
	// Location: The account's self-reported location (may be empty).
	Location string `json:"location"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Tweets: How many posts this account has published. Null when the serving source does not report it.
	Tweets *int64 `json:"tweets,omitempty"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account is verified.
	Verified bool `json:"verified"`
}

// TwitterFollowingInput is the request body for X / Twitter Following (twitter.following).
type TwitterFollowingInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of followed accounts.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Accepted but does not change the page: every call returns one full native page of followed accounts (about 50), never trimmed, so follow nextCursor to continue exactly where this response ended.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `location`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The X (Twitter) username to fetch the following list for, without the @ prefix (e.g. elonmusk).
	Username string `json:"username"`
}

// TwitterFollowingData is the data payload for X / Twitter Following (twitter.following).
type TwitterFollowingData struct {
	// Items: Followed-account records, normalized to a compact shape. Populated whenever the provider has data for the entity.
	Items []TwitterFollowingItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of followed accounts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterFollowingItem is a generated object type.
type TwitterFollowingItem struct {
	// AvatarURL: URL of the account's profile image (may be empty). Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: The account's profile bio/description.
	Bio string `json:"bio"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has.
	Followers int64 `json:"followers"`
	// Following: How many accounts this account follows.
	Following int64 `json:"following"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location (may be empty).
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Posts: Number of posts the account has published.
	Posts *int64 `json:"posts,omitempty"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// TwitterFollowingIdsInput is the request body for X / Twitter Following IDs (twitter.following_ids).
type TwitterFollowingIdsInput struct {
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
	// Username: The X (Twitter) username, without the @ prefix (e.g. nasa).
	Username string `json:"username"`
}

// TwitterFollowingIdsData is the data payload for X / Twitter Following IDs (twitter.following_ids).
type TwitterFollowingIdsData struct {
	// IDs: Numeric X user ids of the accounts followed by the account, as strings, newest first; up to 5,000 per page. Populated whenever the provider has data for the entity.
	IDs []string `json:"ids"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterHashflagsInput is the request body for X / Twitter Hashflags (twitter.hashflags).
type TwitterHashflagsInput struct {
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

// TwitterHashflagsData is the data payload for X / Twitter Hashflags (twitter.hashflags).
type TwitterHashflagsData struct {
	// Hashflags: Every hashflag X currently publishes. Populated whenever the provider has data for the entity.
	Hashflags []TwitterHashflagsHashflag `json:"hashflags"`
}

// TwitterHashflagsHashflag is a generated object type.
type TwitterHashflagsHashflag struct {
	// EndsUtc: UTC epoch timestamp in seconds (Unix time) the hashflag stops showing. Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	EndsUtc *float64 `json:"endsUtc,omitempty"`
	// Hashtag: The hashtag text, without the #. Populated whenever the provider has data for the entity.
	Hashtag string `json:"hashtag"`
	// Image: URL of the custom emoji image shown beside the hashtag. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// StartsUtc: UTC epoch timestamp in seconds (Unix time) the hashflag becomes active. Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	StartsUtc *float64 `json:"startsUtc,omitempty"`
}

// TwitterHiddenRepliesInput is the request body for X / Twitter Hidden Replies (twitter.hidden_replies).
type TwitterHiddenRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of hidden replies.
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
	// URL: Full URL of the X (Twitter) post whose hidden replies to list (e.g. https://x.com/Starbucks/status/1887644358511321371).
	URL string `json:"url"`
}

// TwitterHiddenRepliesData is the data payload for X / Twitter Hidden Replies (twitter.hidden_replies).
type TwitterHiddenRepliesData struct {
	// Items: Replies the post's author has hidden, one page at a time. Populated whenever the provider has data for the entity.
	Items []TwitterHiddenRepliesItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of hidden replies, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterHiddenRepliesItem is a generated object type.
type TwitterHiddenRepliesItem struct {
	// AuthorHandle: Handle of the post's author, without the @ prefix. Empty when the source omits it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorName: Display name of the post's author. Empty when the source omits it.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric id, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// LikeCount: Number of likes on the post. Null when the source does not report it.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// QuoteCount: Number of quote posts of the post. Null when the source does not report it.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Number of replies to the post. Null when the source does not report it.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RepostCount: Number of reposts of the post. Null when the source does not report it.
	RepostCount *int64 `json:"repostCount,omitempty"`
	// Text: The post's text. Empty for a media-only post with no text.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// ViewCount: Number of views of the post. Null when the source does not report it.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterHighlightsInput is the request body for X / Twitter Highlights (twitter.highlights).
type TwitterHighlightsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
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

// TwitterHighlightsData is the data payload for X / Twitter Highlights (twitter.highlights).
type TwitterHighlightsData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Tweets: Posts on the account's Highlights tab, newest first. Empty when the account has highlighted nothing. Populated whenever the provider has data for the entity.
	Tweets []TwitterHighlightsTweet `json:"tweets"`
}

// TwitterHighlightsTweet is a generated object type.
type TwitterHighlightsTweet struct {
	// AuthorHandle: Handle of the account that posted, or null when the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string, or null when the serving source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted, or null when the serving source does not report it.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Number of bookmarks, or null when the serving source does not report it.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// ConversationID: Id of the conversation the post belongs to, as a string, or null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric tweet ID, represented as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool `json:"isPinned,omitempty"`
	// IsReply: Whether X marks the record as a reply. Certified Posts-tab captures use this for self-thread continuations, or null when the serving source does not report it.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Language code reported for the post, when available, or null when the serving source does not report it.
	Lang *string `json:"lang,omitempty"`
	// Likes: Number of likes, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterHighlightsTweetMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts, or null when the serving source does not report it.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies, or null when the serving source does not report it.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts or retweets, or null when the serving source does not report it.
	Retweets *int64 `json:"retweets,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App", or null when the serving source does not report it.
	Source *string `json:"source,omitempty"`
	// Text: The post text. Empty for media-only posts. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views, or null when the serving source does not report it.
	Views *int64 `json:"views,omitempty"`
}

// TwitterHighlightsTweetMedia is a generated object type.
type TwitterHighlightsTweetMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster frame when the serving source gives one, otherwise the video file. X media URLs on pbs.twimg.com are publicly fetchable without authentication.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterJobInput is the request body for X / Twitter Job (twitter.job).
type TwitterJobInput struct {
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
	// URL: Job URL (e.g. https://x.com/i/jobs/1914529810732474369) or the bare numeric job id.
	URL string `json:"url"`
}

// TwitterJobData is the data payload for X / Twitter Job (twitter.job).
type TwitterJobData struct {
	// ApplyURL: The employer's own application page. Populated whenever the provider has data for the entity.
	ApplyURL *string `json:"applyUrl,omitempty"`
	// CompanyID: X's id for the hiring company.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLogo: Company logo image URL.
	CompanyLogo *string `json:"companyLogo,omitempty"`
	// CompanyName: Name of the hiring company. Populated whenever the provider has data for the entity.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Full job description as plain text, one paragraph per line. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// ID: Numeric job id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: Where the job is based, as the employer wrote it; several places are separated by semicolons. Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// LocationType: Work arrangement as X reports it, e.g. "onsite", "remote" or "hybrid".
	LocationType *string `json:"locationType,omitempty"`
	// PostedByHandle: Handle of the account that posted the job, without the @.
	PostedByHandle *string `json:"postedByHandle,omitempty"`
	// PostedByID: Numeric X user id of the account that posted the job.
	PostedByID *string `json:"postedById,omitempty"`
	// Team: Team or department the job belongs to.
	Team *string `json:"team,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical x.com URL of the job listing. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TwitterListInput is the request body for X / Twitter List (twitter.list).
type TwitterListInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ListID: Numeric X list id, the number at the end of https://x.com/i/lists/<id> (e.g. 1585430245762441216).
	ListID string `json:"listId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterListData is the data payload for X / Twitter List (twitter.list).
type TwitterListData struct {
	// CreatedUtc: When the list was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: The list's description (may be empty).
	Description *string `json:"description,omitempty"`
	// FollowerCount: How many accounts follow the list.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// ID: Numeric X list id, as a string. The list lives at https://x.com/i/lists/<id>. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// MemberCount: How many accounts are members of the list.
	MemberCount *int64 `json:"memberCount,omitempty"`
	// Name: The list's name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OwnerID: Numeric X user id of the list's owner, as a string.
	OwnerID *string `json:"ownerId,omitempty"`
	// OwnerUsername: Handle of the list's owner, without the @ prefix.
	OwnerUsername *string `json:"ownerUsername,omitempty"`
	// Private: Whether the list is private.
	Private *bool `json:"private,omitempty"`
}

// TwitterListFollowersInput is the request body for X / Twitter List Followers (twitter.list_followers).
type TwitterListFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ListID: Numeric X list id, the number at the end of https://x.com/i/lists/<id> (e.g. 1585430245762441216).
	ListID string `json:"listId"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterListFollowersData is the data payload for X / Twitter List Followers (twitter.list_followers).
type TwitterListFollowersData struct {
	// Items: The list's followers. Populated whenever the provider has data for the entity.
	Items []TwitterListFollowersItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterListFollowersItem is a generated object type.
type TwitterListFollowersItem struct {
	// AvatarURL: URL of the account's profile image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: When the account was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location.
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// TwitterListMembersInput is the request body for X / Twitter List Members (twitter.list_members).
type TwitterListMembersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ListID: Numeric X list id, the number at the end of https://x.com/i/lists/<id> (e.g. 1585430245762441216).
	ListID string `json:"listId"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterListMembersData is the data payload for X / Twitter List Members (twitter.list_members).
type TwitterListMembersData struct {
	// Items: The list's members. Populated whenever the provider has data for the entity.
	Items []TwitterListMembersItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterListMembersItem is a generated object type.
type TwitterListMembersItem struct {
	// AvatarURL: URL of the account's profile image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: When the account was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location.
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// TwitterListTweetsInput is the request body for X / Twitter List Tweets (twitter.list_tweets).
type TwitterListTweetsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ListID: Numeric X list id, the number at the end of https://x.com/i/lists/<id> (e.g. 1585430245762441216).
	ListID string `json:"listId"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterListTweetsData is the data payload for X / Twitter List Tweets (twitter.list_tweets).
type TwitterListTweetsData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Tweets: Posts on the list's timeline in the order X shows them there, which is recent first but not strictly by post time. Populated whenever the provider has data for the entity.
	Tweets []TwitterListTweetsTweet `json:"tweets"`
}

// TwitterListTweetsTweet is a generated object type.
type TwitterListTweetsTweet struct {
	// AuthorHandle: Handle of the account that posted, without the @ prefix. Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Numeric X user id of the account that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Bookmark count.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Numeric post id, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Lang: Language code X detected for the post.
	Lang *string `json:"lang,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Quotes: Quote count.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Reply count.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Repost count.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the post. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Link to the post on x.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count.
	Views *int64 `json:"views,omitempty"`
}

// TwitterLiveStatusInput is the request body for X / Twitter Live Status (twitter.live_status).
type TwitterLiveStatusInput struct {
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
	// Username: The X (Twitter) username, without the @ prefix (e.g. nasa).
	Username string `json:"username"`
}

// TwitterLiveStatusData is the data payload for X / Twitter Live Status (twitter.live_status).
type TwitterLiveStatusData struct {
	// BroadcastID: Id of the live broadcast; null when the account is not live.
	BroadcastID *string `json:"broadcastId,omitempty"`
	// Live: Whether the account is broadcasting live on X right now.
	Live bool `json:"live"`
	// StartedUtc: UTC epoch timestamp in seconds (Unix time) the live broadcast started. Multiply by 1000 for a JS Date in milliseconds. Null when not live.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
	// Username: The username that was checked, as sent.
	Username string `json:"username"`
	// Viewers: How many people are watching the live broadcast; null when not live.
	Viewers *int64 `json:"viewers,omitempty"`
}

// TwitterPlaceInput is the request body for X / Twitter Place (twitter.place).
type TwitterPlaceInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PlaceID: X place id, a 16-character hex string as returned by twitter.places or found on a geotagged post.
	PlaceID string `json:"placeId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterPlaceData is the data payload for X / Twitter Place (twitter.place).
type TwitterPlaceData struct {
	// Country: Country name. Populated whenever the provider has data for the entity.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code. Populated whenever the provider has data for the entity.
	CountryCode *string `json:"countryCode,omitempty"`
	// FullName: Full place name with its region or country, e.g. "Paris, France". Populated whenever the provider has data for the entity.
	FullName *string `json:"fullName,omitempty"`
	// ID: X place id (a 16-character hex string). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Latitude: Latitude of the place's center. Populated whenever the provider has data for the entity.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the place's center. Populated whenever the provider has data for the entity.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Short place name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PlaceType: Kind of place as X reports it, e.g. "city", "admin", "country" or "poi". Populated whenever the provider has data for the entity.
	PlaceType *string `json:"placeType,omitempty"`
}

// TwitterPlacesInput is the request body for X / Twitter Place Search (twitter.places).
type TwitterPlacesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Place name to search for, e.g. a city, region or landmark.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterPlacesData is the data payload for X / Twitter Place Search (twitter.places).
type TwitterPlacesData struct {
	// Places: Places matching the query, in X's order (up to 20). Populated whenever the provider has data for the entity.
	Places []TwitterPlacesPlace `json:"places"`
}

// TwitterPlacesPlace is a generated object type.
type TwitterPlacesPlace struct {
	// Country: Country name. Populated whenever the provider has data for the entity.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code. Populated whenever the provider has data for the entity.
	CountryCode *string `json:"countryCode,omitempty"`
	// FullName: Full place name with its region or country, e.g. "Paris, France". Populated whenever the provider has data for the entity.
	FullName *string `json:"fullName,omitempty"`
	// ID: X place id (a 16-character hex string). Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Latitude: Latitude of the place's center. Populated whenever the provider has data for the entity.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the place's center. Populated whenever the provider has data for the entity.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Short place name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PlaceType: Kind of place as X reports it, e.g. "city", "admin", "country" or "poi". Populated whenever the provider has data for the entity.
	PlaceType *string `json:"placeType,omitempty"`
}

// TwitterProfileInput is the request body for Twitter Profile (twitter.profile).
type TwitterProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `likesCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterProfileData is the data payload for Twitter Profile (twitter.profile).
type TwitterProfileData struct {
	// AffiliatesCount: Number of affiliated accounts an organization account lists. Null for an account without affiliates, or when the serving source does not report it.
	AffiliatesCount *int64 `json:"affiliatesCount,omitempty"`
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: Populated whenever the provider has data for the entity.
	Bio string `json:"bio"`
	// CoverURL: Profile banner image URL of the account.
	CoverURL *string `json:"coverUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	Followers   int64  `json:"followers"`
	Following   int64  `json:"following"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// LikesCount: Number of posts the account has liked. Null when the serving source does not report it.
	LikesCount *int64 `json:"likesCount,omitempty"`
	// ListedCount: Number of public lists the account appears on. Null when the serving source does not report it.
	ListedCount *int64 `json:"listedCount,omitempty"`
	// Location: Location text on the account's profile.
	Location *string `json:"location,omitempty"`
	// MediaCount: Number of media items the account has posted.
	MediaCount *int64 `json:"mediaCount,omitempty"`
	// PinnedPostIDs: Ids of the posts pinned to the account's profile.
	PinnedPostIDs []string `json:"pinnedPostIds,omitempty"`
	// Private: Whether the account is protected (private).
	Private *bool `json:"private,omitempty"`
	Tweets  int64 `json:"tweets"`
	// VerificationType: Organization verification X shows on the account, such as Business or Government. Null when the account has none, or when the serving source does not report it.
	VerificationType *string `json:"verificationType,omitempty"`
	Verified         bool    `json:"verified"`
	Website          string  `json:"website"`
}

// TwitterProfileAboutInput is the request body for X / Twitter Profile About (twitter.profile_about).
type TwitterProfileAboutInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `accountBasedInAccurate`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterProfileAboutData is the data payload for X / Twitter Profile About (twitter.profile_about).
type TwitterProfileAboutData struct {
	// AccountBasedIn: The country or region X shows the account as based in on its About this account page, e.g. "Europe" or "United States". Null when X shows none. Populated whenever the provider has data for the entity.
	AccountBasedIn *string `json:"accountBasedIn,omitempty"`
	// AccountBasedInAccurate: Whether X marks the based-in location as accurate (false when X notes it may be affected by a VPN or travel), or null when the serving source does not report it.
	AccountBasedInAccurate *bool `json:"accountBasedInAccurate,omitempty"`
	// AvatarURL: URL of the account's profile image, or null when the serving source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day. Null when the serving source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: The account's display name, or null when the serving source does not report it.
	DisplayName *string `json:"displayName,omitempty"`
	// Handle: The account's handle, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Numeric X user id of the account, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IdentityVerified: Whether the account holder verified their government ID with X, or null when the serving source does not report it.
	IdentityVerified *bool `json:"identityVerified,omitempty"`
	// Private: Whether the account is protected (private), or null when the serving source does not report it.
	Private *bool `json:"private,omitempty"`
	// SignupSource: Where X says the account was created, e.g. "Europe App Store" or "Web", or null when the serving source does not report it.
	SignupSource *string `json:"signupSource,omitempty"`
	// UsernameChanges: How many times the account has changed its username, or null when the serving source does not report it.
	UsernameChanges *int64 `json:"usernameChanges,omitempty"`
	// UsernameLastChangedUtc: UTC epoch timestamp in seconds (Unix time) of the last username change. Multiply by 1000 for a JS Date in milliseconds. Null when the account never changed it or the serving source does not report it.
	UsernameLastChangedUtc *float64 `json:"usernameLastChangedUtc,omitempty"`
	// Verified: Whether the account has a blue (paid) verification checkmark, or null when the serving source does not report it.
	Verified *bool `json:"verified,omitempty"`
	// VerifiedSinceUtc: UTC epoch timestamp in seconds (Unix time) the account has been verified since. Multiply by 1000 for a JS Date in milliseconds. Null when it is not verified or the serving source does not report it.
	VerifiedSinceUtc *float64 `json:"verifiedSinceUtc,omitempty"`
}

// TwitterQuotesInput is the request body for X / Twitter Post Quotes (twitter.quotes).
type TwitterQuotesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of quote posts.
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
	// URL: Full URL of the X (Twitter) post whose quote posts to list (e.g. https://x.com/NASA/status/2128596701346767117).
	URL string `json:"url"`
}

// TwitterQuotesData is the data payload for X / Twitter Post Quotes (twitter.quotes).
type TwitterQuotesData struct {
	// Items: Posts that quote the requested post, one page at a time. Populated whenever the provider has data for the entity.
	Items []TwitterQuotesItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of quote posts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterQuotesItem is a generated object type.
type TwitterQuotesItem struct {
	// AuthorHandle: Handle of the post's author, without the @ prefix. Empty when the source omits it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorName: Display name of the post's author. Empty when the source omits it.
	AuthorName *string `json:"authorName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric id, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// LikeCount: Number of likes on the post. Null when the source does not report it.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// QuoteCount: Number of quote posts of the post. Null when the source does not report it.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Number of replies to the post. Null when the source does not report it.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RepostCount: Number of reposts of the post. Null when the source does not report it.
	RepostCount *int64 `json:"repostCount,omitempty"`
	// Text: The post's text. Empty for a media-only post with no text.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// ViewCount: Number of views of the post. Null when the source does not report it.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterRepliesInput is the request body for X / Twitter Post Replies (twitter.replies).
type TwitterRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of replies.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Most replies to return (1-40, default 40). Ignored on sources that page: each call returns one full page of up to about 36 replies, never trimmed; follow nextCursor for more. Sources that cannot page return up to `limit` replies in one call with no nextCursor, and per-result ones cost less at lower limits; a source that bills its native page may cost up to the advertised request price.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the X (Twitter) post to fetch replies for (e.g. https://x.com/nasa/status/1846987139428634858).
	URL string `json:"url"`
}

// TwitterRepliesData is the data payload for X / Twitter Post Replies (twitter.replies).
type TwitterRepliesData struct {
	// Items: Reply records for the requested post. Populated whenever the provider has data for the entity.
	Items []TwitterRepliesItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of replies, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterRepliesItem is a generated object type.
type TwitterRepliesItem struct {
	// AuthorHandle: Screen name / handle of the reply's author, without the @ prefix.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the reply's author, as a string. Null when the serving source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the reply's author. Null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the reply's author. Empty when the upstream omits it.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorVerified: Whether the reply's author carries an X blue verification badge. Null when the serving source does not report it.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// BookmarkCount: Number of bookmarks of this reply. Null when the serving source does not report it.
	BookmarkCount *int64 `json:"bookmarkCount,omitempty"`
	// ConversationID: Id of the conversation the reply belongs to, as a string.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The reply's numeric tweet ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Lang: Language code X detected for the reply. Null when the serving source does not report it.
	Lang *string `json:"lang,omitempty"`
	// LikeCount: Number of likes on this reply.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterRepliesItemMedia `json:"media,omitempty"`
	// Place: Place the author tagged on the reply. Null when the reply has no tagged place, or when the serving source does not report it.
	Place *TwitterRepliesItemPlace `json:"place,omitempty"`
	// QuoteCount: Number of quote tweets of this reply.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Number of replies to this reply.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RepostCount: Number of reposts/retweets of this reply.
	RepostCount *int64 `json:"repostCount,omitempty"`
	// Text: The reply's text. Empty for media-only replies with no text.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the reply, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// ViewCount: Number of views of this reply. Null when the source does not report it, as for posts older than X view counts.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterRepliesItemMedia is a generated object type.
type TwitterRepliesItemMedia struct {
	// DurationMs: Length of a video in milliseconds. Absent when the serving source does not report it.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame. X media URLs on pbs.twimg.com are publicly fetchable without authentication; append ?name=orig for the full-resolution original.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterRepliesItemPlace is a generated object type.
//
// Place the author tagged on the reply. Null when the reply has no tagged place, or when the serving source does not report it.
type TwitterRepliesItemPlace struct {
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: Two-letter country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// FullName: Full name of the place, such as Stockholm, Sweden.
	FullName *string `json:"fullName,omitempty"`
	// Name: Short name of the place, such as a city.
	Name *string `json:"name,omitempty"`
	// PlaceType: Kind of place X reports, such as city or country.
	PlaceType *string `json:"placeType,omitempty"`
}

// TwitterRetweetersInput is the request body for X / Twitter Post Reposters (twitter.retweeters).
type TwitterRetweetersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of reposters.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `avatarUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be empty on an account that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of the X (Twitter) post whose reposters to list (e.g. https://x.com/NASA/status/2128596701346767117).
	URL string `json:"url"`
}

// TwitterRetweetersData is the data payload for X / Twitter Post Reposters (twitter.retweeters).
type TwitterRetweetersData struct {
	// Items: Accounts that reposted the post, one page at a time. Populated whenever the provider has data for the entity.
	Items []TwitterRetweetersItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of reposters, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterRetweetersItem is a generated object type.
type TwitterRetweetersItem struct {
	// AvatarURL: URL of the account's profile image. Null when the source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio. Empty when it has none.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds. Some sources give only the day, then it is midnight UTC of that day. Null when the source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers the account has. Null when the source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts the account follows. Null when the source does not report it.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: The account's self-reported location. Null when the source does not report it.
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account shows X's blue verified check. Null when the source does not report it.
	Verified *bool `json:"verified,omitempty"`
}

// TwitterSearchInput is the request body for X / Twitter Search (twitter.search).
type TwitterSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of search results.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search query using X (Twitter) advanced-search syntax. IMPORTANT: bare terms are ANDed - a tweet must contain EVERY word, so a list of loosely related keywords matches nothing; use one short phrase or OR between alternatives (e.g. 'anyapi OR getanyapi'). When an operator follows an OR list, put the list in parentheses, e.g. '(anyapi OR getanyapi) -filter:replies': without them X applies the operator to the last alternative only, so such a query still runs as X reads it and the response's hint carries the corrected query. You can embed X advanced-search operators directly in the query to filter results: from:username and to:username (author or recipient), since:YYYY-MM-DD and until:YYYY-MM-DD (date range), min_faves:N, min_retweets:N, min_replies:N (engagement floors), "exact phrase", -term to exclude, filter:media and filter:links and -filter:replies (content filters), lang:en, near:city, and geocode:lat,long,radius. Examples: 'from:OpenAI', 'AI agents min_faves:500 -filter:replies', 'nvidia since:2026-01-01 until:2026-03-01'. A query with no matches returns an empty items array; prefer the fewest words that identify the topic.
	Query string `json:"query"`
	// QueryType: Which posts to return: 'Latest' (newest first, the default), 'Top' (most popular), 'Photos' (newest posts with images), or 'Videos' (newest posts with video). Photos and Videos search your query as written with filter:images or filter:videos added after it, so they cost the same as a Latest search.
	QueryType *string `json:"queryType,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `quotedPost`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterSearchData is the data payload for X / Twitter Search (twitter.search).
type TwitterSearchData struct {
	// Items: Tweet records: text, author profile, timestamp, and engagement metrics (likes, retweets, replies, views). Populated whenever the provider has data for the entity.
	Items []TwitterSearchItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of search results, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterSearchItem is a generated object type.
type TwitterSearchItem struct {
	// AuthorBio: Profile bio of the account that posted. Null when the account shows none or the serving source does not report it.
	AuthorBio *string `json:"authorBio,omitempty"`
	// AuthorCreatedUtc: UTC epoch timestamp in seconds (Unix time) the posting account was created. Multiply by 1000 for a JS Date in milliseconds. Null when the serving source does not report it.
	AuthorCreatedUtc *float64 `json:"authorCreatedUtc,omitempty"`
	// AuthorFollowers: Follower count of the account that posted.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorFollowing: How many accounts the posting account follows. Null when the serving source does not report it.
	AuthorFollowing *int64 `json:"authorFollowing,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorLocation: Location text on the posting account's profile. Null when the account shows none or the serving source does not report it.
	AuthorLocation *string `json:"authorLocation,omitempty"`
	// AuthorName: Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorTweetCount: How many posts the posting account has made. Null when the serving source does not report it.
	AuthorTweetCount *int64 `json:"authorTweetCount,omitempty"`
	// AuthorUsername: Populated whenever the provider has data for the entity.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// AuthorVerificationType: Kind of verification the posting account holds, such as Business or Government. Null when it holds none of these or the serving source does not report it.
	AuthorVerificationType *string `json:"authorVerificationType,omitempty"`
	AuthorVerified         *bool   `json:"authorVerified,omitempty"`
	BookmarkCount          *int64  `json:"bookmarkCount,omitempty"`
	ConversationID         *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// InReplyToID: Id of the post this post directly replies to, as a string, or null when the post is not a reply.
	InReplyToID *string `json:"inReplyToId,omitempty"`
	// InReplyToUserID: Numeric X user id of the account this post directly replies to, as a string, or null when the post is not a reply or the serving source does not report it.
	InReplyToUserID *string `json:"inReplyToUserId,omitempty"`
	// InReplyToUsername: Username of the account this post directly replies to, without the @, or null when the post is not a reply or the serving source does not report it.
	InReplyToUsername *string `json:"inReplyToUsername,omitempty"`
	IsReply           *bool   `json:"isReply,omitempty"`
	Lang              *string `json:"lang,omitempty"`
	LikeCount         *int64  `json:"likeCount,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media      []TwitterSearchItemMedia `json:"media,omitempty"`
	QuoteCount *int64                   `json:"quoteCount,omitempty"`
	// QuotedPost: The post this post quotes, with its id, url, text and author username, and where the serving source reports them its author name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
	QuotedPost   *TwitterSearchItemQuotedPost `json:"quotedPost,omitempty"`
	ReplyCount   *int64                       `json:"replyCount,omitempty"`
	RetweetCount *int64                       `json:"retweetCount,omitempty"`
	// RetweetedPost: The post this post retweets, with its id, url, text and author username, and where the serving source reports them its author name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
	RetweetedPost *TwitterSearchItemRetweetedPost `json:"retweetedPost,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App". Null when the serving source does not report it.
	Source *string `json:"source,omitempty"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// ViewCount: Number of views. Null when the source does not report it, as for posts older than X view counts.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterSearchItemMedia is a generated object type.
type TwitterSearchItemMedia struct {
	// DurationMs: Length of the video in milliseconds. Present only for videos whose source reports it.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame. X media URLs on pbs.twimg.com are publicly fetchable without authentication; append ?name=orig for the full-resolution original.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterSearchItemQuotedPost is a generated object type.
//
// The post this post quotes, with its id, url, text and author username, and where the serving source reports them its author name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
type TwitterSearchItemQuotedPost struct {
	// AuthorName: Display name of the account that posted the quoted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the quoted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// BookmarkCount: Bookmark count of the quoted post.
	BookmarkCount *int64 `json:"bookmarkCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the quoted post was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the quoted post, as a string.
	ID *string `json:"id,omitempty"`
	// LikeCount: Like count of the quoted post.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Media: Photo, video, and GIF attachments on the quoted post.
	Media []TwitterSearchItemQuotedPostMedia `json:"media,omitempty"`
	// QuoteCount: Quote count of the quoted post.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Reply count of the quoted post.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RetweetCount: Retweet count of the quoted post.
	RetweetCount *int64 `json:"retweetCount,omitempty"`
	// Text: Text of the quoted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the quoted post on X.
	URL *string `json:"url,omitempty"`
	// ViewCount: View count of the quoted post.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterSearchItemQuotedPostMedia is a generated object type.
type TwitterSearchItemQuotedPostMedia struct {
	// DurationMs: Length of the video in milliseconds. Present only for videos whose source reports it.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterSearchItemRetweetedPost is a generated object type.
//
// The post this post retweets, with its id, url, text and author username, and where the serving source reports them its author name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
type TwitterSearchItemRetweetedPost struct {
	// AuthorName: Display name of the account that posted the retweeted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the retweeted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// BookmarkCount: Bookmark count of the retweeted post.
	BookmarkCount *int64 `json:"bookmarkCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the retweeted post was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the retweeted post, as a string.
	ID *string `json:"id,omitempty"`
	// LikeCount: Like count of the retweeted post.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Media: Photo, video, and GIF attachments on the retweeted post.
	Media []TwitterSearchItemRetweetedPostMedia `json:"media,omitempty"`
	// QuoteCount: Quote count of the retweeted post.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Reply count of the retweeted post.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RetweetCount: Retweet count of the retweeted post.
	RetweetCount *int64 `json:"retweetCount,omitempty"`
	// Text: Text of the retweeted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the retweeted post on X.
	URL *string `json:"url,omitempty"`
	// ViewCount: View count of the retweeted post.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterSearchItemRetweetedPostMedia is a generated object type.
type TwitterSearchItemRetweetedPostMedia struct {
	// DurationMs: Length of the video in milliseconds. Present only for videos whose source reports it.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterSearchCommunitiesInput is the request body for X / Twitter Community Search (twitter.search_communities).
type TwitterSearchCommunitiesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of communities.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to match against X (Twitter) community names and topics (e.g. artificial intelligence).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterSearchCommunitiesData is the data payload for X / Twitter Community Search (twitter.search_communities).
type TwitterSearchCommunitiesData struct {
	// Communities: Matching X (Twitter) communities. Search returns a summary record; pass url to twitter.community for the full detail, or to twitter.community_tweets for its posts. Populated whenever the provider has data for the entity.
	Communities []TwitterSearchCommunitiesCommunitie `json:"communities"`
	// NextCursor: Opaque cursor for the next page of communities, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// TwitterSearchCommunitiesCommunitie is a generated object type.
type TwitterSearchCommunitiesCommunitie struct {
	// ID: Community identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// MemberCount: Number of members in the community.
	MemberCount int64 `json:"memberCount"`
	// Name: Community name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Nsfw: Whether the community is flagged as not safe for work.
	Nsfw bool `json:"nsfw"`
	// Topic: The community's primary topic label (may be empty).
	Topic string `json:"topic"`
	// URL: Canonical URL of the community on X. Pass it to twitter.community or twitter.community_tweets. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TwitterSearchListsInput is the request body for X / Twitter Search Lists (twitter.search_lists).
type TwitterSearchListsInput struct {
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
	// Query: Keyword to match against list names and descriptions.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterSearchListsData is the data payload for X / Twitter Search Lists (twitter.search_lists).
type TwitterSearchListsData struct {
	// Items: Lists matching the keyword. Populated whenever the provider has data for the entity.
	Items []TwitterSearchListsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterSearchListsItem is a generated object type.
type TwitterSearchListsItem struct {
	// CreatedUtc: When the list was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: The list's description (may be empty).
	Description *string `json:"description,omitempty"`
	// FollowerCount: How many accounts follow the list.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// ID: Numeric X list id, as a string. The list lives at https://x.com/i/lists/<id>. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// MemberCount: How many accounts are members of the list.
	MemberCount *int64 `json:"memberCount,omitempty"`
	// Name: The list's name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OwnerID: Numeric X user id of the list's owner, as a string.
	OwnerID *string `json:"ownerId,omitempty"`
	// OwnerUsername: Handle of the list's owner, without the @ prefix.
	OwnerUsername *string `json:"ownerUsername,omitempty"`
	// Private: Whether the list is private.
	Private *bool `json:"private,omitempty"`
}

// TwitterSearchUsersInput is the request body for X / Twitter User Search (twitter.search_users).
type TwitterSearchUsersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of accounts.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to match against X (Twitter) handles, display names, and profile bios. This is the People tab of X search: pass a topic ('ai agents'), a name ('Elon Musk'), or a handle ('openai') and get back accounts, not posts. Use twitter.search for posts.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `location`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterSearchUsersData is the data payload for X / Twitter User Search (twitter.search_users).
type TwitterSearchUsersData struct {
	// NextCursor: Opaque cursor for the next page of accounts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Users: Matching X (Twitter) accounts, normalized to a compact profile record. Populated whenever the provider has data for the entity.
	Users []TwitterSearchUsersUser `json:"users"`
}

// TwitterSearchUsersUser is a generated object type.
type TwitterSearchUsersUser struct {
	// AvatarURL: URL of the account's profile image. Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: The account's profile bio/description (may be empty).
	Bio string `json:"bio"`
	// CanDm: Whether the account accepts direct messages; null when the serving source does not return it. Name it in requireFields to be served by a source that does.
	CanDm *bool `json:"canDm,omitempty"`
	// CoverURL: Profile banner image URL of the account.
	CoverURL *string `json:"coverUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// Followers: How many followers this account has.
	Followers int64 `json:"followers"`
	// Following: How many accounts this account follows.
	Following int64 `json:"following"`
	// ID: The account's numeric X user id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ListedCount: Number of public lists the account appears on; null when the serving source does not return it. Name it in requireFields to be served by a source that does.
	ListedCount *int64 `json:"listedCount,omitempty"`
	// Location: The account's self-reported location (may be empty); null when the serving source does not return locations. Name it in requireFields to be served by a source that does.
	Location *string `json:"location"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Posts: How many posts this account has published.
	Posts int64 `json:"posts"`
	// ProfileURL: Canonical URL of the account's X profile. Populated whenever the provider has data for the entity.
	ProfileURL string `json:"profileUrl"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account carries the blue verification check.
	Verified bool `json:"verified"`
}

// TwitterSimilarAccountsInput is the request body for X / Twitter Similar Accounts (twitter.similar_accounts).
type TwitterSimilarAccountsInput struct {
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
	// Username: The X (Twitter) username, without the @ prefix (e.g. nasa).
	Username string `json:"username"`
}

// TwitterSimilarAccountsData is the data payload for X / Twitter Similar Accounts (twitter.similar_accounts).
type TwitterSimilarAccountsData struct {
	// Items: Accounts X recommends as similar, in X's order. Empty when X lists none.
	Items []TwitterSimilarAccountsItem `json:"items"`
}

// TwitterSimilarAccountsItem is a generated object type.
type TwitterSimilarAccountsItem struct {
	// AvatarURL: URL of the account's profile image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location (may be empty).
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account has a verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// TwitterSpaceInput is the request body for X / Twitter Space (twitter.space).
type TwitterSpaceInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `speakers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a Space that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Space URL (e.g. https://x.com/i/spaces/1OyKAVveDNnGb) or the bare Space id.
	URL string `json:"url"`
}

// TwitterSpaceData is the data payload for X / Twitter Space (twitter.space).
type TwitterSpaceData struct {
	// Admins: Host and co-hosts of the Space.
	Admins []TwitterSpaceAdmin `json:"admins,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// EndedUtc: UTC epoch timestamp in seconds (Unix time) the Space ended, or null while it runs. Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// HostHandle: Handle of the host, without the @. Populated whenever the provider has data for the entity.
	HostHandle *string `json:"hostHandle,omitempty"`
	// HostID: Numeric X user id of the host.
	HostID *string `json:"hostId,omitempty"`
	// HostName: Display name of the host. Populated whenever the provider has data for the entity.
	HostName *string `json:"hostName,omitempty"`
	// ID: Space id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// LiveListenerCount: Total listeners who joined while the Space was live.
	LiveListenerCount *int64 `json:"liveListenerCount,omitempty"`
	// ReplayAvailable: Whether the host kept a replay of the Space.
	ReplayAvailable *bool `json:"replayAvailable,omitempty"`
	// ReplayViewCount: Number of times the replay was played.
	ReplayViewCount *int64 `json:"replayViewCount,omitempty"`
	// ScheduledStartUtc: UTC epoch timestamp in seconds (Unix time) the Space was scheduled to start, or null when it was not scheduled. Multiply by 1000 for a JS Date in milliseconds.
	ScheduledStartUtc *float64 `json:"scheduledStartUtc,omitempty"`
	// Speakers: Accounts on stage as speakers (not the hosts).
	Speakers []TwitterSpaceSpeaker `json:"speakers,omitempty"`
	// StartedUtc: UTC epoch timestamp in seconds (Unix time) the Space started, or null before it starts. Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
	// State: Space state as X reports it, e.g. "Running", "Ended" or "NotStarted". Populated whenever the provider has data for the entity.
	State string `json:"state"`
	// StreamURL: The live HLS playlist (.m3u8) URL of the Space's audio while the Space is live, else null. Null also when the serving source does not report it; name streamUrl in requireFields to be served by a source that does.
	StreamURL *string `json:"streamUrl,omitempty"`
	// Title: Space title; empty or null when the host set none. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Canonical x.com URL of the Space. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TwitterSpaceAdmin is a generated object type.
type TwitterSpaceAdmin struct {
	// AvatarURL: Profile image URL.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// ID: Numeric X user id.
	ID *string `json:"id,omitempty"`
	// Name: Display name.
	Name *string `json:"name,omitempty"`
	// Username: Handle, without the @.
	Username string `json:"username"`
}

// TwitterSpaceSpeaker is a generated object type.
type TwitterSpaceSpeaker struct {
	// AvatarURL: Profile image URL.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// ID: Numeric X user id.
	ID *string `json:"id,omitempty"`
	// Name: Display name.
	Name *string `json:"name,omitempty"`
	// Username: Handle, without the @.
	Username string `json:"username"`
}

// TwitterThreadInput is the request body for X / Twitter Tweet Thread (twitter.thread).
type TwitterThreadInput struct {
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
	// URL: Canonical x.com or twitter.com status URL with a numeric tweet ID. Any tweet in the self-thread can be supplied; the provider resolves the thread root.
	URL string `json:"url"`
}

// TwitterThreadData is the data payload for X / Twitter Tweet Thread (twitter.thread).
type TwitterThreadData struct {
	Author TwitterThreadDataAuthor `json:"author"`
	// Complete: Whether the provider reached the end of the self-thread without hitting its internal cap.
	Complete bool `json:"complete"`
	// ConversationID: Conversation ID shared by the self-thread tweets. Populated whenever the provider has data for the entity.
	ConversationID string `json:"conversationId"`
	// ThreadLength: Number of tweets returned in the self-thread.
	ThreadLength int64 `json:"threadLength"`
	// Tweets: Ordered self-thread tweets. Replies from other users are excluded. Populated whenever the provider has data for the entity.
	Tweets []TwitterThreadTweet `json:"tweets"`
}

// TwitterThreadDataAuthor is a generated object type.
type TwitterThreadDataAuthor struct {
	// AvatarURL: Avatar image URL of the author.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: Bio text on the author's profile.
	Bio *string `json:"bio,omitempty"`
	// BlueVerified: Whether the author carries an X blue verification badge.
	BlueVerified *bool `json:"blueVerified,omitempty"`
	// CoverURL: Profile banner image URL of the author.
	CoverURL *string `json:"coverUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the author's account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: Follower count of the author.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Number of accounts the author follows.
	Following *int64 `json:"following,omitempty"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: Location text on the author's profile.
	Location *string `json:"location,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// URL: Canonical X profile URL of the thread's author.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the author carries a legacy X verification badge.
	Verified *bool `json:"verified,omitempty"`
}

// TwitterThreadTweet is a generated object type.
type TwitterThreadTweet struct {
	// AuthorHandle: Populated whenever the provider has data for the entity.
	AuthorHandle string `json:"authorHandle"`
	// AuthorID: Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorName: Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// BookmarkCount: Bookmark count of the post.
	BookmarkCount  *int64 `json:"bookmarkCount,omitempty"`
	ConversationID string `json:"conversationId"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID          string  `json:"id"`
	InReplyToID *string `json:"inReplyToId"`
	// IsReply: Whether the post is a reply to another post.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Two-letter language code X detected for the post.
	Lang *string `json:"lang,omitempty"`
	// LikeCount: Like count of the post.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterThreadTweetMedia `json:"media,omitempty"`
	// QuoteCount: Quote count of the post.
	QuoteCount *int64 `json:"quoteCount,omitempty"`
	// ReplyCount: Reply count of the post.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RepostCount: Repost count of the post.
	RepostCount *int64 `json:"repostCount,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App".
	Source *string `json:"source,omitempty"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// ViewCount: View count of the post.
	ViewCount *int64 `json:"viewCount,omitempty"`
}

// TwitterThreadTweetMedia is a generated object type.
type TwitterThreadTweetMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame. X media URLs on pbs.twimg.com are publicly fetchable without authentication; append ?name=orig for the full-resolution original.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterTrendLocationsInput is the request body for X / Twitter Trend Locations (twitter.trend_locations).
type TwitterTrendLocationsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `parentId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a location that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterTrendLocationsData is the data payload for X / Twitter Trend Locations (twitter.trend_locations).
type TwitterTrendLocationsData struct {
	// Locations: Every place X publishes trends for, worldwide first. Populated whenever the provider has data for the entity.
	Locations []TwitterTrendLocationsLocation `json:"locations"`
}

// TwitterTrendLocationsLocation is a generated object type.
type TwitterTrendLocationsLocation struct {
	// Country: Country name; empty or null for worldwide. Populated whenever the provider has data for the entity.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code; null for worldwide. Populated whenever the provider has data for the entity.
	CountryCode *string `json:"countryCode,omitempty"`
	// ID: Location id (Yahoo WOEID) X files this location under. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Name: Location name; pass it to twitter.trends as its location. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ParentID: Location id of the enclosing location (a town's country).
	ParentID *string `json:"parentId,omitempty"`
	// PlaceType: Kind of location, e.g. "Supername" (worldwide), "Country" or "Town". Populated whenever the provider has data for the entity.
	PlaceType *string `json:"placeType,omitempty"`
}

// TwitterTrendsInput is the request body for X / Twitter Trends (twitter.trends).
type TwitterTrendsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of ranked trends to return (1-50, default 50).
	Limit *int64 `json:"limit,omitempty"`
	// Location: Country name, city name, or ISO country code. Omit for worldwide trends.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `promoted`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a trend that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterTrendsData is the data payload for X / Twitter Trends (twitter.trends).
type TwitterTrendsData struct {
	// AsOfUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	AsOfUtc float64 `json:"asOfUtc"`
	// Items: Current trends in X's own ranking order. Distinct ranks may carry the same trend name. Populated whenever the provider has data for the entity.
	Items []TwitterTrendsItem `json:"items"`
	// Location: Resolved X trend-location name. Populated whenever the provider has data for the entity.
	Location string `json:"location"`
	// LocationID: Resolved Yahoo WOEID used by X, exposed as a stable location identifier. Populated whenever the provider has data for the entity.
	LocationID string `json:"locationId"`
}

// TwitterTrendsItem is a generated object type.
type TwitterTrendsItem struct {
	// IsHashtag: Whether the trend text is a hashtag.
	IsHashtag *bool `json:"isHashtag,omitempty"`
	// Name: Trend text displayed by X. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Promoted: Whether X marks the trend as promoted.
	Promoted *bool `json:"promoted,omitempty"`
	// Query: Search query corresponding to the trend. Populated whenever the provider has data for the entity.
	Query string `json:"query"`
	// Rank: One-based position in X's trend ranking. Populated whenever the provider has data for the entity.
	Rank int64 `json:"rank"`
	// URL: X search URL for the trend.
	URL *string `json:"url,omitempty"`
}

// TwitterTweetInput is the request body for Twitter Tweet (twitter.tweet).
type TwitterTweetInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `videoUrl` or `width`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a tweet that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Canonical x.com or twitter.com status URL with a numeric tweet ID, including /i/web/status and media-share variants.
	URL string `json:"url"`
}

// TwitterTweetData is the data payload for Twitter Tweet (twitter.tweet).
type TwitterTweetData struct {
	// AuthorFollowers: Follower count of the account that posted, or null when the serving source does not report it.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorHandle: Handle of the account that posted.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Populated whenever the provider has data for the entity.
	AuthorID string `json:"authorId"`
	// AuthorImage: Avatar image URL of the account that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorVerificationType: Organization verification X shows on the posting account, Business or Government, or null when the account has none or the serving source does not report it.
	AuthorVerificationType *string `json:"authorVerificationType,omitempty"`
	// AuthorVerified: Whether the posting account carries an X blue verification badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	Bookmarks      int64 `json:"bookmarks"`
	// ConversationID: Id of the conversation the post belongs to, as a string: on a reply, the id of the post the conversation started with. Null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// InReplyToID: Id of the post this post directly replies to, as a string, or null when the post is not a reply.
	InReplyToID *string `json:"inReplyToId,omitempty"`
	// InReplyToUserID: Numeric X user id of the account this post directly replies to, as a string, or null when the post is not a reply or the serving source does not report it.
	InReplyToUserID *string `json:"inReplyToUserId,omitempty"`
	// InReplyToUsername: Username of the account this post directly replies to, without the @, or null when the post is not a reply or the serving source does not report it.
	InReplyToUsername *string `json:"inReplyToUsername,omitempty"`
	// Lang: Two-letter language code X detected for the post.
	Lang  *string `json:"lang,omitempty"`
	Likes int64   `json:"likes"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterTweetMedia `json:"media,omitempty"`
	// QuotedPost: The post this post quotes, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
	QuotedPost *TwitterTweetDataQuotedPost `json:"quotedPost,omitempty"`
	Quotes     int64                       `json:"quotes"`
	Replies    int64                       `json:"replies"`
	// RetweetedPost: The post this post retweets, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
	RetweetedPost *TwitterTweetDataRetweetedPost `json:"retweetedPost,omitempty"`
	Retweets      int64                          `json:"retweets"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Views: View count, or null when X does not report one for this tweet. Distinct from 0, which means the tweet has no views.
	Views *int64 `json:"views"`
}

// TwitterTweetMedia is a generated object type.
type TwitterTweetMedia struct {
	// DurationMs: Length of a video in milliseconds. Absent on photos and GIFs, and when the serving source does not report it.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media item. Absent when the serving source does not report it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame. X media URLs on pbs.twimg.com are publicly fetchable without authentication; append ?name=orig for the full-resolution original.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item. Absent when the serving source does not report it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterTweetDataQuotedPost is a generated object type.
//
// The post this post quotes, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
type TwitterTweetDataQuotedPost struct {
	// AuthorName: Display name of the account that posted the quoted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the quoted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// Bookmarks: Number of bookmarks of the quoted post.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the quoted post, as a string.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the quoted post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the quoted post. Empty when it has none.
	Media []TwitterTweetDataQuotedPostMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts of the quoted post.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies to the quoted post.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts of the quoted post.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the quoted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the quoted post on X.
	URL *string `json:"url,omitempty"`
	// Views: Number of views of the quoted post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterTweetDataQuotedPostMedia is a generated object type.
type TwitterTweetDataQuotedPostMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterTweetDataRetweetedPost is a generated object type.
//
// The post this post retweets, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
type TwitterTweetDataRetweetedPost struct {
	// AuthorName: Display name of the account that posted the retweeted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the retweeted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// Bookmarks: Number of bookmarks of the retweeted post.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the retweeted post, as a string.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the retweeted post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the retweeted post. Empty when it has none.
	Media []TwitterTweetDataRetweetedPostMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts of the retweeted post.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies to the retweeted post.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts of the retweeted post.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the retweeted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the retweeted post on X.
	URL *string `json:"url,omitempty"`
	// Views: Number of views of the retweeted post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterTweetDataRetweetedPostMedia is a generated object type.
type TwitterTweetDataRetweetedPostMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterTweetTranscriptInput is the request body for Twitter Tweet Transcript (twitter.tweet_transcript).
type TwitterTweetTranscriptInput struct {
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
	// URL: Tweet URL of the video to transcribe (e.g. https://x.com/TheoVon/status/1916982720317821050).
	URL string `json:"url"`
}

// TwitterTweetTranscriptData is the data payload for Twitter Tweet Transcript (twitter.tweet_transcript).
type TwitterTweetTranscriptData struct {
	Transcript string `json:"transcript"`
}

// TwitterUserArticlesInput is the request body for X / Twitter User Articles (twitter.user_articles).
type TwitterUserArticlesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `conversationId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterUserArticlesData is the data payload for X / Twitter User Articles (twitter.user_articles).
type TwitterUserArticlesData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Tweets: Articles the account published, newest first, each as the post that published it with the article's title and preview. Populated whenever the provider has data for the entity.
	Tweets []TwitterUserArticlesTweet `json:"tweets"`
}

// TwitterUserArticlesTweet is a generated object type.
type TwitterUserArticlesTweet struct {
	// ArticleID: Id of the X Article, as a string. The article reads at https://x.com/i/article/<articleId>. Populated whenever the provider has data for the entity.
	ArticleID *string `json:"articleId,omitempty"`
	// AuthorHandle: Handle of the account that posted, or null when the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string, or null when the serving source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted, or null when the serving source does not report it.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Number of bookmarks, or null when the serving source does not report it.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// ConversationID: Id of the conversation the post belongs to, as a string, or null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric tweet ID, represented as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool `json:"isPinned,omitempty"`
	// IsReply: Whether X marks the record as a reply. Certified Posts-tab captures use this for self-thread continuations, or null when the serving source does not report it.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Language code reported for the post, when available, or null when the serving source does not report it.
	Lang *string `json:"lang,omitempty"`
	// Likes: Number of likes, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []TwitterUserArticlesTweetMedia `json:"media,omitempty"`
	// PreviewText: The opening text of the article as X previews it, or null when the serving source does not report it.
	PreviewText *string `json:"previewText,omitempty"`
	// Quotes: Number of quote posts, or null when the serving source does not report it.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies, or null when the serving source does not report it.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts or retweets, or null when the serving source does not report it.
	Retweets *int64 `json:"retweets,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App", or null when the serving source does not report it.
	Source *string `json:"source,omitempty"`
	// Text: The post text. Empty for media-only posts. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: The article's title, or null when the serving source does not report it. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Canonical x.com URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views, or null when the serving source does not report it.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserArticlesTweetMedia is a generated object type.
type TwitterUserArticlesTweetMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster frame when the serving source gives one, otherwise the video file. X media URLs on pbs.twimg.com are publicly fetchable without authentication.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserListsInput is the request body for X / Twitter User Lists (twitter.user_lists).
type TwitterUserListsInput struct {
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
	// Type: owned returns the lists the account created; memberships returns the lists other accounts have added it to.
	Type *string `json:"type,omitempty"`
	// Username: The X (Twitter) username, without the @ prefix (e.g. swyx).
	Username string `json:"username"`
}

// TwitterUserListsData is the data payload for X / Twitter User Lists (twitter.user_lists).
type TwitterUserListsData struct {
	// Items: The account's lists. Populated whenever the provider has data for the entity.
	Items []TwitterUserListsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterUserListsItem is a generated object type.
type TwitterUserListsItem struct {
	// CreatedUtc: When the list was created. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: The list's description (may be empty).
	Description *string `json:"description,omitempty"`
	// FollowerCount: How many accounts follow the list.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// ID: Numeric X list id, as a string. The list lives at https://x.com/i/lists/<id>. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// MemberCount: How many accounts are members of the list.
	MemberCount *int64 `json:"memberCount,omitempty"`
	// Name: The list's name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OwnerID: Numeric X user id of the list's owner, as a string.
	OwnerID *string `json:"ownerId,omitempty"`
	// OwnerUsername: Handle of the list's owner, without the @ prefix.
	OwnerUsername *string `json:"ownerUsername,omitempty"`
	// Private: Whether the list is private.
	Private *bool `json:"private,omitempty"`
}

// TwitterUserMediaInput is the request body for X / Twitter User Media (twitter.user_media).
type TwitterUserMediaInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `conversationId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterUserMediaData is the data payload for X / Twitter User Media (twitter.user_media).
type TwitterUserMediaData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Tweets: Posts from the account's Media tab, newest first, each with its photo, video, or GIF attachments in media. Populated whenever the provider has data for the entity.
	Tweets []TwitterUserMediaTweet `json:"tweets"`
}

// TwitterUserMediaTweet is a generated object type.
type TwitterUserMediaTweet struct {
	// AuthorHandle: Handle of the account that posted, or null when the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string, or null when the serving source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted, or null when the serving source does not report it.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Number of bookmarks, or null when the serving source does not report it.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// ConversationID: Id of the conversation the post belongs to, as a string, or null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric tweet ID, represented as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool `json:"isPinned,omitempty"`
	// IsReply: Whether X marks the record as a reply. Certified Posts-tab captures use this for self-thread continuations, or null when the serving source does not report it.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Language code reported for the post, when available, or null when the serving source does not report it.
	Lang *string `json:"lang,omitempty"`
	// Likes: Number of likes, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterUserMediaTweetMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts, or null when the serving source does not report it.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies, or null when the serving source does not report it.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts or retweets, or null when the serving source does not report it.
	Retweets *int64 `json:"retweets,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App", or null when the serving source does not report it.
	Source *string `json:"source,omitempty"`
	// Text: The post text. Empty for media-only posts. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views, or null when the serving source does not report it.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserMediaTweetMedia is a generated object type.
type TwitterUserMediaTweetMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster frame when the serving source gives one, otherwise the video file. X media URLs on pbs.twimg.com are publicly fetchable without authentication.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserPostsInput is the request body for X / Twitter User Posts (twitter.user_posts).
type TwitterUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isPinned`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a tweet that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterUserPostsData is the data payload for X / Twitter User Posts (twitter.user_posts).
type TwitterUserPostsData struct {
	// NextCursor: Opaque cursor for the next native Posts-tab page, or null when no more pages are available.
	NextCursor *string `json:"nextCursor"`
	// Tweets: Posts in profile order. A pinned post may appear before otherwise reverse-chronological results. Populated whenever the provider has data for the entity.
	Tweets []TwitterUserPostsTweet `json:"tweets"`
}

// TwitterUserPostsTweet is a generated object type.
type TwitterUserPostsTweet struct {
	// AuthorHandle: Handle of the account that posted.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Number of bookmarks.
	Bookmarks int64 `json:"bookmarks"`
	// ConversationID: Id of the conversation the post belongs to, as a string.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric tweet ID, represented as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// InReplyToID: Id of the post this post directly replies to, as a string, or null when the post is not a reply or the serving source does not report it.
	InReplyToID *string `json:"inReplyToId,omitempty"`
	// InReplyToUserID: Numeric X user id of the account this post directly replies to, as a string, or null when the post is not a reply or the serving source does not report it.
	InReplyToUserID *string `json:"inReplyToUserId,omitempty"`
	// InReplyToUsername: Username of the account this post directly replies to, without the @, or null when the post is not a reply or the serving source does not report it.
	InReplyToUsername *string `json:"inReplyToUsername,omitempty"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool `json:"isPinned"`
	// IsReply: Whether X marks the record as a reply. Certified Posts-tab captures use this for self-thread continuations.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Language code reported for the post, when available.
	Lang *string `json:"lang,omitempty"`
	// Likes: Number of likes.
	Likes int64 `json:"likes"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterUserPostsTweetMedia `json:"media,omitempty"`
	// QuotedPost: The post this post quotes, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
	QuotedPost *TwitterUserPostsTweetQuotedPost `json:"quotedPost,omitempty"`
	// Quotes: Number of quote posts.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies.
	Replies int64 `json:"replies"`
	// RetweetedPost: The post this post retweets, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
	RetweetedPost *TwitterUserPostsTweetRetweetedPost `json:"retweetedPost,omitempty"`
	// Retweets: Number of reposts or retweets.
	Retweets int64 `json:"retweets"`
	// Source: Client the post was sent from, e.g. "Twitter Web App".
	Source *string `json:"source,omitempty"`
	// Text: The post text. Empty for media-only posts. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views.
	Views int64 `json:"views"`
}

// TwitterUserPostsTweetMedia is a generated object type.
type TwitterUserPostsTweetMedia struct {
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame. X media URLs on pbs.twimg.com are publicly fetchable without authentication; append ?name=orig for the full-resolution original.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// TwitterUserPostsTweetQuotedPost is a generated object type.
//
// The post this post quotes, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
type TwitterUserPostsTweetQuotedPost struct {
	// AuthorName: Display name of the account that posted the quoted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the quoted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// Bookmarks: Number of bookmarks of the quoted post.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the quoted post, as a string.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the quoted post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the quoted post. Empty when it has none.
	Media []TwitterUserPostsTweetQuotedPostMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts of the quoted post.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies to the quoted post.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts of the quoted post.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the quoted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the quoted post on X.
	URL *string `json:"url,omitempty"`
	// Views: Number of views of the quoted post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserPostsTweetQuotedPostMedia is a generated object type.
type TwitterUserPostsTweetQuotedPostMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserPostsTweetRetweetedPost is a generated object type.
//
// The post this post retweets, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
type TwitterUserPostsTweetRetweetedPost struct {
	// AuthorName: Display name of the account that posted the retweeted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the retweeted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// Bookmarks: Number of bookmarks of the retweeted post.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the retweeted post, as a string.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the retweeted post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the retweeted post. Empty when it has none.
	Media []TwitterUserPostsTweetRetweetedPostMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts of the retweeted post.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies to the retweeted post.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts of the retweeted post.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the retweeted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the retweeted post on X.
	URL *string `json:"url,omitempty"`
	// Views: Number of views of the retweeted post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserPostsTweetRetweetedPostMedia is a generated object type.
type TwitterUserPostsTweetRetweetedPostMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserRepliesInput is the request body for X / Twitter User Replies (twitter.user_replies).
type TwitterUserRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isPinned`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterUserRepliesData is the data payload for X / Twitter User Replies (twitter.user_replies).
type TwitterUserRepliesData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Tweets: Replies the account wrote, newest first. Each is a reply by the account; a page can hold fewer posts than the source's page size when the source mixes in other posts, which are left out. Populated whenever the provider has data for the entity.
	Tweets []TwitterUserRepliesTweet `json:"tweets"`
}

// TwitterUserRepliesTweet is a generated object type.
type TwitterUserRepliesTweet struct {
	// AuthorHandle: Handle of the account that posted, or null when the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string, or null when the serving source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted, or null when the serving source does not report it.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Number of bookmarks, or null when the serving source does not report it.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// ConversationID: Id of the conversation the post belongs to, as a string, or null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric tweet ID, represented as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool `json:"isPinned,omitempty"`
	// IsReply: Whether X marks the record as a reply. Certified Posts-tab captures use this for self-thread continuations, or null when the serving source does not report it.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Language code reported for the post, when available, or null when the serving source does not report it.
	Lang *string `json:"lang,omitempty"`
	// Likes: Number of likes, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterUserRepliesTweetMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts, or null when the serving source does not report it.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies, or null when the serving source does not report it.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts or retweets, or null when the serving source does not report it.
	Retweets *int64 `json:"retweets,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App", or null when the serving source does not report it.
	Source *string `json:"source,omitempty"`
	// Text: The post text. Empty for media-only posts. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views, or null when the serving source does not report it.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserRepliesTweetMedia is a generated object type.
type TwitterUserRepliesTweetMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster frame when the serving source gives one, otherwise the video file. X media URLs on pbs.twimg.com are publicly fetchable without authentication.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserRepostsInput is the request body for X / Twitter User Reposts (twitter.user_reposts).
type TwitterUserRepostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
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

// TwitterUserRepostsData is the data payload for X / Twitter User Reposts (twitter.user_reposts).
type TwitterUserRepostsData struct {
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Tweets: Posts the account reposted, newest repost first. Each record is the original post; repostedUtc says when the account reposted it. Populated whenever the provider has data for the entity.
	Tweets []TwitterUserRepostsTweet `json:"tweets"`
}

// TwitterUserRepostsTweet is a generated object type.
type TwitterUserRepostsTweet struct {
	// AuthorHandle: Handle of the account that posted, or null when the serving source does not report it.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string, or null when the serving source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted, or null when the serving source does not report it.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted, or null when the serving source does not report it.
	AuthorName *string `json:"authorName,omitempty"`
	// Bookmarks: Number of bookmarks, or null when the serving source does not report it.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// ConversationID: Id of the conversation the post belongs to, as a string, or null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The post's numeric tweet ID, represented as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool `json:"isPinned,omitempty"`
	// IsReply: Whether X marks the record as a reply. Certified Posts-tab captures use this for self-thread continuations, or null when the serving source does not report it.
	IsReply *bool `json:"isReply,omitempty"`
	// Lang: Language code reported for the post, when available, or null when the serving source does not report it.
	Lang *string `json:"lang,omitempty"`
	// Likes: Number of likes, or null when the serving source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []TwitterUserRepostsTweetMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts, or null when the serving source does not report it.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies, or null when the serving source does not report it.
	Replies *int64 `json:"replies,omitempty"`
	// RepostID: Id of the repost itself, as a string, or null when the serving source does not report it.
	RepostID *string `json:"repostId,omitempty"`
	// RepostedUtc: UTC epoch timestamp in seconds (Unix time) the account reposted the post. Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	RepostedUtc *float64 `json:"repostedUtc,omitempty"`
	// Retweets: Number of reposts or retweets, or null when the serving source does not report it.
	Retweets *int64 `json:"retweets,omitempty"`
	// Source: Client the post was sent from, e.g. "Twitter Web App", or null when the serving source does not report it.
	Source *string `json:"source,omitempty"`
	// Text: The post text. Empty for media-only posts. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Canonical x.com URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views, or null when the serving source does not report it.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserRepostsTweetMedia is a generated object type.
type TwitterUserRepostsTweetMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster frame when the serving source gives one, otherwise the video file. X media URLs on pbs.twimg.com are publicly fetchable without authentication.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserSubscriptionsInput is the request body for X / Twitter User Subscriptions (twitter.user_subscriptions).
type TwitterUserSubscriptionsInput struct {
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
	// Username: The X (Twitter) username, without the @ prefix (e.g. nasa).
	Username string `json:"username"`
}

// TwitterUserSubscriptionsData is the data payload for X / Twitter User Subscriptions (twitter.user_subscriptions).
type TwitterUserSubscriptionsData struct {
	// Items: Creator accounts this account subscribes to. Empty when it subscribes to none.
	Items []TwitterUserSubscriptionsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TwitterUserSubscriptionsItem is a generated object type.
type TwitterUserSubscriptionsItem struct {
	// AvatarURL: URL of the account's profile image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bio: The account's profile bio.
	Bio *string `json:"bio,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the account was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: How many followers this account has.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts this account follows.
	Following *int64 `json:"following,omitempty"`
	// ID: Numeric X user id of the account, as a string.
	ID *string `json:"id,omitempty"`
	// Location: The account's self-reported location (may be empty).
	Location *string `json:"location,omitempty"`
	// Name: The account's display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Username: The account's @ handle, without the @ prefix. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account has a verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// TwitterUserTweetsInput is the request body for X / Twitter User Tweets and Replies (twitter.user_tweets).
type TwitterUserTweetsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Twitter/X handle without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isPinned`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitterUserTweetsData is the data payload for X / Twitter User Tweets and Replies (twitter.user_tweets).
type TwitterUserTweetsData struct {
	// NextCursor: Opaque cursor for the next page when the selected lane supports pagination, otherwise null.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Tweets: Populated whenever the provider has data for the entity.
	Tweets []TwitterUserTweetsTweet `json:"tweets"`
}

// TwitterUserTweetsTweet is a generated object type.
type TwitterUserTweetsTweet struct {
	// AuthorHandle: Handle of the account that posted.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: Numeric X user id of the account that posted, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorImage: Avatar image URL of the account that posted.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the account that posted.
	AuthorName *string `json:"authorName,omitempty"`
	Bookmarks  int64   `json:"bookmarks"`
	// ConversationID: Id of the conversation the post belongs to, as a string: on a reply, the id of the post the conversation started with. Null when the serving source does not report it.
	ConversationID *string `json:"conversationId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// InReplyToID: Id of the post this post directly replies to, as a string, or null when the post is not a reply or the serving source does not report it.
	InReplyToID *string `json:"inReplyToId,omitempty"`
	// InReplyToUserID: Numeric X user id of the account this post directly replies to, as a string, or null when the post is not a reply or the serving source does not report it.
	InReplyToUserID *string `json:"inReplyToUserId,omitempty"`
	// InReplyToUsername: Username of the account this post directly replies to, without the @, or null when the post is not a reply or the serving source does not report it.
	InReplyToUsername *string `json:"inReplyToUsername,omitempty"`
	// IsPinned: Whether X marks the post as pinned on the profile, or null when the serving source does not publish it.
	IsPinned *bool   `json:"isPinned"`
	IsReply  *bool   `json:"isReply,omitempty"`
	Lang     *string `json:"lang,omitempty"`
	Likes    int64   `json:"likes"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none. An attachment the serving source returns with no image or video address is left out.
	Media []TwitterUserTweetsTweetMedia `json:"media,omitempty"`
	// QuotedPost: The post this post quotes, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
	QuotedPost *TwitterUserTweetsTweetQuotedPost `json:"quotedPost,omitempty"`
	Quotes     *int64                            `json:"quotes,omitempty"`
	Replies    int64                             `json:"replies"`
	// RetweetedPost: The post this post retweets, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
	RetweetedPost *TwitterUserTweetsTweetRetweetedPost `json:"retweetedPost,omitempty"`
	Retweets      int64                                `json:"retweets"`
	// Source: Client the post was sent from, e.g. "Twitter Web App".
	Source *string `json:"source,omitempty"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: Populated whenever the provider has data for the entity.
	URL   string `json:"url"`
	Views int64  `json:"views"`
}

// TwitterUserTweetsTweetMedia is a generated object type.
type TwitterUserTweetsTweetMedia struct {
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame. X media URLs on pbs.twimg.com are publicly fetchable without authentication; append ?name=orig for the full-resolution original.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// TwitterUserTweetsTweetQuotedPost is a generated object type.
//
// The post this post quotes, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post quotes nothing, when it is a retweet (the retweeted post's own quote is not repeated here), or when the serving source does not report the quoted post. Some sources report only its id and url, without its text or author; name quotedPost in requireFields to be served only by a source that reports all four.
type TwitterUserTweetsTweetQuotedPost struct {
	// AuthorName: Display name of the account that posted the quoted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the quoted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// Bookmarks: Number of bookmarks of the quoted post.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the quoted post, as a string.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the quoted post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the quoted post. Empty when it has none.
	Media []TwitterUserTweetsTweetQuotedPostMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts of the quoted post.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies to the quoted post.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts of the quoted post.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the quoted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the quoted post on X.
	URL *string `json:"url,omitempty"`
	// Views: Number of views of the quoted post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserTweetsTweetQuotedPostMedia is a generated object type.
type TwitterUserTweetsTweetQuotedPostMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterUserTweetsTweetRetweetedPost is a generated object type.
//
// The post this post retweets, with its id, url, text and author username, and, where the serving source reports them, its author's display name, creation time, engagement counts and media. Null when the post is not a retweet or the serving source does not report the retweeted post. Some sources report only its id and url, without its text or author; name retweetedPost in requireFields to be served only by a source that reports all four. The post's own text is unchanged: on a retweet some sources give it as "RT @user: ...".
type TwitterUserTweetsTweetRetweetedPost struct {
	// AuthorName: Display name of the account that posted the retweeted post.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorUsername: Username of the account that posted the retweeted post, without the @.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// Bookmarks: Number of bookmarks of the retweeted post.
	Bookmarks *int64 `json:"bookmarks,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Id of the retweeted post, as a string.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the retweeted post.
	Likes *int64 `json:"likes,omitempty"`
	// Media: Photo, video, and GIF attachments on the retweeted post. Empty when it has none.
	Media []TwitterUserTweetsTweetRetweetedPostMedia `json:"media,omitempty"`
	// Quotes: Number of quote posts of the retweeted post.
	Quotes *int64 `json:"quotes,omitempty"`
	// Replies: Number of replies to the retweeted post.
	Replies *int64 `json:"replies,omitempty"`
	// Retweets: Number of reposts of the retweeted post.
	Retweets *int64 `json:"retweets,omitempty"`
	// Text: Text of the retweeted post.
	Text *string `json:"text,omitempty"`
	// URL: Link to the retweeted post on X.
	URL *string `json:"url,omitempty"`
	// Views: Number of views of the retweeted post.
	Views *int64 `json:"views,omitempty"`
}

// TwitterUserTweetsTweetRetweetedPostMedia is a generated object type.
type TwitterUserTweetsTweetRetweetedPostMedia struct {
	// Height: Pixel height of the media item, when the source reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the source reports it.
	Width *int64 `json:"width,omitempty"`
}

// TwitterNamespace exposes typed methods for the twitter platform.
type TwitterNamespace struct {
	client *Client
}

// AccountStatus calls X / Twitter Account Status (slug "twitter.account_status").
//
// Check whether an X (Twitter) username belongs to an active account, a suspended one, or none at all (never created, deactivated or renamed), and whether an active account is protected, by username.
func (n *TwitterNamespace) AccountStatus(ctx context.Context, input TwitterAccountStatusInput, opts ...RequestOption) (*RunResult[TwitterAccountStatusData], error) {
	return runTyped[TwitterAccountStatusData](ctx, n.client, "twitter.account_status", input, opts...)
}

// Affiliates calls X / Twitter Affiliates (slug "twitter.affiliates").
//
// List the accounts affiliated with an organization's X (Twitter) account, as shown on its Affiliates tab, with each account's bio, follower counts and verification. Follow nextCursor for more.
func (n *TwitterNamespace) Affiliates(ctx context.Context, input TwitterAffiliatesInput, opts ...RequestOption) (*RunResult[TwitterAffiliatesData], error) {
	return runTyped[TwitterAffiliatesData](ctx, n.client, "twitter.affiliates", input, opts...)
}

// IterAffiliates iterates items across pages for X / Twitter Affiliates (slug "twitter.affiliates").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts affiliated with an organization's X (Twitter) account, as shown on its Affiliates tab, with each account's bio, follower counts and verification. Follow nextCursor for more.
func (n *TwitterNamespace) IterAffiliates(ctx context.Context, input TwitterAffiliatesInput, opts ...RequestOption) *Paginator[TwitterAffiliatesItem, TwitterAffiliatesData] {
	return newPaginator[TwitterAffiliatesItem, TwitterAffiliatesData](n.client, "twitter.affiliates", input, "items", "nextCursor", opts...)
}

// Article calls X / Twitter Article (slug "twitter.article").
//
// Get a public X long-form article from its wrapper post URL, including its author, engagement, cover image, and structured content blocks.
func (n *TwitterNamespace) Article(ctx context.Context, input TwitterArticleInput, opts ...RequestOption) (*RunResult[TwitterArticleData], error) {
	return runTyped[TwitterArticleData](ctx, n.client, "twitter.article", input, opts...)
}

// Community calls Twitter Community (slug "twitter.community").
//
// Fetch a Twitter/X community's public details (name, description, member count, join policy) by URL.
func (n *TwitterNamespace) Community(ctx context.Context, input TwitterCommunityInput, opts ...RequestOption) (*RunResult[TwitterCommunityData], error) {
	return runTyped[TwitterCommunityData](ctx, n.client, "twitter.community", input, opts...)
}

// CommunityMedia calls X / Twitter Community Media (slug "twitter.community_media").
//
// Fetch the Media tab of a public X (Twitter) community by its URL, as X shows it: posts with photos, videos or GIFs, plus posts whose only media is a link preview card, which come back with an empty media list. Cursor pagination.
func (n *TwitterNamespace) CommunityMedia(ctx context.Context, input TwitterCommunityMediaInput, opts ...RequestOption) (*RunResult[TwitterCommunityMediaData], error) {
	return runTyped[TwitterCommunityMediaData](ctx, n.client, "twitter.community_media", input, opts...)
}

// IterCommunityMedia iterates items across pages for X / Twitter Community Media (slug "twitter.community_media").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the Media tab of a public X (Twitter) community by its URL, as X shows it: posts with photos, videos or GIFs, plus posts whose only media is a link preview card, which come back with an empty media list. Cursor pagination.
func (n *TwitterNamespace) IterCommunityMedia(ctx context.Context, input TwitterCommunityMediaInput, opts ...RequestOption) *Paginator[TwitterCommunityMediaTweet, TwitterCommunityMediaData] {
	return newPaginator[TwitterCommunityMediaTweet, TwitterCommunityMediaData](n.client, "twitter.community_media", input, "tweets", "nextCursor", opts...)
}

// CommunityMembers calls X / Twitter Community Members (slug "twitter.community_members").
//
// Fetch the members of a public X (Twitter) community by its URL, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) CommunityMembers(ctx context.Context, input TwitterCommunityMembersInput, opts ...RequestOption) (*RunResult[TwitterCommunityMembersData], error) {
	return runTyped[TwitterCommunityMembersData](ctx, n.client, "twitter.community_members", input, opts...)
}

// IterCommunityMembers iterates items across pages for X / Twitter Community Members (slug "twitter.community_members").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the members of a public X (Twitter) community by its URL, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) IterCommunityMembers(ctx context.Context, input TwitterCommunityMembersInput, opts ...RequestOption) *Paginator[TwitterCommunityMembersItem, TwitterCommunityMembersData] {
	return newPaginator[TwitterCommunityMembersItem, TwitterCommunityMembersData](n.client, "twitter.community_members", input, "items", "nextCursor", opts...)
}

// CommunityModerators calls X / Twitter Community Moderators (slug "twitter.community_moderators").
//
// Fetch the moderators of a public X (Twitter) community by its URL, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) CommunityModerators(ctx context.Context, input TwitterCommunityModeratorsInput, opts ...RequestOption) (*RunResult[TwitterCommunityModeratorsData], error) {
	return runTyped[TwitterCommunityModeratorsData](ctx, n.client, "twitter.community_moderators", input, opts...)
}

// IterCommunityModerators iterates items across pages for X / Twitter Community Moderators (slug "twitter.community_moderators").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the moderators of a public X (Twitter) community by its URL, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) IterCommunityModerators(ctx context.Context, input TwitterCommunityModeratorsInput, opts ...RequestOption) *Paginator[TwitterCommunityModeratorsItem, TwitterCommunityModeratorsData] {
	return newPaginator[TwitterCommunityModeratorsItem, TwitterCommunityModeratorsData](n.client, "twitter.community_moderators", input, "items", "nextCursor", opts...)
}

// CommunityNotes calls X / Twitter Community Note (slug "twitter.community_notes").
//
// Read the community note X shows on any public X (Twitter) post, by post URL: whether the post carries a note, the note's text, and the full links the note cites.
func (n *TwitterNamespace) CommunityNotes(ctx context.Context, input TwitterCommunityNotesInput, opts ...RequestOption) (*RunResult[TwitterCommunityNotesData], error) {
	return runTyped[TwitterCommunityNotesData](ctx, n.client, "twitter.community_notes", input, opts...)
}

// CommunityTweets calls Twitter Community Tweets (slug "twitter.community_tweets").
//
// List tweets posted in a Twitter/X community by URL: top tweets by default, or the newest with sort=latest.
func (n *TwitterNamespace) CommunityTweets(ctx context.Context, input TwitterCommunityTweetsInput, opts ...RequestOption) (*RunResult[TwitterCommunityTweetsData], error) {
	return runTyped[TwitterCommunityTweetsData](ctx, n.client, "twitter.community_tweets", input, opts...)
}

// FollowRelationship calls X / Twitter Follow Relationship (slug "twitter.follow_relationship").
//
// Check whether one public X (Twitter) account follows another and whether the other follows it back, by the two usernames.
func (n *TwitterNamespace) FollowRelationship(ctx context.Context, input TwitterFollowRelationshipInput, opts ...RequestOption) (*RunResult[TwitterFollowRelationshipData], error) {
	return runTyped[TwitterFollowRelationshipData](ctx, n.client, "twitter.follow_relationship", input, opts...)
}

// FollowerIDs calls X / Twitter Follower IDs (slug "twitter.follower_ids").
//
// List the numeric X user ids of the accounts that follow a public X (Twitter) account, by username: ids only, up to 5,000 per call, with cursor pagination. For names and handles use twitter.followers.
func (n *TwitterNamespace) FollowerIDs(ctx context.Context, input TwitterFollowerIdsInput, opts ...RequestOption) (*RunResult[TwitterFollowerIdsData], error) {
	return runTyped[TwitterFollowerIdsData](ctx, n.client, "twitter.follower_ids", input, opts...)
}

// IterFollowerIDs iterates items across pages for X / Twitter Follower IDs (slug "twitter.follower_ids").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the numeric X user ids of the accounts that follow a public X (Twitter) account, by username: ids only, up to 5,000 per call, with cursor pagination. For names and handles use twitter.followers.
func (n *TwitterNamespace) IterFollowerIDs(ctx context.Context, input TwitterFollowerIdsInput, opts ...RequestOption) *Paginator[string, TwitterFollowerIdsData] {
	return newPaginator[string, TwitterFollowerIdsData](n.client, "twitter.follower_ids", input, "ids", "nextCursor", opts...)
}

// Followers calls X / Twitter Followers (slug "twitter.followers").
//
// Fetch the follower list of any public X (Twitter) account by username with cursor pagination. Limit is a per-page maximum and a native page holds up to 200 accounts; follow the response's nextCursor for more.
func (n *TwitterNamespace) Followers(ctx context.Context, input TwitterFollowersInput, opts ...RequestOption) (*RunResult[TwitterFollowersData], error) {
	return runTyped[TwitterFollowersData](ctx, n.client, "twitter.followers", input, opts...)
}

// IterFollowers iterates items across pages for X / Twitter Followers (slug "twitter.followers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the follower list of any public X (Twitter) account by username with cursor pagination. Limit is a per-page maximum and a native page holds up to 200 accounts; follow the response's nextCursor for more.
func (n *TwitterNamespace) IterFollowers(ctx context.Context, input TwitterFollowersInput, opts ...RequestOption) *Paginator[TwitterFollowersItem, TwitterFollowersData] {
	return newPaginator[TwitterFollowersItem, TwitterFollowersData](n.client, "twitter.followers", input, "items", "nextCursor", opts...)
}

// Following calls X / Twitter Following (slug "twitter.following").
//
// List the accounts a public X (Twitter) account follows by username with cursor pagination. Limit is a per-page maximum; follow the response's nextCursor for more.
func (n *TwitterNamespace) Following(ctx context.Context, input TwitterFollowingInput, opts ...RequestOption) (*RunResult[TwitterFollowingData], error) {
	return runTyped[TwitterFollowingData](ctx, n.client, "twitter.following", input, opts...)
}

// IterFollowing iterates items across pages for X / Twitter Following (slug "twitter.following").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts a public X (Twitter) account follows by username with cursor pagination. Limit is a per-page maximum; follow the response's nextCursor for more.
func (n *TwitterNamespace) IterFollowing(ctx context.Context, input TwitterFollowingInput, opts ...RequestOption) *Paginator[TwitterFollowingItem, TwitterFollowingData] {
	return newPaginator[TwitterFollowingItem, TwitterFollowingData](n.client, "twitter.following", input, "items", "nextCursor", opts...)
}

// FollowingIDs calls X / Twitter Following IDs (slug "twitter.following_ids").
//
// List the numeric X user ids of the accounts followed by a public X (Twitter) account, by username: ids only, up to 5,000 per call, with cursor pagination. For names and handles use twitter.following.
func (n *TwitterNamespace) FollowingIDs(ctx context.Context, input TwitterFollowingIdsInput, opts ...RequestOption) (*RunResult[TwitterFollowingIdsData], error) {
	return runTyped[TwitterFollowingIdsData](ctx, n.client, "twitter.following_ids", input, opts...)
}

// IterFollowingIDs iterates items across pages for X / Twitter Following IDs (slug "twitter.following_ids").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the numeric X user ids of the accounts followed by a public X (Twitter) account, by username: ids only, up to 5,000 per call, with cursor pagination. For names and handles use twitter.following.
func (n *TwitterNamespace) IterFollowingIDs(ctx context.Context, input TwitterFollowingIdsInput, opts ...RequestOption) *Paginator[string, TwitterFollowingIdsData] {
	return newPaginator[string, TwitterFollowingIdsData](n.client, "twitter.following_ids", input, "ids", "nextCursor", opts...)
}

// Hashflags calls X / Twitter Hashflags (slug "twitter.hashflags").
//
// List X (Twitter) hashflags: the branded hashtags that show a custom emoji next to them, each with its emoji image and the dates it is active.
func (n *TwitterNamespace) Hashflags(ctx context.Context, input TwitterHashflagsInput, opts ...RequestOption) (*RunResult[TwitterHashflagsData], error) {
	return runTyped[TwitterHashflagsData](ctx, n.client, "twitter.hashflags", input, opts...)
}

// HiddenReplies calls X / Twitter Hidden Replies (slug "twitter.hidden_replies").
//
// List the replies the author of any public X (Twitter) post has hidden, by post URL, as structured records: author, text, and engagement, with cursor pagination. A post with no hidden replies returns an empty list.
func (n *TwitterNamespace) HiddenReplies(ctx context.Context, input TwitterHiddenRepliesInput, opts ...RequestOption) (*RunResult[TwitterHiddenRepliesData], error) {
	return runTyped[TwitterHiddenRepliesData](ctx, n.client, "twitter.hidden_replies", input, opts...)
}

// IterHiddenReplies iterates items across pages for X / Twitter Hidden Replies (slug "twitter.hidden_replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the replies the author of any public X (Twitter) post has hidden, by post URL, as structured records: author, text, and engagement, with cursor pagination. A post with no hidden replies returns an empty list.
func (n *TwitterNamespace) IterHiddenReplies(ctx context.Context, input TwitterHiddenRepliesInput, opts ...RequestOption) *Paginator[TwitterHiddenRepliesItem, TwitterHiddenRepliesData] {
	return newPaginator[TwitterHiddenRepliesItem, TwitterHiddenRepliesData](n.client, "twitter.hidden_replies", input, "items", "nextCursor", opts...)
}

// Highlights calls X / Twitter Highlights (slug "twitter.highlights").
//
// Get the posts an X (Twitter) account has added to the Highlights tab of its profile, newest first, with engagement and media. Highlights are an X Premium feature, so most accounts have none. Follow nextCursor for more.
func (n *TwitterNamespace) Highlights(ctx context.Context, input TwitterHighlightsInput, opts ...RequestOption) (*RunResult[TwitterHighlightsData], error) {
	return runTyped[TwitterHighlightsData](ctx, n.client, "twitter.highlights", input, opts...)
}

// IterHighlights iterates items across pages for X / Twitter Highlights (slug "twitter.highlights").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the posts an X (Twitter) account has added to the Highlights tab of its profile, newest first, with engagement and media. Highlights are an X Premium feature, so most accounts have none. Follow nextCursor for more.
func (n *TwitterNamespace) IterHighlights(ctx context.Context, input TwitterHighlightsInput, opts ...RequestOption) *Paginator[TwitterHighlightsTweet, TwitterHighlightsData] {
	return newPaginator[TwitterHighlightsTweet, TwitterHighlightsData](n.client, "twitter.highlights", input, "tweets", "nextCursor", opts...)
}

// Job calls X / Twitter Job (slug "twitter.job").
//
// Get one job listing posted on X (Twitter) by URL or id: title, full description, location and work arrangement, team, the employer's apply link, and the company and account that posted it.
func (n *TwitterNamespace) Job(ctx context.Context, input TwitterJobInput, opts ...RequestOption) (*RunResult[TwitterJobData], error) {
	return runTyped[TwitterJobData](ctx, n.client, "twitter.job", input, opts...)
}

// List calls X / Twitter List (slug "twitter.list").
//
// Fetch one public X (Twitter) list by its numeric id: name, description, owner, member count and follower count.
func (n *TwitterNamespace) List(ctx context.Context, input TwitterListInput, opts ...RequestOption) (*RunResult[TwitterListData], error) {
	return runTyped[TwitterListData](ctx, n.client, "twitter.list", input, opts...)
}

// ListFollowers calls X / Twitter List Followers (slug "twitter.list_followers").
//
// Fetch the followers of a public X (Twitter) list by its numeric id, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) ListFollowers(ctx context.Context, input TwitterListFollowersInput, opts ...RequestOption) (*RunResult[TwitterListFollowersData], error) {
	return runTyped[TwitterListFollowersData](ctx, n.client, "twitter.list_followers", input, opts...)
}

// IterListFollowers iterates items across pages for X / Twitter List Followers (slug "twitter.list_followers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the followers of a public X (Twitter) list by its numeric id, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) IterListFollowers(ctx context.Context, input TwitterListFollowersInput, opts ...RequestOption) *Paginator[TwitterListFollowersItem, TwitterListFollowersData] {
	return newPaginator[TwitterListFollowersItem, TwitterListFollowersData](n.client, "twitter.list_followers", input, "items", "nextCursor", opts...)
}

// ListMembers calls X / Twitter List Members (slug "twitter.list_members").
//
// Fetch the members of a public X (Twitter) list by its numeric id, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) ListMembers(ctx context.Context, input TwitterListMembersInput, opts ...RequestOption) (*RunResult[TwitterListMembersData], error) {
	return runTyped[TwitterListMembersData](ctx, n.client, "twitter.list_members", input, opts...)
}

// IterListMembers iterates items across pages for X / Twitter List Members (slug "twitter.list_members").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the members of a public X (Twitter) list by its numeric id, with cursor pagination. Each call returns one full page of accounts; follow nextCursor for more.
func (n *TwitterNamespace) IterListMembers(ctx context.Context, input TwitterListMembersInput, opts ...RequestOption) *Paginator[TwitterListMembersItem, TwitterListMembersData] {
	return newPaginator[TwitterListMembersItem, TwitterListMembersData](n.client, "twitter.list_members", input, "items", "nextCursor", opts...)
}

// ListTweets calls X / Twitter List Tweets (slug "twitter.list_tweets").
//
// Fetch the timeline of a public X (Twitter) list by its numeric id: the newest posts from the list's members, with cursor pagination. Each call returns one full page; follow nextCursor for more.
func (n *TwitterNamespace) ListTweets(ctx context.Context, input TwitterListTweetsInput, opts ...RequestOption) (*RunResult[TwitterListTweetsData], error) {
	return runTyped[TwitterListTweetsData](ctx, n.client, "twitter.list_tweets", input, opts...)
}

// IterListTweets iterates items across pages for X / Twitter List Tweets (slug "twitter.list_tweets").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the timeline of a public X (Twitter) list by its numeric id: the newest posts from the list's members, with cursor pagination. Each call returns one full page; follow nextCursor for more.
func (n *TwitterNamespace) IterListTweets(ctx context.Context, input TwitterListTweetsInput, opts ...RequestOption) *Paginator[TwitterListTweetsTweet, TwitterListTweetsData] {
	return newPaginator[TwitterListTweetsTweet, TwitterListTweetsData](n.client, "twitter.list_tweets", input, "tweets", "nextCursor", opts...)
}

// LiveStatus calls X / Twitter Live Status (slug "twitter.live_status").
//
// Check whether a public X (Twitter) account is broadcasting live right now, by username, with the live broadcast's id, start time and viewer count when it is.
func (n *TwitterNamespace) LiveStatus(ctx context.Context, input TwitterLiveStatusInput, opts ...RequestOption) (*RunResult[TwitterLiveStatusData], error) {
	return runTyped[TwitterLiveStatusData](ctx, n.client, "twitter.live_status", input, opts...)
}

// Place calls X / Twitter Place (slug "twitter.place").
//
// Get one X (Twitter) place by its place id: name, full name, place type, country and center coordinates.
func (n *TwitterNamespace) Place(ctx context.Context, input TwitterPlaceInput, opts ...RequestOption) (*RunResult[TwitterPlaceData], error) {
	return runTyped[TwitterPlaceData](ctx, n.client, "twitter.place", input, opts...)
}

// Places calls X / Twitter Place Search (slug "twitter.places").
//
// Search X (Twitter) places by name: the cities, regions, countries and points of interest X tags posts with, each with its place id, full name, type, country and center coordinates.
func (n *TwitterNamespace) Places(ctx context.Context, input TwitterPlacesInput, opts ...RequestOption) (*RunResult[TwitterPlacesData], error) {
	return runTyped[TwitterPlacesData](ctx, n.client, "twitter.places", input, opts...)
}

// Profile calls Twitter Profile (slug "twitter.profile").
//
// Fetch a Twitter/X account's public profile (followers, tweets, bio, verification) by handle.
func (n *TwitterNamespace) Profile(ctx context.Context, input TwitterProfileInput, opts ...RequestOption) (*RunResult[TwitterProfileData], error) {
	return runTyped[TwitterProfileData](ctx, n.client, "twitter.profile", input, opts...)
}

// ProfileAbout calls X / Twitter Profile About (slug "twitter.profile_about").
//
// Get the About this account page of an X (Twitter) account: the country or region it is based in, where it was created, how many times it changed its username and when, and since when it has been verified.
func (n *TwitterNamespace) ProfileAbout(ctx context.Context, input TwitterProfileAboutInput, opts ...RequestOption) (*RunResult[TwitterProfileAboutData], error) {
	return runTyped[TwitterProfileAboutData](ctx, n.client, "twitter.profile_about", input, opts...)
}

// Quotes calls X / Twitter Post Quotes (slug "twitter.quotes").
//
// List the quote posts of any public X (Twitter) post, by post URL, as structured records: author, text, and engagement, with cursor pagination. Each call returns one page; follow nextCursor for more.
func (n *TwitterNamespace) Quotes(ctx context.Context, input TwitterQuotesInput, opts ...RequestOption) (*RunResult[TwitterQuotesData], error) {
	return runTyped[TwitterQuotesData](ctx, n.client, "twitter.quotes", input, opts...)
}

// IterQuotes iterates items across pages for X / Twitter Post Quotes (slug "twitter.quotes").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the quote posts of any public X (Twitter) post, by post URL, as structured records: author, text, and engagement, with cursor pagination. Each call returns one page; follow nextCursor for more.
func (n *TwitterNamespace) IterQuotes(ctx context.Context, input TwitterQuotesInput, opts ...RequestOption) *Paginator[TwitterQuotesItem, TwitterQuotesData] {
	return newPaginator[TwitterQuotesItem, TwitterQuotesData](n.client, "twitter.quotes", input, "items", "nextCursor", opts...)
}

// Replies calls X / Twitter Post Replies (slug "twitter.replies").
//
// Fetch the replies to any X (Twitter) post URL as structured records: author, text, and engagement. An empty result is valid and does not assert whether the target post exists.
func (n *TwitterNamespace) Replies(ctx context.Context, input TwitterRepliesInput, opts ...RequestOption) (*RunResult[TwitterRepliesData], error) {
	return runTyped[TwitterRepliesData](ctx, n.client, "twitter.replies", input, opts...)
}

// IterReplies iterates items across pages for X / Twitter Post Replies (slug "twitter.replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the replies to any X (Twitter) post URL as structured records: author, text, and engagement. An empty result is valid and does not assert whether the target post exists.
func (n *TwitterNamespace) IterReplies(ctx context.Context, input TwitterRepliesInput, opts ...RequestOption) *Paginator[TwitterRepliesItem, TwitterRepliesData] {
	return newPaginator[TwitterRepliesItem, TwitterRepliesData](n.client, "twitter.replies", input, "items", "nextCursor", opts...)
}

// Retweeters calls X / Twitter Post Reposters (slug "twitter.retweeters").
//
// List the accounts that reposted (retweeted) any public X (Twitter) post, by post URL, with cursor pagination. Each call returns one page of accounts; follow nextCursor for more. X shows only part of a large repost list.
func (n *TwitterNamespace) Retweeters(ctx context.Context, input TwitterRetweetersInput, opts ...RequestOption) (*RunResult[TwitterRetweetersData], error) {
	return runTyped[TwitterRetweetersData](ctx, n.client, "twitter.retweeters", input, opts...)
}

// IterRetweeters iterates items across pages for X / Twitter Post Reposters (slug "twitter.retweeters").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts that reposted (retweeted) any public X (Twitter) post, by post URL, with cursor pagination. Each call returns one page of accounts; follow nextCursor for more. X shows only part of a large repost list.
func (n *TwitterNamespace) IterRetweeters(ctx context.Context, input TwitterRetweetersInput, opts ...RequestOption) *Paginator[TwitterRetweetersItem, TwitterRetweetersData] {
	return newPaginator[TwitterRetweetersItem, TwitterRetweetersData](n.client, "twitter.retweeters", input, "items", "nextCursor", opts...)
}

// Search calls X / Twitter Search (slug "twitter.search").
//
// Search X (Twitter) with full advanced-search syntax (operators like from:, since:, until:, min_faves: work inline in the query) and get structured tweets with text, author, engagement, and cursor pagination. Every call returns one full native page of about 20 tweets; follow nextCursor for more.
func (n *TwitterNamespace) Search(ctx context.Context, input TwitterSearchInput, opts ...RequestOption) (*RunResult[TwitterSearchData], error) {
	return runTyped[TwitterSearchData](ctx, n.client, "twitter.search", input, opts...)
}

// IterSearch iterates items across pages for X / Twitter Search (slug "twitter.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search X (Twitter) with full advanced-search syntax (operators like from:, since:, until:, min_faves: work inline in the query) and get structured tweets with text, author, engagement, and cursor pagination. Every call returns one full native page of about 20 tweets; follow nextCursor for more.
func (n *TwitterNamespace) IterSearch(ctx context.Context, input TwitterSearchInput, opts ...RequestOption) *Paginator[TwitterSearchItem, TwitterSearchData] {
	return newPaginator[TwitterSearchItem, TwitterSearchData](n.client, "twitter.search", input, "items", "nextCursor", opts...)
}

// SearchCommunities calls X / Twitter Community Search (slug "twitter.search_communities").
//
// Search X (Twitter) communities by keyword and get their id, name, topic, and member count with cursor pagination. This is how you find a community URL to pass to twitter.community or twitter.community_tweets.
func (n *TwitterNamespace) SearchCommunities(ctx context.Context, input TwitterSearchCommunitiesInput, opts ...RequestOption) (*RunResult[TwitterSearchCommunitiesData], error) {
	return runTyped[TwitterSearchCommunitiesData](ctx, n.client, "twitter.search_communities", input, opts...)
}

// IterSearchCommunities iterates items across pages for X / Twitter Community Search (slug "twitter.search_communities").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search X (Twitter) communities by keyword and get their id, name, topic, and member count with cursor pagination. This is how you find a community URL to pass to twitter.community or twitter.community_tweets.
func (n *TwitterNamespace) IterSearchCommunities(ctx context.Context, input TwitterSearchCommunitiesInput, opts ...RequestOption) *Paginator[TwitterSearchCommunitiesCommunitie, TwitterSearchCommunitiesData] {
	return newPaginator[TwitterSearchCommunitiesCommunitie, TwitterSearchCommunitiesData](n.client, "twitter.search_communities", input, "communities", "nextCursor", opts...)
}

// SearchLists calls X / Twitter Search Lists (slug "twitter.search_lists").
//
// Search public X (Twitter) lists by keyword, with cursor pagination: each match's name, description, owner, member count and follower count.
func (n *TwitterNamespace) SearchLists(ctx context.Context, input TwitterSearchListsInput, opts ...RequestOption) (*RunResult[TwitterSearchListsData], error) {
	return runTyped[TwitterSearchListsData](ctx, n.client, "twitter.search_lists", input, opts...)
}

// IterSearchLists iterates items across pages for X / Twitter Search Lists (slug "twitter.search_lists").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public X (Twitter) lists by keyword, with cursor pagination: each match's name, description, owner, member count and follower count.
func (n *TwitterNamespace) IterSearchLists(ctx context.Context, input TwitterSearchListsInput, opts ...RequestOption) *Paginator[TwitterSearchListsItem, TwitterSearchListsData] {
	return newPaginator[TwitterSearchListsItem, TwitterSearchListsData](n.client, "twitter.search_lists", input, "items", "nextCursor", opts...)
}

// SearchUsers calls X / Twitter User Search (slug "twitter.search_users").
//
// Search X (Twitter) accounts by keyword - the People tab of X search. Matches handles, display names, and profile bios, and returns normalized profile records with follower, following, and post counts plus cursor pagination. Use twitter.search for posts.
func (n *TwitterNamespace) SearchUsers(ctx context.Context, input TwitterSearchUsersInput, opts ...RequestOption) (*RunResult[TwitterSearchUsersData], error) {
	return runTyped[TwitterSearchUsersData](ctx, n.client, "twitter.search_users", input, opts...)
}

// IterSearchUsers iterates items across pages for X / Twitter User Search (slug "twitter.search_users").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search X (Twitter) accounts by keyword - the People tab of X search. Matches handles, display names, and profile bios, and returns normalized profile records with follower, following, and post counts plus cursor pagination. Use twitter.search for posts.
func (n *TwitterNamespace) IterSearchUsers(ctx context.Context, input TwitterSearchUsersInput, opts ...RequestOption) *Paginator[TwitterSearchUsersUser, TwitterSearchUsersData] {
	return newPaginator[TwitterSearchUsersUser, TwitterSearchUsersData](n.client, "twitter.search_users", input, "users", "nextCursor", opts...)
}

// SimilarAccounts calls X / Twitter Similar Accounts (slug "twitter.similar_accounts").
//
// List the accounts X recommends as similar to a public X (Twitter) account, by username. One page of usually 10 to 20 accounts; X lists none for some accounts, which returns an empty list.
func (n *TwitterNamespace) SimilarAccounts(ctx context.Context, input TwitterSimilarAccountsInput, opts ...RequestOption) (*RunResult[TwitterSimilarAccountsData], error) {
	return runTyped[TwitterSimilarAccountsData](ctx, n.client, "twitter.similar_accounts", input, opts...)
}

// Space calls X / Twitter Space (slug "twitter.space").
//
// Get one X (Twitter) Space by URL or id: its title, state, host, start, end and scheduled times, live listener and replay counts, whether a replay is available, and the admins and speakers on stage.
func (n *TwitterNamespace) Space(ctx context.Context, input TwitterSpaceInput, opts ...RequestOption) (*RunResult[TwitterSpaceData], error) {
	return runTyped[TwitterSpaceData](ctx, n.client, "twitter.space", input, opts...)
}

// Thread calls X / Twitter Tweet Thread (slug "twitter.thread").
//
// Resolve the linear self-thread containing an X (Twitter) post, from its root through the author's linked continuations. This excludes replies from other users.
func (n *TwitterNamespace) Thread(ctx context.Context, input TwitterThreadInput, opts ...RequestOption) (*RunResult[TwitterThreadData], error) {
	return runTyped[TwitterThreadData](ctx, n.client, "twitter.thread", input, opts...)
}

// TrendLocations calls X / Twitter Trend Locations (slug "twitter.trend_locations").
//
// List every place X (Twitter) publishes trends for, worldwide, by country and by city, each with its X location id (WOEID); pass a location name to twitter.trends as its location.
func (n *TwitterNamespace) TrendLocations(ctx context.Context, input TwitterTrendLocationsInput, opts ...RequestOption) (*RunResult[TwitterTrendLocationsData], error) {
	return runTyped[TwitterTrendLocationsData](ctx, n.client, "twitter.trend_locations", input, opts...)
}

// Trends calls X / Twitter Trends (slug "twitter.trends").
//
// Get current X (Twitter) trends for worldwide, a country, or a city in X ranking order, including the resolved location.
func (n *TwitterNamespace) Trends(ctx context.Context, input TwitterTrendsInput, opts ...RequestOption) (*RunResult[TwitterTrendsData], error) {
	return runTyped[TwitterTrendsData](ctx, n.client, "twitter.trends", input, opts...)
}

// Tweet calls Twitter Tweet (slug "twitter.tweet").
//
// Fetch a single Twitter/X tweet by URL with its full text and engagement counts (likes, retweets, replies, quotes, bookmarks, views).
func (n *TwitterNamespace) Tweet(ctx context.Context, input TwitterTweetInput, opts ...RequestOption) (*RunResult[TwitterTweetData], error) {
	return runTyped[TwitterTweetData](ctx, n.client, "twitter.tweet", input, opts...)
}

// TweetTranscript calls Twitter Tweet Transcript (slug "twitter.tweet_transcript").
//
// Extract the spoken transcript from a Twitter/X video tweet by URL.
func (n *TwitterNamespace) TweetTranscript(ctx context.Context, input TwitterTweetTranscriptInput, opts ...RequestOption) (*RunResult[TwitterTweetTranscriptData], error) {
	return runTyped[TwitterTweetTranscriptData](ctx, n.client, "twitter.tweet_transcript", input, opts...)
}

// UserArticles calls X / Twitter User Articles (slug "twitter.user_articles").
//
// List the long-form X Articles an X (Twitter) account has published, newest first: each article's title, preview text and id with the post that published it and its engagement. Follow nextCursor for more.
func (n *TwitterNamespace) UserArticles(ctx context.Context, input TwitterUserArticlesInput, opts ...RequestOption) (*RunResult[TwitterUserArticlesData], error) {
	return runTyped[TwitterUserArticlesData](ctx, n.client, "twitter.user_articles", input, opts...)
}

// IterUserArticles iterates items across pages for X / Twitter User Articles (slug "twitter.user_articles").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the long-form X Articles an X (Twitter) account has published, newest first: each article's title, preview text and id with the post that published it and its engagement. Follow nextCursor for more.
func (n *TwitterNamespace) IterUserArticles(ctx context.Context, input TwitterUserArticlesInput, opts ...RequestOption) *Paginator[TwitterUserArticlesTweet, TwitterUserArticlesData] {
	return newPaginator[TwitterUserArticlesTweet, TwitterUserArticlesData](n.client, "twitter.user_articles", input, "tweets", "nextCursor", opts...)
}

// UserLists calls X / Twitter User Lists (slug "twitter.user_lists").
//
// Fetch the public X (Twitter) lists an account owns, or the lists it has been added to as a member, with cursor pagination.
func (n *TwitterNamespace) UserLists(ctx context.Context, input TwitterUserListsInput, opts ...RequestOption) (*RunResult[TwitterUserListsData], error) {
	return runTyped[TwitterUserListsData](ctx, n.client, "twitter.user_lists", input, opts...)
}

// IterUserLists iterates items across pages for X / Twitter User Lists (slug "twitter.user_lists").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch the public X (Twitter) lists an account owns, or the lists it has been added to as a member, with cursor pagination.
func (n *TwitterNamespace) IterUserLists(ctx context.Context, input TwitterUserListsInput, opts ...RequestOption) *Paginator[TwitterUserListsItem, TwitterUserListsData] {
	return newPaginator[TwitterUserListsItem, TwitterUserListsData](n.client, "twitter.user_lists", input, "items", "nextCursor", opts...)
}

// UserMedia calls X / Twitter User Media (slug "twitter.user_media").
//
// Get the posts with photos or videos from an X (Twitter) account's Media tab, with each attachment's image and video links, engagement, and cursor pagination.
func (n *TwitterNamespace) UserMedia(ctx context.Context, input TwitterUserMediaInput, opts ...RequestOption) (*RunResult[TwitterUserMediaData], error) {
	return runTyped[TwitterUserMediaData](ctx, n.client, "twitter.user_media", input, opts...)
}

// IterUserMedia iterates items across pages for X / Twitter User Media (slug "twitter.user_media").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the posts with photos or videos from an X (Twitter) account's Media tab, with each attachment's image and video links, engagement, and cursor pagination.
func (n *TwitterNamespace) IterUserMedia(ctx context.Context, input TwitterUserMediaInput, opts ...RequestOption) *Paginator[TwitterUserMediaTweet, TwitterUserMediaData] {
	return newPaginator[TwitterUserMediaTweet, TwitterUserMediaData](n.client, "twitter.user_media", input, "tweets", "nextCursor", opts...)
}

// UserPosts calls X / Twitter User Posts (slug "twitter.user_posts").
//
// Get an X (Twitter) account's profile Posts-tab timeline by handle. Results follow profile order: a pinned post may appear first, followed by otherwise reverse-chronological authored posts, reposts, quotes, and self-thread continuations.
func (n *TwitterNamespace) UserPosts(ctx context.Context, input TwitterUserPostsInput, opts ...RequestOption) (*RunResult[TwitterUserPostsData], error) {
	return runTyped[TwitterUserPostsData](ctx, n.client, "twitter.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for X / Twitter User Posts (slug "twitter.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get an X (Twitter) account's profile Posts-tab timeline by handle. Results follow profile order: a pinned post may appear first, followed by otherwise reverse-chronological authored posts, reposts, quotes, and self-thread continuations.
func (n *TwitterNamespace) IterUserPosts(ctx context.Context, input TwitterUserPostsInput, opts ...RequestOption) *Paginator[TwitterUserPostsTweet, TwitterUserPostsData] {
	return newPaginator[TwitterUserPostsTweet, TwitterUserPostsData](n.client, "twitter.user_posts", input, "tweets", "nextCursor", opts...)
}

// UserReplies calls X / Twitter User Replies (slug "twitter.user_replies").
//
// Get the replies an X (Twitter) account wrote to other posts, newest first, with engagement, the conversation each belongs to, and cursor pagination. Only replies are returned: the account's standalone posts and the posts it answered are left out.
func (n *TwitterNamespace) UserReplies(ctx context.Context, input TwitterUserRepliesInput, opts ...RequestOption) (*RunResult[TwitterUserRepliesData], error) {
	return runTyped[TwitterUserRepliesData](ctx, n.client, "twitter.user_replies", input, opts...)
}

// IterUserReplies iterates items across pages for X / Twitter User Replies (slug "twitter.user_replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the replies an X (Twitter) account wrote to other posts, newest first, with engagement, the conversation each belongs to, and cursor pagination. Only replies are returned: the account's standalone posts and the posts it answered are left out.
func (n *TwitterNamespace) IterUserReplies(ctx context.Context, input TwitterUserRepliesInput, opts ...RequestOption) *Paginator[TwitterUserRepliesTweet, TwitterUserRepliesData] {
	return newPaginator[TwitterUserRepliesTweet, TwitterUserRepliesData](n.client, "twitter.user_replies", input, "tweets", "nextCursor", opts...)
}

// UserReposts calls X / Twitter User Reposts (slug "twitter.user_reposts").
//
// Get the posts an X (Twitter) account reposted, newest repost first: each original post with its author, text, engagement and media, plus when the account reposted it. Follow nextCursor for more.
func (n *TwitterNamespace) UserReposts(ctx context.Context, input TwitterUserRepostsInput, opts ...RequestOption) (*RunResult[TwitterUserRepostsData], error) {
	return runTyped[TwitterUserRepostsData](ctx, n.client, "twitter.user_reposts", input, opts...)
}

// IterUserReposts iterates items across pages for X / Twitter User Reposts (slug "twitter.user_reposts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the posts an X (Twitter) account reposted, newest repost first: each original post with its author, text, engagement and media, plus when the account reposted it. Follow nextCursor for more.
func (n *TwitterNamespace) IterUserReposts(ctx context.Context, input TwitterUserRepostsInput, opts ...RequestOption) *Paginator[TwitterUserRepostsTweet, TwitterUserRepostsData] {
	return newPaginator[TwitterUserRepostsTweet, TwitterUserRepostsData](n.client, "twitter.user_reposts", input, "tweets", "nextCursor", opts...)
}

// UserSubscriptions calls X / Twitter User Subscriptions (slug "twitter.user_subscriptions").
//
// List the creators a public X (Twitter) account pays to subscribe to (X Subscriptions, formerly Super Follows), by username, with cursor pagination. An account that subscribes to nobody returns an empty list.
func (n *TwitterNamespace) UserSubscriptions(ctx context.Context, input TwitterUserSubscriptionsInput, opts ...RequestOption) (*RunResult[TwitterUserSubscriptionsData], error) {
	return runTyped[TwitterUserSubscriptionsData](ctx, n.client, "twitter.user_subscriptions", input, opts...)
}

// IterUserSubscriptions iterates items across pages for X / Twitter User Subscriptions (slug "twitter.user_subscriptions").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the creators a public X (Twitter) account pays to subscribe to (X Subscriptions, formerly Super Follows), by username, with cursor pagination. An account that subscribes to nobody returns an empty list.
func (n *TwitterNamespace) IterUserSubscriptions(ctx context.Context, input TwitterUserSubscriptionsInput, opts ...RequestOption) *Paginator[TwitterUserSubscriptionsItem, TwitterUserSubscriptionsData] {
	return newPaginator[TwitterUserSubscriptionsItem, TwitterUserSubscriptionsData](n.client, "twitter.user_subscriptions", input, "items", "nextCursor", opts...)
}

// UserTweets calls X / Twitter User Tweets and Replies (slug "twitter.user_tweets").
//
// Get the tweets and replies authored by an X (Twitter) account, with engagement, views, language, and cursor pagination. Every call returns one full native page of about 20 tweets; follow nextCursor for more.
func (n *TwitterNamespace) UserTweets(ctx context.Context, input TwitterUserTweetsInput, opts ...RequestOption) (*RunResult[TwitterUserTweetsData], error) {
	return runTyped[TwitterUserTweetsData](ctx, n.client, "twitter.user_tweets", input, opts...)
}

// IterUserTweets iterates items across pages for X / Twitter User Tweets and Replies (slug "twitter.user_tweets").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the tweets and replies authored by an X (Twitter) account, with engagement, views, language, and cursor pagination. Every call returns one full native page of about 20 tweets; follow nextCursor for more.
func (n *TwitterNamespace) IterUserTweets(ctx context.Context, input TwitterUserTweetsInput, opts ...RequestOption) *Paginator[TwitterUserTweetsTweet, TwitterUserTweetsData] {
	return newPaginator[TwitterUserTweetsTweet, TwitterUserTweetsData](n.client, "twitter.user_tweets", input, "tweets", "nextCursor", opts...)
}
