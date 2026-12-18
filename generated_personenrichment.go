// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PersonEnrichmentAviatoInput is the request body for Person Enrichment - Aviato (person_enrichment.aviato).
type PersonEnrichmentAviatoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn profile URL, e.g. https://www.linkedin.com/in/satyanadella.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PersonID: Aviato person id, as any Aviato SKU's personId output returns it.
	PersonID *string `json:"personId,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentAviatoData is the data payload for Person Enrichment - Aviato (person_enrichment.aviato).
type PersonEnrichmentAviatoData struct {
	// Available: What contact details Aviato holds for the person. Get them with Contact Enrichment - Aviato.
	Available *PersonEnrichmentAviatoDataAvailable `json:"available,omitempty"`
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// CrunchbaseURL: Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// Degrees: Degrees earned.
	Degrees []PersonEnrichmentAviatoDegree `json:"degrees,omitempty"`
	// Education: Schools attended.
	Education []PersonEnrichmentAviatoEducation `json:"education,omitempty"`
	// Experience: Work history, one entry per employer, in Aviato's order.
	Experience []PersonEnrichmentAviatoExperience `json:"experience,omitempty"`
	// FacebookURL: Facebook profile URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Gender: Gender Aviato records for the person.
	Gender *string `json:"gender,omitempty"`
	// GithubURL: GitHub profile URL.
	GithubURL *string `json:"githubUrl,omitempty"`
	// Highlights: Aviato's career highlight tags, e.g. bigTechAlumPublic.
	Highlights []string `json:"highlights,omitempty"`
	// InvestorCategories: Sectors the person invests in, e.g. Enterprise.
	InvestorCategories []string `json:"investorCategories,omitempty"`
	// InvestorTitle: Title Aviato shows for the person as an investor.
	InvestorTitle *string `json:"investorTitle,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinConnections: LinkedIn connections; LinkedIn caps the shown count at 500.
	LinkedinConnections *int64 `json:"linkedinConnections,omitempty"`
	// LinkedinFollowers: LinkedIn followers.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// LinkedinUsername: LinkedIn vanity handle.
	LinkedinUsername *string `json:"linkedinUsername,omitempty"`
	// Location: Location, e.g. Redmond, Washington, United States.
	Location *string `json:"location,omitempty"`
	// PersonID: Aviato person id. Send it back as the personId input of Person or Contact Enrichment - Aviato.
	PersonID *string `json:"personId,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// Skills: Skills listed on the profile.
	Skills []string `json:"skills,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// UpdatedUtc: When Aviato last updated the record. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// PersonEnrichmentAviatoDataAvailable is a generated object type.
//
// What contact details Aviato holds for the person. Get them with Contact Enrichment - Aviato.
type PersonEnrichmentAviatoDataAvailable struct {
	// PersonalEmail: True when a personal email is held.
	PersonalEmail *bool `json:"personalEmail,omitempty"`
	// WorkEmail: True when a work email is held.
	WorkEmail *bool `json:"workEmail,omitempty"`
}

// PersonEnrichmentAviatoDegree is a generated object type.
type PersonEnrichmentAviatoDegree struct {
	// FieldOfStudy: Field of study.
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	// Name: Degree, e.g. Master's Degree.
	Name *string `json:"name,omitempty"`
	// School: School that awarded the degree.
	School *string `json:"school,omitempty"`
}

// PersonEnrichmentAviatoEducation is a generated object type.
type PersonEnrichmentAviatoEducation struct {
	// EndedUtc: When the person left the school. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// School: School name.
	School *string `json:"school,omitempty"`
	// StartedUtc: When the person started at the school. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
}

// PersonEnrichmentAviatoExperience is a generated object type.
type PersonEnrichmentAviatoExperience struct {
	// CompanyID: Aviato company id of the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// EndedUtc: When the person left the employer; absent while current. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// Positions: Positions held at the employer.
	Positions []PersonEnrichmentAviatoExperiencePosition `json:"positions,omitempty"`
	// StartedUtc: When the person joined the employer. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
}

// PersonEnrichmentAviatoExperiencePosition is a generated object type.
type PersonEnrichmentAviatoExperiencePosition struct {
	// Department: Department, e.g. ENGINEERING.
	Department *string `json:"department,omitempty"`
	// EndedUtc: When the position ended; absent while current. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// StartedUtc: When the position started. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
	// Title: Job title.
	Title *string `json:"title,omitempty"`
}

// PersonEnrichmentBettercontactInput is the request body for Person Enrichment - BetterContact (person_enrichment.bettercontact).
type PersonEnrichmentBettercontactInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Employer name, for when you have no domain.
	Company *string `json:"company,omitempty"`
	// CompanyDomain: Employer domain, e.g. stripe.com. The strongest company signal for the waterfall.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CustomFields: Arbitrary identifiers echoed back on the result, for joining the answer to your own records.
	CustomFields map[string]any `json:"customFields,omitempty"`
	// FirstName: Contact's first name.
	FirstName string `json:"firstName"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Contact's last name.
	LastName string `json:"lastName"`
	// LinkedinURL: Contact's LinkedIn profile URL, which raises the match rate.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentBettercontactData is the data payload for Person Enrichment - BetterContact (person_enrichment.bettercontact).
type PersonEnrichmentBettercontactData struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Company: The contact's employer.
	Company *PersonEnrichmentBettercontactDataCompany `json:"company,omitempty"`
	// Connections: LinkedIn connection count.
	Connections *int64 `json:"connections,omitempty"`
	// ContactID: BetterContact's own contact identifier.
	ContactID *string `json:"contactId,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// CurrentCompany: Current employer as BetterContact names it.
	CurrentCompany *string `json:"currentCompany,omitempty"`
	// DoNotContact: True when the contact is on a do-not-contact list.
	DoNotContact *bool `json:"doNotContact,omitempty"`
	// Email: The email address the waterfall settled on.
	Email *string `json:"email,omitempty"`
	// EmailProvider: Mailbox provider behind the address, e.g. Google.
	EmailProvider *string `json:"emailProvider,omitempty"`
	// EmailStatus: Deliverability verdict for the address, e.g. valid, catch_all_safe, catch_all_not_safe, undeliverable, not_found.
	EmailStatus *string `json:"emailStatus,omitempty"`
	// Enriched: True when the waterfall matched a contact. A false answer is a legitimate miss and is not billed.
	Enriched *bool `json:"enriched"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// Followers: LinkedIn follower count.
	Followers *int64 `json:"followers,omitempty"`
	// FullName: Contact's full name.
	FullName *string `json:"fullName,omitempty"`
	// Gender: Gender recorded for the contact.
	Gender *string `json:"gender,omitempty"`
	// Image: Contact's profile picture URL.
	Image *string `json:"image,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinID: Contact's LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Contact's LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Location as one display string.
	Location *string `json:"location,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Provider: Which data source in the waterfall produced the address.
	Provider *string `json:"provider,omitempty"`
}

// PersonEnrichmentBettercontactDataCompany is a generated object type.
//
// The contact's employer.
type PersonEnrichmentBettercontactDataCompany struct {
	// About: Company about text.
	About *string `json:"about,omitempty"`
	// AddressCity: Address city.
	AddressCity *string `json:"addressCity,omitempty"`
	// AddressCountry: Address country.
	AddressCountry *string `json:"addressCountry,omitempty"`
	// AddressState: Address state or region.
	AddressState *string `json:"addressState,omitempty"`
	// AddressStreet: Street address.
	AddressStreet *string `json:"addressStreet,omitempty"`
	// AddressZipcode: Address postal code.
	AddressZipcode *string `json:"addressZipcode,omitempty"`
	// CompanyID: BetterContact's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// CrunchbaseURL: Company Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// Description: Company description.
	Description *string `json:"description,omitempty"`
	// DirectionsURL: Map directions URL for the office.
	DirectionsURL *string `json:"directionsUrl,omitempty"`
	// Domain: Company domain.
	Domain *string `json:"domain,omitempty"`
	// Employees: Employees BetterContact counts.
	Employees *int64 `json:"employees,omitempty"`
	// EmployeesOnLinkedin: Employees LinkedIn shows for the company.
	EmployeesOnLinkedin *int64 `json:"employeesOnLinkedin,omitempty"`
	// Followers: LinkedIn follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// Headquarters: Headquarters as one display string.
	Headquarters *string `json:"headquarters,omitempty"`
	// HeadquartersAddress: Headquarters street address.
	HeadquartersAddress *string `json:"headquartersAddress,omitempty"`
	// HeadquartersCity: Headquarters city.
	HeadquartersCity *string `json:"headquartersCity,omitempty"`
	// HeadquartersCountry: Headquarters country.
	HeadquartersCountry *string `json:"headquartersCountry,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// IndustryCode: Industry classification code.
	IndustryCode *string `json:"industryCode,omitempty"`
	// LegalID: Company registration number.
	LegalID *string `json:"legalId,omitempty"`
	// LegalName: Registered legal name.
	LegalName *string `json:"legalName,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// OrganizationType: Organization type.
	OrganizationType *string `json:"organizationType,omitempty"`
	// Phone: Company switchboard number.
	Phone *string `json:"phone,omitempty"`
	// Size: Employee headcount band.
	Size *string `json:"size,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// PersonEnrichmentCrustdataV3Input is the request body for Person Enrichment - Crustdata v3 (person_enrichment.crustdata_v3).
type PersonEnrichmentCrustdataV3Input struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: The person's business email address.
	Email *string `json:"email,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LinkedinURL: LinkedIn profile URL, e.g. https://www.linkedin.com/in/satyanadella. Send exactly one of linkedinUrl or email.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// MinSimilarityScore: For an email lookup, the lowest match similarity from 0 to 1 to accept. Leave unset to use Crustdata's default.
	MinSimilarityScore *float64 `json:"minSimilarityScore,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentCrustdataV3Data is the data payload for Person Enrichment - Crustdata v3 (person_enrichment.crustdata_v3).
type PersonEnrichmentCrustdataV3Data struct {
	// Connections: LinkedIn connection count.
	Connections *int64 `json:"connections,omitempty"`
	// CurrentPositions: Roles the person holds now.
	CurrentPositions []PersonEnrichmentCrustdataV3CurrentPosition `json:"currentPositions,omitempty"`
	// Education: Schools attended.
	Education []PersonEnrichmentCrustdataV3Education `json:"education,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// Followers: LinkedIn follower count.
	Followers *int64 `json:"followers,omitempty"`
	// GithubProfiles: GitHub accounts matched to the person, each with its own match confidence.
	GithubProfiles []PersonEnrichmentCrustdataV3GithubProfile `json:"githubProfiles,omitempty"`
	// GithubURL: GitHub profile URL linked from the profile.
	GithubURL *string `json:"githubUrl,omitempty"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// Image: Profile photo URL.
	Image *string `json:"image,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Languages: Languages the person lists.
	Languages []string `json:"languages,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Where the person is based.
	Location *PersonEnrichmentCrustdataV3DataLocation `json:"location,omitempty"`
	// MatchConfidence: Confidence from 0 to 1 that the returned person is the one asked for.
	MatchConfidence *float64 `json:"matchConfidence,omitempty"`
	// Name: Full name.
	Name *string `json:"name,omitempty"`
	// PastPositions: Roles the person held before.
	PastPositions []PersonEnrichmentCrustdataV3PastPosition `json:"pastPositions,omitempty"`
	// PersonID: Crustdata person id.
	PersonID *string `json:"personId"`
	// Skills: Skills the person lists on LinkedIn.
	Skills []string `json:"skills,omitempty"`
	// Summary: Profile summary.
	Summary *string `json:"summary,omitempty"`
	// TwitterHandle: X (Twitter) handle.
	TwitterHandle *string `json:"twitterHandle,omitempty"`
	// YearsOfExperience: Total years of work experience.
	YearsOfExperience *int64 `json:"yearsOfExperience,omitempty"`
}

