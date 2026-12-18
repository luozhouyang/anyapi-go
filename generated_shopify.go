// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// ShopifyProductInput is the request body for Shopify Product (shopify.product).
type ShopifyProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: Product handle, the slug after /products/ in the product URL, e.g. anytime-ankle-sock-natural-grey-heather; the full product page URL also works.
	Product string `json:"product"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Store: Domain or URL of a public Shopify store, e.g. allbirds.com or https://kith.com. A store on its own domain is addressed by that domain.
	Store string `json:"store"`
}

// ShopifyProductData is the data payload for Shopify Product (shopify.product).
type ShopifyProductData struct {
	// Items: The requested product (one record). Populated whenever the provider has data for the entity.
	Items []ShopifyProductItem `json:"items"`
}

// ShopifyProductItem is a generated object type.
type ShopifyProductItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) when the product was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when the store does not state it.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description as plain text, or null when the product has none.
	Description *string `json:"description,omitempty"`
	// Handle: Product handle, the slug after /products/ in the product URL; pass it to the Shopify Product SKU for the full product. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Main product image URL, or null when the product has no image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, main image first; empty when the product has none. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// InStock: True when at least one variant can be bought now. Populated whenever the provider has data for the entity.
	InStock bool `json:"inStock"`
	// ListPrice: Lowest regular (compare-at) price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// OnSale: True when at least one variant is priced below its regular price. Populated whenever the provider has data for the entity.
	OnSale bool `json:"onSale"`
	// Options: Options the variants differ by, e.g. Size or Color, each with its values; empty when the product has a single variant.
	Options []ShopifyProductItemOption `json:"options,omitempty"`
	// Price: Lowest variant price in the store's currency. Populated whenever the provider has data for the entity.
	Price float64 `json:"price"`
	// PriceMax: Highest variant price in the store's currency; equals price when every variant costs the same. Populated whenever the provider has data for the entity.
	PriceMax float64 `json:"priceMax"`
	// ProductID: Shopify product id. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// ProductType: Product type the store assigns, e.g. "Shoes", or null when it sets none.
	ProductType *string `json:"productType,omitempty"`
	// PublishedUtc: UTC epoch timestamp in seconds (Unix time) when the product was published to the store. Multiply by 1000 for a JS Date in milliseconds.
	PublishedUtc *float64 `json:"publishedUtc,omitempty"`
	// Tags: Tags the store attaches to the product, as the store writes them; empty when it has none. Populated whenever the provider has data for the entity.
	Tags []string `json:"tags,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time) when the product was last updated. Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Variants: Every purchasable variant of the product, e.g. one per size and color. Populated whenever the provider has data for the entity.
	Variants []ShopifyProductItemVariant `json:"variants,omitempty"`
	// Vendor: Vendor (brand) the store lists the product under, or null when it sets none. Populated whenever the provider has data for the entity.
	Vendor *string `json:"vendor,omitempty"`
}

// ShopifyProductItemOption is a generated object type.
type ShopifyProductItemOption struct {
	// Name: Option name, e.g. "Size".
	Name string `json:"name"`
	// Values: Values the option takes, in the store's order.
	Values []string `json:"values"`
}

// ShopifyProductItemVariant is a generated object type.
type ShopifyProductItemVariant struct {
	// InStock: True when this variant can be bought now.
	InStock bool `json:"inStock"`
	// ListPrice: Regular (compare-at) price when the variant's product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Options: This variant's value for each of the product's options, in option order.
	Options []string `json:"options,omitempty"`
	// Price: Variant price in the store's currency.
	Price float64 `json:"price"`
	// SKU: The store's SKU code for the variant, or null when it sets none.
	SKU *string `json:"sku,omitempty"`
	// Title: Variant title, its option values joined, e.g. "10 / Black".
	Title string `json:"title"`
	// VariantID: Shopify variant id.
	VariantID string `json:"variantId"`
}

