// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// GoogleAiModeInput is the request body for Google AI Mode (google.ai_mode).
type GoogleAiModeInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Prompt: The question or prompt to answer with Google AI Mode.
	Prompt string `json:"prompt"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleAiModeData is the data payload for Google AI Mode (google.ai_mode).
type GoogleAiModeData struct {
	// Answer: The answer as plain text, as Google generated it for this search. Length and coverage vary between searches on the same prompt. Populated whenever the provider has data for the entity.
	Answer string `json:"answer"`
	// AnswerMarkdown: The answer in Markdown when Google returns a Markdown rendering, otherwise the same text as answer. Populated whenever the provider has data for the entity.
	AnswerMarkdown string `json:"answerMarkdown"`
	// Citations: The sources Google cited for this search, in the order it returned them. Google recomputes the set per search, so counts and membership vary between calls on the same prompt.
	Citations []GoogleAiModeCitation `json:"citations"`
	// Prompt: The prompt answered by the upstream search experience. Populated whenever the provider has data for the entity.
	Prompt string `json:"prompt"`
}

// GoogleAiModeCitation is a generated object type.
type GoogleAiModeCitation struct {
	// Title: The cited source title.
	Title string `json:"title"`
	// URL: The cited source URL.
	URL string `json:"url"`
}

// GoogleAiOverviewInput is the request body for Google AI Overview (google.ai_overview).
type GoogleAiOverviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Prompt: The question or prompt to answer with a Google AI Overview.
	Prompt string `json:"prompt"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `scrapedAt`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleAiOverviewData is the data payload for Google AI Overview (google.ai_overview).
type GoogleAiOverviewData struct {
	// Answer: The AI Overview answer as plain text, as generated for this scrape. Populated whenever the provider has data for the entity.
	Answer string `json:"answer"`
	// AnswerMarkdown: The same answer in Markdown, preserving the headings and lists Google rendered. Populated whenever the provider has data for the entity.
	AnswerMarkdown string `json:"answerMarkdown"`
	// Citations: Every source Google listed with a usable URL for this overview, in Google's own order. References without a URL are omitted. This is the full list behind the overview, not only the few sources Google renders inline before the list is expanded, so it is routinely longer than what a reader sees at a glance.
	Citations []GoogleAiOverviewCitation `json:"citations"`
	// Language: Two-letter language code the overview was generated in.
	Language *string `json:"language,omitempty"`
	// Prompt: The prompt Google answered. Populated whenever the provider has data for the entity.
	Prompt string `json:"prompt"`
	// ScrapedAt: When this overview was captured, ISO 8601 UTC. Because Google regenerates the overview per search, this identifies which generation the other fields describe.
	ScrapedAt *string `json:"scrapedAt,omitempty"`
}

// GoogleAiOverviewCitation is a generated object type.
type GoogleAiOverviewCitation struct {
	// Index: Google's position for this source within the overview, starting at 1.
	Index *int64 `json:"index,omitempty"`
	// Title: The cited source title as Google presented it, which may carry a trailing date and snippet.
	Title string `json:"title"`
	// URL: The cited source URL. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL.
	URL string `json:"url"`
}

