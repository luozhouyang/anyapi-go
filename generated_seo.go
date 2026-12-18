// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SeoBacklinkAnchorsInput is the request body for SEO Backlink Anchors (seo.backlink_anchors).
type SeoBacklinkAnchorsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubdomains: Count links pointing at the target's subdomains as well as the target itself.
	IncludeSubdomains *bool `json:"includeSubdomains,omitempty"`
	// Limit: Maximum number of anchor texts to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Status: Count backlinks that are live now, ones that have been lost, or both.
	Status *string `json:"status,omitempty"`
	// Target: Domain, subdomain, or full page URL to analyze. Send a domain without a protocol or leading www.
	Target string `json:"target"`
}

// SeoBacklinkAnchorsData is the data payload for SEO Backlink Anchors (seo.backlink_anchors).
type SeoBacklinkAnchorsData struct {
	// Anchors: Anchor texts of backlinks to the target. Populated whenever the provider has data for the entity.
	Anchors []SeoBacklinkAnchorsAnchor `json:"anchors"`
	// TotalCount: Total anchor texts, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoBacklinkAnchorsAnchor is a generated object type.
type SeoBacklinkAnchorsAnchor struct {
	// Anchor: Anchor text. Absent for links without text, such as image links. Populated whenever the provider has data for the entity.
	Anchor *string `json:"anchor,omitempty"`
	// Backlinks: Backlinks counted. Populated whenever the provider has data for the entity.
	Backlinks *int64 `json:"backlinks,omitempty"`
	// BrokenBacklinks: Backlinks pointing at pages that no longer resolve.
	BrokenBacklinks *int64 `json:"brokenBacklinks,omitempty"`
	// BrokenPages: Linked pages with an error status.
	BrokenPages *int64 `json:"brokenPages,omitempty"`
	// FirstSeenUtc: When the first of these backlinks was seen. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstSeenUtc *float64 `json:"firstSeenUtc,omitempty"`
	// LinksByAttribute: Count of these backlinks, by rel attribute (nofollow, sponsored, ugc, noopener, and so on).
	LinksByAttribute map[string]any `json:"linksByAttribute,omitempty"`
	// LinksByCountry: Count of these backlinks, by country code of the linking domain. An empty key means the country is unknown.
	LinksByCountry map[string]any `json:"linksByCountry,omitempty"`
	// LinksByPlatformType: Count of these backlinks, by type of linking site (blogs, news, ecommerce, and so on).
	LinksByPlatformType map[string]any `json:"linksByPlatformType,omitempty"`
	// LinksBySemanticLocation: Count of these backlinks, by the page section holding the link (article, footer, nav, and so on). An empty key means no section was detected.
	LinksBySemanticLocation map[string]any `json:"linksBySemanticLocation,omitempty"`
	// LinksByTld: Count of these backlinks, by top-level domain of the linking page.
	LinksByTld map[string]any `json:"linksByTld,omitempty"`
	// LinksByType: Count of these backlinks, by link type (anchor, image, redirect, canonical, alternate).
	LinksByType map[string]any `json:"linksByType,omitempty"`
	// LostUtc: When the last of these backlinks was lost, if they were. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LostUtc *float64 `json:"lostUtc,omitempty"`
	// Rank: Authority rank on a 0-1000 scale. Populated whenever the provider has data for the entity.
	Rank *int64 `json:"rank,omitempty"`
	// ReferringDomains: Distinct linking domains.
	ReferringDomains *int64 `json:"referringDomains,omitempty"`
	// ReferringDomainsNofollow: Linking domains whose every link is nofollow.
	ReferringDomainsNofollow *int64 `json:"referringDomainsNofollow,omitempty"`
	// ReferringIPs: Distinct IP addresses of linking pages.
	ReferringIPs *int64 `json:"referringIps,omitempty"`
	// ReferringMainDomains: Distinct linking registrable domains.
	ReferringMainDomains *int64 `json:"referringMainDomains,omitempty"`
	// ReferringMainDomainsNofollow: Linking registrable domains whose every link is nofollow.
	ReferringMainDomainsNofollow *int64 `json:"referringMainDomainsNofollow,omitempty"`
	// ReferringPages: Distinct linking pages.
	ReferringPages *int64 `json:"referringPages,omitempty"`
	// ReferringPagesNofollow: Linking pages whose links are all nofollow.
	ReferringPagesNofollow *int64 `json:"referringPagesNofollow,omitempty"`
	// ReferringSubnets: Distinct subnets of linking pages.
	ReferringSubnets *int64 `json:"referringSubnets,omitempty"`
	// SpamScore: Average spam score of those backlinks on a 0-100 scale.
	SpamScore *int64 `json:"spamScore,omitempty"`
}

// SeoBacklinkCompetitorsInput is the request body for SEO Backlink Competitors (seo.backlink_competitors).
type SeoBacklinkCompetitorsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ExcludeLargeDomains: Leave out very large sites (such as google.com or wikipedia.org) that share backlinks with almost everyone.
	ExcludeLargeDomains *bool `json:"excludeLargeDomains,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of competing domains to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// MainDomainOnly: Group results by registrable domain rather than listing subdomains separately.
	MainDomainOnly *bool `json:"mainDomainOnly,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target: Domain, subdomain, or full page URL to analyze. Send a domain without a protocol or leading www.
	Target string `json:"target"`
}

// SeoBacklinkCompetitorsData is the data payload for SEO Backlink Competitors (seo.backlink_competitors).
type SeoBacklinkCompetitorsData struct {
	// Competitors: Domains sharing backlinks with the target, most shared first. Populated whenever the provider has data for the entity.
	Competitors []SeoBacklinkCompetitorsCompetitor `json:"competitors"`
	// TotalCount: Total competing domains, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoBacklinkCompetitorsCompetitor is a generated object type.
type SeoBacklinkCompetitorsCompetitor struct {
	// Domain: Competing domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Rank: Authority rank of the competing domain on a 0-1000 scale. Populated whenever the provider has data for the entity.
	Rank *int64 `json:"rank,omitempty"`
	// SharedBacklinks: Backlinks the competing domain shares with the target. Populated whenever the provider has data for the entity.
	SharedBacklinks *int64 `json:"sharedBacklinks,omitempty"`
}

// SeoBacklinksInput is the request body for SEO Backlinks (seo.backlinks).
type SeoBacklinksInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubdomains: Count links pointing at the target's subdomains as well as the target itself.
	IncludeSubdomains *bool `json:"includeSubdomains,omitempty"`
	// Limit: Maximum number of backlinks to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Mode: as_is returns every backlink; one_per_domain keeps one backlink per linking domain; one_per_anchor keeps one per anchor text.
	Mode *string `json:"mode,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Status: Return backlinks that are live now, ones that have been lost, or both.
	Status *string `json:"status,omitempty"`
	// Target: Domain, subdomain, or full page URL to analyze. Send a domain without a protocol or leading www.
	Target string `json:"target"`
}

// SeoBacklinksData is the data payload for SEO Backlinks (seo.backlinks).
type SeoBacklinksData struct {
	// Backlinks: Backlinks pointing at the target. Populated whenever the provider has data for the entity.
	Backlinks []SeoBacklinksBacklink `json:"backlinks"`
	// TotalCount: Total backlinks matching the request, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoBacklinksBacklink is a generated object type.
type SeoBacklinksBacklink struct {
	// Anchor: Anchor text of the link.
	Anchor *string `json:"anchor,omitempty"`
	// Attributes: rel attributes on the link, such as nofollow, sponsored, ugc, or noopener.
	Attributes []string `json:"attributes,omitempty"`
	// Dofollow: True when the link passes ranking value (no nofollow attribute). Populated whenever the provider has data for the entity.
	Dofollow *bool `json:"dofollow,omitempty"`
	// DomainFrom: Domain of the linking page. Populated whenever the provider has data for the entity.
	DomainFrom *string `json:"domainFrom,omitempty"`
	// DomainFromCountry: Country code of the linking domain.
	DomainFromCountry *string `json:"domainFromCountry,omitempty"`
	// DomainFromIP: IP address of the linking domain.
	DomainFromIP *string `json:"domainFromIp,omitempty"`
	// DomainFromIsIP: True when the linking host is a bare IP address.
	DomainFromIsIP *bool `json:"domainFromIsIp,omitempty"`
	// DomainFromPlatformTypes: Site types of the linking domain, such as blogs, news, or ecommerce.
	DomainFromPlatformTypes []string `json:"domainFromPlatformTypes,omitempty"`
	// DomainFromRank: Authority rank of the linking domain on a 0-1000 scale.
	DomainFromRank *int64 `json:"domainFromRank,omitempty"`
	// DomainTo: Domain of the target URL.
	DomainTo *string `json:"domainTo,omitempty"`
	// FirstSeenUtc: When the backlink was first seen. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstSeenUtc *float64 `json:"firstSeenUtc,omitempty"`
	// GroupCount: Backlinks grouped into this one by the requested mode.
	GroupCount *int64 `json:"groupCount,omitempty"`
	// ImageAlt: Alt text of the linked image, for image links.
	ImageAlt *string `json:"imageAlt,omitempty"`
	// ImageURL: URL of the linked image, for image links.
	ImageURL *string `json:"imageUrl,omitempty"`
	// IsBroken: True when the target URL no longer resolves.
	IsBroken *bool `json:"isBroken,omitempty"`
	// IsIndirect: True when the link reaches the target through a redirect or canonical.
	IsIndirect *bool `json:"isIndirect,omitempty"`
	// IsLost: True when the backlink has been removed.
	IsLost *bool `json:"isLost,omitempty"`
	// IsNew: True when the backlink appeared since the previous crawl.
	IsNew *bool `json:"isNew,omitempty"`
	// IsOriginal: True when the link was present on the first crawl of the linking page.
	IsOriginal *bool `json:"isOriginal,omitempty"`
	// LastSeenUtc: When the backlink was last seen. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *float64 `json:"lastSeenUtc,omitempty"`
	// LinkType: How the link is placed: anchor, image, redirect, canonical, alternate, and so on.
	LinkType *string `json:"linkType,omitempty"`
	// LinksCount: Identical links from the linking page to the target.
	LinksCount *int64 `json:"linksCount,omitempty"`
	// PageFromEncoding: Character encoding of the linking page.
	PageFromEncoding *string `json:"pageFromEncoding,omitempty"`
	// PageFromExternalLinks: Outbound links on the linking page.
	PageFromExternalLinks *int64 `json:"pageFromExternalLinks,omitempty"`
	// PageFromInternalLinks: Internal links on the linking page.
	PageFromInternalLinks *int64 `json:"pageFromInternalLinks,omitempty"`
	// PageFromKeywordsTop10: Keywords the linking page ranks in the top 10 for.
	PageFromKeywordsTop10 *int64 `json:"pageFromKeywordsTop10,omitempty"`
	// PageFromKeywordsTop100: Keywords the linking page ranks in the top 100 for.
	PageFromKeywordsTop100 *int64 `json:"pageFromKeywordsTop100,omitempty"`
	// PageFromKeywordsTop3: Keywords the linking page ranks in the top 3 for.
	PageFromKeywordsTop3 *int64 `json:"pageFromKeywordsTop3,omitempty"`
	// PageFromLanguage: Language code of the linking page.
	PageFromLanguage *string `json:"pageFromLanguage,omitempty"`
	// PageFromRank: Authority rank of the linking page on a 0-1000 scale.
	PageFromRank *int64 `json:"pageFromRank,omitempty"`
	// PageFromSize: Size of the linking page in bytes.
	PageFromSize *int64 `json:"pageFromSize,omitempty"`
	// PageFromStatusCode: HTTP status the linking page returned.
	PageFromStatusCode *int64 `json:"pageFromStatusCode,omitempty"`
	// PageFromTitle: Title of the linking page.
	PageFromTitle *string `json:"pageFromTitle,omitempty"`
	// PreviousSeenUtc: When the backlink was seen on the crawl before the last one. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PreviousSeenUtc *float64 `json:"previousSeenUtc,omitempty"`
	// Rank: Authority rank of the backlink on a 0-1000 scale.
	Rank *int64 `json:"rank,omitempty"`
	// SemanticLocation: Page section holding the link, such as article, footer, or nav.
	SemanticLocation *string `json:"semanticLocation,omitempty"`
	// SpamScore: Spam score of the backlink on a 0-100 scale.
	SpamScore *int64 `json:"spamScore,omitempty"`
	// TextAfter: Text right after the link on the linking page.
	TextAfter *string `json:"textAfter,omitempty"`
	// TextBefore: Text right before the link on the linking page.
	TextBefore *string `json:"textBefore,omitempty"`
	// TldFrom: Top-level domain of the linking page.
	TldFrom *string `json:"tldFrom,omitempty"`
	// URLFrom: URL of the page carrying the link. Populated whenever the provider has data for the entity.
	URLFrom string `json:"urlFrom"`
	// URLTo: Target URL the link points at. Populated whenever the provider has data for the entity.
	URLTo *string `json:"urlTo,omitempty"`
	// URLToRedirectTarget: Where the target URL redirects, if it does.
	URLToRedirectTarget *string `json:"urlToRedirectTarget,omitempty"`
	// URLToSpamScore: Spam score of the target URL on a 0-100 scale.
	URLToSpamScore *int64 `json:"urlToSpamScore,omitempty"`
	// URLToStatusCode: HTTP status the target URL returned.
	URLToStatusCode *int64 `json:"urlToStatusCode,omitempty"`
}

// SeoBacklinksSummaryInput is the request body for SEO Backlinks Summary (seo.backlinks_summary).
type SeoBacklinksSummaryInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubdomains: Count links pointing at the target's subdomains as well as the target itself.
	IncludeSubdomains *bool `json:"includeSubdomains,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target: Domain, subdomain, or full page URL to analyze. Send a domain without a protocol or leading www.
	Target string `json:"target"`
}

