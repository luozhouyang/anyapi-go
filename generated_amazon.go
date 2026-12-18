// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AmazonAsinsInput is the request body for Amazon Products by ASIN (amazon.asins).
type AmazonAsinsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AmazonDomain: Amazon marketplace domain to fetch products from (e.g. amazon.com, amazon.de, amazon.co.uk).
	AmazonDomain *string `json:"amazonDomain,omitempty"`
	// ASINs: Up to 10 Amazon ASINs to look up (e.g. ["B0CHX1W1XY", "B09G9FPHY6"]).
	ASINs []string `json:"asins"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-10, default 10). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AmazonAsinsData is the data payload for Amazon Products by ASIN (amazon.asins).
type AmazonAsinsData struct {
	// Items: Product records: ASIN, title, brand, price, ratings, images, and attributes. Populated whenever the provider has data for the entity.
	Items []AmazonAsinsItem `json:"items"`
}

// AmazonAsinsItem is a generated object type.
type AmazonAsinsItem struct {
	// ASIN: Amazon Standard Identification Number. Populated whenever the provider has data for the entity.
	ASIN string `json:"asin"`
	// Attributes: Product detail attributes as name/value pairs (dimensions, weight, model, and similar).
	Attributes []AmazonAsinsItemAttribute `json:"attributes,omitempty"`
	// Brand: Populated whenever the provider has data for the entity.
	Brand     *string `json:"brand,omitempty"`
	Condition *string `json:"condition,omitempty"`
	Currency  *string `json:"currency,omitempty"`
	// Features: Bullet-point feature list from the listing.
	Features []string `json:"features,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: High-resolution product image URLs.
	Images  []string `json:"images,omitempty"`
	InStock *bool    `json:"inStock,omitempty"`
	// Price: Buy-box price; 0 when no offer is available.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, 0-5.
	Rating       *float64 `json:"rating,omitempty"`
	ReviewsCount *int64   `json:"reviewsCount,omitempty"`
	SellerName   *string  `json:"sellerName,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VariantASINs: ASINs of the other variations of this product.
	VariantASINs []string `json:"variantAsins,omitempty"`
}

// AmazonAsinsItemAttribute is a generated object type.
type AmazonAsinsItemAttribute struct {
	// Name: Attribute name.
	Name *string `json:"name,omitempty"`
	// Value: Attribute value.
	Value *string `json:"value,omitempty"`
}

// AmazonBestsellersInput is the request body for Amazon Bestsellers (amazon.bestsellers).
type AmazonBestsellersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `offersCount` or `categoryName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Amazon Best Sellers category URL (e.g. https://www.amazon.com/Best-Sellers-Electronics/zgbs/electronics).
	URL string `json:"url"`
}

// AmazonBestsellersData is the data payload for Amazon Bestsellers (amazon.bestsellers).
type AmazonBestsellersData struct {
	// Items: Best-seller product records ordered by category rank. Populated whenever the provider has data for the entity.
	Items []AmazonBestsellersItem `json:"items"`
}

