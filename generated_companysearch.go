// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// CompanySearchAiArkInput is the request body for Company Search - AI Ark (company_search.ai_ark).
type CompanySearchAiArkInput struct {
	// Account: AI Ark account filter expression. Nested generic any/all filter objects are accepted as documented by the source and are not further constrained.
	Account map[string]any `json:"account,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Lists: AI Ark saved-list filter expression.
	Lists map[string]any `json:"lists,omitempty"`
	// LookalikeDomains: Domains whose company characteristics should guide the search.
	LookalikeDomains []string `json:"lookalikeDomains,omitempty"`
	// Name: Company-name search text.
	Name *string `json:"name,omitempty"`
	// Page: Zero-based result page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Size: Maximum companies to return on this page.
	Size *int64 `json:"size,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanySearchAiArkData is the data payload for Company Search - AI Ark (company_search.ai_ark).
type CompanySearchAiArkData struct {
	// Companies: Companies returned on this page.
	Companies []CompanySearchAiArkCompanie `json:"companies"`
	// Page: Zero-based page number returned by the source.
	Page int64 `json:"page"`
	// Size: Configured page size.
	Size int64 `json:"size"`
	// Total: Total matching companies.
	Total int64 `json:"total"`
	// TotalPages: Total result pages.
	TotalPages int64 `json:"totalPages"`
}

// CompanySearchAiArkCompanie is a generated object type.
type CompanySearchAiArkCompanie struct {
	// Address: Headquarters address as published by the source.
	Address *string `json:"address,omitempty"`
	// City: Headquarters city.
	City *string `json:"city,omitempty"`
	// CompanyID: The source's own record identifier for this company, exposed so you can trace a result back to the record it came from.
	CompanyID *string `json:"companyId,omitempty"`
	// Continent: Headquarters continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Headquarters country.
	Country *string `json:"country,omitempty"`
	// CrunchbaseURL: Company Crunchbase URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// Description: Company description when available.
	Description *string `json:"description,omitempty"`
	// DiversityInvestmentCount: Number of diversity-flagged investments the source records for the company.
	DiversityInvestmentCount *int64 `json:"diversityInvestmentCount,omitempty"`
	// DiversityInvestments: Investments the source has flagged with a diversity spotlight.
	DiversityInvestments []CompanySearchAiArkCompanieDiversityInvestment `json:"diversityInvestments,omitempty"`
	// Domain: Company website domain, or null when the upstream holds none for this company.
	Domain *string `json:"domain"`
	// DomainLtd: The source's second copy of the company domain. Usually identical to domain; it can differ when the source resolves a redirect or a country domain differently, so compare the two rather than assuming they match.
	DomainLtd *string `json:"domainLtd,omitempty"`
	// Email: Public company contact email.
	Email *string `json:"email,omitempty"`
	// EmployeeCount: Estimated total employees.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeRangeMax: Upper bound of the published employee range.
	EmployeeRangeMax *int64 `json:"employeeRangeMax,omitempty"`
	// EmployeeRangeMin: Lower bound of the published employee range.
	EmployeeRangeMin *int64 `json:"employeeRangeMin,omitempty"`
	// FacebookURL: Canonical company Facebook URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// FoundedYear: Year the company was founded.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// FundedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FundedUtc *int64 `json:"fundedUtc,omitempty"`
	// FundingLastAmount: Amount raised in the most recent round in USD.
	FundingLastAmount *int64 `json:"fundingLastAmount,omitempty"`
	// FundingLastType: Type of the most recent funding round.
	FundingLastType *string `json:"fundingLastType,omitempty"`
	// FundingRoundCount: Number of funding rounds raised.
	FundingRoundCount *int64 `json:"fundingRoundCount,omitempty"`
	// FundingRounds: Funding rounds the company has raised.
	FundingRounds []CompanySearchAiArkCompanieFundingRound `json:"fundingRounds,omitempty"`
	// FundingTotalAmount: Total capital raised across all rounds in USD.
	FundingTotalAmount *int64 `json:"fundingTotalAmount,omitempty"`
	// Hashtags: Hashtags the company publishes under.
	Hashtags []string `json:"hashtags,omitempty"`
	// Image: Company logo URL. This is a SIGNED, EXPIRING image-proxy URL - the path carries an exp: epoch roughly five days out - so fetch and store the image promptly rather than storing this URL.
	Image *string `json:"image,omitempty"`
	// Industries: Additional company industries.
	Industries []string `json:"industries,omitempty"`
	// Industry: Primary company industry.
	Industry *string `json:"industry,omitempty"`
	// InvestorCount: Number of distinct investors.
	InvestorCount *int64 `json:"investorCount,omitempty"`
	// Keywords: Keywords describing the company.
	Keywords []string `json:"keywords,omitempty"`
	// Languages: Languages the company publishes in.
	Languages []string `json:"languages,omitempty"`
	// Latitude: Headquarters latitude in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// LegalName: Registered company name when available.
	LegalName *string `json:"legalName,omitempty"`
	// LinkedinURL: Canonical company LinkedIn URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Locations: Every office location the source lists for the company.
	Locations []CompanySearchAiArkCompanieLocation `json:"locations,omitempty"`
	// Longitude: Headquarters longitude in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// Naics: NAICS codes for the company.
	Naics []string `json:"naics,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// Overview: Longer company overview written by the source. Overlaps description but is a separately maintained blurb and is often longer or more current.
	Overview *string `json:"overview,omitempty"`
	// Phone: Sanitized public company phone number.
	Phone *string `json:"phone,omitempty"`
	// PhoneRaw: The same phone number in the source's unsanitized spelling, keeping spaces, dashes and brackets. Use phone for dialing and this for display fidelity.
	PhoneRaw *string `json:"phoneRaw,omitempty"`
	// PostalCode: Headquarters postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// RevenueMax: Upper bound of estimated annual revenue in USD.
	RevenueMax *int64 `json:"revenueMax,omitempty"`
	// RevenueMin: Lower bound of estimated annual revenue in USD.
	RevenueMin *int64 `json:"revenueMin,omitempty"`
	// RevenueRange: The same annual revenue estimate as a single hyphenated range string, for example 500000000-1000000000. It duplicates revenueMin and revenueMax; use those for arithmetic.
	RevenueRange *string `json:"revenueRange,omitempty"`
	// SEODescription: The meta description the source scraped from the company website. It is site copy, not the source's own writing, so it may be in another language or out of date.
	SEODescription *string `json:"seoDescription,omitempty"`
	// Sic: SIC codes for the company.
	Sic []string `json:"sic,omitempty"`
	// State: Headquarters state or region.
	State *string `json:"state,omitempty"`
	// Technologies: Technologies detected on the company's web presence.
	Technologies []CompanySearchAiArkCompanieTechnologie `json:"technologies,omitempty"`
	// TwitterURL: Canonical company X (Twitter) URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Type: Company organization type.
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// WebsiteURL: Canonical company website URL.
	WebsiteURL *string `json:"websiteUrl,omitempty"`
}

// CompanySearchAiArkCompanieDiversityInvestment is a generated object type.
type CompanySearchAiArkCompanieDiversityInvestment struct {
	// AnnouncedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AnnouncedUtc *int64 `json:"announcedUtc,omitempty"`
	// ImageKey: The source's internal image key for the counterparty. It is a bare key, not a URL.
	ImageKey *string `json:"imageKey,omitempty"`
	// Name: Counterparty organization name.
	Name *string `json:"name,omitempty"`
	// RecordID: The source's own slug for the counterparty organization.
	RecordID *string `json:"recordId,omitempty"`
	// RoundImageKey: The source's internal image key for the round. It is a bare key, not a URL.
	RoundImageKey *string `json:"roundImageKey,omitempty"`
	// RoundName: Funding round name as published by the source.
	RoundName *string `json:"roundName,omitempty"`
	// RoundRaisedAmount: Amount raised in this round in USD.
	RoundRaisedAmount *int64 `json:"roundRaisedAmount,omitempty"`
	// RoundRecordID: The source's own slug for the funding round.
	RoundRecordID *string `json:"roundRecordId,omitempty"`
	// RoundType: Funding round type, for example GRANT.
	RoundType *string `json:"roundType,omitempty"`
	// Spotlights: Diversity spotlights the source attached to this investment.
	Spotlights []CompanySearchAiArkCompanieDiversityInvestmentSpotlight `json:"spotlights,omitempty"`
}

// CompanySearchAiArkCompanieDiversityInvestmentSpotlight is a generated object type.
type CompanySearchAiArkCompanieDiversityInvestmentSpotlight struct {
	// Name: Human-readable spotlight label.
	Name *string `json:"name,omitempty"`
	// RecordID: The source's own slug for the spotlight, for example women-founded.
	RecordID *string `json:"recordId,omitempty"`
}

// CompanySearchAiArkCompanieFundingRound is a generated object type.
type CompanySearchAiArkCompanieFundingRound struct {
	// AnnouncedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AnnouncedUtc *int64 `json:"announcedUtc,omitempty"`
	// Investors: Investors named in this round.
	Investors []string `json:"investors,omitempty"`
	// RaisedAmount: Amount raised in this round in USD.
	RaisedAmount *int64 `json:"raisedAmount,omitempty"`
	// Type: Funding round type.
	Type *string `json:"type,omitempty"`
}

// CompanySearchAiArkCompanieLocation is a generated object type.
type CompanySearchAiArkCompanieLocation struct {
	// Address: Location address as published by the source.
	Address *string `json:"address,omitempty"`
	// City: Location city.
	City *string `json:"city,omitempty"`
	// Continent: Location continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Location country.
	Country *string `json:"country,omitempty"`
	// Latitude: Location latitude in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Location longitude in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// PostalCode: Location postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// State: Location state or region.
	State *string `json:"state,omitempty"`
}

// CompanySearchAiArkCompanieTechnologie is a generated object type.
type CompanySearchAiArkCompanieTechnologie struct {
	// Category: Technology category.
	Category *string `json:"category,omitempty"`
	// Name: Technology name.
	Name *string `json:"name,omitempty"`
}

// CompanySearchAviatoInput is the request body for Company Search - Aviato (company_search.aviato).
type CompanySearchAviatoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// City: Headquarters city, e.g. San Francisco.
	City *string `json:"city,omitempty"`
	// Country: Headquarters country, e.g. United States.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Industries: Aviato industry labels, any of which matches, e.g. ["Software & SaaS"]. Company Enrichment - Aviato shows a company's labels.
	Industries []string `json:"industries,omitempty"`
	// Limit: Companies per page. A page costs the same at any size.
	Limit *int64 `json:"limit,omitempty"`
	// MaxHeadcount: Largest current employee count.
	MaxHeadcount *int64 `json:"maxHeadcount,omitempty"`
	// MinHeadcount: Smallest current employee count.
	MinHeadcount *int64 `json:"minHeadcount,omitempty"`
	// Offset: Companies to skip before this page, for paging. At most 10000.
	Offset *int64 `json:"offset,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Words in the company name, matched by full-text search.
	Query *string `json:"query,omitempty"`
	// Region: Headquarters state or region, e.g. California.
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanySearchAviatoData is the data payload for Company Search - Aviato (company_search.aviato).
type CompanySearchAviatoData struct {
	// Companies: Companies on this page, in Aviato's order.
	Companies []CompanySearchAviatoCompanie `json:"companies"`
	// TotalResults: Companies matching the filters across all pages.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// CompanySearchAviatoCompanie is a generated object type.
type CompanySearchAviatoCompanie struct {
	// City: Headquarters city.
	City *string `json:"city,omitempty"`
	// CompanyID: Aviato company id. Send it back as the companyId input of any Aviato company SKU.
	CompanyID *string `json:"companyId,omitempty"`
	// Country: Headquarters country.
	Country *string `json:"country,omitempty"`
	// Headcount: Current employee count.
	Headcount *int64 `json:"headcount,omitempty"`
	// Industries: Aviato industry labels.
	Industries []string `json:"industries,omitempty"`
	// LinkedinURL: LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// Region: Headquarters state or region.
	Region *string `json:"region,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanySearchCrustdataInput is the request body for Company Search - Crustdata (company_search.crustdata).
type CompanySearchCrustdataInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool   `json:"allowFallbacks,omitempty"`
	Cursor         *string `json:"cursor,omitempty"`
	// Fields: Response groups to return. Omit for the default set: basic_info, headcount, funding, revenue, locations, social_profiles, taxonomy, followers and metadata.
	Fields any `json:"fields,omitempty"`
	// Filters: Crustdata company-search filter expression. A condition is {"field": <field>, "type": <operator>, "value": <match>}; a group is {"op": "and"|"or", "conditions": [<condition or group>, ...]}. Pass one condition or one group. Operators: = != < =< > => in not_in (.) (fuzzy text) [.] (exact token). Common fields: basic_info.primary_domain, basic_info.name, basic_info.industries, basic_info.employee_count_range, basic_info.year_founded, headcount.total, headcount.growth_percent.12m, locations.country, locations.headquarters, taxonomy.professional_network_industry, funding.last_round_type, funding.total_investment_usd, funding.last_fundraise_date, revenue.estimated.lower_bound_usd, followers.count. An `in` list takes at most 5 values.
	Filters map[string]any `json:"filters"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum companies to return on this page. Every company returned is billed; the page is capped at 250 to bound the cost of a single call.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sorts: Sort directives applied in order, each {"field": <field>, "order": "asc"|"desc"}. Sortable fields include basic_info.name, basic_info.year_founded, headcount.total, funding.total_investment_usd, funding.last_fundraise_date, revenue.estimated.lower_bound_usd and followers.count.
	Sorts []CompanySearchCrustdataInputSort `json:"sorts,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanySearchCrustdataInputSort is a generated object type.
type CompanySearchCrustdataInputSort struct {
	Field string `json:"field"`
	Order string `json:"order"`
}

// CompanySearchCrustdataData is the data payload for Company Search - Crustdata (company_search.crustdata).
type CompanySearchCrustdataData struct {
	// Companies: Matching companies.
	Companies []CompanySearchCrustdataCompanie `json:"companies"`
	// HasMore: True when more companies exist beyond this page.
	HasMore *bool `json:"hasMore,omitempty"`
	// NextCursor: Opaque continuation token; null when the walk is complete.
	NextCursor *string `json:"nextCursor,omitempty"`
	// TotalCount: Total number of companies matching the filters.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// CompanySearchCrustdataCompanie is a generated object type.
type CompanySearchCrustdataCompanie struct {
	// AcquisitionStatus: Acquisition status, when the company has been acquired.
	AcquisitionStatus *string `json:"acquisitionStatus,omitempty"`
	// CompanyID: Crustdata identifier for the company, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// ContactEmail: Publicly listed contact email address.
	ContactEmail *string `json:"contactEmail,omitempty"`
	// CrunchbaseCategories: Crunchbase category tags, followed by the broader category groups they belong to.
	CrunchbaseCategories []string `json:"crunchbaseCategories,omitempty"`
	// Description: Company description from its LinkedIn page.
	Description *string `json:"description,omitempty"`
	// Domain: Primary website domain, or null when the upstream holds none for this company.
	Domain *string `json:"domain,omitempty"`
	// Domains: All domains associated with the company.
	Domains []string `json:"domains,omitempty"`
	// EmployeeCount: Latest observed employee count.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeGrowth: Headcount change over trailing windows, absolute and percent.
	EmployeeGrowth *CompanySearchCrustdataCompanieEmployeeGrowth `json:"employeeGrowth,omitempty"`
	// EmployeeRange: Employee count band, e.g. 51-200.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// EstimatedRevenueHigherUSD: Upper bound of estimated annual revenue in USD.
	EstimatedRevenueHigherUSD *int64 `json:"estimatedRevenueHigherUsd,omitempty"`
	// EstimatedRevenueLowerUSD: Lower bound of estimated annual revenue in USD.
	EstimatedRevenueLowerUSD *int64 `json:"estimatedRevenueLowerUsd,omitempty"`
	// FiscalYearEnd: Fiscal year end.
	FiscalYearEnd *string `json:"fiscalYearEnd,omitempty"`
	// FollowerCount: Latest LinkedIn follower count.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// FollowerGrowth: LinkedIn follower change over trailing windows, in percent.
	FollowerGrowth *CompanySearchCrustdataCompanieFollowerGrowth `json:"followerGrowth,omitempty"`
	// FoundedYear: Year the company was founded.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// GrowthCalculatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the growth metrics on this record were last calculated.
	GrowthCalculatedUtc *int64 `json:"growthCalculatedUtc,omitempty"`
	// Headquarters: Headquarters location.
	Headquarters *string `json:"headquarters,omitempty"`
	// HqCountry: Country of the headquarters.
	HqCountry *string `json:"hqCountry,omitempty"`
	// HqStreetAddressAndCity: Headquarters street address and city. Crustdata returns the same string as headquarters for most companies.
	HqStreetAddressAndCity *string `json:"hqStreetAddressAndCity,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// IndexedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When Crustdata last indexed the record for search, which is usually just after updatedUtc.
	IndexedUtc *int64 `json:"indexedUtc,omitempty"`
	// Industries: All LinkedIn industries listed for the company.
	Industries []string `json:"industries,omitempty"`
	// Industry: Primary LinkedIn industry.
	Industry *string `json:"industry,omitempty"`
	// Investors: Investors named on the Crunchbase profile.
	Investors []string `json:"investors,omitempty"`
	// IsInvestor: True when the company itself invests in other companies.
	IsInvestor *bool `json:"isInvestor,omitempty"`
	// LargestHeadcountCountry: Country holding the largest share of employees.
	LargestHeadcountCountry *string `json:"largestHeadcountCountry,omitempty"`
	// LastFundingType: Type of the most recent funding round, e.g. series_e.
	LastFundingType *string `json:"lastFundingType,omitempty"`
	// LastFundingUSD: Amount raised in the most recent funding round, in USD.
	LastFundingUSD *int64 `json:"lastFundingUsd,omitempty"`
	// LastFundingUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Date of the most recent funding round.
	LastFundingUtc *int64 `json:"lastFundingUtc,omitempty"`
	// LinkedinCategories: LinkedIn speciality tags listed by the company.
	LinkedinCategories []string `json:"linkedinCategories,omitempty"`
	// LinkedinCompanyID: LinkedIn's own numeric identifier for the company page.
	LinkedinCompanyID *string `json:"linkedinCompanyId,omitempty"`
	// LinkedinProfileName: Company name as it appears on the LinkedIn page. Usually the same value as name; Crustdata returns both.
	LinkedinProfileName *string `json:"linkedinProfileName,omitempty"`
	// LinkedinURL: LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Markets: Markets the company trades in, e.g. PRIVATE or NASDAQ.
	Markets []string `json:"markets,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// OfficeAddresses: Office addresses exactly as Crustdata returns them. Untyped passthrough: the structure ships verbatim and is not validated, because it was empty for every company we captured.
	OfficeAddresses any `json:"officeAddresses,omitempty"`
	// Phone: Publicly listed phone number.
	Phone *string `json:"phone,omitempty"`
	// StockSymbols: Stock ticker symbols.
	StockSymbols []string `json:"stockSymbols,omitempty"`
	// TotalFundingUSD: Total investment raised to date, in USD.
	TotalFundingUSD *int64 `json:"totalFundingUsd,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When this company record was last refreshed.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanySearchCrustdataCompanieEmployeeGrowth is a generated object type.
//
// Headcount change over trailing windows, absolute and percent.
type CompanySearchCrustdataCompanieEmployeeGrowth struct {
	// Absolute12m: Net change over the last twelve months.
	Absolute12m *int64 `json:"absolute12m,omitempty"`
	// Absolute1m: Net change over the last month.
	Absolute1m *int64 `json:"absolute1m,omitempty"`
	// Absolute3m: Net change over the last three months.
	Absolute3m *int64 `json:"absolute3m,omitempty"`
	// Absolute6m: Net change over the last six months.
	Absolute6m *int64 `json:"absolute6m,omitempty"`
	// Percent12m: Percent change over the last twelve months.
	Percent12m *float64 `json:"percent12m,omitempty"`
	// Percent1m: Percent change over the last month.
	Percent1m *float64 `json:"percent1m,omitempty"`
	// Percent3m: Percent change over the last three months.
	Percent3m *float64 `json:"percent3m,omitempty"`
	// Percent6m: Percent change over the last six months.
	Percent6m *float64 `json:"percent6m,omitempty"`
}

// CompanySearchCrustdataCompanieFollowerGrowth is a generated object type.
//
// LinkedIn follower change over trailing windows, in percent.
type CompanySearchCrustdataCompanieFollowerGrowth struct {
	// Percent12m: Percent change over the last twelve months.
	Percent12m *float64 `json:"percent12m,omitempty"`
	// Percent1m: Percent change over the last month.
	Percent1m *float64 `json:"percent1m,omitempty"`
	// Percent3m: Percent change over the last three months.
	Percent3m *float64 `json:"percent3m,omitempty"`
	// Percent6m: Percent change over the last six months.
	Percent6m *float64 `json:"percent6m,omitempty"`
}

// CompanySearchCrustdataV3Input is the request body for Company Search - Crustdata v3 (legacy) (company_search.crustdata_v3).
type CompanySearchCrustdataV3Input struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool   `json:"allowFallbacks,omitempty"`
	Cursor         *string `json:"cursor,omitempty"`
	Fields         any     `json:"fields,omitempty"`
	// Filters: Crustdata company-database filter expression. A leaf condition is {"filter_type": <column>, "type": <operator>, "value": <match>}; a group is {"op": "and"|"or", "conditions": [<leaf>, ...]}. Pass a single leaf, an array of leaves, or a group. See the example for a domain lookup.
	Filters any `json:"filters"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum companies to return on this page. Every company returned is billed; the page is capped at 250 to bound the cost of a single call.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string          `json:"preferQuality,omitempty"`
	Sorts         []map[string]any `json:"sorts,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanySearchCrustdataV3Data is the data payload for Company Search - Crustdata v3 (legacy) (company_search.crustdata_v3).
type CompanySearchCrustdataV3Data struct {
	// Companies: Matching companies.
	Companies []CompanySearchCrustdataV3Companie `json:"companies"`
	// HasMore: True when more companies exist beyond this page.
	HasMore *bool `json:"hasMore,omitempty"`
	// NextCursor: Opaque continuation token; null when the walk is complete.
	NextCursor *string `json:"nextCursor,omitempty"`
	// TotalCount: Total number of companies matching the filters.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// CompanySearchCrustdataV3Companie is a generated object type.
type CompanySearchCrustdataV3Companie struct {
	// AcquisitionStatus: Acquisition status, when the company has been acquired.
	AcquisitionStatus *string `json:"acquisitionStatus,omitempty"`
	// CompanyID: Crustdata identifier for the company, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CompetitorIDs: Crustdata identifiers for the companies Crustdata lists as competitors. These are the same identifiers companyId reports, returned here as numbers, and line up positionally with competitorWebsites.
	CompetitorIDs []int64 `json:"competitorIds,omitempty"`
	// CompetitorWebsites: Websites of companies Crustdata considers competitors.
	CompetitorWebsites []string `json:"competitorWebsites,omitempty"`
	// ContactEmail: Publicly listed contact email address.
	ContactEmail *string `json:"contactEmail,omitempty"`
	// CrunchbaseCategories: Crunchbase category tags.
	CrunchbaseCategories []string `json:"crunchbaseCategories,omitempty"`
	// CrunchbaseURL: Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// CrunchbaseUUID: Crunchbase organization UUID.
	CrunchbaseUUID *string `json:"crunchbaseUuid,omitempty"`
	// Description: Company description from its LinkedIn page.
	Description *string `json:"description,omitempty"`
	// Domain: Primary website domain, or null when the upstream holds none for this company.
	Domain *string `json:"domain,omitempty"`
	// Domains: All domains associated with the company.
	Domains []string `json:"domains,omitempty"`
	// EmployeeCount: Latest observed employee count.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeGrowth: Headcount change over trailing windows, absolute and percent.
	EmployeeGrowth *CompanySearchCrustdataV3CompanieEmployeeGrowth `json:"employeeGrowth,omitempty"`
	// EmployeeRange: Employee count band, e.g. 51-200.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// EstimatedRevenueHigherUSD: Upper bound of estimated annual revenue in USD.
	EstimatedRevenueHigherUSD *int64 `json:"estimatedRevenueHigherUsd,omitempty"`
	// EstimatedRevenueLowerUSD: Lower bound of estimated annual revenue in USD.
	EstimatedRevenueLowerUSD *int64 `json:"estimatedRevenueLowerUsd,omitempty"`
	// FiscalYearEnd: Fiscal year end.
	FiscalYearEnd *string `json:"fiscalYearEnd,omitempty"`
	// FollowerCount: Latest LinkedIn follower count.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// FollowerGrowth: LinkedIn follower change over trailing windows, absolute and percent.
	FollowerGrowth *CompanySearchCrustdataV3CompanieFollowerGrowth `json:"followerGrowth,omitempty"`
	// FoundedYear: Year the company was founded.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// GrowthCalculatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the growth metrics on this record were last calculated.
	GrowthCalculatedUtc *int64 `json:"growthCalculatedUtc,omitempty"`
	// HeadcountByRegion: Employee count per region, keyed by LinkedIn region name.
	HeadcountByRegion map[string]any `json:"headcountByRegion,omitempty"`
	// HeadcountByRole: Employee count per job function, keyed by LinkedIn function name.
	HeadcountByRole map[string]any `json:"headcountByRole,omitempty"`
	// HeadcountByRolePercent: Share of employees per job function as a percent, keyed by LinkedIn function name.
	HeadcountByRolePercent map[string]any `json:"headcountByRolePercent,omitempty"`
	// HeadcountBySkill: Employee count per listed skill, keyed by skill name.
	HeadcountBySkill map[string]any `json:"headcountBySkill,omitempty"`
	// HeadcountBySkillPercent: Share of employees per listed skill as a percent, keyed by skill name.
	HeadcountBySkillPercent map[string]any `json:"headcountBySkillPercent,omitempty"`
	// Headquarters: Headquarters location.
	Headquarters *string `json:"headquarters,omitempty"`
	// HqCountry: Country of the headquarters.
	HqCountry *string `json:"hqCountry,omitempty"`
	// HqLocationAddressComponents: The headquarters location split into address components (city, state, country). Restates headquarters in parts.
	HqLocationAddressComponents []string `json:"hqLocationAddressComponents,omitempty"`
	// HqStreetAddressAndCity: Headquarters street address and city. Crustdata returns the same string as headquarters for most companies.
	HqStreetAddressAndCity *string `json:"hqStreetAddressAndCity,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// IndexedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When Crustdata last indexed the record for search, which is usually just after updatedUtc.
	IndexedUtc *int64 `json:"indexedUtc,omitempty"`
	// Industries: All LinkedIn industries listed for the company.
	Industries []string `json:"industries,omitempty"`
	// Industry: Primary LinkedIn industry.
	Industry *string `json:"industry,omitempty"`
	// Investors: Investors named on the Crunchbase profile.
	Investors []string `json:"investors,omitempty"`
	// IsInvestor: True when the company itself invests in other companies.
	IsInvestor *bool `json:"isInvestor,omitempty"`
	// LargestHeadcountCountry: Country holding the largest share of employees.
	LargestHeadcountCountry *string `json:"largestHeadcountCountry,omitempty"`
	// LastFundingType: Type of the most recent funding round, e.g. series_e.
	LastFundingType *string `json:"lastFundingType,omitempty"`
	// LastFundingUSD: Amount raised in the most recent funding round, in USD.
	LastFundingUSD *int64 `json:"lastFundingUsd,omitempty"`
	// LastFundingUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Date of the most recent funding round.
	LastFundingUtc *int64 `json:"lastFundingUtc,omitempty"`
	// LinkedinCategories: LinkedIn speciality tags listed by the company.
	LinkedinCategories []string `json:"linkedinCategories,omitempty"`
	// LinkedinCompanyID: LinkedIn's own numeric identifier for the company page.
	LinkedinCompanyID *string `json:"linkedinCompanyId,omitempty"`
	// LinkedinProfileName: Company name as it appears on the LinkedIn page. Usually the same value as name; Crustdata returns both.
	LinkedinProfileName *string `json:"linkedinProfileName,omitempty"`
	// LinkedinURL: LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Markets: Markets the company trades in, e.g. PRIVATE or NASDAQ.
	Markets []string `json:"markets,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// OfficeAddresses: Office addresses exactly as Crustdata returns them. Untyped passthrough: the structure ships verbatim and is not validated, because it was empty for every company we captured.
	OfficeAddresses any `json:"officeAddresses,omitempty"`
	// Phone: Publicly listed phone number.
	Phone *string `json:"phone,omitempty"`
	// RoleGrowth6mPercent: Six-month percent headcount change per job function, keyed by LinkedIn function name.
	RoleGrowth6mPercent map[string]any `json:"roleGrowth6mPercent,omitempty"`
	// RoleGrowthYoyPercent: Year-over-year percent headcount change per job function, keyed by LinkedIn function name.
	RoleGrowthYoyPercent map[string]any `json:"roleGrowthYoyPercent,omitempty"`
	// StockSymbols: Stock ticker symbols.
	StockSymbols []string `json:"stockSymbols,omitempty"`
	// TotalFundingUSD: Total investment raised to date, in USD.
	TotalFundingUSD *int64 `json:"totalFundingUsd,omitempty"`
	// TracxnInvestors: Investors sourced from Tracxn, exactly as Crustdata returns them. Untyped passthrough: the structure ships verbatim and is not validated, because it was empty for every company we captured.
	TracxnInvestors any `json:"tracxnInvestors,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When this company record was last refreshed.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// ValuationLowerUSD: Lower bound of the reported valuation in USD.
	ValuationLowerUSD *int64 `json:"valuationLowerUsd,omitempty"`
	// ValuationUSD: Reported valuation in USD.
	ValuationUSD *int64 `json:"valuationUsd,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanySearchCrustdataV3CompanieEmployeeGrowth is a generated object type.
//
// Headcount change over trailing windows, absolute and percent.
type CompanySearchCrustdataV3CompanieEmployeeGrowth struct {
	// Absolute12m: Net change over the last twelve months.
	Absolute12m *int64 `json:"absolute12m,omitempty"`
	// Absolute1m: Net change over the last month.
	Absolute1m *int64 `json:"absolute1m,omitempty"`
	// Absolute3m: Net change over the last three months.
	Absolute3m *int64 `json:"absolute3m,omitempty"`
	// Absolute6m: Net change over the last six months.
	Absolute6m *int64 `json:"absolute6m,omitempty"`
	// Percent12m: Percent change over the last twelve months.
	Percent12m *float64 `json:"percent12m,omitempty"`
	// Percent1m: Percent change over the last month.
	Percent1m *float64 `json:"percent1m,omitempty"`
	// Percent3m: Percent change over the last three months.
	Percent3m *float64 `json:"percent3m,omitempty"`
	// Percent6m: Percent change over the last six months.
	Percent6m *float64 `json:"percent6m,omitempty"`
}

// CompanySearchCrustdataV3CompanieFollowerGrowth is a generated object type.
//
// LinkedIn follower change over trailing windows, absolute and percent.
type CompanySearchCrustdataV3CompanieFollowerGrowth struct {
	// Absolute12m: Net change over the last twelve months.
	Absolute12m *int64 `json:"absolute12m,omitempty"`
	// Absolute1m: Net change over the last month.
	Absolute1m *int64 `json:"absolute1m,omitempty"`
	// Absolute3m: Net change over the last three months.
	Absolute3m *int64 `json:"absolute3m,omitempty"`
	// Absolute6m: Net change over the last six months.
	Absolute6m *int64 `json:"absolute6m,omitempty"`
	// Percent12m: Percent change over the last twelve months.
	Percent12m *float64 `json:"percent12m,omitempty"`
	// Percent1m: Percent change over the last month.
	Percent1m *float64 `json:"percent1m,omitempty"`
	// Percent3m: Percent change over the last three months.
	Percent3m *float64 `json:"percent3m,omitempty"`
	// Percent6m: Percent change over the last six months.
	Percent6m *float64 `json:"percent6m,omitempty"`
}

// CompanySearchFullenrichInput is the request body for Company Search - FullEnrich (company_search.fullenrich).
type CompanySearchFullenrichInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyIDs: Filter by FullEnrich company id. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CompanyIDs []CompanySearchFullenrichInputCompanyID `json:"companyIds,omitempty"`
	// Cursor: Cursor from a previous response's nextCursor. Works at any depth, including past the 10000 offset ceiling.
	Cursor *string `json:"cursor,omitempty"`
	// Domains: Filter by company domain, e.g. stripe.com. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Domains []CompanySearchFullenrichInputDomain `json:"domains,omitempty"`
	// FoundedYears: Filter by founding year. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	FoundedYears []CompanySearchFullenrichInputFoundedYear `json:"foundedYears,omitempty"`
	// Headcounts: Filter by employee headcount band. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Headcounts []CompanySearchFullenrichInputHeadcount `json:"headcounts,omitempty"`
	// HeadquartersLocations: Filter by headquarters city, region or country. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	HeadquartersLocations []CompanySearchFullenrichInputHeadquartersLocation `json:"headquartersLocations,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Industries: Filter by company industry, e.g. Software Development. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Industries []CompanySearchFullenrichInputIndustrie `json:"industries,omitempty"`
	// Keywords: Filter by words in the company description. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Keywords []CompanySearchFullenrichInputKeyword `json:"keywords,omitempty"`
	// Limit: Rows to return on this page, up to FullEnrich's maximum of 100. Every row returned is billed.
	Limit *int64 `json:"limit,omitempty"`
	// LinkedinURLs: Filter by company LinkedIn URL. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	LinkedinURLs []CompanySearchFullenrichInputLinkedinURL `json:"linkedinUrls,omitempty"`
	// Names: Filter by company name. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Names []CompanySearchFullenrichInputName `json:"names,omitempty"`
	// Offset: Rows to skip. FullEnrich caps offset at 10000; past that, page with cursor.
	Offset *int64 `json:"offset,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Specialties: Filter by company specialty. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Specialties []CompanySearchFullenrichInputSpecialtie `json:"specialties,omitempty"`
	// Types: Filter by ownership type, e.g. Public Company, Privately Held, Nonprofit. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	Types []CompanySearchFullenrichInputType `json:"types,omitempty"`
}

// CompanySearchFullenrichInputCompanyID is a generated object type.
type CompanySearchFullenrichInputCompanyID struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputDomain is a generated object type.
type CompanySearchFullenrichInputDomain struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputFoundedYear is a generated object type.
type CompanySearchFullenrichInputFoundedYear struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputHeadcount is a generated object type.
type CompanySearchFullenrichInputHeadcount struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputHeadquartersLocation is a generated object type.
type CompanySearchFullenrichInputHeadquartersLocation struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputIndustrie is a generated object type.
type CompanySearchFullenrichInputIndustrie struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputKeyword is a generated object type.
type CompanySearchFullenrichInputKeyword struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputLinkedinURL is a generated object type.
type CompanySearchFullenrichInputLinkedinURL struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputName is a generated object type.
type CompanySearchFullenrichInputName struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputSpecialtie is a generated object type.
type CompanySearchFullenrichInputSpecialtie struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichInputType is a generated object type.
type CompanySearchFullenrichInputType struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// CompanySearchFullenrichData is the data payload for Company Search - FullEnrich (company_search.fullenrich).
type CompanySearchFullenrichData struct {
	// Companies: Matching companies with FullEnrich's firmographic record.
	Companies []CompanySearchFullenrichCompanie `json:"companies"`
	// NextCursor: Cursor for the next page, or null when this lane is complete. Send it back as cursor.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Offset: Rows skipped before this page.
	Offset *int64 `json:"offset,omitempty"`
	// Total: Rows matching the filters across all pages.
	Total *int64 `json:"total,omitempty"`
}

// CompanySearchFullenrichCompanie is a generated object type.
type CompanySearchFullenrichCompanie struct {
	// CompanyID: FullEnrich's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Ownership type, e.g. Public Company, Privately Held.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Company description.
	Description *string `json:"description,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// FoundedYear: Year the company was founded. Zero when FullEnrich holds none.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// Headcount: Employees FullEnrich currently counts.
	Headcount *int64 `json:"headcount,omitempty"`
	// HeadcountRange: Employee headcount band, e.g. 5001-10000.
	HeadcountRange *string `json:"headcountRange,omitempty"`
	// Headquarters: Headquarters address.
	Headquarters *CompanySearchFullenrichCompanieHeadquarters `json:"headquarters,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Main industry.
	Industry *string `json:"industry,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinHandle: Company LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// Offices: Every other office FullEnrich holds for the company.
	Offices []CompanySearchFullenrichCompanieOffice `json:"offices,omitempty"`
	// Specialties: Specialties the company lists for itself.
	Specialties []string `json:"specialties,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanySearchFullenrichCompanieHeadquarters is a generated object type.
//
// Headquarters address.
type CompanySearchFullenrichCompanieHeadquarters struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
}

// CompanySearchFullenrichCompanieOffice is a generated object type.
type CompanySearchFullenrichCompanieOffice struct {
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
}

// CompanySearchPeopledatalabsInput is the request body for Company Search - People Data Labs (company_search.peopledatalabs).
type CompanySearchPeopledatalabsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// DataInclude: Comma-separated People Data Labs fields to include, or a leading - list to exclude. Projection changes the payload only; billing still follows companies returned.
	DataInclude *string `json:"dataInclude,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum companies to return. Every company returned is billed, so start at 1 to check a query and read total before asking for more.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Elasticsearch-style query over the People Data Labs company dataset, e.g. {"bool": {"must": [{"term": {"website": "posthog.com"}}]}}. Send this or sql, never both.
	Query map[string]any `json:"query,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// SQL: People Data Labs SQL, in the form SELECT * FROM company WHERE ... . String literals take single quotes, only SELECT * is supported, and field names must be real People Data Labs company fields including nested subfields such as location.country. Do not include a LIMIT clause; People Data Labs rejects it. Use limit instead. Send this or query, never both.
	SQL *string `json:"sql,omitempty"`
	// Titlecase: Return text in title case instead of People Data Labs' lowercase default.
	Titlecase *bool `json:"titlecase,omitempty"`
}

// CompanySearchPeopledatalabsData is the data payload for Company Search - People Data Labs (company_search.peopledatalabs).
type CompanySearchPeopledatalabsData struct {
	// Companies: Matching company records, up to limit.
	Companies []CompanySearchPeopledatalabsCompanie `json:"companies"`
	// DatasetVersion: Version of the People Data Labs dataset these records came from.
	DatasetVersion *string `json:"datasetVersion,omitempty"`
	// Total: Companies matching the query across the whole dataset, not just this page.
	Total *int64 `json:"total,omitempty"`
}

// CompanySearchPeopledatalabsCompanie is a generated object type.
type CompanySearchPeopledatalabsCompanie struct {
	// AffiliatedEntities: People Data Labs company ids of affiliated entities.
	AffiliatedEntities []*string `json:"affiliatedEntities,omitempty"`
	// AffiliatedProfiles: People Data Labs company ids of affiliated profiles.
	AffiliatedProfiles []string `json:"affiliatedProfiles,omitempty"`
	// AllSubsidiaries: People Data Labs company ids of every subsidiary, at any depth.
	AllSubsidiaries []string `json:"allSubsidiaries,omitempty"`
	// AlternativeDomains: Other domains the company owns.
	AlternativeDomains []string `json:"alternativeDomains,omitempty"`
	// AlternativeNames: Other names the company trades under.
	AlternativeNames []string `json:"alternativeNames,omitempty"`
	// AverageEmployeeTenure: Average employee tenure in years.
	AverageEmployeeTenure *float64 `json:"averageEmployeeTenure,omitempty"`
	// AverageTenureByLevel: Average tenure in years, keyed by seniority level.
	AverageTenureByLevel map[string]any `json:"averageTenureByLevel,omitempty"`
	// AverageTenureByRole: Average tenure in years, keyed by role.
	AverageTenureByRole map[string]any `json:"averageTenureByRole,omitempty"`
	// DirectSubsidiaries: People Data Labs company ids of direct subsidiaries.
	DirectSubsidiaries []string `json:"directSubsidiaries,omitempty"`
	// EmployeeChurnRate: Churn rate keyed by window, e.g. 12_month.
	EmployeeChurnRate map[string]any `json:"employeeChurnRate,omitempty"`
	// EmployeeCount: Employees People Data Labs currently counts.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeCountByClass: Headcount keyed by job class.
	EmployeeCountByClass map[string]any `json:"employeeCountByClass,omitempty"`
	// EmployeeCountByCountry: Headcount keyed by country.
	EmployeeCountByCountry map[string]any `json:"employeeCountByCountry,omitempty"`
	// EmployeeCountByMonth: Headcount keyed by YYYY-MM month.
	EmployeeCountByMonth map[string]any `json:"employeeCountByMonth,omitempty"`
	// EmployeeCountByRole: Headcount keyed by role.
	EmployeeCountByRole map[string]any `json:"employeeCountByRole,omitempty"`
	// EmployeeCountBySubRole: Headcount keyed by sub-role.
	EmployeeCountBySubRole map[string]any `json:"employeeCountBySubRole,omitempty"`
	// EmployeeGrowthRate: Headcount growth rate keyed by window.
	EmployeeGrowthRate map[string]any `json:"employeeGrowthRate,omitempty"`
	// EmployeeGrowthRate12MonthByClass: Twelve-month headcount growth rate keyed by job class.
	EmployeeGrowthRate12MonthByClass map[string]any `json:"employeeGrowthRate12MonthByClass,omitempty"`
	// EmployeeGrowthRate12MonthByCountry: Twelve-month headcount growth keyed by country, each entry carrying current and prior headcount.
	EmployeeGrowthRate12MonthByCountry map[string]any `json:"employeeGrowthRate12MonthByCountry,omitempty"`
	// EmployeeGrowthRate12MonthByRole: Twelve-month headcount growth rate keyed by role.
	EmployeeGrowthRate12MonthByRole map[string]any `json:"employeeGrowthRate12MonthByRole,omitempty"`
	// EmployeeTurnoverRate: Turnover rate keyed by window, e.g. 3_month, 12_month.
	EmployeeTurnoverRate map[string]any `json:"employeeTurnoverRate,omitempty"`
	// FacebookURL: Company Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// FundingRounds: Number of funding rounds raised.
	FundingRounds *int64 `json:"fundingRounds,omitempty"`
	// FundingStages: Every funding stage the company has raised.
	FundingStages []string `json:"fundingStages,omitempty"`
	// GrossAdditionsByMonth: Employees joined, keyed by YYYY-MM month.
	GrossAdditionsByMonth map[string]any `json:"grossAdditionsByMonth,omitempty"`
	// GrossDeparturesByMonth: Employees departed, keyed by YYYY-MM month.
	GrossDeparturesByMonth map[string]any `json:"grossDeparturesByMonth,omitempty"`
	// Headline: One-line company tagline.
	Headline *string `json:"headline,omitempty"`
	// ImmediateParent: People Data Labs company id of the immediate parent company.
	ImmediateParent *string `json:"immediateParent,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// IndustryV2: Company industry on People Data Labs' newer taxonomy.
	IndustryV2 *string `json:"industryV2,omitempty"`
	// InferredRevenue: Inferred annual revenue band, e.g. $50M-$100M.
	InferredRevenue *string `json:"inferredRevenue,omitempty"`
	// LastFundingUtc: UTC epoch timestamp in seconds (Unix time) of the most recent funding round. Multiply by 1000 for a JS Date in milliseconds.
	LastFundingUtc *float64 `json:"lastFundingUtc,omitempty"`
	// LatestFundingStage: Most recent funding stage, e.g. series_e.
	LatestFundingStage *string `json:"latestFundingStage,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinSlug: Company LinkedIn vanity slug.
	LinkedinSlug *string `json:"linkedinSlug,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Company headquarters.
	Location *CompanySearchPeopledatalabsCompanieLocation `json:"location,omitempty"`
	// MedianEmployeeTenure: Median employee tenure in years.
	MedianEmployeeTenure *float64 `json:"medianEmployeeTenure,omitempty"`
	// MedianTenureByLevel: Median tenure in years, keyed by seniority level.
	MedianTenureByLevel map[string]any `json:"medianTenureByLevel,omitempty"`
	// MedianTenureByRole: Median tenure in years, keyed by role.
	MedianTenureByRole map[string]any `json:"medianTenureByRole,omitempty"`
	// MicExchange: MIC code of the exchange the company lists on.
	MicExchange *string `json:"micExchange,omitempty"`
	// NaicsCodes: NAICS classification for the company.
	NaicsCodes []CompanySearchPeopledatalabsCompanieNaicsCode `json:"naicsCodes,omitempty"`
	// Name: Company name as People Data Labs displays it.
	Name *string `json:"name"`
	// NameNormalized: Lowercase normalized company name, the form People Data Labs matches on.
	NameNormalized *string `json:"nameNormalized,omitempty"`
	// PdlID: People Data Labs persistent company id.
	PdlID *string `json:"pdlId,omitempty"`
	// Profiles: Every social profile People Data Labs links to the company.
	Profiles []string `json:"profiles,omitempty"`
	// SicCodes: SIC classification for the company.
	SicCodes []CompanySearchPeopledatalabsCompanieSicCode `json:"sicCodes,omitempty"`
	// Size: Employee headcount band, e.g. 11-50.
	Size *string `json:"size,omitempty"`
	// Summary: Long company description.
	Summary *string `json:"summary,omitempty"`
	// Tags: Descriptive tags for the company.
	Tags []string `json:"tags,omitempty"`
	// Ticker: Stock ticker, for listed companies.
	Ticker *string `json:"ticker,omitempty"`
	// TotalFundingRaised: Total capital raised, in USD.
	TotalFundingRaised *float64 `json:"totalFundingRaised,omitempty"`
	// TwitterURL: Company X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Type: Ownership type, e.g. private, public.
	Type *string `json:"type,omitempty"`
	// UltimateParent: People Data Labs company id of the ultimate parent company.
	UltimateParent *string `json:"ultimateParent,omitempty"`
	// Website: Company website domain.
	Website *string `json:"website,omitempty"`
}

// CompanySearchPeopledatalabsCompanieLocation is a generated object type.
//
// Company headquarters.
type CompanySearchPeopledatalabsCompanieLocation struct {
	// AddressLine2: Second line of the address.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// Geo: Coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// Metro: Metro area.
	Metro *string `json:"metro,omitempty"`
	// Name: Location as one display string.
	Name *string `json:"name,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// StreetAddress: Street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
}

// CompanySearchPeopledatalabsCompanieNaicsCode is a generated object type.
type CompanySearchPeopledatalabsCompanieNaicsCode struct {
	// Code: NAICS code.
	Code *string `json:"code"`
	// IndustryGroup: NAICS industry group.
	IndustryGroup *string `json:"industryGroup,omitempty"`
	// NaicsIndustry: NAICS industry.
	NaicsIndustry *string `json:"naicsIndustry,omitempty"`
	// NationalIndustry: NAICS national industry.
	NationalIndustry *string `json:"nationalIndustry,omitempty"`
	// Sector: NAICS sector.
	Sector *string `json:"sector,omitempty"`
	// SubSector: NAICS sub-sector.
	SubSector *string `json:"subSector,omitempty"`
}

// CompanySearchPeopledatalabsCompanieSicCode is a generated object type.
type CompanySearchPeopledatalabsCompanieSicCode struct {
	// Code: SIC code.
	Code *string `json:"code"`
	// IndustryGroup: SIC industry group.
	IndustryGroup *string `json:"industryGroup,omitempty"`
	// IndustrySector: SIC industry sector.
	IndustrySector *string `json:"industrySector,omitempty"`
	// MajorGroup: SIC major group.
	MajorGroup *string `json:"majorGroup,omitempty"`
}

// CompanySearchProspeoInput is the request body for Company Search - Prospeo (company_search.prospeo).
type CompanySearchProspeoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Filter by company names or websites, e.g. {"names": {"include": ["Stripe"]}, "websites": {"include": ["stripe.com"]}}.
	Company map[string]any `json:"company,omitempty"`
	// CompanyAttributes: Filter by company characteristics, e.g. B2B, has pricing, has a free trial.
	CompanyAttributes map[string]any `json:"companyAttributes,omitempty"`
	// CompanyEmailProvider: Filter by the company's email MX provider.
	CompanyEmailProvider []string `json:"companyEmailProvider,omitempty"`
	// CompanyFounded: Filter by founding year range.
	CompanyFounded map[string]any `json:"companyFounded,omitempty"`
	// CompanyFunding: Filter by funding stage or amount raised.
	CompanyFunding map[string]any `json:"companyFunding,omitempty"`
	// CompanyHeadcountByDepartment: Filter by headcount within a department.
	CompanyHeadcountByDepartment []string `json:"companyHeadcountByDepartment,omitempty"`
	// CompanyHeadcountCustom: Filter by a custom employee count range.
	CompanyHeadcountCustom map[string]any `json:"companyHeadcountCustom,omitempty"`
	// CompanyHeadcountGrowth: Filter by headcount growth.
	CompanyHeadcountGrowth map[string]any `json:"companyHeadcountGrowth,omitempty"`
	// CompanyHeadcountRange: Filter by Prospeo's predefined employee count bands.
	CompanyHeadcountRange []string `json:"companyHeadcountRange,omitempty"`
	// CompanyIndustry: Filter by company industry.
	CompanyIndustry map[string]any `json:"companyIndustry,omitempty"`
	// CompanyJobPostingHiringFor: Filter by the roles the company is currently hiring for.
	CompanyJobPostingHiringFor []string `json:"companyJobPostingHiringFor,omitempty"`
	// CompanyJobPostingQuantity: Filter by how many roles the company has open.
	CompanyJobPostingQuantity map[string]any `json:"companyJobPostingQuantity,omitempty"`
	// CompanyKeywords: Filter by keywords found in company data.
	CompanyKeywords map[string]any `json:"companyKeywords,omitempty"`
	// CompanyLocationSearch: Filter by company headquarters location.
	CompanyLocationSearch map[string]any `json:"companyLocationSearch,omitempty"`
	// CompanyNaics: Filter by NAICS codes.
	CompanyNaics map[string]any `json:"companyNaics,omitempty"`
	// CompanyRevenue: Filter by revenue range.
	CompanyRevenue map[string]any `json:"companyRevenue,omitempty"`
	// CompanySics: Filter by SIC codes.
	CompanySics map[string]any `json:"companySics,omitempty"`
	// CompanyTechnology: Filter by technologies the company uses.
	CompanyTechnology map[string]any `json:"companyTechnology,omitempty"`
	// CompanyType: Filter by ownership type.
	CompanyType *string `json:"companyType,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Page number, one-based. Prospeo returns 25 results per page and charges one flat price per page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanySearchProspeoData is the data payload for Company Search - Prospeo (company_search.prospeo).
type CompanySearchProspeoData struct {
	// Companies: Matching companies with Prospeo's full firmographic record.
	Companies []CompanySearchProspeoCompanie `json:"companies"`
	// CurrentPage: Page number this response holds, one-based.
	CurrentPage *int64 `json:"currentPage,omitempty"`
	// PerPage: Results Prospeo returns per page. Prospeo fixes this at 25 and charges one flat price per page.
	PerPage *int64 `json:"perPage,omitempty"`
	// TotalCount: Results matching the filters across all pages.
	TotalCount *int64 `json:"totalCount,omitempty"`
	// TotalPages: Pages of results behind these filters.
	TotalPages *int64 `json:"totalPages,omitempty"`
}

// CompanySearchProspeoCompanie is a generated object type.
type CompanySearchProspeoCompanie struct {
	// Attributes: What Prospeo detects about how the company sells.
	Attributes *CompanySearchProspeoCompanieAttributes `json:"attributes,omitempty"`
	// CompanyID: Prospeo's own company identifier. Send it back as this SKU's companyId input.
	CompanyID *string `json:"companyId,omitempty"`
	// CrunchbaseURL: Company Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// Description: Company description as the company writes it.
	Description *string `json:"description,omitempty"`
	// DescriptionAi: Prospeo's own AI-written company summary.
	DescriptionAi *string `json:"descriptionAi,omitempty"`
	// DescriptionSEO: Meta description from the company's website.
	DescriptionSEO *string `json:"descriptionSeo,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// EmailTech: How the company's email is hosted.
	EmailTech *CompanySearchProspeoCompanieEmailTech `json:"emailTech,omitempty"`
	// EmployeeCount: Employees Prospeo currently counts.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeCountOnProspeo: Employees of this company that Prospeo holds a profile for.
	EmployeeCountOnProspeo *int64 `json:"employeeCountOnProspeo,omitempty"`
	// EmployeeRange: Employee headcount band, e.g. 10000+.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// FacebookURL: Company Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// Funding: Funding history.
	Funding *CompanySearchProspeoCompanieFunding `json:"funding,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// InstagramURL: Company Instagram profile URL.
	InstagramURL *string `json:"instagramUrl,omitempty"`
	// JobPostings: Open roles Prospeo currently sees for the company.
	JobPostings *CompanySearchProspeoCompanieJobPostings `json:"jobPostings,omitempty"`
	// Keywords: Keywords Prospeo assigns the company.
	Keywords []string `json:"keywords,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Company headquarters.
	Location *CompanySearchProspeoCompanieLocation `json:"location,omitempty"`
	// NaicsCodes: NAICS classification codes for the company.
	NaicsCodes []string `json:"naicsCodes,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// OtherWebsites: Other domains the company owns.
	OtherWebsites []string `json:"otherWebsites,omitempty"`
	// PhoneHq: Headquarters switchboard number.
	PhoneHq *CompanySearchProspeoCompaniePhoneHq `json:"phoneHq,omitempty"`
	// RevenueRange: Annual revenue band in USD.
	RevenueRange *CompanySearchProspeoCompanieRevenueRange `json:"revenueRange,omitempty"`
	// RevenueRangePrinted: Annual revenue band as a display string.
	RevenueRangePrinted *string `json:"revenueRangePrinted,omitempty"`
	// SicCodes: SIC classification codes for the company.
	SicCodes []string `json:"sicCodes,omitempty"`
	// Technologies: Technologies Prospeo detects in the company's stack.
	Technologies []string `json:"technologies,omitempty"`
	// TwitterURL: Company X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Type: Ownership type, e.g. Private, Public, Non Profit.
	Type *string `json:"type,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
	// YoutubeURL: Company YouTube channel URL.
	YoutubeURL *string `json:"youtubeUrl,omitempty"`
}

// CompanySearchProspeoCompanieAttributes is a generated object type.
//
// What Prospeo detects about how the company sells.
type CompanySearchProspeoCompanieAttributes struct {
	// HasDemo: The website offers a demo.
	HasDemo *bool `json:"hasDemo,omitempty"`
	// HasDownloadable: The website offers a download.
	HasDownloadable *bool `json:"hasDownloadable,omitempty"`
	// HasFreeTrial: The website offers a free trial.
	HasFreeTrial *bool `json:"hasFreeTrial,omitempty"`
	// HasMobileApps: The company publishes mobile apps.
	HasMobileApps *bool `json:"hasMobileApps,omitempty"`
	// HasOnlineReviews: The company has online reviews.
	HasOnlineReviews *bool `json:"hasOnlineReviews,omitempty"`
	// HasPricing: The website publishes pricing.
	HasPricing *bool `json:"hasPricing,omitempty"`
	// IsB2b: The company sells to businesses.
	IsB2b *bool `json:"isB2b,omitempty"`
}

// CompanySearchProspeoCompanieEmailTech is a generated object type.
//
// How the company's email is hosted.
type CompanySearchProspeoCompanieEmailTech struct {
	// Domain: Domain the company's email addresses use.
	Domain *string `json:"domain,omitempty"`
	// MxProvider: Mail provider behind the domain's MX records.
	MxProvider *string `json:"mxProvider,omitempty"`
}

// CompanySearchProspeoCompanieFunding is a generated object type.
//
// Funding history.
type CompanySearchProspeoCompanieFunding struct {
	// Events: One entry per funding round.
	Events []CompanySearchProspeoCompanieFundingEvent `json:"events,omitempty"`
	// LatestStage: Most recent funding stage.
	LatestStage *string `json:"latestStage,omitempty"`
	// LatestUtc: UTC epoch timestamp in seconds (Unix time) of the most recent round. Multiply by 1000 for a JS Date in milliseconds.
	LatestUtc *float64 `json:"latestUtc,omitempty"`
	// Rounds: Number of funding rounds raised.
	Rounds *int64 `json:"rounds,omitempty"`
	// TotalRaised: Total capital raised, in USD.
	TotalRaised *float64 `json:"totalRaised,omitempty"`
	// TotalRaisedPrinted: Total capital raised as a display string.
	TotalRaisedPrinted *string `json:"totalRaisedPrinted,omitempty"`
}

// CompanySearchProspeoCompanieFundingEvent is a generated object type.
type CompanySearchProspeoCompanieFundingEvent struct {
	// Amount: Amount raised in USD.
	Amount *float64 `json:"amount,omitempty"`
	// AmountPrinted: Amount raised as a display string.
	AmountPrinted *string `json:"amountPrinted,omitempty"`
	// Link: Source URL for the round.
	Link *string `json:"link,omitempty"`
	// RaisedUtc: UTC epoch timestamp in seconds (Unix time) the round closed. Multiply by 1000 for a JS Date in milliseconds.
	RaisedUtc *float64 `json:"raisedUtc,omitempty"`
	// Stage: Round stage, e.g. Series E-J.
	Stage *string `json:"stage,omitempty"`
}

// CompanySearchProspeoCompanieJobPostings is a generated object type.
//
// Open roles Prospeo currently sees for the company.
type CompanySearchProspeoCompanieJobPostings struct {
	// ActiveCount: Open roles currently posted.
	ActiveCount *int64 `json:"activeCount,omitempty"`
	// ActiveTitles: Titles of the open roles.
	ActiveTitles []string `json:"activeTitles,omitempty"`
}

// CompanySearchProspeoCompanieLocation is a generated object type.
//
// Company headquarters.
type CompanySearchProspeoCompanieLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// RawAddress: Headquarters address as one display string.
	RawAddress *string `json:"rawAddress,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
}

// CompanySearchProspeoCompaniePhoneHq is a generated object type.
//
// Headquarters switchboard number.
type CompanySearchProspeoCompaniePhoneHq struct {
	// Country: Country the number belongs to.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 code for that country.
	CountryCode *string `json:"countryCode,omitempty"`
	// International: Number in international format.
	International *string `json:"international,omitempty"`
	// National: Number in national format.
	National *string `json:"national,omitempty"`
	// Phone: Phone number as Prospeo stores it.
	Phone *string `json:"phone,omitempty"`
}

// CompanySearchProspeoCompanieRevenueRange is a generated object type.
//
// Annual revenue band in USD.
type CompanySearchProspeoCompanieRevenueRange struct {
	// Max: Upper bound in USD.
	Max *float64 `json:"max,omitempty"`
	// Min: Lower bound in USD.
	Min *float64 `json:"min,omitempty"`
}

// CompanySearchQuickenrichInput is the request body for Company Search - QuickEnrich (company_search.quickenrich).
type CompanySearchQuickenrichInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// City: Filter on city name.
	City *CompanySearchQuickenrichInputCity `json:"city,omitempty"`
	// CompanyDomain: Filter on company website domain. Include only; exclude is rejected upstream.
	CompanyDomain *CompanySearchQuickenrichInputCompanyDomain `json:"companyDomain,omitempty"`
	// CompanyName: Filter on company name.
	CompanyName *CompanySearchQuickenrichInputCompanyName `json:"companyName,omitempty"`
	// Country: Filter on ISO 3166-1 alpha-2 country code, e.g. "US".
	Country *CompanySearchQuickenrichInputCountry `json:"country,omitempty"`
	// EmployeeCount: Filter on headcount band. Note these bands differ from the employeeCount string returned on a result.
	EmployeeCount *CompanySearchQuickenrichInputEmployeeCount `json:"employeeCount,omitempty"`
	// HomePageText: Filter on words found in the company home page text.
	HomePageText *CompanySearchQuickenrichInputHomePageText `json:"homePageText,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeFullText: Return the full home page text on each company instead of a snippet.
	IncludeFullText *bool `json:"includeFullText,omitempty"`
	// Industry: Filter on industry label. Values must match the QuickEnrich industry vocabulary exactly, e.g. "IT Services and IT Consulting".
	Industry *CompanySearchQuickenrichInputIndustry `json:"industry,omitempty"`
	// Limit: Maximum companies to return on this page. Every company returned is billed.
	Limit *int64 `json:"limit,omitempty"`
	// LinkedinBio: Filter on words found in the company LinkedIn bio.
	LinkedinBio *CompanySearchQuickenrichInputLinkedinBio `json:"linkedinBio,omitempty"`
	// Page: One-based result page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Revenue: Filter on revenue band.
	Revenue *CompanySearchQuickenrichInputRevenue `json:"revenue,omitempty"`
	// Services: Filter on the services a company lists.
	Services *CompanySearchQuickenrichInputServices `json:"services,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanySearchQuickenrichInputCity is a generated object type.
//
// Filter on city name.
type CompanySearchQuickenrichInputCity struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputCompanyDomain is a generated object type.
//
// Filter on company website domain. Include only; exclude is rejected upstream.
type CompanySearchQuickenrichInputCompanyDomain struct {
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputCompanyName is a generated object type.
//
// Filter on company name.
type CompanySearchQuickenrichInputCompanyName struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputCountry is a generated object type.
//
// Filter on ISO 3166-1 alpha-2 country code, e.g. "US".
type CompanySearchQuickenrichInputCountry struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputEmployeeCount is a generated object type.
//
// Filter on headcount band. Note these bands differ from the employeeCount string returned on a result.
type CompanySearchQuickenrichInputEmployeeCount struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputHomePageText is a generated object type.
//
// Filter on words found in the company home page text.
type CompanySearchQuickenrichInputHomePageText struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputIndustry is a generated object type.
//
// Filter on industry label. Values must match the QuickEnrich industry vocabulary exactly, e.g. "IT Services and IT Consulting".
type CompanySearchQuickenrichInputIndustry struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputLinkedinBio is a generated object type.
//
// Filter on words found in the company LinkedIn bio.
type CompanySearchQuickenrichInputLinkedinBio struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputRevenue is a generated object type.
//
// Filter on revenue band.
type CompanySearchQuickenrichInputRevenue struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichInputServices is a generated object type.
//
// Filter on the services a company lists.
type CompanySearchQuickenrichInputServices struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// CompanySearchQuickenrichData is the data payload for Company Search - QuickEnrich (company_search.quickenrich).
type CompanySearchQuickenrichData struct {
	// Companies: Companies on this page.
	Companies []CompanySearchQuickenrichCompanie `json:"companies"`
	// HasMore: Whether the upstream reports further pages beyond this one.
	HasMore bool `json:"hasMore"`
	// Page: One-based page this response covers.
	Page int64 `json:"page"`
	// PageSize: Records per page upstream applied.
	PageSize int64 `json:"pageSize"`
	// Total: Total records matching the request.
	Total int64 `json:"total"`
	// TotalPages: Total pages available.
	TotalPages int64 `json:"totalPages"`
}

// CompanySearchQuickenrichCompanie is a generated object type.
type CompanySearchQuickenrichCompanie struct {
	// City: City on the employer record.
	City *string `json:"city,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code on the employer record.
	Country *string `json:"country,omitempty"`
	// Domain: Company website domain.
	Domain *string `json:"domain,omitempty"`
	// Email: Work email address.
	Email *string `json:"email,omitempty"`
	// EmailDomain: Domain the work email resolves to.
	EmailDomain *string `json:"emailDomain,omitempty"`
	// EmployeeCount: Headcount band, e.g. "20 - 99". Upstream band vocabulary; "Not Available" means the band is unknown.
	EmployeeCount *string `json:"employeeCount,omitempty"`
	// FinalEmailDomain: Domain the company's email addresses finally resolve to after redirects.
	FinalEmailDomain *string `json:"finalEmailDomain,omitempty"`
	// HomePageText: Home page text. A snippet unless includeFullText was set.
	HomePageText *string `json:"homePageText,omitempty"`
	// Industry: Industry label.
	Industry *string `json:"industry,omitempty"`
	// LinkedinBio: Company LinkedIn bio snippet.
	LinkedinBio *string `json:"linkedinBio,omitempty"`
	// LinkedinURL: Person's LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// Phone: Direct business phone line held for the person. Mostly desk lines; read phoneType before treating it as a mobile.
	Phone *string `json:"phone,omitempty"`
	// Region: State or region code on the employer record.
	Region *string `json:"region,omitempty"`
	// Revenue: Revenue band, e.g. "1 - 2.5 Million". Upstream band vocabulary; "Not Available" means the band is unknown.
	Revenue *string `json:"revenue,omitempty"`
	// ServiceCount: How many services the company lists.
	ServiceCount *int64 `json:"serviceCount,omitempty"`
	// Services: Services the company lists. Passed through untyped: every captured response so far has this empty, so the element shape is unverified.
	Services any `json:"services,omitempty"`
}

// CompanySearchTheirstackInput is the request body for Company Search - TheirStack (company_search.theirstack).
type CompanySearchTheirstackInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyCountryCodeNot: Return companies whose HQ country code is not any of the ones passed here, case sensitive. Pass ISO2 country codes.
	CompanyCountryCodeNot []string `json:"companyCountryCodeNot,omitempty"`
	// CompanyCountryCodeOr: Return companies whose HQ country code is any of the ones passed here, case sensitive. Pass ISO2 country codes.
	CompanyCountryCodeOr []string `json:"companyCountryCodeOr,omitempty"`
	// CompanyDescriptionPatternAccentInsensitive: Set to True to make company description searches accent insensitive. For example, "á" will match "a" as well.
	CompanyDescriptionPatternAccentInsensitive *bool `json:"companyDescriptionPatternAccentInsensitive,omitempty"`
	// CompanyDescriptionPatternNot: Case-insensitive patterns to match in the company description. Will return companies that match any of the patterns.
	CompanyDescriptionPatternNot []string `json:"companyDescriptionPatternNot,omitempty"`
	// CompanyDescriptionPatternOr: Case-insensitive patterns to match in the company description. Will return companies that match any of the patterns.
	CompanyDescriptionPatternOr []string `json:"companyDescriptionPatternOr,omitempty"`
	// CompanyDomainNot: Only return companies that don't match these domains exactly. It accepts full urls (https://www.google.com/) and emails (john.polo@gmail.com).
	CompanyDomainNot []string `json:"companyDomainNot,omitempty"`
	// CompanyDomainOr: Only return companies that match these domains exactly. It accepts full urls (https://www.google.com/) and emails (john.polo@gmail.com). This filter acts as an OR filter, so if you pass more than one company domain, it will return companies that match any of the domains.
	CompanyDomainOr []string `json:"companyDomainOr,omitempty"`
	// CompanyIDOr: Only return companies that match these IDs exactly. This filter acts as an OR filter, so if you pass more than one company ID, it will return companies that match any of the IDs.
	CompanyIDOr []string `json:"companyIdOr,omitempty"`
	// CompanyInvestorsOr: Investors of the company
	CompanyInvestorsOr []string `json:"companyInvestorsOr,omitempty"`
	// CompanyInvestorsPartialMatchOr: Investors of the company. Will return companies for which any of their investors contains any of the substrings passed here. For example, if you pass 'andree', all funds that match it (like 'Andreessen Horowitz', 'Andreessen Horowitz LLC', etc).
	CompanyInvestorsPartialMatchOr []string `json:"companyInvestorsPartialMatchOr,omitempty"`
	// CompanyKeywordSlugAnd: Return results from companies that have mentioned all of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	CompanyKeywordSlugAnd []string `json:"companyKeywordSlugAnd,omitempty"`
	// CompanyKeywordSlugNot: Return results from companies that haven't mentioned any of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	CompanyKeywordSlugNot []string `json:"companyKeywordSlugNot,omitempty"`
	// CompanyKeywordSlugOr: Return results from companies that have mentioned any of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	CompanyKeywordSlugOr []string `json:"companyKeywordSlugOr,omitempty"`
	// CompanyLinkedinURLExists: (Use `property_exists_or / property_exists_and` instead) Only return companies with a LinkedIn URL
	CompanyLinkedinURLExists *bool `json:"companyLinkedinUrlExists,omitempty"`
	// CompanyLinkedinURLOr: Return companies whose LinkedIn URL matches any of the slugs passed here. Can also pass full LinkedIn company URLs.
	CompanyLinkedinURLOr []string `json:"companyLinkedinUrlOr,omitempty"`
	// CompanyListIDNot: Return companies that don't belong to any of the company lists passed here
	CompanyListIDNot []int64 `json:"companyListIdNot,omitempty"`
	// CompanyListIDOr: Return companies that belong to any of the company lists passed here
	CompanyListIDOr []int64 `json:"companyListIdOr,omitempty"`
	// CompanyLocationPatternOr: Return companies whose city matches any of the patterns passed here. Case insensitive. For example, if you pass 'san francisco', it will return companies whose city is 'San Francisco', 'San Francisco Bay Area', etc.
	CompanyLocationPatternOr []string `json:"companyLocationPatternOr,omitempty"`
	// CompanyNameCaseInsensitiveOr: Only return companies that match these names exactly, case-insensitively.
	CompanyNameCaseInsensitiveOr []string `json:"companyNameCaseInsensitiveOr,omitempty"`
	// CompanyNameNot: Only return companies that don't match these names exactly, case-sensitively.
	CompanyNameNot []string `json:"companyNameNot,omitempty"`
	// CompanyNameOr: Only return companies that match these names exactly, case-sensitively. This filter acts as an OR filter, so if you pass more than one company name, it will return companies that match any of the names.
	CompanyNameOr []string `json:"companyNameOr,omitempty"`
	// CompanyNamePartialMatchNot: Company names. Will return companies whose name doesn't contain any of the the substrings passed here, case-insensitively. For example, if you pass 'google', it will exclude 'Google', 'Google LLC', 'Google Inc', etc.
	CompanyNamePartialMatchNot []string `json:"companyNamePartialMatchNot,omitempty"`
	// CompanyNamePartialMatchOr: Company names. Will return companies whose name contain any of the the substrings passed here, case-insensitively. For example, if you pass "google", it will return "Google", "Google LLC", "Google Inc", etc.
	CompanyNamePartialMatchOr []string `json:"companyNamePartialMatchOr,omitempty"`
	// CompanyTagsOr: Return companies that match any of these keywords
	CompanyTagsOr []string `json:"companyTagsOr,omitempty"`
	// CompanyTechnologySlugAnd: Will return jobs from companies that that have mentioned all of these technologies in their jobs (not necessarily in the jobs returned). Case sensitive. Pass slugs. Check out all the technologies we track at GET /v0/catalog/technologies. Deprecated: use company_keyword_slug_and instead.
	CompanyTechnologySlugAnd []string `json:"companyTechnologySlugAnd,omitempty"`
	// CompanyTechnologySlugNot: Will return jobs from companies that that haven't mentioned any of these technologies in their jobs. Case sensitive. Pass slugs. Check out all the technologies we track at GET /v0/catalog/technologies. Deprecated: use company_keyword_slug_not instead.
	CompanyTechnologySlugNot []string `json:"companyTechnologySlugNot,omitempty"`
	// CompanyTechnologySlugOr: Will return jobs from companies that that have mentioned any of these technologies in their jobs (not necessarily in the jobs returned). Case sensitive. Pass slugs. Check out all the technologies we track at GET /v0/catalog/technologies. Deprecated: use company_keyword_slug_or instead.
	CompanyTechnologySlugOr []string `json:"companyTechnologySlugOr,omitempty"`
	// CompanyType: Filter by company type.
	CompanyType *string `json:"companyType,omitempty"`
	// ExpandTechnologySlugs: Specify technology slugs to include detailed technology usage information for each company. The response will include a 'technologies_found' field containing metrics like confidence score, ranking, and job count for each specified technology. Note: If a technology is not listed for a company, it means that company does not use that technology. This feature is useful for enriching company data with their technology stack details.
	ExpandTechnologySlugs []string `json:"expandTechnologySlugs,omitempty"`
	// FundingStageOr: Funding stages of companies returned. Possible values: ['angel', 'convertible_note', 'debt_financing', 'equity_crowdfunding', 'other', 'private_equity', 'seed', 'series_a', 'series_b', 'series_c', 'series_d', 'series_e', 'series_f', 'series_g', 'series_h', 'venture_round_not_specified', 'series_i', 'series_j', 'undisclosed', 'series_unknown', 'pre_seed', 'post_ipo_secondary', 'post_ipo_equity', 'post_ipo_debt', 'non_equity_assistance', 'late_vc', 'initial_coin_offering', 'growth_equity_vc', 'grant', 'early_vc', 'corporate_round', 'secondary_market', 'product_crowdfunding']
	FundingStageOr []string `json:"fundingStageOr,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeTotalResults: When enabled, calculates and returns `total_results` and `total_companies` fields in the response. WARNING: This significantly slows down responses as it requires reading the entire dataset. Recommended usage: enable only for the initial request to get totals, then disable for subsequent pagination requests.
	IncludeTotalResults *bool `json:"includeTotalResults,omitempty"`
	// IndustryIDNot: Industry ids to exclude. You can use any of LinkedIn's Industry Codes V2 or GET /v0/catalog/industries
	IndustryIDNot []int64 `json:"industryIdNot,omitempty"`
	// IndustryIDOr: Industry codes. You can use any of LinkedIn's Industry Codes V2 or GET /v0/catalog/industries
	IndustryIDOr []int64 `json:"industryIdOr,omitempty"`
	// IndustryNot: Names of industries, case-insensitive. Results will exclude companies that belong to any of the industries specified in this parameter. Available values: GET /v0/catalog/industries WARNING: Deprecated parameter. Use the industry_id_not field instead.
	IndustryNot []string `json:"industryNot,omitempty"`
	// IndustryOr: Names of industries, case-insensitive. Results will only include companies that belong to any of the industries specified in this parameter. Available values: GET /v0/catalog/industries WARNING: Deprecated parameter. Use the industry_id_or field instead.
	IndustryOr []string       `json:"industryOr,omitempty"`
	JobFilters map[string]any `json:"jobFilters,omitempty"`
	// KeywordSlugAnd: Return results from companies that have mentioned all of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	KeywordSlugAnd []string `json:"keywordSlugAnd,omitempty"`
	// KeywordSlugNot: Return results from companies that haven't mentioned any of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	KeywordSlugNot []string `json:"keywordSlugNot,omitempty"`
	// KeywordSlugOr: Return results from companies that have mentioned any of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	KeywordSlugOr []string `json:"keywordSlugOr,omitempty"`
	// LastFundingRoundDateGte: Only return companies whose last funding round date is after or on this date. Format: 'YYYY-MM-DD'
	LastFundingRoundDateGte *string `json:"lastFundingRoundDateGte,omitempty"`
	// LastFundingRoundDateLte: Only return companies whose last funding round date is before or on this date. Format: 'YYYY-MM-DD'
	LastFundingRoundDateLte *string `json:"lastFundingRoundDateLte,omitempty"`
	// Limit: Rows to return on this page, up to TheirStack's maximum of 500. Every row returned is billed.
	Limit *int64 `json:"limit,omitempty"`
	// MaxEmployeeCount: Maximum number of employees in a company
	MaxEmployeeCount *int64 `json:"maxEmployeeCount,omitempty"`
	// MaxEmployeeCountOrNull: Maximum number of employees in a company. If we don't have company size information, we will return it as well.
	MaxEmployeeCountOrNull *int64 `json:"maxEmployeeCountOrNull,omitempty"`
	// MaxFundingUSD: Maximum company funding, in USD
	MaxFundingUSD *int64 `json:"maxFundingUsd,omitempty"`
	// MaxRevenueUSD: Maximum company revenue, in USD
	MaxRevenueUSD *int64 `json:"maxRevenueUsd,omitempty"`
	// MinEmployeeCount: Minimum number of employees in a company
	MinEmployeeCount *int64 `json:"minEmployeeCount,omitempty"`
	// MinEmployeeCountOrNull: Minimum number of employees in a company. If we don't have company size information, we will return it as well.
	MinEmployeeCountOrNull *int64 `json:"minEmployeeCountOrNull,omitempty"`
	// MinFundingUSD: Minimum company funding, in USD
	MinFundingUSD *int64 `json:"minFundingUsd,omitempty"`
	// MinRevenueUSD: Minimum company revenue, in USD
	MinRevenueUSD *int64 `json:"minRevenueUsd,omitempty"`
	// Offset: Number of results to skip. Required for offset-based pagination.
	Offset *int64 `json:"offset,omitempty"`
	// OnlyYcCompanies: Only return YC companies
	OnlyYcCompanies *bool `json:"onlyYcCompanies,omitempty"`
	// OrderBy: List of column objects. You can pass several columns to order by, in order of priority. Only `field` is required, `desc` is True by default
	OrderBy []string `json:"orderBy,omitempty"`
	// Page: Page number. Required when using page-based pagination.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PropertyExistsAnd: Return companies that have all of these fields not null. For example, if you pass ['domain', 'linkedin_url'], it will return companies that have both domain AND linkedin_url set.
	PropertyExistsAnd []string `json:"propertyExistsAnd,omitempty"`
	// PropertyExistsOr: Return companies that have any of these fields not null. For example, if you pass ['domain', 'linkedin_url'], it will return companies that have a domain OR a linkedin_url set.
	PropertyExistsOr []string `json:"propertyExistsOr,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// TechFilters: Filter by technologies and buying intent topics detected for the company
	TechFilters map[string]any `json:"techFilters,omitempty"`
	// TechnologySlugAnd: Return results from companies that have mentioned all of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	TechnologySlugAnd []string `json:"technologySlugAnd,omitempty"`
	// TechnologySlugNot: Return results from companies that haven't mentioned any of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	TechnologySlugNot []string `json:"technologySlugNot,omitempty"`
	// TechnologySlugOr: Return results from companies that have mentioned any of these keywords in their jobs. Case sensitive. Pass slugs. Check out all the keywords we track at GET /v0/catalog/keywords
	TechnologySlugOr []string `json:"technologySlugOr,omitempty"`
}

// CompanySearchTheirstackData is the data payload for Company Search - TheirStack (company_search.theirstack).
type CompanySearchTheirstackData struct {
	// Companies: Matching companies with TheirStack's firmographic record and the technology and keyword slugs found in their job posts.
	Companies []CompanySearchTheirstackCompanie `json:"companies"`
	// TotalCompanies: Distinct companies matching the filters. TheirStack computes it only when you send includeTotalResults.
	TotalCompanies *int64 `json:"totalCompanies,omitempty"`
	// TotalResults: Rows matching the filters across all pages. TheirStack computes it only when you send includeTotalResults, and omits it otherwise.
	TotalResults *int64 `json:"totalResults,omitempty"`
	// TruncatedCompanies: Companies TheirStack withheld because the plan's result ceiling was reached.
	TruncatedCompanies *int64 `json:"truncatedCompanies,omitempty"`
	// TruncatedResults: Rows TheirStack withheld because the plan's result ceiling was reached.
	TruncatedResults *int64 `json:"truncatedResults,omitempty"`
}

// CompanySearchTheirstackCompanie is a generated object type.
type CompanySearchTheirstackCompanie struct {
	// AlexaRanking: Alexa traffic rank for the company website.
	AlexaRanking *int64 `json:"alexaRanking,omitempty"`
	// AnnualRevenueReadable: Estimated annual revenue as a display string, e.g. 4.2M.
	AnnualRevenueReadable *string `json:"annualRevenueReadable,omitempty"`
	// AnnualRevenueUSD: Estimated annual revenue in USD.
	AnnualRevenueUSD *float64 `json:"annualRevenueUsd,omitempty"`
	// ApolloID: Apollo's identifier for the same company.
	ApolloID *string `json:"apolloId,omitempty"`
	// City: Headquarters city.
	City *string `json:"city,omitempty"`
	// CompanyID: TheirStack's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyKeywords: Keywords TheirStack assigns the company.
	CompanyKeywords []string `json:"companyKeywords,omitempty"`
	// CompanyTags: Tags TheirStack assigns the company.
	CompanyTags []string `json:"companyTags,omitempty"`
	// Country: Headquarters country.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// EmployeeCount: Employees TheirStack currently counts.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeCountRange: Employee headcount band, e.g. 201-500.
	EmployeeCountRange *string `json:"employeeCountRange,omitempty"`
	// FoundedYear: Year the company was founded.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// FundingStage: Most recent funding stage, e.g. series_b.
	FundingStage *string `json:"fundingStage,omitempty"`
	// HasBlurredData: True when TheirStack redacted part of the record on this plan.
	HasBlurredData *bool `json:"hasBlurredData,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// IndustryID: TheirStack's identifier for that industry.
	IndustryID *string `json:"industryId,omitempty"`
	// Investors: Investors TheirStack records for the company.
	Investors []string `json:"investors,omitempty"`
	// IsRecruitingAgency: True when TheirStack classifies the company as a recruiting agency rather than a direct employer.
	IsRecruitingAgency *bool `json:"isRecruitingAgency,omitempty"`
	// KeywordSlugs: Keyword slugs found in the company's job posts. These are the values the keyword filters take.
	KeywordSlugs []string `json:"keywordSlugs,omitempty"`
	// LastFundingRoundReadable: Most recent round size as a display string, e.g. $15M.
	LastFundingRoundReadable *string `json:"lastFundingRoundReadable,omitempty"`
	// LastFundingRoundUtc: UTC epoch timestamp in seconds (Unix time) of the most recent funding round. Multiply by 1000 for a JS Date in milliseconds.
	LastFundingRoundUtc *float64 `json:"lastFundingRoundUtc,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// LongDescription: Company description as the company writes it.
	LongDescription *string `json:"longDescription,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// NumBuyingIntentTopics: Distinct buying-intent topics detected in the company's job posts.
	NumBuyingIntentTopics *int64 `json:"numBuyingIntentTopics,omitempty"`
	// NumJobs: Job posts TheirStack holds for the company, all time.
	NumJobs *int64 `json:"numJobs,omitempty"`
	// NumJobsFound: Job posts of this company that matched your job filters, when you sent any.
	NumJobsFound *int64 `json:"numJobsFound,omitempty"`
	// NumJobsLast30Days: Job posts published in the last 30 days.
	NumJobsLast30Days *int64 `json:"numJobsLast30Days,omitempty"`
	// NumKeywords: Distinct keywords detected in the company's job posts.
	NumKeywords *int64 `json:"numKeywords,omitempty"`
	// NumTechnologies: Distinct technologies detected in the company's job posts.
	NumTechnologies *int64 `json:"numTechnologies,omitempty"`
	// PossibleDomains: Every domain TheirStack associates with the company.
	PossibleDomains []string `json:"possibleDomains,omitempty"`
	// PostalCode: Headquarters postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// PubliclyTradedExchange: Exchange the company lists on.
	PubliclyTradedExchange *string `json:"publiclyTradedExchange,omitempty"`
	// PubliclyTradedSymbol: Stock ticker, for listed companies.
	PubliclyTradedSymbol *string `json:"publiclyTradedSymbol,omitempty"`
	// SEODescription: Meta description from the company's website.
	SEODescription *string `json:"seoDescription,omitempty"`
	// TechnologiesFound: The technologies from your technology filters that this company was matched on. Empty unless you filtered by technology.
	TechnologiesFound []CompanySearchTheirstackCompanieTechnologiesFound `json:"technologiesFound,omitempty"`
	// TechnologyNames: Human-readable names for those technologies.
	TechnologyNames []string `json:"technologyNames,omitempty"`
	// TechnologySlugs: Technology slugs found in the company's job posts. These are the values the technology filters take.
	TechnologySlugs []string `json:"technologySlugs,omitempty"`
	// TotalFundingUSD: Total capital raised, in USD.
	TotalFundingUSD *float64 `json:"totalFundingUsd,omitempty"`
	// URL: Company website URL.
	URL *string `json:"url,omitempty"`
	// URLSource: Where TheirStack sourced the company website URL.
	URLSource *string `json:"urlSource,omitempty"`
	// YcBatch: Y Combinator batch, e.g. W20, for companies that went through it.
	YcBatch *string `json:"ycBatch,omitempty"`
}

// CompanySearchTheirstackCompanieTechnologiesFound is a generated object type.
type CompanySearchTheirstackCompanieTechnologiesFound struct {
	// Category: Category the technology sits in.
	Category *string `json:"category,omitempty"`
	// CategorySlug: Slug for that category.
	CategorySlug *string `json:"categorySlug,omitempty"`
	// Confidence: How sure TheirStack is that the company uses it: high, medium or low.
	Confidence *string `json:"confidence,omitempty"`
	// FirstFoundUtc: UTC epoch timestamp in seconds (Unix time) the technology was first seen. Multiply by 1000 for a JS Date in milliseconds.
	FirstFoundUtc *float64 `json:"firstFoundUtc,omitempty"`
	// Image: Technology logo URL.
	Image *string `json:"image,omitempty"`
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
	// Name: Technology name.
	Name *string `json:"name"`
	// ParentCategory: Parent category.
	ParentCategory *string `json:"parentCategory,omitempty"`
	// ParentCategorySlug: Slug for that parent category.
	ParentCategorySlug *string `json:"parentCategorySlug,omitempty"`
	// RankWithinCategory: Rank among the company's technologies in the same category, 1 being the most used.
	RankWithinCategory *int64 `json:"rankWithinCategory,omitempty"`
	// RelativeOccurrenceWithinCategory: Share of the company's mentions within this category that are of this technology, 0 to 1.
	RelativeOccurrenceWithinCategory *float64 `json:"relativeOccurrenceWithinCategory,omitempty"`
	// Score: TheirStack's own relevance score for the match.
	Score *float64 `json:"score,omitempty"`
	// Slug: Technology slug. This is the value the technology filters take.
	Slug *string `json:"slug,omitempty"`
	// Thumbnail: Smaller technology logo URL.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// Type: Whether the row is a technology or a buying-intent keyword.
	Type *string `json:"type,omitempty"`
}

// CompanySearchNamespace exposes typed methods for the companySearch platform.
type CompanySearchNamespace struct {
	client *Client
}

// AiArk calls Company Search - AI Ark (slug "company_search.ai_ark").
//
// Search companies by name, lookalike domains, account filters, and saved-list filters.
func (n *CompanySearchNamespace) AiArk(ctx context.Context, input CompanySearchAiArkInput, opts ...RequestOption) (*RunResult[CompanySearchAiArkData], error) {
	return runTyped[CompanySearchAiArkData](ctx, n.client, "company_search.ai_ark", input, opts...)
}

// Aviato calls Company Search - Aviato (slug "company_search.aviato").
//
// Search Aviato's company database by name, headquarters location, industry and headcount, up to 250 companies per page for one flat price. Aviato allows 10 searches a minute and 300 an hour across all callers.
func (n *CompanySearchNamespace) Aviato(ctx context.Context, input CompanySearchAviatoInput, opts ...RequestOption) (*RunResult[CompanySearchAviatoData], error) {
	return runTyped[CompanySearchAviatoData](ctx, n.client, "company_search.aviato", input, opts...)
}

// Crustdata calls Company Search - Crustdata (slug "company_search.crustdata").
//
// Search companies by structured filters with cursor pagination.
func (n *CompanySearchNamespace) Crustdata(ctx context.Context, input CompanySearchCrustdataInput, opts ...RequestOption) (*RunResult[CompanySearchCrustdataData], error) {
	return runTyped[CompanySearchCrustdataData](ctx, n.client, "company_search.crustdata", input, opts...)
}

// IterCrustdata iterates items across pages for Company Search - Crustdata (slug "company_search.crustdata").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search companies by structured filters with cursor pagination.
func (n *CompanySearchNamespace) IterCrustdata(ctx context.Context, input CompanySearchCrustdataInput, opts ...RequestOption) *Paginator[CompanySearchCrustdataCompanie, CompanySearchCrustdataData] {
	return newPaginator[CompanySearchCrustdataCompanie, CompanySearchCrustdataData](n.client, "company_search.crustdata", input, "companies", "nextCursor", opts...)
}

// CrustdataV3 calls Company Search - Crustdata v3 (legacy) (slug "company_search.crustdata_v3").
//
// Search companies by structured filters with cursor pagination.
func (n *CompanySearchNamespace) CrustdataV3(ctx context.Context, input CompanySearchCrustdataV3Input, opts ...RequestOption) (*RunResult[CompanySearchCrustdataV3Data], error) {
	return runTyped[CompanySearchCrustdataV3Data](ctx, n.client, "company_search.crustdata_v3", input, opts...)
}

// IterCrustdataV3 iterates items across pages for Company Search - Crustdata v3 (legacy) (slug "company_search.crustdata_v3").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search companies by structured filters with cursor pagination.
func (n *CompanySearchNamespace) IterCrustdataV3(ctx context.Context, input CompanySearchCrustdataV3Input, opts ...RequestOption) *Paginator[CompanySearchCrustdataV3Companie, CompanySearchCrustdataV3Data] {
	return newPaginator[CompanySearchCrustdataV3Companie, CompanySearchCrustdataV3Data](n.client, "company_search.crustdata_v3", input, "companies", "nextCursor", opts...)
}

// Fullenrich calls Company Search - FullEnrich (slug "company_search.fullenrich").
//
// Build an account list from FullEnrich by name, domain, industry, specialty, ownership type, headcount, founding year and headquarters, with full firmographics and every office on each row. Billed per company returned.
func (n *CompanySearchNamespace) Fullenrich(ctx context.Context, input CompanySearchFullenrichInput, opts ...RequestOption) (*RunResult[CompanySearchFullenrichData], error) {
	return runTyped[CompanySearchFullenrichData](ctx, n.client, "company_search.fullenrich", input, opts...)
}

// IterFullenrich iterates items across pages for Company Search - FullEnrich (slug "company_search.fullenrich").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Build an account list from FullEnrich by name, domain, industry, specialty, ownership type, headcount, founding year and headquarters, with full firmographics and every office on each row. Billed per company returned.
func (n *CompanySearchNamespace) IterFullenrich(ctx context.Context, input CompanySearchFullenrichInput, opts ...RequestOption) *Paginator[CompanySearchFullenrichCompanie, CompanySearchFullenrichData] {
	return newPaginator[CompanySearchFullenrichCompanie, CompanySearchFullenrichData](n.client, "company_search.fullenrich", input, "companies", "nextCursor", opts...)
}

// Peopledatalabs calls Company Search - People Data Labs (slug "company_search.peopledatalabs").
//
// Search People Data Labs' company dataset with SQL or an Elasticsearch query and get the full firmographic record back, including funding history and the headcount growth, tenure and churn series. Billed per company returned.
func (n *CompanySearchNamespace) Peopledatalabs(ctx context.Context, input CompanySearchPeopledatalabsInput, opts ...RequestOption) (*RunResult[CompanySearchPeopledatalabsData], error) {
	return runTyped[CompanySearchPeopledatalabsData](ctx, n.client, "company_search.peopledatalabs", input, opts...)
}

// Prospeo calls Company Search - Prospeo (slug "company_search.prospeo").
//
// Build an account list from Prospeo by industry, headcount, revenue, location, technology, funding and hiring activity. One flat price per page of 25.
func (n *CompanySearchNamespace) Prospeo(ctx context.Context, input CompanySearchProspeoInput, opts ...RequestOption) (*RunResult[CompanySearchProspeoData], error) {
	return runTyped[CompanySearchProspeoData](ctx, n.client, "company_search.prospeo", input, opts...)
}

// Quickenrich calls Company Search - QuickEnrich (slug "company_search.quickenrich").
//
// Find companies by name, domain, industry, headcount, revenue, services, or location, and get back their site, LinkedIn, and contact details. Billed per company returned.
func (n *CompanySearchNamespace) Quickenrich(ctx context.Context, input CompanySearchQuickenrichInput, opts ...RequestOption) (*RunResult[CompanySearchQuickenrichData], error) {
	return runTyped[CompanySearchQuickenrichData](ctx, n.client, "company_search.quickenrich", input, opts...)
}

// Theirstack calls Company Search - TheirStack (slug "company_search.theirstack").
//
// Build an account list from TheirStack by the technologies, keywords and buying-intent topics a company mentions in its job posts, plus headcount, revenue, funding, industry and location. Billed per company returned.
func (n *CompanySearchNamespace) Theirstack(ctx context.Context, input CompanySearchTheirstackInput, opts ...RequestOption) (*RunResult[CompanySearchTheirstackData], error) {
	return runTyped[CompanySearchTheirstackData](ctx, n.client, "company_search.theirstack", input, opts...)
}
