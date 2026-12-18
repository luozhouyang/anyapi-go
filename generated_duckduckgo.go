// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// DuckduckgoSearchInput is the request body for DuckDuckGo Search (duckduckgo.search).
type DuckduckgoSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: ISO-3166 alpha-2 country DuckDuckGo searches from, e.g. US, GB, DE: DuckDuckGo's region for that country in its main language (Belgium in Dutch, Canada and the US in English, Switzerland in German, Spain in Spanish). Only the countries DuckDuckGo offers are accepted; every country is served by most sources and US, GB and DE by all of them.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of organic results to return (1-10, default 10). DuckDuckGo serves about 10 organic results per page, and some queries carry fewer.
	Limit *int64 `json:"limit,omitempty"`
	// Page: Which page of 10 results to return, starting at 1: page 2 returns results 11-20. Each page is billed as one request. Pages after the first are served only for country US, GB or DE, by the one source that continues each page exactly where the last ended. DuckDuckGo can repeat a result from the previous page, so deduplicate on url, and a limit below 10 drops the rest of that page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The DuckDuckGo search query.
	Query string `json:"query"`
	// SafeSearch: How strictly adult content is filtered out of the results: off applies no filter, moderate (the default) applies the search engine's standard filter, and strict filters the most. A stricter level can return fewer results. A source that cannot apply the level you ask for is skipped.
	SafeSearch *string `json:"safeSearch,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DuckduckgoSearchData is the data payload for DuckDuckGo Search (duckduckgo.search).
type DuckduckgoSearchData struct {
	// Items: Organic results in DuckDuckGo's ranked order. Ads are not included. Populated whenever the provider has data for the entity.
	Items []DuckduckgoSearchItem `json:"items"`
	// Query: The query DuckDuckGo searched.
	Query string `json:"query"`
}

// DuckduckgoSearchItem is a generated object type.
type DuckduckgoSearchItem struct {
	// DisplayURL: The URL as DuckDuckGo displays it under the title, e.g. a host or a host and path. Its format differs by source. null when the source did not send one.
	DisplayURL *string `json:"displayUrl"`
	// Domain: Host of the result URL without a leading www., e.g. runnersworld.com.
	Domain *string `json:"domain"`
	// Position: 1-based rank of the result. On page 2 and later, some sources count from the top of page 1 and others from the top of the page returned. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// Snippet: Text excerpt DuckDuckGo shows under the result. Populated whenever the provider has data for the entity.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Result title as DuckDuckGo shows it. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Destination URL of the result. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// DuckduckgoNamespace exposes typed methods for the duckduckgo platform.
type DuckduckgoNamespace struct {
	client *Client
}

// Search calls DuckDuckGo Search (slug "duckduckgo.search").
//
// Run a DuckDuckGo web search and get the ranked organic results (title, URL, snippet, position, display URL, domain) as clean JSON, ads left out. Returns up to 10 results per call; page deeper with page and pick the country DuckDuckGo searches from.
func (n *DuckduckgoNamespace) Search(ctx context.Context, input DuckduckgoSearchInput, opts ...RequestOption) (*RunResult[DuckduckgoSearchData], error) {
	return runTyped[DuckduckgoSearchData](ctx, n.client, "duckduckgo.search", input, opts...)
}
