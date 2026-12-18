// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GithubIssueCommentsInput is the request body for GitHub Issue Comments (github.issue_comments).
type GithubIssueCommentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response's nextCursor.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Rows per page, 1-100 (GitHub's own page-size limit). Each call returns one full page of this size; use nextCursor for the next page.
	Limit *int64 `json:"limit,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorAssociation` or `body`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a comment that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Since: Only comments updated on or after this date (YYYY-MM-DD).
	Since *string `json:"since,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: URL of a GitHub issue or pull request, e.g. https://github.com/openai/whisper/pull/1838.
	URL string `json:"url"`
}

// GithubIssueCommentsData is the data payload for GitHub Issue Comments (github.issue_comments).
type GithubIssueCommentsData struct {
	// Comments: Comments in the order they were posted. Review comments on pull request code lines are not included. Populated whenever the provider has data for the entity.
	Comments []GithubIssueCommentsComment `json:"comments"`
	// NextCursor: Opaque cursor for the next page of comments, or null when there are no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GithubIssueCommentsComment is a generated object type.
type GithubIssueCommentsComment struct {
	// Author: GitHub login of the commenter. Populated whenever the provider has data for the entity.
	Author *string `json:"author"`
	// AuthorAssociation: The commenter's relationship to the repository, as GitHub reports it: OWNER, MEMBER, COLLABORATOR, CONTRIBUTOR, FIRST_TIME_CONTRIBUTOR, FIRST_TIMER or NONE.
	AuthorAssociation *string `json:"authorAssociation"`
	// AuthorAvatarURL: Avatar image URL of the commenter.
	AuthorAvatarURL *string `json:"authorAvatarUrl"`
	// AuthorID: GitHub's numeric user id of the commenter, as a string.
	AuthorID *string `json:"authorId"`
	// AuthorType: Account type of the commenter: User, Bot or Organization.
	AuthorType *string `json:"authorType"`
	// Body: Comment text in Markdown. One source returns it with HTML tags removed; name body in requireFields for the exact Markdown.
	Body *string `json:"body"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc"`
	// ID: GitHub's numeric comment id, as a string.
	ID string `json:"id"`
	// Reactions: Total number of reactions of every kind.
	Reactions *int64 `json:"reactions"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc"`
	// URL: Canonical GitHub URL of the comment. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubRepositoryInput is the request body for GitHub Repository (github.repository).
type GithubRepositoryInput struct {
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
	// URL: GitHub repository URL (e.g. https://github.com/facebook/react).
	URL string `json:"url"`
}

// GithubRepositoryData is the data payload for GitHub Repository (github.repository).
type GithubRepositoryData struct {
	// Archived: Whether the repository is archived.
	Archived *bool `json:"archived,omitempty"`
	// AvatarURL: Avatar image URL of the repository owner.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DefaultBranch: Name of the default branch. Populated whenever the provider has data for the entity.
	DefaultBranch *string `json:"defaultBranch,omitempty"`
	// Description: Short repository description, or null if none.
	Description *string `json:"description,omitempty"`
	// Fork: Whether the repository is a fork.
	Fork *bool `json:"fork,omitempty"`
	// Forks: Number of forks.
	Forks *int64 `json:"forks,omitempty"`
	// FullName: Full repository name in owner/name form. Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// Homepage: Project homepage URL, or null if none.
	Homepage *string `json:"homepage,omitempty"`
	// ID: GitHub's numeric repository id, as a string.
	ID *string `json:"id,omitempty"`
	// Language: Primary programming language, or null if undetected.
	Language *string `json:"language,omitempty"`
	// License: License name, or null if unlicensed.
	License *string `json:"license,omitempty"`
	// Name: Repository short name (without owner). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OpenIssues: Count of open issues and pull requests.
	OpenIssues *int64 `json:"openIssues,omitempty"`
	// Owner: Login of the repository owner (user or organization). Populated whenever the provider has data for the entity.
	Owner *string `json:"owner,omitempty"`
	// Private: Whether the repository is private.
	Private *bool `json:"private,omitempty"`
	// ProfileURL: GitHub profile URL of the repository owner.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// PushedAt: Last push timestamp (ISO 8601). Populated whenever the provider has data for the entity.
	PushedAt *string `json:"pushedAt,omitempty"`
	// Size: Repository size in kilobytes as reported by GitHub.
	Size *int64 `json:"size,omitempty"`
	// Stars: Number of stargazers.
	Stars *int64 `json:"stars,omitempty"`
	// Topics: Repository topic tags.
	Topics []string `json:"topics,omitempty"`
	// UpdatedAt: Last metadata update timestamp (ISO 8601). Populated whenever the provider has data for the entity.
	UpdatedAt *string `json:"updatedAt,omitempty"`
	// URL: Canonical URL of the repository. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Watchers: Number of watchers.
	Watchers *int64 `json:"watchers,omitempty"`
}

// GithubRepositoryContributorsInput is the request body for GitHub Repository Contributors (github.repository_contributors).
type GithubRepositoryContributorsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Rows per page, 1-100 (GitHub's own page-size limit). Keep it the same while walking pages, because it sets the page size.
	Limit *int64 `json:"limit,omitempty"`
	// Page: 1-based page of contributors. Request page + 1 while hasMore is true.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: GitHub repository URL, e.g. https://github.com/openai/whisper.
	URL string `json:"url"`
}

// GithubRepositoryContributorsData is the data payload for GitHub Repository Contributors (github.repository_contributors).
type GithubRepositoryContributorsData struct {
	// Contributors: Contributors with a GitHub account, most commits first. Populated whenever the provider has data for the entity.
	Contributors []GithubRepositoryContributorsContributor `json:"contributors"`
	// HasMore: True when another page of contributors exists; request page + 1 to continue.
	HasMore *bool `json:"hasMore"`
}