// SeoBacklinksSummaryData is the data payload for SEO Backlinks Summary (seo.backlinks_summary).
type SeoBacklinksSummaryData struct {
	// Backlinks: Total live backlinks pointing at the target. Populated whenever the provider has data for the entity.
	Backlinks *int64 `json:"backlinks,omitempty"`
	// BacklinksSpamScore: Average spam score of the backlinks on a 0-100 scale.
	BacklinksSpamScore *int64 `json:"backlinksSpamScore,omitempty"`
	// BrokenBacklinks: Backlinks pointing at target pages that no longer resolve.
	BrokenBacklinks *int64 `json:"brokenBacklinks,omitempty"`
	// BrokenPages: Target pages with an error status that still receive backlinks.
	BrokenPages *int64 `json:"brokenPages,omitempty"`
	// Cms: Content management system detected on the target.
	Cms *string `json:"cms,omitempty"`
	// Country: Country code of the target's server.
	Country *string `json:"country,omitempty"`
	// CrawledPages: Target pages crawled.
	CrawledPages *int64 `json:"crawledPages,omitempty"`
	// ExternalLinks: Outbound links from the target to other domains.
	ExternalLinks *int64 `json:"externalLinks,omitempty"`
	// FirstSeenUtc: When a backlink to the target was first seen. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstSeenUtc *float64 `json:"firstSeenUtc,omitempty"`
	// InternalLinks: Links between pages of the target.
	InternalLinks *int64 `json:"internalLinks,omitempty"`
	// IPAddress: IP address the target resolves to.
	IPAddress *string `json:"ipAddress,omitempty"`
	// IsIP: True when the target is a bare IP address.
	IsIP *bool `json:"isIp,omitempty"`
	// LinksByAttribute: Count of referring links to the target, by rel attribute (nofollow, sponsored, ugc, noopener, and so on).
	LinksByAttribute map[string]any `json:"linksByAttribute,omitempty"`
	// LinksByCountry: Count of referring links to the target, by country code of the linking domain. An empty key means the country is unknown.
	LinksByCountry map[string]any `json:"linksByCountry,omitempty"`
	// LinksByPlatformType: Count of referring links to the target, by type of linking site (blogs, news, ecommerce, and so on).
	LinksByPlatformType map[string]any `json:"linksByPlatformType,omitempty"`
	// LinksBySemanticLocation: Count of referring links to the target, by the page section holding the link (article, footer, nav, and so on). An empty key means no section was detected.
	LinksBySemanticLocation map[string]any `json:"linksBySemanticLocation,omitempty"`
	// LinksByTld: Count of referring links to the target, by top-level domain of the linking page.
	LinksByTld map[string]any `json:"linksByTld,omitempty"`
	// LinksByType: Count of referring links to the target, by link type (anchor, image, redirect, canonical, alternate).
	LinksByType map[string]any `json:"linksByType,omitempty"`
	// LostUtc: When the target lost its last backlink, if it has. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LostUtc *float64 `json:"lostUtc,omitempty"`
	// PlatformTypes: Site types detected for the target, such as blogs, news, or ecommerce.
	PlatformTypes []string `json:"platformTypes,omitempty"`
	// Rank: Authority rank of the target on a 0-1000 scale, derived from its backlink profile. Populated whenever the provider has data for the entity.
	Rank *int64 `json:"rank,omitempty"`
	// ReferringDomains: Distinct domains linking to the target. Populated whenever the provider has data for the entity.
	ReferringDomains *int64 `json:"referringDomains,omitempty"`
	// ReferringDomainsNofollow: Referring domains whose every link is nofollow.
	ReferringDomainsNofollow *int64 `json:"referringDomainsNofollow,omitempty"`
	// ReferringIPs: Distinct IP addresses hosting referring pages.
	ReferringIPs *int64 `json:"referringIps,omitempty"`
	// ReferringMainDomains: Distinct registrable domains linking to the target.
	ReferringMainDomains *int64 `json:"referringMainDomains,omitempty"`
	// ReferringMainDomainsNofollow: Referring registrable domains whose every link is nofollow.
	ReferringMainDomainsNofollow *int64 `json:"referringMainDomainsNofollow,omitempty"`
	// ReferringPages: Distinct pages linking to the target.
	ReferringPages *int64 `json:"referringPages,omitempty"`
	// ReferringPagesNofollow: Referring pages whose links are all nofollow.
	ReferringPagesNofollow *int64 `json:"referringPagesNofollow,omitempty"`
	// ReferringSubnets: Distinct subnets hosting referring pages.
	ReferringSubnets *int64 `json:"referringSubnets,omitempty"`
	// Server: Web server or CDN serving the target.
	Server *string `json:"server,omitempty"`
	// Target: Domain or URL the totals describe. Populated whenever the provider has data for the entity.
	Target string `json:"target"`
	// TargetSpamScore: Spam score of the target itself on a 0-100 scale.
	TargetSpamScore *int64 `json:"targetSpamScore,omitempty"`
}

// SeoCompetitorsDomainInput is the request body for SEO Competitor Domains (seo.competitors_domain).
type SeoCompetitorsDomainInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Language code for SEO competitor metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of competitor domains to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for SEO competitor metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// OrderBy: Sort order for the returned competitors: by shared keyword count (intersections), organic keyword count, organic traffic value (etv), or average position. Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target: Domain to analyze, without a protocol or leading www.
	Target string `json:"target"`
}

// SeoCompetitorsDomainData is the data payload for SEO Competitor Domains (seo.competitors_domain).
type SeoCompetitorsDomainData struct {
	// Competitors: SEO competitor domain records. Populated whenever the provider has data for the entity.
	Competitors []SeoCompetitorsDomainCompetitor `json:"competitors"`
}

// SeoCompetitorsDomainCompetitor is a generated object type.
type SeoCompetitorsDomainCompetitor struct {
	// AvgPosition: Average ranking position across shared keywords. Populated whenever the provider has data for the entity.
	AvgPosition *float64 `json:"avgPosition,omitempty"`
	// Domain: Competing domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Intersections: Number of keywords shared with the target domain. Populated whenever the provider has data for the entity.
	Intersections int64 `json:"intersections"`
	// OrganicEtv: Estimated monthly organic search traffic for the competitor domain.
	OrganicEtv *float64 `json:"organicEtv,omitempty"`
	// OrganicKeywords: Number of organic search results where the competitor domain appears.
	OrganicKeywords *int64 `json:"organicKeywords,omitempty"`
	// SumPosition: Sum of ranking positions across shared keywords. Populated whenever the provider has data for the entity.
	SumPosition *int64 `json:"sumPosition,omitempty"`
}

// SeoDomainIntersectionInput is the request body for SEO Domain Intersection (seo.domain_intersection).
type SeoDomainIntersectionInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Intersections: When true (the default), return keywords both domains rank for (overlap). When false, return keywords the first domain ranks for that the second domain does NOT (the content-gap query); in that mode secondRank and secondUrl are absent.
	Intersections *bool `json:"intersections,omitempty"`
	// Language: Language code for SEO overlap metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of keywords to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for SEO overlap metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// OrderBy: Sort order for the returned keywords: by search volume, cost per click, or keyword difficulty, ascending or descending. Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target1: First domain to compare, without a protocol or leading www.
	Target1 string `json:"target1"`
	// Target2: Second domain to compare, without a protocol or leading www.
	Target2 string `json:"target2"`
}

// SeoDomainIntersectionData is the data payload for SEO Domain Intersection (seo.domain_intersection).
type SeoDomainIntersectionData struct {
	// Keywords: SEO keyword records both domains rank for. Populated whenever the provider has data for the entity.
	Keywords []SeoDomainIntersectionKeyword `json:"keywords"`
}

// SeoDomainIntersectionKeyword is a generated object type.
type SeoDomainIntersectionKeyword struct {
	// BidHigh: Upper bound of the estimated paid-search top-of-page bid in USD.
	BidHigh *float64 `json:"bidHigh,omitempty"`
	// BidLow: Lower bound of the estimated paid-search top-of-page bid in USD.
	BidLow *float64 `json:"bidLow,omitempty"`
	// Competition: Paid-search competition level for the keyword (LOW, MEDIUM, HIGH).
	Competition *string `json:"competition,omitempty"`
	// Cpc: Average paid-search cost per click in USD.
	Cpc *float64 `json:"cpc,omitempty"`
	// FirstRank: Absolute organic ranking position for the first domain. Populated whenever the provider has data for the entity.
	FirstRank int64 `json:"firstRank"`
	// FirstTitle: Search-result title of the first domain's ranking page.
	FirstTitle *string `json:"firstTitle,omitempty"`
	// FirstURL: Ranking URL for the first domain.
	FirstURL *string `json:"firstUrl,omitempty"`
	// Keyword: Keyword phrase both domains rank for. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// SearchIntent: Primary SEO search intent for the keyword.
	SearchIntent *string `json:"searchIntent,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// SecondRank: Absolute organic ranking position for the second domain. Absent when intersections is false (the second domain does not rank for this keyword).
	SecondRank *int64 `json:"secondRank,omitempty"`
	// SecondTitle: Search-result title of the second domain's ranking page. Absent when the second domain does not rank for this keyword.
	SecondTitle *string `json:"secondTitle,omitempty"`
	// SecondURL: Ranking URL for the second domain. Absent when intersections is false.
	SecondURL *string `json:"secondUrl,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// SeoDomainPagesInput is the request body for SEO Domain Pages (seo.domain_pages).
type SeoDomainPagesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubdomains: Count links pointing at the target's subdomains as well as the target itself.
	IncludeSubdomains *bool `json:"includeSubdomains,omitempty"`
	// Limit: Maximum number of pages to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Status: Count backlinks that are live now, ones that have been lost, or both.
	Status *string `json:"status,omitempty"`
	// Target: Domain or subdomain to list pages for, without a protocol or leading www.
	Target string `json:"target"`
}

// SeoDomainPagesData is the data payload for SEO Domain Pages (seo.domain_pages).
type SeoDomainPagesData struct {
	// Pages: Pages of the domain with their backlink and on-page data. Populated whenever the provider has data for the entity.
	Pages []SeoDomainPagesPage `json:"pages"`
	// TotalCount: Total pages, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoDomainPagesPage is a generated object type.
type SeoDomainPagesPage struct {
	// Backlinks: Backlinks counted. Populated whenever the provider has data for the entity.
	Backlinks *int64 `json:"backlinks,omitempty"`
	// BrokenBacklinks: Backlinks pointing at pages that no longer resolve.
	BrokenBacklinks *int64 `json:"brokenBacklinks,omitempty"`
	// BrokenPages: Linked pages with an error status.
	BrokenPages *int64 `json:"brokenPages,omitempty"`
	// Canonical: Canonical URL declared by the page.
	Canonical *string `json:"canonical,omitempty"`
	// Charset: Character set of the page.
	Charset *string `json:"charset,omitempty"`
	// ContentEncoding: Content encoding of the response.
	ContentEncoding *string `json:"contentEncoding,omitempty"`
	// Domain: Host of the page. Populated whenever the provider has data for the entity.
	Domain *string `json:"domain,omitempty"`
	// EncodedSize: Encoded page size in bytes.
	EncodedSize *int64 `json:"encodedSize,omitempty"`
	// ExternalLinks: Outbound links on the page.
	ExternalLinks *int64 `json:"externalLinks,omitempty"`
	// FetchedUtc: When the page was last crawled. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FetchedUtc *float64 `json:"fetchedUtc,omitempty"`
	// FirstSeenUtc: When the first of these backlinks was seen. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstSeenUtc *float64 `json:"firstSeenUtc,omitempty"`
	// FirstVisitedUtc: When the page was first crawled. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstVisitedUtc *float64 `json:"firstVisitedUtc,omitempty"`
	// H1: H1 headings on the page.
	H1 []string `json:"h1,omitempty"`
	// H2: H2 headings on the page.
	H2 []string `json:"h2,omitempty"`
	// H3: H3 headings on the page.
	H3 []string `json:"h3,omitempty"`
	// ImagesCount: Images on the page.
	ImagesCount *int64 `json:"imagesCount,omitempty"`
	// InternalLinks: Internal links on the page.
	InternalLinks *int64 `json:"internalLinks,omitempty"`
	// IP: IP address the page was fetched from.
	IP *string `json:"ip,omitempty"`
	// Language: Language code of the page.
	Language *string `json:"language,omitempty"`
	// LinksByAttribute: Count of these backlinks, by rel attribute (nofollow, sponsored, ugc, noopener, and so on).
	LinksByAttribute map[string]any `json:"linksByAttribute,omitempty"`
	// LinksByCountry: Count of these backlinks, by country code of the linking domain. An empty key means the country is unknown.
	LinksByCountry map[string]any `json:"linksByCountry,omitempty"`
	// LinksByPlatformType: Count of these backlinks, by type of linking site (blogs, news, ecommerce, and so on).
	LinksByPlatformType map[string]any `json:"linksByPlatformType,omitempty"`
	// LinksBySemanticLocation: Count of these backlinks, by the page section holding the link (article, footer, nav, and so on). An empty key means no section was detected.
	LinksBySemanticLocation map[string]any `json:"linksBySemanticLocation,omitempty"`
	// LinksByTld: Count of these backlinks, by top-level domain of the linking page.
	LinksByTld map[string]any `json:"linksByTld,omitempty"`
	// LinksByType: Count of these backlinks, by link type (anchor, image, redirect, canonical, alternate).
	LinksByType map[string]any `json:"linksByType,omitempty"`
	// LostUtc: When the last of these backlinks was lost, if they were. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LostUtc *float64 `json:"lostUtc,omitempty"`
	// MainDomain: Registrable domain of the page.
	MainDomain *string `json:"mainDomain,omitempty"`
	// MediaType: Media type of the page.
	MediaType *string `json:"mediaType,omitempty"`
	// PageSpamScore: Spam score of the page on a 0-100 scale.
	PageSpamScore *int64 `json:"pageSpamScore,omitempty"`
	// PlatformTypes: Site types detected, such as blogs, news, or ecommerce.
	PlatformTypes []string `json:"platformTypes,omitempty"`
	// PreviousVisitedUtc: When the page was crawled before the last time. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PreviousVisitedUtc *float64 `json:"previousVisitedUtc,omitempty"`
	// Rank: Authority rank on a 0-1000 scale. Populated whenever the provider has data for the entity.
	Rank *int64 `json:"rank,omitempty"`
	// ReferringDomains: Distinct linking domains.
	ReferringDomains *int64 `json:"referringDomains,omitempty"`
	// ReferringDomainsNofollow: Linking domains whose every link is nofollow.
	ReferringDomainsNofollow *int64 `json:"referringDomainsNofollow,omitempty"`
	// ReferringIPs: Distinct IP addresses of linking pages.
	ReferringIPs *int64 `json:"referringIps,omitempty"`
	// ReferringMainDomains: Distinct linking registrable domains.
	ReferringMainDomains *int64 `json:"referringMainDomains,omitempty"`
	// ReferringMainDomainsNofollow: Linking registrable domains whose every link is nofollow.
	ReferringMainDomainsNofollow *int64 `json:"referringMainDomainsNofollow,omitempty"`
	// ReferringPages: Distinct linking pages.
	ReferringPages *int64 `json:"referringPages,omitempty"`
	// ReferringPagesNofollow: Linking pages whose links are all nofollow.
	ReferringPagesNofollow *int64 `json:"referringPagesNofollow,omitempty"`
	// ReferringSubnets: Distinct subnets of linking pages.
	ReferringSubnets *int64 `json:"referringSubnets,omitempty"`
	// Server: Web server or CDN serving the page.
	Server *string `json:"server,omitempty"`
	// Size: Page size in bytes.
	Size *int64 `json:"size,omitempty"`
	// SocialTags: Open Graph and Twitter card tags, by tag name.
	SocialTags map[string]any `json:"socialTags,omitempty"`
	// SpamScore: Average spam score of those backlinks on a 0-100 scale.
	SpamScore *int64 `json:"spamScore,omitempty"`
	// StatusCode: HTTP status of the page on the last crawl.
	StatusCode *int64 `json:"statusCode,omitempty"`
	// Technologies: Technologies detected on the page, by category.
	Technologies map[string]any `json:"technologies,omitempty"`
	// Title: Page title.
	Title *string `json:"title,omitempty"`
	// Tld: Top-level domain of the page.
	Tld *string `json:"tld,omitempty"`
	// URL: Page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// WordsCount: Words on the page.
	WordsCount *int64 `json:"wordsCount,omitempty"`
}

// SeoDomainRankOverviewInput is the request body for SEO Domain Rank Overview (seo.domain_rank_overview).
type SeoDomainRankOverviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Language code for SEO domain metrics.
	Language *string `json:"language,omitempty"`
	// Location: Location code for SEO domain metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target: Domain to analyze, without a protocol or leading www.
	Target string `json:"target"`
}

