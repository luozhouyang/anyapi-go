// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SubstackPostsInput is the request body for Substack Posts (substack.posts).
type SubstackPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ContentType: Restrict to a single post type, or 'all' (e.g. newsletter).
	ContentType *string `json:"contentType,omitempty"`
	// EndDate: Only return posts published on or before this date, format YYYY-MM-DD (e.g. 2024-12-31). Applied within the most recent 'limit' posts scanned.
	EndDate *string `json:"endDate,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeComments: Include public comment threads and their direct replies on each post (e.g. true).
	IncludeComments *bool `json:"includeComments,omitempty"`
	// IncludeContent: Include the full article body as text, HTML and Markdown. Set false for metadata only, which is faster (e.g. false).
	IncludeContent *bool `json:"includeContent,omitempty"`
	// Limit: Maximum number of recent posts to return when given a publication URL (1-100, default 25); ignored for a single post URL, which always returns that one post. You are billed per post returned, so a lower limit costs less.
	Limit *int64 `json:"limit,omitempty"`
	// MaxComments: Maximum comments collected per post when 'includeComments' is true (0-500, default 20). Costs nothing extra (e.g. 50).
	MaxComments *int64 `json:"maxComments,omitempty"`
	// MinComments: Only return posts with at least this many comments (e.g. 10).
	MinComments *int64 `json:"minComments,omitempty"`
	// MinReactions: Only return posts with at least this many reactions (e.g. 100).
	MinReactions *int64 `json:"minReactions,omitempty"`
	// MinWordCount: Only return posts with at least this many words, which filters out short notes and announcements (e.g. 1000).
	MinWordCount *int64 `json:"minWordCount,omitempty"`
	// OnlyFree: Return only free (non-paywalled) posts (e.g. true).
	OnlyFree *bool `json:"onlyFree,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StartDate: Only return posts published on or after this date, format YYYY-MM-DD (e.g. 2024-01-01). Applied within the most recent 'limit' posts scanned, so raise 'limit' to reach older date ranges.
	StartDate *string `json:"startDate,omitempty"`
	// URL: Either a Substack publication URL / custom domain to fetch its recent posts (e.g. https://www.astralcodexten.com), OR a single post URL to fetch just that one article with full content (e.g. https://www.astralcodexten.com/p/your-book-review).
	URL string `json:"url"`
}

// SubstackPostsData is the data payload for Substack Posts (substack.posts).
type SubstackPostsData struct {
	// Items: Post records: title, subtitle, URL, publish date, paywall status, word count, engagement (reactions, comments, restacks), author profile, publication details, the article body as text, HTML and Markdown, and comment threads when requested. Populated whenever the provider has data for the entity.
	Items []SubstackPostsItem `json:"items"`
}

// SubstackPostsItem is a generated object type.
type SubstackPostsItem struct {
	// AuthorBio: Author bio as shown on their Substack profile.
	AuthorBio *string `json:"authorBio,omitempty"`
	// AuthorHandle: Substack handle of the post author. Populated whenever the provider has data for the entity.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Profile photo URL of the post author.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the post author. Populated whenever the provider has data for the entity.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Substack profile URL of the post author.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// CommentCount: Number of top-level comments on the post.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// Comments: Top-level comment threads on the post, each with its direct replies. Empty unless 'includeComments' is true. Replies nested more than one level deep are not returned.
	Comments []SubstackPostsItemComment `json:"comments,omitempty"`
	// ContentStatus: How much of the article body this record carries: 'full' for the whole article, 'preview_only' for the public excerpt of a paywalled post, 'metadata_only' when no body was requested or available, or 'failed' when extraction failed. Read this before trusting 'text', 'html', or 'markdown'. Populated whenever the provider has data for the entity.
	ContentStatus *string `json:"contentStatus,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Short post description, usually the subtitle or an excerpt.
	Description *string `json:"description,omitempty"`
	// HasVoiceover: Whether the post carries a narrated audio version.
	HasVoiceover *bool `json:"hasVoiceover,omitempty"`
	// HTML: Article body as HTML. Present when 'includeContent' is true and 'contentStatus' is 'full' or 'preview_only'.
	HTML *string `json:"html,omitempty"`
	// Image: Cover image URL.
	Image *string `json:"image,omitempty"`
	// IsPaid: Whether the post is behind a paywall.
	IsPaid *bool `json:"isPaid,omitempty"`
	// Language: Two-letter language code of the post.
	Language *string `json:"language,omitempty"`
	// Markdown: Article body as Markdown. Present when 'includeContent' is true and 'contentStatus' is 'full' or 'preview_only'.
	Markdown *string `json:"markdown,omitempty"`
	// PodcastURL: Audio URL for a podcast post or a narrated voiceover, when the post has one.
	PodcastURL *string `json:"podcastUrl,omitempty"`
	// PostID: Substack post identifier. Populated whenever the provider has data for the entity.
	PostID *string `json:"postId,omitempty"`
	// PostType: Post type (newsletter, podcast, or thread). Populated whenever the provider has data for the entity.
	PostType *string `json:"postType,omitempty"`
	// Publication: The publication the post belongs to.
	Publication *SubstackPostsItemPublication `json:"publication,omitempty"`
	// ReactionCount: Number of reactions (likes) on the post.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// ReplyCount: Number of replies to comments on the post.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// RestackCount: Number of times the post was restacked.
	RestackCount *int64 `json:"restackCount,omitempty"`
	// Slug: Post slug, the last path segment of the post URL. Populated whenever the provider has data for the entity.
	Slug *string `json:"slug,omitempty"`
	// Subtitle: Post subtitle or deck.
	Subtitle *string `json:"subtitle,omitempty"`
	// Text: Article body as plain text. Present when 'includeContent' is true and 'contentStatus' is 'full' or 'preview_only'.
	Text *string `json:"text,omitempty"`
	// Title: Post title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical post URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Wordcount: Approximate word count of the article.
	Wordcount *int64 `json:"wordcount,omitempty"`
}

// SubstackPostsItemComment is a generated object type.
type SubstackPostsItemComment struct {
	// AuthorHandle: Substack handle of the comment author.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Profile photo URL of the comment author.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the comment author.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Substack profile URL of the comment author.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// CommentID: Substack comment identifier.
	CommentID string `json:"commentId"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// EditedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EditedUtc *float64 `json:"editedUtc,omitempty"`
	// IsAuthor: Whether the comment was written by the post author.
	IsAuthor *bool `json:"isAuthor,omitempty"`
	// IsPinned: Whether the comment is pinned by the publication.
	IsPinned *bool `json:"isPinned,omitempty"`
	// ReactionCount: Number of reactions on the comment.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// Replies: Direct replies to this comment.
	Replies []SubstackPostsItemCommentReplie `json:"replies,omitempty"`
	// RestackCount: Number of times the comment was restacked.
	RestackCount *int64 `json:"restackCount,omitempty"`
	// Text: Comment body text.
	Text *string `json:"text,omitempty"`
}

