// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// JobSearchTheirstackInput is the request body for Job Search - TheirStack (job_search.theirstack).
type JobSearchTheirstackInput struct {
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
	// DiscoveredAtGte: Only jobs discovered by TheirStack on this date or datetime or after will be returned. In UTC timezone.
	DiscoveredAtGte *string `json:"discoveredAtGte,omitempty"`
	// DiscoveredAtLte: Only jobs discovered by TheirStack on this date or datetime or before will be returned. In UTC timezone.
	DiscoveredAtLte *string `json:"discoveredAtLte,omitempty"`
	// DiscoveredAtMaxAgeDays: If 0, only return jobs added to our database in the current day. If 1, from today and yesterday, etc.
	DiscoveredAtMaxAgeDays *int64 `json:"discoveredAtMaxAgeDays,omitempty"`
	// DiscoveredAtMinAgeDays: If 1, only return jobs discovered by TheirStack until yesterday. If 2, until 2 days ago, etc.
	DiscoveredAtMinAgeDays *int64 `json:"discoveredAtMinAgeDays,omitempty"`
	// EasyApply: If True, only return jobs that can be applied directly through the job board. If False, only return jobs that require redirecting to the company's website.
	EasyApply *bool `json:"easyApply,omitempty"`
	// EmploymentStatusesOr: Filter jobs by employment status. Returns jobs that match any of the specified employment types. If no values are provided or an empty list is sent, all jobs regardless of employment status will be returned.
	EmploymentStatusesOr []string `json:"employmentStatusesOr,omitempty"`
	// FinalURLExists: (Use `property_exists_or / property_exists_and` instead) Only return jobs with a final URL. Typically jobs that were originally posted on an ATS. If True, only return jobs with a final URL. If False, only return jobs without a final URL. If None, return all jobs.
	FinalURLExists *bool `json:"finalUrlExists,omitempty"`
	// FundingStageOr: Funding stages of companies returned. Possible values: ['angel', 'convertible_note', 'debt_financing', 'equity_crowdfunding', 'other', 'private_equity', 'seed', 'series_a', 'series_b', 'series_c', 'series_d', 'series_e', 'series_f', 'series_g', 'series_h', 'venture_round_not_specified', 'series_i', 'series_j', 'undisclosed', 'series_unknown', 'pre_seed', 'post_ipo_secondary', 'post_ipo_equity', 'post_ipo_debt', 'non_equity_assistance', 'late_vc', 'initial_coin_offering', 'growth_equity_vc', 'grant', 'early_vc', 'corporate_round', 'secondary_market', 'product_crowdfunding']
	FundingStageOr []string `json:"fundingStageOr,omitempty"`
	// HiringManagersExists: (Use `property_exists_or / property_exists_and` instead) If True, only return jobs with a hiring manager. If False, only return jobs without a hiring manager. If None, return all jobs.
	HiringManagersExists *bool `json:"hiringManagersExists,omitempty"`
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
	IndustryOr []string `json:"industryOr,omitempty"`
	// JobCountryCodeNot: 2-letter ISO country code of the location of the job. Can pass more than 1. Will exclude jobs from these countries
	JobCountryCodeNot []string `json:"jobCountryCodeNot,omitempty"`
	// JobCountryCodeOr: 2-letter ISO country code of the location of the job. Can pass more than 1
	JobCountryCodeOr []string `json:"jobCountryCodeOr,omitempty"`
	// JobDescriptionContainsNot: Exclude jobs whose description contains any of these whole words using word boundaries (\b). Case-insensitive by default, except for the patterns that are uppercase - in that case we'll respect it. Only finds complete words (e.g., searching 'quality' won't match 'inequality'). Results will exclude jobs whose description contains any of these words.
	JobDescriptionContainsNot []string `json:"jobDescriptionContainsNot,omitempty"`
	// JobDescriptionContainsOr: Search for whole words in job descriptions using word boundaries (\b). Case-insensitive by default, except for the patterns that are uppercase - in that case we'll respect it. Only finds complete words (e.g., searching 'quality' won't match 'inequality'). Results will include jobs whose description contains any of these words.
	JobDescriptionContainsOr []string `json:"jobDescriptionContainsOr,omitempty"`
	// JobDescriptionPatternAnd: Regex patterns that must ALL match the job description (AND logic). Use (?i) at the start of a pattern to make it case-insensitive. Results will only include jobs whose description matches every pattern in this list.
	JobDescriptionPatternAnd []string `json:"jobDescriptionPatternAnd,omitempty"`
	// JobDescriptionPatternCaseSensitiveOr: Deprecated. Use job_description_pattern_or instead, which now behaves identically.
	JobDescriptionPatternCaseSensitiveOr []string `json:"jobDescriptionPatternCaseSensitiveOr,omitempty"`
	// JobDescriptionPatternIsCaseInsensitive: Deprecated. Has no effect.
	JobDescriptionPatternIsCaseInsensitive *bool `json:"jobDescriptionPatternIsCaseInsensitive,omitempty"`
	// JobDescriptionPatternNot: Regex patterns to look for in job descriptions. Case-sensitive. Results will include jobs whose description don't match any of these patterns. Use (?i) at the start of a pattern to make it case-insensitive. Can pass more than one.
	JobDescriptionPatternNot []string `json:"jobDescriptionPatternNot,omitempty"`
	// JobDescriptionPatternOr: Regex patterns to look for in job descriptions. Case-sensitive. Results will include jobs whose description matches any of these patterns. Use (?i) at the start of a pattern to make it case-insensitive. Can pass more than one.
	JobDescriptionPatternOr []string `json:"jobDescriptionPatternOr,omitempty"`
	// JobIDNot: Exclude jobs with these IDs.
	JobIDNot []int64 `json:"jobIdNot,omitempty"`
	// JobIDOr: Get jobs with these IDs only.
	JobIDOr []int64 `json:"jobIdOr,omitempty"`
	// JobIDs: Get jobs with these IDs only. Deprecated parameter, use job_id_or instead.
	JobIDs []int64 `json:"jobIds,omitempty"`
	// JobKeywordSlugAnd: Will return jobs where all of these keyword slugs appear. Case sensitive. Check out all the keywords we track at GET /v0/catalog/keywords
	JobKeywordSlugAnd []string `json:"jobKeywordSlugAnd,omitempty"`
	// JobKeywordSlugNot: Will return jobs where none of these keyword slugs appear. Case sensitive. Check out all the keywords we track at GET /v0/catalog/keywords
	JobKeywordSlugNot []string `json:"jobKeywordSlugNot,omitempty"`
	// JobKeywordSlugOr: Will return jobs where any of these keyword slugs appear. Case sensitive. Check out all the keywords we track at GET /v0/catalog/keywords
	JobKeywordSlugOr []string `json:"jobKeywordSlugOr,omitempty"`
	// JobLocationNot: Filter jobs by location. Returns jobs whose locations DO NOT match ANY of the specified location criteria. Each location criteria is specified using a JobLocationFilter object. (You can find location IDs using the locations catalog endpoint)
	JobLocationNot []string `json:"jobLocationNot,omitempty"`
	// JobLocationOr: Filter jobs by location. Returns jobs whose locations match ANY of the specified location criteria. Each location criteria is specified using a JobLocationFilter object. (You can find location IDs using the locations catalog endpoint)
	JobLocationOr []string `json:"jobLocationOr,omitempty"`
	// JobLocationPatternNot: Regex patterns to exclude job locations. Case-insensitive. Searches both the location field and the enhanced locations array (using normalized city and state name fields within each location element). Jobs matching ANY of the provided patterns will be EXCLUDED from results. Use this to filter out specific locations.
	JobLocationPatternNot []string `json:"jobLocationPatternNot,omitempty"`
	// JobLocationPatternOr: Regex patterns to match job locations. Case-insensitive. Searches both the location field and the enhanced locations array (using normalized city and state name fields within each location element). Jobs matching ANY of the provided patterns will be returned. Use this to find jobs in specific cities, states, or regions.
	JobLocationPatternOr []string `json:"jobLocationPatternOr,omitempty"`
	// JobSeniorityOr: Will return jobs where the seniority is any of the ones passed here
	JobSeniorityOr []string `json:"jobSeniorityOr,omitempty"`
	// JobTechnologySlugAnd: Will return jobs where all of these technologies appear. Case sensitive. Pass slugs. Check out all the technologies we track with the technologies endpoint.
	JobTechnologySlugAnd []string `json:"jobTechnologySlugAnd,omitempty"`
	// JobTechnologySlugNot: Will return jobs where none of these technologies appear. Case sensitive. Pass slugs. Check out all the technologies we track with the technologies endpoint.
	JobTechnologySlugNot []string `json:"jobTechnologySlugNot,omitempty"`
	// JobTechnologySlugOr: Will return jobs where any of these technologies appear. Case sensitive. Pass slugs. Check out all the technologies we track with the technologies endpoint. If you pass more than one technology, we will return jobs that mentnion all of the technologies.
	JobTechnologySlugOr []string `json:"jobTechnologySlugOr,omitempty"`
	// JobTitleNot: Natural language patterns to match job titles. Case-insensitive. Only jobs with title that do not match any of these patterns will be returned. Uses Postgres full text search.
	JobTitleNot []string `json:"jobTitleNot,omitempty"`
	// JobTitleOr: Natural language patterns to match job titles. Case-insensitive. Only jobs with title that match any of these patterns will be returned. Uses Postgres full text search.
	JobTitleOr []string `json:"jobTitleOr,omitempty"`
	// JobTitlePatternAnd: Regex patterns to match job titles. Case-insensitive. Only jobs with title that match all of these patterns will be returned.
	JobTitlePatternAnd []string `json:"jobTitlePatternAnd,omitempty"`
	// JobTitlePatternNot: Regex patterns to match job titles. Case-insensitive. Jobs whose job title doesn't match any of the patterns will be returned.
	JobTitlePatternNot []string `json:"jobTitlePatternNot,omitempty"`
	// JobTitlePatternOr: Regex patterns to match job titles. Case-insensitive. Jobs whose job title matches of the filters will be returned.
	JobTitlePatternOr []string `json:"jobTitlePatternOr,omitempty"`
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
	// MaxSalaryUSD: Maximum annual salary in USD. For example, 150000 means $150,000.
	MaxSalaryUSD *float64 `json:"maxSalaryUsd,omitempty"`
	// MinEmployeeCount: Minimum number of employees in a company
	MinEmployeeCount *int64 `json:"minEmployeeCount,omitempty"`
	// MinEmployeeCountOrNull: Minimum number of employees in a company. If we don't have company size information, we will return it as well.
	MinEmployeeCountOrNull *int64 `json:"minEmployeeCountOrNull,omitempty"`
	// MinFundingUSD: Minimum company funding, in USD
	MinFundingUSD *int64 `json:"minFundingUsd,omitempty"`
	// MinRevenueUSD: Minimum company revenue, in USD
	MinRevenueUSD *int64 `json:"minRevenueUsd,omitempty"`
	// MinSalaryUSD: Minimum annual salary in USD. For example, 100000 means $100,000.
	MinSalaryUSD *float64 `json:"minSalaryUsd,omitempty"`
	// Offset: Number of results to skip. Required for offset-based pagination.
	Offset *int64 `json:"offset,omitempty"`
	// OnlyJobsWithHiringManagers: Only return jobs with a hiring manager. If True, only return jobs with a hiring manager. If False, only return jobs without a hiring manager. If None, return all jobs.
	OnlyJobsWithHiringManagers *bool `json:"onlyJobsWithHiringManagers,omitempty"`
	// OnlyJobsWithReportsTo: Only return jobs where we identified the role the hired person would report to. Deprecated field, use reports_to_exists instead.
	OnlyJobsWithReportsTo *bool `json:"onlyJobsWithReportsTo,omitempty"`
	// OnlyYcCompanies: Only return YC companies
	OnlyYcCompanies *bool `json:"onlyYcCompanies,omitempty"`
	// OrderBy: List of column objects. You can pass several columns to order by, in order of priority. Only `field` is required, `desc` is True by default.
	OrderBy []string `json:"orderBy,omitempty"`
	// Page: Page number. Required when using page-based pagination.
	Page *int64 `json:"page,omitempty"`
	// PostedAtGte: ISO 8601 date string (yyyy-mm-dd). Only jobs published in this date or after will be returned.
	PostedAtGte *string `json:"postedAtGte,omitempty"`
	// PostedAtLte: ISO 8601 date string (yyyy-mm-dd). Only jobs published in this date or before will be returned.
	PostedAtLte *string `json:"postedAtLte,omitempty"`
	// PostedAtMaxAgeDays: Date posted max age in days. If 0, only return jobs posted today. If 1, from today and yesterday, etc.
	PostedAtMaxAgeDays *int64 `json:"postedAtMaxAgeDays,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality     *string  `json:"preferQuality,omitempty"`
	PropertyExistsAnd []string `json:"propertyExistsAnd,omitempty"`
	// PropertyExistsOr: Return jobs that have any of these fields not null. For example, if you pass ['final_url'], it will return jobs that have a final_url set. This field also support chaining of fields. For example, if you pass ['company_object.domain', 'company_object.linkedin_url'], it will return jobs that have a company domain or a company linkedin_url set.
	PropertyExistsOr []string `json:"propertyExistsOr,omitempty"`
	// Remote: True: only show remote jobs. False: only show non-remote jobs. None: show all jobs.
	Remote *bool `json:"remote,omitempty"`
	// ReportsToExists: Only return jobs where we identified the role the hired person would report to. If True, only return jobs where we identified the role the hired person would report to. If False, only return jobs where we didn't identify the role the hired person would report to. If None, return all jobs.
	ReportsToExists *bool `json:"reportsToExists,omitempty"`
	// ScraperNamePatternOr: Regex patterns to match job sources. Case-insensitive.
	ScraperNamePatternOr []string `json:"scraperNamePatternOr,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URLDomainNot: Exclude jobs if their URL domain (from `url` or `source_url`) is in the provided case-insensitive list. For example, ['greenhouse.io', 'workable.com'] will exclude URLs containing 'greenhouse.io' or 'workable.com'. Refer to our list of sources at https://theirstack.com/en/docs/data/job/sources.
	URLDomainNot []string `json:"urlDomainNot,omitempty"`
	// URLDomainOr: Include jobs only if their URL domain (from `url` or `source_url`) is in the provided case-insensitive list. For example, ['greenhouse.io', 'workable.com'] will match URLs containing 'greenhouse.io' or 'workable.com'. Refer to our list of sources at https://theirstack.com/en/docs/data/job/sources.
	URLDomainOr []string `json:"urlDomainOr,omitempty"`
}

