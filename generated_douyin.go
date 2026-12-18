// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// DouyinAudienceDemographicsInput is the request body for Douyin Audience Demographics (douyin.audience_demographics).
type DouyinAudienceDemographicsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SecUserID: Douyin sec_user_id of the creator. Only creators registered on Douyin's creator marketplace have demographics; any other account returns found false.
	SecUserID string `json:"secUserId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DouyinAudienceDemographicsData is the data payload for Douyin Audience Demographics (douyin.audience_demographics).
type DouyinAudienceDemographicsData struct {
	// Age: Followers by age band: key is 18-23, 24-30, 31-40, 41-50 or 50+. count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	Age []DouyinAudienceDemographicsAge `json:"age"`
	// AudienceGroups: Followers by Douyin's eight consumer audience groups, keyed in Chinese: Z世代 (Gen Z), 小镇青年 (small-town youth), 新锐白领 (young white-collar), 都市蓝领 (urban blue-collar), 资深中产 (established middle class), 精致妈妈 (affluent mothers), 都市银发 (urban seniors), 小镇中老年 (small-town middle-aged and seniors). count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	AudienceGroups []DouyinAudienceDemographicsAudienceGroup `json:"audienceGroups"`
	// Cities: Followers in the top cities, keyed by the city's Chinese name (广州 is Guangzhou). count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	Cities []DouyinAudienceDemographicsCitie `json:"cities"`
	// CityTiers: Followers by Chinese city tier, keyed in Chinese: 一线 (tier 1), 二线 (tier 2), 三线 (tier 3), 四线 (tier 4), 五线 (tier 5). count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	CityTiers []DouyinAudienceDemographicsCityTier `json:"cityTiers"`
	// DeviceBrands: Followers by phone brand, keyed as Douyin names it, partly in Chinese: iPhone, 华为 (Huawei), 小米 (Xiaomi), 红米 (Redmi), 荣耀 (Honor), oppo, vivo, 其他 (other). count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	DeviceBrands []DouyinAudienceDemographicsDeviceBrand `json:"deviceBrands"`
	// Gender: Followers by gender: key is female or male. count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	Gender []DouyinAudienceDemographicsGender `json:"gender"`
	// Interests: Followers by content interest, keyed by Douyin's Chinese interest name (随拍 is casual vlogs, 舞蹈 dance, 颜值 looks, 动物 animals, 游戏 gaming). count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	Interests []DouyinAudienceDemographicsInterest `json:"interests"`
	// Provinces: Followers by Chinese province or region, keyed by its Chinese name (广东 is Guangdong). count is the number of followers in that group; divide by the dimension's total for a share. Populated whenever the provider has data for the entity.
	Provinces []DouyinAudienceDemographicsProvince `json:"provinces"`
}

// DouyinAudienceDemographicsAge is a generated object type.
type DouyinAudienceDemographicsAge struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsAudienceGroup is a generated object type.
type DouyinAudienceDemographicsAudienceGroup struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsCitie is a generated object type.
type DouyinAudienceDemographicsCitie struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsCityTier is a generated object type.
type DouyinAudienceDemographicsCityTier struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsDeviceBrand is a generated object type.
type DouyinAudienceDemographicsDeviceBrand struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsGender is a generated object type.
type DouyinAudienceDemographicsGender struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsInterest is a generated object type.
type DouyinAudienceDemographicsInterest struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinAudienceDemographicsProvince is a generated object type.
type DouyinAudienceDemographicsProvince struct {
	// Count: Followers in this group. Populated whenever the provider has data for the entity.
	Count int64 `json:"count"`
	// Key: Group name as Douyin reports it. Populated whenever the provider has data for the entity.
	Key string `json:"key"`
}

// DouyinCommentRepliesInput is the request body for Douyin Comment Replies (douyin.comment_replies).
type DouyinCommentRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CommentID: Id of the comment whose replies to list: a comment's id from douyin.video_comments.
	CommentID string `json:"commentId"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page. A raw integer cursor is still accepted.
	Cursor any `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorImage`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// VideoID: Douyin aweme_id of the video the comment is on.
	VideoID string `json:"videoId"`
}

