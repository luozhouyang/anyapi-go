// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// EbayAcceptedOffersInput is the request body for eBay Accepted Offer Prices (ebay.accepted_offers).
type EbayAcceptedOffersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Condition: Item condition filter (e.g. used).
	Condition *string `json:"condition,omitempty"`
	// EndDate: Last sale day to include, as YYYY-MM-DD (e.g. 2026-10-31).
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of sales to return (1-240, default 240). It is also the page size when you send page. Sales without a listing title or image are left out, so a page can hold fewer.
	Limit *int64 `json:"limit,omitempty"`
	// MaxPrice: Optional maximum price paid, in USD (e.g. 2000). It trims the returned page; it does not search all history for sales at that price.
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum price paid, in USD (e.g. 200). It trims the returned page; it does not search all history for sales at that price.
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page (e.g. 2); leave it out for the first page. Use with hasMore in the output to paginate, and keep query, dates, filters, and limit the same while walking pages, because limit sets the page size. Paging needs a limit of at least 10.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword for completed eBay sales (e.g. Gibson Les Paul Standard 60s).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: First sale day to include, as YYYY-MM-DD (e.g. 2026-10-01). History is available back to December 2023. With neither date set, the last 90 days are searched.
	StartDate *string `json:"startDate,omitempty"`
}

// EbayAcceptedOffersData is the data payload for eBay Accepted Offer Prices (ebay.accepted_offers).
type EbayAcceptedOffersData struct {
	// HasMore: True when another results page exists. A page can be short or empty while this is still true, because sales without a title or image and sales outside minPrice or maxPrice are left out; request page + 1 with the same inputs to continue. Paging needs a limit of at least 10, so with a smaller limit treat hasMore as a hint to search again with a larger limit.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Completed eBay sales, newest first: title, the price the buyer actually paid, sale date, units sold where reported, shipping, format, and item URL. Populated whenever the provider has data for the entity.
	Items []EbayAcceptedOffersItem `json:"items"`
}

