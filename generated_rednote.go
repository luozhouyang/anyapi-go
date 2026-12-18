// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// RednoteNoteInput is the request body for RedNote (Xiaohongshu) Note (rednote.note).
type RednoteNoteInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// NoteID: RedNote (Xiaohongshu) note ID.
	NoteID string `json:"noteId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RednoteNoteData is the data payload for RedNote (Xiaohongshu) Note (rednote.note).
type RednoteNoteData struct {
	// AuthorImage: URL of the author's avatar. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Display name of the note author. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorRedID: Author's public RedNote ID. Populated whenever the provider has data for the entity.
	AuthorRedID *string `json:"authorRedId,omitempty"`
	// AuthorUserID: Identifier of the note author. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// AuthorVerified: Whether the author carries RedNote's official verification.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// CollectCount: Number of times the note was collected.
	CollectCount *int64 `json:"collectCount,omitempty"`
	// CommentCount: Number of comments on the note.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Note body text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Image: URL of the note cover image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Language: Detected language of the note. Populated whenever the provider has data for the entity.
	Language *string `json:"language,omitempty"`
	// LikeCount: Number of likes on the note.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Location: Location the note was posted from, as RedNote reports it.
	Location *string `json:"location,omitempty"`
	// NoteID: Note identifier. Populated whenever the provider has data for the entity.
	NoteID string `json:"noteId"`
	// ShareCount: Number of times the note was shared.
	ShareCount *int64 `json:"shareCount,omitempty"`
	// Title: Note title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// Type: Note type, e.g. "normal" or "video". Populated whenever the provider has data for the entity.
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// URL: Canonical URL of the note. Populated whenever the provider has data for the entity.
	URL *string `json:"url,omitempty"`
}

// RednoteNoteCommentsInput is the request body for RedNote (Xiaohongshu) Note Comments (rednote.note_comments).
type RednoteNoteCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from the previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// NoteID: RedNote (Xiaohongshu) note ID.
	NoteID string `json:"noteId"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `total`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a note that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RednoteNoteCommentsData is the data payload for RedNote (Xiaohongshu) Note Comments (rednote.note_comments).
type RednoteNoteCommentsData struct {
	// Comments: Comments on the note. Populated whenever the provider has data for the entity.
	Comments []RednoteNoteCommentsComment `json:"comments"`
	// HasMore: Whether another page of comments is available.
	HasMore *bool `json:"hasMore,omitempty"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Total: Total number of comments on the note.
	Total *int64 `json:"total,omitempty"`
}

// RednoteNoteCommentsComment is a generated object type.
type RednoteNoteCommentsComment struct {
	// CommentID: Comment identifier. Populated whenever the provider has data for the entity.
	CommentID string `json:"commentId"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Image: URL of the author's avatar. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LikeCount: Number of likes on the comment.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// Nickname: Display name of the comment author. Populated whenever the provider has data for the entity.
	Nickname *string `json:"nickname,omitempty"`
	// NoteID: Identifier of the note the comment belongs to. Populated whenever the provider has data for the entity.
	NoteID *string `json:"noteId,omitempty"`
	// RedID: Author's public RedNote ID. Populated whenever the provider has data for the entity.
	RedID *string `json:"redId,omitempty"`
	// ReplyCount: Number of replies to the comment.
	ReplyCount *int64 `json:"replyCount,omitempty"`
	// Text: Comment text content. Populated whenever the provider has data for the entity.
	Text *string `json:"text,omitempty"`
	// UserID: Identifier of the comment author. Populated whenever the provider has data for the entity.
	UserID *string `json:"userId,omitempty"`
}

// RednoteProfileInput is the request body for RedNote (Xiaohongshu) Profile (rednote.profile).
type RednoteProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `verifyType`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: RedNote (Xiaohongshu) user ID.
	UserID string `json:"userId"`
}

// RednoteProfileData is the data payload for RedNote (Xiaohongshu) Profile (rednote.profile).
type RednoteProfileData struct {
	CollectedCount *int64 `json:"collectedCount,omitempty"`
	// Description: Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	Followers   *int64  `json:"followers,omitempty"`
	Following   *int64  `json:"following,omitempty"`
	Gender      *int64  `json:"gender,omitempty"`
	// Image: Populated whenever the provider has data for the entity.
	Image      *string `json:"image,omitempty"`
	LikedCount *int64  `json:"likedCount,omitempty"`
	// Location: Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// Nickname: Populated whenever the provider has data for the entity.
	Nickname    *string `json:"nickname,omitempty"`
	PostedNotes *int64  `json:"postedNotes,omitempty"`
	// RedID: Populated whenever the provider has data for the entity.
	RedID *string `json:"redId,omitempty"`
	// ShareURL: Populated whenever the provider has data for the entity.
	ShareURL *string `json:"shareUrl,omitempty"`
	// UserID: Populated whenever the provider has data for the entity.
	UserID     string `json:"userId"`
	Verified   *bool  `json:"verified,omitempty"`
	VerifyType *int64 `json:"verifyType,omitempty"`
}

