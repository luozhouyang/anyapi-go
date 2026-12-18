// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// LinktreeProfileInput is the request body for Linktree Profile (linktree.profile).
type LinktreeProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `title`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a page that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The Linktree profile URL, e.g. https://linktr.ee/mkbhd.
	URL string `json:"url"`
}

// LinktreeProfileData is the data payload for Linktree Profile (linktree.profile).
type LinktreeProfileData struct {
	// AppleMusic: Apple Music artist URL listed in the page's social icons; null when none.
	AppleMusic *string `json:"appleMusic,omitempty"`
	// ApplePodcast: Apple Podcasts show URL listed in the page's social icons; null when none.
	ApplePodcast *string `json:"applePodcast,omitempty"`
	// AvatarURL: Profile picture URL; null when none is set. Populated whenever the provider has data for the entity.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Description: The page's bio as plain text; null when none is set.
	Description *string `json:"description,omitempty"`
	// Email: Contact email listed on the page; null when none is listed.
	Email *string `json:"email,omitempty"`
	// Facebook: Facebook page URL listed in the page's social icons; null when none.
	Facebook *string `json:"facebook,omitempty"`
	// ID: Linktree account id.
	ID *string `json:"id,omitempty"`
	// Instagram: Instagram profile URL listed in the page's social icons; null when none.
	Instagram *string `json:"instagram,omitempty"`
	// Linkedin: LinkedIn profile URL listed in the page's social icons; null when none.
	Linkedin *string `json:"linkedin,omitempty"`
	// Links: The page's link cards in page order. Headers and group cards have no url. Populated whenever the provider has data for the entity.
	Links []LinktreeProfileLink `json:"links,omitempty"`
	// Soundcloud: SoundCloud profile URL listed in the page's social icons; null when none.
	Soundcloud *string `json:"soundcloud,omitempty"`
	// Spotify: Spotify artist or show URL listed in the page's social icons; null when none.
	Spotify *string `json:"spotify,omitempty"`
	// Tiktok: TikTok profile URL listed in the page's social icons; null when none.
	Tiktok *string `json:"tiktok,omitempty"`
	// Timezone: The account's timezone as the page reports it, e.g. America/New_York.
	Timezone *string `json:"timezone,omitempty"`
	// Title: The page's title; the username when none is set. Null when this source does not report it.
	Title *string `json:"title,omitempty"`
	// Twitch: Twitch channel URL listed in the page's social icons; null when none.
	Twitch *string `json:"twitch,omitempty"`
	// Username: The page's Linktree username. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verticals: Creator categories picked on Linktree, e.g. Creator or Music.
	Verticals []string `json:"verticals,omitempty"`
	// X: X (Twitter) profile URL listed in the page's social icons; null when none.
	X *string `json:"x,omitempty"`
	// Youtube: YouTube channel URL listed in the page's social icons; null when none.
	Youtube *string `json:"youtube,omitempty"`
}

// LinktreeProfileLink is a generated object type.
type LinktreeProfileLink struct {
	// ID: Link card id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Locked: True when Linktree locks the card and withholds its destination. Null when this source does not report it.
	Locked *bool `json:"locked,omitempty"`
	// ThumbnailURL: Card thumbnail URL; null when none is set or when this source does not report it.
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	// Title: Card title; null when none is set.
	Title *string `json:"title,omitempty"`
	// Type: Linktree card type, e.g. CLASSIC, HEADER, GROUP or YOUTUBE_VIDEO. Populated whenever the provider has data for the entity.
	Type *string `json:"type,omitempty"`
	// URL: Where the card links to; null for headers, groups and locked cards. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// LinktreeNamespace exposes typed methods for the linktree platform.
type LinktreeNamespace struct {
	client *Client
}

// Profile calls Linktree Profile (slug "linktree.profile").
//
// Get a public Linktree page by URL: title, bio, picture, contact email, linked social accounts, and every link card with its destination.
func (n *LinktreeNamespace) Profile(ctx context.Context, input LinktreeProfileInput, opts ...RequestOption) (*RunResult[LinktreeProfileData], error) {
	return runTyped[LinktreeProfileData](ctx, n.client, "linktree.profile", input, opts...)
}