// EbayAcceptedOffersItem is a generated object type.
type EbayAcceptedOffersItem struct {
	// BestOfferAccepted: True when the sale was identified as a Best Offer the seller accepted, so soldPrice is the accepted offer (on a multi-unit listing, the rounded average paid per unit). Auctions are never Best Offers, so it is true only on fixed-price sales. False when it was not identified as one, which does not prove a full-price sale; sales from the last few hours are often not flagged yet. Absent when it could not be determined: on busy searches some older date windows come back with no Best Offer flag at all.
	BestOfferAccepted *bool `json:"bestOfferAccepted,omitempty"`
	// BidCount: Number of bids the listing received, for auction sales.
	BidCount *int64 `json:"bidCount,omitempty"`
	// Condition: Item condition (new or used), returned only when the request filtered by condition.
	Condition *string `json:"condition,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image string `json:"image"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListingType: Sale format: Auction or Fixed price.
	ListingType *string `json:"listingType,omitempty"`
	// ShippingCost: Shipping the buyer paid, in USD (e.g. "$18"; "$0" is free shipping).
	ShippingCost *string `json:"shippingCost,omitempty"`
	// SoldCurrency: ISO currency code of the price paid (USD).
	SoldCurrency *string `json:"soldCurrency,omitempty"`
	// SoldPrice: Price the buyer actually paid, in USD. On a Best Offer sale this is the accepted offer where available; when a listing sold more than one unit it is the average per unit (see unitsSold and totalSales, where reported).
	SoldPrice *float64 `json:"soldPrice,omitempty"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Title: Listing title as it appeared on eBay. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// TotalSales: Total paid across all units sold, in USD, as the listing reported it. soldPrice is this total divided by unitsSold, rounded, so their product can differ slightly. Absent when eBay did not report it for this sale.
	TotalSales *float64 `json:"totalSales,omitempty"`
	// UnitsSold: Units sold in this sale; above 1 for a multi-unit listing. Absent when eBay did not report it for this sale.
	UnitsSold *int64 `json:"unitsSold,omitempty"`
	// URL: Canonical listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EbayProductInput is the request body for eBay Product (ebay.product).
type EbayProductInput struct {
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
	// URL: Full eBay listing URL (e.g. https://www.ebay.com/itm/133576802017). The marketplace is taken from the host, so an ebay.co.uk or ebay.de URL returns that site's listing and currency. Item ids come back on every row of ebay.search and ebay.sold_listings.
	URL string `json:"url"`
}

// EbayProductData is the data payload for eBay Product (ebay.product).
type EbayProductData struct {
	// Items: Listing detail record (one element, for the requested listing URL). Populated whenever the provider has data for the entity.
	Items []EbayProductItem `json:"items"`
}

// EbayProductItem is a generated object type.
type EbayProductItem struct {
	// Availability: Stock state as eBay reports it (e.g. InStock, OutOfStock).
	Availability *string `json:"availability,omitempty"`
	// BestOfferEnabled: True when the seller accepts Best Offer on this listing.
	BestOfferEnabled *bool `json:"bestOfferEnabled,omitempty"`
	// BidCount: Bids placed so far, for auction listings.
	BidCount *int64 `json:"bidCount,omitempty"`
	// Brand: Brand as listed, when the seller filled it in.
	Brand *string `json:"brand,omitempty"`
	// Categories: eBay category path the listing sits in.
	Categories []string `json:"categories,omitempty"`
	// Condition: Item condition as listed (e.g. New, Used). Populated whenever the provider has data for the entity.
	Condition *string `json:"condition,omitempty"`
	// Currency: ISO currency code of the price (e.g. USD, GBP).
	Currency *string `json:"currency,omitempty"`
	// EndsUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndsUtc *float64 `json:"endsUtc,omitempty"`
	// FreeShipping: True when the listing ships free.
	FreeShipping *bool `json:"freeShipping,omitempty"`
	// Gtin: Global Trade Item Number (UPC/EAN) as listed.
	Gtin *string `json:"gtin,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All listing images, primary first.
	Images []EbayProductItemImage `json:"images,omitempty"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ItemLocation: Where the item ships from, as displayed (e.g. Brooklyn, New York, United States).
	ItemLocation *string `json:"itemLocation,omitempty"`
	// ListingType: Sale format (e.g. Buy It Now, Auction).
	ListingType *string `json:"listingType,omitempty"`
	// Model: Model as listed, when the seller filled it in.
	Model *string `json:"model,omitempty"`
	// Mpn: Manufacturer part number as listed. eBay sellers frequently set this to the literal "Does Not Apply"; ebay.product_full returns the full item-specifics table instead.
	Mpn *string `json:"mpn,omitempty"`
	// Price: Current asking price, or the current bid on a live auction, in the site currency. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// ProductID: eBay catalog product identifier the listing is matched to.
	ProductID *string `json:"productId,omitempty"`
	// QuantityAvailable: Units the seller still has available, when the listing shows a quantity.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// QuantitySold: Units sold on this listing, when eBay shows a sold count.
	QuantitySold *int64 `json:"quantitySold,omitempty"`
	// ReturnsAccepted: True when the seller accepts returns.
	ReturnsAccepted *bool `json:"returnsAccepted,omitempty"`
	// SellerFeedbackCount: Seller's lifetime feedback count.
	SellerFeedbackCount *int64 `json:"sellerFeedbackCount,omitempty"`
	// SellerFeedbackPercent: Seller's positive-feedback percentage.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerName: Seller's eBay username, or the store's display name when the seller runs an eBay Store. Populated whenever the provider has data for the entity.
	SellerName *string `json:"sellerName,omitempty"`
	// SellerURL: Seller's eBay store or listings page.
	SellerURL *string `json:"sellerUrl,omitempty"`
	// ShippingCost: Shipping cost to the default destination as a numeric amount; absent when eBay quotes no flat cost.
	ShippingCost *float64 `json:"shippingCost,omitempty"`
	// Subtitle: Seller subtitle shown under the listing title.
	Subtitle *string `json:"subtitle,omitempty"`
	// Title: Listing title as it appears on eBay. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the listing was last modified.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical listing URL (tracking query params stripped). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Watchers: Number of shoppers watching the listing, when eBay shows it.
	Watchers *int64 `json:"watchers,omitempty"`
}

// EbayProductItemImage is a generated object type.
type EbayProductItemImage struct {
	// Height: Image height in pixels.
	Height *int64 `json:"height,omitempty"`
	// URL: Image URL.
	URL *string `json:"url,omitempty"`
	// Width: Image width in pixels.
	Width *int64 `json:"width,omitempty"`
}

// EbayProductFullInput is the request body for eBay Product Full (ebay.product_full).
type EbayProductFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `countryCode`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full eBay listing URL (e.g. https://www.ebay.com/itm/133576802017). Works on ended and sold listings as well as live ones, so it composes with ebay.sold_listings: pull the comps cheaply, then enrich the few you care about.
	URL string `json:"url"`
}

// EbayProductFullData is the data payload for eBay Product Full (ebay.product_full).
type EbayProductFullData struct {
	// Items: Listing detail record with the full item-specifics table (one element, for the requested listing URL). Populated whenever the provider has data for the entity.
	Items []EbayProductFullItem `json:"items"`
}

// EbayProductFullItem is a generated object type.
type EbayProductFullItem struct {
	// Availability: Stock state as eBay reports it (e.g. in_stock, out_of_stock).
	Availability *string `json:"availability,omitempty"`
	// Brand: Brand as listed, when the seller filled it in.
	Brand *string `json:"brand,omitempty"`
	// Category: Full category path, e.g. "Electronics>Cell Phones & Accessories>Cell Phones & Smartphones".
	Category *string `json:"category,omitempty"`
	// Condition: Item condition as listed (e.g. New, Used). Populated whenever the provider has data for the entity.
	Condition *string `json:"condition,omitempty"`
	// CountryCode: ISO country code of the eBay marketplace the listing is on, or null when the serving source does not report it.
	CountryCode *string `json:"countryCode,omitempty"`
	// Currency: ISO currency code of the price (e.g. USD, GBP).
	Currency *string `json:"currency,omitempty"`
	// Description: The seller's own listing description, as plain text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Gtin: Global Trade Item Number (UPC/EAN) as listed.
	Gtin *string `json:"gtin,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All listing image URLs, primary first. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ItemLocation: Where the item ships from, as displayed (e.g. Brooklyn, New York, United States).
	ItemLocation *string `json:"itemLocation,omitempty"`
	// ListingType: Sale format (e.g. Buy It Now, Auction, Buy It Now + Best Offer).
	ListingType *string `json:"listingType,omitempty"`
	// Price: Current effective price in the site currency: the discounted price when the seller is running a sale, otherwise the asking price. Populated whenever the provider has data for the entity.
	Price *float64 `json:"price,omitempty"`
	// QuantityAvailable: Units the seller still has available, when the listing shows a quantity.
	QuantityAvailable *int64 `json:"quantityAvailable,omitempty"`
	// QuantitySold: Units sold on this listing, when eBay shows a sold count.
	QuantitySold *int64 `json:"quantitySold,omitempty"`
	// ReturnWindow: Days the buyer has to return the item, when the seller accepts returns.
	ReturnWindow *int64 `json:"returnWindow,omitempty"`
	// SellerFeedbackCount: Seller's lifetime feedback count.
	SellerFeedbackCount *int64 `json:"sellerFeedbackCount,omitempty"`
	// SellerFeedbackPercent: Seller's positive-feedback percentage.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerName: Seller's eBay username, or the store's display name when the seller runs an eBay Store. Populated whenever the provider has data for the entity.
	SellerName *string `json:"sellerName,omitempty"`
	// SellerURL: Seller's eBay store or listings page.
	SellerURL *string `json:"sellerUrl,omitempty"`
	// Specifications: The listing's item-specifics table, as the seller filled it in. This is where MPN, Model, Storage Capacity, Compatible Brand and every other per-category attribute lives; the set of names varies by category. eBay's boilerplate condition blurb is removed. Populated whenever the provider has data for the entity.
	Specifications []EbayProductFullItemSpecification `json:"specifications,omitempty"`
	// Title: Listing title as it appears on eBay. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical listing URL (tracking query params stripped). Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EbayProductFullItemSpecification is a generated object type.
type EbayProductFullItemSpecification struct {
	// Name: Attribute name as eBay labels it (e.g. MPN, Storage Capacity).
	Name *string `json:"name,omitempty"`
	// Value: Attribute value as the seller entered it.
	Value *string `json:"value,omitempty"`
}

// EbayProductReviewsInput is the request body for eBay Product Reviews (ebay.product_reviews).
type EbayProductReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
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
	// ProductID: eBay catalog product id (ePID), the number in https://www.ebay.com/p/<productId>, e.g. 19040936896. eBay Product returns it for a listing tied to a catalog product.
	ProductID string `json:"productId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EbayProductReviewsData is the data payload for eBay Product Reviews (ebay.product_reviews).
type EbayProductReviewsData struct {
	// Items: Buyer reviews of the product. Populated whenever the provider has data for the entity.
	Items []EbayProductReviewsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of reviews, or null when this is the last page. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Rating: Average star rating, out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// RatingDistribution: Ratings at each star level, keyed "1" to "5".
	RatingDistribution map[string]int64 `json:"ratingDistribution,omitempty"`
	// TotalRatings: Star ratings the product has in all.
	TotalRatings *int64 `json:"totalRatings,omitempty"`
	// TotalReviews: Written reviews the product has in all.
	TotalReviews *int64 `json:"totalReviews,omitempty"`
}

// EbayProductReviewsItem is a generated object type.
type EbayProductReviewsItem struct {
	// Condition: The condition the reviewer bought (new, pre-owned, ...), when shown.
	Condition *string `json:"condition,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. eBay shows only the day a review was written, so this is midnight UTC of that day.
	CreatedUtc *int64 `json:"createdUtc,omitempty"`
	// HelpfulVotes: Readers who marked it helpful.
	HelpfulVotes *int64 `json:"helpfulVotes,omitempty"`
	// Rating: Stars given, 1 to 5. Populated whenever the provider has data for the entity.
	Rating float64 `json:"rating"`
	// ReviewID: eBay's id of the review. Populated whenever the provider has data for the entity.
	ReviewID string `json:"reviewId"`
	// Reviewer: The reviewer's eBay username.
	Reviewer *string `json:"reviewer,omitempty"`
	// SoldBy: The eBay seller the reviewer bought from, when shown.
	SoldBy *string `json:"soldBy,omitempty"`
	// Text: The review text.
	Text *string `json:"text,omitempty"`
	// Title: The review's headline.
	Title *string `json:"title,omitempty"`
	// UnhelpfulVotes: Readers who marked it not helpful.
	UnhelpfulVotes *int64 `json:"unhelpfulVotes,omitempty"`
	// VerifiedPurchase: True when eBay marks it a verified purchase.
	VerifiedPurchase *bool `json:"verifiedPurchase,omitempty"`
}

