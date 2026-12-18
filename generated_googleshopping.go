// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GoogleShoppingSearchInput is the request body for Google Shopping Search (google_shopping.search).
type GoogleShoppingSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Condition: Only return products in this condition (e.g. "USED"); defaults to any condition.
	Condition *string `json:"condition,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code for localized results (e.g. "us", "gb", "de").
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: ISO 639-1 language code for results (e.g. "en", "es", "fr").
	Language *string `json:"language,omitempty"`
	// Limit: Maximum number of results to return (1-10, default 10).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Product name, brand, or keywords to search for (e.g. "Nike running shoes").
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `listPriceText` or `discountPercent`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order for results (e.g. "LOWEST_PRICE"); defaults to relevance.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleShoppingSearchData is the data payload for Google Shopping Search (google_shopping.search).
type GoogleShoppingSearchData struct {
	// Items: Matching Google Shopping product offers. Populated whenever the provider has data for the entity.
	Items []GoogleShoppingSearchItem `json:"items"`
}

// GoogleShoppingSearchItem is a generated object type.
type GoogleShoppingSearchItem struct {
	// Brand: Product brand; empty when not reported.
	Brand *string `json:"brand,omitempty"`
	// Currency: Price currency code, e.g. "USD"; empty when not reported.
	Currency *string `json:"currency,omitempty"`
	// DiscountPercent: Discount label when on sale, e.g. "23% OFF"; empty otherwise.
	DiscountPercent *string `json:"discountPercent,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ListPrice: Pre-discount list price as a numeric amount; 0 when not on sale or reported only as text.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// ListPriceText: Pre-discount list price as displayed, e.g. "$130"; empty when not applicable.
	ListPriceText *string `json:"listPriceText,omitempty"`
	// Price: Current price as a numeric amount; 0 when the lane reports price only as text (see priceText).
	Price *float64 `json:"price,omitempty"`
	// PriceText: Current price as displayed, e.g. "$99.99"; empty when the lane reports a numeric price instead.
	PriceText *string `json:"priceText,omitempty"`
	// ProductID: Provider product identifier.
	ProductID *string `json:"productId,omitempty"`
	// Rating: Average product rating, 0-5; null when unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of ratings / reviews; null when none reported.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Seller: Store / seller name offering the product, e.g. "Target".
	Seller *string `json:"seller,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Google Shopping product page URL (query retained; it encodes the product identity). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GoogleShoppingNamespace exposes typed methods for the googleShopping platform.
type GoogleShoppingNamespace struct {
	client *Client
}

// Search calls Google Shopping Search (slug "google_shopping.search").
//
// Search Google Shopping by keyword and get up to 10 product offers (title, price, store, rating, and link), localized by country and language.
func (n *GoogleShoppingNamespace) Search(ctx context.Context, input GoogleShoppingSearchInput, opts ...RequestOption) (*RunResult[GoogleShoppingSearchData], error) {
	return runTyped[GoogleShoppingSearchData](ctx, n.client, "google_shopping.search", input, opts...)
}
