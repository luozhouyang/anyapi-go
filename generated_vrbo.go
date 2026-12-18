// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// VrboListingInput is the request body for Vrbo Listing (vrbo.listing).
type VrboListingInput struct {
	// Adults: Number of adult guests to price for (1-20, default 2).
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CheckIn: Check-in date to price and check availability for, in YYYY-MM-DD format (e.g. 2027-01-15). Today or later. Without dates, a 3-night stay about a month ahead is priced; the dates used are in stay.
	CheckIn *string `json:"checkIn,omitempty"`
	// CheckOut: Check-out date in YYYY-MM-DD format (e.g. 2027-01-18). After the check-in date. With a check-in date alone, the stay is 3 nights.
	CheckOut *string `json:"checkOut,omitempty"`
	// ChildrenAges: Age of each child guest, one entry per child (e.g. [5, 8] for two children aged 5 and 8). Omit it when no children are staying.
	ChildrenAges []int64 `json:"childrenAges,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PropertyID: Vrbo property ID: the id vrbo.search returns for a listing (e.g. 69764328).
	PropertyID string `json:"propertyId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// VrboListingData is the data payload for Vrbo Listing (vrbo.listing).
type VrboListingData struct {
	// Address: Where the property is. Vrbo shows the area, not the street.
	Address *VrboListingDataAddress `json:"address,omitempty"`
	// Amenities: Amenities grouped as Vrbo groups them (Essentials, Kitchen, Outdoor...). Populated whenever the provider has data for the entity.
	Amenities []VrboListingAmenitie `json:"amenities,omitempty"`
	// AvailabilityMessage: Vrbo's reason when it cannot be booked for the stay (e.g. the dates are taken, or too many guests); null when it can.
	AvailabilityMessage *string `json:"availabilityMessage,omitempty"`
	// Available: Whether the property can be booked for the stay.
	Available *bool `json:"available,omitempty"`
	// Bathrooms: Number of bathrooms, or null when the listing does not say (a 3+ shows as 3).
	Bathrooms *float64 `json:"bathrooms,omitempty"`
	// Bedrooms: Number of bedrooms, or null when the listing does not say.
	Bedrooms *int64 `json:"bedrooms,omitempty"`
	// Beds: Number of beds, or null when the listing does not say.
	Beds *int64 `json:"beds,omitempty"`
	// Description: Full listing description written by the host. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// FeesNote: Vrbo's note on what prices include.
	FeesNote *string `json:"feesNote,omitempty"`
	// HouseRules: House rules: check-in and check-out times, minimum age, children, events, pets, smoking and the host's own rules.
	HouseRules []VrboListingHouseRule `json:"houseRules,omitempty"`
	// ID: Vrbo property ID, the id vrbo.search returns.
	ID string `json:"id"`
	// Images: Every listing photo, in Vrbo's order. Populated whenever the provider has data for the entity.
	Images []VrboListingImage `json:"images,omitempty"`
	// ImportantInfo: Important information the host and Vrbo publish: fees, deposits, safety features, registration numbers.
	ImportantInfo []VrboListingImportantInfo `json:"importantInfo,omitempty"`
	// Latitude: Latitude of the property. Populated whenever the provider has data for the entity.
	Latitude *float64 `json:"latitude,omitempty"`
	// ListingID: Vrbo's public listing number, the one in the listing link (e.g. 2394927 or 249998ha).
	ListingID *string `json:"listingId,omitempty"`
	// Longitude: Longitude of the property. Populated whenever the provider has data for the entity.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: Listing title.
	Name string `json:"name"`
	// PropertyType: Property type (e.g. House, Condo), when Vrbo states it.
	PropertyType *string `json:"propertyType,omitempty"`
	// Rating: Average guest rating on ratingScale (Vrbo rates out of 10), or null when the property has no reviews.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCategories: Average score per rating category (Cleanliness, Check-in, Communication, Location, Listing accuracy), on ratingScale.
	RatingCategories []VrboListingRatingCategorie `json:"ratingCategories,omitempty"`
	// RatingLabel: Vrbo's word for the rating (e.g. Exceptional, Wonderful).
	RatingLabel *string `json:"ratingLabel,omitempty"`
	// RatingScale: Top of the rating scale, 10 on Vrbo.
	RatingScale *float64 `json:"ratingScale,omitempty"`
	// Reviews: Up to 10 of the latest guest reviews; reviewsCount has the total.
	Reviews []VrboListingReview `json:"reviews,omitempty"`
	// ReviewsCount: Total number of guest reviews.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Sleeps: Most guests the property sleeps. Populated whenever the provider has data for the entity.
	Sleeps *int64 `json:"sleeps,omitempty"`
	// SpaceOverview: Vrbo's summary chips for the space, as shown (e.g. 4 bedrooms, 3+ bathrooms, Sleeps 10); keeps a 3+ that bathrooms reads as 3. Some listings separate the chips with a lone • entry.
	SpaceOverview []string `json:"spaceOverview,omitempty"`
	// Stay: The stay that availability and prices were checked for. When no dates were sent, Vrbo picks them.
	Stay *VrboListingDataStay `json:"stay,omitempty"`
	// Tagline: Short tagline under the title, when Vrbo shows one.
	Tagline *string `json:"tagline,omitempty"`
	// Units: Bookable units with their price for the stay; empty when the property cannot be booked for it.
	Units []VrboListingUnit `json:"units,omitempty"`
	// URL: Link to the listing on Vrbo.
	URL string `json:"url"`
}

// VrboListingDataAddress is a generated object type.
//
// Where the property is. Vrbo shows the area, not the street.
type VrboListingDataAddress struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// CountryCodeIso3: Three-letter ISO 3166 country code (e.g. USA, PRT).
	CountryCodeIso3 *string `json:"countryCodeIso3,omitempty"`
	// Line: Address line as Vrbo shows it (e.g. South Lake Tahoe, CA).
	Line *string `json:"line,omitempty"`
	// ParentRegion: Wider area Vrbo files the property under.
	ParentRegion *string `json:"parentRegion,omitempty"`
	// Region: State, province or region.
	Region *string `json:"region,omitempty"`
}