// SeoDomainRankOverviewData is the data payload for SEO Domain Rank Overview (seo.domain_rank_overview).
type SeoDomainRankOverviewData struct {
	// Domain: Analyzed domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Language: Language code the metrics are scoped to.
	Language *string `json:"language,omitempty"`
	// Location: Location code the metrics are scoped to.
	Location *int64 `json:"location,omitempty"`
	// OrganicKeywords: Number of organic search results where the domain appears. Populated whenever the provider has data for the entity.
	OrganicKeywords *int64 `json:"organicKeywords,omitempty"`
	// OrganicPos1: Number of organic search results where the domain ranks first. Populated whenever the provider has data for the entity.
	OrganicPos1 *int64 `json:"organicPos1,omitempty"`
	// OrganicPos2To3: Number of organic search results where the domain ranks second or third. Populated whenever the provider has data for the entity.
	OrganicPos2To3 *int64 `json:"organicPos2To3,omitempty"`
	// OrganicPos4To10: Number of organic search results where the domain ranks fourth through tenth. Populated whenever the provider has data for the entity.
	OrganicPos4To10 *int64 `json:"organicPos4To10,omitempty"`
	// OrganicTraffic: Estimated monthly organic search traffic. Populated whenever the provider has data for the entity.
	OrganicTraffic *float64 `json:"organicTraffic,omitempty"`
	// OrganicTrafficCostUSD: Estimated USD value of the organic search traffic. Populated whenever the provider has data for the entity.
	OrganicTrafficCostUSD *float64 `json:"organicTrafficCostUsd,omitempty"`
	// PaidKeywords: Number of paid search results where the domain appears.
	PaidKeywords *int64 `json:"paidKeywords,omitempty"`
	// PaidPos1: Number of paid search results where the domain ranks first.
	PaidPos1 *int64 `json:"paidPos1,omitempty"`
	// PaidPos2To3: Number of paid search results where the domain ranks second or third.
	PaidPos2To3 *int64 `json:"paidPos2To3,omitempty"`
	// PaidPos4To10: Number of paid search results where the domain ranks fourth through tenth.
	PaidPos4To10 *int64 `json:"paidPos4To10,omitempty"`
	// PaidTraffic: Estimated monthly paid search traffic.
	PaidTraffic *float64 `json:"paidTraffic,omitempty"`
	// PaidTrafficCostUSD: Estimated USD value of the paid search traffic.
	PaidTrafficCostUSD *float64 `json:"paidTrafficCostUsd,omitempty"`
}

// SeoDomainTechnologiesInput is the request body for SEO Domain Technologies (seo.domain_technologies).
type SeoDomainTechnologiesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: Domain to analyze, without a protocol or leading www. Billing is flat per request.
	Domain string `json:"domain"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoDomainTechnologiesData is the data payload for SEO Domain Technologies (seo.domain_technologies).
type SeoDomainTechnologiesData struct {
	// ContentLanguageCode: Language code detected from the domain's page content.
	ContentLanguageCode *string `json:"contentLanguageCode,omitempty"`
	// CountryIsoCode: Two-letter ISO country code the domain is associated with.
	CountryIsoCode *string `json:"countryIsoCode,omitempty"`
	// Description: Meta description of the domain's homepage.
	Description *string `json:"description,omitempty"`
	// Domain: Domain name that was analyzed, as the detection index stores it. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// DomainRank: Relative authority rank of the domain. Higher is stronger. Populated whenever the provider has data for the entity.
	DomainRank *int64 `json:"domainRank,omitempty"`
	// Emails: Contact email addresses published on the domain.
	Emails []string `json:"emails,omitempty"`
	// LanguageCode: Language code declared by the domain.
	LanguageCode *string `json:"languageCode,omitempty"`
	// LastVisitedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LastVisitedUtc *float64 `json:"lastVisitedUtc,omitempty"`
	// PhoneNumbers: Contact phone numbers published on the domain.
	PhoneNumbers []string `json:"phoneNumbers,omitempty"`
	// SocialGraphURLs: Social profile URLs linked from the domain.
	SocialGraphURLs []string `json:"socialGraphUrls,omitempty"`
	// Technologies: Technologies detected on the domain, nested by group and then by category, with an array of technology names at each leaf. Populated whenever the provider has data for the entity.
	Technologies map[string]any `json:"technologies,omitempty"`
	// Title: Title of the domain's homepage.
	Title *string `json:"title,omitempty"`
}

// SeoDomainsByTechnologyInput is the request body for SEO Domains By Technology (seo.domains_by_technology).
type SeoDomainsByTechnologyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Category: Technology category to match, for example marketing_automation. Broader than technology: it returns every domain running anything in that category.
	Category *string `json:"category,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor. Omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// Group: Top-level technology group to match, for example marketing or servers. The broadest selector.
	Group *string `json:"group,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: On-page term to match in the site's HTML, for example highlevel. Use this to find sites running a product that the technology index does not detect by name.
	Keyword *string `json:"keyword,omitempty"`
	// Limit: Maximum number of domains to return in this response. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// OrderBy: Sort order for the returned domains: by domain rank descending or ascending, by most recently crawled, or by country code. Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Technology: Exact technology name to match, for example Nginx or HubSpot. Only technologies present in the detection index are accepted; any other name is rejected with a 400 error and no charge, so use keyword instead when a product is not matched by name.
	Technology *string `json:"technology,omitempty"`
}

// SeoDomainsByTechnologyData is the data payload for SEO Domains By Technology (seo.domains_by_technology).
type SeoDomainsByTechnologyData struct {
	// Domains: Domains detected running the requested technology, category, group, or on-page term. Populated whenever the provider has data for the entity.
	Domains []SeoDomainsByTechnologyDomain `json:"domains"`
	// NextCursor: Cursor for the next page. Null or empty when there are no further results.
	NextCursor *string `json:"nextCursor,omitempty"`
	// TotalCount: Total number of domains matching the request across all pages.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoDomainsByTechnologyDomain is a generated object type.
type SeoDomainsByTechnologyDomain struct {
	// ContentLanguageCode: Language code detected from the domain's page content.
	ContentLanguageCode *string `json:"contentLanguageCode,omitempty"`
	// CountryIsoCode: Two-letter ISO country code the domain is associated with.
	CountryIsoCode *string `json:"countryIsoCode,omitempty"`
	// Description: Meta description of the domain's homepage.
	Description *string `json:"description,omitempty"`
	// Domain: Domain name of the detected website. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// DomainRank: Relative authority rank of the domain. Higher is stronger. Populated whenever the provider has data for the entity.
	DomainRank *int64 `json:"domainRank,omitempty"`
	// Emails: Contact email addresses published on the domain.
	Emails []string `json:"emails,omitempty"`
	// Keywords: Meta keywords declared on the domain's home page.
	Keywords []string `json:"keywords,omitempty"`
	// LanguageCode: Language code declared by the domain.
	LanguageCode *string `json:"languageCode,omitempty"`
	// LastVisitedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LastVisitedUtc *float64 `json:"lastVisitedUtc,omitempty"`
	// PhoneNumbers: Contact phone numbers published on the domain.
	PhoneNumbers []string `json:"phoneNumbers,omitempty"`
	// SocialGraphURLs: Social profile URLs linked from the domain.
	SocialGraphURLs []string `json:"socialGraphUrls,omitempty"`
	// Technologies: Technologies detected on the domain, nested by group and then by category, with an array of technology names at each leaf. Populated whenever the provider has data for the entity.
	Technologies map[string]any `json:"technologies,omitempty"`
	// Title: Title of the domain's homepage.
	Title *string `json:"title,omitempty"`
}

// SeoKeywordDifficultyInput is the request body for SEO Keyword Difficulty (seo.keyword_difficulty).
type SeoKeywordDifficultyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: SEO keywords to score for organic ranking difficulty.
	Keywords []string `json:"keywords"`
	// Language: Language code for SEO keyword difficulty metrics.
	Language *string `json:"language,omitempty"`
	// Location: Location code for SEO keyword difficulty metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoKeywordDifficultyData is the data payload for SEO Keyword Difficulty (seo.keyword_difficulty).
type SeoKeywordDifficultyData struct {
	// Difficulties: SEO keyword difficulty records. Populated whenever the provider has data for the entity.
	Difficulties []SeoKeywordDifficultyDifficultie `json:"difficulties"`
}

// SeoKeywordDifficultyDifficultie is a generated object type.
type SeoKeywordDifficultyDifficultie struct {
	// Keyword: Keyword phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale. Omitted when the upstream has no difficulty for the keyword. Populated whenever the provider has data for the entity.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
}

// SeoKeywordIdeasInput is the request body for SEO Keyword Ideas (seo.keyword_ideas).
type SeoKeywordIdeasInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CloselyVariants: When true, match the seeds by phrase match instead of broad match (the default, false). Ideas still come from the categories of the seeds, so not every idea will contain the seed words. For ideas that contain the seed phrase use seo.keyword_suggestions with exactMatch set to true.
	CloselyVariants *bool `json:"closelyVariants,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: Seed SEO keywords. Ideas are drawn from the product and service categories these seeds belong to, so results are broad and many ideas will not contain the seed words.
	Keywords []string `json:"keywords"`
	// Language: Language code for SEO metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of keyword ideas to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for SEO metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// OrderBy: Sort order for the returned ideas: by search volume, cost per click, or keyword difficulty, ascending or descending. Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoKeywordIdeasData is the data payload for SEO Keyword Ideas (seo.keyword_ideas).
type SeoKeywordIdeasData struct {
	// Ideas: SEO keyword idea records. Populated whenever the provider has data for the entity.
	Ideas []SeoKeywordIdeasIdea `json:"ideas"`
}

