// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// IndeedCompanyInput is the request body for Indeed Company (indeed.company).
type IndeedCompanyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Indeed company page name or URL (e.g. Starbucks or https://www.indeed.com/cmp/Starbucks). Use the name exactly as it appears in the company's indeed.com/cmp/ address.
	Company string `json:"company"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `ceoName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a company that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// IndeedCompanyData is the data payload for Indeed Company (indeed.company).
//
// An Indeed company page: identity, rating and review count, size, revenue, industry and CEO approval.
type IndeedCompanyData struct {
	// CeoApprovalPercent: Percent of reviewers who approve of the CEO, or null when Indeed shows none.
	CeoApprovalPercent *int64 `json:"ceoApprovalPercent,omitempty"`
	// CeoName: CEO name, or null when Indeed lists none or the source does not report it.
	CeoName *string `json:"ceoName,omitempty"`
	// Description: The company's description on Indeed, or null when there is none.
	Description *string `json:"description,omitempty"`
	// Founded: Year founded, or null when Indeed lists none.
	Founded *int64 `json:"founded,omitempty"`
	// Headquarters: Headquarters location, or null when Indeed lists none.
	Headquarters *string `json:"headquarters,omitempty"`
	// Image: Company logo URL, or null when there is none.
	Image *string `json:"image,omitempty"`
	// Industry: Industry, or null when Indeed lists none.
	Industry *string `json:"industry,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Rating: Overall Indeed rating out of 5, or null when the company has none.
	Rating *float64 `json:"rating,omitempty"`
	// Revenue: Revenue band as Indeed words it, or null when Indeed lists none. Sources word the band differently.
	Revenue *string `json:"revenue,omitempty"`
	// ReviewCount: Number of Indeed reviews, or null when the company has none.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Size: Employee count band as Indeed words it, for example "10,000+", or null when Indeed lists none.
	Size *string `json:"size,omitempty"`
	// Slug: The company's Indeed page name, as in indeed.com/cmp/<slug>. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// URL: Indeed company page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Company website, or null when Indeed lists none.
	Website *string `json:"website,omitempty"`
}

// IndeedCompanyReviewsInput is the request body for Indeed Company Reviews (indeed.company_reviews).
type IndeedCompanyReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Indeed company page name or URL (e.g. Starbucks or https://www.indeed.com/cmp/Starbucks). Use the name exactly as it appears in the company's indeed.com/cmp/ address.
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

// IndeedCompanyReviewsData is the data payload for Indeed Company Reviews (indeed.company_reviews).
type IndeedCompanyReviewsData struct {
	// Items: Reviews on this page, newest first. Populated whenever the provider has data for the entity.
	Items []IndeedCompanyReviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// IndeedCompanyReviewsItem is a generated object type.
//
// One Indeed company review: headline, text, rating and the reviewer's role and location.
type IndeedCompanyReviewsItem struct {
	// Cons: What the reviewer disliked, or null when not given or the source does not report it.
	Cons *string `json:"cons,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// HelpfulCount: Helpful votes on the review, or null when not given.
	HelpfulCount *int64 `json:"helpfulCount,omitempty"`
	// ID: Indeed review id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsCurrentEmployee: Whether the reviewer still works there, or null when not given.
	IsCurrentEmployee *bool `json:"isCurrentEmployee,omitempty"`
	// JobTitle: The reviewer's job title, or null when not given.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Location: The reviewer's location, or null when not given.
	Location *string `json:"location,omitempty"`
	// Pros: What the reviewer liked, or null when not given or the source does not report it.
	Pros *string `json:"pros,omitempty"`
	// Rating: Overall rating out of 5. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// Text: Review text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review headline. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Indeed review URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// IndeedJobInput is the request body for Indeed Job (indeed.job).
type IndeedJobInput struct {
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
	// URL: Indeed job URL (e.g. https://www.indeed.com/viewjob?jk=bc4459db04a126de, or a search page URL carrying vjk=bc4459db04a126de) or the bare 16-character job key.
	URL string `json:"url"`
}

// IndeedJobData is the data payload for Indeed Job (indeed.job).
//
// One Indeed job posting: title, employer, location, pay, job types, benefits and the full description.
type IndeedJobData struct {
	// ApplyURL: URL that starts the application, or null when not given.
	ApplyURL *string `json:"applyUrl,omitempty"`
	// Benefits: Benefits listed on the posting, or null when none.
	Benefits []string `json:"benefits,omitempty"`
	// City: City, or null when not given.
	City *string `json:"city,omitempty"`
	// Company: Employer name, or null when the source does not report it.
	Company *string `json:"company,omitempty"`
	// CompanyURL: Indeed company page URL for the employer, or null when the employer has none.
	CompanyURL *string `json:"companyUrl,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code, or null when not given.
	Country *string `json:"country,omitempty"`
	// CreatedUtc: When the job was posted. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when not given.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Plain-text job description, or null when not given.
	Description *string `json:"description,omitempty"`
	// JobID: Indeed job key. Populated whenever the provider has data for the entity.
	JobID string `json:"jobId"`
	// JobTypes: Employment types, for example Full-time or Part-time, or null when not given.
	JobTypes []string `json:"jobTypes,omitempty"`
	// Location: Job location as Indeed formats it, or null when not given.
	Location *string `json:"location,omitempty"`
	// PostalCode: Postal code, or null when not given.
	PostalCode *string `json:"postalCode,omitempty"`
	// Remote: Whether the job is remote, or null when not given.
	Remote *bool `json:"remote,omitempty"`
	// SalaryCurrency: ISO 4217 currency code of the pay, or null when the listing shows no pay.
	SalaryCurrency *string `json:"salaryCurrency,omitempty"`
	// SalaryMax: Highest pay in the posted range, or null when the listing shows no pay.
	SalaryMax *float64 `json:"salaryMax,omitempty"`
	// SalaryMin: Lowest pay in the posted range, or null when the listing shows no pay.
	SalaryMin *float64 `json:"salaryMin,omitempty"`
	// SalaryUnit: Pay period: YEAR, MONTH, WEEK, DAY or HOUR, or null when the listing shows no pay.
	SalaryUnit *string `json:"salaryUnit,omitempty"`
	// State: State or region, or null when not given.
	State *string `json:"state,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Indeed job posting URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// IndeedJobsInput is the request body for Indeed Jobs (indeed.jobs).
type IndeedJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter country site code (e.g. us, uk, de). Outside the US, salary may be null even when the Indeed listing shows pay.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-100, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Location: City, state, zip, or 'remote'.
	Location *string `json:"location,omitempty"`
	// PostedLimit: Only return jobs posted within this window: 24h (past day) or week (past 7 days). Omit for all dates.
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Job search keywords (e.g. software engineer).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `rating` or `streetAddress`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// IndeedJobsData is the data payload for Indeed Jobs (indeed.jobs).
type IndeedJobsData struct {
	// Items: Job listing records: title, employer, location, salary when available, job type, posting date, and description. Populated whenever the provider has data for the entity.
	Items []IndeedJobsItem `json:"items"`
}

// IndeedJobsItem is a generated object type.
type IndeedJobsItem struct {
	// Admin2Code: Second-level administrative division code (county) for the job location.
	Admin2Code *string `json:"admin2Code,omitempty"`
	// ApplyURL: External URL that starts the application, usually the employer's own tracking system.
	ApplyURL *string `json:"applyUrl,omitempty"`
	City     *string `json:"city,omitempty"`
	// Company: Populated whenever the provider has data for the entity.
	Company *string `json:"company,omitempty"`
	// CompanyDescription: Short employer description as Indeed publishes it.
	CompanyDescription *string `json:"companyDescription,omitempty"`
	// CompanyRevenue: Employer revenue band as Indeed words it.
	CompanyRevenue *string `json:"companyRevenue,omitempty"`
	// CompanySize: Employer headcount band as Indeed words it (e.g. "501 to 1,000").
	CompanySize *string `json:"companySize,omitempty"`
	// CompanyURL: Indeed company page URL for the employer.
	CompanyURL *string `json:"companyUrl,omitempty"`
	// CompanyWebsite: Employer's own website.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	Country        *string `json:"country,omitempty"`
	// DatePublished: ISO 8601 publish date.
	DatePublished *string `json:"datePublished,omitempty"`
	// Description: Plain-text job description.
	Description *string `json:"description,omitempty"`
	// DiscoveredUtc: UTC epoch timestamp in seconds (Unix time) when the listing appeared on Indeed. Multiply by 1000 for a JS Date in milliseconds.
	DiscoveredUtc *float64 `json:"discoveredUtc,omitempty"`
	Expired       *bool    `json:"expired,omitempty"`
	// JobID: Indeed job key. Populated whenever the provider has data for the entity.
	JobID string `json:"jobId"`
	// Language: Language code of the posting, e.g. en.
	Language *string `json:"language,omitempty"`
	// Latitude: Latitude of the job location.
	Latitude *float64 `json:"latitude,omitempty"`
	// LogoURL: Employer logo image URL.
	LogoURL *string `json:"logoUrl,omitempty"`
	// Longitude: Longitude of the job location.
	Longitude  *float64 `json:"longitude,omitempty"`
	PostalCode *string  `json:"postalCode,omitempty"`
	// Rating: Employer star rating on Indeed.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of employer reviews on Indeed.
	ReviewCount    *int64  `json:"reviewCount,omitempty"`
	SalaryCurrency *string `json:"salaryCurrency,omitempty"`
	// SalaryMax: Outside the US, salary may be null even when the Indeed listing shows pay.
	SalaryMax *float64 `json:"salaryMax,omitempty"`
	// SalaryMin: Outside the US, salary may be null even when the Indeed listing shows pay.
	SalaryMin *float64 `json:"salaryMin,omitempty"`
	// SalaryUnit: Salary period, e.g. YEAR or HOUR.
	SalaryUnit *string `json:"salaryUnit,omitempty"`
	State      *string `json:"state,omitempty"`
	// StreetAddress: Street address of the job location.
	StreetAddress *string `json:"streetAddress,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Indeed job posting URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// IndeedSalariesInput is the request body for Indeed Salaries (indeed.salaries).
type IndeedSalariesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Indeed company page name or URL (e.g. Starbucks or https://www.indeed.com/cmp/Starbucks). Use the name exactly as it appears in the company's indeed.com/cmp/ address.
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

// IndeedSalariesData is the data payload for Indeed Salaries (indeed.salaries).
type IndeedSalariesData struct {
	// Items: Job titles with pay at the company, in Indeed's order. Populated whenever the provider has data for the entity.
	Items []IndeedSalariesItem `json:"items"`
}

// IndeedSalariesItem is a generated object type.
//
// Indeed's average pay for one job title at the company.
type IndeedSalariesItem struct {
	// AveragePay: Average pay Indeed reports for the title at this company. Populated whenever the provider has data for the entity.
	AveragePay float64 `json:"averagePay"`
	// Currency: ISO 4217 currency code of averagePay. Populated whenever the provider has data for the entity.
	Currency string `json:"currency"`
	// JobTitle: Job title. Populated whenever the provider has data for the entity.
	JobTitle string `json:"jobTitle"`
	// PayPeriod: Pay period of averagePay: YEAR, MONTH, WEEK, DAY or HOUR. Populated whenever the provider has data for the entity.
	PayPeriod string `json:"payPeriod"`
	// ReportCount: Number of salary reports behind the figure, or null when Indeed does not show it.
	ReportCount *int64 `json:"reportCount,omitempty"`
	// URL: Indeed salary page for the title at this company. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// IndeedNamespace exposes typed methods for the indeed platform.
type IndeedNamespace struct {
	client *Client
}

// Company calls Indeed Company (slug "indeed.company").
//
// Fetch an Indeed company page by name or URL: rating and review count, CEO approval, size, revenue band, industry, headquarters, founding year and description.
func (n *IndeedNamespace) Company(ctx context.Context, input IndeedCompanyInput, opts ...RequestOption) (*RunResult[IndeedCompanyData], error) {
	return runTyped[IndeedCompanyData](ctx, n.client, "indeed.company", input, opts...)
}

// CompanyReviews calls Indeed Company Reviews (slug "indeed.company_reviews").
//
// Fetch a page of Indeed employee reviews for a company by name or URL: headline, text, rating, date and the reviewer's role and location, newest first. Page with cursor.
func (n *IndeedNamespace) CompanyReviews(ctx context.Context, input IndeedCompanyReviewsInput, opts ...RequestOption) (*RunResult[IndeedCompanyReviewsData], error) {
	return runTyped[IndeedCompanyReviewsData](ctx, n.client, "indeed.company_reviews", input, opts...)
}

// IterCompanyReviews iterates items across pages for Indeed Company Reviews (slug "indeed.company_reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Fetch a page of Indeed employee reviews for a company by name or URL: headline, text, rating, date and the reviewer's role and location, newest first. Page with cursor.
func (n *IndeedNamespace) IterCompanyReviews(ctx context.Context, input IndeedCompanyReviewsInput, opts ...RequestOption) *Paginator[IndeedCompanyReviewsItem, IndeedCompanyReviewsData] {
	return newPaginator[IndeedCompanyReviewsItem, IndeedCompanyReviewsData](n.client, "indeed.company_reviews", input, "items", "nextCursor", opts...)
}

// Job calls Indeed Job (slug "indeed.job").
//
// Fetch one Indeed job posting by URL or job key: title, employer, location, pay range, job types, benefits, apply link and the full description.
func (n *IndeedNamespace) Job(ctx context.Context, input IndeedJobInput, opts ...RequestOption) (*RunResult[IndeedJobData], error) {
	return runTyped[IndeedJobData](ctx, n.client, "indeed.job", input, opts...)
}

// Jobs calls Indeed Jobs (slug "indeed.jobs").
//
// Search job listings on Indeed by keyword, location, and country: title, company, salary, and description, up to 100 jobs per call.
func (n *IndeedNamespace) Jobs(ctx context.Context, input IndeedJobsInput, opts ...RequestOption) (*RunResult[IndeedJobsData], error) {
	return runTyped[IndeedJobsData](ctx, n.client, "indeed.jobs", input, opts...)
}

// Salaries calls Indeed Salaries (slug "indeed.salaries").
//
// Fetch the salaries Indeed reports at a company, by company name or URL: average pay per job title with its pay period, currency and number of reports.
func (n *IndeedNamespace) Salaries(ctx context.Context, input IndeedSalariesInput, opts ...RequestOption) (*RunResult[IndeedSalariesData], error) {
	return runTyped[IndeedSalariesData](ctx, n.client, "indeed.salaries", input, opts...)
}
