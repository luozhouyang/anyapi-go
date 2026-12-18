// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TechnographicsTheirstackInput is the request body for Technographics - TheirStack (technographics.theirstack).
type TechnographicsTheirstackInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Only return companies that match this domain exactly. It accepts full urls (https://www.google.com/) and emails (john.polo@gmail.com).
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyID: Only return companies that match this TheirStack Company ID exactly. This ID is temporary and internal and will change in the future and become stable. Until then, it is only meant to be used internally by our UI (app.theirstack.com). For deduplication logic, use company_domain or company_linkedin_url instead.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyKeywordSlugOr: Return companies that have mentioned any of these keywords (technologies or buying intent topics) in their jobs. Case sensitive. Pass slugs. Check out all keywords at GET /v0/catalog/keywords
	CompanyKeywordSlugOr []string `json:"companyKeywordSlugOr,omitempty"`
	// CompanyLinkedinURL: Return companies whose LinkedIn URL matches this URL exactly.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Only return companies that match this name exactly, case-sensitively.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyNameOr: Only return companies that match these names exactly, case-sensitively. Deprecated, use the `company_name` filter instead.
	CompanyNameOr []string `json:"companyNameOr,omitempty"`
	// CompanyTechnologySlugOr: Return companies that have mentioned any of these keywords (technologies or buying intent topics) in their jobs. Case sensitive. Pass slugs. Check out all keywords at GET /v0/catalog/keywords
	CompanyTechnologySlugOr []string `json:"companyTechnologySlugOr,omitempty"`
	// ConfidenceOr: Returns technologies with any of these confidence values that the companies use them. Available values: "high", "medium", "low"
	ConfidenceOr []string `json:"confidenceOr,omitempty"`
	// FirstDateFoundGte: Only return technologies where the first time they were found was after or on this date. Format: "YYYY-MM-DD"
	FirstDateFoundGte *string `json:"firstDateFoundGte,omitempty"`
	// FirstDateFoundLte: Only return technologies where the first time they were found was before or on this date. Format: "YYYY-MM-DD"
	FirstDateFoundLte *string `json:"firstDateFoundLte,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeTotalResults: When enabled, calculates and returns `total_results` and `total_companies` fields in the response. WARNING: This significantly slows down responses as it requires reading the entire dataset. Recommended usage: enable only for the initial request to get totals, then disable for subsequent pagination requests.
	IncludeTotalResults *bool `json:"includeTotalResults,omitempty"`
	// KeywordCategorySlugOr: Return companies that have mentioned any keyword from any of these categories in their jobs. Case sensitive. Pass slugs. Check out all keyword categories at GET /v0/catalog/keywords/categories
	KeywordCategorySlugOr []string `json:"keywordCategorySlugOr,omitempty"`
	// KeywordParentCategorySlugOr: Return companies that have mentioned any keyword from any of these parent categories in their jobs. Case sensitive. Pass slugs. Check out all keyword categories at GET /v0/catalog/keywords/categories
	KeywordParentCategorySlugOr []string `json:"keywordParentCategorySlugOr,omitempty"`
	// KeywordSlugOr: Return companies that have mentioned any of these keywords (technologies or buying intent topics) in their jobs. Case sensitive. Pass slugs. Check out all keywords at GET /v0/catalog/keywords
	KeywordSlugOr []string `json:"keywordSlugOr,omitempty"`
	// LastDateFoundGte: Only return technologies where the last time they were found was after or on this date. Format: "YYYY-MM-DD"
	LastDateFoundGte *string `json:"lastDateFoundGte,omitempty"`
	// LastDateFoundLte: Only return technologies where the last time they were found was before or on this date. Format: "YYYY-MM-DD"
	LastDateFoundLte *string `json:"lastDateFoundLte,omitempty"`
	// Limit: Rows to return on this page, up to TheirStack's maximum of 500. Every row returned is billed.
	Limit *int64 `json:"limit,omitempty"`
	// MaxJobs: Maximum number of jobs found by each company using a technology
	MaxJobs *int64 `json:"maxJobs,omitempty"`
	// MaxRank: The rank measures how common is a technology within its category. The technology most used among similar ones by a company will have a rank of 1, the second: 2, etc. This is useful to filter results by technology and get only results for the primary technology.
	MaxRank *int64 `json:"maxRank,omitempty"`
	// MinJobs: Minimum number of jobs found by each company using a technology
	MinJobs *int64 `json:"minJobs,omitempty"`
	// MinRelativeOccurrence: Minimum value of relative_occurrence_within_category for each technology. Higher values increase the probability that this technology is actually used by the company, because it means a higher percentage of mentions to technologies among this category are of this technology.
	MinRelativeOccurrence *float64 `json:"minRelativeOccurrence,omitempty"`
	// Offset: Number of results to skip. Required for offset-based pagination.
	Offset *int64 `json:"offset,omitempty"`
	// OrderBy: List of column objects. You can pass several columns to order by, in order of priority. Only `field` is required, `desc` is True by default.
	OrderBy []string `json:"orderBy,omitempty"`
	// Page: Page number. Required when using page-based pagination.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// TechnologyCategorySlugOr: Deprecated: use `keyword_category_slug_or` instead. Will return companies that have mentioned any keyword from any of these categories in their jobs. Case sensitive. Pass slugs.
	TechnologyCategorySlugOr []string `json:"technologyCategorySlugOr,omitempty"`
	// TechnologyParentCategorySlugOr: Deprecated: use `keyword_parent_category_slug_or` instead. Will return companies that have mentioned any keyword from any of these parent categories in their jobs. Case sensitive. Pass slugs.
	TechnologyParentCategorySlugOr []string `json:"technologyParentCategorySlugOr,omitempty"`
	// TechnologySlugOr: Deprecated: use `keyword_slug_or` instead. Will return companies that have mentioned any of these technologies in their jobs. Case sensitive. Pass slugs.
	TechnologySlugOr []string `json:"technologySlugOr,omitempty"`
}

// TechnographicsTheirstackData is the data payload for Technographics - TheirStack (technographics.theirstack).
type TechnographicsTheirstackData struct {
	// Technologies: Technologies detected for the company, most prominent first.
	Technologies []TechnographicsTheirstackTechnologie `json:"technologies"`
	// TotalCompanies: Distinct companies matching the filters. TheirStack computes it only when you send includeTotalResults.
	TotalCompanies *int64 `json:"totalCompanies,omitempty"`
	// TotalResults: Rows matching the filters across all pages. TheirStack computes it only when you send includeTotalResults, and omits it otherwise.
	TotalResults *int64 `json:"totalResults,omitempty"`
	// TruncatedCompanies: Companies TheirStack withheld because the plan's result ceiling was reached.
	TruncatedCompanies *int64 `json:"truncatedCompanies,omitempty"`
	// TruncatedResults: Rows TheirStack withheld because the plan's result ceiling was reached.
	TruncatedResults *int64 `json:"truncatedResults,omitempty"`
}

// TechnographicsTheirstackTechnologie is a generated object type.
type TechnographicsTheirstackTechnologie struct {
	// Confidence: How sure TheirStack is that the company uses it: high, medium or low.
	Confidence *string `json:"confidence"`
	// FirstFoundUtc: UTC epoch timestamp in seconds (Unix time) the technology was first seen. Multiply by 1000 for a JS Date in milliseconds.
	FirstFoundUtc *float64 `json:"firstFoundUtc,omitempty"`
	// Jobs: Job posts mentioning the technology, all time.
	Jobs *int64 `json:"jobs,omitempty"`
	// JobsLast180Days: Job posts mentioning it in the last 180 days.
	JobsLast180Days *int64 `json:"jobsLast180Days,omitempty"`
	// JobsLast30Days: Job posts mentioning it in the last 30 days.
	JobsLast30Days *int64 `json:"jobsLast30Days,omitempty"`
	// JobsLast7Days: Job posts mentioning it in the last 7 days.
	JobsLast7Days *int64 `json:"jobsLast7Days,omitempty"`
	// LastFoundUtc: UTC epoch timestamp in seconds (Unix time) the technology was last seen. Multiply by 1000 for a JS Date in milliseconds.
	LastFoundUtc *float64 `json:"lastFoundUtc,omitempty"`
	// RankWithinCategory: Rank of this technology among the company's technologies in the same category, 1 being the most used.
	RankWithinCategory *int64 `json:"rankWithinCategory,omitempty"`
	// RelativeOccurrenceWithinCategory: Share of the company's mentions within this category that are of this technology, 0 to 1. A higher value means the company more likely really uses it.
	RelativeOccurrenceWithinCategory *float64 `json:"relativeOccurrenceWithinCategory,omitempty"`
	// Technology: The technology itself.
	Technology *TechnographicsTheirstackTechnologieTechnology `json:"technology,omitempty"`
}

// TechnographicsTheirstackTechnologieTechnology is a generated object type.
//
// The technology itself.
type TechnographicsTheirstackTechnologieTechnology struct {
	// Category: Category the technology sits in, e.g. Languages.
	Category *string `json:"category,omitempty"`
	// CategorySlug: Slug for that category.
	CategorySlug *string `json:"categorySlug,omitempty"`
	// Image: Technology logo URL.
	Image *string `json:"image,omitempty"`
	// Name: Technology name, e.g. Python.
	Name *string `json:"name,omitempty"`
	// ParentCategory: Parent category, e.g. Programming Languages And Frameworks.
	ParentCategory *string `json:"parentCategory,omitempty"`
	// ParentCategorySlug: Slug for that parent category.
	ParentCategorySlug *string `json:"parentCategorySlug,omitempty"`
	// Slug: Technology slug. This is the value the technology filters take.
	Slug *string `json:"slug,omitempty"`
	// Thumbnail: Smaller technology logo URL.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// Type: Whether the row is a technology or a buying-intent keyword.
	Type *string `json:"type,omitempty"`
}

// TechnographicsNamespace exposes typed methods for the technographics platform.
type TechnographicsNamespace struct {
	client *Client
}

// Theirstack calls Technographics - TheirStack (slug "technographics.theirstack").
//
// Read the technology stack TheirStack detects for a company from its job posts, with how many posts mention each technology, when it was first and last seen, and how dominant it is within its category. Billed per technology returned.
func (n *TechnographicsNamespace) Theirstack(ctx context.Context, input TechnographicsTheirstackInput, opts ...RequestOption) (*RunResult[TechnographicsTheirstackData], error) {
	return runTyped[TechnographicsTheirstackData](ctx, n.client, "technographics.theirstack", input, opts...)
}