// RednoteSearchInput is the request body for RedNote (Xiaohongshu) Search (rednote.search).
type RednoteSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from the previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search for on RedNote (Xiaohongshu).
	Query string `json:"query"`
	// Sort: Sort order for matching notes.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RednoteSearchData is the data payload for RedNote (Xiaohongshu) Search (rednote.search).
type RednoteSearchData struct {
	// NextCursor: Opaque cursor for the next page of notes, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Notes: Notes matching the search. Populated whenever the provider has data for the entity.
	Notes []RednoteSearchNote `json:"notes"`
}

// RednoteSearchNote is a generated object type.
type RednoteSearchNote struct {
	// AuthorImage: URL of the author's avatar. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Display name of the note author. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorRedID: Author's public RedNote ID. Populated whenever the provider has data for the entity.
	AuthorRedID *string `json:"authorRedId,omitempty"`
	// AuthorUserID: Identifier of the note author. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CollectCount: Number of times the note was collected.
	CollectCount *int64 `json:"collectCount,omitempty"`
	// CommentCount: Number of comments on the note.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Short preview of the note text, often cut off mid-sentence; it is not the full note. Pass this noteId to rednote.note for the full text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Image: URL of the note cover image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LikeCount: Number of likes on the note.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// NoteID: Note identifier. Populated whenever the provider has data for the entity.
	NoteID string `json:"noteId"`
	// ShareCount: Number of times the note was shared.
	ShareCount *int64 `json:"shareCount,omitempty"`
	// Title: Note title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// Type: Note type, e.g. "normal" or "video". Populated whenever the provider has data for the entity.
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// XsecToken: Security token required to fetch the note's full detail. Populated whenever the provider has data for the entity.
	XsecToken *string `json:"xsecToken,omitempty"`
}

// RednoteSearchUsersInput is the request body for RedNote (Xiaohongshu) User Search (rednote.search_users).
type RednoteSearchUsersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from the previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search for on RedNote (Xiaohongshu).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `description`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a user that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// RednoteSearchUsersData is the data payload for RedNote (Xiaohongshu) User Search (rednote.search_users).
type RednoteSearchUsersData struct {
	// NextCursor: Opaque cursor for the next page of users, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Users: Populated whenever the provider has data for the entity.
	Users []RednoteSearchUsersUser `json:"users"`
}

// RednoteSearchUsersUser is a generated object type.
type RednoteSearchUsersUser struct {
	Description *string `json:"description,omitempty"`
	// Image: Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Link: Populated whenever the provider has data for the entity.
	Link *string `json:"link,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name *string `json:"name,omitempty"`
	// RedID: Populated whenever the provider has data for the entity.
	RedID    *string `json:"redId,omitempty"`
	Subtitle *string `json:"subtitle,omitempty"`
	// UserID: Populated whenever the provider has data for the entity.
	UserID     string `json:"userId"`
	Verified   *bool  `json:"verified,omitempty"`
	VerifyType *int64 `json:"verifyType,omitempty"`
}

// RednoteUserNotesInput is the request body for RedNote (Xiaohongshu) User Notes (rednote.user_notes).
type RednoteUserNotesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from the previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `updatedUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a note that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: RedNote (Xiaohongshu) user ID.
	UserID string `json:"userId"`
}

// RednoteUserNotesData is the data payload for RedNote (Xiaohongshu) User Notes (rednote.user_notes).
type RednoteUserNotesData struct {
	// HasMore: Whether another page of notes is available.
	HasMore *bool `json:"hasMore,omitempty"`
	// NextCursor: Opaque cursor for the next page of notes, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Notes: The user's notes. Populated whenever the provider has data for the entity.
	Notes []RednoteUserNotesNote `json:"notes"`
}

