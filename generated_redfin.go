// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// RedfinPropertyInput is the request body for Redfin Property (redfin.property).
type RedfinPropertyInput struct {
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
	// URL: Redfin home details URL (e.g. https://www.redfin.com/TX/Austin/1819-Village-Oak-Ct-78704/home/30981993).
	URL string `json:"url"`
}

// RedfinPropertyData is the data payload for Redfin Property (redfin.property).
type RedfinPropertyData struct {
	// Items: The matched home record (single element for a property lookup). Populated whenever the provider has data for the entity.
	Items []RedfinPropertyItem `json:"items"`
}

// RedfinPropertyItem is a generated object type.
type RedfinPropertyItem struct {
	// AddressLine: Street address line of the home.
	AddressLine *string `json:"addressLine,omitempty"`
	// AgentName: Name of the listing agent.
	AgentName *string `json:"agentName,omitempty"`
	// Baths: Number of bathrooms (fractional for half baths).
	Baths *float64 `json:"baths,omitempty"`
	// Beds: Number of bedrooms.
	Beds *float64 `json:"beds,omitempty"`
	// City: City the home is in.
	City *string `json:"city,omitempty"`
	// Country: ISO country code the home is in.
	Country *string `json:"country,omitempty"`
	// County: County the home is in.
	County *string `json:"county,omitempty"`
	// Description: Listing remarks written by the agent.
	Description *string `json:"description,omitempty"`
	// HomeType: Redfin property type label (e.g. Single Family Residential, Condo/Co-op, Townhouse).
	HomeType *string `json:"homeType,omitempty"`
	// Image: Primary listing photo URL.
	Image *string `json:"image,omitempty"`
	// Images: Listing photos.
	Images []RedfinPropertyItemImage `json:"images,omitempty"`
	// Latitude: Latitude of the home in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// ListingID: Redfin listing id of the home's current or most recent listing.
	ListingID *string `json:"listingId,omitempty"`
	// Longitude: Longitude of the home in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// LotSize: Lot size in square feet.
	LotSize *float64 `json:"lotSize,omitempty"`
	// MlsID: MLS number of the listing.
	MlsID *string `json:"mlsId,omitempty"`
	// PostalCode: Postal (ZIP) code of the home.
	PostalCode *string `json:"postalCode,omitempty"`
	// Price: List price, or the last sale price for a sold home, in US dollars.
	Price *float64 `json:"price,omitempty"`
	// PricePerSqft: Price per square foot in US dollars.
	PricePerSqft *float64 `json:"pricePerSqft,omitempty"`
	// PropertyID: Redfin property id, the stable identifier for the home. Populated whenever the provider has data for the entity.
	PropertyID string `json:"propertyId"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Sqft: Interior living area in square feet.
	Sqft *float64 `json:"sqft,omitempty"`
	// State: Two-letter state code the home is in.
	State *string `json:"state,omitempty"`
	// Stories: Number of storeys in the home.
	Stories *float64 `json:"stories,omitempty"`
	// Title: Street address line used as the home's title.
	Title *string `json:"title,omitempty"`
	// URL: Canonical Redfin home details page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// YearBuilt: Year the home was built.
	YearBuilt *float64 `json:"yearBuilt,omitempty"`
}

// RedfinPropertyItemImage is a generated object type.
type RedfinPropertyItemImage struct {
	// URL: Photo URL.
	URL *string `json:"url,omitempty"`
}

// RedfinSearchInput is the request body for Redfin Search (redfin.search).
type RedfinSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-25, default 25).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `description`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Redfin search results URL for a city, ZIP or map area (e.g. https://www.redfin.com/city/30772/CA/San-Francisco).
	URL string `json:"url"`
}

// RedfinSearchData is the data payload for Redfin Search (redfin.search).
type RedfinSearchData struct {
	// Items: Matching Redfin home listing records. Populated whenever the provider has data for the entity.
	Items []RedfinSearchItem `json:"items"`
}

// RedfinSearchItem is a generated object type.
type RedfinSearchItem struct {
	// AddressLine: Street address line of the home.
	AddressLine *string `json:"addressLine,omitempty"`
	// AgentName: Name of the listing agent.
	AgentName *string `json:"agentName,omitempty"`
	// Baths: Number of bathrooms (fractional for half baths).
	Baths *float64 `json:"baths,omitempty"`
	// Beds: Number of bedrooms.
	Beds *float64 `json:"beds,omitempty"`
	// City: City the home is in.
	City *string `json:"city,omitempty"`
	// CountryCode: ISO country code the home is in.
	CountryCode *string `json:"countryCode,omitempty"`
	// DaysOnMarket: Days the listing has been on the market.
	DaysOnMarket *float64 `json:"daysOnMarket,omitempty"`
	// Description: Listing remarks written by the agent.
	Description *string `json:"description,omitempty"`
	// GarageSpaces: Number of garage spaces.
	GarageSpaces *float64 `json:"garageSpaces,omitempty"`
	// HoaFee: Homeowners association fee, in US dollars, at the frequency Redfin reports.
	HoaFee *float64 `json:"hoaFee,omitempty"`
	// Latitude: Latitude of the home in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// ListingID: Redfin listing id for this specific listing.
	ListingID *string `json:"listingId,omitempty"`
	// Longitude: Longitude of the home in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// LotSize: Lot size in square feet, or null when the listing has no lot size (common on condos).
	LotSize *float64 `json:"lotSize,omitempty"`
	// MlsID: MLS number for the listing.
	MlsID *string `json:"mlsId,omitempty"`
	// ParkingSpaces: Number of parking spaces.
	ParkingSpaces *float64 `json:"parkingSpaces,omitempty"`
	// PostalCode: Postal (ZIP) code of the home.
	PostalCode *string `json:"postalCode,omitempty"`
	// Price: List (or last sale) price in US dollars.
	Price *float64 `json:"price,omitempty"`
	// PricePerSqft: Price per square foot in US dollars.
	PricePerSqft *float64 `json:"pricePerSqft,omitempty"`
	// PropertyID: Redfin property id (stable identifier for the home). Populated whenever the provider has data for the entity.
	PropertyID string `json:"propertyId"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Sqft: Interior living area in square feet.
	Sqft *float64 `json:"sqft,omitempty"`
	// State: Two-letter state code the home is in.
	State *string `json:"state,omitempty"`
	// Status: MLS listing status (e.g. Active, Coming Soon, Sold).
	Status *string `json:"status,omitempty"`
	// Stories: Number of storeys in the home.
	Stories *float64 `json:"stories,omitempty"`
	// Title: Street address line used as the listing title.
	Title *string `json:"title,omitempty"`
	// URL: Canonical Redfin listing detail page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// YearBuilt: Year the home was built.
	YearBuilt *float64 `json:"yearBuilt,omitempty"`
}

// RedfinNamespace exposes typed methods for the redfin platform.
type RedfinNamespace struct {
	client *Client
}

// Property calls Redfin Property (slug "redfin.property").
//
// Fetch full details for a single Redfin home by its listing URL (price, beds, baths, square feet, address, listing agent, description and photos) as normalized JSON.
func (n *RedfinNamespace) Property(ctx context.Context, input RedfinPropertyInput, opts ...RequestOption) (*RunResult[RedfinPropertyData], error) {
	return runTyped[RedfinPropertyData](ctx, n.client, "redfin.property", input, opts...)
}

// Search calls Redfin Search (slug "redfin.search").
//
// Run a Redfin map search by URL and get matching home listings (price, address, beds, baths, status) as normalized JSON.
func (n *RedfinNamespace) Search(ctx context.Context, input RedfinSearchInput, opts ...RequestOption) (*RunResult[RedfinSearchData], error) {
	return runTyped[RedfinSearchData](ctx, n.client, "redfin.search", input, opts...)
}
