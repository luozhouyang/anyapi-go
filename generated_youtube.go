// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// YoutubeChannelInput is the request body for YouTube Channel (youtube.channel).
type YoutubeChannelInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID (UC...). Pass it directly when you have it: some sources accept only the ID and otherwise look up the handle first, which adds a step. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Handle: YouTube channel handle.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `views`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a record that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelData is the data payload for YouTube Channel (youtube.channel).
type YoutubeChannelData struct {
	AvatarURL string `json:"avatarUrl"`
	// ChannelID: Populated whenever the provider has data for the entity.
	ChannelID string `json:"channelId"`
	// Description: Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// Handle: The channel's @handle, for example "@mkbhd".
	Handle *string `json:"handle,omitempty"`
	// Links: The links the channel lists in the Links section of its About page, in the order shown. Empty when the channel lists none, and absent when the serving source does not report links; name `links` in requireFields to be served only by a source that does.
	Links       []YoutubeChannelLink `json:"links,omitempty"`
	Subscribers int64                `json:"subscribers"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical URL of the channel page, tracking query parameters stripped.
	URL    *string `json:"url,omitempty"`
	Videos int64   `json:"videos"`
	// Views: Lifetime view count across the channel's videos, or null when the serving source does not report it.
	Views *int64 `json:"views"`
}

// YoutubeChannelLink is a generated object type.
type YoutubeChannelLink struct {
	// Title: The label the channel gave the link, when the serving source reports it.
	Title *string `json:"title,omitempty"`
	// URL: The link's address, starting with https://.
	URL string `json:"url"`
}

// YoutubeChannelCommunityPostsInput is the request body for YouTube Channel Community Posts (youtube.channel_community_posts).
type YoutubeChannelCommunityPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: YouTube channel handle.
	Handle *string `json:"handle,omitempty"`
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

// YoutubeChannelCommunityPostsData is the data payload for YouTube Channel Community Posts (youtube.channel_community_posts).
type YoutubeChannelCommunityPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []YoutubeChannelCommunityPostsPost `json:"posts"`
}

// YoutubeChannelCommunityPostsPost is a generated object type.
type YoutubeChannelCommunityPostsPost struct {
	// ChannelHandle: The publishing channel's @handle, without the leading @.
	ChannelHandle *string `json:"channelHandle,omitempty"`
	// ChannelID: YouTube channel ID of the channel that published the post.
	ChannelID *string `json:"channelId,omitempty"`
	// ChannelTitle: Display name of the channel that published the post.
	ChannelTitle *string `json:"channelTitle,omitempty"`
	// Content: Populated whenever the provider has data for the entity.
	Content string `json:"content"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time), estimated from the relative age YouTube shows such as "4 days ago", so it can be off by up to that label's unit (a day, a week, a month). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID    string `json:"id"`
	Image string `json:"image"`
	// Images: URLs of every image attached to the post.
	Images    []string `json:"images,omitempty"`
	LikeCount int64    `json:"likeCount"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// YoutubeChannelContactInput is the request body for YouTube Channel Contact Email (youtube.channel_contact).
type YoutubeChannelContactInput struct {
	// AllowFallbacks: Has no effect on this API. One source serves each request and there is no automatic failover to another source, whether this is true, false or left out. Use `source` to choose the source.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID (UC...).
	ChannelID *string `json:"channelId,omitempty"`
	// Fresh: Optional, and it costs more. Set true to have the address read from YouTube now instead of one a source already holds, for a channel that may have changed its email. With it on, each email found costs more than this API's normal price; a channel with no email is still free. Only one source offers it, so leave `source` out or name that source (the lane whose offer lists the `fresh` add-on); naming another source is refused with no charge. A lookup that is not ready inside the call is charged the higher price when it starts and refunded if no email is found within 48 hours. Leave it out and nothing changes.
	Fresh *bool `json:"fresh,omitempty"`
	// Handle: YouTube channel handle, with or without the leading @.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip, from this endpoint's `lanes[].source.id`. It never moves a request to another source: if the source that would serve (the one chosen with `source`, otherwise the lowest-priced) is in this list, the request is refused as invalid input with no charge. An id that does not serve this endpoint, or that is also in `source`, is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional, and has no effect on this API: one source serves each request (the one chosen with `source`, otherwise the lowest-priced), so there is no other source to prefer by benchmark score and your price does not change. Cannot be combined with `preferLatencyUnderMs`.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional. One source serves each request to this API, and a request never moves to another source: there is no automatic failover. Leave it out and the lowest-priced source is used, or with `fresh` on the one source that offers it. To choose a source, list its id from this endpoint's `lanes[].source.id` in /catalog or /apis; if you list several, the lowest-priced of them is used. You are charged that source's price. If the chosen source is not serving right now, or costs more than your `max_cost_usd` (the REST query parameter or MCP `run_api` argument), the request is refused with no charge and is never sent to another source. An id that does not serve this endpoint is rejected as invalid input with no charge.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelContactData is the data payload for YouTube Channel Contact Email (youtube.channel_contact).
type YoutubeChannelContactData struct {
	// Email: The business inquiry email the creator published on the channel's About tab, as YouTube reveals it behind the View email address button. This is the address YouTube gates behind a signed-in session, so it is often different from any address written into the channel description.
	Email string `json:"email"`
}

// YoutubeChannelLivesInput is the request body for YouTube Channel Live Streams (youtube.channel_lives).
type YoutubeChannelLivesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: YouTube channel handle.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `lengthText`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a live stream that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelLivesData is the data payload for YouTube Channel Live Streams (youtube.channel_lives).
type YoutubeChannelLivesData struct {
	// Lives: Populated whenever the provider has data for the entity.
	Lives []YoutubeChannelLivesLive `json:"lives"`
	// NextCursor: Opaque cursor for the next page of live streams, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// YoutubeChannelLivesLive is a generated object type.
type YoutubeChannelLivesLive struct {
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the live stream thumbnail image, tracking query parameters stripped.
	Image *string `json:"image,omitempty"`
	// LengthText: Stream length as YouTube shows it, such as 3:29:31, or LIVE while it is streaming; null when the serving source does not report it.
	LengthText *string `json:"lengthText"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Views of a past stream, or people watching a stream that is live now. Every source reads it from YouTube's rounded label ("60K watching" is 60000), so it is approximate.
	Views int64 `json:"views"`
}

// YoutubeChannelPlaylistsInput is the request body for YouTube Channel Playlists (youtube.channel_playlists).
type YoutubeChannelPlaylistsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: YouTube channel handle.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `videoId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a playlist that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelPlaylistsData is the data payload for YouTube Channel Playlists (youtube.channel_playlists).
type YoutubeChannelPlaylistsData struct {
	// NextCursor: Opaque cursor for the next page of playlists, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Playlists: Populated whenever the provider has data for the entity.
	Playlists []YoutubeChannelPlaylistsPlaylist `json:"playlists"`
}

// YoutubeChannelPlaylistsPlaylist is a generated object type.
type YoutubeChannelPlaylistsPlaylist struct {
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// PlaylistURL: Populated whenever the provider has data for the entity.
	PlaylistURL string `json:"playlistUrl"`
	Thumbnail   string `json:"thumbnail"`
	// Title: Populated whenever the provider has data for the entity.
	Title      string `json:"title"`
	VideoCount int64  `json:"videoCount"`
	// VideoID: Video ID of the playlist's lead video.
	VideoID *string `json:"videoId,omitempty"`
	// VideoURL: Watch URL of the playlist's lead video.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// YoutubeChannelPublicEmailInput is the request body for YouTube Channel Public Email (youtube.channel_public_email).
type YoutubeChannelPublicEmailInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID (UC...). A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Handle: YouTube channel handle, with or without the leading @.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelPublicEmailData is the data payload for YouTube Channel Public Email (youtube.channel_public_email).
type YoutubeChannelPublicEmailData struct {
	// Email: The email address written in the channel's public description. A description holding several addresses returns one of them.
	Email string `json:"email"`
}

// YoutubeChannelSearchInput is the request body for YouTube Search Within Channel (youtube.channel_search).
type YoutubeChannelSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID (UC...). Send this or handle, not both. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: YouTube channel handle, with or without the @ (e.g. "@NASA"). Send this or channelId, not both.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Words to search the channel's videos for, e.g. "moon".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelSearchData is the data payload for YouTube Search Within Channel (youtube.channel_search).
type YoutubeChannelSearchData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Videos: One page of the channel's matching videos, in YouTube's order. Populated whenever the provider has data for the entity.
	Videos []YoutubeChannelSearchVideo `json:"videos"`
}

// YoutubeChannelSearchVideo is a generated object type.
type YoutubeChannelSearchVideo struct {
	// AuthorID: The channel's YouTube channel ID. Null when the source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// Channel: Name of the channel searched; every row is from it. Populated whenever the provider has data for the entity.
	Channel *string `json:"channel,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Estimated from the relative publish time, so it can be off by up to that label's unit (a day, a month, a year).
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: YouTube video ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// LengthText: Video length as YouTube shows it, e.g. 3:24 or 00:03:24. Null for a live stream or when not shown.
	LengthText *string `json:"lengthText,omitempty"`
	// PublishedTime: Relative publish time as YouTube shows it, e.g. "17y ago". Null when not shown.
	PublishedTime *string `json:"publishedTime,omitempty"`
	// Title: Video title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Watch URL of the video. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count, rounded by YouTube ("2.5B" becomes 2500000000). Null when not shown.
	Views *int64 `json:"views,omitempty"`
}

