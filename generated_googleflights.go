// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GoogleFlightsCalendarInput is the request body for Google Flights Price Calendar (google_flights.calendar).
type GoogleFlightsCalendarInput struct {
	// Adults: Number of adult passengers (1-9, default 1). Prices are for all passengers together. Child passengers cannot be priced on the calendar.
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CabinClass: Cabin class (default economy).
	CabinClass *string `json:"cabinClass,omitempty"`
	// Currency: ISO 4217 currency code for prices (e.g. USD, EUR, GBP; default USD).
	Currency *string `json:"currency,omitempty"`
	// DepartureDateFrom: First departure date of the calendar in YYYY-MM-DD format (e.g. 2027-01-12). Today or later.
	DepartureDateFrom string `json:"departureDateFrom"`
	// DepartureDateTo: Last departure date of the calendar in YYYY-MM-DD format (e.g. 2027-02-10). At most 120 days after departureDateFrom.
	DepartureDateTo string `json:"departureDateTo"`
	// Destination: Arrival airport as a three-letter IATA code in capitals (e.g. LHR), or a Google place ID for a city to cover all of its airports (e.g. /m/04jpl for London).
	Destination string `json:"destination"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Origin: Departure airport as a three-letter IATA code in capitals (e.g. JFK), or a Google place ID for a city to cover all of its airports (e.g. /m/02_286 for New York).
	Origin string `json:"origin"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// TripLengthDays: For a round trip, the number of days between departure and return (1-30, e.g. 7): each date is then priced as a round trip returning that many days later. Omit it for one way.
	TripLengthDays *int64 `json:"tripLengthDays,omitempty"`
}

// GoogleFlightsCalendarData is the data payload for Google Flights Price Calendar (google_flights.calendar).
type GoogleFlightsCalendarData struct {
	// Adults: Number of adult passengers the prices cover.
	Adults *int64 `json:"adults,omitempty"`
	// CabinClass: Cabin class the calendar was priced in: economy, premium_economy, business or first.
	CabinClass *string `json:"cabinClass,omitempty"`
	// CheapestDepartureDate: Departure date with the lowest fare in the window, YYYY-MM-DD.
	CheapestDepartureDate *string `json:"cheapestDepartureDate,omitempty"`
	// CheapestPrice: Lowest fare in the window, for all passengers, in currency.
	CheapestPrice *float64 `json:"cheapestPrice,omitempty"`
	// Currency: ISO 4217 currency code of every price.
	Currency string `json:"currency"`
	// Dates: One entry per departure date that has a fare, in date order. Dates with no fare are left out. Populated whenever the provider has data for the entity.
	Dates []GoogleFlightsCalendarDate `json:"dates"`
	// DepartureDateFrom: First departure date of the window, YYYY-MM-DD.
	DepartureDateFrom string `json:"departureDateFrom"`
	// DepartureDateTo: Last departure date of the window, YYYY-MM-DD.
	DepartureDateTo string `json:"departureDateTo"`
	// Destination: Arrival airport IATA code or city place ID the calendar was priced to.
	Destination string `json:"destination"`
	// Origin: Departure airport IATA code or city place ID the calendar was priced from.
	Origin string `json:"origin"`
	// TripLengthDays: Days between departure and return on a round trip; null on one way.
	TripLengthDays *int64 `json:"tripLengthDays,omitempty"`
	// TripType: one_way, or round_trip when a trip length was given.
	TripType string `json:"tripType"`
}

// GoogleFlightsCalendarDate is a generated object type.
type GoogleFlightsCalendarDate struct {
	// DepartureDate: Departure date, YYYY-MM-DD.
	DepartureDate string `json:"departureDate"`
	// IsLowPrice: Whether this fare is within 5% of the cheapest fare in the window.
	IsLowPrice *bool `json:"isLowPrice,omitempty"`
	// Price: Lowest fare departing on this date, the total for all passengers, in currency.
	Price float64 `json:"price"`
	// ReturnDate: Return date of the round trip priced for this departure date, YYYY-MM-DD; null on one way.
	ReturnDate *string `json:"returnDate,omitempty"`
}

