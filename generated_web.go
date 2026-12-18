// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// WebCrawlInput is the request body for Website Crawl (web.crawl).
type WebCrawlInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of pages to crawl and return (1-10, default 10). You are billed per page returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged. Name the output fields this request must be able to return, for example `language`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. Every source charges the same per page, so this never changes your price. A named field can still be empty on a page that genuinely lacks it.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The website URL or domain to crawl. Pages linked from it on the same site are crawled too.
	URL string `json:"url"`
}

// WebCrawlData is the data payload for Website Crawl (web.crawl).
type WebCrawlData struct {
	// Issues: Pages the crawl reported as failed or skipped. They are never in items and never billed. The list holds what the crawl reported, not every page of the site.
	Issues []WebCrawlIssue `json:"issues,omitempty"`
	// Items: One record per crawled page: its URL and domain, page title, meta description, language, HTTP status, the page content as Markdown text, and the page metadata the source reports. You are billed for these pages only. Populated whenever the provider has data for the entity.
	Items []WebCrawlItem `json:"items"`
	// Summary: Counts for this crawl. They describe the pages this crawl visited and reported, not the whole website, and are not added together into a total.
	Summary *WebCrawlDataSummary `json:"summary,omitempty"`
}

// WebCrawlIssue is a generated object type.
type WebCrawlIssue struct {
	// Outcome: failed: the page could not be fetched or answered with an HTTP error. robots_disallowed: the site's robots.txt does not allow crawling it. skipped: the crawl did not fetch it, for example because it is outside the crawled site.
	Outcome string `json:"outcome"`
	// StatusCode: The HTTP status code the page answered with, or null when unknown.
	StatusCode *int64 `json:"statusCode,omitempty"`
	// URL: The page's URL.
	URL string `json:"url"`
}