// GoogleAiOverviewPreviewInput is the request body for Google AI Overview Preview (google.ai_overview_preview).
type GoogleAiOverviewPreviewInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Prompt: The question or prompt to search Google for.
	Prompt string `json:"prompt"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleAiOverviewPreviewData is the data payload for Google AI Overview Preview (google.ai_overview_preview).
type GoogleAiOverviewPreviewData struct {
	// Answer: The overview text visible before Show more, as plain text. Google cuts the preview where the fold falls, so it often ends mid-sentence. When Google shows the whole overview with no Show more button, this is the whole overview. Populated whenever the provider has data for the entity.
	Answer string `json:"answer"`
	// Citations: The sources linked in the visible part of the overview, in page order. This is only what shows before Show more, so it is usually shorter than the full source list google.ai_overview returns. Populated whenever the provider has data for the entity.
	Citations []GoogleAiOverviewPreviewCitation `json:"citations"`
	// Prompt: The prompt Google answered. Populated whenever the provider has data for the entity.
	Prompt string `json:"prompt"`
}

// GoogleAiOverviewPreviewCitation is a generated object type.
type GoogleAiOverviewPreviewCitation struct {
	// Index: The link's position in the visible overview, starting at 1.
	Index *int64 `json:"index,omitempty"`
	// Title: The link text or source name Google showed. Empty when Google showed the link without text.
	Title string `json:"title"`
	// URL: The linked source URL.
	URL string `json:"url"`
}

// GoogleAutocompleteInput is the request body for Google Autocomplete (google.autocomplete).
type GoogleAutocompleteInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Gl: Two-letter country code for result localization (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Two-letter interface and results language code for the suggestions (e.g. en, es, de).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The partial Google search query.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleAutocompleteData is the data payload for Google Autocomplete (google.autocomplete).
type GoogleAutocompleteData struct {
	// Query: The partial query that was searched.
	Query string `json:"query"`
	// Suggestions: Autocomplete suggestion records. Populated whenever the provider has data for the entity.
	Suggestions []GoogleAutocompleteSuggestion `json:"suggestions"`
}

// GoogleAutocompleteSuggestion is a generated object type.
type GoogleAutocompleteSuggestion struct {
	// Value: Suggested query text. Populated whenever the provider has data for the entity.
	Value string `json:"value"`
}

// GoogleEventsInput is the request body for Google Events (google.events).
type GoogleEventsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Location: City, region or country to search around when the query names no place, e.g. Austin, Texas. Add the region or country after a comma to pick one of several places with the same name.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: What to look for, e.g. concerts in austin or tech conferences in san francisco. A place written into the query localizes the search, and then location has no effect.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleEventsData is the data payload for Google Events (google.events).
type GoogleEventsData struct {
	// Items: Every event Google shows for the query, in Google's order. Google returns them all on one page.
	Items []GoogleEventsItem `json:"items"`
}

// GoogleEventsItem is a generated object type.
//
// One Google Events listing.
type GoogleEventsItem struct {
	// Address: Where the event is, usually the city and region, e.g. Austin, TX.
	Address *string `json:"address,omitempty"`
	// Category: Kind of event Google gives, e.g. Rock concert.
	Category *string `json:"category,omitempty"`
	// DateText: Day of the event as Google displays it, e.g. Fri, Dec 11, Today or Tomorrow.
	DateText *string `json:"dateText,omitempty"`
	// EntityID: Google Knowledge Graph id of the event, e.g. /g/11zfk2kv87.
	EntityID *string `json:"entityId,omitempty"`
	// Image: Event thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// IsFree: True when Google marks the event free. Null when Google says nothing about it.
	IsFree *bool `json:"isFree,omitempty"`
	// Link: Event or ticket page on the site that lists it, exactly as Google links it. Null when Google links none.
	Link *string `json:"link,omitempty"`
	// Position: 1-based rank of the event in Google's list.
	Position *int64 `json:"position,omitempty"`
	// Price: Numeric price in the currency of priceText, e.g. 28. Null when Google shows no numeric price.
	Price *float64 `json:"price,omitempty"`
	// PriceText: Price as Google displays it, with its currency, e.g. $28 or Free. Null when Google shows no price.
	PriceText *string `json:"priceText,omitempty"`
	// Seller: Domain of the site that link points to, e.g. ticketmaster.com.
	Seller *string `json:"seller,omitempty"`
	// StartText: Start date and time as Google displays it, in the venue's local time and without a year, e.g. Dec 11, 9:00 PM. Only the date when Google shows no time.
	StartText *string `json:"startText,omitempty"`
	// Title: Event name. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Venue: Name of the venue.
	Venue *string `json:"venue,omitempty"`
	// VenueEntityID: Google Knowledge Graph id of the venue, e.g. /m/05yxfd8.
	VenueEntityID *string `json:"venueEntityId,omitempty"`
	// VenueMapURL: Google Maps link to the venue.
	VenueMapURL *string `json:"venueMapUrl,omitempty"`
}

// GoogleImagesInput is the request body for Google Images (google.images).
type GoogleImagesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Autocorrect: Toggle Google spelling autocorrect (default true). Set false to search the exact query without correction.
	Autocorrect *bool `json:"autocorrect,omitempty"`
	// Gl: Two-letter country code for result localization (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Two-letter interface and results language code (e.g. en, es, de).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of images to return (1-100, default 20). Requests for 10 results or fewer are billed at a lower rate than larger requests.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Fine-grained location for result localization, given as a canonical Google location string (e.g. 'New York, United States', 'London, United Kingdom'). More specific than the country-level gl.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Image search query (e.g. golden gate bridge at sunset).
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: Restrict results to a recent time window: 1h, 1d, 7d, 1y, or all. Default all (no time restriction).
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleImagesData is the data payload for Google Images (google.images).
type GoogleImagesData struct {
	// Items: Image result records: image URL, dimensions, title, and the source page it appears on. Populated whenever the provider has data for the entity.
	Items []GoogleImagesItem `json:"items"`
}

// GoogleImagesItem is a generated object type.
type GoogleImagesItem struct {
	// Height: Full image height in pixels.
	Height *int64 `json:"height,omitempty"`
	// Position: One-based position of this image in Google's result order.
	Position *int64 `json:"position,omitempty"`
	// Source: Host domain of the page the image appears on. Populated whenever the provider has data for the entity.
	Source *string `json:"source,omitempty"`
	// SourceURL: URL of the page the image appears on. Populated whenever the provider has data for the entity.
	SourceURL *string `json:"sourceUrl,omitempty"`
	// ThumbnailURL: URL to a thumbnail of the image.
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	// Title: Image result title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Direct URL to the full-size image. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Width: Full image width in pixels.
	Width *int64 `json:"width,omitempty"`
}

// GoogleJobInput is the request body for Google Job (google.job).
type GoogleJobInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// ListingToken: The listingToken of one listing in a google.jobs response.
	ListingToken string `json:"listingToken"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleJobData is the data payload for Google Job (google.job).
