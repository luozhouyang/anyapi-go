// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TelegramChannelInput is the request body for Telegram Channel (telegram.channel).
type TelegramChannelInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Public Telegram channel username, with or without the @ (e.g. "telegram"), or its t.me link.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `photoCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a channel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TelegramChannelData is the data payload for Telegram Channel (telegram.channel).
type TelegramChannelData struct {
	// AvatarURL: Channel photo URL. Temporary: Telegram's CDN link expires.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Description: Channel bio as plain text; null when the channel has none.
	Description *string `json:"description,omitempty"`
	// FileCount: Files the channel has posted, rounded by Telegram. Null when not shown or when this source does not report it.
	FileCount *int64 `json:"fileCount,omitempty"`
	// Handle: Channel username, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// LinkCount: Links the channel has posted, rounded by Telegram. Null when not shown or when this source does not report it.
	LinkCount *int64 `json:"linkCount,omitempty"`
	// PhotoCount: Photos the channel has posted. Telegram rounds this count ("1.2K" becomes 1200). Null when not shown or when this source does not report it.
	PhotoCount *int64 `json:"photoCount,omitempty"`
	// PreviewEnabled: True when the channel's public web preview is on, which is what telegram.channel_posts and telegram.post read the channel's posts from. Null when this source does not report it.
	PreviewEnabled *bool `json:"previewEnabled,omitempty"`
	// Subscribers: Exact subscriber count, read from the channel's public t.me page. Null when Telegram does not show it. Populated whenever the provider has data for the entity.
	Subscribers *int64 `json:"subscribers,omitempty"`
	// Title: Channel name. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: The channel's t.me link.
	URL *string `json:"url,omitempty"`
	// Verified: True when the channel carries Telegram's verified badge. Null when this source does not report it.
	Verified *bool `json:"verified,omitempty"`
	// VideoCount: Videos the channel has posted, rounded by Telegram. Null when not shown or when this source does not report it.
	VideoCount *int64 `json:"videoCount,omitempty"`
}

// TelegramChannelPostsInput is the request body for Telegram Channel Posts (telegram.channel_posts).
type TelegramChannelPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor, for older posts. Omit for the newest page; a page holds about 20 posts.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Public Telegram channel username, with or without the @ (e.g. "telegram"), or its t.me link.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `linkPreviewUrl` or `edited`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TelegramChannelPostsData is the data payload for Telegram Channel Posts (telegram.channel_posts).
type TelegramChannelPostsData struct {
	// NextCursor: Opaque cursor for the next, older page of posts, or null/empty when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of the channel's posts, about 20, from the newest page back. Populated whenever the provider has data for the entity.
	Posts []TelegramChannelPostsPost `json:"posts"`
}

// TelegramChannelPostsPost is a generated object type.
type TelegramChannelPostsPost struct {
	// Channel: Username of the channel that published the post.
	Channel *string `json:"channel,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Edited: True when the post was edited after it was published. Null when this source does not report it.
	Edited *bool `json:"edited,omitempty"`
	// ID: Post number, unique within the channel. Posts are numbered in order. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL for the post's photo, video or link preview; null when it has none. Temporary: Telegram's CDN link expires.
	Image *string `json:"image,omitempty"`
	// LinkPreviewDescription: Description on the post's link preview card. Null when the post has no link preview, the card has no description, or this source does not report it.
	LinkPreviewDescription *string `json:"linkPreviewDescription,omitempty"`
	// LinkPreviewTitle: Title on the post's link preview card. Null when the post has no link preview, the card has no title, or this source does not report it.
	LinkPreviewTitle *string `json:"linkPreviewTitle,omitempty"`
	// LinkPreviewURL: URL of the page the post's link preview card shows. Null when the post has no link preview or this source does not report it.
	LinkPreviewURL *string `json:"linkPreviewUrl,omitempty"`
	// Media: The post's attachments in order, each with its kind, file URL, preview image and length. Empty when the post has none; null when this source does not report them.
	Media []TelegramChannelPostsPostMedia `json:"media,omitempty"`
	// MediaURLs: Direct URLs of the post's photos and videos. Temporary and signed: keep the query string. Empty when the post has no media or Telegram withholds a large video's file.
	MediaURLs []string `json:"mediaUrls,omitempty"`
	// Reactions: Reactions on the post and how many of each. Empty when the post has none or the channel hides them.
	Reactions []TelegramChannelPostsPostReaction `json:"reactions,omitempty"`
	// Text: Post text or media caption, plain. Empty when the post has none. Some sources collapse line breaks into spaces. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// URL: The post's t.me link, e.g. https://t.me/telegram/441. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Views: View count. Telegram rounds it ("1.2K" becomes 1200). Null when not shown.
	Views *int64 `json:"views,omitempty"`
}