// EbaySearchInput is the request body for eBay Search (ebay.search).
type EbaySearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Condition: Filter by one or more item conditions; omit for all conditions (e.g. ["new", "open_box"]).
	Condition []string `json:"condition,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1 to 25, default 25).
	Limit *int64 `json:"limit,omitempty"`
	// ListingType: Restrict to a listing format; omit or use all for both (e.g. buy_it_now for fixed-price only).
	ListingType *string `json:"listingType,omitempty"`
	// MaxPrice: Optional maximum item price in USD.
	MaxPrice *int64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum item price in USD.
	MinPrice *int64 `json:"minPrice,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keywords, e.g. "nintendo switch" or "vintage levis 501".
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `sellerName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Result sort order; omit for eBay's Best Match (e.g. price_low sorts by lowest price plus shipping first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EbaySearchData is the data payload for eBay Search (ebay.search).
type EbaySearchData struct {
	// Items: Listing records: title, price, condition, shipping cost, seller info, image, and item URL. Populated whenever the provider has data for the entity.
	Items []EbaySearchItem `json:"items"`
}

// EbaySearchItem is a generated object type.
type EbaySearchItem struct {
	// BidCount: Bids placed so far, for auction listings.
	BidCount  *int64  `json:"bidCount,omitempty"`
	Condition *string `json:"condition,omitempty"`
	// Currency: ISO currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListingType: Auction, FixedPrice, etc. Null when the serving source does not publish the listing format.
	ListingType *string `json:"listingType,omitempty"`
	// Price: Listing price.
	Price *float64 `json:"price,omitempty"`
	// SellerFeedbackCount: Seller's lifetime feedback count, or null when the serving source does not publish it.
	SellerFeedbackCount *float64 `json:"sellerFeedbackCount,omitempty"`
	// SellerFeedbackPercent: Seller positive-feedback percentage, or null when the serving source does not publish it.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerName: Seller username, or null when the serving source does not publish the seller.
	SellerName *string `json:"sellerName,omitempty"`
	// ShippingCost: Shipping cost or free-delivery label.
	ShippingCost *string `json:"shippingCost,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EbaySellerInput is the request body for eBay Seller (ebay.seller).
type EbaySellerInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `feedbackScore`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: eBay seller username, as in https://www.ebay.com/usr/<username>, e.g. musicmagpie. eBay Search and eBay Product return it as sellerName.
	Username string `json:"username"`
}

// EbaySellerData is the data payload for eBay Seller (ebay.seller).
type EbaySellerData struct {
	// Items: Seller profile records (one per requested username). Populated whenever the provider has data for the entity.
	Items []EbaySellerItem `json:"items"`
}

// EbaySellerItem is a generated object type.
type EbaySellerItem struct {
	// Description: What the seller writes about itself on its store page, or null.
	Description *string `json:"description,omitempty"`
	// FeedbackScore: The seller's lifetime feedback score, or null when the serving source does not report it.
	FeedbackScore *int64 `json:"feedbackScore,omitempty"`
	// Followers: People following the seller, as eBay shows it: rounded where eBay rounds it (505K is 505000).
	Followers *int64 `json:"followers,omitempty"`
	// IsBusiness: True for a registered business seller, or null when the serving source does not report it.
	IsBusiness *bool `json:"isBusiness,omitempty"`
	// ItemsSold: Items the seller has sold, as eBay shows it: rounded where eBay rounds it (52.1M is 52100000).
	ItemsSold *int64 `json:"itemsSold,omitempty"`
	// Location: The country the seller is registered in, or null when the serving source does not report it.
	Location *string `json:"location,omitempty"`
	// MemberSinceUtc: When the seller joined eBay. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when the serving source does not report it.
	MemberSinceUtc *int64 `json:"memberSinceUtc,omitempty"`
	// NegativeLast12Months: Negative ratings received in the last 12 months, or null when the serving source does not report it.
	NegativeLast12Months *int64 `json:"negativeLast12Months,omitempty"`
	// NeutralLast12Months: Neutral ratings received in the last 12 months, or null when the serving source does not report it.
	NeutralLast12Months *int64 `json:"neutralLast12Months,omitempty"`
	// PositiveLast12Months: Positive ratings received in the last 12 months, or null when the serving source does not report it.
	PositiveLast12Months *int64 `json:"positiveLast12Months,omitempty"`
	// PositivePercent: Positive feedback over the last 12 months, as a percentage (99.5 means 99.5%). Populated whenever the provider has data for the entity.
	PositivePercent *float64 `json:"positivePercent,omitempty"`
	// StoreName: The seller's eBay Store name, or null when the seller has no store.
	StoreName *string `json:"storeName,omitempty"`
	// StoreURL: The seller's eBay Store page, or null when the seller has no store.
	StoreURL *string `json:"storeUrl,omitempty"`
	// TopRated: True when eBay shows the seller as Top Rated, or null when the serving source does not report it.
	TopRated *bool `json:"topRated,omitempty"`
	// URL: The seller's eBay profile page. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: The seller's eBay username. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// EbaySellerFeedbackInput is the request body for eBay Seller Feedback (ebay.seller_feedback).
type EbaySellerFeedbackInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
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
	// Username: eBay seller username, as in https://www.ebay.com/usr/<username>, e.g. musicmagpie. eBay Search and eBay Product return it as sellerName.
	Username string `json:"username"`
}

