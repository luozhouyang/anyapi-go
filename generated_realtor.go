// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// RealtorSearchInput is the request body for Realtor.com Search (realtor.search).
type RealtorSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BathsMin: Minimum number of bathrooms (e.g. 2).
	BathsMin *int64 `json:"bathsMin,omitempty"`
	// BedsMin: Minimum number of bedrooms (e.g. 3).
	BedsMin *int64 `json:"bedsMin,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Free-text keyword that must appear in the listing description (e.g. 'pool').
	Keyword *string `json:"keyword,omitempty"`
	// Limit: Maximum number of results to return (1-25, default 25). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: City, ZIP code, neighborhood or state to search (e.g. Las Vegas, NV).
	Location string `json:"location"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PriceMax: Maximum listing price in USD (e.g. 750000).
	PriceMax *int64 `json:"priceMax,omitempty"`
	// PriceMin: Minimum listing price in USD (e.g. 250000).
	PriceMin *int64 `json:"priceMin,omitempty"`
	// PropertyTypes: Filter by one or more property types; omit for all types (e.g. ["single_family", "townhomes"]).
	PropertyTypes []string `json:"propertyTypes,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `taxAssessedValue`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SearchMode: Listing type to search: for_sale or sold (e.g. for_sale).
	SearchMode *string `json:"searchMode,omitempty"`
	// SearchStatuses: Listing statuses to include in for_sale mode; omit for active For Sale + Ready to Build. Ignored in sold mode (e.g. ["for_sale", "pending"]).
	SearchStatuses []string `json:"searchStatuses,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RealtorSearchData is the data payload for Realtor.com Search (realtor.search).
type RealtorSearchData struct {
	// Items: Matching Realtor.com property listing records. Populated whenever the provider has data for the entity.
	Items []RealtorSearchItem `json:"items"`
}

// RealtorSearchItem is a generated object type.
type RealtorSearchItem struct {
	// AddressLine: Street address line of the property.
	AddressLine *string `json:"addressLine,omitempty"`
	// AgentEmail: Contact email for the listing agent.
	AgentEmail *string `json:"agentEmail,omitempty"`
	// AgentName: Name of the listing agent.
	AgentName *string `json:"agentName,omitempty"`
	// AgentPhone: Contact phone number for the listing agent.
	AgentPhone *string `json:"agentPhone,omitempty"`
	// AgentURL: Realtor.com profile URL of the listing agent.
	AgentURL *string `json:"agentUrl,omitempty"`
	// Baths: Consolidated bathroom count (e.g. "3.5" for three full and one half bath).
	Baths *string `json:"baths,omitempty"`
	// Beds: Number of bedrooms.
	Beds *float64 `json:"beds,omitempty"`
	// BrokerName: Listing brokerage or office name.
	BrokerName *string `json:"brokerName,omitempty"`
	// City: City the property is in.
	City *string `json:"city,omitempty"`
	// Country: Country the property is in.
	Country *string `json:"country,omitempty"`
	// County: County the property is in.
	County *string `json:"county,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DaysOnMarket: Number of days the listing has been on the market.
	DaysOnMarket *float64 `json:"daysOnMarket,omitempty"`
	// Description: Listing description written by the agent.
	Description *string `json:"description,omitempty"`
	// GarageSpaces: Number of garage spaces.
	GarageSpaces *float64 `json:"garageSpaces,omitempty"`
	// HoaFee: Homeowners association fee, in US dollars, at the frequency Realtor.com reports.
	HoaFee *float64 `json:"hoaFee,omitempty"`
	// Image: Primary listing photo URL.
	Image *string `json:"image,omitempty"`
	// Images: Listing photo URLs.
	Images []string `json:"images,omitempty"`
	// IsNewConstruction: True when the listing is new construction.
	IsNewConstruction *bool `json:"isNewConstruction,omitempty"`
	// Latitude: Latitude of the property in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// ListingID: Realtor.com listing id for this specific listing of the property.
	ListingID *string `json:"listingId,omitempty"`
	// Longitude: Longitude of the property in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// LotSqft: Lot size in square feet.
	LotSqft *float64 `json:"lotSqft,omitempty"`
	// MlsID: MLS number for the listing.
	MlsID *string `json:"mlsId,omitempty"`
	// MlsName: Name of the multiple listing service the listing came from.
	MlsName *string `json:"mlsName,omitempty"`
	// PostalCode: Postal (ZIP) code of the property.
	PostalCode *string `json:"postalCode,omitempty"`
	// Price: Current list price in US dollars.
	Price *float64 `json:"price,omitempty"`
	// PricePerSqft: List price per square foot in US dollars.
	PricePerSqft *float64 `json:"pricePerSqft,omitempty"`
	// PropertyID: Realtor.com property id (stable identifier for the listing). Populated whenever the provider has data for the entity.
	PropertyID string `json:"propertyId"`
	// PropertyType: Property type (e.g. single_family, condos, townhomes).
	PropertyType *string `json:"propertyType,omitempty"`
	// Sqft: Interior living area in square feet.
	Sqft *float64 `json:"sqft,omitempty"`
	// State: Two-letter state code the property is in.
	State *string `json:"state,omitempty"`
	// Status: Display listing status, including ready-to-build, pending, contingent, and coming-soon sub-statuses when present.
	Status *string `json:"status,omitempty"`
	// Stories: Number of storeys in the home.
	Stories *float64 `json:"stories,omitempty"`
	// Tags: Realtor.com feature tags for the property (e.g. central_air, garage_1_or_more).
	Tags []string `json:"tags,omitempty"`
	// TaxAmount: Most recent annual property tax paid, in US dollars.
	TaxAmount *float64 `json:"taxAmount,omitempty"`
	// TaxAssessedValue: Most recent assessed value from the county tax authority, in US dollars, or null when none is published (common on new construction).
	TaxAssessedValue *float64 `json:"taxAssessedValue,omitempty"`
	// Title: Human-readable street address line used as the listing title.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the listing was last updated.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical Realtor.com listing detail page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// YearBuilt: Year the property was built.
	YearBuilt *float64 `json:"yearBuilt,omitempty"`
}

// RealtorNamespace exposes typed methods for the realtor platform.
type RealtorNamespace struct {
	client *Client
}

// Search calls Realtor.com Search (slug "realtor.search").
//
// Search Realtor.com listings by location with optional price, property-type, beds/baths, listing-status, and keyword filters and get property records (price, address, beds, baths) as normalized JSON.
func (n *RealtorNamespace) Search(ctx context.Context, input RealtorSearchInput, opts ...RequestOption) (*RunResult[RealtorSearchData], error) {
	return runTyped[RealtorSearchData](ctx, n.client, "realtor.search", input, opts...)
}