// GithubRepositoryContributorsContributor is a generated object type.
type GithubRepositoryContributorsContributor struct {
	// AvatarURL: Avatar image URL.
	AvatarURL *string `json:"avatarUrl"`
	// Contributions: Number of commits to the repository's default branch. Populated whenever the provider has data for the entity.
	Contributions *int64 `json:"contributions"`
	// ID: GitHub's numeric user id, as a string.
	ID *string `json:"id"`
	// Login: GitHub login of the contributor. Populated whenever the provider has data for the entity.
	Login string `json:"login"`
	// SiteAdmin: Whether the account is a GitHub staff administrator.
	SiteAdmin *bool `json:"siteAdmin"`
	// Type: Account type: User, Bot or Organization.
	Type *string `json:"type"`
	// URL: GitHub profile URL. Populated whenever the provider has data for the entity.
	URL *string `json:"url"`
}

// GithubRepositoryForksInput is the request body for GitHub Repository Forks (github.repository_forks).
type GithubRepositoryForksInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Rows per page, 1-100 (GitHub's own page-size limit). Keep it the same while walking pages, because it sets the page size.
	Limit *int64 `json:"limit,omitempty"`
	// Page: 1-based page of forks. Request page + 1 while hasMore is true.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Order of the forks. Defaults to newest.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: GitHub repository URL, e.g. https://github.com/openai/whisper.
	URL string `json:"url"`
}

// GithubRepositoryForksData is the data payload for GitHub Repository Forks (github.repository_forks).
type GithubRepositoryForksData struct {
	// Forks: Forks of the repository. Populated whenever the provider has data for the entity.
	Forks []GithubRepositoryForksFork `json:"forks"`
	// HasMore: True when another page of forks exists; request page + 1 to continue.
	HasMore *bool `json:"hasMore"`
}

// GithubRepositoryForksFork is a generated object type.
type GithubRepositoryForksFork struct {
	// Archived: Whether the fork is archived.
	Archived *bool `json:"archived"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the fork was created.
	CreatedUtc *float64 `json:"createdUtc"`
	// DefaultBranch: Name of the default branch.
	DefaultBranch *string `json:"defaultBranch"`
	// Description: Repository description.
	Description *string `json:"description"`
	// Forks: Number of forks of this fork.
	Forks *int64 `json:"forks"`
	// FullName: Fork's full name in owner/name form. Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// Homepage: Project homepage URL, or null if none.
	Homepage *string `json:"homepage"`
	// ID: GitHub's numeric repository id of the fork, as a string.
	ID string `json:"id"`
	// Language: Primary language GitHub detected.
	Language *string `json:"language"`
	// Name: Fork's repository name (without owner). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OpenIssues: Count of open issues and pull requests.
	OpenIssues *int64 `json:"openIssues"`
	// Owner: Login of the fork's owner. Populated whenever the provider has data for the entity.
	Owner *string `json:"owner"`
	// OwnerAvatarURL: Avatar image URL of the owner.
	OwnerAvatarURL *string `json:"ownerAvatarUrl"`
	// OwnerType: Account type of the owner: User or Organization.
	OwnerType *string `json:"ownerType"`
	// OwnerURL: GitHub profile URL of the owner.
	OwnerURL *string `json:"ownerUrl"`
	// PushedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last push to any branch; a fork never pushed to keeps its parent's last push.
	PushedUtc *float64 `json:"pushedUtc"`
	// Size: Repository size in kilobytes as reported by GitHub.
	Size *int64 `json:"size"`
	// Stars: Number of stars.
	Stars *int64 `json:"stars"`
	// Topics: Topics set on the fork.
	Topics []string `json:"topics"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc"`
	// URL: Canonical GitHub URL of the fork. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Watchers: Number of watchers as GitHub counts them (equal to stars).
	Watchers *int64 `json:"watchers"`
}

// GithubRepositoryIssuesInput is the request body for GitHub Repository Issues (github.repository_issues).
type GithubRepositoryIssuesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Rows per page, 1-100 (GitHub's own page-size limit). Keep it the same while walking pages, because it sets the page size.
	Limit *int64 `json:"limit,omitempty"`
	// Order: Sort direction. Defaults to desc.
	Order *string `json:"order,omitempty"`
	// Page: 1-based page of issues. Request page + 1 while hasMore is true.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authorAssociation` or `authorType`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an issue that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Since: Only issues updated on or after this date (YYYY-MM-DD).
	Since *string `json:"since,omitempty"`
	// Sort: Sort by creation date, last update, or number of comments. Defaults to created.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// State: Which issues to list. Defaults to open.
	State *string `json:"state,omitempty"`
	// URL: GitHub repository URL, e.g. https://github.com/openai/whisper.
	URL string `json:"url"`
}

// GithubRepositoryIssuesData is the data payload for GitHub Repository Issues (github.repository_issues).
type GithubRepositoryIssuesData struct {
	// HasMore: True when another page of issues exists; request page + 1 to continue.
	HasMore *bool `json:"hasMore"`
	// Issues: Issues and pull requests, newest first unless sorted otherwise. Populated whenever the provider has data for the entity.
	Issues []GithubRepositoryIssuesIssue `json:"issues"`
}

