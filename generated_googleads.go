// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GoogleAdsAdDetailsInput is the request body for Google Ads Ad Details (google_ads.ad_details).
type GoogleAdsAdDetailsInput struct {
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
	// URL: Google Ads Transparency Center creative URL (e.g. "https://adstransparency.google.com/advertiser/AR.../creative/CR...").
	URL string `json:"url"`
}

// GoogleAdsAdDetailsData is the data payload for Google Ads Ad Details (google_ads.ad_details).
type GoogleAdsAdDetailsData struct {
	// AdvertiserID: Populated whenever the provider has data for the entity.
	AdvertiserID string `json:"advertiserId"`
	// CreativeID: Populated whenever the provider has data for the entity.
	CreativeID string `json:"creativeId"`
	// FirstShown: ISO 8601 date.
	FirstShown string `json:"firstShown"`
	// Format: Populated whenever the provider has data for the entity.
	Format string `json:"format"`
	// ImpressionsMax: Upper bound of the impressions range. Null when Google does not publish one for this creative.
	ImpressionsMax *int64 `json:"impressionsMax"`
	// ImpressionsMin: Lower bound of the impressions range. Null when Google does not publish one for this creative.
	ImpressionsMin *int64 `json:"impressionsMin"`
	// LastShown: ISO 8601 date.
	LastShown string `json:"lastShown"`
	// Regions: Regions where Google shows this creative. Empty when Google lists none.
	Regions []GoogleAdsAdDetailsRegion `json:"regions"`
	// URL: Google Ads Transparency Center URL for the creative.
	URL *string `json:"url,omitempty"`
	// Variations: Populated whenever the provider has data for the entity.
	Variations []GoogleAdsAdDetailsVariation `json:"variations"`
}

// GoogleAdsAdDetailsRegion is a generated object type.
type GoogleAdsAdDetailsRegion struct {
	// Code: Two-letter region code, e.g. US.
	Code string `json:"code"`
	// Name: Region name, e.g. United States.
	Name string `json:"name"`
}

// GoogleAdsAdDetailsVariation is a generated object type.
type GoogleAdsAdDetailsVariation struct {
	AllText        string `json:"allText"`
	Description    string `json:"description"`
	DestinationURL string `json:"destinationUrl"`
	Headline       string `json:"headline"`
	ImageURL       string `json:"imageUrl"`
}

// GoogleAdsAdvertiserSearchInput is the request body for Google Ads Advertiser Search (google_ads.advertiser_search).
type GoogleAdsAdvertiserSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Advertiser name or keyword to search for (e.g. "lululemon").
	Query string `json:"query"`
	// Region: Two-letter country code to scope results (e.g. "AU", "CA"). Defaults to US.
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleAdsAdvertiserSearchData is the data payload for Google Ads Advertiser Search (google_ads.advertiser_search).
type GoogleAdsAdvertiserSearchData struct {
	// Advertisers: Populated whenever the provider has data for the entity.
	Advertisers []GoogleAdsAdvertiserSearchAdvertiser `json:"advertisers"`
}

// GoogleAdsAdvertiserSearchAdvertiser is a generated object type.
type GoogleAdsAdvertiserSearchAdvertiser struct {
	// AdsEstimate: Estimated number of ads for this advertiser/region.
	AdsEstimate int64 `json:"adsEstimate"`
	// AdvertiserID: Populated whenever the provider has data for the entity.
	AdvertiserID string `json:"advertiserId"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Region: Populated whenever the provider has data for the entity.
	Region string `json:"region"`
}

// GoogleAdsCompanyAdsInput is the request body for Google Ads Company Ads (google_ads.company_ads).
type GoogleAdsCompanyAdsInput struct {
	// AdvertiserID: Advertiser ID. Provide either domain or advertiserId.
	AdvertiserID *string `json:"advertiserId,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Domain: Company domain (e.g. "lululemon.com"). Provide either domain or advertiserId.
	Domain *string `json:"domain,omitempty"`
	// EndDate: Only return ads first shown on or before this date, format YYYY-MM-DD (e.g. 2024-12-31).
	EndDate *string `json:"endDate,omitempty"`
	// Format: Ad format filter.
	Format *string `json:"format,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// Platform: Platform filter.
	Platform *string `json:"platform,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: Two-letter country code to scope results (e.g. "US", "AU").
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Only return ads first shown on or after this date, format YYYY-MM-DD (e.g. 2024-01-01).
	StartDate *string `json:"startDate,omitempty"`
	// Topic: Search topic. "political" requires a region.
	Topic *string `json:"topic,omitempty"`
}

// GoogleAdsCompanyAdsData is the data payload for Google Ads Company Ads (google_ads.company_ads).
type GoogleAdsCompanyAdsData struct {
	// Ads: Populated whenever the provider has data for the entity.
	Ads []GoogleAdsCompanyAdsAd `json:"ads"`
	// AdsEstimate: Estimated total number of ads.
	AdsEstimate int64 `json:"adsEstimate"`
	// NextCursor: Opaque cursor for the next page of ads, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GoogleAdsCompanyAdsAd is a generated object type.
type GoogleAdsCompanyAdsAd struct {
	// AdURL: Populated whenever the provider has data for the entity.
	AdURL string `json:"adUrl"`
	// AdvertiserID: Populated whenever the provider has data for the entity.
	AdvertiserID string `json:"advertiserId"`
	// AdvertiserName: Populated whenever the provider has data for the entity.
	AdvertiserName string `json:"advertiserName"`
	// CreativeID: Populated whenever the provider has data for the entity.
	CreativeID string `json:"creativeId"`
	// Domain: Registrable domain the ad links to.
	Domain *string `json:"domain,omitempty"`
	// FirstShown: ISO 8601 date.
	FirstShown string `json:"firstShown"`
	// Format: Populated whenever the provider has data for the entity.
	Format   string `json:"format"`
	ImageURL string `json:"imageUrl"`
	// LastShown: ISO 8601 date.
	LastShown string `json:"lastShown"`
}

// GoogleAdsSearchInput is the request body for Google Ads Transparency (google_ads.search).
type GoogleAdsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20). You are billed per result returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: A Google Ads Transparency Center URL for a selected advertiser or domain (e.g. https://adstransparency.google.com/advertiser/AR01614014350098432001?region=US).
	URL string `json:"url"`
}