// AmazonBestsellersItem is a generated object type.
type AmazonBestsellersItem struct {
	// ASIN: Amazon Standard Identification Number. Populated whenever the provider has data for the entity.
	ASIN string `json:"asin"`
	// CategoryName: Best Sellers category name the product ranks in, or null when the serving source does not publish it.
	CategoryName *string `json:"categoryName,omitempty"`
	// Currency: Price currency symbol or code, e.g. "$".
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// OffersCount: Number of available offers, or null when the serving source does not publish it.
	OffersCount *int64 `json:"offersCount,omitempty"`
	// Price: Listed price; 0 when no offer is available.
	Price *float64 `json:"price,omitempty"`
	// Rank: Best-seller rank within the category (1 = top).
	Rank *int64 `json:"rank,omitempty"`
	// Rating: Average star rating, 0-5; 0 when unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews; 0 when none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical product detail page URL (tracking query params stripped). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// AmazonDealsInput is the request body for Amazon Deals (amazon.deals).
type AmazonDealsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Amazon marketplace to read, as its domain (e.g. amazon.co.uk); omit it for amazon.com.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `badge`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a deal that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AmazonDealsData is the data payload for Amazon Deals (amazon.deals).
type AmazonDealsData struct {
	// Items: Today's deals in Amazon's order. Populated whenever the provider has data for the entity.
	Items []AmazonDealsItem `json:"items"`
}

// AmazonDealsItem is a generated object type.
type AmazonDealsItem struct {
	// ASIN: Amazon Standard Identification Number; pass it to the Amazon Products by ASIN or Amazon Offers SKUs. Populated whenever the provider has data for the entity.
	ASIN string `json:"asin"`
	// Badge: Deal badge text as Amazon prints it, e.g. "Limited time deal", or null when not shown.
	Badge *string `json:"badge,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when not reported.
	Currency *string `json:"currency,omitempty"`
	// DealType: Deal kind as Amazon names it, e.g. "BEST_DEAL" or "LIGHTNING_DEAL", or null when not reported.
	DealType *string `json:"dealType,omitempty"`
	// DiscountPercent: Discount off the list price in percent, e.g. 31, or null when not reported.
	DiscountPercent *float64 `json:"discountPercent,omitempty"`
	// Image: Primary product image URL, or null when the deal has none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// InStock: True when the product can be bought now, or null when not reported.
	InStock *bool `json:"inStock,omitempty"`
	// ListPrice: Price before the deal, or null when not shown. Populated whenever the provider has data for the entity.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Position: 1-based position of the deal in the feed.
	Position int64 `json:"position"`
	// Price: Deal price as a numeric amount, or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Product detail page URL with tracking removed, or null when not reported.
	URL *string `json:"url,omitempty"`
}

// AmazonOffersInput is the request body for Amazon Offers (amazon.offers).
type AmazonOffersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of the other sellers' offers, about 10 a page; page 1 also carries the Buy Box. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: Amazon product ASIN (e.g. B006MIWDCC) or a product link on one of the marketplaces listed under region, such as https://www.amazon.co.uk/dp/<ASIN>, with the ASIN after /dp/, /gp/product/ or /product-reviews/. A link without an ASIN, such as a search results page (/s?k=...), or a link to another site or marketplace is refused as invalid input, with no charge.
	Product string `json:"product"`
	// Region: Amazon marketplace the product ASIN belongs to (e.g. amazon.co.uk); a product URL sets it from its own domain.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `sellerId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a offer that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AmazonOffersData is the data payload for Amazon Offers (amazon.offers).
type AmazonOffersData struct {
	// BuyBox: The offer Amazon features on the product page (the Buy Box), with the same fields as an item; every field is null when Amazon features none. Populated whenever the provider has data for the entity.
	BuyBox *AmazonOffersDataBuyBox `json:"buyBox,omitempty"`
	// Items: The other sellers' offers on the requested page, in Amazon's order; the Buy Box offer is in buyBox. Populated whenever the provider has data for the entity.
	Items []AmazonOffersItem `json:"items"`
	// TotalResults: Total offers Amazon lists for the product across every page, the Buy Box included, or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// AmazonOffersDataBuyBox is a generated object type.
//
// The offer Amazon features on the product page (the Buy Box), with the same fields as an item; every field is null when Amazon features none. Populated whenever the provider has data for the entity.
type AmazonOffersDataBuyBox struct {
	// Condition: Item condition as Amazon names it, e.g. "New" or "Used - Like New", or null when not reported. Populated whenever the provider has data for the entity.
	Condition *string `json:"condition,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when not reported. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Delivery: Delivery estimate as Amazon prints it, e.g. "Thursday, October 29" or a full "FREE delivery ..." line, or null when not shown. Populated whenever the provider has data for the entity.
	Delivery *string `json:"delivery,omitempty"`
	// FreeDelivery: True when delivery is free, or null when not reported.
	FreeDelivery *bool `json:"freeDelivery,omitempty"`
	// FulfilledByAmazon: True when Amazon ships the order for the seller, or null when not reported.
	FulfilledByAmazon *bool `json:"fulfilledByAmazon,omitempty"`
	// IsPrime: True when the offer is Prime eligible. Populated whenever the provider has data for the entity.
	IsPrime *bool `json:"isPrime,omitempty"`
	// Price: Buy Box price as a numeric amount, or null when Amazon features no offer.
	Price *float64 `json:"price,omitempty"`
	// SellerFeedbackPercent: Seller's positive feedback percentage, or null when not reported.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerID: Amazon seller ID of the seller making the offer; pass it to the Amazon Seller SKU. Null when not reported.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerName: Name of the seller making the offer, or null when Amazon does not name it. Populated whenever the provider has data for the entity.
	SellerName *string `json:"sellerName,omitempty"`
	// SellerRating: Seller's star rating, 0-5, or null when not reported.
	SellerRating *float64 `json:"sellerRating,omitempty"`
	// SellerRatingCount: Number of ratings behind the seller's star rating, or null when not reported.
	SellerRatingCount *int64 `json:"sellerRatingCount,omitempty"`
	// ShipsFrom: Who ships the order, e.g. "Amazon", or null when not reported.
	ShipsFrom *string `json:"shipsFrom,omitempty"`
}

// AmazonOffersItem is a generated object type.
type AmazonOffersItem struct {
	// Condition: Item condition as Amazon names it, e.g. "New" or "Used - Like New", or null when not reported. Populated whenever the provider has data for the entity.
	Condition *string `json:"condition,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when not reported. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Delivery: Delivery estimate as Amazon prints it, e.g. "Thursday, October 29" or a full "FREE delivery ..." line, or null when not shown. Populated whenever the provider has data for the entity.
	Delivery *string `json:"delivery,omitempty"`
	// FreeDelivery: True when delivery is free, or null when not reported.
	FreeDelivery *bool `json:"freeDelivery,omitempty"`
	// FulfilledByAmazon: True when Amazon ships the order for the seller, or null when not reported.
	FulfilledByAmazon *bool `json:"fulfilledByAmazon,omitempty"`
	// IsPrime: True when the offer is Prime eligible. Populated whenever the provider has data for the entity.
	IsPrime *bool `json:"isPrime,omitempty"`
	// Price: Offer price as a numeric amount. Populated whenever the provider has data for the entity.
	Price float64 `json:"price"`
	// SellerFeedbackPercent: Seller's positive feedback percentage, or null when not reported.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerID: Amazon seller ID of the seller making the offer; pass it to the Amazon Seller SKU. Null when not reported.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerName: Name of the seller making the offer, or null when Amazon does not name it. Populated whenever the provider has data for the entity.
	SellerName *string `json:"sellerName,omitempty"`
	// SellerRating: Seller's star rating, 0-5, or null when not reported.
	SellerRating *float64 `json:"sellerRating,omitempty"`
	// SellerRatingCount: Number of ratings behind the seller's star rating, or null when not reported.
	SellerRatingCount *int64 `json:"sellerRatingCount,omitempty"`
	// ShipsFrom: Who ships the order, e.g. "Amazon", or null when not reported.
	ShipsFrom *string `json:"shipsFrom,omitempty"`
}

// AmazonProductInput is the request body for Amazon Product (amazon.product).
type AmazonProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `category` or `condition`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Amazon product URL (e.g. https://www.amazon.com/dp/B0CX23V2ZK). A /dp/ or /gp/product/ link whose product id (ASIN) is shorter than 10 characters names no product and is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// AmazonProductData is the data payload for Amazon Product (amazon.product).
type AmazonProductData struct {
	// Items: Product detail records (one per requested product URL). Populated whenever the provider has data for the entity.
	Items []AmazonProductItem `json:"items"`
}

// AmazonProductItem is a generated object type.
type AmazonProductItem struct {
	// ASIN: Amazon Standard Identification Number. Populated whenever the provider has data for the entity.
	ASIN string `json:"asin"`
	// Brand: Manufacturer or brand name. Populated whenever the provider has data for the entity.
	Brand *string `json:"brand,omitempty"`
	// Category: Category breadcrumb path, e.g. "Health & Household > Household Supplies".
	Category *string `json:"category,omitempty"`
	// Condition: Item condition, e.g. "New"; empty when not reported.
	Condition *string `json:"condition,omitempty"`
	// Currency: Price currency symbol or code, e.g. "$".
	Currency *string `json:"currency,omitempty"`
	// Description: Product description text; empty when the listing has none.
	Description *string `json:"description,omitempty"`
	// Features: Bullet-point feature list from the listing.
	Features []string `json:"features,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: High-resolution product image URLs.
	Images []string `json:"images,omitempty"`
	// InStock: True when the product is purchasable.
	InStock *bool `json:"inStock,omitempty"`
	// Price: Current buy-box price as a numeric amount; 0 when the listing has no buyable price (out of stock).
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer star rating, 0-5; 0 when unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Total number of customer reviews; 0 when none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerName: Name of the seller fulfilling the buy box.
	SellerName *string `json:"sellerName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical product detail page URL (tracking query params stripped). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VariantASINs: ASINs of the other variations of this product, or null when the serving source does not publish them.
	VariantASINs []string `json:"variantAsins,omitempty"`
}

// AmazonReviewsInput is the request body for Amazon Reviews (amazon.reviews).
type AmazonReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// EndDate: Only return reviews on or before this date, inclusive, in YYYY-MM-DD format (e.g. 2026-06-30).
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Only return reviews whose title or text contains this keyword, case-insensitively (e.g. battery).
	Keyword *string `json:"keyword,omitempty"`
	// Limit: Maximum number of results to return (1-50, default 50).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: Amazon product ASIN (e.g. B07CMS5Q6P) or a product link on one of the marketplaces listed under region, such as https://www.amazon.co.uk/dp/<ASIN>, with the ASIN after /dp/, /gp/product/ or /product-reviews/. A link without an ASIN, such as a search results page (/s?k=...), or a link to another site or marketplace is refused as invalid input, with no charge.
	Product string `json:"product"`
	// Ratings: Only return reviews whose star rating is in this set (e.g. ["5", "4"] for 4 and 5 star reviews); omit for all ratings.
	Ratings []string `json:"ratings,omitempty"`
	// Region: Amazon marketplace domain the product ASIN belongs to (e.g. amazon.co.uk).
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `url`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a review that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Review sort order: most helpful first or most recent first (e.g. recent).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Only return reviews on or after this date, inclusive, in YYYY-MM-DD format (e.g. 2026-01-01).
	StartDate *string `json:"startDate,omitempty"`
	// VerifiedOnly: Set true to return only verified-purchase reviews (e.g. true).
	VerifiedOnly *bool `json:"verifiedOnly,omitempty"`
}

// AmazonReviewsData is the data payload for Amazon Reviews (amazon.reviews).
type AmazonReviewsData struct {
	// Items: Customer review records. Populated whenever the provider has data for the entity.
	Items []AmazonReviewsItem `json:"items"`
}

// AmazonReviewsItem is a generated object type.
type AmazonReviewsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. 0 when the review date is not reported in a parseable form.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of "helpful" votes the review received; 0 when none.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// Rating: Star rating the reviewer gave, 1-5; 0 when not reported.
	Rating float64 `json:"rating"`
	// Reviewer: Reviewer display name; empty when withheld.
	Reviewer *string `json:"reviewer,omitempty"`
	// Text: Full review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review headline / title; empty when the review has none.
	Title *string `json:"title,omitempty"`
	// URL: Public Amazon page for this review, when supplied by the serving lane.
	URL *string `json:"url,omitempty"`
	// VerifiedPurchase: True when Amazon marks the review a verified purchase.
	VerifiedPurchase *bool `json:"verifiedPurchase,omitempty"`
}

// AmazonSearchInput is the request body for Amazon Search (amazon.search).
type AmazonSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Amazon search or category URL. For U.S. URLs, include page to select an Amazon results page; limit caps that page. Supported keyword, category, price, brand, rating and Prime selectors and standard Amazon sort orders are preserved. Unsupported selectors are rejected.
	URL string `json:"url"`
}

// AmazonSearchData is the data payload for Amazon Search (amazon.search).
type AmazonSearchData struct {
	// Items: Matching Amazon product records. Populated whenever the provider has data for the entity.
	Items []AmazonSearchItem `json:"items"`
}

// AmazonSearchItem is a generated object type.
type AmazonSearchItem struct {
	// ASIN: Amazon Standard Identification Number; use it with the Amazon Products by ASIN SKU for full detail. Populated whenever the provider has data for the entity.
	ASIN string `json:"asin"`
	// Currency: Price currency symbol or code, e.g. "$".
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// IsSponsored: True when the result is a sponsored placement.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// ListPrice: Pre-discount list price when on sale, or null when the product is not discounted or the serving source does not publish it.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// OffersCount: Number of available offers, or null when the serving source does not publish it.
	OffersCount *int64 `json:"offersCount,omitempty"`
	// Position: 1-based position of the result on the search page.
	Position *int64 `json:"position,omitempty"`
	// Price: Current price as a numeric amount, or null when the result shows no current price (no offer, or only a secondary offer).
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when the product has none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical product detail page URL.
	URL *string `json:"url,omitempty"`
}

// AmazonSellerInput is the request body for Amazon Seller (amazon.seller).
type AmazonSellerInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Amazon marketplace to read, as its domain (e.g. amazon.co.uk); omit it for amazon.com.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `businessName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a seller that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SellerID: Amazon seller ID, the value after seller= in a seller page URL (https://www.amazon.com/sp?seller=<id>), e.g. A11V4PRB7HXYNG.
	SellerID string `json:"sellerId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AmazonSellerData is the data payload for Amazon Seller (amazon.seller).
type AmazonSellerData struct {
	// Items: Seller profile records (one per requested seller ID). Populated whenever the provider has data for the entity.
	Items []AmazonSellerItem `json:"items"`
}

// AmazonSellerItem is a generated object type.
type AmazonSellerItem struct {
	// BusinessAddress: Registered business address from the Detailed Seller Information section, or null when the seller page does not show one.
	BusinessAddress *string `json:"businessAddress,omitempty"`
	// BusinessName: Registered business name from the Detailed Seller Information section, or null when the seller page does not show one.
	BusinessName *string `json:"businessName,omitempty"`
	// FeedbackCount: Lifetime number of seller feedback ratings, or null when not reported.
	FeedbackCount *int64 `json:"feedbackCount,omitempty"`
	// FeedbackCountLast12Months: Seller feedback ratings received in the last 12 months, or null when not reported.
	FeedbackCountLast12Months *int64 `json:"feedbackCountLast12Months,omitempty"`
	// FeedbackCountLast30Days: Seller feedback ratings received in the last 30 days, or null when not reported.
	FeedbackCountLast30Days *int64 `json:"feedbackCountLast30Days,omitempty"`
	// FeedbackCountLast90Days: Seller feedback ratings received in the last 90 days, or null when not reported.
	FeedbackCountLast90Days *int64 `json:"feedbackCountLast90Days,omitempty"`
	// Name: Seller display name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PositiveFeedbackPercent: Positive feedback percentage shown at the top of the seller page (the last 12 months, or lifetime when the seller has no ratings in that window), or null when the seller has no ratings. Populated whenever the provider has data for the entity.
	PositiveFeedbackPercent *float64 `json:"positiveFeedbackPercent,omitempty"`
	// Rating: Seller star rating, 0-5, as shown at the top of the seller page, or null when the seller has no ratings. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// SellerID: Amazon seller ID. Populated whenever the provider has data for the entity.
	SellerID string `json:"sellerId"`
	// URL: Seller profile page URL (https://www.amazon.<domain>/sp?seller=<id>), or null when not reported.
	URL *string `json:"url,omitempty"`
}

// AmazonSellerProductsInput is the request body for Amazon Seller Products (amazon.seller_products).
type AmazonSellerProductsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of the seller's storefront. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Amazon marketplace to read, as its domain (e.g. amazon.co.uk); omit it for amazon.com.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `listPrice`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SellerID: Amazon seller ID, the value after seller= in a seller page URL (https://www.amazon.com/sp?seller=<id>), e.g. A11V4PRB7HXYNG.
	SellerID string `json:"sellerId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AmazonSellerProductsData is the data payload for Amazon Seller Products (amazon.seller_products).
type AmazonSellerProductsData struct {
	// Items: The seller's products on the requested page, in Amazon's storefront order. Populated whenever the provider has data for the entity.
	Items []AmazonSellerProductsItem `json:"items"`
	// TotalResults: Total products in the seller's storefront, or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// AmazonSellerProductsItem is a generated object type.
type AmazonSellerProductsItem struct {
	// ASIN: Amazon Standard Identification Number; pass it to the Amazon Products by ASIN or Amazon Offers SKUs. Populated whenever the provider has data for the entity.
	ASIN string `json:"asin"`
	// Availability: Stock note as Amazon prints it, e.g. "Only 4 left in stock - order soon.", or null when not shown.
	Availability *string `json:"availability,omitempty"`
	// BoughtPastMonth: Recent purchase volume as Amazon prints it, e.g. "100+ bought in past month", or null when not shown.
	BoughtPastMonth *string `json:"boughtPastMonth,omitempty"`
	// Coupon: Coupon text Amazon shows on the product, e.g. "5% off coupon applied", or null when there is none.
	Coupon *string `json:"coupon,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product thumbnail image URL, or null when the product has none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// InStock: True when the product can be bought now.
	InStock *bool `json:"inStock,omitempty"`
	// IsAmazonsChoice: True when the product carries the Amazon's Choice badge.
	IsAmazonsChoice *bool `json:"isAmazonsChoice,omitempty"`
	// IsBestSeller: True when the product carries the Best Seller badge.
	IsBestSeller *bool `json:"isBestSeller,omitempty"`
	// IsPrime: True when the product carries the Prime badge.
	IsPrime *bool `json:"isPrime,omitempty"`
	// IsSponsored: True when the result is a sponsored placement. Populated whenever the provider has data for the entity.
	IsSponsored *bool `json:"isSponsored"`
	// ListPrice: Pre-discount list price when on sale, or null when the product is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Position: 1-based position of the product on the page.
	Position int64 `json:"position"`
	// Price: Current price as a numeric amount, or null when the product shows no price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, 0-5, or null when the product is unrated. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer ratings, or null when the product has none. Populated whenever the provider has data for the entity.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Product detail page URL with tracking removed, or null when not reported.
	URL *string `json:"url,omitempty"`
}