// TelegramChannelPostsPostMedia is a generated object type.
type TelegramChannelPostsPostMedia struct {
	// DurationSeconds: Video length in seconds; null for other attachments.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Image: Preview image URL (the photo itself for a photo). Temporary: Telegram's CDN link expires. Null when there is none.
	Image *string `json:"image,omitempty"`
	// Type: Attachment kind as Telegram labels it, e.g. photo or video.
	Type *string `json:"type,omitempty"`
	// URL: Direct file URL. Temporary and signed: keep the query string. Null when Telegram withholds the file, as for a large video.
	URL *string `json:"url,omitempty"`
}

// TelegramChannelPostsPostReaction is a generated object type.
type TelegramChannelPostsPostReaction struct {
	// Count: How many times it was given. Telegram rounds large counts.
	Count *int64 `json:"count,omitempty"`
	// Emoji: The reaction's emoji; null for a custom emoji, and on some sources for a paid star reaction.
	Emoji *string `json:"emoji,omitempty"`
}

// TelegramChannelSearchInput is the request body for Telegram Channel Search (telegram.channel_search).
type TelegramChannelSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Public Telegram username, with or without the @ (e.g. "durov"), or its t.me link.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Words to search for in the channel's posts, e.g. "TON".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TelegramChannelSearchData is the data payload for Telegram Channel Search (telegram.channel_search).
type TelegramChannelSearchData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of the channel's posts that match, about 20, newest first. Populated whenever the provider has data for the entity.
	Posts []TelegramChannelSearchPost `json:"posts"`
}

// TelegramChannelSearchPost is a generated object type.
type TelegramChannelSearchPost struct {
	// Channel: Username of the channel that published the post. Populated whenever the provider has data for the entity.
	Channel string `json:"channel"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Post number, unique within its channel. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Text: Post text or media caption, plain. Empty when the post has none. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: The post's t.me link, e.g. https://t.me/durov/562. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count. Telegram rounds it ("1.2K" becomes 1200). Null when not shown.
	Views *int64 `json:"views,omitempty"`
}

// TelegramGroupInput is the request body for Telegram Group (telegram.group).
type TelegramGroupInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Public Telegram group username, with or without the @ (e.g. "DatascienceChats"), or its t.me link.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc` or `id`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TelegramGroupData is the data payload for Telegram Group (telegram.group).
type TelegramGroupData struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the group was created. Null when this source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: The group's description. Empty when it has none. Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// ID: Telegram's numeric id for the group. Null when this source does not report it.
	ID *string `json:"id,omitempty"`
	// Image: The group's photo URL; null when it has none. Temporary: Telegram's CDN link expires.
	Image *string `json:"image,omitempty"`
	// IsForum: True when the group is organised into topics. Null when this source does not report it.
	IsForum *bool `json:"isForum,omitempty"`
	// Members: Member count. Populated whenever the provider has data for the entity.
	Members *int64 `json:"members"`
	// Online: Members online now. Null when this source does not report it.
	Online *int64 `json:"online,omitempty"`
	// Title: The group's display name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Type: Telegram's kind of group: group or supergroup (a supergroup is a large group, possibly a forum). Some sources report every group as group. Populated whenever the provider has data for the entity.
	Type string `json:"type"`
	// URL: The group's t.me link. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: The group's public username. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when Telegram shows the verified badge. Null when this source does not report it.
	Verified *bool `json:"verified,omitempty"`
}

