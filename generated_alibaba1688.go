// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// Alibaba1688ProductInput is the request body for 1688 Product (alibaba_1688.product).
type Alibaba1688ProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// ProductID: 1688 offer id, the number in the offer URL (https://detail.1688.com/offer/<id>.html), e.g. 873514490218. The 1688 Search SKU returns it as productId.
	ProductID string `json:"productId"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `video`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// Alibaba1688ProductData is the data payload for 1688 Product (alibaba_1688.product).
type Alibaba1688ProductData struct {
	// Items: Offer detail records (one per requested offer). Populated whenever the provider has data for the entity.
	Items []Alibaba1688ProductItem `json:"items"`
}

// Alibaba1688ProductItem is a generated object type.
type Alibaba1688ProductItem struct {
	// Currency: Price currency code, normally "CNY". Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Images: All offer image URLs, primary first.
	Images []string `json:"images"`
	// MaxPrice: Highest variant price, or null when the serving source does not report it.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinOrderQuantity: Fewest units one order may buy, or null when not shown.
	MinOrderQuantity *int64 `json:"minOrderQuantity,omitempty"`
	// Price: Lowest wholesale price, in the currency given, or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: 1688 offer id. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// QuantityAvailable: Units in stock across all variants, or null when not shown.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// SoldCount: Units sold, or null when not shown. Populated whenever the provider has data for the entity.
	SoldCount *int64 `json:"soldCount,omitempty"`
	// Specifications: Offer attributes as name and value pairs, in Chinese.
	Specifications []Alibaba1688ProductItemSpecification `json:"specifications"`
	// SupplierName: Supplier company name, or null when not shown. Populated whenever the provider has data for the entity.
	SupplierName *string `json:"supplierName,omitempty"`
	// Title: Offer title, usually in Chinese. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Unit: Selling unit as 1688 shows it, e.g. "件" (piece), or null when not shown.
	Unit *string `json:"unit,omitempty"`
	// URL: 1688 offer page URL (https://detail.1688.com/offer/<id>.html). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Variants: Every variant (SKU) of the offer with its own price and stock.
	Variants []Alibaba1688ProductItemVariant `json:"variants"`
	// Video: Offer video URL, or null when the offer has none or the serving source does not report it.
	Video *string `json:"video,omitempty"`
}

// Alibaba1688ProductItemSpecification is a generated object type.
type Alibaba1688ProductItemSpecification struct {
	// Name: Attribute name.
	Name *string `json:"name,omitempty"`
	// Value: Attribute value.
	Value *string `json:"value,omitempty"`
}

// Alibaba1688ProductItemVariant is a generated object type.
type Alibaba1688ProductItemVariant struct {
	// Image: Image of this variant, or null when it has none or the serving source does not report it.
	Image *string `json:"image,omitempty"`
	// Name: The variant's options as 1688 names them, e.g. "Pro6蓝牙耳机 白色", or null when not shown.
	Name *string `json:"name,omitempty"`
	// Price: Price of this variant, or null when not shown.
	Price *float64 `json:"price,omitempty"`
	// QuantityAvailable: Units of this variant in stock, or null when not shown.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// SKUID: 1688 variant id.
	SKUID string `json:"skuId"`
}

// Alibaba1688SearchInput is the request body for 1688 Search (alibaba_1688.search).
type Alibaba1688SearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords in English or Chinese, e.g. "bluetooth earbuds"; English keywords return matching Chinese listings.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isSponsored`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// Alibaba1688SearchData is the data payload for 1688 Search (alibaba_1688.search).
type Alibaba1688SearchData struct {
	// Items: Matching 1688 offers, about 20 per search. Populated whenever the provider has data for the entity.
	Items []Alibaba1688SearchItem `json:"items"`
}

// Alibaba1688SearchItem is a generated object type.
type Alibaba1688SearchItem struct {
	// Currency: Price currency code, normally "CNY", or null when no price is shown. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary offer image URL, or null when the card shows none. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsSponsored: True when the card is a paid placement, or null when the serving source does not report it.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// Price: Lowest wholesale price, in the currency given, or null when not shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: 1688 offer id, the number in the offer URL; pass it to the 1688 Product SKU. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// RepurchaseRate: Share of buyers who ordered again, in percent (34.18 means 34.18%), or null when not shown.
	RepurchaseRate *float64 `json:"repurchaseRate,omitempty"`
	// ServiceTags: Service badges 1688 shows on the offer, in Chinese, e.g. "48H发货" (ships in 48 hours); empty when none.
	ServiceTags []string `json:"serviceTags"`
	// SupplierName: Supplier company name, or null when not shown. Populated whenever the provider has data for the entity.
	SupplierName *string `json:"supplierName,omitempty"`
	// SupplierYears: Years the supplier has sold on 1688, or null when not shown.
	SupplierYears *int64 `json:"supplierYears,omitempty"`
	// Title: Offer title, usually in Chinese. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Unit: Selling unit as 1688 shows it, e.g. "件" (piece), or null when the serving source does not report it.
	Unit *string `json:"unit,omitempty"`
	// URL: 1688 offer page URL (https://detail.1688.com/offer/<id>.html). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// Alibaba1688Namespace exposes typed methods for the alibaba1688 platform.
type Alibaba1688Namespace struct {
	client *Client
}

// Product calls 1688 Product (slug "alibaba_1688.product").
//
// Look up one 1688.com wholesale offer by id and get its CNY price, minimum order, stock, units sold, supplier, specifications and every variant with its own price and stock in one normalized response.
func (n *Alibaba1688Namespace) Product(ctx context.Context, input Alibaba1688ProductInput, opts ...RequestOption) (*RunResult[Alibaba1688ProductData], error) {
	return runTyped[Alibaba1688ProductData](ctx, n.client, "alibaba_1688.product", input, opts...)
}

// Search calls 1688 Search (slug "alibaba_1688.search").
//
// Search 1688.com, Alibaba's China wholesale marketplace, by keyword (English or Chinese) and get title, wholesale price in CNY, supplier, supplier years and repurchase rate for each offer in one normalized response.
func (n *Alibaba1688Namespace) Search(ctx context.Context, input Alibaba1688SearchInput, opts ...RequestOption) (*RunResult[Alibaba1688SearchData], error) {
	return runTyped[Alibaba1688SearchData](ctx, n.client, "alibaba_1688.search", input, opts...)
}
