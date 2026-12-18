// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// ZhihuAnswerInput is the request body for Zhihu Answer (zhihu.answer).
type ZhihuAnswerInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AnswerID: Zhihu answer identifier.
	AnswerID string `json:"answerId"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ZhihuAnswerData is the data payload for Zhihu Answer (zhihu.answer).
type ZhihuAnswerData struct {
	// AuthorHeadline: Author headline.
	AuthorHeadline *string `json:"authorHeadline,omitempty"`
	// AuthorImage: Author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorToken: Author URL token.
	AuthorToken *string `json:"authorToken,omitempty"`
	// AuthorURL: Canonical URL of the author's Zhihu profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUserID: Author identifier.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Excerpt: Answer excerpt. Populated whenever the provider has data for the entity.
	Excerpt *string `json:"excerpt,omitempty"`
	// ID: Answer identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// QuestionID: Parent question identifier. Populated whenever the provider has data for the entity.
	QuestionID *string `json:"questionId,omitempty"`
	// QuestionTitle: Parent question title. Populated whenever the provider has data for the entity.
	QuestionTitle *string `json:"questionTitle,omitempty"`
	// Text: Full body text of the answer, with HTML markup stripped.
	Text *string `json:"text,omitempty"`
	// UpdatedUtc: Last update UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical answer URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// ZhihuProfileInput is the request body for Zhihu Profile (zhihu.profile).
type ZhihuProfileInput struct {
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
	// UserToken: Zhihu user URL token.
	UserToken string `json:"userToken"`
}

// ZhihuProfileData is the data payload for Zhihu Profile (zhihu.profile).
type ZhihuProfileData struct {
	// Answers: Published answer count.
	Answers *int64 `json:"answers,omitempty"`
	// Articles: Published article count.
	Articles *int64 `json:"articles,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Gender: Gender code reported by Zhihu.
	Gender *int64 `json:"gender,omitempty"`
	// Headline: Profile headline. Populated whenever the provider has data for the entity.
	Headline *string `json:"headline,omitempty"`
	// ID: User identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Profile image URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IPLocation: IP location label reported by Zhihu.
	IPLocation *string `json:"ipLocation,omitempty"`
	// Name: Display name. Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// Organization: Whether this is an organization profile.
	Organization *bool `json:"organization,omitempty"`
	// URL: Canonical profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// UserToken: User URL token. Populated whenever the provider has data for the entity.
	UserToken string `json:"userToken"`
}

// ZhihuQuestionInput is the request body for Zhihu Question (zhihu.question).
type ZhihuQuestionInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// QuestionID: Zhihu question identifier.
	QuestionID string `json:"questionId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ZhihuQuestionData is the data payload for Zhihu Question (zhihu.question).
type ZhihuQuestionData struct {
	// Answers: Answer count.
	Answers *int64 `json:"answers,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Question body as returned by Zhihu. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Excerpt: Short question excerpt.
	Excerpt *string `json:"excerpt,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// ID: Question identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Title: Question title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: Last update UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical question URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Views: View count.
	Views *int64 `json:"views,omitempty"`
}

// ZhihuQuestionAnswersInput is the request body for Zhihu Question Answers (zhihu.question_answers).
type ZhihuQuestionAnswersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Number of answers requested on the first page. Pagination is not supported.
	Limit *int64 `json:"limit,omitempty"`
	// Order: Answer ordering: default ranking or recently updated.
	Order *string `json:"order,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// QuestionID: Zhihu question identifier.
	QuestionID string `json:"questionId"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ZhihuQuestionAnswersData is the data payload for Zhihu Question Answers (zhihu.question_answers).
type ZhihuQuestionAnswersData struct {
	// Answers: Normalized answers. Populated whenever the provider has data for the entity.
	Answers []ZhihuQuestionAnswersAnswer `json:"answers"`
}

// ZhihuQuestionAnswersAnswer is a generated object type.
type ZhihuQuestionAnswersAnswer struct {
	// AuthorHeadline: One-line headline the author shows on their Zhihu profile.
	AuthorHeadline *string `json:"authorHeadline,omitempty"`
	// AuthorImage: Author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorToken: Author URL token.
	AuthorToken *string `json:"authorToken,omitempty"`
	// AuthorURL: Canonical URL of the author's Zhihu profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUserID: Author identifier.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Excerpt: Answer excerpt. Populated whenever the provider has data for the entity.
	Excerpt *string `json:"excerpt,omitempty"`
	// ID: Answer identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// QuestionID: Zhihu ID of the question the answer belongs to.
	QuestionID *string `json:"questionId,omitempty"`
	// QuestionTitle: Title of the question the answer belongs to.
	QuestionTitle *string `json:"questionTitle,omitempty"`
	// Saves: Save count.
	Saves *int64 `json:"saves,omitempty"`
	// Text: Full body text of the answer, with HTML markup stripped.
	Text *string `json:"text,omitempty"`
	// Thanks: Thanks count.
	Thanks *int64 `json:"thanks,omitempty"`
	// UpdatedUtc: Last update UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical answer URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Votes: Upvote count.
	Votes *int64 `json:"votes,omitempty"`
}

// ZhihuSearchArticlesInput is the request body for Zhihu Article Search (zhihu.search_articles).
type ZhihuSearchArticlesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Number of articles requested per page.
	Limit *string `json:"limit,omitempty"`
	// Offset: Result offset returned as nextOffset in the previous response.
	Offset *string `json:"offset,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword.
	Query string `json:"query"`
	// SearchHashID: Search hash identifier returned in the previous response.
	SearchHashID *string `json:"searchHashId,omitempty"`
	// ShowAllTopics: Whether to include all topics: 0 excludes them and 1 includes them.
	ShowAllTopics *int64 `json:"showAllTopics,omitempty"`
	// Sort: Article ordering: comprehensive, most upvoted, or newest.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// TimeInterval: Optional publication-time filter.
	TimeInterval *string `json:"timeInterval,omitempty"`
	// VerticalInfo: Article-search vertical continuation state returned as nextVerticalInfo in the previous response.
	VerticalInfo *string `json:"verticalInfo,omitempty"`
}

