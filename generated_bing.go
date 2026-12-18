// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// BingCopilotInput is the request body for Microsoft Copilot Search (bing.copilot).
type BingCopilotInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Prompt: The question or prompt for Microsoft Copilot to answer using Bing web search.
	Prompt string `json:"prompt"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `answerMarkdown`, `inlineCitations` or `tables`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an answer that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BingCopilotData is the data payload for Microsoft Copilot Search (bing.copilot).
type BingCopilotData struct {
	// AdditionalSections: Text of answer sections Copilot rendered outside the main answer, such as a section heading or a card, kept so nothing it showed is lost. null means the source that answered cannot report them.
	AdditionalSections []string `json:"additionalSections"`
	// Answer: Copilot's answer as text. Citation markers Copilot places inline can appear as numbers or source names next to the words they support. Populated whenever the provider has data for the entity.
	Answer string `json:"answer"`
	// AnswerMarkdown: Copilot's answer in Markdown, keeping its bold text, lists and tables. null means the source that answered returns plain text only; name answerMarkdown in requireFields to be served only by a source that returns it.
	AnswerMarkdown *string `json:"answerMarkdown"`
	// Citations: Sources Copilot cites for the answer, in the order it lists them. Populated whenever the provider has data for the entity.
	Citations []BingCopilotCitation `json:"citations"`
	// Complete: Whether Copilot finished the answer. false means the answer may be cut short. null means the source that answered cannot report it, which is not the same as true.
	Complete *bool `json:"complete"`
	// InlineCitations: Each claim in the answer that Copilot ties to a source, with the source it cites. null means the source that answered cannot report them.
	InlineCitations []BingCopilotInlineCitation `json:"inlineCitations"`
	// Prompt: The prompt Copilot answered.
	Prompt string `json:"prompt"`
	// Recommendations: Products, brands or options Copilot recommends in the answer, each with the sentence that recommends it. null means the source that answered cannot report them.
	Recommendations []BingCopilotRecommendation `json:"recommendations"`
	// ResearchSources: Pages Copilot searched while researching the answer. A different list from citations: a page here was read but is not necessarily cited. null means the source that answered cannot report them.
	ResearchSources []BingCopilotResearchSource `json:"researchSources"`
	// Tables: Tables in the answer, e.g. a comparison table. null means the source that answered cannot report them.
	Tables []BingCopilotTable `json:"tables"`
}

// BingCopilotCitation is a generated object type.
type BingCopilotCitation struct {
	// Domain: Host of the source page as Copilot shows it, e.g. blog.salesflare.com. null means the source that answered cannot report it.
	Domain *string `json:"domain"`
	// Snippet: Excerpt of the source page Copilot shows. null when Copilot shows none or the source that answered cannot report it.
	Snippet *string `json:"snippet"`
	// Title: Source page title, empty when Copilot shows none.
	Title string `json:"title"`
	// URL: Source page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// BingCopilotInlineCitation is a generated object type.
type BingCopilotInlineCitation struct {
	// Text: The sentence of the answer the citation supports.
	Text *string `json:"text,omitempty"`
	// Title: Title of the cited source, empty when Copilot shows none.
	Title *string `json:"title,omitempty"`
	// URL: URL of the cited source.
	URL string `json:"url"`
}

// BingCopilotRecommendation is a generated object type.
type BingCopilotRecommendation struct {
	// Name: Name of the recommended product, brand or option.
	Name string `json:"name"`
	// Text: The sentence of the answer that recommends it.
	Text *string `json:"text,omitempty"`
}

// BingCopilotResearchSource is a generated object type.
type BingCopilotResearchSource struct {
	// Snippet: Excerpt of the page Copilot shows, null when it shows none.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Title of the page, empty when Copilot shows none.
	Title *string `json:"title,omitempty"`
	// URL: URL of the page.
	URL string `json:"url"`
}

// BingCopilotTable is a generated object type.
type BingCopilotTable struct {
	// Caption: Table caption, null when the table has none.
	Caption *string `json:"caption,omitempty"`
	// Headers: Column headers.
	Headers []string `json:"headers,omitempty"`
	// Rows: Table rows, each a list of cell texts in column order.
	Rows [][]string `json:"rows,omitempty"`
}

// BingSearchInput is the request body for Bing Search (bing.search).
type BingSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: ISO-3166 alpha-2 country Bing searches from, e.g. US, GB, DE. Bing ranks and localizes results for that country and its main language. Common countries are served by every source; a country only some sources cover is served by those, and one no source covers is refused with no charge.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum number of organic results to return (1-10, default 10). Bing serves about 10 organic results per page, and some queries carry fewer.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: The Bing search query.
	Query string `json:"query"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `siteName` or `publishedUtc`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a result that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// SafeSearch: How strictly adult content is filtered out of the results: off applies no filter, moderate (the default) applies the search engine's standard filter, and strict filters the most. A stricter level can return fewer results. A source that cannot apply the level you ask for is skipped.
	SafeSearch *string `json:"safeSearch,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// BingSearchData is the data payload for Bing Search (bing.search).
type BingSearchData struct {
	// Items: Organic results in Bing's ranked order. Ads are not included. Populated whenever the provider has data for the entity.
	Items []BingSearchItem `json:"items"`
	// PeopleAlsoAsk: Bing's People also ask questions with the answer it shows. An empty array means Bing showed none; null means the source that answered cannot report them.
	PeopleAlsoAsk []BingSearchPeopleAlsoAsk `json:"peopleAlsoAsk"`
	// Query: The query Bing searched.
	Query string `json:"query"`
	// RelatedSearches: Bing's related searches for the query. An empty array means Bing showed none; null means the source that answered cannot report them.
	RelatedSearches []string `json:"relatedSearches"`
}

// BingSearchItem is a generated object type.
type BingSearchItem struct {
	// DisplayURL: The URL as Bing displays it under the title, e.g. a host or a breadcrumb path. Its format differs by source. null when the source did not send one.
	DisplayURL *string `json:"displayUrl"`
	// Domain: Host of the result URL without a leading www., e.g. seriouseats.com.
	Domain *string `json:"domain"`
	// Position: 1-based rank of the result on the page. Populated whenever the provider has data for the entity.
	Position int64 `json:"position"`
	// PublishedUtc: Page date Bing shows for the result. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. null when Bing shows no date or the source that answered cannot report it.
	PublishedUtc *int64 `json:"publishedUtc"`
	// SiteName: Site name Bing shows beside the result, e.g. Serious Eats. null means the source that answered cannot report it.
	SiteName *string `json:"siteName"`
	// Snippet: Text excerpt Bing shows under the result, often led by the page date. Populated whenever the provider has data for the entity.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Result title as Bing shows it. Populated whenever the provider has data for the entity.
	Title string `json:"title"`
	// URL: Destination URL of the result. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// BingSearchPeopleAlsoAsk is a generated object type.
type BingSearchPeopleAlsoAsk struct {
	// Answer: The answer Bing shows under the question, null when it shows none.
	Answer *string `json:"answer,omitempty"`
	// Question: The question.
	Question string `json:"question"`
	// Title: Title of the page the answer is taken from, null when Bing names none.
	Title *string `json:"title,omitempty"`
	// URL: URL of the page the answer is taken from, null when Bing links none.
	URL *string `json:"url,omitempty"`
}

// BingNamespace exposes typed methods for the bing platform.
type BingNamespace struct {
	client *Client
}

// Copilot calls Microsoft Copilot Search (slug "bing.copilot").
//
// Ask Microsoft Copilot (the AI answer in Bing) a question and get its web-grounded answer with the sources it cites as clean JSON - for tracking how Copilot answers and which sites it cites.
func (n *BingNamespace) Copilot(ctx context.Context, input BingCopilotInput, opts ...RequestOption) (*RunResult[BingCopilotData], error) {
	return runTyped[BingCopilotData](ctx, n.client, "bing.copilot", input, opts...)
}

// Search calls Bing Search (slug "bing.search").
//
// Run a Bing web search and get the ranked organic results (title, URL, snippet, position, display URL, domain) plus Bing's related searches as clean JSON. Returns up to 10 results per call; pick the country Bing searches from.
func (n *BingNamespace) Search(ctx context.Context, input BingSearchInput, opts ...RequestOption) (*RunResult[BingSearchData], error) {
	return runTyped[BingSearchData](ctx, n.client, "bing.search", input, opts...)
}
