// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// BestbuyProductInput is the request body for Best Buy Product (bestbuy.product).
type BestbuyProductInput struct {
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
	// URL: Best Buy product page URL that carries the numeric Best Buy SKU, either the .../sku/6376564 form the Best Buy Search SKU returns or the older .../6376564.p?skuId=6376564 form.
	URL string `json:"url"`
}

// BestbuyProductData is the data payload for Best Buy Product (bestbuy.product).
type BestbuyProductData struct {
	// Items: Product detail records (one per requested product URL). Populated whenever the provider has data for the entity.
	Items []BestbuyProductItem `json:"items"`
}

// BestbuyProductItem is a generated object type.
type BestbuyProductItem struct {
	// Brand: Brand name, or null when not reported. Populated whenever the provider has data for the entity.
	Brand *string `json:"brand,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description text, or null when the listing has none.
	Description *string `json:"description,omitempty"`
	// Features: Feature bullets from the product page; empty when there are none.
	Features []BestbuyProductItemFeature `json:"features,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, primary first.
	Images []string `json:"images,omitempty"`
	// ListPrice: Regular price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Model: Manufacturer model number, or null when not reported.
	Model *string `json:"model,omitempty"`
	// Price: Current price in USD, or null when the product shows no current price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when not reported.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerID: Seller id: "bby" for Best Buy itself, a number for a Marketplace seller, or null when not reported.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerType: "1P" when Best Buy sells the product itself, "3P" when a Marketplace seller does, or null when not reported.
	SellerType *string `json:"sellerType,omitempty"`
	// SKU: Best Buy SKU. Populated whenever the provider has data for the entity.
	SKU *string `json:"sku,omitempty"`
	// Specifications: The specifications table from the product page, in Best Buy's groups ("Key Specs", "General", ...); empty when the page has none.
	Specifications []BestbuyProductItemSpecification `json:"specifications,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Upc: Universal Product Code, or null when not reported.
	Upc *string `json:"upc,omitempty"`
	// URL: Best Buy product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// BestbuyProductItemFeature is a generated object type.
type BestbuyProductItemFeature struct {
	// Description: Feature text.
	Description *string `json:"description,omitempty"`
	// Title: Feature heading, or null when the bullet has none.
	Title *string `json:"title,omitempty"`
}

// BestbuyProductItemSpecification is a generated object type.
type BestbuyProductItemSpecification struct {
	// Group: Group heading, e.g. "General".
	Group *string `json:"group,omitempty"`
	// Specs: Rows in the group.
	Specs []BestbuyProductItemSpecificationSpec `json:"specs,omitempty"`
}

// BestbuyProductItemSpecificationSpec is a generated object type.
type BestbuyProductItemSpecificationSpec struct {
	// Name: Attribute name, e.g. "Model Number".
	Name *string `json:"name,omitempty"`
	// Value: Attribute value as Best Buy lists it; yes/no attributes read "true" or "false".
	Value *string `json:"value,omitempty"`
}

// BestbuyReviewsInput is the request body for Best Buy Reviews (bestbuy.reviews).
type BestbuyReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of 10 reviews; Best Buy serves at most 1000 pages. Each page is billed as one request; keep url and sort the same while walking pages.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `rating`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Review order: recent (newest first, the default), oldest, relevancy, helpful, rating_high, or rating_low (e.g. helpful).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Best Buy product page URL that carries the numeric Best Buy SKU, either the .../sku/6376564 form the Best Buy Search SKU returns or the older .../6376564.p?skuId=6376564 form.
	URL string `json:"url"`
}

// BestbuyReviewsData is the data payload for Best Buy Reviews (bestbuy.reviews).
type BestbuyReviewsData struct {
	// Items: Customer review records for the requested page. Populated whenever the provider has data for the entity.
	Items []BestbuyReviewsItem `json:"items"`
	// Rating: Overall product score (1-5), or null when the serving source does not report it.
	Rating *float64 `json:"rating,omitempty"`
	// RatingDistribution: Number of reviews at each star rating, keyed "1" through "5".
	RatingDistribution map[string]int64 `json:"ratingDistribution,omitempty"`
	// TotalPages: Number of 10-review pages Best Buy reports for the product, or null when not reported.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalReviews: Total number of reviews for the product, or null when not reported.
	TotalReviews *int64 `json:"totalReviews,omitempty"`
}

// BestbuyReviewsItem is a generated object type.
type BestbuyReviewsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when not reported. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of "helpful" votes the review received, or null when not reported.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// Incentivized: True when Best Buy marks the review incentivized (the reviewer received promo considerations or a sweepstakes entry for writing it), false when it does not, or null when not reported. One source reports only the true case and leaves the rest null.
	Incentivized *bool `json:"incentivized,omitempty"`
	// OwnershipDays: Days the reviewer had owned the product when they wrote the review, or null when not reported.
	OwnershipDays *int64 `json:"ownershipDays,omitempty"`
	// Rating: Star rating the reviewer gave, 1-5.
	Rating float64 `json:"rating"`
	// Recommended: True when the reviewer says they would recommend the product, false when they would not, or null when they did not answer.
	Recommended *bool `json:"recommended,omitempty"`
	// ReviewID: Best Buy review id; use it to deduplicate across pages. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Reviewer: Reviewer display name; empty when withheld.
	Reviewer *string `json:"reviewer,omitempty"`
	// Text: Full review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review headline; empty when the review has none.
	Title *string `json:"title,omitempty"`
	// VerifiedPurchase: True when Best Buy marks the review a verified purchase, or null when not reported.
	VerifiedPurchase *bool `json:"verifiedPurchase,omitempty"`
}

// BestbuySearchInput is the request body for Best Buy Search (bestbuy.search).
type BestbuySearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum product price in USD.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum product price in USD.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page of about 18 to 24 products; Best Buy serves no products past page 100. Each page is billed as one request. Page sizes differ between sources, so deduplicate on sku.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "airpods" or "65 inch tv".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `totalResults`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result sort order; omit for Best Buy's own relevance order (e.g. price_low sorts by lowest price first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BestbuySearchData is the data payload for Best Buy Search (bestbuy.search).
type BestbuySearchData struct {
	// Items: Matching Best Buy product records for the requested page. Populated whenever the provider has data for the entity.
	Items []BestbuySearchItem `json:"items"`
	// TotalResults: Total number of matching products Best Buy reports for the query, or null when the serving source does not report it.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// BestbuySearchItem is a generated object type.
type BestbuySearchItem struct {
	// Brand: Brand name, or null when not reported.
	Brand *string `json:"brand,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Description: Long product description, or null when the serving source does not report it.
	Description *string `json:"description,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// InStock: True when Best Buy shows the product available to buy, or null when the serving source does not report it.
	InStock *bool `json:"inStock,omitempty"`
	// IsSponsored: True when the result is a sponsored placement, or null when the serving source does not report it.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// ListPrice: Regular price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// OpenBox: Open-box offers for the product, one per condition; empty when there are none.
	OpenBox []BestbuySearchItemOpenBox `json:"openBox,omitempty"`
	// Position: 1-based position of the result in this page.
	Position *int64 `json:"position,omitempty"`
	// Price: Current price in USD, or null when the result shows no current price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when the product has none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerID: Seller id: "bby" for Best Buy itself, a number for a Marketplace seller, or null when not reported.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerType: "1P" when Best Buy sells the product itself, "3P" when a Marketplace seller does, or null when not reported.
	SellerType *string `json:"sellerType,omitempty"`
	// SKU: Best Buy SKU, the number after /sku/ in the product URL; use the product URL with the Best Buy Product or Best Buy Reviews SKU. Populated whenever the provider has data for the entity.
	SKU string `json:"sku"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Upc: UPC barcode, or null when the serving source does not report it.
	Upc *string `json:"upc,omitempty"`
	// URL: Best Buy product page URL carrying the SKU, with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Variants: Sibling versions of the product (colour, size, connector), including this one, or null when the serving source does not report them.
	Variants []BestbuySearchItemVariant `json:"variants,omitempty"`
}

