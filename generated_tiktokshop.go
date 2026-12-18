// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// TiktokShopCategoriesInput is the request body for TikTok Shop Categories (tiktok_shop.categories).
type TiktokShopCategoriesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Country code of the TikTok Shop market whose category tree to list. Only US and VN publish a category tree.
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopCategoriesData is the data payload for TikTok Shop Categories (tiktok_shop.categories).
type TiktokShopCategoriesData struct {
	// Categories: Top-level TikTok Shop categories for the market, each with its child categories. Populated whenever the provider has data for the entity.
	Categories []TiktokShopCategoriesCategorie `json:"categories"`
}

// TiktokShopCategoriesCategorie is a generated object type.
type TiktokShopCategoriesCategorie struct {
	// CategoryID: TikTok Shop category id. Populated whenever the provider has data for the entity.
	CategoryID string `json:"categoryId"`
	// Children: Child categories one level down.
	Children []TiktokShopCategoriesCategorieChildren `json:"children,omitempty"`
	// Image: Category tile image URL.
	Image *string `json:"image,omitempty"`
	// IsLeaf: True when the category has no children.
	IsLeaf *bool `json:"isLeaf,omitempty"`
	// Name: Display name of the category. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Slug: URL slug of the category.
	Slug *string `json:"slug,omitempty"`
}

// TiktokShopCategoriesCategorieChildren is a generated object type.
type TiktokShopCategoriesCategorieChildren struct {
	// CategoryID: TikTok Shop category id.
	CategoryID string `json:"categoryId"`
	// Image: Category image URL.
	Image *string `json:"image,omitempty"`
	// IsLeaf: True when the category has no children.
	IsLeaf *bool `json:"isLeaf,omitempty"`
	// Name: Display name of the category.
	Name string `json:"name"`
	// Slug: URL slug of the category.
	Slug *string `json:"slug,omitempty"`
}