// VrboListingAmenitie is a generated object type.
type VrboListingAmenitie struct {
	// Group: Group name.
	Group string `json:"group"`
	// Items: Amenities in this group.
	Items []string `json:"items,omitempty"`
}

// VrboListingHouseRule is a generated object type.
type VrboListingHouseRule struct {
	// Blocks: Blocks of the section, each with an optional heading.
	Blocks []VrboListingHouseRuleBlock `json:"blocks,omitempty"`
	// Title: Section title.
	Title *string `json:"title,omitempty"`
}

// VrboListingHouseRuleBlock is a generated object type.
type VrboListingHouseRuleBlock struct {
	// Heading: Block heading (e.g. Pets), or null.
	Heading *string `json:"heading,omitempty"`
	// Lines: Lines of the block.
	Lines []string `json:"lines,omitempty"`
}

// VrboListingImage is a generated object type.
type VrboListingImage struct {
	// Caption: Photo caption (e.g. Exterior, Kitchen).
	Caption *string `json:"caption,omitempty"`
	// URL: Photo URL.
	URL string `json:"url"`
}

// VrboListingImportantInfo is a generated object type.
type VrboListingImportantInfo struct {
	// Blocks: Blocks of the section, each with an optional heading.
	Blocks []VrboListingImportantInfoBlock `json:"blocks,omitempty"`
	// Title: Section title.
	Title *string `json:"title,omitempty"`
}

// VrboListingImportantInfoBlock is a generated object type.
type VrboListingImportantInfoBlock struct {
	// Heading: Block heading (e.g. Pets), or null.
	Heading *string `json:"heading,omitempty"`
	// Lines: Lines of the block.
	Lines []string `json:"lines,omitempty"`
}

// VrboListingRatingCategorie is a generated object type.
type VrboListingRatingCategorie struct {
	// Label: Category name.
	Label string `json:"label"`
	// Score: Average score in this category.
	Score *float64 `json:"score,omitempty"`
}

