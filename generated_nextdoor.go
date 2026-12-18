// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// NextdoorBusinessInput is the request body for Nextdoor Business (nextdoor.business).
type NextdoorBusinessInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of records to return. A business page resolves to one record, so this is always 1.
	Limit *int64 `json:"limit,omitempty"`
	// Market: Nextdoor market the page belongs to: "us" (nextdoor.com), "gb" (nextdoor.co.uk), or "ca" (ca.nextdoor.com). Defaults to "us".
	Market *string `json:"market,omitempty"`
	// PageSlug: Slug of the Nextdoor business page, the last path segment of its /pages/ URL, e.g. "radiant-plumbing-air-conditioning-austin-tx".
	PageSlug string `json:"pageSlug"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// NextdoorBusinessData is the data payload for Nextdoor Business (nextdoor.business).
type NextdoorBusinessData struct {
	// Items: The Nextdoor business record for the requested page slug. Populated whenever the provider has data for the entity.
	Items []NextdoorBusinessItem `json:"items"`
}

// NextdoorBusinessItem is a generated object type.
type NextdoorBusinessItem struct {
	// Address: Full street address on one line; absent when the business hides or omits it.
	Address *string `json:"address,omitempty"`
	// AddressLine: Street line of the address; absent when the business hides or omits it.
	AddressLine *string `json:"addressLine,omitempty"`
	// AddressUnit: Unit, suite, or floor; absent when the address has none.
	AddressUnit *string `json:"addressUnit,omitempty"`
	// Categories: Nextdoor trade categories the business is listed under, e.g. ["Plumber", "Air conditioning service"].
	Categories []string `json:"categories,omitempty"`
	// City: City or locality; absent when the business hides or omits its address.
	City *string `json:"city,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code, e.g. "US".
	Country *string `json:"country,omitempty"`
	// Description: Business description written by the owner; absent when the page has none.
	Description *string `json:"description,omitempty"`
	// Email: Primary contact email; absent when the page lists none. Populated whenever the provider has data for the entity.
	Email *string `json:"email,omitempty"`
	// FaveCount: Number of neighbours who have faved (recommended) the business; 0 when none have.
	FaveCount *int64 `json:"faveCount,omitempty"`
	// HideAddress: True when the business chose to hide its street address, which is why the address fields can be absent.
	HideAddress *bool `json:"hideAddress,omitempty"`
	// ID: Stable Nextdoor business id, e.g. "business_2345302". Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Latitude: Latitude of the business address; absent when Nextdoor publishes no coordinates.
	Latitude *float64 `json:"latitude,omitempty"`
	// LicenseID: Trade or contractor licence number the business published; absent when it published none.
	LicenseID *string `json:"licenseId,omitempty"`
	// LocationStatus: Operating status Nextdoor reports, e.g. "OPEN" or "PERMANENTLY_CLOSED"; empty when unreported.
	LocationStatus *string `json:"locationStatus,omitempty"`
	// Longitude: Longitude of the business address; absent when Nextdoor publishes no coordinates.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Business name as listed on Nextdoor. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Primary phone number in E.164 form, e.g. "+15122639988"; absent when the page lists none. Populated whenever the provider has data for the entity.
	Phone *string `json:"phone,omitempty"`
	// PhoneType: Line type of the primary phone, e.g. "landline" or "mobile"; absent when Nextdoor does not report it.
	PhoneType *string `json:"phoneType,omitempty"`
	// PostalCode: Postal or ZIP code; absent when the business hides or omits its address.
	PostalCode *string `json:"postalCode,omitempty"`
	// Slug: Page slug for this business. Pass it to nextdoor.business to refetch this record on its own. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// State: State, province, or region code, e.g. "TX"; absent when the business hides or omits its address.
	State *string `json:"state,omitempty"`
	// URL: Canonical Nextdoor business page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Business website URL; absent when the page lists none.
	Website *string `json:"website,omitempty"`
}

// NextdoorSearchInput is the request body for Nextdoor Business Search (nextdoor.search).
type NextdoorSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// City: Nextdoor city slug, lowercase, with the city and its state or region joined by two hyphens, e.g. "austin--tx" or "york--england".
	City string `json:"city"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of businesses to return (1-20, default 20). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Market: Nextdoor market the city belongs to: "us" (nextdoor.com), "gb" (nextdoor.co.uk), or "ca" (ca.nextdoor.com). Defaults to "us".
	Market *string `json:"market,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Business category to look for in that city, e.g. "plumber", "bakery", "electrician".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// NextdoorSearchData is the data payload for Nextdoor Business Search (nextdoor.search).