// SeoKeywordIdeasIdea is a generated object type.
type SeoKeywordIdeasIdea struct {
	// BidHigh: Upper bound of the estimated paid-search top-of-page bid in USD.
	BidHigh *float64 `json:"bidHigh,omitempty"`
	// BidLow: Lower bound of the estimated paid-search top-of-page bid in USD.
	BidLow *float64 `json:"bidLow,omitempty"`
	// Competition: Paid-search competition level for the keyword idea. Populated whenever the provider has data for the entity.
	Competition *string `json:"competition,omitempty"`
	// Cpc: Average paid-search cost per click in USD. Populated whenever the provider has data for the entity.
	Cpc *float64 `json:"cpc,omitempty"`
	// Keyword: Keyword idea phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale. Populated whenever the provider has data for the entity.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// MonthlySearches: Monthly search-volume history for the keyword.
	MonthlySearches []SeoKeywordIdeasIdeaMonthlySearche `json:"monthlySearches,omitempty"`
	// SearchIntent: Primary SEO search intent for the keyword idea. Populated whenever the provider has data for the entity.
	SearchIntent *string `json:"searchIntent,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword idea. Populated whenever the provider has data for the entity.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// SeoKeywordIdeasIdeaMonthlySearche is a generated object type.
type SeoKeywordIdeasIdeaMonthlySearche struct {
	// Month: Calendar month number for the monthly search-volume record.
	Month *int64 `json:"month,omitempty"`
	// SearchVolume: Search volume for the month.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Year: Calendar year for the monthly search-volume record.
	Year *int64 `json:"year,omitempty"`
}

// SeoKeywordOverviewInput is the request body for SEO Keyword Overview (seo.keyword_overview).
type SeoKeywordOverviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: SEO keywords to analyze.
	Keywords []string `json:"keywords"`
	// Language: Language code for SEO metrics.
	Language *string `json:"language,omitempty"`
	// Location: Location code for SEO metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoKeywordOverviewData is the data payload for SEO Keyword Overview (seo.keyword_overview).
type SeoKeywordOverviewData struct {
	// Keywords: SEO keyword metric records. Populated whenever the provider has data for the entity.
	Keywords []SeoKeywordOverviewKeyword `json:"keywords"`
}

// SeoKeywordOverviewKeyword is a generated object type.
type SeoKeywordOverviewKeyword struct {
	// BidHigh: Upper bound of the estimated paid-search top-of-page bid in USD.
	BidHigh *float64 `json:"bidHigh,omitempty"`
	// BidLow: Lower bound of the estimated paid-search top-of-page bid in USD.
	BidLow *float64 `json:"bidLow,omitempty"`
	// Competition: Paid-search competition level for the keyword. Populated whenever the provider has data for the entity.
	Competition *string `json:"competition,omitempty"`
	// Cpc: Average paid-search cost per click in USD. Populated whenever the provider has data for the entity.
	Cpc *float64 `json:"cpc,omitempty"`
	// Keyword: Keyword phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale. Populated whenever the provider has data for the entity.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// MonthlySearches: Monthly search-volume history for the keyword.
	MonthlySearches []SeoKeywordOverviewKeywordMonthlySearche `json:"monthlySearches,omitempty"`
	// SearchIntent: Primary SEO search intent for the keyword. Populated whenever the provider has data for the entity.
	SearchIntent *string `json:"searchIntent,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword. Populated whenever the provider has data for the entity.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// SeoKeywordOverviewKeywordMonthlySearche is a generated object type.
type SeoKeywordOverviewKeywordMonthlySearche struct {
	// Month: Calendar month number for the monthly search-volume record.
	Month *int64 `json:"month,omitempty"`
	// SearchVolume: Search volume for the month.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Year: Calendar year for the monthly search-volume record.
	Year *int64 `json:"year,omitempty"`
}

// SeoKeywordSuggestionsInput is the request body for SEO Keyword Suggestions (seo.keyword_suggestions).
type SeoKeywordSuggestionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ExactMatch: When true, only return suggestions that contain the exact seed phrase; when false (the default), allow reordered and partial-match suggestions.
	ExactMatch *bool `json:"exactMatch,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Seed SEO keyword used to generate keyword suggestions.
	Keyword string `json:"keyword"`
	// Language: Language code for SEO metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of keyword suggestions to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for SEO metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// OrderBy: Sort order for the returned suggestions: by search volume, cost per click, or keyword difficulty, ascending or descending. Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoKeywordSuggestionsData is the data payload for SEO Keyword Suggestions (seo.keyword_suggestions).
type SeoKeywordSuggestionsData struct {
	// Suggestions: SEO keyword suggestion records. Populated whenever the provider has data for the entity.
	Suggestions []SeoKeywordSuggestionsSuggestion `json:"suggestions"`
}

// SeoKeywordSuggestionsSuggestion is a generated object type.
type SeoKeywordSuggestionsSuggestion struct {
	// BidHigh: Upper bound of the estimated paid-search top-of-page bid in USD.
	BidHigh *float64 `json:"bidHigh,omitempty"`
	// BidLow: Lower bound of the estimated paid-search top-of-page bid in USD.
	BidLow *float64 `json:"bidLow,omitempty"`
	// Competition: Paid-search competition level for the keyword suggestion. Populated whenever the provider has data for the entity.
	Competition *string `json:"competition,omitempty"`
	// Cpc: Average paid-search cost per click in USD. Populated whenever the provider has data for the entity.
	Cpc *float64 `json:"cpc,omitempty"`
	// Keyword: Keyword suggestion phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale. Populated whenever the provider has data for the entity.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// MonthlySearches: Monthly search-volume history for the keyword.
	MonthlySearches []SeoKeywordSuggestionsSuggestionMonthlySearche `json:"monthlySearches,omitempty"`
	// SearchIntent: Primary SEO search intent for the keyword suggestion. Populated whenever the provider has data for the entity.
	SearchIntent *string `json:"searchIntent,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword suggestion. Populated whenever the provider has data for the entity.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// SeoKeywordSuggestionsSuggestionMonthlySearche is a generated object type.
type SeoKeywordSuggestionsSuggestionMonthlySearche struct {
	// Month: Calendar month number for the monthly search-volume record.
	Month *int64 `json:"month,omitempty"`
	// SearchVolume: Search volume for the month.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Year: Calendar year for the monthly search-volume record.
	Year *int64 `json:"year,omitempty"`
}

// SeoLlmMentionsInput is the request body for SEO LLM Mentions (seo.llm_mentions).
type SeoLlmMentionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: Domain whose mentions to find, without a protocol or leading www. Send one of domain, keyword or url.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubpaths: With url, also match every page under that address's path, for example every post under /marketing/. The url must then have no query string. Ignored without url.
	IncludeSubpaths *bool `json:"includeSubpaths,omitempty"`
	// Keyword: Brand name or phrase whose mentions to find. Send one of domain, keyword or url.
	Keyword *string `json:"keyword,omitempty"`
	// Language: Language code to restrict answers to, for example en. Omit for every language.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of AI answers to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code to restrict answers to, for example 2840 for the United States. Omit for every location.
	Location *int64 `json:"location,omitempty"`
	// Platform: AI surface to search: google for Google AI Overviews, chat_gpt for ChatGPT.
	Platform *string `json:"platform,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Page whose citations in AI answers to find, as an absolute address such as https://blog.hubspot.com/marketing/. Matches that exact page unless includeSubpaths is true. Send one of domain, keyword or url.
	URL *string `json:"url,omitempty"`
}

// SeoLlmMentionsData is the data payload for SEO LLM Mentions (seo.llm_mentions).
type SeoLlmMentionsData struct {
	// Mentions: AI answers that mention the target. Populated whenever the provider has data for the entity.
	Mentions []SeoLlmMentionsMention `json:"mentions"`
	// TotalCount: Total AI answers mentioning the target, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoLlmMentionsMention is a generated object type.
type SeoLlmMentionsMention struct {
	// AiSearchVolume: Estimated monthly AI search volume for the question.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Answer: The AI answer in markdown. Populated whenever the provider has data for the entity.
	Answer *string `json:"answer,omitempty"`
	// FirstResponseUtc: When this answer was first recorded. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstResponseUtc *float64 `json:"firstResponseUtc,omitempty"`
	// Language: Language code of the answer.
	Language *string `json:"language,omitempty"`
	// LastResponseUtc: When this answer was last recorded. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LastResponseUtc *float64 `json:"lastResponseUtc,omitempty"`
	// Location: Location code of the answer.
	Location *int64 `json:"location,omitempty"`
	// Model: Model that produced the answer.
	Model *string `json:"model,omitempty"`
	// MonthlySearches: Monthly AI search-volume history for the question.
	MonthlySearches []SeoLlmMentionsMentionMonthlySearche `json:"monthlySearches,omitempty"`
	// Platform: AI surface that answered: google or chat_gpt. Populated whenever the provider has data for the entity.
	Platform *string `json:"platform,omitempty"`
	// Question: Question the AI answered. Populated whenever the provider has data for the entity.
	Question string `json:"question"`
	// Sources: Sources the answer cites.
	Sources []SeoLlmMentionsMentionSource `json:"sources,omitempty"`
}

// SeoLlmMentionsMentionMonthlySearche is a generated object type.
type SeoLlmMentionsMentionMonthlySearche struct {
	// Month: Calendar month number for the monthly search-volume record.
	Month *int64 `json:"month,omitempty"`
	// SearchVolume: AI search volume for the month.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Year: Calendar year for the monthly search-volume record.
	Year *int64 `json:"year,omitempty"`
}

// SeoLlmMentionsMentionSource is a generated object type.
type SeoLlmMentionsMentionSource struct {
	// Domain: Source domain.
	Domain *string `json:"domain,omitempty"`
	// Position: 1-based position of the source in the answer.
	Position *int64 `json:"position,omitempty"`
	// Snippet: Text excerpt from the source.
	Snippet *string `json:"snippet,omitempty"`
	// SourceName: Publisher name.
	SourceName *string `json:"sourceName,omitempty"`
	// Title: Source page title.
	Title *string `json:"title,omitempty"`
	// URL: Source URL.
	URL string `json:"url"`
}

// SeoLlmTopBrandsInput is the request body for SEO LLM Top Brands (seo.llm_top_brands).
type SeoLlmTopBrandsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BreakdownLimit: How many entries each breakdown list (cited domains, brands, locations, and so on) carries.
	BreakdownLimit *int64 `json:"breakdownLimit,omitempty"`
	// Domain: Only count AI answers that mention or cite this domain, without a protocol or leading www. Send one of domain, keyword or url.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubpaths: With url, also match every page under that address's path, for example every post under /marketing/. The url must then have no query string. Ignored without url.
	IncludeSubpaths *bool `json:"includeSubpaths,omitempty"`
	// Keyword: Only count AI answers that contain this word or phrase. Send one of domain, keyword or url.
	Keyword *string `json:"keyword,omitempty"`
	// Language: Language code to restrict answers to, for example en. Omit for every language.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of brands to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code to restrict answers to, for example 2840 for the United States. Omit for every location.
	Location *int64 `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Only count AI answers that cite this page, given as an absolute address such as https://blog.hubspot.com/marketing/. Matches that exact page unless includeSubpaths is true. Send one of domain, keyword or url.
	URL *string `json:"url,omitempty"`
}

// SeoLlmTopBrandsData is the data payload for SEO LLM Top Brands (seo.llm_top_brands).
type SeoLlmTopBrandsData struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brands: Brands named in matching AI answers, most mentioned first. Populated whenever the provider has data for the entity.
	Brands []SeoLlmTopBrandsBrand `json:"brands"`
	// Mentions: AI answers matching the request.
	Mentions *int64 `json:"mentions,omitempty"`
	// OverallBrandCategories: Categories of the brands named in answers mentioning the target.
	OverallBrandCategories []SeoLlmTopBrandsOverallBrandCategorie `json:"overallBrandCategories,omitempty"`
	// OverallBrands: Brands most often named in answers mentioning the target.
	OverallBrands []SeoLlmTopBrandsOverallBrand `json:"overallBrands,omitempty"`
	// OverallCitedDomains: Domains most often cited as sources in answers mentioning the target.
	OverallCitedDomains []SeoLlmTopBrandsOverallCitedDomain `json:"overallCitedDomains,omitempty"`
	// OverallLanguages: Mentions of the target, by language.
	OverallLanguages []SeoLlmTopBrandsOverallLanguage `json:"overallLanguages,omitempty"`
	// OverallLocations: Mentions of the target, by location.
	OverallLocations []SeoLlmTopBrandsOverallLocation `json:"overallLocations,omitempty"`
	// OverallPlatforms: Mentions of the target, by AI surface.
	OverallPlatforms []SeoLlmTopBrandsOverallPlatform `json:"overallPlatforms,omitempty"`
	// OverallSearchResultDomains: Domains most often in the web results behind answers mentioning the target.
	OverallSearchResultDomains []SeoLlmTopBrandsOverallSearchResultDomain `json:"overallSearchResultDomains,omitempty"`
	// TotalCount: Total brands matching the request, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoLlmTopBrandsBrand is a generated object type.
type SeoLlmTopBrandsBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers. Populated whenever the provider has data for the entity.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand name. Populated whenever the provider has data for the entity.
	Brand string `json:"brand"`
	// BrandCategories: Categories of the brands named in answers mentioning this brand.
	BrandCategories []SeoLlmTopBrandsBrandBrandCategorie `json:"brandCategories,omitempty"`
	// Brands: Brands most often named in answers mentioning this brand.
	Brands []SeoLlmTopBrandsBrandBrand `json:"brands,omitempty"`
	// CitedDomains: Domains most often cited as sources in answers mentioning this brand.
	CitedDomains []SeoLlmTopBrandsBrandCitedDomain `json:"citedDomains,omitempty"`
	// Languages: Mentions of this brand, by language.
	Languages []SeoLlmTopBrandsBrandLanguage `json:"languages,omitempty"`
	// Locations: Mentions of this brand, by location.
	Locations []SeoLlmTopBrandsBrandLocation `json:"locations,omitempty"`
	// Mentions: AI answers that mention this brand. Populated whenever the provider has data for the entity.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platforms: Mentions of this brand, by AI surface.
	Platforms []SeoLlmTopBrandsBrandPlatform `json:"platforms,omitempty"`
	// SearchResultDomains: Domains most often in the web results behind answers mentioning this brand.
	SearchResultDomains []SeoLlmTopBrandsBrandSearchResultDomain `json:"searchResultDomains,omitempty"`
}

