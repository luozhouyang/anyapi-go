// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// CompanyEnrichmentAviatoInput is the request body for Company Enrichment - Aviato (company_enrichment.aviato).
type CompanyEnrichmentAviatoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentAviatoData is the data payload for Company Enrichment - Aviato (company_enrichment.aviato).
type CompanyEnrichmentAviatoData struct {
	// AlternateNames: Other names the company is known by.
	AlternateNames []string `json:"alternateNames,omitempty"`
	// City: Headquarters city.
	City *string `json:"city,omitempty"`
	// CompanyID: Aviato company id. Send it back as the companyId input of any Aviato company SKU.
	CompanyID *string `json:"companyId,omitempty"`
	// Country: Headquarters country.
	Country *string `json:"country,omitempty"`
	// CrunchbaseURL: Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// CustomerTypes: Customer types served, e.g. B2B.
	CustomerTypes []string `json:"customerTypes,omitempty"`
	// Description: Company description.
	Description *string `json:"description,omitempty"`
	// Domain: Primary website domain.
	Domain *string `json:"domain,omitempty"`
	// EmployeesMax: High end of the company's stated employee range.
	EmployeesMax *int64 `json:"employeesMax,omitempty"`
	// EmployeesMin: Low end of the company's stated employee range.
	EmployeesMin *int64 `json:"employeesMin,omitempty"`
	// FacebookLikes: Facebook page likes.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookURL: Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// FinancingStatus: Financing status, e.g. Venture Capital-Backed.
	FinancingStatus *string `json:"financingStatus,omitempty"`
	// FoundedUtc: When the company was founded. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FoundedUtc *float64 `json:"foundedUtc,omitempty"`
	// FundingRoundCount: Number of funding rounds.
	FundingRoundCount *int64 `json:"fundingRoundCount,omitempty"`
	// Headcount: Current employee count.
	Headcount *int64 `json:"headcount,omitempty"`
	// HeadcountGrowth: Headcount change over recent periods.
	HeadcountGrowth *CompanyEnrichmentAviatoDataHeadcountGrowth `json:"headcountGrowth,omitempty"`
	// HeadcountHistory: Monthly headcount history, oldest first.
	HeadcountHistory []CompanyEnrichmentAviatoHeadcountHistory `json:"headcountHistory,omitempty"`
	// Industries: Aviato industry labels, e.g. Software & SaaS.
	Industries []string `json:"industries,omitempty"`
	// InvestorCount: Number of investors.
	InvestorCount *int64 `json:"investorCount,omitempty"`
	// IsAcquired: True when the company has been acquired.
	IsAcquired *bool `json:"isAcquired,omitempty"`
	// IsExited: True when the company has exited.
	IsExited *bool `json:"isExited,omitempty"`
	// IsGovernment: True for a government body.
	IsGovernment *bool `json:"isGovernment,omitempty"`
	// IsNonProfit: True for a non-profit.
	IsNonProfit *bool `json:"isNonProfit,omitempty"`
	// IsShutDown: True when the company has shut down.
	IsShutDown *bool `json:"isShutDown,omitempty"`
	// JobOpenings: Open job listings.
	JobOpenings []CompanyEnrichmentAviatoJobOpening `json:"jobOpenings,omitempty"`
	// LatestDealAmountUSD: Size of the latest deal, in USD.
	LatestDealAmountUSD *float64 `json:"latestDealAmountUsd,omitempty"`
	// LatestDealType: Type of the latest deal, e.g. Series E.
	LatestDealType *string `json:"latestDealType,omitempty"`
	// LatestDealUtc: When the latest deal closed. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LatestDealUtc *float64 `json:"latestDealUtc,omitempty"`
	// LegalName: Registered legal name.
	LegalName *string `json:"legalName,omitempty"`
	// LinkedinCompanyID: LinkedIn's own numeric identifier for the company page.
	LinkedinCompanyID *string `json:"linkedinCompanyId,omitempty"`
	// LinkedinFollowers: LinkedIn followers.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinIndustries: Industries the company lists on LinkedIn.
	LinkedinIndustries []string `json:"linkedinIndustries,omitempty"`
	// LinkedinURL: LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// LinkedinUsername: LinkedIn company page vanity name.
	LinkedinUsername *string `json:"linkedinUsername,omitempty"`
	// MonthlyWebVisits: Estimated website visits in the latest month.
	MonthlyWebVisits *int64 `json:"monthlyWebVisits,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// Offices: Office locations.
	Offices []CompanyEnrichmentAviatoOffice `json:"offices,omitempty"`
	// OwnershipStatus: Ownership status, e.g. Privately Held (backing).
	OwnershipStatus *string `json:"ownershipStatus,omitempty"`
	// Region: Headquarters state or region.
	Region *string `json:"region,omitempty"`
	// Revenue: Estimated annual revenue range in USD, or null when Aviato holds no estimate.
	Revenue *CompanyEnrichmentAviatoDataRevenue `json:"revenue,omitempty"`
	// Status: Operating status, e.g. active.
	Status *string `json:"status,omitempty"`
	// Tagline: One-line tagline.
	Tagline *string `json:"tagline,omitempty"`
	// TargetMarkets: Target markets, e.g. business.
	TargetMarkets []string `json:"targetMarkets,omitempty"`
	// Technologies: Technologies the company is seen using.
	Technologies []string `json:"technologies,omitempty"`
	// TotalFundingUSD: Total funding raised, in USD.
	TotalFundingUSD *float64 `json:"totalFundingUsd,omitempty"`
	// TwitterFollowers: X (Twitter) followers.
	TwitterFollowers *int64 `json:"twitterFollowers,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanyEnrichmentAviatoDataHeadcountGrowth is a generated object type.
//
// Headcount change over recent periods.
type CompanyEnrichmentAviatoDataHeadcountGrowth struct {
	// MonthlyChange: Change in headcount over the last month.
	MonthlyChange *float64 `json:"monthlyChange,omitempty"`
	// MonthlyPercent: Change in headcount over the last month, as a fraction (0.18 is 18 percent).
	MonthlyPercent *float64 `json:"monthlyPercent,omitempty"`
	// QuarterlyChange: Change in headcount over the last three months.
	QuarterlyChange *float64 `json:"quarterlyChange,omitempty"`
	// QuarterlyPercent: Change in headcount over the last three months, as a fraction (0.18 is 18 percent).
	QuarterlyPercent *float64 `json:"quarterlyPercent,omitempty"`
	// YearlyChange: Change in headcount over the last year.
	YearlyChange *float64 `json:"yearlyChange,omitempty"`
	// YearlyPercent: Change in headcount over the last year, as a fraction (0.18 is 18 percent).
	YearlyPercent *float64 `json:"yearlyPercent,omitempty"`
}

// CompanyEnrichmentAviatoHeadcountHistory is a generated object type.
type CompanyEnrichmentAviatoHeadcountHistory struct {
	// Headcount: Employee count that month.
	Headcount *int64 `json:"headcount,omitempty"`
	// MonthUtc: Start of the month. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	MonthUtc *float64 `json:"monthUtc,omitempty"`
}

// CompanyEnrichmentAviatoJobOpening is a generated object type.
type CompanyEnrichmentAviatoJobOpening struct {
	// IsRemote: True when the job is remote.
	IsRemote *bool `json:"isRemote,omitempty"`
	// Title: Job title.
	Title *string `json:"title,omitempty"`
	// URL: Job listing URL.
	URL *string `json:"url,omitempty"`
}

// CompanyEnrichmentAviatoOffice is a generated object type.
type CompanyEnrichmentAviatoOffice struct {
	// City: Office city.
	City *string `json:"city,omitempty"`
	// Country: Office country code, e.g. US.
	Country *string `json:"country,omitempty"`
	// Headquarters: True for the headquarters.
	Headquarters *bool `json:"headquarters,omitempty"`
	// Latitude: Latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude.
	Longitude *float64 `json:"longitude,omitempty"`
}

// CompanyEnrichmentAviatoDataRevenue is a generated object type.
//
// Estimated annual revenue range in USD, or null when Aviato holds no estimate.
type CompanyEnrichmentAviatoDataRevenue struct {
	// Band: Revenue band, e.g. $10M-$50M.
	Band *string `json:"band,omitempty"`
	// Confidence: Aviato's confidence in the estimate, e.g. high.
	Confidence *string `json:"confidence,omitempty"`
	// HighUSD: High end of the estimate, in USD.
	HighUSD *float64 `json:"highUsd,omitempty"`
	// LowUSD: Low end of the estimate, in USD.
	LowUSD *float64 `json:"lowUsd,omitempty"`
	// MidUSD: Midpoint of the estimate, in USD.
	MidUSD *float64 `json:"midUsd,omitempty"`
}

// CompanyEnrichmentAviatoFinancialsInput is the request body for Company Financials - Aviato (company_enrichment.aviato_financials).
type CompanyEnrichmentAviatoFinancialsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentAviatoFinancialsData is the data payload for Company Financials - Aviato (company_enrichment.aviato_financials).
type CompanyEnrichmentAviatoFinancialsData struct {
	// AcquisitionCount: Number of companies this company has acquired.
	AcquisitionCount *int64 `json:"acquisitionCount,omitempty"`
	// FinancingStatus: Financing status, e.g. Venture Capital-Backed.
	FinancingStatus *string `json:"financingStatus,omitempty"`
	// FundingRounds: Every funding round Aviato holds for the company.
	FundingRounds []CompanyEnrichmentAviatoFinancialsFundingRound `json:"fundingRounds,omitempty"`
	// InvestorCount: Number of investors.
	InvestorCount *int64 `json:"investorCount,omitempty"`
	// LatestDealAmountUSD: Size of the latest deal, in USD.
	LatestDealAmountUSD *float64 `json:"latestDealAmountUsd,omitempty"`
	// LatestDealType: Type of the latest deal, e.g. Series E.
	LatestDealType *string `json:"latestDealType,omitempty"`
	// LatestDealUtc: When the latest deal closed. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LatestDealUtc *float64 `json:"latestDealUtc,omitempty"`
	// LeadInvestorCount: Number of investors that led a round.
	LeadInvestorCount *int64 `json:"leadInvestorCount,omitempty"`
	// OwnershipStatus: Ownership status, e.g. Privately Held (backing).
	OwnershipStatus *string `json:"ownershipStatus,omitempty"`
	// Revenue: Estimated annual revenue range in USD, or null when Aviato holds no estimate.
	Revenue *CompanyEnrichmentAviatoFinancialsDataRevenue `json:"revenue,omitempty"`
	// TotalFundingUSD: Total funding raised, in USD.
	TotalFundingUSD *float64 `json:"totalFundingUsd,omitempty"`
}

// CompanyEnrichmentAviatoFinancialsFundingRound is a generated object type.
type CompanyEnrichmentAviatoFinancialsFundingRound struct {
	// AmountUSD: Money raised in the round, in USD.
	AmountUSD *float64 `json:"amountUsd,omitempty"`
	// AnnouncedUtc: When the round was announced. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AnnouncedUtc *float64 `json:"announcedUtc,omitempty"`
	// CompanyInvestors: Names of firms that took part in the round.
	CompanyInvestors []string `json:"companyInvestors,omitempty"`
	// LeadCompanyInvestors: Names of firms that led the round.
	LeadCompanyInvestors []string `json:"leadCompanyInvestors,omitempty"`
	// LeadPersonInvestors: Names of individuals who led the round.
	LeadPersonInvestors []string `json:"leadPersonInvestors,omitempty"`
	// Name: Round name, e.g. Series B - PostHog.
	Name *string `json:"name,omitempty"`
	// PersonInvestors: Names of individuals who took part in the round.
	PersonInvestors []string `json:"personInvestors,omitempty"`
	// RoundID: Aviato funding round id.
	RoundID *string `json:"roundId,omitempty"`
	// Stage: Round stage, e.g. Seed or Series B.
	Stage *string `json:"stage,omitempty"`
	// ValuationUSD: Valuation at the round, in USD, when known.
	ValuationUSD *float64 `json:"valuationUsd,omitempty"`
}

// CompanyEnrichmentAviatoFinancialsDataRevenue is a generated object type.
//
// Estimated annual revenue range in USD, or null when Aviato holds no estimate.
type CompanyEnrichmentAviatoFinancialsDataRevenue struct {
	// Band: Revenue band, e.g. $10M-$50M.
	Band *string `json:"band,omitempty"`
	// Confidence: Aviato's confidence in the estimate, e.g. high.
	Confidence *string `json:"confidence,omitempty"`
	// HighUSD: High end of the estimate, in USD.
	HighUSD *float64 `json:"highUsd,omitempty"`
	// LowUSD: Low end of the estimate, in USD.
	LowUSD *float64 `json:"lowUsd,omitempty"`
	// MidUSD: Midpoint of the estimate, in USD.
	MidUSD *float64 `json:"midUsd,omitempty"`
}

// CompanyEnrichmentAviatoFoundersInput is the request body for Company Founders - Aviato (company_enrichment.aviato_founders).
type CompanyEnrichmentAviatoFoundersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentAviatoFoundersData is the data payload for Company Founders - Aviato (company_enrichment.aviato_founders).
type CompanyEnrichmentAviatoFoundersData struct {
	// Founders: Founders, in Aviato's order.
	Founders []CompanyEnrichmentAviatoFoundersFounder `json:"founders"`
	// TotalResults: Founders Aviato holds for the company.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// CompanyEnrichmentAviatoFoundersFounder is a generated object type.
type CompanyEnrichmentAviatoFoundersFounder struct {
	// CrunchbaseURL: Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// FirstName: First name, as the founder wrote it on their profile.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Founder's full name.
	FullName *string `json:"fullName"`
	// LastName: Last name, as the founder wrote it on their profile.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Location, e.g. San Francisco, California, United States.
	Location *string `json:"location,omitempty"`
	// PersonID: Aviato person id. Send it back as the personId input of Person Enrichment - Aviato.
	PersonID *string `json:"personId,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
}

// CompanyEnrichmentAviatoFundingRoundsInput is the request body for Company Funding Rounds - Aviato (company_enrichment.aviato_funding_rounds).
type CompanyEnrichmentAviatoFundingRoundsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentAviatoFundingRoundsData is the data payload for Company Funding Rounds - Aviato (company_enrichment.aviato_funding_rounds).
type CompanyEnrichmentAviatoFundingRoundsData struct {
	// FundingRounds: Funding rounds, in Aviato's order.
	FundingRounds []CompanyEnrichmentAviatoFundingRoundsFundingRound `json:"fundingRounds"`
	// TotalResults: Funding rounds Aviato holds for the company.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// CompanyEnrichmentAviatoFundingRoundsFundingRound is a generated object type.
type CompanyEnrichmentAviatoFundingRoundsFundingRound struct {
	// AmountUSD: Money raised in the round, in USD.
	AmountUSD *float64 `json:"amountUsd,omitempty"`
	// AnnouncedUtc: When the round was announced. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AnnouncedUtc *float64 `json:"announcedUtc,omitempty"`
	// CompanyInvestors: Names of firms that took part in the round.
	CompanyInvestors []string `json:"companyInvestors,omitempty"`
	// LeadCompanyInvestors: Names of firms that led the round.
	LeadCompanyInvestors []string `json:"leadCompanyInvestors,omitempty"`
	// LeadPersonInvestors: Names of individuals who led the round.
	LeadPersonInvestors []string `json:"leadPersonInvestors,omitempty"`
	// Name: Round name, e.g. Series B - PostHog.
	Name *string `json:"name"`
	// PersonInvestors: Names of individuals who took part in the round.
	PersonInvestors []string `json:"personInvestors,omitempty"`
	// RoundID: Aviato funding round id.
	RoundID *string `json:"roundId,omitempty"`
	// Stage: Round stage, e.g. Seed or Series B.
	Stage *string `json:"stage,omitempty"`
	// ValuationUSD: Valuation at the round, in USD, when known.
	ValuationUSD *float64 `json:"valuationUsd,omitempty"`
}

// CompanyEnrichmentAviatoSocialMetricsInput is the request body for Company Social Metrics - Aviato (company_enrichment.aviato_social_metrics).
type CompanyEnrichmentAviatoSocialMetricsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentAviatoSocialMetricsData is the data payload for Company Social Metrics - Aviato (company_enrichment.aviato_social_metrics).
type CompanyEnrichmentAviatoSocialMetricsData struct {
	// FacebookGrowth: Change in Facebook likes over recent periods.
	FacebookGrowth *CompanyEnrichmentAviatoSocialMetricsDataFacebookGrowth `json:"facebookGrowth,omitempty"`
	// FacebookHistory: Facebook like counts over time, oldest first.
	FacebookHistory []CompanyEnrichmentAviatoSocialMetricsFacebookHistory `json:"facebookHistory,omitempty"`
	// FacebookLikes: Facebook page likes.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// LinkedinFollowers: LinkedIn followers.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// TwitterFollowers: X (Twitter) followers.
	TwitterFollowers *int64 `json:"twitterFollowers,omitempty"`
	// TwitterGrowth: Change in X (Twitter) followers over recent periods.
	TwitterGrowth *CompanyEnrichmentAviatoSocialMetricsDataTwitterGrowth `json:"twitterGrowth,omitempty"`
	// TwitterHistory: X (Twitter) follower counts over time, oldest first.
	TwitterHistory []CompanyEnrichmentAviatoSocialMetricsTwitterHistory `json:"twitterHistory,omitempty"`
}

// CompanyEnrichmentAviatoSocialMetricsDataFacebookGrowth is a generated object type.
//
// Change in Facebook likes over recent periods.
type CompanyEnrichmentAviatoSocialMetricsDataFacebookGrowth struct {
	// MonthlyChange: Change in Facebook likes over the last month.
	MonthlyChange *float64 `json:"monthlyChange,omitempty"`
	// MonthlyPercent: Change in Facebook likes over the last month, as a fraction (0.18 is 18 percent).
	MonthlyPercent *float64 `json:"monthlyPercent,omitempty"`
	// QuarterlyChange: Change in Facebook likes over the last three months.
	QuarterlyChange *float64 `json:"quarterlyChange,omitempty"`
	// QuarterlyPercent: Change in Facebook likes over the last three months, as a fraction (0.18 is 18 percent).
	QuarterlyPercent *float64 `json:"quarterlyPercent,omitempty"`
	// WeeklyChange: Change in Facebook likes over the last week.
	WeeklyChange *float64 `json:"weeklyChange,omitempty"`
	// WeeklyPercent: Change in Facebook likes over the last week, as a fraction (0.18 is 18 percent).
	WeeklyPercent *float64 `json:"weeklyPercent,omitempty"`
	// YearlyChange: Change in Facebook likes over the last year.
	YearlyChange *float64 `json:"yearlyChange,omitempty"`
	// YearlyPercent: Change in Facebook likes over the last year, as a fraction (0.18 is 18 percent).
	YearlyPercent *float64 `json:"yearlyPercent,omitempty"`
}

// CompanyEnrichmentAviatoSocialMetricsFacebookHistory is a generated object type.
type CompanyEnrichmentAviatoSocialMetricsFacebookHistory struct {
	// DateUtc: When the count was taken. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	DateUtc *float64 `json:"dateUtc,omitempty"`
	// Likes: Likes at that time.
	Likes *int64 `json:"likes,omitempty"`
}

// CompanyEnrichmentAviatoSocialMetricsDataTwitterGrowth is a generated object type.
//
// Change in X (Twitter) followers over recent periods.
type CompanyEnrichmentAviatoSocialMetricsDataTwitterGrowth struct {
	// MonthlyChange: Change in X (Twitter) followers over the last month.
	MonthlyChange *float64 `json:"monthlyChange,omitempty"`
	// MonthlyPercent: Change in X (Twitter) followers over the last month, as a fraction (0.18 is 18 percent).
	MonthlyPercent *float64 `json:"monthlyPercent,omitempty"`
	// QuarterlyChange: Change in X (Twitter) followers over the last three months.
	QuarterlyChange *float64 `json:"quarterlyChange,omitempty"`
	// QuarterlyPercent: Change in X (Twitter) followers over the last three months, as a fraction (0.18 is 18 percent).
	QuarterlyPercent *float64 `json:"quarterlyPercent,omitempty"`
	// WeeklyChange: Change in X (Twitter) followers over the last week.
	WeeklyChange *float64 `json:"weeklyChange,omitempty"`
	// WeeklyPercent: Change in X (Twitter) followers over the last week, as a fraction (0.18 is 18 percent).
	WeeklyPercent *float64 `json:"weeklyPercent,omitempty"`
	// YearlyChange: Change in X (Twitter) followers over the last year.
	YearlyChange *float64 `json:"yearlyChange,omitempty"`
	// YearlyPercent: Change in X (Twitter) followers over the last year, as a fraction (0.18 is 18 percent).
	YearlyPercent *float64 `json:"yearlyPercent,omitempty"`
}

// CompanyEnrichmentAviatoSocialMetricsTwitterHistory is a generated object type.
type CompanyEnrichmentAviatoSocialMetricsTwitterHistory struct {
	// DateUtc: When the count was taken. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	DateUtc *float64 `json:"dateUtc,omitempty"`
	// Followers: Followers at that time.
	Followers *int64 `json:"followers,omitempty"`
}

// CompanyEnrichmentAviatoWebTrafficInput is the request body for Company Web Traffic - Aviato (company_enrichment.aviato_web_traffic).
type CompanyEnrichmentAviatoWebTrafficInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentAviatoWebTrafficData is the data payload for Company Web Traffic - Aviato (company_enrichment.aviato_web_traffic).
type CompanyEnrichmentAviatoWebTrafficData struct {
	// MonthlyVisits: Estimated website visits in the latest month.
	MonthlyVisits *int64 `json:"monthlyVisits,omitempty"`
	// TopCountries: Countries sending the most visits.
	TopCountries []CompanyEnrichmentAviatoWebTrafficTopCountrie `json:"topCountries,omitempty"`
	// TrafficSources: Share of visits by source, each a fraction of 1.
	TrafficSources *CompanyEnrichmentAviatoWebTrafficDataTrafficSources `json:"trafficSources,omitempty"`
	// VisitsGrowth: Change in monthly visits over recent periods.
	VisitsGrowth *CompanyEnrichmentAviatoWebTrafficDataVisitsGrowth `json:"visitsGrowth,omitempty"`
	// VisitsHistory: Monthly visit estimates, oldest first.
	VisitsHistory []CompanyEnrichmentAviatoWebTrafficVisitsHistory `json:"visitsHistory,omitempty"`
}

// CompanyEnrichmentAviatoWebTrafficTopCountrie is a generated object type.
type CompanyEnrichmentAviatoWebTrafficTopCountrie struct {
	// Country: Country name, lower case as Aviato gives it.
	Country *string `json:"country,omitempty"`
	// Share: Share of visits from the country, as a fraction of 1.
	Share *float64 `json:"share,omitempty"`
}

// CompanyEnrichmentAviatoWebTrafficDataTrafficSources is a generated object type.
//
// Share of visits by source, each a fraction of 1.
type CompanyEnrichmentAviatoWebTrafficDataTrafficSources struct {
	// Direct: Share of visits typed in directly or bookmarked.
	Direct *float64 `json:"direct,omitempty"`
	// Mail: Share of visits from email.
	Mail *float64 `json:"mail,omitempty"`
	// PaidReferrals: Share of visits from paid placements.
	PaidReferrals *float64 `json:"paidReferrals,omitempty"`
	// Referrals: Share of visits from links on other sites.
	Referrals *float64 `json:"referrals,omitempty"`
	// Search: Share of visits from search engines.
	Search *float64 `json:"search,omitempty"`
	// Social: Share of visits from social networks.
	Social *float64 `json:"social,omitempty"`
}

// CompanyEnrichmentAviatoWebTrafficDataVisitsGrowth is a generated object type.
//
// Change in monthly visits over recent periods.
type CompanyEnrichmentAviatoWebTrafficDataVisitsGrowth struct {
	// MonthlyChange: Change in monthly visits over the last month.
	MonthlyChange *float64 `json:"monthlyChange,omitempty"`
	// MonthlyPercent: Change in monthly visits over the last month, as a fraction (0.18 is 18 percent).
	MonthlyPercent *float64 `json:"monthlyPercent,omitempty"`
	// QuarterlyChange: Change in monthly visits over the last three months.
	QuarterlyChange *float64 `json:"quarterlyChange,omitempty"`
	// QuarterlyPercent: Change in monthly visits over the last three months, as a fraction (0.18 is 18 percent).
	QuarterlyPercent *float64 `json:"quarterlyPercent,omitempty"`
	// YearlyChange: Change in monthly visits over the last year.
	YearlyChange *float64 `json:"yearlyChange,omitempty"`
	// YearlyPercent: Change in monthly visits over the last year, as a fraction (0.18 is 18 percent).
	YearlyPercent *float64 `json:"yearlyPercent,omitempty"`
}

// CompanyEnrichmentAviatoWebTrafficVisitsHistory is a generated object type.
type CompanyEnrichmentAviatoWebTrafficVisitsHistory struct {
	// MonthUtc: Start of the month. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	MonthUtc *float64 `json:"monthUtc,omitempty"`
	// Visits: Estimated visits that month.
	Visits *int64 `json:"visits,omitempty"`
}

// CompanyEnrichmentCrustdataInput is the request body for Company Enrichment - Crustdata (company_enrichment.crustdata).
type CompanyEnrichmentCrustdataInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks     *bool   `json:"allowFallbacks,omitempty"`
	CompanyDomain      *string `json:"companyDomain,omitempty"`
	CompanyID          any     `json:"companyId,omitempty"`
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	CompanyName        *string `json:"companyName,omitempty"`
	ExactMatch         *bool   `json:"exactMatch,omitempty"`
	Fields             any     `json:"fields,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentCrustdataData is the data payload for Company Enrichment - Crustdata (company_enrichment.crustdata).
type CompanyEnrichmentCrustdataData struct {
	// AcquisitionStatus: Acquisition status, when the company has been acquired.
	AcquisitionStatus *string `json:"acquisitionStatus,omitempty"`
	// CompanyID: Crustdata identifier for the company, accepted back as the companyId input.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CrunchbaseCategories: Crunchbase category tags, followed by the broader category groups they belong to.
	CrunchbaseCategories []string `json:"crunchbaseCategories,omitempty"`
	// Description: Company description from its LinkedIn page.
	Description *string `json:"description,omitempty"`
	// Domain: Primary website domain, or null when the upstream holds none for this company.
	Domain *string `json:"domain"`
	// Domains: All domains associated with the company.
	Domains []string `json:"domains,omitempty"`
	// EmployeeCount: Latest observed employee count.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeGrowthAbsolute: Net headcount change over trailing windows.
	EmployeeGrowthAbsolute *CompanyEnrichmentCrustdataDataEmployeeGrowthAbsolute `json:"employeeGrowthAbsolute,omitempty"`
	// EmployeeGrowthPercent: Percent headcount change over trailing windows.
	EmployeeGrowthPercent *CompanyEnrichmentCrustdataDataEmployeeGrowthPercent `json:"employeeGrowthPercent,omitempty"`
	// EmployeeRange: Employee count band, e.g. 51-200.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// EstimatedRevenueHigherUSD: Upper bound of estimated annual revenue in USD.
	EstimatedRevenueHigherUSD *int64 `json:"estimatedRevenueHigherUsd,omitempty"`
	// EstimatedRevenueLowerUSD: Lower bound of estimated annual revenue in USD.
	EstimatedRevenueLowerUSD *int64 `json:"estimatedRevenueLowerUsd,omitempty"`
	// FiscalYearEnd: Fiscal year end.
	FiscalYearEnd *string `json:"fiscalYearEnd,omitempty"`
	// FoundedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Founding date of the company.
	FoundedUtc *int64 `json:"foundedUtc,omitempty"`
	// FoundedYear: Year the company was founded.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// HeadcountByFunctionTimeseries: Headcount history broken down by region and by job function. Untyped passthrough: the whole nested structure ships exactly as Crustdata returns it, including its raw grouping keys (GEO_REGION, CURRENT_FUNCTION) and its string observation dates rather than epoch seconds, because the shape cannot be expressed in the canonical field grammar.
	HeadcountByFunctionTimeseries any `json:"headcountByFunctionTimeseries,omitempty"`
	// HeadcountByRegion: Employee count per region, keyed by LinkedIn region name.
	HeadcountByRegion map[string]any `json:"headcountByRegion,omitempty"`
	// HeadcountByRegionPercent: Share of employees per region as a percent, keyed by LinkedIn region name.
	HeadcountByRegionPercent map[string]any `json:"headcountByRegionPercent,omitempty"`
	// HeadcountByRole: Employee count per job function, keyed by LinkedIn function name.
	HeadcountByRole map[string]any `json:"headcountByRole,omitempty"`
	// HeadcountByRolePercent: Share of employees per job function as a percent, keyed by LinkedIn function name.
	HeadcountByRolePercent map[string]any `json:"headcountByRolePercent,omitempty"`
	// HeadcountByRoleSixMonthsGrowthPercent: Six-month percent headcount change per job function, exactly as Crustdata returns it. Untyped passthrough: the structure ships verbatim and is not validated.
	HeadcountByRoleSixMonthsGrowthPercent any `json:"headcountByRoleSixMonthsGrowthPercent,omitempty"`
	// HeadcountByRoleYoyGrowthPercent: Year-over-year percent headcount change per job function, exactly as Crustdata returns it. Untyped passthrough: the structure ships verbatim and is not validated.
	HeadcountByRoleYoyGrowthPercent any `json:"headcountByRoleYoyGrowthPercent,omitempty"`
	// HeadcountBySkill: Employee count per listed skill, keyed by skill name.
	HeadcountBySkill map[string]any `json:"headcountBySkill,omitempty"`
	// HeadcountBySkillPercent: Share of employees per listed skill as a percent, keyed by skill name.
	HeadcountBySkillPercent map[string]any `json:"headcountBySkillPercent,omitempty"`
	// HeadcountTimeseries: Historical employee-count observations, oldest first.
	HeadcountTimeseries []CompanyEnrichmentCrustdataHeadcountTimeserie `json:"headcountTimeseries,omitempty"`
	// HqCountry: Country of the headquarters.
	HqCountry *string `json:"hqCountry,omitempty"`
	// HqState: State or province of the headquarters.
	HqState *string `json:"hqState,omitempty"`
	// HqStreetAddress: Headquarters street address. Crustdata returns the same string as location for most companies.
	HqStreetAddress *string `json:"hqStreetAddress,omitempty"`
	// Image: Company logo URL. Crustdata's cached copy, which does not expire.
	Image *string `json:"image,omitempty"`
	// Industries: All LinkedIn industries listed for the company.
	Industries []string `json:"industries,omitempty"`
	// Industry: Primary LinkedIn industry.
	Industry *string `json:"industry,omitempty"`
	// IpoUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Date the company went public.
	IpoUtc *int64 `json:"ipoUtc,omitempty"`
	// LargestHeadcountCountry: Country holding the largest share of employees.
	LargestHeadcountCountry *string `json:"largestHeadcountCountry,omitempty"`
	// LinkedinCompanyID: LinkedIn's own numeric identifier for the company page.
	LinkedinCompanyID *string `json:"linkedinCompanyId,omitempty"`
	// LinkedinProfileName: Company name as it appears on the LinkedIn page. Usually the same value as name; Crustdata returns both.
	LinkedinProfileName *string `json:"linkedinProfileName,omitempty"`
	// LinkedinURL: LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Headquarters location.
	Location *string `json:"location,omitempty"`
	// Naics: Primary NAICS industry classification.
	Naics *CompanyEnrichmentCrustdataDataNaics `json:"naics,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// SicCodes: SIC industry classifications assigned to the company.
	SicCodes []CompanyEnrichmentCrustdataSicCode `json:"sicCodes,omitempty"`
	// Specialities: Speciality tags the company lists on LinkedIn.
	Specialities []string `json:"specialities,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanyEnrichmentCrustdataDataEmployeeGrowthAbsolute is a generated object type.
//
// Net headcount change over trailing windows.
type CompanyEnrichmentCrustdataDataEmployeeGrowthAbsolute struct {
	// Mom: Change over the last month.
	Mom *int64 `json:"mom,omitempty"`
	// Qoq: Change over the last quarter.
	Qoq *int64 `json:"qoq,omitempty"`
	// SixMonths: Change over the last six months.
	SixMonths *int64 `json:"sixMonths,omitempty"`
	// TwoYears: Change over the last two years.
	TwoYears *int64 `json:"twoYears,omitempty"`
	// Yoy: Change over the last twelve months.
	Yoy *int64 `json:"yoy,omitempty"`
}

// CompanyEnrichmentCrustdataDataEmployeeGrowthPercent is a generated object type.
//
// Percent headcount change over trailing windows.
type CompanyEnrichmentCrustdataDataEmployeeGrowthPercent struct {
	// Mom: Change over the last month.
	Mom *float64 `json:"mom,omitempty"`
	// Qoq: Change over the last quarter.
	Qoq *float64 `json:"qoq,omitempty"`
	// SixMonths: Change over the last six months.
	SixMonths *float64 `json:"sixMonths,omitempty"`
	// TwoYears: Change over the last two years.
	TwoYears *float64 `json:"twoYears,omitempty"`
	// Yoy: Change over the last twelve months.
	Yoy *float64 `json:"yoy,omitempty"`
}

// CompanyEnrichmentCrustdataHeadcountTimeserie is a generated object type.
type CompanyEnrichmentCrustdataHeadcountTimeserie struct {
	// DateUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Observation date.
	DateUtc *int64 `json:"dateUtc,omitempty"`
	// EmployeeCount: Employee count observed on that date.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
}

// CompanyEnrichmentCrustdataDataNaics is a generated object type.
//
// Primary NAICS industry classification.
type CompanyEnrichmentCrustdataDataNaics struct {
	// Code: Primary NAICS code.
	Code *string `json:"code,omitempty"`
	// Industry: NAICS industry name.
	Industry *string `json:"industry,omitempty"`
	// IndustryGroup: NAICS industry group name.
	IndustryGroup *string `json:"industryGroup,omitempty"`
	// Sector: NAICS sector name.
	Sector *string `json:"sector,omitempty"`
	// SubSector: NAICS sub-sector name.
	SubSector *string `json:"subSector,omitempty"`
	// Year: NAICS revision year the code belongs to.
	Year *int64 `json:"year,omitempty"`
}

// CompanyEnrichmentCrustdataSicCode is a generated object type.
type CompanyEnrichmentCrustdataSicCode struct {
	// Code: SIC code.
	Code *string `json:"code,omitempty"`
	// Industry: SIC industry name.
	Industry *string `json:"industry,omitempty"`
	// Year: SIC revision year the code belongs to.
	Year *int64 `json:"year,omitempty"`
}

// CompanyEnrichmentDatalegionInput is the request body for Company Enrichment - Data Legion (company_enrichment.datalegion).
type CompanyEnrichmentDatalegionInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: Company website domain, e.g. hubspot.com. The strongest identifier. Send either domain or name, not both.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MinConfidence: Lowest match confidence that still counts as found. Omit it for Data Legion's default.
	MinConfidence *string `json:"minConfidence,omitempty"`
	// Name: Company name, for when you have no domain. A domain matches more reliably.
	Name *string `json:"name,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Required: Fields a match must have, as a Data Legion expression over its snake_case field names combined with AND, OR and parentheses, e.g. linkedin_url AND founded. A match without them counts as not found.
	Required *string `json:"required,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentDatalegionData is the data payload for Company Enrichment - Data Legion (company_enrichment.datalegion).
type CompanyEnrichmentDatalegionData struct {
	// AverageTenureMonths: Average tenure of current employees, in months.
	AverageTenureMonths *float64 `json:"averageTenureMonths,omitempty"`
	// DatasetVersion: Data Legion dataset build the record came from.
	DatasetVersion *string `json:"datasetVersion,omitempty"`
	// Departures: Departures over the trailing 1, 3, 6 and 12 months, keyed 1m, 3m, 6m and 12m.
	Departures map[string]any `json:"departures,omitempty"`
	// Domains: Every website domain Data Legion links to the company, the primary one included.
	Domains []string `json:"domains,omitempty"`
	// EmployeeCount: Employees Data Legion currently counts from the people profiles it holds, usually below the LinkedIn figure.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeCountByEducation: Current employees per highest degree, e.g. bachelors, masters, doctorate.
	EmployeeCountByEducation map[string]any `json:"employeeCountByEducation,omitempty"`
	// EmployeeCountByExpenseCategory: Current employees per expense category, e.g. research_and_development, sales_and_marketing.
	EmployeeCountByExpenseCategory map[string]any `json:"employeeCountByExpenseCategory,omitempty"`
	// EmployeeCountByFunction: Current employees per job function, e.g. engineering, sales, product.
	EmployeeCountByFunction map[string]any `json:"employeeCountByFunction,omitempty"`
	// EmployeeCountByMonth: Monthly headcount history, oldest month first.
	EmployeeCountByMonth []CompanyEnrichmentDatalegionEmployeeCountByMonth `json:"employeeCountByMonth,omitempty"`
	// EmployeeCountBySeniority: Current employees per seniority level, e.g. c_level, director, manager, senior.
	EmployeeCountBySeniority map[string]any `json:"employeeCountBySeniority,omitempty"`
	// EmployeeCountByTenure: Current employees per tenure band, e.g. <1yr, 1-2yr, 2-5yr.
	EmployeeCountByTenure map[string]any `json:"employeeCountByTenure,omitempty"`
	// EmployeeGrowthRate: Headcount growth rate as a fraction over the trailing 1, 3, 6 and 12 months, keyed 1m, 3m, 6m and 12m.
	EmployeeGrowthRate map[string]any `json:"employeeGrowthRate,omitempty"`
	// EmployeeTurnoverRate: Turnover rate as a fraction over the trailing 1, 3, 6 and 12 months, keyed 1m, 3m, 6m and 12m.
	EmployeeTurnoverRate map[string]any `json:"employeeTurnoverRate,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// GrowthRateByExpenseCategory: Headcount growth rate per expense category, each keyed 1m, 3m, 6m and 12m.
	GrowthRateByExpenseCategory map[string]any `json:"growthRateByExpenseCategory,omitempty"`
	// GrowthRateByFunction: Headcount growth rate per job function, each keyed 1m, 3m, 6m and 12m.
	GrowthRateByFunction map[string]any `json:"growthRateByFunction,omitempty"`
	// GrowthRateBySeniority: Headcount growth rate per seniority level, each keyed 1m, 3m, 6m and 12m.
	GrowthRateBySeniority map[string]any `json:"growthRateBySeniority,omitempty"`
	// Headline: One-line company tagline, as the company writes it.
	Headline *string `json:"headline,omitempty"`
	// Industry: Company industry, lowercase, e.g. software development.
	Industry *string `json:"industry,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) of the month Data Legion last saw the company, at the first of that month. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// LegionID: Data Legion persistent company id.
	LegionID *string `json:"legionId,omitempty"`
	// LinkedinEmployeeCount: Employee count the company's LinkedIn page states.
	LinkedinEmployeeCount *int64 `json:"linkedinEmployeeCount,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Locations: Office locations, the headquarters marked isPrimary.
	Locations []CompanyEnrichmentDatalegionLocation `json:"locations,omitempty"`
	// MatchConfidence: How sure the match is: high, moderate or low.
	MatchConfidence *string `json:"matchConfidence,omitempty"`
	// MatchType: How the identifier matched, e.g. exact.
	MatchType *string `json:"matchType,omitempty"`
	// MatchedOn: Identifiers the match was made on, e.g. domain or name.
	MatchedOn []string `json:"matchedOn,omitempty"`
	// Name: Company name as Data Legion displays it.
	Name *string `json:"name"`
	// NameNormalized: Lowercase normalized company name, the form Data Legion matches on.
	NameNormalized *string `json:"nameNormalized,omitempty"`
	// NewHires: Hires over the trailing 1, 3, 6 and 12 months, keyed 1m, 3m, 6m and 12m.
	NewHires map[string]any `json:"newHires,omitempty"`
	// NumSources: Number of sources Data Legion merged into this record.
	NumSources *int64 `json:"numSources,omitempty"`
	// Profiles: Social and directory profiles Data Legion links to the company.
	Profiles []CompanyEnrichmentDatalegionProfile `json:"profiles,omitempty"`
	// Size: Employee headcount band, e.g. 51-200.
	Size *string `json:"size,omitempty"`
	// Summary: Long company description, as the company writes it.
	Summary *string `json:"summary,omitempty"`
	// Tickers: Stock tickers the company trades under. Empty for a private company.
	Tickers []CompanyEnrichmentDatalegionTicker `json:"tickers,omitempty"`
	// Type: Ownership type, e.g. private, public.
	Type *string `json:"type,omitempty"`
	// Website: Primary company website domain, e.g. hubspot.com.
	Website *string `json:"website,omitempty"`
}

// CompanyEnrichmentDatalegionEmployeeCountByMonth is a generated object type.
type CompanyEnrichmentDatalegionEmployeeCountByMonth struct {
	// Count: Employees counted that month.
	Count *int64 `json:"count,omitempty"`
	// Departures: Employees who left that month.
	Departures *int64 `json:"departures,omitempty"`
	// GrowthRate: Change in headcount from the month before, as a fraction.
	GrowthRate *float64 `json:"growthRate,omitempty"`
	// Hires: Employees who joined that month.
	Hires *int64 `json:"hires,omitempty"`
	// Month: Calendar month as YYYY-MM.
	Month string `json:"month"`
	// NetChange: Change in headcount from the month before.
	NetChange *int64 `json:"netChange,omitempty"`
}

// CompanyEnrichmentDatalegionLocation is a generated object type.
type CompanyEnrichmentDatalegionLocation struct {
	// AddressLine2: Second line of the address.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code, e.g. US.
	CountryCode *string `json:"countryCode,omitempty"`
	// Geo: Coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// IsCurrent: True while the office is still in use.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// IsPrimary: True for the headquarters.
	IsPrimary *bool `json:"isPrimary,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) Data Legion last saw this location. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// RegionCode: ISO 3166-2 region code, e.g. US-MA.
	RegionCode *string `json:"regionCode,omitempty"`
	// StreetAddress: Street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
}

// CompanyEnrichmentDatalegionProfile is a generated object type.
type CompanyEnrichmentDatalegionProfile struct {
	// Network: Network the profile is on, e.g. linkedin, facebook, crunchbase.
	Network string `json:"network"`
	// ProfileID: Numeric or opaque id on that network.
	ProfileID *string `json:"profileId,omitempty"`
	// URL: Profile URL.
	URL *string `json:"url,omitempty"`
	// Username: Handle on that network.
	Username *string `json:"username,omitempty"`
}

// CompanyEnrichmentDatalegionTicker is a generated object type.
type CompanyEnrichmentDatalegionTicker struct {
	// Exchange: Exchange the ticker lists on, e.g. NYSE.
	Exchange *string `json:"exchange,omitempty"`
	// Symbol: Ticker symbol, e.g. HUBS.
	Symbol string `json:"symbol"`
}

// CompanyEnrichmentLushaInput is the request body for Company Enrichment - Lusha (company_enrichment.lusha).
type CompanyEnrichmentLushaInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Company name to look up when you have no domain.
	Company *string `json:"company,omitempty"`
	// CompanyID: Lusha's own company identifier, as returned by this SKU's companyId output.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company domain, e.g. posthog.com. Send the bare domain, without a scheme or www.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentLushaData is the data payload for Company Enrichment - Lusha (company_enrichment.lusha).
type CompanyEnrichmentLushaData struct {
	// Address: Headquarters address as one display string.
	Address *string `json:"address,omitempty"`
	// AlternativeDomains: Other domains the company owns.
	AlternativeDomains []string `json:"alternativeDomains,omitempty"`
	// AlternativeName: Alternative name Lusha holds for the company.
	AlternativeName *string `json:"alternativeName,omitempty"`
	// CompanyID: Lusha's own company identifier. Send it back as this SKU's companyId input.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Ownership type, e.g. Private Company.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Company description.
	Description *string `json:"description,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// EmailDomain: Domain the company's work email addresses use.
	EmailDomain *string `json:"emailDomain,omitempty"`
	// EmployeeRange: Employee headcount band as Lusha bands it, e.g. 51 - 200.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// EmployeesOnLinkedin: Employees LinkedIn shows for the company.
	EmployeesOnLinkedin *int64 `json:"employeesOnLinkedin,omitempty"`
	// FacebookURL: Company Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// Fqdn: Fully qualified host for the company website.
	Fqdn *string `json:"fqdn,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Headquarters location.
	Location *CompanyEnrichmentLushaDataLocation `json:"location,omitempty"`
	// MainIndustry: Top-level industry.
	MainIndustry *string `json:"mainIndustry,omitempty"`
	// NaicsCodes: NAICS classification codes for the company.
	NaicsCodes []CompanyEnrichmentLushaNaicsCode `json:"naicsCodes,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// Offices: Every office location Lusha holds for the company.
	Offices []CompanyEnrichmentLushaOffice `json:"offices,omitempty"`
	// PopularityTier: Lusha's popularity tier for the company, 1 being the most prominent.
	PopularityTier *int64 `json:"popularityTier,omitempty"`
	// RecordID: Lusha's internal record id for the company row.
	RecordID *string `json:"recordId,omitempty"`
	// RevenueRange: Annual revenue band in USD as [min, max].
	RevenueRange []int64 `json:"revenueRange,omitempty"`
	// SicCodes: SIC classification codes for the company.
	SicCodes []CompanyEnrichmentLushaSicCode `json:"sicCodes,omitempty"`
	// Specialities: Specialities the company lists for itself.
	Specialities []string `json:"specialities,omitempty"`
	// SubIndustry: Sub-industry.
	SubIndustry *string `json:"subIndustry,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
	// XURL: Company X (Twitter) profile URL.
	XURL *string `json:"xUrl,omitempty"`
}

// CompanyEnrichmentLushaDataLocation is a generated object type.
//
// Headquarters location.
type CompanyEnrichmentLushaDataLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Continent: Continent name.
	Continent *string `json:"continent,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// FullLocation: Location as one display string.
	FullLocation *string `json:"fullLocation,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
	// StateCode: State or region code.
	StateCode *string `json:"stateCode,omitempty"`
}

// CompanyEnrichmentLushaNaicsCode is a generated object type.
type CompanyEnrichmentLushaNaicsCode struct {
	// Code: NAICS code.
	Code *string `json:"code"`
	// Description: What the NAICS code covers.
	Description *string `json:"description,omitempty"`
}

// CompanyEnrichmentLushaOffice is a generated object type.
type CompanyEnrichmentLushaOffice struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Continent: Continent name.
	Continent *string `json:"continent,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// FullLocation: Location as one display string.
	FullLocation *string `json:"fullLocation,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
	// StateCode: State or region code.
	StateCode *string `json:"stateCode,omitempty"`
}

// CompanyEnrichmentLushaSicCode is a generated object type.
type CompanyEnrichmentLushaSicCode struct {
	// Code: SIC code.
	Code *string `json:"code"`
	// Description: What the SIC code covers.
	Description *string `json:"description,omitempty"`
}

// CompanyEnrichmentPeopledatalabsInput is the request body for Company Enrichment - People Data Labs (company_enrichment.peopledatalabs).
type CompanyEnrichmentPeopledatalabsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// DataInclude: Comma-separated People Data Labs fields to include, or a leading - list to exclude. Projection changes the payload only; it does not reduce what the call costs.
	DataInclude *string `json:"dataInclude,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. The strongest identifier.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeIfMatched: Report which of the sent identifiers actually matched.
	IncludeIfMatched *bool `json:"includeIfMatched,omitempty"`
	// MinLikelihood: Minimum People Data Labs likelihood score a match must reach to count as found.
	MinLikelihood *int64 `json:"minLikelihood,omitempty"`
	// Name: Company name, for when you have no domain.
	Name *string `json:"name,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Required: People Data Labs boolean expression over top-level fields that a match must satisfy, e.g. website and industry.
	Required *string `json:"required,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Titlecase: Return text in title case instead of People Data Labs' lowercase default.
	Titlecase *bool `json:"titlecase,omitempty"`
}

// CompanyEnrichmentPeopledatalabsData is the data payload for Company Enrichment - People Data Labs (company_enrichment.peopledatalabs).
type CompanyEnrichmentPeopledatalabsData struct {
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
	// DatasetVersion: Version of the People Data Labs dataset this record came from.
	DatasetVersion *string `json:"datasetVersion,omitempty"`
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
	// Likelihood: People Data Labs' 1 to 10 confidence that this record is the company you asked for.
	Likelihood *int64 `json:"likelihood,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinSlug: Company LinkedIn vanity slug.
	LinkedinSlug *string `json:"linkedinSlug,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Company headquarters.
	Location *CompanyEnrichmentPeopledatalabsDataLocation `json:"location,omitempty"`
	// MedianEmployeeTenure: Median employee tenure in years.
	MedianEmployeeTenure *float64 `json:"medianEmployeeTenure,omitempty"`
	// MedianTenureByLevel: Median tenure in years, keyed by seniority level.
	MedianTenureByLevel map[string]any `json:"medianTenureByLevel,omitempty"`
	// MedianTenureByRole: Median tenure in years, keyed by role.
	MedianTenureByRole map[string]any `json:"medianTenureByRole,omitempty"`
	// MicExchange: MIC code of the exchange the company lists on.
	MicExchange *string `json:"micExchange,omitempty"`
	// NaicsCodes: NAICS classification for the company.
	NaicsCodes []CompanyEnrichmentPeopledatalabsNaicsCode `json:"naicsCodes,omitempty"`
	// Name: Company name as People Data Labs displays it.
	Name *string `json:"name"`
	// NameNormalized: Lowercase normalized company name, the form People Data Labs matches on.
	NameNormalized *string `json:"nameNormalized,omitempty"`
	// PdlID: People Data Labs persistent company id.
	PdlID *string `json:"pdlId,omitempty"`
	// Profiles: Every social profile People Data Labs links to the company.
	Profiles []string `json:"profiles,omitempty"`
	// SicCodes: SIC classification for the company.
	SicCodes []CompanyEnrichmentPeopledatalabsSicCode `json:"sicCodes,omitempty"`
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

// CompanyEnrichmentPeopledatalabsDataLocation is a generated object type.
//
// Company headquarters.
type CompanyEnrichmentPeopledatalabsDataLocation struct {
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

// CompanyEnrichmentPeopledatalabsNaicsCode is a generated object type.
type CompanyEnrichmentPeopledatalabsNaicsCode struct {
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

// CompanyEnrichmentPeopledatalabsSicCode is a generated object type.
type CompanyEnrichmentPeopledatalabsSicCode struct {
	// Code: SIC code.
	Code *string `json:"code"`
	// IndustryGroup: SIC industry group.
	IndustryGroup *string `json:"industryGroup,omitempty"`
	// IndustrySector: SIC industry sector.
	IndustrySector *string `json:"industrySector,omitempty"`
	// MajorGroup: SIC major group.
	MajorGroup *string `json:"majorGroup,omitempty"`
}

// CompanyEnrichmentProspeoInput is the request body for Company Enrichment - Prospeo (company_enrichment.prospeo).
type CompanyEnrichmentProspeoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Prospeo's own company identifier, as returned by this SKU's companyId output.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Company LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name, for when you have no domain.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyWebsite: Company domain, e.g. stripe.com. The most reliable identifier.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyEnrichmentProspeoData is the data payload for Company Enrichment - Prospeo (company_enrichment.prospeo).
type CompanyEnrichmentProspeoData struct {
	// Attributes: What Prospeo detects about how the company sells.
	Attributes *CompanyEnrichmentProspeoDataAttributes `json:"attributes,omitempty"`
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
	EmailTech *CompanyEnrichmentProspeoDataEmailTech `json:"emailTech,omitempty"`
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
	// FreeEnrichment: True when Prospeo served this record from cache and did not charge for it.
	FreeEnrichment *bool `json:"freeEnrichment,omitempty"`
	// Funding: Funding history.
	Funding *CompanyEnrichmentProspeoDataFunding `json:"funding,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// InstagramURL: Company Instagram profile URL.
	InstagramURL *string `json:"instagramUrl,omitempty"`
	// JobPostings: Open roles Prospeo currently sees for the company.
	JobPostings *CompanyEnrichmentProspeoDataJobPostings `json:"jobPostings,omitempty"`
	// Keywords: Keywords Prospeo assigns the company.
	Keywords []string `json:"keywords,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Company headquarters.
	Location *CompanyEnrichmentProspeoDataLocation `json:"location,omitempty"`
	// NaicsCodes: NAICS classification codes for the company.
	NaicsCodes []string `json:"naicsCodes,omitempty"`
	// Name: Company name.
	Name *string `json:"name"`
	// OtherWebsites: Other domains the company owns.
	OtherWebsites []string `json:"otherWebsites,omitempty"`
	// PhoneHq: Headquarters switchboard number.
	PhoneHq *CompanyEnrichmentProspeoDataPhoneHq `json:"phoneHq,omitempty"`
	// RevenueRange: Annual revenue band in USD.
	RevenueRange *CompanyEnrichmentProspeoDataRevenueRange `json:"revenueRange,omitempty"`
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

// CompanyEnrichmentProspeoDataAttributes is a generated object type.
//
// What Prospeo detects about how the company sells.
type CompanyEnrichmentProspeoDataAttributes struct {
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

// CompanyEnrichmentProspeoDataEmailTech is a generated object type.
//
// How the company's email is hosted.
type CompanyEnrichmentProspeoDataEmailTech struct {
	// Domain: Domain the company's email addresses use.
	Domain *string `json:"domain,omitempty"`
	// MxProvider: Mail provider behind the domain's MX records.
	MxProvider *string `json:"mxProvider,omitempty"`
}

// CompanyEnrichmentProspeoDataFunding is a generated object type.
//
// Funding history.
type CompanyEnrichmentProspeoDataFunding struct {
	// Events: One entry per funding round.
	Events []CompanyEnrichmentProspeoDataFundingEvent `json:"events,omitempty"`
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

// CompanyEnrichmentProspeoDataFundingEvent is a generated object type.
type CompanyEnrichmentProspeoDataFundingEvent struct {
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

// CompanyEnrichmentProspeoDataJobPostings is a generated object type.
//
// Open roles Prospeo currently sees for the company.
type CompanyEnrichmentProspeoDataJobPostings struct {
	// ActiveCount: Open roles currently posted.
	ActiveCount *int64 `json:"activeCount,omitempty"`
	// ActiveTitles: Titles of the open roles.
	ActiveTitles []string `json:"activeTitles,omitempty"`
}

// CompanyEnrichmentProspeoDataLocation is a generated object type.
//
// Company headquarters.
type CompanyEnrichmentProspeoDataLocation struct {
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

// CompanyEnrichmentProspeoDataPhoneHq is a generated object type.
//
// Headquarters switchboard number.
type CompanyEnrichmentProspeoDataPhoneHq struct {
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

// CompanyEnrichmentProspeoDataRevenueRange is a generated object type.
//
// Annual revenue band in USD.
type CompanyEnrichmentProspeoDataRevenueRange struct {
	// Max: Upper bound in USD.
	Max *float64 `json:"max,omitempty"`
	// Min: Lower bound in USD.
	Min *float64 `json:"min,omitempty"`
}

// CompanyEnrichmentNamespace exposes typed methods for the companyEnrichment platform.
type CompanyEnrichmentNamespace struct {
	client *Client
}

// Aviato calls Company Enrichment - Aviato (slug "company_enrichment.aviato").
//
// Enrich one company into firmographics, funding, revenue estimate, headcount history, web traffic, social following, offices, technologies and open jobs from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *CompanyEnrichmentNamespace) Aviato(ctx context.Context, input CompanyEnrichmentAviatoInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentAviatoData], error) {
	return runTyped[CompanyEnrichmentAviatoData](ctx, n.client, "company_enrichment.aviato", input, opts...)
}

// AviatoFinancials calls Company Financials - Aviato (slug "company_enrichment.aviato_financials").
//
// Get one company's financing and ownership status, latest deal, total funding, investor and acquisition counts, revenue estimate and every funding round from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *CompanyEnrichmentNamespace) AviatoFinancials(ctx context.Context, input CompanyEnrichmentAviatoFinancialsInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentAviatoFinancialsData], error) {
	return runTyped[CompanyEnrichmentAviatoFinancialsData](ctx, n.client, "company_enrichment.aviato_financials", input, opts...)
}

// AviatoFounders calls Company Founders - Aviato (slug "company_enrichment.aviato_founders").
//
// List the founders of one company with their LinkedIn, X (Twitter) and Crunchbase profiles and an Aviato person id for Person Enrichment - Aviato, from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *CompanyEnrichmentNamespace) AviatoFounders(ctx context.Context, input CompanyEnrichmentAviatoFoundersInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentAviatoFoundersData], error) {
	return runTyped[CompanyEnrichmentAviatoFoundersData](ctx, n.client, "company_enrichment.aviato_founders", input, opts...)
}

// AviatoFundingRounds calls Company Funding Rounds - Aviato (slug "company_enrichment.aviato_funding_rounds").
//
// List one company's funding rounds with stage, date, amount raised, valuation where known, and the firms and individuals that led or joined each round, from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *CompanyEnrichmentNamespace) AviatoFundingRounds(ctx context.Context, input CompanyEnrichmentAviatoFundingRoundsInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentAviatoFundingRoundsData], error) {
	return runTyped[CompanyEnrichmentAviatoFundingRoundsData](ctx, n.client, "company_enrichment.aviato_funding_rounds", input, opts...)
}

// AviatoSocialMetrics calls Company Social Metrics - Aviato (slug "company_enrichment.aviato_social_metrics").
//
// Get one company's LinkedIn, X (Twitter) and Facebook following, its weekly to yearly follower growth and the follower history behind it from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *CompanyEnrichmentNamespace) AviatoSocialMetrics(ctx context.Context, input CompanyEnrichmentAviatoSocialMetricsInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentAviatoSocialMetricsData], error) {
	return runTyped[CompanyEnrichmentAviatoSocialMetricsData](ctx, n.client, "company_enrichment.aviato_social_metrics", input, opts...)
}

// AviatoWebTraffic calls Company Web Traffic - Aviato (slug "company_enrichment.aviato_web_traffic").
//
// Get one company's estimated monthly website visits, visit growth, traffic sources, top visitor countries and monthly visit history from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *CompanyEnrichmentNamespace) AviatoWebTraffic(ctx context.Context, input CompanyEnrichmentAviatoWebTrafficInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentAviatoWebTrafficData], error) {
	return runTyped[CompanyEnrichmentAviatoWebTrafficData](ctx, n.client, "company_enrichment.aviato_web_traffic", input, opts...)
}

// Crustdata calls Company Enrichment - Crustdata (slug "company_enrichment.crustdata").
//
// Enrich a company by domain, name, LinkedIn URL, or Crustdata identifier.
func (n *CompanyEnrichmentNamespace) Crustdata(ctx context.Context, input CompanyEnrichmentCrustdataInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentCrustdataData], error) {
	return runTyped[CompanyEnrichmentCrustdataData](ctx, n.client, "company_enrichment.crustdata", input, opts...)
}

// Datalegion calls Company Enrichment - Data Legion (slug "company_enrichment.datalegion").
//
// Enrich one company from a domain or a company name into Data Legion's premium firmographics: industry, size, founding year, office locations, stock tickers and social profiles, plus headcount, hiring, attrition, growth and turnover, workforce breakdowns by seniority, function and tenure, and monthly headcount history.
func (n *CompanyEnrichmentNamespace) Datalegion(ctx context.Context, input CompanyEnrichmentDatalegionInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentDatalegionData], error) {
	return runTyped[CompanyEnrichmentDatalegionData](ctx, n.client, "company_enrichment.datalegion", input, opts...)
}

// Lusha calls Company Enrichment - Lusha (slug "company_enrichment.lusha").
//
// Enrich one company into firmographics, industry classification, headcount, revenue band and social profiles from a domain, a company name, or a Lusha company id.
func (n *CompanyEnrichmentNamespace) Lusha(ctx context.Context, input CompanyEnrichmentLushaInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentLushaData], error) {
	return runTyped[CompanyEnrichmentLushaData](ctx, n.client, "company_enrichment.lusha", input, opts...)
}

// Peopledatalabs calls Company Enrichment - People Data Labs (slug "company_enrichment.peopledatalabs").
//
// Enrich one company into firmographics, funding history, NAICS and SIC classification, and People Data Labs' headcount growth, tenure and churn series from a domain or a company name.
func (n *CompanyEnrichmentNamespace) Peopledatalabs(ctx context.Context, input CompanyEnrichmentPeopledatalabsInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentPeopledatalabsData], error) {
	return runTyped[CompanyEnrichmentPeopledatalabsData](ctx, n.client, "company_enrichment.peopledatalabs", input, opts...)
}

// Prospeo calls Company Enrichment - Prospeo (slug "company_enrichment.prospeo").
//
// Enrich one company into firmographics, funding history, technology stack, open roles and headquarters contact details from a website, a company name, or a LinkedIn page.
func (n *CompanyEnrichmentNamespace) Prospeo(ctx context.Context, input CompanyEnrichmentProspeoInput, opts ...RequestOption) (*RunResult[CompanyEnrichmentProspeoData], error) {
	return runTyped[CompanyEnrichmentProspeoData](ctx, n.client, "company_enrichment.prospeo", input, opts...)
}