// TelegramPostInput is the request body for Telegram Post (telegram.post).
type TelegramPostInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `linkPreviewUrl` or `edited`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Link to one public channel post, e.g. https://t.me/telegram/460 (t.me/s/ links work too).
	URL string `json:"url"`
}

// TelegramPostData is the data payload for Telegram Post (telegram.post).
type TelegramPostData struct {
	// Channel: Username of the channel that published the post. Populated whenever the provider has data for the entity.
	Channel *string `json:"channel,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Edited: True when the post was edited after it was published. Null when this source does not report it.
	Edited *bool `json:"edited,omitempty"`
	// ID: Post number, unique within the channel. Posts are numbered in order. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL for the post's photo, video or link preview; null when it has none. Temporary: Telegram's CDN link expires.
	Image *string `json:"image,omitempty"`
	// LinkPreviewDescription: Description on the post's link preview card. Null when the post has no link preview, the card has no description, or this source does not report it.
	LinkPreviewDescription *string `json:"linkPreviewDescription,omitempty"`
	// LinkPreviewTitle: Title on the post's link preview card. Null when the post has no link preview, the card has no title, or this source does not report it.
	LinkPreviewTitle *string `json:"linkPreviewTitle,omitempty"`
	// LinkPreviewURL: URL of the page the post's link preview card shows. Null when the post has no link preview or this source does not report it.
	LinkPreviewURL *string `json:"linkPreviewUrl,omitempty"`
	// Media: The post's attachments in order, each with its kind, file URL, preview image and length. Empty when the post has none; null when this source does not report them.
	Media []TelegramPostMedia `json:"media,omitempty"`
	// MediaURLs: Direct URLs of the post's photos and videos. Temporary and signed: keep the query string. Empty when the post has no media or Telegram withholds a large video's file.
	MediaURLs []string `json:"mediaUrls,omitempty"`
	// Reactions: Reactions on the post and how many of each. Empty when the post has none or the channel hides them.
	Reactions []TelegramPostReaction `json:"reactions,omitempty"`
	// Text: Post text or media caption, plain. Empty when the post has none. Some sources collapse line breaks into spaces. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// URL: The post's t.me link. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Views: View count. Telegram rounds it ("1.2K" becomes 1200). Null when not shown.
	Views *int64 `json:"views,omitempty"`
}

// TelegramPostMedia is a generated object type.
type TelegramPostMedia struct {
	// DurationSeconds: Video length in seconds; null for other attachments.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Image: Preview image URL (the photo itself for a photo). Temporary: Telegram's CDN link expires. Null when there is none.
	Image *string `json:"image,omitempty"`
	// Type: Attachment kind as Telegram labels it, e.g. photo or video.
	Type *string `json:"type,omitempty"`
	// URL: Direct file URL. Temporary and signed: keep the query string. Null when Telegram withholds the file, as for a large video.
	URL *string `json:"url,omitempty"`
}

// TelegramPostReaction is a generated object type.
type TelegramPostReaction struct {
	// Count: How many times it was given. Telegram rounds large counts.
	Count *int64 `json:"count,omitempty"`
	// Emoji: The reaction's emoji; null for a custom emoji, and on some sources for a paid star reaction.
	Emoji *string `json:"emoji,omitempty"`
}

// TelegramPostCommentsInput is the request body for Telegram Post Comments (telegram.post_comments).
type TelegramPostCommentsInput struct {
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
	// URL: The channel post's t.me link, e.g. "https://t.me/contest/198".
	URL string `json:"url"`
}

// TelegramPostCommentsData is the data payload for Telegram Post Comments (telegram.post_comments).
type TelegramPostCommentsData struct {
	// Comments: One page of comments, newest first. Populated whenever the provider has data for the entity.
	Comments []TelegramPostCommentsComment `json:"comments"`
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// TelegramPostCommentsComment is a generated object type.
type TelegramPostCommentsComment struct {
	// AuthorName: Commenter's display name. Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorURL: Commenter's t.me link. Null when they have no username.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUsername: Commenter's username. Null when they have none.
	AuthorUsername *string `json:"authorUsername,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Comment id, unique within the channel's discussion group. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// ReactionCount: Total reactions on the comment.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// Text: Comment text, plain. Empty when the comment is only media. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// TelegramSearchInput is the request body for Telegram Search (telegram.search).
type TelegramSearchInput struct {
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
	// Query: Words to search for in public channel posts, e.g. "bitcoin".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TelegramSearchData is the data payload for Telegram Search (telegram.search).
type TelegramSearchData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Posts: One page of matching posts, about 20, newest first. Populated whenever the provider has data for the entity.
	Posts []TelegramSearchPost `json:"posts"`
}

// TelegramSearchPost is a generated object type.
type TelegramSearchPost struct {
	// Channel: Username of the channel that published the post. Populated whenever the provider has data for the entity.
	Channel string `json:"channel"`
	// ChannelSubscribers: The channel's subscriber count, rounded by Telegram. Null when not shown.
	ChannelSubscribers *int64 `json:"channelSubscribers,omitempty"`
	// ChannelTitle: Display name of the channel.
	ChannelTitle *string `json:"channelTitle,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Post number, unique within its channel. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the post's photo or video preview; null when it has none. Temporary: Telegram's CDN link expires.
	Image *string `json:"image,omitempty"`
	// Text: Post text or media caption, plain. Empty when the post has none. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// URL: The post's t.me link, e.g. https://t.me/durov/562. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count. Telegram rounds it ("1.2K" becomes 1200). Null when not shown.
	Views *int64 `json:"views,omitempty"`
}

// TelegramNamespace exposes typed methods for the telegram platform.
type TelegramNamespace struct {
	client *Client
}

// Channel calls Telegram Channel (slug "telegram.channel").
//
// Get a public Telegram channel by username: name, bio, photo, verified badge, exact subscriber count, and how many photos, videos, files and links it has posted.
func (n *TelegramNamespace) Channel(ctx context.Context, input TelegramChannelInput, opts ...RequestOption) (*RunResult[TelegramChannelData], error) {
	return runTyped[TelegramChannelData](ctx, n.client, "telegram.channel", input, opts...)
}

// ChannelPosts calls Telegram Channel Posts (slug "telegram.channel_posts").
//
// Get a public Telegram channel's posts by username, about 20 per page with a cursor for older pages: text, posting time, views, photo and video links, and reactions.
func (n *TelegramNamespace) ChannelPosts(ctx context.Context, input TelegramChannelPostsInput, opts ...RequestOption) (*RunResult[TelegramChannelPostsData], error) {
	return runTyped[TelegramChannelPostsData](ctx, n.client, "telegram.channel_posts", input, opts...)
}

// IterChannelPosts iterates items across pages for Telegram Channel Posts (slug "telegram.channel_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get a public Telegram channel's posts by username, about 20 per page with a cursor for older pages: text, posting time, views, photo and video links, and reactions.
func (n *TelegramNamespace) IterChannelPosts(ctx context.Context, input TelegramChannelPostsInput, opts ...RequestOption) *Paginator[TelegramChannelPostsPost, TelegramChannelPostsData] {
	return newPaginator[TelegramChannelPostsPost, TelegramChannelPostsData](n.client, "telegram.channel_posts", input, "posts", "nextCursor", opts...)
}

// ChannelSearch calls Telegram Channel Search (slug "telegram.channel_search").
//
// Search one public Telegram channel's posts by keyword across its whole history: post link, text, time and views.
func (n *TelegramNamespace) ChannelSearch(ctx context.Context, input TelegramChannelSearchInput, opts ...RequestOption) (*RunResult[TelegramChannelSearchData], error) {
	return runTyped[TelegramChannelSearchData](ctx, n.client, "telegram.channel_search", input, opts...)
}

// IterChannelSearch iterates items across pages for Telegram Channel Search (slug "telegram.channel_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search one public Telegram channel's posts by keyword across its whole history: post link, text, time and views.
func (n *TelegramNamespace) IterChannelSearch(ctx context.Context, input TelegramChannelSearchInput, opts ...RequestOption) *Paginator[TelegramChannelSearchPost, TelegramChannelSearchData] {
	return newPaginator[TelegramChannelSearchPost, TelegramChannelSearchData](n.client, "telegram.channel_search", input, "posts", "nextCursor", opts...)
}

// Group calls Telegram Group (slug "telegram.group").
//
// Get a public Telegram group by username: title, description, member count, members online, photo and when it was created.
func (n *TelegramNamespace) Group(ctx context.Context, input TelegramGroupInput, opts ...RequestOption) (*RunResult[TelegramGroupData], error) {
	return runTyped[TelegramGroupData](ctx, n.client, "telegram.group", input, opts...)
}

// Post calls Telegram Post (slug "telegram.post").
//
// Get one public Telegram channel post by its t.me link: text, posting time, views, photo and video links, and reactions.
func (n *TelegramNamespace) Post(ctx context.Context, input TelegramPostInput, opts ...RequestOption) (*RunResult[TelegramPostData], error) {
	return runTyped[TelegramPostData](ctx, n.client, "telegram.post", input, opts...)
}

// PostComments calls Telegram Post Comments (slug "telegram.post_comments").
//
// List the comments under a public Telegram channel post by its t.me link: text, time, commenter and reactions, newest first.
func (n *TelegramNamespace) PostComments(ctx context.Context, input TelegramPostCommentsInput, opts ...RequestOption) (*RunResult[TelegramPostCommentsData], error) {
	return runTyped[TelegramPostCommentsData](ctx, n.client, "telegram.post_comments", input, opts...)
}

// IterPostComments iterates items across pages for Telegram Post Comments (slug "telegram.post_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the comments under a public Telegram channel post by its t.me link: text, time, commenter and reactions, newest first.
func (n *TelegramNamespace) IterPostComments(ctx context.Context, input TelegramPostCommentsInput, opts ...RequestOption) *Paginator[TelegramPostCommentsComment, TelegramPostCommentsData] {
	return newPaginator[TelegramPostCommentsComment, TelegramPostCommentsData](n.client, "telegram.post_comments", input, "comments", "nextCursor", opts...)
}

// Search calls Telegram Search (slug "telegram.search").
//
// Search public Telegram channel posts by keyword across all channels Telegram indexes: post link, text, time, views and the channel that posted it.
func (n *TelegramNamespace) Search(ctx context.Context, input TelegramSearchInput, opts ...RequestOption) (*RunResult[TelegramSearchData], error) {
	return runTyped[TelegramSearchData](ctx, n.client, "telegram.search", input, opts...)
}

// IterSearch iterates items across pages for Telegram Search (slug "telegram.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Telegram channel posts by keyword across all channels Telegram indexes: post link, text, time, views and the channel that posted it.
func (n *TelegramNamespace) IterSearch(ctx context.Context, input TelegramSearchInput, opts ...RequestOption) *Paginator[TelegramSearchPost, TelegramSearchData] {
	return newPaginator[TelegramSearchPost, TelegramSearchData](n.client, "telegram.search", input, "posts", "nextCursor", opts...)
}