// ShopifyProductsInput is the request body for Shopify Store Products (shopify.products).
type ShopifyProductsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Products the store is asked for per page (1-250, default 250). The filters below are applied to that page, so a filtered page can hold fewer, even none while hasMore is true.
	Limit *int64 `json:"limit,omitempty"`
	// MaxPrice: Only products priced at or below this, in the store's currency.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Only products priced at or above this, in the store's currency.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// OnlyInStock: Only products with at least one variant in stock.
	OnlyInStock *bool `json:"onlyInStock,omitempty"`
	// OnlyOnSale: Only products with at least one discounted variant.
	OnlyOnSale *bool `json:"onlyOnSale,omitempty"`
	// Page: 1-based page of the store's product list. Each page is billed as one request. Shopify serves only a store's first 25,000 products, so page times limit can reach at most 25,000.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProductType: Only products whose product type contains this text, e.g. "Shoes".
	ProductType *string `json:"productType,omitempty"`
	// PublishedWithinDays: Only products published to the store within the last this many days.
	PublishedWithinDays *int64 `json:"publishedWithinDays,omitempty"`
	// SKUContains: Only products with a variant whose SKU code contains this text.
	SKUContains *string `json:"skuContains,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Store: Domain or URL of a public Shopify store, e.g. allbirds.com or https://kith.com. A store on its own domain is addressed by that domain.
	Store string `json:"store"`
	// Tags: Only products carrying at least one of these tags.
	Tags []string `json:"tags,omitempty"`
	// TitleContains: Only products whose title contains this text.
	TitleContains *string `json:"titleContains,omitempty"`
	// Vendor: Only products whose vendor (brand) contains this text.
	Vendor *string `json:"vendor,omitempty"`
}

// ShopifyProductsData is the data payload for Shopify Store Products (shopify.products).
type ShopifyProductsData struct {
	// HasMore: True when another page of the store's products follows this one (request it with page + 1), even when filters left this page empty; null when not reported.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Products on the requested page, after any filters. Populated whenever the provider has data for the entity.
	Items []ShopifyProductsItem `json:"items"`
}

// ShopifyProductsItem is a generated object type.
type ShopifyProductsItem struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) when the product was created. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when the store does not state it.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description as plain text, or null when the product has none.
	Description *string `json:"description,omitempty"`
	// Handle: Product handle, the slug after /products/ in the product URL; pass it to the Shopify Product SKU for the full product. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Main product image URL, or null when the product has no image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, main image first; empty when the product has none. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// InStock: True when at least one variant can be bought now. Populated whenever the provider has data for the entity.
	InStock bool `json:"inStock"`
	// ListPrice: Lowest regular (compare-at) price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// OnSale: True when at least one variant is priced below its regular price. Populated whenever the provider has data for the entity.
	OnSale bool `json:"onSale"`
	// Options: Options the variants differ by, e.g. Size or Color, each with its values; empty when the product has a single variant.
	Options []ShopifyProductsItemOption `json:"options,omitempty"`
	// Price: Lowest variant price in the store's currency. Populated whenever the provider has data for the entity.
	Price float64 `json:"price"`
	// PriceMax: Highest variant price in the store's currency; equals price when every variant costs the same. Populated whenever the provider has data for the entity.
	PriceMax float64 `json:"priceMax"`
	// ProductID: Shopify product id. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// ProductType: Product type the store assigns, e.g. "Shoes", or null when it sets none.
	ProductType *string `json:"productType,omitempty"`
	// PublishedUtc: UTC epoch timestamp in seconds (Unix time) when the product was published to the store. Multiply by 1000 for a JS Date in milliseconds.
	PublishedUtc *float64 `json:"publishedUtc,omitempty"`
	// Tags: Tags the store attaches to the product, as the store writes them; empty when it has none. Populated whenever the provider has data for the entity.
	Tags []string `json:"tags,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time) when the product was last updated. Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Variants: Every purchasable variant of the product, e.g. one per size and color. Populated whenever the provider has data for the entity.
	Variants []ShopifyProductsItemVariant `json:"variants,omitempty"`
	// Vendor: Vendor (brand) the store lists the product under, or null when it sets none. Populated whenever the provider has data for the entity.
	Vendor *string `json:"vendor,omitempty"`
}