// EbaySellerFeedbackData is the data payload for eBay Seller Feedback (ebay.seller_feedback).
type EbaySellerFeedbackData struct {
	// AccurateDescriptionRating: Detailed seller rating for accurate description, out of 5.
	AccurateDescriptionRating *float64 `json:"accurateDescriptionRating,omitempty"`
	// CommunicationRating: Detailed seller rating for communication, out of 5.
	CommunicationRating *float64 `json:"communicationRating,omitempty"`
	// Items: Feedback entries the seller received, newest first. Populated whenever the provider has data for the entity.
	Items []EbaySellerFeedbackItem `json:"items"`
	// NegativeLast12Months: Negative ratings in the last 12 months.
	NegativeLast12Months *int64 `json:"negativeLast12Months,omitempty"`
	// NegativeLast6Months: Negative ratings in the last 6 months.
	NegativeLast6Months *int64 `json:"negativeLast6Months,omitempty"`
	// NegativeLastMonth: Negative ratings in the last month.
	NegativeLastMonth *int64 `json:"negativeLastMonth,omitempty"`
	// NeutralLast12Months: Neutral ratings in the last 12 months.
	NeutralLast12Months *int64 `json:"neutralLast12Months,omitempty"`
	// NeutralLast6Months: Neutral ratings in the last 6 months.
	NeutralLast6Months *int64 `json:"neutralLast6Months,omitempty"`
	// NeutralLastMonth: Neutral ratings in the last month.
	NeutralLastMonth *int64 `json:"neutralLastMonth,omitempty"`
	// NextCursor: Opaque cursor for the next page of feedback, or null when this is the last page. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor,omitempty"`
	// PositiveLast12Months: Positive ratings in the last 12 months.
	PositiveLast12Months *int64 `json:"positiveLast12Months,omitempty"`
	// PositiveLast6Months: Positive ratings in the last 6 months.
	PositiveLast6Months *int64 `json:"positiveLast6Months,omitempty"`
	// PositiveLastMonth: Positive ratings in the last month.
	PositiveLastMonth *int64 `json:"positiveLastMonth,omitempty"`
	// ShippingCostRating: Detailed seller rating for reasonable shipping cost, out of 5.
	ShippingCostRating *float64 `json:"shippingCostRating,omitempty"`
	// ShippingSpeedRating: Detailed seller rating for shipping speed, out of 5.
	ShippingSpeedRating *float64 `json:"shippingSpeedRating,omitempty"`
	// TotalFeedback: Feedback entries the member has received in all.
	TotalFeedback *int64 `json:"totalFeedback,omitempty"`
}

// EbaySellerFeedbackItem is a generated object type.
type EbaySellerFeedbackItem struct {
	// Automated: True for eBay's automatic feedback on an order delivered on time.
	Automated *bool `json:"automated,omitempty"`
	// Comment: The feedback text.
	Comment *string `json:"comment,omitempty"`
	// FeedbackID: eBay's id of the feedback entry. Populated whenever the provider has data for the entity.
	FeedbackID string `json:"feedbackId"`
	// From: Who left it, as eBay shows it (masked, e.g. c***7, or "eBay automated feedback").
	From *string `json:"from,omitempty"`
	// FromFeedbackScore: The feedback score of whoever left it, when eBay shows it.
	FromFeedbackScore *int64 `json:"fromFeedbackScore,omitempty"`
	// ItemCurrency: Currency code of itemPrice (e.g. USD, GBP).
	ItemCurrency *string `json:"itemCurrency,omitempty"`
	// ItemID: The eBay item the feedback is about.
	ItemID *string `json:"itemId,omitempty"`
	// ItemPrice: What the item sold for, in itemCurrency.
	ItemPrice *float64 `json:"itemPrice,omitempty"`
	// ItemTitle: The title of that item.
	ItemTitle *string `json:"itemTitle,omitempty"`
	// Rating: positive, neutral or negative. Populated whenever the provider has data for the entity.
	Rating string `json:"rating"`
	// Timeframe: When it was left, as eBay labels it (e.g. "Past month", "Past 6 months"); eBay shows no exact date.
	Timeframe *string `json:"timeframe,omitempty"`
	// VerifiedPurchase: True when eBay marks it a verified purchase.
	VerifiedPurchase *bool `json:"verifiedPurchase,omitempty"`
}

// EbaySellerListingsInput is the request body for eBay Seller Listings (ebay.seller_listings).
type EbaySellerListingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based page of the seller's listings, 60 a page. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: eBay seller username, as in https://www.ebay.com/usr/<username>, e.g. musicmagpie. eBay Search and eBay Product return it as sellerName.
	Username string `json:"username"`
}

// EbaySellerListingsData is the data payload for eBay Seller Listings (ebay.seller_listings).
type EbaySellerListingsData struct {
	// HasMore: True when another page of listings follows this one (request it with page + 1), or null when not reported.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: The seller's active listings. Populated whenever the provider has data for the entity.
	Items []EbaySellerListingsItem `json:"items"`
}

