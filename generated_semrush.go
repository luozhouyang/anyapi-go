// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SemrushKeywordsInput is the request body for Semrush Keyword Research (semrush.keywords).
type SemrushKeywordsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Database: Two-letter Semrush regional database that scopes the metrics (e.g. us, uk, de).
	Database *string `json:"database,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: The search term to research (e.g. "best running shoes").
	Keyword string `json:"keyword"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SemrushKeywordsData is the data payload for Semrush Keyword Research (semrush.keywords).
type SemrushKeywordsData struct {
	// Items: Keyword-research records: search volume, CPC, competition, keyword difficulty, plus related keywords and question keywords for the researched term. Populated whenever the provider has data for the entity.
	Items []SemrushKeywordsItem `json:"items"`
}

// SemrushKeywordsItem is a generated object type.
type SemrushKeywordsItem struct {
	// Competition: Paid-search competition density, 0 to 1, or null when Semrush has no data for the keyword.
	Competition *float64 `json:"competition,omitempty"`
	// CpcUSD: Average cost per click in USD, or null when Semrush has no data for the keyword.
	CpcUSD *float64 `json:"cpcUsd,omitempty"`
	// Database: Two-letter Semrush regional database the metrics are scoped to.
	Database *string `json:"database,omitempty"`
	// Intents: Search-intent labels for the keyword (e.g. commercial, informational). Populated whenever the provider has data for the entity.
	Intents []string `json:"intents,omitempty"`
	// Keyword: The researched search term. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Semrush Keyword Difficulty, 0 to 100, or null when Semrush has no data for the keyword.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// OrganicResultsCount: Number of organic results Google returns for the keyword, or null when Semrush has no data for the keyword.
	OrganicResultsCount *int64 `json:"organicResultsCount,omitempty"`
	// Questions: Question-phrased keyword variations with their own volume and difficulty. Populated whenever the provider has data for the entity.
	Questions []SemrushKeywordsItemQuestion `json:"questions,omitempty"`
	// ReferringDomainsMedian: Median number of referring domains across the ranking pages, or null when Semrush has no data for the keyword.
	ReferringDomainsMedian *int64 `json:"referringDomainsMedian,omitempty"`
	// RelatedKeywords: Related keyword suggestions with their own volume and difficulty. Populated whenever the provider has data for the entity.
	RelatedKeywords []SemrushKeywordsItemRelatedKeyword `json:"relatedKeywords,omitempty"`
	// SearchVolume: Average monthly search volume in the selected database, or null when Semrush has no data for the keyword.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
}

// SemrushKeywordsItemQuestion is a generated object type.
type SemrushKeywordsItemQuestion struct {
	// Keyword: The question keyword.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Semrush Keyword Difficulty for the question keyword, 0 to 100, or null when Semrush has no data for the keyword.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// SearchVolume: Average monthly search volume for the question keyword, or null when Semrush has no data for the keyword.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
}

// SemrushKeywordsItemRelatedKeyword is a generated object type.
type SemrushKeywordsItemRelatedKeyword struct {
	// Keyword: The related keyword.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Semrush Keyword Difficulty for the related keyword, 0 to 100, or null when Semrush has no data for the keyword.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// SearchVolume: Average monthly search volume for the related keyword, or null when Semrush has no data for the keyword.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
}

// SemrushOverviewInput is the request body for Semrush Domain Overview (semrush.overview).
type SemrushOverviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Database: Two-letter Semrush regional database that scopes the metrics (e.g. us, uk, de).
	Database *string `json:"database,omitempty"`
	// Domain: The domain to analyze (e.g. ahrefs.com).
	Domain string `json:"domain"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeMoz: Add Moz Domain Authority and Spam Score to the response.
	IncludeMoz *bool `json:"includeMoz,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SemrushOverviewData is the data payload for Semrush Domain Overview (semrush.overview).
type SemrushOverviewData struct {
	// Items: Domain overview records: Authority Score, organic and paid traffic, keyword and backlink counts, top country, and the domain's top organic keywords. Populated whenever the provider has data for the entity.
	Items []SemrushOverviewItem `json:"items"`
}