// SeoLlmTopBrandsBrandBrandCategorie is a generated object type.
type SeoLlmTopBrandsBrandBrandCategorie struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Category: Category of the named brand.
	Category string `json:"category"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsBrandBrand is a generated object type.
type SeoLlmTopBrandsBrandBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand named in the answer.
	Brand string `json:"brand"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsBrandCitedDomain is a generated object type.
type SeoLlmTopBrandsBrandCitedDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain cited as a source.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsBrandLanguage is a generated object type.
type SeoLlmTopBrandsBrandLanguage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Language: Language code.
	Language string `json:"language"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsBrandLocation is a generated object type.
type SeoLlmTopBrandsBrandLocation struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Location: Location code, for example 2840 for the United States.
	Location int64 `json:"location"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsBrandPlatform is a generated object type.
type SeoLlmTopBrandsBrandPlatform struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platform: AI surface: google (AI Overviews) or chat_gpt.
	Platform string `json:"platform"`
}

// SeoLlmTopBrandsBrandSearchResultDomain is a generated object type.
type SeoLlmTopBrandsBrandSearchResultDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain in the web results the AI consulted.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsOverallBrandCategorie is a generated object type.
type SeoLlmTopBrandsOverallBrandCategorie struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Category: Category of the named brand.
	Category string `json:"category"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsOverallBrand is a generated object type.
type SeoLlmTopBrandsOverallBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand named in the answer.
	Brand string `json:"brand"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsOverallCitedDomain is a generated object type.
type SeoLlmTopBrandsOverallCitedDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain cited as a source.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsOverallLanguage is a generated object type.
type SeoLlmTopBrandsOverallLanguage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Language: Language code.
	Language string `json:"language"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsOverallLocation is a generated object type.
type SeoLlmTopBrandsOverallLocation struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Location: Location code, for example 2840 for the United States.
	Location int64 `json:"location"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopBrandsOverallPlatform is a generated object type.
type SeoLlmTopBrandsOverallPlatform struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platform: AI surface: google (AI Overviews) or chat_gpt.
	Platform string `json:"platform"`
}

// SeoLlmTopBrandsOverallSearchResultDomain is a generated object type.
type SeoLlmTopBrandsOverallSearchResultDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain in the web results the AI consulted.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsInput is the request body for SEO LLM Top Domains (seo.llm_top_domains).
type SeoLlmTopDomainsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BreakdownLimit: How many entries each breakdown list (cited domains, brands, locations, and so on) carries.
	BreakdownLimit *int64 `json:"breakdownLimit,omitempty"`
	// Domain: Only count AI answers that mention or cite this domain, without a protocol or leading www. Send one of domain, keyword or url.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubpaths: With url, also match every page under that address's path, for example every post under /marketing/. The url must then have no query string. Ignored without url.
	IncludeSubpaths *bool `json:"includeSubpaths,omitempty"`
	// Keyword: Only count AI answers that contain this word or phrase. Send one of domain, keyword or url.
	Keyword *string `json:"keyword,omitempty"`
	// Language: Language code to restrict answers to, for example en. Omit for every language.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of domains to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code to restrict answers to, for example 2840 for the United States. Omit for every location.
	Location *int64 `json:"location,omitempty"`
	// Platform: AI surface to count: google for Google AI Overviews, chat_gpt for ChatGPT. Omit for both.
	Platform *string `json:"platform,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Only count AI answers that cite this page, given as an absolute address such as https://blog.hubspot.com/marketing/. Matches that exact page unless includeSubpaths is true. Send one of domain, keyword or url.
	URL *string `json:"url,omitempty"`
}

// SeoLlmTopDomainsData is the data payload for SEO LLM Top Domains (seo.llm_top_domains).
type SeoLlmTopDomainsData struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domains: Domains cited in matching AI answers, most mentioned first. Populated whenever the provider has data for the entity.
	Domains []SeoLlmTopDomainsDomain `json:"domains"`
	// Mentions: AI answers matching the request.
	Mentions *int64 `json:"mentions,omitempty"`
	// OverallBrandCategories: Categories of the brands named in answers mentioning the target.
	OverallBrandCategories []SeoLlmTopDomainsOverallBrandCategorie `json:"overallBrandCategories,omitempty"`
	// OverallBrands: Brands most often named in answers mentioning the target.
	OverallBrands []SeoLlmTopDomainsOverallBrand `json:"overallBrands,omitempty"`
	// OverallCitedDomains: Domains most often cited as sources in answers mentioning the target.
	OverallCitedDomains []SeoLlmTopDomainsOverallCitedDomain `json:"overallCitedDomains,omitempty"`
	// OverallLanguages: Mentions of the target, by language.
	OverallLanguages []SeoLlmTopDomainsOverallLanguage `json:"overallLanguages,omitempty"`
	// OverallLocations: Mentions of the target, by location.
	OverallLocations []SeoLlmTopDomainsOverallLocation `json:"overallLocations,omitempty"`
	// OverallPlatforms: Mentions of the target, by AI surface.
	OverallPlatforms []SeoLlmTopDomainsOverallPlatform `json:"overallPlatforms,omitempty"`
	// OverallSearchResultDomains: Domains most often in the web results behind answers mentioning the target.
	OverallSearchResultDomains []SeoLlmTopDomainsOverallSearchResultDomain `json:"overallSearchResultDomains,omitempty"`
	// TotalCount: Total domains matching the request, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoLlmTopDomainsDomain is a generated object type.
type SeoLlmTopDomainsDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers. Populated whenever the provider has data for the entity.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// BrandCategories: Categories of the brands named in answers mentioning this domain.
	BrandCategories []SeoLlmTopDomainsDomainBrandCategorie `json:"brandCategories,omitempty"`
	// Brands: Brands most often named in answers mentioning this domain.
	Brands []SeoLlmTopDomainsDomainBrand `json:"brands,omitempty"`
	// CitedDomains: Domains most often cited as sources in answers mentioning this domain.
	CitedDomains []SeoLlmTopDomainsDomainCitedDomain `json:"citedDomains,omitempty"`
	// Domain: Cited domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Languages: Mentions of this domain, by language.
	Languages []SeoLlmTopDomainsDomainLanguage `json:"languages,omitempty"`
	// Locations: Mentions of this domain, by location.
	Locations []SeoLlmTopDomainsDomainLocation `json:"locations,omitempty"`
	// Mentions: AI answers that mention this domain. Populated whenever the provider has data for the entity.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platforms: Mentions of this domain, by AI surface.
	Platforms []SeoLlmTopDomainsDomainPlatform `json:"platforms,omitempty"`
	// SearchResultDomains: Domains most often in the web results behind answers mentioning this domain.
	SearchResultDomains []SeoLlmTopDomainsDomainSearchResultDomain `json:"searchResultDomains,omitempty"`
}

// SeoLlmTopDomainsDomainBrandCategorie is a generated object type.
type SeoLlmTopDomainsDomainBrandCategorie struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Category: Category of the named brand.
	Category string `json:"category"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsDomainBrand is a generated object type.
type SeoLlmTopDomainsDomainBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand named in the answer.
	Brand string `json:"brand"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsDomainCitedDomain is a generated object type.
type SeoLlmTopDomainsDomainCitedDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain cited as a source.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsDomainLanguage is a generated object type.
type SeoLlmTopDomainsDomainLanguage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Language: Language code.
	Language string `json:"language"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsDomainLocation is a generated object type.
type SeoLlmTopDomainsDomainLocation struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Location: Location code, for example 2840 for the United States.
	Location int64 `json:"location"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsDomainPlatform is a generated object type.
type SeoLlmTopDomainsDomainPlatform struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platform: AI surface: google (AI Overviews) or chat_gpt.
	Platform string `json:"platform"`
}

// SeoLlmTopDomainsDomainSearchResultDomain is a generated object type.
type SeoLlmTopDomainsDomainSearchResultDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain in the web results the AI consulted.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsOverallBrandCategorie is a generated object type.
type SeoLlmTopDomainsOverallBrandCategorie struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Category: Category of the named brand.
	Category string `json:"category"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsOverallBrand is a generated object type.
type SeoLlmTopDomainsOverallBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand named in the answer.
	Brand string `json:"brand"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsOverallCitedDomain is a generated object type.
type SeoLlmTopDomainsOverallCitedDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain cited as a source.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsOverallLanguage is a generated object type.
type SeoLlmTopDomainsOverallLanguage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Language: Language code.
	Language string `json:"language"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsOverallLocation is a generated object type.
type SeoLlmTopDomainsOverallLocation struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Location: Location code, for example 2840 for the United States.
	Location int64 `json:"location"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopDomainsOverallPlatform is a generated object type.
type SeoLlmTopDomainsOverallPlatform struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platform: AI surface: google (AI Overviews) or chat_gpt.
	Platform string `json:"platform"`
}

// SeoLlmTopDomainsOverallSearchResultDomain is a generated object type.
type SeoLlmTopDomainsOverallSearchResultDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain in the web results the AI consulted.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesInput is the request body for SEO LLM Top Pages (seo.llm_top_pages).
type SeoLlmTopPagesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BreakdownLimit: How many entries each breakdown list (cited domains, brands, locations, and so on) carries.
	BreakdownLimit *int64 `json:"breakdownLimit,omitempty"`
	// Domain: Only count AI answers that mention or cite this domain, without a protocol or leading www. Send one of domain, keyword or url.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubpaths: With url, also match every page under that address's path, for example every post under /marketing/. The url must then have no query string. Ignored without url.
	IncludeSubpaths *bool `json:"includeSubpaths,omitempty"`
	// Keyword: Only count AI answers that contain this word or phrase. Send one of domain, keyword or url.
	Keyword *string `json:"keyword,omitempty"`
	// Language: Language code to restrict answers to, for example en. Omit for every language.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of pages to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code to restrict answers to, for example 2840 for the United States. Omit for every location.
	Location *int64 `json:"location,omitempty"`
	// Platform: AI surface to count: google for Google AI Overviews, chat_gpt for ChatGPT. Omit for both.
	Platform *string `json:"platform,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Only count AI answers that cite this page, given as an absolute address such as https://blog.hubspot.com/marketing/. Matches that exact page unless includeSubpaths is true. Send one of domain, keyword or url.
	URL *string `json:"url,omitempty"`
}

// SeoLlmTopPagesData is the data payload for SEO LLM Top Pages (seo.llm_top_pages).
type SeoLlmTopPagesData struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers matching the request.
	Mentions *int64 `json:"mentions,omitempty"`
	// OverallBrandCategories: Categories of the brands named in answers mentioning the target.
	OverallBrandCategories []SeoLlmTopPagesOverallBrandCategorie `json:"overallBrandCategories,omitempty"`
	// OverallBrands: Brands most often named in answers mentioning the target.
	OverallBrands []SeoLlmTopPagesOverallBrand `json:"overallBrands,omitempty"`
	// OverallCitedDomains: Domains most often cited as sources in answers mentioning the target.
	OverallCitedDomains []SeoLlmTopPagesOverallCitedDomain `json:"overallCitedDomains,omitempty"`
	// OverallLanguages: Mentions of the target, by language.
	OverallLanguages []SeoLlmTopPagesOverallLanguage `json:"overallLanguages,omitempty"`
	// OverallLocations: Mentions of the target, by location.
	OverallLocations []SeoLlmTopPagesOverallLocation `json:"overallLocations,omitempty"`
	// OverallPlatforms: Mentions of the target, by AI surface.
	OverallPlatforms []SeoLlmTopPagesOverallPlatform `json:"overallPlatforms,omitempty"`
	// OverallSearchResultDomains: Domains most often in the web results behind answers mentioning the target.
	OverallSearchResultDomains []SeoLlmTopPagesOverallSearchResultDomain `json:"overallSearchResultDomains,omitempty"`
	// Pages: Pages cited in matching AI answers, most mentioned first. Populated whenever the provider has data for the entity.
	Pages []SeoLlmTopPagesPage `json:"pages"`
	// TotalCount: Total pages matching the request, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoLlmTopPagesOverallBrandCategorie is a generated object type.
type SeoLlmTopPagesOverallBrandCategorie struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Category: Category of the named brand.
	Category string `json:"category"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesOverallBrand is a generated object type.
type SeoLlmTopPagesOverallBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand named in the answer.
	Brand string `json:"brand"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesOverallCitedDomain is a generated object type.
type SeoLlmTopPagesOverallCitedDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain cited as a source.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesOverallLanguage is a generated object type.
type SeoLlmTopPagesOverallLanguage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Language: Language code.
	Language string `json:"language"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesOverallLocation is a generated object type.
type SeoLlmTopPagesOverallLocation struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Location: Location code, for example 2840 for the United States.
	Location int64 `json:"location"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesOverallPlatform is a generated object type.
type SeoLlmTopPagesOverallPlatform struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platform: AI surface: google (AI Overviews) or chat_gpt.
	Platform string `json:"platform"`
}

