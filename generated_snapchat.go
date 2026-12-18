// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SnapchatProfileInput is the request body for Snapchat Profile (snapchat.profile).
type SnapchatProfileInput struct {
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
	// Username: The Snapchat username or profile URL to look up (e.g. fcbarcelona or https://www.snapchat.com/add/fcbarcelona).
	Username string `json:"username"`
}

// SnapchatProfileData is the data payload for Snapchat Profile (snapchat.profile).
type SnapchatProfileData struct {
	// Items: Profile record for the requested Snapchat username (one item). Populated whenever the provider has data for the entity.
	Items []SnapchatProfileItem `json:"items"`
}

// SnapchatProfileItem is a generated object type.
type SnapchatProfileItem struct {
	// Bio: The profile's public bio / description text. Empty when the profile has none.
	Bio *string `json:"bio,omitempty"`
	// Category: The profile's category (e.g. "Government Org"). Empty when the upstream omits it.
	Category *string `json:"category,omitempty"`
	// DisplayName: The profile's public display name. Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	// Handle: The profile's Snapchat username (add-me handle). Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: URL of the profile avatar image, with tracking query params stripped. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Stories: Recent public stories on the profile.
	Stories []SnapchatProfileItemStorie `json:"stories,omitempty"`
	// Subscribers: Public subscriber count.
	Subscribers *int64 `json:"subscribers,omitempty"`
	// URL: Canonical public profile URL, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The profile's linked website URL. Empty when the profile has none.
	Website *string `json:"website,omitempty"`
}

// SnapchatProfileItemStorie is a generated object type.
type SnapchatProfileItemStorie struct {
	// ID: Story identifier.
	ID *string `json:"id,omitempty"`
	// StoryTitle: Story title. Empty when the story has no title.
	StoryTitle *string `json:"storyTitle,omitempty"`
	// ThumbnailURL: Story thumbnail image URL, preserving signed delivery parameters required to load the preview.
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
}

// SnapchatSpotlightInput is the request body for Snapchat Spotlight (snapchat.spotlight).
type SnapchatSpotlightInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `durationMs`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Snapchat Spotlight URL, e.g. https://www.snapchat.com/spotlight/<id> or https://www.snapchat.com/@<user>/spotlight/<id>. The bare Spotlight id also works.
	URL string `json:"url"`
}

// SnapchatSpotlightData is the data payload for Snapchat Spotlight (snapchat.spotlight).
type SnapchatSpotlightData struct {
	// Items: The Spotlight, as a single-item list. Populated whenever the provider has data for the entity.
	Items []SnapchatSpotlightItem `json:"items"`
}

// SnapchatSpotlightItem is a generated object type.
type SnapchatSpotlightItem struct {
	// Author: Creator's Snapchat username.
	Author *string `json:"author,omitempty"`
	// AuthorName: Creator's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Creator's Snapchat profile URL.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Description Snapchat generates for the video.
	Description *string `json:"description,omitempty"`
	// DurationMs: Video length in milliseconds. Some sources round it to whole seconds; name durationMs in requireFields for the exact value.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Video height in pixels.
	Height *int64 `json:"height,omitempty"`
	// ID: Spotlight story id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// Title: Title Snapchat generates for the video.
	Title *string `json:"title,omitempty"`
	// URL: Canonical Spotlight URL.
	URL *string `json:"url,omitempty"`
	// VideoURL: Video file URL.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: View count.
	Views *int64 `json:"views,omitempty"`
	// Width: Video width in pixels.
	Width *int64 `json:"width,omitempty"`
}

// SnapchatNamespace exposes typed methods for the snapchat platform.
type SnapchatNamespace struct {
	client *Client
}

// Profile calls Snapchat Profile (slug "snapchat.profile").
//
// Fetch a Snapchat user's public profile by username: display name, bio, subscriber count, and recent public content.
func (n *SnapchatNamespace) Profile(ctx context.Context, input SnapchatProfileInput, opts ...RequestOption) (*RunResult[SnapchatProfileData], error) {
	return runTyped[SnapchatProfileData](ctx, n.client, "snapchat.profile", input, opts...)
}

// Spotlight calls Snapchat Spotlight (slug "snapchat.spotlight").
//
// Fetch a public Snapchat Spotlight video by URL: title, description, views, shares, comments, likes, upload date, duration, creator, thumbnail and video URL.
func (n *SnapchatNamespace) Spotlight(ctx context.Context, input SnapchatSpotlightInput, opts ...RequestOption) (*RunResult[SnapchatSpotlightData], error) {
	return runTyped[SnapchatSpotlightData](ctx, n.client, "snapchat.spotlight", input, opts...)
}
