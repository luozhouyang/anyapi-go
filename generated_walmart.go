// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// WalmartProductInput is the request body for Walmart Product (walmart.product).
type WalmartProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `productId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Walmart product page URL.
	URL string `json:"url"`
}

// WalmartProductData is the data payload for Walmart Product (walmart.product).
type WalmartProductData struct {
	// Items: Product detail records (one per requested product URL). Populated whenever the provider has data for the entity.
	Items []WalmartProductItem `json:"items"`
}

// WalmartProductItem is a generated object type.
type WalmartProductItem struct {
	// Availability: Stock status, e.g. "IN_STOCK".
	Availability *string `json:"availability,omitempty"`
	// Brand: Brand name; empty when not reported.
	Brand *string `json:"brand,omitempty"`
	// Description: Short product description; empty when the listing has none.
	Description *string `json:"description,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs.
	Images []string `json:"images,omitempty"`
	// ItemID: Walmart US item id (usItemId). Populated whenever the provider has data for the entity.
	ItemID *string `json:"itemId,omitempty"`
	// Model: Manufacturer model number; empty when not reported.
	Model *string `json:"model,omitempty"`
	// OrderLimit: Maximum units of this item one order may contain.
	OrderLimit *int64 `json:"orderLimit,omitempty"`
	// PriceText: Current price as displayed, e.g. "$125.00"; empty when unavailable (Walmart returns a formatted string, not a numeric value).
	PriceText *string `json:"priceText,omitempty"`
	// ProductID: Walmart internal product id.
	ProductID *string `json:"productId,omitempty"`
	// Rating: Average customer rating, 0-5; 0 when unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReturnWindow: Days the buyer has to return the item.
	ReturnWindow *int64 `json:"returnWindow,omitempty"`
	// ReviewsCount: Number of customer reviews; 0 when none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerID: Identifier of the seller fulfilling the offer.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerName: Name of the seller fulfilling the offer.
	SellerName *string `json:"sellerName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Upc: Universal Product Code; empty when not reported.
	Upc *string `json:"upc,omitempty"`
	// URL: Canonical Walmart product page URL (condition query param retained, as it selects the offer). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WalmartReviewsInput is the request body for Walmart Reviews (walmart.reviews).
type WalmartReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of 10 reviews, Walmart's fixed page size; Walmart serves at most 100 pages. Each page is billed as one request; keep url and sort the same while walking pages.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `totalPages`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Review order: recent (newest first, the default), oldest, relevancy, helpful, rating_high, or rating_low (e.g. helpful).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Walmart product page URL (e.g. https://www.walmart.com/ip/Apple-AirPods-Pro-2/5689919121).
	URL string `json:"url"`
}

// WalmartReviewsData is the data payload for Walmart Reviews (walmart.reviews).
type WalmartReviewsData struct {
	// Items: Customer review records for the requested page. Populated whenever the provider has data for the entity.
	Items []WalmartReviewsItem `json:"items"`
	// Rating: Overall product score (1-5), or null when the serving source does not report it.
	Rating *float64 `json:"rating,omitempty"`
	// RatingDistribution: Number of reviews at each star rating, keyed "1" through "5".
	RatingDistribution map[string]int64 `json:"ratingDistribution,omitempty"`
	// TotalPages: Number of 10-review pages Walmart reports for the product (it can exceed the 100 pages this SKU serves), or absent or null when the serving source does not report it.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalReviews: Total number of reviews for the product, or null when the serving source does not report it.
	TotalReviews *int64 `json:"totalReviews,omitempty"`
}

// WalmartReviewsItem is a generated object type.
type WalmartReviewsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Walmart publishes the review date only, so this is midnight UTC of that date; null when not reported. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of "helpful" votes the review received, or null when not reported.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// Rating: Star rating the reviewer gave, 1-5.
	Rating float64 `json:"rating"`
	// ReviewID: Walmart review id; use it to deduplicate across pages. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Reviewer: Reviewer display name as Walmart shows it, e.g. "anonymous"; empty when withheld.
	Reviewer *string `json:"reviewer,omitempty"`
	// Text: Full review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review headline; empty when the review has none.
	Title *string `json:"title,omitempty"`
	// VerifiedPurchase: True when Walmart marks the review a verified purchase; null when the serving source reports no badge either way.
	VerifiedPurchase *bool `json:"verifiedPurchase,omitempty"`
}

// WalmartSearchInput is the request body for Walmart Search (walmart.search).
type WalmartSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Facet: Optional Walmart facet filter token, e.g. brand:HP to keep only HP products.
	Facet *string `json:"facet,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum product price in USD.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum product price in USD.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page of about 40 to 60 products; Walmart serves no products past page 10. Each page is billed as one request. Walmart re-ranks between requests, so consecutive pages can repeat a product: deduplicate on itemId.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "airpods" or "paper towels".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `totalPages`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result sort order; omit for Walmart's Best Match (e.g. price_low sorts by lowest price first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WalmartSearchData is the data payload for Walmart Search (walmart.search).
