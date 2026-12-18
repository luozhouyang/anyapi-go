// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SecFilingsInput is the request body for SEC EDGAR Filings (sec.filings).
type SecFilingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyName: Company name to search for (partial match supported, e.g. 'Tesla' or 'Berkshire'). Use this when you do not have the ticker symbol. If both ticker and companyName are given, ticker takes precedence.
	CompanyName *string `json:"companyName,omitempty"`
	// DateFrom: Only return filings filed on or after this date, in YYYY-MM-DD format (e.g. 2025-01-01).
	DateFrom *string `json:"dateFrom,omitempty"`
	// DateTo: Only return filings filed on or before this date, in YYYY-MM-DD format (e.g. 2026-06-01).
	DateTo *string `json:"dateTo,omitempty"`
	// Form: Filter filings by SEC form type (e.g. 10-K, 10-Q, 8-K, 4, DEF 14A, S-1, 13F-HR); omit for all forms.
	Form *string `json:"form,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of filings to return (1-25, default 25). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Ticker: Company stock ticker symbol, e.g. AAPL, MSFT, or TSLA. Provide either ticker or companyName; ticker is the more precise lookup.
	Ticker *string `json:"ticker,omitempty"`
}

// SecFilingsData is the data payload for SEC EDGAR Filings (sec.filings).
type SecFilingsData struct {
	// Items: Filing records: company and CIK, form type, filing date, accession number, and document links. Populated whenever the provider has data for the entity.
	Items []SecFilingsItem `json:"items"`
}

// SecFilingsItem is a generated object type.
type SecFilingsItem struct {
	// AccessionNumber: SEC accession number uniquely identifying the filing. Populated whenever the provider has data for the entity.
	AccessionNumber string `json:"accessionNumber"`
	// Cik: SEC Central Index Key for the filer. Populated whenever the provider has data for the entity.
	Cik *string `json:"cik,omitempty"`
	// CompanyName: Filer company name. Populated whenever the provider has data for the entity.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Primary document description, e.g. the form label.
	Description *string `json:"description,omitempty"`
	// FiledUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Date the filing was filed. Populated whenever the provider has data for the entity.
	FiledUtc *float64 `json:"filedUtc,omitempty"`
	// FilingURL: Link to the filing index/folder on sec.gov.
	FilingURL *string `json:"filingUrl,omitempty"`
	// FiscalYearEnd: Fiscal year end as MMDD, e.g. 0926.
	FiscalYearEnd *string `json:"fiscalYearEnd,omitempty"`
	// Form: SEC form type, e.g. 10-K, 10-Q, 8-K. Populated whenever the provider has data for the entity.
	Form *string `json:"form,omitempty"`
	// ReportedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Period-of-report date for the filing.
	ReportedUtc *float64 `json:"reportedUtc,omitempty"`
	// Sic: SIC industry code SEC files the company under.
	Sic *string `json:"sic,omitempty"`
	// Ticker: Stock ticker symbol of the filer, when known.
	Ticker *string `json:"ticker,omitempty"`
	// URL: Direct link to the primary filing document on sec.gov. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// SecNamespace exposes typed methods for the sec platform.
type SecNamespace struct {
	client *Client
}

// Filings calls SEC EDGAR Filings (slug "sec.filings").
//
// List a public company's SEC EDGAR filings - form type, filing date, accession number, and document links - by ticker, company name, or CIK, with optional form-type and date filters.
func (n *SecNamespace) Filings(ctx context.Context, input SecFilingsInput, opts ...RequestOption) (*RunResult[SecFilingsData], error) {
	return runTyped[SecFilingsData](ctx, n.client, "sec.filings", input, opts...)
}