// JobSearchTheirstackData is the data payload for Job Search - TheirStack (job_search.theirstack).
type JobSearchTheirstackData struct {
	// Jobs: Matching job posts, each carrying the hiring company's firmographic record.
	Jobs []JobSearchTheirstackJob `json:"jobs"`
	// TotalCompanies: Distinct companies matching the filters. TheirStack computes it only when you send includeTotalResults.
	TotalCompanies *int64 `json:"totalCompanies,omitempty"`
	// TotalResults: Rows matching the filters across all pages. TheirStack computes it only when you send includeTotalResults, and omits it otherwise.
	TotalResults *int64 `json:"totalResults,omitempty"`
	// TruncatedCompanies: Companies TheirStack withheld because the plan's result ceiling was reached.
	TruncatedCompanies *int64 `json:"truncatedCompanies,omitempty"`
	// TruncatedResults: Rows TheirStack withheld because the plan's result ceiling was reached.
	TruncatedResults *int64 `json:"truncatedResults,omitempty"`
}

// JobSearchTheirstackJob is a generated object type.
type JobSearchTheirstackJob struct {
	// AvgAnnualSalaryUSD: Midpoint of the posted annual salary, converted to USD.
	AvgAnnualSalaryUSD *float64 `json:"avgAnnualSalaryUsd,omitempty"`
	// Cities: Every city the post covers.
	Cities []string `json:"cities,omitempty"`
	// ClosedUtc: UTC epoch timestamp in seconds (Unix time) the post closed. Multiply by 1000 for a JS Date in milliseconds.
	ClosedUtc *float64 `json:"closedUtc,omitempty"`
	// Company: The hiring company's full TheirStack firmographic record.
	Company *JobSearchTheirstackJobCompany `json:"company,omitempty"`
	// CompanyDomain: Hiring company domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyName: Hiring company name.
	CompanyName *string `json:"companyName,omitempty"`
	// Continents: Every continent the post covers.
	Continents []string `json:"continents,omitempty"`
	// Countries: Every country the post covers.
	Countries []string `json:"countries,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// CountryCodes: Every country code the post covers.
	CountryCodes []string `json:"countryCodes,omitempty"`
	// Description: Full job description text.
	Description *string `json:"description,omitempty"`
	// DiscoveredUtc: UTC epoch timestamp in seconds (Unix time) TheirStack first saw the post. Multiply by 1000 for a JS Date in milliseconds.
	DiscoveredUtc *float64 `json:"discoveredUtc,omitempty"`
	// EasyApply: True when the post supports one-click apply.
	EasyApply *bool `json:"easyApply,omitempty"`
	// EmploymentStatuses: Employment types, e.g. full_time.
	EmploymentStatuses []string `json:"employmentStatuses,omitempty"`
	// FinalURL: URL the post redirects to, when it does.
	FinalURL *string `json:"finalUrl,omitempty"`
	// HasBlurredData: True when TheirStack redacted part of the record on this plan.
	HasBlurredData *bool `json:"hasBlurredData,omitempty"`
	// Hybrid: True for a hybrid role.
	Hybrid *bool `json:"hybrid,omitempty"`
	// JobID: TheirStack's own identifier for the post.
	JobID *string `json:"jobId"`
	// KeywordSlugs: Keyword slugs found in the post.
	KeywordSlugs []string `json:"keywordSlugs,omitempty"`
	// Latitude: Latitude of the posted location.
	Latitude *float64 `json:"latitude,omitempty"`
	// Location: Location as posted.
	Location *string `json:"location,omitempty"`
	// Locations: Every resolved location the post covers, with TheirStack's geographic breakdown.
	Locations []JobSearchTheirstackJobLocation `json:"locations,omitempty"`
	// LongLocation: Long form of the location.
	LongLocation *string `json:"longLocation,omitempty"`
	// Longitude: Longitude of the posted location.
	Longitude *float64 `json:"longitude,omitempty"`
	// ManagerRoles: Manager roles TheirStack extracted from the post.
	ManagerRoles []string `json:"managerRoles,omitempty"`
	// MatchingPhrases: Phrases from your pattern filters that matched this post.
	MatchingPhrases []string `json:"matchingPhrases,omitempty"`
	// MatchingWords: Words from your pattern filters that matched this post.
	MatchingWords []string `json:"matchingWords,omitempty"`
	// MaxAnnualSalary: Upper bound of the posted annual salary, in the posted currency.
	MaxAnnualSalary *float64 `json:"maxAnnualSalary,omitempty"`
	// MaxAnnualSalaryUSD: Upper bound of the posted annual salary, converted to USD.
	MaxAnnualSalaryUSD *float64 `json:"maxAnnualSalaryUsd,omitempty"`
	// MinAnnualSalary: Lower bound of the posted annual salary, in the posted currency.
	MinAnnualSalary *float64 `json:"minAnnualSalary,omitempty"`
	// MinAnnualSalaryUSD: Lower bound of the posted annual salary, converted to USD.
	MinAnnualSalaryUSD *float64 `json:"minAnnualSalaryUsd,omitempty"`
	// NormalizedTitle: TheirStack's normalized form of the title.
	NormalizedTitle *string `json:"normalizedTitle,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// PostedUtc: UTC epoch timestamp in seconds (Unix time) the job was posted. Multiply by 1000 for a JS Date in milliseconds.
	PostedUtc *float64 `json:"postedUtc,omitempty"`
	// Remote: True for a fully remote role.
	Remote *bool `json:"remote,omitempty"`
	// Reposted: True when the post is a repost of an earlier one.
	Reposted *bool `json:"reposted,omitempty"`
	// RepostedUtc: UTC epoch timestamp in seconds (Unix time) the post was last reposted. Multiply by 1000 for a JS Date in milliseconds.
	RepostedUtc *float64 `json:"repostedUtc,omitempty"`
	// SalaryCurrency: Currency the posted salary is in.
	SalaryCurrency *string `json:"salaryCurrency,omitempty"`
	// SalaryString: Salary exactly as the post states it.
	SalaryString *string `json:"salaryString,omitempty"`
	// Seniority: Seniority band TheirStack assigns, e.g. mid_level.
	Seniority *string `json:"seniority,omitempty"`
	// ShortLocation: Short form of the location.
	ShortLocation *string `json:"shortLocation,omitempty"`
	// SourceURL: URL TheirStack found the post at.
	SourceURL *string `json:"sourceUrl,omitempty"`
	// StateCode: State or region code.
	StateCode *string `json:"stateCode,omitempty"`
	// TechnologySlugs: Technology slugs found in the post.
	TechnologySlugs []string `json:"technologySlugs,omitempty"`
	// Title: Job title as posted.
	Title *string `json:"title"`
	// URL: URL of the job post.
	URL *string `json:"url,omitempty"`
}