// EbaySellerListingsItem is a generated object type.
type EbaySellerListingsItem struct {
	// Condition: Condition as eBay shows it (Brand New, Pre-Owned, ...).
	Condition *string `json:"condition,omitempty"`
	// Currency: ISO currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// Image: Primary listing image URL.
	Image *string `json:"image,omitempty"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListingType: Buy It Now or Auction, as eBay shows it.
	ListingType *string `json:"listingType,omitempty"`
	// Location: Where the item ships from.
	Location *string `json:"location,omitempty"`
	// Price: Listing price.
	Price *float64 `json:"price,omitempty"`
	// ShippingCost: Shipping cost or free-delivery label.
	ShippingCost *string `json:"shippingCost,omitempty"`
	// Title: Listing title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EbaySoldListingsInput is the request body for eBay Sold Listings (ebay.sold_listings).
type EbaySoldListingsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CategoryID: Optional numeric eBay category id to search within (e.g. 9355 for Cell Phones & Smartphones, 9394 for Cell Phone Accessories).
	CategoryID *string `json:"categoryId,omitempty"`
	// Condition: Item condition filter (e.g. used).
	Condition *string `json:"condition,omitempty"`
	// EndDate: Only return listings sold on or before this date, inclusive, in YYYY-MM-DD format (e.g. 2026-09-15). This bound is applied to each page after it is fetched, so a page can hold fewer than limit listings, or none, while hasMore is still true: keep requesting the next page until hasMore is false.
	EndDate *string `json:"endDate,omitempty"`
	// FreeShipping: Not supported by the current sources: only false (no filter) is accepted; true is refused without charge.
	FreeShipping *bool `json:"freeShipping,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-60, default 60).
	Limit *int64 `json:"limit,omitempty"`
	// ListingType: Restrict to a listing format; omit or use all for both (e.g. auction for auction sales only).
	ListingType *string `json:"listingType,omitempty"`
	// MaxPrice: Optional maximum sold price in the site currency (e.g. 500).
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum sold price in the site currency (e.g. 200).
	MinPrice *float64 `json:"minPrice,omitempty"`
	// Page: 1-based results page. Use with hasMore in the output to paginate, and keep query, filters, and limit the same while walking pages, because limit sets the page size.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword for sold items (e.g. iphone 13 pro).
	Query string `json:"query"`
	// ReturnsAccepted: Not supported by the current sources: only false (no filter) is accepted; true is refused without charge.
	ReturnsAccepted *bool `json:"returnsAccepted,omitempty"`
	// Seller: Only this eBay seller's sold listings (eBay username).
	Seller *string `json:"seller,omitempty"`
	// Site: eBay country site to search. Sold-listing coverage is currently US only.
	Site *string `json:"site,omitempty"`
	// Sort: Result sort order; omitted means ended_recently (e.g. price_high sorts by highest sold price plus shipping first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Only return listings sold on or after this date, inclusive, in YYYY-MM-DD format (e.g. 2026-09-01).
	StartDate *string `json:"startDate,omitempty"`
}

// EbaySoldListingsData is the data payload for eBay Sold Listings (ebay.sold_listings).
type EbaySoldListingsData struct {
	// HasMore: True when another results page exists. With endDate set a page can be short or empty while this is still true; request page + 1 to continue.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Sold listing records: title, sold price, sale date, condition, seller, and item URL. Populated whenever the provider has data for the entity.
	Items []EbaySoldListingsItem `json:"items"`
}

