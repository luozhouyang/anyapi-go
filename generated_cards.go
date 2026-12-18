// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// CardsGradedCertInput is the request body for Graded Card Cert Lookup (cards.graded_cert).
type CardsGradedCertInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CertNumber: Certificate number printed on the slab label, digits only, e.g. 171634124. Keep any leading zeros: BGS numbers start with 00 (0011562845).
	CertNumber string `json:"certNumber"`
	// GradingCompany: The company that graded the slab. Required because the same number can exist at two graders (4272318 is both a PSA and an SGC cert).
	GradingCompany string `json:"gradingCompany"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CardsGradedCertData is the data payload for Graded Card Cert Lookup (cards.graded_cert).
type CardsGradedCertData struct {
	// CardName: Full card name, e.g. "1999 Pokemon Game Holo Charizard #4". Populated whenever the provider has data for the entity.
	CardName *string `json:"cardName,omitempty"`
	// CardNumber: Card number within the set.
	CardNumber *string `json:"cardNumber,omitempty"`
	// Category: Card category, e.g. pokemon, basketball or football.
	Category *string `json:"category,omitempty"`
	// CertNumber: Certificate number of the slab. Populated whenever the provider has data for the entity.
	CertNumber string `json:"certNumber"`
	// CertURL: The grading company's own certificate verification page, when it has one (PSA).
	CertURL *string `json:"certUrl,omitempty"`
	// Grade: Numeric grade, e.g. 9.5. Populated whenever the provider has data for the entity.
	Grade *float64 `json:"grade,omitempty"`
	// GradeLabel: Grade as printed with its grader, e.g. "PSA 9" or "BGS 9.5".
	GradeLabel *string `json:"gradeLabel,omitempty"`
	// GradingCompany: Grading company of the slab: PSA, BGS, SGC or CGC. Populated whenever the provider has data for the entity.
	GradingCompany string `json:"gradingCompany"`
	// Image: Card image URL, when one is known.
	Image *string `json:"image,omitempty"`
	// LastSaleInGrade: The most recent sale of any copy of this card at this grade. Every member is null when none is recorded.
	LastSaleInGrade *CardsGradedCertDataLastSaleInGrade `json:"lastSaleInGrade,omitempty"`
	// PopulationInGrade: Approximate number of copies of this card graded at this grade by this grader. It tracks the grader's own population report closely (within about 2% for PSA) but is not the official count.
	PopulationInGrade *int64 `json:"populationInGrade,omitempty"`
	// Qualifier: Grade qualifier such as OC (off center) or MK (marks), or null when the grade has none.
	Qualifier *string `json:"qualifier,omitempty"`
	// Sales: Sales of this exact slab that carry its certificate number, newest first. Sales recorded with the number itself are kept whatever their age; eBay and Fanatics Collect sales are found only from about the last 90 days and only when the seller wrote the number in the title. Empty when no such sale is found, which does not mean the slab never sold.
	Sales []CardsGradedCertSale `json:"sales,omitempty"`
	// SalesInGrade: Number of recorded sales of any copy of this card at this grade.
	SalesInGrade *int64 `json:"salesInGrade,omitempty"`
	// Set: Set name, e.g. "Pokemon Game" or "Fleer".
	Set *string `json:"set,omitempty"`
	// Subgrades: BGS subgrades. Every member is null for graders that do not issue subgrades.
	Subgrades *CardsGradedCertDataSubgrades `json:"subgrades,omitempty"`
	// Subject: Player or character on the card.
	Subject *string `json:"subject,omitempty"`
	// Value: Estimated market value in USD of this card at this grade, modeled from recent sales.
	Value *float64 `json:"value,omitempty"`
	// ValueConfidence: Confidence in the estimated value, 0 to 100. Higher means more recent comparable sales.
	ValueConfidence *float64 `json:"valueConfidence,omitempty"`
	// ValueHigh: High end of the estimated value range in USD.
	ValueHigh *float64 `json:"valueHigh,omitempty"`
	// ValueLow: Low end of the estimated value range in USD.
	ValueLow *float64 `json:"valueLow,omitempty"`
	// Variety: Variety or parallel, e.g. "1st Edition Holo" or "Refractor", or null for the base card.
	Variety *string `json:"variety,omitempty"`
	// Year: Year of the card's set.
	Year *int64 `json:"year,omitempty"`
}

// CardsGradedCertDataLastSaleInGrade is a generated object type.
//
// The most recent sale of any copy of this card at this grade. Every member is null when none is recorded.
type CardsGradedCertDataLastSaleInGrade struct {
	// Marketplace: Where it sold, as a lowercase marketplace id, e.g. ebay, fanatics (Fanatics Collect, including former PWCC venues), goldin or heritage.
	Marketplace *string `json:"marketplace,omitempty"`
	// Price: Sale price in USD.
	Price *float64 `json:"price,omitempty"`
	// SaleType: How it sold: AUCTION, BUY_IT_NOW or BEST_OFFER.
	SaleType *string `json:"saleType,omitempty"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// URL: Link to the sold listing.
	URL *string `json:"url,omitempty"`
}

