// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PersonSkipTraceInput is the request body for Skip Trace (person.skip_trace).
type PersonSkipTraceInput struct {
	// Address: Street address with city/state/zip.
	Address *string `json:"address,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: Email address to reverse-trace (e.g. john.smith@example.com).
	Email *string `json:"email,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Name: Full name of the person to trace. Provide at least one of name, address, phone, or email.
	Name *string `json:"name,omitempty"`
	// Phone: Phone number to reverse-trace (e.g. 415-555-2671).
	Phone *string `json:"phone,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonSkipTraceData is the data payload for Skip Trace (person.skip_trace).
type PersonSkipTraceData struct {
	// Items: Matched person records with identity, address, and contact details. Populated whenever the provider has data for the entity.
	Items []PersonSkipTraceItem `json:"items"`
}

// PersonSkipTraceItem is a generated object type.
//
// A skip-trace match: name, age, current and past addresses, phone numbers, email addresses, relatives, and associates.
type PersonSkipTraceItem struct {
	// AddressLocality: Current city.
	AddressLocality *string `json:"addressLocality,omitempty"`
	// AddressRegion: Current state.
	AddressRegion *string `json:"addressRegion,omitempty"`
	// Age: Reported age.
	Age *string `json:"age,omitempty"`
	// Associates: Reported associates. Each entry is an open object with name and age.
	Associates []map[string]any `json:"associates,omitempty"`
	// Born: Reported birth month and year.
	Born *string `json:"born,omitempty"`
	// County: Current county.
	County *string `json:"county,omitempty"`
	// Emails: Up to five known email addresses, most-recent first. Absent slots are empty strings.
	Emails *PersonSkipTraceItemEmails `json:"emails,omitempty"`
	// FirstName: First name of the matched person.
	FirstName *string `json:"firstName,omitempty"`
	// LastName: Last name of the matched person.
	LastName *string `json:"lastName,omitempty"`
	// Location: Current city and state (e.g. Brook Park, OH).
	Location *string `json:"location,omitempty"`
	// Phones: Up to five known phone numbers with line type, most-recent first. Absent slots are empty strings.
	Phones *PersonSkipTraceItemPhones `json:"phones,omitempty"`
	// PostalCode: Current ZIP code.
	PostalCode *string `json:"postalCode,omitempty"`
	// PreviousAddresses: Prior addresses. Each entry is an open object with street, locality, region, postal code, county, and timespan.
	PreviousAddresses []map[string]any `json:"previousAddresses,omitempty"`
	// Relatives: Reported relatives. Each entry is an open object with name and age.
	Relatives []map[string]any `json:"relatives,omitempty"`
	// StreetAddress: Current street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
	// URL: Source record URL for the matched person. Populated whenever the provider has data for the entity.
	URL *string `json:"url"`
}

// PersonSkipTraceItemEmails is a generated object type.
//
// Up to five known email addresses, most-recent first. Absent slots are empty strings.
type PersonSkipTraceItemEmails struct {
	Email1 *string `json:"email1,omitempty"`
	Email2 *string `json:"email2,omitempty"`
	Email3 *string `json:"email3,omitempty"`
	Email4 *string `json:"email4,omitempty"`
	Email5 *string `json:"email5,omitempty"`
}

// PersonSkipTraceItemPhones is a generated object type.
//
// Up to five known phone numbers with line type, most-recent first. Absent slots are empty strings.
type PersonSkipTraceItemPhones struct {
	Phone1     *string `json:"phone1,omitempty"`
	Phone1Type *string `json:"phone1Type,omitempty"`
	Phone2     *string `json:"phone2,omitempty"`
	Phone2Type *string `json:"phone2Type,omitempty"`
	Phone3     *string `json:"phone3,omitempty"`
	Phone3Type *string `json:"phone3Type,omitempty"`
	Phone4     *string `json:"phone4,omitempty"`
	Phone4Type *string `json:"phone4Type,omitempty"`
	Phone5     *string `json:"phone5,omitempty"`
	Phone5Type *string `json:"phone5Type,omitempty"`
}

// PersonNamespace exposes typed methods for the person platform.
type PersonNamespace struct {
	client *Client
}

// SkipTrace calls Skip Trace (slug "person.skip_trace").
//
// Skip-trace a person in the US by name, address, phone, or email and get back identity, address, and contact records in normalized JSON.
func (n *PersonNamespace) SkipTrace(ctx context.Context, input PersonSkipTraceInput, opts ...RequestOption) (*RunResult[PersonSkipTraceData], error) {
	return runTyped[PersonSkipTraceData](ctx, n.client, "person.skip_trace", input, opts...)
}
