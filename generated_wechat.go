// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// WechatAccountArticlesInput is the request body for WeChat Account Articles (wechat.account_articles).
type WechatAccountArticlesInput struct {
	// Account: The Official Account: its original ID starting with gh_ (wechat.article returns it as accountId) or its WeChat ID, e.g. rmrbwx.
	Account string `json:"account"`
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
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isOriginal`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an article that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WechatAccountArticlesData is the data payload for WeChat Account Articles (wechat.account_articles).
type WechatAccountArticlesData struct {
	// Articles: One page of the account's articles, newest first. Populated whenever the provider has data for the entity.
	Articles []WechatAccountArticlesArticle `json:"articles"`
	// NextCursor: Opaque cursor for the next page of articles, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// WechatAccountArticlesArticle is a generated object type.
type WechatAccountArticlesArticle struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the article was published. On some sources this is when the post was drafted, which can be earlier than publication for scheduled posts. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Digest: Short summary the account wrote for the article; null when the serving source does not report it.
	Digest *string `json:"digest,omitempty"`
	// ID: Message id of the group send the article went out in. Articles sent together share it; position tells them apart. Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// Image: URL of the article cover image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsOriginal: True when the account marked the article as original content; null when the serving source does not report it.
	IsOriginal *bool `json:"isOriginal,omitempty"`
	// Position: Position of the article in its group send, 1 for the lead article. Populated whenever the provider has data for the entity.
	Position *int64 `json:"position,omitempty"`
	// Title: Article title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Link to the article (https, with tracking parameters removed). Pass it to wechat.article or wechat.article_stats.
	URL string `json:"url"`
}

// WechatArticleInput is the request body for WeChat Article (wechat.article).
type WechatArticleInput struct {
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
	// URL: Link to one WeChat Official Account article: the short https://mp.weixin.qq.com/s/... link, or the long link carrying __biz, mid, idx and sn. A temporary link copied from search results (with signature and timestamp) may not open.
	URL string `json:"url"`
}

// WechatArticleData is the data payload for WeChat Article (wechat.article).
type WechatArticleData struct {
	// AccountID: Original ID of the publishing Official Account (starts with gh_). Pass it to wechat.account_articles. Populated whenever the provider has data for the entity.
	AccountID *string `json:"accountId,omitempty"`
	// AccountName: Display name of the Official Account that published the article. Populated whenever the provider has data for the entity.
	AccountName *string `json:"accountName,omitempty"`
	// Author: Author byline shown on the article, when it has one.
	Author *string `json:"author,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the article was published. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Digest: Short summary the account wrote for the article.
	Digest *string `json:"digest,omitempty"`
	// Image: URL of the article cover image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IPRegion: IP region WeChat shows for the publisher, usually a Chinese province such as 北京.
	IPRegion *string `json:"ipRegion,omitempty"`
	// IsOriginal: True when the account marked the article as original content.
	IsOriginal *bool `json:"isOriginal,omitempty"`
	// Text: Full article text as plain text, without images or formatting. Line breaks may be kept or turned into spaces depending on the source. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// Title: Article title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Link to the article as requested, with tracking parameters removed (the __biz, mid, idx and sn of a long link are kept).
	URL string `json:"url"`
}

// WechatArticleStatsInput is the request body for WeChat Article Stats (wechat.article_stats).
type WechatArticleStatsInput struct {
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
	// URL: Link to one WeChat Official Account article: the short https://mp.weixin.qq.com/s/... link, or the long link carrying __biz, mid, idx and sn. A temporary link copied from search results (with signature and timestamp) may not open.
	URL string `json:"url"`
}

// WechatArticleStatsData is the data payload for WeChat Article Stats (wechat.article_stats).
type WechatArticleStatsData struct {
	// Comments: Number of comments. Populated whenever the provider has data for the entity.
	Comments *int64 `json:"comments,omitempty"`
	// Likes: Number of likes (赞). Populated whenever the provider has data for the entity.
	Likes *int64 `json:"likes,omitempty"`
	// Reads: Number of reads. WeChat caps the count it reports at 100001, which it shows as "100k+" (10万+); 100001 means at least that many.
	Reads int64 `json:"reads"`
	// Saves: Number of times the article was saved to favorites. Populated whenever the provider has data for the entity.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Number of shares. Populated whenever the provider has data for the entity.
	Shares *int64 `json:"shares,omitempty"`
	// Watching: Number of "Wow" / watching marks (在看), WeChat's separate recommend-to-friends button. Populated whenever the provider has data for the entity.
	Watching *int64 `json:"watching,omitempty"`
}

