// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// BaiduSearchInput is the request body for Baidu Search (baidu.search).
type BaiduSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Which page of about 10 organic results to return, starting at 1. Send page 2, 3, ... to walk deeper; each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Baidu search query, in Chinese or any language, e.g. 人工智能.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BaiduSearchData is the data payload for Baidu Search (baidu.search).
type BaiduSearchData struct {
	// Items: Organic results in Baidu's ranked order. Ads are not included, nor Baidu's own result blocks that link to no single page. Populated whenever the provider has data for the entity.
	Items []BaiduSearchItem `json:"items"`
	// Query: The query Baidu searched.
	Query string `json:"query"`
}

// BaiduSearchItem is a generated object type.
type BaiduSearchItem struct {
	// Domain: Host of the result URL without a leading www., e.g. baike.baidu.com.
	Domain *string `json:"domain,omitempty"`
	// Position: 1-based rank of the result across pages, so page 2 starts at 11. Positions of dropped Baidu blocks are skipped, so the sequence can have gaps. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// PublishedUtc: Page date Baidu shows for the result, at day precision; Baidu often shows a relative age such as 4天前, so the date can be off by a day. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. null when Baidu shows no date.
	PublishedUtc *int64 `json:"publishedUtc,omitempty"`
	// Snippet: Text excerpt Baidu shows under the result, null when it shows none. Populated whenever the provider has data for the entity.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Result title as Baidu shows it. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Destination URL of the result, resolved from Baidu's redirect link. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// BaiduNamespace exposes typed methods for the baidu platform.
type BaiduNamespace struct {
	client *Client
}

// Search calls Baidu Search (slug "baidu.search").
//
// Run a Baidu web search and get the ranked organic results (position, title, destination URL, snippet, domain, publish date) as clean JSON, about 10 per page. Page through deeper results with page.
func (n *BaiduNamespace) Search(ctx context.Context, input BaiduSearchInput, opts ...RequestOption) (*RunResult[BaiduSearchData], error) {
	return runTyped[BaiduSearchData](ctx, n.client, "baidu.search", input, opts...)
}
