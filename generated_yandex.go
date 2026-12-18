// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// YandexReverseImageInput is the request body for Yandex Reverse Image Search (yandex.reverse_image).
type YandexReverseImageInput struct {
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
	// URL: Public direct link to the image file to search with (.jpg, .png, .webp). Some hosts refuse Yandex's image downloader; such an image is refused with no charge.
	URL string `json:"url"`
}

// YandexReverseImageData is the data payload for Yandex Reverse Image Search (yandex.reverse_image).
type YandexReverseImageData struct {
	// ImageURL: The image URL that was searched.
	ImageURL string `json:"imageUrl"`
	// OtherSizes: Copies of the same image at other sizes found on the web.
	OtherSizes []YandexReverseImageOtherSize `json:"otherSizes"`
	// SearchURL: Link to this search on Yandex Images.
	SearchURL *string `json:"searchUrl"`
	// SimilarImages: Visually similar images Yandex suggests.
	SimilarImages []YandexReverseImageSimilarImage `json:"similarImages"`
	// Sites: Web pages that contain the image, in Yandex's order. Populated whenever the provider has data for the entity.
	Sites []YandexReverseImageSite `json:"sites"`
}

// YandexReverseImageOtherSize is a generated object type.
type YandexReverseImageOtherSize struct {
	// Height: Height of the copy in pixels.
	Height *int64 `json:"height,omitempty"`
	// Image: URL of the copy.
	Image string `json:"image"`
	// Width: Width of the copy in pixels.
	Width *int64 `json:"width,omitempty"`
}

// YandexReverseImageSimilarImage is a generated object type.
type YandexReverseImageSimilarImage struct {
	// Image: URL of the similar image file.
	Image *string `json:"image,omitempty"`
	// SearchURL: Link to Yandex Images results for the similar image.
	SearchURL *string `json:"searchUrl,omitempty"`
	// Thumbnail: Small preview hosted by Yandex. The query string carries the image identity, so it is kept.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// Title: Title of the page the similar image comes from.
	Title *string `json:"title,omitempty"`
}

// YandexReverseImageSite is a generated object type.
type YandexReverseImageSite struct {
	// Description: Text Yandex shows for the page.
	Description *string `json:"description,omitempty"`
	// Domain: Domain of the page, e.g. alamy.com.
	Domain *string `json:"domain,omitempty"`
	// Image: URL of the matching image as published on the page, at full size. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ImageHeight: Height of that image in pixels.
	ImageHeight *int64 `json:"imageHeight,omitempty"`
	// ImageWidth: Width of that image in pixels.
	ImageWidth *int64 `json:"imageWidth,omitempty"`
	// Thumbnail: Small preview of the image hosted by Yandex. The query string carries the image identity, so it is kept.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// Title: Title of the page. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: URL of the page, with the utm_* tracking parameters Yandex appends removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// YandexNamespace exposes typed methods for the yandex platform.
type YandexNamespace struct {
	client *Client
}

// ReverseImage calls Yandex Reverse Image Search (slug "yandex.reverse_image").
//
// Reverse image search on Yandex: send an image URL and get the web pages that contain the image (page title, URL, domain, description, full-size image and its size), visually similar images, other sizes of the same image, and the Yandex results page.
func (n *YandexNamespace) ReverseImage(ctx context.Context, input YandexReverseImageInput, opts ...RequestOption) (*RunResult[YandexReverseImageData], error) {
	return runTyped[YandexReverseImageData](ctx, n.client, "yandex.reverse_image", input, opts...)
}