// AmazonNamespace exposes typed methods for the amazon platform.
type AmazonNamespace struct {
	client *Client
}

// ASINs calls Amazon Products by ASIN (slug "amazon.asins").
//
// Look up to 10 Amazon products in one call by ASIN (title, brand, price, ratings, images, and attributes) as normalized JSON.
func (n *AmazonNamespace) ASINs(ctx context.Context, input AmazonAsinsInput, opts ...RequestOption) (*RunResult[AmazonAsinsData], error) {
	return runTyped[AmazonAsinsData](ctx, n.client, "amazon.asins", input, opts...)
}

// Bestsellers calls Amazon Bestsellers (slug "amazon.bestsellers").
//
// List the top-ranked products of any Amazon Best Sellers category (rank, title, price, and rating) in one normalized request.
func (n *AmazonNamespace) Bestsellers(ctx context.Context, input AmazonBestsellersInput, opts ...RequestOption) (*RunResult[AmazonBestsellersData], error) {
	return runTyped[AmazonBestsellersData](ctx, n.client, "amazon.bestsellers", input, opts...)
}

// Deals calls Amazon Deals (slug "amazon.deals").
//
// List today's Amazon deals for one marketplace and get ASIN, title, deal price, list price, discount, deal type, badge and image for each deal in one normalized response.
func (n *AmazonNamespace) Deals(ctx context.Context, input AmazonDealsInput, opts ...RequestOption) (*RunResult[AmazonDealsData], error) {
	return runTyped[AmazonDealsData](ctx, n.client, "amazon.deals", input, opts...)
}