// ZhihuSearchArticlesData is the data payload for Zhihu Article Search (zhihu.search_articles).
type ZhihuSearchArticlesData struct {
	// Articles: Normalized article results. Populated whenever the provider has data for the entity.
	Articles []ZhihuSearchArticlesArticle `json:"articles"`
	// IsEnd: Whether the result set has reached its final page.
	IsEnd bool `json:"isEnd"`
	// NextOffset: Result offset to pass as offset when requesting the next page.
	NextOffset string `json:"nextOffset"`
	// NextVerticalInfo: Article-search vertical continuation state to pass as verticalInfo when requesting the next page.
	NextVerticalInfo string `json:"nextVerticalInfo"`
	// SearchHashID: Search hash identifier to pass when requesting another page.
	SearchHashID string `json:"searchHashId"`
}

// ZhihuSearchArticlesArticle is a generated object type.
type ZhihuSearchArticlesArticle struct {
	// AuthorImage: Author avatar URL.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Author display name. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorToken: Author URL token.
	AuthorToken *string `json:"authorToken,omitempty"`
	// AuthorURL: Canonical URL of the author's Zhihu profile.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// AuthorUserID: Author identifier.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Excerpt: Article excerpt. Populated whenever the provider has data for the entity.
	Excerpt *string `json:"excerpt,omitempty"`
	// ID: Article identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Saves: Number of times the article was saved to a collection.
	Saves *int64 `json:"saves,omitempty"`
	// Text: Full body text of the article, with HTML markup stripped.
	Text *string `json:"text,omitempty"`
	// Title: Article title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: Last update UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical article URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Votes: Upvote count.
	Votes *int64 `json:"votes,omitempty"`
}

// ZhihuNamespace exposes typed methods for the zhihu platform.
type ZhihuNamespace struct {
	client *Client
}

// Answer calls Zhihu Answer (slug "zhihu.answer").
//
// Fetch a public Zhihu answer with normalized author and question data.
func (n *ZhihuNamespace) Answer(ctx context.Context, input ZhihuAnswerInput, opts ...RequestOption) (*RunResult[ZhihuAnswerData], error) {
	return runTyped[ZhihuAnswerData](ctx, n.client, "zhihu.answer", input, opts...)
}

// Profile calls Zhihu Profile (slug "zhihu.profile").
//
// Fetch a public Zhihu profile with normalized identity and audience data.
func (n *ZhihuNamespace) Profile(ctx context.Context, input ZhihuProfileInput, opts ...RequestOption) (*RunResult[ZhihuProfileData], error) {
	return runTyped[ZhihuProfileData](ctx, n.client, "zhihu.profile", input, opts...)
}

// Question calls Zhihu Question (slug "zhihu.question").
//
// Fetch a public Zhihu question with normalized text and engagement statistics.
func (n *ZhihuNamespace) Question(ctx context.Context, input ZhihuQuestionInput, opts ...RequestOption) (*RunResult[ZhihuQuestionData], error) {
	return runTyped[ZhihuQuestionData](ctx, n.client, "zhihu.question", input, opts...)
}

// QuestionAnswers calls Zhihu Question Answers (slug "zhihu.question_answers").
//
// List the first page of public answers to a Zhihu question with normalized authors and engagement data. Pagination is not supported.
func (n *ZhihuNamespace) QuestionAnswers(ctx context.Context, input ZhihuQuestionAnswersInput, opts ...RequestOption) (*RunResult[ZhihuQuestionAnswersData], error) {
	return runTyped[ZhihuQuestionAnswersData](ctx, n.client, "zhihu.question_answers", input, opts...)
}

// SearchArticles calls Zhihu Article Search (slug "zhihu.search_articles").
//
// Search public Zhihu articles by keyword with normalized author and engagement data.
func (n *ZhihuNamespace) SearchArticles(ctx context.Context, input ZhihuSearchArticlesInput, opts ...RequestOption) (*RunResult[ZhihuSearchArticlesData], error) {
	return runTyped[ZhihuSearchArticlesData](ctx, n.client, "zhihu.search_articles", input, opts...)
}