// PersonEnrichmentCrustdataV3CurrentPosition is a generated object type.
type PersonEnrichmentCrustdataV3CurrentPosition struct {
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyID: Employer Crustdata company id, usable as companyId in Company Identify - Crustdata v3.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Role description.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndedUtc: When the role ended. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// FunctionCategory: Job function.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// Location: Where the role is based.
	Location *string `json:"location,omitempty"`
	// Seniority: Seniority level, e.g. CXO.
	Seniority *string `json:"seniority,omitempty"`
	// StartedUtc: When the role started. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
	// Title: Job title.
	Title *string `json:"title,omitempty"`
}

// PersonEnrichmentCrustdataV3Education is a generated object type.
type PersonEnrichmentCrustdataV3Education struct {
	// Degree: Degree.
	Degree *string `json:"degree,omitempty"`
	// Description: Notes on the course of study.
	Description *string `json:"description,omitempty"`
	// EndYear: Year finished.
	EndYear *int64 `json:"endYear,omitempty"`
	// FieldOfStudy: Field of study.
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	// School: School name.
	School *string `json:"school,omitempty"`
	// StartYear: Year started.
	StartYear *int64 `json:"startYear,omitempty"`
}

// PersonEnrichmentCrustdataV3GithubProfile is a generated object type.
type PersonEnrichmentCrustdataV3GithubProfile struct {
	// Bio: Profile bio.
	Bio *string `json:"bio,omitempty"`
	// Company: Company as written on the profile.
	Company *string `json:"company,omitempty"`
	// ConfidenceScore: Confidence from 0 to 1 that this account belongs to the person.
	ConfidenceScore *float64 `json:"confidenceScore,omitempty"`
	// Followers: Follower count.
	Followers *int64 `json:"followers,omitempty"`
	// Following: Accounts followed.
	Following *int64 `json:"following,omitempty"`
	// Location: Location as written on the profile.
	Location *string `json:"location,omitempty"`
	// Name: Display name.
	Name *string `json:"name,omitempty"`
	// ProfileURL: GitHub profile URL.
	ProfileURL *string `json:"profileUrl,omitempty"`
	// PublicRepoCount: Public repository count.
	PublicRepoCount *int64 `json:"publicRepoCount,omitempty"`
}

// PersonEnrichmentCrustdataV3DataLocation is a generated object type.
//
// Where the person is based.
type PersonEnrichmentCrustdataV3DataLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// Label: Location as written on the profile.
	Label *string `json:"label,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
}

// PersonEnrichmentCrustdataV3PastPosition is a generated object type.
type PersonEnrichmentCrustdataV3PastPosition struct {
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyID: Employer Crustdata company id, usable as companyId in Company Identify - Crustdata v3.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Role description.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndedUtc: When the role ended. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// FunctionCategory: Job function.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// Location: Where the role is based.
	Location *string `json:"location,omitempty"`
	// Seniority: Seniority level, e.g. CXO.
	Seniority *string `json:"seniority,omitempty"`
	// StartedUtc: When the role started. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
	// Title: Job title.
	Title *string `json:"title,omitempty"`
}

// PersonEnrichmentDatalegionInput is the request body for Person Enrichment - Data Legion (person_enrichment.datalegion).
type PersonEnrichmentDatalegionInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: Any email address the person uses, work or personal. Send exactly one of email, phone or socialUrl.
	Email *string `json:"email,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MinConfidence: Lowest match confidence that still counts as found. Omit it for Data Legion's default.
	MinConfidence *string `json:"minConfidence,omitempty"`
	// Phone: Phone number with its country code, e.g. +1 415 555 0100.
	Phone *string `json:"phone,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Required: Fields a match must have, as a Data Legion expression over its snake_case field names combined with AND, OR and parentheses, e.g. work_email OR mobile_phone, or phones.type:mobile. A match without them counts as not found.
	Required *string `json:"required,omitempty"`
	// SocialURL: Social profile URL: LinkedIn (linkedin.com/in/...), GitHub, X and similar networks. A LinkedIn URL matches most reliably.
	SocialURL *string `json:"socialUrl,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentDatalegionData is the data payload for Person Enrichment - Data Legion (person_enrichment.datalegion).
type PersonEnrichmentDatalegionData struct {
	// Age: Age in years.
	Age *int64 `json:"age,omitempty"`
	// AverageTenureMonths: Average months the person stays in a job.
	AverageTenureMonths *float64 `json:"averageTenureMonths,omitempty"`
	// BirthDate: Date of birth, as precise as Data Legion holds it.
	BirthDate *string `json:"birthDate,omitempty"`
	// BirthDay: Day of the month of birth.
	BirthDay *int64 `json:"birthDay,omitempty"`
	// BirthMonth: Month of birth, 1 to 12.
	BirthMonth *int64 `json:"birthMonth,omitempty"`
	// BirthYear: Year of birth.
	BirthYear *int64 `json:"birthYear,omitempty"`
	// Certifications: Professional certifications.
	Certifications []PersonEnrichmentDatalegionCertification `json:"certifications,omitempty"`
	// Company: Current employer.
	Company *PersonEnrichmentDatalegionDataCompany `json:"company,omitempty"`
	// DatasetVersion: Data Legion dataset build the record came from.
	DatasetVersion *string `json:"datasetVersion,omitempty"`
	// Education: Schools attended.
	Education []PersonEnrichmentDatalegionEducation `json:"education,omitempty"`
	// Emails: Every email address Data Legion holds for the person, work and personal.
	Emails []PersonEnrichmentDatalegionEmail `json:"emails,omitempty"`
	// ExpenseCategory: Budget line of the current job, e.g. research_and_development, sales_and_marketing.
	ExpenseCategory *string `json:"expenseCategory,omitempty"`
	// Experience: Work history, current jobs marked isCurrent.
	Experience []PersonEnrichmentDatalegionExperience `json:"experience,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Full name, lowercase as Data Legion normalizes it.
	FullName *string `json:"fullName"`
	// Headline: Profile headline, as the person writes it.
	Headline *string `json:"headline,omitempty"`
	// HighestDegree: Highest degree level, e.g. bachelors, masters, doctorate.
	HighestDegree *string `json:"highestDegree,omitempty"`
	// IsDecisionMaker: True when the current job is a buying decision-maker role.
	IsDecisionMaker *bool `json:"isDecisionMaker,omitempty"`
	// IsPlatformWorker: True when the current job is gig or platform work, such as ride-hailing or delivery.
	IsPlatformWorker *bool `json:"isPlatformWorker,omitempty"`
	// JobChangedUtc: UTC epoch timestamp in seconds (Unix time) the current job last changed. Multiply by 1000 for a JS Date in milliseconds.
	JobChangedUtc *int64 `json:"jobChangedUtc,omitempty"`
	// JobFunction: Function of the current job, e.g. engineering, sales, marketing.
	JobFunction *string `json:"jobFunction,omitempty"`
	// JobTitle: Current job title, lowercase.
	JobTitle *string `json:"jobTitle,omitempty"`
	// JobVerifiedUtc: UTC epoch timestamp in seconds (Unix time) the current job was last confirmed. Multiply by 1000 for a JS Date in milliseconds.
	JobVerifiedUtc *int64 `json:"jobVerifiedUtc,omitempty"`
	// Languages: Languages the person speaks.
	Languages []PersonEnrichmentDatalegionLanguage `json:"languages,omitempty"`
	// LastInitial: Last initial.
	LastInitial *string `json:"lastInitial,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) Data Legion last saw the person. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// LegionID: Data Legion persistent person id.
	LegionID *string `json:"legionId,omitempty"`
	// LinkedinConnections: LinkedIn connection count; LinkedIn caps what it shows at 500.
	LinkedinConnections *int64 `json:"linkedinConnections,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Where the person lives now.
	Location *PersonEnrichmentDatalegionDataLocation `json:"location,omitempty"`
	// Locations: Every place Data Legion holds for the person, current and past.
	Locations []PersonEnrichmentDatalegionLocation `json:"locations,omitempty"`
	// MatchConfidence: How sure the match is: high, moderate or low.
	MatchConfidence *string `json:"matchConfidence,omitempty"`
	// MatchType: How the identifier matched, e.g. exact.
	MatchType *string `json:"matchType,omitempty"`
	// MatchedOn: Identifiers the match was made on, e.g. linkedin_url or email.
	MatchedOn []string `json:"matchedOn,omitempty"`
	// MiddleInitial: Middle initial.
	MiddleInitial *string `json:"middleInitial,omitempty"`
	// MiddleName: Middle name.
	MiddleName *string `json:"middleName,omitempty"`
	// MobilePhone: Best mobile phone number, in E.164 form.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// NumSources: Number of sources Data Legion merged into this record.
	NumSources *int64 `json:"numSources,omitempty"`
	// Phones: Every phone number Data Legion holds for the person.
	Phones []PersonEnrichmentDatalegionPhone `json:"phones,omitempty"`
	// Prefix: Name prefix, e.g. dr.
	Prefix *string `json:"prefix,omitempty"`
	// Profiles: Social profiles Data Legion links to the person.
	Profiles []PersonEnrichmentDatalegionProfile `json:"profiles,omitempty"`
	// Seniority: Seniority of the current job, e.g. owner, c_level, director, manager, senior.
	Seniority *string `json:"seniority,omitempty"`
	// Sex: Sex, male or female.
	Sex *string `json:"sex,omitempty"`
	// Skills: Skills listed on the profile, lowercase.
	Skills []string `json:"skills,omitempty"`
	// Suffix: Name suffix, e.g. jr.
	Suffix *string `json:"suffix,omitempty"`
	// Summary: Profile summary, as the person writes it.
	Summary *string `json:"summary,omitempty"`
	// WorkEmail: Current work email address.
	WorkEmail *string `json:"workEmail,omitempty"`
	// YearsOfExperience: Years of work experience.
	YearsOfExperience *float64 `json:"yearsOfExperience,omitempty"`
}

// PersonEnrichmentDatalegionCertification is a generated object type.
type PersonEnrichmentDatalegionCertification struct {
	// CredentialID: Credential id the issuer assigned.
	CredentialID *string `json:"credentialId,omitempty"`
	// ExpirationDate: Expiry month as YYYY-MM or year as YYYY.
	ExpirationDate *string `json:"expirationDate,omitempty"`
	// Institution: Issuing institution, lowercase.
	Institution *string `json:"institution,omitempty"`
	// IssueDate: Issue month as YYYY-MM or year as YYYY.
	IssueDate *string `json:"issueDate,omitempty"`
	// Name: Certification name, lowercase.
	Name *string `json:"name,omitempty"`
}

// PersonEnrichmentDatalegionDataCompany is a generated object type.
//
// Current employer.
type PersonEnrichmentDatalegionDataCompany struct {
	// CompanyID: Data Legion persistent company id, the legionId company_enrichment.datalegion returns.
	CompanyID *string `json:"companyId,omitempty"`
	// Industry: Employer industry.
	Industry *string `json:"industry,omitempty"`
	// LinkedinID: Employer LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Employer LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Employer name, lowercase.
	Name *string `json:"name,omitempty"`
	// Size: Employer headcount band, e.g. 5001-10000.
	Size *string `json:"size,omitempty"`
	// Website: Employer website domain.
	Website *string `json:"website,omitempty"`
}

// PersonEnrichmentDatalegionEducation is a generated object type.
type PersonEnrichmentDatalegionEducation struct {
	// Degree: Degree earned, lowercase, e.g. master of science.
	Degree *string `json:"degree,omitempty"`
	// DegreeLevel: Degree level, e.g. bachelors, masters.
	DegreeLevel *string `json:"degreeLevel,omitempty"`
	// EndDate: End as YYYY-MM or YYYY.
	EndDate *string `json:"endDate,omitempty"`
	// FieldOfStudy: Field of study, lowercase.
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	// IsCurrent: True while the person is still enrolled.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// SchoolLinkedinURL: School LinkedIn page URL.
	SchoolLinkedinURL *string `json:"schoolLinkedinUrl,omitempty"`
	// SchoolName: School name, lowercase.
	SchoolName *string `json:"schoolName,omitempty"`
	// SchoolWebsite: School website domain.
	SchoolWebsite *string `json:"schoolWebsite,omitempty"`
	// StartDate: Start as YYYY-MM or YYYY.
	StartDate *string `json:"startDate,omitempty"`
}

// PersonEnrichmentDatalegionEmail is a generated object type.
type PersonEnrichmentDatalegionEmail struct {
	// Address: Email address.
	Address string `json:"address"`
	// Confidence: How sure Data Legion is the address belongs to the person: high, moderate or low.
	Confidence *string `json:"confidence,omitempty"`
	// IsCurrent: True while the address is still in use.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) the address was last seen. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// NumSources: Number of sources the address was seen in.
	NumSources *int64 `json:"numSources,omitempty"`
	// Type: Kind of address, e.g. professional or personal.
	Type *string `json:"type,omitempty"`
	// Validated: True when Data Legion has checked the address with the mail server.
	Validated *bool `json:"validated,omitempty"`
	// ValidationStatus: Result of that check, e.g. valid.
	ValidationStatus *string `json:"validationStatus,omitempty"`
}

// PersonEnrichmentDatalegionExperience is a generated object type.
type PersonEnrichmentDatalegionExperience struct {
	// CompanyID: Data Legion persistent company id of the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustry: Employer industry.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: Employer LinkedIn numeric id.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name, lowercase.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanySize: Employer headcount band.
	CompanySize *string `json:"companySize,omitempty"`
	// CompanyWebsite: Employer website domain.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// Description: Job description, as the person writes it.
	Description *string `json:"description,omitempty"`
	// EndDate: End of the job as YYYY-MM or YYYY; absent for a current job.
	EndDate *string `json:"endDate,omitempty"`
	// ExpenseCategory: Budget line of the job, e.g. research_and_development.
	ExpenseCategory *string `json:"expenseCategory,omitempty"`
	// IsCurrent: True for a job the person still holds.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// IsDecisionMaker: True when the job is a buying decision-maker role.
	IsDecisionMaker *bool `json:"isDecisionMaker,omitempty"`
	// IsPlatformWorker: True when the job is gig or platform work.
	IsPlatformWorker *bool `json:"isPlatformWorker,omitempty"`
	// JobFunction: Function of the job, e.g. engineering, sales.
	JobFunction *string `json:"jobFunction,omitempty"`
	// Seniority: Seniority of the job, e.g. owner, director, manager.
	Seniority *string `json:"seniority,omitempty"`
	// StartDate: Start of the job as YYYY-MM or YYYY.
	StartDate *string `json:"startDate,omitempty"`
	// TenureMonths: Months in the job.
	TenureMonths *float64 `json:"tenureMonths,omitempty"`
	// Title: Job title, lowercase.
	Title *string `json:"title,omitempty"`
}

// PersonEnrichmentDatalegionLanguage is a generated object type.
type PersonEnrichmentDatalegionLanguage struct {
	// Name: Language, lowercase, e.g. english.
	Name string `json:"name"`
	// Proficiency: Proficiency, e.g. native, professional.
	Proficiency *string `json:"proficiency,omitempty"`
}

// PersonEnrichmentDatalegionDataLocation is a generated object type.
//
// Where the person lives now.
type PersonEnrichmentDatalegionDataLocation struct {
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code, e.g. US.
	CountryCode *string `json:"countryCode,omitempty"`
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// RegionCode: ISO 3166-2 region code, e.g. US-MA.
	RegionCode *string `json:"regionCode,omitempty"`
}

// PersonEnrichmentDatalegionLocation is a generated object type.
type PersonEnrichmentDatalegionLocation struct {
	// AddressLine2: Second line of the address.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// Confidence: How sure Data Legion is of the place: high, moderate or low.
	Confidence *string `json:"confidence,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code, e.g. US.
	CountryCode *string `json:"countryCode,omitempty"`
	// Geo: Coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// IsCurrent: True for where the person lives now.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) the place was last seen. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// RegionCode: ISO 3166-2 region code, e.g. US-MA.
	RegionCode *string `json:"regionCode,omitempty"`
	// StreetAddress: Street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
}

