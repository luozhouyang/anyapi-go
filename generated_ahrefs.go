// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AhrefsBacklinksInput is the request body for Ahrefs Backlinks (ahrefs.backlinks).
type AhrefsBacklinksInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Mode: Match scope: "exact" for the given URL only, or "subdomains" to include the domain and its subdomains.
	Mode *string `json:"mode,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The domain or page URL to find backlinks for (e.g. "ahrefs.com").
	URL string `json:"url"`
}

// AhrefsBacklinksData is the data payload for Ahrefs Backlinks (ahrefs.backlinks).
type AhrefsBacklinksData struct {
	// Items: Referring pages that link to the domain or URL. Populated whenever the provider has data for the entity.
	Items []AhrefsBacklinksItem `json:"items"`
}

// AhrefsBacklinksItem is a generated object type.
type AhrefsBacklinksItem struct {
	// Anchor: Anchor text of the link.
	Anchor *string `json:"anchor,omitempty"`
	// ContextAfter: Text immediately after the anchor on the referring page.
	ContextAfter *string `json:"contextAfter,omitempty"`
	// ContextBefore: Text immediately before the anchor on the referring page.
	ContextBefore *string `json:"contextBefore,omitempty"`
	// DomainRating: Ahrefs Domain Rating (0-100) of the linking domain.
	DomainRating *float64 `json:"domainRating,omitempty"`
	// Title: Title of the referring page.
	Title *string `json:"title,omitempty"`
	// URLFrom: URL of the referring page that contains the link. Populated whenever the provider has data for the entity.
	URLFrom string `json:"urlFrom"`
	// URLTo: Target URL the link points to.
	URLTo *string `json:"urlTo,omitempty"`
}

// AhrefsKeywordIdeasInput is the request body for Ahrefs Keyword Ideas (ahrefs.keyword_ideas).
type AhrefsKeywordIdeasInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter country code that scopes the suggestions (e.g. us, gb, de).
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: The seed keyword to expand into related suggestions (e.g. "coffee").
	Keyword string `json:"keyword"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `searchEngine`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a suggestion that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AhrefsKeywordIdeasData is the data payload for Ahrefs Keyword Ideas (ahrefs.keyword_ideas).
type AhrefsKeywordIdeasData struct {
	// Items: Keyword-idea records: the seed keyword and its related keyword suggestions, each with an Ahrefs difficulty and search-volume bucket. Populated whenever the provider has data for the entity.
	Items []AhrefsKeywordIdeasItem `json:"items"`
}

// AhrefsKeywordIdeasItem is a generated object type.
type AhrefsKeywordIdeasItem struct {
	// Country: Two-letter country code the suggestions are scoped to.
	Country *string `json:"country,omitempty"`
	// Ideas: Related keyword suggestions for the seed term. Populated whenever the provider has data for the entity.
	Ideas []AhrefsKeywordIdeasItemIdea `json:"ideas,omitempty"`
	// Questions: Question-shaped keyword suggestions for the seed term.
	Questions []AhrefsKeywordIdeasItemQuestion `json:"questions,omitempty"`
	// SearchEngine: Search engine the suggestions are drawn from (e.g. Google).
	SearchEngine *string `json:"searchEngine,omitempty"`
	// SourceKeyword: The seed keyword the suggestions were expanded from. Populated whenever the provider has data for the entity.
	SourceKeyword string `json:"sourceKeyword"`
}

// AhrefsKeywordIdeasItemIdea is a generated object type.
type AhrefsKeywordIdeasItemIdea struct {
	// Difficulty: Relative Ahrefs difficulty bucket (a letter such as E, M, or H), not an exact number.
	Difficulty *string `json:"difficulty,omitempty"`
	// Keyword: The suggested related keyword. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// UpdatedAt: Timestamp the suggestion metrics were last updated.
	UpdatedAt *string `json:"updatedAt,omitempty"`
	// Volume: Relative search-volume bucket (a letter grade), not an exact number.
	Volume *string `json:"volume,omitempty"`
}