// CardsGradedCertSale is a generated object type.
type CardsGradedCertSale struct {
	// Grade: Grade as listed, e.g. "PSA 6".
	Grade *string `json:"grade,omitempty"`
	// Image: Listing photo URL.
	Image *string `json:"image,omitempty"`
	// Marketplace: Where it sold, as a lowercase marketplace id, e.g. ebay, fanatics (Fanatics Collect, including former PWCC venues), goldin or heritage.
	Marketplace *string `json:"marketplace,omitempty"`
	// MatchedBy: How the sale was tied to this slab: cert_field (the sale record carries the certificate number) or title (the seller wrote the number in the listing title).
	MatchedBy *string `json:"matchedBy,omitempty"`
	// Price: Sale price in USD.
	Price *float64 `json:"price,omitempty"`
	// SaleID: Identifier of the sale record.
	SaleID string `json:"saleId"`
	// SaleType: How it sold: AUCTION, BUY_IT_NOW or BEST_OFFER.
	SaleType *string `json:"saleType,omitempty"`
	// ShippingPrice: Shipping charged in USD, when known.
	ShippingPrice *float64 `json:"shippingPrice,omitempty"`
	// SoldUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	SoldUtc *float64 `json:"soldUtc,omitempty"`
	// Title: Listing title.
	Title *string `json:"title,omitempty"`
	// URL: Link to the sold listing.
	URL *string `json:"url,omitempty"`
}

// CardsGradedCertDataSubgrades is a generated object type.
//
// BGS subgrades. Every member is null for graders that do not issue subgrades.
type CardsGradedCertDataSubgrades struct {
	// Centering: Centering subgrade.
	Centering *float64 `json:"centering,omitempty"`
	// Corners: Corners subgrade.
	Corners *float64 `json:"corners,omitempty"`
	// Edges: Edges subgrade.
	Edges *float64 `json:"edges,omitempty"`
	// Surfaces: Surface subgrade.
	Surfaces *float64 `json:"surfaces,omitempty"`
}

// CardsPopulationInput is the request body for Graded Card Population (cards.population).
type CardsPopulationInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CardID: Card ID from Graded Card Population Search (cards.population_search), 40 hex characters, e.g. ffb8699bb7f435eff4e9761f8e29358e351d777e. Each variant (base, 1st edition, shadowless, refractor...) has its own ID.
	CardID string `json:"cardId"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CardsPopulationData is the data payload for Graded Card Population (cards.population).
type CardsPopulationData struct {
	// ByGrader: Population per grading company. Populated whenever the provider has data for the entity.
	ByGrader []CardsPopulationByGrader `json:"byGrader,omitempty"`
	// CardID: Card ID. Populated whenever the provider has data for the entity.
	CardID string `json:"cardId"`
	// CardNumber: Card number within the set.
	CardNumber *string `json:"cardNumber,omitempty"`
	// Category: Card category, e.g. tcg-cards or baseball-cards.
	Category *string `json:"category,omitempty"`
	// Description: Full card description, e.g. "1999 Pokemon Game Charizard-Holo Base 4". Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// GemRatePercent: Share of graded copies that are gem mint or better, in percent.
	GemRatePercent *float64 `json:"gemRatePercent,omitempty"`
	// Gems: Copies graded gem mint or better across all included graders.
	Gems *int64 `json:"gems,omitempty"`
	// Graders: Graders whose counts are included, e.g. ["psa", "bgs", "sgc", "cgc"].
	Graders []string `json:"graders,omitempty"`
	// Image: Front image URL.
	Image *string `json:"image,omitempty"`
	// ImageBack: Back image URL.
	ImageBack *string `json:"imageBack,omitempty"`
	// Name: Card name: player or character.
	Name *string `json:"name,omitempty"`
	// Parallel: Variant or parallel name, e.g. "1st Edition" or "Refractor".
	Parallel *string `json:"parallel,omitempty"`
	// PopulationChangedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PopulationChangedUtc *float64 `json:"populationChangedUtc,omitempty"`
	// QualifiedGrades: PSA copies with a qualified grade (OC, MK, ST and the like) at each numeric grade, counted apart from the plain grades.
	QualifiedGrades []CardsPopulationQualifiedGrade `json:"qualifiedGrades,omitempty"`
	// Set: Set name.
	Set *string `json:"set,omitempty"`
	// TotalPopulation: Total copies graded across all included graders. Populated whenever the provider has data for the entity.
	TotalPopulation *int64 `json:"totalPopulation,omitempty"`
	// UniversalGrades: Count at every grade on a common scale that lines up the graders (Perfect, Pristine, Gem Mint, Mint+, 9 down to 1, Authentic), highest first.
	UniversalGrades []CardsPopulationUniversalGrade `json:"universalGrades,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
	// Year: Year of the card's set.
	Year *int64 `json:"year,omitempty"`
}