// PersonEnrichmentDatalegionPhone is a generated object type.
type PersonEnrichmentDatalegionPhone struct {
	// Confidence: How sure Data Legion is the number belongs to the person: high, moderate or low.
	Confidence *string `json:"confidence,omitempty"`
	// IsCurrent: True while the number is still in use.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) the number was last seen. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// NumSources: Number of sources the number was seen in.
	NumSources *int64 `json:"numSources,omitempty"`
	// Number: Phone number in E.164 form.
	Number string `json:"number"`
	// Type: Kind of line, e.g. mobile or landline.
	Type *string `json:"type,omitempty"`
}

// PersonEnrichmentDatalegionProfile is a generated object type.
type PersonEnrichmentDatalegionProfile struct {
	// Confidence: How sure Data Legion is the profile belongs to the person: high, moderate or low.
	Confidence *string `json:"confidence,omitempty"`
	// IsCurrent: True while the profile is still active.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time) the profile was last seen. Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *int64 `json:"lastSeenUtc,omitempty"`
	// Network: Network the profile is on, e.g. linkedin, github, x, facebook.
	Network string `json:"network"`
	// ProfileID: Numeric or opaque id on that network.
	ProfileID *string `json:"profileId,omitempty"`
	// URL: Profile URL.
	URL *string `json:"url,omitempty"`
	// Username: Handle on that network.
	Username *string `json:"username,omitempty"`
}

// PersonEnrichmentFullenrichBulkInput is the request body for Bulk Person Enrichment - FullEnrich (person_enrichment.fullenrich_bulk).
type PersonEnrichmentFullenrichBulkInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Contacts: People to enrich, up to 99 per call. You are charged only for the contacts the waterfall resolves, though the funds held cover every contact you submit until the call settles. Each entry is passed to FullEnrich exactly as you write it, which is why these keys are snake_case while the rest of the API is camelCase. Give a name plus an employer (company_name or domain), or a linkedin_url, or both - more identity means a better hit rate.
	Contacts []PersonEnrichmentFullenrichBulkInputContact `json:"contacts"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentFullenrichBulkInputContact is a generated object type.
type PersonEnrichmentFullenrichBulkInputContact struct {
	// CompanyName: Employer name. Use this when you do not have the domain.
	CompanyName *string `json:"company_name,omitempty"`
	// Custom: Your own tags for this entry, echoed back on the matching output row so you can join results to your records.
	Custom map[string]any `json:"custom,omitempty"`
	// Domain: Employer's website domain, e.g. stripe.com. The strongest employer signal.
	Domain *string `json:"domain,omitempty"`
	// EnrichFields: What to look for: contact.emails for work addresses, contact.personal_emails for personal ones. Required, and at least one entry. Mobile numbers are not offered here because they cost roughly ten times an email and this SKU is priced per resolved contact at the email rate.
	EnrichFields []string `json:"enrich_fields"`
	// FirstName: Person's first name. Pair it with last_name.
	FirstName *string `json:"first_name,omitempty"`
	// LastName: Person's last name. Pair it with first_name.
	LastName *string `json:"last_name,omitempty"`
	// LinkedinURL: LinkedIn profile URL. On its own this is enough to identify the person.
	LinkedinURL *string `json:"linkedin_url,omitempty"`
}

// PersonEnrichmentFullenrichBulkData is the data payload for Bulk Person Enrichment - FullEnrich (person_enrichment.fullenrich_bulk).
type PersonEnrichmentFullenrichBulkData struct {
	// Contacts: One row per contact the waterfall resolved, in the order you sent them. Contacts it could not resolve are left out and are not billed, so match your rows back by the tags you set in custom, or by name and company.
	Contacts []PersonEnrichmentFullenrichBulkContact `json:"contacts"`
}

// PersonEnrichmentFullenrichBulkContact is a generated object type.
type PersonEnrichmentFullenrichBulkContact struct {
	// CompanyDomain: Company domain as you supplied it.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyName: Company name as you supplied it.
	CompanyName *string `json:"companyName,omitempty"`
	// Custom: The tags you attached to this entry, echoed back so you can join rows to your own records.
	Custom map[string]any `json:"custom,omitempty"`
	// Email: Best work email FullEnrich found for this person.
	Email *string `json:"email,omitempty"`
	// EmailStatus: Deliverability verdict for that address, e.g. DELIVERABLE or HIGH_PROBABILITY.
	EmailStatus *string `json:"emailStatus,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Full name.
	FullName *string `json:"fullName,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// PersonalEmails: Personal addresses found, each with its own deliverability verdict.
	PersonalEmails []PersonEnrichmentFullenrichBulkContactPersonalEmail `json:"personalEmails,omitempty"`
	// Profile: The person behind the match: identity, location, current role and employer, history, education, languages and skills. Absent when nothing matched.
	Profile *PersonEnrichmentFullenrichBulkContactProfile `json:"profile,omitempty"`
	// WorkEmails: Every work address found, best first, each with its own deliverability verdict.
	WorkEmails []PersonEnrichmentFullenrichBulkContactWorkEmail `json:"workEmails,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactPersonalEmail is a generated object type.