type NextdoorSearchData struct {
	// Items: Nextdoor business records matching the city and category, one per business. Populated whenever the provider has data for the entity.
	Items []NextdoorSearchItem `json:"items"`
}

// NextdoorSearchItem is a generated object type.
type NextdoorSearchItem struct {
	// Address: Full street address on one line; absent when the business hides or omits it.
	Address *string `json:"address,omitempty"`
	// AddressLine: Street line of the address; absent when the business hides or omits it.
	AddressLine *string `json:"addressLine,omitempty"`
	// AddressUnit: Unit, suite, or floor; absent when the address has none.
	AddressUnit *string `json:"addressUnit,omitempty"`
	// Categories: Nextdoor trade categories the business is listed under, e.g. ["Plumber", "Air conditioning service"].
	Categories []string `json:"categories,omitempty"`
	// City: City or locality; absent when the business hides or omits its address.
	City *string `json:"city,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code, e.g. "US".
	Country *string `json:"country,omitempty"`
	// Description: Business description written by the owner; absent when the page has none.
	Description *string `json:"description,omitempty"`
	// Email: Primary contact email; absent when the page lists none. Populated whenever the provider has data for the entity.
	Email *string `json:"email,omitempty"`
	// FaveCount: Number of neighbours who have faved (recommended) the business; 0 when none have.
	FaveCount *int64 `json:"faveCount,omitempty"`
	// HideAddress: True when the business chose to hide its street address, which is why the address fields can be absent.
	HideAddress *bool `json:"hideAddress,omitempty"`
	// ID: Stable Nextdoor business id, e.g. "business_2345302". Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Latitude: Latitude of the business address; absent when Nextdoor publishes no coordinates.
	Latitude *float64 `json:"latitude,omitempty"`
	// LicenseID: Trade or contractor licence number the business published; absent when it published none.
	LicenseID *string `json:"licenseId,omitempty"`
	// LocationStatus: Operating status Nextdoor reports, e.g. "OPEN" or "PERMANENTLY_CLOSED"; empty when unreported.
	LocationStatus *string `json:"locationStatus,omitempty"`
	// Longitude: Longitude of the business address; absent when Nextdoor publishes no coordinates.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Business name as listed on Nextdoor. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Primary phone number in E.164 form, e.g. "+15122639988"; absent when the page lists none. Populated whenever the provider has data for the entity.
	Phone *string `json:"phone,omitempty"`
	// PhoneType: Line type of the primary phone, e.g. "landline" or "mobile"; absent when Nextdoor does not report it.
	PhoneType *string `json:"phoneType,omitempty"`
	// PostalCode: Postal or ZIP code; absent when the business hides or omits its address.
	PostalCode *string `json:"postalCode,omitempty"`
	// Slug: Page slug for this business. Pass it to nextdoor.business to refetch this record on its own. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// State: State, province, or region code, e.g. "TX"; absent when the business hides or omits its address.
	State *string `json:"state,omitempty"`
	// URL: Canonical Nextdoor business page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Business website URL; absent when the page lists none.
	Website *string `json:"website,omitempty"`
}

// NextdoorNamespace exposes typed methods for the nextdoor platform.
type NextdoorNamespace struct {
	client *Client
}

// Business calls Nextdoor Business (slug "nextdoor.business").
//
// Fetch one Nextdoor business page by its slug, with phone, email, website, and street address.
func (n *NextdoorNamespace) Business(ctx context.Context, input NextdoorBusinessInput, opts ...RequestOption) (*RunResult[NextdoorBusinessData], error) {
	return runTyped[NextdoorBusinessData](ctx, n.client, "nextdoor.business", input, opts...)
}

// Search calls Nextdoor Business Search (slug "nextdoor.search").
//
// Find local businesses listed on Nextdoor by city and trade category, with phone, email, website, and street address.
func (n *NextdoorNamespace) Search(ctx context.Context, input NextdoorSearchInput, opts ...RequestOption) (*RunResult[NextdoorSearchData], error) {
	return runTyped[NextdoorSearchData](ctx, n.client, "nextdoor.search", input, opts...)
}