// GoogleAdsSearchData is the data payload for Google Ads Transparency (google_ads.search).
type GoogleAdsSearchData struct {
	// Items: Ad records from the Transparency Center: advertiser, ad format, creative details, preview URL, and first/last shown dates. Populated whenever the provider has data for the entity.
	Items []GoogleAdsSearchItem `json:"items"`
}

// GoogleAdsSearchItem is a generated object type.
type GoogleAdsSearchItem struct {
	// Advertiser: Advertiser display name. Populated whenever the provider has data for the entity.
	Advertiser *string `json:"advertiser,omitempty"`
	// AdvertiserID: Google Ads advertiser identifier.
	AdvertiserID *string `json:"advertiserId,omitempty"`
	// FirstShownUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the ad was first shown.
	FirstShownUtc *float64 `json:"firstShownUtc,omitempty"`
	// Format: Ad format, e.g. TEXT, IMAGE, VIDEO.
	Format *string `json:"format,omitempty"`
	// ID: Google Ads creative identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// LastShownUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the ad was last shown.
	LastShownUtc *float64 `json:"lastShownUtc,omitempty"`
	// NumServedDays: Number of days the ad has been served.
	NumServedDays *int64 `json:"numServedDays,omitempty"`
	// PreviewURL: URL to a rendered preview of the creative.
	PreviewURL *string `json:"previewUrl,omitempty"`
	// URL: Ads Transparency Center URL for the creative. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Variations: Creative variations for the ad, each with image, headline, and body text where present.
	Variations []GoogleAdsSearchItemVariation `json:"variations,omitempty"`
}

// GoogleAdsSearchItemVariation is a generated object type.
type GoogleAdsSearchItemVariation struct {
	// Headline: Creative headline text.
	Headline *string `json:"headline,omitempty"`
	// ImageURL: Creative image URL.
	ImageURL *string `json:"imageUrl,omitempty"`
	// Text: Creative body/description text.
	Text *string `json:"text,omitempty"`
}

// GoogleAdsNamespace exposes typed methods for the googleAds platform.
type GoogleAdsNamespace struct {
	client *Client
}

// AdDetails calls Google Ads Ad Details (slug "google_ads.ad_details").
//
// Look up a single Google Ads Transparency Center creative by URL and get its format, run dates, impression range, regions, and creative variations as clean JSON.
func (n *GoogleAdsNamespace) AdDetails(ctx context.Context, input GoogleAdsAdDetailsInput, opts ...RequestOption) (*RunResult[GoogleAdsAdDetailsData], error) {
	return runTyped[GoogleAdsAdDetailsData](ctx, n.client, "google_ads.ad_details", input, opts...)
}

// AdvertiserSearch calls Google Ads Advertiser Search (slug "google_ads.advertiser_search").
//
// Search the Google Ads Transparency Center for advertisers by keyword and get matching advertiser IDs, regions, and estimated ad counts as clean JSON.
func (n *GoogleAdsNamespace) AdvertiserSearch(ctx context.Context, input GoogleAdsAdvertiserSearchInput, opts ...RequestOption) (*RunResult[GoogleAdsAdvertiserSearchData], error) {
	return runTyped[GoogleAdsAdvertiserSearchData](ctx, n.client, "google_ads.advertiser_search", input, opts...)
}

// CompanyAds calls Google Ads Company Ads (slug "google_ads.company_ads").
//
// List the ads a company is running from the Google Ads Transparency Center by domain or advertiser ID (creative ID, format, ad URL, and first/last shown dates) with cursor pagination.
func (n *GoogleAdsNamespace) CompanyAds(ctx context.Context, input GoogleAdsCompanyAdsInput, opts ...RequestOption) (*RunResult[GoogleAdsCompanyAdsData], error) {
	return runTyped[GoogleAdsCompanyAdsData](ctx, n.client, "google_ads.company_ads", input, opts...)
}

// IterCompanyAds iterates items across pages for Google Ads Company Ads (slug "google_ads.company_ads").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the ads a company is running from the Google Ads Transparency Center by domain or advertiser ID (creative ID, format, ad URL, and first/last shown dates) with cursor pagination.
func (n *GoogleAdsNamespace) IterCompanyAds(ctx context.Context, input GoogleAdsCompanyAdsInput, opts ...RequestOption) *Paginator[GoogleAdsCompanyAdsAd, GoogleAdsCompanyAdsData] {
	return newPaginator[GoogleAdsCompanyAdsAd, GoogleAdsCompanyAdsData](n.client, "google_ads.company_ads", input, "ads", "nextCursor", opts...)
}

// Search calls Google Ads Transparency (slug "google_ads.search").
//
// Pull the ads an advertiser is running from the Google Ads Transparency Center (creative details, formats, run dates, and headline and text where Google publishes them) as clean JSON. Each ad's detail page is read, so a 20-ad call can take a minute or more; many text ads come back only as an image of the ad.
func (n *GoogleAdsNamespace) Search(ctx context.Context, input GoogleAdsSearchInput, opts ...RequestOption) (*RunResult[GoogleAdsSearchData], error) {
	return runTyped[GoogleAdsSearchData](ctx, n.client, "google_ads.search", input, opts...)
}
