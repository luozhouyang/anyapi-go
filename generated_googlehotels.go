// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GoogleHotelsDetailsInput is the request body for Google Hotel Details (google_hotels.details).
type GoogleHotelsDetailsInput struct {
	// Adults: Number of adult guests (default 2).
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CheckIn: Check-in date in YYYY-MM-DD format (e.g. 2027-04-13). Today or later.
	CheckIn string `json:"checkIn"`
	// CheckOut: Check-out date in YYYY-MM-DD format (e.g. 2027-04-15). After the check-in date.
	CheckOut string `json:"checkOut"`
	// ChildrenAges: Age of each child guest, one entry per child (e.g. [5, 8] for two children aged 5 and 8). Omit it when no children are staying.
	ChildrenAges []int64 `json:"childrenAges,omitempty"`
	// Country: Two-letter lowercase ISO 3166-1 country code of the destination (e.g. us, pt, jp). It must be the country the hotels are in: results are searched from that country.
	Country string `json:"country"`
	// Currency: ISO 4217 currency code for prices (e.g. USD, EUR, JPY; default USD).
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PropertyToken: Google Hotels property ID of the hotel, the propertyToken google_hotels.search returns for it.
	PropertyToken string `json:"propertyToken"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `stars` or `images`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a hotel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleHotelsDetailsData is the data payload for Google Hotel Details (google_hotels.details).
type GoogleHotelsDetailsData struct {
	// Address: Street address. Populated whenever the provider has data for the entity.
	Address *string `json:"address,omitempty"`
	// Amenities: Amenities Google lists for the hotel, each with whether the hotel offers it. Populated whenever the provider has data for the entity.
	Amenities []GoogleHotelsDetailsAmenitie `json:"amenities,omitempty"`
	// CheckInTime: Earliest check-in time, 24-hour HH:MM local time. Populated whenever the provider has data for the entity.
	CheckInTime *string `json:"checkInTime,omitempty"`
	// CheckOutTime: Latest check-out time, 24-hour HH:MM local time. Populated whenever the provider has data for the entity.
	CheckOutTime *string `json:"checkOutTime,omitempty"`
	// Currency: ISO 4217 currency code every price in this response is in. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Images: Preview photo URLs of the hotel, or null when unknown.
	Images []string `json:"images,omitempty"`
	// Latitude: Latitude of the hotel. Populated whenever the provider has data for the entity.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the hotel. Populated whenever the provider has data for the entity.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Hotel name.
	Name string `json:"name"`
	// Phone: Phone number as published. Populated whenever the provider has data for the entity.
	Phone *string `json:"phone,omitempty"`
	// PricePerNight: Lowest nightly price for the requested dates and guests, in the response currency, or null when no price is offered. Populated whenever the provider has data for the entity.
	PricePerNight *float64 `json:"pricePerNight,omitempty"`
	// Prices: Nightly prices offered by each booking site for the requested dates. Populated whenever the provider has data for the entity.
	Prices []GoogleHotelsDetailsPrice `json:"prices,omitempty"`
	// PropertyToken: Google Hotels property ID.
	PropertyToken string `json:"propertyToken"`
	// Rating: Average guest rating out of 5, or null when the hotel has no ratings. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of guest reviews. Populated whenever the provider has data for the entity.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Stars: Hotel star class (1-5), or null when unknown.
	Stars *int64 `json:"stars,omitempty"`
	// TotalPrice: Lowest total price for the whole stay, in the response currency, or null when unknown.
	TotalPrice *float64 `json:"totalPrice,omitempty"`
	// Website: The hotel's own website. Populated whenever the provider has data for the entity.
	Website *string `json:"website,omitempty"`
}

// GoogleHotelsDetailsAmenitie is a generated object type.
type GoogleHotelsDetailsAmenitie struct {
	// Available: Whether the hotel offers it. Populated whenever the provider has data for the entity.
	Available *bool `json:"available,omitempty"`
	// Name: Amenity name (e.g. Wi-Fi, Pool).
	Name string `json:"name"`
}

// GoogleHotelsDetailsPrice is a generated object type.
type GoogleHotelsDetailsPrice struct {
	// PricePerNight: Nightly price on this site, in the response currency. Populated whenever the provider has data for the entity.
	PricePerNight *float64 `json:"pricePerNight,omitempty"`
	// Site: Booking site name (e.g. Booking.com).
	Site string `json:"site"`
	// TotalPrice: Total price for the stay on this site, or null when unknown.
	TotalPrice *float64 `json:"totalPrice,omitempty"`
	// URL: Booking link for this offer. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// GoogleHotelsSearchInput is the request body for Google Hotels Search (google_hotels.search).
type GoogleHotelsSearchInput struct {
	// Adults: Number of adult guests (default 2).
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CheckIn: Check-in date in YYYY-MM-DD format (e.g. 2027-04-13). Today or later.
	CheckIn string `json:"checkIn"`
	// CheckOut: Check-out date in YYYY-MM-DD format (e.g. 2027-04-15). After the check-in date.
	CheckOut string `json:"checkOut"`
	// ChildrenAges: Age of each child guest, one entry per child (e.g. [5, 8] for two children aged 5 and 8). Omit it when no children are staying.
	ChildrenAges []int64 `json:"childrenAges,omitempty"`
	// Country: Two-letter lowercase ISO 3166-1 country code of the destination (e.g. us, pt, jp). It must be the country the hotels are in: results are searched from that country.
	Country string `json:"country"`
	// Currency: ISO 4217 currency code for prices (e.g. USD, EUR, JPY; default USD).
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: What to search for, usually a destination or landmark (e.g. hotels near times square new york).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `totalPrice` or `amenities`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a hotel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleHotelsSearchData is the data payload for Google Hotels Search (google_hotels.search).
type GoogleHotelsSearchData struct {
	// Currency: ISO 4217 currency code every price in this response is in. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Hotels: Hotels matching the search, in Google's order. Populated whenever the provider has data for the entity.
	Hotels []GoogleHotelsSearchHotel `json:"hotels"`
}

// GoogleHotelsSearchHotel is a generated object type.
type GoogleHotelsSearchHotel struct {
	// Amenities: Highlighted amenities (e.g. Free Wi-Fi, Parking), or null when unknown.
	Amenities []string `json:"amenities,omitempty"`
	// Description: Short description of the hotel, or null when unknown.
	Description *string `json:"description,omitempty"`
	// Images: Preview photo URLs of the hotel.
	Images []string `json:"images,omitempty"`
	// Latitude: Latitude of the hotel. Populated whenever the provider has data for the entity.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the hotel. Populated whenever the provider has data for the entity.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Hotel name.
	Name string `json:"name"`
	// PricePerNight: Lowest nightly price for the requested dates and guests, in the response currency, or null when no price is offered. Populated whenever the provider has data for the entity.
	PricePerNight *float64 `json:"pricePerNight,omitempty"`
	// PropertyToken: Google Hotels property ID. Pass it to google_hotels.details for this hotel's full record.
	PropertyToken string `json:"propertyToken"`
	// Rating: Average guest rating out of 5, or null when the hotel has no ratings. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of guest reviews. Populated whenever the provider has data for the entity.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Stars: Hotel star class (1-5), or null when the property has none.
	Stars *int64 `json:"stars,omitempty"`
	// TotalPrice: Lowest total price for the whole stay, in the response currency, or null when unknown.
	TotalPrice *float64 `json:"totalPrice,omitempty"`
}

// GoogleHotelsNamespace exposes typed methods for the googleHotels platform.
type GoogleHotelsNamespace struct {
	client *Client
}

// Details calls Google Hotel Details (slug "google_hotels.details").
//
// Get one hotel from Google Hotels by its property ID: address, phone, website, rating, nightly price, prices from each booking site, amenities and check-in times as normalized JSON.
func (n *GoogleHotelsNamespace) Details(ctx context.Context, input GoogleHotelsDetailsInput, opts ...RequestOption) (*RunResult[GoogleHotelsDetailsData], error) {
	return runTyped[GoogleHotelsDetailsData](ctx, n.client, "google_hotels.details", input, opts...)
}

// Search calls Google Hotels Search (slug "google_hotels.search").
//
// Search Google Hotels by destination and dates and get hotels with their Google property ID, nightly price, rating, review count, coordinates, star class and photos as normalized JSON.
func (n *GoogleHotelsNamespace) Search(ctx context.Context, input GoogleHotelsSearchInput, opts ...RequestOption) (*RunResult[GoogleHotelsSearchData], error) {
	return runTyped[GoogleHotelsSearchData](ctx, n.client, "google_hotels.search", input, opts...)
}
