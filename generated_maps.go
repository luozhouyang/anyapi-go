// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// MapsContactsInput is the request body for Google Maps Contacts (maps.contacts).
type MapsContactsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CategoryFilterWords: Optional list of Google Maps place-category names to keep; results are limited to places whose category matches one of these. Use lowercase category names as shown on Google Maps (e.g. ["dentist", "orthodontist"]). Omit to include all categories.
	CategoryFilterWords []string `json:"categoryFilterWords,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code for the results (e.g. en).
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// Location: Free-text location to search in, ideally city plus country (e.g. Denver, USA).
	Location string `json:"location"`
	// PlaceMinimumStars: Only return places with at least this average rating: two (2+), twoAndHalf (2.5+), three (3+), threeAndHalf (3.5+), four (4+), or fourAndHalf (4.5+). Places with no reviews are excluded. Omit for no rating filter.
	PlaceMinimumStars *string `json:"placeMinimumStars,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: What you would type in the Google Maps search bar (e.g. dentist).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `city` or `postalCode`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a business that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Website: Filter places by whether they list a website: allPlaces (default), withWebsite (only places that have a website), or withoutWebsite (only places without one). Contact enrichment pulls emails and social profiles from a place's website, so withWebsite targets leads that can be enriched.
	Website *string `json:"website,omitempty"`
}

// MapsContactsData is the data payload for Google Maps Contacts (maps.contacts).
type MapsContactsData struct {
	// Items: Matching business records, each enriched with contact details scraped from the business website. Populated whenever the provider has data for the entity.
	Items []MapsContactsItem `json:"items"`
}

// MapsContactsItem is a generated object type.
type MapsContactsItem struct {
	// Address: Full formatted street address.
	Address *string `json:"address,omitempty"`
	// Categories: Every Google Maps category listed for the business.
	Categories []string `json:"categories,omitempty"`
	// Category: Primary business category.
	Category *string `json:"category,omitempty"`
	// Cid: Google customer/place id (cid).
	Cid *string `json:"cid,omitempty"`
	// City: City the business is in.
	City *string `json:"city,omitempty"`
	// CountryCode: Two-letter country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Domain: Registrable domain of the business website.
	Domain *string `json:"domain,omitempty"`
	// Emails: Email addresses scraped from the business website.
	Emails []string `json:"emails,omitempty"`
	// Facebooks: Facebook profile URLs found on the business website.
	Facebooks []string `json:"facebooks,omitempty"`
	// Image: Primary business photo URL.
	Image *string `json:"image,omitempty"`
	// Instagrams: Instagram profile URLs found on the business website.
	Instagrams []string `json:"instagrams,omitempty"`
	// Language: Two-letter language code of the listing Google served.
	Language *string `json:"language,omitempty"`
	// Latitude: Latitude of the business in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// LinkedIns: LinkedIn profile URLs found on the business website.
	LinkedIns []string `json:"linkedIns,omitempty"`
	// Longitude: Longitude of the business in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Business name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Neighborhood: Neighborhood the business is in.
	Neighborhood *string `json:"neighborhood,omitempty"`
	// Phone: Business phone number in E.164 format, when listed on Google Maps.
	Phone *string `json:"phone,omitempty"`
	// Phones: Additional phone numbers scraped from the business website.
	Phones []string `json:"phones,omitempty"`
	// PlaceID: Google Maps place id (stable identifier for the business). Populated whenever the provider has data for the entity.
	PlaceID string `json:"placeId"`
	// PostalCode: Postal code of the business.
	PostalCode *string `json:"postalCode,omitempty"`
	// Rank: One-based position of the business in the Google Maps result order.
	Rank *int64 `json:"rank,omitempty"`
	// Rating: Average star rating out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Total number of reviews.
	ReviewCount *float64 `json:"reviewCount,omitempty"`
	// State: State or region the business is in.
	State *string `json:"state,omitempty"`
	// Street: Street portion of the address.
	Street *string `json:"street,omitempty"`
	// Tiktoks: TikTok profile URLs found on the business website.
	Tiktoks []string `json:"tiktoks,omitempty"`
	// Twitters: X/Twitter profile URLs found on the business website.
	Twitters []string `json:"twitters,omitempty"`
	// URL: Canonical Google Maps URL for the business. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The business website URL, when listed.
	Website *string `json:"website,omitempty"`
	// Youtubes: YouTube channel URLs found on the business website.
	Youtubes []string `json:"youtubes,omitempty"`
}

