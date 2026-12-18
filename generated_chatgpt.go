// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// ChatgptSearchInput is the request body for ChatGPT Search (chatgpt.search).
type ChatgptSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Country: ISO-3166 alpha-2 country to ask from, e.g. US, GB, DE. ChatGPT localizes both the pages it retrieves and the answer it writes, so this is the difference between what a US buyer and a UK buyer are told.
	Country *string `json:"country,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Prompt: Question or research prompt for ChatGPT to answer using web search.
	Prompt string `json:"prompt"`
	// RequireAds: Serve only from a source that can return sponsored placements shown with the answer. One source currently qualifies, so the request cannot fall back when it is unavailable.
	RequireAds *bool `json:"requireAds,omitempty"`
	// RequireEntities: Serve only from a source that can return brands and other named entities recognized in the answer. One source currently qualifies, so the request cannot fall back when it is unavailable.
	RequireEntities *bool `json:"requireEntities,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `cited` or `ads`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a result that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// RequirePlaces: Serve only from a source that can return places shown with the answer. Leaving this off still returns places whenever the source that answered can. Turning it on selects the single source that guarantees them, which costs more and has nothing to fall back to if it is unavailable.
	RequirePlaces *bool `json:"requirePlaces,omitempty"`
	// RequireShoppingCards: Serve only from a source that can return shopping cards shown with the answer. Leaving this off still returns shopping cards whenever the source that answered can. Turning it on selects the single source that guarantees them, which costs more and has nothing to fall back to if it is unavailable.
	RequireShoppingCards *bool `json:"requireShoppingCards,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// WebSearch: Whether to insist ChatGPT browses the web. force instructs it to search and is the default; auto lets ChatGPT decide, which is cheaper and answers from memory roughly half the time. When the cheaper source cannot answer, an auto request is served by a source that always searches, at that source's higher price. Check webSearchTriggered for what actually happened - an answer written without a search is not web-grounded.
	WebSearch *string `json:"webSearch,omitempty"`
}

// ChatgptSearchData is the data payload for ChatGPT Search (chatgpt.search).
type ChatgptSearchData struct {
	// Ads: Sponsored placements ChatGPT displayed with the answer. null means the source that answered cannot report ads; an empty array means none were shown.
	Ads []ChatgptSearchAd `json:"ads,omitempty"`
	// Answer: The web-grounded answer as text. Populated whenever the provider has data for the entity.
	Answer string `json:"answer"`
	// AnswerMarkdown: The answer in Markdown when the engine returns a Markdown rendering, otherwise the same text as answer. Populated whenever the provider has data for the entity.
	AnswerMarkdown string `json:"answerMarkdown"`
	// Citations: Sources cited by the answer. Populated whenever the provider has data for the entity.
	Citations []ChatgptSearchCitation `json:"citations"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. null means the source that answered does not report when it answered.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Entities: Brands and other named entities recognized in the answer. null means the source that answered cannot report them; an empty array means none were identified.
	Entities []ChatgptSearchEntitie `json:"entities,omitempty"`
	// Model: The ChatGPT model that produced the answer. null means the source that answered does not report it, which is not the same as an unknown model.
	Model *string `json:"model,omitempty"`
	// Places: Places and local businesses ChatGPT displayed with the answer. null means the source that answered cannot report them; an empty array means none were shown.
	Places []ChatgptSearchPlace `json:"places,omitempty"`
	// Prompt: The prompt answered by ChatGPT.
	Prompt string `json:"prompt"`
	// SearchQueries: The web search queries ChatGPT ran to ground its answer. null means the source that answered cannot report them; an empty array means it searched with none recorded.
	SearchQueries []string `json:"searchQueries,omitempty"`
	// SearchResults: Pages ChatGPT retrieved while answering. A SUPERSET of citations: a page can be read and not cited. null means the source that answered cannot report them.
	SearchResults []ChatgptSearchSearchResult `json:"searchResults,omitempty"`
	// ShoppingCards: Products ChatGPT displayed with the answer. null means the source that answered cannot report shopping cards; an empty array means none were shown.
	ShoppingCards []ChatgptSearchShoppingCard `json:"shoppingCards,omitempty"`
	// WebSearchTriggered: Whether ChatGPT actually ran a web search before answering. ChatGPT decides this per session, and an answer written without one is not web-grounded. null means the source that answered cannot report it, which is not the same as false.
	WebSearchTriggered *bool `json:"webSearchTriggered,omitempty"`
}

