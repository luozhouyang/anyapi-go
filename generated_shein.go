// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SheinProductInput is the request body for Shein Product (shein.product).
type SheinProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProductID: Shein product id (goods_id), the number at the end of the product URL (https://us.shein.com/<name>-p-<id>.html), e.g. 462679564. The Shein Search SKU returns it as productId.
	ProductID string `json:"productId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SheinProductData is the data payload for Shein Product (shein.product).
type SheinProductData struct {
	// Items: Product detail records (one per requested product). Populated whenever the provider has data for the entity.
	Items []SheinProductItem `json:"items"`
}

// SheinProductItem is a generated object type.
type SheinProductItem struct {
	// Category: Shein category name, or null when not shown.
	Category *string `json:"category,omitempty"`
	// Currency: Price currency code, e.g. "USD". Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL, or null when the listing shows none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, primary first.
	Images []string `json:"images"`
	// InStock: Whether any size is in stock, or null when not shown.
	InStock *bool `json:"inStock,omitempty"`
	// OriginalPrice: Price before the current discount, or null when not shown.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price in USD, or null when the price could not be verified. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: Shein product id (goods_id). Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// QuantityAvailable: Units in stock across all sizes, or null when not shown. Shein caps the per-size count it shows, so this is a lower bound.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// Sizes: Every size the product is offered in, with its stock.
	Sizes []SheinProductItemSize `json:"sizes"`
	// Specifications: Product attributes as name and value pairs, e.g. Material: Polyester.
	Specifications []SheinProductItemSpecification `json:"specifications"`
	// StoreName: Name of the Shein store selling the product, or null when not shown.
	StoreName *string `json:"storeName,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Shein product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Video: Product video URL, or null when the listing has none.
	Video *string `json:"video,omitempty"`
}

// SheinProductItemSize is a generated object type.
type SheinProductItemSize struct {
	// InStock: Whether this size is in stock, or null when not shown.
	InStock *bool `json:"inStock,omitempty"`
	// OriginalPrice: Price of this size before the discount, or null when not shown.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Price of this size, or null when Shein shows no separate price for it (the product price applies).
	Price *float64 `json:"price,omitempty"`
	// QuantityAvailable: Units of this size in stock, or null when not shown. Shein caps the count it shows, so a large number is a lower bound.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// Size: Size label, e.g. "M".
	Size string `json:"size"`
	// SKUID: Shein SKU code for this size, or null when not shown.
	SKUID *string `json:"skuId,omitempty"`
}

// SheinProductItemSpecification is a generated object type.
type SheinProductItemSpecification struct {
	// Name: Attribute name.
	Name *string `json:"name,omitempty"`
	// Value: Attribute value.
	Value *string `json:"value,omitempty"`
}

// SheinSearchInput is the request body for Shein Search (shein.search).
type SheinSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based results page of up to 100 products. An empty page means the list has ended. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "summer dress".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SheinSearchData is the data payload for Shein Search (shein.search).
type SheinSearchData struct {
	// HasMore: True when a further page exists, or null when the serving source does not say.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Matching Shein product cards for the requested page. Populated whenever the provider has data for the entity.
	Items []SheinSearchItem `json:"items"`
	// TotalResults: Total products Shein reports for the search, or null when not reported. It can exceed what the pages return.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// SheinSearchItem is a generated object type.
type SheinSearchItem struct {
	// Brand: Brand name, or null when the product has none.
	Brand *string `json:"brand,omitempty"`
	// Category: Shein category name, e.g. "Women Long Dresses", or null when not shown.
	Category *string `json:"category,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL, or null when the card shows none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: Every product image URL the card carries; empty when the card shows none.
	Images []string `json:"images"`
	// InStock: Whether the product is in stock, or null when not shown.
	InStock *bool `json:"inStock,omitempty"`
	// OriginalPrice: Price before the current discount, or null when not shown.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price in USD as the listing shows it to one shopper session, or null when the price could not be verified. Shein runs price tests, so another session can see a different promotional price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: Shein product id (goods_id), the number in the product URL; pass it to the Shein Product SKU. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when not shown.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Shein product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// SheinNamespace exposes typed methods for the shein platform.
type SheinNamespace struct {
	client *Client
}

// Product calls Shein Product (slug "shein.product").
//
// Look up one Shein product by id in the US store and get its price, original price, stock, sizes with stock, attributes, store, category and images in one normalized response.
func (n *SheinNamespace) Product(ctx context.Context, input SheinProductInput, opts ...RequestOption) (*RunResult[SheinProductData], error) {
	return runTyped[SheinProductData](ctx, n.client, "shein.product", input, opts...)
}

// Search calls Shein Search (slug "shein.search").
//
// Search the Shein US store by keyword and get title, price, original price, stock, rating, review count, category and image for each product in one normalized response.
func (n *SheinNamespace) Search(ctx context.Context, input SheinSearchInput, opts ...RequestOption) (*RunResult[SheinSearchData], error) {
	return runTyped[SheinSearchData](ctx, n.client, "shein.search", input, opts...)
}