type PersonEnrichmentFullenrichBulkContactPersonalEmail struct {
	// Email: Best work email FullEnrich found for this person.
	Email *string `json:"email,omitempty"`
	// Status: Deliverability verdict.
	Status *string `json:"status,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfile is a generated object type.
//
// The person behind the match: identity, location, current role and employer, history, education, languages and skills. Absent when nothing matched.
type PersonEnrichmentFullenrichBulkContactProfile struct {
	// City: City the person is in.
	City *string `json:"city,omitempty"`
	// Company: The person's current employer, with FullEnrich's full firmographic record.
	Company *PersonEnrichmentFullenrichBulkContactProfileCompany `json:"company,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Description: Profile summary text.
	Description *string `json:"description,omitempty"`
	// Educations: Education history.
	Educations []PersonEnrichmentFullenrichBulkContactProfileEducation `json:"educations,omitempty"`
	// EmploymentHistory: Every role on the record, current and past.
	EmploymentHistory []PersonEnrichmentFullenrichBulkContactProfileEmploymentHistory `json:"employmentHistory,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Full name.
	FullName *string `json:"fullName,omitempty"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// IsCurrent: True while the role is current.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// JobStartUtc: UTC epoch timestamp in seconds (Unix time) the current role started. Multiply by 1000 for a JS Date in milliseconds.
	JobStartUtc *float64 `json:"jobStartUtc,omitempty"`
	// JobTitle: Job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Languages: Languages the person speaks.
	Languages []PersonEnrichmentFullenrichBulkContactProfileLanguage `json:"languages,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinHandle: LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// ProfileID: FullEnrich's own person identifier.
	ProfileID *string `json:"profileId,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// Seniority: Seniority band.
	Seniority *string `json:"seniority,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfileCompany is a generated object type.
//
// The person's current employer, with FullEnrich's full firmographic record.
type PersonEnrichmentFullenrichBulkContactProfileCompany struct {
	// CompanyID: FullEnrich's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Ownership type, e.g. Public Company, Privately Held.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Profile summary text.
	Description *string `json:"description,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// FoundedYear: Year the company was founded. Zero when FullEnrich holds none.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// Headcount: Employees FullEnrich currently counts.
	Headcount *int64 `json:"headcount,omitempty"`
	// HeadcountRange: Employee headcount band, e.g. 5001-10000.
	HeadcountRange *string `json:"headcountRange,omitempty"`
	// Headquarters: Headquarters address.
	Headquarters *PersonEnrichmentFullenrichBulkContactProfileCompanyHeadquarters `json:"headquarters,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Main industry.
	Industry *string `json:"industry,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinHandle: LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// Offices: Every other office FullEnrich holds for the company.
	Offices []PersonEnrichmentFullenrichBulkContactProfileCompanyOffice `json:"offices,omitempty"`
	// Specialties: Specialties the company lists for itself.
	Specialties []string `json:"specialties,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfileCompanyHeadquarters is a generated object type.
//
// Headquarters address.
type PersonEnrichmentFullenrichBulkContactProfileCompanyHeadquarters struct {
	// City: City the person is in.
	City *string `json:"city,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfileCompanyOffice is a generated object type.
type PersonEnrichmentFullenrichBulkContactProfileCompanyOffice struct {
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfileEducation is a generated object type.
type PersonEnrichmentFullenrichBulkContactProfileEducation struct {
	// Degree: Degree earned.
	Degree *string `json:"degree,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time) study ended. Multiply by 1000 for a JS Date in milliseconds.
	EndUtc *float64 `json:"endUtc,omitempty"`
	// SchoolName: School name.
	SchoolName *string `json:"schoolName,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time) the role started. Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *float64 `json:"startUtc,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfileEmploymentHistory is a generated object type.
type PersonEnrichmentFullenrichBulkContactProfileEmploymentHistory struct {
	// CompanyCity: Employer headquarters city.
	CompanyCity *string `json:"companyCity,omitempty"`
	// CompanyCountry: Employer headquarters country.
	CompanyCountry *string `json:"companyCountry,omitempty"`
	// CompanyDescription: Employer description.
	CompanyDescription *string `json:"companyDescription,omitempty"`
	// CompanyDomain: Company domain as you supplied it.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyFoundedYear: Year the employer was founded.
	CompanyFoundedYear *int64 `json:"companyFoundedYear,omitempty"`
	// CompanyHeadcount: Employer headcount.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount range, e.g. 5001-10000.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyID: FullEnrich identifier for the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyImage: Employer logo URL.
	CompanyImage *string `json:"companyImage,omitempty"`
	// CompanyIndustry: Employer primary industry.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: Employer LinkedIn numeric id.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name as you supplied it.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyRegion: Employer headquarters region or state.
	CompanyRegion *string `json:"companyRegion,omitempty"`
	// CompanyStreet: Employer headquarters street address.
	CompanyStreet *string `json:"companyStreet,omitempty"`
	// CompanyType: Employer company type, e.g. Nonprofit.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// IsCurrent: True while the role is current.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// JobTitle: Job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Seniority: Seniority band.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time) the role started. Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *float64 `json:"startUtc,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactProfileLanguage is a generated object type.
type PersonEnrichmentFullenrichBulkContactProfileLanguage struct {
	// Language: Language name.
	Language *string `json:"language,omitempty"`
	// Proficiency: Proficiency band, e.g. FULL_PROFESSIONAL.
	Proficiency *string `json:"proficiency,omitempty"`
}

// PersonEnrichmentFullenrichBulkContactWorkEmail is a generated object type.
type PersonEnrichmentFullenrichBulkContactWorkEmail struct {
	// Email: Best work email FullEnrich found for this person.
	Email *string `json:"email,omitempty"`
	// Status: Deliverability verdict.
	Status *string `json:"status,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailInput is the request body for Reverse Email Lookup - FullEnrich (person_enrichment.fullenrich_reverse_email).
type PersonEnrichmentFullenrichReverseEmailInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Contacts: Addresses to look up, up to 99 per call. You are charged only for the addresses that resolve to a person, though the funds held cover every address you submit until the call settles. Each entry is an object so you can tag it; the address itself goes in email.
	Contacts []PersonEnrichmentFullenrichReverseEmailInputContact `json:"contacts"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailInputContact is a generated object type.
type PersonEnrichmentFullenrichReverseEmailInputContact struct {
	// Custom: Your own tags for this entry, echoed back on the matching output row so you can join results to your records.
	Custom map[string]any `json:"custom,omitempty"`
	// Email: The address to look up.
	Email string `json:"email"`
}

// PersonEnrichmentFullenrichReverseEmailData is the data payload for Reverse Email Lookup - FullEnrich (person_enrichment.fullenrich_reverse_email).
type PersonEnrichmentFullenrichReverseEmailData struct {
	// Contacts: One row per address resolved to a person, in the order you sent them. Addresses that resolved to nobody are left out and are not billed; queriedEmail on each row tells you which address it answers.
	Contacts []PersonEnrichmentFullenrichReverseEmailContact `json:"contacts"`
}

// PersonEnrichmentFullenrichReverseEmailContact is a generated object type.
type PersonEnrichmentFullenrichReverseEmailContact struct {
	// Custom: The tags you attached to this entry, echoed back so you can join rows to your own records.
	Custom map[string]any `json:"custom,omitempty"`
	// Profile: The person behind the match: identity, location, current role and employer, history, education, languages and skills. Absent when nothing matched.
	Profile *PersonEnrichmentFullenrichReverseEmailContactProfile `json:"profile,omitempty"`
	// QueriedEmail: The address you asked about, echoed back.
	QueriedEmail *string `json:"queriedEmail,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfile is a generated object type.
//
// The person behind the match: identity, location, current role and employer, history, education, languages and skills. Absent when nothing matched.
type PersonEnrichmentFullenrichReverseEmailContactProfile struct {
	// City: City the person is in.
	City *string `json:"city,omitempty"`
	// Company: The person's current employer, with FullEnrich's full firmographic record.
	Company *PersonEnrichmentFullenrichReverseEmailContactProfileCompany `json:"company,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Description: Profile summary text.
	Description *string `json:"description,omitempty"`
	// Educations: Education history.
	Educations []PersonEnrichmentFullenrichReverseEmailContactProfileEducation `json:"educations,omitempty"`
	// EmploymentHistory: Every role on the record, current and past.
	EmploymentHistory []PersonEnrichmentFullenrichReverseEmailContactProfileEmploymentHistory `json:"employmentHistory,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Full name.
	FullName *string `json:"fullName,omitempty"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// IsCurrent: True while the role is current.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// JobStartUtc: UTC epoch timestamp in seconds (Unix time) the current role started. Multiply by 1000 for a JS Date in milliseconds.
	JobStartUtc *float64 `json:"jobStartUtc,omitempty"`
	// JobTitle: Job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Languages: Languages the person speaks.
	Languages []PersonEnrichmentFullenrichReverseEmailContactProfileLanguage `json:"languages,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinHandle: LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// ProfileID: FullEnrich's own person identifier.
	ProfileID *string `json:"profileId,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// Seniority: Seniority band.
	Seniority *string `json:"seniority,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfileCompany is a generated object type.
//
// The person's current employer, with FullEnrich's full firmographic record.
type PersonEnrichmentFullenrichReverseEmailContactProfileCompany struct {
	// CompanyID: FullEnrich's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Ownership type, e.g. Public Company, Privately Held.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Profile summary text.
	Description *string `json:"description,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// FoundedYear: Year the company was founded. Zero when FullEnrich holds none.
	FoundedYear *int64 `json:"foundedYear,omitempty"`
	// Headcount: Employees FullEnrich currently counts.
	Headcount *int64 `json:"headcount,omitempty"`
	// HeadcountRange: Employee headcount band, e.g. 5001-10000.
	HeadcountRange *string `json:"headcountRange,omitempty"`
	// Headquarters: Headquarters address.
	Headquarters *PersonEnrichmentFullenrichReverseEmailContactProfileCompanyHeadquarters `json:"headquarters,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Main industry.
	Industry *string `json:"industry,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinHandle: LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// Offices: Every other office FullEnrich holds for the company.
	Offices []PersonEnrichmentFullenrichReverseEmailContactProfileCompanyOffice `json:"offices,omitempty"`
	// Specialties: Specialties the company lists for itself.
	Specialties []string `json:"specialties,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfileCompanyHeadquarters is a generated object type.
//
// Headquarters address.
type PersonEnrichmentFullenrichReverseEmailContactProfileCompanyHeadquarters struct {
	// City: City the person is in.
	City *string `json:"city,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfileCompanyOffice is a generated object type.
type PersonEnrichmentFullenrichReverseEmailContactProfileCompanyOffice struct {
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfileEducation is a generated object type.
type PersonEnrichmentFullenrichReverseEmailContactProfileEducation struct {
	// Degree: Degree earned.
	Degree *string `json:"degree,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time) study ended. Multiply by 1000 for a JS Date in milliseconds.
	EndUtc *float64 `json:"endUtc,omitempty"`
	// SchoolName: School name.
	SchoolName *string `json:"schoolName,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time) the role started. Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *float64 `json:"startUtc,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfileEmploymentHistory is a generated object type.
type PersonEnrichmentFullenrichReverseEmailContactProfileEmploymentHistory struct {
	// CompanyCity: Employer headquarters city.
	CompanyCity *string `json:"companyCity,omitempty"`
	// CompanyCountry: Employer headquarters country.
	CompanyCountry *string `json:"companyCountry,omitempty"`
	// CompanyDescription: Employer description.
	CompanyDescription *string `json:"companyDescription,omitempty"`
	// CompanyDomain: Company domain as you supplied it.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyFoundedYear: Year the employer was founded.
	CompanyFoundedYear *int64 `json:"companyFoundedYear,omitempty"`
	// CompanyHeadcount: Employer headcount.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount range, e.g. 5001-10000.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyID: FullEnrich identifier for the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyImage: Employer logo URL.
	CompanyImage *string `json:"companyImage,omitempty"`
	// CompanyIndustry: Employer primary industry.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: Employer LinkedIn numeric id.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name as you supplied it.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyRegion: Employer headquarters region or state.
	CompanyRegion *string `json:"companyRegion,omitempty"`
	// CompanyStreet: Employer headquarters street address.
	CompanyStreet *string `json:"companyStreet,omitempty"`
	// CompanyType: Employer company type, e.g. Nonprofit.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// IsCurrent: True while the role is current.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// JobTitle: Job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Seniority: Seniority band.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time) the role started. Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *float64 `json:"startUtc,omitempty"`
}

// PersonEnrichmentFullenrichReverseEmailContactProfileLanguage is a generated object type.
type PersonEnrichmentFullenrichReverseEmailContactProfileLanguage struct {
	// Language: Language name.
	Language *string `json:"language,omitempty"`
	// Proficiency: Proficiency band, e.g. FULL_PROFESSIONAL.
	Proficiency *string `json:"proficiency,omitempty"`
}

// PersonEnrichmentLushaInput is the request body for Person Enrichment - Lusha (person_enrichment.lusha).
type PersonEnrichmentLushaInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Employer domain, e.g. apollo.io. Secondary identifier for a name-based lookup.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyName: Employer name. Secondary identifier for a name-based lookup; companyDomain matches more reliably.
	CompanyName *string `json:"companyName,omitempty"`
	// Email: Known email address, used to resolve the person's identity.
	Email *string `json:"email,omitempty"`
	// FirstName: First name. Send with lastName plus companyName or companyDomain.
	FirstName *string `json:"firstName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Last name. Send with firstName plus companyName or companyDomain.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL (linkedin.com/in/...). Highest match rate.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RefreshJobInfo: Force a fresh job title and employer lookup instead of the cached one.
	RefreshJobInfo *bool `json:"refreshJobInfo,omitempty"`
	// RevealEmails: Reveal email addresses. Defaults to true upstream.
	RevealEmails *bool `json:"revealEmails,omitempty"`
	// RevealPhones: Reveal phone numbers. Defaults to true upstream.
	RevealPhones *bool `json:"revealPhones,omitempty"`
	// Signals: Include buying-intent signals in the response.
	Signals *bool `json:"signals,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentLushaData is the data payload for Person Enrichment - Lusha (person_enrichment.lusha).
type PersonEnrichmentLushaData struct {
	// Company: The person's current employer.
	Company *PersonEnrichmentLushaDataCompany `json:"company,omitempty"`
	// ContactTags: Tags Lusha attaches to the contact.
	ContactTags []string `json:"contactTags,omitempty"`
	// Departments: Departments Lusha assigns the current role, e.g. General Management.
	Departments []string `json:"departments,omitempty"`
	// Email: Best email address Lusha holds, the first entry of emails.
	Email *string `json:"email,omitempty"`
	// Emails: Every email address Lusha holds for the person.
	Emails []PersonEnrichmentLushaEmail `json:"emails,omitempty"`
	// FirstName: Person's first name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// JobStartUtc: UTC epoch timestamp in seconds (Unix time) the person started the current role. Multiply by 1000 for a JS Date in milliseconds.
	JobStartUtc *float64 `json:"jobStartUtc,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastName: Person's last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinConnections: LinkedIn connection count.
	LinkedinConnections *int64 `json:"linkedinConnections,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Where the person is located.
	Location *PersonEnrichmentLushaDataLocation `json:"location,omitempty"`
	// PersonID: Lusha's own person identifier.
	PersonID *string `json:"personId,omitempty"`
	// Phone: Best phone number Lusha holds, the first entry of phones.
	Phone *string `json:"phone,omitempty"`
	// Phones: Every phone number Lusha holds for the person.
	Phones []PersonEnrichmentLushaPhone `json:"phones,omitempty"`
	// PreviousJobTitle: Job title of the previous role Lusha holds.
	PreviousJobTitle *string `json:"previousJobTitle,omitempty"`
	// Seniority: Seniority band for the current role, e.g. Founder.
	Seniority *string `json:"seniority,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time) the record was last refreshed. Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// PersonEnrichmentLushaDataCompany is a generated object type.
//
// The person's current employer.
type PersonEnrichmentLushaDataCompany struct {
	// City: Headquarters city.
	City *string `json:"city,omitempty"`
	// CompanyID: Lusha's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// Continent: Headquarters continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Headquarters country.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 code for the headquarters country.
	CountryCode *string `json:"countryCode,omitempty"`
	// Description: Company description.
	Description *string `json:"description,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// EmailDomain: Domain the company's work email addresses use.
	EmailDomain *string `json:"emailDomain,omitempty"`
	// EmployeeRange: Employee headcount band as [min, max].
	EmployeeRange []int64 `json:"employeeRange,omitempty"`
	// FacebookURL: Company Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// Fqdn: Fully qualified host for the company website.
	Fqdn *string `json:"fqdn,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// MainIndustry: Top-level industry.
	MainIndustry *string `json:"mainIndustry,omitempty"`
	// NaicsCodes: NAICS classification codes for the company.
	NaicsCodes []PersonEnrichmentLushaDataCompanyNaicsCode `json:"naicsCodes,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// RevenueRange: Annual revenue band in USD as [min, max].
	RevenueRange []int64 `json:"revenueRange,omitempty"`
	// SicCodes: SIC classification codes for the company.
	SicCodes []PersonEnrichmentLushaDataCompanySicCode `json:"sicCodes,omitempty"`
	// State: Headquarters state or region.
	State *string `json:"state,omitempty"`
	// StateCode: Short code for the headquarters state or region.
	StateCode *string `json:"stateCode,omitempty"`
	// SubIndustry: Sub-industry.
	SubIndustry *string `json:"subIndustry,omitempty"`
	// Technologies: Technologies Lusha detects in the company's stack.
	Technologies []string `json:"technologies,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
	// XURL: Company X (Twitter) profile URL.
	XURL *string `json:"xUrl,omitempty"`
}

// PersonEnrichmentLushaDataCompanyNaicsCode is a generated object type.
type PersonEnrichmentLushaDataCompanyNaicsCode struct {
	// Code: NAICS code.
	Code *string `json:"code"`
	// Description: What the NAICS code covers.
	Description *string `json:"description,omitempty"`
}

// PersonEnrichmentLushaDataCompanySicCode is a generated object type.
type PersonEnrichmentLushaDataCompanySicCode struct {
	// Code: SIC code.
	Code *string `json:"code"`
	// Description: What the SIC code covers.
	Description *string `json:"description,omitempty"`
}

// PersonEnrichmentLushaEmail is a generated object type.
type PersonEnrichmentLushaEmail struct {
	// Confidence: Lusha's confidence grade for the address, e.g. A+.
	Confidence *string `json:"confidence,omitempty"`
	// Email: Email address.
	Email *string `json:"email"`
	// Type: Address kind, e.g. work or personal.
	Type *string `json:"type,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time) the address was last confirmed. Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// PersonEnrichmentLushaDataLocation is a generated object type.
//
// Where the person is located.
type PersonEnrichmentLushaDataLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Continent: Continent name.
	Continent *string `json:"continent,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// IsEuContact: True when Lusha classifies the contact as EU-resident.
	IsEuContact *bool `json:"isEuContact,omitempty"`
	// Latitude: Contact location latitude in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Contact location longitude in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
	// StateCode: State or region code.
	StateCode *string `json:"stateCode,omitempty"`
}

// PersonEnrichmentLushaPhone is a generated object type.
type PersonEnrichmentLushaPhone struct {
	// DoNotCall: True when the number is on a do-not-call list.
	DoNotCall *bool `json:"doNotCall,omitempty"`
	// Number: Phone number in international format.
	Number *string `json:"number"`
	// Type: Line kind, e.g. mobile or direct.
	Type *string `json:"type,omitempty"`
}

// PersonEnrichmentPeopledatalabsInput is the request body for Person Enrichment - People Data Labs (person_enrichment.peopledatalabs).
type PersonEnrichmentPeopledatalabsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// BirthDate: Known birth date, to disambiguate a name match.
	BirthDate *string `json:"birthDate,omitempty"`
	// Company: Company name, website or social URL where the person has worked.
	Company *string `json:"company,omitempty"`
	// Country: Country to match on.
	Country *string `json:"country,omitempty"`
	// DataInclude: Comma-separated People Data Labs fields to include, or a leading - list to exclude. Projection changes the payload only; it does not reduce what the call costs.
	DataInclude *string `json:"dataInclude,omitempty"`
	// Email: Any email address the person has used.
	Email *string `json:"email,omitempty"`
	// EmailHash: SHA-256 or MD5 hash of an email address, for privacy-preserving matching.
	EmailHash *string `json:"emailHash,omitempty"`
	// FirstName: First name. Send with lastName plus company, school or location.
	FirstName *string `json:"firstName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeIfMatched: Report which of the sent identifiers actually matched.
	IncludeIfMatched *bool `json:"includeIfMatched,omitempty"`
	// LastName: Last name. Send with firstName plus company, school or location.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinID: LinkedIn numeric member id (PDL calls this lid).
	LinkedinID *string `json:"linkedinId,omitempty"`
	// Locality: City or locality to match on.
	Locality *string `json:"locality,omitempty"`
	// Location: Free-form location string, e.g. brookline, massachusetts, united states.
	Location *string `json:"location,omitempty"`
	// MiddleName: Middle name.
	MiddleName *string `json:"middleName,omitempty"`
	// MinLikelihood: Minimum People Data Labs likelihood score a match must reach to count as found. Omitted, this SKU sends 6; the People Data Labs default is 2.
	MinLikelihood *int64 `json:"minLikelihood,omitempty"`
	// Name: Full name, as an alternative to firstName plus lastName.
	Name *string `json:"name,omitempty"`
	// PdlID: People Data Labs persistent person id, as returned by this SKU's pdlId output.
	PdlID *string `json:"pdlId,omitempty"`
	// Phone: Phone number in international form, e.g. +16176695906.
	Phone *string `json:"phone,omitempty"`
	// PostalCode: Postal or ZIP code to match on.
	PostalCode *string `json:"postalCode,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Profile: Social profile URL the person has used, e.g. a LinkedIn, Twitter, Facebook or GitHub profile. The strongest single identifier.
	Profile *string `json:"profile,omitempty"`
	// Region: State or region to match on.
	Region *string `json:"region,omitempty"`
	// Required: People Data Labs boolean expression over top-level fields that a match must satisfy, e.g. personal_emails or (emails and phone_numbers).
	Required *string `json:"required,omitempty"`
	// School: School the person attended, used to disambiguate a name match.
	School *string `json:"school,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// StreetAddress: Street address to match on.
	StreetAddress *string `json:"streetAddress,omitempty"`
	// Titlecase: Return text in title case instead of People Data Labs' lowercase default.
	Titlecase *bool `json:"titlecase,omitempty"`
}

// PersonEnrichmentPeopledatalabsData is the data payload for Person Enrichment - People Data Labs (person_enrichment.peopledatalabs).
type PersonEnrichmentPeopledatalabsData struct {
	// ActivityScore: People Data Labs' qualitative score for how recently the profile showed activity.
	ActivityScore *string `json:"activityScore,omitempty"`
	// BirthDate: Date of birth as People Data Labs reports it, YYYY-MM-DD.
	BirthDate *string `json:"birthDate,omitempty"`
	// BirthYear: Year of birth.
	BirthYear *int64 `json:"birthYear,omitempty"`
	// Company: The person's current employer.
	Company *PersonEnrichmentPeopledatalabsDataCompany `json:"company,omitempty"`
	// Countries: Every country associated with the person.
	Countries []string `json:"countries,omitempty"`
	// DatasetVersion: Version of the People Data Labs dataset this record came from.
	DatasetVersion *string `json:"datasetVersion,omitempty"`
	// Education: Education history.
	Education []PersonEnrichmentPeopledatalabsEducation `json:"education,omitempty"`
	// Emails: Every email address held for the person, with its kind.
	Emails []PersonEnrichmentPeopledatalabsEmail `json:"emails,omitempty"`
	// Experience: Work history, most relevant first.
	Experience []PersonEnrichmentPeopledatalabsExperience `json:"experience,omitempty"`
	// FacebookID: Facebook numeric id.
	FacebookID *string `json:"facebookId,omitempty"`
	// FacebookURL: Facebook profile URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// FacebookUsername: Facebook handle.
	FacebookUsername *string `json:"facebookUsername,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// GithubURL: GitHub profile URL.
	GithubURL *string `json:"githubUrl,omitempty"`
	// GithubUsername: GitHub handle.
	GithubUsername *string `json:"githubUsername,omitempty"`
	// Industry: Industry the person works in.
	Industry *string `json:"industry,omitempty"`
	// Interests: Interests the person lists.
	Interests []string `json:"interests,omitempty"`
	// JobChangedUtc: UTC epoch timestamp in seconds (Unix time) the person last changed jobs. Multiply by 1000 for a JS Date in milliseconds.
	JobChangedUtc *float64 `json:"jobChangedUtc,omitempty"`
	// JobStartDate: When the current role started, as People Data Labs reports it: YYYY, YYYY-MM or YYYY-MM-DD.
	JobStartDate *string `json:"jobStartDate,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// JobTitleClass: Normalized title class, e.g. research_and_development.
	JobTitleClass *string `json:"jobTitleClass,omitempty"`
	// JobTitleLevels: Seniority levels for the current title, e.g. cxo, owner.
	JobTitleLevels []string `json:"jobTitleLevels,omitempty"`
	// JobTitleRole: Normalized role for the current title, e.g. engineering.
	JobTitleRole *string `json:"jobTitleRole,omitempty"`
	// JobTitleSubRole: Normalized sub-role for the current title.
	JobTitleSubRole *string `json:"jobTitleSubRole,omitempty"`
	// JobVerifiedUtc: UTC epoch timestamp in seconds (Unix time) the current role was last verified. Multiply by 1000 for a JS Date in milliseconds.
	JobVerifiedUtc *float64 `json:"jobVerifiedUtc,omitempty"`
	// LastInitial: Last initial.
	LastInitial *string `json:"lastInitial,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// LinkedinUsername: LinkedIn vanity handle.
	LinkedinUsername *string `json:"linkedinUsername,omitempty"`
	// Location: Where the person lives.
	Location *PersonEnrichmentPeopledatalabsDataLocation `json:"location,omitempty"`
	// LocationNames: Every location People Data Labs has associated with the person.
	LocationNames []string `json:"locationNames,omitempty"`
	// MiddleInitial: Middle initial.
	MiddleInitial *string `json:"middleInitial,omitempty"`
	// MiddleName: Middle name.
	MiddleName *string `json:"middleName,omitempty"`
	// MobilePhone: Mobile phone number in international form.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// PdlID: People Data Labs persistent person id. Send it back as this SKU's pdlId input.
	PdlID *string `json:"pdlId,omitempty"`
	// PersonalEmails: Personal email addresses.
	PersonalEmails []string `json:"personalEmails,omitempty"`
	// PhoneNumbers: Every phone number held for the person.
	PhoneNumbers []string `json:"phoneNumbers,omitempty"`
	// ProfileScore: People Data Labs' qualitative score for how complete the profile is.
	ProfileScore *string `json:"profileScore,omitempty"`
	// Profiles: Every social profile linked to the person.
	Profiles []PersonEnrichmentPeopledatalabsProfile `json:"profiles,omitempty"`
	// RecommendedPersonalEmail: The personal address People Data Labs recommends reaching the person at.
	RecommendedPersonalEmail *string `json:"recommendedPersonalEmail,omitempty"`
	// Regions: Every region associated with the person.
	Regions []string `json:"regions,omitempty"`
	// Sex: Sex recorded for the person.
	Sex *string `json:"sex,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
	// StreetAddresses: Every street address associated with the person.
	StreetAddresses []PersonEnrichmentPeopledatalabsStreetAddresse `json:"streetAddresses,omitempty"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// TwitterUsername: X (Twitter) handle.
	TwitterUsername *string `json:"twitterUsername,omitempty"`
	// WorkEmail: Best work email address.
	WorkEmail *string `json:"workEmail,omitempty"`
}

// PersonEnrichmentPeopledatalabsDataCompany is a generated object type.
//
// The person's current employer.
type PersonEnrichmentPeopledatalabsDataCompany struct {
	// AddressLine2: Second line of the headquarters address.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// CompanyID: People Data Labs company id.
	CompanyID *string `json:"companyId,omitempty"`
	// Continent: Headquarters continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Headquarters country.
	Country *string `json:"country,omitempty"`
	// FacebookURL: Company Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// Geo: Headquarters coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// IndustryV2: Company industry on People Data Labs' newer taxonomy.
	IndustryV2 *string `json:"industryV2,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Locality: Headquarters city.
	Locality *string `json:"locality,omitempty"`
	// LocationName: Headquarters location as one display string.
	LocationName *string `json:"locationName,omitempty"`
	// Metro: Headquarters metro area.
	Metro *string `json:"metro,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// PostalCode: Headquarters postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: Headquarters state or region.
	Region *string `json:"region,omitempty"`
	// Size: Employee headcount band, e.g. 5001-10000.
	Size *string `json:"size,omitempty"`
	// StreetAddress: Headquarters street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
	// TwitterURL: Company X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Website: Company website domain.
	Website *string `json:"website,omitempty"`
}

// PersonEnrichmentPeopledatalabsEducation is a generated object type.
type PersonEnrichmentPeopledatalabsEducation struct {
	// Degrees: Degrees earned.
	Degrees []string `json:"degrees,omitempty"`
	// EndDate: When study ended.
	EndDate *string `json:"endDate,omitempty"`
	// Gpa: Grade point average, when the person published one.
	Gpa *float64 `json:"gpa,omitempty"`
	// Majors: Majors studied.
	Majors []string `json:"majors,omitempty"`
	// Minors: Minors studied.
	Minors []string `json:"minors,omitempty"`
	// SchoolID: People Data Labs school id.
	SchoolID *string `json:"schoolId,omitempty"`
	// SchoolLinkedinURL: School LinkedIn page URL.
	SchoolLinkedinURL *string `json:"schoolLinkedinUrl,omitempty"`
	// SchoolLocationName: School location as one display string.
	SchoolLocationName *string `json:"schoolLocationName,omitempty"`
	// SchoolName: School name.
	SchoolName *string `json:"schoolName,omitempty"`
	// SchoolType: School type, e.g. post-secondary institution.
	SchoolType *string `json:"schoolType,omitempty"`
	// SchoolWebsite: School website domain.
	SchoolWebsite *string `json:"schoolWebsite,omitempty"`
	// StartDate: When study started: YYYY, YYYY-MM or YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
}

// PersonEnrichmentPeopledatalabsEmail is a generated object type.
type PersonEnrichmentPeopledatalabsEmail struct {
	// Address: Email address.
	Address *string `json:"address"`
	// Type: Address kind, e.g. professional or personal.
	Type *string `json:"type,omitempty"`
}

// PersonEnrichmentPeopledatalabsExperience is a generated object type.
type PersonEnrichmentPeopledatalabsExperience struct {
	// CompanyContinent: Employer headquarters continent.
	CompanyContinent *string `json:"companyContinent,omitempty"`
	// CompanyFacebookURL: Employer Facebook page URL.
	CompanyFacebookURL *string `json:"companyFacebookUrl,omitempty"`
	// CompanyFounded: Year the employer was founded.
	CompanyFounded *int64 `json:"companyFounded,omitempty"`
	// CompanyGeo: Employer headquarters coordinates as "lat,lon".
	CompanyGeo *string `json:"companyGeo,omitempty"`
	// CompanyID: People Data Labs company id for the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustry: Employer industry.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyIndustryV2: Employer industry on the newer PeopleDataLabs taxonomy.
	CompanyIndustryV2 *string `json:"companyIndustryV2,omitempty"`
	// CompanyLinkedinID: Employer LinkedIn numeric id.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyLocality: Employer headquarters locality.
	CompanyLocality *string `json:"companyLocality,omitempty"`
	// CompanyLocationCountry: Employer headquarters country.
	CompanyLocationCountry *string `json:"companyLocationCountry,omitempty"`
	// CompanyLocationName: Employer headquarters as one display string.
	CompanyLocationName *string `json:"companyLocationName,omitempty"`
	// CompanyMetro: Employer headquarters metro area.
	CompanyMetro *string `json:"companyMetro,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyPostalCode: Employer headquarters postal code.
	CompanyPostalCode *string `json:"companyPostalCode,omitempty"`
	// CompanyRegion: Employer headquarters region or state.
	CompanyRegion *string `json:"companyRegion,omitempty"`
	// CompanySize: Employer headcount band.
	CompanySize *string `json:"companySize,omitempty"`
	// CompanyStreetAddress: Employer headquarters street address.
	CompanyStreetAddress *string `json:"companyStreetAddress,omitempty"`
	// CompanyTwitterURL: Employer X or Twitter profile URL.
	CompanyTwitterURL *string `json:"companyTwitterUrl,omitempty"`
	// CompanyWebsite: Employer website domain.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// EndDate: When the role ended, absent while the role is current.
	EndDate *string `json:"endDate,omitempty"`
	// IsPrimary: True for the role People Data Labs treats as current.
	IsPrimary *bool `json:"isPrimary,omitempty"`
	// LocationNames: Where the role was based.
	LocationNames []string `json:"locationNames,omitempty"`
	// StartDate: When the role started: YYYY, YYYY-MM or YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// Title: Job title held.
	Title *string `json:"title,omitempty"`
	// TitleClass: Normalized title class.
	TitleClass *string `json:"titleClass,omitempty"`
	// TitleLevels: Seniority levels for the title.
	TitleLevels []string `json:"titleLevels,omitempty"`
	// TitleRole: Normalized role for the title.
	TitleRole *string `json:"titleRole,omitempty"`
	// TitleSubRole: Normalized sub-role for the title.
	TitleSubRole *string `json:"titleSubRole,omitempty"`
}

// PersonEnrichmentPeopledatalabsDataLocation is a generated object type.
//
// Where the person lives.
type PersonEnrichmentPeopledatalabsDataLocation struct {
	// AddressLine2: Second line of the address.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// Geo: Coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// Metro: Metro area.
	Metro *string `json:"metro,omitempty"`
	// Name: Location as one display string.
	Name *string `json:"name,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// StreetAddress: Street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time) the location was last updated. Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *float64 `json:"updatedUtc,omitempty"`
}

// PersonEnrichmentPeopledatalabsProfile is a generated object type.
type PersonEnrichmentPeopledatalabsProfile struct {
	// Network: Network name, e.g. linkedin, github, twitter.
	Network *string `json:"network"`
	// ProfileID: Network's own id for the profile.
	ProfileID *string `json:"profileId,omitempty"`
	// URL: Profile URL.
	URL *string `json:"url,omitempty"`
	// Username: Handle on that network.
	Username *string `json:"username,omitempty"`
}

// PersonEnrichmentPeopledatalabsStreetAddresse is a generated object type.
type PersonEnrichmentPeopledatalabsStreetAddresse struct {
	// AddressLine2: Second line of the address.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// Geo: Coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// Metro: Metro area.
	Metro *string `json:"metro,omitempty"`
	// Name: Address location as one display string.
	Name *string `json:"name,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// StreetAddress: Street address.
	StreetAddress *string `json:"streetAddress,omitempty"`
}

// PersonEnrichmentProspeoInput is the request body for Person Enrichment - Prospeo (person_enrichment.prospeo).
type PersonEnrichmentProspeoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn page URL, for a more precise match.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name. Avoid sending it alone; many companies share a name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyWebsite: Employer domain, e.g. stripe.com. Preferred over companyName.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// Email: Known email address, used as the sole identity seed for a reverse lookup.
	Email *string `json:"email,omitempty"`
	// EnrichMobile: Reveal the mobile number. Without it the number comes back masked. Adds an extra charge to the call, charged to your balance only when a mobile number is found; a call paid on its own with x402 pays it either way.
	EnrichMobile *bool `json:"enrichMobile,omitempty"`
	// FirstName: First name. Send with lastName plus companyWebsite for the best hit rate.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Full name, as an alternative to firstName plus lastName.
	FullName *string `json:"fullName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL. The most accurate identifier, alone or with a name.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// OnlyVerifiedEmail: Return a match only when Prospeo has a verified email for it. Defaults to false.
	OnlyVerifiedEmail *bool `json:"onlyVerifiedEmail,omitempty"`
	// OnlyVerifiedMobile: Return a match only when Prospeo has a verified mobile for it.
	OnlyVerifiedMobile *bool `json:"onlyVerifiedMobile,omitempty"`
	// PersonID: Prospeo person id from an earlier People Search - Prospeo call.
	PersonID *string `json:"personId,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentProspeoData is the data payload for Person Enrichment - Prospeo (person_enrichment.prospeo).
type PersonEnrichmentProspeoData struct {
	// Company: The person's current employer, with Prospeo's full firmographic record.
	Company *PersonEnrichmentProspeoDataCompany `json:"company,omitempty"`
	// Email: Work email address. Prospeo returns the address only once it is revealed; status says why it is absent otherwise.
	Email *PersonEnrichmentProspeoDataEmail `json:"email,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FreeEnrichment: True when Prospeo served this record from cache and did not charge for it.
	FreeEnrichment *bool `json:"freeEnrichment,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// JobChangeDetectedUtc: UTC epoch timestamp in seconds (Unix time) Prospeo last detected a job change. Multiply by 1000 for a JS Date in milliseconds.
	JobChangeDetectedUtc *float64 `json:"jobChangeDetectedUtc,omitempty"`
	// JobHistory: Every role Prospeo holds for the person, most recent first.
	JobHistory []PersonEnrichmentProspeoJobHistory `json:"jobHistory,omitempty"`
	// JobKey: Prospeo's identifier for the current role.
	JobKey *string `json:"jobKey,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinMemberID: LinkedIn numeric member id.
	LinkedinMemberID *string `json:"linkedinMemberId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Where the person is located.
	Location *PersonEnrichmentProspeoDataLocation `json:"location,omitempty"`
	// Mobile: Mobile phone number. Digits are masked until the number is revealed; send enrichMobile to reveal it.
	Mobile *PersonEnrichmentProspeoDataMobile `json:"mobile,omitempty"`
	// PersonID: Prospeo's own person identifier. Send it back as this SKU's personId input.
	PersonID *string `json:"personId,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
}

// PersonEnrichmentProspeoDataCompany is a generated object type.
//
// The person's current employer, with Prospeo's full firmographic record.
type PersonEnrichmentProspeoDataCompany struct {
	// Attributes: What Prospeo detects about how the company sells.
	Attributes *PersonEnrichmentProspeoDataCompanyAttributes `json:"attributes,omitempty"`
	// CompanyID: Prospeo's own company identifier. Send it back as this SKU's companyId input.
	CompanyID *string `json:"companyId,omitempty"`
	// CrunchbaseURL: Company Crunchbase profile URL.
	CrunchbaseURL *string `json:"crunchbaseUrl,omitempty"`
	// Description: Company description as the company writes it.
	Description *string `json:"description,omitempty"`
	// DescriptionAi: Prospeo's own AI-written company summary.
	DescriptionAi *string `json:"descriptionAi,omitempty"`
	// DescriptionSEO: Meta description from the company's website.
	DescriptionSEO *string `json:"descriptionSeo,omitempty"`
	// Domain: Primary company domain.
	Domain *string `json:"domain,omitempty"`
	// EmailTech: How the company's email is hosted.
	EmailTech *PersonEnrichmentProspeoDataCompanyEmailTech `json:"emailTech,omitempty"`
	// EmployeeCount: Employees Prospeo currently counts.
	EmployeeCount *int64 `json:"employeeCount,omitempty"`
	// EmployeeCountOnProspeo: Employees of this company that Prospeo holds a profile for.
	EmployeeCountOnProspeo *int64 `json:"employeeCountOnProspeo,omitempty"`
	// EmployeeRange: Employee headcount band, e.g. 10000+.
	EmployeeRange *string `json:"employeeRange,omitempty"`
	// FacebookURL: Company Facebook page URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// Founded: Year the company was founded.
	Founded *int64 `json:"founded,omitempty"`
	// Funding: Funding history.
	Funding *PersonEnrichmentProspeoDataCompanyFunding `json:"funding,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// InstagramURL: Company Instagram profile URL.
	InstagramURL *string `json:"instagramUrl,omitempty"`
	// JobPostings: Open roles Prospeo currently sees for the company.
	JobPostings *PersonEnrichmentProspeoDataCompanyJobPostings `json:"jobPostings,omitempty"`
	// Keywords: Keywords Prospeo assigns the company.
	Keywords []string `json:"keywords,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Company headquarters.
	Location *PersonEnrichmentProspeoDataCompanyLocation `json:"location,omitempty"`
	// NaicsCodes: NAICS classification codes for the company.
	NaicsCodes []string `json:"naicsCodes,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// OtherWebsites: Other domains the company owns.
	OtherWebsites []string `json:"otherWebsites,omitempty"`
	// PhoneHq: Headquarters switchboard number.
	PhoneHq *PersonEnrichmentProspeoDataCompanyPhoneHq `json:"phoneHq,omitempty"`
	// RevenueRange: Annual revenue band in USD.
	RevenueRange *PersonEnrichmentProspeoDataCompanyRevenueRange `json:"revenueRange,omitempty"`
	// RevenueRangePrinted: Annual revenue band as a display string.
	RevenueRangePrinted *string `json:"revenueRangePrinted,omitempty"`
	// SicCodes: SIC classification codes for the company.
	SicCodes []string `json:"sicCodes,omitempty"`
	// Technologies: Technologies Prospeo detects in the company's stack.
	Technologies []string `json:"technologies,omitempty"`
	// TwitterURL: Company X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// Type: Ownership type, e.g. Private, Public, Non Profit.
	Type *string `json:"type,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
	// YoutubeURL: Company YouTube channel URL.
	YoutubeURL *string `json:"youtubeUrl,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyAttributes is a generated object type.
//
// What Prospeo detects about how the company sells.
type PersonEnrichmentProspeoDataCompanyAttributes struct {
	// HasDemo: The website offers a demo.
	HasDemo *bool `json:"hasDemo,omitempty"`
	// HasDownloadable: The website offers a download.
	HasDownloadable *bool `json:"hasDownloadable,omitempty"`
	// HasFreeTrial: The website offers a free trial.
	HasFreeTrial *bool `json:"hasFreeTrial,omitempty"`
	// HasMobileApps: The company publishes mobile apps.
	HasMobileApps *bool `json:"hasMobileApps,omitempty"`
	// HasOnlineReviews: The company has online reviews.
	HasOnlineReviews *bool `json:"hasOnlineReviews,omitempty"`
	// HasPricing: The website publishes pricing.
	HasPricing *bool `json:"hasPricing,omitempty"`
	// IsB2b: The company sells to businesses.
	IsB2b *bool `json:"isB2b,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyEmailTech is a generated object type.
//
// How the company's email is hosted.
type PersonEnrichmentProspeoDataCompanyEmailTech struct {
	// Domain: Domain the company's email addresses use.
	Domain *string `json:"domain,omitempty"`
	// MxProvider: Mail provider behind the domain's MX records.
	MxProvider *string `json:"mxProvider,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyFunding is a generated object type.
//
// Funding history.
type PersonEnrichmentProspeoDataCompanyFunding struct {
	// Events: One entry per funding round.
	Events []PersonEnrichmentProspeoDataCompanyFundingEvent `json:"events,omitempty"`
	// LatestStage: Most recent funding stage.
	LatestStage *string `json:"latestStage,omitempty"`
	// LatestUtc: UTC epoch timestamp in seconds (Unix time) of the most recent round. Multiply by 1000 for a JS Date in milliseconds.
	LatestUtc *float64 `json:"latestUtc,omitempty"`
	// Rounds: Number of funding rounds raised.
	Rounds *int64 `json:"rounds,omitempty"`
	// TotalRaised: Total capital raised, in USD.
	TotalRaised *float64 `json:"totalRaised,omitempty"`
	// TotalRaisedPrinted: Total capital raised as a display string.
	TotalRaisedPrinted *string `json:"totalRaisedPrinted,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyFundingEvent is a generated object type.
type PersonEnrichmentProspeoDataCompanyFundingEvent struct {
	// Amount: Amount raised in USD.
	Amount *float64 `json:"amount,omitempty"`
	// AmountPrinted: Amount raised as a display string.
	AmountPrinted *string `json:"amountPrinted,omitempty"`
	// Link: Source URL for the round.
	Link *string `json:"link,omitempty"`
	// RaisedUtc: UTC epoch timestamp in seconds (Unix time) the round closed. Multiply by 1000 for a JS Date in milliseconds.
	RaisedUtc *float64 `json:"raisedUtc,omitempty"`
	// Stage: Round stage, e.g. Series E-J.
	Stage *string `json:"stage,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyJobPostings is a generated object type.
//
// Open roles Prospeo currently sees for the company.
type PersonEnrichmentProspeoDataCompanyJobPostings struct {
	// ActiveCount: Open roles currently posted.
	ActiveCount *int64 `json:"activeCount,omitempty"`
	// ActiveTitles: Titles of the open roles.
	ActiveTitles []string `json:"activeTitles,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyLocation is a generated object type.
//
// Company headquarters.
type PersonEnrichmentProspeoDataCompanyLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// RawAddress: Headquarters address as one display string.
	RawAddress *string `json:"rawAddress,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyPhoneHq is a generated object type.
//
// Headquarters switchboard number.
type PersonEnrichmentProspeoDataCompanyPhoneHq struct {
	// Country: Country the number belongs to.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 code for that country.
	CountryCode *string `json:"countryCode,omitempty"`
	// International: Number in international format.
	International *string `json:"international,omitempty"`
	// National: Number in national format.
	National *string `json:"national,omitempty"`
	// Phone: Phone number as Prospeo stores it.
	Phone *string `json:"phone,omitempty"`
}

// PersonEnrichmentProspeoDataCompanyRevenueRange is a generated object type.
//
// Annual revenue band in USD.
type PersonEnrichmentProspeoDataCompanyRevenueRange struct {
	// Max: Upper bound in USD.
	Max *float64 `json:"max,omitempty"`
	// Min: Lower bound in USD.
	Min *float64 `json:"min,omitempty"`
}

// PersonEnrichmentProspeoDataEmail is a generated object type.
//
// Work email address. Prospeo returns the address only once it is revealed; status says why it is absent otherwise.
type PersonEnrichmentProspeoDataEmail struct {
	// Email: The email address, when Prospeo revealed one.
	Email *string `json:"email,omitempty"`
	// Revealed: True when the address below is the full value rather than a masked preview.
	Revealed *bool `json:"revealed,omitempty"`
	// Status: Prospeo's verdict for the address, e.g. VERIFIED or UNAVAILABLE.
	Status *string `json:"status,omitempty"`
}

// PersonEnrichmentProspeoJobHistory is a generated object type.
type PersonEnrichmentProspeoJobHistory struct {
	// CompanyID: Prospeo company id for the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// Current: True while the role is current.
	Current *bool `json:"current,omitempty"`
	// Departments: Departments Prospeo assigns the role.
	Departments []string `json:"departments,omitempty"`
	// DurationMonths: How long the role has run, in months.
	DurationMonths *int64 `json:"durationMonths,omitempty"`
	// EndMonth: Month the role ended, absent while current.
	EndMonth *int64 `json:"endMonth,omitempty"`
	// EndYear: Year the role ended, absent while current.
	EndYear *int64 `json:"endYear,omitempty"`
	// JobKey: Prospeo's identifier for this role.
	JobKey *string `json:"jobKey,omitempty"`
	// Seniority: Seniority band, e.g. C-Suite, Manager, Entry.
	Seniority *string `json:"seniority,omitempty"`
	// StartMonth: Month the role started, 1 to 12.
	StartMonth *int64 `json:"startMonth,omitempty"`
	// StartYear: Year the role started.
	StartYear *int64 `json:"startYear,omitempty"`
	// Title: Job title held.
	Title *string `json:"title,omitempty"`
}

// PersonEnrichmentProspeoDataLocation is a generated object type.
//
// Where the person is located.
type PersonEnrichmentProspeoDataLocation struct {
	// City: City.
	City *string `json:"city,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// State: State or region.
	State *string `json:"state,omitempty"`
	// TimeZone: IANA time zone, e.g. America/New_York.
	TimeZone *string `json:"timeZone,omitempty"`
	// TimeZoneOffset: Current offset from UTC in hours.
	TimeZoneOffset *float64 `json:"timeZoneOffset,omitempty"`
}

// PersonEnrichmentProspeoDataMobile is a generated object type.
//
// Mobile phone number. Digits are masked until the number is revealed; send enrichMobile to reveal it.
type PersonEnrichmentProspeoDataMobile struct {
	// Country: Country the number belongs to.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 code for that country.
	CountryCode *string `json:"countryCode,omitempty"`
	// International: Number in international format.
	International *string `json:"international,omitempty"`
	// Mobile: The number as Prospeo stores it.
	Mobile *string `json:"mobile,omitempty"`
	// National: Number in national format.
	National *string `json:"national,omitempty"`
	// Revealed: True when the digits below are the full number rather than a masked preview.
	Revealed *bool `json:"revealed,omitempty"`
	// Status: Prospeo's verdict for the number, e.g. VERIFIED or UNAVAILABLE.
	Status *string `json:"status,omitempty"`
}

// PersonEnrichmentQuickenrichInput is the request body for Person Enrichment - QuickEnrich (person_enrichment.quickenrich).
type PersonEnrichmentQuickenrichInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: Exact work email address to look up.
	Email string `json:"email"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PersonEnrichmentQuickenrichData is the data payload for Person Enrichment - QuickEnrich (person_enrichment.quickenrich).
type PersonEnrichmentQuickenrichData struct {
	// Address: Street address on the employer record.
	Address *string `json:"address,omitempty"`
	// City: City on the employer record.
	City *string `json:"city,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyEmployeeCount: Employer headcount band, e.g. "20 - 99". Upstream band vocabulary; "Not Available" means the band is unknown.
	CompanyEmployeeCount *string `json:"companyEmployeeCount,omitempty"`
	// CompanyIndustry: Employer industry label.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyPhone: Employer main phone line.
	CompanyPhone *string `json:"companyPhone,omitempty"`
	// CompanyRevenue: Employer revenue band, e.g. "1 - 2.5 Million". Upstream band vocabulary; "Not Available" means the band is unknown.
	CompanyRevenue *string `json:"companyRevenue,omitempty"`
	// Country: ISO 3166-1 alpha-2 country code on the employer record.
	Country *string `json:"country,omitempty"`
	// Email: Work email address.
	Email *string `json:"email,omitempty"`
	// EmailDomain: Domain the work email resolves to.
	EmailDomain *string `json:"emailDomain,omitempty"`
	// EmailVerifiedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EmailVerifiedUtc *float64 `json:"emailVerifiedUtc,omitempty"`
	// FirstName: Person's first name.
	FirstName *string `json:"firstName"`
	// LastName: Person's last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: Person's LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Phone: Direct business phone line held for the person. Mostly desk lines; read phoneType before treating it as a mobile.
	Phone *string `json:"phone,omitempty"`
	// PhoneType: Line type reported upstream, e.g. "mobile" or "landline".
	PhoneType *string `json:"phoneType,omitempty"`
	// PostalCode: Postal code on the employer record.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region code on the employer record.
	Region *string `json:"region,omitempty"`
	// Title: Person's job title.
	Title *string `json:"title,omitempty"`
}

// PersonEnrichmentNamespace exposes typed methods for the personEnrichment platform.
type PersonEnrichmentNamespace struct {
	client *Client
}

// Aviato calls Person Enrichment - Aviato (slug "person_enrichment.aviato").
//
// Enrich one person into work history with every position held, education, degrees, location, skills, social profiles, LinkedIn following and investor profile from a LinkedIn profile URL or an Aviato person id. Emails are not included; get them with Contact Enrichment - Aviato.
func (n *PersonEnrichmentNamespace) Aviato(ctx context.Context, input PersonEnrichmentAviatoInput, opts ...RequestOption) (*RunResult[PersonEnrichmentAviatoData], error) {
	return runTyped[PersonEnrichmentAviatoData](ctx, n.client, "person_enrichment.aviato", input, opts...)
}

// Bettercontact calls Person Enrichment - BetterContact (slug "person_enrichment.bettercontact").
//
// Run one contact through BetterContact's email waterfall from a name plus company domain or a LinkedIn URL, and get the winning address with its deliverability verdict, the provider that found it, and the employer record. Only a matched contact is billable.
func (n *PersonEnrichmentNamespace) Bettercontact(ctx context.Context, input PersonEnrichmentBettercontactInput, opts ...RequestOption) (*RunResult[PersonEnrichmentBettercontactData], error) {
	return runTyped[PersonEnrichmentBettercontactData](ctx, n.client, "person_enrichment.bettercontact", input, opts...)
}

// CrustdataV3 calls Person Enrichment - Crustdata v3 (slug "person_enrichment.crustdata_v3").
//
// Enrich one person from a LinkedIn profile URL or a business email: profile, headline, location, skills, current and past roles with the employer's domain, education, social handles, and GitHub profiles. Contact details are sold separately by Contact Enrichment - Crustdata v3.
func (n *PersonEnrichmentNamespace) CrustdataV3(ctx context.Context, input PersonEnrichmentCrustdataV3Input, opts ...RequestOption) (*RunResult[PersonEnrichmentCrustdataV3Data], error) {
	return runTyped[PersonEnrichmentCrustdataV3Data](ctx, n.client, "person_enrichment.crustdata_v3", input, opts...)
}

// Datalegion calls Person Enrichment - Data Legion (slug "person_enrichment.datalegion").
//
// Enrich one person from an email, a phone number or a social profile URL into Data Legion's premium profile with contact data: emails, phone numbers, location, age and sex, plus current job and employer, seniority, job function, decision-maker flag, years of experience, work history, education, certifications, skills and social profiles.
func (n *PersonEnrichmentNamespace) Datalegion(ctx context.Context, input PersonEnrichmentDatalegionInput, opts ...RequestOption) (*RunResult[PersonEnrichmentDatalegionData], error) {
	return runTyped[PersonEnrichmentDatalegionData](ctx, n.client, "person_enrichment.datalegion", input, opts...)
}

// FullenrichBulk calls Bulk Person Enrichment - FullEnrich (slug "person_enrichment.fullenrich_bulk").
//
// Run FullEnrich's waterfall on up to 99 people in one call and get back work emails, personal emails and mobile numbers, each with a deliverability status, alongside the full LinkedIn-grade profile and employer record for everyone matched. Only the contacts it matches are returned, and only those are billed.
func (n *PersonEnrichmentNamespace) FullenrichBulk(ctx context.Context, input PersonEnrichmentFullenrichBulkInput, opts ...RequestOption) (*RunResult[PersonEnrichmentFullenrichBulkData], error) {
	return runTyped[PersonEnrichmentFullenrichBulkData](ctx, n.client, "person_enrichment.fullenrich_bulk", input, opts...)
}

// FullenrichReverseEmail calls Reverse Email Lookup - FullEnrich (slug "person_enrichment.fullenrich_reverse_email").
//
// Turn up to 99 email addresses into the people behind them: name, headline, location, LinkedIn profile, current title and seniority, full employment history, education, languages and skills, plus the employer record. Only the addresses it resolves are returned, and only those are billed.
func (n *PersonEnrichmentNamespace) FullenrichReverseEmail(ctx context.Context, input PersonEnrichmentFullenrichReverseEmailInput, opts ...RequestOption) (*RunResult[PersonEnrichmentFullenrichReverseEmailData], error) {
	return runTyped[PersonEnrichmentFullenrichReverseEmailData](ctx, n.client, "person_enrichment.fullenrich_reverse_email", input, opts...)
}

// Lusha calls Person Enrichment - Lusha (slug "person_enrichment.lusha").
//
// Enrich one person into work email, direct dial, job title and employer firmographics from a LinkedIn URL, an email, or a name plus company.
func (n *PersonEnrichmentNamespace) Lusha(ctx context.Context, input PersonEnrichmentLushaInput, opts ...RequestOption) (*RunResult[PersonEnrichmentLushaData], error) {
	return runTyped[PersonEnrichmentLushaData](ctx, n.client, "person_enrichment.lusha", input, opts...)
}

// Peopledatalabs calls Person Enrichment - People Data Labs (slug "person_enrichment.peopledatalabs").
//
// Enrich one person into work email, personal emails, mobile phone, full work history, education and employer firmographics from any identifier People Data Labs can match on.
func (n *PersonEnrichmentNamespace) Peopledatalabs(ctx context.Context, input PersonEnrichmentPeopledatalabsInput, opts ...RequestOption) (*RunResult[PersonEnrichmentPeopledatalabsData], error) {
	return runTyped[PersonEnrichmentPeopledatalabsData](ctx, n.client, "person_enrichment.peopledatalabs", input, opts...)
}

// Prospeo calls Person Enrichment - Prospeo (slug "person_enrichment.prospeo").
//
// Enrich one person into work email, mobile phone, full job history and employer firmographics from a LinkedIn URL, an email, or a name plus company domain. Revealing the mobile number with enrichMobile costs extra, charged to your balance only when a mobile number is found. A call paid on its own with x402 pays the quoted price, mobile charge included, whether or not a number is found.
func (n *PersonEnrichmentNamespace) Prospeo(ctx context.Context, input PersonEnrichmentProspeoInput, opts ...RequestOption) (*RunResult[PersonEnrichmentProspeoData], error) {
	return runTyped[PersonEnrichmentProspeoData](ctx, n.client, "person_enrichment.prospeo", input, opts...)
}

// Quickenrich calls Person Enrichment - QuickEnrich (slug "person_enrichment.quickenrich").
//
// Turn a work email into the person behind it: name, title, LinkedIn, and their employer's firmographics. Coverage is strongest for small and local businesses.
func (n *PersonEnrichmentNamespace) Quickenrich(ctx context.Context, input PersonEnrichmentQuickenrichInput, opts ...RequestOption) (*RunResult[PersonEnrichmentQuickenrichData], error) {
	return runTyped[PersonEnrichmentQuickenrichData](ctx, n.client, "person_enrichment.quickenrich", input, opts...)
}