// MapsDirectionsInput is the request body for Google Maps Directions (maps.directions).
type MapsDirectionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Destination: End point: an address, a place name, or lat,lng coordinates, e.g. JFK Airport, New York, NY.
	Destination string `json:"destination"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Origin: Start point: an address, a place name, or lat,lng coordinates. Add the city and country for the best match, e.g. Times Square, New York, NY.
	Origin string `json:"origin"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// TravelMode: How to travel: driving (the default, with live traffic), transit (public transport, with fares and transfers), walking, or cycling.
	TravelMode *string `json:"travelMode,omitempty"`
}

// MapsDirectionsData is the data payload for Google Maps Directions (maps.directions).
type MapsDirectionsData struct {
	// Destination: The end point as Google Maps resolved it.
	Destination MapsDirectionsDataDestination `json:"destination"`
	// GoogleMapsURL: Google Maps link that opens these directions.
	GoogleMapsURL *string `json:"googleMapsUrl"`
	// Origin: The start point as Google Maps resolved it.
	Origin MapsDirectionsDataOrigin `json:"origin"`
	// Routes: Up to three route alternatives, best first. Populated whenever the provider has data for the entity.
	Routes []MapsDirectionsRoute `json:"routes"`
	// TravelMode: Travel mode the routes are for: driving, transit, walking, or cycling.
	TravelMode string `json:"travelMode"`
}

// MapsDirectionsDataDestination is a generated object type.
//
// The end point as Google Maps resolved it.
type MapsDirectionsDataDestination struct {
	// Lat: Latitude in decimal degrees, null when Google matched no place.
	Lat *float64 `json:"lat,omitempty"`
	// Lng: Longitude in decimal degrees, null when Google matched no place.
	Lng *float64 `json:"lng,omitempty"`
	// Name: Full name or address Google Maps resolved the end point to.
	Name string `json:"name"`
	// PlaceID: Google place id of the resolved point, null when Google matched no place.
	PlaceID *string `json:"placeId,omitempty"`
}

// MapsDirectionsDataOrigin is a generated object type.
//
// The start point as Google Maps resolved it.
type MapsDirectionsDataOrigin struct {
	// Lat: Latitude in decimal degrees, null when Google matched no place.
	Lat *float64 `json:"lat,omitempty"`
	// Lng: Longitude in decimal degrees, null when Google matched no place.
	Lng *float64 `json:"lng,omitempty"`
	// Name: Full name or address Google Maps resolved the start point to.
	Name string `json:"name"`
	// PlaceID: Google place id of the resolved point, null when Google matched no place.
	PlaceID *string `json:"placeId,omitempty"`
}