// CardsPopulationByGrader is a generated object type.
type CardsPopulationByGrader struct {
	// GemRatePercent: Share of this grader's copies that are gem mint or better, in percent.
	GemRatePercent *float64 `json:"gemRatePercent,omitempty"`
	// Gems: Copies this grader graded gem mint or better.
	Gems *int64 `json:"gems,omitempty"`
	// Grader: Grader code: psa, bgs, sgc or cgc.
	Grader string `json:"grader"`
	// GraderCardName: The card as this grader lists it, which can differ from the combined description.
	GraderCardName *string `json:"graderCardName,omitempty"`
	// GraderName: Grader display name, e.g. "Beckett (BGS)".
	GraderName *string `json:"graderName,omitempty"`
	// Grades: Count at each of this grader's grades, highest first, including half grades and labels such as "10 Pristine", "10 Black Label" and "Auth". Qualified copies are not in these counts.
	Grades []CardsPopulationByGraderGrade `json:"grades,omitempty"`
	// PopReportURL: The grader's own population report page for this card or set.
	PopReportURL *string `json:"popReportUrl,omitempty"`
	// PopulationChangedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	PopulationChangedUtc *float64 `json:"populationChangedUtc,omitempty"`
	// QualifiedGrades: Copies with a qualified grade (OC, MK and the like) at each numeric grade. To count copies graded higher than a grade the way the grader's own report does, add the qualified copies above it to the plain counts above it. Empty for graders that do not issue qualifiers.
	QualifiedGrades []CardsPopulationByGraderQualifiedGrade `json:"qualifiedGrades,omitempty"`
	// QualifiedTotal: Total qualified copies, or null when the grader issues none.
	QualifiedTotal *int64 `json:"qualifiedTotal,omitempty"`
	// TotalGraded: Copies this grader has graded, qualified grades included.
	TotalGraded *int64 `json:"totalGraded,omitempty"`
}

// CardsPopulationByGraderGrade is a generated object type.
type CardsPopulationByGraderGrade struct {
	// Count: Copies at this grade.
	Count *int64 `json:"count,omitempty"`
	// Grade: Grade as the grader names it, e.g. "10", "9.5" or "10 Pristine".
	Grade string `json:"grade"`
	// IsGem: True when this grade counts as gem mint or better.
	IsGem *bool `json:"isGem,omitempty"`
}

// CardsPopulationByGraderQualifiedGrade is a generated object type.
type CardsPopulationByGraderQualifiedGrade struct {
	// Count: Qualified copies at this grade.
	Count *int64 `json:"count,omitempty"`
	// Grade: Numeric grade the qualifier applies to.
	Grade string `json:"grade"`
}

// CardsPopulationQualifiedGrade is a generated object type.
type CardsPopulationQualifiedGrade struct {
	// Count: Qualified copies at this grade.
	Count *int64 `json:"count,omitempty"`
	// Grade: Numeric grade the qualifier applies to.
	Grade string `json:"grade"`
}

// CardsPopulationUniversalGrade is a generated object type.
type CardsPopulationUniversalGrade struct {
	// Count: Copies at this grade across all included graders.
	Count *int64 `json:"count,omitempty"`
	// Grade: Grade on the common scale, e.g. "Gem Mint" or "8.5".
	Grade string `json:"grade"`
	// PercentGradedHigher: Share of all graded copies graded above this grade, in percent.
	PercentGradedHigher *float64 `json:"percentGradedHigher,omitempty"`
	// PercentOfTotal: Share of all graded copies at this grade, in percent.
	PercentOfTotal *float64 `json:"percentOfTotal,omitempty"`
}

