// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// BookingSearchInput is the request body for Booking.com Search (booking.search).
type BookingSearchInput struct {
	// Adults: Number of adult guests (e.g. 2).
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CheckIn: Check-in date in YYYY-MM-DD format (e.g. 2026-07-01). Defaults to tomorrow.
	CheckIn *string `json:"checkIn,omitempty"`
	// CheckOut: Check-out date in YYYY-MM-DD format (e.g. 2026-07-05). Defaults to the day after check-in.
	CheckOut *string `json:"checkOut,omitempty"`
	// Children: Number of child guests (e.g. 1).
	Children *int64 `json:"children,omitempty"`
	// Currency: Currency code for prices (e.g. EUR).
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of hotels to return (1-20, default 20). Some sources bill per result returned, so a lower limit can cost less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Destination city to search for stays in (e.g. Paris).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `discountBadge`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a hotel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Rooms: Number of rooms to book (e.g. 1).
	Rooms *int64 `json:"rooms,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BookingSearchData is the data payload for Booking.com Search (booking.search).
type BookingSearchData struct {
	// Items: Hotel result records: name, price, review score, star rating, address, and location. Populated whenever the provider has data for the entity.
	Items []BookingSearchItem `json:"items"`
}

// BookingSearchItem is a generated object type.
type BookingSearchItem struct {
	Address *string `json:"address,omitempty"`
	City    *string `json:"city,omitempty"`
	// Country: ISO country code.
	Country  *string `json:"country,omitempty"`
	Currency *string `json:"currency,omitempty"`
	// DiscountBadge: Promotion label Booking.com shows on the offer (e.g. Getaway Deal). Not every source returns it; name it in requireFields to be served by one that does.
	DiscountBadge *string `json:"discountBadge,omitempty"`
	// DistanceFromCenter: Distance from the city center as Booking.com phrases it.
	DistanceFromCenter *string `json:"distanceFromCenter,omitempty"`
	// FreeCancellation: Whether the offer can be cancelled free of charge.
	FreeCancellation *bool `json:"freeCancellation,omitempty"`
	// ID: Booking.com hotel identifier. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// Image: Primary hotel photo URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsClosed: Whether the property is closed.
	IsClosed *bool `json:"isClosed,omitempty"`
	// IsSoldOut: Whether the property is sold out for the requested dates.
	IsSoldOut *bool    `json:"isSoldOut,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	// Location: Neighborhood or area label.
	Location  *string  `json:"location,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// NoPrepayment: Whether the offer needs no payment up front.
	NoPrepayment *bool `json:"noPrepayment,omitempty"`
	// OriginalPrice: Pre-discount total stay price in the requested currency.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Total stay price in the requested currency.
	Price         *float64 `json:"price,omitempty"`
	PricePerNight *float64 `json:"pricePerNight,omitempty"`
	// Rating: Guest review score (0-10).
	Rating *float64 `json:"rating,omitempty"`
	// ReviewScore: Guest review score (0-10).
	ReviewScore *float64 `json:"reviewScore,omitempty"`
	// ReviewScoreLabel: Word Booking.com uses for the review score (e.g. Fabulous).
	ReviewScoreLabel *string `json:"reviewScoreLabel,omitempty"`
	ReviewsCount     *int64  `json:"reviewsCount,omitempty"`
	// RoomID: Identifier of the room the quoted price is for.
	RoomID *string `json:"roomId,omitempty"`
	// Stars: Star rating class (1-5).
	Stars *int64 `json:"stars,omitempty"`
	// Thumbnail: Small hotel photo URL.
	Thumbnail *string `json:"thumbnail,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// BookingNamespace exposes typed methods for the booking platform.
type BookingNamespace struct {
	client *Client
}

// Search calls Booking.com Search (slug "booking.search").
//
// Search Booking.com stays by destination and dates with optional guest and room occupancy and get hotel results (name, price, review score, location) as normalized JSON.
func (n *BookingNamespace) Search(ctx context.Context, input BookingSearchInput, opts ...RequestOption) (*RunResult[BookingSearchData], error) {
	return runTyped[BookingSearchData](ctx, n.client, "booking.search", input, opts...)
}
