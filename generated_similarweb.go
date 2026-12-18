// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SimilarwebOverviewInput is the request body for Similarweb Website Traffic (similarweb.overview).
type SimilarwebOverviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: The website's domain, without a scheme or path (e.g. stripe.com).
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

// SimilarwebOverviewData is the data payload for Similarweb Website Traffic (similarweb.overview).
type SimilarwebOverviewData struct {
	// AvgVisitDurationSeconds: Average visit duration in seconds.
	AvgVisitDurationSeconds *float64 `json:"avgVisitDurationSeconds"`
	// BounceRate: Share of visits that leave after one page, as a fraction from 0 to 1.
	BounceRate *float64 `json:"bounceRate"`
	// Category: Similarweb's category slug for the website (e.g. finance, news_and_media).
	Category *string `json:"category"`
	// CategoryRank: Rank by traffic within the website's category. Null for websites too small to rank.
	CategoryRank *int64 `json:"categoryRank"`
	// CountryCode: Two-letter code of the country countryRank is measured in, the website's top country.
	CountryCode *string `json:"countryCode"`
	// CountryRank: Rank by traffic within countryCode. Null for websites too small to rank.
	CountryRank *int64 `json:"countryRank"`
	// Description: The website's meta description as Similarweb records it.
	Description *string `json:"description"`
	// Domain: The website's domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// GlobalRank: Similarweb global rank by traffic. Null for websites too small to rank. Populated whenever the provider has data for the entity.
	GlobalRank *int64 `json:"globalRank"`
	// Image: Screenshot of the website's homepage.
	Image *string `json:"image"`
	// MonthlyVisits: Estimated total visits in the snapshot month. Populated whenever the provider has data for the entity.
	MonthlyVisits *int64 `json:"monthlyVisits"`
	// PagesPerVisit: Average pages viewed per visit.
	PagesPerVisit *float64 `json:"pagesPerVisit"`
	// SnapshotUtc: The month the traffic figures describe: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	SnapshotUtc *float64 `json:"snapshotUtc"`
	// Title: The website's page title as Similarweb records it.
	Title *string `json:"title"`
	// TopCountries: Countries sending the most visits, up to five, largest first. Populated whenever the provider has data for the entity.
	TopCountries []SimilarwebOverviewTopCountrie `json:"topCountries"`
	// TopKeywords: Search keywords sending the most visits, up to five. Populated whenever the provider has data for the entity.
	TopKeywords []SimilarwebOverviewTopKeyword `json:"topKeywords"`
	// TrafficSources: Where the website's visits come from. Each value is a fraction from 0 to 1 of all visits. Populated whenever the provider has data for the entity.
	TrafficSources SimilarwebOverviewDataTrafficSources `json:"trafficSources"`
	// VisitsHistory: Estimated monthly visits for recent months, oldest first. Populated whenever the provider has data for the entity.
	VisitsHistory []SimilarwebOverviewVisitsHistory `json:"visitsHistory"`
}

// SimilarwebOverviewTopCountrie is a generated object type.
type SimilarwebOverviewTopCountrie struct {
	// CountryCode: Two-letter country code.
	CountryCode string `json:"countryCode"`
	// CountryName: Country name in English.
	CountryName *string `json:"countryName,omitempty"`
	// Share: Share of the website's visits, as a fraction from 0 to 1 (0.25 means 25%).
	Share *float64 `json:"share,omitempty"`
}

// SimilarwebOverviewTopKeyword is a generated object type.
type SimilarwebOverviewTopKeyword struct {
	// CpcUSD: Average cost per click in USD. Null when Similarweb has no figure.
	CpcUSD *float64 `json:"cpcUsd,omitempty"`
	// EstimatedValue: Similarweb's estimated value of the keyword to this website, as Similarweb publishes it.
	EstimatedValue *float64 `json:"estimatedValue,omitempty"`
	// Keyword: The search keyword.
	Keyword string `json:"keyword"`
	// SearchVolume: Monthly search volume for the keyword.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
}

