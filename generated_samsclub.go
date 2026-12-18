// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SamsclubProductInput is the request body for Sam's Club Product (samsclub.product).
type SamsclubProductInput struct {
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
	// URL: Sam's Club product page URL, e.g. https://www.samsclub.com/ip/Bounty-Select-A-Size-2-Ply-Paper-Towels-12-Rolls-110-sheets-roll/18040450426. Prices and stock are those of Sam's Club's default club.
	URL string `json:"url"`
}

// SamsclubProductData is the data payload for Sam's Club Product (samsclub.product).
type SamsclubProductData struct {
	// Items: Product detail records (one per requested product URL). Populated whenever the provider has data for the entity.
	Items []SamsclubProductItem `json:"items"`
}

// SamsclubProductItem is a generated object type.
type SamsclubProductItem struct {
	// Availability: Stock status as Sam's Club reports it, e.g. "IN_STOCK", or null when not reported.
	Availability *string `json:"availability,omitempty"`
	// Brand: Brand name, or null when not reported.
	Brand *string `json:"brand,omitempty"`
	// ClubName: Name of the Sam's Club location the price and stock come from, e.g. "Dallas Sam's Club", or null when not reported.
	ClubName *string `json:"clubName,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description text, or null when the listing has none.
	Description *string `json:"description,omitempty"`
	// Highlights: Key facts Sam's Club highlights on the product page.
	Highlights []SamsclubProductItemHighlight `json:"highlights,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All product image URLs, primary first.
	Images []string `json:"images,omitempty"`
	// ItemID: Sam's Club item id. Populated whenever the provider has data for the entity.
	ItemID *string `json:"itemId,omitempty"`
	// ListPrice: Price before Instant Savings, or null when the product is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// MemberLimit: Most units one member may buy, or null when no limit is shown.
	MemberLimit *int64 `json:"memberLimit,omitempty"`
	// Model: Manufacturer model number, or null when not reported.
	Model *string `json:"model,omitempty"`
	// OrderLimit: Most units one order may contain, or null when no limit is shown.
	OrderLimit *int64 `json:"orderLimit,omitempty"`
	// Price: Current member price in USD, or null when no price is shown. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// RatingDistribution: Number of reviews at each star rating, keyed "1" through "5".
	RatingDistribution map[string]int64 `json:"ratingDistribution,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when the product has none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UnitPrice: Unit price as Sam's Club shows it, e.g. "$0.04/sft", or null when not shown.
	UnitPrice *string `json:"unitPrice,omitempty"`
	// Upc: Universal Product Code, or null when not reported.
	Upc *string `json:"upc,omitempty"`
	// URL: Sam's Club product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// SamsclubProductItemHighlight is a generated object type.
type SamsclubProductItemHighlight struct {
	// Label: Highlight name, e.g. "Brand".
	Label *string `json:"label,omitempty"`
	// Value: Highlight value, e.g. "Bounty".
	Value *string `json:"value,omitempty"`
}

// SamsclubSearchInput is the request body for Sam's Club Search (samsclub.search).
type SamsclubSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Optional maximum member price in USD.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum member price in USD.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page of about 40 to 50 products. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "paper towels" or "tv".
	Query string `json:"query"`
	// Sort: Result sort order; omit for Sam's Club's Best Match (e.g. price_low sorts by lowest price first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SamsclubSearchData is the data payload for Sam's Club Search (samsclub.search).
type SamsclubSearchData struct {
	// HasMore: True when another page of results follows this one (request it with page + 1), or null when not reported.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Matching Sam's Club product records for the requested page, sponsored tiles left out. Prices are those of Sam's Club's default club. Populated whenever the provider has data for the entity.
	Items []SamsclubSearchItem `json:"items"`
	// TotalResults: Number of organic products Sam's Club returns for the query (sponsored tiles are left out), or null when not reported.
	TotalResults *int64 `json:"totalResults,omitempty"`
	// TotalResultsExact: True when totalResults is an exact count, false when it is an estimate, or null when not reported.
	TotalResultsExact *bool `json:"totalResultsExact,omitempty"`
}

// SamsclubSearchItem is a generated object type.
type SamsclubSearchItem struct {
	// Availability: Stock status as Sam's Club reports it, e.g. "IN_STOCK", or null when not reported.
	Availability *string `json:"availability,omitempty"`
	// Currency: Price currency code, e.g. "USD", or null when no price is shown.
	Currency *string `json:"currency,omitempty"`
	// Fulfillment: Ways the item can be fulfilled at the pickup club, e.g. "PICKUP", "DELIVERY", "SHIPPING"; empty when none is offered.
	Fulfillment []string `json:"fulfillment,omitempty"`
	// Image: Primary product image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ItemID: Sam's Club item id, the number at the end of a samsclub.com/ip/ URL; use the product URL with the Sam's Club Product SKU. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListPrice: Price before Instant Savings, or null when the product is not discounted.
	ListPrice *float64 `json:"listPrice,omitempty"`
	// PickupClubID: Id of the Sam's Club location whose stock and fulfillment the result reflects, or null when not reported.
	PickupClubID *string `json:"pickupClubId,omitempty"`
	// Position: 1-based organic position of the result in this page.
	Position *int64 `json:"position,omitempty"`
	// Price: Current member price in USD, or null when the result shows no price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// Promotions: Promotion labels shown on the result, e.g. "$40 off" or "Sam's Cash Offer"; empty when none.
	Promotions []string `json:"promotions,omitempty"`
	// Rating: Average customer rating, 0-5, or null when the product is unrated.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewsCount: Number of customer reviews, or null when the product has none.
	ReviewsCount *int64 `json:"reviewsCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Sam's Club product page URL with tracking query parameters removed. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// SamsclubNamespace exposes typed methods for the samsclub platform.
type SamsclubNamespace struct {
	client *Client
}

// Product calls Sam's Club Product (slug "samsclub.product").
//
// Fetch a SamsClub.com product by URL and get title, member price, stock, brand, model, UPC, rating, description, and images in one normalized response.
func (n *SamsclubNamespace) Product(ctx context.Context, input SamsclubProductInput, opts ...RequestOption) (*RunResult[SamsclubProductData], error) {
	return runTyped[SamsclubProductData](ctx, n.client, "samsclub.product", input, opts...)
}

// Search calls Sam's Club Search (slug "samsclub.search").
//
// Search SamsClub.com by keyword with optional sort, price-range, and page filters and get title, member price, stock, and rating for each product in one normalized response.
func (n *SamsclubNamespace) Search(ctx context.Context, input SamsclubSearchInput, opts ...RequestOption) (*RunResult[SamsclubSearchData], error) {
	return runTyped[SamsclubSearchData](ctx, n.client, "samsclub.search", input, opts...)
}
