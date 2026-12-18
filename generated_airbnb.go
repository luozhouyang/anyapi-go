// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AirbnbSearchInput is the request body for Airbnb Search (airbnb.search).
type AirbnbSearchInput struct {
	// Adults: Number of adult guests (e.g. 2).
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CheckIn: Check-in date in YYYY-MM-DD format (e.g. 2026-07-01).
	CheckIn *string `json:"checkIn,omitempty"`
	// CheckOut: Check-out date in YYYY-MM-DD format (e.g. 2026-07-05).
	CheckOut *string `json:"checkOut,omitempty"`
	// Children: Number of child guests (e.g. 1).
	Children *int64 `json:"children,omitempty"`
	// Currency: Currency code for prices (e.g. EUR).
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Infants: Number of infant guests (e.g. 1).
	Infants *int64 `json:"infants,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Location to search listings in (e.g. London).
	Location string `json:"location"`
	// MinBathrooms: Minimum number of bathrooms (e.g. 2).
	MinBathrooms *int64 `json:"minBathrooms,omitempty"`
	// MinBedrooms: Minimum number of bedrooms (e.g. 2).
	MinBedrooms *int64 `json:"minBedrooms,omitempty"`
	// MinBeds: Minimum number of beds (e.g. 2).
	MinBeds *int64 `json:"minBeds,omitempty"`
	// Pets: Number of pets; only pet-friendly listings are returned when set (e.g. 1).
	Pets *int64 `json:"pets,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PriceMax: Maximum search price in the selected currency (e.g. 300).
	PriceMax *int64 `json:"priceMax,omitempty"`
	// PriceMin: Minimum search price in the selected currency (e.g. 50).
	PriceMin *int64 `json:"priceMin,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AirbnbSearchData is the data payload for Airbnb Search (airbnb.search).
type AirbnbSearchData struct {
	// Items: Listing records: name, total-stay price label, rating, location, host info, and availability details. Populated whenever the provider has data for the entity.
	Items []AirbnbSearchItem `json:"items"`
}

// AirbnbSearchItem is a generated object type.
type AirbnbSearchItem struct {
	// Description: Listing description written by the host.
	Description *string `json:"description,omitempty"`
	// HostAvatarURL: Host profile photo URL.
	HostAvatarURL *string `json:"hostAvatarUrl,omitempty"`
	// HostID: Airbnb host identifier.
	HostID   *string `json:"hostId,omitempty"`
	HostName *string `json:"hostName,omitempty"`
	// HostRating: Average rating across the host other listings (0-5).
	HostRating *float64 `json:"hostRating,omitempty"`
	// HostReviewsCount: Number of reviews across the host other listings.
	HostReviewsCount *int64 `json:"hostReviewsCount,omitempty"`
	// HostVerified: Whether Airbnb has verified the host identity.
	HostVerified *bool `json:"hostVerified,omitempty"`
	// ID: Airbnb listing identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: Listing photos.
	Images      []AirbnbSearchItemImage `json:"images,omitempty"`
	IsAvailable *bool                   `json:"isAvailable,omitempty"`
	IsSuperhost *bool                   `json:"isSuperhost,omitempty"`
	Latitude    *float64                `json:"latitude,omitempty"`
	// Location: Location subtitle.
	Location       *string  `json:"location,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
	PersonCapacity *int64   `json:"personCapacity,omitempty"`
	// Price: Total-stay price label returned by Airbnb (e.g. $3,149 total).
	Price        *string `json:"price,omitempty"`
	PropertyType *string `json:"propertyType,omitempty"`
	// Rating: Guest satisfaction rating (0-5).
	Rating *float64 `json:"rating,omitempty"`
	// RatingAccuracy: Accuracy sub-rating (0-5).
	RatingAccuracy *float64 `json:"ratingAccuracy,omitempty"`
	// RatingCheckin: Check-in sub-rating (0-5).
	RatingCheckin *float64 `json:"ratingCheckin,omitempty"`
	// RatingCleanliness: Cleanliness sub-rating (0-5).
	RatingCleanliness *float64 `json:"ratingCleanliness,omitempty"`
	// RatingCommunication: Communication sub-rating (0-5).
	RatingCommunication *float64 `json:"ratingCommunication,omitempty"`
	// RatingLocation: Location sub-rating (0-5).
	RatingLocation *float64 `json:"ratingLocation,omitempty"`
	// RatingValue: Value sub-rating (0-5).
	RatingValue  *float64 `json:"ratingValue,omitempty"`
	ReviewsCount *int64   `json:"reviewsCount,omitempty"`
	RoomType     *string  `json:"roomType,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// AirbnbSearchItemImage is a generated object type.
type AirbnbSearchItemImage struct {
	// Caption: Photo caption.
	Caption *string `json:"caption,omitempty"`
	// URL: Photo URL.
	URL *string `json:"url,omitempty"`
}

// AirbnbNamespace exposes typed methods for the airbnb platform.
type AirbnbNamespace struct {
	client *Client
}

// Search calls Airbnb Search (slug "airbnb.search").
//
// Search Airbnb listings by location and dates with optional price, beds/bedrooms/bathrooms, and guest-party filters and get results (name, total-stay price label, rating, host) as normalized JSON.
func (n *AirbnbNamespace) Search(ctx context.Context, input AirbnbSearchInput, opts ...RequestOption) (*RunResult[AirbnbSearchData], error) {
	return runTyped[AirbnbSearchData](ctx, n.client, "airbnb.search", input, opts...)
}
