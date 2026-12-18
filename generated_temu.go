// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TemuProductInput is the request body for Temu Product (temu.product).
type TemuProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProductID: Temu product id (goods_id), the goods_id in the product URL (https://www.temu.com/goods.html?goods_id=<id>), e.g. 607587797956228. The Temu Search SKU returns it as productId.
	ProductID string `json:"productId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TemuProductData is the data payload for Temu Product (temu.product).
type TemuProductData struct {
	// Items: Product detail records (one per requested product). Populated whenever the provider has data for the entity.
	Items []TemuProductItem `json:"items"`
}

// TemuProductItem is a generated object type.
type TemuProductItem struct {
	// Brand: Brand name, or null when the product has none.
	Brand *string `json:"brand,omitempty"`
	// Currency: Price currency code, e.g. "USD". Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Images: All product image URLs, primary first.
	Images []string `json:"images"`
	// LocalWarehouse: True when the product ships from a US warehouse, or null when not shown.
	LocalWarehouse *bool `json:"localWarehouse,omitempty"`
	// MaxPrice: High end of the price range Temu's storefront shows, or null when not shown. A variant can be priced higher; each variant's own price is in variants.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// Price: Headline price in USD, the low end of the price range Temu's storefront shows, or null when no price is shown. A variant can be priced lower; each variant's own price is in variants. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: Temu product id (goods_id). Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when not shown.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SellerID: Temu seller id, or null when not shown.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerName: Temu seller (store) name, or null when not shown.
	SellerName *string `json:"sellerName,omitempty"`
	// SoldCount: Units sold, from Temu's rounded figure (1.1K+ comes back as 1100); null when not shown.
	SoldCount *int64 `json:"soldCount,omitempty"`
	// SoldOut: True when every variant is sold out, or null when not shown.
	SoldOut *bool `json:"soldOut,omitempty"`
	// Specifications: Product attributes, each a name with one or more values, e.g. Main Material: TPU.
	Specifications []TemuProductItemSpecification `json:"specifications"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Temu product page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Variants: Variants (SKUs) of the product, each with its own price and stock. Every variant when variantsComplete is true; when it is false, only the one variant Temu's search listing shows.
	Variants []TemuProductItemVariant `json:"variants"`
	// VariantsComplete: True when variants lists every variant of the product. False when Temu's product page could not be read and the record was built from its search listing: variants then holds that listing's one variant, and stock, seller name and attributes are empty.
	VariantsComplete *bool `json:"variantsComplete,omitempty"`
	// Videos: Product video URLs; empty when the listing has none.
	Videos []string `json:"videos"`
}

// TemuProductItemSpecification is a generated object type.
type TemuProductItemSpecification struct {
	// Name: Attribute name.
	Name *string `json:"name,omitempty"`
	// Values: Attribute values.
	Values []string `json:"values,omitempty"`
}

// TemuProductItemVariant is a generated object type.
type TemuProductItemVariant struct {
	// Attributes: The options that define this variant.
	Attributes []TemuProductItemVariantAttribute `json:"attributes"`
	// Image: Image of this variant, or null when it has none.
	Image *string `json:"image,omitempty"`
	// InStock: Whether this variant can be bought, or null when not shown.
	InStock *bool `json:"inStock,omitempty"`
	// OriginalPrice: Price of this variant before the discount, or null when not shown.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price of this variant, or null when not shown.
	Price *float64 `json:"price,omitempty"`
	// QuantityAvailable: Units of this variant in stock, or null when not shown.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// SKUID: Temu variant id.
	SKUID string `json:"skuId"`
}

// TemuProductItemVariantAttribute is a generated object type.
type TemuProductItemVariantAttribute struct {
	// Name: Option name, e.g. Color.
	Name *string `json:"name,omitempty"`
	// Value: Option value, e.g. Red.
	Value *string `json:"value,omitempty"`
}

// TemuSearchInput is the request body for Temu Search (temu.search).
type TemuSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based results page of up to 40 products, 1 to 10. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "phone case".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TemuSearchData is the data payload for Temu Search (temu.search).
type TemuSearchData struct {
	// Items: Matching Temu product cards for the requested page. Populated whenever the provider has data for the entity.
	Items []TemuSearchItem `json:"items"`
	// NextPage: The page number to request next, or null on the last page.
	NextPage *int64 `json:"nextPage,omitempty"`
}

// TemuSearchItem is a generated object type.
type TemuSearchItem struct {
	// Brand: Brand name, or null when the product has none.
	Brand *string `json:"brand,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL, or null when the card shows none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LocalWarehouse: True when the product ships from a US warehouse, or null when not shown.
	LocalWarehouse *bool `json:"localWarehouse,omitempty"`
	// OriginalPrice: Price before the current discount, or null when not shown.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current price in USD as the card shows it, or null when no price is shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: Temu product id (goods_id); pass it to the Temu Product SKU. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when not shown.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// SKUID: Temu id of the variant the card shows, or null when not shown.
	SKUID *string `json:"skuId,omitempty"`
	// SoldCount: Units sold, read from Temu's rounded label, so "1.1K+ sold" comes back as 1100; null when not shown.
	SoldCount *int64 `json:"soldCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Temu product page URL (https://www.temu.com/goods.html?goods_id=<id>). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TemuNamespace exposes typed methods for the temu platform.
type TemuNamespace struct {
	client *Client
}

// Product calls Temu Product (slug "temu.product").
//
// Look up one Temu product by id in the US store and get its price range, units sold, rating, seller, attributes and its variants with their own price and stock in one normalized response. When Temu's product page cannot be read, only the search listing's one variant comes back and variantsComplete is false.
func (n *TemuNamespace) Product(ctx context.Context, input TemuProductInput, opts ...RequestOption) (*RunResult[TemuProductData], error) {
	return runTyped[TemuProductData](ctx, n.client, "temu.product", input, opts...)
}

// Search calls Temu Search (slug "temu.search").
//
// Search the Temu US store by keyword and get title, price, original price, units sold, rating, review count, brand and image for each product in one normalized response.
func (n *TemuNamespace) Search(ctx context.Context, input TemuSearchInput, opts ...RequestOption) (*RunResult[TemuSearchData], error) {
	return runTyped[TemuSearchData](ctx, n.client, "temu.search", input, opts...)
}
