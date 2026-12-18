// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// NaverBlogSearchInput is the request body for Naver Blog Search (naver.blog_search).
type NaverBlogSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of title-enriched posts to return, from 1 to 5 (default 5).
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword phrase to search across Naver blogs.
	Query string `json:"query"`
	// Sort: Order posts by Naver relevance or newest publication date (default relevance).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// NaverBlogSearchData is the data payload for Naver Blog Search (naver.blog_search).
type NaverBlogSearchData struct {
	// Items: Blog posts in Naver's requested search order. Populated whenever the provider has data for the entity.
	Items []NaverBlogSearchItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or an empty string when no next page is available.
	NextCursor *string `json:"nextCursor"`
	// Total: Naver's reported number of matching blog posts.
	Total int64 `json:"total"`
}

// NaverBlogSearchItem is a generated object type.
type NaverBlogSearchItem struct {
	// BloggerName: Blogger display name.
	BloggerName string `json:"bloggerName"`
	// BloggerURL: Public root URL for the blog that published the post.
	BloggerURL string `json:"bloggerUrl"`
	// CreatedUtc: Publication date as a UTC epoch timestamp in seconds.
	CreatedUtc float64 `json:"createdUtc"`
	// Description: Search-result excerpt from the post.
	Description string `json:"description"`
	// Language: Two-letter language code Naver detected for the post text.
	Language *string `json:"language,omitempty"`
	// Rank: One-based rank within this result page.
	Rank int64 `json:"rank"`
	// Title: Blog post title.
	Title string `json:"title"`
	// URL: Public blog post URL.
	URL string `json:"url"`
}

// NaverNewsInput is the request body for Naver News (naver.news).
type NaverNewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Which page of 10 articles to return, from 1 to 40. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Naver News search query, usually in Korean, e.g. 삼성전자.
	Query string `json:"query"`
	// Sort: Order of the articles: relevance (the default, Naver's ranking) or recent (newest first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// NaverNewsData is the data payload for Naver News (naver.news).
type NaverNewsData struct {
	// Items: Articles in the requested order. Populated whenever the provider has data for the entity.
	Items []NaverNewsItem `json:"items"`
	// Query: The query Naver News searched.
	Query string `json:"query"`
}

// NaverNewsItem is a generated object type.
type NaverNewsItem struct {
	// CreatedUtc: Publication date at day precision (Naver shows the day, or an age such as 12시간 전), so the time of day is not known. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *int64 `json:"createdUtc,omitempty"`
	// Image: Article thumbnail served from Naver's image proxy. The query string carries the image identity, so it is kept. null when the article has none.
	Image *string `json:"image,omitempty"`
	// Position: 1-based rank of the article on this page. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// Snippet: Article excerpt Naver shows, null when it shows none. Populated whenever the provider has data for the entity.
	Snippet *string `json:"snippet,omitempty"`
	// Source: Publisher name, e.g. 연합뉴스. Populated whenever the provider has data for the entity.
	Source *string `json:"source,omitempty"`
	// Title: Article headline. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Article URL on the publisher's site, with trailing utm_* tracking parameters removed. Query parameters a publisher needs to open the article are kept. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// NaverSearchInput is the request body for Naver Search (naver.search).
type NaverSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Which page of 15 web results to return, from 1 to 40. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Naver search query, usually in Korean, e.g. 삼성전자.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// NaverSearchData is the data payload for Naver Search (naver.search).
type NaverSearchData struct {
	// Items: Web results in Naver's ranked order. Populated whenever the provider has data for the entity.
	Items []NaverSearchItem `json:"items"`
	// Query: The query Naver searched.
	Query string `json:"query"`
}

// NaverSearchItem is a generated object type.
type NaverSearchItem struct {
	// DisplayURL: The URL as Naver displays it under the title, e.g. www.samsung.com.
	DisplayURL *string `json:"displayUrl,omitempty"`
	// Domain: Host of the result URL without a leading www., e.g. samsung.com.
	Domain *string `json:"domain,omitempty"`
	// Image: Site icon or thumbnail Naver shows beside the result, served from Naver's image proxy. The query string carries the image identity, so it is kept. null when Naver shows none.
	Image *string `json:"image,omitempty"`
	// Position: 1-based rank of the result on this page; every page starts again at 1. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// SiteName: Site name Naver shows beside the result, e.g. 나무위키.
	SiteName *string `json:"siteName,omitempty"`
	// Snippet: Text excerpt Naver shows under the result, null when it shows none. Populated whenever the provider has data for the entity.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Result title as Naver shows it. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Destination URL of the result. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// NaverNamespace exposes typed methods for the naver platform.
type NaverNamespace struct {
	client *Client
}

// BlogSearch calls Naver Blog Search (slug "naver.blog_search").
//
// Search up to five enriched Naver blog results by keyword with stable cursor pagination: result rank, title, excerpt, post and blogger URLs, blogger name, publish time, and Naver's total match count.
func (n *NaverNamespace) BlogSearch(ctx context.Context, input NaverBlogSearchInput, opts ...RequestOption) (*RunResult[NaverBlogSearchData], error) {
	return runTyped[NaverBlogSearchData](ctx, n.client, "naver.blog_search", input, opts...)
}

// IterBlogSearch iterates items across pages for Naver Blog Search (slug "naver.blog_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search up to five enriched Naver blog results by keyword with stable cursor pagination: result rank, title, excerpt, post and blogger URLs, blogger name, publish time, and Naver's total match count.
func (n *NaverNamespace) IterBlogSearch(ctx context.Context, input NaverBlogSearchInput, opts ...RequestOption) *Paginator[NaverBlogSearchItem, NaverBlogSearchData] {
	return newPaginator[NaverBlogSearchItem, NaverBlogSearchData](n.client, "naver.blog_search", input, "items", "nextCursor", opts...)
}

// News calls Naver News (slug "naver.news").
//
// Search Naver News, Korea's leading news search, and get the matching articles (headline, article URL, snippet, publisher, publish date, thumbnail) as clean JSON, 10 per page, by relevance or newest first. Page through deeper results with page.
func (n *NaverNamespace) News(ctx context.Context, input NaverNewsInput, opts ...RequestOption) (*RunResult[NaverNewsData], error) {
	return runTyped[NaverNewsData](ctx, n.client, "naver.news", input, opts...)
}

// Search calls Naver Search (slug "naver.search").
//
// Run a Naver web search, Korea's leading search engine, and get the ranked web results (position, title, URL, snippet, display URL, domain, site name, site icon) as clean JSON, 15 per page. Page through deeper results with page.
func (n *NaverNamespace) Search(ctx context.Context, input NaverSearchInput, opts ...RequestOption) (*RunResult[NaverSearchData], error) {
	return runTyped[NaverSearchData](ctx, n.client, "naver.search", input, opts...)
}
