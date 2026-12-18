// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// MercariProductInput is the request body for Mercari Product (mercari.product).
type MercariProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Mercari marketplace of the item id: us (USD) or jp (JPY). Ids are not shared between countries.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ItemID: Mercari item id or full listing URL (e.g. m73121443159 or https://www.mercari.com/us/item/m73121443159/). A jp.mercari.com URL is looked up in Japan whatever country says. Every mercari.search and mercari.sold_listings row carries its itemId.
	ItemID string `json:"itemId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `sellerJoinedUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// MercariProductData is the data payload for Mercari Product (mercari.product).
type MercariProductData struct {
	// Items: The one listing record. Populated whenever the provider has data for the entity.
	Items []MercariProductItem `json:"items"`
}

// MercariProductItem is a generated object type.
type MercariProductItem struct {
	// AnonymousShipping: True when the shipping method hides the names and addresses of buyer and seller from each other. Japan only: null in the US.
	AnonymousShipping *bool `json:"anonymousShipping,omitempty"`
	// BestOfferEnabled: True when the seller accepts offers on this listing.
	BestOfferEnabled *bool `json:"bestOfferEnabled,omitempty"`
	// Brand: Brand name the seller tagged; null when untagged.
	Brand *string `json:"brand,omitempty"`
	// BrandID: Mercari brand id, usable as the brandId filter in the same country.
	BrandID *string `json:"brandId,omitempty"`
	// Categories: Category path from top level to leaf (e.g. Women, Shoes, Athletic).
	Categories []string `json:"categories,omitempty"`
	// Category: Leaf category name.
	Category *string `json:"category,omitempty"`
	// CategoryID: Mercari leaf category id, usable as the categoryId filter in the same country.
	CategoryID *string `json:"categoryId,omitempty"`
	// Colors: Colour families the seller tagged, as Mercari names them. Japan only: empty in the US and when untagged.
	Colors []string `json:"colors,omitempty"`
	// CommentCount: Number of comments on the listing. Japan only: null in the US.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// Condition: Item condition grade: new, like_new, good, fair, poor, or worn (Japan only).
	Condition *string `json:"condition,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the item was listed.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: ISO currency code of the price: USD for the US, JPY for Japan. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Description: Listing description written by the seller.
	Description *string `json:"description,omitempty"`
	// HandlingDaysMax: Most days the seller states it takes to ship after the sale.
	HandlingDaysMax *int64 `json:"handlingDaysMax,omitempty"`
	// HandlingDaysMin: Fewest days the seller states it takes to ship after the sale.
	HandlingDaysMin *int64 `json:"handlingDaysMin,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All listing photo URLs, primary first.
	Images []string `json:"images,omitempty"`
	// ItemID: Mercari item id (m followed by 11 digits, or a 22-character Mercari Shops product id in Japan). Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// LikeCount: Number of users who liked the listing.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// OriginalPrice: First asking price of the listing in USD; differs from price when the seller lowered it or accepted an offer. US only: null in Japan.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Price in the listing currency; it does not include buyer fees, and whether shipping is included depends on shippingPayer. For a sold item (status sold_out or trading) it is the final sale price after any accepted offer. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// SellerID: Mercari seller id.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerJoinedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the seller joined Mercari.
	SellerJoinedUtc *float64 `json:"sellerJoinedUtc,omitempty"`
	// SellerListingsCount: Number of items the seller has listed.
	SellerListingsCount *int64 `json:"sellerListingsCount,omitempty"`
	// SellerName: Seller display name.
	SellerName *string `json:"sellerName,omitempty"`
	// SellerOfficial: True when the seller is a Mercari official account. Japan only: null in the US.
	SellerOfficial *bool `json:"sellerOfficial,omitempty"`
	// SellerQuickShipper: True when Mercari marks the seller as a quick shipper. Japan only: null in the US.
	SellerQuickShipper *bool `json:"sellerQuickShipper,omitempty"`
	// SellerRating: Seller star rating; null when the seller has no ratings yet.
	SellerRating *float64 `json:"sellerRating,omitempty"`
	// SellerRatingBad: Number of bad ratings the seller has received. Japan only: null in the US.
	SellerRatingBad *int64 `json:"sellerRatingBad,omitempty"`
	// SellerRatingCount: Number of ratings the seller has received.
	SellerRatingCount *int64 `json:"sellerRatingCount,omitempty"`
	// SellerRatingGood: Number of good ratings the seller has received. Japan only: null in the US.
	SellerRatingGood *int64 `json:"sellerRatingGood,omitempty"`
	// SellerRatingNormal: Number of normal (neutral) ratings the seller has received. Japan only: null in the US.
	SellerRatingNormal *int64 `json:"sellerRatingNormal,omitempty"`
	// SellerType: individual for a private seller, shop for a Mercari Shops business seller. Japan only: null in the US.
	SellerType *string `json:"sellerType,omitempty"`
	// SellerURL: Seller profile URL. Japan only: null in the US.
	SellerURL *string `json:"sellerUrl,omitempty"`
	// ShippingMethod: Shipping service the seller chose, as Mercari names it. Japan only: null in the US.
	ShippingMethod *string `json:"shippingMethod,omitempty"`
	// ShippingPayer: Who pays shipping: seller (the price is delivered) or buyer.
	ShippingPayer *string `json:"shippingPayer,omitempty"`
	// ShipsFrom: Region the item ships from (a US state or Japanese prefecture).
	ShipsFrom *string `json:"shipsFrom,omitempty"`
	// Size: Size label the seller chose (e.g. 8.5 (39)), when the category has sizes.
	Size *string `json:"size,omitempty"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the item sold. US only, and null unless status is sold_out or trading; in Japan updatedUtc is the nearest proxy.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Status: Listing state: on_sale (active), trading (sold, handover in progress) or sold_out (sold). Populated whenever the provider has data for the entity.
	Status *string `json:"status,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the listing last changed.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// MercariSearchInput is the request body for Mercari Search (mercari.search).
type MercariSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BrandID: Mercari brand id, or several separated by commas; the US and Japan use separate ids (e.g. 319 for Apple in the US). Every US row carries its brandId.
	BrandID *string `json:"brandId,omitempty"`
	// CategoryID: Mercari category id, or several separated by commas; the US and Japan use separate ids and a parent id includes its children (e.g. 778 for US cell phones and smartphones). Every row carries its categoryId.
	CategoryID *string `json:"categoryId,omitempty"`
	// Condition: Only listings in any of these condition grades (e.g. ["new", "like_new"]). worn is Japan only.
	Condition []string `json:"condition,omitempty"`
	// Country: Mercari marketplace: us (mercari.com, USD) or jp (jp.mercari.com, JPY).
	Country *string `json:"country,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor with the same query and filters; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Highest price to include, in whole units of the country's currency (e.g. 300).
	MaxPrice *int64 `json:"maxPrice,omitempty"`
	// MinPrice: Lowest price to include, in whole units of the country's currency (US dollars or yen) (e.g. 50).
	MinPrice *int64 `json:"minPrice,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword (e.g. nike air jordan 1). Japanese terms return far more in Japan, though Latin brand and model names work.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `categories`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result order; omitted means Mercari's default (relevance). most_liked is Japan only (e.g. price_desc).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// MercariSearchData is the data payload for Mercari Search (mercari.search).
type MercariSearchData struct {
	// Items: Active listing records: up to 100 a page in the US and 120 in Japan. Populated whenever the provider has data for the entity.
	Items []MercariSearchItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null at the end. Pass it back as cursor with the same query and filters.
	NextCursor *string `json:"nextCursor,omitempty"`
	// TotalResults: How many listings Mercari reports for the search across all pages. An estimate, not an exact count: broad searches report a ceiling (seen as 10,000 in the US and 15,000 in Japan).
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// MercariSearchItem is a generated object type.
type MercariSearchItem struct {
	// Brand: Brand name the seller tagged; null when untagged (Japan search rows carry no brand: use mercari.product).
	Brand *string `json:"brand,omitempty"`
	// BrandID: Mercari brand id, usable as the brandId filter in the same country.
	BrandID *string `json:"brandId,omitempty"`
	// Categories: Category path from top level to leaf (e.g. Women, Shoes, Athletic). US only: empty on Japan search rows (use mercari.product).
	Categories []string `json:"categories,omitempty"`
	// Category: Leaf category name (US); null on Japan search rows.
	Category *string `json:"category,omitempty"`
	// CategoryID: Mercari leaf category id, usable as the categoryId filter in the same country.
	CategoryID *string `json:"categoryId,omitempty"`
	// Condition: Item condition grade: new, like_new, good, fair, poor, or worn (Japan only).
	Condition *string `json:"condition,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the item was listed. Japan only: null on US search rows (use mercari.product).
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: ISO currency code of the price: USD for the US, JPY for Japan. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ItemID: Mercari item id (m followed by 11 digits, or a 22-character Mercari Shops product id in Japan). Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// OriginalPrice: First asking price of the listing in USD; differs from price when the seller lowered it or accepted an offer. US only: null in Japan.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current asking price in the listing currency; it does not include buyer fees, and whether shipping is included depends on the listing's shipping terms. On a sold row (status sold_out or trading) it is the final sale price after any accepted offer. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// SellerID: Mercari seller id; null on a Japan Mercari Shops row that carries none.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerType: individual for a private seller, shop for a Mercari Shops business seller. Japan only: null in the US.
	SellerType *string `json:"sellerType,omitempty"`
	// SellerURL: Seller profile URL. Japan only: null in the US and on a Japan Mercari Shops row that carries no seller id.
	SellerURL *string `json:"sellerUrl,omitempty"`
	// ShippingPayer: Who pays shipping: seller (the price is delivered) or buyer. Japan only: null on US search rows (use mercari.product); also null on a Japan Mercari Shops row.
	ShippingPayer *string `json:"shippingPayer,omitempty"`
	// ShopID: Mercari Shops shop id when sellerType is shop. Japan only: null in the US and for a private seller.
	ShopID *string `json:"shopId,omitempty"`
	// Size: Size label the seller chose (e.g. 8.5 (39)), when the category has sizes.
	Size *string `json:"size,omitempty"`
	// Status: Listing state: on_sale (active), trading (sold, handover in progress) or sold_out (sold). Populated whenever the provider has data for the entity.
	Status *string `json:"status,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the listing last changed. Japan only: null on US search rows.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// MercariSoldListingsInput is the request body for Mercari Sold Listings (mercari.sold_listings).
type MercariSoldListingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BrandID: Mercari brand id, or several separated by commas; the US and Japan use separate ids (e.g. 319 for Apple in the US). Every US row carries its brandId.
	BrandID *string `json:"brandId,omitempty"`
	// CategoryID: Mercari category id, or several separated by commas; the US and Japan use separate ids and a parent id includes its children (e.g. 778 for US cell phones and smartphones). Every row carries its categoryId.
	CategoryID *string `json:"categoryId,omitempty"`
	// Condition: Only listings in any of these condition grades (e.g. ["new", "like_new"]). worn is Japan only.
	Condition []string `json:"condition,omitempty"`
	// Country: Mercari marketplace: us (mercari.com, USD) or jp (jp.mercari.com, JPY).
	Country *string `json:"country,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor with the same query and filters; omit for the first page.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPrice: Highest sold price to include, in whole units of the country's currency (e.g. 300).
	MaxPrice *int64 `json:"maxPrice,omitempty"`
	// MinPrice: Lowest sold price to include, in whole units of the country's currency (US dollars or yen) (e.g. 50).
	MinPrice *int64 `json:"minPrice,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword (e.g. nike air jordan 1). Japanese terms return far more in Japan, though Latin brand and model names work.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `categories`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result order; omitted means Mercari's default (most recently sold first for a US sold search). most_liked is Japan only; recently_sold is US only (e.g. price_desc).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// MercariSoldListingsData is the data payload for Mercari Sold Listings (mercari.sold_listings).
type MercariSoldListingsData struct {
	// Items: Sold listing records: up to 100 a page in the US and 120 in Japan. Populated whenever the provider has data for the entity.
	Items []MercariSoldListingsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null at the end. Pass it back as cursor with the same query and filters.
	NextCursor *string `json:"nextCursor,omitempty"`
	// TotalResults: How many listings Mercari reports for the search across all pages. An estimate, not an exact count: broad searches report a ceiling (seen as 10,000 in the US and 15,000 in Japan).
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// MercariSoldListingsItem is a generated object type.
type MercariSoldListingsItem struct {
	// Brand: Brand name the seller tagged; null when untagged (Japan search rows carry no brand: use mercari.product).
	Brand *string `json:"brand,omitempty"`
	// BrandID: Mercari brand id, usable as the brandId filter in the same country.
	BrandID *string `json:"brandId,omitempty"`
	// Categories: Category path from top level to leaf (e.g. Women, Shoes, Athletic). US only: empty on Japan search rows (use mercari.product).
	Categories []string `json:"categories,omitempty"`
	// Category: Leaf category name (US); null on Japan search rows.
	Category *string `json:"category,omitempty"`
	// CategoryID: Mercari leaf category id, usable as the categoryId filter in the same country.
	CategoryID *string `json:"categoryId,omitempty"`
	// Condition: Item condition grade: new, like_new, good, fair, poor, or worn (Japan only).
	Condition *string `json:"condition,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the item was listed. Japan only: null on US search rows (use mercari.product).
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Currency: ISO currency code of the price: USD for the US, JPY for Japan. Populated whenever the provider has data for the entity.
	Currency *string `json:"currency,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ItemID: Mercari item id (m followed by 11 digits, or a 22-character Mercari Shops product id in Japan). Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// OriginalPrice: First asking price of the listing in USD; differs from price when the seller lowered it or accepted an offer. US only: null in Japan.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Price in the listing currency. On a sold row (status sold_out or trading) this is the final sale price after any accepted offer; it does not include buyer fees, and whether shipping is included depends on the listing's shipping terms. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// SellerID: Mercari seller id; null on a Japan Mercari Shops row that carries none.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerType: individual for a private seller, shop for a Mercari Shops business seller. Japan only: null in the US.
	SellerType *string `json:"sellerType,omitempty"`
	// SellerURL: Seller profile URL. Japan only: null in the US and on a Japan Mercari Shops row that carries no seller id.
	SellerURL *string `json:"sellerUrl,omitempty"`
	// ShippingPayer: Who pays shipping: seller (the price is delivered) or buyer. Japan only: null on US search rows (use mercari.product); also null on a Japan Mercari Shops row.
	ShippingPayer *string `json:"shippingPayer,omitempty"`
	// ShopID: Mercari Shops shop id when sellerType is shop. Japan only: null in the US and for a private seller.
	ShopID *string `json:"shopId,omitempty"`
	// Size: Size label the seller chose (e.g. 8.5 (39)), when the category has sizes.
	Size *string `json:"size,omitempty"`
	// Status: Listing state: on_sale (active), trading (sold, handover in progress) or sold_out (sold). Populated whenever the provider has data for the entity.
	Status *string `json:"status,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the listing last changed. Japan only: null on US search rows.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// MercariNamespace exposes typed methods for the mercari platform.
type MercariNamespace struct {
	client *Client
}

// Product calls Mercari Product (slug "mercari.product").
//
// Get one Mercari US or Japan listing by item id or URL: title, description, price, original price, status, condition, brand, category, size, photos, shipping terms (who pays, method, ships-from region, handling days), whether offers are accepted, likes, seller name, rating, listing count and join date, when it was listed, and for a sold US item when it sold. For a sold item the price is the final sale price after any accepted offer.
func (n *MercariNamespace) Product(ctx context.Context, input MercariProductInput, opts ...RequestOption) (*RunResult[MercariProductData], error) {
	return runTyped[MercariProductData](ctx, n.client, "mercari.product", input, opts...)
}

// Search calls Mercari Search (slug "mercari.search").
//
// Search active Mercari US or Japan listings for sale by keyword with optional price-range, condition, category, brand, and sort filters, page by page, with the total result count (price, original price, condition, brand, category path, size, seller, image; who pays shipping in Japan). The price excludes buyer fees, and whether shipping is included depends on the listing's shipping terms.
func (n *MercariNamespace) Search(ctx context.Context, input MercariSearchInput, opts ...RequestOption) (*RunResult[MercariSearchData], error) {
	return runTyped[MercariSearchData](ctx, n.client, "mercari.search", input, opts...)
}

// IterSearch iterates items across pages for Mercari Search (slug "mercari.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search active Mercari US or Japan listings for sale by keyword with optional price-range, condition, category, brand, and sort filters, page by page, with the total result count (price, original price, condition, brand, category path, size, seller, image; who pays shipping in Japan). The price excludes buyer fees, and whether shipping is included depends on the listing's shipping terms.
func (n *MercariNamespace) IterSearch(ctx context.Context, input MercariSearchInput, opts ...RequestOption) *Paginator[MercariSearchItem, MercariSearchData] {
	return newPaginator[MercariSearchItem, MercariSearchData](n.client, "mercari.search", input, "items", "nextCursor", opts...)
}

// SoldListings calls Mercari Sold Listings (slug "mercari.sold_listings").
//
// Search Mercari US or Japan sold listings by keyword with optional price-range, condition, category, brand, and sort filters, page by page, with the total result count; ideal for resale pricing research. The sold price is the final price after any accepted offer; it does not include buyer fees, and whether shipping is included depends on the listing's shipping terms. Rows carry no sale date: call mercari.product for soldUtc (US only).
func (n *MercariNamespace) SoldListings(ctx context.Context, input MercariSoldListingsInput, opts ...RequestOption) (*RunResult[MercariSoldListingsData], error) {
	return runTyped[MercariSoldListingsData](ctx, n.client, "mercari.sold_listings", input, opts...)
}

// IterSoldListings iterates items across pages for Mercari Sold Listings (slug "mercari.sold_listings").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Mercari US or Japan sold listings by keyword with optional price-range, condition, category, brand, and sort filters, page by page, with the total result count; ideal for resale pricing research. The sold price is the final price after any accepted offer; it does not include buyer fees, and whether shipping is included depends on the listing's shipping terms. Rows carry no sale date: call mercari.product for soldUtc (US only).
func (n *MercariNamespace) IterSoldListings(ctx context.Context, input MercariSoldListingsInput, opts ...RequestOption) *Paginator[MercariSoldListingsItem, MercariSoldListingsData] {
	return newPaginator[MercariSoldListingsItem, MercariSoldListingsData](n.client, "mercari.sold_listings", input, "items", "nextCursor", opts...)
}