// MapsDirectionsRoute is a generated object type.
type MapsDirectionsRoute struct {
	// ArrivalUtc: Transit only: arrival time. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	ArrivalUtc *int64 `json:"arrivalUtc,omitempty"`
	// DepartureUtc: Transit only: departure time. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	DepartureUtc *int64 `json:"departureUtc,omitempty"`
	// DistanceMeters: Total route length in meters.
	DistanceMeters int64 `json:"distanceMeters"`
	// DistanceText: Total length as Google Maps shows it, e.g. 382 miles.
	DistanceText *string `json:"distanceText,omitempty"`
	// DurationInTrafficSeconds: Driving only: travel time in seconds with current traffic, null for other modes.
	DurationInTrafficSeconds *int64 `json:"durationInTrafficSeconds,omitempty"`
	// DurationInTrafficText: Driving only: travel time with current traffic as Google Maps shows it.
	DurationInTrafficText *string `json:"durationInTrafficText,omitempty"`
	// DurationSeconds: Travel time for the route in seconds, as Google Maps shows it for the route.
	DurationSeconds int64 `json:"durationSeconds"`
	// DurationText: Travel time as Google Maps shows it, e.g. 5 hr 59 min.
	DurationText *string `json:"durationText,omitempty"`
	// FareAmount: Transit only: total fare, null when Google shows none.
	FareAmount *float64 `json:"fareAmount,omitempty"`
	// FareCurrency: Transit only: ISO 4217 currency of the fare, e.g. USD.
	FareCurrency *string `json:"fareCurrency,omitempty"`
	// FareText: Transit only: fare as Google Maps shows it, e.g. $11.75.
	FareText *string `json:"fareText,omitempty"`
	// HasTolls: Driving only: whether the route uses toll roads, null when Google does not say.
	HasTolls *bool `json:"hasTolls,omitempty"`
	// NumTransfers: Transit only: number of changes between vehicles.
	NumTransfers *int64 `json:"numTransfers,omitempty"`
	// Rank: 1-based rank of the route among the alternatives; 1 is the route Google Maps recommends.
	Rank int64 `json:"rank"`
	// Steps: Turn-by-turn steps of the route in order.
	Steps []MapsDirectionsRouteStep `json:"steps,omitempty"`
	// Summary: Main roads or lines the route takes, e.g. I-5 S.
	Summary *string `json:"summary,omitempty"`
	// TrafficLevel: Driving only: current traffic on the route, e.g. light, moderate, heavy.
	TrafficLevel *string `json:"trafficLevel,omitempty"`
}

// MapsDirectionsRouteStep is a generated object type.
type MapsDirectionsRouteStep struct {
	// DistanceMeters: Length of the step in meters.
	DistanceMeters *int64 `json:"distanceMeters,omitempty"`
	// DistanceText: Length of the step as Google Maps shows it, e.g. 0.2 mi.
	DistanceText *string `json:"distanceText,omitempty"`
	// DurationSeconds: Time for the step in seconds.
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	// DurationText: Time for the step as Google Maps shows it, e.g. 3 min.
	DurationText *string `json:"durationText,omitempty"`
	// EndLat: Latitude where the step ends.
	EndLat *float64 `json:"endLat,omitempty"`
	// EndLng: Longitude where the step ends.
	EndLng *float64 `json:"endLng,omitempty"`
	// Instruction: Turn-by-turn instruction, e.g. Head toward 8th Ave.
	Instruction *string `json:"instruction,omitempty"`
	// Maneuver: Maneuver code, e.g. straight, turn-left, ramp-right.
	Maneuver *string `json:"maneuver,omitempty"`
	// StartLat: Latitude where the step starts.
	StartLat *float64 `json:"startLat,omitempty"`
	// StartLng: Longitude where the step starts.
	StartLng *float64 `json:"startLng,omitempty"`
	// TravelMode: Mode of this step: driving, walking, cycling, or a transit vehicle leg.
	TravelMode *string `json:"travelMode,omitempty"`
}

// MapsPlaceInput is the request body for Google Maps Place Lookup (maps.place).
type MapsPlaceInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CategoryFilterWords: Optional list of Google Maps place-category names to keep; the match is limited to a place whose category is one of these. Use lowercase category names as shown on Google Maps (e.g. ["coffee shop"]). Omit to allow any category and stay on the cheapest price; a category filter routes to a dearer source.
	CategoryFilterWords []string `json:"categoryFilterWords,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code for the result details (e.g. en).
	Language *string `json:"language,omitempty"`
	// Location: Optional free-text location to scope the search, ideally city plus state or country (e.g. San Francisco, CA). Narrows the query to the best match in that area.
	Location *string `json:"location,omitempty"`
	// PlaceMinimumStars: Only match a place with at least this average rating: two (2+), twoAndHalf (2.5+), three (3+), threeAndHalf (3.5+), four (4+), or fourAndHalf (4.5+). Places with no reviews are excluded. Omit this field to stay on the cheapest price; a rating floor routes to a dearer source.
	PlaceMinimumStars *string `json:"placeMinimumStars,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The business name or search text to look up, as you would type it into the Google Maps search bar (e.g. Blue Bottle Coffee).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `plusCode` or `postalCode`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a place that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Website: Filter by whether the place lists a website: allPlaces (default), withWebsite (only if it has a website), or withoutWebsite (only if it has none). Omit this field, or send allPlaces, to stay on the cheapest price; withWebsite and withoutWebsite route to a dearer source.
	Website *string `json:"website,omitempty"`
}