// JobSearchTheirstackJobCompany is a generated object type.
//
// The hiring company's full TheirStack firmographic record.
type JobSearchTheirstackJobCompany struct {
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
	Name *string `json:"name,omitempty"`
	// NumBuyingIntentTopics: Distinct buying-intent topics detected in the company's job posts.
	NumBuyingIntentTopics *int64 `json:"numBuyingIntentTopics,omitempty"`
	// NumJobs: Job posts TheirStack holds for the company, all time.
	NumJobs *int64 `json:"numJobs,omitempty"`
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
	// TechnologyNames: Human-readable names for those technologies.
	TechnologyNames []string `json:"technologyNames,omitempty"`
	// TechnologySlugs: Technology slugs found in the company's job posts. These are the values the technology filters take.
	TechnologySlugs []string `json:"technologySlugs,omitempty"`
	// TotalFundingUSD: Total capital raised, in USD.
	TotalFundingUSD *float64 `json:"totalFundingUsd,omitempty"`
	// URL: Company website URL.
	URL *string `json:"url,omitempty"`
	// YcBatch: Y Combinator batch, e.g. W20, for companies that went through it.
	YcBatch *string `json:"ycBatch,omitempty"`
}

// JobSearchTheirstackJobLocation is a generated object type.
type JobSearchTheirstackJobLocation struct {
	// Address: Street address, when the post gives one.
	Address *string `json:"address,omitempty"`
	// Admin1Code: First-level administrative division code.
	Admin1Code *string `json:"admin1Code,omitempty"`
	// Admin1Name: First-level administrative division name.
	Admin1Name *string `json:"admin1Name,omitempty"`
	// Admin2Code: Second-level administrative division code.
	Admin2Code *string `json:"admin2Code,omitempty"`
	// Admin2Name: Second-level administrative division name.
	Admin2Name *string `json:"admin2Name,omitempty"`
	// City: City.
	City *string `json:"city,omitempty"`
	// Continent: Continent code, e.g. NA.
	Continent *string `json:"continent,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// DisplayName: Location as one display string.
	DisplayName *string `json:"displayName,omitempty"`
	// FeatureCode: GeoNames feature code for the place.
	FeatureCode *string `json:"featureCode,omitempty"`
	// Latitude: Latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// LocationID: TheirStack's identifier for the place.
	LocationID *string `json:"locationId,omitempty"`
	// Longitude: Longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Location name.
	Name *string `json:"name"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
	// StateCode: State or region code.
	StateCode *string `json:"stateCode,omitempty"`
	// Type: Granularity of the place, e.g. city, state, country.
	Type *string `json:"type,omitempty"`
}

// JobSearchNamespace exposes typed methods for the jobSearch platform.
type JobSearchNamespace struct {
	client *Client
}

// Theirstack calls Job Search - TheirStack (slug "job_search.theirstack").
//
// Search TheirStack's job-post index by company, technology, keyword, title, seniority, salary, location and how recently the post appeared, and get the hiring company's full firmographic record with every post. Billed per job returned.
func (n *JobSearchNamespace) Theirstack(ctx context.Context, input JobSearchTheirstackInput, opts ...RequestOption) (*RunResult[JobSearchTheirstackData], error) {
	return runTyped[JobSearchTheirstackData](ctx, n.client, "job_search.theirstack", input, opts...)
}