// YoutubeChannelShortsInput is the request body for YouTube Channel Shorts (youtube.channel_shorts).
type YoutubeChannelShortsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID beginning with UC. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Cursor: Continuation token from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: YouTube channel handle, including or omitting the leading @.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Sort order for the Shorts feed. latest and newest are equivalent.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelShortsData is the data payload for YouTube Channel Shorts (youtube.channel_shorts).
type YoutubeChannelShortsData struct {
	// NextCursor: Opaque cursor for the next Shorts page, or null when no next page is available.
	NextCursor *string `json:"nextCursor"`
	// Shorts: Short-form videos returned by the provider's dedicated YouTube Shorts endpoint. Populated whenever the provider has data for the entity.
	Shorts []YoutubeChannelShortsShort `json:"shorts"`
}

// YoutubeChannelShortsShort is a generated object type.
type YoutubeChannelShortsShort struct {
	// ContentType: Explicit normalized provenance that this item came from a dedicated Shorts feed.
	ContentType string `json:"contentType"`
	// CreatedUtc: UTC epoch timestamp in seconds when supplied by the upstream response.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Duration: Published duration when supplied by the upstream response.
	Duration string `json:"duration"`
	// ID: Unique YouTube video identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the short thumbnail image, tracking query parameters stripped.
	Image *string `json:"image,omitempty"`
	// Likes: Public like count, or null when the serving source does not report it.
	Likes *int64 `json:"likes"`
	// Title: Public title or caption for the Short. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Public YouTube URL for the Short. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Public view count when supplied by the upstream response.
	Views int64 `json:"views"`
	// ViewsAvailable: Whether views is backed by a public count in the upstream response.
	ViewsAvailable bool `json:"viewsAvailable"`
}

// YoutubeChannelVideosInput is the request body for YouTube Channel Videos (youtube.channel_videos).
type YoutubeChannelVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ChannelID: YouTube channel ID. A channel link (https://www.youtube.com/channel/UC...) is accepted too and reduced to the ID.
	ChannelID *string `json:"channelId,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: YouTube channel handle.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `views`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted. A source that returns only a rounded or shortened value for a field does not count as returning it.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Sort order.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeChannelVideosData is the data payload for YouTube Channel Videos (youtube.channel_videos).
type YoutubeChannelVideosData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: The channel's regular videos, as its Videos tab lists them. Shorts are not included; they are returned by youtube.channel_shorts. Populated whenever the provider has data for the entity.
	Videos []YoutubeChannelVideosVideo `json:"videos"`
}

// YoutubeChannelVideosVideo is a generated object type.
type YoutubeChannelVideosVideo struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Some sources only show a relative age such as "4 days ago", so the value is estimated from it and can be off by up to the label's unit (a day, a week, a month); name `createdUtc` in requireFields to be served only by a source that returns the exact time. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video thumbnail image, tracking query parameters stripped.
	Image *string `json:"image,omitempty"`
	// LengthText: Video length as YouTube shows it, such as 11:56, or null when the serving source does not report it.
	LengthText *string `json:"lengthText"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Number of views. Some sources round large counts (6.4M instead of 6,474,059); name `views` in requireFields to be served only by a source that returns the exact count.
	Views int64 `json:"views"`
}

// YoutubeCommentRepliesInput is the request body for YouTube Comment Replies (youtube.comment_replies).
type YoutubeCommentRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ContinuationToken: Replies continuation token from the comments endpoint, or the continuationToken from a previous replies response for further pagination.
	ContinuationToken string `json:"continuationToken"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeCommentRepliesData is the data payload for YouTube Comment Replies (youtube.comment_replies).
type YoutubeCommentRepliesData struct {
	// Comments: Populated whenever the provider has data for the entity.
	Comments   []YoutubeCommentRepliesComment `json:"comments"`
	NextCursor string                         `json:"nextCursor"`
}

// YoutubeCommentRepliesComment is a generated object type.
type YoutubeCommentRepliesComment struct {
	// AuthorAvatarURL: URL of the reply author's avatar image.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorID: The reply author's YouTube channel ID.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorName: Populated whenever the provider has data for the entity.
	AuthorName string `json:"authorName"`
	// AuthorURL: Canonical URL of the reply author's channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorVerified: Whether the reply author is a verified channel.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Content: Populated whenever the provider has data for the entity.
	Content string `json:"content"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time), estimated from the relative age YouTube shows such as "4 days ago", so it can be off by up to that label's unit (a day, a week, a month). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID    string `json:"id"`
	Likes int64  `json:"likes"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
}

// YoutubeCommunityPostInput is the request body for YouTube Community Post (youtube.community_post).
type YoutubeCommunityPostInput struct {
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
	// URL: URL of the YouTube community post.
	URL string `json:"url"`
}

// YoutubeCommunityPostData is the data payload for YouTube Community Post (youtube.community_post).
type YoutubeCommunityPostData struct {
	// ChannelHandle: Populated whenever the provider has data for the entity.
	ChannelHandle string `json:"channelHandle"`
	// ChannelID: YouTube channel ID of the channel that published the post.
	ChannelID *string `json:"channelId,omitempty"`
	// ChannelTitle: Populated whenever the provider has data for the entity.
	ChannelTitle string `json:"channelTitle"`
	// Content: Populated whenever the provider has data for the entity.
	Content string `json:"content"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time), estimated from the relative age YouTube shows such as "4 days ago", so it can be off by up to that label's unit (a day, a week, a month). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the post's primary image.
	Image *string `json:"image,omitempty"`
	// Images: URLs of every image attached to the post.
	Images []string `json:"images,omitempty"`
	// LikeCount: Number of likes on the post.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
}

// YoutubeCommunityPostCommentsInput is the request body for YouTube Community Post Comments (youtube.community_post_comments).
type YoutubeCommunityPostCommentsInput struct {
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
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `likes` or `replies`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: URL of the YouTube community post, e.g. https://www.youtube.com/post/Ugkx....
	URL string `json:"url"`
}