// TiktokShopCreatorInput is the request body for TikTok Shop Creator (tiktok_shop.creator).
type TiktokShopCreatorInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: TikTok handle of the creator or shop account, without the @ (e.g. golinutrition).
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Country code of the TikTok Shop market. Only the US market is served; creators in other markets are not available.
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopCreatorData is the data payload for TikTok Shop Creator (tiktok_shop.creator).
type TiktokShopCreatorData struct {
	// AudienceAge: Follower age distribution.
	AudienceAge []TiktokShopCreatorAudienceAge `json:"audienceAge,omitempty"`
	// AudienceGender: Follower gender distribution.
	AudienceGender []TiktokShopCreatorAudienceGender `json:"audienceGender,omitempty"`
	// AudienceLocations: Top follower locations.
	AudienceLocations []TiktokShopCreatorAudienceLocation `json:"audienceLocations,omitempty"`
	// AvgCommissionRange: Banded average affiliate commission rate the creator earns. Empty when upstream does not publish it.
	AvgCommissionRange *string `json:"avgCommissionRange,omitempty"`
	// AvgLiveLikes: Average likes per live stream.
	AvgLiveLikes *float64 `json:"avgLiveLikes,omitempty"`
	// AvgLiveViews: Average viewers per live stream.
	AvgLiveViews *float64 `json:"avgLiveViews,omitempty"`
	// AvgVideoComments: Average comments per video.
	AvgVideoComments *float64 `json:"avgVideoComments,omitempty"`
	// AvgVideoLikes: Average likes per video.
	AvgVideoLikes *float64 `json:"avgVideoLikes,omitempty"`
	// AvgVideoViews: Average views per video.
	AvgVideoViews *float64 `json:"avgVideoViews,omitempty"`
	// Bio: Creator bio text.
	Bio *string `json:"bio,omitempty"`
	// BrandCollaborations: Number of distinct brands the creator has collaborated with.
	BrandCollaborations *int64 `json:"brandCollaborations,omitempty"`
	// Categories: TikTok Shop categories the creator sells in.
	Categories []TiktokShopCreatorCategorie `json:"categories,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// GmvRange: Banded gross merchandise value the creator has driven, e.g. "$25K-$60K". Upstream publishes a band rather than an exact figure.
	GmvRange *string `json:"gmvRange,omitempty"`
	// Gpm: Gross merchandise value per thousand views. Null when upstream does not publish it.
	Gpm *float64 `json:"gpm,omitempty"`
	// Handle: TikTok handle of the creator, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Creator avatar URL.
	Image *string `json:"image,omitempty"`
	// LiveCount: Number of live streams in the measured window.
	LiveCount *int64 `json:"liveCount,omitempty"`
	// LiveEngagementRate: Engagement rate on live streams, as a percentage.
	LiveEngagementRate *float64 `json:"liveEngagementRate,omitempty"`
	// Nickname: Display name of the creator. Populated whenever the provider has data for the entity.
	Nickname *string `json:"nickname,omitempty"`
	// PostRate: Share of the creator's posts that carry a shop product, as a percentage.
	PostRate *float64 `json:"postRate,omitempty"`
	// PromotedProducts: Number of TikTok Shop products the creator has promoted.
	PromotedProducts *int64 `json:"promotedProducts,omitempty"`
	// Rating: Creator rating. Null when upstream does not publish it.
	Rating *float64 `json:"rating,omitempty"`
	// Region: Two-letter country code of the creator's TikTok Shop market.
	Region *string `json:"region,omitempty"`
	// VideoCount: Number of videos posted in the measured window.
	VideoCount *int64 `json:"videoCount,omitempty"`
	// VideoEngagementRate: Engagement rate on videos, as a percentage.
	VideoEngagementRate *float64 `json:"videoEngagementRate,omitempty"`
}

// TiktokShopCreatorAudienceAge is a generated object type.
type TiktokShopCreatorAudienceAge struct {
	// Bucket: Age bucket, e.g. 25-34.
	Bucket *string `json:"bucket,omitempty"`
	// SharePct: Share of followers in this bucket, as a percentage.
	SharePct *float64 `json:"sharePct,omitempty"`
}

// TiktokShopCreatorAudienceGender is a generated object type.
type TiktokShopCreatorAudienceGender struct {
	// Gender: Gender label as published upstream.
	Gender *string `json:"gender,omitempty"`
	// SharePct: Share of followers, as a percentage.
	SharePct *float64 `json:"sharePct,omitempty"`
}

// TiktokShopCreatorAudienceLocation is a generated object type.
type TiktokShopCreatorAudienceLocation struct {
	// Followers: Followers in this location.
	Followers *int64 `json:"followers,omitempty"`
	// State: State or region name.
	State *string `json:"state,omitempty"`
}

// TiktokShopCreatorCategorie is a generated object type.
type TiktokShopCreatorCategorie struct {
	// CategoryID: TikTok Shop category id.
	CategoryID *string `json:"categoryId,omitempty"`
	// Name: Category display name.
	Name *string `json:"name,omitempty"`
}

// TiktokShopProductInput is the request body for TikTok Shop Product (tiktok_shop.product).
type TiktokShopProductInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Two-letter country code for the proxy location used to access region-specific products (e.g. US, GB, FR). Defaults to US.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `brand`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok Shop product detail page URL (e.g. https://www.tiktok.com/shop/pdp/.../1729587769570529799).
	URL string `json:"url"`
}

// TiktokShopProductData is the data payload for TikTok Shop Product (tiktok_shop.product).
type TiktokShopProductData struct {
	// Brand: Brand as the seller listed it. Omitted when not listed or when the serving source does not report it.
	Brand *string `json:"brand,omitempty"`
	// Category: Top-level TikTok Shop category, e.g. "Health". Omitted when the serving source does not report it.
	Category *string `json:"category,omitempty"`
	// Currency: Populated whenever the provider has data for the entity.
	Currency string `json:"currency"`
	// Images: Product photo URLs, main photo first. Populated whenever the provider has data for the entity.
	Images []string `json:"images,omitempty"`
	// OriginalPrice: Populated whenever the provider has data for the entity.
	OriginalPrice string `json:"originalPrice"`
	// Price: Populated whenever the provider has data for the entity.
	Price string `json:"price"`
	// ProductID: Populated whenever the provider has data for the entity.
	ProductID   string  `json:"productId"`
	Rating      float64 `json:"rating"`
	ReviewCount int64   `json:"reviewCount"`
	// SellerID: TikTok Shop seller id, for joining to the seller's other products. Populated whenever the provider has data for the entity.
	SellerID *string `json:"sellerId,omitempty"`
	// SellerLocation: Where the seller is based, or null when the serving source does not report it.
	SellerLocation *string `json:"sellerLocation"`
	// SellerName: Populated whenever the provider has data for the entity.
	SellerName string `json:"sellerName"`
	SoldCount  int64  `json:"soldCount"`
	// Specifications: The product's attribute table as the seller filled it in (brand, flavor, manufacturer and so on); the set of names varies by category. Omitted when the serving source does not report it.
	Specifications []TiktokShopProductSpecification `json:"specifications,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Product detail page URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// TiktokShopProductSpecification is a generated object type.
type TiktokShopProductSpecification struct {
	// Name: Attribute name, e.g. Brand.
	Name string `json:"name"`
	// Value: Attribute value as the seller entered it.
	Value string `json:"value"`
}

// TiktokShopProductAffiliatesInput is the request body for TikTok Shop Product Affiliates (tiktok_shop.product_affiliates).
type TiktokShopProductAffiliatesInput struct {
	// ActiveWithinDays: Only creators who promoted a product within this many days.
	ActiveWithinDays *int64 `json:"activeWithinDays,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CategoryIDs: Comma-separated TikTok Shop category ids: only creators who promote products in them.
	CategoryIDs *string `json:"categoryIds,omitempty"`
	// ExcludePromotersOfProducts: Comma-separated TikTok Shop product ids or links: leave out creators who promoted any of them.
	ExcludePromotersOfProducts *string `json:"excludePromotersOfProducts,omitempty"`
	// ExcludePromotersOfShops: Comma-separated TikTok Shop shop ids or links: leave out creators who promoted any of their products.
	ExcludePromotersOfShops *string `json:"excludePromotersOfShops,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: How many creators to return, 1 to 25. Default 10. You are charged per creator returned.
	Limit *int64 `json:"limit,omitempty"`
	// Markets: Comma-separated TikTok Shop markets to search: US, GB, SG (up to 3). Default all three.
	Markets *string `json:"markets,omitempty"`
	// MaxFollowers: Maximum followers.
	MaxFollowers *int64 `json:"maxFollowers,omitempty"`
	// MaxGmvUSD: Maximum sales (GMV) over the period, USD.
	MaxGmvUSD *float64 `json:"maxGmvUsd,omitempty"`
	// MaxGpmUSD: Maximum sales per 1,000 video views, USD.
	MaxGpmUSD *float64 `json:"maxGpmUsd,omitempty"`
	// MaxMedianComments: Maximum median comments of the creator's recent videos.
	MaxMedianComments *int64 `json:"maxMedianComments,omitempty"`
	// MaxMedianLikes: Maximum median likes of the creator's recent videos.
	MaxMedianLikes *int64 `json:"maxMedianLikes,omitempty"`
	// MaxMedianPlays: Maximum median plays of the creator's recent videos.
	MaxMedianPlays *int64 `json:"maxMedianPlays,omitempty"`
	// MinFollowers: Minimum followers.
	MinFollowers *int64 `json:"minFollowers,omitempty"`
	// MinGmvUSD: Minimum sales (GMV) over the period, USD.
	MinGmvUSD *float64 `json:"minGmvUsd,omitempty"`
	// MinGpmUSD: Minimum sales per 1,000 video views, USD.
	MinGpmUSD *float64 `json:"minGpmUsd,omitempty"`
	// MinGrowthPct: Minimum sales growth on the period before, percent.
	MinGrowthPct *float64 `json:"minGrowthPct,omitempty"`
	// MinMedianComments: Minimum median comments of the creator's recent videos.
	MinMedianComments *int64 `json:"minMedianComments,omitempty"`
	// MinMedianLikes: Minimum median likes of the creator's recent videos.
	MinMedianLikes *int64 `json:"minMedianLikes,omitempty"`
	// MinMedianPlays: Minimum median plays of the creator's recent videos.
	MinMedianPlays *int64 `json:"minMedianPlays,omitempty"`
	// PeriodDays: The period, in days, that the sales figures and the sort use: 7, 30 or 90. Default 30.
	PeriodDays *string `json:"periodDays,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SortBy: Order, highest first: gmv (sales, the default), growth (sales growth on the period before) or followers.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The product's TikTok Shop link, such as https://shop.tiktok.com/us/pdp/1732321194921726640, or its 19-digit product id.
	URL string `json:"url"`
}

// TiktokShopProductAffiliatesData is the data payload for TikTok Shop Product Affiliates (tiktok_shop.product_affiliates).
type TiktokShopProductAffiliatesData struct {
	// Creators: Matching TikTok Shop affiliate creators, highest first by the chosen sort.
	Creators []TiktokShopProductAffiliatesCreator `json:"creators"`
}

// TiktokShopProductAffiliatesCreator is a generated object type.
type TiktokShopProductAffiliatesCreator struct {
	// AvgItemPriceUSD: Average price of the items the creator sold, USD.
	AvgItemPriceUSD *float64 `json:"avgItemPriceUsd,omitempty"`
	// Bio: The creator's profile bio.
	Bio *string `json:"bio,omitempty"`
	// Categories: TikTok Shop categories of the products the creator promotes.
	Categories []string `json:"categories,omitempty"`
	// DisplayName: The creator's display name.
	DisplayName *string `json:"displayName,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts the creator follows.
	Following *int64 `json:"following,omitempty"`
	// GmvGrowthPct30d: Sales growth over the last 30 days against the 30 days before, percent.
	GmvGrowthPct30d *float64 `json:"gmvGrowthPct30d,omitempty"`
	// GmvGrowthPct7d: Sales growth over the last 7 days against the 7 days before, percent.
	GmvGrowthPct7d *float64 `json:"gmvGrowthPct7d,omitempty"`
	// GmvGrowthPct90d: Sales growth over the last 90 days against the 90 days before, percent. Often null.
	GmvGrowthPct90d *float64 `json:"gmvGrowthPct90d,omitempty"`
	// GmvUsd30d: Sales the creator drove in the last 30 days, USD.
	GmvUsd30d *float64 `json:"gmvUsd30d,omitempty"`
	// GmvUsd7d: Sales (gross merchandise value) the creator drove in the last 7 days, USD.
	GmvUsd7d *float64 `json:"gmvUsd7d,omitempty"`
	// GmvUsd90d: Sales the creator drove in the last 90 days, USD.
	GmvUsd90d *float64 `json:"gmvUsd90d,omitempty"`
	// GpmUSD: Sales per 1,000 video views, USD.
	GpmUSD *float64 `json:"gpmUsd,omitempty"`
	// Handle: The creator's TikTok username, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Avatar image URL. Often null.
	Image *string `json:"image,omitempty"`
	// LastPromotionUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the creator last promoted a product.
	LastPromotionUtc *int64 `json:"lastPromotionUtc,omitempty"`
	// LifetimeGmvUSD: Sales the creator has driven in total, USD.
	LifetimeGmvUSD *float64 `json:"lifetimeGmvUsd,omitempty"`
	// Likes: Total likes across the creator's videos.
	Likes *int64 `json:"likes,omitempty"`
	// Products: Products the creator promotes, with their sales through the creator.
	Products []TiktokShopProductAffiliatesCreatorProduct `json:"products,omitempty"`
	// ProductsPromoted: How many products the creator has promoted.
	ProductsPromoted *int64 `json:"productsPromoted,omitempty"`
	// SalesMarket: The TikTok Shop market the sales figures are for: US, GB or SG.
	SalesMarket *string `json:"salesMarket,omitempty"`
	// SecUID: TikTok's secure user id for the creator, accepted by the other TikTok APIs.
	SecUID *string `json:"secUid,omitempty"`
	// ShopsPromoted: How many shops' products the creator has promoted.
	ShopsPromoted *int64 `json:"shopsPromoted,omitempty"`
	// UnitsSold: Units sold through the creator over the requested period.
	UnitsSold *int64 `json:"unitsSold,omitempty"`
	// URL: The creator's TikTok profile URL.
	URL *string `json:"url,omitempty"`
	// Verified: True when the account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// Videos: How many videos the creator has posted.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokShopProductAffiliatesCreatorProduct is a generated object type.
type TiktokShopProductAffiliatesCreatorProduct struct {
	// GmvUsd30d: Sales of the product through the creator in the last 30 days, USD.
	GmvUsd30d *float64 `json:"gmvUsd30d,omitempty"`
	// LastPromotedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the creator last promoted the product.
	LastPromotedUtc *int64 `json:"lastPromotedUtc,omitempty"`
	// Name: Product name.
	Name *string `json:"name,omitempty"`
	// PriceUSD: Product price, USD.
	PriceUSD *float64 `json:"priceUsd,omitempty"`
	// ProductID: TikTok Shop product id.
	ProductID string `json:"productId"`
	// SellerID: TikTok Shop seller id.
	SellerID *string `json:"sellerId,omitempty"`
	// ShopName: Name of the shop selling the product.
	ShopName *string `json:"shopName,omitempty"`
	// UnitsSold30d: Units of the product sold through the creator in the last 30 days.
	UnitsSold30d *int64 `json:"unitsSold30d,omitempty"`
	// URL: TikTok Shop product page URL.
	URL *string `json:"url,omitempty"`
	// Videos: How many of the creator's videos promote the product.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokShopProductReviewsInput is the request body for TikTok Shop Product Reviews (tiktok_shop.product_reviews).
type TiktokShopProductReviewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based results page. Use with hasMore in the output to paginate.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Two-letter country code of the product's shop region (e.g. US). Strongly recommended for correct results.
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `rating`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be empty on a review that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok Shop product URL (e.g. https://www.tiktok.com/shop/pdp/.../1729385633899532161).
	URL string `json:"url"`
}

// TiktokShopProductReviewsData is the data payload for TikTok Shop Product Reviews (tiktok_shop.product_reviews).
type TiktokShopProductReviewsData struct {
	// HasMore: True when more reviews are available beyond this page.
	HasMore bool `json:"hasMore"`
	// Rating: Overall product score (1-5), or null when the serving source does not report it.
	Rating *float64 `json:"rating"`
	// Reviews: Product reviews. Populated whenever the provider has data for the entity.
	Reviews []TiktokShopProductReviewsReview `json:"reviews"`
	// TotalReviews: Total number of reviews for the product, or null when the serving source does not report it.
	TotalReviews *int64 `json:"totalReviews"`
}

// TiktokShopProductReviewsReview is a generated object type.
type TiktokShopProductReviewsReview struct {
	// AvatarURL: Reviewer's avatar image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Country: Reviewer's country code.
	Country string `json:"country"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the review was posted. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Review identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Images: Photos the reviewer attached, as image URLs; empty when the review has none. Some are signed and short-lived, so the query string is kept intact. Omitted when the serving source does not report review photos.
	Images []string `json:"images,omitempty"`
	// ProductID: Identifier of the reviewed product.
	ProductID *string `json:"productId,omitempty"`
	// Rating: Star rating for this review (1-5).
	Rating float64 `json:"rating"`
	// ReviewerName: Display name of the reviewer. Populated whenever the provider has data for the entity.
	ReviewerName string `json:"reviewerName"`
	// SKU: Variant bought, e.g. "Color: Black". Populated whenever the provider has data for the entity.
	SKU string `json:"sku"`
	// Text: Review text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// VerifiedPurchase: True when the review is from a verified purchase.
	VerifiedPurchase bool `json:"verifiedPurchase"`
}

// TiktokShopSearchInput is the request body for TikTok Shop Search (tiktok_shop.search).
type TiktokShopSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Country code of the TikTok Shop market to search (e.g. US).
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum products to return, honoured on US searches up to 30. Other countries and larger values return every product TikTok Shop gives for the query, typically about 30 and occasionally more than 50. The price per call is the same either way.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword for TikTok Shop products (e.g. wireless earbuds).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `currency`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a product that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopSearchData is the data payload for TikTok Shop Search (tiktok_shop.search).
type TiktokShopSearchData struct {
	// Items: Product records matching the search query: id, title, price, sales count, rating, seller, and product URL. Populated whenever the provider has data for the entity.
	Items []TiktokShopSearchItem `json:"items"`
}

// TiktokShopSearchItem is a generated object type.
type TiktokShopSearchItem struct {
	// Currency: ISO currency name, e.g. USD.
	Currency *string `json:"currency,omitempty"`
	// DiscountPct: Discount off the original price as a percentage, e.g. 10 for 10% off. Omitted when the product is not discounted.
	DiscountPct *float64 `json:"discountPct,omitempty"`
	// Image: Product image URL.
	Image *string `json:"image,omitempty"`
	// OriginalPrice: Pre-discount list price. Omitted when the product is not on sale.
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	// Price: Current sale price.
	Price *float64 `json:"price,omitempty"`
	// ProductID: TikTok Shop product id. Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average review score. Omitted when the product has no rating yet.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of reviews. Omitted when the lane that served this request does not report it.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// SellerID: TikTok Shop seller id, for joining to the seller's other products.
	SellerID *string `json:"sellerId,omitempty"`
	// ShopName: Seller shop name.
	ShopName *string `json:"shopName,omitempty"`
	// SoldCount: Units sold.
	SoldCount *int64 `json:"soldCount,omitempty"`
	// Title: Product title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical product detail page URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// TiktokShopSearchAffiliatesInput is the request body for TikTok Shop Affiliate Search (tiktok_shop.search_affiliates).
type TiktokShopSearchAffiliatesInput struct {
	// ActiveWithinDays: Only creators who promoted a product within this many days.
	ActiveWithinDays *int64 `json:"activeWithinDays,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CategoryIDs: Comma-separated TikTok Shop category ids: only creators who promote products in them.
	CategoryIDs *string `json:"categoryIds,omitempty"`
	// ExcludePromotersOfProducts: Comma-separated TikTok Shop product ids or links: leave out creators who promoted any of them.
	ExcludePromotersOfProducts *string `json:"excludePromotersOfProducts,omitempty"`
	// ExcludePromotersOfShops: Comma-separated TikTok Shop shop ids or links: leave out creators who promoted any of their products.
	ExcludePromotersOfShops *string `json:"excludePromotersOfShops,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: How many creators to return, 1 to 25. Default 10. You are charged per creator returned.
	Limit *int64 `json:"limit,omitempty"`
	// Markets: Comma-separated TikTok Shop markets to search: US, GB, SG (up to 3). Default all three.
	Markets *string `json:"markets,omitempty"`
	// MaxFollowers: Maximum followers.
	MaxFollowers *int64 `json:"maxFollowers,omitempty"`
	// MaxGmvUSD: Maximum sales (GMV) over the period, USD.
	MaxGmvUSD *float64 `json:"maxGmvUsd,omitempty"`
	// MaxGpmUSD: Maximum sales per 1,000 video views, USD.
	MaxGpmUSD *float64 `json:"maxGpmUsd,omitempty"`
	// MaxMedianComments: Maximum median comments of the creator's recent videos.
	MaxMedianComments *int64 `json:"maxMedianComments,omitempty"`
	// MaxMedianLikes: Maximum median likes of the creator's recent videos.
	MaxMedianLikes *int64 `json:"maxMedianLikes,omitempty"`
	// MaxMedianPlays: Maximum median plays of the creator's recent videos.
	MaxMedianPlays *int64 `json:"maxMedianPlays,omitempty"`
	// MinFollowers: Minimum followers.
	MinFollowers *int64 `json:"minFollowers,omitempty"`
	// MinGmvUSD: Minimum sales (GMV) over the period, USD.
	MinGmvUSD *float64 `json:"minGmvUsd,omitempty"`
	// MinGpmUSD: Minimum sales per 1,000 video views, USD.
	MinGpmUSD *float64 `json:"minGpmUsd,omitempty"`
	// MinGrowthPct: Minimum sales growth on the period before, percent.
	MinGrowthPct *float64 `json:"minGrowthPct,omitempty"`
	// MinMedianComments: Minimum median comments of the creator's recent videos.
	MinMedianComments *int64 `json:"minMedianComments,omitempty"`
	// MinMedianLikes: Minimum median likes of the creator's recent videos.
	MinMedianLikes *int64 `json:"minMedianLikes,omitempty"`
	// MinMedianPlays: Minimum median plays of the creator's recent videos.
	MinMedianPlays *int64 `json:"minMedianPlays,omitempty"`
	// PeriodDays: The period, in days, that the sales figures and the sort use: 7, 30 or 90. Default 30.
	PeriodDays *string `json:"periodDays,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SortBy: Order, highest first: gmv (sales, the default), growth (sales growth on the period before) or followers.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopSearchAffiliatesData is the data payload for TikTok Shop Affiliate Search (tiktok_shop.search_affiliates).
type TiktokShopSearchAffiliatesData struct {
	// Creators: Matching TikTok Shop affiliate creators, highest first by the chosen sort.
	Creators []TiktokShopSearchAffiliatesCreator `json:"creators"`
}

// TiktokShopSearchAffiliatesCreator is a generated object type.
type TiktokShopSearchAffiliatesCreator struct {
	// AvgItemPriceUSD: Average price of the items the creator sold, USD.
	AvgItemPriceUSD *float64 `json:"avgItemPriceUsd,omitempty"`
	// Bio: The creator's profile bio.
	Bio *string `json:"bio,omitempty"`
	// Categories: TikTok Shop categories of the products the creator promotes.
	Categories []string `json:"categories,omitempty"`
	// DisplayName: The creator's display name.
	DisplayName *string `json:"displayName,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts the creator follows.
	Following *int64 `json:"following,omitempty"`
	// GmvGrowthPct30d: Sales growth over the last 30 days against the 30 days before, percent.
	GmvGrowthPct30d *float64 `json:"gmvGrowthPct30d,omitempty"`
	// GmvGrowthPct7d: Sales growth over the last 7 days against the 7 days before, percent.
	GmvGrowthPct7d *float64 `json:"gmvGrowthPct7d,omitempty"`
	// GmvGrowthPct90d: Sales growth over the last 90 days against the 90 days before, percent. Often null.
	GmvGrowthPct90d *float64 `json:"gmvGrowthPct90d,omitempty"`
	// GmvUsd30d: Sales the creator drove in the last 30 days, USD.
	GmvUsd30d *float64 `json:"gmvUsd30d,omitempty"`
	// GmvUsd7d: Sales (gross merchandise value) the creator drove in the last 7 days, USD.
	GmvUsd7d *float64 `json:"gmvUsd7d,omitempty"`
	// GmvUsd90d: Sales the creator drove in the last 90 days, USD.
	GmvUsd90d *float64 `json:"gmvUsd90d,omitempty"`
	// GpmUSD: Sales per 1,000 video views, USD.
	GpmUSD *float64 `json:"gpmUsd,omitempty"`
	// Handle: The creator's TikTok username, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Avatar image URL. Often null.
	Image *string `json:"image,omitempty"`
	// LastPromotionUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the creator last promoted a product.
	LastPromotionUtc *int64 `json:"lastPromotionUtc,omitempty"`
	// LifetimeGmvUSD: Sales the creator has driven in total, USD.
	LifetimeGmvUSD *float64 `json:"lifetimeGmvUsd,omitempty"`
	// Likes: Total likes across the creator's videos.
	Likes *int64 `json:"likes,omitempty"`
	// Products: Products the creator promotes, with their sales through the creator.
	Products []TiktokShopSearchAffiliatesCreatorProduct `json:"products,omitempty"`
	// ProductsPromoted: How many products the creator has promoted.
	ProductsPromoted *int64 `json:"productsPromoted,omitempty"`
	// SalesMarket: The TikTok Shop market the sales figures are for: US, GB or SG.
	SalesMarket *string `json:"salesMarket,omitempty"`
	// SecUID: TikTok's secure user id for the creator, accepted by the other TikTok APIs.
	SecUID *string `json:"secUid,omitempty"`
	// ShopsPromoted: How many shops' products the creator has promoted.
	ShopsPromoted *int64 `json:"shopsPromoted,omitempty"`
	// UnitsSold: Units sold through the creator over the requested period.
	UnitsSold *int64 `json:"unitsSold,omitempty"`
	// URL: The creator's TikTok profile URL.
	URL *string `json:"url,omitempty"`
	// Verified: True when the account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// Videos: How many videos the creator has posted.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokShopSearchAffiliatesCreatorProduct is a generated object type.
type TiktokShopSearchAffiliatesCreatorProduct struct {
	// GmvUsd30d: Sales of the product through the creator in the last 30 days, USD.
	GmvUsd30d *float64 `json:"gmvUsd30d,omitempty"`
	// LastPromotedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the creator last promoted the product.
	LastPromotedUtc *int64 `json:"lastPromotedUtc,omitempty"`
	// Name: Product name.
	Name *string `json:"name,omitempty"`
	// PriceUSD: Product price, USD.
	PriceUSD *float64 `json:"priceUsd,omitempty"`
	// ProductID: TikTok Shop product id.
	ProductID string `json:"productId"`
	// SellerID: TikTok Shop seller id.
	SellerID *string `json:"sellerId,omitempty"`
	// ShopName: Name of the shop selling the product.
	ShopName *string `json:"shopName,omitempty"`
	// UnitsSold30d: Units of the product sold through the creator in the last 30 days.
	UnitsSold30d *int64 `json:"unitsSold30d,omitempty"`
	// URL: TikTok Shop product page URL.
	URL *string `json:"url,omitempty"`
	// Videos: How many of the creator's videos promote the product.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokShopSearchSuggestionsInput is the request body for TikTok Shop Search Suggestions (tiktok_shop.search_suggestions).
type TiktokShopSearchSuggestionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: Two-letter country code of the TikTok Shop market (e.g. US).
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Language tag for the suggestions (e.g. en-US).
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Seed keyword to expand (e.g. ashwagandha gummies).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopSearchSuggestionsData is the data payload for TikTok Shop Search Suggestions (tiktok_shop.search_suggestions).
type TiktokShopSearchSuggestionsData struct {
	// Suggestions: Autocomplete terms TikTok Shop suggests for the seed keyword, most relevant first. Populated whenever the provider has data for the entity.
	Suggestions []string `json:"suggestions"`
}

// TiktokShopShopProductsInput is the request body for TikTok Shop Store Products (tiktok_shop.shop_products).
type TiktokShopShopProductsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Two-letter country code of the store's market (e.g. US).
	Region *string `json:"region,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `shopRating`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a store that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// SortBy: Product ordering within the store.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: TikTok Shop store URL (e.g. https://www.tiktok.com/shop/store/<name>/<id> or https://shop.tiktok.com/us/store/<name>/<id>). The link must include the store's numeric id, the long number after the store name: a link with only the name (tiktok.com/shop/store/<name>) does not open a store page on TikTok. A link without the store id, a vt.tiktok.com or vm.tiktok.com share link, or any link that is not a store page, is refused as invalid input, with no charge; send the store page link with its id (tiktok.com/shop/store/<name>/<id>) instead.
	URL string `json:"url"`
}

// TiktokShopShopProductsData is the data payload for TikTok Shop Store Products (tiktok_shop.shop_products).
type TiktokShopShopProductsData struct {
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of products, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// ProductCount: Number of products the store has on sale, or null when the serving source does not report it.
	ProductCount *int64 `json:"productCount"`
	// Products: Populated whenever the provider has data for the entity.
	Products []TiktokShopShopProductsProduct `json:"products"`
	// ShopName: Populated whenever the provider has data for the entity.
	ShopName string `json:"shopName"`
	// ShopRating: The store's rating out of 5, or null when the serving source does not report it.
	ShopRating *float64 `json:"shopRating"`
	// SoldCount: Units the store has sold across all its products, or null when the serving source does not report it.
	SoldCount *int64 `json:"soldCount"`
}

// TiktokShopShopProductsProduct is a generated object type.
type TiktokShopShopProductsProduct struct {
	Currency string `json:"currency"`
	// DiscountPct: Discount off the original price as a percentage, e.g. 10 for 10% off. Omitted when the product is not discounted.
	DiscountPct *float64 `json:"discountPct,omitempty"`
	// Image: Product image URL.
	Image *string `json:"image,omitempty"`
	// OriginalPrice: Pre-discount list price, or null when the product is not on sale.
	OriginalPrice *float64 `json:"originalPrice"`
	Price         float64  `json:"price"`
	// ProductID: Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average review score out of 5, or null when the product has no rating yet.
	Rating      *float64 `json:"rating"`
	ReviewCount int64    `json:"reviewCount"`
	// SellerID: TikTok Shop seller id, for joining to the seller's other products. Populated whenever the provider has data for the entity.
	SellerID  *string `json:"sellerId,omitempty"`
	SoldCount int64   `json:"soldCount"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TiktokShopSimilarAffiliatesInput is the request body for TikTok Shop Similar Affiliates (tiktok_shop.similar_affiliates).
type TiktokShopSimilarAffiliatesInput struct {
	// ActiveWithinDays: Only creators who promoted a product within this many days.
	ActiveWithinDays *int64 `json:"activeWithinDays,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CategoryIDs: Comma-separated TikTok Shop category ids: only creators who promote products in them.
	CategoryIDs *string `json:"categoryIds,omitempty"`
	// ExcludePromotersOfProducts: Comma-separated TikTok Shop product ids or links: leave out creators who promoted any of them.
	ExcludePromotersOfProducts *string `json:"excludePromotersOfProducts,omitempty"`
	// ExcludePromotersOfShops: Comma-separated TikTok Shop shop ids or links: leave out creators who promoted any of their products.
	ExcludePromotersOfShops *string `json:"excludePromotersOfShops,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: How many creators to return, 1 to 25. Default 10. You are charged per creator returned.
	Limit *int64 `json:"limit,omitempty"`
	// Markets: Comma-separated TikTok Shop markets to search: US, GB, SG (up to 3). Default all three.
	Markets *string `json:"markets,omitempty"`
	// MaxFollowers: Maximum followers.
	MaxFollowers *int64 `json:"maxFollowers,omitempty"`
	// MaxGmvUSD: Maximum sales (GMV) over the period, USD.
	MaxGmvUSD *float64 `json:"maxGmvUsd,omitempty"`
	// MaxGpmUSD: Maximum sales per 1,000 video views, USD.
	MaxGpmUSD *float64 `json:"maxGpmUsd,omitempty"`
	// MaxMedianComments: Maximum median comments of the creator's recent videos.
	MaxMedianComments *int64 `json:"maxMedianComments,omitempty"`
	// MaxMedianLikes: Maximum median likes of the creator's recent videos.
	MaxMedianLikes *int64 `json:"maxMedianLikes,omitempty"`
	// MaxMedianPlays: Maximum median plays of the creator's recent videos.
	MaxMedianPlays *int64 `json:"maxMedianPlays,omitempty"`
	// MinFollowers: Minimum followers.
	MinFollowers *int64 `json:"minFollowers,omitempty"`
	// MinGmvUSD: Minimum sales (GMV) over the period, USD.
	MinGmvUSD *float64 `json:"minGmvUsd,omitempty"`
	// MinGpmUSD: Minimum sales per 1,000 video views, USD.
	MinGpmUSD *float64 `json:"minGpmUsd,omitempty"`
	// MinGrowthPct: Minimum sales growth on the period before, percent.
	MinGrowthPct *float64 `json:"minGrowthPct,omitempty"`
	// MinMedianComments: Minimum median comments of the creator's recent videos.
	MinMedianComments *int64 `json:"minMedianComments,omitempty"`
	// MinMedianLikes: Minimum median likes of the creator's recent videos.
	MinMedianLikes *int64 `json:"minMedianLikes,omitempty"`
	// MinMedianPlays: Minimum median plays of the creator's recent videos.
	MinMedianPlays *int64 `json:"minMedianPlays,omitempty"`
	// PeriodDays: The period, in days, that the sales figures and the sort use: 7, 30 or 90. Default 30.
	PeriodDays *string `json:"periodDays,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Describe your product in 3 to 500 characters, such as "vitamin C face serum".
	Query string `json:"query"`
	// SortBy: Order, highest first: gmv (sales, the default), growth (sales growth on the period before) or followers.
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopSimilarAffiliatesData is the data payload for TikTok Shop Similar Affiliates (tiktok_shop.similar_affiliates).
type TiktokShopSimilarAffiliatesData struct {
	// Creators: Matching TikTok Shop affiliate creators, highest first by the chosen sort.
	Creators []TiktokShopSimilarAffiliatesCreator `json:"creators"`
}

// TiktokShopSimilarAffiliatesCreator is a generated object type.
type TiktokShopSimilarAffiliatesCreator struct {
	// AvgItemPriceUSD: Average price of the items the creator sold, USD.
	AvgItemPriceUSD *float64 `json:"avgItemPriceUsd,omitempty"`
	// Bio: The creator's profile bio.
	Bio *string `json:"bio,omitempty"`
	// Categories: TikTok Shop categories of the products the creator promotes.
	Categories []string `json:"categories,omitempty"`
	// DisplayName: The creator's display name.
	DisplayName *string `json:"displayName,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: How many accounts the creator follows.
	Following *int64 `json:"following,omitempty"`
	// GmvGrowthPct30d: Sales growth over the last 30 days against the 30 days before, percent.
	GmvGrowthPct30d *float64 `json:"gmvGrowthPct30d,omitempty"`
	// GmvGrowthPct7d: Sales growth over the last 7 days against the 7 days before, percent.
	GmvGrowthPct7d *float64 `json:"gmvGrowthPct7d,omitempty"`
	// GmvGrowthPct90d: Sales growth over the last 90 days against the 90 days before, percent. Often null.
	GmvGrowthPct90d *float64 `json:"gmvGrowthPct90d,omitempty"`
	// GmvUsd30d: Sales the creator drove in the last 30 days, USD.
	GmvUsd30d *float64 `json:"gmvUsd30d,omitempty"`
	// GmvUsd7d: Sales (gross merchandise value) the creator drove in the last 7 days, USD.
	GmvUsd7d *float64 `json:"gmvUsd7d,omitempty"`
	// GmvUsd90d: Sales the creator drove in the last 90 days, USD.
	GmvUsd90d *float64 `json:"gmvUsd90d,omitempty"`
	// GpmUSD: Sales per 1,000 video views, USD.
	GpmUSD *float64 `json:"gpmUsd,omitempty"`
	// Handle: The creator's TikTok username, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Image: Avatar image URL. Often null.
	Image *string `json:"image,omitempty"`
	// LastPromotionUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the creator last promoted a product.
	LastPromotionUtc *int64 `json:"lastPromotionUtc,omitempty"`
	// LifetimeGmvUSD: Sales the creator has driven in total, USD.
	LifetimeGmvUSD *float64 `json:"lifetimeGmvUsd,omitempty"`
	// Likes: Total likes across the creator's videos.
	Likes *int64 `json:"likes,omitempty"`
	// Products: Products the creator promotes, with their sales through the creator.
	Products []TiktokShopSimilarAffiliatesCreatorProduct `json:"products,omitempty"`
	// ProductsPromoted: How many products the creator has promoted.
	ProductsPromoted *int64 `json:"productsPromoted,omitempty"`
	// SalesMarket: The TikTok Shop market the sales figures are for: US, GB or SG.
	SalesMarket *string `json:"salesMarket,omitempty"`
	// SecUID: TikTok's secure user id for the creator, accepted by the other TikTok APIs.
	SecUID *string `json:"secUid,omitempty"`
	// ShopsPromoted: How many shops' products the creator has promoted.
	ShopsPromoted *int64 `json:"shopsPromoted,omitempty"`
	// UnitsSold: Units sold through the creator over the requested period.
	UnitsSold *int64 `json:"unitsSold,omitempty"`
	// URL: The creator's TikTok profile URL.
	URL *string `json:"url,omitempty"`
	// Verified: True when the account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// Videos: How many videos the creator has posted.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokShopSimilarAffiliatesCreatorProduct is a generated object type.
type TiktokShopSimilarAffiliatesCreatorProduct struct {
	// GmvUsd30d: Sales of the product through the creator in the last 30 days, USD.
	GmvUsd30d *float64 `json:"gmvUsd30d,omitempty"`
	// LastPromotedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. The day the creator last promoted the product.
	LastPromotedUtc *int64 `json:"lastPromotedUtc,omitempty"`
	// Name: Product name.
	Name *string `json:"name,omitempty"`
	// PriceUSD: Product price, USD.
	PriceUSD *float64 `json:"priceUsd,omitempty"`
	// ProductID: TikTok Shop product id.
	ProductID string `json:"productId"`
	// SellerID: TikTok Shop seller id.
	SellerID *string `json:"sellerId,omitempty"`
	// ShopName: Name of the shop selling the product.
	ShopName *string `json:"shopName,omitempty"`
	// UnitsSold30d: Units of the product sold through the creator in the last 30 days.
	UnitsSold30d *int64 `json:"unitsSold30d,omitempty"`
	// URL: TikTok Shop product page URL.
	URL *string `json:"url,omitempty"`
	// Videos: How many of the creator's videos promote the product.
	Videos *int64 `json:"videos,omitempty"`
}

// TiktokShopUserShowcaseInput is the request body for TikTok Shop User Showcase (tiktok_shop.user_showcase).
type TiktokShopUserShowcaseInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination token for retrieving subsequent product pages.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: The handle of the TikTok user (e.g. mrtiktokreviews).
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Geographical region for proxy placement (defaults to US).
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// TiktokShopUserShowcaseData is the data payload for TikTok Shop User Showcase (tiktok_shop.user_showcase).
type TiktokShopUserShowcaseData struct {
	// NextCursor: Opaque cursor for the next page of products, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Products: Populated whenever the provider has data for the entity.
	Products []TiktokShopUserShowcaseProduct `json:"products"`
}

// TiktokShopUserShowcaseProduct is a generated object type.
type TiktokShopUserShowcaseProduct struct {
	Currency string `json:"currency"`
	// DiscountPct: Discount off the original price as a percentage, e.g. 10 for 10% off. Omitted when the product is not discounted.
	DiscountPct *float64 `json:"discountPct,omitempty"`
	// ImageURL: Populated whenever the provider has data for the entity.
	ImageURL string `json:"imageUrl"`
	// OriginalPrice: Pre-discount list price, or null when the product is not on sale.
	OriginalPrice *string `json:"originalPrice"`
	Price         string  `json:"price"`
	// ProductID: Populated whenever the provider has data for the entity.
	ProductID string `json:"productId"`
	// Rating: Average review score out of 5, or null when the product has no rating yet.
	Rating      *float64 `json:"rating"`
	ReviewCount int64    `json:"reviewCount"`
	// SellerID: Identifier of the seller listing the product.
	SellerID  *string `json:"sellerId,omitempty"`
	SoldCount int64   `json:"soldCount"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// TiktokShopNamespace exposes typed methods for the tiktokShop platform.
type TiktokShopNamespace struct {
	client *Client
}

// Categories calls TikTok Shop Categories (slug "tiktok_shop.categories").
//
// List the TikTok Shop category tree for a market: top-level categories with ids, slugs, and images, each with its child categories.
func (n *TiktokShopNamespace) Categories(ctx context.Context, input TiktokShopCategoriesInput, opts ...RequestOption) (*RunResult[TiktokShopCategoriesData], error) {
	return runTyped[TiktokShopCategoriesData](ctx, n.client, "tiktok_shop.categories", input, opts...)
}

// Creator calls TikTok Shop Creator (slug "tiktok_shop.creator").
//
// TikTok Shop creator performance by handle: GMV range, promoted product count, brand collaborations, follower age/gender/location demographics, category GMV split, and video versus live engagement.
func (n *TiktokShopNamespace) Creator(ctx context.Context, input TiktokShopCreatorInput, opts ...RequestOption) (*RunResult[TiktokShopCreatorData], error) {
	return runTyped[TiktokShopCreatorData](ctx, n.client, "tiktok_shop.creator", input, opts...)
}

// Product calls TikTok Shop Product (slug "tiktok_shop.product").
//
// Fetch TikTok Shop product details (title, price, sales, seller, and ratings) from a product URL.
func (n *TiktokShopNamespace) Product(ctx context.Context, input TiktokShopProductInput, opts ...RequestOption) (*RunResult[TiktokShopProductData], error) {
	return runTyped[TiktokShopProductData](ctx, n.client, "tiktok_shop.product", input, opts...)
}

// ProductAffiliates calls TikTok Shop Product Affiliates (slug "tiktok_shop.product_affiliates").
//
// Find the TikTok creators who promote a TikTok Shop product, with the sales each drives and the other products they promote. Charged per creator returned.
func (n *TiktokShopNamespace) ProductAffiliates(ctx context.Context, input TiktokShopProductAffiliatesInput, opts ...RequestOption) (*RunResult[TiktokShopProductAffiliatesData], error) {
	return runTyped[TiktokShopProductAffiliatesData](ctx, n.client, "tiktok_shop.product_affiliates", input, opts...)
}

// ProductReviews calls TikTok Shop Product Reviews (slug "tiktok_shop.product_reviews").
//
// Fetch customer reviews for a TikTok Shop product by URL (rating, text, reviewer, country, and verified-purchase flag).
func (n *TiktokShopNamespace) ProductReviews(ctx context.Context, input TiktokShopProductReviewsInput, opts ...RequestOption) (*RunResult[TiktokShopProductReviewsData], error) {
	return runTyped[TiktokShopProductReviewsData](ctx, n.client, "tiktok_shop.product_reviews", input, opts...)
}

// Search calls TikTok Shop Search (slug "tiktok_shop.search").
//
// Search TikTok Shop products by keyword across 15 countries: price, sales, rating, and seller info per product, in one normalized response.
func (n *TiktokShopNamespace) Search(ctx context.Context, input TiktokShopSearchInput, opts ...RequestOption) (*RunResult[TiktokShopSearchData], error) {
	return runTyped[TiktokShopSearchData](ctx, n.client, "tiktok_shop.search", input, opts...)
}

// SearchAffiliates calls TikTok Shop Affiliate Search (slug "tiktok_shop.search_affiliates").
//
// Find TikTok Shop affiliate creators ranked by the sales they drive, their sales growth or their followers, filtered by market, category, sales, followers and engagement. Each creator comes with their sales figures and the products they promote. Charged per creator returned.
func (n *TiktokShopNamespace) SearchAffiliates(ctx context.Context, input TiktokShopSearchAffiliatesInput, opts ...RequestOption) (*RunResult[TiktokShopSearchAffiliatesData], error) {
	return runTyped[TiktokShopSearchAffiliatesData](ctx, n.client, "tiktok_shop.search_affiliates", input, opts...)
}

// SearchSuggestions calls TikTok Shop Search Suggestions (slug "tiktok_shop.search_suggestions").
//
// Get TikTok Shop search autocomplete terms for a keyword: the long-tail queries shoppers actually type, for keyword and demand research.
func (n *TiktokShopNamespace) SearchSuggestions(ctx context.Context, input TiktokShopSearchSuggestionsInput, opts ...RequestOption) (*RunResult[TiktokShopSearchSuggestionsData], error) {
	return runTyped[TiktokShopSearchSuggestionsData](ctx, n.client, "tiktok_shop.search_suggestions", input, opts...)
}

// ShopProducts calls TikTok Shop Store Products (slug "tiktok_shop.shop_products").
//
// List every product of a TikTok Shop store by URL (title, price, sales, and rating per product plus shop-level stats) with cursor pagination.
func (n *TiktokShopNamespace) ShopProducts(ctx context.Context, input TiktokShopShopProductsInput, opts ...RequestOption) (*RunResult[TiktokShopShopProductsData], error) {
	return runTyped[TiktokShopShopProductsData](ctx, n.client, "tiktok_shop.shop_products", input, opts...)
}

// IterShopProducts iterates items across pages for TikTok Shop Store Products (slug "tiktok_shop.shop_products").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List every product of a TikTok Shop store by URL (title, price, sales, and rating per product plus shop-level stats) with cursor pagination.
func (n *TiktokShopNamespace) IterShopProducts(ctx context.Context, input TiktokShopShopProductsInput, opts ...RequestOption) *Paginator[TiktokShopShopProductsProduct, TiktokShopShopProductsData] {
	return newPaginator[TiktokShopShopProductsProduct, TiktokShopShopProductsData](n.client, "tiktok_shop.shop_products", input, "products", "nextCursor", opts...)
}

// SimilarAffiliates calls TikTok Shop Similar Affiliates (slug "tiktok_shop.similar_affiliates").
//
// Describe a product and find the TikTok Shop affiliate creators who promote products like it, with their sales figures and the products they promote. Charged per creator returned.
func (n *TiktokShopNamespace) SimilarAffiliates(ctx context.Context, input TiktokShopSimilarAffiliatesInput, opts ...RequestOption) (*RunResult[TiktokShopSimilarAffiliatesData], error) {
	return runTyped[TiktokShopSimilarAffiliatesData](ctx, n.client, "tiktok_shop.similar_affiliates", input, opts...)
}

// UserShowcase calls TikTok Shop User Showcase (slug "tiktok_shop.user_showcase").
//
// List the TikTok Shop products a creator showcases (title, price, rating, and sales per product).
func (n *TiktokShopNamespace) UserShowcase(ctx context.Context, input TiktokShopUserShowcaseInput, opts ...RequestOption) (*RunResult[TiktokShopUserShowcaseData], error) {
	return runTyped[TiktokShopUserShowcaseData](ctx, n.client, "tiktok_shop.user_showcase", input, opts...)
}

// IterUserShowcase iterates items across pages for TikTok Shop User Showcase (slug "tiktok_shop.user_showcase").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the TikTok Shop products a creator showcases (title, price, rating, and sales per product).
func (n *TiktokShopNamespace) IterUserShowcase(ctx context.Context, input TiktokShopUserShowcaseInput, opts ...RequestOption) *Paginator[TiktokShopUserShowcaseProduct, TiktokShopUserShowcaseData] {
	return newPaginator[TiktokShopUserShowcaseProduct, TiktokShopUserShowcaseData](n.client, "tiktok_shop.user_showcase", input, "products", "nextCursor", opts...)
}