// MapsPlaceData is the data payload for Google Maps Place Lookup (maps.place).
type MapsPlaceData struct {
	// Items: The best-matching place for the query, with available address, contact, category, rating, opening-hours, and coordinate details. Up to one element (empty when nothing matched). Populated whenever the provider has data for the entity.
	Items []MapsPlaceItem `json:"items"`
}

// MapsPlaceItem is a generated object type.
type MapsPlaceItem struct {
	// Address: Full formatted street address. Populated whenever the provider has data for the entity.
	Address *string `json:"address,omitempty"`
	// Categories: Every Google Maps category listed for the place.
	Categories []string `json:"categories,omitempty"`
	// Category: Primary Google Maps category (e.g. Coffee shop). Populated whenever the provider has data for the entity.
	Category *string `json:"category,omitempty"`
	City     *string `json:"city,omitempty"`
	// Claimed: Whether the business owner has claimed the listing on Google. Absent when the source that answered does not report it; name claimed in requireFields to be served only by a source that does.
	Claimed *bool `json:"claimed,omitempty"`
	// CountryCode: Two-letter country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Description: Google's one-line description of the place. Absent when Google shows none or the source that answered does not report it.
	Description *string `json:"description,omitempty"`
	// Hours: Opening hours by day: each element is an object with the day name and its hours.
	Hours []map[string]any `json:"hours,omitempty"`
	// Image: URL of the primary place photo.
	Image *string `json:"image,omitempty"`
	// Latitude: Populated whenever the provider has data for the entity.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Populated whenever the provider has data for the entity.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Business or place name. Populated whenever the provider has data for the entity.
	Name         string  `json:"name"`
	Neighborhood *string `json:"neighborhood,omitempty"`
	// PermanentlyClosed: Whether the place is permanently closed.
	PermanentlyClosed *bool `json:"permanentlyClosed,omitempty"`
	// Phone: Formatted phone number.
	Phone *string `json:"phone,omitempty"`
	// PlaceID: Google Maps place id. Populated whenever the provider has data for the entity.
	PlaceID *string `json:"placeId,omitempty"`
	// PlusCode: Google Plus Code for the location.
	PlusCode   *string `json:"plusCode,omitempty"`
	PostalCode *string `json:"postalCode,omitempty"`
	// PriceLevel: Price level indicator (e.g. a price range).
	PriceLevel *string `json:"priceLevel,omitempty"`
	// Rating: Average star rating.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Total number of reviews.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// State: State or region name.
	State *string `json:"state,omitempty"`
	// Street: Street portion of the address.
	Street *string `json:"street,omitempty"`
	// TemporarilyClosed: Whether the place is temporarily closed. Absent when the source that answered does not report it; name temporarilyClosed in requireFields to be served only by a source that does.
	TemporarilyClosed *bool `json:"temporarilyClosed,omitempty"`
	// Timezone: IANA time zone of the place, e.g. America/Los_Angeles. Absent when the source that answered does not report it; name timezone in requireFields to be served only by a source that does.
	Timezone *string `json:"timezone,omitempty"`
	// URL: Google Maps URL for the place. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Business website URL.
	Website *string `json:"website,omitempty"`
}