// GithubRepositoryIssuesIssue is a generated object type.
type GithubRepositoryIssuesIssue struct {
	// Author: GitHub login of the person who opened it. Populated whenever the provider has data for the entity.
	Author *string `json:"author"`
	// AuthorAssociation: The author's relationship to the repository, as GitHub reports it: OWNER, MEMBER, COLLABORATOR, CONTRIBUTOR, FIRST_TIME_CONTRIBUTOR, FIRST_TIMER or NONE.
	AuthorAssociation *string `json:"authorAssociation"`
	// AuthorAvatarURL: Avatar image URL of the author.
	AuthorAvatarURL *string `json:"authorAvatarUrl"`
	// AuthorID: GitHub's numeric user id of the author, as a string.
	AuthorID *string `json:"authorId"`
	// AuthorType: Account type of the author: User, Bot or Organization.
	AuthorType *string `json:"authorType"`
	// Body: Markdown body as written, or null when empty.
	Body *string `json:"body"`
	// ClosedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null while open.
	ClosedUtc *float64 `json:"closedUtc"`
	// Comments: Number of comments.
	Comments *int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc"`
	// Draft: Whether a pull request is a draft; null for an issue.
	Draft *bool `json:"draft"`
	// ID: GitHub's numeric issue id, as a string.
	ID string `json:"id"`
	// IsPullRequest: True for a pull request, false for an issue.
	IsPullRequest bool `json:"isPullRequest"`
	// Labels: Names of the labels applied.
	Labels []string `json:"labels"`
	// MergedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Set only on a merged pull request.
	MergedUtc *float64 `json:"mergedUtc"`
	// Number: Issue or pull request number within its repository (the #N shown on GitHub).
	Number *int64 `json:"number"`
	// Reactions: Total number of reactions of every kind.
	Reactions *int64 `json:"reactions"`
	// Repo: Repository the issue belongs to, in owner/name form.
	Repo *string `json:"repo"`
	// State: open or closed. A merged pull request is closed and has mergedUtc set.
	State *string `json:"state"`
	// Title: Title of the issue or pull request. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc"`
	// URL: Canonical GitHub URL of the issue or pull request. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubRepositoryReadmeInput is the request body for GitHub Repository README (github.repository_readme).
type GithubRepositoryReadmeInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `content` or `size`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a README that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: GitHub repository URL, e.g. https://github.com/openai/whisper. The README of the default branch is returned.
	URL string `json:"url"`
}

// GithubRepositoryReadmeData is the data payload for GitHub Repository README (github.repository_readme).
type GithubRepositoryReadmeData struct {
	// Content: The README text exactly as committed, usually Markdown that may include HTML. One source returns it with HTML tags removed; name content in requireFields for the exact file.
	Content string `json:"content"`
	// DownloadURL: Raw download URL of the README file.
	DownloadURL *string `json:"downloadUrl"`
	// Name: File name of the README, e.g. README.md.
	Name *string `json:"name"`
	// Path: Path of the README inside the repository.
	Path *string `json:"path"`
	// Sha: Git blob SHA of the README file.
	Sha *string `json:"sha"`
	// Size: Size of the README file in bytes.
	Size *int64 `json:"size"`
	// URL: GitHub URL of the README file.
	URL *string `json:"url"`
}

// GithubRepositoryReleasesInput is the request body for GitHub Repository Releases (github.repository_releases).
type GithubRepositoryReleasesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Releases per page. Keep this value the same when requesting subsequent pages.
	Limit *int64 `json:"limit,omitempty"`
	// Page: Page number, starting at 1. Request the next page while hasMore is true.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Public GitHub repository URL, e.g. https://github.com/cli/cli.
	URL string `json:"url"`
}

// GithubRepositoryReleasesData is the data payload for GitHub Repository Releases (github.repository_releases).
type GithubRepositoryReleasesData struct {
	// HasMore: Whether another page of releases is available.
	HasMore bool `json:"hasMore"`
	// Releases: Releases in GitHub order, including prereleases. Tags without a release are excluded. Populated whenever the provider has data for the entity.
	Releases []GithubRepositoryReleasesRelease `json:"releases"`
}

