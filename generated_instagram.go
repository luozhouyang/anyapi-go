// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// InstagramAccountAboutInput is the request body for Instagram About This Account (instagram.account_about).
type InstagramAccountAboutInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramAccountAboutData is the data payload for Instagram About This Account (instagram.account_about).
type InstagramAccountAboutData struct {
	// Country: Country the account is based in, as Instagram names it. Null when the account does not share it.
	Country *string `json:"country,omitempty"`
	// FormerUsernamesCount: How many former usernames Instagram's About page lists for the account; 0 when it lists none. The former usernames themselves are not returned.
	FormerUsernamesCount *int64 `json:"formerUsernamesCount,omitempty"`
	// Joined: Month and year the account joined Instagram, as Instagram shows it, such as "January 2020". Instagram does not show the day. Populated whenever the provider has data for the entity.
	Joined *string `json:"joined,omitempty"`
	// Username: The account's current username. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramAudioReelsInput is the request body for Instagram Reels by Audio (instagram.audio_reels).
type InstagramAudioReelsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// AudioID: Audio identifier from the Instagram audio page URL.
	AudioID string `json:"audioId"`
	// Cursor: Pagination cursor returned by a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `reshares`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a reel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramAudioReelsData is the data payload for Instagram Reels by Audio (instagram.audio_reels).
type InstagramAudioReelsData struct {
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of reels, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Reels: Populated whenever the provider has data for the entity.
	Reels []InstagramAudioReelsReel `json:"reels"`
}

// InstagramAudioReelsReel is a generated object type.
type InstagramAudioReelsReel struct {
	// AvatarURL: Profile picture URL of the reel's author.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Reel caption text.
	Caption  *string `json:"caption,omitempty"`
	Code     string  `json:"code"`
	Comments int64   `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the reel's author.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Reel duration in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FacebookLikes: Likes of the reel on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the reel on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL for the reel.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// LocationID: Instagram location id the post is tagged at. Null when the post is not tagged at a location or this source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the post is not tagged at a location or this source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the post is not tagged at a location or this source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the post is not tagged at a location or this source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when this source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// Plays: Instagram's own play count for the reel, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews.
	Plays int64 `json:"plays"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when this source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when this source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when this source does not report it.
	TaggedUsers []InstagramAudioReelsReelTaggedUser `json:"taggedUsers,omitempty"`
	// Verified: True when the author's account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramAudioReelsReelTaggedUser is a generated object type.
type InstagramAudioReelsReelTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramBasicProfileInput is the request body for Instagram Basic Profile (instagram.basic_profile).
type InstagramBasicProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `posts`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Instagram numeric user id (the account's internal all-digits id, e.g. 314216), NOT the @handle or profile URL. Passing a handle here returns no profile.
	UserID string `json:"userId"`
}

// InstagramBasicProfileData is the data payload for Instagram Basic Profile (instagram.basic_profile).
type InstagramBasicProfileData struct {
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	Bio       string `json:"bio"`
	// BioLinks: Every link the account publishes in its bio, in the order Instagram returns them. Null when this source does not report them.
	BioLinks []InstagramBasicProfileBioLink `json:"bioLinks,omitempty"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	ExternalURL string `json:"externalUrl"`
	Followers   int64  `json:"followers"`
	Following   int64  `json:"following"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// IsBusiness: Whether Instagram flags the account as a business account. Null when this source does not report it.
	IsBusiness *bool `json:"isBusiness,omitempty"`
	// Posts: Total number of posts on the account. Null when this source does not report it.
	Posts   *int64 `json:"posts,omitempty"`
	Private bool   `json:"private"`
	// UserID: Populated whenever the provider has data for the entity.
	UserID   string `json:"userId"`
	Verified bool   `json:"verified"`
}

// InstagramBasicProfileBioLink is a generated object type.
type InstagramBasicProfileBioLink struct {
	// Title: Display label for the link, empty when the account set none.
	Title *string `json:"title,omitempty"`
	// URL: Destination URL, exactly as the account published it.
	URL string `json:"url"`
}

// InstagramCommentLikersInput is the request body for Instagram Comment Likers (instagram.comment_likers).
type InstagramCommentLikersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CommentID: Instagram's numeric comment id, as instagram.post_comments returns it in a comment's id. An id that is not a number is refused as invalid input, with no charge.
	CommentID string `json:"commentId"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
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

// InstagramCommentLikersData is the data payload for Instagram Comment Likers (instagram.comment_likers).
type InstagramCommentLikersData struct {
	// Likers: One page of accounts that liked the comment, up to 50 per call. Populated whenever the provider has data for the entity.
	Likers []InstagramCommentLikersLiker `json:"likers"`
	// NextCursor: Opaque cursor for the next page of likers, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// InstagramCommentLikersLiker is a generated object type.
type InstagramCommentLikersLiker struct {
	// AvatarURL: Profile picture URL, as Instagram's CDN serves it.
	AvatarURL string `json:"avatarUrl"`
	// DisplayName: Account display name. Can be empty.
	DisplayName string `json:"displayName"`
	// Private: Whether the account is private.
	Private bool `json:"private"`
	// UserID: Instagram's numeric account id, as a string.
	UserID string `json:"userId"`
	// Username: Instagram username without the leading @. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified bool `json:"verified"`
}

// InstagramCommentRepliesInput is the request body for Instagram Comment Replies (instagram.comment_replies).
type InstagramCommentRepliesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CommentID: Instagram comment ID (a comment's id from the Instagram Post Comments endpoint).
	CommentID string `json:"commentId"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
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
	// URL: Full Instagram post or reel URL the comment belongs to, carrying the media shortcode: /p/, /reel/, /reels/, or /tv/. A profile URL such as https://www.instagram.com/username names no post, so it is refused as invalid input, with no charge.
	URL string `json:"url"`
}

// InstagramCommentRepliesData is the data payload for Instagram Comment Replies (instagram.comment_replies).
type InstagramCommentRepliesData struct {
	// Comments: Replies to the requested comment, oldest first. Populated whenever the provider has data for the entity.
	Comments []InstagramCommentRepliesComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of replies, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// InstagramCommentRepliesComment is a generated object type.
type InstagramCommentRepliesComment struct {
	// Author: Username of the account that wrote the reply, without the @ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AvatarURL: URL of the replying account's profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: The reply's Instagram comment ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Number of likes on the reply. Omitted when no like count is reported for the reply.
	Likes *int64 `json:"likes,omitempty"`
	// Text: The reply's text content. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// UserID: Instagram user id of the replying account.
	UserID *string `json:"userId,omitempty"`
	// Verified: Whether the reply's author has a verified badge.
	Verified bool `json:"verified"`
}

// InstagramEmbedInput is the request body for Instagram Profile Embed (instagram.embed).
type InstagramEmbedInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramEmbedData is the data payload for Instagram Profile Embed (instagram.embed).
type InstagramEmbedData struct {
	// HTML: Populated whenever the provider has data for the entity.
	HTML string `json:"html"`
}

// InstagramFindHashtagsInput is the request body for Instagram Hashtag Finder (instagram.find_hashtags).
type InstagramFindHashtagsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to find hashtags for, in any language, with or without a leading #. One call returns one page of results; there is no next page.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramFindHashtagsData is the data payload for Instagram Hashtag Finder (instagram.find_hashtags).
type InstagramFindHashtagsData struct {
	// Hashtags: Hashtags matching the keyword in Instagram's order, usually around 55 per search. Populated whenever the provider has data for the entity.
	Hashtags []InstagramFindHashtagsHashtag `json:"hashtags"`
}

// InstagramFindHashtagsHashtag is a generated object type.
type InstagramFindHashtagsHashtag struct {
	// ID: Instagram hashtag id, as a string so every digit is exact. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Name: Hashtag without the #. Pass it to instagram.search_hashtag or instagram.hashtag_analytics. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PostsCount: Number of posts using the hashtag. Populated whenever the provider has data for the entity.
	PostsCount *int64 `json:"postsCount,omitempty"`
	// URL: Link to the hashtag's page on Instagram. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// InstagramFollowersInput is the request body for Instagram Followers (instagram.followers).
type InstagramFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Without fullCoverage, every source returns a single page of about 50 followers and nextCursor comes back empty. With fullCoverage:true, nextCursor can lead to one more page; send fullCoverage:true again with the cursor, or the page is refused as invalid input with no charge.
	Cursor *string `json:"cursor,omitempty"`
	// FullCoverage: Ask for more of the follower list. In tests the first page returned about 80 to 100 followers instead of about 50, and nextCursor sometimes led to one more short page; Instagram limits how far any follower list goes, so this never returns the whole list. Each page is billed separately, at a higher price than a request without fullCoverage. Send it on every page of a walk, including cursor pages.
	FullCoverage *bool `json:"fullCoverage,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `private`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The Instagram username, user ID, or profile URL whose followers to list (e.g. natgeo).
	Username string `json:"username"`
}

// InstagramFollowersData is the data payload for Instagram Followers (instagram.followers).
type InstagramFollowersData struct {
	// Items: Follower records for the target account. About the first 50, in the order the source returns them, not the account's full follower list - see nextCursor. Populated whenever the provider has data for the entity.
	Items []InstagramFollowersItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of followers, or null/empty when there are no more. Some sources return a single page of about 50 followers and no continuation, so it is empty there. Pass it back as cursor whenever it is non-empty.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// InstagramFollowersItem is a generated object type.
type InstagramFollowersItem struct {
	// Handle: The follower's username, without the @ prefix. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The follower's numeric Instagram user ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the follower's profile picture, kept whole because its query carries the CDN signature. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Name: The follower's display name. Empty when the account has none.
	Name *string `json:"name,omitempty"`
	// Private: Whether the follower's account is private.
	Private *bool `json:"private,omitempty"`
	// URL: Canonical URL of the follower's profile, with tracking query params stripped. Empty when the lane does not return it.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the follower's account is verified.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramFollowingInput is the request body for Instagram Following (instagram.following).
type InstagramFollowingInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Today every source behind this endpoint returns a single page of about 50 accounts and no continuation cursor, so nextCursor comes back empty and there is no further page to request; this parameter is accepted but has nothing to resume from.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `private`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The Instagram username, user ID, or profile URL whose following list to fetch (e.g. natgeo).
	Username string `json:"username"`
}

// InstagramFollowingData is the data payload for Instagram Following (instagram.following).
type InstagramFollowingData struct {
	// Items: Records for the accounts the target user follows. About the first 50, in the order the source returns them, not the user's full following list - see nextCursor. Populated whenever the provider has data for the entity.
	Items []InstagramFollowingItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of results, or null/empty when there are no more. Some sources return a single page of about 50 accounts and no continuation, so it is empty there. Pass it back as cursor whenever it is non-empty.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// InstagramFollowingItem is a generated object type.
type InstagramFollowingItem struct {
	// Handle: The followed account's username, without the @ prefix. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The followed account's numeric Instagram user ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the followed account's profile picture, kept whole because its query carries the CDN signature. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Name: The followed account's display name. Empty when the account has none.
	Name *string `json:"name,omitempty"`
	// Private: Whether the followed account is private.
	Private *bool `json:"private,omitempty"`
	// URL: Canonical URL of the followed account's profile, with tracking query params stripped. Empty when the lane does not return it.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the followed account is verified.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramHashtagAnalyticsInput is the request body for Instagram Hashtag Analytics (instagram.hashtag_analytics).
type InstagramHashtagAnalyticsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Hashtag: The Instagram hashtag to analyze, with or without the # symbol (e.g. streetphotography).
	Hashtag string `json:"hashtag"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Deprecated. Has no effect.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramHashtagAnalyticsData is the data payload for Instagram Hashtag Analytics (instagram.hashtag_analytics).
type InstagramHashtagAnalyticsData struct {
	// Items: Hashtag record: hashtag name and total post count. Populated whenever the provider has data for the entity.
	Items []InstagramHashtagAnalyticsItem `json:"items"`
}

// InstagramHashtagAnalyticsItem is a generated object type.
type InstagramHashtagAnalyticsItem struct {
	// ID: Populated whenever the provider has data for the entity.
	ID *string `json:"id,omitempty"`
	// Name: Hashtag (without #). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PostsCount: Total posts using the hashtag.
	PostsCount *int64 `json:"postsCount,omitempty"`
	// PostsFormatted: Human-formatted post count (e.g. 793.54 M). Populated whenever the provider has data for the entity.
	PostsFormatted *string `json:"postsFormatted,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// InstagramHashtagRecentPostsInput is the request body for Instagram Hashtag Recent Posts (instagram.hashtag_recent_posts).
type InstagramHashtagRecentPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Hashtag: Hashtag to monitor, without the leading #.
	Hashtag string `json:"hashtag"`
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

// InstagramHashtagRecentPostsData is the data payload for Instagram Hashtag Recent Posts (instagram.hashtag_recent_posts).
type InstagramHashtagRecentPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Posts under the hashtag, newest first. Engagement counts are usually zero because the posts are minutes old. Populated whenever the provider has data for the entity.
	Posts []InstagramHashtagRecentPostsPost `json:"posts"`
}

// InstagramHashtagRecentPostsPost is a generated object type.
type InstagramHashtagRecentPostsPost struct {
	// AvatarURL: Profile picture URL of the author.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Post caption text, including its hashtags. Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// CarouselCount: Number of items in the carousel. Absent on a single-image post.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Comments: Comment count. Usually zero on a post this new.
	Comments *int64 `json:"comments,omitempty"`
	// CountsHidden: Whether the author has hidden the like and view counts.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the author.
	DisplayName *string `json:"displayName,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// Height: Original pixel height of the media.
	Height *int64 `json:"height,omitempty"`
	// ID: Instagram media id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count. Usually zero on a post this new.
	Likes *int64 `json:"likes,omitempty"`
	// LocationID: Instagram location id the post is tagged at.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged place.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged place.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Place name tagged on the post. Absent when the poster tagged none, which is most posts.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Cover media for the post. A carousel reports its full size in carouselCount.
	Media []InstagramHashtagRecentPostsPostMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: True when the post is tagged as a paid partnership.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// Private: True when the author's account is private.
	Private *bool `json:"private,omitempty"`
	// ProductType: Instagram product type of the media, for example feed, clips or igtv.
	ProductType *string `json:"productType,omitempty"`
	// Shortcode: Short code in the post permalink. Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// URL: Canonical permalink to the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// UserID: Instagram user id of the author.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the author's account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// Width: Original pixel width of the media.
	Width *int64 `json:"width,omitempty"`
}

// InstagramHashtagRecentPostsPostMedia is a generated object type.
type InstagramHashtagRecentPostsPostMedia struct {
	// Type: One of photo or video. Videos are rare in this feed; Instagram keeps reels on a separate tab.
	Type string `json:"type"`
	// URL: Image URL. For a video this is the cover frame.
	URL string `json:"url"`
}

// InstagramHashtagTopPostsInput is the request body for Instagram Hashtag Top Posts (instagram.hashtag_top_posts).
type InstagramHashtagTopPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Hashtag: Hashtag to fetch, without the leading #.
	Hashtag string `json:"hashtag"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `soundTitle`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramHashtagTopPostsData is the data payload for Instagram Hashtag Top Posts (instagram.hashtag_top_posts).
type InstagramHashtagTopPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Top-ranked posts for the hashtag, ordered by Instagram's engagement model rather than by time. Populated whenever the provider has data for the entity.
	Posts []InstagramHashtagTopPostsPost `json:"posts"`
}

// InstagramHashtagTopPostsPost is a generated object type.
type InstagramHashtagTopPostsPost struct {
	// AudioID: Instagram audio id of the sound; pass it to instagram.audio_reels as audioId to list reels that use it. Null when the post has no sound or this source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AvatarURL: Profile picture URL of the posting account. Populated whenever the provider has data for the entity.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Post caption text, including its hashtags. Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// Coauthors: Accounts listed as coauthors of the post. Null when this source does not report it.
	Coauthors []InstagramHashtagTopPostsPostCoauthor `json:"coauthors,omitempty"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Video duration in seconds. Absent on photo posts.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FacebookLikes: Likes of the post on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the post on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Instagram media id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Like count. Absent when the account hides it.
	Likes *int64 `json:"likes,omitempty"`
	// LocationID: Instagram location id the post is tagged at. Null when the post is not tagged at a location or this source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the post is not tagged at a location or this source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the post is not tagged at a location or this source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the post is not tagged at a location or this source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Photo and video attachments on the post.
	Media []InstagramHashtagTopPostsPostMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when this source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when this source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when this source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// Shortcode: Short code in the post permalink. Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Null when the post has no sound or this source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound. "Original audio" means the creator's own audio rather than a licensed track. Null when the post has no sound or this source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when this source does not report it.
	TaggedUsers []InstagramHashtagTopPostsPostTaggedUser `json:"taggedUsers,omitempty"`
	// URL: Canonical permalink to the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Username of the account that posted. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified *bool `json:"verified,omitempty"`
	// Views: Instagram's own play count for the post, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews. Present on video posts.
	Views *int64 `json:"views,omitempty"`
}

// InstagramHashtagTopPostsPostCoauthor is a generated object type.
type InstagramHashtagTopPostsPostCoauthor struct {
	// AvatarURL: Coauthor's profile picture URL, as Instagram's CDN serves it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramHashtagTopPostsPostMedia is a generated object type.
type InstagramHashtagTopPostsPostMedia struct {
	// Type: One of photo or video.
	Type string `json:"type"`
	// URL: Image URL. For a video this is the cover frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video items.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// InstagramHashtagTopPostsPostTaggedUser is a generated object type.
type InstagramHashtagTopPostsPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramHighlightDetailInput is the request body for Instagram Highlight Detail (instagram.highlight_detail).
type InstagramHighlightDetailInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: The highlight to retrieve: its numeric id (e.g. 18201653992314974), the highlight:<id> form, or its highlight URL (https://www.instagram.com/stories/highlights/<id>/). instagram.user_highlights returns the id of each highlight.
	ID string `json:"id"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `createdUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramHighlightDetailData is the data payload for Instagram Highlight Detail (instagram.highlight_detail).
type InstagramHighlightDetailData struct {
	// AvatarURL: Profile picture URL of the account that owns the highlight.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CoverURL: URL of the highlight cover image. Populated whenever the provider has data for the entity.
	CoverURL string `json:"coverUrl"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time) the highlight was created, or null when the source does not report it. Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc"`
	// ID: Highlight identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Items: The media items inside the highlight, in the order the upstream returned them.
	Items []InstagramHighlightDetailItem `json:"items,omitempty"`
	// MediaCount: Number of media items in the highlight.
	MediaCount int64 `json:"mediaCount"`
	// OwnerHandle: Handle of the account that owns the highlight. Populated whenever the provider has data for the entity.
	OwnerHandle string `json:"ownerHandle"`
	// Title: Highlight title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// InstagramHighlightDetailItem is a generated object type.
type InstagramHighlightDetailItem struct {
	// Code: Instagram media shortcode.
	Code *string `json:"code,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DurationSeconds: Video duration in seconds, when the item is a video.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// HasAudio: True when the media carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Height: Media pixel height.
	Height *int64 `json:"height,omitempty"`
	// ID: Media identifier.
	ID *string `json:"id,omitempty"`
	// Image: Direct URL to the media image (highest resolution).
	Image *string `json:"image,omitempty"`
	// Links: Web addresses the link stickers on the item open, without Instagram's redirect or click-tracking parameters. Empty when it carries none.
	Links []string `json:"links"`
	// Locations: Places tagged with a location sticker on the item. Empty when it tags none; null when the source does not report locations.
	Locations []InstagramHighlightDetailItemLocation `json:"locations,omitempty"`
	// MediaType: Media type: 1 = image, 2 = video.
	MediaType *int64 `json:"mediaType,omitempty"`
	// Mentions: Usernames of the accounts tagged with a mention sticker on the item, without the leading @. Empty when it tags none; null when the source does not report mentions.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: True when the item is tagged as a paid partnership.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram product type of the media, for example story.
	ProductType *string `json:"productType,omitempty"`
	// Stickers: Link stickers placed on the item. Empty when it carries none.
	Stickers []InstagramHighlightDetailItemSticker `json:"stickers"`
	// VideoURL: Direct URL to the media video, when the item is a video.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Media pixel width.
	Width *int64 `json:"width,omitempty"`
}

// InstagramHighlightDetailItemLocation is a generated object type.
type InstagramHighlightDetailItemLocation struct {
	// ID: Instagram location identifier.
	ID *string `json:"id,omitempty"`
	// Lat: Latitude in decimal degrees.
	Lat *float64 `json:"lat,omitempty"`
	// Lng: Longitude in decimal degrees.
	Lng *float64 `json:"lng,omitempty"`
	// Name: Location name.
	Name *string `json:"name,omitempty"`
}

// InstagramHighlightDetailItemSticker is a generated object type.
type InstagramHighlightDetailItemSticker struct {
	// ID: Sticker identifier.
	ID *string `json:"id,omitempty"`
	// LinkTitle: Text shown on a link sticker.
	LinkTitle *string `json:"linkTitle,omitempty"`
	// LinkURL: Web address the link sticker opens, without Instagram's redirect or click-tracking parameters.
	LinkURL *string `json:"linkUrl,omitempty"`
}

// InstagramLocationDetailsInput is the request body for Instagram Location Details (instagram.location_details).
type InstagramLocationDetailsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LocationID: Instagram's numeric location id, as instagram.search_locations returns it. An id that is not a number is refused as invalid input, with no charge.
	LocationID string `json:"locationId"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramLocationDetailsData is the data payload for Instagram Location Details (instagram.location_details).
type InstagramLocationDetailsData struct {
	// Address: Street address. Usually present for businesses and absent for cities and regions.
	Address *string `json:"address,omitempty"`
	// BusinessUsername: Username of the Instagram business account linked to the place, without the leading @.
	BusinessUsername *string `json:"businessUsername,omitempty"`
	// Category: Kind of place, such as City, Coffee shop or Monument.
	Category string `json:"category"`
	// ID: Instagram location id. Pass it to instagram.location_posts as locationId. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Latitude: Latitude in decimal degrees.
	Latitude float64 `json:"latitude"`
	// Longitude: Longitude in decimal degrees.
	Longitude float64 `json:"longitude"`
	// Name: Place name as Instagram shows it. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Phone number listed for the place.
	Phone *string `json:"phone,omitempty"`
	// PostalCode: Postal code. On a city or region page it can be a list or range of codes rather than one value.
	PostalCode *string `json:"postalCode,omitempty"`
	// PostsCount: Number of posts tagged at the location.
	PostsCount int64 `json:"postsCount"`
	// Slug: URL slug of the location's Instagram page.
	Slug string `json:"slug"`
}

// InstagramLocationPostsInput is the request body for Instagram Location Posts (instagram.location_posts).
type InstagramLocationPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LocationID: Instagram location id, as returned by instagram.search_locations.
	LocationID string `json:"locationId"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `carouselCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Sort: Order the posts by Instagram's top ranking or by newest first. Defaults to ranked.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramLocationPostsData is the data payload for Instagram Location Posts (instagram.location_posts).
type InstagramLocationPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Public posts tagged at the location. Populated whenever the provider has data for the entity.
	Posts []InstagramLocationPostsPost `json:"posts"`
}

// InstagramLocationPostsPost is a generated object type.
type InstagramLocationPostsPost struct {
	// AltText: Instagram's generated accessibility description of the media.
	AltText *string `json:"altText,omitempty"`
	// AudioID: Instagram audio id of the sound; pass it to instagram.audio_reels as audioId to list reels that use it. Absent when the post has no sound.
	AudioID *string `json:"audioId,omitempty"`
	// Author: Username of the account that posted it, without the leading @. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: The author's numeric Instagram account id, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorPrivate: Whether the author's account is private.
	AuthorPrivate *bool `json:"authorPrivate,omitempty"`
	// AuthorVerified: Whether the author carries Instagram's verified badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// AvatarURL: Author's profile picture URL, as Instagram's CDN serves it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Post caption text.
	Caption string `json:"caption"`
	// CaptionEdited: Whether the caption has been edited since posting.
	CaptionEdited *bool `json:"captionEdited,omitempty"`
	// CarouselCount: Number of slides, present on carousel posts only.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Coauthors: Accounts listed as coauthors of the post.
	Coauthors []InstagramLocationPostsPostCoauthor `json:"coauthors,omitempty"`
	// Comments: Number of comments on the post.
	Comments int64 `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// HasAudio: Whether the video carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// Height: Media height in pixels.
	Height *int64 `json:"height,omitempty"`
	// ID: The post's numeric Instagram media ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Post image or video thumbnail URL, as Instagram's CDN serves it. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// LocationID: Instagram location id the post is tagged at.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at.
	LocationName *string `json:"locationName,omitempty"`
	// MediaType: What the post is: photo, video or carousel.
	MediaType *string `json:"mediaType,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container.
	ProductType *string `json:"productType,omitempty"`
	// Shortcode: The post's short code, the segment Instagram puts in its URL.
	Shortcode *string `json:"shortcode,omitempty"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media.
	TaggedUsers []InstagramLocationPostsPostTaggedUser `json:"taggedUsers,omitempty"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoURL: Direct video file URL, present on video posts and reels only.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Media width in pixels.
	Width *int64 `json:"width,omitempty"`
}

// InstagramLocationPostsPostCoauthor is a generated object type.
type InstagramLocationPostsPostCoauthor struct {
	// AvatarURL: Coauthor's profile picture URL, as Instagram's CDN serves it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramLocationPostsPostTaggedUser is a generated object type.
type InstagramLocationPostsPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramMediaTranscriptInput is the request body for Instagram Media Transcript (instagram.media_transcript).
type InstagramMediaTranscriptInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `durationSeconds`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a video that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Instagram post or reel URL.
	URL string `json:"url"`
}

// InstagramMediaTranscriptData is the data payload for Instagram Media Transcript (instagram.media_transcript).
type InstagramMediaTranscriptData struct {
	// Transcripts: Populated whenever the provider has data for the entity.
	Transcripts []InstagramMediaTranscriptTranscript `json:"transcripts"`
}

// InstagramMediaTranscriptTranscript is a generated object type.
type InstagramMediaTranscriptTranscript struct {
	// DurationSeconds: Length of the transcribed video in seconds, with fractional seconds. Null when this source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Shortcode: Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
}

// InstagramPostInput is the request body for Instagram Post (instagram.post).
type InstagramPostInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// HostVideo: Set true to also get the post's video on a hosted MP4 link that plays without an Instagram session. The file is downloaded and stored for you, and the response adds `hostedUrl`, `expiresUtc` and `bytes`. It is charged as an extra on top of the price, and it never changes which source serves you: every source offers it at the same price. A post with no video, or a post that does not exist, is refused with no charge rather than billed for a file that cannot exist. Omit it and nothing is downloaded, nothing is stored, and nothing extra is charged.
	HostVideo *bool `json:"hostVideo,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `plays`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// RequirePlayCount: Deprecated; send `requireFields: ["plays"]` instead, which does exactly the same thing. Set true to be served only by a source that reports a reel's play count. Omit it and routing is unchanged, with the cheapest source serving, which does not carry play counts, so `plays` is absent from its responses. This can raise your price: opting in routes to a source that reports the count, and you are quoted and charged its price. It stays accepted so callers that already send it keep working.
	RequirePlayCount *bool `json:"requirePlayCount,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Instagram post or reel URL, carrying the media shortcode: /p/, /reel/, /reels/, or /tv/. A profile URL such as https://www.instagram.com/username names no post, so it is rejected instead of charged for an empty result - send that account's handle to instagram.profile, or its posts to instagram.user_posts.
	URL string `json:"url"`
}

// InstagramPostData is the data payload for Instagram Post (instagram.post).
type InstagramPostData struct {
	// AltText: Instagram's generated accessibility description of the media. Null when this source does not report it.
	AltText *string `json:"altText,omitempty"`
	// AudioID: Instagram audio id of the sound; pass it to instagram.audio_reels as audioId to list other reels using it. Null when the media has no sound or this source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AvatarURL: Profile picture URL of the posting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Bytes: Size of the hosted MP4 in bytes. Present only when the request set `hostVideo` to true.
	Bytes *int64 `json:"bytes,omitempty"`
	// Caption: Caption text of the post, including its hashtags and @mentions. Empty when the post has no caption. Populated whenever the provider has data for the entity.
	Caption *string `json:"caption,omitempty"`
	// CarouselCount: Number of slides, present on carousel posts only. Null when the serving source does not report it.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Coauthors: Accounts listed as coauthors of the post. Null when the serving source does not report it.
	Coauthors []InstagramPostCoauthor `json:"coauthors,omitempty"`
	// Comments: Number of comments on the post.
	Comments *int64 `json:"comments,omitempty"`
	// CountsHidden: Whether the author has hidden the like and view counts. Null when this source does not report it.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the posting account.
	DisplayName *string `json:"displayName,omitempty"`
	// DisplayURL: Populated whenever the provider has data for the entity.
	DisplayURL string `json:"displayUrl"`
	// DisplayedViews: The view count Instagram's app shows on the reel or video, which can be much smaller than plays. Null on a photo, or when the serving source does not report it.
	DisplayedViews *int64 `json:"displayedViews,omitempty"`
	// DurationSeconds: Video duration in seconds. Null on a photo, or when this source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ExpiresUtc: When `hostedUrl` stops working, as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Present only when the request set `hostVideo` to true.
	ExpiresUtc *int64 `json:"expiresUtc,omitempty"`
	// FacebookLikes: Likes of the reel on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the reel on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// HasAudio: True when the media carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Empty when the caption uses none. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// HostedURL: AnyAPI-hosted MP4 of this post's video, playable without an Instagram session. Present only when the request set `hostVideo` to true.
	HostedURL *string `json:"hostedUrl,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID    string `json:"id"`
	Likes int64  `json:"likes"`
	// LocationAddress: Street address of the place the post is tagged at, as Instagram lists it. Absent when the place lists none. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationID: Instagram id of the tagged place, when the post tags one.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the post tags no place or this source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the post tags no place or this source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the tagged place, when the post tags one.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Every photo and video in the post, one per carousel slide in order, or the single media item of a non-carousel post. Null when the serving source does not report it.
	Media []InstagramPostMedia `json:"media,omitempty"`
	// Mentions: Accounts mentioned in the caption, each including its leading @, in caption order. Empty when the caption mentions none.
	Mentions []string `json:"mentions,omitempty"`
	// Owner: Populated whenever the provider has data for the entity.
	Owner string `json:"owner"`
	// PaidPartnership: True when the post is tagged as a paid partnership. Null when this source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// Plays: Instagram's own play count for the reel or video, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller and is displayedViews. Absent when Instagram does not expose a play count for this media. Null or absent when the serving source does not report it.
	Plays *int64 `json:"plays,omitempty"`
	// ProductType: Instagram product type of the media, for example feed, clips or igtv.
	ProductType *string `json:"productType,omitempty"`
	// Reposts: Number of times the post has been reposted to other accounts' profiles. Null when the serving source does not report it.
	Reposts *int64 `json:"reposts,omitempty"`
	// Reshares: Number of times the post has been reshared. Null when this source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// Saves: Number of times the post has been saved. Null when the serving source does not report it.
	Saves     *int64 `json:"saves,omitempty"`
	Shortcode string `json:"shortcode"`
	// SoundAuthor: Credited author of the sound. Null when the media has no sound or this source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound. "Original audio" means the creator's own audio rather than a licensed track. Null when the media has no sound or this source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when the serving source does not report it.
	TaggedUsers []InstagramPostTaggedUser `json:"taggedUsers,omitempty"`
	Type        string                    `json:"type"`
	// UserID: Instagram user id of the posting account.
	UserID *string `json:"userId,omitempty"`
	// Verified: True when the posting account carries a verified badge.
	Verified *bool  `json:"verified,omitempty"`
	VideoURL string `json:"videoUrl"`
}

// InstagramPostCoauthor is a generated object type.
type InstagramPostCoauthor struct {
	// AvatarURL: Profile picture URL of the coauthor account. Absent when the serving source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramPostMedia is a generated object type.
type InstagramPostMedia struct {
	// DurationSeconds: Video duration of this item in seconds. Absent on photos, or when the serving source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// InstagramPostTaggedUser is a generated object type.
type InstagramPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramPostCommentsInput is the request body for Instagram Post Comments (instagram.post_comments).
type InstagramPostCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `replies`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a comment that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Full Instagram post or reel URL, carrying the media shortcode: /p/, /reel/, /reels/, or /tv/. A profile URL such as https://www.instagram.com/username names no post, so it is rejected instead of charged for an empty result - send that account's handle to instagram.user_posts to list its posts.
	URL string `json:"url"`
}

// InstagramPostCommentsData is the data payload for Instagram Post Comments (instagram.post_comments).
type InstagramPostCommentsData struct {
	// Comments: Populated whenever the provider has data for the entity.
	Comments []InstagramPostCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// InstagramPostCommentsComment is a generated object type.
type InstagramPostCommentsComment struct {
	// Author: Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AvatarURL: URL of the commenting account's profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Number of likes on the comment. Null when the source does not report it.
	Likes *int64 `json:"likes"`
	// Replies: Number of replies to the comment, which tells you whether instagram.comment_replies has anything to fetch. Null when this source does not report it.
	Replies *int64 `json:"replies,omitempty"`
	// Text: Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// UserID: Instagram user id of the commenting account. Null when this source does not report it.
	UserID   *string `json:"userId,omitempty"`
	Verified bool    `json:"verified"`
}

// InstagramPostLikersInput is the request body for Instagram Post Likers (instagram.post_likers).
type InstagramPostLikersInput struct {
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
	// URL: Canonical URL of a public Instagram post or reel, carrying the media shortcode: /p/, /reel/, /reels/, or /tv/. A profile URL such as https://www.instagram.com/username names no post, so it is refused as invalid input, with no charge - send that account's handle to instagram.user_posts to list its posts.
	URL string `json:"url"`
}

// InstagramPostLikersData is the data payload for Instagram Post Likers (instagram.post_likers).
type InstagramPostLikersData struct {
	// Likers: One page of accounts that liked the post. A single call returns one page; it does not walk the whole liker list. Populated whenever the provider has data for the entity.
	Likers []InstagramPostLikersLiker `json:"likers"`
	// TotalLikes: Total number of likes on the post, which can exceed the number of likers returned in this page.
	TotalLikes int64 `json:"totalLikes"`
}

// InstagramPostLikersLiker is a generated object type.
type InstagramPostLikersLiker struct {
	// AvatarURL: Profile picture URL, as Instagram's CDN serves it.
	AvatarURL string `json:"avatarUrl"`
	// DisplayName: Account display name.
	DisplayName string `json:"displayName"`
	// LatestStoryUtc: Timestamp of the account's most recent story. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LatestStoryUtc *float64 `json:"latestStoryUtc,omitempty"`
	// Private: Whether the account is private.
	Private bool `json:"private"`
	// UserID: Instagram's numeric account id, as a string.
	UserID string `json:"userId"`
	// Username: Instagram username without the leading @. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified bool `json:"verified"`
}

// InstagramProfileInput is the request body for Instagram Profile (instagram.profile).
type InstagramProfileInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `contactMethod`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramProfileData is the data payload for Instagram Profile (instagram.profile).
type InstagramProfileData struct {
	// AvatarURL: Profile picture URL. Often the highest resolution the account exposes, but it can be a 150 by 150 pixel version. Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: Profile biography text. Populated whenever the provider has data for the entity.
	Bio string `json:"bio"`
	// BioLinks: Every link the account publishes in its bio, in the order Instagram returns them. Business accounts often list several here while externalUrl carries only the first. Populated whenever the provider has data for the entity.
	BioLinks []InstagramProfileBioLink `json:"bioLinks,omitempty"`
	// Category: Instagram's category label for the account (for example "Government Agencies" or "Coffee shop"). Absent when the account publishes no category. Null when the serving source does not report it; name category in requireFields to get it.
	Category *string `json:"category,omitempty"`
	// ContactMethod: The contact button Instagram shows on the profile, for example CALL, TEXT, EMAIL, or UNKNOWN. Absent when the account exposes no contact button. Instagram no longer publishes the underlying email or phone number to unauthenticated callers.
	ContactMethod *string `json:"contactMethod,omitempty"`
	// DisplayName: Account display name. Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	// ExternalURL: The single website link on the profile. Absent when the account publishes no link. Populated whenever the provider has data for the entity.
	ExternalURL *string `json:"externalUrl,omitempty"`
	// Followers: Follower count.
	Followers int64 `json:"followers"`
	// Following: Number of accounts this account follows.
	Following int64 `json:"following"`
	// Handle: Instagram username without the leading @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// HighlightsCount: Number of story highlights pinned on the profile. Null when this source does not report it.
	HighlightsCount *int64 `json:"highlightsCount,omitempty"`
	// IsBusiness: Whether Instagram flags the account as a business account. Null when the serving source does not report it; name isBusiness in requireFields to get it.
	IsBusiness *bool `json:"isBusiness,omitempty"`
	// LatestPosts: The account's most recent posts, up to about 12. Best-effort: returned when you name latestPosts in requireFields, or whenever the serving source has them, and absent otherwise. Each post has the same fields as instagram.user_posts returns, except that verified, likes, comments and createdUtc are absent when the source does not report them. Empty when the account is private or has not posted.
	LatestPosts []InstagramProfileLatestPost `json:"latestPosts,omitempty"`
	// Posts: Total number of posts on the account. On some responses this is rounded from the count Instagram displays (for example 1.2M), so it can be approximate; name posts in requireFields for an exact count. Null when the serving source does not report it.
	Posts *int64 `json:"posts"`
	// Private: Whether the account is private.
	Private bool `json:"private"`
	// UserID: Instagram's numeric account id, as a string. Populated whenever the provider has data for the entity.
	UserID *string `json:"userId,omitempty"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified bool `json:"verified"`
}

// InstagramProfileBioLink is a generated object type.
type InstagramProfileBioLink struct {
	// Title: Display label for the link, empty when the account set none.
	Title *string `json:"title,omitempty"`
	// URL: Destination URL, exactly as the account published it.
	URL string `json:"url"`
}

// InstagramProfileLatestPost is a generated object type.
type InstagramProfileLatestPost struct {
	// AudioID: Instagram audio id of the post's sound, licensed track or original audio, the audioId instagram.audio_reels takes to list other reels using it. Absent when the post has no sound. Null when the serving source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AvatarURL: Profile picture URL of the posting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	Caption   string  `json:"caption"`
	// CarouselCount: Number of slides, present on carousel posts only. Null when the serving source does not report it.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Coauthors: Accounts listed as coauthors of the post. Null when the serving source does not report it.
	Coauthors []InstagramProfileLatestPostCoauthor `json:"coauthors,omitempty"`
	Comments  *int64                               `json:"comments,omitempty"`
	// CountsHidden: Whether the author has hidden the like and view counts. Null when the serving source does not report it.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the posting account.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Video duration in seconds. Absent on photo posts.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FacebookLikes: Likes of the post on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the post on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Instagram media id.
	ID string `json:"id"`
	// IsPinned: Whether the post is pinned to the top of a profile grid. On a collaboration post this can be true because a coauthor pinned it to their own profile. Null when the serving source does not report it.
	IsPinned *bool  `json:"isPinned,omitempty"`
	Likes    *int64 `json:"likes,omitempty"`
	// LocationAddress: Street address of the place the post is tagged at, as Instagram lists it. Absent when the place lists none. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationID: Instagram location id the post is tagged at. Absent when the post has no location. Null when the serving source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []InstagramProfileLatestPostMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when the serving source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when the serving source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on a reel or a post with music. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when the serving source does not report it.
	TaggedUsers []InstagramProfileLatestPostTaggedUser `json:"taggedUsers,omitempty"`
	URL         string                                 `json:"url"`
	// UserID: Instagram user id of the posting account. Null when the serving source does not report it.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted. A profile feed includes collaborator posts, so this is not always the requested handle.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified *bool `json:"verified,omitempty"`
	// Views: Instagram's own play count for the post, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews. Present on video posts and reels only.
	Views *int64 `json:"views,omitempty"`
}

// InstagramProfileLatestPostCoauthor is a generated object type.
type InstagramProfileLatestPostCoauthor struct {
	// AvatarURL: Profile picture URL of the coauthor account. Absent when the serving source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramProfileLatestPostMedia is a generated object type.
type InstagramProfileLatestPostMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// InstagramProfileLatestPostTaggedUser is a generated object type.
type InstagramProfileLatestPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramProfileContactInput is the request body for Instagram Profile Contact Info (instagram.profile_contact).
type InstagramProfileContactInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `isBusiness`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramProfileContactData is the data payload for Instagram Profile Contact Info (instagram.profile_contact).
type InstagramProfileContactData struct {
	// Bio: Profile biography text.
	Bio *string `json:"bio,omitempty"`
	// BioLinks: Every link the account publishes in its bio, in the order Instagram returns them. Null when this source does not report them.
	BioLinks []InstagramProfileContactBioLink `json:"bioLinks,omitempty"`
	// ContactMethod: The contact button Instagram shows on the profile, for example CALL, TEXT, EMAIL, or UNKNOWN. Absent when the account exposes no contact button. Null when the serving source does not report it.
	ContactMethod *string `json:"contactMethod,omitempty"`
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// Emails: Every email address found for the account: the contact-button address plus any address written into the bio, deduplicated. Empty when the account publishes none. Populated whenever the provider has data for the entity.
	Emails []string `json:"emails"`
	// ExternalURL: The website link on the profile. Absent when the account publishes no link.
	ExternalURL *string `json:"externalUrl,omitempty"`
	// Followers: Follower count. Null when this source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Number of accounts this account follows. Null when this source does not report it.
	Following *int64 `json:"following,omitempty"`
	// Handle: Instagram username without the leading @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// IsBusiness: Whether Instagram flags the account as a business account. Null when this source does not report it.
	IsBusiness *bool `json:"isBusiness,omitempty"`
	// Phones: Phone numbers found for the account. A number read from the bio (written with + and a country code) is in E.164 form; a contact number a source supplies is as the source writes it, and a number found both ways appears once when the source writes it with its country code. Empty when none is found.
	Phones []string `json:"phones,omitempty"`
	// Posts: Total number of posts on the account. Null when this source does not report it.
	Posts *int64 `json:"posts,omitempty"`
	// Private: Whether the account is private.
	Private *bool `json:"private,omitempty"`
	// PublicEmail: The address behind the profile's Email contact button, as the account owner entered it. Absent when the account publishes no contact email. Populated whenever the provider has data for the entity.
	PublicEmail *string `json:"publicEmail,omitempty"`
	// PublicPhone: The number behind the profile's Call or Text contact button, as the account owner entered it. Absent when the account publishes no contact phone.
	PublicPhone *string `json:"publicPhone,omitempty"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramProfileContactBioLink is a generated object type.
type InstagramProfileContactBioLink struct {
	// Title: Display label for the link, empty when the account set none.
	Title *string `json:"title,omitempty"`
	// URL: Destination URL, exactly as the account published it.
	URL string `json:"url"`
}

// InstagramReelTranscriptInput is the request body for Instagram Reel Transcript (instagram.reel_transcript).
type InstagramReelTranscriptInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// HostVideo: Set true to also get the reel's MP4 on a hosted link you can play without an Instagram session. Charged as an extra on top of the transcript (e.g. true). A photo post has no file to host, so a request that sets this on one is refused with no charge; send it without hostVideo to get the post record instead.
	HostVideo *bool `json:"hostVideo,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: The URL of a public Instagram reel or video post (e.g. https://www.instagram.com/reel/C8yKXdRxKqK/), or an Instagram CDN media URL you already hold.
	URL string `json:"url"`
	// WordTimestamps: Set true to include a precise timestamp for every word in the transcript (e.g. true).
	WordTimestamps *bool `json:"wordTimestamps,omitempty"`
}

// InstagramReelTranscriptData is the data payload for Instagram Reel Transcript (instagram.reel_transcript).
type InstagramReelTranscriptData struct {
	// Items: Record for the requested reel (one item), with the full transcript text, timed segments, source video metadata, and the hosted video link when hostVideo was asked for. Populated whenever the provider has data for the entity.
	Items []InstagramReelTranscriptItem `json:"items"`
}

// InstagramReelTranscriptItem is a generated object type.
type InstagramReelTranscriptItem struct {
	// Bytes: Size of the hosted MP4 in bytes. Present only when hostVideo was true.
	Bytes *int64 `json:"bytes,omitempty"`
	// DurationSeconds: Video duration in seconds. Absent when there is no transcript, which is what measures it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ExpiresUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. After this moment the hosted MP4 is deleted. Present only when hostVideo was true.
	ExpiresUtc *float64 `json:"expiresUtc,omitempty"`
	// HostedURL: A direct link to the downloaded MP4, hosted by AnyAPI and playable without an Instagram session. Present only when hostVideo was true.
	HostedURL *string `json:"hostedUrl,omitempty"`
	// ID: The reel's numeric Instagram media ID, as a string. Empty when the request supplied a CDN media URL, which carries no post record. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Language: Detected spoken language (ISO 639-1 code, e.g. "en"). Absent when there is no transcript.
	Language *string `json:"language,omitempty"`
	// LikeCount: Number of likes on the reel. Absent when the lane that served the lookup does not carry a like count.
	LikeCount *int64 `json:"likeCount,omitempty"`
	// MediaType: What kind of media this is, as Instagram labels it (for example a video or an image post). On a photo post this is how you tell that the empty transcript is the answer rather than silence.
	MediaType *string `json:"mediaType,omitempty"`
	// OwnerUsername: Username of the reel's owner, without the @ prefix. Empty when the request supplied a CDN media URL.
	OwnerUsername *string `json:"ownerUsername,omitempty"`
	// Segments: Time-aligned transcript segments in playback order, one per sentence, each with its text, speaker label, and start/end offsets in seconds. A segment starts when its first word is spoken and ends when its last one finishes. Empty when the reel has no detectable spoken audio.
	Segments []InstagramReelTranscriptItemSegment `json:"segments,omitempty"`
	// Shortcode: The reel's short code, the part of its instagram.com URL after /reel/. Empty when the request supplied a CDN media URL.
	Shortcode *string `json:"shortcode,omitempty"`
	// Source: Why the transcript reads the way it does. "audio_asr" means the words come from speech recognition over the reel's audio; a reel with only music in it transcribes to an empty text this way, and its audio time is charged. "no_audio" means there was nothing to listen to: the video has no audio track, or the post is a photo with no video. The transcript is empty because that is the answer, and only the request price is charged, with no audio time. "transcript_unavailable" means recognition did not complete for this reel, so the transcript is empty for that reason rather than because the reel has no speech in it; the rest of the record is still what we resolved, and no audio time is charged.
	Source *string `json:"source,omitempty"`
	// Text: The full speech transcript. Empty when the reel has no detectable spoken audio, or when the post is a photo with no video to transcribe. Populated whenever the provider has data for the entity.
	Text string `json:"text"`
	// ThumbnailURL: A link to the reel's cover image on Instagram. This link is signed by Instagram and stops working after a short time.
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	// URL: The reel URL the request asked for, returned as sent. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// InstagramReelTranscriptItemSegment is a generated object type.
type InstagramReelTranscriptItemSegment struct {
	// End: Segment end offset in seconds from the start of the video.
	End *float64 `json:"end,omitempty"`
	// Speaker: Which speaker said this segment, as a stable label within this transcript (e.g. "0", "1").
	Speaker *string `json:"speaker,omitempty"`
	// Start: Segment start offset in seconds from the start of the video.
	Start *float64 `json:"start,omitempty"`
	// Text: The segment's transcribed text.
	Text *string `json:"text,omitempty"`
	// Words: Every word in the segment with its own timing. Present only when wordTimestamps was true.
	Words []InstagramReelTranscriptItemSegmentWord `json:"words,omitempty"`
}

// InstagramReelTranscriptItemSegmentWord is a generated object type.
type InstagramReelTranscriptItemSegmentWord struct {
	// End: Word end offset in seconds from the start of the video.
	End *float64 `json:"end,omitempty"`
	// Start: Word start offset in seconds from the start of the video.
	Start *float64 `json:"start,omitempty"`
	// Text: The word as spoken.
	Text *string `json:"text,omitempty"`
}

// InstagramReelsSearchInput is the request body for Instagram Reels Search (instagram.reels_search).
type InstagramReelsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor. Results are relevance-ranked, not chronological. Overlap with recent pages is removed, but older reels may reappear during a long search. nextCursor is null when a page contains only reels seen in recent pages.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword (e.g. "crossfit").
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `saves`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a reel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramReelsSearchData is the data payload for Instagram Reels Search (instagram.reels_search).
type InstagramReelsSearchData struct {
	// NextCursor: Opaque cursor for the next page of reels, or null when this lane has no more. Pass it back as cursor to continue. Instagram relevance-ranks reels search, so a later page can repeat reels from an earlier one.
	NextCursor *string `json:"nextCursor"`
	// Reels: Reels matching the search. Populated whenever the provider has data for the entity.
	Reels []InstagramReelsSearchReel `json:"reels"`
}

// InstagramReelsSearchReel is a generated object type.
type InstagramReelsSearchReel struct {
	// AudioID: Instagram audio id of the post's sound, licensed track or original audio, the audioId instagram.audio_reels takes to list other reels using it. Absent when the post has no sound. Null when the serving source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AvatarURL: Profile picture URL of the author.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Reel caption text. Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// CaptionLanguage: Language Instagram detected for the caption, as a code such as en. Absent when Instagram detected none. Null when the serving source does not report it.
	CaptionLanguage *string `json:"captionLanguage,omitempty"`
	// CaptionsURL: Signed link to the reel's auto-generated caption track (SRT). Null when the reel has no caption track, or when the serving source does not report it.
	CaptionsURL *string `json:"captionsUrl,omitempty"`
	// Comments: Number of comments on the reel.
	Comments int64 `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the author.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Reel duration in seconds.
	DurationSeconds float64 `json:"durationSeconds"`
	// FacebookLikes: Likes of the reel on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the reel on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// HasAudio: True when the reel carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Reel media identifier.
	ID *string `json:"id,omitempty"`
	// Likes: Number of likes on the reel.
	Likes int64 `json:"likes"`
	// LocationID: Instagram location id the post is tagged at. Absent when the post has no location. Null when the serving source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: True when the reel is a paid partnership.
	PaidPartnership bool `json:"paidPartnership"`
	// ProductType: Instagram product type of the media, for example clips.
	ProductType *string `json:"productType,omitempty"`
	// Reposts: Number of times the post has been reposted to other accounts' profiles. Null when the serving source does not report it.
	Reposts *int64 `json:"reposts,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Populated whenever the provider has data for the entity.
	Reshares *int64 `json:"reshares,omitempty"`
	// Saves: Number of times the post has been saved. Null when the serving source does not report it.
	Saves *int64 `json:"saves,omitempty"`
	// Shortcode: Instagram media shortcode. Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound. Populated whenever the provider has data for the entity.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on a reel or a post with music. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound. Populated whenever the provider has data for the entity.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// Thumbnail: URL of the reel thumbnail image. Populated whenever the provider has data for the entity.
	Thumbnail string `json:"thumbnail"`
	// URL: Canonical URL of the reel. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// UserID: Instagram user id of the author.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted the reel. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified bool `json:"verified"`
	// VideoURL: Direct URL to the reel video.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Instagram's own play count for the reel, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews.
	Views *int64 `json:"views,omitempty"`
}

// InstagramSearchInput is the request body for Instagram Search (instagram.search).
type InstagramSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of results to return (1-20, default 20).
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Keyword to search Instagram for; one or more words without special punctuation (e.g. coffee roastery).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `postsCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Type: What to search for. Only user (profiles) is served: search hashtags with instagram.find_hashtags and places with instagram.search_locations.
	Type *string `json:"type,omitempty"`
}

// InstagramSearchData is the data payload for Instagram Search (instagram.search).
type InstagramSearchData struct {
	// Items: Matching Instagram profile records for the query. Populated whenever the provider has data for the entity.
	Items []InstagramSearchItem `json:"items"`
}

// InstagramSearchItem is a generated object type.
type InstagramSearchItem struct {
	// Bio: The account's bio text. Empty when the account has none; null when the serving source does not report it.
	Bio *string `json:"bio,omitempty"`
	// Followers: The account's follower count. May be 0 when the lane does not return it in search results; null when the serving source does not report it.
	Followers *int64 `json:"followers,omitempty"`
	// Following: The number of accounts the account follows. May be 0 when the lane does not return it in search results; null when the serving source does not report it.
	Following *int64 `json:"following,omitempty"`
	// Handle: The account's username, without the @ prefix. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The account's numeric Instagram user ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the account's profile picture, kept whole because its query carries the CDN signature. Empty when the upstream omits it.
	Image *string `json:"image,omitempty"`
	// Name: The account's display name. Empty when the account has none.
	Name *string `json:"name,omitempty"`
	// PostsCount: The account's post count. Null when the serving source does not report it.
	PostsCount *int64 `json:"postsCount,omitempty"`
	// URL: Canonical URL of the account's profile, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: Whether the account is verified.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramSearchAudioInput is the request body for Instagram Audio Search (instagram.search_audio).
type InstagramSearchAudioInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Words to search Instagram's audio for, such as a song title, an artist, or a phrase. One call returns one page of up to about 13 results; there is no next page.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSearchAudioData is the data payload for Instagram Audio Search (instagram.search_audio).
type InstagramSearchAudioData struct {
	// Items: Matching audio in Instagram's order: licensed tracks first, then creators' original sounds. Instagram returns some results even for a query that matches nothing well, so check the titles. Populated whenever the provider has data for the entity.
	Items []InstagramSearchAudioItem `json:"items"`
}

// InstagramSearchAudioItem is a generated object type.
type InstagramSearchAudioItem struct {
	// Artist: The track's artist as Instagram displays it, or the username of the creator who recorded an original sound. Populated whenever the provider has data for the entity.
	Artist *string `json:"artist,omitempty"`
	// DurationSeconds: Audio length in seconds.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ID: Audio id. Pass it as audioId to instagram.audio_reels to list the reels using this audio. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Kind: "track" for licensed music, "original sound" for audio a creator recorded. Populated whenever the provider has data for the entity.
	Kind string `json:"kind"`
	// Title: Track title. An original sound is usually titled "Original audio". Populated whenever the provider has data for the entity.
	Title *string `json:"title,omitempty"`
}

// InstagramSearchFollowersInput is the request body for Instagram Search Followers (instagram.search_followers).
type InstagramSearchFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Name or username text to look for among this account's followers (e.g. john). Instagram matches loosely, and on large accounts it does not search followers at all, so the most recent followers come back instead.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The Instagram username whose followers to search, without the leading @ (e.g. milada2788).
	Username string `json:"username"`
}

// InstagramSearchFollowersData is the data payload for Instagram Search Followers (instagram.search_followers).
type InstagramSearchFollowersData struct {
	// Items: Followers of the account that Instagram returned for the query, in Instagram's own order. On smaller accounts these are matches from the whole follower list, and Instagram's matching is loose, so some may not contain the exact query text. On large accounts Instagram does not search followers, so these are the account's most recent followers, whatever the query. Populated whenever the provider has data for the entity.
	Items []InstagramSearchFollowersItem `json:"items"`
}

// InstagramSearchFollowersItem is a generated object type.
type InstagramSearchFollowersItem struct {
	// Handle: The follower's username, without the @ prefix. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The follower's numeric Instagram user ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the follower's profile picture. Instagram signs this URL in its query string, so use it as returned. Empty when the source omits it.
	Image *string `json:"image,omitempty"`
	// Name: The follower's display name. Empty when the account has none.
	Name *string `json:"name,omitempty"`
	// Private: Whether the follower's account is private.
	Private *bool `json:"private,omitempty"`
	// URL: Canonical URL of the follower's profile.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the follower's account is verified.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramSearchFollowingInput is the request body for Instagram Search Following (instagram.search_following).
type InstagramSearchFollowingInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Name or username text to look for among the accounts this user follows (e.g. skin). Instagram matches loosely, so close matches are returned too.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: The Instagram username whose following list to search, without the leading @ (e.g. moogooskincare).
	Username string `json:"username"`
}

// InstagramSearchFollowingData is the data payload for Instagram Search Following (instagram.search_following).
type InstagramSearchFollowingData struct {
	// Items: Accounts the user follows that Instagram matched to the query, in Instagram's own order. Instagram's matching is loose, so some results may not contain the exact query text. Populated whenever the provider has data for the entity.
	Items []InstagramSearchFollowingItem `json:"items"`
}

// InstagramSearchFollowingItem is a generated object type.
type InstagramSearchFollowingItem struct {
	// Handle: The followed account's username, without the @ prefix. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: The followed account's numeric Instagram user ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the followed account's profile picture. Instagram signs this URL in its query string, so use it as returned. Empty when the source omits it.
	Image *string `json:"image,omitempty"`
	// Name: The followed account's display name. Empty when the account has none.
	Name *string `json:"name,omitempty"`
	// Private: Whether the followed account is private.
	Private *bool `json:"private,omitempty"`
	// URL: Canonical URL of the followed account's profile.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the followed account is verified.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramSearchHashtagInput is the request body for Instagram Hashtag Search (instagram.search_hashtag).
type InstagramSearchHashtagInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// DatePosted: Restrict results to posts published within this window.
	DatePosted *string `json:"datePosted,omitempty"`
	// Hashtag: Hashtag to search, without the leading #.
	Hashtag string `json:"hashtag"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MediaType: Filter by media type. One of all, reel.
	MediaType *string `json:"mediaType,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `previewComments`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge. On a paginated walk it applies to the first page only; later pages stay with the source that page chose, at the price it was quoted.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSearchHashtagData is the data payload for Instagram Hashtag Search (instagram.search_hashtag).
type InstagramSearchHashtagData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []InstagramSearchHashtagPost `json:"posts"`
}

// InstagramSearchHashtagPost is a generated object type.
type InstagramSearchHashtagPost struct {
	// AvatarURL: Profile picture URL of the posting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Post caption text, including its hashtags.
	Caption string `json:"caption"`
	// Comments: Comment count.
	Comments *int64 `json:"comments,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the posting account.
	DisplayName *string `json:"displayName,omitempty"`
	// DisplayURL: Poster image URL. For a video this is the cover frame. Populated whenever the provider has data for the entity.
	DisplayURL string `json:"displayUrl"`
	// DurationSeconds: Video duration in seconds. Absent on photo posts.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// HasAudio: True when the media carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Instagram media id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsAd: True when the post is a paid advertisement.
	IsAd *bool `json:"isAd,omitempty"`
	// Likes: Like count. Absent when the account hides it.
	Likes *int64 `json:"likes,omitempty"`
	// LocationID: Instagram location id the post is tagged at.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at.
	LocationName *string `json:"locationName,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: True when the post is tagged as a paid partnership. Null when this source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// PreviewComments: The few comments Instagram previews under the post, not the full thread (instagram.post_comments lists that). Null when the serving source does not report it.
	PreviewComments []InstagramSearchHashtagPostPreviewComment `json:"previewComments,omitempty"`
	// ProductType: Instagram product type of the media, for example feed, clips or igtv.
	ProductType *string `json:"productType,omitempty"`
	// Shortcode: Short code in the post permalink. Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// Type: Instagram media typename, for example XDTGraphVideo or XDTGraphImage.
	Type string `json:"type"`
	// URL: Canonical permalink to the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// UserID: Instagram user id of the posting account.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted. Populated whenever the provider has data for the entity.
	Username *string `json:"username,omitempty"`
	// Verified: True when the posting account is verified.
	Verified *bool `json:"verified,omitempty"`
	// VideoURL: Playable video file URL. Present only on video posts.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// InstagramSearchHashtagPostPreviewComment is a generated object type.
type InstagramSearchHashtagPostPreviewComment struct {
	// Author: Username of the commenting account, without the leading @.
	Author string `json:"author"`
	// AvatarURL: Profile picture URL of the commenting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: When the comment was posted, as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Comment id.
	ID string `json:"id"`
	// Likes: Number of likes on the comment.
	Likes *int64 `json:"likes,omitempty"`
	// Text: Comment text.
	Text string `json:"text"`
	// UserID: Instagram user id of the commenting account.
	UserID *string `json:"userId,omitempty"`
	// Verified: Whether the commenting account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramSearchLocationsInput is the request body for Instagram Location Search (instagram.search_locations).
type InstagramSearchLocationsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Place name, address or city to search for.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSearchLocationsData is the data payload for Instagram Location Search (instagram.search_locations).
type InstagramSearchLocationsData struct {
	// Locations: Instagram locations matching the keyword, best match first. Populated whenever the provider has data for the entity.
	Locations []InstagramSearchLocationsLocation `json:"locations"`
}

// InstagramSearchLocationsLocation is a generated object type.
type InstagramSearchLocationsLocation struct {
	// Address: Street address of the place.
	Address *string `json:"address,omitempty"`
	// City: City the place sits in.
	City *string `json:"city,omitempty"`
	// ID: Instagram location id. Pass it to instagram.location_posts as locationId. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Latitude: Latitude in decimal degrees.
	Latitude float64 `json:"latitude"`
	// Longitude: Longitude in decimal degrees.
	Longitude float64 `json:"longitude"`
	// Name: Full place name, usually including city and country. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ShortName: Place name without the city and country suffix.
	ShortName *string `json:"shortName,omitempty"`
}

// InstagramSearchProfilesInput is the request body for Instagram Profile Search (instagram.search_profiles).
type InstagramSearchProfilesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor returned by a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Bio or caption keyword/phrase to search for.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSearchProfilesData is the data payload for Instagram Profile Search (instagram.search_profiles).
type InstagramSearchProfilesData struct {
	// NextCursor: Opaque cursor for the next page of profiles, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Profiles: Populated whenever the provider has data for the entity.
	Profiles []InstagramSearchProfilesProfile `json:"profiles"`
}

// InstagramSearchProfilesProfile is a generated object type.
type InstagramSearchProfilesProfile struct {
	// AvatarURL: Profile picture URL. Null when the serving source does not report it. Populated whenever the provider has data for the entity.
	AvatarURL *string `json:"avatarUrl"`
	// Bio: The account's biography text. Null when the serving source does not report it. Populated whenever the provider has data for the entity.
	Bio *string `json:"bio"`
	// BioLinks: Every link the account publishes in its bio, in the order Instagram returns them. Null when this source does not report them.
	BioLinks []InstagramSearchProfilesProfileBioLink `json:"bioLinks,omitempty"`
	// Category: Instagram's category label for the account (for example "Coffee shop"). Null when the account publishes none or this source does not report it.
	Category *string `json:"category,omitempty"`
	// DisplayName: Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	// ExternalURL: External link the account lists in its bio.
	ExternalURL *string `json:"externalUrl,omitempty"`
	// Followers: Follower count. Null when the serving source does not report it.
	Followers *int64 `json:"followers"`
	// Following: Number of accounts this account follows. Null when the serving source does not report it.
	Following *int64 `json:"following"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Instagram's numeric account id. Null when the serving source does not report it. Populated whenever the provider has data for the entity.
	ID *string `json:"id"`
	// IsBusiness: Whether Instagram flags the account as a business account. Null when this source does not report it.
	IsBusiness *bool `json:"isBusiness,omitempty"`
	// Posts: Total number of posts on the account. Null when the serving source does not report it.
	Posts *int64 `json:"posts"`
	// Private: Whether the account is private. Null when the serving source does not report it.
	Private *bool `json:"private"`
	// URL: Canonical URL of the profile.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the account is verified. Null when the serving source does not report it.
	Verified *bool `json:"verified"`
}

// InstagramSearchProfilesProfileBioLink is a generated object type.
type InstagramSearchProfilesProfileBioLink struct {
	// Title: Display label for the link, empty when the account set none.
	Title *string `json:"title,omitempty"`
	// URL: Destination URL, exactly as the account published it.
	URL string `json:"url"`
}

// InstagramSearchProfilesContactInput is the request body for Instagram Profile Search with Contact (instagram.search_profiles_contact).
type InstagramSearchProfilesContactInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor returned by a previous response.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Most profiles to return on this page, 1 to 12.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Bio or caption keyword/phrase to search for.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSearchProfilesContactData is the data payload for Instagram Profile Search with Contact (instagram.search_profiles_contact).
type InstagramSearchProfilesContactData struct {
	// NextCursor: Opaque cursor for the next page of profiles, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Profiles: Matching public profiles with the contact details each account publishes. Populated whenever the provider has data for the entity.
	Profiles []InstagramSearchProfilesContactProfile `json:"profiles"`
}

// InstagramSearchProfilesContactProfile is a generated object type.
type InstagramSearchProfilesContactProfile struct {
	// AvatarURL: Profile picture URL. Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: Profile bio text. Populated whenever the provider has data for the entity.
	Bio string `json:"bio"`
	// Country: Country the account is based in, from the account's About panel. Absent when Instagram does not show it. Populated whenever the provider has data for the entity.
	Country *string `json:"country,omitempty"`
	// DisplayName: Display name on the profile. Populated whenever the provider has data for the entity.
	DisplayName string `json:"displayName"`
	// Email: Public contact email the account lists. Absent when the account does not publish one. Populated whenever the provider has data for the entity.
	Email *string `json:"email,omitempty"`
	// ExternalURL: External link the account lists in its bio.
	ExternalURL *string `json:"externalUrl,omitempty"`
	// Followers: Follower count, or 0 when Instagram did not report it.
	Followers int64 `json:"followers"`
	// Following: Number of accounts this profile follows.
	Following int64 `json:"following"`
	// Handle: Instagram username, without the @. Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// ID: Instagram account id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Joined: Month and year the account joined Instagram, as shown on its About panel, for example "October 2013". Absent when not shown. Populated whenever the provider has data for the entity.
	Joined *string `json:"joined,omitempty"`
	// Phone: Public contact phone number the account lists, in international format. Absent when the account does not publish one.
	Phone *string `json:"phone,omitempty"`
	// Posts: Number of posts on the profile. Null when the serving source does not report it.
	Posts *int64 `json:"posts"`
	// URL: Canonical URL of the profile.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the account has a verified badge.
	Verified bool `json:"verified"`
}

// InstagramShopAboutInput is the request body for Instagram Shop About (instagram.shop_about).
type InstagramShopAboutInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username of the shop, without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramShopAboutData is the data payload for Instagram Shop About (instagram.shop_about).
type InstagramShopAboutData struct {
	// BusinessAddress: The business address the shop lists.
	BusinessAddress *string `json:"businessAddress,omitempty"`
	// Email: The business email the shop lists.
	Email *string `json:"email,omitempty"`
	// Image: The shop's logo image URL (a signed Instagram CDN link that expires).
	Image *string `json:"image,omitempty"`
	// Name: The business name the shop lists.
	Name *string `json:"name,omitempty"`
	// Phone: The business phone number the shop lists, as written.
	Phone *string `json:"phone,omitempty"`
	// PrivacyPolicyURL: The shop's privacy policy URL.
	PrivacyPolicyURL *string `json:"privacyPolicyUrl,omitempty"`
	// WebsiteURL: The shop's website or checkout URL.
	WebsiteURL *string `json:"websiteUrl,omitempty"`
}

// InstagramSimilarProfilesInput is the request body for Instagram Similar Profiles (instagram.similar_profiles).
type InstagramSimilarProfilesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSimilarProfilesData is the data payload for Instagram Similar Profiles (instagram.similar_profiles).
type InstagramSimilarProfilesData struct {
	// Profiles: Accounts Instagram's website lists as related to the requested profile. Populated whenever the provider has data for the entity.
	Profiles []InstagramSimilarProfilesProfile `json:"profiles"`
}

// InstagramSimilarProfilesProfile is a generated object type.
type InstagramSimilarProfilesProfile struct {
	// AvatarURL: Profile picture URL, as Instagram's CDN serves it.
	AvatarURL string `json:"avatarUrl"`
	// DisplayName: Account display name.
	DisplayName string `json:"displayName"`
	// Private: Whether the account is private. Null when the source does not report it.
	Private *bool `json:"private"`
	// UserID: Instagram's numeric account id, as a string.
	UserID string `json:"userId"`
	// Username: Instagram username without the leading @. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified bool `json:"verified"`
}

// InstagramStoriesFullInput is the request body for Instagram Stories (full) (instagram.stories_full).
type InstagramStoriesFullInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `soundTitle`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a story that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Username: Instagram username or handle without the @.
	Username string `json:"username"`
}

// InstagramStoriesFullData is the data payload for Instagram Stories (full) (instagram.stories_full).
type InstagramStoriesFullData struct {
	// Items: Currently live story records for the requested account, with media, type, dimensions, posting time, and expiry. Populated whenever the provider has data for the entity.
	Items []InstagramStoriesFullItem `json:"items"`
}

// InstagramStoriesFullItem is a generated object type.
type InstagramStoriesFullItem struct {
	// AudioID: Instagram audio id of the sound; pass it to instagram.audio_reels as audioId to list reels using it. Null when the story has no music sticker or this source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AvatarURL: Profile picture URL of the story owner.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Code: Instagram media shortcode. Populated whenever the provider has data for the entity.
	Code *string `json:"code,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the story owner.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Video duration in seconds. Null on a photo story, or when this source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ExpiresUtc: Expiry UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	ExpiresUtc *float64 `json:"expiresUtc,omitempty"`
	// Height: Media pixel height. Populated whenever the provider has data for the entity.
	Height *int64 `json:"height,omitempty"`
	// ID: Story identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Direct URL to the story image (highest resolution). Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// MediaType: Media type: 1 = image, 2 = video. Populated whenever the provider has data for the entity.
	MediaType *int64 `json:"mediaType,omitempty"`
	// PaidPartnership: True when the story is tagged as a paid partnership.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// Private: True when the owner's account is private.
	Private *bool `json:"private,omitempty"`
	// ProductType: Instagram product type of the media, for example story.
	ProductType *string `json:"productType,omitempty"`
	// SoundAuthor: Credited author of the sound. Null when the story has no music sticker or this source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on the story's music sticker. "Original audio" means the creator's own audio rather than a licensed track. Null when the story has no music sticker or this source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// UserID: Instagram user id of the story owner.
	UserID *string `json:"userId,omitempty"`
	// Username: Owner username. Populated whenever the provider has data for the entity.
	Username *string `json:"username,omitempty"`
	// Verified: True when the owner's account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// VideoURL: Direct URL to the story video, when the story is a video. Populated whenever the provider has data for the entity.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Media pixel width. Populated whenever the provider has data for the entity.
	Width *int64 `json:"width,omitempty"`
}

// InstagramStoriesThinInput is the request body for Instagram Stories (basic) (instagram.stories_thin).
type InstagramStoriesThinInput struct {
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
	// Username: Instagram username/handle to fetch currently live stories for (without the @).
	Username string `json:"username"`
}

// InstagramStoriesThinData is the data payload for Instagram Stories (basic) (instagram.stories_thin).
type InstagramStoriesThinData struct {
	// Items: The account's currently live stories, each with its media URL, owner, posting time, and permalink. Populated whenever the provider has data for the entity.
	Items []InstagramStoriesThinItem `json:"items"`
}

// InstagramStoriesThinItem is a generated object type.
type InstagramStoriesThinItem struct {
	// AvatarURL: Profile picture URL of the story owner.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: Posting time (Unix seconds).
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the story owner.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Video duration in seconds. Null on a photo story, or when this source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ID: Story identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// MediaURL: Direct URL to the story image or video. Populated whenever the provider has data for the entity.
	MediaURL *string `json:"mediaUrl,omitempty"`
	// Permalink: Public link to the story. Populated whenever the provider has data for the entity.
	Permalink *string `json:"permalink,omitempty"`
	// Username: Owner username. Populated whenever the provider has data for the entity.
	Username *string `json:"username,omitempty"`
	// Verified: True when the owner's account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramStoryInput is the request body for Instagram Story (instagram.story).
type InstagramStoryInput struct {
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
	// URL: The story's link, such as https://www.instagram.com/stories/nasa/4029751009399397766/, or its numeric id alone. Short share links (instagram.com/s/...) are not accepted and are refused with no charge. A story stays available for 24 hours after it is posted.
	URL string `json:"url"`
}

// InstagramStoryData is the data payload for Instagram Story (instagram.story).
type InstagramStoryData struct {
	// AvatarURL: Profile picture URL of the account that posted the story.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Code: Instagram media shortcode of the story.
	Code *string `json:"code,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DisplayName: Display name of the account that posted the story.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Video length in seconds. Null on an image story.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// ID: Story identifier. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the story image, or of the video's cover frame. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Links: Web links placed on the story. Empty when it carries none.
	Links []string `json:"links,omitempty"`
	// MediaType: Whether the story is an image or a video. Populated whenever the provider has data for the entity.
	MediaType *string `json:"mediaType,omitempty"`
	// Mentions: Usernames of the accounts tagged with a mention sticker on the story, without the leading @. Empty when it tags none.
	Mentions []string `json:"mentions,omitempty"`
	// Private: True when the posting account is private.
	Private *bool `json:"private,omitempty"`
	// ProductType: Instagram's product type for the media, "story" for a story.
	ProductType *string `json:"productType,omitempty"`
	// Stickers: Interactive stickers placed on the story. Empty when it carries none.
	Stickers []InstagramStorySticker `json:"stickers,omitempty"`
	// UserID: Numeric id of the account that posted the story.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted the story. Populated whenever the provider has data for the entity.
	Username *string `json:"username,omitempty"`
	// Verified: True when the posting account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// VideoURL: Direct URL to the story video. Null on an image story.
	VideoURL *string `json:"videoUrl,omitempty"`
}

// InstagramStorySticker is a generated object type.
type InstagramStorySticker struct {
	// ID: Sticker identifier.
	ID *string `json:"id,omitempty"`
	// LinkTitle: Text shown on a link sticker.
	LinkTitle *string `json:"linkTitle,omitempty"`
	// LinkURL: Destination of a link sticker.
	LinkURL *string `json:"linkUrl,omitempty"`
	// Type: Sticker kind as Instagram names it.
	Type *string `json:"type,omitempty"`
}

// InstagramSuggestedProfilesInput is the request body for Instagram Suggested Profiles (instagram.suggested_profiles).
type InstagramSuggestedProfilesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramSuggestedProfilesData is the data payload for Instagram Suggested Profiles (instagram.suggested_profiles).
type InstagramSuggestedProfilesData struct {
	// Profiles: Accounts Instagram suggests as similar to the requested profile. Populated whenever the provider has data for the entity.
	Profiles []InstagramSuggestedProfilesProfile `json:"profiles"`
}

// InstagramSuggestedProfilesProfile is a generated object type.
type InstagramSuggestedProfilesProfile struct {
	// AvatarURL: Profile picture URL, as Instagram's CDN serves it.
	AvatarURL string `json:"avatarUrl"`
	// DisplayName: Account display name.
	DisplayName string `json:"displayName"`
	// Private: Whether the account is private. Null when the source does not report it.
	Private *bool `json:"private"`
	// UserID: Instagram's numeric account id, as a string.
	UserID string `json:"userId"`
	// Username: Instagram username without the leading @. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified bool `json:"verified"`
}

// InstagramTaggedPostsInput is the request body for Instagram Tagged Posts (instagram.tagged_posts).
type InstagramTaggedPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `reshares`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramTaggedPostsData is the data payload for Instagram Tagged Posts (instagram.tagged_posts).
type InstagramTaggedPostsData struct {
	// NextCursor: Opaque cursor for the next page of tagged posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Posts that tag the requested account, newest first. Populated whenever the provider has data for the entity.
	Posts []InstagramTaggedPostsPost `json:"posts"`
	// TotalCount: Total number of posts the account is tagged in, as Instagram counts them. Null when the serving source does not report it.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// InstagramTaggedPostsPost is a generated object type.
type InstagramTaggedPostsPost struct {
	// AudioID: Instagram audio id of the post's sound, licensed track or original audio, the audioId instagram.audio_reels takes to list other reels using it. Absent when the post has no sound. Null when the serving source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// Author: Username of the account that posted and applied the tag, without the @ prefix. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AvatarURL: URL of the posting account's profile avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: The post's caption text. Empty when the post has none. Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// CaptionLanguage: Language Instagram detected for the caption, as a code such as en. Absent when Instagram detected none. Null when the serving source does not report it.
	CaptionLanguage *string `json:"captionLanguage,omitempty"`
	// CarouselCount: Number of slides, present on carousel posts only. Null when the serving source does not report it.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Comments: Number of comments on the post.
	Comments int64 `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts. Null when the serving source does not report it.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the posting account. Null when the serving source does not report it.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Video length in seconds, present on video posts and reels only.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FacebookLikes: Likes of the post on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the post on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: The post's numeric Instagram media ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Likes: Number of likes on the post. Null when the source does not report it, including when the owner hides like counts.
	Likes *int64 `json:"likes"`
	// LocationAddress: Street address of the place the post is tagged at, as Instagram lists it. Absent when the place lists none. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationCity: City of the place the post is tagged at, as Instagram lists it. Absent when the place lists none. Null when the serving source does not report it.
	LocationCity *string `json:"locationCity,omitempty"`
	// LocationID: Instagram location id the post is tagged at. Absent when the post has no location. Null when the serving source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Photo, video, and GIF attachments on the post, one per carousel slide. Null when the serving source does not report it.
	Media []InstagramTaggedPostsPostMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when the serving source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reposts: Number of times the post has been reposted to other accounts' profiles. Null when the serving source does not report it.
	Reposts *int64 `json:"reposts,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when the serving source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// Saves: Number of times the post has been saved. Null when the serving source does not report it.
	Saves *int64 `json:"saves,omitempty"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on a reel or a post with music. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// Sponsors: Brand accounts the post names as its paid-partnership sponsors. Empty when it names none. Null when the serving source does not report it.
	Sponsors []InstagramTaggedPostsPostSponsor `json:"sponsors,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when the serving source does not report it.
	TaggedUsers []InstagramTaggedPostsPostTaggedUser `json:"taggedUsers,omitempty"`
	// URL: Canonical URL of the post, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Verified: True when the posting account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// Views: Instagram's own play count for the post, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews. Absent when the serving source does not report one.
	Views *int64 `json:"views,omitempty"`
}

// InstagramTaggedPostsPostMedia is a generated object type.
type InstagramTaggedPostsPostMedia struct {
	// DurationSeconds: Video duration of this item in seconds. Absent on photos, or when the serving source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// InstagramTaggedPostsPostSponsor is a generated object type.
type InstagramTaggedPostsPostSponsor struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramTaggedPostsPostTaggedUser is a generated object type.
type InstagramTaggedPostsPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramTrendingReelsInput is the request body for Instagram Trending Reels (instagram.trending_reels).
type InstagramTrendingReelsInput struct {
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
}

// InstagramTrendingReelsData is the data payload for Instagram Trending Reels (instagram.trending_reels).
type InstagramTrendingReelsData struct {
	// Reels: Populated whenever the provider has data for the entity.
	Reels []InstagramTrendingReelsReel `json:"reels"`
}

// InstagramTrendingReelsReel is a generated object type.
type InstagramTrendingReelsReel struct {
	// AvatarURL: Profile picture URL of the author.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	Caption   string  `json:"caption"`
	Comments  int64   `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Handle: Populated whenever the provider has data for the entity.
	Handle string `json:"handle"`
	// HasAudio: True when the reel carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// Height: Original pixel height of the media.
	Height *int64 `json:"height,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Thumbnail image URL for the reel.
	Image *string `json:"image,omitempty"`
	Likes int64   `json:"likes"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @.
	Mentions []string `json:"mentions,omitempty"`
	// Private: True when the author's account is private.
	Private *bool `json:"private,omitempty"`
	// Shortcode: Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// UserID: Instagram user id of the author.
	UserID *string `json:"userId,omitempty"`
	// Verified: True when the author's account carries a verified badge.
	Verified *bool `json:"verified,omitempty"`
	// VideoURL: Direct URL to the reel video.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Original pixel width of the media.
	Width *int64 `json:"width,omitempty"`
}

// InstagramUserHighlightsInput is the request body for Instagram User Highlights (instagram.user_highlights).
type InstagramUserHighlightsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `mediaCount`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a highlight that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Instagram numeric user id (optional, faster than handle).
	UserID *string `json:"userId,omitempty"`
}

// InstagramUserHighlightsData is the data payload for Instagram User Highlights (instagram.user_highlights).
type InstagramUserHighlightsData struct {
	// Highlights: Populated whenever the provider has data for the entity.
	Highlights []InstagramUserHighlightsHighlight `json:"highlights"`
}

// InstagramUserHighlightsHighlight is a generated object type.
type InstagramUserHighlightsHighlight struct {
	// AvatarURL: Profile picture URL of the account that owns the highlight.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CoverURL: Populated whenever the provider has data for the entity.
	CoverURL string `json:"coverUrl"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null when this source does not report it.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// MediaCount: Number of media items in the highlight. Null when this source does not report it.
	MediaCount *int64 `json:"mediaCount,omitempty"`
	// OwnerHandle: Populated whenever the provider has data for the entity.
	OwnerHandle string `json:"ownerHandle"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UserID: Instagram user id of the account that owns the highlight.
	UserID *string `json:"userId,omitempty"`
}

// InstagramUserPostsInput is the request body for Instagram User Posts (instagram.user_posts).
type InstagramUserPostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Instagram username without the leading @.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `locationName`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramUserPostsData is the data payload for Instagram User Posts (instagram.user_posts).
type InstagramUserPostsData struct {
	// NextCursor: Opaque cursor for the next page of posts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Populated whenever the provider has data for the entity.
	Posts []InstagramUserPostsPost `json:"posts"`
}

// InstagramUserPostsPost is a generated object type.
type InstagramUserPostsPost struct {
	// AudioID: Instagram audio id of the post's sound, licensed track or original audio, the audioId instagram.audio_reels takes to list other reels using it. Absent when the post has no sound. Null when the serving source does not report it.
	AudioID *string `json:"audioId,omitempty"`
	// AvatarURL: Profile picture URL of the posting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// CarouselCount: Number of slides, present on carousel posts only. Null when the serving source does not report it.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Coauthors: Accounts listed as coauthors of the post. Null when the serving source does not report it.
	Coauthors []InstagramUserPostsPostCoauthor `json:"coauthors,omitempty"`
	Comments  int64                            `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts. Null when the serving source does not report it.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the posting account.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Video duration in seconds. Absent on photo posts.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FacebookLikes: Likes of the post on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the post on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Instagram media id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether the post is pinned to the top of a profile grid. On a collaboration post this can be true because a coauthor pinned it to their own profile. Null when the serving source does not report it.
	IsPinned *bool `json:"isPinned,omitempty"`
	Likes    int64 `json:"likes"`
	// LocationAddress: Street address of the place the post is tagged at, as Instagram lists it. Absent when the place lists none. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationID: Instagram location id the post is tagged at. Absent when the post has no location. Null when the serving source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []InstagramUserPostsPostMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when the serving source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when the serving source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on a reel or a post with music. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when the serving source does not report it.
	TaggedUsers []InstagramUserPostsPostTaggedUser `json:"taggedUsers,omitempty"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// UserID: Instagram user id of the posting account. Null when the serving source does not report it.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted. A profile feed includes collaborator posts, so this is not always the requested handle. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified bool `json:"verified"`
	// Views: Instagram's own play count for the post, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews. Present on video posts and reels only.
	Views *int64 `json:"views,omitempty"`
}

// InstagramUserPostsPostCoauthor is a generated object type.
type InstagramUserPostsPostCoauthor struct {
	// AvatarURL: Profile picture URL of the coauthor account. Absent when the serving source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramUserPostsPostMedia is a generated object type.
type InstagramUserPostsPostMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// InstagramUserPostsPostTaggedUser is a generated object type.
type InstagramUserPostsPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramUserReelsInput is the request body for Instagram User Reels (instagram.user_reels).
type InstagramUserReelsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor (max_id) from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Instagram handle.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `soundTitle`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a reel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Instagram user id (faster than handle when known).
	UserID *string `json:"userId,omitempty"`
}

// InstagramUserReelsData is the data payload for Instagram User Reels (instagram.user_reels).
type InstagramUserReelsData struct {
	// NextCursor: Opaque cursor for the next page of reels, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Reels: Populated whenever the provider has data for the entity.
	Reels []InstagramUserReelsReel `json:"reels"`
}

// InstagramUserReelsReel is a generated object type.
type InstagramUserReelsReel struct {
	// AvatarURL: Profile picture URL of the posting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// Coauthors: Accounts listed as coauthors of the post. Null when the serving source does not report it.
	Coauthors []InstagramUserReelsReelCoauthor `json:"coauthors,omitempty"`
	Comments  int64                            `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts. Null when the serving source does not report it.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the posting account.
	DisplayName *string `json:"displayName,omitempty"`
	// DisplayedViews: The view count Instagram's app shows on the reels tab, which can be much smaller than views. Null when the serving source does not report it; none of AnyAPI's own sources do.
	DisplayedViews *int64 `json:"displayedViews,omitempty"`
	// DurationSeconds: Reel duration in seconds. Null when the serving source does not report it.
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	// FacebookLikes: Likes of the reel on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the reel on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Instagram media id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether the post is pinned to the top of a profile grid. On a collaboration post this can be true because a coauthor pinned it to their own profile. Null when the serving source does not report it.
	IsPinned *bool `json:"isPinned,omitempty"`
	Likes    int64 `json:"likes"`
	// LocationAddress: Street address of the place the post is tagged at, as Instagram lists it. Absent when the place lists none. Null when the serving source does not report it.
	LocationAddress *string `json:"locationAddress,omitempty"`
	// LocationID: Instagram location id the post is tagged at. Absent when the post has no location. Null when the serving source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []InstagramUserReelsReelMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when the serving source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reposts: Number of times the post has been reposted to other accounts' profiles. Null when the serving source does not report it.
	Reposts *int64 `json:"reposts,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when the serving source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// Saves: Number of times the post has been saved. Null when the serving source does not report it.
	Saves *int64 `json:"saves,omitempty"`
	// Shortcode: Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on a reel or a post with music. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when the serving source does not report it.
	TaggedUsers []InstagramUserReelsReelTaggedUser `json:"taggedUsers,omitempty"`
	// UserID: Instagram user id of the posting account.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted the reel. A reels tab includes collaborator reels, so this is not always the requested handle. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified bool `json:"verified"`
	// Views: Instagram's own play count for the reel, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; displayedViews holds that figure when the serving source reports it.
	Views int64 `json:"views"`
}

// InstagramUserReelsReelCoauthor is a generated object type.
type InstagramUserReelsReelCoauthor struct {
	// AvatarURL: Profile picture URL of the coauthor account. Absent when the serving source does not report it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramUserReelsReelMedia is a generated object type.
type InstagramUserReelsReelMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// InstagramUserReelsReelTaggedUser is a generated object type.
type InstagramUserReelsReelTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramUserReelsLoggedInInput is the request body for Instagram User Reels (Logged In) (instagram.user_reels_logged_in).
type InstagramUserReelsLoggedInInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor (max_id) from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// Handle: Instagram handle.
	Handle *string `json:"handle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `facebookLikes`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a reel that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Instagram user id (faster than handle when known).
	UserID *string `json:"userId,omitempty"`
}

// InstagramUserReelsLoggedInData is the data payload for Instagram User Reels (Logged In) (instagram.user_reels_logged_in).
type InstagramUserReelsLoggedInData struct {
	// NextCursor: Opaque cursor for the next page of reels, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Reels: Populated whenever the provider has data for the entity.
	Reels []InstagramUserReelsLoggedInReel `json:"reels"`
}

// InstagramUserReelsLoggedInReel is a generated object type.
type InstagramUserReelsLoggedInReel struct {
	// AvatarURL: Profile picture URL of the posting account.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// CaptionsURL: Signed link to the reel's auto-generated caption track (SRT). Null when the reel has no caption track.
	CaptionsURL *string `json:"captionsUrl,omitempty"`
	// Coauthors: Accounts listed as coauthors of the post. Null when the serving source does not report it.
	Coauthors []InstagramUserReelsLoggedInReelCoauthor `json:"coauthors,omitempty"`
	// Comments: Instagram comments, excluding Facebook comments of a cross-posted reel.
	Comments int64 `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts. Null when the serving source does not report it.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DisplayName: Display name of the posting account.
	DisplayName *string `json:"displayName,omitempty"`
	// DurationSeconds: Reel duration in seconds.
	DurationSeconds float64 `json:"durationSeconds"`
	// FacebookComments: Comments on the reel on Facebook when it is cross-posted there. Null when the reel is not cross-posted to Facebook.
	FacebookComments *int64 `json:"facebookComments,omitempty"`
	// FacebookLikes: Likes of the reel on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when the reel is not cross-posted to Facebook.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the reel on Facebook when it is cross-posted there. Null when the reel is not cross-posted to Facebook.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// ID: Instagram media id. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// IsPinned: Whether the post is pinned to the top of a profile grid. On a collaboration post this can be true because a coauthor pinned it to their own profile. Null when the serving source does not report it.
	IsPinned *bool `json:"isPinned,omitempty"`
	// Likes: Instagram likes, excluding Facebook likes of a cross-posted reel.
	Likes int64 `json:"likes"`
	// LocationID: Instagram location id the post is tagged at. Absent when the post has no location. Null when the serving source does not report it.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees. Null when the serving source does not report it.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at. Null when the serving source does not report it.
	LocationName *string `json:"locationName,omitempty"`
	// Media: Photo, video, and GIF attachments on the post. Empty when the post has none.
	Media []InstagramUserReelsLoggedInReelMedia `json:"media,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership. Null when the serving source does not report it.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container. Null when the serving source does not report it.
	ProductType *string `json:"productType,omitempty"`
	// Reposts: Number of times the reel has been reposted to other accounts' profiles, as Instagram reports it to a logged-in viewer. Null when the serving source does not report it.
	Reposts *int64 `json:"reposts,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it. Null when the serving source does not report it.
	Reshares *int64 `json:"reshares,omitempty"`
	// Saves: Number of times the reel has been saved, as Instagram reports it to a logged-in viewer. Null when the serving source does not report it.
	Saves *int64 `json:"saves,omitempty"`
	// SharedToFacebook: True when the reel is cross-posted to Facebook and Instagram reports its Facebook figures. Null when the serving source does not report it.
	SharedToFacebook *bool `json:"sharedToFacebook,omitempty"`
	// Shortcode: Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound. Null when the serving source does not report it.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound on a reel or a post with music. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound. Null when the serving source does not report it.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media. Null when the serving source does not report it.
	TaggedUsers []InstagramUserReelsLoggedInReelTaggedUser `json:"taggedUsers,omitempty"`
	// UserID: Instagram user id of the posting account.
	UserID *string `json:"userId,omitempty"`
	// Username: Username of the account that posted the reel. A reels tab includes collaborator reels, so this is not always the requested handle. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified bool `json:"verified"`
	// Views: Instagram's own play count for the reel, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews.
	Views int64 `json:"views"`
}

// InstagramUserReelsLoggedInReelCoauthor is a generated object type.
type InstagramUserReelsLoggedInReelCoauthor struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramUserReelsLoggedInReelMedia is a generated object type.
type InstagramUserReelsLoggedInReelMedia struct {
	// Height: Pixel height of the media item, when the lane reports it.
	Height *int64 `json:"height,omitempty"`
	// Type: One of photo, video, or gif.
	Type string `json:"type"`
	// URL: Image URL. For a video or GIF this is the poster/thumbnail frame.
	URL string `json:"url"`
	// VideoURL: Playable video file URL. Present only for video and gif items.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Width: Pixel width of the media item, when the lane reports it.
	Width *int64 `json:"width,omitempty"`
}

// InstagramUserReelsLoggedInReelTaggedUser is a generated object type.
type InstagramUserReelsLoggedInReelTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramUserRepostsInput is the request body for Instagram User Reposts (instagram.user_reposts).
type InstagramUserRepostsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `facebookLikes`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a post that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// UserID: Instagram's numeric account id, as returned by instagram.profile.
	UserID string `json:"userId"`
}

// InstagramUserRepostsData is the data payload for Instagram User Reposts (instagram.user_reposts).
type InstagramUserRepostsData struct {
	// NextCursor: Opaque cursor for the next page of reposts, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Posts: Posts the account has reposted to its feed, newest first. Populated whenever the provider has data for the entity.
	Posts []InstagramUserRepostsPost `json:"posts"`
}

// InstagramUserRepostsPost is a generated object type.
type InstagramUserRepostsPost struct {
	// AltText: Instagram's generated accessibility description of the media.
	AltText *string `json:"altText,omitempty"`
	// AudioID: Instagram audio id of the sound; pass it to instagram.audio_reels as audioId to list reels that use it. Absent when the post has no sound.
	AudioID *string `json:"audioId,omitempty"`
	// Author: Username of the account that posted it, without the leading @. Populated whenever the provider has data for the entity.
	Author string `json:"author"`
	// AuthorID: The author's numeric Instagram account id, as a string.
	AuthorID *string `json:"authorId,omitempty"`
	// AuthorName: The author's display name.
	AuthorName *string `json:"authorName,omitempty"`
	// AuthorPrivate: Whether the author's account is private.
	AuthorPrivate *bool `json:"authorPrivate,omitempty"`
	// AuthorVerified: Whether the author carries Instagram's verified badge.
	AuthorVerified *bool `json:"authorVerified,omitempty"`
	// AvatarURL: Author's profile picture URL, as Instagram's CDN serves it.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// Caption: Post caption text.
	Caption string `json:"caption"`
	// CaptionEdited: Whether the caption has been edited since posting.
	CaptionEdited *bool `json:"captionEdited,omitempty"`
	// CarouselCount: Number of slides, present on carousel posts only.
	CarouselCount *int64 `json:"carouselCount,omitempty"`
	// Coauthors: Accounts listed as coauthors of the post.
	Coauthors []InstagramUserRepostsPostCoauthor `json:"coauthors,omitempty"`
	// Comments: Number of comments on the post.
	Comments int64 `json:"comments"`
	// CountsHidden: Whether the author has hidden the like and view counts.
	CountsHidden *bool `json:"countsHidden,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// FacebookLikes: Likes of the post on Facebook when it is cross-posted there, as the serving source reports them; a large count may be capped rather than exact. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookLikes *int64 `json:"facebookLikes,omitempty"`
	// FacebookViews: Plays of the post on Facebook when it is cross-posted there. Null when it is not cross-posted to Facebook or the serving source does not report it.
	FacebookViews *int64 `json:"facebookViews,omitempty"`
	// HasAudio: Whether the video carries an audio track.
	HasAudio *bool `json:"hasAudio,omitempty"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// Height: Media height in pixels.
	Height *int64 `json:"height,omitempty"`
	// ID: The post's numeric Instagram media ID, as a string. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: Post image or video thumbnail URL, as Instagram's CDN serves it. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Likes: Number of likes on the post.
	Likes int64 `json:"likes"`
	// LocationID: Instagram location id the post is tagged at.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at.
	LocationName *string `json:"locationName,omitempty"`
	// MediaType: What the post is: photo, video or carousel.
	MediaType *string `json:"mediaType,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: Whether the post is tagged as a paid partnership.
	PaidPartnership *bool `json:"paidPartnership,omitempty"`
	// ProductType: Instagram's own surface label for the post, such as feed, clips or carousel_container.
	ProductType *string `json:"productType,omitempty"`
	// Reshares: Number of times the post has been reshared, when Instagram reports it.
	Reshares *int64 `json:"reshares,omitempty"`
	// Shortcode: The post's short code, the segment Instagram puts in its URL.
	Shortcode *string `json:"shortcode,omitempty"`
	// SoundAuthor: Credited artist of a licensed track, or the username of the account whose original audio it is. Absent when the post has no sound.
	SoundAuthor *string `json:"soundAuthor,omitempty"`
	// SoundTitle: Name of the sound. "Original audio" means the creator's own audio rather than a licensed track. Absent when the post has no sound.
	SoundTitle *string `json:"soundTitle,omitempty"`
	// TaggedUsers: Accounts tagged in the media.
	TaggedUsers []InstagramUserRepostsPostTaggedUser `json:"taggedUsers,omitempty"`
	// URL: Canonical URL of the post. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// VideoDurationSeconds: Video length in seconds, present on video posts and reels only.
	VideoDurationSeconds *float64 `json:"videoDurationSeconds,omitempty"`
	// VideoURL: Direct video file URL, present on video posts and reels only.
	VideoURL *string `json:"videoUrl,omitempty"`
	// Views: Instagram's own play count for the post, without the Facebook plays of a cross-posted reel. This is not the view count Instagram's app shows, which can be much smaller; instagram.post returns that figure as displayedViews. Present on video posts and reels only.
	Views *int64 `json:"views,omitempty"`
	// Width: Media width in pixels.
	Width *int64 `json:"width,omitempty"`
}

// InstagramUserRepostsPostCoauthor is a generated object type.
type InstagramUserRepostsPostCoauthor struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
	// Verified: Whether the account carries Instagram's verified badge.
	Verified *bool `json:"verified,omitempty"`
}

// InstagramUserRepostsPostTaggedUser is a generated object type.
type InstagramUserRepostsPostTaggedUser struct {
	// DisplayName: Account display name.
	DisplayName *string `json:"displayName,omitempty"`
	// UserID: Instagram's numeric account id, as a string.
	UserID *string `json:"userId,omitempty"`
	// Username: Instagram username without the leading @.
	Username string `json:"username"`
}

// InstagramWebReelsSearchInput is the request body for Instagram Reels Web Search (instagram.web_reels_search).
type InstagramWebReelsSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// DatePosted: Recency hint, not a hard filter. Reel discovery runs on top of Google search, so this window narrows Google's index by when it discovered or last crawled the reel, which is not the same as when the reel was published to Instagram. Returned reels can have a createdUtc outside the requested window, and the narrowest window, last-week, often returns older reels or no results. Check createdUtc yourself if you need exact publication-time precision.
	DatePosted *string `json:"datePosted,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based results page of about 10 reels. Results are what a web search index has crawled, not Instagram's live ranking, and paging tops out around 110 reels per query (11 pages of 10).
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search keyword (e.g. "crossfit").
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// InstagramWebReelsSearchData is the data payload for Instagram Reels Web Search (instagram.web_reels_search).
type InstagramWebReelsSearchData struct {
	// Reels: Reels matching the search. Populated whenever the provider has data for the entity.
	Reels []InstagramWebReelsSearchReel `json:"reels"`
}

// InstagramWebReelsSearchReel is a generated object type.
type InstagramWebReelsSearchReel struct {
	// Caption: Reel caption text. Populated whenever the provider has data for the entity.
	Caption string `json:"caption"`
	// Comments: Number of comments on the reel.
	Comments int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc float64 `json:"createdUtc"`
	// DurationSeconds: Reel duration in seconds. Null when the source does not report it.
	DurationSeconds *float64 `json:"durationSeconds"`
	// Hashtags: Hashtags carried in the caption, each including its leading #. Populated whenever the provider has data for the entity.
	Hashtags []string `json:"hashtags,omitempty"`
	// Likes: Number of likes on the reel.
	Likes int64 `json:"likes"`
	// LocationID: Instagram location id the post is tagged at.
	LocationID *string `json:"locationId,omitempty"`
	// LocationLat: Latitude of the tagged location, in decimal degrees.
	LocationLat *float64 `json:"locationLat,omitempty"`
	// LocationLng: Longitude of the tagged location, in decimal degrees.
	LocationLng *float64 `json:"locationLng,omitempty"`
	// LocationName: Name of the location the post is tagged at.
	LocationName *string `json:"locationName,omitempty"`
	// Mentions: Accounts @mentioned in the caption, each including its leading @. Populated whenever the provider has data for the entity.
	Mentions []string `json:"mentions,omitempty"`
	// PaidPartnership: True when the reel is a paid partnership. Null when this source does not report it.
	PaidPartnership *bool `json:"paidPartnership"`
	// ProductType: Instagram's own surface label for the reel, such as clips.
	ProductType *string `json:"productType,omitempty"`
	// Shortcode: Instagram media shortcode. Populated whenever the provider has data for the entity.
	Shortcode string `json:"shortcode"`
	// Thumbnail: URL of the reel thumbnail image. Populated whenever the provider has data for the entity.
	Thumbnail string `json:"thumbnail"`
	// URL: Canonical URL of the reel. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Username of the account that posted the reel. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Verified: True when the posting account is verified.
	Verified bool `json:"verified"`
}

// InstagramNamespace exposes typed methods for the instagram platform.
type InstagramNamespace struct {
	client *Client
}

// AccountAbout calls Instagram About This Account (slug "instagram.account_about").
//
// Get what Instagram's About this account page shows for a handle: when the account joined, the country it is based in, how many times it changed its username, and whether it is verified.
func (n *InstagramNamespace) AccountAbout(ctx context.Context, input InstagramAccountAboutInput, opts ...RequestOption) (*RunResult[InstagramAccountAboutData], error) {
	return runTyped[InstagramAccountAboutData](ctx, n.client, "instagram.account_about", input, opts...)
}

// AudioReels calls Instagram Reels by Audio (slug "instagram.audio_reels").
//
// List Instagram reels that use a given audio track by audio id.
func (n *InstagramNamespace) AudioReels(ctx context.Context, input InstagramAudioReelsInput, opts ...RequestOption) (*RunResult[InstagramAudioReelsData], error) {
	return runTyped[InstagramAudioReelsData](ctx, n.client, "instagram.audio_reels", input, opts...)
}

// IterAudioReels iterates items across pages for Instagram Reels by Audio (slug "instagram.audio_reels").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List Instagram reels that use a given audio track by audio id.
func (n *InstagramNamespace) IterAudioReels(ctx context.Context, input InstagramAudioReelsInput, opts ...RequestOption) *Paginator[InstagramAudioReelsReel, InstagramAudioReelsData] {
	return newPaginator[InstagramAudioReelsReel, InstagramAudioReelsData](n.client, "instagram.audio_reels", input, "reels", "nextCursor", opts...)
}

// BasicProfile calls Instagram Basic Profile (slug "instagram.basic_profile").
//
// Fetch an Instagram account's core public profile fields (followers, posts, bio, verification) by user id.
func (n *InstagramNamespace) BasicProfile(ctx context.Context, input InstagramBasicProfileInput, opts ...RequestOption) (*RunResult[InstagramBasicProfileData], error) {
	return runTyped[InstagramBasicProfileData](ctx, n.client, "instagram.basic_profile", input, opts...)
}

// CommentLikers calls Instagram Comment Likers (slug "instagram.comment_likers").
//
// List the accounts that liked an Instagram comment, one page of up to 50 likers per call with cursor pagination, with each liker's handle, display name, verified and private flags and avatar.
func (n *InstagramNamespace) CommentLikers(ctx context.Context, input InstagramCommentLikersInput, opts ...RequestOption) (*RunResult[InstagramCommentLikersData], error) {
	return runTyped[InstagramCommentLikersData](ctx, n.client, "instagram.comment_likers", input, opts...)
}

// IterCommentLikers iterates items across pages for Instagram Comment Likers (slug "instagram.comment_likers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the accounts that liked an Instagram comment, one page of up to 50 likers per call with cursor pagination, with each liker's handle, display name, verified and private flags and avatar.
func (n *InstagramNamespace) IterCommentLikers(ctx context.Context, input InstagramCommentLikersInput, opts ...RequestOption) *Paginator[InstagramCommentLikersLiker, InstagramCommentLikersData] {
	return newPaginator[InstagramCommentLikersLiker, InstagramCommentLikersData](n.client, "instagram.comment_likers", input, "likers", "nextCursor", opts...)
}

// CommentReplies calls Instagram Comment Replies (slug "instagram.comment_replies").
//
// List the replies to an Instagram comment with cursor pagination (text, author, likes).
func (n *InstagramNamespace) CommentReplies(ctx context.Context, input InstagramCommentRepliesInput, opts ...RequestOption) (*RunResult[InstagramCommentRepliesData], error) {
	return runTyped[InstagramCommentRepliesData](ctx, n.client, "instagram.comment_replies", input, opts...)
}

// IterCommentReplies iterates items across pages for Instagram Comment Replies (slug "instagram.comment_replies").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the replies to an Instagram comment with cursor pagination (text, author, likes).
func (n *InstagramNamespace) IterCommentReplies(ctx context.Context, input InstagramCommentRepliesInput, opts ...RequestOption) *Paginator[InstagramCommentRepliesComment, InstagramCommentRepliesData] {
	return newPaginator[InstagramCommentRepliesComment, InstagramCommentRepliesData](n.client, "instagram.comment_replies", input, "comments", "nextCursor", opts...)
}

// Embed calls Instagram Profile Embed (slug "instagram.embed").
//
// Fetch the public embed HTML for an Instagram profile by handle.
func (n *InstagramNamespace) Embed(ctx context.Context, input InstagramEmbedInput, opts ...RequestOption) (*RunResult[InstagramEmbedData], error) {
	return runTyped[InstagramEmbedData](ctx, n.client, "instagram.embed", input, opts...)
}

// FindHashtags calls Instagram Hashtag Finder (slug "instagram.find_hashtags").
//
// Find Instagram hashtags by keyword: get the matching tags, usually around 55 per search, each with its name, link, post count, and tag id. To list the posts under a hashtag you already know, use instagram.search_hashtag.
func (n *InstagramNamespace) FindHashtags(ctx context.Context, input InstagramFindHashtagsInput, opts ...RequestOption) (*RunResult[InstagramFindHashtagsData], error) {
	return runTyped[InstagramFindHashtagsData](ctx, n.client, "instagram.find_hashtags", input, opts...)
}

// Followers calls Instagram Followers (slug "instagram.followers").
//
// List about the first 50 followers of any public Instagram account by username: follower usernames, names, and profile details. Set fullCoverage for more per page (about 80 to 100 in tests), billed per page at a higher price. Instagram caps follower lists, so this never returns the whole list.
func (n *InstagramNamespace) Followers(ctx context.Context, input InstagramFollowersInput, opts ...RequestOption) (*RunResult[InstagramFollowersData], error) {
	return runTyped[InstagramFollowersData](ctx, n.client, "instagram.followers", input, opts...)
}

// IterFollowers iterates items across pages for Instagram Followers (slug "instagram.followers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List about the first 50 followers of any public Instagram account by username: follower usernames, names, and profile details. Set fullCoverage for more per page (about 80 to 100 in tests), billed per page at a higher price. Instagram caps follower lists, so this never returns the whole list.
func (n *InstagramNamespace) IterFollowers(ctx context.Context, input InstagramFollowersInput, opts ...RequestOption) *Paginator[InstagramFollowersItem, InstagramFollowersData] {
	return newPaginator[InstagramFollowersItem, InstagramFollowersData](n.client, "instagram.followers", input, "items", "nextCursor", opts...)
}

// Following calls Instagram Following (slug "instagram.following").
//
// List about the first 50 accounts a public Instagram user follows: usernames, names, and profile details. Instagram caps these lists, so this returns one page, not the whole list.
func (n *InstagramNamespace) Following(ctx context.Context, input InstagramFollowingInput, opts ...RequestOption) (*RunResult[InstagramFollowingData], error) {
	return runTyped[InstagramFollowingData](ctx, n.client, "instagram.following", input, opts...)
}

// IterFollowing iterates items across pages for Instagram Following (slug "instagram.following").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List about the first 50 accounts a public Instagram user follows: usernames, names, and profile details. Instagram caps these lists, so this returns one page, not the whole list.
func (n *InstagramNamespace) IterFollowing(ctx context.Context, input InstagramFollowingInput, opts ...RequestOption) *Paginator[InstagramFollowingItem, InstagramFollowingData] {
	return newPaginator[InstagramFollowingItem, InstagramFollowingData](n.client, "instagram.following", input, "items", "nextCursor", opts...)
}

// HashtagAnalytics calls Instagram Hashtag Analytics (slug "instagram.hashtag_analytics").
//
// Get the total post count for any Instagram hashtag.
func (n *InstagramNamespace) HashtagAnalytics(ctx context.Context, input InstagramHashtagAnalyticsInput, opts ...RequestOption) (*RunResult[InstagramHashtagAnalyticsData], error) {
	return runTyped[InstagramHashtagAnalyticsData](ctx, n.client, "instagram.hashtag_analytics", input, opts...)
}

// HashtagRecentPosts calls Instagram Hashtag Recent Posts (slug "instagram.hashtag_recent_posts").
//
// Instagram posts published under a hashtag, newest first, read from its live chronological feed rather than a web search index. Built for monitoring: results arrive within a couple of minutes of posting, so engagement counts are usually still zero and reels do not appear (Instagram keeps those on a separate tab). For engagement-ranked results use instagram.hashtag_top_posts; for older relevance-ranked results use instagram.search_hashtag.
func (n *InstagramNamespace) HashtagRecentPosts(ctx context.Context, input InstagramHashtagRecentPostsInput, opts ...RequestOption) (*RunResult[InstagramHashtagRecentPostsData], error) {
	return runTyped[InstagramHashtagRecentPostsData](ctx, n.client, "instagram.hashtag_recent_posts", input, opts...)
}

// IterHashtagRecentPosts iterates items across pages for Instagram Hashtag Recent Posts (slug "instagram.hashtag_recent_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Instagram posts published under a hashtag, newest first, read from its live chronological feed rather than a web search index. Built for monitoring: results arrive within a couple of minutes of posting, so engagement counts are usually still zero and reels do not appear (Instagram keeps those on a separate tab). For engagement-ranked results use instagram.hashtag_top_posts; for older relevance-ranked results use instagram.search_hashtag.
func (n *InstagramNamespace) IterHashtagRecentPosts(ctx context.Context, input InstagramHashtagRecentPostsInput, opts ...RequestOption) *Paginator[InstagramHashtagRecentPostsPost, InstagramHashtagRecentPostsData] {
	return newPaginator[InstagramHashtagRecentPostsPost, InstagramHashtagRecentPostsData](n.client, "instagram.hashtag_recent_posts", input, "posts", "nextCursor", opts...)
}

// HashtagTopPosts calls Instagram Hashtag Top Posts (slug "instagram.hashtag_top_posts").
//
// Instagram's own top-ranked posts for a hashtag, read from its live hashtag feed rather than a web search index, with view, like, and comment counts. Reels-heavy and engagement-ranked, so it answers what is performing on a tag right now. For older relevance-ranked results with date and media-type filters use instagram.search_hashtag; for the chronological feed use instagram.hashtag_recent_posts.
func (n *InstagramNamespace) HashtagTopPosts(ctx context.Context, input InstagramHashtagTopPostsInput, opts ...RequestOption) (*RunResult[InstagramHashtagTopPostsData], error) {
	return runTyped[InstagramHashtagTopPostsData](ctx, n.client, "instagram.hashtag_top_posts", input, opts...)
}

// IterHashtagTopPosts iterates items across pages for Instagram Hashtag Top Posts (slug "instagram.hashtag_top_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Instagram's own top-ranked posts for a hashtag, read from its live hashtag feed rather than a web search index, with view, like, and comment counts. Reels-heavy and engagement-ranked, so it answers what is performing on a tag right now. For older relevance-ranked results with date and media-type filters use instagram.search_hashtag; for the chronological feed use instagram.hashtag_recent_posts.
func (n *InstagramNamespace) IterHashtagTopPosts(ctx context.Context, input InstagramHashtagTopPostsInput, opts ...RequestOption) *Paginator[InstagramHashtagTopPostsPost, InstagramHashtagTopPostsData] {
	return newPaginator[InstagramHashtagTopPostsPost, InstagramHashtagTopPostsData](n.client, "instagram.hashtag_top_posts", input, "posts", "nextCursor", opts...)
}

// HighlightDetail calls Instagram Highlight Detail (slug "instagram.highlight_detail").
//
// Fetch the details and media items of a single Instagram story highlight by id or highlight URL.
func (n *InstagramNamespace) HighlightDetail(ctx context.Context, input InstagramHighlightDetailInput, opts ...RequestOption) (*RunResult[InstagramHighlightDetailData], error) {
	return runTyped[InstagramHighlightDetailData](ctx, n.client, "instagram.highlight_detail", input, opts...)
}

// LocationDetails calls Instagram Location Details (slug "instagram.location_details").
//
// Look up one Instagram location by id: its name, category, coordinates, number of tagged posts and page slug, plus the street address, postal code, phone and linked business account when Instagram lists them.
func (n *InstagramNamespace) LocationDetails(ctx context.Context, input InstagramLocationDetailsInput, opts ...RequestOption) (*RunResult[InstagramLocationDetailsData], error) {
	return runTyped[InstagramLocationDetailsData](ctx, n.client, "instagram.location_details", input, opts...)
}

// LocationPosts calls Instagram Location Posts (slug "instagram.location_posts").
//
// List public Instagram posts tagged at a location, ranked or most recent, with cursor pagination.
func (n *InstagramNamespace) LocationPosts(ctx context.Context, input InstagramLocationPostsInput, opts ...RequestOption) (*RunResult[InstagramLocationPostsData], error) {
	return runTyped[InstagramLocationPostsData](ctx, n.client, "instagram.location_posts", input, opts...)
}

// IterLocationPosts iterates items across pages for Instagram Location Posts (slug "instagram.location_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List public Instagram posts tagged at a location, ranked or most recent, with cursor pagination.
func (n *InstagramNamespace) IterLocationPosts(ctx context.Context, input InstagramLocationPostsInput, opts ...RequestOption) *Paginator[InstagramLocationPostsPost, InstagramLocationPostsData] {
	return newPaginator[InstagramLocationPostsPost, InstagramLocationPostsData](n.client, "instagram.location_posts", input, "posts", "nextCursor", opts...)
}

// MediaTranscript calls Instagram Media Transcript (slug "instagram.media_transcript").
//
// Get the spoken-audio transcript text for an Instagram post or reel by URL.
func (n *InstagramNamespace) MediaTranscript(ctx context.Context, input InstagramMediaTranscriptInput, opts ...RequestOption) (*RunResult[InstagramMediaTranscriptData], error) {
	return runTyped[InstagramMediaTranscriptData](ctx, n.client, "instagram.media_transcript", input, opts...)
}

// Post calls Instagram Post (slug "instagram.post").
//
// Fetch a single Instagram post or reel by URL (media URLs, like count, owner, type) as normalized JSON. Turn on hostVideo to also get the post's video on a hosted MP4 link that plays without an Instagram session, charged as an extra on top of the price. If you want the spoken words as well, instagram.reel_transcript transcribes the same reel.
func (n *InstagramNamespace) Post(ctx context.Context, input InstagramPostInput, opts ...RequestOption) (*RunResult[InstagramPostData], error) {
	return runTyped[InstagramPostData](ctx, n.client, "instagram.post", input, opts...)
}

// PostComments calls Instagram Post Comments (slug "instagram.post_comments").
//
// Get Instagram comments: list the comments on an Instagram post or reel by URL, with text, author, and likes.
func (n *InstagramNamespace) PostComments(ctx context.Context, input InstagramPostCommentsInput, opts ...RequestOption) (*RunResult[InstagramPostCommentsData], error) {
	return runTyped[InstagramPostCommentsData](ctx, n.client, "instagram.post_comments", input, opts...)
}

// IterPostComments iterates items across pages for Instagram Post Comments (slug "instagram.post_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get Instagram comments: list the comments on an Instagram post or reel by URL, with text, author, and likes.
func (n *InstagramNamespace) IterPostComments(ctx context.Context, input InstagramPostCommentsInput, opts ...RequestOption) *Paginator[InstagramPostCommentsComment, InstagramPostCommentsData] {
	return newPaginator[InstagramPostCommentsComment, InstagramPostCommentsData](n.client, "instagram.post_comments", input, "comments", "nextCursor", opts...)
}

// PostLikers calls Instagram Post Likers (slug "instagram.post_likers").
//
// List the accounts that liked a public Instagram post, one page of likers per call, with each liker's handle, display name, verified flag and avatar.
func (n *InstagramNamespace) PostLikers(ctx context.Context, input InstagramPostLikersInput, opts ...RequestOption) (*RunResult[InstagramPostLikersData], error) {
	return runTyped[InstagramPostLikersData](ctx, n.client, "instagram.post_likers", input, opts...)
}

// Profile calls Instagram Profile (slug "instagram.profile").
//
// Get an Instagram profile and user info by username: followers, following, post count, bio, links, and verified status for any public account.
func (n *InstagramNamespace) Profile(ctx context.Context, input InstagramProfileInput, opts ...RequestOption) (*RunResult[InstagramProfileData], error) {
	return runTyped[InstagramProfileData](ctx, n.client, "instagram.profile", input, opts...)
}

// ProfileContact calls Instagram Profile Contact Info (slug "instagram.profile_contact").
//
// Look up the contact email and phone number an Instagram creator or business publishes on its profile, including the address behind the profile's Email button that public profile lookups do not return.
func (n *InstagramNamespace) ProfileContact(ctx context.Context, input InstagramProfileContactInput, opts ...RequestOption) (*RunResult[InstagramProfileContactData], error) {
	return runTyped[InstagramProfileContactData](ctx, n.client, "instagram.profile_contact", input, opts...)
}

// ReelTranscript calls Instagram Reel Transcript (slug "instagram.reel_transcript").
//
// Transcribe any public Instagram reel or video post: the full speech transcript, speaker labels, and word-level timestamps, from a reel, /p/, or /tv/ URL or an Instagram CDN media URL you already hold. A video post is transcribed exactly like a reel. A photo post comes back found with its record and an empty transcript, charged the request price only. Transcription runs on MAI-Transcribe-2, chosen for its accuracy and its speaker labels. Turn on hostVideo to also get the MP4 on a hosted link that plays without an Instagram session. If you only want the text, instagram.media_transcript is the cheaper transcript-only option; if you only want the file, instagram.post is where you go.
func (n *InstagramNamespace) ReelTranscript(ctx context.Context, input InstagramReelTranscriptInput, opts ...RequestOption) (*RunResult[InstagramReelTranscriptData], error) {
	return runTyped[InstagramReelTranscriptData](ctx, n.client, "instagram.reel_transcript", input, opts...)
}

// ReelsSearch calls Instagram Reels Search (slug "instagram.reels_search").
//
// Search Instagram Reels by keyword: matching reels with view, like, and comment counts, caption, creator, and duration, ranked by relevance. To narrow by recency, use instagram.web_reels_search.
func (n *InstagramNamespace) ReelsSearch(ctx context.Context, input InstagramReelsSearchInput, opts ...RequestOption) (*RunResult[InstagramReelsSearchData], error) {
	return runTyped[InstagramReelsSearchData](ctx, n.client, "instagram.reels_search", input, opts...)
}

// IterReelsSearch iterates items across pages for Instagram Reels Search (slug "instagram.reels_search").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Instagram Reels by keyword: matching reels with view, like, and comment counts, caption, creator, and duration, ranked by relevance. To narrow by recency, use instagram.web_reels_search.
func (n *InstagramNamespace) IterReelsSearch(ctx context.Context, input InstagramReelsSearchInput, opts ...RequestOption) *Paginator[InstagramReelsSearchReel, InstagramReelsSearchData] {
	return newPaginator[InstagramReelsSearchReel, InstagramReelsSearchData](n.client, "instagram.reels_search", input, "reels", "nextCursor", opts...)
}

// Search calls Instagram Search (slug "instagram.search").
//
// Search Instagram for user profiles by keyword and get matching accounts with handles, names, and links.
func (n *InstagramNamespace) Search(ctx context.Context, input InstagramSearchInput, opts ...RequestOption) (*RunResult[InstagramSearchData], error) {
	return runTyped[InstagramSearchData](ctx, n.client, "instagram.search", input, opts...)
}

// SearchAudio calls Instagram Audio Search (slug "instagram.search_audio").
//
// Search Instagram's audio library by keyword and get licensed tracks and creators' original sounds, each with an audio id you can pass to instagram.audio_reels, its title, artist, and length.
func (n *InstagramNamespace) SearchAudio(ctx context.Context, input InstagramSearchAudioInput, opts ...RequestOption) (*RunResult[InstagramSearchAudioData], error) {
	return runTyped[InstagramSearchAudioData](ctx, n.client, "instagram.search_audio", input, opts...)
}

// SearchFollowers calls Instagram Search Followers (slug "instagram.search_followers").
//
// Search the followers of a public Instagram account by name or username, using Instagram's own follower search. On smaller accounts it searches the whole follower list and returns close matches ranked by Instagram. On large accounts Instagram does not support searching followers, so the result is the account's most recent followers instead, whatever the query. Returns usernames, names, and profile details.
func (n *InstagramNamespace) SearchFollowers(ctx context.Context, input InstagramSearchFollowersInput, opts ...RequestOption) (*RunResult[InstagramSearchFollowersData], error) {
	return runTyped[InstagramSearchFollowersData](ctx, n.client, "instagram.search_followers", input, opts...)
}

// SearchFollowing calls Instagram Search Following (slug "instagram.search_following").
//
// Search the accounts a public Instagram user follows by name or username. Matching is Instagram's own loose search, so results are close matches ranked by Instagram and some may not contain your exact word. Returns usernames, names, and profile details.
func (n *InstagramNamespace) SearchFollowing(ctx context.Context, input InstagramSearchFollowingInput, opts ...RequestOption) (*RunResult[InstagramSearchFollowingData], error) {
	return runTyped[InstagramSearchFollowingData](ctx, n.client, "instagram.search_following", input, opts...)
}

// SearchHashtag calls Instagram Hashtag Search (slug "instagram.search_hashtag").
//
// Search posts under an Instagram hashtag through a web search index rather than Instagram's own hashtag feed. That is what lets it filter by date and media type and return reels whose like counts have settled, and it is also why results skew older (median around three months) and stop at roughly 110 per hashtag. For Instagram's own live ranking of a tag use instagram.hashtag_top_posts, and for the chronological feed use instagram.hashtag_recent_posts.
func (n *InstagramNamespace) SearchHashtag(ctx context.Context, input InstagramSearchHashtagInput, opts ...RequestOption) (*RunResult[InstagramSearchHashtagData], error) {
	return runTyped[InstagramSearchHashtagData](ctx, n.client, "instagram.search_hashtag", input, opts...)
}

// IterSearchHashtag iterates items across pages for Instagram Hashtag Search (slug "instagram.search_hashtag").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search posts under an Instagram hashtag through a web search index rather than Instagram's own hashtag feed. That is what lets it filter by date and media type and return reels whose like counts have settled, and it is also why results skew older (median around three months) and stop at roughly 110 per hashtag. For Instagram's own live ranking of a tag use instagram.hashtag_top_posts, and for the chronological feed use instagram.hashtag_recent_posts.
func (n *InstagramNamespace) IterSearchHashtag(ctx context.Context, input InstagramSearchHashtagInput, opts ...RequestOption) *Paginator[InstagramSearchHashtagPost, InstagramSearchHashtagData] {
	return newPaginator[InstagramSearchHashtagPost, InstagramSearchHashtagData](n.client, "instagram.search_hashtag", input, "posts", "nextCursor", opts...)
}

// SearchLocations calls Instagram Location Search (slug "instagram.search_locations").
//
// Search Instagram locations by keyword and return each place's id, name, address and coordinates.
func (n *InstagramNamespace) SearchLocations(ctx context.Context, input InstagramSearchLocationsInput, opts ...RequestOption) (*RunResult[InstagramSearchLocationsData], error) {
	return runTyped[InstagramSearchLocationsData](ctx, n.client, "instagram.search_locations", input, opts...)
}

// SearchProfiles calls Instagram Profile Search (slug "instagram.search_profiles").
//
// Search public Instagram profiles by a bio or caption keyword through a web search index rather than Instagram's own user search. Results are the profiles that index has found for the keyword, so coverage skews to accounts it has indexed. For Instagram's own user search use instagram.search.
func (n *InstagramNamespace) SearchProfiles(ctx context.Context, input InstagramSearchProfilesInput, opts ...RequestOption) (*RunResult[InstagramSearchProfilesData], error) {
	return runTyped[InstagramSearchProfilesData](ctx, n.client, "instagram.search_profiles", input, opts...)
}

// IterSearchProfiles iterates items across pages for Instagram Profile Search (slug "instagram.search_profiles").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Instagram profiles by a bio or caption keyword through a web search index rather than Instagram's own user search. Results are the profiles that index has found for the keyword, so coverage skews to accounts it has indexed. For Instagram's own user search use instagram.search.
func (n *InstagramNamespace) IterSearchProfiles(ctx context.Context, input InstagramSearchProfilesInput, opts ...RequestOption) *Paginator[InstagramSearchProfilesProfile, InstagramSearchProfilesData] {
	return newPaginator[InstagramSearchProfilesProfile, InstagramSearchProfilesData](n.client, "instagram.search_profiles", input, "profiles", "nextCursor", opts...)
}

// SearchProfilesContact calls Instagram Profile Search with Contact (slug "instagram.search_profiles_contact").
//
// Search public Instagram profiles by a bio or caption keyword and get each account's country, the month it joined, and the public email and phone number it lists. Charged per profile that comes back with those details.
func (n *InstagramNamespace) SearchProfilesContact(ctx context.Context, input InstagramSearchProfilesContactInput, opts ...RequestOption) (*RunResult[InstagramSearchProfilesContactData], error) {
	return runTyped[InstagramSearchProfilesContactData](ctx, n.client, "instagram.search_profiles_contact", input, opts...)
}

// IterSearchProfilesContact iterates items across pages for Instagram Profile Search with Contact (slug "instagram.search_profiles_contact").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search public Instagram profiles by a bio or caption keyword and get each account's country, the month it joined, and the public email and phone number it lists. Charged per profile that comes back with those details.
func (n *InstagramNamespace) IterSearchProfilesContact(ctx context.Context, input InstagramSearchProfilesContactInput, opts ...RequestOption) *Paginator[InstagramSearchProfilesContactProfile, InstagramSearchProfilesContactData] {
	return newPaginator[InstagramSearchProfilesContactProfile, InstagramSearchProfilesContactData](n.client, "instagram.search_profiles_contact", input, "profiles", "nextCursor", opts...)
}

// ShopAbout calls Instagram Shop About (slug "instagram.shop_about").
//
// Get what an Instagram shop's About page shows for a handle: the shop's business name, address, email, phone, website and privacy policy link, and its logo.
func (n *InstagramNamespace) ShopAbout(ctx context.Context, input InstagramShopAboutInput, opts ...RequestOption) (*RunResult[InstagramShopAboutData], error) {
	return runTyped[InstagramShopAboutData](ctx, n.client, "instagram.shop_about", input, opts...)
}

// SimilarProfiles calls Instagram Similar Profiles (slug "instagram.similar_profiles").
//
// List the related profiles Instagram's website shows for a public profile, with each account's handle, display name, verified flag and avatar. This is Instagram's shorter web list: it often holds only a few accounts and can be empty even for a large profile. For the full list of accounts Instagram suggests as similar, use instagram.suggested_profiles.
func (n *InstagramNamespace) SimilarProfiles(ctx context.Context, input InstagramSimilarProfilesInput, opts ...RequestOption) (*RunResult[InstagramSimilarProfilesData], error) {
	return runTyped[InstagramSimilarProfilesData](ctx, n.client, "instagram.similar_profiles", input, opts...)
}

// StoriesFull calls Instagram Stories (full) (slug "instagram.stories_full").
//
// Fetch a public Instagram account's currently live stories with media, type, dimensions, posting time, and 24-hour expiry by username.
func (n *InstagramNamespace) StoriesFull(ctx context.Context, input InstagramStoriesFullInput, opts ...RequestOption) (*RunResult[InstagramStoriesFullData], error) {
	return runTyped[InstagramStoriesFullData](ctx, n.client, "instagram.stories_full", input, opts...)
}

// StoriesThin calls Instagram Stories (basic) (slug "instagram.stories_thin").
//
// Fetch a public Instagram account's currently live stories - media URL, owner, and posting time - by username. Lightweight projection; for media type, dimensions, and the 24h expiry time use instagram.stories_full.
func (n *InstagramNamespace) StoriesThin(ctx context.Context, input InstagramStoriesThinInput, opts ...RequestOption) (*RunResult[InstagramStoriesThinData], error) {
	return runTyped[InstagramStoriesThinData](ctx, n.client, "instagram.stories_thin", input, opts...)
}

// Story calls Instagram Story (slug "instagram.story").
//
// Fetch one live Instagram story by its link or id, with its image or video, posting time, author, and the accounts, links and stickers placed on it.
func (n *InstagramNamespace) Story(ctx context.Context, input InstagramStoryInput, opts ...RequestOption) (*RunResult[InstagramStoryData], error) {
	return runTyped[InstagramStoryData](ctx, n.client, "instagram.story", input, opts...)
}

// SuggestedProfiles calls Instagram Suggested Profiles (slug "instagram.suggested_profiles").
//
// List the full set of accounts Instagram suggests as similar to a public profile, the list its app shows, with each account's handle, display name, verified flag, private flag and avatar. For the shorter related-profiles list Instagram's website shows, at a lower price, use instagram.similar_profiles.
func (n *InstagramNamespace) SuggestedProfiles(ctx context.Context, input InstagramSuggestedProfilesInput, opts ...RequestOption) (*RunResult[InstagramSuggestedProfilesData], error) {
	return runTyped[InstagramSuggestedProfilesData](ctx, n.client, "instagram.suggested_profiles", input, opts...)
}

// TaggedPosts calls Instagram Tagged Posts (slug "instagram.tagged_posts").
//
// List the posts an Instagram user is tagged in, with cursor pagination (author, caption, likes, comments).
func (n *InstagramNamespace) TaggedPosts(ctx context.Context, input InstagramTaggedPostsInput, opts ...RequestOption) (*RunResult[InstagramTaggedPostsData], error) {
	return runTyped[InstagramTaggedPostsData](ctx, n.client, "instagram.tagged_posts", input, opts...)
}

// IterTaggedPosts iterates items across pages for Instagram Tagged Posts (slug "instagram.tagged_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the posts an Instagram user is tagged in, with cursor pagination (author, caption, likes, comments).
func (n *InstagramNamespace) IterTaggedPosts(ctx context.Context, input InstagramTaggedPostsInput, opts ...RequestOption) *Paginator[InstagramTaggedPostsPost, InstagramTaggedPostsData] {
	return newPaginator[InstagramTaggedPostsPost, InstagramTaggedPostsData](n.client, "instagram.tagged_posts", input, "posts", "nextCursor", opts...)
}

// TrendingReels calls Instagram Trending Reels (slug "instagram.trending_reels").
//
// List currently trending Instagram reels. Instagram does not return play counts on this feed.
func (n *InstagramNamespace) TrendingReels(ctx context.Context, input InstagramTrendingReelsInput, opts ...RequestOption) (*RunResult[InstagramTrendingReelsData], error) {
	return runTyped[InstagramTrendingReelsData](ctx, n.client, "instagram.trending_reels", input, opts...)
}

// UserHighlights calls Instagram User Highlights (slug "instagram.user_highlights").
//
// List an Instagram account's story highlight reels by handle.
func (n *InstagramNamespace) UserHighlights(ctx context.Context, input InstagramUserHighlightsInput, opts ...RequestOption) (*RunResult[InstagramUserHighlightsData], error) {
	return runTyped[InstagramUserHighlightsData](ctx, n.client, "instagram.user_highlights", input, opts...)
}

// UserPosts calls Instagram User Posts (slug "instagram.user_posts").
//
// Get an Instagram user's posts by username: recent posts and reels with captions, like counts, and comment counts.
func (n *InstagramNamespace) UserPosts(ctx context.Context, input InstagramUserPostsInput, opts ...RequestOption) (*RunResult[InstagramUserPostsData], error) {
	return runTyped[InstagramUserPostsData](ctx, n.client, "instagram.user_posts", input, opts...)
}

// IterUserPosts iterates items across pages for Instagram User Posts (slug "instagram.user_posts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Get an Instagram user's posts by username: recent posts and reels with captions, like counts, and comment counts.
func (n *InstagramNamespace) IterUserPosts(ctx context.Context, input InstagramUserPostsInput, opts ...RequestOption) *Paginator[InstagramUserPostsPost, InstagramUserPostsData] {
	return newPaginator[InstagramUserPostsPost, InstagramUserPostsData](n.client, "instagram.user_posts", input, "posts", "nextCursor", opts...)
}

// UserReels calls Instagram User Reels (slug "instagram.user_reels").
//
// List an Instagram account's reels by handle with cursor pagination (caption, plays, likes, comments).
func (n *InstagramNamespace) UserReels(ctx context.Context, input InstagramUserReelsInput, opts ...RequestOption) (*RunResult[InstagramUserReelsData], error) {
	return runTyped[InstagramUserReelsData](ctx, n.client, "instagram.user_reels", input, opts...)
}

// IterUserReels iterates items across pages for Instagram User Reels (slug "instagram.user_reels").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List an Instagram account's reels by handle with cursor pagination (caption, plays, likes, comments).
func (n *InstagramNamespace) IterUserReels(ctx context.Context, input InstagramUserReelsInput, opts ...RequestOption) *Paginator[InstagramUserReelsReel, InstagramUserReelsData] {
	return newPaginator[InstagramUserReelsReel, InstagramUserReelsData](n.client, "instagram.user_reels", input, "reels", "nextCursor", opts...)
}

// UserReelsLoggedIn calls Instagram User Reels (Logged In) (slug "instagram.user_reels_logged_in").
//
// List an Instagram account's reels by handle as a logged-in Instagram viewer sees them, with cursor pagination: everything instagram.user_reels returns plus saves, reposts, the caption-track URL and, for reels cross-posted to Facebook, the Facebook views, likes and comments. Views, likes and comments are Instagram-only; the Facebook figures are reported separately.
func (n *InstagramNamespace) UserReelsLoggedIn(ctx context.Context, input InstagramUserReelsLoggedInInput, opts ...RequestOption) (*RunResult[InstagramUserReelsLoggedInData], error) {
	return runTyped[InstagramUserReelsLoggedInData](ctx, n.client, "instagram.user_reels_logged_in", input, opts...)
}

// IterUserReelsLoggedIn iterates items across pages for Instagram User Reels (Logged In) (slug "instagram.user_reels_logged_in").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List an Instagram account's reels by handle as a logged-in Instagram viewer sees them, with cursor pagination: everything instagram.user_reels returns plus saves, reposts, the caption-track URL and, for reels cross-posted to Facebook, the Facebook views, likes and comments. Views, likes and comments are Instagram-only; the Facebook figures are reported separately.
func (n *InstagramNamespace) IterUserReelsLoggedIn(ctx context.Context, input InstagramUserReelsLoggedInInput, opts ...RequestOption) *Paginator[InstagramUserReelsLoggedInReel, InstagramUserReelsLoggedInData] {
	return newPaginator[InstagramUserReelsLoggedInReel, InstagramUserReelsLoggedInData](n.client, "instagram.user_reels_logged_in", input, "reels", "nextCursor", opts...)
}

// UserReposts calls Instagram User Reposts (slug "instagram.user_reposts").
//
// List the posts a public Instagram account has reposted to its feed, with cursor pagination.
func (n *InstagramNamespace) UserReposts(ctx context.Context, input InstagramUserRepostsInput, opts ...RequestOption) (*RunResult[InstagramUserRepostsData], error) {
	return runTyped[InstagramUserRepostsData](ctx, n.client, "instagram.user_reposts", input, opts...)
}

// IterUserReposts iterates items across pages for Instagram User Reposts (slug "instagram.user_reposts").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the posts a public Instagram account has reposted to its feed, with cursor pagination.
func (n *InstagramNamespace) IterUserReposts(ctx context.Context, input InstagramUserRepostsInput, opts ...RequestOption) *Paginator[InstagramUserRepostsPost, InstagramUserRepostsData] {
	return newPaginator[InstagramUserRepostsPost, InstagramUserRepostsData](n.client, "instagram.user_reposts", input, "posts", "nextCursor", opts...)
}

// WebReelsSearch calls Instagram Reels Web Search (slug "instagram.web_reels_search").
//
// Search Instagram Reels by keyword, optionally narrowed by recency: matching reels with like and comment counts, caption, creator, and duration. No view counts; for those, use instagram.reels_search.
func (n *InstagramNamespace) WebReelsSearch(ctx context.Context, input InstagramWebReelsSearchInput, opts ...RequestOption) (*RunResult[InstagramWebReelsSearchData], error) {
	return runTyped[InstagramWebReelsSearchData](ctx, n.client, "instagram.web_reels_search", input, opts...)
}