// ChatgptSearchAd is a generated object type.
type ChatgptSearchAd struct {
	// AdvertiserName: Advertiser name.
	AdvertiserName *string `json:"advertiserName,omitempty"`
	// AdvertiserURL: Advertiser URL, tracking parameters stripped.
	AdvertiserURL *string `json:"advertiserUrl,omitempty"`
	// Domain: Advertised domain.
	Domain *string `json:"domain,omitempty"`
	// Image: Sponsored image URL.
	Image *string `json:"image,omitempty"`
	// Snippet: Sponsored placement text.
	Snippet *string `json:"snippet,omitempty"`
	// Title: Sponsored placement title.
	Title string `json:"title"`
	// URL: Sponsored destination URL, tracking parameters stripped.
	URL *string `json:"url,omitempty"`
}

// ChatgptSearchCitation is a generated object type.
type ChatgptSearchCitation struct {
	// AnswerPosition: One-based answer section where ChatGPT cited this source. null means the source that answered cannot report the position.
	AnswerPosition *int64 `json:"answerPosition,omitempty"`
	// Title: Source page title when supplied by the search engine.
	Title string `json:"title"`
	// URL: Source page URL.
	URL string `json:"url"`
}

// ChatgptSearchEntitie is a generated object type.
type ChatgptSearchEntitie struct {
	// Category: Entity category.
	Category *string `json:"category,omitempty"`
	// Domain: Entity domain.
	Domain *string `json:"domain,omitempty"`
	// Title: Entity name.
	Title string `json:"title"`
	// URL: Entity URL, tracking parameters stripped.
	URL *string `json:"url,omitempty"`
}

// ChatgptSearchPlace is a generated object type.
type ChatgptSearchPlace struct {
	// Address: Place address as displayed.
	Address *string `json:"address,omitempty"`
	// Category: Place category shown by ChatGPT.
	Category *string `json:"category,omitempty"`
	// Description: Place description shown by ChatGPT.
	Description *string `json:"description,omitempty"`
	// Name: Place or business name.
	Name string `json:"name"`
	// Phone: Place phone number as displayed.
	Phone *string `json:"phone,omitempty"`
	// Position: One-based position in the places block.
	Position *int64 `json:"position,omitempty"`
	// Rating: Place rating when the source reports one.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of reviews behind the displayed rating.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// WebsiteURL: Place website URL with tracking parameters stripped; an id parameter is kept, since a page such as Facebook profile.php needs it.
	WebsiteURL *string `json:"websiteUrl,omitempty"`
}

// ChatgptSearchSearchResult is a generated object type.
type ChatgptSearchSearchResult struct {
	// Cited: Whether this retrieved page made it into citations. false means ChatGPT read the page and chose not to cite it, which is a different and more actionable fact than the page being absent.
	Cited *bool `json:"cited,omitempty"`
	// Title: Title of the retrieved page, empty when the source did not send one.
	Title *string `json:"title,omitempty"`
	// URL: Canonical URL of the retrieved page, tracking parameters stripped.
	URL *string `json:"url,omitempty"`
}

// ChatgptSearchShoppingCard is a generated object type.
type ChatgptSearchShoppingCard struct {
	// Currency: ISO 4217 currency code when the source reports it.
	Currency *string `json:"currency,omitempty"`
	// Description: Product description shown on the shopping card.
	Description *string `json:"description,omitempty"`
	// Image: Product image URL.
	Image *string `json:"image,omitempty"`
	// Merchants: Merchant name shown on the shopping card.
	Merchants *string `json:"merchants,omitempty"`
	// Price: Displayed product price as a number when the source reports one.
	Price *float64 `json:"price,omitempty"`
	// Rating: Product rating when the source reports one.
	Rating *float64 `json:"rating,omitempty"`
	// Title: Product name shown by ChatGPT.
	Title string `json:"title"`
	// URL: Product page URL with its query kept, since the query can name the product variant (e.g. color and size).
	URL *string `json:"url,omitempty"`
}

// ChatgptNamespace exposes typed methods for the chatgpt platform.
type ChatgptNamespace struct {
	client *Client
}

// Search calls ChatGPT Search (slug "chatgpt.search").
//
// Ask ChatGPT a web-grounded question and receive an answer with source citations. ChatGPT composes each answer per request, so the same prompt returns different wording and a different source set.
func (n *ChatgptNamespace) Search(ctx context.Context, input ChatgptSearchInput, opts ...RequestOption) (*RunResult[ChatgptSearchData], error) {
	return runTyped[ChatgptSearchData](ctx, n.client, "chatgpt.search", input, opts...)
}