// SemrushOverviewItem is a generated object type.
type SemrushOverviewItem struct {
	// AiVisibility: Semrush AI visibility metric for the domain.
	AiVisibility *int64 `json:"aiVisibility,omitempty"`
	// AuthorityScore: Semrush Authority Score, 0-100.
	AuthorityScore *int64 `json:"authorityScore,omitempty"`
	// Backlinks: Total number of backlinks pointing at the domain.
	Backlinks *int64 `json:"backlinks,omitempty"`
	// Database: Two-letter Semrush regional database the metrics are scoped to.
	Database *string `json:"database,omitempty"`
	// Domain: The analyzed domain. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// FollowBacklinks: Number of dofollow backlinks.
	FollowBacklinks *int64 `json:"followBacklinks,omitempty"`
	// MozDomainAuthority: Moz Domain Authority, 0-100, or null when includeMoz is false or Moz has no data for the domain.
	MozDomainAuthority *int64 `json:"mozDomainAuthority,omitempty"`
	// MozSpamScore: Moz Spam Score as a percentage string, or null when includeMoz is false or Moz has no data for the domain.
	MozSpamScore *string `json:"mozSpamScore,omitempty"`
	// NofollowBacklinks: Number of nofollow backlinks.
	NofollowBacklinks *int64 `json:"nofollowBacklinks,omitempty"`
	// OrganicKeywords: Number of keywords the domain ranks for organically.
	OrganicKeywords *int64 `json:"organicKeywords,omitempty"`
	// OrganicTraffic: Estimated monthly organic search traffic.
	OrganicTraffic *int64 `json:"organicTraffic,omitempty"`
	// OrganicTrafficCostUSD: Estimated USD value of the organic traffic.
	OrganicTrafficCostUSD *float64 `json:"organicTrafficCostUsd,omitempty"`
	// PaidKeywords: Number of keywords the domain bids on.
	PaidKeywords *int64 `json:"paidKeywords,omitempty"`
	// PaidTraffic: Estimated monthly paid search traffic.
	PaidTraffic *int64 `json:"paidTraffic,omitempty"`
	// PaidTrafficCostUSD: Estimated USD value of the paid traffic.
	PaidTrafficCostUSD *float64 `json:"paidTrafficCostUsd,omitempty"`
	// ReferringDomains: Number of unique domains linking to the domain.
	ReferringDomains *int64 `json:"referringDomains,omitempty"`
	// TopCountry: Two-letter code of the country sending the most traffic.
	TopCountry *string `json:"topCountry,omitempty"`
	// TopCountryTraffic: Estimated monthly traffic from the top country.
	TopCountryTraffic *int64 `json:"topCountryTraffic,omitempty"`
	// TopKeywords: The domain's top organic keywords with position, volume, and value. Populated whenever the provider has data for the entity.
	TopKeywords []SemrushOverviewItemTopKeyword `json:"topKeywords,omitempty"`
	// TotalTraffic: Estimated total monthly traffic across organic and paid.
	TotalTraffic *int64 `json:"totalTraffic,omitempty"`
}

// SemrushOverviewItemTopKeyword is a generated object type.
type SemrushOverviewItemTopKeyword struct {
	// CpcUSD: Average cost per click in USD.
	CpcUSD *float64 `json:"cpcUsd,omitempty"`
	// Intents: Search intents associated with the keyword.
	Intents []string `json:"intents,omitempty"`
	// Keyword: The organic keyword.
	Keyword string `json:"keyword"`
	// KeywordDifficulty: Semrush Keyword Difficulty, 0-100.
	KeywordDifficulty *int64 `json:"keywordDifficulty,omitempty"`
	// Position: Current SERP position for this keyword.
	Position *int64 `json:"position,omitempty"`
	// SearchVolume: Monthly search volume for this keyword.
	SearchVolume *int64 `json:"searchVolume,omitempty"`
	// Traffic: Estimated monthly traffic this keyword drives to the domain.
	Traffic *int64 `json:"traffic,omitempty"`
	// URL: The ranking URL on the domain.
	URL *string `json:"url,omitempty"`
}

// SemrushNamespace exposes typed methods for the semrush platform.
type SemrushNamespace struct {
	client *Client
}

// Keywords calls Semrush Keyword Research (slug "semrush.keywords").
//
// Semrush keyword research for any term: monthly search volume, CPC, competition, keyword difficulty, plus related keywords and question keywords.
func (n *SemrushNamespace) Keywords(ctx context.Context, input SemrushKeywordsInput, opts ...RequestOption) (*RunResult[SemrushKeywordsData], error) {
	return runTyped[SemrushKeywordsData](ctx, n.client, "semrush.keywords", input, opts...)
}

// Overview calls Semrush Domain Overview (slug "semrush.overview").
//
// a Semrush SEO overview for any domain: Authority Score, organic and paid traffic, keyword and backlink counts, top country, and the domain's top organic keywords.
func (n *SemrushNamespace) Overview(ctx context.Context, input SemrushOverviewInput, opts ...RequestOption) (*RunResult[SemrushOverviewData], error) {
	return runTyped[SemrushOverviewData](ctx, n.client, "semrush.overview", input, opts...)
}
