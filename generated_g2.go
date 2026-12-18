// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// G2AlternativesInput is the request body for G2 Alternatives (g2.alternatives).
type G2AlternativesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: G2 product slug or URL (e.g. slack or https://www.g2.com/products/slack).
	Product string `json:"product"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// G2AlternativesData is the data payload for G2 Alternatives (g2.alternatives).
type G2AlternativesData struct {
	// Items: Alternatives in the order G2 ranks them. Populated whenever the provider has data for the entity.
	Items []G2AlternativesItem `json:"items"`
}

// G2AlternativesItem is a generated object type.
//
// One alternative G2 lists for the product.
type G2AlternativesItem struct {
	// Description: Product description, or null when not given.
	Description *string `json:"description,omitempty"`
	// Image: Product logo URL, or null when there is none.
	Image *string `json:"image,omitempty"`
	// Name: Product name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Position: Rank on G2's alternatives page, starting at 1. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// Rating: Average G2 star rating out of 5, or null when it has none.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of G2 reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// ReviewersSay: What G2 reviewers say about it compared with the product asked about, for example "Easier to admin", or null when G2 shows none.
	ReviewersSay []string `json:"reviewersSay,omitempty"`
	// SharedCategories: G2 categories it shares with the product asked about, or null when G2 shows none.
	SharedCategories []string `json:"sharedCategories,omitempty"`
	// Slug: G2 product slug of the alternative. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// URL: G2 product reviews page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VendorName: Name of the company that sells it, or null when not given.
	VendorName *string `json:"vendorName,omitempty"`
}

// G2CategoryInput is the request body for G2 Category (g2.category).
type G2CategoryInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Category: G2 category slug or URL (e.g. crm or https://www.g2.com/categories/crm).
	Category string `json:"category"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// G2CategoryData is the data payload for G2 Category (g2.category).
type G2CategoryData struct {
	// Items: Products in G2's default ranking for the category. Populated whenever the provider has data for the entity.
	Items []G2CategoryItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// G2CategoryItem is a generated object type.
//
// One product listed in the G2 category.
type G2CategoryItem struct {
	// Image: Product logo URL, or null when there is none.
	Image *string `json:"image,omitempty"`
	// Name: Product name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Position: Rank in G2's ordering across the whole category, counting from 1: the second page continues from where the first ended. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// Rating: Average G2 star rating out of 5, or null when it has none.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of G2 reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Slug: G2 product slug; pass it to g2.product. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// URL: G2 product page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VendorName: Name of the company that sells it, or null when not given.
	VendorName *string `json:"vendorName,omitempty"`
	// VendorSlug: G2 seller slug of that company, or null when not given.
	VendorSlug *string `json:"vendorSlug,omitempty"`
}

// G2CompareInput is the request body for G2 Compare (g2.compare).
type G2CompareInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompareWith: G2 product to compare it with slug or URL (e.g. microsoft-teams or https://www.g2.com/products/microsoft-teams).
	CompareWith string `json:"compareWith"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: G2 product slug or URL (e.g. slack or https://www.g2.com/products/slack).
	Product string `json:"product"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// G2CompareData is the data payload for G2 Compare (g2.compare).
type G2CompareData struct {
	// Items: The two products, in the order asked. Populated whenever the provider has data for the entity.
	Items []G2CompareItem `json:"items"`
}

// G2CompareItem is a generated object type.
//
// One product in G2's side-by-side comparison.
type G2CompareItem struct {
	// AverageDiscount: Average discount reviewers report, for example "11%", or null when G2 shows none.
	AverageDiscount *string `json:"averageDiscount,omitempty"`
	// Categories: G2 categories the product is listed in, or null when not given.
	Categories []string `json:"categories,omitempty"`
	// Cons: The themes reviewers most often dislike, as G2 labels them, or null when G2 shows none.
	Cons []string `json:"cons,omitempty"`
	// FreeTrial: Whether G2 shows a free trial, or null when not given.
	FreeTrial *bool `json:"freeTrial,omitempty"`
	// Image: Product logo URL, or null when there is none.
	Image *string `json:"image,omitempty"`
	// Name: Product name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PricePlan: Name of the plan the entry price belongs to, or null when not given.
	PricePlan *string `json:"pricePlan,omitempty"`
	// PriceText: Entry price G2 shows, for example "$8.75", or null when not given.
	PriceText *string `json:"priceText,omitempty"`
	// PriceUnit: What the entry price is per, for example "Per User Per Month", or null when not given.
	PriceUnit *string `json:"priceUnit,omitempty"`
	// Pros: The themes reviewers most often like, as G2 labels them, or null when G2 shows none.
	Pros []string `json:"pros,omitempty"`
	// Rating: Average G2 star rating out of 5, or null when it has none.
	Rating *float64 `json:"rating,omitempty"`
	// ReturnOnInvestment: Reviewers' typical time to return on investment, or null when G2 shows none.
	ReturnOnInvestment *string `json:"returnOnInvestment,omitempty"`
	// ReviewCount: Number of G2 reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Slug: G2 product slug. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// TimeToImplement: Reviewers' typical time to go live, for example "6 months", or null when G2 shows none.
	TimeToImplement *string `json:"timeToImplement,omitempty"`
	// URL: G2 product reviews page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// G2ProductInput is the request body for G2 Product (g2.product).
type G2ProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: G2 product slug or URL (e.g. slack or https://www.g2.com/products/slack).
	Product string `json:"product"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `categories`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// G2ProductData is the data payload for G2 Product (g2.product).
//
// A G2 product profile: name, seller, rating, review count, categories and description.
type G2ProductData struct {
	// Categories: Names of the G2 categories the product is listed in, or null when the source does not report them (name it in requireFields to get a source that does).
	Categories []string `json:"categories,omitempty"`
	// Description: Product description, or null when the source does not report it.
	Description *string `json:"description,omitempty"`
	// ID: G2 product id, or null when the source does not report it.
	ID *string `json:"id,omitempty"`
	// Image: Product logo URL, or null when there is none or the source does not report it.
	Image *string `json:"image,omitempty"`
	// Name: Product name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Rating: Average G2 star rating out of 5, or null when the product has none.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of G2 reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Slug: G2 product slug, as in g2.com/products/<slug>. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// URL: G2 product reviews page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VendorName: Name of the company that sells the product, or null when not given.
	VendorName *string `json:"vendorName,omitempty"`
	// VendorSlug: G2 seller slug of that company; pass it to g2.vendor. Null when not given.
	VendorSlug *string `json:"vendorSlug,omitempty"`
}

// G2ReviewsInput is the request body for G2 Reviews (g2.reviews).
type G2ReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of reviews to return. The minimum is 50 because G2 review sources will not serve a smaller page. You are billed per returned result, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Product: G2 product slug, for example hubspot-marketing-hub. A full G2 product URL is also accepted and reduced to its slug.
	Product string `json:"product"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `productSlug`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a review that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Sort order for the returned reviews: newest first, most helpful first, highest or lowest rated first, or G2's own default ordering.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// G2ReviewsData is the data payload for G2 Reviews (g2.reviews).
type G2ReviewsData struct {
	// Items: G2 reviews for the requested product. Populated whenever the provider has data for the entity.
	Items []G2ReviewsItem `json:"items"`
}

// G2ReviewsItem is a generated object type.
type G2ReviewsItem struct {
	// Author: Reviewer's display name. G2 abbreviates most reviewers, for example Michael D. Populated whenever the provider has data for the entity.
	Author *string `json:"author,omitempty"`
	// AuthorCountry: Country the reviewer is based in.
	AuthorCountry *string `json:"authorCountry,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) of when the review was published. On older reviews where G2 records no publication date, it is the date the review was submitted. Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Dislikes: The reviewer's answer to G2's question about what they dislike. Populated whenever the provider has data for the entity.
	Dislikes *string `json:"dislikes,omitempty"`
	// HelpfulVotes: Number of readers who marked the review helpful.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// ID: G2 identifier for the review. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: The reviewer's answer to G2's question about what they like best. Populated whenever the provider has data for the entity.
	Likes *string `json:"likes,omitempty"`
	// MarketSegment: G2 market segment of the reviewer's company: Small-Business, Mid-Market, or Enterprise. Populated whenever the provider has data for the entity.
	MarketSegment *string `json:"marketSegment,omitempty"`
	// Nps: Likelihood the reviewer would recommend the product, on a 0 to 10 scale. Populated whenever the provider has data for the entity.
	Nps *int64 `json:"nps,omitempty"`
	// ProblemsSolved: The reviewer's answer to G2's question about what problems the product solves and how that benefits them. Populated whenever the provider has data for the entity.
	ProblemsSolved *string `json:"problemsSolved,omitempty"`
	// ProductID: G2's numeric product id, as a string.
	ProductID *string `json:"productId,omitempty"`
	// ProductName: Name of the product the review is about. Populated whenever the provider has data for the entity.
	ProductName *string `json:"productName,omitempty"`
	// ProductSlug: G2 slug of the product the review is about.
	ProductSlug *string `json:"productSlug,omitempty"`
	// Rating: Star rating the reviewer gave, on a 0.5 to 5 scale in half-star steps. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// Ratings: G2's rating rubric, each on G2's 1 to 7 scale. A reviewer may skip any of them, and the last two are asked far less often.
	Ratings *G2ReviewsItemRatings `json:"ratings,omitempty"`
	// ResponseType: Form the review was submitted in, for example text or video.
	ResponseType *string `json:"responseType,omitempty"`
	// ReviewSource: How G2 collected the review, for example organic or vendor.
	ReviewSource *string `json:"reviewSource,omitempty"`
	// SourceType: How G2 collected the review (e.g. vendor, organic).
	SourceType *string `json:"sourceType,omitempty"`
	// Status: Moderation status of the review on G2 (e.g. approved).
	Status *string `json:"status,omitempty"`
	// SwitchedFrom: Whether the reviewer switched from another product. Null when G2 does not record an answer.
	SwitchedFrom *bool `json:"switchedFrom,omitempty"`
	// Title: Headline the reviewer gave the review. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Canonical G2 URL for the review. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// G2ReviewsItemRatings is a generated object type.
//
// G2's rating rubric, each on G2's 1 to 7 scale. A reviewer may skip any of them, and the last two are asked far less often.
type G2ReviewsItemRatings struct {
	// EaseOfAdmin: Rating for how easy the product is to administer.
	EaseOfAdmin *int64 `json:"easeOfAdmin,omitempty"`
	// EaseOfDoingBusinessWith: Rating for how easy the vendor is to do business with.
	EaseOfDoingBusinessWith *int64 `json:"easeOfDoingBusinessWith,omitempty"`
	// EaseOfSetup: Rating for how easy the product is to set up.
	EaseOfSetup *int64 `json:"easeOfSetup,omitempty"`
	// EaseOfUse: Rating for how easy the product is to use.
	EaseOfUse *int64 `json:"easeOfUse,omitempty"`
	// MeetsRequirements: Rating for how well the product meets the reviewer's requirements.
	MeetsRequirements *int64 `json:"meetsRequirements,omitempty"`
	// QualityOfSupport: Rating for the quality of the vendor's support.
	QualityOfSupport *int64 `json:"qualityOfSupport,omitempty"`
}

// G2VendorInput is the request body for G2 Vendor (g2.vendor).
type G2VendorInput struct {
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
	// Vendor: G2 seller slug or URL (e.g. salesforce or https://www.g2.com/sellers/salesforce).
	Vendor string `json:"vendor"`
}

// G2VendorData is the data payload for G2 Vendor (g2.vendor).
//
// A G2 seller (vendor) page: rating and review totals, product and category counts, headquarters, founding year and its products.
type G2VendorData struct {
	// CategoryCount: Number of G2 categories the company's products are in, or null when the source does not report it.
	CategoryCount *int64 `json:"categoryCount,omitempty"`
	// Description: The company's description on G2, or null when not given.
	Description *string `json:"description,omitempty"`
	// Founded: Year the company was founded (G2's "serving customers since"), or null when not given.
	Founded *int64 `json:"founded,omitempty"`
	// Headquarters: Headquarters location, or null when not given.
	Headquarters *string `json:"headquarters,omitempty"`
	// Name: Company name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ProductCount: Number of products the company lists on G2, or null when not given.
	ProductCount *int64 `json:"productCount,omitempty"`
	// Products: The first products listed on the seller page (G2 lists about 9 at a time), not the full list; productCount gives the total.
	Products []G2VendorProduct `json:"products,omitempty"`
	// Rating: Average G2 star rating across the company's products, or null when the source does not report it.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Total G2 reviews across the company's products, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Slug: G2 seller slug, as in g2.com/sellers/<slug>. Populated whenever the provider has data for the entity.
	Slug string `json:"slug"`
	// URL: G2 seller page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Website: Company website, or null when not given or the source does not report it.
	Website *string `json:"website,omitempty"`
}

// G2VendorProduct is a generated object type.
//
// One product the company sells on G2.
type G2VendorProduct struct {
	// Description: Product description, or null when not given.
	Description *string `json:"description,omitempty"`
	// Name: Product name.
	Name string `json:"name"`
	// ReviewCount: Number of G2 reviews, or null when not given.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// Slug: G2 product slug; pass it to g2.product.
	Slug string `json:"slug"`
}

// G2Namespace exposes typed methods for the g2 platform.
type G2Namespace struct {
	client *Client
}

// Alternatives calls G2 Alternatives (slug "g2.alternatives").
//
// List the alternatives G2 ranks for a software product, by slug or URL: each one's rating, review count, seller, what reviewers say in comparison, and the categories they share.
func (n *G2Namespace) Alternatives(ctx context.Context, input G2AlternativesInput, opts ...RequestOption) (*RunResult[G2AlternativesData], error) {
	return runTyped[G2AlternativesData](ctx, n.client, "g2.alternatives", input, opts...)
}

// Category calls G2 Category (slug "g2.category").
//
// List the software products in a G2 category, by category slug or URL, in G2's default ranking: each product's rating, review count and seller. Page with cursor.
func (n *G2Namespace) Category(ctx context.Context, input G2CategoryInput, opts ...RequestOption) (*RunResult[G2CategoryData], error) {
	return runTyped[G2CategoryData](ctx, n.client, "g2.category", input, opts...)
}

// IterCategory iterates items across pages for G2 Category (slug "g2.category").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the software products in a G2 category, by category slug or URL, in G2's default ranking: each product's rating, review count and seller. Page with cursor.
func (n *G2Namespace) IterCategory(ctx context.Context, input G2CategoryInput, opts ...RequestOption) *Paginator[G2CategoryItem, G2CategoryData] {
	return newPaginator[G2CategoryItem, G2CategoryData](n.client, "g2.category", input, "items", "nextCursor", opts...)
}

// Compare calls G2 Compare (slug "g2.compare").
//
// Compare two software products side by side on G2, by slug or URL: rating, review count, entry price and plan, free trial, time to implement, return on investment, average discount, and what reviewers most like and dislike.
func (n *G2Namespace) Compare(ctx context.Context, input G2CompareInput, opts ...RequestOption) (*RunResult[G2CompareData], error) {
	return runTyped[G2CompareData](ctx, n.client, "g2.compare", input, opts...)
}

// Product calls G2 Product (slug "g2.product").
//
// Fetch a G2 software product profile by slug or URL: name, seller, star rating, review count, categories and description.
func (n *G2Namespace) Product(ctx context.Context, input G2ProductInput, opts ...RequestOption) (*RunResult[G2ProductData], error) {
	return runTyped[G2ProductData](ctx, n.client, "g2.product", input, opts...)
}

// Reviews calls G2 Reviews (slug "g2.reviews").
//
// Pull G2 software reviews for any product: star rating, what reviewers like and dislike, problems solved, market segment, and G2's rating rubric as clean JSON.
func (n *G2Namespace) Reviews(ctx context.Context, input G2ReviewsInput, opts ...RequestOption) (*RunResult[G2ReviewsData], error) {
	return runTyped[G2ReviewsData](ctx, n.client, "g2.reviews", input, opts...)
}

// Vendor calls G2 Vendor (slug "g2.vendor").
//
// Fetch a G2 seller (vendor) page by slug or URL: average rating and total reviews across its products, product and category counts, headquarters, founding year, description and the products it sells.
func (n *G2Namespace) Vendor(ctx context.Context, input G2VendorInput, opts ...RequestOption) (*RunResult[G2VendorData], error) {
	return runTyped[G2VendorData](ctx, n.client, "g2.vendor", input, opts...)
}