// VrboListingReview is a generated object type.
type VrboListingReview struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Highlights: What the guest liked or disliked, as Vrbo summarizes it.
	Highlights []string `json:"highlights,omitempty"`
	// ID: Review ID.
	ID string `json:"id"`
	// IsVerified: Whether Vrbo marks the review as from a verified stay.
	IsVerified *bool `json:"isVerified,omitempty"`
	// Language: Language of the review as a locale code (e.g. en_US).
	Language *string `json:"language,omitempty"`
	// Rating: Guest's score on ratingScale.
	Rating *float64 `json:"rating,omitempty"`
	// RatingLabel: Vrbo's word for the score (e.g. Excellent).
	RatingLabel *string `json:"ratingLabel,omitempty"`
	// RatingScale: Top of the score scale, 10 on Vrbo.
	RatingScale *float64 `json:"ratingScale,omitempty"`
	// Stay: Stay the review is about, as Vrbo states it (e.g. Stayed 4 nights in Oct 2026).
	Stay *string `json:"stay,omitempty"`
	// Text: Review text.
	Text *string `json:"text,omitempty"`
	// Title: Review title, when the guest wrote one.
	Title *string `json:"title,omitempty"`
}

// VrboListingDataStay is a generated object type.
//
// The stay that availability and prices were checked for. When no dates were sent, Vrbo picks them.
type VrboListingDataStay struct {
	// Adults: Number of adult guests.
	Adults *int64 `json:"adults,omitempty"`
	// CheckIn: Check-in date, YYYY-MM-DD.
	CheckIn *string `json:"checkIn,omitempty"`
	// CheckOut: Check-out date, YYYY-MM-DD.
	CheckOut *string `json:"checkOut,omitempty"`
	// ChildrenAges: Age of each child guest; empty when none.
	ChildrenAges []int64 `json:"childrenAges,omitempty"`
}

// VrboListingUnit is a generated object type.
type VrboListingUnit struct {
	// Features: Unit features (e.g. Sleeps 6).
	Features []string `json:"features,omitempty"`
	// ID: Unit ID.
	ID string `json:"id"`
	// Name: Unit name.
	Name *string `json:"name,omitempty"`
	// RatePlans: Prices offered for the unit for the stay, fees included.
	RatePlans []VrboListingUnitRatePlan `json:"ratePlans,omitempty"`
}

// VrboListingUnitRatePlan is a generated object type.
type VrboListingUnitRatePlan struct {
	// Currency: ISO 4217 currency code of the prices.
	Currency *string `json:"currency,omitempty"`
	// PricePerNight: Average price per night, fees included, in currency.
	PricePerNight *float64 `json:"pricePerNight,omitempty"`
	// TotalPrice: Total price for the stay, fees included, in currency.
	TotalPrice *float64 `json:"totalPrice,omitempty"`
	// TotalPriceText: Total price as Vrbo displays it (e.g. $2,630).
	TotalPriceText *string `json:"totalPriceText,omitempty"`
}

