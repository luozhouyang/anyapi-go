// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TwitchChannelVideosInput is the request body for Twitch Channel Videos (twitch.channel_videos).
type TwitchChannelVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Public Twitch channel login, such as ninja. Use the name from the channel URL without an @ sign.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Videos per page, up to 100. The price is the same for every page size.
	Limit *int64 `json:"limit,omitempty"`
	// Page: Page number, starting at 1. Pass the previous response's nextPage and keep limit the same. Only the newest 1,000 videos are available.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TwitchChannelVideosData is the data payload for Twitch Channel Videos (twitch.channel_videos).
type TwitchChannelVideosData struct {
	// NextPage: Pass this number as page with the same login and limit to continue. Null when no next page is reported.
	NextPage *int64 `json:"nextPage"`
	// Page: Current page number, starting at 1.
	Page int64 `json:"page"`
	// Videos: Channel videos, newest first. Populated whenever the provider has data for the entity.
	Videos []TwitchChannelVideosVideo `json:"videos"`
	// WindowEndUtc: UTC epoch timestamp in seconds (Unix time) at midnight on the last day covered by this page. Multiply by 1000 for a JS Date in milliseconds.
	WindowEndUtc int64 `json:"windowEndUtc"`
	// WindowStartUtc: UTC epoch timestamp in seconds (Unix time) at midnight on the first day covered by this page. Multiply by 1000 for a JS Date in milliseconds.
	WindowStartUtc int64 `json:"windowStartUtc"`
}

// TwitchChannelVideosVideo is a generated object type.
type TwitchChannelVideosVideo struct {
	// AnimatedPreviewURL: URL of the image strip Twitch uses to preview the video.
	AnimatedPreviewURL string `json:"animatedPreviewUrl"`
	// BroadcastType: Twitch video type, such as ARCHIVE for a past broadcast or HIGHLIGHT for a highlight.
	BroadcastType string `json:"broadcastType"`
	// BroadcasterDisplayName: Display name of the broadcaster.
	BroadcasterDisplayName string `json:"broadcasterDisplayName"`
	// BroadcasterID: ID of the channel that hosts the video.
	BroadcasterID string `json:"broadcasterId"`
	// BroadcasterImage: Profile image URL of the broadcaster.
	BroadcasterImage string `json:"broadcasterImage"`
	// BroadcasterLogin: Login of the channel that hosts the video.
	BroadcasterLogin string `json:"broadcasterLogin"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc int64 `json:"createdUtc"`
	// CreatorDisplayName: Display name of the video creator.
	CreatorDisplayName string `json:"creatorDisplayName"`
	// CreatorID: ID of the account that created the video.
	CreatorID string `json:"creatorId"`
	// CreatorLogin: Login of the video creator, who may differ from the broadcaster on a highlight.
	CreatorLogin string `json:"creatorLogin"`
	// Description: Video description, if available.
	Description *string `json:"description,omitempty"`
	// DurationSeconds: Video duration in seconds.
	DurationSeconds int64 `json:"durationSeconds"`
	// GameID: Twitch game or category ID, if assigned.
	GameID *string `json:"gameId,omitempty"`
	// GameName: Game or category name, such as Just Chatting, if assigned.
	GameName *string `json:"gameName,omitempty"`
	// ID: Twitch video ID.
	ID string `json:"id"`
	// Image: Video thumbnail URL.
	Image string `json:"image"`
	// PublishedUtc: Publication time as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PublishedUtc int64 `json:"publishedUtc"`
	// Title: Video title.
	Title string `json:"title"`
	// URL: Twitch video permalink.
	URL string `json:"url"`
	// Views: Number of views of the video.
	Views int64 `json:"views"`
}

// TwitchNamespace exposes typed methods for the twitch platform.
type TwitchNamespace struct {
	client *Client
}

// ChannelVideos calls Twitch Channel Videos (slug "twitch.channel_videos").
//
// List a Twitch channel's past broadcasts, highlights and uploads by login, newest first. Get up to 100 videos per page with views, duration, game, broadcaster and video creator.
func (n *TwitchNamespace) ChannelVideos(ctx context.Context, input TwitchChannelVideosInput, opts ...RequestOption) (*RunResult[TwitchChannelVideosData], error) {
	return runTyped[TwitchChannelVideosData](ctx, n.client, "twitch.channel_videos", input, opts...)
}