// GoogleFlightsSearchInput is the request body for Google Flights Search (google_flights.search).
type GoogleFlightsSearchInput struct {
	// Adults: Number of adult passengers (1-9, default 1). Prices are for all passengers together.
	Adults *int64 `json:"adults,omitempty"`
	// Airlines: Only itineraries flown by these airlines, as two-character IATA codes (e.g. ["BA", "AA"]).
	Airlines []string `json:"airlines,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CabinClass: Cabin class (default economy).
	CabinClass *string `json:"cabinClass,omitempty"`
	// Children: Number of child passengers aged 2-11 (e.g. 1).
	Children *int64 `json:"children,omitempty"`
	// Currency: ISO 4217 currency code for prices (e.g. USD, EUR, GBP; default USD).
	Currency *string `json:"currency,omitempty"`
	// DepartureDate: Departure date in YYYY-MM-DD format (e.g. 2027-01-12). Today or later.
	DepartureDate string `json:"departureDate"`
	// Destination: Arrival airport as a three-letter IATA code in capitals (e.g. LHR).
	Destination string `json:"destination"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Highest total price to return, in currency (e.g. 600).
	MaxPrice *int64 `json:"maxPrice,omitempty"`
	// MaxStops: Most stops an itinerary may have (default any).
	MaxStops *string `json:"maxStops,omitempty"`
	// Origin: Departure airport as a three-letter IATA code in capitals (e.g. JFK).
	Origin string `json:"origin"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `typicalCo2Kg`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an itinerary that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// ReturnDate: Return date in YYYY-MM-DD format for a round trip (e.g. 2027-01-19). Omit it for one way. With it, each result is an outbound option priced at the cheapest round trip that starts with it, and the return flights are not included.
	ReturnDate *string `json:"returnDate,omitempty"`
	// SortBy: Result order: top_flights (Google's best flights first, the default), cheapest, departure_time, arrival_time, duration or emissions.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleFlightsSearchData is the data payload for Google Flights Search (google_flights.search).
type GoogleFlightsSearchData struct {
	// Itineraries: Itineraries in Google Flights' order for the chosen sort. On a round trip each one is an outbound option. Populated whenever the provider has data for the entity.
	Itineraries []GoogleFlightsSearchItinerarie `json:"itineraries"`
}

// GoogleFlightsSearchItinerarie is a generated object type.
type GoogleFlightsSearchItinerarie struct {
	// Airline: Name of the airline Google Flights shows for the itinerary (e.g. British Airways). The airline of each leg is in legs. Populated whenever the provider has data for the entity.
	Airline *string `json:"airline,omitempty"`
	// BookingToken: Google Flights' token for this itinerary's fare, or null when not given.
	BookingToken *string `json:"bookingToken,omitempty"`
	// Co2Kg: Estimated CO2 emissions of the itinerary in kilograms, or null when not shown (usually on round trips).
	Co2Kg *float64 `json:"co2Kg,omitempty"`
	// Currency: ISO 4217 currency code of price. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// DepartureToken: On a round trip, the source's token for this outbound option; null on a one-way search.
	DepartureToken *string `json:"departureToken,omitempty"`
	// Legs: Flights of the itinerary in order (the outbound journey on a round trip).
	Legs []GoogleFlightsSearchItinerarieLeg `json:"legs"`
	// Price: Price for all passengers together, in currency, or null when Google shows no price. What it covers is in priceType. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// PriceType: total: the one-way fare for all passengers. round_trip_starting: the cheapest round-trip fare that starts with this outbound option; the return flights are not included.
	PriceType string `json:"priceType"`
	// Stops: Number of stops (0 for nonstop); on a round trip, of the outbound journey. Populated whenever the provider has data for the entity.
	Stops *int64 `json:"stops,omitempty"`
	// TotalDurationMinutes: Total travel time in minutes, layovers included; on a round trip, of the outbound journey. Populated whenever the provider has data for the entity.
	TotalDurationMinutes *int64 `json:"totalDurationMinutes,omitempty"`
	// TypicalCo2Kg: Typical CO2 emissions in kilograms for this route, to compare co2Kg against, or null when not shown.
	TypicalCo2Kg *float64 `json:"typicalCo2Kg,omitempty"`
}

// GoogleFlightsSearchItinerarieLeg is a generated object type.
type GoogleFlightsSearchItinerarieLeg struct {
	// AirlineCode: IATA code of the airline flying this leg (e.g. BA).
	AirlineCode *string `json:"airlineCode,omitempty"`
	// ArrivalAirport: IATA code of the arrival airport.
	ArrivalAirport string `json:"arrivalAirport"`
	// ArrivalDate: Arrival date in YYYY-MM-DD, local time at the arrival airport.
	ArrivalDate *string `json:"arrivalDate,omitempty"`
	// ArrivalTime: Arrival time as 24-hour HH:MM, local time at the arrival airport.
	ArrivalTime *string `json:"arrivalTime,omitempty"`
	// DepartureAirport: IATA code of the departure airport.
	DepartureAirport string `json:"departureAirport"`
	// DepartureDate: Departure date in YYYY-MM-DD, local time at the departure airport.
	DepartureDate *string `json:"departureDate,omitempty"`
	// DepartureTime: Departure time as 24-hour HH:MM, local time at the departure airport.
	DepartureTime *string `json:"departureTime,omitempty"`
	// DurationMinutes: Flight time of this leg in minutes.
	DurationMinutes *int64 `json:"durationMinutes,omitempty"`
	// FlightNumber: Flight number without the airline code (e.g. 112).
	FlightNumber *string `json:"flightNumber,omitempty"`
}

// GoogleFlightsNamespace exposes typed methods for the googleFlights platform.
type GoogleFlightsNamespace struct {
	client *Client
}

// Calendar calls Google Flights Price Calendar (slug "google_flights.calendar").
//
// Get the Google Flights price calendar for a route: the lowest fare for every departure date across a window of up to 120 days, one way or as a round trip of a fixed length, with the return date of each round trip, a flag on every date within 5% of the cheapest, and the cheapest date of the window, as normalized JSON. Choose cabin class, adults and currency. Prices are the total for all passengers; dates with no fare are left out.
func (n *GoogleFlightsNamespace) Calendar(ctx context.Context, input GoogleFlightsCalendarInput, opts ...RequestOption) (*RunResult[GoogleFlightsCalendarData], error) {
	return runTyped[GoogleFlightsCalendarData](ctx, n.client, "google_flights.calendar", input, opts...)
}

// Search calls Google Flights Search (slug "google_flights.search").
//
// Search Google Flights between two airports on a date and get about 20 itineraries: price, airline, stops, total duration, CO2 emissions against the typical figure for the route, and every leg's airline code, flight number, airports, local departure and arrival times and duration, as normalized JSON. Filter by cabin class, stops, airlines and maximum price. One-way searches return the total fare for all passengers. With a returnDate, each result is an outbound option priced at the cheapest round trip that starts with it (priceType round_trip_starting); the return flights are not included.
func (n *GoogleFlightsNamespace) Search(ctx context.Context, input GoogleFlightsSearchInput, opts ...RequestOption) (*RunResult[GoogleFlightsSearchData], error) {
	return runTyped[GoogleFlightsSearchData](ctx, n.client, "google_flights.search", input, opts...)
}