// Offers calls Amazon Offers (slug "amazon.offers").
//
// List every offer for one Amazon product by ASIN or product URL, the Buy Box first and then the other sellers, and get price, condition, seller name and ID, seller rating, Prime, delivery estimate and fulfillment for each in one normalized response.
func (n *AmazonNamespace) Offers(ctx context.Context, input AmazonOffersInput, opts ...RequestOption) (*RunResult[AmazonOffersData], error) {
	return runTyped[AmazonOffersData](ctx, n.client, "amazon.offers", input, opts...)
}

// Product calls Amazon Product (slug "amazon.product").
//
// Fetch full Amazon product details (title, brand, price when in stock, images, ratings, review count, variants, and attributes) from a product URL.
func (n *AmazonNamespace) Product(ctx context.Context, input AmazonProductInput, opts ...RequestOption) (*RunResult[AmazonProductData], error) {
	return runTyped[AmazonProductData](ctx, n.client, "amazon.product", input, opts...)
}

// Reviews calls Amazon Reviews (slug "amazon.reviews").
//
// Pull customer reviews for any Amazon product by ASIN or URL: rating, title, text, date, and verified-purchase badge.
func (n *AmazonNamespace) Reviews(ctx context.Context, input AmazonReviewsInput, opts ...RequestOption) (*RunResult[AmazonReviewsData], error) {
	return runTyped[AmazonReviewsData](ctx, n.client, "amazon.reviews", input, opts...)
}