// WebCrawlItem is a generated object type.
type WebCrawlItem struct {
	// Author: The author the page declares, or null when unknown.
	Author *string `json:"author,omitempty"`
	// CanonicalURL: The canonical URL the page declares in its own markup, or null when it declares none or the source does not report it.
	CanonicalURL *string `json:"canonicalUrl,omitempty"`
	// ContentType: The content type the page was served with (for example text/html;charset=utf-8), or null when unknown.
	ContentType *string `json:"contentType,omitempty"`
	// Description: The page's meta description, empty when the page has none.
	Description *string `json:"description,omitempty"`
	// Domain: The page's host name, without a leading www. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Headings: The page's headings in document order, each with its level (1 for an h1) and text, or null when the source does not report them.
	Headings []WebCrawlItemHeading `json:"headings,omitempty"`
	// JSONLd: The JSON-LD structured data blocks the page publishes (schema.org Organization, LocalBusiness, BreadcrumbList and so on), as parsed JSON, or null when the source does not report them. They are the publisher's own claims, not verified facts.
	JSONLd []any `json:"jsonLd,omitempty"`
	// Language: The page's declared language code (for example en-US), or null when unknown.
	Language *string `json:"language,omitempty"`
	// ModifiedUtc: When the page says it was last modified, as a UTC epoch timestamp in seconds (Unix time), or null when unknown. Multiply by 1000 for a JS Date in milliseconds.
	ModifiedUtc *int64 `json:"modifiedUtc,omitempty"`
	// PublishedUtc: When the page says it was published, as a UTC epoch timestamp in seconds (Unix time), or null when unknown. Multiply by 1000 for a JS Date in milliseconds.
	PublishedUtc *int64 `json:"publishedUtc,omitempty"`
	// Robots: The page's robots meta directives (for example noindex, nofollow), or null when it declares none or the source does not report them.
	Robots *string `json:"robots,omitempty"`
	// SiteName: The site name the page declares (its og:site_name), or null when unknown.
	SiteName *string `json:"siteName,omitempty"`
	// SourceURL: The URL the crawler requested for this page, before any redirect, or null when unknown.
	SourceURL *string `json:"sourceUrl,omitempty"`
	// StatusCode: The HTTP status code the page answered with, or null when unknown.
	StatusCode *int64 `json:"statusCode,omitempty"`
	// Text: The page content as Markdown. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: The page title, empty when the page has none (a PDF, for example).
	Title *string `json:"title,omitempty"`
	// URL: The crawled page's URL, after any redirect. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// WebCrawlItemHeading is a generated object type.
type WebCrawlItemHeading struct {
	// Level: The heading level, 1 to 6.
	Level *int64 `json:"level,omitempty"`
	// Text: The heading text.
	Text *string `json:"text,omitempty"`
}

// WebCrawlDataSummary is a generated object type.
//
// Counts for this crawl. They describe the pages this crawl visited and reported, not the whole website, and are not added together into a total.
type WebCrawlDataSummary struct {
	// PagesReturned: The number of pages in items, which is the number you are billed for.
	PagesReturned int64 `json:"pagesReturned"`
	// ReportedFailed: The number of pages the crawl reported as failed, or null when the source does not report a complete count.
	ReportedFailed *int64 `json:"reportedFailed"`
	// ReportedSkipped: The number of pages the crawl reported as skipped, including those robots.txt disallows, or null when the source does not report a complete count.
	ReportedSkipped *int64 `json:"reportedSkipped"`
}

// WebMapInput is the request body for Web Map (web.map).
type WebMapInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubdomains: When true (upstream default), include URLs on subdomains of the target (for example docs.example.com when mapping example.com). Set false to return only URLs on the exact host.
	IncludeSubdomains *bool `json:"includeSubdomains,omitempty"`
	// Limit: Maximum number of links to return.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Search: Optional term that orders the returned links by relevance.
	Search *string `json:"search,omitempty"`
	// Sitemap: How to use the site's sitemap.xml when discovering URLs. 'include' (upstream default) merges sitemap URLs with links found by crawling; 'only' returns just the URLs listed in the sitemap (fastest and most authoritative); 'skip' ignores the sitemap and discovers URLs by crawling links. Omit to use 'include'.
	Sitemap *string `json:"sitemap,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The base URL of the site to map into a list of links.
	URL string `json:"url"`
}

// WebMapData is the data payload for Web Map (web.map).
type WebMapData struct {
	// Results: Populated whenever the provider has data for the entity.
	Results []WebMapResult `json:"results"`
}

// WebMapResult is a generated object type.
type WebMapResult struct {
	Description string `json:"description"`
	Title       string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WebScrapeInput is the request body for Scrape Markdown (web.scrape).
type WebScrapeInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BlockAds: When true (upstream default), strip ad and cookie-consent elements before capture. Set false to keep them.
	BlockAds *bool `json:"blockAds,omitempty"`
	// ExcludeTags: CSS selectors to drop before capture (for example ["nav", "footer", ".ads"]). Applied after includeTags.
	ExcludeTags []string `json:"excludeTags,omitempty"`
	// Formats: Which representations of the page to return. Any combination of: markdown (page content as Markdown), html (the page HTML exactly as the browser received it, including head and script tags). Each requested format is returned under the matching output field. Defaults to both. rawHtml is a deprecated alias of html, returned under a rawHtml field for callers that predate the rename; send html instead.
	Formats []string `json:"formats,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeTags: CSS selectors to keep. When set, only content matching these selectors is captured (for example ["article", "main"] or ["#content"]).
	IncludeTags []string `json:"includeTags,omitempty"`
	// Mobile: When true, render the page with a mobile viewport and user agent instead of desktop. Some sites serve materially different content to mobile.
	Mobile *bool `json:"mobile,omitempty"`
	// OnlyMainContent: When true, return only the main article content, stripping navigation, headers, footers, and other boilerplate. Defaults to false to capture the full page.
	OnlyMainContent *bool `json:"onlyMainContent,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `statusCode`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a record that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. A source that reports a field only in some cases, such as only when the website answered with an error, does not count as returning it.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now. On this endpoint, a source marked `byName` in `lanes` serves only requests that name it in `source`: a request that does not name it is never answered by it, even when every other source fails, except a next page continuing a cursor it issued. Its results can differ from the other sources', so name it after testing it.
	Source []string `json:"source,omitempty"`
	// URL: The full web address of the page to scrape, including its domain, for example https://example.com. The https:// prefix may be left out.
	URL string `json:"url"`
	// WaitFor: Milliseconds to wait for the page to finish rendering before capture. Use this for JavaScript-heavy pages or single-page apps whose content loads after the initial paint. Capped at 15000 to stay within the request timeout. This wait is time you asked us to spend, so your response takes this much longer, and it is excluded from the latency published for this endpoint. If every provider that can wait fails, the page may still be returned, captured without the wait.
	WaitFor *int64 `json:"waitFor,omitempty"`
}

// WebScrapeData is the data payload for Scrape Markdown (web.scrape).
type WebScrapeData struct {
	// ContentType: The Content-Type the website answered with, as it sent it, such as text/html or application/pdf; a charset may follow. Absent when the source that answered does not report it; name `contentType` in requireFields to be served only by a source that does.
	ContentType *string `json:"contentType,omitempty"`
	// Description: The page meta description.
	Description string `json:"description"`
	// HTML: The page HTML exactly as the browser received it, head and script tags included. Present when 'html' is among the requested formats (the default).
	HTML *string `json:"html,omitempty"`
	// Language: Two-letter language code the page declares (its html lang attribute or the equivalent metadata).
	Language *string `json:"language,omitempty"`
	// Markdown: The page content as clean Markdown. Present when 'markdown' is among the requested formats (the default). Populated whenever the provider has data for the entity.
	Markdown *string `json:"markdown,omitempty"`
	// RawHTML: The same bytes as 'html'. Deprecated alias returned only when 'rawHtml' is among the requested formats; use 'html'.
	RawHTML *string `json:"rawHtml,omitempty"`
	// StatusCode: HTTP status code the website answered with, such as 200, 404 or 500. Absent when it could not be determined. Some sources report it only when the website answered with an error; name `statusCode` in requireFields to be served only by a source that always reports it.
	StatusCode *int64 `json:"statusCode,omitempty"`
	// Title: The page title from its metadata.
	Title string `json:"title"`
	// URL: The canonical source URL of the scraped page. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WebScreenshotInput is the request body for Website Screenshot (web.screenshot).
type WebScreenshotInput struct {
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
	// URL: The full URL of the page to capture.
	URL string `json:"url"`
	// ViewportWidth: Browser viewport width in pixels (e.g. 1280).
	ViewportWidth *int64 `json:"viewportWidth,omitempty"`
}

// WebScreenshotData is the data payload for Website Screenshot (web.screenshot).
type WebScreenshotData struct {
	// Items: Screenshot records: the requested page URL and a link to the captured image. Populated whenever the provider has data for the entity.
	Items []WebScreenshotItem `json:"items"`
}

// WebScreenshotItem is a generated object type.
type WebScreenshotItem struct {
	// Image: Link to the captured screenshot image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// URL: The captured page's final URL after redirects when the source reports it, otherwise the URL you requested. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WebNamespace exposes typed methods for the web platform.
type WebNamespace struct {
	client *Client
}

// Crawl calls Website Crawl (slug "web.crawl").
//
// Crawl a website and get up to 10 of its pages as separate items, each with its URL, title, description, language, HTTP status, clean Markdown text and page metadata such as headings and structured data, ideal for feeding sites into LLMs and search indexes. Pages that failed or were skipped are listed separately and never billed.
func (n *WebNamespace) Crawl(ctx context.Context, input WebCrawlInput, opts ...RequestOption) (*RunResult[WebCrawlData], error) {
	return runTyped[WebCrawlData](ctx, n.client, "web.crawl", input, opts...)
}

// Map calls Web Map (slug "web.map").
//
// Map an entire website into a clean list of its URLs (with titles and descriptions) in a single call.
func (n *WebNamespace) Map(ctx context.Context, input WebMapInput, opts ...RequestOption) (*RunResult[WebMapData], error) {
	return runTyped[WebMapData](ctx, n.client, "web.map", input, opts...)
}

// Scrape calls Scrape Markdown (slug "web.scrape").
//
// Scrape any URL into clean Markdown: a web page's content as LLM-ready Markdown or HTML, with title and metadata.
func (n *WebNamespace) Scrape(ctx context.Context, input WebScrapeInput, opts ...RequestOption) (*RunResult[WebScrapeData], error) {
	return runTyped[WebScrapeData](ctx, n.client, "web.scrape", input, opts...)
}

// Screenshot calls Website Screenshot (slug "web.screenshot").
//
// Capture a real-browser screenshot of any web page URL.
func (n *WebNamespace) Screenshot(ctx context.Context, input WebScreenshotInput, opts ...RequestOption) (*RunResult[WebScreenshotData], error) {
	return runTyped[WebScreenshotData](ctx, n.client, "web.screenshot", input, opts...)
}