// WechatSearchInput is the request body for WeChat Article Search (wechat.search).
type WechatSearchInput struct {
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
	// PublishedWithin: Publication window in days: 0 for any time, 1 for the last day, 7 for the last week, or 180 for the last half year.
	PublishedWithin *int64 `json:"publishedWithin,omitempty"`
	// Query: Keyword to search for, 1 to 100 characters.
	Query string `json:"query"`
	// Sort: Sort order: relevance, latest (newest first) or hot (most liked first).
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// WechatSearchData is the data payload for WeChat Article Search (wechat.search).
type WechatSearchData struct {
	// Articles: One page of matching articles. Results that are not articles (such as account or video cards) are left out, so a page can hold fewer rows than WeChat's page size. Populated whenever the provider has data for the entity.
	Articles []WechatSearchArticle `json:"articles"`
	// NextCursor: Opaque cursor for the next page of results, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// WechatSearchArticle is a generated object type.
type WechatSearchArticle struct {
	// AccountName: Display name of the Official Account that published the article. Populated whenever the provider has data for the entity.
	AccountName *string `json:"accountName,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the article was published. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Snippet of the article text around the match, often cut off; highlighting removed. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Image: URL of the article thumbnail.
	Image *string `json:"image,omitempty"`
	// Title: Article title, with search-match highlighting removed. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// URL: Link to the article (https, with tracking parameters removed). Pass it to wechat.article or wechat.article_stats.
	URL string `json:"url"`
}

// WechatNamespace exposes typed methods for the wechat platform.
type WechatNamespace struct {
	client *Client
}

// AccountArticles calls WeChat Account Articles (slug "wechat.account_articles").
//
// List the articles a WeChat Official Account has published, newest first, one page at a time, by its original ID (gh_...) or WeChat ID.
func (n *WechatNamespace) AccountArticles(ctx context.Context, input WechatAccountArticlesInput, opts ...RequestOption) (*RunResult[WechatAccountArticlesData], error) {
	return runTyped[WechatAccountArticlesData](ctx, n.client, "wechat.account_articles", input, opts...)
}

// IterAccountArticles iterates items across pages for WeChat Account Articles (slug "wechat.account_articles").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the articles a WeChat Official Account has published, newest first, one page at a time, by its original ID (gh_...) or WeChat ID.
func (n *WechatNamespace) IterAccountArticles(ctx context.Context, input WechatAccountArticlesInput, opts ...RequestOption) *Paginator[WechatAccountArticlesArticle, WechatAccountArticlesData] {
	return newPaginator[WechatAccountArticlesArticle, WechatAccountArticlesData](n.client, "wechat.account_articles", input, "articles", "nextCursor", opts...)
}

// Article calls WeChat Article (slug "wechat.article").
//
// Read one WeChat Official Account article by its link: title, account, author, summary, cover image, publish time, full text, IP region and original-content flag.
func (n *WechatNamespace) Article(ctx context.Context, input WechatArticleInput, opts ...RequestOption) (*RunResult[WechatArticleData], error) {
	return runTyped[WechatArticleData](ctx, n.client, "wechat.article", input, opts...)
}

// ArticleStats calls WeChat Article Stats (slug "wechat.article_stats").
//
// Get the engagement counts of one WeChat Official Account article by its link: reads, likes, watching, shares, saves and comments.
func (n *WechatNamespace) ArticleStats(ctx context.Context, input WechatArticleStatsInput, opts ...RequestOption) (*RunResult[WechatArticleStatsData], error) {
	return runTyped[WechatArticleStatsData](ctx, n.client, "wechat.article_stats", input, opts...)
}

// Search calls WeChat Article Search (slug "wechat.search").
//
// Search WeChat Official Account articles by keyword, sorted by relevance, newest or most liked, optionally limited to a recent time window, one page at a time.
func (n *WechatNamespace) Search(ctx context.Context, input WechatSearchInput, opts ...RequestOption) (*RunResult[WechatSearchData], error) {
	return runTyped[WechatSearchData](ctx, n.client, "wechat.search", input, opts...)
}

// IterSearch iterates items across pages for WeChat Article Search (slug "wechat.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search WeChat Official Account articles by keyword, sorted by relevance, newest or most liked, optionally limited to a recent time window, one page at a time.
func (n *WechatNamespace) IterSearch(ctx context.Context, input WechatSearchInput, opts ...RequestOption) *Paginator[WechatSearchArticle, WechatSearchData] {
	return newPaginator[WechatSearchArticle, WechatSearchData](n.client, "wechat.search", input, "articles", "nextCursor", opts...)
}