// VrboSearchInput is the request body for Vrbo Search (vrbo.search).
type VrboSearchInput struct {
	// Adults: Number of adult guests (e.g. 2).
	Adults *int64 `json:"adults,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CheckIn: Check-in date in YYYY-MM-DD format (e.g. 2027-01-15). Today or later.
	CheckIn string `json:"checkIn"`
	// CheckOut: Check-out date in YYYY-MM-DD format (e.g. 2027-01-18). After the check-in date.
	CheckOut string `json:"checkOut"`
	// ChildrenAges: Age of each child guest, one entry per child (e.g. [5, 8] for two children aged 5 and 8). Omit it when no children are staying.
	ChildrenAges []int64 `json:"childrenAges,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of listings to return (1-50, default 50). The price is the same whatever the limit.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Destination to search rentals in: a city, region or area (e.g. Lake Tahoe, Lisbon, Outer Banks, North Carolina).
	Location string `json:"location"`
	// MinBathrooms: Minimum number of bathrooms (e.g. 2).
	MinBathrooms *int64 `json:"minBathrooms,omitempty"`
	// MinBedrooms: Minimum number of bedrooms (e.g. 3).
	MinBedrooms *int64 `json:"minBedrooms,omitempty"`
	// MinBeds: Minimum number of beds (e.g. 4).
	MinBeds *int64 `json:"minBeds,omitempty"`
	// Offset: Number of listings to skip, for paging: send offset 20 with limit 20 for the second page.
	Offset *int64 `json:"offset,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PriceMax: Maximum price in the currency results are priced in (each listing's currency), per night or for the whole stay as priceType says (e.g. 400). With a price filter, only listings Vrbo prices for your dates are returned.
	PriceMax *int64 `json:"priceMax,omitempty"`
	// PriceMin: Minimum price in the currency results are priced in (each listing's currency), per night or for the whole stay as priceType says (e.g. 100).
	PriceMin *int64 `json:"priceMin,omitempty"`
	// PriceType: Whether priceMin and priceMax are a nightly price (default) or the total for the stay.
	PriceType *string `json:"priceType,omitempty"`
	// Sort: Result order: recommended (Vrbo's default), price_low_to_high, price_high_to_low, review (highest rated first) or review_count (most reviewed first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// VrboSearchData is the data payload for Vrbo Search (vrbo.search).
type VrboSearchData struct {
	// Items: Vrbo listings priced for the requested dates and guests, in Vrbo's order. A listing Vrbo shows without a price for the dates is left out. Populated whenever the provider has data for the entity.
	Items []VrboSearchItem `json:"items"`
}

// VrboSearchItem is a generated object type.
type VrboSearchItem struct {
	// Bedrooms: Number of bedrooms. Populated whenever the provider has data for the entity.
	Bedrooms *int64 `json:"bedrooms,omitempty"`
	// Beds: Number of beds. Populated whenever the provider has data for the entity.
	Beds *int64 `json:"beds,omitempty"`
	// Currency: ISO 4217 currency code of the prices (e.g. USD). Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// FeesNote: Vrbo's note on what the price includes (e.g. All fees included).
	FeesNote *string `json:"feesNote,omitempty"`
	// ID: Vrbo property ID.
	ID string `json:"id"`
	// Images: Listing photo URLs. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// Name: Listing name. Vrbo often shows a generic name such as "Condo in Kings Beach".
	Name string `json:"name"`
	// Nights: Number of nights the total price covers.
	Nights *int64 `json:"nights,omitempty"`
	// OriginalPricePerNight: Nightly price before Vrbo's discount, or null when the listing is not discounted.
	OriginalPricePerNight *float64 `json:"originalPricePerNight,omitempty"`
	// Overview: Vrbo's one-line summary of the listing (e.g. "3 bedrooms · 6 beds · Free cancellation until Dec 16"). Populated whenever the provider has data for the entity.
	Overview *string `json:"overview,omitempty"`
	// PricePerNight: Nightly price for the requested dates and guests, in currency. Populated whenever the provider has data for the entity.
	PricePerNight *float64 `json:"pricePerNight,omitempty"`
	// PropertyType: Property type (e.g. Condo, House), or null when Vrbo does not state it in search results.
	PropertyType *string `json:"propertyType,omitempty"`
	// Rating: Average guest rating out of 10, or null when the listing has no rating. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// RatingLabel: Vrbo's word for the rating (e.g. Exceptional, Wonderful).
	RatingLabel *string `json:"ratingLabel,omitempty"`
	// ReviewsCount: Number of guest reviews, or null when Vrbo does not show a count.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// TotalPrice: Total price for the whole stay, in currency. Populated whenever the provider has data for the entity.
	TotalPrice *float64 `json:"totalPrice,omitempty"`
	// URL: Vrbo listing URL.
	URL string `json:"url"`
}

// VrboNamespace exposes typed methods for the vrbo platform.
type VrboNamespace struct {
	client *Client
}

// Listing calls Vrbo Listing (slug "vrbo.listing").
//
// Get one Vrbo vacation rental by its property ID: name, link, address, coordinates, bedrooms, bathrooms, beds and guest capacity, guest rating with category scores and review count, amenities by group, full description, house rules, important information, availability and price for your dates (total and average per night, fees included), every photo with its caption and the latest guest reviews, as normalized JSON. Takes the id vrbo.search returns.
func (n *VrboNamespace) Listing(ctx context.Context, input VrboListingInput, opts ...RequestOption) (*RunResult[VrboListingData], error) {
	return runTyped[VrboListingData](ctx, n.client, "vrbo.listing", input, opts...)
}

// Search calls Vrbo Search (slug "vrbo.search").
//
// Search Vrbo vacation rentals by destination and dates, with guest, bedroom, bed, bathroom and price filters, and get up to 50 listings per call: Vrbo property ID and link, name, summary line, property type, bedrooms, beds, guest rating and review count, nightly and total stay price with the original nightly price before any discount, and photos as normalized JSON. Page with offset; the price is the same whatever the limit.
func (n *VrboNamespace) Search(ctx context.Context, input VrboSearchInput, opts ...RequestOption) (*RunResult[VrboSearchData], error) {
	return runTyped[VrboSearchData](ctx, n.client, "vrbo.search", input, opts...)
}