// RednoteUserNotesNote is a generated object type.
type RednoteUserNotesNote struct {
	// AuthorImage: URL of the author's avatar. Populated whenever the provider has data for the entity.
	AuthorImage *string `json:"authorImage,omitempty"`
	// AuthorNickname: Display name of the note author. Populated whenever the provider has data for the entity.
	AuthorNickname *string `json:"authorNickname,omitempty"`
	// AuthorUserID: Identifier of the note author. Populated whenever the provider has data for the entity.
	AuthorUserID *string `json:"authorUserId,omitempty"`
	// CollectCount: Number of times the note was collected.
	CollectCount *int64 `json:"collectCount,omitempty"`
	// CommentCount: Number of comments on the note.
	CommentCount *int64 `json:"commentCount,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Description: Short preview of the note text, often cut off mid-sentence; it is not the full note. Pass this noteId to rednote.note for the full text. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Image: URL of the note cover image. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// LikeCount: Number of likes on the note.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// NoteID: Note identifier. Populated whenever the provider has data for the entity.
	NoteID string `json:"noteId"`
	// ShareCount: Number of times the note was shared.
	ShareCount *int64 `json:"shareCount,omitempty"`
	// Title: Note title. Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
	// Type: Note type, e.g. "normal" or "video". Populated whenever the provider has data for the entity.
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// RednoteNamespace exposes typed methods for the rednote platform.
type RednoteNamespace struct {
	client *Client
}

// Note calls RedNote (Xiaohongshu) Note (slug "rednote.note").
//
// Look up a RedNote (Xiaohongshu) note by note ID and return normalized note details.
func (n *RednoteNamespace) Note(ctx context.Context, input RednoteNoteInput, opts ...RequestOption) (*RunResult[RednoteNoteData], error) {
	return runTyped[RednoteNoteData](ctx, n.client, "rednote.note", input, opts...)
}

// NoteComments calls RedNote (Xiaohongshu) Note Comments (slug "rednote.note_comments").
//
// List comments on a RedNote (Xiaohongshu) note and return normalized comment records with pagination.
func (n *RednoteNamespace) NoteComments(ctx context.Context, input RednoteNoteCommentsInput, opts ...RequestOption) (*RunResult[RednoteNoteCommentsData], error) {
	return runTyped[RednoteNoteCommentsData](ctx, n.client, "rednote.note_comments", input, opts...)
}

// IterNoteComments iterates items across pages for RedNote (Xiaohongshu) Note Comments (slug "rednote.note_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List comments on a RedNote (Xiaohongshu) note and return normalized comment records with pagination.
func (n *RednoteNamespace) IterNoteComments(ctx context.Context, input RednoteNoteCommentsInput, opts ...RequestOption) *Paginator[RednoteNoteCommentsComment, RednoteNoteCommentsData] {
	return newPaginator[RednoteNoteCommentsComment, RednoteNoteCommentsData](n.client, "rednote.note_comments", input, "comments", "nextCursor", opts...)
}

// Profile calls RedNote (Xiaohongshu) Profile (slug "rednote.profile").
//
// Look up a RedNote (Xiaohongshu) profile by user ID and return normalized profile details.
func (n *RednoteNamespace) Profile(ctx context.Context, input RednoteProfileInput, opts ...RequestOption) (*RunResult[RednoteProfileData], error) {
	return runTyped[RednoteProfileData](ctx, n.client, "rednote.profile", input, opts...)
}

// Search calls RedNote (Xiaohongshu) Search (slug "rednote.search").
//
// Search RedNote (Xiaohongshu) notes by keyword and return normalized note records with pagination.
func (n *RednoteNamespace) Search(ctx context.Context, input RednoteSearchInput, opts ...RequestOption) (*RunResult[RednoteSearchData], error) {
	return runTyped[RednoteSearchData](ctx, n.client, "rednote.search", input, opts...)
}

// IterSearch iterates items across pages for RedNote (Xiaohongshu) Search (slug "rednote.search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search RedNote (Xiaohongshu) notes by keyword and return normalized note records with pagination.
func (n *RednoteNamespace) IterSearch(ctx context.Context, input RednoteSearchInput, opts ...RequestOption) *Paginator[RednoteSearchNote, RednoteSearchData] {
	return newPaginator[RednoteSearchNote, RednoteSearchData](n.client, "rednote.search", input, "notes", "nextCursor", opts...)
}

// SearchUsers calls RedNote (Xiaohongshu) User Search (slug "rednote.search_users").
//
// Search RedNote (Xiaohongshu) users by keyword and return normalized user records with pagination.
func (n *RednoteNamespace) SearchUsers(ctx context.Context, input RednoteSearchUsersInput, opts ...RequestOption) (*RunResult[RednoteSearchUsersData], error) {
	return runTyped[RednoteSearchUsersData](ctx, n.client, "rednote.search_users", input, opts...)
}

// IterSearchUsers iterates items across pages for RedNote (Xiaohongshu) User Search (slug "rednote.search_users").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search RedNote (Xiaohongshu) users by keyword and return normalized user records with pagination.
func (n *RednoteNamespace) IterSearchUsers(ctx context.Context, input RednoteSearchUsersInput, opts ...RequestOption) *Paginator[RednoteSearchUsersUser, RednoteSearchUsersData] {
	return newPaginator[RednoteSearchUsersUser, RednoteSearchUsersData](n.client, "rednote.search_users", input, "users", "nextCursor", opts...)
}

// UserNotes calls RedNote (Xiaohongshu) User Notes (slug "rednote.user_notes").
//
// List notes posted by a RedNote (Xiaohongshu) user and return normalized note records with pagination.
func (n *RednoteNamespace) UserNotes(ctx context.Context, input RednoteUserNotesInput, opts ...RequestOption) (*RunResult[RednoteUserNotesData], error) {
	return runTyped[RednoteUserNotesData](ctx, n.client, "rednote.user_notes", input, opts...)
}

// IterUserNotes iterates items across pages for RedNote (Xiaohongshu) User Notes (slug "rednote.user_notes").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List notes posted by a RedNote (Xiaohongshu) user and return normalized note records with pagination.
func (n *RednoteNamespace) IterUserNotes(ctx context.Context, input RednoteUserNotesInput, opts ...RequestOption) *Paginator[RednoteUserNotesNote, RednoteUserNotesData] {
	return newPaginator[RednoteUserNotesNote, RednoteUserNotesData](n.client, "rednote.user_notes", input, "notes", "nextCursor", opts...)
}
