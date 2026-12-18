// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GlassdoorCompanyInput is the request body for Glassdoor Company (glassdoor.company).
type GlassdoorCompanyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Glassdoor employer id (e.g. 9079) or any Glassdoor company page URL that carries it (e.g. https://www.glassdoor.com/Overview/Working-at-Google-EI_IE9079.11,17.htm or https://www.glassdoor.com/Reviews/Google-Reviews-E9079.htm).
	Company string `json:"company"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GlassdoorCompanyData is the data payload for Glassdoor Company (glassdoor.company).
//
// A Glassdoor company profile: identity, ratings and review counts, size, industry and leadership.
type GlassdoorCompanyData struct {
	// BusinessOutlook: Share of reviewers with a positive business outlook, from 0 to 1, or null when Glassdoor shows none.
	BusinessOutlook *float64 `json:"businessOutlook,omitempty"`
	// CeoApproval: Share of reviewers who approve of the CEO, from 0 to 1, or null when Glassdoor shows none.
	CeoApproval *float64 `json:"ceoApproval,omitempty"`
	// CeoName: CEO name, or null when Glassdoor lists none.
	CeoName *string `json:"ceoName,omitempty"`
	// CompanyType: Ownership type, for example "Company - Public", or null when Glassdoor lists none.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: The company's description on Glassdoor, or null when there is none.
	Description *string `json:"description,omitempty"`
	// Founded: Year founded, or null when Glassdoor lists none.
	Founded *int64 `json:"founded,omitempty"`
	// Headquarters: Headquarters location, or null when Glassdoor lists none.
	Headquarters *string `json:"headquarters,omitempty"`
	// ID: Glassdoor employer id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Company logo URL, or null when there is none.
	Image *string `json:"image,omitempty"`
	// Industry: Industry, or null when Glassdoor lists none.
	Industry *string `json:"industry,omitempty"`
	// InterviewCount: Number of interview reports, or null when the source does not report it.
	InterviewCount *int64 `json:"interviewCount,omitempty"`
	// JobCount: Number of open jobs, or null when the source does not report it.
	JobCount *int64 `json:"jobCount,omitempty"`
	// Mission: The company's mission statement, or null when there is none.
	Mission *string `json:"mission,omitempty"`
	// Name: Company name as Glassdoor lists it. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Rating: Overall Glassdoor rating out of 5, or null when the company has none.
	Rating *float64 `json:"rating,omitempty"`
	// Ratings: Glassdoor's category ratings out of 5, or null when the source does not report them.
	Ratings *GlassdoorCompanyDataRatings `json:"ratings,omitempty"`
	// RecommendToFriend: Share of reviewers who would recommend the company to a friend, from 0 to 1, or null when Glassdoor shows none.
	RecommendToFriend *float64 `json:"recommendToFriend,omitempty"`
	// Revenue: Revenue band, for example "$10+ billion (USD)", or null when Glassdoor lists none.
	Revenue *string `json:"revenue,omitempty"`
	// ReviewCount: Number of reviews Glassdoor counts for the company, in every language, or null when Glassdoor shows none.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// SalaryCount: Number of salary reports, or null when the source does not report it.
	SalaryCount *int64 `json:"salaryCount,omitempty"`
	// ShortName: Short company name, or null when the source does not report it.
	ShortName *string `json:"shortName,omitempty"`
	// Size: Employee count band, for example "10000+ Employees", or null when Glassdoor lists none.
	Size *string `json:"size,omitempty"`
	// URL: Glassdoor company overview URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Company website, or null when Glassdoor lists none.
	Website *string `json:"website,omitempty"`
}

// GlassdoorCompanyDataRatings is a generated object type.
//
// Glassdoor's category ratings out of 5, or null when the source does not report them.
type GlassdoorCompanyDataRatings struct {
	// CareerOpportunities: Career opportunities rating.
	CareerOpportunities *float64 `json:"careerOpportunities,omitempty"`
	// CompensationBenefits: Compensation and benefits rating.
	CompensationBenefits *float64 `json:"compensationBenefits,omitempty"`
	// CultureValues: Culture and values rating.
	CultureValues *float64 `json:"cultureValues,omitempty"`
	// DiversityInclusion: Diversity and inclusion rating.
	DiversityInclusion *float64 `json:"diversityInclusion,omitempty"`
	// SeniorManagement: Senior management rating.
	SeniorManagement *float64 `json:"seniorManagement,omitempty"`
	// WorkLifeBalance: Work/life balance rating.
	WorkLifeBalance *float64 `json:"workLifeBalance,omitempty"`
}

// GlassdoorInterviewsInput is the request body for Glassdoor Interviews (glassdoor.interviews).
type GlassdoorInterviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Glassdoor employer id (e.g. 9079) or any Glassdoor company page URL that carries it (e.g. https://www.glassdoor.com/Overview/Working-at-Google-EI_IE9079.11,17.htm or https://www.glassdoor.com/Reviews/Google-Reviews-E9079.htm).
	Company string `json:"company"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GlassdoorInterviewsData is the data payload for Glassdoor Interviews (glassdoor.interviews).
type GlassdoorInterviewsData struct {
	// Items: Interview reports on this page, in the order Glassdoor serves them (mostly recent, not strictly by date). Populated whenever the provider has data for the entity.
	Items []GlassdoorInterviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GlassdoorInterviewsItem is a generated object type.
//
// One Glassdoor interview report: role, difficulty, experience, outcome, process and questions.
type GlassdoorInterviewsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Difficulty: Difficulty: VERY_EASY, EASY, AVERAGE, DIFFICULT or VERY_DIFFICULT, or null when not given.
	Difficulty *string `json:"difficulty,omitempty"`
	// DurationDays: Days the process took, or null when not given.
	DurationDays *int64 `json:"durationDays,omitempty"`
	// Experience: Experience: POSITIVE, NEUTRAL or NEGATIVE, or null when not given.
	Experience *string `json:"experience,omitempty"`
	// HelpfulCount: Helpful votes on the report, or null when the source does not report it.
	HelpfulCount *int64 `json:"helpfulCount,omitempty"`
	// ID: Glassdoor interview report id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// InterviewUtc: When the interview happened. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when not given or the source does not report it.
	InterviewUtc *float64 `json:"interviewUtc,omitempty"`
	// JobTitle: The role interviewed for. Populated whenever the provider has data for the entity.
	JobTitle string `json:"jobTitle"`
	// Location: Where the interview took place, or null when not given.
	Location *string `json:"location,omitempty"`
	// Outcome: Outcome, for example ACCEPT_OFFER, DECLINED_OFFER or NO_OFFER, or null when not given.
	Outcome *string `json:"outcome,omitempty"`
	// ProcessDescription: The candidate's description of the process, or null when not given.
	ProcessDescription *string `json:"processDescription,omitempty"`
	// Questions: Interview questions the candidate reported, or null when none or the source does not report them.
	Questions []string `json:"questions,omitempty"`
	// Source: How the candidate applied, for example APPLIED_ONLINE or EMPLOYEE_REFERRAL, or null when not given.
	Source *string `json:"source,omitempty"`
}

// GlassdoorJobsInput is the request body for Glassdoor Jobs (glassdoor.jobs).
type GlassdoorJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// EasyApply: When true, only return jobs offering Easy Apply. Keyword mode only.
	EasyApply *bool `json:"easyApply,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Location: City, region, or country to search within (keyword mode; e.g. United States, New York).
	Location *string `json:"location,omitempty"`
	// PostedLimit: Only jobs posted within this window (past 24 hours, week, or month). Keyword mode only.
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Job title or keywords to search (keyword mode). Provide this or a url.
	Query *string `json:"query,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `companyIndustry` or `logoUrl`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a job listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order: most recent (date) or best match (relevance). Keyword mode only.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Alternatively, a Glassdoor company or job search page URL to scrape (e.g. https://www.glassdoor.com/Jobs/Google-Jobs-E9079.htm). The filters below apply in keyword (query) mode.
	URL *string `json:"url,omitempty"`
	// WorkplaceType: Filter by workplace type (remote, hybrid, or onsite). Keyword mode only.
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// GlassdoorJobsData is the data payload for Glassdoor Jobs (glassdoor.jobs).
type GlassdoorJobsData struct {
	// Items: Job listing records for the search or company page. Populated whenever the provider has data for the entity.
	Items []GlassdoorJobsItem `json:"items"`
}

// GlassdoorJobsItem is a generated object type.
//
// A Glassdoor job listing: title, employer, location, salary estimate, rating, and the listing URL.
type GlassdoorJobsItem struct {
	// AgeInDays: Days since the listing was posted.
	AgeInDays *int64 `json:"ageInDays,omitempty"`
	// ApplyURL: Absolute Glassdoor URL that starts the application.
	ApplyURL *string `json:"applyUrl,omitempty"`
	// Company: Hiring employer name. Populated whenever the provider has data for the entity.
	Company *string `json:"company,omitempty"`
	// CompanyID: Glassdoor's numeric employer id, as a string.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustry: Primary industry of the hiring employer.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyRevenue: Employer revenue band as Glassdoor words it.
	CompanyRevenue *string `json:"companyRevenue,omitempty"`
	// CompanySize: Employer headcount band as Glassdoor words it (e.g. "1001 to 5000 Employees").
	CompanySize *string `json:"companySize,omitempty"`
	// CompanyType: Employer ownership type (e.g. "Company - Private").
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Full job description (may contain HTML).
	Description *string `json:"description,omitempty"`
	// EasyApply: Whether the listing supports Glassdoor Easy Apply.
	EasyApply *bool `json:"easyApply,omitempty"`
	// Expired: Whether Glassdoor reports the listing as expired.
	Expired *bool `json:"expired,omitempty"`
	// ID: Glassdoor job listing id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsSponsored: Whether the listing is a paid placement.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// Location: Job location (city, region).
	Location *string `json:"location,omitempty"`
	// LogoURL: Employer square logo image URL.
	LogoURL *string `json:"logoUrl,omitempty"`
	// NormalizedTitle: Glassdoor's normalized occupation title for the listing.
	NormalizedTitle *string `json:"normalizedTitle,omitempty"`
	// Rating: Employer Glassdoor star rating (0 when not rated).
	Rating *float64 `json:"rating,omitempty"`
	// Salary: Estimated salary range for the listing.
	Salary *GlassdoorJobsItemSalary `json:"salary,omitempty"`
	// Sector: Sector of the hiring employer.
	Sector *string `json:"sector,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Absolute Glassdoor job listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GlassdoorJobsItemSalary is a generated object type.
//
// Estimated salary range for the listing.
type GlassdoorJobsItemSalary struct {
	// Currency: ISO currency code for the salary figures.
	Currency *string `json:"currency,omitempty"`
	// Max: High end of the estimated salary range.
	Max *float64 `json:"max,omitempty"`
	// Median: Median of the estimated salary range.
	Median *float64 `json:"median,omitempty"`
	// Min: Low end of the estimated salary range.
	Min *float64 `json:"min,omitempty"`
	// Period: Pay period the figures cover (e.g. ANNUAL, HOURLY).
	Period *string `json:"period,omitempty"`
}

// GlassdoorReviewsInput is the request body for Glassdoor Reviews (glassdoor.reviews).
type GlassdoorReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Glassdoor employer id (e.g. 9079) or any Glassdoor company page URL that carries it (e.g. https://www.glassdoor.com/Overview/Working-at-Google-EI_IE9079.11,17.htm or https://www.glassdoor.com/Reviews/Google-Reviews-E9079.htm).
	Company string `json:"company"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GlassdoorReviewsData is the data payload for Glassdoor Reviews (glassdoor.reviews).
type GlassdoorReviewsData struct {
	// Items: Reviews on this page, newest first. Populated whenever the provider has data for the entity.
	Items []GlassdoorReviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GlassdoorReviewsItem is a generated object type.
//
// One Glassdoor employee review: headline, pros and cons, ratings and the reviewer's role.
type GlassdoorReviewsItem struct {
	// Cons: What the reviewer disliked. Populated whenever the provider has data for the entity.
	Cons string `json:"cons"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// EmployerResponse: The employer's public reply, or null when there is none or the source does not report it.
	EmployerResponse *string `json:"employerResponse,omitempty"`
	// ID: Glassdoor review id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsCurrentEmployee: Whether the reviewer still works there, or null when not given.
	IsCurrentEmployee *bool `json:"isCurrentEmployee,omitempty"`
	// JobTitle: The reviewer's job title, or null when not given.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Location: The reviewer's location, or null when not given or the source does not report it.
	Location *string `json:"location,omitempty"`
	// Pros: What the reviewer liked. Populated whenever the provider has data for the entity.
	Pros string `json:"pros"`
	// Rating: Overall rating out of 5. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// Ratings: The reviewer's category ratings out of 5; a category the reviewer skipped is null.
	Ratings *GlassdoorReviewsItemRatings `json:"ratings,omitempty"`
	// Title: Review headline. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// GlassdoorReviewsItemRatings is a generated object type.
//
// The reviewer's category ratings out of 5; a category the reviewer skipped is null.
type GlassdoorReviewsItemRatings struct {
	// CareerOpportunities: Career opportunities rating.
	CareerOpportunities *float64 `json:"careerOpportunities,omitempty"`
	// CompensationBenefits: Compensation and benefits rating.
	CompensationBenefits *float64 `json:"compensationBenefits,omitempty"`
	// CultureValues: Culture and values rating.
	CultureValues *float64 `json:"cultureValues,omitempty"`
	// DiversityInclusion: Diversity and inclusion rating.
	DiversityInclusion *float64 `json:"diversityInclusion,omitempty"`
	// SeniorManagement: Senior management rating.
	SeniorManagement *float64 `json:"seniorManagement,omitempty"`
	// WorkLifeBalance: Work/life balance rating.
	WorkLifeBalance *float64 `json:"workLifeBalance,omitempty"`
}

// GlassdoorSalariesInput is the request body for Glassdoor Salaries (glassdoor.salaries).
type GlassdoorSalariesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Glassdoor employer id (e.g. 9079) or any Glassdoor company page URL that carries it (e.g. https://www.glassdoor.com/Overview/Working-at-Google-EI_IE9079.11,17.htm or https://www.glassdoor.com/Reviews/Google-Reviews-E9079.htm).
	Company string `json:"company"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GlassdoorSalariesData is the data payload for Glassdoor Salaries (glassdoor.salaries).
type GlassdoorSalariesData struct {
	// Items: Job titles on this page, most-reported first. Populated whenever the provider has data for the entity.
	Items []GlassdoorSalariesItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GlassdoorSalariesItem is a generated object type.
//
// Glassdoor's pay figures for one job title at the company.
type GlassdoorSalariesItem struct {
	// BasePayMean: Mean base pay, or null when not given.
	BasePayMean *float64 `json:"basePayMean,omitempty"`
	// BasePayMedian: Median base pay, or null when not given.
	BasePayMedian *float64 `json:"basePayMedian,omitempty"`
	// BasePayP10: 10th percentile base pay, or null when not given.
	BasePayP10 *float64 `json:"basePayP10,omitempty"`
	// BasePayP90: 90th percentile base pay, or null when not given.
	BasePayP90 *float64 `json:"basePayP90,omitempty"`
	// CashBonusMean: Mean cash bonus, or null when not given.
	CashBonusMean *float64 `json:"cashBonusMean,omitempty"`
	// Currency: ISO 4217 currency code of the amounts. Populated whenever the provider has data for the entity.
	Currency string `json:"currency"`
	// JobTitle: Job title. Populated whenever the provider has data for the entity.
	JobTitle string `json:"jobTitle"`
	// PayPeriod: Pay period the amounts are in, for example ANNUAL, MONTHLY or HOURLY. Populated whenever the provider has data for the entity.
	PayPeriod string `json:"payPeriod"`
	// SalaryCount: Number of salary reports behind the figures, or null when not given.
	SalaryCount *int64 `json:"salaryCount,omitempty"`
	// TotalPayMean: Mean total pay (base plus additional pay), or null when not given.
	TotalPayMean *float64 `json:"totalPayMean,omitempty"`
	// TotalPayMedian: Median total pay, or null when not given.
	TotalPayMedian *float64 `json:"totalPayMedian,omitempty"`
}

// GlassdoorSearchCompaniesInput is the request body for Glassdoor Search Companies (glassdoor.search_companies).
type GlassdoorSearchCompaniesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Company name to search for (e.g. starbucks).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GlassdoorSearchCompaniesData is the data payload for Glassdoor Search Companies (glassdoor.search_companies).
type GlassdoorSearchCompaniesData struct {
	// Items: Matching companies on this page, in Glassdoor's order. Populated whenever the provider has data for the entity.
	Items []GlassdoorSearchCompaniesItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GlassdoorSearchCompaniesItem is a generated object type.
//
// One Glassdoor company that matches the search.
type GlassdoorSearchCompaniesItem struct {
	// ID: Glassdoor employer id; pass it as company to the other Glassdoor APIs. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Company logo URL, or null when there is none or the source does not report it.
	Image *string `json:"image,omitempty"`
	// JobCount: Number of open jobs, or null when not given.
	JobCount *int64 `json:"jobCount,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Rating: Overall Glassdoor rating out of 5, or null when the company has none.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// SalaryCount: Number of salary reports, or null when not given.
	SalaryCount *int64 `json:"salaryCount,omitempty"`
	// URL: Glassdoor company overview URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GlassdoorNamespace exposes typed methods for the glassdoor platform.
type GlassdoorNamespace struct {
	client *Client
}

// Company calls Glassdoor Company (slug "glassdoor.company").
//
// Fetch a Glassdoor company profile by employer id or company URL: overall and category ratings, review, salary and interview counts, CEO approval, size, revenue, industry and headquarters.
func (n *GlassdoorNamespace) Company(ctx context.Context, input GlassdoorCompanyInput, opts ...RequestOption) (*RunResult[GlassdoorCompanyData], error) {
	return runTyped[GlassdoorCompanyData](ctx, n.client, "glassdoor.company", input, opts...)
}

// Interviews calls Glassdoor Interviews (slug "glassdoor.interviews").
//
// Fetch a page of Glassdoor interview reports for a company by employer id or company URL: role, difficulty, experience, outcome, how the candidate applied, the process and the questions asked. Page with cursor.
func (n *GlassdoorNamespace) Interviews(ctx context.Context, input GlassdoorInterviewsInput, opts ...RequestOption) (*RunResult[GlassdoorInterviewsData], error) {
	return runTyped[GlassdoorInterviewsData](ctx, n.client, "glassdoor.interviews", input, opts...)
}

// IterInterviews iterates items across pages for Glassdoor Interviews (slug "glassdoor.interviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch a page of Glassdoor interview reports for a company by employer id or company URL: role, difficulty, experience, outcome, how the candidate applied, the process and the questions asked. Page with cursor.
func (n *GlassdoorNamespace) IterInterviews(ctx context.Context, input GlassdoorInterviewsInput, opts ...RequestOption) *Paginator[GlassdoorInterviewsItem, GlassdoorInterviewsData] {
	return newPaginator[GlassdoorInterviewsItem, GlassdoorInterviewsData](n.client, "glassdoor.interviews", input, "items", "nextCursor", opts...)
}

// Jobs calls Glassdoor Jobs (slug "glassdoor.jobs").
//
// Search Glassdoor job listings by keyword and location, or scrape any Glassdoor company or job search page URL - up to 20 normalized job records per request.
func (n *GlassdoorNamespace) Jobs(ctx context.Context, input GlassdoorJobsInput, opts ...RequestOption) (*RunResult[GlassdoorJobsData], error) {
	return runTyped[GlassdoorJobsData](ctx, n.client, "glassdoor.jobs", input, opts...)
}

// Reviews calls Glassdoor Reviews (slug "glassdoor.reviews").
//
// Fetch a page of Glassdoor employee reviews for a company by employer id or company URL: headline, pros, cons, overall and category ratings, the reviewer's role and date. Page with cursor.
func (n *GlassdoorNamespace) Reviews(ctx context.Context, input GlassdoorReviewsInput, opts ...RequestOption) (*RunResult[GlassdoorReviewsData], error) {
	return runTyped[GlassdoorReviewsData](ctx, n.client, "glassdoor.reviews", input, opts...)
}

// IterReviews iterates items across pages for Glassdoor Reviews (slug "glassdoor.reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch a page of Glassdoor employee reviews for a company by employer id or company URL: headline, pros, cons, overall and category ratings, the reviewer's role and date. Page with cursor.
func (n *GlassdoorNamespace) IterReviews(ctx context.Context, input GlassdoorReviewsInput, opts ...RequestOption) *Paginator[GlassdoorReviewsItem, GlassdoorReviewsData] {
	return newPaginator[GlassdoorReviewsItem, GlassdoorReviewsData](n.client, "glassdoor.reviews", input, "items", "nextCursor", opts...)
}

// Salaries calls Glassdoor Salaries (slug "glassdoor.salaries").
//
// Fetch a page of Glassdoor salary figures for a company by employer id or company URL: per job title, the number of reports and the mean, median and 10th to 90th percentile base pay, total pay and cash bonus. Page with cursor.
func (n *GlassdoorNamespace) Salaries(ctx context.Context, input GlassdoorSalariesInput, opts ...RequestOption) (*RunResult[GlassdoorSalariesData], error) {
	return runTyped[GlassdoorSalariesData](ctx, n.client, "glassdoor.salaries", input, opts...)
}

// IterSalaries iterates items across pages for Glassdoor Salaries (slug "glassdoor.salaries").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch a page of Glassdoor salary figures for a company by employer id or company URL: per job title, the number of reports and the mean, median and 10th to 90th percentile base pay, total pay and cash bonus. Page with cursor.
func (n *GlassdoorNamespace) IterSalaries(ctx context.Context, input GlassdoorSalariesInput, opts ...RequestOption) *Paginator[GlassdoorSalariesItem, GlassdoorSalariesData] {
	return newPaginator[GlassdoorSalariesItem, GlassdoorSalariesData](n.client, "glassdoor.salaries", input, "items", "nextCursor", opts...)
}

// SearchCompanies calls Glassdoor Search Companies (slug "glassdoor.search_companies").
//
// Search Glassdoor companies by name and get each match's employer id, rating and review, salary and job counts. Pass an id to the other Glassdoor APIs. Page with cursor.
func (n *GlassdoorNamespace) SearchCompanies(ctx context.Context, input GlassdoorSearchCompaniesInput, opts ...RequestOption) (*RunResult[GlassdoorSearchCompaniesData], error) {
	return runTyped[GlassdoorSearchCompaniesData](ctx, n.client, "glassdoor.search_companies", input, opts...)
}

// IterSearchCompanies iterates items across pages for Glassdoor Search Companies (slug "glassdoor.search_companies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Glassdoor companies by name and get each match's employer id, rating and review, salary and job counts. Pass an id to the other Glassdoor APIs. Page with cursor.
func (n *GlassdoorNamespace) IterSearchCompanies(ctx context.Context, input GlassdoorSearchCompaniesInput, opts ...RequestOption) *Paginator[GlassdoorSearchCompaniesItem, GlassdoorSearchCompaniesData] {
	return newPaginator[GlassdoorSearchCompaniesItem, GlassdoorSearchCompaniesData](n.client, "glassdoor.search_companies", input, "items", "nextCursor", opts...)
}