// EbaySoldListingsItem is a generated object type.
type EbaySoldListingsItem struct {
	// BestOfferAccepted: True when eBay marked the sale as Best Offer accepted. Absent when the source could not tell.
	BestOfferAccepted *bool `json:"bestOfferAccepted,omitempty"`
	// BidCount: Number of bids the listing received, for auction sales.
	BidCount *int64 `json:"bidCount,omitempty"`
	// Condition: Item condition as listed (e.g. Pre-Owned).
	Condition *string `json:"condition,omitempty"`
	// CountryCode: ISO country code of the eBay marketplace the sale happened on.
	CountryCode *string `json:"countryCode,omitempty"`
	// Epid: eBay catalog product identifier (ePID), when the listing is matched to a catalog product.
	Epid *string `json:"epid,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: All listing image URLs, primary first.
	Images []string `json:"images,omitempty"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListingType: Sale format: Auction or Fixed price.
	ListingType *string `json:"listingType,omitempty"`
	// SellerFeedbackCount: Seller's lifetime feedback count. Populated whenever the provider has data for the entity.
	SellerFeedbackCount *int64 `json:"sellerFeedbackCount,omitempty"`
	// SellerFeedbackPercent: Seller's positive-feedback percentage. Populated whenever the provider has data for the entity.
	SellerFeedbackPercent *float64 `json:"sellerFeedbackPercent,omitempty"`
	// SellerUsername: Seller's eBay username. Populated whenever the provider has data for the entity.
	SellerUsername *string `json:"sellerUsername,omitempty"`
	// ShippingCost: Shipping the buyer paid, in the site currency (e.g. "$5.55"; "$0" is free shipping).
	ShippingCost *string `json:"shippingCost,omitempty"`
	// SoldCurrency: ISO currency code of the sold price (e.g. USD).
	SoldCurrency *string `json:"soldCurrency,omitempty"`
	// SoldPrice: Final sold price in the site currency. When bestOfferAccepted is true this is the listing's asking price: eBay does not publish the accepted offer amount.
	SoldPrice *float64 `json:"soldPrice,omitempty"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the sale ended. Most sales carry the time to the minute; some carry only the day, as midnight UTC.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Title: Listing title as it appeared on eBay. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EbaySoldListingsThinInput is the request body for eBay Sold Listings (Basic) (ebay.sold_listings_thin).
type EbaySoldListingsThinInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Condition: Item condition filter (e.g. used).
	Condition *string `json:"condition,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-60, default 25).
	Limit *int64 `json:"limit,omitempty"`
	// ListingType: Restrict to a listing format; omit or use all for both (e.g. auction for auction sales only).
	ListingType *string `json:"listingType,omitempty"`
	// MaxPrice: Optional maximum sold price in the site currency (e.g. 500).
	MaxPrice *float64 `json:"maxPrice,omitempty"`
	// MinPrice: Optional minimum sold price in the site currency (e.g. 200).
	MinPrice *float64 `json:"minPrice,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword for sold items (e.g. iphone 13 pro).
	Query string `json:"query"`
	// Site: eBay country site to search. Sold-listing coverage is currently US only.
	Site *string `json:"site,omitempty"`
	// Sort: Result sort order; omitted means ended_recently (e.g. price_high sorts by highest sold price plus shipping first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EbaySoldListingsThinData is the data payload for eBay Sold Listings (Basic) (ebay.sold_listings_thin).
type EbaySoldListingsThinData struct {
	// Items: Sold listing records: title, sold price, sale date, condition, format, bids, and item URL, without seller details. Populated whenever the provider has data for the entity.
	Items []EbaySoldListingsThinItem `json:"items"`
}

// EbaySoldListingsThinItem is a generated object type.
type EbaySoldListingsThinItem struct {
	// BestOfferAccepted: True when eBay marked the sale as Best Offer accepted. Absent when the source could not tell.
	BestOfferAccepted *bool `json:"bestOfferAccepted,omitempty"`
	// BidCount: Number of bids the listing received, for auction sales.
	BidCount *int64 `json:"bidCount,omitempty"`
	// Condition: Item condition as listed (e.g. Pre-Owned).
	Condition *string `json:"condition,omitempty"`
	// Image: Primary listing image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// ItemID: eBay item identifier. Populated whenever the provider has data for the entity.
	ItemID string `json:"itemId"`
	// ListingType: Sale format: Auction or Fixed price.
	ListingType *string `json:"listingType,omitempty"`
	// ShippingCost: Shipping the buyer paid, in the site currency (e.g. "$5.55"; "$0" is free shipping).
	ShippingCost *string `json:"shippingCost,omitempty"`
	// SoldCurrency: ISO currency code of the sold price (e.g. USD).
	SoldCurrency *string `json:"soldCurrency,omitempty"`
	// SoldPrice: Final sold price in the site currency. When bestOfferAccepted is true this is the listing's asking price: eBay does not publish the accepted offer amount.
	SoldPrice *float64 `json:"soldPrice,omitempty"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the sale ended. Most sales carry the time to the minute; some carry only the day, as midnight UTC.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Title: Listing title as it appeared on eBay. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// EbayNamespace exposes typed methods for the ebay platform.
type EbayNamespace struct {
	client *Client
}

// AcceptedOffers calls eBay Accepted Offer Prices (slug "ebay.accepted_offers").
//
// Retrieve completed eBay sales for any keyword with the price the buyer actually paid, including accepted Best Offer amounts where available, plus the sale date, units sold, shipping, and format. History is available back to December 2023. Auctions are never Best Offers, so look at fixed-price sales. Results come back newest first, so with a small limit the sales can cover only the last few days of a date window; raise limit (up to 240) or walk pages to cover more of it. To page, send page 2, 3 and so on while hasMore is true, keeping query, dates, filters and limit the same; paging needs a limit of at least 10.
func (n *EbayNamespace) AcceptedOffers(ctx context.Context, input EbayAcceptedOffersInput, opts ...RequestOption) (*RunResult[EbayAcceptedOffersData], error) {
	return runTyped[EbayAcceptedOffersData](ctx, n.client, "ebay.accepted_offers", input, opts...)
}

// Product calls eBay Product (slug "ebay.product").
//
// Fetch one eBay listing by URL and get the full offer record: price, condition, shipping, item location, seller feedback, quantity, watchers, and live auction state (bid count and end time).
func (n *EbayNamespace) Product(ctx context.Context, input EbayProductInput, opts ...RequestOption) (*RunResult[EbayProductData], error) {
	return runTyped[EbayProductData](ctx, n.client, "ebay.product", input, opts...)
}

// ProductFull calls eBay Product Full (slug "ebay.product_full").
//
// Fetch one eBay listing by URL with the complete item-specifics table the seller filled in (MPN, model, capacity, compatibility and every other per-category attribute), the seller's full description, every listing image, and the seller's feedback record.
func (n *EbayNamespace) ProductFull(ctx context.Context, input EbayProductFullInput, opts ...RequestOption) (*RunResult[EbayProductFullData], error) {
	return runTyped[EbayProductFullData](ctx, n.client, "ebay.product_full", input, opts...)
}

// ProductReviews calls eBay Product Reviews (slug "ebay.product_reviews").
//
// Read buyer reviews of one eBay catalog product (the eBay product page, by its product id), 10 a page, newest first: each review's stars, title, text, reviewer, date, verified-purchase flag, condition bought and seller, plus the product's average rating, rating and review counts and star distribution.
func (n *EbayNamespace) ProductReviews(ctx context.Context, input EbayProductReviewsInput, opts ...RequestOption) (*RunResult[EbayProductReviewsData], error) {
	return runTyped[EbayProductReviewsData](ctx, n.client, "ebay.product_reviews", input, opts...)
}

// IterProductReviews iterates items across pages for eBay Product Reviews (slug "ebay.product_reviews").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Read buyer reviews of one eBay catalog product (the eBay product page, by its product id), 10 a page, newest first: each review's stars, title, text, reviewer, date, verified-purchase flag, condition bought and seller, plus the product's average rating, rating and review counts and star distribution.
func (n *EbayNamespace) IterProductReviews(ctx context.Context, input EbayProductReviewsInput, opts ...RequestOption) *Paginator[EbayProductReviewsItem, EbayProductReviewsData] {
	return newPaginator[EbayProductReviewsItem, EbayProductReviewsData](n.client, "ebay.product_reviews", input, "items", "nextCursor", opts...)
}

// Search calls eBay Search (slug "ebay.search").
//
// Search eBay active listings by keyword with optional price-range, item-condition, listing-type, and sort filters and get title, price, condition, shipping, and seller in one normalized response.
func (n *EbayNamespace) Search(ctx context.Context, input EbaySearchInput, opts ...RequestOption) (*RunResult[EbaySearchData], error) {
	return runTyped[EbaySearchData](ctx, n.client, "ebay.search", input, opts...)
}

// Seller calls eBay Seller (slug "ebay.seller").
//
// Look up one eBay seller by username and get its store name and link, positive feedback share, items sold, followers, feedback score, member-since date, country, business and Top Rated status, and 12-month rating counts, in one normalized response.
func (n *EbayNamespace) Seller(ctx context.Context, input EbaySellerInput, opts ...RequestOption) (*RunResult[EbaySellerData], error) {
	return runTyped[EbaySellerData](ctx, n.client, "ebay.seller", input, opts...)
}

// SellerFeedback calls eBay Seller Feedback (slug "ebay.seller_feedback").
//
// Read the feedback an eBay seller has received, newest first, 25 entries a page: each entry's rating, comment, who left it, when, and the item and price it was about, plus the seller's total feedback count, 1, 6 and 12-month rating counts and detailed seller ratings.
func (n *EbayNamespace) SellerFeedback(ctx context.Context, input EbaySellerFeedbackInput, opts ...RequestOption) (*RunResult[EbaySellerFeedbackData], error) {
	return runTyped[EbaySellerFeedbackData](ctx, n.client, "ebay.seller_feedback", input, opts...)
}

// IterSellerFeedback iterates items across pages for eBay Seller Feedback (slug "ebay.seller_feedback").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Read the feedback an eBay seller has received, newest first, 25 entries a page: each entry's rating, comment, who left it, when, and the item and price it was about, plus the seller's total feedback count, 1, 6 and 12-month rating counts and detailed seller ratings.
func (n *EbayNamespace) IterSellerFeedback(ctx context.Context, input EbaySellerFeedbackInput, opts ...RequestOption) *Paginator[EbaySellerFeedbackItem, EbaySellerFeedbackData] {
	return newPaginator[EbaySellerFeedbackItem, EbaySellerFeedbackData](n.client, "ebay.seller_feedback", input, "items", "nextCursor", opts...)
}

// SellerListings calls eBay Seller Listings (slug "ebay.seller_listings").
//
// List the items one eBay seller has for sale, by username, 60 a page: each listing's item id, title, link, price, currency, condition, Buy It Now or auction, shipping, location and image.
func (n *EbayNamespace) SellerListings(ctx context.Context, input EbaySellerListingsInput, opts ...RequestOption) (*RunResult[EbaySellerListingsData], error) {
	return runTyped[EbaySellerListingsData](ctx, n.client, "ebay.seller_listings", input, opts...)
}

// SoldListings calls eBay Sold Listings (slug "ebay.sold_listings").
//
// Retrieve recently sold eBay listings for any keyword with optional price-range, condition, category, sold-date, and sort filters, page by page (sold price, sale date, condition, seller, item details); ideal for pricing research.
func (n *EbayNamespace) SoldListings(ctx context.Context, input EbaySoldListingsInput, opts ...RequestOption) (*RunResult[EbaySoldListingsData], error) {
	return runTyped[EbaySoldListingsData](ctx, n.client, "ebay.sold_listings", input, opts...)
}

// SoldListingsThin calls eBay Sold Listings (Basic) (slug "ebay.sold_listings_thin").
//
// Retrieve recently sold eBay listings for any keyword with the sold price, sale date, condition, format, bids, and whether a Best Offer was accepted, without seller details; the lighter sibling of eBay Sold Listings for price comps.
func (n *EbayNamespace) SoldListingsThin(ctx context.Context, input EbaySoldListingsThinInput, opts ...RequestOption) (*RunResult[EbaySoldListingsThinData], error) {
	return runTyped[EbaySoldListingsThinData](ctx, n.client, "ebay.sold_listings_thin", input, opts...)
}