// GithubRepositoryReleasesRelease is a generated object type.
type GithubRepositoryReleasesRelease struct {
	// Assets: Files attached to the release. Empty when no files were uploaded. Populated whenever the provider has data for the entity.
	Assets []GithubRepositoryReleasesReleaseAsset `json:"assets"`
	// Body: Release notes in Markdown, or null if none were provided. Populated whenever the provider has data for the entity.
	Body *string `json:"body"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When GitHub published the release.
	CreatedUtc float64 `json:"createdUtc"`
	// Draft: Whether the release is a draft.
	Draft bool `json:"draft"`
	// ID: GitHub release ID.
	ID string `json:"id"`
	// Name: Release title, or null if untitled.
	Name *string `json:"name"`
	// Prerelease: Whether the release is marked as a prerelease.
	Prerelease bool `json:"prerelease"`
	// TagName: Git tag for the release, e.g. v2.43.1.
	TagName string `json:"tagName"`
	// URL: GitHub page for the release.
	URL string `json:"url"`
}

// GithubRepositoryReleasesReleaseAsset is a generated object type.
type GithubRepositoryReleasesReleaseAsset struct {
	// ContentType: Media type of the file.
	ContentType string `json:"contentType"`
	// DownloadURL: Direct download URL for the file.
	DownloadURL string `json:"downloadUrl"`
	// Downloads: Number of downloads reported by GitHub.
	Downloads int64 `json:"downloads"`
	// Name: File name.
	Name string `json:"name"`
	// SizeBytes: File size in bytes.
	SizeBytes int64 `json:"sizeBytes"`
}

// GithubSearchIssuesInput is the request body for GitHub Issue and PR Search (github.search_issues).
type GithubSearchIssuesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Rows per page, 1-100 (GitHub's own page-size limit). Keep it the same while walking pages, because it sets the page size.
	Limit *int64 `json:"limit,omitempty"`
	// Order: Sort direction when sort is set. Defaults to desc.
	Order *string `json:"order,omitempty"`
	// Page: 1-based page of results. Request page + 1 while hasMore is true.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: GitHub issue search query with any of GitHub's qualifiers, e.g. "repo:openai/whisper is:pr", "is:issue label:bug author:octocat", "repo:ggml-org/llama.cpp is:pr is:merged created:>2026-01-01".
	Query string `json:"query"`
	// Sort: Sort by number of comments, creation date, last update, or reactions. Omit for best match.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GithubSearchIssuesData is the data payload for GitHub Issue and PR Search (github.search_issues).
type GithubSearchIssuesData struct {
	// HasMore: True when another page of results exists; request page + 1 to continue.
	HasMore *bool `json:"hasMore"`
	// Issues: Matching issues and pull requests. Populated whenever the provider has data for the entity.
	Issues []GithubSearchIssuesIssue `json:"issues"`
	// Total: Total number of matches GitHub reports. GitHub serves only the first 1,000 of them, so page times limit can be at most 1,000.
	Total *int64 `json:"total"`
}

// GithubSearchIssuesIssue is a generated object type.
type GithubSearchIssuesIssue struct {
	// Author: GitHub login of the person who opened it. Populated whenever the provider has data for the entity.
	Author *string `json:"author"`
	// AuthorAssociation: The author's relationship to the repository, as GitHub reports it: OWNER, MEMBER, COLLABORATOR, CONTRIBUTOR, FIRST_TIME_CONTRIBUTOR, FIRST_TIMER or NONE.
	AuthorAssociation *string `json:"authorAssociation"`
	// AuthorAvatarURL: Avatar image URL of the author.
	AuthorAvatarURL *string `json:"authorAvatarUrl"`
	// AuthorID: GitHub's numeric user id of the author, as a string.
	AuthorID *string `json:"authorId"`
	// AuthorType: Account type of the author: User, Bot or Organization.
	AuthorType *string `json:"authorType"`
	// Body: Markdown body as written, or null when empty.
	Body *string `json:"body"`
	// ClosedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Null while open.
	ClosedUtc *float64 `json:"closedUtc"`
	// Comments: Number of comments.
	Comments *int64 `json:"comments"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc"`
	// Draft: Whether a pull request is a draft; null for an issue.
	Draft *bool `json:"draft"`
	// ID: GitHub's numeric issue id, as a string.
	ID string `json:"id"`
	// IsPullRequest: True for a pull request, false for an issue.
	IsPullRequest bool `json:"isPullRequest"`
	// Labels: Names of the labels applied.
	Labels []string `json:"labels"`
	// MergedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Set only on a merged pull request.
	MergedUtc *float64 `json:"mergedUtc"`
	// Number: Issue or pull request number within its repository (the #N shown on GitHub).
	Number *int64 `json:"number"`
	// Reactions: Total number of reactions of every kind.
	Reactions *int64 `json:"reactions"`
	// Repo: Repository the issue belongs to, in owner/name form.
	Repo *string `json:"repo"`
	// State: open or closed. A merged pull request is closed and has mergedUtc set.
	State *string `json:"state"`
	// Title: Title of the issue or pull request. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc"`
	// URL: Canonical GitHub URL of the issue or pull request. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubTrendingDevelopersInput is the request body for GitHub Trending Developers (github.trending_developers).
type GithubTrendingDevelopersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Programming language to filter trending developers (e.g. javascript, python, go).
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Since: Trending range: daily, weekly, or monthly (defaults to daily).
	Since *string `json:"since,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GithubTrendingDevelopersData is the data payload for GitHub Trending Developers (github.trending_developers).
type GithubTrendingDevelopersData struct {
	// Developers: Populated whenever the provider has data for the entity.
	Developers []GithubTrendingDevelopersDeveloper `json:"developers"`
	Language   string                              `json:"language"`
	// Since: Populated whenever the provider has data for the entity.
	Since string `json:"since"`
}

// GithubTrendingDevelopersDeveloper is a generated object type.
type GithubTrendingDevelopersDeveloper struct {
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL              string `json:"avatarUrl"`
	Name                   string `json:"name"`
	PopularRepo            string `json:"popularRepo"`
	PopularRepoDescription string `json:"popularRepoDescription"`
	PopularRepoURL         string `json:"popularRepoUrl"`
	Rank                   int64  `json:"rank"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// GithubTrendingRepositoriesInput is the request body for GitHub Trending Repositories (github.trending_repositories).
type GithubTrendingRepositoriesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Language: Filter by programming language (e.g. "go", "typescript"). Omit for all languages.
	Language *string `json:"language,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Since: Trending window.
	Since *string `json:"since,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GithubTrendingRepositoriesData is the data payload for GitHub Trending Repositories (github.trending_repositories).
type GithubTrendingRepositoriesData struct {
	// Repos: Populated whenever the provider has data for the entity.
	Repos []GithubTrendingRepositoriesRepo `json:"repos"`
	// Since: Trending window the listing was read for (daily, weekly, or monthly).
	Since *string `json:"since,omitempty"`
}

// GithubTrendingRepositoriesRepo is a generated object type.
type GithubTrendingRepositoriesRepo struct {
	Description string `json:"description"`
	Forks       int64  `json:"forks"`
	// FullName: Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	Language string `json:"language"`
	// Name: Repository short name (without owner).
	Name *string `json:"name,omitempty"`
	// Owner: Login of the repository owner (user or organization).
	Owner      *string `json:"owner,omitempty"`
	Rank       int64   `json:"rank"`
	Stars      int64   `json:"stars"`
	StarsToday int64   `json:"starsToday"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubUserInput is the request body for GitHub User (github.user).
type GithubUserInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `company`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be empty on a profile that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GithubUserData is the data payload for GitHub User (github.user).
//
// GitHub user identity and basic public stats; richer profile fields (company, blog, location, twitterUsername, type, publicGists, createdUtc) are returned when available.
type GithubUserData struct {
	// AvatarURL: URL of the profile avatar image. Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	// Bio: Profile bio text.
	Bio string `json:"bio"`
	// Blog: Blog or website URL from the profile, or null when the source does not report it.
	Blog *string `json:"blog,omitempty"`
	// Company: Company listed on the profile, or null when the source does not report it.
	Company *string `json:"company,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Followers: Number of followers.
	Followers int64 `json:"followers"`
	// Following: Number of accounts the user follows.
	Following int64 `json:"following"`
	// ID: GitHub's numeric user id, as a string.
	ID *string `json:"id,omitempty"`
	// Location: Location listed on the profile, or null when the source does not report it.
	Location *string `json:"location,omitempty"`
	// Login: GitHub username (handle). Populated whenever the provider has data for the entity.
	Login string `json:"login"`
	// Name: Display name, or empty string if unset. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ProfileURL: Canonical GitHub profile URL.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// PublicGists: Count of public gists, or null when the source does not report it.
	PublicGists *int64 `json:"publicGists,omitempty"`
	// PublicRepos: Count of public repositories.
	PublicRepos int64 `json:"publicRepos"`
	// TwitterUsername: Linked X/Twitter username, or null when the source does not report it.
	TwitterUsername *string `json:"twitterUsername,omitempty"`
	// Type: "User" or "Organization", or null when the source does not report it.
	Type *string `json:"type,omitempty"`
}

// GithubUserActivityInput is the request body for GitHub User Activity (github.user_activity).
type GithubUserActivityInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response (pages backward by month).
	Cursor *string `json:"cursor,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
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
	// Year: Year of contribution activity to return (defaults to the current year).
	Year *string `json:"year,omitempty"`
}

// GithubUserActivityData is the data payload for GitHub User Activity (github.user_activity).
type GithubUserActivityData struct {
	// Activity: Populated whenever the provider has data for the entity.
	Activity []GithubUserActivityActivity `json:"activity"`
	// Month: Populated whenever the provider has data for the entity.
	Month string `json:"month"`
	// NextCursor: Opaque cursor for the next page of activity, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	NoActivity bool    `json:"noActivity"`
	// Username: Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	Year     int64  `json:"year"`
}

// GithubUserActivityActivity is a generated object type.
type GithubUserActivityActivity struct {
	// Items: The individual entries behind this activity summary. Empty when the upstream published no breakdown.
	Items []GithubUserActivityActivityItem `json:"items,omitempty"`
	// Summary: Populated whenever the provider has data for the entity.
	Summary string `json:"summary"`
}

// GithubUserActivityActivityItem is a generated object type.
type GithubUserActivityActivityItem struct {
	// Repo: Full repository name in owner/name form for this entry.
	Repo *string `json:"repo,omitempty"`
	// Text: The entry as GitHub renders it, e.g. "owner/repo 353 commits".
	Text *string `json:"text,omitempty"`
	// URL: Canonical URL of the repository for this entry.
	URL *string `json:"url,omitempty"`
}

// GithubUserContributionsInput is the request body for GitHub User Contributions (github.user_contributions).
type GithubUserContributionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Year: Calendar year of the contribution graph. Defaults to the current year.
	Year *int64 `json:"year,omitempty"`
}

// GithubUserContributionsData is the data payload for GitHub User Contributions (github.user_contributions).
type GithubUserContributionsData struct {
	// Days: Per-day contribution buckets for the year. Populated whenever the provider has data for the entity.
	Days []GithubUserContributionsDay `json:"days"`
	// Total: Total contributions across the year.
	Total int64 `json:"total"`
	// Username: GitHub username the contribution graph belongs to. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
	// Year: Calendar year of the contribution graph.
	Year int64 `json:"year"`
}

// GithubUserContributionsDay is a generated object type.
type GithubUserContributionsDay struct {
	// Count: Number of contributions on this day.
	Count int64 `json:"count"`
	// DateUtc: UTC epoch seconds at 00:00 UTC of the contribution day. Populated whenever the provider has data for the entity.
	DateUtc float64 `json:"dateUtc"`
	// Intensity: Heatmap level 0-4.
	Intensity int64 `json:"intensity"`
}

// GithubUserFollowersInput is the request body for GitHub User Followers (github.user_followers).
type GithubUserFollowersInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response (page number, defaults to 1).
	Cursor *string `json:"cursor,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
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

// GithubUserFollowersData is the data payload for GitHub User Followers (github.user_followers).
type GithubUserFollowersData struct {
	// Followers: Populated whenever the provider has data for the entity.
	Followers []GithubUserFollowersFollower `json:"followers"`
	// NextCursor: Opaque cursor for the next page of followers, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GithubUserFollowersFollower is a generated object type.
type GithubUserFollowersFollower struct {
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	ID        int64  `json:"id"`
	// Login: Populated whenever the provider has data for the entity.
	Login     string `json:"login"`
	SiteAdmin bool   `json:"siteAdmin"`
	// Type: Populated whenever the provider has data for the entity.
	Type string `json:"type"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubUserFollowingInput is the request body for GitHub User Following (github.user_following).
type GithubUserFollowingInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response (page number, defaults to 1).
	Cursor *string `json:"cursor,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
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

// GithubUserFollowingData is the data payload for GitHub User Following (github.user_following).
type GithubUserFollowingData struct {
	// Following: Populated whenever the provider has data for the entity.
	Following []GithubUserFollowingFollowing `json:"following"`
	// NextCursor: Opaque cursor for the next page of followed accounts, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
}

// GithubUserFollowingFollowing is a generated object type.
type GithubUserFollowingFollowing struct {
	// AvatarURL: Populated whenever the provider has data for the entity.
	AvatarURL string `json:"avatarUrl"`
	ID        int64  `json:"id"`
	// Login: Populated whenever the provider has data for the entity.
	Login     string `json:"login"`
	SiteAdmin bool   `json:"siteAdmin"`
	// Type: Populated whenever the provider has data for the entity.
	Type string `json:"type"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubUserPullRequestsInput is the request body for GitHub User Pull Requests (github.user_pull_requests).
type GithubUserPullRequestsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response (page number, defaults to 1).
	Cursor *string `json:"cursor,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Since: Only include pull requests created on or after this date (YYYY-MM-DD).
	Since *string `json:"since,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Until: Only include pull requests created on or before this date (YYYY-MM-DD).
	Until *string `json:"until,omitempty"`
}

// GithubUserPullRequestsData is the data payload for GitHub User Pull Requests (github.user_pull_requests).
type GithubUserPullRequestsData struct {
	// HasMore: Whether more pull requests are available beyond this page.
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of pull requests, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// PullRequests: The user's public pull requests for this page. Populated whenever the provider has data for the entity.
	PullRequests []GithubUserPullRequestsPullRequest `json:"pullRequests"`
}

// GithubUserPullRequestsPullRequest is a generated object type.
type GithubUserPullRequestsPullRequest struct {
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc float64 `json:"createdUtc"`
	// Repo: Repository the pull request targets, in owner/name form. Populated whenever the provider has data for the entity.
	Repo string `json:"repo"`
	// State: Pull request state (e.g. open, closed, merged). Populated whenever the provider has data for the entity.
	State string `json:"state"`
	// Title: Pull request title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Canonical URL of the pull request. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GithubUserRepositoriesInput is the request body for GitHub User Repositories (github.user_repositories).
type GithubUserRepositoriesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque pagination cursor from a previous response's nextCursor. Omit for the first page; pass it back to fetch the next page.
	Cursor *string `json:"cursor,omitempty"`
	// Direction: Sort direction, ascending or descending, paired with sort.
	Direction *string `json:"direction,omitempty"`
	// Handle: GitHub username.
	Handle string `json:"handle"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Sort: Repository ordering.
	Sort *string `json:"sort,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Type: Which repositories to include: owner (default), all, or member.
	Type *string `json:"type,omitempty"`
}

// GithubUserRepositoriesData is the data payload for GitHub User Repositories (github.user_repositories).
type GithubUserRepositoriesData struct {
	HasMore bool `json:"hasMore"`
	// NextCursor: Opaque cursor for the next page of repositories, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	// Repos: Populated whenever the provider has data for the entity.
	Repos []GithubUserRepositoriesRepo `json:"repos"`
}

// GithubUserRepositoriesRepo is a generated object type.
type GithubUserRepositoriesRepo struct {
	Archived bool `json:"archived"`
	// AvatarURL: URL of the repository owner's avatar image.
	AvatarURL *string `json:"avatarUrl,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// DefaultBranch: Name of the default branch.
	DefaultBranch *string `json:"defaultBranch,omitempty"`
	Description   string  `json:"description"`
	Fork          bool    `json:"fork"`
	Forks         int64   `json:"forks"`
	// FullName: Populated whenever the provider has data for the entity.
	FullName string `json:"fullName"`
	// Homepage: Project homepage URL, or empty string if none.
	Homepage *string `json:"homepage,omitempty"`
	// ID: GitHub's numeric repository id, as a string.
	ID       *string `json:"id,omitempty"`
	Language string  `json:"language"`
	// License: License name, or empty string if unlicensed.
	License *string `json:"license,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// OpenIssues: Count of open issues and pull requests.
	OpenIssues *int64 `json:"openIssues,omitempty"`
	// Owner: Login of the repository owner (user or organization).
	Owner *string `json:"owner,omitempty"`
	// Private: Whether the repository is private.
	Private *bool `json:"private,omitempty"`
	// ProfileURL: GitHub profile URL of the repository owner.
	ProfileURL *string `json:"profileUrl,omitempty"`
	PushedAt   string  `json:"pushedAt"`
	// Size: Repository size in kilobytes as reported by GitHub.
	Size  *int64 `json:"size,omitempty"`
	Stars int64  `json:"stars"`
	// Topics: Repository topic tags.
	Topics    []string `json:"topics,omitempty"`
	UpdatedAt string   `json:"updatedAt"`
	// URL: Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Watchers: Number of watchers.
	Watchers *int64 `json:"watchers,omitempty"`
}

// GithubNamespace exposes typed methods for the github platform.
type GithubNamespace struct {
	client *Client
}

// IssueComments calls GitHub Issue Comments (slug "github.issue_comments").
//
// List the comments on a GitHub issue or pull request by its URL, oldest first, with each commenter's login, their relationship to the repository, reactions and the comment text.
func (n *GithubNamespace) IssueComments(ctx context.Context, input GithubIssueCommentsInput, opts ...RequestOption) (*RunResult[GithubIssueCommentsData], error) {
	return runTyped[GithubIssueCommentsData](ctx, n.client, "github.issue_comments", input, opts...)
}

// IterIssueComments iterates items across pages for GitHub Issue Comments (slug "github.issue_comments").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the comments on a GitHub issue or pull request by its URL, oldest first, with each commenter's login, their relationship to the repository, reactions and the comment text.
func (n *GithubNamespace) IterIssueComments(ctx context.Context, input GithubIssueCommentsInput, opts ...RequestOption) *Paginator[GithubIssueCommentsComment, GithubIssueCommentsData] {
	return newPaginator[GithubIssueCommentsComment, GithubIssueCommentsData](n.client, "github.issue_comments", input, "comments", "nextCursor", opts...)
}

// Repository calls GitHub Repository (slug "github.repository").
//
// Fetch a GitHub repository's metadata by URL (stars, forks, language, topics, license, and timestamps).
func (n *GithubNamespace) Repository(ctx context.Context, input GithubRepositoryInput, opts ...RequestOption) (*RunResult[GithubRepositoryData], error) {
	return runTyped[GithubRepositoryData](ctx, n.client, "github.repository", input, opts...)
}

// RepositoryContributors calls GitHub Repository Contributors (slug "github.repository_contributors").
//
// List the people who have committed to a GitHub repository by repository URL, ordered by number of commits, with each contributor's login, profile URL and commit count. Look each one up with github.user for their profile, website and socials.
func (n *GithubNamespace) RepositoryContributors(ctx context.Context, input GithubRepositoryContributorsInput, opts ...RequestOption) (*RunResult[GithubRepositoryContributorsData], error) {
	return runTyped[GithubRepositoryContributorsData](ctx, n.client, "github.repository_contributors", input, opts...)
}

// RepositoryForks calls GitHub Repository Forks (slug "github.repository_forks").
//
// List the forks of a GitHub repository by repository URL, with each fork's owner, description, stars, language and last push. Sort by newest, oldest or most starred.
func (n *GithubNamespace) RepositoryForks(ctx context.Context, input GithubRepositoryForksInput, opts ...RequestOption) (*RunResult[GithubRepositoryForksData], error) {
	return runTyped[GithubRepositoryForksData](ctx, n.client, "github.repository_forks", input, opts...)
}

// RepositoryIssues calls GitHub Repository Issues (slug "github.repository_issues").
//
// List a GitHub repository's issues and pull requests by repository URL (GitHub lists pull requests as issues), with each one's author, state, labels, counts and body. Filter by state, sort and update date.
func (n *GithubNamespace) RepositoryIssues(ctx context.Context, input GithubRepositoryIssuesInput, opts ...RequestOption) (*RunResult[GithubRepositoryIssuesData], error) {
	return runTyped[GithubRepositoryIssuesData](ctx, n.client, "github.repository_issues", input, opts...)
}

// RepositoryReadme calls GitHub Repository README (slug "github.repository_readme").
//
// Get a GitHub repository's README by repository URL, as the Markdown text the maintainers wrote, with its file name, path and size. Use it to learn what a project does, which models and tools it uses, and how to reach its authors.
func (n *GithubNamespace) RepositoryReadme(ctx context.Context, input GithubRepositoryReadmeInput, opts ...RequestOption) (*RunResult[GithubRepositoryReadmeData], error) {
	return runTyped[GithubRepositoryReadmeData](ctx, n.client, "github.repository_readme", input, opts...)
}

// RepositoryReleases calls GitHub Repository Releases (slug "github.repository_releases").
//
// List releases of a public GitHub repository by URL, with version tags, release notes, publication dates and downloadable assets.
func (n *GithubNamespace) RepositoryReleases(ctx context.Context, input GithubRepositoryReleasesInput, opts ...RequestOption) (*RunResult[GithubRepositoryReleasesData], error) {
	return runTyped[GithubRepositoryReleasesData](ctx, n.client, "github.repository_releases", input, opts...)
}

// SearchIssues calls GitHub Issue and PR Search (slug "github.search_issues").
//
// Search issues and pull requests across GitHub with GitHub's own search syntax (repo:, is:pr, is:issue, author:, label:, created:...), with each result's author, state, labels, counts and body. Use it to find who opens issues and pull requests on a repository.
func (n *GithubNamespace) SearchIssues(ctx context.Context, input GithubSearchIssuesInput, opts ...RequestOption) (*RunResult[GithubSearchIssuesData], error) {
	return runTyped[GithubSearchIssuesData](ctx, n.client, "github.search_issues", input, opts...)
}

// TrendingDevelopers calls GitHub Trending Developers (slug "github.trending_developers").
//
// List trending GitHub developers (rank, username, name, avatar, and their most popular repository), optionally filtered by programming language and time range.
func (n *GithubNamespace) TrendingDevelopers(ctx context.Context, input GithubTrendingDevelopersInput, opts ...RequestOption) (*RunResult[GithubTrendingDevelopersData], error) {
	return runTyped[GithubTrendingDevelopersData](ctx, n.client, "github.trending_developers", input, opts...)
}

// TrendingRepositories calls GitHub Trending Repositories (slug "github.trending_repositories").
//
// List GitHub Trending repositories (rank, stars, stars gained today, language, and description), filterable by language and time window.
func (n *GithubNamespace) TrendingRepositories(ctx context.Context, input GithubTrendingRepositoriesInput, opts ...RequestOption) (*RunResult[GithubTrendingRepositoriesData], error) {
	return runTyped[GithubTrendingRepositoriesData](ctx, n.client, "github.trending_repositories", input, opts...)
}

// User calls GitHub User (slug "github.user").
//
// Fetch a GitHub user's public profile by handle (name, bio, company, location, followers, and repo counts).
func (n *GithubNamespace) User(ctx context.Context, input GithubUserInput, opts ...RequestOption) (*RunResult[GithubUserData], error) {
	return runTyped[GithubUserData](ctx, n.client, "github.user", input, opts...)
}

// UserActivity calls GitHub User Activity (slug "github.user_activity").
//
// List a GitHub user's public contribution activity by handle (grouped monthly summaries of commits, pull requests, and issues with repository links) for a given year.
func (n *GithubNamespace) UserActivity(ctx context.Context, input GithubUserActivityInput, opts ...RequestOption) (*RunResult[GithubUserActivityData], error) {
	return runTyped[GithubUserActivityData](ctx, n.client, "github.user_activity", input, opts...)
}

// IterUserActivity iterates items across pages for GitHub User Activity (slug "github.user_activity").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a GitHub user's public contribution activity by handle (grouped monthly summaries of commits, pull requests, and issues with repository links) for a given year.
func (n *GithubNamespace) IterUserActivity(ctx context.Context, input GithubUserActivityInput, opts ...RequestOption) *Paginator[GithubUserActivityActivity, GithubUserActivityData] {
	return newPaginator[GithubUserActivityActivity, GithubUserActivityData](n.client, "github.user_activity", input, "activity", "nextCursor", opts...)
}

// UserContributions calls GitHub User Contributions (slug "github.user_contributions").
//
// Fetch a GitHub user's contribution graph for a year (total contributions plus per-day counts and heatmap intensity).
func (n *GithubNamespace) UserContributions(ctx context.Context, input GithubUserContributionsInput, opts ...RequestOption) (*RunResult[GithubUserContributionsData], error) {
	return runTyped[GithubUserContributionsData](ctx, n.client, "github.user_contributions", input, opts...)
}

// UserFollowers calls GitHub User Followers (slug "github.user_followers").
//
// List a GitHub user's followers by handle (each follower's login, type, avatar, and profile URL) with pagination.
func (n *GithubNamespace) UserFollowers(ctx context.Context, input GithubUserFollowersInput, opts ...RequestOption) (*RunResult[GithubUserFollowersData], error) {
	return runTyped[GithubUserFollowersData](ctx, n.client, "github.user_followers", input, opts...)
}

// IterUserFollowers iterates items across pages for GitHub User Followers (slug "github.user_followers").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a GitHub user's followers by handle (each follower's login, type, avatar, and profile URL) with pagination.
func (n *GithubNamespace) IterUserFollowers(ctx context.Context, input GithubUserFollowersInput, opts ...RequestOption) *Paginator[GithubUserFollowersFollower, GithubUserFollowersData] {
	return newPaginator[GithubUserFollowersFollower, GithubUserFollowersData](n.client, "github.user_followers", input, "followers", "nextCursor", opts...)
}

// UserFollowing calls GitHub User Following (slug "github.user_following").
//
// List the GitHub users a given user follows by handle (each account's login, type, avatar, and profile URL) with pagination.
func (n *GithubNamespace) UserFollowing(ctx context.Context, input GithubUserFollowingInput, opts ...RequestOption) (*RunResult[GithubUserFollowingData], error) {
	return runTyped[GithubUserFollowingData](ctx, n.client, "github.user_following", input, opts...)
}

// IterUserFollowing iterates items across pages for GitHub User Following (slug "github.user_following").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List the GitHub users a given user follows by handle (each account's login, type, avatar, and profile URL) with pagination.
func (n *GithubNamespace) IterUserFollowing(ctx context.Context, input GithubUserFollowingInput, opts ...RequestOption) *Paginator[GithubUserFollowingFollowing, GithubUserFollowingData] {
	return newPaginator[GithubUserFollowingFollowing, GithubUserFollowingData](n.client, "github.user_following", input, "following", "nextCursor", opts...)
}

// UserPullRequests calls GitHub User Pull Requests (slug "github.user_pull_requests").
//
// List a GitHub user's public pull requests by handle (title, repository, state, creation date, and URL) with optional date filtering and pagination.
func (n *GithubNamespace) UserPullRequests(ctx context.Context, input GithubUserPullRequestsInput, opts ...RequestOption) (*RunResult[GithubUserPullRequestsData], error) {
	return runTyped[GithubUserPullRequestsData](ctx, n.client, "github.user_pull_requests", input, opts...)
}

// IterUserPullRequests iterates items across pages for GitHub User Pull Requests (slug "github.user_pull_requests").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a GitHub user's public pull requests by handle (title, repository, state, creation date, and URL) with optional date filtering and pagination.
func (n *GithubNamespace) IterUserPullRequests(ctx context.Context, input GithubUserPullRequestsInput, opts ...RequestOption) *Paginator[GithubUserPullRequestsPullRequest, GithubUserPullRequestsData] {
	return newPaginator[GithubUserPullRequestsPullRequest, GithubUserPullRequestsData](n.client, "github.user_pull_requests", input, "pullRequests", "nextCursor", opts...)
}

// UserRepositories calls GitHub User Repositories (slug "github.user_repositories").
//
// List a GitHub user's public repositories (name, description, language, stars, and forks) with sorting and cursor pagination.
func (n *GithubNamespace) UserRepositories(ctx context.Context, input GithubUserRepositoriesInput, opts ...RequestOption) (*RunResult[GithubUserRepositoriesData], error) {
	return runTyped[GithubUserRepositoriesData](ctx, n.client, "github.user_repositories", input, opts...)
}

// IterUserRepositories iterates items across pages for GitHub User Repositories (slug "github.user_repositories").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a GitHub user's public repositories (name, description, language, stars, and forks) with sorting and cursor pagination.
func (n *GithubNamespace) IterUserRepositories(ctx context.Context, input GithubUserRepositoriesInput, opts ...RequestOption) *Paginator[GithubUserRepositoriesRepo, GithubUserRepositoriesData] {
	return newPaginator[GithubUserRepositoriesRepo, GithubUserRepositoriesData](n.client, "github.user_repositories", input, "repos", "nextCursor", opts...)
}