// YoutubeCommunityPostCommentsData is the data payload for YouTube Community Post Comments (youtube.community_post_comments).
type YoutubeCommunityPostCommentsData struct {
	// Comments: One page of comments, about 20, in YouTube's order. Populated whenever the provider has data for the entity.
	Comments []YoutubeCommunityPostCommentsComment `json:"comments"`
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// YoutubeCommunityPostCommentsComment is a generated object type.
type YoutubeCommunityPostCommentsComment struct {
	// Author: Commenter's handle, without the @. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: Commenter's YouTube channel ID.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Commenter's channel URL, https://www.youtube.com/channel/ followed by the channel ID.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// ID: Comment ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count, rounded by YouTube ("2.6K" becomes 2600). Null when not shown.
	Likes *int64 `json:"likes,omitempty"`
	// PublishedTime: Relative time as YouTube shows it, e.g. "1 month ago".
	PublishedTime *string `json:"publishedTime,omitempty"`
	// Replies: Reply count. Null when not shown.
	Replies *int64 `json:"replies,omitempty"`
	// Text: Comment text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// YoutubePlaylistInput is the request body for YouTube Playlist (youtube.playlist).
type YoutubePlaylistInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: The nextCursor from the previous page, to get the next page of videos. Send the same playlistId with it.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PlaylistID: The playlist ID: the "list" parameter in a playlist URL (e.g. "PLu0W_9lII9ahIappRPN0MCAgtOu3lQjQi").
	PlaylistID string `json:"playlistId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubePlaylistData is the data payload for YouTube Playlist (youtube.playlist).
type YoutubePlaylistData struct {
	// AuthorHandle: The playlist owner's @handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: YouTube channel ID of the playlist owner.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Canonical URL of the playlist owner's channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// NextCursor: Opaque cursor for the next page of videos, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Owner: Name of the channel that owns the playlist. Filled on the first page only; null on a page fetched with cursor. Populated whenever the provider has data for the entity.
	Owner *string `json:"owner"`
	// Title: Playlist title. Filled on the first page only; null on a page fetched with cursor. Populated whenever the provider has data for the entity.
	Title *string `json:"title"`
	// TotalVideos: Number of videos in the playlist. Filled on the first page only; null on a page fetched with cursor.
	TotalVideos *int64 `json:"totalVideos"`
	// Videos: Populated whenever the provider has data for the entity.
	Videos []YoutubePlaylistVideo `json:"videos"`
}

// YoutubePlaylistVideo is a generated object type.
type YoutubePlaylistVideo struct {
	// Channel: Populated whenever the provider has data for the entity.
	Channel string `json:"channel"`
	// ID: Populated whenever the provider has data for the entity.
	ID            string `json:"id"`
	LengthSeconds int64  `json:"lengthSeconds"`
	// LengthText: Populated whenever the provider has data for the entity.
	LengthText string `json:"lengthText"`
	// Thumbnail: Populated whenever the provider has data for the entity.
	Thumbnail string `json:"thumbnail"`
	Title     string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// YoutubeRelatedVideosInput is the request body for YouTube Related Videos (youtube.related_videos).
type YoutubeRelatedVideosInput struct {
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
	// URL: Full YouTube video URL. Shorts (youtube.com/shorts/...) and youtu.be URLs also work.
	URL string `json:"url"`
}

// YoutubeRelatedVideosData is the data payload for YouTube Related Videos (youtube.related_videos).
type YoutubeRelatedVideosData struct {
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Videos: One page of related videos in YouTube's order, excluding the separate Shorts shelf. Videos without a channel name keep their place. Populated whenever the provider has data for the entity.
	Videos []YoutubeRelatedVideosVideo `json:"videos"`
}

// YoutubeRelatedVideosVideo is a generated object type.
type YoutubeRelatedVideosVideo struct {
	// AuthorID: The channel's YouTube channel ID. Null when the source does not report it.
	AuthorID *string `json:"authorId,omitempty"`
	// Channel: Name of the channel that published the video. The key is always present and its value is null when the name is unavailable.
	Channel *string `json:"channel"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Estimated from the relative publish time, so it can be off by up to that label's unit (a day, a month, a year).
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: YouTube video ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// LengthText: Video length as YouTube shows it, e.g. 3:24 or 00:03:24. Null for a live stream or when not shown.
	LengthText *string `json:"lengthText,omitempty"`
	// PublishedTime: Relative publish time as YouTube shows it, e.g. "17y ago". Null when not shown.
	PublishedTime *string `json:"publishedTime,omitempty"`
	// Title: Video title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Watch URL of the video. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count, rounded by YouTube ("2.5B" becomes 2500000000). Null when not shown.
	Views *int64 `json:"views,omitempty"`
}

// YoutubeSearchInput is the request body for YouTube Search (youtube.search).
type YoutubeSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The YouTube search query.
	Query string `json:"query"`
	// RequireCursor: Deprecated; send `requireFields: ["nextCursor"]` instead, which does exactly the same thing. Set true if you intend to page through results, so the request is only served by a source that can return a nextCursor. Omit it and routing is unchanged, with the cheapest source serving. This can raise your price: when the cheapest source cannot page, a source that can serves, and you are quoted and charged its price. It stays accepted so callers that already send it keep working.
	RequireCursor *bool `json:"requireCursor,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `nextCursor`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a result that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order: "relevance" (default) or "popular" (most-viewed).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UploadDate: Filter by upload recency. Omit for any time.
	UploadDate *string `json:"uploadDate,omitempty"`
}

// YoutubeSearchData is the data payload for YouTube Search (youtube.search).
type YoutubeSearchData struct {
	// NextCursor: Opaque cursor for the next page of results, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Videos: Populated whenever the provider has data for the entity.
	Videos []YoutubeSearchVideo `json:"videos"`
}

// YoutubeSearchVideo is a generated object type.
type YoutubeSearchVideo struct {
	// AuthorAvatarURL: URL of the publishing channel's avatar image.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorID: YouTube channel ID of the publishing channel.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: URL of the publishing channel, by its @handle or by its channel ID depending on the source that answered, tracking query parameters stripped. Absent when that source does not report it; name authorUrl in requireFields to be served only by a source that does.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Channel: Populated whenever the provider has data for the entity.
	Channel string `json:"channel"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time), estimated from the relative age YouTube shows such as "4 days ago", so it can be off by up to that label's unit (a day, a week, a month). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video thumbnail image, tracking query parameters stripped.
	Image      *string `json:"image,omitempty"`
	LengthText string  `json:"lengthText"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL   string `json:"url"`
	Views int64  `json:"views"`
}

// YoutubeSearchChannelsInput is the request body for YouTube Channel Search (youtube.search_channels).
type YoutubeSearchChannelsInput struct {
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
	// Query: Words to search channel names and descriptions for, e.g. "minecraft".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `verified`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeSearchChannelsData is the data payload for YouTube Channel Search (youtube.search_channels).
type YoutubeSearchChannelsData struct {
	// Channels: One page of matching channels, about 20, in YouTube's order. Populated whenever the provider has data for the entity.
	Channels []YoutubeSearchChannelsChannel `json:"channels"`
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more results.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// YoutubeSearchChannelsChannel is a generated object type.
type YoutubeSearchChannelsChannel struct {
	// ChannelID: YouTube channel ID (UC...). Populated whenever the provider has data for the entity.
	ChannelID string `json:"channelId"`
	// Description: Channel description snippet. Null when not shown.
	Description *string `json:"description,omitempty"`
	// Handle: Channel handle with the @, e.g. @MinecraftCurios. Null when the channel has none.
	Handle *string `json:"handle,omitempty"`
	// Image: Channel avatar image URL.
	Image *string `json:"image,omitempty"`
	// Name: Channel name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Subscribers: Subscriber count, rounded by YouTube ("1.68M" becomes 1680000). Null when hidden.
	Subscribers *int64 `json:"subscribers,omitempty"`
	// URL: Channel URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: True when the channel has YouTube's verified badge. Null when the source does not report it.
	Verified *bool `json:"verified,omitempty"`
}

// YoutubeSearchHashtagInput is the request body for YouTube Hashtag Search (youtube.search_hashtag).
type YoutubeSearchHashtagInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// Hashtag: Hashtag to search for (without the leading #).
	Hashtag string `json:"hashtag"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorHandle`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Type: Content filter. Only "all" is served: no source we buy returns a Shorts row with the channel and publish time this endpoint requires.
	Type *string `json:"type,omitempty"`
}

// YoutubeSearchHashtagData is the data payload for YouTube Hashtag Search (youtube.search_hashtag).
type YoutubeSearchHashtagData struct {
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Populated whenever the provider has data for the entity.
	Videos []YoutubeSearchHashtagVideo `json:"videos"`
}

// YoutubeSearchHashtagVideo is a generated object type.
type YoutubeSearchHashtagVideo struct {
	// AuthorAvatarURL: URL of the publishing channel's avatar image.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorHandle: The publishing channel's @handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: YouTube channel ID of the publishing channel.
	AuthorID *string `json:"authorId,omitempty"`
	// ChannelTitle: Populated whenever the provider has data for the entity.
	ChannelTitle string `json:"channelTitle"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time), estimated from the relative age YouTube shows such as "4 days ago", so it can be off by up to that label's unit (a day, a week, a month). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Length of the video in seconds.
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video thumbnail image, tracking query parameters stripped.
	Image      *string `json:"image,omitempty"`
	LengthText string  `json:"lengthText"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL   string `json:"url"`
	Views int64  `json:"views"`
}

// YoutubeSearchShortsInput is the request body for YouTube Shorts Search (youtube.search_shorts).
type YoutubeSearchShortsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The keyword to search Shorts for.
	Query string `json:"query"`
	// SortBy: Sort order: "relevance" (default) or "popular" (most-viewed).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UploadDate: Filter by upload recency. Omit for any time.
	UploadDate *string `json:"uploadDate,omitempty"`
}

// YoutubeSearchShortsData is the data payload for YouTube Shorts Search (youtube.search_shorts).
type YoutubeSearchShortsData struct {
	// NextCursor: Opaque cursor for the next page of results, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Shorts: Populated whenever the provider has data for the entity.
	Shorts []YoutubeSearchShortsShort `json:"shorts"`
}

// YoutubeSearchShortsShort is a generated object type.
type YoutubeSearchShortsShort struct {
	// ContentType: Always "short": every row here comes from YouTube's Shorts shelf.
	ContentType string `json:"contentType"`
	// ID: YouTube video id of the Short. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Title: Title of the Short. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Watch URL for the Short. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count, or 0 when the source did not publish one. Read viewsAvailable before trusting a 0. Rounded as YouTube shows it on Shorts (8.9M, 875K), so counts of 1,000 or more are approximate.
	Views int64 `json:"views"`
	// ViewsAvailable: False when the source published no view count, so views is a placeholder rather than a measured zero.
	ViewsAvailable bool `json:"viewsAvailable"`
}

// YoutubeSearchSuggestionsInput is the request body for YouTube Search Suggestions (youtube.search_suggestions).
type YoutubeSearchSuggestionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter country code for regional suggestions, e.g. US or GB. Defaults to US.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code, e.g. en or es. Defaults to en.
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The partial search query, e.g. "minecraft".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// YoutubeSearchSuggestionsData is the data payload for YouTube Search Suggestions (youtube.search_suggestions).
type YoutubeSearchSuggestionsData struct {
	// Suggestions: Suggested search queries, most popular first, about 10 to 14. Populated whenever the provider has data for the entity.
	Suggestions []string `json:"suggestions"`
}

// YoutubeTrendingShortsInput is the request body for YouTube Trending Shorts (youtube.trending_shorts).
type YoutubeTrendingShortsInput struct {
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

// YoutubeTrendingShortsData is the data payload for YouTube Trending Shorts (youtube.trending_shorts).
type YoutubeTrendingShortsData struct {
	// Shorts: Populated whenever the provider has data for the entity.
	Shorts []YoutubeTrendingShortsShort `json:"shorts"`
}

// YoutubeTrendingShortsShort is a generated object type.
type YoutubeTrendingShortsShort struct {
	// AuthorHandle: The publishing channel's @handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: YouTube channel ID of the publishing channel.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Canonical URL of the publishing channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Category: YouTube category the short is filed under.
	Category *string `json:"category,omitempty"`
	// ChannelTitle: Populated whenever the provider has data for the entity.
	ChannelTitle string `json:"channelTitle"`
	// Comments: Number of comments on the short. Rounded as YouTube shows it on Shorts (1.2K, 15K), so counts of 1,000 or more are approximate.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Duration: Populated whenever the provider has data for the entity.
	Duration string `json:"duration"`
	// DurationMs: Length of the short in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the short thumbnail image, tracking query parameters stripped.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL   string `json:"url"`
	Views int64  `json:"views"`
}

// YoutubeVideoInput is the request body for YouTube Video (youtube.video).
type YoutubeVideoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: YouTube video ID. A Short uses the same ID as any other video.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorAvatarUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. A source that returns only a rounded or shortened value for a field does not count as returning it.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full YouTube video URL. Shorts (youtube.com/shorts/...), youtu.be, live, and embed URLs all work.
	URL *string `json:"url,omitempty"`
}

// YoutubeVideoData is the data payload for YouTube Video (youtube.video).
type YoutubeVideoData struct {
	// AuthorAvatarURL: URL of the publishing channel's avatar image.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorID: YouTube channel ID of the publishing channel.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Canonical URL of the publishing channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Category: YouTube category the video is filed under, for example "Music".
	Category *string `json:"category,omitempty"`
	// Channel: Name of the channel that published the video. Populated whenever the provider has data for the entity.
	Channel string `json:"channel"`
	// Comments: Number of comments. Some sources round large counts (2.4M instead of 2,457,538); name `comments` in requireFields to be served only by a source that returns the exact count.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Description: Video description text. Some sources return it as YouTube displays it, with long links shortened (https://colab.research.google.com/dri...) and YouTube or social links replaced by their titles; name `description` in requireFields to be served only by a source that returns every link intact.
	Description *string `json:"description,omitempty"`
	// DurationMs: Duration of the video in milliseconds.
	DurationMs int64 `json:"durationMs"`
	// ID: Unique identifier of the video. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the video thumbnail image.
	Image *string `json:"image,omitempty"`
	// IsShort: Whether the video is a YouTube Short. Absent when the source that answered does not report it; name isShort in requireFields to be served only by a source that does.
	IsShort *bool `json:"isShort,omitempty"`
	// Keywords: Keywords the uploader tagged the video with.
	Keywords []string `json:"keywords,omitempty"`
	// Likes: Number of likes.
	Likes int64 `json:"likes"`
	// Title: Title of the video. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Views: Number of views.
	Views int64 `json:"views"`
}

// YoutubeVideoCommentsInput is the request body for YouTube Video Comments (youtube.video_comments).
type YoutubeVideoCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Continuation token from a previous response for pagination.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Order: Comment order (e.g. top, newest).
	Order *string `json:"order,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `likes`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted. A source that returns only a rounded value for a field does not count as returning it.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full YouTube video URL. Shorts (youtube.com/shorts/...) and youtu.be URLs also work.
	URL string `json:"url"`
}