// MapsPostsInput is the request body for Google Maps Posts (maps.posts).
type MapsPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque cursor from a previous response's nextCursor; omit it for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PlaceID: The Google Maps place ID of the business (e.g. ChIJQUDJNjzEyIAR_BJ0mv20ZIg). The Google Maps Search and Place SKUs return it as placeId.
	PlaceID string `json:"placeId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// MapsPostsData is the data payload for Google Maps Posts (maps.posts).
type MapsPostsData struct {
	// Items: Posts on this page, newest first, up to 10. Populated whenever the provider has data for the entity.
	Items []MapsPostsItem `json:"items"`
	// NextCursor: Cursor for the next page; pass it back as cursor. Null when there are no more pages.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// MapsPostsItem is a generated object type.
type MapsPostsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// EndUtc: End of the offer or event the post announces. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null on posts that are not offers or events.
	EndUtc *float64 `json:"endUtc,omitempty"`
	// Images: Image URLs attached to the post; empty when it has none.
	Images []string `json:"images"`
	// LinkText: The call-to-action button text, e.g. "Learn more" or "View Offer", or null when the post has none.
	LinkText *string `json:"linkText,omitempty"`
	// LinkURL: The post's call-to-action link (an offer page, the business's site), or null when it has none.
	LinkURL *string `json:"linkUrl,omitempty"`
	// StartUtc: Start of the offer or event the post announces. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null on posts that are not offers or events.
	StartUtc *float64 `json:"startUtc,omitempty"`
	// Text: Post text, or null when the post has only an image. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// Title: Post title, set on offer and event posts; null on plain updates.
	Title *string `json:"title,omitempty"`
	// URL: Link to the post on Google. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// MapsReviewsInput is the request body for Google Maps Reviews (maps.reviews).
type MapsReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code for the review details (e.g. en).
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of results to return (1-100, default 100).
	Limit *int64 `json:"limit,omitempty"`
	// PlaceID: Google Maps place ID (e.g. ChIJN1t_tDeuEmsRUsoyG83frY4) or decimal CID as a string (e.g. 10281119596374313554). Fewer sources support CIDs, so some filters and output fields may be unavailable.
	PlaceID string `json:"placeId"`
	// PostedLimit: Only return reviews posted within this window: 24h (past 24 hours), week (past 7 days), month (past month), or year (past year). Omit for no recency filter.
	PostedLimit *string `json:"postedLimit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isLocalGuide` or `placeId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a review that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// ReviewsFilterString: Only return reviews that Google's review search matches for this keyword or phrase. It matches whole words, case-insensitive, so mail does not match email. Omit to return all reviews (e.g. parking).
	ReviewsFilterString *string `json:"reviewsFilterString,omitempty"`
	// Sort: Order in which reviews are returned (e.g. newest).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// MapsReviewsData is the data payload for Google Maps Reviews (maps.reviews).
type MapsReviewsData struct {
	// Items: Review records: reviewer, star rating, review text (empty when the reviewer left only a rating), publish date, likes, and owner response where present. Populated whenever the provider has data for the entity.
	Items []MapsReviewsItem `json:"items"`
}