// AhrefsKeywordIdeasItemQuestion is a generated object type.
type AhrefsKeywordIdeasItemQuestion struct {
	// Difficulty: Relative Ahrefs difficulty bucket (a letter such as E, M, or H), not an exact number.
	Difficulty *string `json:"difficulty,omitempty"`
	// Keyword: The suggested question keyword.
	Keyword *string `json:"keyword,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// Volume: Relative search-volume bucket (a letter grade), not an exact number.
	Volume *string `json:"volume,omitempty"`
}

// AhrefsKeywordsInput is the request body for Ahrefs Keyword Difficulty (ahrefs.keywords).
type AhrefsKeywordsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter country code that scopes volume and difficulty (e.g. us, gb, de).
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: The search term to analyze (e.g. "seo tools").
	Keyword string `json:"keyword"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AhrefsKeywordsData is the data payload for Ahrefs Keyword Difficulty (ahrefs.keywords).
type AhrefsKeywordsData struct {
	// Items: Keyword-difficulty records: the difficulty score and the referring-domain gap needed to rank in the top 10. Populated whenever the provider has data for the entity.
	Items []AhrefsKeywordsItem `json:"items"`
}

// AhrefsKeywordsItem is a generated object type.
type AhrefsKeywordsItem struct {
	// Country: Two-letter country code the metrics are scoped to.
	Country *string `json:"country,omitempty"`
	// CpcUSD: Ahrefs' estimated paid-search cost per click in USD.
	CpcUSD *float64 `json:"cpcUsd,omitempty"`
	// Difficulty: Ahrefs Keyword Difficulty, 0-100.
	Difficulty *int64 `json:"difficulty,omitempty"`
	// Keyword: Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// ReferringDomainsToRank: Estimated number of referring domains a page needs to rank in the top 10 for this keyword.
	ReferringDomainsToRank *int64 `json:"referringDomainsToRank,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword in the requested country.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// AhrefsOverviewInput is the request body for Ahrefs Domain Overview (ahrefs.overview).
type AhrefsOverviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Mode: Analysis scope: subdomains covers the whole domain, exact matches only the given URL.
	Mode *string `json:"mode,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The domain or page URL to analyze (e.g. ahrefs.com).
	URL string `json:"url"`
}

// AhrefsOverviewData is the data payload for Ahrefs Domain Overview (ahrefs.overview).
type AhrefsOverviewData struct {
	// Items: Domain authority records: the requested domain plus its Domain Rating, total backlinks, and referring-domain counts. Populated whenever the provider has data for the entity.
	Items []AhrefsOverviewItem `json:"items"`
}

// AhrefsOverviewItem is a generated object type.
type AhrefsOverviewItem struct {
	// Backlinks: Total number of backlinks pointing to the domain.
	Backlinks *int64 `json:"backlinks,omitempty"`
	// DofollowBacklinksPct: Percentage (0-100) of backlinks that are dofollow.
	DofollowBacklinksPct *int64 `json:"dofollowBacklinksPct,omitempty"`
	// DofollowReferringDomainsPct: Percentage (0-100) of referring domains that provide a dofollow link.
	DofollowReferringDomainsPct *int64 `json:"dofollowReferringDomainsPct,omitempty"`
	// Domain: The domain or URL the metrics are scoped to. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// DomainRating: Ahrefs Domain Rating, 0-100, measuring backlink-profile strength.
	DomainRating *float64 `json:"domainRating,omitempty"`
	// Mode: Analysis scope used: subdomains (whole domain) or exact (the given URL only).
	Mode *string `json:"mode,omitempty"`
	// ReferringDomains: Number of unique referring domains linking to the domain.
	ReferringDomains *int64 `json:"referringDomains,omitempty"`
}

// AhrefsTrafficInput is the request body for Ahrefs Traffic Overview (ahrefs.traffic).
type AhrefsTrafficInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Mode: Analysis scope. Only subdomains, the whole website with its subdomains, is served now; a request for domain, prefix or exact is refused. A page URL is analyzed as its whole website.
	Mode *string `json:"mode,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The website to analyze (e.g. ahrefs.com). A page URL is analyzed as its whole website.
	URL string `json:"url"`
}

// AhrefsTrafficData is the data payload for Ahrefs Traffic Overview (ahrefs.traffic).
type AhrefsTrafficData struct {
	// Items: Traffic overview records: the requested domain plus its monthly organic traffic, top ranking keywords, top countries, and traffic history.
	Items []AhrefsTrafficItem `json:"items"`
}

// AhrefsTrafficItem is a generated object type.
type AhrefsTrafficItem struct {
	// Domain: The domain or URL the metrics are scoped to.
	Domain string `json:"domain"`
	// Mode: Analysis scope used: subdomains, domain, prefix, or exact.
	Mode *string `json:"mode,omitempty"`
	// MonthlyTraffic: Estimated monthly organic search visits for the latest month.
	MonthlyTraffic *int64 `json:"monthlyTraffic,omitempty"`
	// MonthlyTrafficValueUSD: Estimated monthly USD value of the organic traffic, what the same clicks would cost in paid search.
	MonthlyTrafficValueUSD *float64 `json:"monthlyTrafficValueUsd,omitempty"`
	// TopCountries: Countries sending the most organic traffic, up to five.
	TopCountries []AhrefsTrafficItemTopCountrie `json:"topCountries,omitempty"`
	// TopKeywords: The top organic keywords the domain already ranks for, up to five. Not ordered by traffic. For the full ranked-keyword list, use seo.ranked_keywords.
	TopKeywords []AhrefsTrafficItemTopKeyword `json:"topKeywords,omitempty"`
	// TopPages: The pages receiving the most organic traffic. Currently always null: Ahrefs no longer publishes top pages.
	TopPages []AhrefsTrafficItemTopPage `json:"topPages,omitempty"`
	// TrafficHistory: Monthly organic traffic estimates, oldest first, for as many months as Ahrefs publishes for the site.
	TrafficHistory []AhrefsTrafficItemTrafficHistory `json:"trafficHistory,omitempty"`
}

// AhrefsTrafficItemTopCountrie is a generated object type.
type AhrefsTrafficItemTopCountrie struct {
	// Country: Two-letter country code.
	Country string `json:"country"`
	// SharePct: Share (0-100) of the domain's organic traffic from this country.
	SharePct *float64 `json:"sharePct,omitempty"`
}

// AhrefsTrafficItemTopKeyword is a generated object type.
type AhrefsTrafficItemTopKeyword struct {
	// Keyword: The organic keyword.
	Keyword string `json:"keyword"`
	// Position: Current Google organic position for this keyword.
	Position *int64 `json:"position,omitempty"`
	// Traffic: Estimated monthly traffic this keyword drives to the domain.
	Traffic *int64 `json:"traffic,omitempty"`
}

// AhrefsTrafficItemTopPage is a generated object type.
type AhrefsTrafficItemTopPage struct {
	// SharePct: Share (0-100) of the domain's organic traffic this page receives.
	SharePct *float64 `json:"sharePct,omitempty"`
	// Traffic: Estimated monthly organic visits to the page.
	Traffic *int64 `json:"traffic,omitempty"`
	// URL: The page URL.
	URL string `json:"url"`
}

// AhrefsTrafficItemTrafficHistory is a generated object type.
type AhrefsTrafficItemTrafficHistory struct {
	// MonthUtc: UTC epoch timestamp in seconds (Unix time) of the first day of the month. Multiply by 1000 for a JS Date in milliseconds.
	MonthUtc float64 `json:"monthUtc"`
	// OrganicTraffic: Estimated organic search visits in that month.
	OrganicTraffic *int64 `json:"organicTraffic,omitempty"`
}

// AhrefsNamespace exposes typed methods for the ahrefs platform.
type AhrefsNamespace struct {
	client *Client
}

// Backlinks calls Ahrefs Backlinks (slug "ahrefs.backlinks").
//
// Get the referring pages linking to a domain or URL, each with the source page, anchor text, linking domain rating, and page title.
func (n *AhrefsNamespace) Backlinks(ctx context.Context, input AhrefsBacklinksInput, opts ...RequestOption) (*RunResult[AhrefsBacklinksData], error) {
	return runTyped[AhrefsBacklinksData](ctx, n.client, "ahrefs.backlinks", input, opts...)
}

// KeywordIdeas calls Ahrefs Keyword Ideas (slug "ahrefs.keyword_ideas").
//
// Get related keyword suggestions for any seed term, each with an Ahrefs difficulty and search-volume bucket.
func (n *AhrefsNamespace) KeywordIdeas(ctx context.Context, input AhrefsKeywordIdeasInput, opts ...RequestOption) (*RunResult[AhrefsKeywordIdeasData], error) {
	return runTyped[AhrefsKeywordIdeasData](ctx, n.client, "ahrefs.keyword_ideas", input, opts...)
}

// Keywords calls Ahrefs Keyword Difficulty (slug "ahrefs.keywords").
//
// Get the Ahrefs keyword-difficulty metrics for any search term: the difficulty score (0-100) and the number of referring domains a page needs to rank in the top 10 - as normalized JSON.
func (n *AhrefsNamespace) Keywords(ctx context.Context, input AhrefsKeywordsInput, opts ...RequestOption) (*RunResult[AhrefsKeywordsData], error) {
	return runTyped[AhrefsKeywordsData](ctx, n.client, "ahrefs.keywords", input, opts...)
}

// Overview calls Ahrefs Domain Overview (slug "ahrefs.overview").
//
// Get an SEO authority overview for any domain or URL: Domain Rating, total backlinks, and referring domains - as normalized JSON. For the keywords a domain ranks for, use seo.ranked_keywords.
func (n *AhrefsNamespace) Overview(ctx context.Context, input AhrefsOverviewInput, opts ...RequestOption) (*RunResult[AhrefsOverviewData], error) {
	return runTyped[AhrefsOverviewData](ctx, n.client, "ahrefs.overview", input, opts...)
}

// Traffic calls Ahrefs Traffic Overview (slug "ahrefs.traffic").
//
// Get the Ahrefs organic traffic overview for a website Ahrefs publishes traffic for (its Top Websites list, mostly larger sites): monthly organic traffic estimate and value, the top 5 keywords it ranks for with position and traffic, traffic by country, and a monthly traffic history - as normalized JSON. Other websites return not found. Top pages are not available. For a domain's full ranked-keyword list with search volume and difficulty, use seo.ranked_keywords.
func (n *AhrefsNamespace) Traffic(ctx context.Context, input AhrefsTrafficInput, opts ...RequestOption) (*RunResult[AhrefsTrafficData], error) {
	return runTyped[AhrefsTrafficData](ctx, n.client, "ahrefs.traffic", input, opts...)
}
