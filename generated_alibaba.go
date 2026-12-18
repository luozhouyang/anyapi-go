// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// AlibabaSearchInput is the request body for Alibaba Search (alibaba.search).
type AlibabaSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-25, default 25). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keywords to search for on Alibaba (e.g. "bluetooth speaker wholesale").
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `companyId` or `isSponsored`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// AlibabaSearchData is the data payload for Alibaba Search (alibaba.search).
type AlibabaSearchData struct {
	// Items: Matching Alibaba wholesale listings. Populated whenever the provider has data for the entity.
	Items []AlibabaSearchItem `json:"items"`
}

// AlibabaSearchItem is a generated object type.
type AlibabaSearchItem struct {
	// CompanyID: Alibaba supplier company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CountryCode: Supplier country ISO code, e.g. "CN".
	CountryCode *string `json:"countryCode,omitempty"`
	// Currency: Price currency symbol or code, e.g. "$".
	Currency *string `json:"currency,omitempty"`
	// Image: Primary product image URL.
	Image *string `json:"image,omitempty"`
	// Images: Product image URLs.
	Images []string `json:"images,omitempty"`
	// IsSponsored: True when the listing is a paid placement.
	IsSponsored *bool `json:"isSponsored,omitempty"`
	// Moq: Minimum order quantity text, e.g. "Min. order: 1 piece".
	Moq *string `json:"moq,omitempty"`
	// Price: Lowest price in the displayed range, as a numeric amount; 0 when Alibaba shows no price.
	Price *float64 `json:"price,omitempty"`
	// PriceText: Price or price range as displayed, e.g. "$40.80-45.80" (Alibaba lists ranges, not a single numeric value).
	PriceText *string `json:"priceText,omitempty"`
	// ProductID: Alibaba product identifier.
	ProductID *string `json:"productId,omitempty"`
	// PromotionPrice: Discounted promotional price when the listing is on sale; empty otherwise.
	PromotionPrice *string `json:"promotionPrice,omitempty"`
	// Rating: Average buyer review score, 0-5; null when Alibaba shows no review score for the supplier.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of buyer reviews; null when Alibaba shows no review count for the supplier.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// SupplierName: Supplier / company name.
	SupplierName *string `json:"supplierName,omitempty"`
	// SupplierURL: Supplier storefront URL on Alibaba.
	SupplierURL *string `json:"supplierUrl,omitempty"`
	// SupplierYears: Gold Supplier tenure text, e.g. "3 yrs"; empty when not a Gold Supplier.
	SupplierYears *string `json:"supplierYears,omitempty"`
	// Title: Listing title as shown on Alibaba (may contain the supplier's inline markup). Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical product detail page URL (tracking query params stripped). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// AlibabaNamespace exposes typed methods for the alibaba platform.
type AlibabaNamespace struct {
	client *Client
}

// Search calls Alibaba Search (slug "alibaba.search").
//
// Search Alibaba by keyword and get up to 25 wholesale listings (title, price range, minimum order, and supplier) in one normalized response.
func (n *AlibabaNamespace) Search(ctx context.Context, input AlibabaSearchInput, opts ...RequestOption) (*RunResult[AlibabaSearchData], error) {
	return runTyped[AlibabaSearchData](ctx, n.client, "alibaba.search", input, opts...)
}