// BestbuySearchItemOpenBox is a generated object type.
type BestbuySearchItemOpenBox struct {
	// Condition: Open-box condition as Best Buy names it: "Excellent", "Good" or "Fair".
	Condition *string `json:"condition,omitempty"`
	// Price: Open-box price in USD for that condition; absent when the serving source reports only the condition.
	Price *float64 `json:"price,omitempty"`
}

// BestbuySearchItemVariant is a generated object type.
type BestbuySearchItemVariant struct {
	// Attributes: What sets the variant apart, keyed by Best Buy's attribute name, e.g. {"Color": "Black"}.
	Attributes map[string]any `json:"attributes,omitempty"`
	// SKU: Best Buy SKU of the variant.
	SKU *string `json:"sku,omitempty"`
}

// BestbuyNamespace exposes typed methods for the bestbuy platform.
type BestbuyNamespace struct {
	client *Client
}

// Product calls Best Buy Product (slug "bestbuy.product").
//
// Fetch a BestBuy.com product by URL and get title, price, brand, model, UPC, rating, description, and images in one normalized response.
func (n *BestbuyNamespace) Product(ctx context.Context, input BestbuyProductInput, opts ...RequestOption) (*RunResult[BestbuyProductData], error) {
	return runTyped[BestbuyProductData](ctx, n.client, "bestbuy.product", input, opts...)
}

// Reviews calls Best Buy Reviews (slug "bestbuy.reviews").
//
// Pull a page of 10 customer reviews for any BestBuy.com product by URL, newest first or by relevance, helpfulness, or rating: rating, title, text, date, reviewer, and verified-purchase badge.
func (n *BestbuyNamespace) Reviews(ctx context.Context, input BestbuyReviewsInput, opts ...RequestOption) (*RunResult[BestbuyReviewsData], error) {
	return runTyped[BestbuyReviewsData](ctx, n.client, "bestbuy.reviews", input, opts...)
}

// Search calls Best Buy Search (slug "bestbuy.search").
//
// Search BestBuy.com by keyword with optional sort, price-range, and page filters and get title, price, rating, and brand for each product in one normalized response.
func (n *BestbuyNamespace) Search(ctx context.Context, input BestbuySearchInput, opts ...RequestOption) (*RunResult[BestbuySearchData], error) {
	return runTyped[BestbuySearchData](ctx, n.client, "bestbuy.search", input, opts...)
}
