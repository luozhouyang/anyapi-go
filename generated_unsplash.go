// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// UnsplashSearchPhotosInput is the request body for Unsplash Photo Search (unsplash.search_photos).
type UnsplashSearchPhotosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Color: Only return photos with this dominant color tone. Omit for any color.
	Color *string `json:"color,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of photos to return (1-20, default 20). You are billed per photo returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Orientation: Only return photos with this orientation. Omit for any orientation.
	Orientation *string `json:"orientation,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword or phrase to search Unsplash photos for, e.g. "coffee" or "minimal workspace".
	Query string `json:"query"`
	// SortBy: Order results by best match (relevant, the default) or newest first (recent).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// UnsplashSearchPhotosData is the data payload for Unsplash Photo Search (unsplash.search_photos).
type UnsplashSearchPhotosData struct {
	// Photos: Free Unsplash photos matching the keyword. Unsplash+ premium photos are excluded, so every photo is under the Unsplash License. Unsplash places sponsored photos among the results, flagged by sponsored.
	Photos []UnsplashSearchPhotosPhoto `json:"photos"`
}

// UnsplashSearchPhotosPhoto is a generated object type.
type UnsplashSearchPhotosPhoto struct {
	// Alt: Alt text describing the photo. Populated whenever the provider has data for the entity.
	Alt *string `json:"alt,omitempty"`
	// BlurHash: BlurHash string for rendering a blurred placeholder while the image loads.
	BlurHash *string `json:"blurHash,omitempty"`
	// Color: Dominant color as a hex code, e.g. "#918c79".
	Color *string `json:"color,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Photographer's own description. Absent when they wrote none.
	Description *string `json:"description,omitempty"`
	// DownloadURL: Unsplash download link for the photo.
	DownloadURL *string `json:"downloadUrl,omitempty"`
	// Height: Original height in pixels. Populated whenever the provider has data for the entity.
	Height *int64 `json:"height,omitempty"`
	// ID: Photo id on the source site. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Display-size image URL, 1080 px wide. The query parameters set the size, so keep the URL intact. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// ImageFull: Full-resolution JPEG URL.
	ImageFull *string `json:"imageFull,omitempty"`
	// ImageOriginal: Original image URL at full resolution, unprocessed. Populated whenever the provider has data for the entity.
	ImageOriginal *string `json:"imageOriginal,omitempty"`
	// ImageSmall: Small image URL, 400 px wide.
	ImageSmall *string `json:"imageSmall,omitempty"`
	// Likes: Number of likes on Unsplash.
	Likes *int64 `json:"likes,omitempty"`
	// Photographer: Photographer's display name, for attribution. Populated whenever the provider has data for the entity.
	Photographer *string `json:"photographer,omitempty"`
	// PhotographerAvatarURL: Photographer's profile picture URL.
	PhotographerAvatarURL *string `json:"photographerAvatarUrl,omitempty"`
	// PhotographerBio: Photographer's Unsplash bio, when they wrote one.
	PhotographerBio *string `json:"photographerBio,omitempty"`
	// PhotographerForHire: True when the photographer marks themselves available for hire on Unsplash.
	PhotographerForHire *bool `json:"photographerForHire,omitempty"`
	// PhotographerInstagramUsername: Photographer's Instagram username, when they list one on Unsplash.
	PhotographerInstagramUsername *string `json:"photographerInstagramUsername,omitempty"`
	// PhotographerLocation: Photographer's location as they state it on Unsplash, when they list one.
	PhotographerLocation *string `json:"photographerLocation,omitempty"`
	// PhotographerTotalLikes: Number of photos the photographer has liked on Unsplash.
	PhotographerTotalLikes *int64 `json:"photographerTotalLikes,omitempty"`
	// PhotographerTotalPhotos: Number of photos the photographer has published on Unsplash.
	PhotographerTotalPhotos *int64 `json:"photographerTotalPhotos,omitempty"`
	// PhotographerTwitterUsername: Photographer's X (Twitter) username, when they list one on Unsplash.
	PhotographerTwitterUsername *string `json:"photographerTwitterUsername,omitempty"`
	// PhotographerURL: Photographer's Unsplash profile page, for attribution. Populated whenever the provider has data for the entity.
	PhotographerURL *string `json:"photographerUrl,omitempty"`
	// PhotographerUsername: Photographer's Unsplash username, without the leading @.
	PhotographerUsername *string `json:"photographerUsername,omitempty"`
	// PhotographerWebsite: Photographer's portfolio or personal website, when they list one.
	PhotographerWebsite *string `json:"photographerWebsite,omitempty"`
	// Sponsored: True when Unsplash placed this photo in the results as a sponsored listing.
	Sponsored *bool `json:"sponsored,omitempty"`
	// Thumbnail: Thumbnail image URL, 200 px wide.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// UpdatedUtc: When the photo's record last changed on Unsplash. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: The photo's page on unsplash.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Width: Original width in pixels. Populated whenever the provider has data for the entity.
	Width *int64 `json:"width,omitempty"`
}

// UnsplashNamespace exposes typed methods for the unsplash platform.
type UnsplashNamespace struct {
	client *Client
}

// SearchPhotos calls Unsplash Photo Search (slug "unsplash.search_photos").
//
// Search Unsplash for free stock photos by keyword. Returns image URLs in several sizes, dimensions, alt text, the photographer's name and profile, and the photo's Unsplash page.
func (n *UnsplashNamespace) SearchPhotos(ctx context.Context, input UnsplashSearchPhotosInput, opts ...RequestOption) (*RunResult[UnsplashSearchPhotosData], error) {
	return runTyped[UnsplashSearchPhotosData](ctx, n.client, "unsplash.search_photos", input, opts...)
}
