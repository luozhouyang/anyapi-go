// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TargetProductInput is the request body for Target Product (target.product).
type TargetProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `availability`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Target product page URL; the TCIN after /A- identifies the product (e.g. https://www.target.com/p/-/A-91863920).
	URL string `json:"url"`
}

// TargetProductData is the data payload for Target Product (target.product).
type TargetProductData struct {
	// Items: Product detail records (one per requested product URL). Populated whenever the provider has data for the entity.
	Items []TargetProductItem `json:"items"`
}

// TargetProductItem is a generated object type.
type TargetProductItem struct {
	// Availability: Stock status as Target reports it, e.g. "InStock", or null when the serving source does not report it.
	Availability *string `json:"availability,omitempty"`
	// Brand: Brand name, or null when not reported. Populated whenever the provider has data for the entity.
	Brand *string `json:"brand,omitempty"`
	// Category: Target category the product sits in, e.g. "Drip Coffee Makers", or null when the serving source does not report it.
	Category *string `json:"category,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description text, or null when the listing has none.
	Description *string `json:"description,omitempty"`
	// Dpci: Target's in-store item number (DPCI), e.g. "072-08-0313", or null when not reported.
	Dpci *string `json:"dpci,omitempty"`
	// Highlights: Highlight bullets from the product page, or null when the serving source does not report them.
	Highlights []string `json:"highlights,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: Product image URLs, primary first. One source returns only the primary image.
	Images []string `json:"images,omitempty"`
	// ListPrice: Regular price when the product is on sale, or null when it is not discounted or the serving source does not report it.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// PackageDimensions: Size and weight of the shipping package as Target lists them, or null when the serving source does not report them.
	PackageDimensions *TargetProductItemPackageDimensions `json:"packageDimensions,omitempty"`
	// Price: Current price in USD, or null when the product shows no current price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated. One source rounds it to one decimal.
	Rating *float64 `json:"rating,omitempty"`
	// RatingCount: Number of star ratings, including ratings left without a written review, or null when the serving source does not report it.
	RatingCount *int64 `json:"ratingCount,omitempty"`
	// ReturnPolicy: Target's return policy text for this item, or null when the serving source does not report it.
	ReturnPolicy *string `json:"returnPolicy,omitempty"`
	// ReviewsCount: Number of written customer reviews, or null when not reported.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Specifications: The specifications table from the product page, one name and value per row, or null when the serving source does not report it.
	Specifications []TargetProductItemSpecification `json:"specifications,omitempty"`
	// Tcin: Target product id (TCIN). Target rolls a colour or size variant up to its parent product, so it can differ from the id in the requested URL. Populated whenever the provider has data for the entity.
	Tcin *string `json:"tcin,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Upc: UPC barcode as Target lists it, or null when not reported.
	Upc *string `json:"upc,omitempty"`
	// URL: Target product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TargetProductItemPackageDimensions is a generated object type.
//
// Size and weight of the shipping package as Target lists them, or null when the serving source does not report them.
type TargetProductItemPackageDimensions struct {
	// Depth: Package depth, in dimensionUnit.
	Depth *float64 `json:"depth,omitempty"`
	// DimensionUnit: Unit of the three dimensions, e.g. "INCH".
	DimensionUnit *string `json:"dimensionUnit,omitempty"`
	// Height: Package height, in dimensionUnit.
	Height *float64 `json:"height,omitempty"`
	// Weight: Package weight, in weightUnit.
	Weight *float64 `json:"weight,omitempty"`
	// WeightUnit: Unit of the weight, e.g. "POUND".
	WeightUnit *string `json:"weightUnit,omitempty"`
	// Width: Package width, in dimensionUnit.
	Width *float64 `json:"width,omitempty"`
}

// TargetProductItemSpecification is a generated object type.
type TargetProductItemSpecification struct {
	// Name: Attribute name as Target labels it, e.g. "Material".
	Name *string `json:"name,omitempty"`
	// Value: Attribute value as Target lists it.
	Value *string `json:"value,omitempty"`
}

// TargetReviewsInput is the request body for Target Reviews (target.reviews).
type TargetReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of 10 reviews. Each page is billed as one request; keep url and sort the same while walking pages.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Review order: recent (newest first, the default), helpful, rating_high, or rating_low (e.g. helpful).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Target product page URL; the TCIN after /A- identifies the product (e.g. https://www.target.com/p/-/A-91863920).
	URL string `json:"url"`
}

// TargetReviewsData is the data payload for Target Reviews (target.reviews).
type TargetReviewsData struct {
	// Items: Customer review records for the requested page. Populated whenever the provider has data for the entity.
	Items []TargetReviewsItem `json:"items"`
	// Rating: Overall product score (1-5), or null when not reported.
	Rating *float64 `json:"rating,omitempty"`
	// RatingDistribution: Number of ratings at each star rating, keyed "1" through "5".
	RatingDistribution map[string]int64 `json:"ratingDistribution,omitempty"`
	// TotalPages: Number of 10-review pages Target reports for the product, or null when not reported.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalReviews: Total number of written reviews for the product, or null when not reported.
	TotalReviews *int64 `json:"totalReviews,omitempty"`
}

// TargetReviewsItem is a generated object type.
type TargetReviewsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when not reported. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Number of "helpful" votes the review received, or null when not reported.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// Incentivized: True when the reviewer received an incentive, such as a free sample, for writing the review, or null when not reported.
	Incentivized *bool `json:"incentivized,omitempty"`
	// Rating: Star rating the reviewer gave, 1-5.
	Rating float64 `json:"rating"`
	// Recommended: True when the reviewer says they would recommend the product, false when they would not, or null when they did not answer.
	Recommended *bool `json:"recommended,omitempty"`
	// Responses: Public replies to the review from the brand or Target, oldest first; empty when there are none.
	Responses []TargetReviewsItemResponse `json:"responses,omitempty"`
	// ReviewID: Target review id; use it to deduplicate across pages. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Reviewer: Reviewer display name; empty when withheld.
	Reviewer *string `json:"reviewer,omitempty"`
	// Text: Full review body text. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// Title: Review headline; empty when the review has none.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time) of the review's last update on Target. Multiply by 1000 for a JS Date in milliseconds. Null when not reported.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// VerifiedPurchase: True when Target marks the review a verified purchase, or null when not reported.
	VerifiedPurchase *bool `json:"verifiedPurchase,omitempty"`
}

// TargetReviewsItemResponse is a generated object type.
type TargetReviewsItemResponse struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when not reported.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Name: Name the reply is signed with, e.g. the brand's customer team.
	Name *string `json:"name,omitempty"`
	// Text: Reply text.
	Text *string `json:"text,omitempty"`
}

// TargetSearchInput is the request body for Target Search (target.search).
type TargetSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum product price in USD.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum product price in USD.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page of 24 products; Target serves no products past page 50. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "coffee maker" or "lego".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `totalPages`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result sort order; omit for Target's own relevance order (e.g. price_low sorts by lowest price first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TargetSearchData is the data payload for Target Search (target.search).
type TargetSearchData struct {
	// HasMore: True when another page of results exists; request it with page + 1. Null when the serving source does not report it.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Matching Target product records for the requested page. Populated whenever the provider has data for the entity.
	Items []TargetSearchItem `json:"items"`
	// TotalPages: Highest page number available for the query, or null when the serving source does not report it.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: Total number of matching products Target reports for the query, or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// TargetSearchItem is a generated object type.
type TargetSearchItem struct {
	// Brand: Brand name, or null when not reported.
	Brand *string `json:"brand,omitempty"`
	// BrandURL: Target brand page URL, or null when not reported.
	BrandURL *string `json:"brandUrl,omitempty"`
	// Category: Target product type the result belongs to, e.g. "Coffee Makers", or null when not reported.
	Category *string `json:"category,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, primary first, or null when the serving source returns only the primary image.
	Images []string `json:"images,omitempty"`
	// IsSponsored: True when the result is a sponsored placement, or null when the serving source does not report it.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// ListPrice: Regular price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Position: 1-based position of the result in this page.
	Position *int64 `json:"position,omitempty"`
	// Price: Current price in USD, or null when the result shows no current price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated. One source rounds it to one decimal.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer ratings, or null when the product has none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Tcin: Target product id (TCIN), the number after /A- in a target.com URL; use the product URL with the Target Product or Target Reviews SKU. Populated whenever the provider has data for the entity.
	Tcin string `json:"tcin"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Target product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// TargetNamespace exposes typed methods for the target platform.
type TargetNamespace struct {
	client *Client
}

// Product calls Target Product (slug "target.product").
//
// Fetch a Target.com product by URL and get title, price, brand, rating, description, and images in one normalized response.
func (n *TargetNamespace) Product(ctx context.Context, input TargetProductInput, opts ...RequestOption) (*RunResult[TargetProductData], error) {
	return runTyped[TargetProductData](ctx, n.client, "target.product", input, opts...)
}

// Reviews calls Target Reviews (slug "target.reviews").
//
// Pull a page of 10 customer reviews for any Target.com product by URL, newest first or by helpfulness or rating: rating, title, text, date, reviewer, and verified-purchase badge.
func (n *TargetNamespace) Reviews(ctx context.Context, input TargetReviewsInput, opts ...RequestOption) (*RunResult[TargetReviewsData], error) {
	return runTyped[TargetReviewsData](ctx, n.client, "target.reviews", input, opts...)
}

// Search calls Target Search (slug "target.search").
//
// Search Target.com by keyword with optional sort, price-range, and page filters and get title, price, rating, and brand for each product in one normalized response.
func (n *TargetNamespace) Search(ctx context.Context, input TargetSearchInput, opts ...RequestOption) (*RunResult[TargetSearchData], error) {
	return runTyped[TargetSearchData](ctx, n.client, "target.search", input, opts...)
}
