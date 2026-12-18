// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// UpworkJobsInput is the request body for Upwork Jobs (upwork.jobs).
type UpworkJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ExperienceLevel: Filter by required experience level.
	ExperienceLevel *string `json:"experienceLevel,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// JobType: Filter by payment type: fixed-price or hourly jobs.
	JobType *string `json:"jobType,omitempty"`
	// Limit: Maximum number of results to return (10-25, default 25).
	Limit *int64 `json:"limit,omitempty"`
	// Location: Filter by client location - a region, subregion, or country (e.g. United States, Europe).
	Location *string `json:"location,omitempty"`
	// PaymentVerified: When true, only return jobs from clients with a verified payment method.
	PaymentVerified *bool `json:"paymentVerified,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keywords to search Upwork jobs for (e.g. react developer).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `premium` or `reposted`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a job that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Sort order for listings: newest or relevance (e.g. newest).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// UpworkJobsData is the data payload for Upwork Jobs (upwork.jobs).
type UpworkJobsData struct {
	// Items: Job records: title, description, budget or hourly rate, required skills, posted date, and client details. Populated whenever the provider has data for the entity.
	Items []UpworkJobsItem `json:"items"`
}

// UpworkJobsItem is a generated object type.
type UpworkJobsItem struct {
	// Budget: Fixed-price budget in USD (e.g. $4000). Absent on hourly jobs, which carry hourlyRateMin and hourlyRateMax.
	Budget *string `json:"budget,omitempty"`
	// ClientLocation: Client country or location.
	ClientLocation *string `json:"clientLocation,omitempty"`
	// ClientRating: Client average rating.
	ClientRating *float64 `json:"clientRating,omitempty"`
	// ClientReviewCount: Number of reviews the client has received from past contracts.
	ClientReviewCount *int64 `json:"clientReviewCount,omitempty"`
	// ClientTotalSpent: Client lifetime spend (USD).
	ClientTotalSpent *float64 `json:"clientTotalSpent,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: ISO currency code the budget is quoted in (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// Description: Full job posting description text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Duration: Expected engagement length as Upwork words it (e.g. "1 to 3 months").
	Duration *string `json:"duration,omitempty"`
	// ExperienceLevel: Required experience level (e.g. Entry, Intermediate, Expert).
	ExperienceLevel *string `json:"experienceLevel,omitempty"`
	// HourlyRateMax: Upper bound of the client's hourly rate range in USD. Absent on fixed-price jobs.
	HourlyRateMax *float64 `json:"hourlyRateMax,omitempty"`
	// HourlyRateMin: Lower bound of the client's hourly rate range in USD. Absent on fixed-price jobs.
	HourlyRateMin *float64 `json:"hourlyRateMin,omitempty"`
	// JobID: Upwork job identifier. Populated whenever the provider has data for the entity.
	JobID string `json:"jobId"`
	// JobType: Fixed or Hourly.
	JobType *string `json:"jobType,omitempty"`
	// PaymentVerified: Whether the client's payment method is verified; null when Upwork reports it as unknown.
	PaymentVerified *bool `json:"paymentVerified,omitempty"`
	// Premium: Whether Upwork flags the posting as premium.
	Premium *bool `json:"premium,omitempty"`
	// Proposals: Number of proposals submitted.
	Proposals *int64 `json:"proposals,omitempty"`
	// Reposted: Whether the posting is a repost of an earlier job.
	Reposted *bool `json:"reposted,omitempty"`
	// Tags: Skill tags.
	Tags []string `json:"tags,omitempty"`
	// Title: Job posting title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Upwork job posting URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// UpworkNamespace exposes typed methods for the upwork platform.
type UpworkNamespace struct {
	client *Client
}

// Jobs calls Upwork Jobs (slug "upwork.jobs").
//
// Search Upwork job postings by keyword, with up to 25 fresh listings per request.
func (n *UpworkNamespace) Jobs(ctx context.Context, input UpworkJobsInput, opts ...RequestOption) (*RunResult[UpworkJobsData], error) {
	return runTyped[UpworkJobsData](ctx, n.client, "upwork.jobs", input, opts...)
}