// Search calls Amazon Search (slug "amazon.search").
//
// Search Amazon products by search or category URL: title, price, rating, and image for up to 20 products per call.
func (n *AmazonNamespace) Search(ctx context.Context, input AmazonSearchInput, opts ...RequestOption) (*RunResult[AmazonSearchData], error) {
	return runTyped[AmazonSearchData](ctx, n.client, "amazon.search", input, opts...)
}

// Seller calls Amazon Seller (slug "amazon.seller").
//
// Look up one Amazon seller by seller ID and get its name, star rating, positive feedback percentage, feedback counts for the last 30 days, 90 days, 12 months and lifetime, and its registered business name and address in one normalized response.
func (n *AmazonNamespace) Seller(ctx context.Context, input AmazonSellerInput, opts ...RequestOption) (*RunResult[AmazonSellerData], error) {
	return runTyped[AmazonSellerData](ctx, n.client, "amazon.seller", input, opts...)
}

// SellerProducts calls Amazon Seller Products (slug "amazon.seller_products").
//
// List one Amazon seller's storefront by seller ID, a page at a time, and get ASIN, title, price, list price, rating, reviews count, image, coupon and sponsored, Prime, best seller and Amazon's Choice flags for each product in one normalized response.
func (n *AmazonNamespace) SellerProducts(ctx context.Context, input AmazonSellerProductsInput, opts ...RequestOption) (*RunResult[AmazonSellerProductsData], error) {
	return runTyped[AmazonSellerProductsData](ctx, n.client, "amazon.seller_products", input, opts...)
}