// YoutubeVideoCommentsData is the data payload for YouTube Video Comments (youtube.video_comments).
type YoutubeVideoCommentsData struct {
	// Comments: Populated whenever the provider has data for the entity.
	Comments []YoutubeVideoCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// YoutubeVideoCommentsComment is a generated object type.
type YoutubeVideoCommentsComment struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorAvatarURL: URL of the comment author's avatar image.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorID: The comment author's YouTube channel ID.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Canonical URL of the comment author's channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Number of likes on the comment. Some sources round large counts (291K instead of the exact figure); name `likes` in requireFields to be served only by a source that returns the exact count.
	Likes int64 `json:"likes"`
	// PublishedTime: Populated whenever the provider has data for the entity.
	PublishedTime string `json:"publishedTime"`
	Replies       int64  `json:"replies"`
	// RepliesContinuationToken: Token for this comment's replies. Pass it as continuationToken to youtube.comment_replies. Absent when the comment has no replies or the serving source does not return one.
	RepliesContinuationToken *string `json:"repliesContinuationToken,omitempty"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// YoutubeVideoDownloadInput is the request body for YouTube Video Download (youtube.video_download).
type YoutubeVideoDownloadInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Quality: The video quality to download, which also sets the maximum price per minute of video. When YouTube has no H.264 file of the video at this quality, the nearest quality it has comes back instead, which can be higher or lower; quality, width and height in the answer report what you got.
	Quality string `json:"quality"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full URL of one YouTube video or Short (youtube.com/watch?v=..., youtube.com/shorts/..., or youtu.be/...). A live stream or a premiere that has not aired yet has no length to download and is refused with no charge.
	URL string `json:"url"`
}

