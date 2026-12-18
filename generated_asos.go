// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AsosProductInput is the request body for ASOS Product (asos.product).
type AsosProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `sizeGuide`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: ASOS product page URL, e.g. https://www.asos.com/pullbear/pullbear-casual-trainers-in-white/prd/211299341, or the short form https://www.asos.com/prd/211299341. The store is read from the URL path (/us/, /au/, /de/ and so on; none means the UK store), and prices come back in that store's currency.
	URL string `json:"url"`
}

// AsosProductData is the data payload for ASOS Product (asos.product).
type AsosProductData struct {
	// Items: Product detail records (one per requested product URL). Populated whenever the provider has data for the entity.
	Items []AsosProductItem `json:"items"`
}

// AsosProductItem is a generated object type.
type AsosProductItem struct {
	// Brand: Brand name, or null when not reported. Populated whenever the provider has data for the entity.
	Brand *string `json:"brand,omitempty"`
	// CareInstructions: Care instructions as ASOS lists them, e.g. "Machine wash according to instructions on care label", or null when not listed.
	CareInstructions *string `json:"careInstructions,omitempty"`
	// Colour: Colour name as ASOS lists it, or null when not reported.
	Colour *string `json:"colour,omitempty"`
	// Currency: Price currency code, e.g. "GBP" or "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description as ASOS publishes it (HTML), or null when the listing has none.
	Description *string `json:"description,omitempty"`
	// Gender: Department the product is listed under, e.g. "Men" or "Women", or null when not reported.
	Gender *string `json:"gender,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, primary first.
	Images []string `json:"images,omitempty"`
	// InStock: True when at least one size is in stock, false when none is, or null when not reported.
	InStock *bool `json:"inStock,omitempty"`
	// IsDiscontinued: True when ASOS has discontinued the product, or null when not reported.
	IsDiscontinued *bool `json:"isDiscontinued,omitempty"`
	// Materials: ASOS's "About me" section: fabric and material composition, as HTML, or null when not listed.
	Materials *string `json:"materials,omitempty"`
	// Price: Current price in the store's currency, or null when no price is shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: ASOS product id. Populated whenever the provider has data for the entity.
	ProductID *string `json:"productId,omitempty"`
	// SizeGuide: Link to the ASOS size guide for this product, or null when the serving source does not report one.
	SizeGuide *string `json:"sizeGuide,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: ASOS product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Variants: One entry per size the product is sold in.
	Variants []AsosProductItemVariant `json:"variants,omitempty"`
}

// AsosProductItemVariant is a generated object type.
type AsosProductItemVariant struct {
	// Colour: Colour of this variant as ASOS lists it, or null when not reported.
	Colour *string `json:"colour,omitempty"`
	// Currency: Currency code of this size's price, e.g. "GBP", or null when not shown.
	Currency *string `json:"currency,omitempty"`
	// Ean: EAN barcode of this size, or null when not reported.
	Ean *string `json:"ean,omitempty"`
	// InStock: True when this size is in stock, or null when not reported.
	InStock *bool `json:"inStock,omitempty"`
	// Price: Current price of this size in the store's currency, or null when not shown.
	Price *float64 `json:"price,omitempty"`
	// Size: Size label as ASOS shows it, e.g. "UK 8", or null when not reported.
	Size *string `json:"size,omitempty"`
	// SKU: ASOS SKU of this size, or null when not reported.
	SKU *string `json:"sku,omitempty"`
	// VariantID: ASOS variant id of this size, or null when not reported.
	VariantID *string `json:"variantId,omitempty"`
}

// AsosSearchInput is the request body for ASOS Search (asos.search).
type AsosSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: ASOS country store to search, which also sets the price currency (gb GBP, us USD, au AUD, de/fr/it/es/nl EUR, se SEK, dk DKK, pl PLN); defaults to gb, the UK store. Product ids and URLs are store-specific.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum product price, in the store's currency.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum product price, in the store's currency.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page of 48 products. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "white sneakers" or "summer dress".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `inStock`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result sort order; omit for ASOS's recommended order (e.g. new for newest arrivals first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AsosSearchData is the data payload for ASOS Search (asos.search).
type AsosSearchData struct {
	// HasMore: True when another page of results follows this one (request it with page + 1), or null when not reported.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Matching ASOS product records for the requested page. Populated whenever the provider has data for the entity.
	Items []AsosSearchItem `json:"items"`
	// TotalResults: Total number of matching products ASOS reports for the query, or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// AsosSearchItem is a generated object type.
type AsosSearchItem struct {
	// Brand: Brand name, or null when not reported.
	Brand *string `json:"brand,omitempty"`
	// Colour: Colour name as ASOS lists it, or null when not reported.
	Colour *string `json:"colour,omitempty"`
	// ColourWayID: Id of the colourway this result shows; it appears as #colourWayId-<id> in ASOS product links. Null when not reported.
	ColourWayID *string `json:"colourWayId,omitempty"`
	// Currency: Price currency code, e.g. "GBP" or "USD", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, primary first.
	Images []string `json:"images,omitempty"`
	// InStock: True when the product is in stock, false when it is not, or null when the serving source does not report stock in search results.
	InStock *bool `json:"inStock,omitempty"`
	// ListPrice: Previous price when the product is marked down, or null when it is not.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Position: 1-based position of the result in this page.
	Position *int64 `json:"position,omitempty"`
	// Price: Current price in the store's currency, or null when the result shows no price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductCode: ASOS product code (the style number printed on the product page), or null when not reported.
	ProductCode *string `json:"productCode,omitempty"`
	// ProductID: ASOS product id, the number after /prd/ in the product URL; use the product URL with the ASOS Product SKU. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// SellingFast: True when ASOS flags the product as selling fast, or null when not reported.
	SellingFast *bool `json:"sellingFast,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: ASOS product page URL in the searched store, with tracking and colour fragments removed. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// AsosNamespace exposes typed methods for the asos platform.
type AsosNamespace struct {
	client *Client
}

// Product calls ASOS Product (slug "asos.product").
//
// Fetch an ASOS product by URL from any of its 11 country stores and get title, price, brand, colour, description, images, and per-size stock in one normalized response.
func (n *AsosNamespace) Product(ctx context.Context, input AsosProductInput, opts ...RequestOption) (*RunResult[AsosProductData], error) {
	return runTyped[AsosProductData](ctx, n.client, "asos.product", input, opts...)
}

// Search calls ASOS Search (slug "asos.search").
//
// Search ASOS by keyword in any of its 11 country stores with optional sort, price-range, and page filters and get title, price, brand, and colour for each product in one normalized response.
func (n *AsosNamespace) Search(ctx context.Context, input AsosSearchInput, opts ...RequestOption) (*RunResult[AsosSearchData], error) {
	return runTyped[AsosSearchData](ctx, n.client, "asos.search", input, opts...)
}