// SimilarwebOverviewDataTrafficSources is a generated object type.
//
// Where the website's visits come from. Each value is a fraction from 0 to 1 of all visits. Populated whenever the provider has data for the entity.
type SimilarwebOverviewDataTrafficSources struct {
	// Affiliate: Share of visits that arrive from affiliate and paid referral links, as a fraction from 0 to 1 (0.25 means 25%).
	Affiliate *float64 `json:"affiliate,omitempty"`
	// Direct: Share of visits that arrive from typing the address or bookmarks, as a fraction from 0 to 1 (0.25 means 25%).
	Direct *float64 `json:"direct,omitempty"`
	// DisplayAds: Share of visits that arrive from display ads, as a fraction from 0 to 1 (0.25 means 25%).
	DisplayAds *float64 `json:"displayAds,omitempty"`
	// GenAi: Share of visits that arrive from AI chatbots such as ChatGPT, as a fraction from 0 to 1 (0.25 means 25%).
	GenAi *float64 `json:"genAi,omitempty"`
	// Mail: Share of visits that arrive from email, as a fraction from 0 to 1 (0.25 means 25%).
	Mail *float64 `json:"mail,omitempty"`
	// Referrals: Share of visits that arrive from links on other websites, as a fraction from 0 to 1 (0.25 means 25%).
	Referrals *float64 `json:"referrals,omitempty"`
	// SearchOrganic: Share of visits that arrive from unpaid search results, as a fraction from 0 to 1 (0.25 means 25%).
	SearchOrganic *float64 `json:"searchOrganic,omitempty"`
	// SearchPaid: Share of visits that arrive from paid search ads, as a fraction from 0 to 1 (0.25 means 25%).
	SearchPaid *float64 `json:"searchPaid,omitempty"`
	// SocialOrganic: Share of visits that arrive from unpaid social media, as a fraction from 0 to 1 (0.25 means 25%).
	SocialOrganic *float64 `json:"socialOrganic,omitempty"`
	// SocialPaid: Share of visits that arrive from paid social media ads, as a fraction from 0 to 1 (0.25 means 25%).
	SocialPaid *float64 `json:"socialPaid,omitempty"`
}

// SimilarwebOverviewVisitsHistory is a generated object type.
type SimilarwebOverviewVisitsHistory struct {
	// MonthUtc: First day of the month: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	MonthUtc float64 `json:"monthUtc"`
	// Visits: Estimated visits in that month.
	Visits *int64 `json:"visits,omitempty"`
}

// SimilarwebSimilarSitesInput is the request body for Similarweb Similar Sites (similarweb.similar_sites).
type SimilarwebSimilarSitesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: The website's domain, without a scheme or path (e.g. stripe.com).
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

// SimilarwebSimilarSitesData is the data payload for Similarweb Similar Sites (similarweb.similar_sites).
type SimilarwebSimilarSitesData struct {
	// Category: Similarweb category of the website (e.g. Finance).
	Category *string `json:"category"`
	// Description: The website's meta description as Similarweb records it.
	Description *string `json:"description"`
	// Domain: The website's domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Sites: Websites most similar to this one, up to 20, most similar first. Populated whenever the provider has data for the entity.
	Sites []SimilarwebSimilarSitesSite `json:"sites"`
	// Tags: Topic tags Similarweb assigns the website.
	Tags []string `json:"tags"`
	// Title: The website's page title as Similarweb records it.
	Title *string `json:"title"`
	// TotalVisits: Estimated monthly visits to the website.
	TotalVisits *int64 `json:"totalVisits"`
}

// SimilarwebSimilarSitesSite is a generated object type.
type SimilarwebSimilarSitesSite struct {
	// Category: Similarweb category path of the similar website (e.g. Finance/Banking_Credit_and_Lending).
	Category *string `json:"category,omitempty"`
	// Description: The similar website's meta description.
	Description *string `json:"description,omitempty"`
	// Domain: The similar website's domain.
	Domain string `json:"domain"`
	// Image: Screenshot of the similar website's homepage.
	Image *string `json:"image,omitempty"`
	// SimilarityRank: Position in the similarity list, 1 being most similar.
	SimilarityRank *int64 `json:"similarityRank,omitempty"`
	// SimilarityScore: Similarweb's similarity score from 0 to 1, higher meaning more similar.
	SimilarityScore *float64 `json:"similarityScore,omitempty"`
	// TopCountryRank: The similar website's traffic rank in its own top country.
	TopCountryRank *int64 `json:"topCountryRank,omitempty"`
	// TotalVisits: Estimated monthly visits to the similar website.
	TotalVisits *int64 `json:"totalVisits,omitempty"`
}

// SimilarwebNamespace exposes typed methods for the similarweb platform.
type SimilarwebNamespace struct {
	client *Client
}

// Overview calls Similarweb Website Traffic (slug "similarweb.overview").
//
// Get the Similarweb traffic overview for any website: estimated monthly visits and a three-month history, global, country, and category rank, bounce rate, pages per visit, visit duration, traffic sources including AI chatbots, top countries, and top search keywords - as normalized JSON.
func (n *SimilarwebNamespace) Overview(ctx context.Context, input SimilarwebOverviewInput, opts ...RequestOption) (*RunResult[SimilarwebOverviewData], error) {
	return runTyped[SimilarwebOverviewData](ctx, n.client, "similarweb.overview", input, opts...)
}

// SimilarSites calls Similarweb Similar Sites (slug "similarweb.similar_sites").
//
// Find the websites Similarweb ranks as most similar to any website: up to 20 competitor and alternative sites in similarity order, each with its similarity score, category, top-country rank, estimated monthly visits, and description - as normalized JSON.
func (n *SimilarwebNamespace) SimilarSites(ctx context.Context, input SimilarwebSimilarSitesInput, opts ...RequestOption) (*RunResult[SimilarwebSimilarSitesData], error) {
	return runTyped[SimilarwebSimilarSitesData](ctx, n.client, "similarweb.similar_sites", input, opts...)
}