// DouyinCommentRepliesData is the data payload for Douyin Comment Replies (douyin.comment_replies).
type DouyinCommentRepliesData struct {
	// Comments: Normalized replies to the comment. Populated whenever the provider has data for the entity.
	Comments []DouyinCommentRepliesComment `json:"comments"`
	// HasMore: Whether another page is available.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of replies, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Total: Total reply count Douyin reports for the comment.
	Total int64 `json:"total"`
}

// DouyinCommentRepliesComment is a generated object type.
type DouyinCommentRepliesComment struct {
	// AuthorImage: Author profile image URL, or null when the serving source does not return one.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorSecUserID: Author sec_user_id. Populated whenever the provider has data for the entity.
	AuthorSecUserID *string `json:"authorSecUserId,omitempty"`
	// AuthorUniqueID: Author public handle.
	AuthorUniqueID *string `json:"authorUniqueId,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Reply comment identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IPLabel: Approximate location label shown by Douyin.
	IPLabel *string `json:"ipLabel,omitempty"`
	// Likes: Reply like count.
	Likes *int64 `json:"likes,omitempty"`
	// Text: Reply text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// VideoID: Commented video identifier. Populated whenever the provider has data for the entity.
	VideoID string `json:"videoId"`
}

// DouyinHashtagVideosInput is the request body for Douyin Hashtag Videos (douyin.hashtag_videos).
type DouyinHashtagVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page. A raw integer cursor is still accepted.
	Cursor any `json:"cursor,omitempty"`
	// HashtagID: Numeric Douyin hashtag id, the number in a douyin.com/hashtag/<id> link (1562727459956738 is #猫咪). A hashtag name is not accepted.
	HashtagID string `json:"hashtagId"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Video order: relevance (Douyin's comprehensive ranking), most-liked, newest.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DouyinHashtagVideosData is the data payload for Douyin Hashtag Videos (douyin.hashtag_videos).
type DouyinHashtagVideosData struct {
	// HasMore: Whether another page is available.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Videos: Normalized Douyin videos under the hashtag. Populated whenever the provider has data for the entity.
	Videos []DouyinHashtagVideosVideo `json:"videos"`
}

// DouyinHashtagVideosVideo is a generated object type.
type DouyinHashtagVideosVideo struct {
	// AuthorImage: Author's avatar image URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorSecUserID: Author sec_user_id. Pass it to douyin.profile or douyin.user_posts as secUserId. Populated whenever the provider has data for the entity.
	AuthorSecUserID *string `json:"authorSecUserId,omitempty"`
	// AuthorUniqueID: Author's Douyin handle (unique id).
	AuthorUniqueID *string `json:"authorUniqueId,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Video caption. Populated whenever the provider has data for the entity.
	Caption *string `json:"caption,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationMs: Media duration in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media.
	Height *int64 `json:"height,omitempty"`
	// ID: Video identifier (aweme_id). Pass it as videoId to douyin.video_comments or douyin.comment_replies. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Cover image URL.
	Image *string `json:"image,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Two-letter region code the video was published from.
	Region *string `json:"region,omitempty"`
	// Saves: Save count.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// URL: Canonical video share URL. Pass it as url to douyin.video for the full video record. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL; for an image post, its soundtrack. Signed and short-lived, so the query string is load-bearing and kept intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media.
	Width *int64 `json:"width,omitempty"`
}

// DouyinProfileInput is the request body for Douyin Profile (douyin.profile).
type DouyinProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `shortId`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SecUserID: Douyin sec_user_id for the public account.
	SecUserID string `json:"secUserId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DouyinProfileData is the data payload for Douyin Profile (douyin.profile).
type DouyinProfileData struct {
	// Bio: Profile biography.
	Bio *string `json:"bio,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Following count.
	Following *int64 `json:"following,omitempty"`
	// Image: Profile image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Likes: Total likes received.
	Likes *int64 `json:"likes,omitempty"`
	// Nickname: Display name. Populated whenever the provider has data for the entity.
	Nickname *string `json:"nickname,omitempty"`
	// Posts: Published post count.
	Posts *int64 `json:"posts,omitempty"`
	// SecUserID: Douyin sec_user_id. Populated whenever the provider has data for the entity.
	SecUserID string `json:"secUserId"`
	// ShortID: Legacy numeric short ID.
	ShortID *string `json:"shortId,omitempty"`
	// UniqueID: Public Douyin handle when configured. Populated whenever the provider has data for the entity.
	UniqueID *string `json:"uniqueId,omitempty"`
	// UserID: Douyin user identifier. Populated whenever the provider has data for the entity.
	UserID string `json:"userId"`
}

// DouyinSearchUsersInput is the request body for Douyin User Search (douyin.search_users).
type DouyinSearchUsersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page. A raw integer cursor is still accepted.
	Cursor any `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search Douyin accounts for.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DouyinSearchUsersData is the data payload for Douyin User Search (douyin.search_users).
type DouyinSearchUsersData struct {
	// HasMore: Whether another page is available.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of users, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Users: Matching Douyin accounts. Populated whenever the provider has data for the entity.
	Users []DouyinSearchUsersUser `json:"users"`
}

// DouyinSearchUsersUser is a generated object type.
type DouyinSearchUsersUser struct {
	// Followers: Follower count. Populated whenever the provider has data for the entity.
	Followers *int64 `json:"followers,omitempty"`
	// Image: Avatar image URL.
	Image *string `json:"image,omitempty"`
	// Likes: Total likes the account has received.
	Likes *int64 `json:"likes,omitempty"`
	// Nickname: Account display name. Populated whenever the provider has data for the entity.
	Nickname *string `json:"nickname,omitempty"`
	// Posts: Number of posts the account has published.
	Posts *int64 `json:"posts,omitempty"`
	// SecUserID: Account sec_user_id. Pass it to douyin.profile, douyin.user_posts or douyin.audience_demographics as secUserId. Populated whenever the provider has data for the entity.
	SecUserID string `json:"secUserId"`
}

// DouyinSearchVideosInput is the request body for Douyin Video Search (douyin.search_videos).
type DouyinSearchVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Backtrace: Backtrace token returned by the previous page.
	Backtrace *string `json:"backtrace,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page. A raw integer cursor is still accepted.
	Cursor any `json:"cursor,omitempty"`
	// Duration: Duration filter in minutes: any, under 1, 1 to 5, or over 5.
	Duration *string `json:"duration,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// PublishedWithin: Publication window in days. Use the canonical JSON integer 0 for any time, 1 for one day, 7 for seven days, or 180 for 180 days; legacy numeric strings remain accepted.
	PublishedWithin any `json:"publishedWithin,omitempty"`
	// Query: Keyword to search for.
	Query string `json:"query"`
	// SearchID: Search ID returned by the previous page.
	SearchID *string `json:"searchId,omitempty"`
	// Sort: Sort order: relevance (Douyin's comprehensive ranking), most-liked, date-posted.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DouyinSearchVideosData is the data payload for Douyin Video Search (douyin.search_videos).
type DouyinSearchVideosData struct {
	// Backtrace: Backtrace token required for the next page.
	Backtrace string `json:"backtrace"`
	// HasMore: Whether another page is available.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of videos, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// SearchID: Search ID required for the next page.
	SearchID string `json:"searchId"`
	// Videos: Normalized matching videos. Populated whenever the provider has data for the entity.
	Videos []DouyinSearchVideosVideo `json:"videos"`
}

// DouyinSearchVideosVideo is a generated object type.
type DouyinSearchVideosVideo struct {
	// AuthorImage: Author's avatar image URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorUniqueID: Author's Douyin handle (unique id).
	AuthorUniqueID *string `json:"authorUniqueId,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Video caption. Populated whenever the provider has data for the entity.
	Caption *string `json:"caption,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationMs: Video duration in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the video.
	Height *int64 `json:"height,omitempty"`
	// ID: Video identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Cover image URL.
	Image *string `json:"image,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Two-letter region code the video was published from.
	Region *string `json:"region,omitempty"`
	// Saves: Save count.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// URL: Canonical video URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL. The query string carries required access parameters, so keep it intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Play count.
	Views *int64 `json:"views,omitempty"`
	// Width: Pixel width of the video.
	Width *int64 `json:"width,omitempty"`
}

// DouyinTrendingVideosInput is the request body for Douyin Trending Videos (douyin.trending_videos).
type DouyinTrendingVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Chart: Which chart to read: overall (Douyin's overall hot video chart), low-follower-hits (breakout videos from accounts with few followers), high-completion-rate (videos most often watched to the end), high-follower-growth (videos that brought their author the most new followers for their views), high-like-rate (videos with the highest likes per view).
	Chart *string `json:"chart,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keyword: Optional keyword that filters the chart to videos matching it. Omit for the whole chart.
	Keyword *string `json:"keyword,omitempty"`
	// Limit: Requested page size, up to 200. A page often holds fewer videos than requested; page through with page, not by counting videos.
	Limit *int64 `json:"limit,omitempty"`
	// Page: 1-based page number of the chart.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Window: Time window the chart ranks over: 1h (last hour), 24h (last day), 3d (last 3 days) or 7d (last 7 days).
	Window *string `json:"window,omitempty"`
}

// DouyinTrendingVideosData is the data payload for Douyin Trending Videos (douyin.trending_videos).
type DouyinTrendingVideosData struct {
	// Total: Number of videos on the whole chart for this window, chart and keyword.
	Total int64 `json:"total"`
	// Videos: Videos on this page of the chart, in chart order (rank 1 first). Populated whenever the provider has data for the entity.
	Videos []DouyinTrendingVideosVideo `json:"videos"`
}

// DouyinTrendingVideosVideo is a generated object type.
type DouyinTrendingVideosVideo struct {
	// AuthorFollowers: Author's follower count.
	AuthorFollowers *int64 `json:"authorFollowers,omitempty"`
	// AuthorImage: Author's avatar image URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// Caption: Video caption. Populated whenever the provider has data for the entity.
	Caption *string `json:"caption,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationMs: Video duration in milliseconds; 0 for an image post.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// FollowRate: New followers per view, as a fraction.
	FollowRate *float64 `json:"followRate,omitempty"`
	// FollowsGained: New followers the video brought its author.
	FollowsGained *int64 `json:"followsGained,omitempty"`
	// ID: Video identifier (aweme_id). Pass it as videoId to douyin.video_comments or douyin.comment_replies. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Cover image URL. Signed and short-lived, so the query string is load-bearing and kept intact.
	Image *string `json:"image,omitempty"`
	// LikeRate: Likes per view, as a fraction (0.077 means 7.7%).
	LikeRate *float64 `json:"likeRate,omitempty"`
	// Likes: Like count. Populated whenever the provider has data for the entity.
	Likes *int64 `json:"likes,omitempty"`
	// Score: Douyin's heat score for the video. The chart is not sorted by it; the order of the videos array is the chart order.
	Score *int64 `json:"score,omitempty"`
	// URL: Douyin web page of the video. Pass it as url to douyin.video for the full video record. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: Play count. Populated whenever the provider has data for the entity.
	Views *int64 `json:"views,omitempty"`
}

// DouyinUserPostsInput is the request body for Douyin User Posts (douyin.user_posts).
type DouyinUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page. A raw integer cursor is still accepted.
	Cursor any `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Requested page size. Values up to 20 are recommended.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// SecUserID: Douyin sec_user_id for the public account.
	SecUserID string `json:"secUserId"`
	// Sort: Post order: newest, most-popular.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// DouyinUserPostsData is the data payload for Douyin User Posts (douyin.user_posts).
type DouyinUserPostsData struct {
	// HasMore: Whether another page is available.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Normalized Douyin posts. Populated whenever the provider has data for the entity.
	Posts []DouyinUserPostsPost `json:"posts"`
}

// DouyinUserPostsPost is a generated object type.
type DouyinUserPostsPost struct {
	// AuthorImage: Author's avatar image URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorSecUserID: Author sec_user_id. Populated whenever the provider has data for the entity.
	AuthorSecUserID *string `json:"authorSecUserId,omitempty"`
	// AuthorUniqueID: Author's Douyin handle (unique id).
	AuthorUniqueID *string `json:"authorUniqueId,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Post caption. Populated whenever the provider has data for the entity.
	Caption *string `json:"caption,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationMs: Media duration in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the media.
	Height *int64 `json:"height,omitempty"`
	// ID: Post identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Cover image URL.
	Image *string `json:"image,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Two-letter region code the post was published from.
	Region *string `json:"region,omitempty"`
	// Saves: Save count.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// URL: Canonical post URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// Views: Play count.
	Views *int64 `json:"views,omitempty"`
	// Width: Pixel width of the media.
	Width *int64 `json:"width,omitempty"`
}

// DouyinVideoInput is the request body for Douyin Video (douyin.video).
type DouyinVideoInput struct {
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
	// URL: Public Douyin video share URL.
	URL string `json:"url"`
}

// DouyinVideoData is the data payload for Douyin Video (douyin.video).
type DouyinVideoData struct {
	// AuthorImage: Author's avatar image URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorSecUserID: Author sec_user_id. Populated whenever the provider has data for the entity.
	AuthorSecUserID *string `json:"authorSecUserId,omitempty"`
	// AuthorUniqueID: Author's Douyin handle (unique id).
	AuthorUniqueID *string `json:"authorUniqueId,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author's account is verified.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// Caption: Video caption. Populated whenever the provider has data for the entity.
	Caption *string `json:"caption,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationMs: Video duration in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// Height: Pixel height of the video.
	Height *int64 `json:"height,omitempty"`
	// ID: Video identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Video cover image URL.
	Image *string `json:"image,omitempty"`
	// Likes: Like count.
	Likes *int64 `json:"likes,omitempty"`
	// Region: Two-letter region code the video was published from.
	Region *string `json:"region,omitempty"`
	// Saves: Save count.
	Saves *int64 `json:"saves,omitempty"`
	// Shares: Share count.
	Shares *int64 `json:"shares,omitempty"`
	// URL: Canonical Douyin video URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
	// VideoURL: Playable video URL. The query string carries required access parameters, so keep it intact.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Play count.
	Views *int64 `json:"views,omitempty"`
	// Width: Pixel width of the video.
	Width *int64 `json:"width,omitempty"`
}

// DouyinVideoCommentsInput is the request body for Douyin Video Comments (douyin.video_comments).
type DouyinVideoCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor: pass the previous response's nextCursor; omit for the first page. A raw integer cursor is still accepted.
	Cursor any `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorImage`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// VideoID: Douyin aweme_id for the video.
	VideoID string `json:"videoId"`
}

// DouyinVideoCommentsData is the data payload for Douyin Video Comments (douyin.video_comments).
type DouyinVideoCommentsData struct {
	// Comments: Normalized video comments. Populated whenever the provider has data for the entity.
	Comments []DouyinVideoCommentsComment `json:"comments"`
	// HasMore: Whether another page is available.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Total: Total comment count reported by Douyin.
	Total int64 `json:"total"`
}

// DouyinVideoCommentsComment is a generated object type.
type DouyinVideoCommentsComment struct {
	// AuthorImage: Author profile image URL, or null when the serving source does not return one.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Author display name. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorSecUserID: Author sec_user_id. Populated whenever the provider has data for the entity.
	AuthorSecUserID *string `json:"authorSecUserId,omitempty"`
	// AuthorUniqueID: Author public handle.
	AuthorUniqueID *string `json:"authorUniqueId,omitempty"`
	// AuthorUserID: Author user identifier. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Comment identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IPLabel: Approximate location label shown by Douyin.
	IPLabel *string `json:"ipLabel,omitempty"`
	// Likes: Comment like count.
	Likes *int64 `json:"likes,omitempty"`
	// ReplyCount: Direct reply count.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// Text: Comment text. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// VideoID: Commented video identifier. Populated whenever the provider has data for the entity.
	VideoID string `json:"videoId"`
}

// DouyinNamespace exposes typed methods for the douyin platform.
type DouyinNamespace struct {
	client *Client
}

// AudienceDemographics calls Douyin Audience Demographics (slug "douyin.audience_demographics").
//
// Follower demographics of a Douyin creator: gender, age, province, city, city tier, phone brand, interests and audience group.
func (n *DouyinNamespace) AudienceDemographics(ctx context.Context, input DouyinAudienceDemographicsInput, opts ...RequestOption) (*RunResult[DouyinAudienceDemographicsData], error) {
	return runTyped[DouyinAudienceDemographicsData](ctx, n.client, "douyin.audience_demographics", input, opts...)
}

// CommentReplies calls Douyin Comment Replies (slug "douyin.comment_replies").
//
// List public replies to a comment on a Douyin video with author and engagement data.
func (n *DouyinNamespace) CommentReplies(ctx context.Context, input DouyinCommentRepliesInput, opts ...RequestOption) (*RunResult[DouyinCommentRepliesData], error) {
	return runTyped[DouyinCommentRepliesData](ctx, n.client, "douyin.comment_replies", input, opts...)
}

// HashtagVideos calls Douyin Hashtag Videos (slug "douyin.hashtag_videos").
//
// List public Douyin videos under a hashtag with engagement data, author details and pagination.
func (n *DouyinNamespace) HashtagVideos(ctx context.Context, input DouyinHashtagVideosInput, opts ...RequestOption) (*RunResult[DouyinHashtagVideosData], error) {
	return runTyped[DouyinHashtagVideosData](ctx, n.client, "douyin.hashtag_videos", input, opts...)
}

// Profile calls Douyin Profile (slug "douyin.profile").
//
// Look up a public Douyin profile by sec_user_id and return normalized profile statistics.
func (n *DouyinNamespace) Profile(ctx context.Context, input DouyinProfileInput, opts ...RequestOption) (*RunResult[DouyinProfileData], error) {
	return runTyped[DouyinProfileData](ctx, n.client, "douyin.profile", input, opts...)
}

// SearchUsers calls Douyin User Search (slug "douyin.search_users").
//
// Search Douyin accounts by keyword and return each account's sec_user_id, followers, likes and post count.
func (n *DouyinNamespace) SearchUsers(ctx context.Context, input DouyinSearchUsersInput, opts ...RequestOption) (*RunResult[DouyinSearchUsersData], error) {
	return runTyped[DouyinSearchUsersData](ctx, n.client, "douyin.search_users", input, opts...)
}

// SearchVideos calls Douyin Video Search (slug "douyin.search_videos").
//
// Search public Douyin videos by keyword with sorting, time, duration, and content filters.
func (n *DouyinNamespace) SearchVideos(ctx context.Context, input DouyinSearchVideosInput, opts ...RequestOption) (*RunResult[DouyinSearchVideosData], error) {
	return runTyped[DouyinSearchVideosData](ctx, n.client, "douyin.search_videos", input, opts...)
}

// TrendingVideos calls Douyin Trending Videos (slug "douyin.trending_videos").
//
// List Douyin's trending video charts by time window and chart type, with views, likes and author reach.
func (n *DouyinNamespace) TrendingVideos(ctx context.Context, input DouyinTrendingVideosInput, opts ...RequestOption) (*RunResult[DouyinTrendingVideosData], error) {
	return runTyped[DouyinTrendingVideosData](ctx, n.client, "douyin.trending_videos", input, opts...)
}

// UserPosts calls Douyin User Posts (slug "douyin.user_posts").
//
// List public posts from a Douyin user with normalized engagement data and pagination.
func (n *DouyinNamespace) UserPosts(ctx context.Context, input DouyinUserPostsInput, opts ...RequestOption) (*RunResult[DouyinUserPostsData], error) {
	return runTyped[DouyinUserPostsData](ctx, n.client, "douyin.user_posts", input, opts...)
}

// Video calls Douyin Video (slug "douyin.video").
//
// Fetch a public Douyin video by share URL with normalized author and engagement data.
func (n *DouyinNamespace) Video(ctx context.Context, input DouyinVideoInput, opts ...RequestOption) (*RunResult[DouyinVideoData], error) {
	return runTyped[DouyinVideoData](ctx, n.client, "douyin.video", input, opts...)
}

// VideoComments calls Douyin Video Comments (slug "douyin.video_comments").
//
// List public comments on a Douyin video with author and engagement data.
func (n *DouyinNamespace) VideoComments(ctx context.Context, input DouyinVideoCommentsInput, opts ...RequestOption) (*RunResult[DouyinVideoCommentsData], error) {
	return runTyped[DouyinVideoCommentsData](ctx, n.client, "douyin.video_comments", input, opts...)
}
