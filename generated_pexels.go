// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PexelsSearchPhotosInput is the request body for Pexels Photo Search (pexels.search_photos).
type PexelsSearchPhotosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of photos to return (1-20, default 20). You are billed per photo returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// MinHeight: Only return photos at least this many pixels tall.
	MinHeight *int64 `json:"minHeight,omitempty"`
	// MinWidth: Only return photos at least this many pixels wide.
	MinWidth *int64 `json:"minWidth,omitempty"`
	// Orientation: Only return photos with this orientation. Omit for any orientation.
	Orientation *string `json:"orientation,omitempty"`
	// PeopleCount: Only return photos showing this many people: "0" for none, "1" or "2". Omit for any number.
	PeopleCount *string `json:"peopleCount,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword or phrase to search Pexels photos for, e.g. "coffee" or "city skyline".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PexelsSearchPhotosData is the data payload for Pexels Photo Search (pexels.search_photos).
type PexelsSearchPhotosData struct {
	// Photos: Free Pexels photos matching the keyword, in Pexels' relevance order.
	Photos []PexelsSearchPhotosPhoto `json:"photos"`
}

// PexelsSearchPhotosPhoto is a generated object type.
type PexelsSearchPhotosPhoto struct {
	// Alt: Alt text describing the photo. Populated whenever the provider has data for the entity.
	Alt *string `json:"alt,omitempty"`
	// Color: Dominant color as a hex code, e.g. "#918c79".
	Color *string `json:"color,omitempty"`
	// Colors: Palette of the photo's main colors as hex codes.
	Colors []string `json:"colors,omitempty"`
	// CreatedUtc: When the photo was uploaded. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DownloadURL: Direct download URL for the full-quality file.
	DownloadURL *string `json:"downloadUrl,omitempty"`
	// Height: Original height in pixels. Populated whenever the provider has data for the entity.
	Height *int64 `json:"height,omitempty"`
	// ID: Photo id on the source site. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Display-size image URL, 1440 px wide. The query parameters set the size, so keep the URL intact. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// ImageMedium: Medium image URL, 750 px wide.
	ImageMedium *string `json:"imageMedium,omitempty"`
	// ImageOriginal: Full-resolution original image URL. Populated whenever the provider has data for the entity.
	ImageOriginal *string `json:"imageOriginal,omitempty"`
	// License: License the photo is published under. "Pexels" means the Pexels License: free to use, attribution appreciated but not required. Populated whenever the provider has data for the entity.
	License *string `json:"license,omitempty"`
	// Orientation: landscape, portrait, or square.
	Orientation *string `json:"orientation,omitempty"`
	// Photographer: Photographer's display name, for attribution. Populated whenever the provider has data for the entity.
	Photographer *string `json:"photographer,omitempty"`
	// PhotographerAvatarURL: Photographer's profile picture URL.
	PhotographerAvatarURL *string `json:"photographerAvatarUrl,omitempty"`
	// PhotographerInstagramUsername: Photographer's Instagram username, when they list one on Pexels.
	PhotographerInstagramUsername *string `json:"photographerInstagramUsername,omitempty"`
	// PhotographerLocation: Photographer's location as they state it on Pexels, when they list one.
	PhotographerLocation *string `json:"photographerLocation,omitempty"`
	// PhotographerURL: Photographer's Pexels profile page, for attribution. Populated whenever the provider has data for the entity.
	PhotographerURL *string `json:"photographerUrl,omitempty"`
	// PhotographerUsername: Photographer's Pexels handle, without the leading @.
	PhotographerUsername *string `json:"photographerUsername,omitempty"`
	// PublishedUtc: When Pexels published the photo. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PublishedUtc *float64 `json:"publishedUtc,omitempty"`
	// Tags: Pexels' tags for the photo.
	Tags []string `json:"tags,omitempty"`
	// Thumbnail: Thumbnail image URL, 130 px tall.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// Title: Photo title set by the photographer.
	Title *string `json:"title,omitempty"`
	// URL: The photo's page on pexels.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Width: Original width in pixels. Populated whenever the provider has data for the entity.
	Width *int64 `json:"width,omitempty"`
}

// PexelsNamespace exposes typed methods for the pexels platform.
type PexelsNamespace struct {
	client *Client
}

// SearchPhotos calls Pexels Photo Search (slug "pexels.search_photos").
//
// Search Pexels for free stock photos by keyword. Returns image URLs in several sizes, dimensions, alt text, the photographer's name and profile, and the photo's Pexels page.
func (n *PexelsNamespace) SearchPhotos(ctx context.Context, input PexelsSearchPhotosInput, opts ...RequestOption) (*RunResult[PexelsSearchPhotosData], error) {
	return runTyped[PexelsSearchPhotosData](ctx, n.client, "pexels.search_photos", input, opts...)
}
