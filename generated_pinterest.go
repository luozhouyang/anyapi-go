// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PinterestPinInput is the request body for Pinterest Pin (pinterest.pin).
type PinterestPinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PinID: Numeric Pinterest pin id, the number in the pin URL (https://www.pinterest.com/pin/<id>/), e.g. 101049585382283341. A Pinterest Search result whose id is all digits can be sent here; a result whose id is an opaque token starting with e1_ cannot. Send this or url.
	PinID *string `json:"pinId,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Pinterest pin URL carrying the numeric pin id, e.g. https://www.pinterest.com/pin/101049585382283341/. Country sites such as uk.pinterest.com or pinterest.de work too. pin.it short links are not accepted: open the link in a browser and send the pinterest.com/pin/... address it lands on. Send this or pinId.
	URL *string `json:"url,omitempty"`
}

// PinterestPinData is the data payload for Pinterest Pin (pinterest.pin).
//
// One Pinterest pin: identity, text, media, outbound link, engagement, pinner and board.
type PinterestPinData struct {
	// Author: Username (handle) of the account that saved the pin. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// AuthorFollowers: Follower count of the account that saved the pin. Populated whenever the provider has data for the entity.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorID: Numeric Pinterest user id of the account that saved the pin.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorName: Display name of the account that saved the pin.
	AuthorName *string `json:"authorName,omitempty"`
	// BoardID: Numeric id of the board the pin was saved to.
	BoardID *string `json:"boardId,omitempty"`
	// BoardName: Name of the board the pin was saved to. Populated whenever the provider has data for the entity.
	BoardName *string `json:"boardName,omitempty"`
	// BoardURL: URL of the board the pin was saved to.
	BoardURL *string `json:"boardUrl,omitempty"`
	// Comments: Comment count, or null when the source does not report it.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Pin description text, or null when the pin has none.
	Description *string `json:"description,omitempty"`
	// Domain: Domain of the outbound link (e.g. tilebar.com), or null when the pin has no link.
	Domain *string `json:"domain,omitempty"`
	// Hashtags: Hashtags on the pin.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Numeric Pinterest pin id, as a string.
	ID string `json:"id"`
	// Image: URL of the pin's original-size image; for a video pin, its cover image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsVideo: True when the pin is a video.
	IsVideo *bool `json:"isVideo,omitempty"`
	// Likes: Reaction count, or null when the source does not report it.
	Likes *int64 `json:"likes,omitempty"`
	// Link: The outbound website link the pin points to, or null when it has none.
	Link *string `json:"link,omitempty"`
	// Saves: Number of times the pin has been saved (repinned). Populated whenever the provider has data for the entity.
	Saves *int64 `json:"saves,omitempty"`
	// Title: Pin title, or null when the pin has none.
	Title *string `json:"title,omitempty"`
	// URL: Canonical pin URL (https://www.pinterest.com/pin/<id>/).
	URL string `json:"url"`
	// VideoURL: URL of the pin's video, or null when the pin is not a video.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// PinterestSearchInput is the request body for Pinterest Search (pinterest.search).
type PinterestSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Page size to ask for (1-20). Some sources return their whole page of about 20 pins whatever limit says: a page is never trimmed after the call, so nextCursor continues exactly where this response ended.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword, topic, brand, or theme to search Pinterest for (e.g. mid-century living room).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `description` or `videoUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a pin that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Type: Kind of results to return. Only all-pins is supported; leave type out for the same results.
	Type *string `json:"type,omitempty"`
}

// PinterestSearchData is the data payload for Pinterest Search (pinterest.search).
type PinterestSearchData struct {
	// Items: Matching Pinterest records: pin or board title, description, image/video URL, creator, and link. Populated whenever the provider has data for the entity.
	Items []PinterestSearchItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of results, or null/empty when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// PinterestSearchItem is a generated object type.
type PinterestSearchItem struct {
	// Author: Username (handle) of the account that saved the pin.
	Author *string `json:"author,omitempty"`
	// AuthorName: Display name of the account that saved the pin.
	AuthorName *string `json:"authorName,omitempty"`
	// Description: The pin's full description text, or null when the source does not provide it.
	Description *string `json:"description,omitempty"`
	// ID: Usually the numeric Pinterest pin id, the number in https://www.pinterest.com/pin/<id>/, which Pinterest Pin accepts as pinId. Some results carry an opaque token starting with e1_ instead; Pinterest Pin does not accept it, and that result's url may not open the pin.
	ID string `json:"id"`
	// Image: URL of the pin's full-size image; for a video pin, its cover image.
	Image *string `json:"image,omitempty"`
	// Title: Pin title, or the pin's description when the pin has no title.
	Title string `json:"title"`
	// URL: Link to the pin on Pinterest. When id is an opaque e1_ token, this link may not open the pin. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: Streaming (HLS) URL of the pin's video, or null when the pin is not a video or the source does not provide it.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// PinterestNamespace exposes typed methods for the pinterest platform.
type PinterestNamespace struct {
	client *Client
}

// Pin calls Pinterest Pin (slug "pinterest.pin").
//
// Fetch one public Pinterest pin by URL or numeric pin id: title, description, image, video, outbound link and site, save count, hashtags, the pinner with their follower count, and the board it was saved to, as normalized JSON. A pin that does not exist is not charged.
func (n *PinterestNamespace) Pin(ctx context.Context, input PinterestPinInput, opts ...RequestOption) (*RunResult[PinterestPinData], error) {
	return runTyped[PinterestPinData](ctx, n.client, "pinterest.pin", input, opts...)
}

// Search calls Pinterest Search (slug "pinterest.search").
//
// Search Pinterest by keyword and get pin results with titles, images, and links.
func (n *PinterestNamespace) Search(ctx context.Context, input PinterestSearchInput, opts ...RequestOption) (*RunResult[PinterestSearchData], error) {
	return runTyped[PinterestSearchData](ctx, n.client, "pinterest.search", input, opts...)
}

// IterSearch iterates items across pages for Pinterest Search (slug "pinterest.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Pinterest by keyword and get pin results with titles, images, and links.
func (n *PinterestNamespace) IterSearch(ctx context.Context, input PinterestSearchInput, opts ...RequestOption) *Paginator[PinterestSearchItem, PinterestSearchData] {
	return newPaginator[PinterestSearchItem, PinterestSearchData](n.client, "pinterest.search", input, "items", "nextCursor", opts...)
}