// ShopifyProductsItemOption is a generated object type.
type ShopifyProductsItemOption struct {
	// Name: Option name, e.g. "Size".
	Name string `json:"name"`
	// Values: Values the option takes, in the store's order.
	Values []string `json:"values"`
}

// ShopifyProductsItemVariant is a generated object type.
type ShopifyProductsItemVariant struct {
	// InStock: True when this variant can be bought now.
	InStock bool `json:"inStock"`
	// ListPrice: Regular (compare-at) price when the variant's product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// Options: This variant's value for each of the product's options, in option order.
	Options []string `json:"options,omitempty"`
	// Price: Variant price in the store's currency.
	Price float64 `json:"price"`
	// SKU: The store's SKU code for the variant, or null when it sets none.
	SKU *string `json:"sku,omitempty"`
	// Title: Variant title, its option values joined, e.g. "10 / Black".
	Title string `json:"title"`
	// VariantID: Shopify variant id.
	VariantID string `json:"variantId"`
}

// ShopifySearchInput is the request body for Shopify Store Search (shopify.search).
type ShopifySearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "wool" or "hoodie".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Store: Domain or URL of a public Shopify store, e.g. allbirds.com or https://kith.com. A store on its own domain is addressed by that domain.
	Store string `json:"store"`
}

// ShopifySearchData is the data payload for Shopify Store Search (shopify.search).
type ShopifySearchData struct {
	// Items: The store's top matches for the query, in its own order; Shopify's store search returns at most 10. Populated whenever the provider has data for the entity.
	Items []ShopifySearchItem `json:"items"`
}