// MapsReviewsItem is a generated object type.
type MapsReviewsItem struct {
	// Author: Reviewer display name. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// AuthorURL: Google Maps contributor page URL for the reviewer.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AvatarURL: Reviewer profile photo URL.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// IsLocalGuide: Whether the reviewer is a Google Local Guide.
	IsLocalGuide *bool `json:"isLocalGuide,omitempty"`
	// Likes: Number of likes on the review.
	Likes *int64 `json:"likes,omitempty"`
	// Origin: Source of the review (e.g. Google).
	Origin *string `json:"origin,omitempty"`
	// OwnerResponse: Owner's reply text; empty when there is none.
	OwnerResponse *string `json:"ownerResponse,omitempty"`
	// OwnerResponseAt: ISO 8601 timestamp of the owner's reply; empty when there is none. One source knows it only for the first few reviews of a call and omits it on later replies; name it in requireFields to be served by a source that returns it for every reply.
	OwnerResponseAt *string `json:"ownerResponseAt,omitempty"`
	// PlaceID: Google Maps place ID for the reviewed business, when available. If you send a decimal CID, this can be the corresponding Google place ID rather than the CID.
	PlaceID *string `json:"placeId,omitempty"`
	// PublishedAgo: Human-relative publish time (e.g. '7 hours ago').
	PublishedAgo *string `json:"publishedAgo,omitempty"`
	// Rating: Star rating the reviewer gave (1-5).
	Rating *float64 `json:"rating,omitempty"`
	// ReviewID: Stable Google review id. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// ReviewerID: Stable Google id of the reviewer.
	ReviewerID *string `json:"reviewerId,omitempty"`
	// ReviewerReviewsCount: Total number of reviews the reviewer has written.
	ReviewerReviewsCount *int64 `json:"reviewerReviewsCount,omitempty"`
	// Text: Review text; empty string when the reviewer left only a star rating.
	Text *string `json:"text,omitempty"`
	// URL: Direct URL to the review on Google Maps. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// MapsSearchInput is the request body for Google Maps Search (maps.search).
type MapsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code for the results (e.g. en).
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20). Pricing depends on the selected provider and may be flat per request.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Free-text location to search in, ideally city plus country (e.g. Austin, USA).
	Location string `json:"location"`
	// PlaceMinimumStars: Only return places with at least this average rating: two (2+), twoAndHalf (2.5+), three (3+), threeAndHalf (3.5+), four (4+), or fourAndHalf (4.5+). Places with no reviews are excluded. Omit this field to stay on the cheapest price; a rating floor routes to a dearer source.
	PlaceMinimumStars *string `json:"placeMinimumStars,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: What you would type in the Google Maps search bar (e.g. coffee shop).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `cid` or `street`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a place that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Website: Filter places by whether they list a website: allPlaces (default), withWebsite (only places that have a website), or withoutWebsite (only places without one). Omit this field, or send allPlaces, to stay on the cheapest price; withWebsite and withoutWebsite route to a dearer source.
	Website *string `json:"website,omitempty"`
}

// MapsSearchData is the data payload for Google Maps Search (maps.search).
type MapsSearchData struct {
	// Items: Matching Google Maps place records. Populated whenever the provider has data for the entity.
	Items []MapsSearchItem `json:"items"`
}

// MapsSearchItem is a generated object type.
type MapsSearchItem struct {
	// Address: Full formatted street address.
	Address *string `json:"address,omitempty"`
	// Categories: Every Google Maps category listed for the place.
	Categories []string `json:"categories,omitempty"`
	// Category: Primary place category (e.g. Coffee shop).
	Category *string `json:"category,omitempty"`
	// Cid: Google customer/place id (cid).
	Cid *string `json:"cid,omitempty"`
	// City: City the place is in.
	City *string `json:"city,omitempty"`
	// CountryCode: Two-letter country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Hours: Opening hours by day: each element is an object with the day name and its hours. null when the serving source does not return hours; name `hours` in `requireFields` to be served by one that does.
	Hours []map[string]any `json:"hours,omitempty"`
	// Image: Primary place photo URL.
	Image *string `json:"image,omitempty"`
	// Latitude: Latitude of the place in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the place in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Place name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PermanentlyClosed: True when the place is marked permanently closed.
	PermanentlyClosed *bool `json:"permanentlyClosed,omitempty"`
	// Phone: Business phone number in E.164 format, when listed.
	Phone *string `json:"phone,omitempty"`
	// PlaceID: Google Maps place id (stable identifier for the place). Populated whenever the provider has data for the entity.
	PlaceID string `json:"placeId"`
	// PostalCode: Postal code of the place.
	PostalCode *string `json:"postalCode,omitempty"`
	// PriceLevel: Relative price level indicator (e.g. $, $10-20).
	PriceLevel *string `json:"priceLevel,omitempty"`
	// Rating: Average star rating out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Total number of reviews.
	ReviewCount *float64 `json:"reviewCount,omitempty"`
	// State: State or region the place is in.
	State *string `json:"state,omitempty"`
	// Street: Street line of the address.
	Street *string `json:"street,omitempty"`
	// URL: Canonical Google Maps URL for the place. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The place's own website URL, when listed.
	Website *string `json:"website,omitempty"`
}

// MapsSearchNearbyInput is the request body for Google Maps Nearby Search (maps.search_nearby).
type MapsSearchNearbyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Coordinates: The exact map centre to search around. Use maps.search instead if you only have a place name.
	Coordinates MapsSearchNearbyInputCoordinates `json:"coordinates"`
	// Cursor: Opaque cursor from a previous response's nextCursor. Pass it back to get the next page of places.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Two-letter language code for the results (e.g. en).
	Language *string `json:"language,omitempty"`
	// Limit: Accepted but does not change the page: every call returns one full Google Maps viewport of about 20 places, never trimmed, so nextCursor continues exactly where this response ended. Price is flat per request.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: What you would type in the Google Maps search bar (e.g. coffee shop).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged. Name the output fields this request must be able to return, for example `street` or `countryCode`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. A named field can still be absent on a place that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Zoom: Google Maps viewport zoom. Lower covers a wider area, higher focuses more tightly around the coordinates.
	Zoom *float64 `json:"zoom,omitempty"`
}

// MapsSearchNearbyInputCoordinates is a generated object type.
//
// The exact map centre to search around. Use maps.search instead if you only have a place name.
type MapsSearchNearbyInputCoordinates struct {
	// Latitude: Latitude of the map centre in decimal degrees.
	Latitude float64 `json:"latitude"`
	// Longitude: Longitude of the map centre in decimal degrees.
	Longitude float64 `json:"longitude"`
}

// MapsSearchNearbyData is the data payload for Google Maps Nearby Search (maps.search_nearby).
type MapsSearchNearbyData struct {
	// Items: Matching Google Maps place records, nearest the requested coordinates first. Populated whenever the provider has data for the entity.
	Items []MapsSearchNearbyItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of places, or null when this search is complete. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// MapsSearchNearbyItem is a generated object type.
type MapsSearchNearbyItem struct {
	// Address: Full formatted street address.
	Address *string `json:"address,omitempty"`
	// Categories: Every Google Maps category listed for the place.
	Categories []string `json:"categories,omitempty"`
	// Category: Primary place category (e.g. Coffee shop).
	Category *string `json:"category,omitempty"`
	// Cid: Google customer/place id (cid).
	Cid *string `json:"cid,omitempty"`
	// City: City the place is in.
	City *string `json:"city,omitempty"`
	// CountryCode: Two-letter country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Description: Google's one-line description of the place.
	Description *string `json:"description,omitempty"`
	// Domain: Registrable domain of the place website.
	Domain *string `json:"domain,omitempty"`
	// Image: Thumbnail photo URL for the place.
	Image *string `json:"image,omitempty"`
	// Latitude: Latitude of the place in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the place in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Place name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Neighborhood: Neighborhood the place is in.
	Neighborhood *string `json:"neighborhood,omitempty"`
	// Phone: Business phone number, when listed.
	Phone *string `json:"phone,omitempty"`
	// PlaceID: Google Maps place id (stable identifier for the place). Populated whenever the provider has data for the entity.
	PlaceID string `json:"placeId"`
	// PostalCode: Postal code of the place.
	PostalCode *string `json:"postalCode,omitempty"`
	// Rank: One-based position of the place in the Google Maps result order.
	Rank *int64 `json:"rank,omitempty"`
	// Rating: Average Google rating out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of Google reviews the place has.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// State: State or region the place is in, spelled in full (e.g. Texas).
	State *string `json:"state,omitempty"`
	// Street: Street line of the address.
	Street *string `json:"street,omitempty"`
	// URL: Canonical Google Maps URL for the place. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: The place's own website URL, when listed.
	Website *string `json:"website,omitempty"`
}

// MapsNamespace exposes typed methods for the maps platform.
type MapsNamespace struct {
	client *Client
}

// Contacts calls Google Maps Contacts (slug "maps.contacts").
//
// Search Google Maps for businesses and enrich each result with contact details (emails, phones, and social profiles from their websites), up to 20 records per request.
func (n *MapsNamespace) Contacts(ctx context.Context, input MapsContactsInput, opts ...RequestOption) (*RunResult[MapsContactsData], error) {
	return runTyped[MapsContactsData](ctx, n.client, "maps.contacts", input, opts...)
}

// Directions calls Google Maps Directions (slug "maps.directions").
//
// Get Google Maps directions between two places by car, transit, walking or bicycle: the resolved start and end points, and up to three route alternatives with distance, duration, live traffic time, tolls, transit fare and transfers, and turn-by-turn steps.
func (n *MapsNamespace) Directions(ctx context.Context, input MapsDirectionsInput, opts ...RequestOption) (*RunResult[MapsDirectionsData], error) {
	return runTyped[MapsDirectionsData](ctx, n.client, "maps.directions", input, opts...)
}

// Place calls Google Maps Place Lookup (slug "maps.place").
//
// Look up a place on Google Maps by name or search query (optionally scoped to a location) and get the best-matching place with available address, contact, rating, and coordinate details as normalized JSON.
func (n *MapsNamespace) Place(ctx context.Context, input MapsPlaceInput, opts ...RequestOption) (*RunResult[MapsPlaceData], error) {
	return runTyped[MapsPlaceData](ctx, n.client, "maps.place", input, opts...)
}

// Posts calls Google Maps Posts (slug "maps.posts").
//
// Get the posts, offers and events a business has published on its Google Maps profile, newest first, by place ID: text, title, date, images, offer or event dates and the call-to-action link, a page at a time.
func (n *MapsNamespace) Posts(ctx context.Context, input MapsPostsInput, opts ...RequestOption) (*RunResult[MapsPostsData], error) {
	return runTyped[MapsPostsData](ctx, n.client, "maps.posts", input, opts...)
}

// IterPosts iterates items across pages for Google Maps Posts (slug "maps.posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get the posts, offers and events a business has published on its Google Maps profile, newest first, by place ID: text, title, date, images, offer or event dates and the call-to-action link, a page at a time.
func (n *MapsNamespace) IterPosts(ctx context.Context, input MapsPostsInput, opts ...RequestOption) *Paginator[MapsPostsItem, MapsPostsData] {
	return newPaginator[MapsPostsItem, MapsPostsData](n.client, "maps.posts", input, "items", "nextCursor", opts...)
}

// Reviews calls Google Maps Reviews (slug "maps.reviews").
//
// Get Google reviews for a business or place: up to 100 Google Maps reviews with rating, text, author, and date, by place ID.
func (n *MapsNamespace) Reviews(ctx context.Context, input MapsReviewsInput, opts ...RequestOption) (*RunResult[MapsReviewsData], error) {
	return runTyped[MapsReviewsData](ctx, n.client, "maps.reviews", input, opts...)
}

// Search calls Google Maps Search (slug "maps.search").
//
// Search Google Maps places and local businesses by query and location: name, rating, address, and contact details, up to 20 places per call.
func (n *MapsNamespace) Search(ctx context.Context, input MapsSearchInput, opts ...RequestOption) (*RunResult[MapsSearchData], error) {
	return runTyped[MapsSearchData](ctx, n.client, "maps.search", input, opts...)
}

// SearchNearby calls Google Maps Nearby Search (slug "maps.search_nearby").
//
// Search Google Maps around an exact latitude and longitude and get up to 20 normalized places per call, each with the address broken into street, city, state, postal code and country (name those fields in requireFields when they must be present). Use this when you have coordinates and want the map viewport centred on them; use maps.search when you only have a place name. Pass the returned nextCursor back as cursor for the next 20 places.
func (n *MapsNamespace) SearchNearby(ctx context.Context, input MapsSearchNearbyInput, opts ...RequestOption) (*RunResult[MapsSearchNearbyData], error) {
	return runTyped[MapsSearchNearbyData](ctx, n.client, "maps.search_nearby", input, opts...)
}

// IterSearchNearby iterates items across pages for Google Maps Nearby Search (slug "maps.search_nearby").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Google Maps around an exact latitude and longitude and get up to 20 normalized places per call, each with the address broken into street, city, state, postal code and country (name those fields in requireFields when they must be present). Use this when you have coordinates and want the map viewport centred on them; use maps.search when you only have a place name. Pass the returned nextCursor back as cursor for the next 20 places.
func (n *MapsNamespace) IterSearchNearby(ctx context.Context, input MapsSearchNearbyInput, opts ...RequestOption) *Paginator[MapsSearchNearbyItem, MapsSearchNearbyData] {
	return newPaginator[MapsSearchNearbyItem, MapsSearchNearbyData](n.client, "maps.search_nearby", input, "items", "nextCursor", opts...)
}
