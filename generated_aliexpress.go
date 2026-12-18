// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AliexpressProductInput is the request body for AliExpress Product (aliexpress.product).
type AliexpressProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Ship-to country as a 2-letter ISO code, e.g. US or DE. It changes prices, stock and the delivery estimate.
	Country *string `json:"country,omitempty"`
	// Currency: Price currency as a 3-letter ISO code, e.g. USD or EUR.
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProductID: AliExpress product id, the number in the product URL (https://www.aliexpress.com/item/<id>.html), e.g. 3256807039224587. The AliExpress Search SKU returns it as productId.
	ProductID string `json:"productId"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `video`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AliexpressProductData is the data payload for AliExpress Product (aliexpress.product).
type AliexpressProductData struct {
	// Items: Product detail records (one per requested product id). Populated whenever the provider has data for the entity.
	Items []AliexpressProductItem `json:"items"`
}

// AliexpressProductItem is a generated object type.
type AliexpressProductItem struct {
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// DeliveryDaysMax: Most days the default shipping option takes to the requested country, or null when not reported. Populated whenever the provider has data for the entity.
	DeliveryDaysMax *int64 `json:"deliveryDaysMax,omitempty"`
	// DeliveryDaysMin: Fewest days the default shipping option takes to the requested country, or null when not reported. Populated whenever the provider has data for the entity.
	DeliveryDaysMin *int64 `json:"deliveryDaysMin,omitempty"`
	// FreeShipping: True when the default shipping option to the requested country costs nothing after AliExpress's buyer promotions, or null when the serving source does not report it.
	FreeShipping *bool `json:"freeShipping,omitempty"`
	// Images: Product image URLs, primary first. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// IsTopRatedSeller: True when AliExpress marks the store as a top-rated seller, or null when not reported. Populated whenever the provider has data for the entity.
	IsTopRatedSeller *bool `json:"isTopRatedSeller,omitempty"`
	// Options: The choices a buyer picks from, e.g. Color and Size, each with its values. Populated whenever the provider has data for the entity.
	Options []AliexpressProductItemOption `json:"options,omitempty"`
	// OriginalPrice: Price of the default variant before the current discount, or null when not shown. Populated whenever the provider has data for the entity.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price of the default variant in the requested currency (the lowest variant price when the page shows a range), or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: AliExpress product id. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// QuantityAvailable: Units in stock across all variants, or null when not reported. Populated whenever the provider has data for the entity.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ReturnPolicy: The returns promise AliExpress shows on the product, e.g. "Free returns within 90 days", or null when the serving source does not report it.
	ReturnPolicy *string `json:"returnPolicy,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when not reported. Populated whenever the provider has data for the entity.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerCountry: Country the store is registered in, as AliExpress names it, e.g. "China", or null when not reported. Populated whenever the provider has data for the entity.
	SellerCountry *string `json:"sellerCountry,omitempty"`
	// SellerFeedbackCount: Number of buyer feedback ratings the store has received, or null when not reported. Populated whenever the provider has data for the entity.
	SellerFeedbackCount *int64 `json:"sellerFeedbackCount,omitempty"`
	// SellerFeedbackPercent: Share of the store's buyer feedback that is positive, as a percentage, e.g. 95.9, or null when not reported. Populated whenever the provider has data for the entity.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerLevel: The store's AliExpress seller level code, e.g. "25-s", or null when not reported. Populated whenever the provider has data for the entity.
	SellerLevel *string `json:"sellerLevel,omitempty"`
	// SellerOpenedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the store opened on AliExpress, as midnight UTC of that date; null when not reported. Populated whenever the provider has data for the entity.
	SellerOpenedUtc *float64 `json:"sellerOpenedUtc,omitempty"`
	// SellerScore: The store's AliExpress feedback score, the points AliExpress shows beside the store, or null when not reported. Populated whenever the provider has data for the entity.
	SellerScore *int64 `json:"sellerScore,omitempty"`
	// ShipFrom: Country the default shipping option ships from, as AliExpress names it, e.g. "China", or null when not reported. Populated whenever the provider has data for the entity.
	ShipFrom *string `json:"shipFrom,omitempty"`
	// ShippingCost: Shipping cost of the default option to the requested country, in the requested currency, or null when not reported or the serving source does not report it in that currency. AliExpress applies buyer promotions to it, so sources can differ.
	ShippingCost *float64 `json:"shippingCost,omitempty"`
	// SoldCount: Units sold, read from AliExpress's rounded label, so "4,000+ sold" comes back as 4000; null when not shown.
	SoldCount *int64 `json:"soldCount,omitempty"`
	// Specifications: The seller's specifications table, one name and value per row. Populated whenever the provider has data for the entity.
	Specifications []AliexpressProductItemSpecification `json:"specifications,omitempty"`
	// StoreID: Storefront number of the store, the digits in https://www.aliexpress.com/store/<id>, or null when not reported. Populated whenever the provider has data for the entity.
	StoreID *string `json:"storeId,omitempty"`
	// StoreName: Name of the store selling the product, or null when not reported. Populated whenever the provider has data for the entity.
	StoreName *string `json:"storeName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: AliExpress product page URL with tracking query parameters removed.
	URL string `json:"url"`
	// Variants: One entry per purchasable combination of options. Populated whenever the provider has data for the entity.
	Variants []AliexpressProductItemVariant `json:"variants,omitempty"`
	// Video: Product video URL (MP4), or null when the product has none or the serving source does not report it.
	Video *string `json:"video,omitempty"`
	// WishlistCount: Number of shoppers who added the product to their wish list, or null when the serving source does not report it.
	WishlistCount *int64 `json:"wishlistCount,omitempty"`
}

// AliexpressProductItemOption is a generated object type.
type AliexpressProductItemOption struct {
	// Name: Option name as AliExpress shows it, e.g. "Color".
	Name *string `json:"name,omitempty"`
	// Values: Values a buyer can pick, e.g. ["green", "Purple"].
	Values []string `json:"values,omitempty"`
}

// AliexpressProductItemSpecification is a generated object type.
type AliexpressProductItemSpecification struct {
	// Name: Attribute name as the seller lists it, e.g. "Material".
	Name *string `json:"name,omitempty"`
	// Value: Attribute value as the seller lists it.
	Value *string `json:"value,omitempty"`
}

// AliexpressProductItemVariant is a generated object type.
type AliexpressProductItemVariant struct {
	// Attributes: The option values that make up this variant, keyed by option name, e.g. {"Color": "Purple", "Size": "XL"}, or null when the serving source does not report them.
	Attributes map[string]any `json:"attributes,omitempty"`
	// Image: Picture of this variant, or null when it has none or the serving source does not report it.
	Image *string `json:"image,omitempty"`
	// InStock: True when this variant can be bought now, or null when not reported.
	InStock *bool `json:"inStock,omitempty"`
	// OriginalPrice: Price of this variant before the current discount, or null when not reported.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price of this variant, or null when the serving source does not report it.
	Price *float64 `json:"price,omitempty"`
	// QuantityAvailable: Units of this variant in stock, or null when not reported.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// SKUID: AliExpress id of this variant.
	SKUID *string `json:"skuId,omitempty"`
}

// AliexpressReviewsInput is the request body for AliExpress Reviews (aliexpress.reviews).
type AliexpressReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of 20 reviews in AliExpress's default order. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProductID: AliExpress product id, the number in the product URL (https://www.aliexpress.com/item/<id>.html), e.g. 3256807039224587. The AliExpress Search SKU returns it as productId.
	ProductID string `json:"productId"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `helpfulVotes`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AliexpressReviewsData is the data payload for AliExpress Reviews (aliexpress.reviews).
type AliexpressReviewsData struct {
	// Items: Buyer review records for the requested page. Populated whenever the provider has data for the entity.
	Items []AliexpressReviewsItem `json:"items"`
	// Rating: Overall product score (1-5), or null when not reported. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// RatingDistribution: Number of reviews at each star rating, keyed "1" through "5". Populated whenever the provider has data for the entity.
	RatingDistribution map[string]int64 `json:"ratingDistribution,omitempty"`
	// TotalPages: Number of 20-review pages AliExpress reports for the product, or null when not reported.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalReviews: Total number of reviews for the product, or null when not reported. Populated whenever the provider has data for the entity.
	TotalReviews *int64 `json:"totalReviews,omitempty"`
}

// AliexpressReviewsItem is a generated object type.
type AliexpressReviewsItem struct {
	// Aspects: The buyer's ratings of named aspects of the product, e.g. {"name": "Durability", "value": "Poor"}; empty when the buyer rated none.
	Aspects []AliexpressReviewsItemAspect `json:"aspects"`
	// Country: 2-letter ISO code of the buyer's country, e.g. "US", or null when not reported. Populated whenever the provider has data for the entity.
	Country *string `json:"country,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. AliExpress publishes the review date only, so this is midnight UTC of that date; null when not reported. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// FollowUpImages: Photo URLs attached to the follow-up review; empty when it has none, null when the serving source does not report follow-ups.
	FollowUpImages []string `json:"followUpImages,omitempty"`
	// FollowUpText: Text of the follow-up review the buyer added later, or null when there is none or the serving source does not report it.
	FollowUpText *string `json:"followUpText,omitempty"`
	// FollowUpUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the buyer added the follow-up review, as midnight UTC of that date; null when there is none or the serving source does not report it.
	FollowUpUtc *float64 `json:"followUpUtc,omitempty"`
	// HelpfulVotes: Number of "helpful" votes the review received, or null when the serving source does not report it.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// Images: Photo URLs the buyer attached; empty when there are none. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// Rating: Star rating the buyer gave, 1-5.
	Rating float64 `json:"rating"`
	// ReviewID: AliExpress review id; use it to deduplicate across pages. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Reviewer: Buyer display name as AliExpress shows it, usually masked (e.g. "A***r") or "AliExpress Shopper". Populated whenever the provider has data for the entity.
	Reviewer *string `json:"reviewer,omitempty"`
	// ShippingMethod: Shipping service the buyer's order came by, as AliExpress names it, e.g. "AliExpress Selection Standard Shipping", or null when not reported. Populated whenever the provider has data for the entity.
	ShippingMethod *string `json:"shippingMethod,omitempty"`
	// SKUInfo: The variant the buyer bought, as AliExpress prints it, e.g. "Color:Yellow Size:XXL", or null when not reported. Populated whenever the provider has data for the entity.
	SKUInfo *string `json:"skuInfo,omitempty"`
	// Text: Review body text in the buyer's own language; empty when the buyer left a rating only. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// UnhelpfulVotes: Number of "not helpful" votes the review received, or null when the serving source does not report it.
	UnhelpfulVotes *int64 `json:"unhelpfulVotes,omitempty"`
}

// AliexpressReviewsItemAspect is a generated object type.
type AliexpressReviewsItemAspect struct {
	// Name: Aspect the buyer rated, e.g. "Durability".
	Name *string `json:"name,omitempty"`
	// Value: The buyer's rating of it, e.g. "Poor", or null when not reported.
	Value *string `json:"value,omitempty"`
}

// AliexpressSearchInput is the request body for AliExpress Search (aliexpress.search).
type AliexpressSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Ship-to country as a 2-letter ISO code, e.g. US or DE. It changes prices, availability and delivery estimates.
	Country *string `json:"country,omitempty"`
	// Currency: Price currency as a 3-letter ISO code, e.g. USD or EUR.
	Currency *string `json:"currency,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum product price, in the requested currency.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum product price, in the requested currency.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page of about 60 products; AliExpress serves no results past page 60. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "wireless earbuds".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `shipFrom`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result order: best_match (AliExpress relevance, the default), best_seller (most orders first), price_low, or price_high.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AliexpressSearchData is the data payload for AliExpress Search (aliexpress.search).
type AliexpressSearchData struct {
	// Items: Matching AliExpress product cards for the requested page. Populated whenever the provider has data for the entity.
	Items []AliexpressSearchItem `json:"items"`
	// TotalResults: Total products AliExpress reports for the search, or null when the serving source does not report it.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// AliexpressSearchItem is a generated object type.
type AliexpressSearchItem struct {
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// DeliveryDaysMax: Most days the estimated delivery to the requested country takes, or null when not reported.
	DeliveryDaysMax *int64 `json:"deliveryDaysMax,omitempty"`
	// DeliveryDaysMin: Fewest days the estimated delivery to the requested country takes, or null when not reported.
	DeliveryDaysMin *int64 `json:"deliveryDaysMin,omitempty"`
	// Image: Primary product image URL, or null when the card shows none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: Every product image URL the card carries, primary first; empty when the card shows none.
	Images []string `json:"images"`
	// IsChoice: True when the product carries the AliExpress Choice badge, or null when the serving source does not report it.
	IsChoice *bool `json:"isChoice,omitempty"`
	// IsSponsored: True when the card is a paid placement, or null when not reported.
	IsSponsored *bool `json:"isSponsored"`
	// ListedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the product was first listed, as midnight UTC of that date; null when the serving source does not report it.
	ListedUtc *float64 `json:"listedUtc,omitempty"`
	// OriginalPrice: Price before the current discount, or null when the product is not discounted.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price in the requested currency, or null when the card shows no price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: AliExpress product id, the number in the product URL; pass it to the AliExpress Product or AliExpress Reviews SKU. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ShipFrom: 2-letter ISO code of the country the product ships from, e.g. "CN", or null when not reported.
	ShipFrom *string `json:"shipFrom,omitempty"`
	// SKUID: Id of the product variant the card's price is for, or null when not reported.
	SKUID *string `json:"skuId,omitempty"`
	// SoldCount: Number of units sold, or null when not shown. One source reads it from AliExpress's rounded label, so "60,000+ sold" comes back as 60000. Populated whenever the provider has data for the entity.
	SoldCount *int64 `json:"soldCount,omitempty"`
	// StoreName: Name of the store selling the product, or null when the card does not show it.
	StoreName *string `json:"storeName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: AliExpress product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// AliexpressStoreInput is the request body for AliExpress Store (aliexpress.store).
type AliexpressStoreInput struct {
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
	// StoreID: AliExpress store number, as in https://www.aliexpress.com/store/<storeId>, e.g. 1103814209.
	StoreID string `json:"storeId"`
}

// AliexpressStoreData is the data payload for AliExpress Store (aliexpress.store).
type AliexpressStoreData struct {
	// Items: Store records (one per requested store number). Populated whenever the provider has data for the entity.
	Items []AliexpressStoreItem `json:"items"`
}

// AliexpressStoreItem is a generated object type.
type AliexpressStoreItem struct {
	// CanonicalStoreID: The store number AliExpress shows for the store, when it differs from the one asked for.
	CanonicalStoreID *string `json:"canonicalStoreId,omitempty"`
	// Country: Country the store is registered in, when shown.
	Country *string `json:"country,omitempty"`
	// Followers: People following the store.
	Followers *int64 `json:"followers,omitempty"`
	// Image: The store's logo.
	Image *string `json:"image,omitempty"`
	// Name: The store's name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OpenedUtc: When the store opened. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	OpenedUtc *int64 `json:"openedUtc,omitempty"`
	// PositivePercent: Share of positive reviews, as a percentage (96.3 means 96.3%).
	PositivePercent *float64 `json:"positivePercent,omitempty"`
	// SellerID: AliExpress's id of the seller behind the store.
	SellerID *string `json:"sellerId,omitempty"`
	// SoldText: Items sold by the store, as AliExpress labels it (e.g. 20,000+).
	SoldText *string `json:"soldText,omitempty"`
	// StoreID: The store number you asked for. Populated whenever the provider has data for the entity.
	StoreID string `json:"storeId"`
	// URL: The store's page on AliExpress. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// AliexpressNamespace exposes typed methods for the aliexpress platform.
type AliexpressNamespace struct {
	client *Client
}

// Product calls AliExpress Product (slug "aliexpress.product").
//
// Look up one AliExpress product by id and get its price, original price, rating, reviews count, images, options, variants with stock, specifications, store, ship-from country and delivery estimate in one normalized response.
func (n *AliexpressNamespace) Product(ctx context.Context, input AliexpressProductInput, opts ...RequestOption) (*RunResult[AliexpressProductData], error) {
	return runTyped[AliexpressProductData](ctx, n.client, "aliexpress.product", input, opts...)
}

// Reviews calls AliExpress Reviews (slug "aliexpress.reviews").
//
// Get one page of buyer reviews for an AliExpress product by id, with rating, text, buyer country, date, bought variant and photos for each review, plus the product's total reviews, average rating and star distribution, in one normalized response.
func (n *AliexpressNamespace) Reviews(ctx context.Context, input AliexpressReviewsInput, opts ...RequestOption) (*RunResult[AliexpressReviewsData], error) {
	return runTyped[AliexpressReviewsData](ctx, n.client, "aliexpress.reviews", input, opts...)
}

// Search calls AliExpress Search (slug "aliexpress.search").
//
// Search AliExpress by keyword with optional sort, price-range, page, ship-to country and currency, and get title, price, original price, units sold and image for each product in one normalized response.
func (n *AliexpressNamespace) Search(ctx context.Context, input AliexpressSearchInput, opts ...RequestOption) (*RunResult[AliexpressSearchData], error) {
	return runTyped[AliexpressSearchData](ctx, n.client, "aliexpress.search", input, opts...)
}

// Store calls AliExpress Store (slug "aliexpress.store").
//
// Look up one AliExpress store by its store number and get its name, seller id, logo, followers, opening date, country, positive review share and items sold, in one normalized response.
func (n *AliexpressNamespace) Store(ctx context.Context, input AliexpressStoreInput, opts ...RequestOption) (*RunResult[AliexpressStoreData], error) {
	return runTyped[AliexpressStoreData](ctx, n.client, "aliexpress.store", input, opts...)
}
