// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// ContactEnrichmentAviatoInput is the request body for Contact Enrichment - Aviato (contact_enrichment.aviato).
type ContactEnrichmentAviatoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn profile URL, e.g. https://www.linkedin.com/in/satyanadella.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PersonID: Aviato person id, as any Aviato SKU's personId output returns it.
	PersonID *string `json:"personId,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ContactEnrichmentAviatoData is the data payload for Contact Enrichment - Aviato (contact_enrichment.aviato).
type ContactEnrichmentAviatoData struct {
	// Emails: Email addresses Aviato holds for the person.
	Emails []ContactEnrichmentAviatoEmail `json:"emails"`
}

// ContactEnrichmentAviatoEmail is a generated object type.
type ContactEnrichmentAviatoEmail struct {
	// Email: Email address.
	Email *string `json:"email"`
	// Type: work or personal.
	Type *string `json:"type,omitempty"`
}

// ContactEnrichmentCrustdataV3Input is the request body for Contact Enrichment - Crustdata v3 (contact_enrichment.crustdata_v3).
type ContactEnrichmentCrustdataV3Input struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: The person's business email address.
	Email *string `json:"email,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn profile URL, e.g. https://www.linkedin.com/in/satyanadella. Send exactly one of linkedinUrl or email.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ContactEnrichmentCrustdataV3Data is the data payload for Contact Enrichment - Crustdata v3 (contact_enrichment.crustdata_v3).
type ContactEnrichmentCrustdataV3Data struct {
	// BusinessEmails: Work email addresses.
	BusinessEmails []ContactEnrichmentCrustdataV3BusinessEmail `json:"businessEmails,omitempty"`
	// MatchConfidence: Confidence from 0 to 1 that the returned person is the one asked for.
	MatchConfidence *float64 `json:"matchConfidence,omitempty"`
	// PersonID: Crustdata person id.
	PersonID *string `json:"personId"`
	// PersonalEmails: Personal email addresses.
	PersonalEmails []ContactEnrichmentCrustdataV3PersonalEmail `json:"personalEmails,omitempty"`
	// PhoneNumbers: Phone numbers, as Crustdata stores them.
	PhoneNumbers []string `json:"phoneNumbers,omitempty"`
}

// ContactEnrichmentCrustdataV3BusinessEmail is a generated object type.
type ContactEnrichmentCrustdataV3BusinessEmail struct {
	// Email: Email address.
	Email *string `json:"email"`
	// Status: Deliverability status, e.g. deliverable or unknown.
	Status *string `json:"status,omitempty"`
}

// ContactEnrichmentCrustdataV3PersonalEmail is a generated object type.
type ContactEnrichmentCrustdataV3PersonalEmail struct {
	// Email: Email address.
	Email *string `json:"email"`
	// Status: Deliverability status, e.g. deliverable or unknown.
	Status *string `json:"status,omitempty"`
}

// ContactEnrichmentNamespace exposes typed methods for the contactEnrichment platform.
type ContactEnrichmentNamespace struct {
	client *Client
}

// Aviato calls Contact Enrichment - Aviato (slug "contact_enrichment.aviato").
//
// Find one person's work and personal email addresses from a LinkedIn profile URL or an Aviato person id. Billed only when an email is found.
func (n *ContactEnrichmentNamespace) Aviato(ctx context.Context, input ContactEnrichmentAviatoInput, opts ...RequestOption) (*RunResult[ContactEnrichmentAviatoData], error) {
	return runTyped[ContactEnrichmentAviatoData](ctx, n.client, "contact_enrichment.aviato", input, opts...)
}

// CrustdataV3 calls Contact Enrichment - Crustdata v3 (slug "contact_enrichment.crustdata_v3").
//
// Find one person's business emails, personal emails, and phone numbers from a LinkedIn profile URL or a business email, with a deliverability status on every email. Billed only when the person is found.
func (n *ContactEnrichmentNamespace) CrustdataV3(ctx context.Context, input ContactEnrichmentCrustdataV3Input, opts ...RequestOption) (*RunResult[ContactEnrichmentCrustdataV3Data], error) {
	return runTyped[ContactEnrichmentCrustdataV3Data](ctx, n.client, "contact_enrichment.crustdata_v3", input, opts...)
}