// SubstackPostsItemCommentReplie is a generated object type.
type SubstackPostsItemCommentReplie struct {
	// AuthorHandle: Substack handle of the reply author.
	AuthorHandle *string `json:"authorHandle,omitempty"`
	// AuthorImage: Profile photo URL of the reply author.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorName: Display name of the reply author.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorURL: Substack profile URL of the reply author.
	AuthorURL *string `json:"authorUrl,omitempty"`
	// CommentID: Substack comment identifier.
	CommentID string `json:"commentId"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// EditedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EditedUtc *float64 `json:"editedUtc,omitempty"`
	// IsAuthor: Whether the reply was written by the post author.
	IsAuthor *bool `json:"isAuthor,omitempty"`
	// IsPinned: Whether the reply is pinned by the publication.
	IsPinned *bool `json:"isPinned,omitempty"`
	// ReactionCount: Number of reactions on the reply.
	ReactionCount *int64 `json:"reactionCount,omitempty"`
	// RestackCount: Number of times the reply was restacked.
	RestackCount *int64 `json:"restackCount,omitempty"`
	// Text: Reply body text.
	Text *string `json:"text,omitempty"`
}

// SubstackPostsItemPublication is a generated object type.
//
// The publication the post belongs to.
type SubstackPostsItemPublication struct {
	// CustomDomain: Custom domain the publication is served on, when it has one.
	CustomDomain *string `json:"customDomain,omitempty"`
	// Description: Publication tagline or hero text.
	Description *string `json:"description,omitempty"`
	// ID: Substack publication identifier.
	ID *string `json:"id,omitempty"`
	// Image: Publication logo URL.
	Image *string `json:"image,omitempty"`
	// Language: Two-letter language code of the publication.
	Language *string `json:"language,omitempty"`
	// Name: Publication name.
	Name *string `json:"name,omitempty"`
	// PaymentsEnabled: Whether the publication sells paid subscriptions.
	PaymentsEnabled *bool `json:"paymentsEnabled,omitempty"`
	// Subdomain: Publication subdomain on substack.com.
	Subdomain *string `json:"subdomain,omitempty"`
	// SubscriberCount: Subscriber count, when the publication publishes it.
	SubscriberCount *int64 `json:"subscriberCount,omitempty"`
	// URL: Publication home URL.
	URL *string `json:"url,omitempty"`
}

// SubstackNamespace exposes typed methods for the substack platform.
type SubstackNamespace struct {
	client *Client
}

// Posts calls Substack Posts (slug "substack.posts").
//
// Pull posts from any Substack publication by its URL, or pass a single post URL (…/p/slug) to fetch just that one article. Returns title, subtitle, publish date, paywall status, word count, engagement (reactions, comments, restacks), author profile, publication details, the full article body as text, HTML and Markdown, and optional comment threads.
func (n *SubstackNamespace) Posts(ctx context.Context, input SubstackPostsInput, opts ...RequestOption) (*RunResult[SubstackPostsData], error) {
	return runTyped[SubstackPostsData](ctx, n.client, "substack.posts", input, opts...)
}