// YoutubeVideoDownloadData is the data payload for YouTube Video Download (youtube.video_download).
type YoutubeVideoDownloadData struct {
	// DurationSeconds: Length of the video in seconds, the figure the maximum charge is computed from.
	DurationSeconds int64 `json:"durationSeconds"`
	// ExpiresUtc: UTC epoch timestamp in seconds (Unix time) after which videoUrl stops working. Multiply by 1000 for a JS Date in milliseconds.
	ExpiresUtc float64 `json:"expiresUtc"`
	// FileSizeBytes: Size of the MP4 file in bytes.
	FileSizeBytes int64 `json:"fileSizeBytes"`
	// Height: Height in pixels of the video in the file, read from the file itself.
	Height int64 `json:"height"`
	// Quality: The quality of the file you got: the one you asked for, or the nearest one YouTube has in H.264 when it has no H.264 file at that quality.
	Quality string `json:"quality"`
	// VideoURL: Link to the MP4 file (H.264 video with AAC audio). It plays and downloads with no API key, until expiresUtc.
	VideoURL string `json:"videoUrl"`
	// Width: Width in pixels of the video in the file, read from the file itself. A vertical Short is narrower than it is tall.
	Width int64 `json:"width"`
}

// YoutubeVideoSponsorsInput is the request body for YouTube Video Sponsors (youtube.video_sponsors).
type YoutubeVideoSponsorsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: 2-letter language code for transcript lookup (e.g. en, es, fr).
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: YouTube video or Short URL.
	URL string `json:"url"`
}

// YoutubeVideoSponsorsData is the data payload for YouTube Video Sponsors (youtube.video_sponsors).
type YoutubeVideoSponsorsData struct {
	// AuthorAvatarURL: URL of the publishing channel's avatar image.
	AuthorAvatarURL *string `json:"authorAvatarUrl,omitempty"`
	// AuthorHandle: The publishing channel's @handle, without the leading @.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorID: YouTube channel ID of the publishing channel.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorName: Display name of the publishing channel.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Canonical URL of the publishing channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// DetectionStatus: Populated whenever the provider has data for the entity.
	DetectionStatus   string                                 `json:"detectionStatus"`
	IsPaidPromotion   bool                                   `json:"isPaidPromotion"`
	SuspectedSponsors []YoutubeVideoSponsorsSuspectedSponsor `json:"suspectedSponsors"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Watch URL of the video.
	URL *string `json:"url,omitempty"`
	// VideoID: Populated whenever the provider has data for the entity.
	VideoID string `json:"videoId"`
}

// YoutubeVideoSponsorsSuspectedSponsor is a generated object type.
type YoutubeVideoSponsorsSuspectedSponsor struct {
	Confidence string `json:"confidence"`
	Name       string `json:"name"`
	Website    string `json:"website"`
}

// YoutubeVideoTranscriptInput is the request body for YouTube Video Transcript (youtube.video_transcript).
type YoutubeVideoTranscriptInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: YouTube video ID. A Short uses the same ID as any other video.
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isAutoGenerated`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a transcript that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full YouTube video URL carrying the video id. Shorts (youtube.com/shorts/...), youtu.be, live, and embed URLs all work. A link without the video id, such as https://www.youtube.com/watch?v= or a channel link, is refused as invalid input, with no charge; send the video's link or its id instead.
	URL *string `json:"url,omitempty"`
}

// YoutubeVideoTranscriptData is the data payload for YouTube Video Transcript (youtube.video_transcript).
type YoutubeVideoTranscriptData struct {
	// AvailableLanguages: Every transcript track YouTube lists for the video, uploaded and automatic, in the source's order. A language can appear twice, once uploaded and once automatic. Null when the source that answered does not report the list; name availableLanguages in requireFields to be served only by a source that does.
	AvailableLanguages []YoutubeVideoTranscriptAvailableLanguage `json:"availableLanguages,omitempty"`
	// IsAutoGenerated: Whether the returned transcript is YouTube's automatic speech recognition (true) or captions uploaded by the creator (false). Null when the source that answered does not report it; name isAutoGenerated in requireFields to be served only by a source that does.
	IsAutoGenerated *bool `json:"isAutoGenerated,omitempty"`
	// Language: Populated whenever the provider has data for the entity.
	Language string `json:"language"`
	// Segments: Timed transcript segments in source order when the serving lane supplies caption timing.
	Segments []YoutubeVideoTranscriptSegment `json:"segments,omitempty"`
	// Transcript: Populated whenever the provider has data for the entity.
	Transcript string `json:"transcript"`
}

// YoutubeVideoTranscriptAvailableLanguage is a generated object type.
type YoutubeVideoTranscriptAvailableLanguage struct {
	// IsAutoGenerated: Whether the track is automatic speech recognition (true) or uploaded captions (false). Null when the source that answered does not report it.
	IsAutoGenerated *bool `json:"isAutoGenerated,omitempty"`
	// Language: Language code of the track, e.g. en or pt-BR.
	Language string `json:"language"`
	// Name: YouTube's display name for the track, e.g. English (auto-generated). Null when the source that answered does not report it.
	Name *string `json:"name,omitempty"`
}

// YoutubeVideoTranscriptSegment is a generated object type.
type YoutubeVideoTranscriptSegment struct {
	// DurationSeconds: Segment duration in seconds.
	DurationSeconds float64 `json:"durationSeconds"`
	// StartSeconds: Segment start offset in seconds.
	StartSeconds float64 `json:"startSeconds"`
	// Text: Text of this transcript segment.
	Text string `json:"text"`
}