//
// One Google Jobs listing with apply links and employer ratings.
type GoogleJobData struct {
	// ApplyOptions: Where the job can be applied for. Populated whenever the provider has data for the entity.
	ApplyOptions []GoogleJobApplyOption `json:"applyOptions,omitempty"`
	// CompanyName: Hiring company. Populated whenever the provider has data for the entity.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyRatings: The employer's ratings on review sites, as Google shows them; empty when Google shows none.
	CompanyRatings []GoogleJobCompanyRating `json:"companyRatings,omitempty"`
	// Description: The whole job description Google holds, as plain text. A few postings reach Google already shortened by the job board and end in [...]. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Extensions: The posting details Google shows, in its order and wording, e.g. ["7 days ago", "Full-time", "Health insurance"]: when it was posted, pay, job type and benefits, each only when Google shows it.
	Extensions []string `json:"extensions,omitempty"`
	// JobID: Google's id for the listing.
	JobID *string `json:"jobId,omitempty"`
	// Location: Job location as Google shows it, e.g. Chicago, IL.
	Location *string `json:"location,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Via: The site Google found the listing on, e.g. LinkedIn or Indeed.
	Via *string `json:"via,omitempty"`
}

// GoogleJobApplyOption is a generated object type.
type GoogleJobApplyOption struct {
	// Title: Label, e.g. Apply on LinkedIn.
	Title *string `json:"title,omitempty"`
	// URL: Apply link with Google's tracking parameters removed. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL.
	URL *string `json:"url,omitempty"`
}

// GoogleJobCompanyRating is a generated object type.
type GoogleJobCompanyRating struct {
	// Rating: Employer star rating on that site.
	Rating *float64 `json:"rating,omitempty"`
	// Reviews: Number of reviews on that site. Rounded when Google shows an abbreviated count: 8.9K becomes 8900.
	Reviews *int64 `json:"reviews,omitempty"`
	// Source: Review site, e.g. Glassdoor or Indeed.
	Source *string `json:"source,omitempty"`
	// URL: The employer's page on that site, with Google's tracking parameters removed. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL.
	URL *string `json:"url,omitempty"`
}

// GoogleJobsInput is the request body for Google Jobs (google.jobs).
type GoogleJobsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Opaque cursor from a previous response's nextCursor. Send it with the same query, location, gl and hl to get the next page of about 10 listings; it expires about an hour after it was issued, after which you start again from page 1.
	Cursor *string `json:"cursor,omitempty"`
	// Gl: Two-letter country code to search in (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Language code for the listings and their details (e.g. en, de, es).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Location: City, region or country to search around, e.g. Chicago, IL or London. Google may include nearby places.
	Location *string `json:"location,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Job title or keywords to search, e.g. registered nurse. A place written into the query ("barista in Austin, TX") also localizes the search.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleJobsData is the data payload for Google Jobs (google.jobs).
type GoogleJobsData struct {
	// Items: Job listings in Google's order. Populated whenever the provider has data for the entity.
	Items []GoogleJobsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page of listings, or null when there are no more. Pass it back as cursor with the same query, location, gl and hl.
	NextCursor *string `json:"nextCursor,omitempty"`
}

// GoogleJobsItem is a generated object type.
//
// One Google Jobs listing.
type GoogleJobsItem struct {
	// ApplyOptions: Where the job can be applied for. Populated whenever the provider has data for the entity.
	ApplyOptions []GoogleJobsItemApplyOption `json:"applyOptions,omitempty"`
	// CompanyName: Hiring company. Populated whenever the provider has data for the entity.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Job description as plain text. Usually the full text, but for some listings (seen on German searches) Google shows only an excerpt of about 400 characters that can stop mid-word; google.job with this listing's listingToken returns the whole description Google holds. Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// Extensions: The posting details Google shows, in its order and wording, e.g. ["2 days ago", "36.50-58.40 an hour", "Full-time", "Health insurance"]: when it was posted, pay, job type and benefits, each only when Google shows it. Populated whenever the provider has data for the entity.
	Extensions []string `json:"extensions,omitempty"`
	// JobID: Google's id for the listing. Populated whenever the provider has data for the entity.
	JobID *string `json:"jobId,omitempty"`
	// ListingToken: Token for this listing; pass it to google.job as listingToken for the listing with employer ratings. Populated whenever the provider has data for the entity.
	ListingToken *string `json:"listingToken,omitempty"`
	// Location: Job location as Google shows it, e.g. Chicago, IL. Populated whenever the provider has data for the entity.
	Location *string `json:"location,omitempty"`
	// Position: 1-based rank of the listing across pages (page 2 starts at 11).
	Position *int64 `json:"position,omitempty"`
	// Title: Job title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Via: The site Google found the listing on, e.g. LinkedIn or Indeed. Populated whenever the provider has data for the entity.
	Via *string `json:"via,omitempty"`
}

// GoogleJobsItemApplyOption is a generated object type.
type GoogleJobsItemApplyOption struct {
	// Title: Label, e.g. Apply on LinkedIn.
	Title *string `json:"title,omitempty"`
	// URL: Apply link with Google's tracking parameters removed. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL.
	URL *string `json:"url,omitempty"`
}

// GoogleLensInput is the request body for Google Lens (google.lens).
type GoogleLensInput struct {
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
	// URL: Public URL of the image to search with.
	URL string `json:"url"`
}

// GoogleLensData is the data payload for Google Lens (google.lens).
type GoogleLensData struct {
	// Results: Visual match result records. Populated whenever the provider has data for the entity.
	Results []GoogleLensResult `json:"results"`
	// URL: The input image URL that was searched.
	URL string `json:"url"`
}

// GoogleLensResult is a generated object type.
type GoogleLensResult struct {
	// Image: Matched image URL.
	Image *string `json:"image,omitempty"`
	// Link: URL to the matching web page. Populated whenever the provider has data for the entity.
	Link string `json:"link"`
	// Source: Source site name.
	Source *string `json:"source,omitempty"`
	// ThumbnailURL: Thumbnail image URL for the match.
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	// Title: Title of the matching web page. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// GoogleLocalServicesInput is the request body for Google Local Services (google.local_services).
type GoogleLocalServicesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of businesses to return (1-20, default 20). Google lists at most 20 businesses for one service in one city, so there are no further pages.
	Limit *int64 `json:"limit,omitempty"`
	// Location: The US city to search, with its state (e.g. Denver, CO or Austin, TX).
	Location string `json:"location"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The service to find businesses for, in everyday words (e.g. plumber, electrician, house cleaning, roofer).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `yearsInBusiness` or `hours`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a business that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleLocalServicesData is the data payload for Google Local Services (google.local_services).
type GoogleLocalServicesData struct {
	// Items: Businesses Google lists in Local Services ads for the service and location, in Google's order. Populated whenever the provider has data for the entity.
	Items []GoogleLocalServicesItem `json:"items"`
}

// GoogleLocalServicesItem is a generated object type.
type GoogleLocalServicesItem struct {
	// Bid: Google Local Services business id (bid). Populated whenever the provider has data for the entity.
	Bid *string `json:"bid,omitempty"`
	// Category: Google's service category for the business (e.g. Plumbers, Electricians). Populated whenever the provider has data for the entity.
	Category *string `json:"category,omitempty"`
	// Cid: Google customer id (cid) of the business. Populated whenever the provider has data for the entity.
	Cid *string `json:"cid,omitempty"`
	// Highlights: Selling points the business lists, such as Flat rate pricing or Free in-home estimate. Null when this source does not report them.
	Highlights []string `json:"highlights,omitempty"`
	// Hours: Opening status as Google shows it at request time (e.g. Open 24 hours). Null when this source does not report it.
	Hours *string `json:"hours,omitempty"`
	// Image: Business logo or photo URL. Null when the business has none or this source does not report it.
	Image *string `json:"image,omitempty"`
	// IsOpenNow: Whether the business was open when the request ran, as Google shows it. Null when this source does not report it.
	IsOpenNow *bool `json:"isOpenNow,omitempty"`
	// Name: Business name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Business phone number in E.164 format (e.g. +17205550123). Populated whenever the provider has data for the entity.
	Phone *string `json:"phone,omitempty"`
	// Pid: Google Local Services provider id (pid). Null when Google assigns none, which is common.
	Pid *string `json:"pid,omitempty"`
	// Position: 1-based position of the business in Google's list. Populated whenever the provider has data for the entity.
	Position *int64 `json:"position,omitempty"`
	// ProfileURL: The business's Google Local Services profile page. Populated whenever the provider has data for the entity.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// Rating: Average Google star rating out of 5. Null for a business with no reviews yet. Populated whenever the provider has data for the entity.
	Rating *float64 `json:"rating,omitempty"`
	// ResponseTime: How quickly the business usually replies, as Google shows it (e.g. Typically replies in 15 min). Null when Google shows none or this source does not report it.
	ResponseTime *string `json:"responseTime,omitempty"`
	// ReviewCount: Number of Google reviews behind the rating. Null for a business with no reviews yet. Populated whenever the provider has data for the entity.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// ServiceArea: The area Google says the business serves (e.g. Denver). Populated whenever the provider has data for the entity.
	ServiceArea *string `json:"serviceArea,omitempty"`
	// YearsInBusiness: Years in business as Google shows it ("8+ years in business" reads 8). Null when Google shows none or this source does not report it.
	YearsInBusiness *int64 `json:"yearsInBusiness,omitempty"`
}

// GoogleNewsInput is the request body for Google News (google.news).
type GoogleNewsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Gl: Two-letter country code for result localization (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Two-letter interface and results language code (e.g. en, es, de).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Requested article count (1-20, default 20). Google News returns its latest matching articles and may return more or fewer than requested. Price is flat per request.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Fine-grained location for result localization, given as a canonical Google location string (e.g. 'New York, United States', 'London, United Kingdom'). More specific than the country-level gl.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: News search query; supports operators like '-', 'OR', and 'site:' (e.g. bitcoin site:cnn.com).
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `authors`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an article that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: How far back to search, written as a count plus a unit: h hours, d days, w weeks, m months, y years. So 2h is the last two hours, 30d the last thirty days, 6m the last six months. Omit this field, or send 'all', to search without a time limit.
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleNewsData is the data payload for Google News (google.news).
type GoogleNewsData struct {
	// Items: Article records: headline, source name, article link, and publish time. Populated whenever the provider has data for the entity.
	Items []GoogleNewsItem `json:"items"`
}

// GoogleNewsItem is a generated object type.
type GoogleNewsItem struct {
	// Authors: Names of the article's authors as Google News credits them. Null when Google News credits no author or the source that answered does not report authors. Name authors in requireFields to be served only by a source that reports them.
	Authors []string `json:"authors,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Some sources only show a relative age such as "4 days ago", so the value is estimated from it and can be off by up to the label's unit (a day, a week, a month). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Image: Thumbnail image URL for the article. The query string carries the image identity, so it is kept.
	Image *string `json:"image,omitempty"`
	// Snippet: Article snippet when available.
	Snippet *string `json:"snippet,omitempty"`
	// Source: Publisher name. Populated whenever the provider has data for the entity.
	Source *string `json:"source,omitempty"`
	// Title: Article headline. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Article link. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// GooglePatentsInput is the request body for Google Patents (google.patents).
type GooglePatentsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Google Patents search query.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `image`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a patent that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GooglePatentsData is the data payload for Google Patents (google.patents).
type GooglePatentsData struct {
	// Query: The query that was searched.
	Query string `json:"query"`
	// Results: Patent result records.
	Results []GooglePatentsResult `json:"results"`
}

// GooglePatentsResult is a generated object type.
type GooglePatentsResult struct {
	// Assignee: Patent assignee.
	Assignee *string `json:"assignee,omitempty"`
	// FiledUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	FiledUtc *float64 `json:"filedUtc,omitempty"`
	// GrantedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	GrantedUtc *float64 `json:"grantedUtc,omitempty"`
	// Image: First patent figure thumbnail image URL.
	Image *string `json:"image,omitempty"`
	// Inventor: Named inventor or inventors.
	Inventor *string `json:"inventor,omitempty"`
	// Language: Two-letter language code of the patent document.
	Language *string `json:"language,omitempty"`
	// Link: URL to the patent. Populated whenever the provider has data for the entity.
	Link string `json:"link"`
	// PdfURL: URL to an available patent PDF.
	PdfURL *string `json:"pdfUrl,omitempty"`
	// PriorityUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PriorityUtc *float64 `json:"priorityUtc,omitempty"`
	// PublicationNumber: Patent publication number (e.g. US11303135B2). Populated whenever the provider has data for the entity.
	PublicationNumber string `json:"publicationNumber"`
	// PublishedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PublishedUtc *float64 `json:"publishedUtc,omitempty"`
	// Snippet: Short patent description snippet.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Patent title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// GoogleResolveLinksInput is the request body for Google Resolve Links (google.resolve_links).
type GoogleResolveLinksInput struct {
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
	// URLs: Google redirect links to resolve, as Google search, video, jobs or AI Overview results return them: https://www.google.com/goto?url=... or https://google.com/goto?url=....
	URLs []string `json:"urls"`
}

// GoogleResolveLinksData is the data payload for Google Resolve Links (google.resolve_links).
type GoogleResolveLinksData struct {
	// Results: One entry per link sent, in the order sent. A call in which no link resolves fails instead of returning entries. Populated whenever the provider has data for the entity.
	Results []GoogleResolveLinksResult `json:"results"`
}

// GoogleResolveLinksResult is a generated object type.
type GoogleResolveLinksResult struct {
	// GotoURL: The Google redirect link as sent. A link sent as https://google.com/goto?url=... may come back as https://www.google.com/goto?url=..., the same link. Populated whenever the provider has data for the entity.
	GotoURL string `json:"gotoUrl"`
	// Resolved: Whether the destination was found. When false, url is null.
	Resolved bool `json:"resolved"`
	// URL: The destination URL the link points to, or null when Google did not reveal it. Populated whenever the provider has data for the entity.
	URL *string `json:"url"`
}

// GoogleScholarInput is the request body for Google Scholar (google.scholar).
type GoogleScholarInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Google Scholar search query.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// GoogleScholarData is the data payload for Google Scholar (google.scholar).
type GoogleScholarData struct {
	// Query: The query that was searched.
	Query string `json:"query"`
	// Results: Academic paper result records.
	Results []GoogleScholarResult `json:"results"`
}

// GoogleScholarResult is a generated object type.
type GoogleScholarResult struct {
	// CitedBy: Number of citations reported by Google Scholar.
	CitedBy *int64 `json:"citedBy,omitempty"`
	// ID: Result identifier.
	ID *string `json:"id,omitempty"`
	// Link: URL to the paper. Populated whenever the provider has data for the entity.
	Link string `json:"link"`
	// PdfURL: URL to an available PDF.
	PdfURL *string `json:"pdfUrl,omitempty"`
	// PublicationInfo: Authors, venue, and publication year.
	PublicationInfo *string `json:"publicationInfo,omitempty"`
	// Snippet: Short paper description snippet.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Paper title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// Year: Publication year.
	Year *int64 `json:"year,omitempty"`
}

// GoogleSearchInput is the request body for Google Search (google.search).
type GoogleSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Autocorrect: Toggle Google spelling autocorrect (default true). Set false to search the exact query without correction.
	Autocorrect *bool `json:"autocorrect,omitempty"`
	// Gl: Two-letter country code for result localization (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Two-letter interface and results language code (e.g. en, es, de).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Page size to ask for. Google returns about 10 organic results per page and stopped honoring larger counts in September 2025, so a limit above 10 still returns about 10. Some sources return their whole page of about 10 whatever limit says: a page is never trimmed after the call. To go deeper, send page (about 10 results per page, each billed as a request) or use google.search_100, which returns up to about 30 ranked results (Google's first three pages) in a single call for one charge. Price is flat per request.
	Limit *int64 `json:"limit,omitempty"`
	// Location: Fine-grained location to localize results to, more specific than the country-level gl. Send it as an Active Canonical Name from Google's geo-target list: place, then each parent region, then country, with no space after each comma, e.g. 'New York,New York,United States', 'Austin,Texas,United States', 'London,England,United Kingdom'. Common variations are translated to that name when they point to exactly one place: spaces after commas, missing accents, a US state abbreviation ('Orlando, FL, United States'), or a skipped region ('Sydney, Australia'). A value that names no place, or more than one, is rejected rather than quietly searched from somewhere else.
	Location *string `json:"location,omitempty"`
	// Page: Which page of about 10 organic results to return, starting at 1. Send page 2, 3, ... to walk deeper; each page is billed as one request. Past page 1, a query restricted with site: is served only by sources that keep the restriction on later pages.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Google search query.
	Query string `json:"query"`
	// RequireDirectLinks: Optional, default false: the cheapest source serves, and its results may include Google redirect links (google.com/goto) in place of the destination URL. Set true to receive only direct destination URLs. This can raise the price you are quoted and charged, because only sources that return direct links may serve, and the request is refused with no charge if every source returns redirect links.
	RequireDirectLinks *bool `json:"requireDirectLinks,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `relatedSearches` or `publishedUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a search or a result that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now. On this endpoint, a source marked `byName` in `lanes` serves only requests that name it in `source`: a request that does not name it is never answered by it, even when every other source fails, except a next page continuing a cursor it issued. Its results can differ from the other sources', so name it after testing it.
	Source []string `json:"source,omitempty"`
	// Timeframe: Restrict results to a recent time window: 1h, 1d, 7d, 1y, or all. Default all (no time restriction).
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleSearchData is the data payload for Google Search (google.search).
type GoogleSearchData struct {
	// AiOverview: Google's AI Overview text for the query. Absent when Google showed none or the source that answered does not report it; name aiOverview in requireFields to be served only by a source that reports it.
	AiOverview *string `json:"aiOverview,omitempty"`
	// PeopleAlsoAsk: Google's People also ask questions. An empty array means Google showed none; null means the source that answered cannot report them. Name peopleAlsoAsk in requireFields to be served only by a source that reports them.
	PeopleAlsoAsk []GoogleSearchPeopleAlsoAsk `json:"peopleAlsoAsk,omitempty"`
	Query         string                      `json:"query"`
	// RelatedSearches: Google's related searches for the query. An empty array means Google showed none; null means the source that answered cannot report them. Name relatedSearches in requireFields to be served only by a source that reports them.
	RelatedSearches []string `json:"relatedSearches,omitempty"`
	// Results: Populated whenever the provider has data for the entity.
	Results []GoogleSearchResult `json:"results"`
}

// GoogleSearchPeopleAlsoAsk is a generated object type.
type GoogleSearchPeopleAlsoAsk struct {
	// Question: The question.
	Question string `json:"question"`
}

// GoogleSearchResult is a generated object type.
type GoogleSearchResult struct {
	// Currency: Currency symbol or code of price as Google shows it, e.g. "$". null when there is no price or the source that answered cannot report it.
	Currency *string `json:"currency,omitempty"`
	// Link: The result's destination URL. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL. Populated whenever the provider has data for the entity.
	Link     string `json:"link"`
	Position int64  `json:"position"`
	// Price: Price Google shows on the result, in currency. null when Google shows none or the source that answered cannot report it. Name price in requireFields to be served only by a source that reports it.
	Price *float64 `json:"price,omitempty"`
	// PublishedUtc: Page date Google shows for the result. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. null when Google shows no date, shows only a relative age such as "3 days ago", or the source that answered cannot report it. Name publishedUtc in requireFields to be served only by a source that reports it.
	PublishedUtc *int64 `json:"publishedUtc,omitempty"`
	// Sitelinks: Links Google shows under the result into the same site. An empty array means Google showed none; null means the source that answered cannot report them. Name sitelinks in requireFields to be served only by a source that reports them.
	Sitelinks []GoogleSearchResultSitelink `json:"sitelinks,omitempty"`
	// Snippet: Populated whenever the provider has data for the entity.
	Snippet string `json:"snippet"`
	// SourceName: The site or publisher name Google shows above the result, e.g. The New York Times. null when the source that answered cannot report it. Name sourceName in requireFields to be served only by a source that reports it.
	SourceName *string `json:"sourceName,omitempty"`
	// Title: Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// GoogleSearchResultSitelink is a generated object type.
type GoogleSearchResultSitelink struct {
	// Link: The sitelink's URL.
	Link string `json:"link"`
	// Title: The sitelink's text.
	Title string `json:"title"`
}

// GoogleSearch100Input is the request body for Google Search Top 30 (google.search_100).
type GoogleSearch100Input struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Autocorrect: Toggle Google spelling autocorrect (default true). Set false to search the exact query without correction.
	Autocorrect *bool `json:"autocorrect,omitempty"`
	// Gl: Two-letter country code for result localization (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Two-letter interface and results language code (e.g. en, es, de).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Google search query.
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: Restrict results to a recent time window: 1h, 1d, 7d, 1y, or all. Default all (no time restriction).
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleSearch100Data is the data payload for Google Search Top 30 (google.search_100).
type GoogleSearch100Data struct {
	// AiOverview: Google's AI Overview text for this query, when Google showed one. Absent when it did not.
	AiOverview *string `json:"aiOverview,omitempty"`
	// Query: The search query these results answer.
	Query string `json:"query"`
	// Results: Organic results in Google's own order, position 1 first. Populated whenever the provider has data for the entity.
	Results []GoogleSearch100Result `json:"results"`
}

// GoogleSearch100Result is a generated object type.
type GoogleSearch100Result struct {
	// Link: The destination URL. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL. Populated whenever the provider has data for the entity.
	Link string `json:"link"`
	// Position: Absolute rank across the whole result set, counting from 1 - not restarted per page. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// Snippet: Google's summary text for the result.
	Snippet string `json:"snippet"`
	// Title: The result's headline as Google renders it. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// GoogleTrendsInput is the request body for Google Trends (google.trends).
type GoogleTrendsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Geo: Where the searches came from: an uppercase ISO country code (US, GB, DE) or a country subdivision (US-CA, GB-ENG). Omit it, or send worldwide, for worldwide interest.
	Geo *string `json:"geo,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: Search terms to compare, 1 to 5, each 2 to 100 characters and without commas (e.g. ["coffee", "tea"]). Values are relative across the whole set, so the same term scores differently next to different terms.
	Keywords []string `json:"keywords"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: The window to chart, ending now: 1h, 4h, 1d or 7d (hours and days), 1m or 3m (months), 12m, 5y, or all (back to January 2004). Buckets grow with the window: minutes up to 1d, hours for 7d, days for 1m and 3m, weeks for 12m and 5y, months for all.
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleTrendsData is the data payload for Google Trends (google.trends).
type GoogleTrendsData struct {
	// Geo: The place the series cover: the country or subdivision code you sent, or worldwide.
	Geo string `json:"geo"`
	// Series: One series per search term, in the order you sent the terms. All series share one 0-100 scale. Populated whenever the provider has data for the entity.
	Series []GoogleTrendsSerie `json:"series"`
	// Timeframe: The window the series cover: the timeframe you sent, or 12m when you sent none.
	Timeframe string `json:"timeframe"`
}

// GoogleTrendsSerie is a generated object type.
type GoogleTrendsSerie struct {
	// Keyword: The search term this series charts. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// Points: One point per time bucket, oldest first. Populated whenever the provider has data for the entity.
	Points []GoogleTrendsSeriePoint `json:"points"`
}

// GoogleTrendsSeriePoint is a generated object type.
type GoogleTrendsSeriePoint struct {
	// Partial: True when Google is still counting this bucket, normally the newest one, so it reads lower than it will end. Present only when the source reports it.
	Partial *bool `json:"partial,omitempty"`
	// StartUtc: Start of the time bucket. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Populated whenever the provider has data for the entity.
	StartUtc float64 `json:"startUtc"`
	// Value: Search interest in this bucket on Google's 0-100 scale, where 100 is the peak of any term in the response and 0 means there was not enough data. Populated whenever the provider has data for the entity.
	Value int64 `json:"value"`
}

// GoogleTrendsRegionsInput is the request body for Google Trends Regions (google.trends_regions).
type GoogleTrendsRegionsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Geo: Where to break interest down: an uppercase ISO country code (US, GB, DE) for one row per state or province of that country. Omit it, or send worldwide, for one row per country.
	Geo *string `json:"geo,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Keywords: Search terms to compare, 1 to 5, each 2 to 100 characters and without commas (e.g. ["coffee", "tea"]). One term gives each place a 0-100 interest score; several give each place the share of searches each term took there.
	Keywords []string `json:"keywords"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: The window to measure, ending now: 1h, 4h, 1d or 7d (hours and days), 1m or 3m (months), 12m, 5y, or all (back to January 2004).
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleTrendsRegionsData is the data payload for Google Trends Regions (google.trends_regions).
type GoogleTrendsRegionsData struct {
	// Geo: The place broken down: the country code you sent, or worldwide.
	Geo string `json:"geo"`
	// Regions: One row per country (worldwide) or per state or province (a country), for the places Google Trends holds data for. Places without enough searches are left out. Populated whenever the provider has data for the entity.
	Regions []GoogleTrendsRegionsRegion `json:"regions"`
	// Timeframe: The window measured: the timeframe you sent, or 12m when you sent none.
	Timeframe string `json:"timeframe"`
	// ValueType: What each value means. index (one term): the place's search interest on a 0-100 scale, where 100 is the place where the term is most popular as a fraction of all its searches. share (several terms): the percentage of the place's searches for these terms that each term took, so a place's values add up to about 100.
	ValueType string `json:"valueType"`
}

// GoogleTrendsRegionsRegion is a generated object type.
type GoogleTrendsRegionsRegion struct {
	// Geo: The place's code: an ISO country code (SG) worldwide, or a subdivision code (US-WY) inside a country. Populated whenever the provider has data for the entity.
	Geo string `json:"geo"`
	// Name: The place's English name (Wyoming). Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Values: One value per search term, in the order you sent the terms. Populated whenever the provider has data for the entity.
	Values []GoogleTrendsRegionsRegionValue `json:"values"`
}

// GoogleTrendsRegionsRegionValue is a generated object type.
type GoogleTrendsRegionsRegionValue struct {
	// Keyword: The search term this value is for. Populated whenever the provider has data for the entity.
	Keyword string `json:"keyword"`
	// Value: The term's value in this place, read as valueType says: a 0-100 interest score for one term, or the term's percentage share for several. Populated whenever the provider has data for the entity.
	Value int64 `json:"value"`
}

// GoogleVideosInput is the request body for Google Videos (google.videos).
type GoogleVideosInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Autocorrect: Toggle Google spelling autocorrect (default true). Set false to search the exact query without correction.
	Autocorrect *bool `json:"autocorrect,omitempty"`
	// Gl: Two-letter country code for result localization (e.g. us, gb, de).
	Gl *string `json:"gl,omitempty"`
	// Hl: Two-letter interface and results language code (e.g. en, es, de).
	Hl *string `json:"hl,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Location: Fine-grained location for result localization, given as a canonical Google location string (e.g. 'New York, United States', 'London, United Kingdom'). More specific than the country-level gl.
	Location *string `json:"location,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The video search query.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `source`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a record that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Timeframe: Restrict results to a recent time window: 1h, 1d, 7d, 1y, or all. Default all (no time restriction).
	Timeframe *string `json:"timeframe,omitempty"`
}

// GoogleVideosData is the data payload for Google Videos (google.videos).
type GoogleVideosData struct {
	// Query: The query that was searched.
	Query string `json:"query"`
	// Results: Video result records. Populated whenever the provider has data for the entity.
	Results []GoogleVideosResult `json:"results"`
}

// GoogleVideosResult is a generated object type.
type GoogleVideosResult struct {
	// Image: Thumbnail image URL for the video.
	Image *string `json:"image,omitempty"`
	// Link: URL to the video. When Google withholds the destination this is a Google redirect link (google.com/goto?url=...), which google.resolve_links turns into the destination URL. Populated whenever the provider has data for the entity.
	Link string `json:"link"`
	// Position: 1-based rank in the result list.
	Position *int64 `json:"position,omitempty"`
	// Snippet: Short description snippet.
	Snippet *string `json:"snippet,omitempty"`
	// Source: Host platform (e.g. YouTube, Vimeo).
	Source *string `json:"source,omitempty"`
	// Title: Video title. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
}

// GoogleNamespace exposes typed methods for the google platform.
type GoogleNamespace struct {
	client *Client
}

// AiMode calls Google AI Mode (slug "google.ai_mode").
//
// Ask Google AI Mode a prompt and receive the cited answer it generates. AI Mode composes the answer at search time, so repeat calls on one prompt can differ in wording and in which sources are cited.
func (n *GoogleNamespace) AiMode(ctx context.Context, input GoogleAiModeInput, opts ...RequestOption) (*RunResult[GoogleAiModeData], error) {
	return runTyped[GoogleAiModeData](ctx, n.client, "google.ai_mode", input, opts...)
}

// AiOverview calls Google AI Overview (slug "google.ai_overview").
//
// Ask Google Search a prompt and receive the AI Overview it generated for that scrape, with every source Google listed. Google regenerates the overview per search, so the same prompt can return different wording and a different source list.
func (n *GoogleNamespace) AiOverview(ctx context.Context, input GoogleAiOverviewInput, opts ...RequestOption) (*RunResult[GoogleAiOverviewData], error) {
	return runTyped[GoogleAiOverviewData](ctx, n.client, "google.ai_overview", input, opts...)
}

// AiOverviewPreview calls Google AI Overview Preview (slug "google.ai_overview_preview").
//
// Ask Google Search a prompt and receive the AI Overview as a searcher first sees it, before selecting Show more: the opening text and the sources linked inside it. When Google shows the whole overview without a Show more button, that is what you receive. For the complete expanded overview with every source Google listed, use google.ai_overview.
func (n *GoogleNamespace) AiOverviewPreview(ctx context.Context, input GoogleAiOverviewPreviewInput, opts ...RequestOption) (*RunResult[GoogleAiOverviewPreviewData], error) {
	return runTyped[GoogleAiOverviewPreviewData](ctx, n.client, "google.ai_overview_preview", input, opts...)
}

// Autocomplete calls Google Autocomplete (slug "google.autocomplete").
//
// Get Google search autocomplete suggestions for a partial query (keyword ideas).
func (n *GoogleNamespace) Autocomplete(ctx context.Context, input GoogleAutocompleteInput, opts ...RequestOption) (*RunResult[GoogleAutocompleteData], error) {
	return runTyped[GoogleAutocompleteData](ctx, n.client, "google.autocomplete", input, opts...)
}

// Events calls Google Events (slug "google.events").
//
// Search Google Events, the concerts, festivals, conferences, meetups and shows Google gathers from Ticketmaster, Eventbrite, Bandsintown, Songkick, venue sites and other listings, and get every event Google shows for the query in one call, usually 20 to 30: title, date and start time, venue with its Google Maps link, address, the event or ticket page and the site it is on, image, price or free when Google shows it, and category. Write the place into the query ("concerts in austin") or send location.
func (n *GoogleNamespace) Events(ctx context.Context, input GoogleEventsInput, opts ...RequestOption) (*RunResult[GoogleEventsData], error) {
	return runTyped[GoogleEventsData](ctx, n.client, "google.events", input, opts...)
}

// Images calls Google Images (slug "google.images").
//
// Run a Google Images search and get structured results: image URLs, dimensions, titles, and source pages.
func (n *GoogleNamespace) Images(ctx context.Context, input GoogleImagesInput, opts ...RequestOption) (*RunResult[GoogleImagesData], error) {
	return runTyped[GoogleImagesData](ctx, n.client, "google.images", input, opts...)
}

// Job calls Google Job (slug "google.job").
//
// Fetch one Google Jobs listing by the listingToken that google.jobs returns: title, company, location, the site it was found on, the full description, apply links on every board that carries it, the posting details Google shows (posted, pay, job type, benefits), and the employer's ratings on review sites such as Glassdoor and Indeed when Google shows them.
func (n *GoogleNamespace) Job(ctx context.Context, input GoogleJobInput, opts ...RequestOption) (*RunResult[GoogleJobData], error) {
	return runTyped[GoogleJobData](ctx, n.client, "google.job", input, opts...)
}

// Jobs calls Google Jobs (slug "google.jobs").
//
// Search Google Jobs, the job listings Google gathers from LinkedIn, Indeed, ZipRecruiter, company career sites and other boards, and get about 10 listings per call: title, company, location, the site it was found on, the full description, apply links on every board that carries it, and the posting details Google shows (posted, pay, job type, benefits). Each listing carries a listingToken you can pass to google.job for employer ratings. Send nextCursor back as cursor to walk further pages.
func (n *GoogleNamespace) Jobs(ctx context.Context, input GoogleJobsInput, opts ...RequestOption) (*RunResult[GoogleJobsData], error) {
	return runTyped[GoogleJobsData](ctx, n.client, "google.jobs", input, opts...)
}

// IterJobs iterates items across pages for Google Jobs (slug "google.jobs").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Search Google Jobs, the job listings Google gathers from LinkedIn, Indeed, ZipRecruiter, company career sites and other boards, and get about 10 listings per call: title, company, location, the site it was found on, the full description, apply links on every board that carries it, and the posting details Google shows (posted, pay, job type, benefits). Each listing carries a listingToken you can pass to google.job for employer ratings. Send nextCursor back as cursor to walk further pages.
func (n *GoogleNamespace) IterJobs(ctx context.Context, input GoogleJobsInput, opts ...RequestOption) *Paginator[GoogleJobsItem, GoogleJobsData] {
	return newPaginator[GoogleJobsItem, GoogleJobsData](n.client, "google.jobs", input, "items", "nextCursor", opts...)
}

// Lens calls Google Lens (slug "google.lens").
//
// Reverse image search: find web pages and visual matches for an image URL.
func (n *GoogleNamespace) Lens(ctx context.Context, input GoogleLensInput, opts ...RequestOption) (*RunResult[GoogleLensData], error) {
	return runTyped[GoogleLensData](ctx, n.client, "google.lens", input, opts...)
}

// LocalServices calls Google Local Services (slug "google.local_services").
//
// Find the businesses Google lists in Local Services ads for a service in a US city (plumbers, electricians, cleaners...): up to 20 per request, each with phone, star rating, review count, category, service area and Google profile link.
func (n *GoogleNamespace) LocalServices(ctx context.Context, input GoogleLocalServicesInput, opts ...RequestOption) (*RunResult[GoogleLocalServicesData], error) {
	return runTyped[GoogleLocalServicesData](ctx, n.client, "google.local_services", input, opts...)
}

// News calls Google News (slug "google.news").
//
// Search Google News by keyword and get recent news articles: headline, source, link, and publish time.
func (n *GoogleNamespace) News(ctx context.Context, input GoogleNewsInput, opts ...RequestOption) (*RunResult[GoogleNewsData], error) {
	return runTyped[GoogleNewsData](ctx, n.client, "google.news", input, opts...)
}

// Patents calls Google Patents (slug "google.patents").
//
// Search Google Patents with title, patent number, inventor, assignee, key dates, and PDF link.
func (n *GoogleNamespace) Patents(ctx context.Context, input GooglePatentsInput, opts ...RequestOption) (*RunResult[GooglePatentsData], error) {
	return runTyped[GooglePatentsData](ctx, n.client, "google.patents", input, opts...)
}

// ResolveLinks calls Google Resolve Links (slug "google.resolve_links").
//
// Turn Google redirect links (google.com/goto?url=...) into the destination URLs they point to. Google search, video, jobs and AI Overview results carry such a link in place of the destination when Google withholds it. Send up to 100 links in one call and get each one back in the order sent, with its destination, or resolved false when Google would not reveal it. One price per call whatever the number of links; a call usually answers in under 30 seconds and can take about a minute.
func (n *GoogleNamespace) ResolveLinks(ctx context.Context, input GoogleResolveLinksInput, opts ...RequestOption) (*RunResult[GoogleResolveLinksData], error) {
	return runTyped[GoogleResolveLinksData](ctx, n.client, "google.resolve_links", input, opts...)
}

// Scholar calls Google Scholar (slug "google.scholar").
//
// Search Google Scholar for academic papers with title, authors, citation count, and PDF link.
func (n *GoogleNamespace) Scholar(ctx context.Context, input GoogleScholarInput, opts ...RequestOption) (*RunResult[GoogleScholarData], error) {
	return runTyped[GoogleScholarData](ctx, n.client, "google.scholar", input, opts...)
}

// Search calls Google Search (slug "google.search").
//
// Search Google and get the organic search results (SERP): title, link, snippet, and position for each result, about 10 per page.
func (n *GoogleNamespace) Search(ctx context.Context, input GoogleSearchInput, opts ...RequestOption) (*RunResult[GoogleSearchData], error) {
	return runTyped[GoogleSearchData](ctx, n.client, "google.search", input, opts...)
}

// Search100 calls Google Search Top 30 (slug "google.search_100").
//
// Run a Google web search and get up to about 30 ranked organic results in one call, with true absolute positions rather than per-page numbering. Google now requires sign-in from page 4 of its results, so this reads its first three pages and results stop around position 30. One charge per call; when the backup source has to answer, the call costs more. It is slower than google.search, so use google.search when you want the first page back in a second.
func (n *GoogleNamespace) Search100(ctx context.Context, input GoogleSearch100Input, opts ...RequestOption) (*RunResult[GoogleSearch100Data], error) {
	return runTyped[GoogleSearch100Data](ctx, n.client, "google.search_100", input, opts...)
}

// Trends calls Google Trends (slug "google.trends").
//
// Google Trends interest over time for up to 5 search terms compared on one 0-100 scale, where 100 is the peak search interest of any term in the window. Returns one series per term, in the order you sent them, with a value for every time bucket. Choose the country or region with geo (worldwide when omitted) and the window with timeframe (the past 12 months when omitted); both are echoed in the response. Interest over time only, not related queries or regions.
func (n *GoogleNamespace) Trends(ctx context.Context, input GoogleTrendsInput, opts ...RequestOption) (*RunResult[GoogleTrendsData], error) {
	return runTyped[GoogleTrendsData](ctx, n.client, "google.trends", input, opts...)
}

// TrendsRegions calls Google Trends Regions (slug "google.trends_regions").
//
// Google Trends interest by region for up to 5 search terms: one row per country worldwide, or per state or province inside one country, with each term's value there. One term gives each place a 0-100 interest score; several give the share of searches each term took in that place. Choose the country with geo (worldwide when omitted) and the window with timeframe (the past 12 months when omitted); both are echoed in the response. Places without enough searches are left out. Regions only, not interest over time or cities.
func (n *GoogleNamespace) TrendsRegions(ctx context.Context, input GoogleTrendsRegionsInput, opts ...RequestOption) (*RunResult[GoogleTrendsRegionsData], error) {
	return runTyped[GoogleTrendsRegionsData](ctx, n.client, "google.trends_regions", input, opts...)
}

// Videos calls Google Videos (slug "google.videos").
//
// Search Google for video results (YouTube and others) with title, link, thumbnail, and source.
func (n *GoogleNamespace) Videos(ctx context.Context, input GoogleVideosInput, opts ...RequestOption) (*RunResult[GoogleVideosData], error) {
	return runTyped[GoogleVideosData](ctx, n.client, "google.videos", input, opts...)
}
