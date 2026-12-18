// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// CompanyIdentifyCrustdataV3Input is the request body for Company Identify - Crustdata v3 (company_identify.crustdata_v3).
type CompanyIdentifyCrustdataV3Input struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Company website domain without a scheme or path, e.g. stripe.com. Send exactly one of companyDomain, companyLinkedinUrl, companyId, or companyName.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyID: Crustdata company id, as returned in companyId by this or another Crustdata v3 endpoint.
	CompanyID *int64 `json:"companyId,omitempty"`
	// CompanyLinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/stripe.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Full company name, including any legal suffix. A name match is a best guess; confirm it against the returned domain or LinkedIn page before relying on it.
	CompanyName *string `json:"companyName,omitempty"`
	// ExactMatch: Require an exact match on the identifier instead of letting Crustdata decide. Leave unset for automatic matching.
	ExactMatch *bool `json:"exactMatch,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CompanyIdentifyCrustdataV3Data is the data payload for Company Identify - Crustdata v3 (company_identify.crustdata_v3).
type CompanyIdentifyCrustdataV3Data struct {
	// CompanyID: Crustdata company id. Send it as companyId to identify the same company again.
	CompanyID *string `json:"companyId"`
	// CompanyType: Ownership type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// ConfidenceScore: Match confidence from 0 to 1. Treat a low score on a name match as a guess.
	ConfidenceScore *float64 `json:"confidenceScore,omitempty"`
	// Description: Company description.
	Description *string `json:"description,omitempty"`
	// Domain: Primary website domain, or null when Crustdata holds none for this company.
	Domain *string `json:"domain"`
	// Domains: Every website domain Crustdata links to the company.
	Domains []string `json:"domains,omitempty"`
	// EmployeeRange: Employee count band, e.g. 5001-10000.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// FoundedYear: Year the company was founded.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industries: Industries the company operates in.
	Industries []string `json:"industries,omitempty"`
	// LinkedinCompanyID: LinkedIn numeric company id.
	LinkedinCompanyID *string `json:"linkedinCompanyId,omitempty"`
	// LinkedinProfileName: Company name as shown on its LinkedIn page.
	LinkedinProfileName *string `json:"linkedinProfileName,omitempty"`
	// LinkedinURL: LinkedIn company page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Markets: Markets the company is listed in, e.g. PRIVATE or NASDAQ.
	Markets []string `json:"markets,omitempty"`
	// MatchType: Which kind of identifier produced the match, e.g. domain.
	MatchType *string `json:"matchType,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// CompanyIdentifyNamespace exposes typed methods for the companyIdentify platform.
type CompanyIdentifyNamespace struct {
	client *Client
}

// CrustdataV3 calls Company Identify - Crustdata v3 (slug "company_identify.crustdata_v3").
//
// Resolve one company from its domain, LinkedIn company page, Crustdata company id, or name to its Crustdata id, primary domain, LinkedIn page, and basic profile. Identify a company cheaply before paying to enrich it.
func (n *CompanyIdentifyNamespace) CrustdataV3(ctx context.Context, input CompanyIdentifyCrustdataV3Input, opts ...RequestOption) (*RunResult[CompanyIdentifyCrustdataV3Data], error) {
	return runTyped[CompanyIdentifyCrustdataV3Data](ctx, n.client, "company_identify.crustdata_v3", input, opts...)
}