// YoutubeVideoTranscriptFullInput is the request body for YouTube Video Transcript (Provenance) (youtube.video_transcript_full).
type YoutubeVideoTranscriptFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CaptionKind: Which caption track to accept: "manual" only creator-written captions, "automatic" only YouTube's speech recognition, "any" whichever exists.
	CaptionKind *string `json:"captionKind,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Preferred caption language code (e.g. "en", "es"). Defaults to English. If the video has no captions in that language, you get the transcript in another language the video has; the `language` field in the result says which. With `captionKind` set to "manual" or "automatic", no other language is returned.
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `likes`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a transcript that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: YouTube video or Short URL (e.g. "https://www.youtube.com/watch?v=dQw4w9WgXcQ" or "https://www.youtube.com/shorts/Fir1x9cw2vg").
	URL string `json:"url"`
}

// YoutubeVideoTranscriptFullData is the data payload for YouTube Video Transcript (Provenance) (youtube.video_transcript_full).
type YoutubeVideoTranscriptFullData struct {
	// AuthorID: YouTube channel ID of the publishing channel.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorURL: Canonical URL of the publishing channel, tracking query parameters stripped.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Category: YouTube category the video is filed under, for example "Music".
	Category *string `json:"category,omitempty"`
	// Channel: Channel name that published the video.
	Channel *string `json:"channel,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Full video description text.
	Description *string `json:"description,omitempty"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Image: URL of the video thumbnail image.
	Image *string `json:"image,omitempty"`
	// IsAiGenerated: True when the words were recognized from the audio by the serving lane rather than read from any YouTube caption track, or null when the serving source does not say.
	IsAiGenerated *bool `json:"isAiGenerated,omitempty"`
	// IsAutoGenerated: True when YouTube generated the caption track by speech recognition rather than the creator supplying it. Automatic captions carry recognition errors, especially on names and jargon. Populated whenever the provider has data for the entity.
	IsAutoGenerated bool `json:"isAutoGenerated"`
	// Keywords: Keywords the uploader tagged the video with.
	Keywords []string `json:"keywords,omitempty"`
	// Language: Caption language code (e.g. "en"). Populated whenever the provider has data for the entity.
	Language string `json:"language"`
	// Likes: Number of likes.
	Likes *int64 `json:"likes,omitempty"`
	// Segments: Timed transcript segments in playback order. Populated whenever the provider has data for the entity.
	Segments []YoutubeVideoTranscriptFullSegment `json:"segments,omitempty"`
	// Title: Video title.
	Title *string `json:"title,omitempty"`
	// Transcript: Full transcript text, segments joined in playback order. Populated whenever the provider has data for the entity.
	Transcript string `json:"transcript"`
	// URL: Watch URL of the video.
	URL *string `json:"url,omitempty"`
	// VideoID: Unique identifier of the video.
	VideoID *string `json:"videoId,omitempty"`
	// Views: Number of views.
	Views *int64 `json:"views,omitempty"`
}

// YoutubeVideoTranscriptFullSegment is a generated object type.
type YoutubeVideoTranscriptFullSegment struct {
	// EndSeconds: Segment end offset in seconds.
	EndSeconds float64 `json:"endSeconds"`
	// StartSeconds: Segment start offset in seconds.
	StartSeconds float64 `json:"startSeconds"`
	// Text: Text of this transcript segment.
	Text string `json:"text"`
}

// YoutubeNamespace exposes typed methods for the youtube platform.
type YoutubeNamespace struct {
	client *Client
}

// Channel calls YouTube Channel (slug "youtube.channel").
//
// Fetch a YouTube channel's stats (subscribers, video count, total views, description) and the links on its About page, by handle or channel ID.
func (n *YoutubeNamespace) Channel(ctx context.Context, input YoutubeChannelInput, opts ...RequestOption) (*RunResult[YoutubeChannelData], error) {
	return runTyped[YoutubeChannelData](ctx, n.client, "youtube.channel", input, opts...)
}

// ChannelCommunityPosts calls YouTube Channel Community Posts (slug "youtube.channel_community_posts").
//
// List a YouTube channel's community posts by handle or channel ID with cursor pagination (text, likes, image, publish time).
func (n *YoutubeNamespace) ChannelCommunityPosts(ctx context.Context, input YoutubeChannelCommunityPostsInput, opts ...RequestOption) (*RunResult[YoutubeChannelCommunityPostsData], error) {
	return runTyped[YoutubeChannelCommunityPostsData](ctx, n.client, "youtube.channel_community_posts", input, opts...)
}

// IterChannelCommunityPosts iterates items across pages for YouTube Channel Community Posts (slug "youtube.channel_community_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a YouTube channel's community posts by handle or channel ID with cursor pagination (text, likes, image, publish time).
func (n *YoutubeNamespace) IterChannelCommunityPosts(ctx context.Context, input YoutubeChannelCommunityPostsInput, opts ...RequestOption) *Paginator[YoutubeChannelCommunityPostsPost, YoutubeChannelCommunityPostsData] {
	return newPaginator[YoutubeChannelCommunityPostsPost, YoutubeChannelCommunityPostsData](n.client, "youtube.channel_community_posts", input, "posts", "nextCursor", opts...)
}

// ChannelContact calls YouTube Channel Contact Email (slug "youtube.channel_contact").
//
// Reveal the business inquiry email a YouTube creator publishes behind the channel's View email address button. YouTube gates that address behind a signed-in Google session and a CAPTCHA, so it is absent from the channel page a logged-out scraper reads. Each lookup runs on one source only and never moves to another: the cheapest source unless the call names one. An email found inside the call is charged that source's price, and a channel with no email is free. A lookup the source cannot answer yet takes minutes to hours: it is charged when the lookup starts, refunded automatically if no email is found within 48 hours, and the call returns a request id at once with a link that collects the answer later with no API key. A finished answer stays readable for 3 days after it is found. Set `fresh` to true to have the address read from YouTube now instead of one a source already holds: that costs more per email found, and it runs only on the source that offers it.
func (n *YoutubeNamespace) ChannelContact(ctx context.Context, input YoutubeChannelContactInput, opts ...RequestOption) (*RunResult[YoutubeChannelContactData], error) {
	return runTyped[YoutubeChannelContactData](ctx, n.client, "youtube.channel_contact", input, opts...)
}

// ChannelLives calls YouTube Channel Live Streams (slug "youtube.channel_lives").
//
// List a YouTube channel's live and past-live streams by handle or channel ID with cursor pagination (title, views, length, publish time).
func (n *YoutubeNamespace) ChannelLives(ctx context.Context, input YoutubeChannelLivesInput, opts ...RequestOption) (*RunResult[YoutubeChannelLivesData], error) {
	return runTyped[YoutubeChannelLivesData](ctx, n.client, "youtube.channel_lives", input, opts...)
}

// IterChannelLives iterates items across pages for YouTube Channel Live Streams (slug "youtube.channel_lives").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a YouTube channel's live and past-live streams by handle or channel ID with cursor pagination (title, views, length, publish time).
func (n *YoutubeNamespace) IterChannelLives(ctx context.Context, input YoutubeChannelLivesInput, opts ...RequestOption) *Paginator[YoutubeChannelLivesLive, YoutubeChannelLivesData] {
	return newPaginator[YoutubeChannelLivesLive, YoutubeChannelLivesData](n.client, "youtube.channel_lives", input, "lives", "nextCursor", opts...)
}

// ChannelPlaylists calls YouTube Channel Playlists (slug "youtube.channel_playlists").
//
// List a YouTube channel's playlists by handle or channel ID with cursor pagination (title, video count, thumbnail).
func (n *YoutubeNamespace) ChannelPlaylists(ctx context.Context, input YoutubeChannelPlaylistsInput, opts ...RequestOption) (*RunResult[YoutubeChannelPlaylistsData], error) {
	return runTyped[YoutubeChannelPlaylistsData](ctx, n.client, "youtube.channel_playlists", input, opts...)
}

// IterChannelPlaylists iterates items across pages for YouTube Channel Playlists (slug "youtube.channel_playlists").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a YouTube channel's playlists by handle or channel ID with cursor pagination (title, video count, thumbnail).
func (n *YoutubeNamespace) IterChannelPlaylists(ctx context.Context, input YoutubeChannelPlaylistsInput, opts ...RequestOption) *Paginator[YoutubeChannelPlaylistsPlaylist, YoutubeChannelPlaylistsData] {
	return newPaginator[YoutubeChannelPlaylistsPlaylist, YoutubeChannelPlaylistsData](n.client, "youtube.channel_playlists", input, "playlists", "nextCursor", opts...)
}

// ChannelPublicEmail calls YouTube Channel Public Email (slug "youtube.channel_public_email").
//
// Get the email address a YouTube creator writes in the channel's public description, the text anyone can read on the About tab. It never returns the business email YouTube hides behind the View email address button; youtube.channel_contact reveals that one.
func (n *YoutubeNamespace) ChannelPublicEmail(ctx context.Context, input YoutubeChannelPublicEmailInput, opts ...RequestOption) (*RunResult[YoutubeChannelPublicEmailData], error) {
	return runTyped[YoutubeChannelPublicEmailData](ctx, n.client, "youtube.channel_public_email", input, opts...)
}

// ChannelSearch calls YouTube Search Within Channel (slug "youtube.channel_search").
//
// Search one YouTube channel's videos by keyword (title, views, length, publish time), by channel handle or channel ID.
func (n *YoutubeNamespace) ChannelSearch(ctx context.Context, input YoutubeChannelSearchInput, opts ...RequestOption) (*RunResult[YoutubeChannelSearchData], error) {
	return runTyped[YoutubeChannelSearchData](ctx, n.client, "youtube.channel_search", input, opts...)
}

// IterChannelSearch iterates items across pages for YouTube Search Within Channel (slug "youtube.channel_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search one YouTube channel's videos by keyword (title, views, length, publish time), by channel handle or channel ID.
func (n *YoutubeNamespace) IterChannelSearch(ctx context.Context, input YoutubeChannelSearchInput, opts ...RequestOption) *Paginator[YoutubeChannelSearchVideo, YoutubeChannelSearchData] {
	return newPaginator[YoutubeChannelSearchVideo, YoutubeChannelSearchData](n.client, "youtube.channel_search", input, "videos", "nextCursor", opts...)
}

// ChannelShorts calls YouTube Channel Shorts (slug "youtube.channel_shorts").
//
// List a YouTube channel's Shorts by handle or channel ID with cursor pagination, views, and publish timestamps.
func (n *YoutubeNamespace) ChannelShorts(ctx context.Context, input YoutubeChannelShortsInput, opts ...RequestOption) (*RunResult[YoutubeChannelShortsData], error) {
	return runTyped[YoutubeChannelShortsData](ctx, n.client, "youtube.channel_shorts", input, opts...)
}

// IterChannelShorts iterates items across pages for YouTube Channel Shorts (slug "youtube.channel_shorts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a YouTube channel's Shorts by handle or channel ID with cursor pagination, views, and publish timestamps.
func (n *YoutubeNamespace) IterChannelShorts(ctx context.Context, input YoutubeChannelShortsInput, opts ...RequestOption) *Paginator[YoutubeChannelShortsShort, YoutubeChannelShortsData] {
	return newPaginator[YoutubeChannelShortsShort, YoutubeChannelShortsData](n.client, "youtube.channel_shorts", input, "shorts", "nextCursor", opts...)
}

// ChannelVideos calls YouTube Channel Videos (slug "youtube.channel_videos").
//
// List the regular videos on a YouTube channel's Videos tab by handle or channel ID, with cursor pagination (title, views, length, publish time). Shorts are not included; use youtube.channel_shorts for them and youtube.channel_lives for live streams.
func (n *YoutubeNamespace) ChannelVideos(ctx context.Context, input YoutubeChannelVideosInput, opts ...RequestOption) (*RunResult[YoutubeChannelVideosData], error) {
	return runTyped[YoutubeChannelVideosData](ctx, n.client, "youtube.channel_videos", input, opts...)
}

// IterChannelVideos iterates items across pages for YouTube Channel Videos (slug "youtube.channel_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the regular videos on a YouTube channel's Videos tab by handle or channel ID, with cursor pagination (title, views, length, publish time). Shorts are not included; use youtube.channel_shorts for them and youtube.channel_lives for live streams.
func (n *YoutubeNamespace) IterChannelVideos(ctx context.Context, input YoutubeChannelVideosInput, opts ...RequestOption) *Paginator[YoutubeChannelVideosVideo, YoutubeChannelVideosData] {
	return newPaginator[YoutubeChannelVideosVideo, YoutubeChannelVideosData](n.client, "youtube.channel_videos", input, "videos", "nextCursor", opts...)
}

// CommentReplies calls YouTube Comment Replies (slug "youtube.comment_replies").
//
// List replies to a YouTube comment using a continuation token with cursor pagination (text, author, likes, publish time).
func (n *YoutubeNamespace) CommentReplies(ctx context.Context, input YoutubeCommentRepliesInput, opts ...RequestOption) (*RunResult[YoutubeCommentRepliesData], error) {
	return runTyped[YoutubeCommentRepliesData](ctx, n.client, "youtube.comment_replies", input, opts...)
}

// CommunityPost calls YouTube Community Post (slug "youtube.community_post").
//
// Fetch a single YouTube community post by URL (text, images, channel, publish time).
func (n *YoutubeNamespace) CommunityPost(ctx context.Context, input YoutubeCommunityPostInput, opts ...RequestOption) (*RunResult[YoutubeCommunityPostData], error) {
	return runTyped[YoutubeCommunityPostData](ctx, n.client, "youtube.community_post", input, opts...)
}

// CommunityPostComments calls YouTube Community Post Comments (slug "youtube.community_post_comments").
//
// List the comments on a YouTube community post by post URL (text, author, likes, replies, time).
func (n *YoutubeNamespace) CommunityPostComments(ctx context.Context, input YoutubeCommunityPostCommentsInput, opts ...RequestOption) (*RunResult[YoutubeCommunityPostCommentsData], error) {
	return runTyped[YoutubeCommunityPostCommentsData](ctx, n.client, "youtube.community_post_comments", input, opts...)
}

// IterCommunityPostComments iterates items across pages for YouTube Community Post Comments (slug "youtube.community_post_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the comments on a YouTube community post by post URL (text, author, likes, replies, time).
func (n *YoutubeNamespace) IterCommunityPostComments(ctx context.Context, input YoutubeCommunityPostCommentsInput, opts ...RequestOption) *Paginator[YoutubeCommunityPostCommentsComment, YoutubeCommunityPostCommentsData] {
	return newPaginator[YoutubeCommunityPostCommentsComment, YoutubeCommunityPostCommentsData](n.client, "youtube.community_post_comments", input, "comments", "nextCursor", opts...)
}

// Playlist calls YouTube Playlist (slug "youtube.playlist").
//
// List every video in a YouTube playlist (title, length, and channel per video plus playlist owner and totals).
func (n *YoutubeNamespace) Playlist(ctx context.Context, input YoutubePlaylistInput, opts ...RequestOption) (*RunResult[YoutubePlaylistData], error) {
	return runTyped[YoutubePlaylistData](ctx, n.client, "youtube.playlist", input, opts...)
}

// IterPlaylist iterates items across pages for YouTube Playlist (slug "youtube.playlist").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List every video in a YouTube playlist (title, length, and channel per video plus playlist owner and totals).
func (n *YoutubeNamespace) IterPlaylist(ctx context.Context, input YoutubePlaylistInput, opts ...RequestOption) *Paginator[YoutubePlaylistVideo, YoutubePlaylistData] {
	return newPaginator[YoutubePlaylistVideo, YoutubePlaylistData](n.client, "youtube.playlist", input, "videos", "nextCursor", opts...)
}

// RelatedVideos calls YouTube Related Videos (slug "youtube.related_videos").
//
// List the videos YouTube recommends for a video or Short URL, in YouTube's order. Results exclude the separate Shorts shelf.
func (n *YoutubeNamespace) RelatedVideos(ctx context.Context, input YoutubeRelatedVideosInput, opts ...RequestOption) (*RunResult[YoutubeRelatedVideosData], error) {
	return runTyped[YoutubeRelatedVideosData](ctx, n.client, "youtube.related_videos", input, opts...)
}

// IterRelatedVideos iterates items across pages for YouTube Related Videos (slug "youtube.related_videos").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the videos YouTube recommends for a video or Short URL, in YouTube's order. Results exclude the separate Shorts shelf.
func (n *YoutubeNamespace) IterRelatedVideos(ctx context.Context, input YoutubeRelatedVideosInput, opts ...RequestOption) *Paginator[YoutubeRelatedVideosVideo, YoutubeRelatedVideosData] {
	return newPaginator[YoutubeRelatedVideosVideo, YoutubeRelatedVideosData](n.client, "youtube.related_videos", input, "videos", "nextCursor", opts...)
}

// Search calls YouTube Search (slug "youtube.search").
//
// Search YouTube and get matching videos (title, channel, views, length, publish time) as normalized JSON.
func (n *YoutubeNamespace) Search(ctx context.Context, input YoutubeSearchInput, opts ...RequestOption) (*RunResult[YoutubeSearchData], error) {
	return runTyped[YoutubeSearchData](ctx, n.client, "youtube.search", input, opts...)
}

// IterSearch iterates items across pages for YouTube Search (slug "youtube.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search YouTube and get matching videos (title, channel, views, length, publish time) as normalized JSON.
func (n *YoutubeNamespace) IterSearch(ctx context.Context, input YoutubeSearchInput, opts ...RequestOption) *Paginator[YoutubeSearchVideo, YoutubeSearchData] {
	return newPaginator[YoutubeSearchVideo, YoutubeSearchData](n.client, "youtube.search", input, "videos", "nextCursor", opts...)
}

// SearchChannels calls YouTube Channel Search (slug "youtube.search_channels").
//
// Search YouTube channels by keyword: channel ID, name, handle, description, subscriber count and avatar.
func (n *YoutubeNamespace) SearchChannels(ctx context.Context, input YoutubeSearchChannelsInput, opts ...RequestOption) (*RunResult[YoutubeSearchChannelsData], error) {
	return runTyped[YoutubeSearchChannelsData](ctx, n.client, "youtube.search_channels", input, opts...)
}

// IterSearchChannels iterates items across pages for YouTube Channel Search (slug "youtube.search_channels").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search YouTube channels by keyword: channel ID, name, handle, description, subscriber count and avatar.
func (n *YoutubeNamespace) IterSearchChannels(ctx context.Context, input YoutubeSearchChannelsInput, opts ...RequestOption) *Paginator[YoutubeSearchChannelsChannel, YoutubeSearchChannelsData] {
	return newPaginator[YoutubeSearchChannelsChannel, YoutubeSearchChannelsData](n.client, "youtube.search_channels", input, "channels", "nextCursor", opts...)
}

// SearchHashtag calls YouTube Hashtag Search (slug "youtube.search_hashtag").
//
// Search YouTube videos by hashtag with cursor pagination (title, channel, views, length, publish time).
func (n *YoutubeNamespace) SearchHashtag(ctx context.Context, input YoutubeSearchHashtagInput, opts ...RequestOption) (*RunResult[YoutubeSearchHashtagData], error) {
	return runTyped[YoutubeSearchHashtagData](ctx, n.client, "youtube.search_hashtag", input, opts...)
}

// IterSearchHashtag iterates items across pages for YouTube Hashtag Search (slug "youtube.search_hashtag").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search YouTube videos by hashtag with cursor pagination (title, channel, views, length, publish time).
func (n *YoutubeNamespace) IterSearchHashtag(ctx context.Context, input YoutubeSearchHashtagInput, opts ...RequestOption) *Paginator[YoutubeSearchHashtagVideo, YoutubeSearchHashtagData] {
	return newPaginator[YoutubeSearchHashtagVideo, YoutubeSearchHashtagData](n.client, "youtube.search_hashtag", input, "videos", "nextCursor", opts...)
}

// SearchShorts calls YouTube Shorts Search (slug "youtube.search_shorts").
//
// Search YouTube Shorts by keyword and get matching Shorts (title, views, URL) with cursor pagination as normalized JSON.
func (n *YoutubeNamespace) SearchShorts(ctx context.Context, input YoutubeSearchShortsInput, opts ...RequestOption) (*RunResult[YoutubeSearchShortsData], error) {
	return runTyped[YoutubeSearchShortsData](ctx, n.client, "youtube.search_shorts", input, opts...)
}

// IterSearchShorts iterates items across pages for YouTube Shorts Search (slug "youtube.search_shorts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search YouTube Shorts by keyword and get matching Shorts (title, views, URL) with cursor pagination as normalized JSON.
func (n *YoutubeNamespace) IterSearchShorts(ctx context.Context, input YoutubeSearchShortsInput, opts ...RequestOption) *Paginator[YoutubeSearchShortsShort, YoutubeSearchShortsData] {
	return newPaginator[YoutubeSearchShortsShort, YoutubeSearchShortsData](n.client, "youtube.search_shorts", input, "shorts", "nextCursor", opts...)
}

// SearchSuggestions calls YouTube Search Suggestions (slug "youtube.search_suggestions").
//
// Get the search suggestions YouTube shows as you type a query, for keyword research.
func (n *YoutubeNamespace) SearchSuggestions(ctx context.Context, input YoutubeSearchSuggestionsInput, opts ...RequestOption) (*RunResult[YoutubeSearchSuggestionsData], error) {
	return runTyped[YoutubeSearchSuggestionsData](ctx, n.client, "youtube.search_suggestions", input, opts...)
}

// TrendingShorts calls YouTube Trending Shorts (slug "youtube.trending_shorts").
//
// List currently trending YouTube Shorts (title, channel, views, likes, duration).
func (n *YoutubeNamespace) TrendingShorts(ctx context.Context, input YoutubeTrendingShortsInput, opts ...RequestOption) (*RunResult[YoutubeTrendingShortsData], error) {
	return runTyped[YoutubeTrendingShortsData](ctx, n.client, "youtube.trending_shorts", input, opts...)
}

// Video calls YouTube Video (slug "youtube.video").
//
// Fetch a YouTube video or Short's metadata (title, channel, views, likes, duration, publish date) by URL or ID.
func (n *YoutubeNamespace) Video(ctx context.Context, input YoutubeVideoInput, opts ...RequestOption) (*RunResult[YoutubeVideoData], error) {
	return runTyped[YoutubeVideoData](ctx, n.client, "youtube.video", input, opts...)
}

// VideoComments calls YouTube Video Comments (slug "youtube.video_comments").
//
// List the comments on a YouTube video or Short by URL with cursor pagination (text, author, likes, reply count).
func (n *YoutubeNamespace) VideoComments(ctx context.Context, input YoutubeVideoCommentsInput, opts ...RequestOption) (*RunResult[YoutubeVideoCommentsData], error) {
	return runTyped[YoutubeVideoCommentsData](ctx, n.client, "youtube.video_comments", input, opts...)
}

// IterVideoComments iterates items across pages for YouTube Video Comments (slug "youtube.video_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the comments on a YouTube video or Short by URL with cursor pagination (text, author, likes, reply count).
func (n *YoutubeNamespace) IterVideoComments(ctx context.Context, input YoutubeVideoCommentsInput, opts ...RequestOption) *Paginator[YoutubeVideoCommentsComment, YoutubeVideoCommentsData] {
	return newPaginator[YoutubeVideoCommentsComment, YoutubeVideoCommentsData](n.client, "youtube.video_comments", input, "comments", "nextCursor", opts...)
}

// VideoDownload calls YouTube Video Download (slug "youtube.video_download").
//
// Download one YouTube video or Short as an MP4 file (H.264 video with AAC audio) at the quality you choose, 360p, 480p, 720p or 1080p, and get a link to the file that works with no API key for 3 days. When YouTube has no H.264 file of the video at that quality, you get the nearest quality it has, which can be higher or lower; quality, width and height in the answer report what you got. Videos an hour long work. The price is a small amount per call plus an amount per GB of the file you get, never more than a maximum per minute of video at the quality you choose, metered by the second on the video's length plus one second. The video's length is looked up first, so the call is refused with no charge when its maximum is more than your maxCost, and a live stream or a premiere that has not aired yet is refused with no charge too. A download takes from a few seconds to a few minutes, so the call returns a request id with a link that collects the file when it is ready.
func (n *YoutubeNamespace) VideoDownload(ctx context.Context, input YoutubeVideoDownloadInput, opts ...RequestOption) (*RunResult[YoutubeVideoDownloadData], error) {
	return runTyped[YoutubeVideoDownloadData](ctx, n.client, "youtube.video_download", input, opts...)
}

// VideoSponsors calls YouTube Video Sponsors (slug "youtube.video_sponsors").
//
// Detect suspected sponsors and paid promotions in a YouTube video by URL (sponsor names, websites, confidence).
func (n *YoutubeNamespace) VideoSponsors(ctx context.Context, input YoutubeVideoSponsorsInput, opts ...RequestOption) (*RunResult[YoutubeVideoSponsorsData], error) {
	return runTyped[YoutubeVideoSponsorsData](ctx, n.client, "youtube.video_sponsors", input, opts...)
}

// VideoTranscript calls YouTube Video Transcript (slug "youtube.video_transcript").
//
// Get a YouTube transcript: the captions or subtitles of a YouTube video or Short, by URL or video ID.
func (n *YoutubeNamespace) VideoTranscript(ctx context.Context, input YoutubeVideoTranscriptInput, opts ...RequestOption) (*RunResult[YoutubeVideoTranscriptData], error) {
	return runTyped[YoutubeVideoTranscriptData](ctx, n.client, "youtube.video_transcript", input, opts...)
}

// VideoTranscriptFull calls YouTube Video Transcript (Provenance) (slug "youtube.video_transcript_full").
//
// Get a YouTube transcript with timestamps: timed caption segments for a video or Short, and whether they are creator-written or auto-generated.
func (n *YoutubeNamespace) VideoTranscriptFull(ctx context.Context, input YoutubeVideoTranscriptFullInput, opts ...RequestOption) (*RunResult[YoutubeVideoTranscriptFullData], error) {
	return runTyped[YoutubeVideoTranscriptFullData](ctx, n.client, "youtube.video_transcript_full", input, opts...)
}