// ShopifySearchItem is a generated object type.
type ShopifySearchItem struct {
	// Currency: Price currency code, e.g. "USD", or null when the store does not state it.
	Currency *string `json:"currency,omitempty"`
	// Handle: Product handle, the slug after /products/ in the product URL; pass it to the Shopify Product SKU for the full product. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Main product image URL, or null when the product has no image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, main image first; empty when the product has none. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// InStock: True when at least one variant can be bought now. Populated whenever the provider has data for the entity.
	InStock bool `json:"inStock"`
	// ListPrice: Lowest regular (compare-at) price when the product is on sale, or null when it is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// OnSale: True when at least one variant is priced below its regular price. Populated whenever the provider has data for the entity.
	OnSale bool `json:"onSale"`
	// Price: Lowest variant price in the store's currency. Populated whenever the provider has data for the entity.
	Price float64 `json:"price"`
	// PriceMax: Highest variant price in the store's currency; equals price when every variant costs the same. Populated whenever the provider has data for the entity.
	PriceMax float64 `json:"priceMax"`
	// ProductID: Shopify product id. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// ProductType: Product type the store assigns, e.g. "Shoes", or null when it sets none.
	ProductType *string `json:"productType,omitempty"`
	// Tags: Tags the store attaches to the product, as the store writes them; empty when it has none. Populated whenever the provider has data for the entity.
	Tags []string `json:"tags,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Vendor: Vendor (brand) the store lists the product under, or null when it sets none. Populated whenever the provider has data for the entity.
	Vendor *string `json:"vendor,omitempty"`
}

// ShopifyStoreInput is the request body for Shopify Store Profile (shopify.store).
type ShopifyStoreInput struct {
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
	// Store: Domain or URL of a public Shopify store, e.g. allbirds.com or https://kith.com. A store on its own domain is addressed by that domain.
	Store string `json:"store"`
}

// ShopifyStoreData is the data payload for Shopify Store Profile (shopify.store).
type ShopifyStoreData struct {
	// Items: The requested store (one record). Populated whenever the provider has data for the entity.
	Items []ShopifyStoreItem `json:"items"`
}

// ShopifyStoreItem is a generated object type.
type ShopifyStoreItem struct {
	// City: City of the store's business address, or null when not reported.
	City *string `json:"city,omitempty"`
	// CollectionsCount: Number of collections the store publishes, as the store reports it, or null when not reported. Populated whenever the provider has data for the entity.
	CollectionsCount *int64 `json:"collectionsCount,omitempty"`
	// Country: Two-letter country code of the store's business address, or null when not reported. Populated whenever the provider has data for the entity.
	Country *string `json:"country,omitempty"`
	// Currency: The store's currency code, e.g. "USD". Populated whenever the provider has data for the entity.
	Currency string `json:"currency"`
	// Description: Store description as the store publishes it, or null when it has none.
	Description *string `json:"description,omitempty"`
	// Domain: The store's primary domain, e.g. www.allbirds.com. Populated whenever the provider has data for the entity.
	Domain string `json:"domain"`
	// Name: Store name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ProductsCount: Number of products the store publishes, as the store reports it, or null when not reported. Populated whenever the provider has data for the entity.
	ProductsCount *int64 `json:"productsCount,omitempty"`
	// Region: State or province of the store's business address, or null when not reported.
	Region *string `json:"region,omitempty"`
	// ShipsToCountries: Two-letter codes of the countries the store ships to; empty when not reported.
	ShipsToCountries []string `json:"shipsToCountries,omitempty"`
	// ShopifyDomain: The store's myshopify.com domain, or null when not reported.
	ShopifyDomain *string `json:"shopifyDomain,omitempty"`
	// SocialLinks: Social profile URLs the store links to; empty when it lists none.
	SocialLinks []string `json:"socialLinks,omitempty"`
	// URL: Store home page URL, or null when not reported.
	URL *string `json:"url,omitempty"`
}

// ShopifyNamespace exposes typed methods for the shopify platform.
type ShopifyNamespace struct {
	client *Client
}

// Product calls Shopify Product (slug "shopify.product").
//
// Look up one product on any public Shopify store by its handle or product page URL and get title, vendor, type, tags, description, price range, sale price, stock, images, options and every variant's SKU, price and stock in one normalized response.
func (n *ShopifyNamespace) Product(ctx context.Context, input ShopifyProductInput, opts ...RequestOption) (*RunResult[ShopifyProductData], error) {
	return runTyped[ShopifyProductData](ctx, n.client, "shopify.product", input, opts...)
}

// Products calls Shopify Store Products (slug "shopify.products").
//
// List the products of any public Shopify store by its domain, a page at a time, with title, vendor, type, tags, price range, sale price, stock, images, options and every variant's SKU, price and stock. Filter by vendor, type, tag, title, SKU, price, sale, stock or recent arrivals. A domain that is not a public Shopify store comes back not found.
func (n *ShopifyNamespace) Products(ctx context.Context, input ShopifyProductsInput, opts ...RequestOption) (*RunResult[ShopifyProductsData], error) {
	return runTyped[ShopifyProductsData](ctx, n.client, "shopify.products", input, opts...)
}

// Search calls Shopify Store Search (slug "shopify.search").
//
// Search one public Shopify store's products by keyword with the store's own search and get its top matches with title, vendor, type, tags, price range, sale price, stock and images. A domain that is not a public Shopify store comes back not found.
func (n *ShopifyNamespace) Search(ctx context.Context, input ShopifySearchInput, opts ...RequestOption) (*RunResult[ShopifySearchData], error) {
	return runTyped[ShopifySearchData](ctx, n.client, "shopify.search", input, opts...)
}

// Store calls Shopify Store Profile (slug "shopify.store").
//
// Look up any public Shopify store by its domain and get its name, description, currency, country and city, the countries it ships to, its published product and collection counts and its social links in one normalized response. A domain that is not a public Shopify store comes back not found.
func (n *ShopifyNamespace) Store(ctx context.Context, input ShopifyStoreInput, opts ...RequestOption) (*RunResult[ShopifyStoreData], error) {
	return runTyped[ShopifyStoreData](ctx, n.client, "shopify.store", input, opts...)
}