// CardsPopulationSearchInput is the request body for Graded Card Population Search (cards.population_search).
type CardsPopulationSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: 1-based results page of 10 cards, up to 5 pages. Each page is billed as one request.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Free text describing the card: year, set, player or character, card number and parallel, e.g. "2018 Topps Chrome Update Shohei Ohtani Refractor".
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// CardsPopulationSearchData is the data payload for Graded Card Population Search (cards.population_search).
type CardsPopulationSearchData struct {
	// HasMore: True when another page of matches exists.
	HasMore *bool `json:"hasMore,omitempty"`
	// Items: Matching card variants, best match first. Each variant (base, 1st edition, shadowless, refractor...) is its own row. Populated whenever the provider has data for the entity.
	Items []CardsPopulationSearchItem `json:"items"`
}

// CardsPopulationSearchItem is a generated object type.
type CardsPopulationSearchItem struct {
	// CardID: Card ID. Pass it as cardId to Graded Card Population (cards.population) for the count at every grade. Populated whenever the provider has data for the entity.
	CardID string `json:"cardId"`
	// CardNumber: Card number within the set.
	CardNumber *string `json:"cardNumber,omitempty"`
	// Category: Card category, e.g. tcg-cards or baseball-cards.
	Category *string `json:"category,omitempty"`
	// Description: Full card description, e.g. "1999 Pokemon Game Charizard-Holo Base 4". Populated whenever the provider has data for the entity.
	Description *string `json:"description,omitempty"`
	// GemRatePercent: Share of graded copies that are gem mint or better, in percent.
	GemRatePercent *float64 `json:"gemRatePercent,omitempty"`
	// Gems: Copies graded gem mint or better.
	Gems *int64 `json:"gems,omitempty"`
	// Graders: Graders whose counts are included, e.g. ["psa", "bgs", "sgc", "cgc"].
	Graders []string `json:"graders,omitempty"`
	// Image: Card image URL.
	Image *string `json:"image,omitempty"`
	// Name: Card name: player or character.
	Name *string `json:"name,omitempty"`
	// Parallel: Variant or parallel name, e.g. "1st Edition", "Shadowless" or "Refractor".
	Parallel *string `json:"parallel,omitempty"`
	// Set: Set name.
	Set *string `json:"set,omitempty"`
	// TotalPopulation: Total copies graded across the graders listed in graders.
	TotalPopulation *int64 `json:"totalPopulation,omitempty"`
	// Year: Year of the card's set.
	Year *int64 `json:"year,omitempty"`
}

// CardsNamespace exposes typed methods for the cards platform.
type CardsNamespace struct {
	client *Client
}

// GradedCert calls Graded Card Cert Lookup (slug "cards.graded_cert").
//
// Look up one graded trading card slab by its PSA, BGS, SGC or CGC certificate number and get the card (year, set, number, player or character, variety), its grade with BGS subgrades, the approximate population in that grade, the estimated market value with its low and high range, the last sale of any copy in that grade, and the sales of this exact slab that carry its certificate number (eBay and Fanatics Collect sales only from about the last 90 days, when the seller put the number in the title), in one normalized response. Sports cards, Pokemon and other trading card games.
func (n *CardsNamespace) GradedCert(ctx context.Context, input CardsGradedCertInput, opts ...RequestOption) (*RunResult[CardsGradedCertData], error) {
	return runTyped[CardsGradedCertData](ctx, n.client, "cards.graded_cert", input, opts...)
}

// Population calls Graded Card Population (slug "cards.population").
//
// Get one graded trading card's population report across PSA, BGS, SGC and CGC by card ID (from Graded Card Population Search): total graded, gem count and gem rate, the count at every grade on a common scale with the share graded higher, and per grader the count at every grade including half grades and qualified grades (OC, MK and the like), with the date the population last changed. Sports cards, Pokemon and other trading card games.
func (n *CardsNamespace) Population(ctx context.Context, input CardsPopulationInput, opts ...RequestOption) (*RunResult[CardsPopulationData], error) {
	return runTyped[CardsPopulationData](ctx, n.client, "cards.population", input, opts...)
}

// PopulationSearch calls Graded Card Population Search (slug "cards.population_search").
//
// Search graded trading cards across PSA, BGS, SGC and CGC by free text (year, set, player or character, card number, parallel) and get each matching card variant with its card ID, year, set, number, parallel, total graded population, gem count and gem rate. Pass the card ID to Graded Card Population for the count at every grade.
func (n *CardsNamespace) PopulationSearch(ctx context.Context, input CardsPopulationSearchInput, opts ...RequestOption) (*RunResult[CardsPopulationSearchData], error) {
	return runTyped[CardsPopulationSearchData](ctx, n.client, "cards.population_search", input, opts...)
}