// SeoLlmTopPagesOverallSearchResultDomain is a generated object type.
type SeoLlmTopPagesOverallSearchResultDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain in the web results the AI consulted.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesPage is a generated object type.
type SeoLlmTopPagesPage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers. Populated whenever the provider has data for the entity.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// BrandCategories: Categories of the brands named in answers mentioning this page.
	BrandCategories []SeoLlmTopPagesPageBrandCategorie `json:"brandCategories,omitempty"`
	// Brands: Brands most often named in answers mentioning this page.
	Brands []SeoLlmTopPagesPageBrand `json:"brands,omitempty"`
	// CitedDomains: Domains most often cited as sources in answers mentioning this page.
	CitedDomains []SeoLlmTopPagesPageCitedDomain `json:"citedDomains,omitempty"`
	// Languages: Mentions of this page, by language.
	Languages []SeoLlmTopPagesPageLanguage `json:"languages,omitempty"`
	// Locations: Mentions of this page, by location.
	Locations []SeoLlmTopPagesPageLocation `json:"locations,omitempty"`
	// Mentions: AI answers that mention this page. Populated whenever the provider has data for the entity.
	Mentions *int64 `json:"mentions,omitempty"`
	// Page: Cited page URL. Populated whenever the provider has data for the entity.
	Page string `json:"page"`
	// Platforms: Mentions of this page, by AI surface.
	Platforms []SeoLlmTopPagesPagePlatform `json:"platforms,omitempty"`
	// SearchResultDomains: Domains most often in the web results behind answers mentioning this page.
	SearchResultDomains []SeoLlmTopPagesPageSearchResultDomain `json:"searchResultDomains,omitempty"`
}

// SeoLlmTopPagesPageBrandCategorie is a generated object type.
type SeoLlmTopPagesPageBrandCategorie struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Category: Category of the named brand.
	Category string `json:"category"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesPageBrand is a generated object type.
type SeoLlmTopPagesPageBrand struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Brand: Brand named in the answer.
	Brand string `json:"brand"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesPageCitedDomain is a generated object type.
type SeoLlmTopPagesPageCitedDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain cited as a source.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesPageLanguage is a generated object type.
type SeoLlmTopPagesPageLanguage struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Language: Language code.
	Language string `json:"language"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesPageLocation is a generated object type.
type SeoLlmTopPagesPageLocation struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Location: Location code, for example 2840 for the United States.
	Location int64 `json:"location"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLlmTopPagesPagePlatform is a generated object type.
type SeoLlmTopPagesPagePlatform struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
	// Platform: AI surface: google (AI Overviews) or chat_gpt.
	Platform string `json:"platform"`
}

// SeoLlmTopPagesPageSearchResultDomain is a generated object type.
type SeoLlmTopPagesPageSearchResultDomain struct {
	// AiSearchVolume: Estimated monthly AI search volume of those answers.
	AiSearchVolume *int64 `json:"aiSearchVolume,omitempty"`
	// Domain: Domain in the web results the AI consulted.
	Domain string `json:"domain"`
	// Mentions: AI answers counted in this group.
	Mentions *int64 `json:"mentions,omitempty"`
}

// SeoLocalPackInput is the request body for Google Local Pack (seo.local_pack).
type SeoLocalPackInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Search keyword, for example coffee shop or plumber.
	Keyword string `json:"keyword"`
	// Language: Language code for the search results.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of local pack businesses to return. Google usually shows three. Billing is flat per request.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location to search from, formatted like City,Region,Country; for example, New York,New York,United States.
	Location string `json:"location"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `address` or `cid`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a business that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoLocalPackData is the data payload for Google Local Pack (seo.local_pack).
type SeoLocalPackData struct {
	// Places: Businesses in the Google local pack, in the order Google shows them. Populated whenever the provider has data for the entity.
	Places []SeoLocalPackPlace `json:"places"`
}

// SeoLocalPackPlace is a generated object type.
type SeoLocalPackPlace struct {
	// Address: The address line Google shows for the business in the pack. For a business that serves an area rather than a storefront, Google shows years in business and the city here instead.
	Address *string `json:"address,omitempty"`
	// BookingURL: Booking link Google shows for the business, when it has one. The query string carries the booking session, so it is kept.
	BookingURL *string `json:"bookingUrl,omitempty"`
	// Category: Business category Google shows, such as Coffee shop or Plumber.
	Category *string `json:"category,omitempty"`
	// Cid: Google customer id (CID) of the business listing.
	Cid *string `json:"cid,omitempty"`
	// Description: The text Google prints under the business name in the pack. Usually it is every line: the street address or years in business, opening hours, and a review quote. On some responses it is only the review quote, with the address and hours in their own fields.
	Description *string `json:"description,omitempty"`
	// DirectionsURL: Google Maps directions link to the business, with tracking query parameters removed.
	DirectionsURL *string `json:"directionsUrl,omitempty"`
	// Domain: Host name of the business website, such as www.example.com. Absent when url is a Google redirect link.
	Domain *string `json:"domain,omitempty"`
	// Hours: Opening hours text Google shows, such as Open 24 hours or Closed - Opens 7 AM.
	Hours *string `json:"hours,omitempty"`
	// Image: Thumbnail photo URL Google shows for the business.
	Image *string `json:"image,omitempty"`
	// KnowledgeGraphID: Google Knowledge Graph id of the business, such as /g/11vb1r7rlr.
	KnowledgeGraphID *string `json:"knowledgeGraphId,omitempty"`
	// Name: Business name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Business phone number, when Google shows one, as Google prints it: national format such as (512) 890-2933 or international format such as +1 512-890-2933.
	Phone *string `json:"phone,omitempty"`
	// Position: One-based position of the business in the local pack, counting only unpaid listings. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// PriceLevel: Price range Google shows for the business, such as $10-20.
	PriceLevel *string `json:"priceLevel,omitempty"`
	// RankAbsolute: Position of the business among every element of the Google results page, counting from the top.
	RankAbsolute *int64 `json:"rankAbsolute,omitempty"`
	// RankGroup: Position Google gives the business inside the local pack, counting sponsored listings, so it can be higher than position when an ad sits above it.
	RankGroup *int64 `json:"rankGroup,omitempty"`
	// Rating: Average Google star rating out of 5. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of Google reviews behind the rating. Populated whenever the provider has data for the entity.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// URL: Business website URL, when listed, with tracking query parameters removed. When Google gives the website only as its own redirect link and the link cannot be followed at request time, this is that working https://www.google.com/goto link instead.
	URL *string `json:"url,omitempty"`
}

// SeoRankedKeywordsInput is the request body for SEO Ranked Keywords (seo.ranked_keywords).
type SeoRankedKeywordsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Language code for SEO ranking metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of ranked keywords to return. 1,000 is the per-call maximum; use offset to fetch more. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for SEO ranking metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// Offset: Number of ranked keywords to skip in the chosen sort order. To fetch the next page, set offset to the previous offset plus limit, and keep the same orderBy, location, and language across pages. You are billed only for the keywords returned.
	Offset *int64 `json:"offset,omitempty"`
	// OrderBy: Sort order for the returned ranked keywords: by SERP position (ascending for best rankings first), search volume, or estimated traffic value (etv). Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target: Domain to analyze, without a protocol or leading www.
	Target string `json:"target"`
}

// SeoRankedKeywordsData is the data payload for SEO Ranked Keywords (seo.ranked_keywords).
type SeoRankedKeywordsData struct {
	// RankedKeywords: SEO ranked keyword records for the domain. Populated whenever the provider has data for the entity.
	RankedKeywords []SeoRankedKeywordsRankedKeyword `json:"rankedKeywords"`
}

// SeoRankedKeywordsRankedKeyword is a generated object type.
type SeoRankedKeywordsRankedKeyword struct {
	// Competition: Paid-search competition level for the keyword (LOW, MEDIUM, HIGH).
	Competition *string `json:"competition,omitempty"`
	// Cpc: Average paid-search cost per click in USD.
	Cpc *float64 `json:"cpc,omitempty"`
	// Description: Search-result snippet of the ranking page.
	Description *string `json:"description,omitempty"`
	// Domain: Domain of the ranking page.
	Domain *string `json:"domain,omitempty"`
	// Etv: Estimated organic search traffic for the ranking URL.
	Etv *float64 `json:"etv,omitempty"`
	// Keyword: Keyword phrase the domain ranks for. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// RankAbsolute: Absolute organic ranking position for the keyword. Populated whenever the provider has data for the entity.
	RankAbsolute int64 `json:"rankAbsolute"`
	// RankGroup: Grouped organic ranking position for the keyword. Populated whenever the provider has data for the entity.
	RankGroup *int64 `json:"rankGroup,omitempty"`
	// SearchIntent: Primary SEO search intent for the keyword.
	SearchIntent *string `json:"searchIntent,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword. Populated whenever the provider has data for the entity.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Title: Search-result title of the ranking page.
	Title *string `json:"title,omitempty"`
	// Type: SERP element type the ranking appeared as (e.g. organic, featured_snippet).
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Ranking URL for the domain.
	URL *string `json:"url,omitempty"`
}

// SeoReferringDomainsInput is the request body for SEO Referring Domains (seo.referring_domains).
type SeoReferringDomainsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeSubdomains: Count links pointing at the target's subdomains as well as the target itself.
	IncludeSubdomains *bool `json:"includeSubdomains,omitempty"`
	// Limit: Maximum number of referring domains to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Target: Domain, subdomain, or full page URL to analyze. Send a domain without a protocol or leading www.
	Target string `json:"target"`
}