type WalmartSearchData struct {
	// Items: Matching Walmart product records for the requested page. Populated whenever the provider has data for the entity.
	Items []WalmartSearchItem `json:"items"`
	// TotalPages: Highest page number available for the query; request pages 1 through this value. Absent or null when the serving source does not report it.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: Total number of matching products Walmart reports for the query, or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// WalmartSearchItem is a generated object type.
type WalmartSearchItem struct {
	// Availability: Stock status as Walmart reports it, e.g. "IN_STOCK" or "OUT_OF_STOCK".
	Availability *string `json:"availability,omitempty"`
	// Brand: Brand name, or null when Walmart omits it from the search grid (it publishes brand on clothing-style grids and on no row elsewhere; the Walmart Product SKU always carries it).
	Brand *string `json:"brand,omitempty"`
	// Currency: Price currency code, e.g. "USD"; empty when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// InStock: True when the product is in stock, false when it is not, or null when not reported.
	InStock *bool `json:"inStock,omitempty"`
	// IsSponsored: True when the result is a sponsored placement.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// ItemID: Walmart US item id (usItemId), the number in a walmart.com/ip/ URL; use the product URL with the Walmart Product or Walmart Reviews SKU. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListPrice: Pre-discount "was" price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Position: 1-based position of the result in this page.
	Position *int64 `json:"position,omitempty"`
	// Price: Current price in USD as a number, or null when the result shows no current price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer ratings, or null when the product has none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerID: Identifier of the seller fulfilling the shown offer.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerName: Name of the seller fulfilling the shown offer.
	SellerName *string `json:"sellerName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Walmart product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// WalmartSellerInput is the request body for Walmart Seller (walmart.seller).
type WalmartSellerInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `email`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SellerID: Walmart seller id: the number in the storefront address https://www.walmart.com/seller/<sellerId>, e.g. 101074895.
	SellerID string `json:"sellerId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WalmartSellerData is the data payload for Walmart Seller (walmart.seller).
type WalmartSellerData struct {
	// Items: Seller records (one per requested seller id). Populated whenever the provider has data for the entity.
	Items []WalmartSellerItem `json:"items"`
}

// WalmartSellerItem is a generated object type.
type WalmartSellerItem struct {
	// About: What the seller writes about itself.
	About *string `json:"about,omitempty"`
	// Address: First line of the business's street address.
	Address *string `json:"address,omitempty"`
	// Address2: Second line of the business's street address (building, district), or null when it has none or the source does not report it.
	Address2 *string `json:"address2,omitempty"`
	// City: City of the business.
	City *string `json:"city,omitempty"`
	// Country: Two-letter country code of the business.
	Country *string `json:"country,omitempty"`
	// Email: The business's email as the storefront publishes it, or null when the serving source does not report it.
	Email *string `json:"email,omitempty"`
	// Image: The seller's logo.
	Image *string `json:"image,omitempty"`
	// LegalName: The business's registered name, as Walmart publishes it.
	LegalName *string `json:"legalName,omitempty"`
	// Name: The name the seller trades under on Walmart. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: The business's phone number as the storefront publishes it, or null when the serving source does not report it.
	Phone *string `json:"phone,omitempty"`
	// PostalCode: Postal code of the business.
	PostalCode *string `json:"postalCode,omitempty"`
	// Rating: The seller's average rating, out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// RatingsCount: Ratings the seller has received.
	RatingsCount *int64 `json:"ratingsCount,omitempty"`
	// SellerID: Walmart's id of the seller: the number in its storefront address. Populated whenever the provider has data for the entity.
	SellerID string `json:"sellerId"`
	// SellerKey: Walmart's other id of the seller, the one Walmart Product returns as the seller id.
	SellerKey *string `json:"sellerKey,omitempty"`
	// State: State or region of the business.
	State *string `json:"state,omitempty"`
	// Status: Walmart's status for the seller account (e.g. ACTIVE).
	Status *string `json:"status,omitempty"`
	// URL: The seller's storefront on walmart.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WalmartSellerProductsInput is the request body for Walmart Seller Products (walmart.seller_products).
type WalmartSellerProductsInput struct {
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
	// SellerID: Walmart seller id: the number in the storefront address https://www.walmart.com/seller/<sellerId>, e.g. 101074895. Walmart Seller returns it.
	SellerID string `json:"sellerId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WalmartSellerProductsData is the data payload for Walmart Seller Products (walmart.seller_products).
type WalmartSellerProductsData struct {
	// Items: Products the seller sells on Walmart. Populated whenever the provider has data for the entity.
	Items []WalmartSellerProductsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of products, or null when this is the last page. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// WalmartSellerProductsItem is a generated object type.
type WalmartSellerProductsItem struct {
	// Currency: ISO currency code of the price.
	Currency *string `json:"currency,omitempty"`
	// Image: Main product image.
	Image *string `json:"image,omitempty"`
	// InStock: True when the product can be bought now.
	InStock *bool `json:"inStock,omitempty"`
	// ItemID: Walmart item id (the number in the product URL). Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// Price: Current price.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average star rating, out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Reviews the product has.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerName: The seller's name as Walmart shows it.
	SellerName *string `json:"sellerName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Product page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// WasPrice: Struck-through earlier price, when shown.
	WasPrice *float64 `json:"wasPrice,omitempty"`
}

// WalmartStoreInput is the request body for Walmart Store (walmart.store).
type WalmartStoreInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `hours`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StoreID: Walmart store number, as in https://www.walmart.com/store/<storeId>, e.g. 2280.
	StoreID string `json:"storeId"`
}

// WalmartStoreData is the data payload for Walmart Store (walmart.store).
type WalmartStoreData struct {
	// Items: Store records (one per requested store number). Populated whenever the provider has data for the entity.
	Items []WalmartStoreItem `json:"items"`
}

// WalmartStoreItem is a generated object type.
type WalmartStoreItem struct {
	// Address: Street address.
	Address *string `json:"address,omitempty"`
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: Two-letter country code.
	Country *string `json:"country,omitempty"`
	// Format: The store format (e.g. Walmart Supercenter, Neighborhood Market).
	Format *string `json:"format,omitempty"`
	// Hours: Regular opening hours by day of the week, or null when the serving source does not report them.
	Hours []WalmartStoreItemHour `json:"hours,omitempty"`
	// Latitude: Latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name: The store's name (e.g. Mountain View Supercenter). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: The store's phone number.
	Phone *string `json:"phone,omitempty"`
	// PostalCode: ZIP code.
	PostalCode *string `json:"postalCode,omitempty"`
	// State: Two-letter state code.
	State *string `json:"state,omitempty"`
	// StoreID: Walmart's store number. Populated whenever the provider has data for the entity.
	StoreID string `json:"storeId"`
	// URL: The store's page on walmart.com. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// WalmartStoreItemHour is a generated object type.
type WalmartStoreItemHour struct {
	// Close: Closing time, 24-hour HH:MM local.
	Close *string `json:"close,omitempty"`
	// Closed: True when the store is closed that day.
	Closed *bool `json:"closed,omitempty"`
	// Day: Day of the week.
	Day *string `json:"day,omitempty"`
	// Open: Opening time, 24-hour HH:MM local.
	Open *string `json:"open,omitempty"`
}

// WalmartNamespace exposes typed methods for the walmart platform.
type WalmartNamespace struct {
	client *Client
}

// Product calls Walmart Product (slug "walmart.product").
//
// Fetch a Walmart product page by URL and get full product details (title, price, availability, ratings, images, and specs) in one normalized response.
func (n *WalmartNamespace) Product(ctx context.Context, input WalmartProductInput, opts ...RequestOption) (*RunResult[WalmartProductData], error) {
	return runTyped[WalmartProductData](ctx, n.client, "walmart.product", input, opts...)
}

// Reviews calls Walmart Reviews (slug "walmart.reviews").
//
// Pull a page of 10 customer reviews for any Walmart product by URL, newest first or by relevance, helpfulness, or rating: rating, title, text, date and reviewer, plus the verified-purchase badge and helpful votes where the source has them (name them in requireFields to get them).
func (n *WalmartNamespace) Reviews(ctx context.Context, input WalmartReviewsInput, opts ...RequestOption) (*RunResult[WalmartReviewsData], error) {
	return runTyped[WalmartReviewsData](ctx, n.client, "walmart.reviews", input, opts...)
}

// Search calls Walmart Search (slug "walmart.search").
//
// Search Walmart by keyword with optional sort, price-range, facet, and page filters and get title, price, rating, seller, and availability for each product in one normalized response.
func (n *WalmartNamespace) Search(ctx context.Context, input WalmartSearchInput, opts ...RequestOption) (*RunResult[WalmartSearchData], error) {
	return runTyped[WalmartSearchData](ctx, n.client, "walmart.search", input, opts...)
}

// Seller calls Walmart Seller (slug "walmart.seller").
//
// Look up one Walmart Marketplace seller by its seller id and get the business name, registered name, about text, logo, the email, phone and address its storefront publishes, its rating and rating count, in one normalized response.
func (n *WalmartNamespace) Seller(ctx context.Context, input WalmartSellerInput, opts ...RequestOption) (*RunResult[WalmartSellerData], error) {
	return runTyped[WalmartSellerData](ctx, n.client, "walmart.seller", input, opts...)
}

// SellerProducts calls Walmart Seller Products (slug "walmart.seller_products").
//
// List the products one Walmart Marketplace seller sells, by seller id, about 40 a page: each product's item id, title, link, price and earlier price, rating, reviews count, stock and image.
func (n *WalmartNamespace) SellerProducts(ctx context.Context, input WalmartSellerProductsInput, opts ...RequestOption) (*RunResult[WalmartSellerProductsData], error) {
	return runTyped[WalmartSellerProductsData](ctx, n.client, "walmart.seller_products", input, opts...)
}

// IterSellerProducts iterates items across pages for Walmart Seller Products (slug "walmart.seller_products").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the products one Walmart Marketplace seller sells, by seller id, about 40 a page: each product's item id, title, link, price and earlier price, rating, reviews count, stock and image.
func (n *WalmartNamespace) IterSellerProducts(ctx context.Context, input WalmartSellerProductsInput, opts ...RequestOption) *Paginator[WalmartSellerProductsItem, WalmartSellerProductsData] {
	return newPaginator[WalmartSellerProductsItem, WalmartSellerProductsData](n.client, "walmart.seller_products", input, "items", "nextCursor", opts...)
}

// Store calls Walmart Store (slug "walmart.store").
//
// Look up one physical Walmart store by its store number and get its name, format, phone, street address, coordinates and weekly opening hours, in one normalized response.
func (n *WalmartNamespace) Store(ctx context.Context, input WalmartStoreInput, opts ...RequestOption) (*RunResult[WalmartStoreData], error) {
	return runTyped[WalmartStoreData](ctx, n.client, "walmart.store", input, opts...)
}
