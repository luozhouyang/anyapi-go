// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// LevelsJobsInput is the request body for Levels.fyi Jobs (levels.jobs).
type LevelsJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of jobs to return (1-20, default 20). Levels.fyi groups jobs by company, up to 3 per company, so several results can come from one employer.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Levels.fyi location slug as it appears in Levels.fyi URLs, e.g. united-states. Not a free-text city name; omit it to search everywhere.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Job title, keywords or company name to search, e.g. software engineer or google.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `salarySource` or `totalCompensationSource`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a job that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order: best match (relevance), most recently posted (date), or highest total compensation (compensation).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// LevelsJobsData is the data payload for Levels.fyi Jobs (levels.jobs).
type LevelsJobsData struct {
	// Items: Jobs in Levels.fyi's order, grouped by company. Populated whenever the provider has data for the entity.
	Items []LevelsJobsItem `json:"items"`
	// Total: Total number of jobs Levels.fyi matches for the search, beyond the ones returned.
	Total *int64 `json:"total,omitempty"`
}

// LevelsJobsItem is a generated object type.
type LevelsJobsItem struct {
	// ApplyURL: URL that starts the application, usually the employer's own careers page or a job board.
	ApplyURL *string `json:"applyUrl,omitempty"`
	// Company: Hiring company name. Populated whenever the provider has data for the entity.
	Company *string `json:"company,omitempty"`
	// CompanySlug: Levels.fyi company slug, e.g. google; null when the source did not send one.
	CompanySlug *string `json:"companySlug,omitempty"`
	// CreatedUtc: When the job was posted. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// IsSponsored: Whether the listing is a paid placement on Levels.fyi.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// JobID: Levels.fyi job id. Populated whenever the provider has data for the entity.
	JobID string `json:"jobId"`
	// Location: Job location as Levels.fyi shows it, e.g. San Jose, CA. Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// LogoURL: Company logo image URL.
	LogoURL *string `json:"logoUrl,omitempty"`
	// Remote: Whether Levels.fyi marks the job as remote; null when it does not say.
	Remote *bool `json:"remote,omitempty"`
	// SalaryCurrency: ISO 4217 currency of the salary and compensation figures, e.g. USD.
	SalaryCurrency *string `json:"salaryCurrency,omitempty"`
	// SalaryMax: High end of the base salary range in salaryCurrency per salaryUnit. null when Levels.fyi shows no salary for the job. Populated whenever the provider has data for the entity.
	SalaryMax *float64 `json:"salaryMax,omitempty"`
	// SalaryMin: Low end of the base salary range in salaryCurrency per salaryUnit. null when Levels.fyi shows no salary for the job. Populated whenever the provider has data for the entity.
	SalaryMin *float64 `json:"salaryMin,omitempty"`
	// SalarySource: Where the base salary range comes from, as Levels.fyi labels it, e.g. Levels.fyi base salary. null when the job has no salary range.
	SalarySource *string `json:"salarySource,omitempty"`
	// SalaryUnit: Pay period of the salary and compensation figures, e.g. YEAR.
	SalaryUnit *string `json:"salaryUnit,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// TotalCompensationMax: High end of the total compensation range (base, stock and bonus). Some ranges are Levels.fyi estimates. null when Levels.fyi shows none.
	TotalCompensationMax *float64 `json:"totalCompensationMax,omitempty"`
	// TotalCompensationMin: Low end of the total compensation range (base, stock and bonus). Some ranges are Levels.fyi estimates. null when Levels.fyi shows none.
	TotalCompensationMin *float64 `json:"totalCompensationMin,omitempty"`
	// TotalCompensationSource: Where the total compensation range comes from, as Levels.fyi labels it, e.g. Levels.fyi total compensation. Some ranges are Levels.fyi estimates rather than figures the employer posted. null when the job has no total compensation range.
	TotalCompensationSource *string `json:"totalCompensationSource,omitempty"`
	// URL: Levels.fyi job listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// WorkplaceTypes: Where the job is worked as Levels.fyi lists it, e.g. office or remote. null when Levels.fyi does not say.
	WorkplaceTypes []string `json:"workplaceTypes,omitempty"`
}

// LevelsNamespace exposes typed methods for the levels platform.
type LevelsNamespace struct {
	client *Client
}

// Jobs calls Levels.fyi Jobs (slug "levels.jobs").
//
// Search Levels.fyi job listings by title or keyword and get each job with its salary range and estimated total compensation where Levels.fyi has them, plus company, location, posting date and apply link. Returns up to 20 jobs per call, grouped by company; filter by location and sort by relevance, date or pay.
func (n *LevelsNamespace) Jobs(ctx context.Context, input LevelsJobsInput, opts ...RequestOption) (*RunResult[LevelsJobsData], error) {
	return runTyped[LevelsJobsData](ctx, n.client, "levels.jobs", input, opts...)
}
