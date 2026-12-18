// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// WorkdayJobInput is the request body for Workday Job (workday.job).
type WorkdayJobInput struct {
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
	// URL: The job posting's link on a Workday careers site, as Workday Jobs returns it in url, for example https://nvidia.wd5.myworkdayjobs.com/NVIDIAExternalCareerSite/job/US-MD-Remote/Senior-Account-Manager-Fed-Health_JR2031265. Links with a language segment such as /en-US/ also work; links on myworkdaysite.com are not supported.
	URL string `json:"url"`
}

// WorkdayJobData is the data payload for Workday Job (workday.job).
//
// One Workday job posting: title, company, locations, employment type, posting date and the full description.
type WorkdayJobData struct {
	// Company: Hiring company or legal entity as the careers site names it, for example "Workday, Inc.", or null when not given.
	Company *string `json:"company,omitempty"`
	// Country: Country of the primary location, for example "United States of America", or null when not given.
	Country *string `json:"country,omitempty"`
	// Description: The full job description as plain text, or null when not given.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, for example full_time, or null when not given.
	EmploymentType *string `json:"employmentType,omitempty"`
	// ID: The job's requisition id on the careers site, for example JR2031265, the same id Workday Jobs returns. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: Primary location as the careers site lists it, for example "US, CA, Santa Clara", or null when not given.
	Location *string `json:"location,omitempty"`
	// Locations: Every location the job is open in, primary first, or null when not given.
	Locations []string `json:"locations,omitempty"`
	// PostedText: How long ago the job was posted, as the careers site words it, for example "Posted Today", or null when not given.
	PostedText *string `json:"postedText,omitempty"`
	// PostedUtc: UTC epoch timestamp in seconds (Unix time) of the day the job was posted (midnight UTC; the careers site gives only the date), or null when not given. Multiply by 1000 for a JS Date in milliseconds.
	PostedUtc *float64 `json:"postedUtc,omitempty"`
	// Remote: Whether the job is remote, or null when the careers site does not say.
	Remote *bool `json:"remote,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Link to the job posting, where candidates apply. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// WorkplaceType: Workplace arrangement as the careers site words it, for example "Flex", or null when not given.
	WorkplaceType *string `json:"workplaceType,omitempty"`
}

// WorkdayJobsInput is the request body for Workday Jobs (workday.jobs).
type WorkdayJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it to fetch the next page of jobs.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Jobs per page (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keep only jobs matching these keywords, for example software. Omit for every open job.
	Query *string `json:"query,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The company's Workday careers site link, for example https://nvidia.wd5.myworkdayjobs.com/NVIDIAExternalCareerSite or https://intel.wd1.myworkdayjobs.com/en-US/External. Links on myworkdaysite.com are not supported.
	URL string `json:"url"`
}

// WorkdayJobsData is the data payload for Workday Jobs (workday.jobs).
type WorkdayJobsData struct {
	// Items: Open job postings on the careers site. Populated whenever the provider has data for the entity.
	Items []WorkdayJobsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of jobs, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// WorkdayJobsItem is a generated object type.
type WorkdayJobsItem struct {
	// ID: The job's requisition id on the careers site, for example JR2031265. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Location: Location as the careers site lists it, for example "US, CA, Santa Clara", or a count such as "3 Locations" when the job has several.
	Location *string `json:"location,omitempty"`
	// PostedText: How long ago the job was posted, as the careers site words it, for example "Posted Today" or "Posted Yesterday".
	PostedText *string `json:"postedText,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Link to the job posting, where candidates apply. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WorkdayNamespace exposes typed methods for the workday platform.
type WorkdayNamespace struct {
	client *Client
}

// Job calls Workday Job (slug "workday.job").
//
// Fetch one job posting from a company's Workday careers site by its link: title, company, every location, employment type, posting date and the full description.
func (n *WorkdayNamespace) Job(ctx context.Context, input WorkdayJobInput, opts ...RequestOption) (*RunResult[WorkdayJobData], error) {
	return runTyped[WorkdayJobData](ctx, n.client, "workday.job", input, opts...)
}

// Jobs calls Workday Jobs (slug "workday.jobs").
//
// List the open job postings on one company's Workday careers site, with title, location, link and how long ago each was posted, up to 20 per page.
func (n *WorkdayNamespace) Jobs(ctx context.Context, input WorkdayJobsInput, opts ...RequestOption) (*RunResult[WorkdayJobsData], error) {
	return runTyped[WorkdayJobsData](ctx, n.client, "workday.jobs", input, opts...)
}

// IterJobs iterates items across pages for Workday Jobs (slug "workday.jobs").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the open job postings on one company's Workday careers site, with title, location, link and how long ago each was posted, up to 20 per page.
func (n *WorkdayNamespace) IterJobs(ctx context.Context, input WorkdayJobsInput, opts ...RequestOption) *Paginator[WorkdayJobsItem, WorkdayJobsData] {
	return newPaginator[WorkdayJobsItem, WorkdayJobsData](n.client, "workday.jobs", input, "items", "nextCursor", opts...)
}