// SeoReferringDomainsData is the data payload for SEO Referring Domains (seo.referring_domains).
type SeoReferringDomainsData struct {
	// ReferringDomains: Domains linking to the target. Populated whenever the provider has data for the entity.
	ReferringDomains []SeoReferringDomainsReferringDomain `json:"referringDomains"`
	// TotalCount: Total referring domains, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoReferringDomainsReferringDomain is a generated object type.
type SeoReferringDomainsReferringDomain struct {
	// Backlinks: Backlinks from this domain to the target. Populated whenever the provider has data for the entity.
	Backlinks *int64 `json:"backlinks,omitempty"`
	// BrokenBacklinks: Backlinks from this domain to target pages that no longer resolve.
	BrokenBacklinks *int64 `json:"brokenBacklinks,omitempty"`
	// BrokenPages: Target pages with an error status that this domain still links to.
	BrokenPages *int64 `json:"brokenPages,omitempty"`
	// Domain: Referring domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// FirstSeenUtc: When a link from this domain was first seen. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FirstSeenUtc *float64 `json:"firstSeenUtc,omitempty"`
	// LinksByAttribute: Count of this domain's links to the target, by rel attribute (nofollow, sponsored, ugc, noopener, and so on).
	LinksByAttribute map[string]any `json:"linksByAttribute,omitempty"`
	// LinksByCountry: Count of this domain's links to the target, by country code of the linking domain. An empty key means the country is unknown.
	LinksByCountry map[string]any `json:"linksByCountry,omitempty"`
	// LinksByPlatformType: Count of this domain's links to the target, by type of linking site (blogs, news, ecommerce, and so on).
	LinksByPlatformType map[string]any `json:"linksByPlatformType,omitempty"`
	// LinksBySemanticLocation: Count of this domain's links to the target, by the page section holding the link (article, footer, nav, and so on). An empty key means no section was detected.
	LinksBySemanticLocation map[string]any `json:"linksBySemanticLocation,omitempty"`
	// LinksByTld: Count of this domain's links to the target, by top-level domain of the linking page.
	LinksByTld map[string]any `json:"linksByTld,omitempty"`
	// LinksByType: Count of this domain's links to the target, by link type (anchor, image, redirect, canonical, alternate).
	LinksByType map[string]any `json:"linksByType,omitempty"`
	// LostUtc: When this domain's last link to the target was lost, if it was. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LostUtc *float64 `json:"lostUtc,omitempty"`
	// Rank: Authority rank of the referring domain on a 0-1000 scale. Populated whenever the provider has data for the entity.
	Rank *int64 `json:"rank,omitempty"`
	// ReferringDomains: Distinct domains linking to this referring domain.
	ReferringDomains *int64 `json:"referringDomains,omitempty"`
	// ReferringDomainsNofollow: Domains whose every link to this referring domain is nofollow.
	ReferringDomainsNofollow *int64 `json:"referringDomainsNofollow,omitempty"`
	// ReferringIPs: Distinct IP addresses among this domain's linking pages.
	ReferringIPs *int64 `json:"referringIps,omitempty"`
	// ReferringMainDomains: Distinct registrable domains linking to this referring domain.
	ReferringMainDomains *int64 `json:"referringMainDomains,omitempty"`
	// ReferringMainDomainsNofollow: Registrable domains whose every link to this referring domain is nofollow.
	ReferringMainDomainsNofollow *int64 `json:"referringMainDomainsNofollow,omitempty"`
	// ReferringPages: Pages on this domain linking to the target.
	ReferringPages *int64 `json:"referringPages,omitempty"`
	// ReferringPagesNofollow: Pages on this domain whose links to the target are all nofollow.
	ReferringPagesNofollow *int64 `json:"referringPagesNofollow,omitempty"`
	// ReferringSubnets: Distinct subnets among this domain's linking pages.
	ReferringSubnets *int64 `json:"referringSubnets,omitempty"`
	// SpamScore: Average spam score of this domain's backlinks on a 0-100 scale.
	SpamScore *int64 `json:"spamScore,omitempty"`
}

// SeoRelatedKeywordsInput is the request body for SEO Related Keywords (seo.related_keywords).
type SeoRelatedKeywordsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Depth: Depth of the related-keyword expansion (0-4). Higher depth explores a broader keyword tree; the number of returned results, and therefore the price, is still capped by limit.
	Depth *int64 `json:"depth,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Seed SEO keyword used to find related keywords.
	Keyword string `json:"keyword"`
	// Language: Language code for SEO metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of related keywords to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for SEO metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// OrderBy: Sort order for the returned related keywords: by search volume, cost per click, or keyword difficulty, ascending or descending. Omit for the default order.
	OrderBy *string `json:"orderBy,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoRelatedKeywordsData is the data payload for SEO Related Keywords (seo.related_keywords).
type SeoRelatedKeywordsData struct {
	// RelatedKeywords: SEO related keyword records. Populated whenever the provider has data for the entity.
	RelatedKeywords []SeoRelatedKeywordsRelatedKeyword `json:"relatedKeywords"`
}

// SeoRelatedKeywordsRelatedKeyword is a generated object type.
type SeoRelatedKeywordsRelatedKeyword struct {
	// BidHigh: Upper bound of the estimated paid-search top-of-page bid in USD.
	BidHigh *float64 `json:"bidHigh,omitempty"`
	// BidLow: Lower bound of the estimated paid-search top-of-page bid in USD.
	BidLow *float64 `json:"bidLow,omitempty"`
	// Competition: Paid-search competition level for the related keyword. Populated whenever the provider has data for the entity.
	Competition *string `json:"competition,omitempty"`
	// Cpc: Average paid-search cost per click in USD. Populated whenever the provider has data for the entity.
	Cpc *float64 `json:"cpc,omitempty"`
	// Depth: Related-keyword graph depth from the seed keyword. Populated whenever the provider has data for the entity.
	Depth *int64 `json:"depth,omitempty"`
	// Keyword: Related keyword phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Estimated organic ranking difficulty on a 0-100 scale. Populated whenever the provider has data for the entity.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// Keywords: Further keywords DataForSEO relates to this one.
	Keywords []string `json:"keywords,omitempty"`
	// MonthlySearches: Monthly search-volume history for the keyword.
	MonthlySearches []SeoRelatedKeywordsRelatedKeywordMonthlySearche `json:"monthlySearches,omitempty"`
	// SearchIntent: Primary SEO search intent for the related keyword. Populated whenever the provider has data for the entity.
	SearchIntent *string `json:"searchIntent,omitempty"`
	// SearchVolume: Average monthly search volume for the related keyword. Populated whenever the provider has data for the entity.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// SeoRelatedKeywordsRelatedKeywordMonthlySearche is a generated object type.
type SeoRelatedKeywordsRelatedKeywordMonthlySearche struct {
	// Month: Calendar month number for the monthly search-volume record.
	Month *int64 `json:"month,omitempty"`
	// SearchVolume: Search volume for the month.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Year: Calendar year for the monthly search-volume record.
	Year *int64 `json:"year,omitempty"`
}

// SeoSearchIntentInput is the request body for SEO Search Intent (seo.search_intent).
type SeoSearchIntentInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: SEO keywords to classify by search intent.
	Keywords []string `json:"keywords"`
	// Language: Language code of the keywords, for example en. Search intent is classified by one multilingual model, so this no longer changes the result: keywords in different languages can be classified together in one call.
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoSearchIntentData is the data payload for SEO Search Intent (seo.search_intent).
type SeoSearchIntentData struct {
	// Intents: SEO keyword search intent records. Populated whenever the provider has data for the entity.
	Intents []SeoSearchIntentIntent `json:"intents"`
}

// SeoSearchIntentIntent is a generated object type.
type SeoSearchIntentIntent struct {
	// Intent: Primary SEO search intent for the keyword. Populated whenever the provider has data for the entity.
	Intent string `json:"intent"`
	// Keyword: Keyword phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
}

// SeoSearchVolumeInput is the request body for SEO Search Volume (seo.search_volume).
type SeoSearchVolumeInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// DateFrom: Start of the historical monthly-searches window, formatted YYYY-MM-DD. Cannot be more than four years before today. Omit for the default trailing window.
	DateFrom *string `json:"dateFrom,omitempty"`
	// DateTo: End of the historical monthly-searches window, formatted YYYY-MM-DD. Omit for the default trailing window.
	DateTo *string `json:"dateTo,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: SEO keyword phrases to retrieve search-volume metrics for.
	Keywords []string `json:"keywords"`
	// Language: Language code for SEO search-volume metrics.
	Language *string `json:"language,omitempty"`
	// Location: Location code for SEO search-volume metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SearchPartners: When true, include Google search-partner network volume in the reported numbers; when false (the default), count Google search only.
	SearchPartners *bool `json:"searchPartners,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SeoSearchVolumeData is the data payload for SEO Search Volume (seo.search_volume).
type SeoSearchVolumeData struct {
	// Keywords: SEO keyword search-volume records. Populated whenever the provider has data for the entity.
	Keywords []SeoSearchVolumeKeyword `json:"keywords"`
}

// SeoSearchVolumeKeyword is a generated object type.
type SeoSearchVolumeKeyword struct {
	// BidHigh: Upper bound of the estimated paid-search top-of-page bid in USD.
	BidHigh *float64 `json:"bidHigh,omitempty"`
	// BidLow: Lower bound of the estimated paid-search top-of-page bid in USD.
	BidLow *float64 `json:"bidLow,omitempty"`
	// Competition: Paid-search competition level for the keyword. Populated whenever the provider has data for the entity.
	Competition *string `json:"competition,omitempty"`
	// CompetitionIndex: Paid-search competition index for the keyword.
	CompetitionIndex *int64 `json:"competitionIndex,omitempty"`
	// Cpc: Average paid-search cost per click in USD. Populated whenever the provider has data for the entity.
	Cpc *float64 `json:"cpc,omitempty"`
	// Keyword: Keyword phrase. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// MonthlySearches: Monthly search-volume history for the keyword.
	MonthlySearches []SeoSearchVolumeKeywordMonthlySearche `json:"monthlySearches,omitempty"`
	// SearchVolume: Average monthly search volume for the keyword. Populated whenever the provider has data for the entity.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
}

// SeoSearchVolumeKeywordMonthlySearche is a generated object type.
type SeoSearchVolumeKeywordMonthlySearche struct {
	// Month: Calendar month number for the monthly search-volume record.
	Month *int64 `json:"month,omitempty"`
	// SearchVolume: Search volume for the month.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Year: Calendar year for the monthly search-volume record.
	Year *int64 `json:"year,omitempty"`
}

// SeoTopPagesInput is the request body for SEO Top Pages (seo.top_pages).
type SeoTopPagesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Language code for search metrics.
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of pages to return. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location code for search metrics. The default is the United States.
	Location *int64 `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Status: Count rankings the page holds now, rankings it has lost, or both.
	Status *string `json:"status,omitempty"`
	// Target: Domain to analyze, without a protocol or leading www.
	Target string `json:"target"`
}

// SeoTopPagesData is the data payload for SEO Top Pages (seo.top_pages).
type SeoTopPagesData struct {
	// Pages: Pages of the domain ranked by organic search traffic. Populated whenever the provider has data for the entity.
	Pages []SeoTopPagesPage `json:"pages"`
	// TotalCount: Total ranking pages, before the limit. Populated whenever the provider has data for the entity.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// SeoTopPagesPage is a generated object type.
type SeoTopPagesPage struct {
	// OrganicDown: Organic keywords that moved down since the previous update.
	OrganicDown *int64 `json:"organicDown,omitempty"`
	// OrganicKeywords: Keywords the page ranks for in organic results. Populated whenever the provider has data for the entity.
	OrganicKeywords *int64 `json:"organicKeywords,omitempty"`
	// OrganicLost: Organic keywords no longer ranking since the previous update.
	OrganicLost *int64 `json:"organicLost,omitempty"`
	// OrganicNew: Organic keywords newly ranking since the previous update.
	OrganicNew *int64 `json:"organicNew,omitempty"`
	// OrganicPos1: Organic keywords ranking the page at positions 1.
	OrganicPos1 *int64 `json:"organicPos1,omitempty"`
	// OrganicPos11To20: Organic keywords ranking the page at positions 11-20.
	OrganicPos11To20 *int64 `json:"organicPos11To20,omitempty"`
	// OrganicPos21To30: Organic keywords ranking the page at positions 21-30.
	OrganicPos21To30 *int64 `json:"organicPos21To30,omitempty"`
	// OrganicPos2To3: Organic keywords ranking the page at positions 2-3.
	OrganicPos2To3 *int64 `json:"organicPos2To3,omitempty"`
	// OrganicPos31To40: Organic keywords ranking the page at positions 31-40.
	OrganicPos31To40 *int64 `json:"organicPos31To40,omitempty"`
	// OrganicPos41To50: Organic keywords ranking the page at positions 41-50.
	OrganicPos41To50 *int64 `json:"organicPos41To50,omitempty"`
	// OrganicPos4To10: Organic keywords ranking the page at positions 4-10.
	OrganicPos4To10 *int64 `json:"organicPos4To10,omitempty"`
	// OrganicPos51To60: Organic keywords ranking the page at positions 51-60.
	OrganicPos51To60 *int64 `json:"organicPos51To60,omitempty"`
	// OrganicPos61To70: Organic keywords ranking the page at positions 61-70.
	OrganicPos61To70 *int64 `json:"organicPos61To70,omitempty"`
	// OrganicPos71To80: Organic keywords ranking the page at positions 71-80.
	OrganicPos71To80 *int64 `json:"organicPos71To80,omitempty"`
	// OrganicPos81To90: Organic keywords ranking the page at positions 81-90.
	OrganicPos81To90 *int64 `json:"organicPos81To90,omitempty"`
	// OrganicPos91To100: Organic keywords ranking the page at positions 91-100.
	OrganicPos91To100 *int64 `json:"organicPos91To100,omitempty"`
	// OrganicTraffic: Estimated monthly organic traffic to the page. Populated whenever the provider has data for the entity.
	OrganicTraffic *float64 `json:"organicTraffic,omitempty"`
	// OrganicTrafficCostUSD: Estimated monthly cost in USD of buying the page's organic traffic as ads.
	OrganicTrafficCostUSD *float64 `json:"organicTrafficCostUsd,omitempty"`
	// OrganicUp: Organic keywords that moved up since the previous update.
	OrganicUp *int64 `json:"organicUp,omitempty"`
	// PaidDown: Paid keywords that moved down since the previous update.
	PaidDown *int64 `json:"paidDown,omitempty"`
	// PaidKeywords: Keywords the page ranks for in paid results.
	PaidKeywords *int64 `json:"paidKeywords,omitempty"`
	// PaidLost: Paid keywords no longer ranking since the previous update.
	PaidLost *int64 `json:"paidLost,omitempty"`
	// PaidNew: Paid keywords newly ranking since the previous update.
	PaidNew *int64 `json:"paidNew,omitempty"`
	// PaidPos1: Paid keywords ranking the page at positions 1.
	PaidPos1 *int64 `json:"paidPos1,omitempty"`
	// PaidPos11To20: Paid keywords ranking the page at positions 11-20.
	PaidPos11To20 *int64 `json:"paidPos11To20,omitempty"`
	// PaidPos21To30: Paid keywords ranking the page at positions 21-30.
	PaidPos21To30 *int64 `json:"paidPos21To30,omitempty"`
	// PaidPos2To3: Paid keywords ranking the page at positions 2-3.
	PaidPos2To3 *int64 `json:"paidPos2To3,omitempty"`
	// PaidPos31To40: Paid keywords ranking the page at positions 31-40.
	PaidPos31To40 *int64 `json:"paidPos31To40,omitempty"`
	// PaidPos41To50: Paid keywords ranking the page at positions 41-50.
	PaidPos41To50 *int64 `json:"paidPos41To50,omitempty"`
	// PaidPos4To10: Paid keywords ranking the page at positions 4-10.
	PaidPos4To10 *int64 `json:"paidPos4To10,omitempty"`
	// PaidPos51To60: Paid keywords ranking the page at positions 51-60.
	PaidPos51To60 *int64 `json:"paidPos51To60,omitempty"`
	// PaidPos61To70: Paid keywords ranking the page at positions 61-70.
	PaidPos61To70 *int64 `json:"paidPos61To70,omitempty"`
	// PaidPos71To80: Paid keywords ranking the page at positions 71-80.
	PaidPos71To80 *int64 `json:"paidPos71To80,omitempty"`
	// PaidPos81To90: Paid keywords ranking the page at positions 81-90.
	PaidPos81To90 *int64 `json:"paidPos81To90,omitempty"`
	// PaidPos91To100: Paid keywords ranking the page at positions 91-100.
	PaidPos91To100 *int64 `json:"paidPos91To100,omitempty"`
	// PaidTraffic: Estimated monthly paid traffic to the page.
	PaidTraffic *float64 `json:"paidTraffic,omitempty"`
	// PaidTrafficCostUSD: Estimated monthly cost in USD of buying the page's paid traffic as ads.
	PaidTrafficCostUSD *float64 `json:"paidTrafficCostUsd,omitempty"`
	// PaidUp: Paid keywords that moved up since the previous update.
	PaidUp *int64 `json:"paidUp,omitempty"`
	// URL: Page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// SEONamespace exposes typed methods for the seo platform.
type SEONamespace struct {
	client *Client
}

// BacklinkAnchors calls SEO Backlink Anchors (slug "seo.backlink_anchors").
//
// Get AnyAPI SEO anchor texts of the backlinks pointing at a domain or URL, each with backlink and referring domain counts, authority rank, and spam score as normalized JSON.
func (n *SEONamespace) BacklinkAnchors(ctx context.Context, input SeoBacklinkAnchorsInput, opts ...RequestOption) (*RunResult[SeoBacklinkAnchorsData], error) {
	return runTyped[SeoBacklinkAnchorsData](ctx, n.client, "seo.backlink_anchors", input, opts...)
}

// BacklinkCompetitors calls SEO Backlink Competitors (slug "seo.backlink_competitors").
//
// Find the domains that share the most backlinks with a domain or URL, each with its authority rank and shared backlink count as normalized JSON.
func (n *SEONamespace) BacklinkCompetitors(ctx context.Context, input SeoBacklinkCompetitorsInput, opts ...RequestOption) (*RunResult[SeoBacklinkCompetitorsData], error) {
	return runTyped[SeoBacklinkCompetitorsData](ctx, n.client, "seo.backlink_competitors", input, opts...)
}

// Backlinks calls SEO Backlinks (slug "seo.backlinks").
//
// Get AnyAPI SEO backlinks for a domain or URL, each with the linking page, anchor text, dofollow flag, authority rank, spam score, and first and last seen dates as normalized JSON.
func (n *SEONamespace) Backlinks(ctx context.Context, input SeoBacklinksInput, opts ...RequestOption) (*RunResult[SeoBacklinksData], error) {
	return runTyped[SeoBacklinksData](ctx, n.client, "seo.backlinks", input, opts...)
}

// BacklinksSummary calls SEO Backlinks Summary (slug "seo.backlinks_summary").
//
// Get AnyAPI SEO backlink profile totals for a domain or URL: backlinks, referring domains, authority rank, spam score, and broken links as normalized JSON.
func (n *SEONamespace) BacklinksSummary(ctx context.Context, input SeoBacklinksSummaryInput, opts ...RequestOption) (*RunResult[SeoBacklinksSummaryData], error) {
	return runTyped[SeoBacklinksSummaryData](ctx, n.client, "seo.backlinks_summary", input, opts...)
}

// CompetitorsDomain calls SEO Competitor Domains (slug "seo.competitors_domain").
//
// Get AnyAPI SEO competitor domains for a target domain with shared keyword counts and organic metrics as normalized JSON.
func (n *SEONamespace) CompetitorsDomain(ctx context.Context, input SeoCompetitorsDomainInput, opts ...RequestOption) (*RunResult[SeoCompetitorsDomainData], error) {
	return runTyped[SeoCompetitorsDomainData](ctx, n.client, "seo.competitors_domain", input, opts...)
}

// DomainIntersection calls SEO Domain Intersection (slug "seo.domain_intersection").
//
// Get AnyAPI SEO keyword overlap for two domains with each domain's rankings, URLs, volume, CPC, and difficulty as normalized JSON.
func (n *SEONamespace) DomainIntersection(ctx context.Context, input SeoDomainIntersectionInput, opts ...RequestOption) (*RunResult[SeoDomainIntersectionData], error) {
	return runTyped[SeoDomainIntersectionData](ctx, n.client, "seo.domain_intersection", input, opts...)
}

// DomainPages calls SEO Domain Pages (slug "seo.domain_pages").
//
// Get AnyAPI SEO pages of a domain with their backlink profile (rank, backlinks, referring domains) and on-page data (title, headings, word count, status, technologies) as normalized JSON.
func (n *SEONamespace) DomainPages(ctx context.Context, input SeoDomainPagesInput, opts ...RequestOption) (*RunResult[SeoDomainPagesData], error) {
	return runTyped[SeoDomainPagesData](ctx, n.client, "seo.domain_pages", input, opts...)
}

// DomainRankOverview calls SEO Domain Rank Overview (slug "seo.domain_rank_overview").
//
// Get AnyAPI SEO domain ranking, organic traffic, and paid traffic metrics as normalized JSON.
func (n *SEONamespace) DomainRankOverview(ctx context.Context, input SeoDomainRankOverviewInput, opts ...RequestOption) (*RunResult[SeoDomainRankOverviewData], error) {
	return runTyped[SeoDomainRankOverviewData](ctx, n.client, "seo.domain_rank_overview", input, opts...)
}

// DomainTechnologies calls SEO Domain Technologies (slug "seo.domain_technologies").
//
// Detect the technology stack a website runs: CMS, analytics, marketing, hosting, and security, plus contacts and social profiles as normalized JSON.
func (n *SEONamespace) DomainTechnologies(ctx context.Context, input SeoDomainTechnologiesInput, opts ...RequestOption) (*RunResult[SeoDomainTechnologiesData], error) {
	return runTyped[SeoDomainTechnologiesData](ctx, n.client, "seo.domain_technologies", input, opts...)
}

// DomainsByTechnology calls SEO Domains By Technology (slug "seo.domains_by_technology").
//
// Find websites running a given technology, category, or on-page term: domain, rank, detected stack, contacts, and social profiles as normalized JSON.
func (n *SEONamespace) DomainsByTechnology(ctx context.Context, input SeoDomainsByTechnologyInput, opts ...RequestOption) (*RunResult[SeoDomainsByTechnologyData], error) {
	return runTyped[SeoDomainsByTechnologyData](ctx, n.client, "seo.domains_by_technology", input, opts...)
}

// IterDomainsByTechnology iterates items across pages for SEO Domains By Technology (slug "seo.domains_by_technology").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Find websites running a given technology, category, or on-page term: domain, rank, detected stack, contacts, and social profiles as normalized JSON.
func (n *SEONamespace) IterDomainsByTechnology(ctx context.Context, input SeoDomainsByTechnologyInput, opts ...RequestOption) *Paginator[SeoDomainsByTechnologyDomain, SeoDomainsByTechnologyData] {
	return newPaginator[SeoDomainsByTechnologyDomain, SeoDomainsByTechnologyData](n.client, "seo.domains_by_technology", input, "domains", "nextCursor", opts...)
}

// KeywordDifficulty calls SEO Keyword Difficulty (slug "seo.keyword_difficulty").
//
// Get AnyAPI SEO keyword difficulty scores for one or more keywords as normalized JSON.
func (n *SEONamespace) KeywordDifficulty(ctx context.Context, input SeoKeywordDifficultyInput, opts ...RequestOption) (*RunResult[SeoKeywordDifficultyData], error) {
	return runTyped[SeoKeywordDifficultyData](ctx, n.client, "seo.keyword_difficulty", input, opts...)
}

// KeywordIdeas calls SEO Keyword Ideas (slug "seo.keyword_ideas").
//
// Find AnyAPI SEO keyword ideas from seed terms with volume, CPC, competition, difficulty, and intent as normalized JSON. Ideas are broad: they come from the product and service categories of the seeds, so many will not contain the seed words. For ideas that contain the seed phrase use seo.keyword_suggestions with exactMatch set to true; for Google's related searches use seo.related_keywords.
func (n *SEONamespace) KeywordIdeas(ctx context.Context, input SeoKeywordIdeasInput, opts ...RequestOption) (*RunResult[SeoKeywordIdeasData], error) {
	return runTyped[SeoKeywordIdeasData](ctx, n.client, "seo.keyword_ideas", input, opts...)
}

// KeywordOverview calls SEO Keyword Overview (slug "seo.keyword_overview").
//
// Get AnyAPI SEO keyword metrics including search volume, CPC, competition, difficulty, and search intent as normalized JSON.
func (n *SEONamespace) KeywordOverview(ctx context.Context, input SeoKeywordOverviewInput, opts ...RequestOption) (*RunResult[SeoKeywordOverviewData], error) {
	return runTyped[SeoKeywordOverviewData](ctx, n.client, "seo.keyword_overview", input, opts...)
}

// KeywordSuggestions calls SEO Keyword Suggestions (slug "seo.keyword_suggestions").
//
// Find AnyAPI SEO keyword suggestions from a seed term with volume, CPC, competition, difficulty, and intent as normalized JSON.
func (n *SEONamespace) KeywordSuggestions(ctx context.Context, input SeoKeywordSuggestionsInput, opts ...RequestOption) (*RunResult[SeoKeywordSuggestionsData], error) {
	return runTyped[SeoKeywordSuggestionsData](ctx, n.client, "seo.keyword_suggestions", input, opts...)
}

// LlmMentions calls SEO LLM Mentions (slug "seo.llm_mentions").
//
// Find AI answers that mention a domain or keyword, or cite a page or a whole site section, from Google AI Overviews or ChatGPT, each with the question asked, the answer, its cited sources, and AI search volume as normalized JSON.
func (n *SEONamespace) LlmMentions(ctx context.Context, input SeoLlmMentionsInput, opts ...RequestOption) (*RunResult[SeoLlmMentionsData], error) {
	return runTyped[SeoLlmMentionsData](ctx, n.client, "seo.llm_mentions", input, opts...)
}

// LlmTopBrands calls SEO LLM Top Brands (slug "seo.llm_top_brands").
//
// Rank the brands ChatGPT names most often in answers about a keyword, a domain, a page, or a whole site section, each with mention count, AI search volume, and the sources and categories behind them as normalized JSON.
func (n *SEONamespace) LlmTopBrands(ctx context.Context, input SeoLlmTopBrandsInput, opts ...RequestOption) (*RunResult[SeoLlmTopBrandsData], error) {
	return runTyped[SeoLlmTopBrandsData](ctx, n.client, "seo.llm_top_brands", input, opts...)
}

// LlmTopDomains calls SEO LLM Top Domains (slug "seo.llm_top_domains").
//
// Rank the domains Google AI Overviews and ChatGPT cite most often in answers about a keyword, a domain, a page, or a whole site section, each with mention count, AI search volume, and breakdowns by platform, location, and co-cited sources as normalized JSON.
func (n *SEONamespace) LlmTopDomains(ctx context.Context, input SeoLlmTopDomainsInput, opts ...RequestOption) (*RunResult[SeoLlmTopDomainsData], error) {
	return runTyped[SeoLlmTopDomainsData](ctx, n.client, "seo.llm_top_domains", input, opts...)
}

// LlmTopPages calls SEO LLM Top Pages (slug "seo.llm_top_pages").
//
// Rank the pages Google AI Overviews and ChatGPT cite most often in answers about a keyword, a domain, a page, or a whole site section, each with mention count, AI search volume, and breakdowns by platform, location, and co-cited sources as normalized JSON.
func (n *SEONamespace) LlmTopPages(ctx context.Context, input SeoLlmTopPagesInput, opts ...RequestOption) (*RunResult[SeoLlmTopPagesData], error) {
	return runTyped[SeoLlmTopPagesData](ctx, n.client, "seo.llm_top_pages", input, opts...)
}

// LocalPack calls Google Local Pack (slug "seo.local_pack").
//
// Get the Google local pack for a keyword in a city: the short list of businesses Google shows in the map box on its normal search results page, in pack order, with rating, review count, address, category, opening hours, phone, website, booking link, and Google listing ids. Sponsored listings are left out. For the full Google Maps results list, use maps.search.
func (n *SEONamespace) LocalPack(ctx context.Context, input SeoLocalPackInput, opts ...RequestOption) (*RunResult[SeoLocalPackData], error) {
	return runTyped[SeoLocalPackData](ctx, n.client, "seo.local_pack", input, opts...)
}

// RankedKeywords calls SEO Ranked Keywords (slug "seo.ranked_keywords").
//
// Get AnyAPI SEO ranked keywords for a domain with rankings, traffic estimates, volume, CPC, difficulty, and intent as normalized JSON. One call returns up to 1,000 keywords; use offset to page further.
func (n *SEONamespace) RankedKeywords(ctx context.Context, input SeoRankedKeywordsInput, opts ...RequestOption) (*RunResult[SeoRankedKeywordsData], error) {
	return runTyped[SeoRankedKeywordsData](ctx, n.client, "seo.ranked_keywords", input, opts...)
}

// ReferringDomains calls SEO Referring Domains (slug "seo.referring_domains").
//
// Get AnyAPI SEO referring domains for a domain or URL, each with its backlink count, authority rank, spam score, and first seen date as normalized JSON.
func (n *SEONamespace) ReferringDomains(ctx context.Context, input SeoReferringDomainsInput, opts ...RequestOption) (*RunResult[SeoReferringDomainsData], error) {
	return runTyped[SeoReferringDomainsData](ctx, n.client, "seo.referring_domains", input, opts...)
}

// RelatedKeywords calls SEO Related Keywords (slug "seo.related_keywords").
//
// Find AnyAPI SEO related keywords from a seed term with volume, CPC, competition, difficulty, and intent as normalized JSON.
func (n *SEONamespace) RelatedKeywords(ctx context.Context, input SeoRelatedKeywordsInput, opts ...RequestOption) (*RunResult[SeoRelatedKeywordsData], error) {
	return runTyped[SeoRelatedKeywordsData](ctx, n.client, "seo.related_keywords", input, opts...)
}

// SearchIntent calls SEO Search Intent (slug "seo.search_intent").
//
// Classify AnyAPI SEO keyword search intent as normalized JSON.
func (n *SEONamespace) SearchIntent(ctx context.Context, input SeoSearchIntentInput, opts ...RequestOption) (*RunResult[SeoSearchIntentData], error) {
	return runTyped[SeoSearchIntentData](ctx, n.client, "seo.search_intent", input, opts...)
}

// SearchVolume calls SEO Search Volume (slug "seo.search_volume").
//
// Get AnyAPI SEO keyword search volume, CPC, competition, bid estimates, and monthly history as normalized JSON.
func (n *SEONamespace) SearchVolume(ctx context.Context, input SeoSearchVolumeInput, opts ...RequestOption) (*RunResult[SeoSearchVolumeData], error) {
	return runTyped[SeoSearchVolumeData](ctx, n.client, "seo.search_volume", input, opts...)
}

// TopPages calls SEO Top Pages (slug "seo.top_pages").
//
// Get AnyAPI SEO top pages of a domain by organic search, each with ranking keyword counts, estimated traffic and its ad value, and position distribution as normalized JSON.
func (n *SEONamespace) TopPages(ctx context.Context, input SeoTopPagesInput, opts ...RequestOption) (*RunResult[SeoTopPagesData], error) {
	return runTyped[SeoTopPagesData](ctx, n.client, "seo.top_pages", input, opts...)
}
