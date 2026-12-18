// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// EtsyCategoryListingsInput is the request body for Etsy Category Listings (etsy.category_listings).
type EtsyCategoryListingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Category: Etsy category path, as in https://www.etsy.com/c/<category>, e.g. jewelry/necklaces.
	Category string `json:"category"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: Page of the category, from 1 (Etsy serves at most 250).
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `shopName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EtsyCategoryListingsData is the data payload for Etsy Category Listings (etsy.category_listings).
type EtsyCategoryListingsData struct {
	// Items: Listings on the category page, in Etsy's order. Populated whenever the provider has data for the entity.
	Items []EtsyCategoryListingsItem `json:"items"`
}

// EtsyCategoryListingsItem is a generated object type.
type EtsyCategoryListingsItem struct {
	// Currency: ISO currency code of the price.
	Currency *string `json:"currency,omitempty"`
	// Image: Main listing image.
	Image *string `json:"image,omitempty"`
	// IsAd: True for a paid placement.
	IsAd *bool `json:"isAd,omitempty"`
	// ListingID: Etsy listing id. Populated whenever the provider has data for the entity.
	ListingID string `json:"listingId"`
	// OriginalPrice: Price before a sale, when the listing is reduced.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price.
	Price *float64 `json:"price,omitempty"`
	// ShopID: Etsy id of the shop selling it.
	ShopID *string `json:"shopId,omitempty"`
	// ShopName: The shop's name, or null when the serving source does not report it.
	ShopName *string `json:"shopName,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EtsyProductInput is the request body for Etsy Product (etsy.product).
type EtsyProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ListingID: Etsy listing id, the number in the listing URL (https://www.etsy.com/listing/<id>/...), e.g. 1810545592. The Etsy Search and Etsy Shop Listings SKUs return it as listingId.
	ListingID string `json:"listingId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `materials`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EtsyProductData is the data payload for Etsy Product (etsy.product).
type EtsyProductData struct {
	// Items: Listing detail records (one per requested listing id). Populated whenever the provider has data for the entity.
	Items []EtsyProductItem `json:"items"`
}

// EtsyProductItem is a generated object type.
type EtsyProductItem struct {
	// Category: Etsy category trail from top level down, joined with " > ", e.g. "Jewelry > Necklaces > Monogram & Name Necklaces", or null when not reported. Populated whenever the provider has data for the entity.
	Category *string `json:"category,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Description: The seller's listing description, or null when not reported. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// FavoriteCount: Number of shoppers who favorited the listing, or null when the serving source does not report it.
	FavoriteCount *int64 `json:"favoriteCount,omitempty"`
	// Images: Listing image URLs, primary first. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// ListingID: Etsy listing id. Populated whenever the provider has data for the entity.
	ListingID string `json:"listingId"`
	// Materials: Materials the seller lists, e.g. ["14k/Yellow Gold/Pearl"], or null when the serving source does not report them.
	Materials []string `json:"materials,omitempty"`
	// Price: Current price in the listing currency (the lowest variation price when the listing shows a range), or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// QuantityAvailable: Units in stock, or null when the serving source does not report it.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// Rating: Average rating, 0-5, or null when the listing is unrated. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of reviews, or null when not reported. Populated whenever the provider has data for the entity.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// ShipFrom: Country the listing ships from as a 2-letter ISO code, e.g. "US", or null when not reported.
	ShipFrom *string `json:"shipFrom,omitempty"`
	// ShopID: Etsy id of the shop selling the listing, or null when not reported.
	ShopID *string `json:"shopId"`
	// ShopName: Name of the shop selling the listing; pass it to the Etsy Shop SKU. Null when not reported. Populated whenever the provider has data for the entity.
	ShopName *string `json:"shopName,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Etsy listing page URL with tracking query parameters removed.
	URL string `json:"url"`
	// Variations: The choices a buyer picks from, e.g. Finish and Length, each with its values. Empty when the listing has none. Populated whenever the provider has data for the entity.
	Variations []EtsyProductItemVariation `json:"variations,omitempty"`
	// Video: Listing video URL (MP4), or null when the listing has none or the serving source does not report it.
	Video *string `json:"video,omitempty"`
}

// EtsyProductItemVariation is a generated object type.
type EtsyProductItemVariation struct {
	// Name: Variation name as the seller lists it, e.g. "Length", or null when the serving source does not report it.
	Name *string `json:"name,omitempty"`
	// Values: Values a buyer can pick, as Etsy labels them, e.g. ["14 inches ($29.25)", "16 inches ($29.25)"].
	Values []string `json:"values,omitempty"`
}

// EtsySearchInput is the request body for Etsy Search (etsy.search).
type EtsySearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum listing price, in USD.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum listing price, in USD.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "cover letter template". For an Etsy /market page, pass its words: https://www.etsy.com/market/habit_tracker_2027 is the query "habit tracker 2027".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `rating`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result order: relevance (Etsy's own order, the default), newest, price_low, or price_high.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EtsySearchData is the data payload for Etsy Search (etsy.search).
type EtsySearchData struct {
	// Items: Matching Etsy listing cards for the requested page, ads included where Etsy shows them. Populated whenever the provider has data for the entity.
	Items []EtsySearchItem `json:"items"`
	// TotalResults: Total listings Etsy reports for the search, or null when the serving source does not report it.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// EtsySearchItem is a generated object type.
type EtsySearchItem struct {
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary listing image URL, or null when the listing has none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsSponsored: True when the listing is an ad Etsy placed in the results, or null when not reported.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// ListingID: Etsy listing id, the number in the listing URL (https://www.etsy.com/listing/<id>/...); pass it to the Etsy Product SKU. Populated whenever the provider has data for the entity.
	ListingID string `json:"listingId"`
	// OriginalPrice: Price before the current sale, or null when the listing is not on sale.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price in the listing currency, or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average rating of the shop selling the listing, 0-5, or null when the shop is unrated or the serving source does not report it.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of reviews of the listing, or null when the serving source does not report it.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// ShopID: Etsy's numeric shop id, or null when not reported.
	ShopID *string `json:"shopId,omitempty"`
	// ShopName: Name of the shop selling the listing; pass it to the Etsy Shop or Etsy Shop Listings SKU. Null when not reported. Populated whenever the provider has data for the entity.
	ShopName *string `json:"shopName,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Etsy listing page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EtsyShopInput is the request body for Etsy Shop (etsy.shop).
type EtsyShopInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `followers`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// ShopName: Etsy shop name, as in the shop URL (https://www.etsy.com/shop/<name>), e.g. StudioStelleHD. The Etsy Search and Etsy Product SKUs return it as shopName.
	ShopName string `json:"shopName"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EtsyShopData is the data payload for Etsy Shop (etsy.shop).
type EtsyShopData struct {
	// Items: Shop profile records (one per requested shop name). Populated whenever the provider has data for the entity.
	Items []EtsyShopItem `json:"items"`
}

// EtsyShopItem is a generated object type.
type EtsyShopItem struct {
	// Banner: Shop banner image URL, or null when the shop has none or the serving source does not report it.
	Banner *string `json:"banner,omitempty"`
	// Description: The shop's headline, or null when the serving source does not report it.
	Description *string `json:"description,omitempty"`
	// Followers: Number of shoppers following the shop, or null when the serving source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Image: Shop logo URL, or null when the serving source does not report it.
	Image *string `json:"image,omitempty"`
	// ListingCount: Number of active listings, or null when not reported. Populated whenever the provider has data for the entity.
	ListingCount *int64 `json:"listingCount,omitempty"`
	// Location: Where the shop says it is based, e.g. "Shrewsbury, United Kingdom", or null when not shown. Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// Name: Shop name as Etsy shows it. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OwnerID: Etsy user id of the shop owner, or null when the serving source does not report it.
	OwnerID *string `json:"ownerId,omitempty"`
	// Rating: Average shop rating, 0-5, or null when unrated. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of shop reviews, or null when the serving source does not report it.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SalesCount: Lifetime sales the shop shows, or null when hidden. Populated whenever the provider has data for the entity.
	SalesCount *int64 `json:"salesCount,omitempty"`
	// ShopID: Etsy's numeric shop id. Populated whenever the provider has data for the entity.
	ShopID string `json:"shopId"`
	// URL: Etsy shop page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EtsyShopListingsInput is the request body for Etsy Shop Listings (etsy.shop_listings).
type EtsyShopListingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based results page of the shop's listings. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ShopName: Etsy shop name, as in the shop URL (https://www.etsy.com/shop/<name>), e.g. StudioStelleHD. The Etsy Search and Etsy Product SKUs return it as shopName.
	ShopName string `json:"shopName"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EtsyShopListingsData is the data payload for Etsy Shop Listings (etsy.shop_listings).
type EtsyShopListingsData struct {
	// Items: The shop's active listings for the requested page, in the shop's own order. Populated whenever the provider has data for the entity.
	Items []EtsyShopListingsItem `json:"items"`
	// TotalResults: Total listings the shop has for sale, or null when not reported.
	TotalResults *int64 `json:"totalResults"`
}

// EtsyShopListingsItem is a generated object type.
type EtsyShopListingsItem struct {
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary listing image URL, or null when the listing has none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ListingID: Etsy listing id, the number in the listing URL (https://www.etsy.com/listing/<id>/...); pass it to the Etsy Product SKU. Populated whenever the provider has data for the entity.
	ListingID string `json:"listingId"`
	// OriginalPrice: Price before the current sale, or null when the listing is not on sale.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price in the listing currency, or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Etsy listing page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EtsyShopReviewsInput is the request body for Etsy Shop Reviews (etsy.shop_reviews).
type EtsyShopReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ShopName: Etsy shop name, as in the shop URL (https://www.etsy.com/shop/<name>), e.g. StudioStelleHD. Etsy Search and Etsy Product return it as shopName.
	ShopName string `json:"shopName"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EtsyShopReviewsData is the data payload for Etsy Shop Reviews (etsy.shop_reviews).
type EtsyShopReviewsData struct {
	// Items: Reviews of the shop, newest first. Populated whenever the provider has data for the entity.
	Items []EtsyShopReviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of reviews, or null when this is the last page. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// EtsyShopReviewsItem is a generated object type.
type EtsyShopReviewsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Etsy shows only the day a review was left, so this is midnight UTC of that day.
	CreatedUtc *int64 `json:"createdUtc,omitempty"`
	// ListingID: The Etsy listing the review is about.
	ListingID *string `json:"listingId,omitempty"`
	// ListingTitle: The title of that listing.
	ListingTitle *string `json:"listingTitle,omitempty"`
	// ListingURL: The listing's URL.
	ListingURL *string `json:"listingUrl,omitempty"`
	// Rating: Stars given, 1 to 5. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// ReviewID: Etsy's id of the review. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Reviewer: The reviewer's display name.
	Reviewer *string `json:"reviewer,omitempty"`
	// Text: The review text (empty for a star-only review).
	Text *string `json:"text,omitempty"`
}

// EtsyNamespace exposes typed methods for the etsy platform.
type EtsyNamespace struct {
	client *Client
}

// CategoryListings calls Etsy Category Listings (slug "etsy.category_listings").
//
// List the listings on one page of an Etsy category (for example jewelry/necklaces): each listing's id, title, link, price and sale price, currency, image, the shop selling it, and whether it is an ad.
func (n *EtsyNamespace) CategoryListings(ctx context.Context, input EtsyCategoryListingsInput, opts ...RequestOption) (*RunResult[EtsyCategoryListingsData], error) {
	return runTyped[EtsyCategoryListingsData](ctx, n.client, "etsy.category_listings", input, opts...)
}

// Product calls Etsy Product (slug "etsy.product").
//
// Look up one Etsy listing by id and get its price, images, description, rating, reviews count, shop, category, variations, stock, ship-from country, favorites and materials in one normalized response.
func (n *EtsyNamespace) Product(ctx context.Context, input EtsyProductInput, opts ...RequestOption) (*RunResult[EtsyProductData], error) {
	return runTyped[EtsyProductData](ctx, n.client, "etsy.product", input, opts...)
}

// Search calls Etsy Search (slug "etsy.search").
//
// Search Etsy listings by keyword, the same results an Etsy search or /market page shows, with optional sort, price range and page, and get title, price, original price, image, shop, shop rating and ad flag for each listing in one normalized response.
func (n *EtsyNamespace) Search(ctx context.Context, input EtsySearchInput, opts ...RequestOption) (*RunResult[EtsySearchData], error) {
	return runTyped[EtsySearchData](ctx, n.client, "etsy.search", input, opts...)
}

// Shop calls Etsy Shop (slug "etsy.shop").
//
// Look up one Etsy shop by name and get its id, location, sales, active listings, rating, reviews count, followers, description, logo and banner in one normalized response.
func (n *EtsyNamespace) Shop(ctx context.Context, input EtsyShopInput, opts ...RequestOption) (*RunResult[EtsyShopData], error) {
	return runTyped[EtsyShopData](ctx, n.client, "etsy.shop", input, opts...)
}

// ShopListings calls Etsy Shop Listings (slug "etsy.shop_listings").
//
// List one Etsy shop's active listings by shop name, a page at a time, and get title, price, original price and image for each listing in one normalized response.
func (n *EtsyNamespace) ShopListings(ctx context.Context, input EtsyShopListingsInput, opts ...RequestOption) (*RunResult[EtsyShopListingsData], error) {
	return runTyped[EtsyShopListingsData](ctx, n.client, "etsy.shop_listings", input, opts...)
}

// ShopReviews calls Etsy Shop Reviews (slug "etsy.shop_reviews").
//
// Read the reviews buyers left on one Etsy shop, by shop name, newest first: each review's stars, text, reviewer, date and the listing it is about.
func (n *EtsyNamespace) ShopReviews(ctx context.Context, input EtsyShopReviewsInput, opts ...RequestOption) (*RunResult[EtsyShopReviewsData], error) {
	return runTyped[EtsyShopReviewsData](ctx, n.client, "etsy.shop_reviews", input, opts...)
}

// IterShopReviews iterates items across pages for Etsy Shop Reviews (slug "etsy.shop_reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Read the reviews buyers left on one Etsy shop, by shop name, newest first: each review's stars, text, reviewer, date and the listing it is about.
func (n *EtsyNamespace) IterShopReviews(ctx context.Context, input EtsyShopReviewsInput, opts ...RequestOption) *Paginator[EtsyShopReviewsItem, EtsyShopReviewsData] {
	return newPaginator[EtsyShopReviewsItem, EtsyShopReviewsData](n.client, "etsy.shop_reviews", input, "items", "nextCursor", opts...)
}
