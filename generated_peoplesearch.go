// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PeopleSearchAiArkInput is the request body for People Search - AI Ark (people_search.ai_ark).
type PeopleSearchAiArkInput struct {
	// Account: Company-level filters, keyed by filter name. Accepted names: domain, employeeSize, foundedYear, funding, geoLocation, industries, keyword, language, linkedin, metric, naics, name, phoneNumber, productAndServices, retailSize, revenue, socialMedia, socialMediaLink, technologies, technology, type, url, location. Any other name is rejected. Most names take {"any"|"all": {"include": [...], "exclude": [...]}}, for example {"type": {"any": {"include": ["PUBLIC_COMPANY"]}}}. The any/all object goes INSIDE the filter name, never at the top of account. Size and money filters (employeeSize, foundedYear, revenue, retailSize) instead take {"type": "RANGE", "range": {"start": 50, "end": 200}} or {"type": "ALL"|"NONE"}; geoLocation takes {"position": {"lat": 0, "lng": 0}, "radius": 50, "unit": "km"|"mi"}; keyword takes {"any"|"all": {"include"|"exclude": {"content": ["..."], "sources": [{"mode": "WORD"|"SMART"|"STRICT", "source": "NAME"|"KEYWORD"|"SEO"|"DESCRIPTION"|"INDUSTRY"}]}}}.
	Account map[string]any `json:"account,omitempty"`
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Contact: Person-level filters, keyed by filter name. Accepted names: certification, certifications, company, contactLanguage, contactLocation, currentCompany, department, departmentAndFunction, education, experience, fullName, function, keyword, language, linkedin, location, name, pastCompany, profileBadge, seniority, skill, skills, socialMedia, socialMediaFollower, socialMediaLink, socialProfile, title. Any other name is rejected. Names take {"any"|"all": {"include": [...], "exclude": [...]}}, with the any/all object INSIDE the filter name rather than at the top of contact. Free-text search goes through keyword, which takes {"any"|"all": {"include"|"exclude": {"content": ["..."], "sources": [{"mode": "WORD"|"SMART"|"STRICT", "source": "HEADLINE"|"SUMMARY"|"ORGANIZATION"|"SKILL"|"WORK_HISTORY_DESCRIPTION"|"EDUCATION_DESCRIPTION"|"CERTIFICATION"|"PUBLICATION"|"PATENT"|"AWARD"|"COURSE"|"PROJECTS"|"VOLUNTEERING"|"LANGUAGE_SKILL"|"TEST_SCORE"}]}}}, for example {"keyword": {"any": {"include": {"content": ["engineer"], "sources": [{"mode": "SMART", "source": "HEADLINE"}]}}}}.
	Contact map[string]any `json:"contact,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Lists: AI Ark saved-list filter expression.
	Lists map[string]any `json:"lists,omitempty"`
	// Page: Zero-based result page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Size: Maximum people to return on this page.
	Size *int64 `json:"size,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PeopleSearchAiArkData is the data payload for People Search - AI Ark (people_search.ai_ark).
type PeopleSearchAiArkData struct {
	// Page: Zero-based page number returned by the source.
	Page int64 `json:"page"`
	// People: People returned on this page.
	People []PeopleSearchAiArkPeople `json:"people"`
	// Size: Configured page size.
	Size int64 `json:"size"`
	// Total: Total matching people.
	Total int64 `json:"total"`
	// TotalPages: Total result pages.
	TotalPages int64 `json:"totalPages"`
}

// PeopleSearchAiArkPeople is a generated object type.
type PeopleSearchAiArkPeople struct {
	// BirthDate: Birthday as published on the profile, in YYYY-MM-DD form. LinkedIn lets a member hide the year, and the source encodes that as the placeholder year 1600 - treat the year as unknown when it reads 1600 rather than as a real date.
	BirthDate *string `json:"birthDate,omitempty"`
	// CareerStartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CareerStartUtc *int64 `json:"careerStartUtc,omitempty"`
	// City: Location city.
	City *string `json:"city,omitempty"`
	// CompanyAcquisitionCount: Number of acquisitions the source records for the current company.
	CompanyAcquisitionCount *int64 `json:"companyAcquisitionCount,omitempty"`
	// CompanyAcquisitions: Acquisitions the source records for the current company, with the role telling you which side the company was on.
	CompanyAcquisitions []PeopleSearchAiArkPeopleCompanyAcquisition `json:"companyAcquisitions,omitempty"`
	// CompanyAddress: Current company headquarters address as published by the source.
	CompanyAddress *string `json:"companyAddress,omitempty"`
	// CompanyCity: Current company headquarters city.
	CompanyCity *string `json:"companyCity,omitempty"`
	// CompanyContinent: Current company headquarters continent.
	CompanyContinent *string `json:"companyContinent,omitempty"`
	// CompanyCountry: Current company headquarters country.
	CompanyCountry *string `json:"companyCountry,omitempty"`
	// CompanyCrunchbaseURL: Current company's Crunchbase URL.
	CompanyCrunchbaseURL *string `json:"companyCrunchbaseUrl,omitempty"`
	// CompanyDescription: Current company description.
	CompanyDescription *string `json:"companyDescription,omitempty"`
	// CompanyDomain: Current company domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyDomainLtd: The source's second copy of the current company's domain. Usually identical to companyDomain; it can differ when the source resolves a redirect or a country domain differently, so compare the two rather than assuming they match.
	CompanyDomainLtd *string `json:"companyDomainLtd,omitempty"`
	// CompanyEmployeeCount: Estimated employees at the current company.
	CompanyEmployeeCount *int64 `json:"companyEmployeeCount,omitempty"`
	// CompanyEmployeeRangeMin: Lower bound of the current company's published employee range.
	CompanyEmployeeRangeMin *int64 `json:"companyEmployeeRangeMin,omitempty"`
	// CompanyFacebookURL: Current company's canonical Facebook URL.
	CompanyFacebookURL *string `json:"companyFacebookUrl,omitempty"`
	// CompanyFoundedYear: Year the current company was founded.
	CompanyFoundedYear *int64 `json:"companyFoundedYear,omitempty"`
	// CompanyID: The source's own record identifier for the current company, exposed so you can trace a result back to the record it came from.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyImage: Current company logo URL. This is a SIGNED, EXPIRING image-proxy URL - the path carries an exp: epoch roughly five days out - so fetch and store the image promptly rather than storing this URL.
	CompanyImage *string `json:"companyImage,omitempty"`
	// CompanyIndustries: Additional industries for the current company.
	CompanyIndustries []string `json:"companyIndustries,omitempty"`
	// CompanyIndustry: Current company's primary industry.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyKeywords: Keywords describing the current company.
	CompanyKeywords []string `json:"companyKeywords,omitempty"`
	// CompanyLanguages: Languages the current company publishes in.
	CompanyLanguages []string `json:"companyLanguages,omitempty"`
	// CompanyLatitude: Current company headquarters latitude in decimal degrees.
	CompanyLatitude *float64 `json:"companyLatitude,omitempty"`
	// CompanyLegalName: Current company's registered legal name.
	CompanyLegalName *string `json:"companyLegalName,omitempty"`
	// CompanyLinkedinURL: Current company's canonical LinkedIn URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyLocations: Every office the source lists for the current company, including the headquarters already reported in the companyCountry/companyCity fields.
	CompanyLocations []PeopleSearchAiArkPeopleCompanyLocation `json:"companyLocations,omitempty"`
	// CompanyLongitude: Current company headquarters longitude in decimal degrees.
	CompanyLongitude *float64 `json:"companyLongitude,omitempty"`
	// CompanyNaics: NAICS codes for the current company.
	CompanyNaics []string `json:"companyNaics,omitempty"`
	// CompanyName: Current company name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyOverview: Longer overview of the current company. Overlaps companyDescription but is a separately maintained blurb and is often longer or more current.
	CompanyOverview *string `json:"companyOverview,omitempty"`
	// CompanyPostalCode: Current company headquarters postal code.
	CompanyPostalCode *string `json:"companyPostalCode,omitempty"`
	// CompanyRevenueMax: Upper bound of the current company's estimated annual revenue in USD.
	CompanyRevenueMax *int64 `json:"companyRevenueMax,omitempty"`
	// CompanyRevenueMin: Lower bound of the current company's estimated annual revenue in USD.
	CompanyRevenueMin *int64 `json:"companyRevenueMin,omitempty"`
	// CompanyRevenueRange: The same annual revenue estimate as a single hyphenated range string, for example 500000000-1000000000. It duplicates companyRevenueMin and companyRevenueMax; use those for arithmetic.
	CompanyRevenueRange *string `json:"companyRevenueRange,omitempty"`
	// CompanySEODescription: The meta description the source scraped from the current company's website. It is site copy, not the source's own writing, so it may be in another language or out of date.
	CompanySEODescription *string `json:"companySeoDescription,omitempty"`
	// CompanyStartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CompanyStartUtc *int64 `json:"companyStartUtc,omitempty"`
	// CompanyState: Current company headquarters state or region.
	CompanyState *string `json:"companyState,omitempty"`
	// CompanyStreet: Current company headquarters street or neighbourhood line.
	CompanyStreet *string `json:"companyStreet,omitempty"`
	// CompanySubOrganizations: The source's own record identifiers for the current company's sub-organizations, exposed so you can look each one up in the company endpoints.
	CompanySubOrganizations []string `json:"companySubOrganizations,omitempty"`
	// CompanyTechnologies: Technologies detected on the current company's web presence.
	CompanyTechnologies []PeopleSearchAiArkPeopleCompanyTechnologie `json:"companyTechnologies,omitempty"`
	// CompanyTwitterURL: Current company's canonical X (Twitter) URL.
	CompanyTwitterURL *string `json:"companyTwitterUrl,omitempty"`
	// CompanyType: Current company's organization type.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CompanyUpdatedUtc *int64 `json:"companyUpdatedUtc,omitempty"`
	// CompanyWebsiteURL: Current company website URL.
	CompanyWebsiteURL *string `json:"companyWebsiteUrl,omitempty"`
	// ConnectionCount: LinkedIn connection count.
	ConnectionCount *int64 `json:"connectionCount,omitempty"`
	// Country: Location country.
	Country *string `json:"country,omitempty"`
	// Creator: Whether the profile is in LinkedIn creator mode.
	Creator *bool `json:"creator,omitempty"`
	// Departments: Departments the current role belongs to.
	Departments []string `json:"departments,omitempty"`
	// Educations: Education history listed on the profile.
	Educations []PeopleSearchAiArkPeopleEducation `json:"educations,omitempty"`
	// Experience: Work history grouped by company, most recent first.
	Experience []PeopleSearchAiArkPeopleExperience `json:"experience,omitempty"`
	// FacebookURL: Canonical Facebook profile URL.
	FacebookURL *string `json:"facebookUrl,omitempty"`
	// FirstName: Person's first name.
	FirstName *string `json:"firstName,omitempty"`
	// Followable: Whether the profile can be followed without connecting. Untyped passthrough: the source returns null for most profiles, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it.
	Followable any `json:"followable,omitempty"`
	// FollowerCount: LinkedIn follower count.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Functions: Job functions the current role covers.
	Functions []string `json:"functions,omitempty"`
	// GithubURL: Canonical GitHub profile URL.
	GithubURL *string `json:"githubUrl,omitempty"`
	// Headline: Professional profile headline.
	Headline *string `json:"headline,omitempty"`
	// Hiring: Whether the profile is flagged as hiring.
	Hiring *bool `json:"hiring,omitempty"`
	// Image: Profile photo URL. This is a SIGNED, EXPIRING image-proxy URL - the path carries an exp: epoch roughly five days out - so fetch and store the image promptly rather than storing this URL.
	Image *string `json:"image,omitempty"`
	// Industry: Industry the person works in.
	Industry *string `json:"industry,omitempty"`
	// Influencer: Whether the profile carries a LinkedIn influencer badge.
	Influencer *bool `json:"influencer,omitempty"`
	// LastName: Person's last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinHandle: LinkedIn public profile handle, the trailing segment of the profile URL.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinURL: Canonical LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl"`
	// Location: Formatted location.
	Location *string `json:"location,omitempty"`
	// LocationPosition: Coordinates for the person's location as the source returns them. Untyped passthrough: the source returns null for most profiles, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it.
	LocationPosition any `json:"locationPosition,omitempty"`
	// LocationShort: Shorter form of the same location, usually city and state without country or continent. It duplicates part of location.
	LocationShort *string `json:"locationShort,omitempty"`
	// MiddleName: Person's middle name.
	MiddleName *string `json:"middleName,omitempty"`
	// NetworkInfluencer: The same influencer flag as the badge above, carried on the source's network statistics instead of its badge block. Expected to agree with influencer; compare them if the distinction matters to you.
	NetworkInfluencer *bool `json:"networkInfluencer,omitempty"`
	// OpenToWork: Whether the profile is flagged open to work.
	OpenToWork *bool `json:"openToWork,omitempty"`
	// Premium: Whether the profile carries a LinkedIn premium badge.
	Premium *bool `json:"premium,omitempty"`
	// PreviousJobTitles: Job titles the person held before the current one, as the source returns them. Untyped passthrough: the source returns null for most profiles, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it. The experience array carries the same history in a typed form.
	PreviousJobTitles any `json:"previousJobTitles,omitempty"`
	// PrimaryLanguage: Primary profile language code.
	PrimaryLanguage *string `json:"primaryLanguage,omitempty"`
	// PrimaryLanguageCountry: Country code paired with the primary profile language, for example US.
	PrimaryLanguageCountry *string `json:"primaryLanguageCountry,omitempty"`
	// ProfileBackground: The profile background or cover image as the source returns it. Untyped passthrough: the source returns null for most profiles, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it.
	ProfileBackground any `json:"profileBackground,omitempty"`
	// ProfileID: The source's own record identifier for this person, exposed so you can trace a result back to the record it came from.
	ProfileID *string `json:"profileId,omitempty"`
	// ProfileLanguages: Languages the person lists on the profile, as the source returns them. Untyped passthrough: the source returns null for most profiles, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it.
	ProfileLanguages any `json:"profileLanguages,omitempty"`
	// Seniority: Seniority level inferred for the current role.
	Seniority *string `json:"seniority,omitempty"`
	// Skills: Skills listed on the profile.
	Skills []string `json:"skills,omitempty"`
	// State: Location state or region.
	State *string `json:"state,omitempty"`
	// SubDepartments: Sub-departments the current role belongs to.
	SubDepartments []string `json:"subDepartments,omitempty"`
	// Summary: Profile summary or about section.
	Summary *string `json:"summary,omitempty"`
	// SupportedLocales: Every locale the profile is available in. The first entry usually repeats primaryLanguage and primaryLanguageCountry.
	SupportedLocales []PeopleSearchAiArkPeopleSupportedLocale `json:"supportedLocales,omitempty"`
	// Title: Current job title.
	Title *string `json:"title,omitempty"`
	// TitleStartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	TitleStartUtc *int64 `json:"titleStartUtc,omitempty"`
	// TwitterURL: Canonical X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// Verified: Whether LinkedIn has verified the profile.
	Verified *bool `json:"verified,omitempty"`
}

// PeopleSearchAiArkPeopleCompanyAcquisition is a generated object type.
type PeopleSearchAiArkPeopleCompanyAcquisition struct {
	// AnnouncedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AnnouncedUtc *int64 `json:"announcedUtc,omitempty"`
	// ImageKey: The source's internal image key for the counterparty. It is a bare key, not a URL.
	ImageKey *string `json:"imageKey,omitempty"`
	// Name: Counterparty organization name.
	Name *string `json:"name,omitempty"`
	// RecordID: The source's own slug for the counterparty organization.
	RecordID *string `json:"recordId,omitempty"`
	// Role: The current company's side of the deal, for example acquiree.
	Role *string `json:"role,omitempty"`
}

// PeopleSearchAiArkPeopleCompanyLocation is a generated object type.
type PeopleSearchAiArkPeopleCompanyLocation struct {
	// Address: Office address as published by the source.
	Address *string `json:"address,omitempty"`
	// City: Office city.
	City *string `json:"city,omitempty"`
	// Continent: Office continent.
	Continent *string `json:"continent,omitempty"`
	// Country: Office country.
	Country *string `json:"country,omitempty"`
	// Latitude: Office latitude in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Office longitude in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// PostalCode: Office postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// State: Office state or region.
	State *string `json:"state,omitempty"`
	// Street: Office street or neighbourhood line.
	Street *string `json:"street,omitempty"`
}

// PeopleSearchAiArkPeopleCompanyTechnologie is a generated object type.
type PeopleSearchAiArkPeopleCompanyTechnologie struct {
	// Category: Technology category.
	Category *string `json:"category,omitempty"`
	// Name: Technology name.
	Name *string `json:"name,omitempty"`
}

// PeopleSearchAiArkPeopleEducation is a generated object type.
type PeopleSearchAiArkPeopleEducation struct {
	// DegreeName: Degree earned.
	DegreeName *string `json:"degreeName,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndUtc *int64 `json:"endUtc,omitempty"`
	// FieldOfStudy: Field of study.
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	// Grade: Grade as published on the profile.
	Grade *string `json:"grade,omitempty"`
	// SchoolID: The source's own record identifier for the school. Untyped passthrough: the source returns null on the profiles observed so far, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it.
	SchoolID any `json:"schoolId,omitempty"`
	// SchoolImage: The school logo as the source returns it. Untyped passthrough: the source returns null on the profiles observed so far, so its populated shape is not yet proven and this field carries whatever the source sends without reshaping it.
	SchoolImage any `json:"schoolImage,omitempty"`
	// SchoolName: School name.
	SchoolName *string `json:"schoolName,omitempty"`
	// SchoolURL: Canonical school page URL.
	SchoolURL *string `json:"schoolUrl,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *int64 `json:"startUtc,omitempty"`
}

// PeopleSearchAiArkPeopleExperience is a generated object type.
type PeopleSearchAiArkPeopleExperience struct {
	// CompanyEmployeeRangeMax: Upper bound of this company's published employee range.
	CompanyEmployeeRangeMax *int64 `json:"companyEmployeeRangeMax,omitempty"`
	// CompanyEmployeeRangeMin: Lower bound of this company's published employee range.
	CompanyEmployeeRangeMin *int64 `json:"companyEmployeeRangeMin,omitempty"`
	// CompanyID: The source's own record identifier for this company, exposed so you can trace a result back to the record it came from.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyImage: Company logo URL. This is a SIGNED, EXPIRING image-proxy URL - the path carries an exp: epoch roughly five days out - so fetch and store the image promptly rather than storing this URL.
	CompanyImage *string `json:"companyImage,omitempty"`
	// CompanyLinkedinURL: Canonical LinkedIn URL for this company.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Company name for this block of work history.
	CompanyName *string `json:"companyName,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndUtc *int64 `json:"endUtc,omitempty"`
	// Positions: Individual roles held at this company.
	Positions []PeopleSearchAiArkPeopleExperiencePosition `json:"positions,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *int64 `json:"startUtc,omitempty"`
}

// PeopleSearchAiArkPeopleExperiencePosition is a generated object type.
type PeopleSearchAiArkPeopleExperiencePosition struct {
	// CompanyName: Company name as published on the role.
	CompanyName *string `json:"companyName,omitempty"`
	// Description: Role description.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, for example Full-time.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndUtc *int64 `json:"endUtc,omitempty"`
	// Location: Role location.
	Location *string `json:"location,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *int64 `json:"startUtc,omitempty"`
	// Title: Role title.
	Title *string `json:"title,omitempty"`
}

// PeopleSearchAiArkPeopleSupportedLocale is a generated object type.
type PeopleSearchAiArkPeopleSupportedLocale struct {
	// Country: Country code for this locale.
	Country *string `json:"country,omitempty"`
	// Language: Language code for this locale.
	Language *string `json:"language,omitempty"`
}

// PeopleSearchAviatoInput is the request body for People Search - Aviato (people_search.aviato).
type PeopleSearchAviatoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// City: City the person lives in, e.g. San Francisco.
	City *string `json:"city,omitempty"`
	// Country: Country the person lives in, e.g. United States.
	Country *string `json:"country,omitempty"`
	// CurrentCompanyLinkedinURL: LinkedIn page URL of the current employer, e.g. https://www.linkedin.com/company/stripe.
	CurrentCompanyLinkedinURL *string `json:"currentCompanyLinkedinUrl,omitempty"`
	// CurrentCompanyName: Current employer name, e.g. Stripe.
	CurrentCompanyName *string `json:"currentCompanyName,omitempty"`
	// CurrentTitle: Current job title, matched as a whole title but not case, e.g. software engineer.
	CurrentTitle *string `json:"currentTitle,omitempty"`
	// FullName: Person's name, matched word by word, so similar names match too, e.g. Satya Nadella.
	FullName *string `json:"fullName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: People per page. A page costs the same at any size.
	Limit *int64 `json:"limit,omitempty"`
	// Page: One-based result page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Region: State or region the person lives in, e.g. California.
	Region *string `json:"region,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PeopleSearchAviatoData is the data payload for People Search - Aviato (people_search.aviato).
type PeopleSearchAviatoData struct {
	// People: People on this page, in Aviato's order.
	People []PeopleSearchAviatoPeople `json:"people"`
	// TotalPages: Pages at the requested page size.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: People matching the filters across all pages.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// PeopleSearchAviatoPeople is a generated object type.
type PeopleSearchAviatoPeople struct {
	// CompanyHeadcount: Current employer headcount.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyID: Aviato company id of the current employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyLinkedinURL: Current employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Current employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyWebsite: Current employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// FullName: Full name.
	FullName *string `json:"fullName,omitempty"`
	// JobStartedUtc: When the current role started. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	JobStartedUtc *float64 `json:"jobStartedUtc,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Location, e.g. San Francisco, California, United States.
	Location *string `json:"location,omitempty"`
	// PersonID: Aviato person id. Send it back as the personId input of Person or Contact Enrichment - Aviato.
	PersonID *string `json:"personId"`
	// TwitterURL: X (Twitter) profile URL.
	TwitterURL *string `json:"twitterUrl,omitempty"`
}

// PeopleSearchAviatoCompanyEmployeesInput is the request body for Company Employees - Aviato (people_search.aviato_company_employees).
type PeopleSearchAviatoCompanyEmployeesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyID: Aviato company id, as any Aviato SKU's companyId output returns it.
	CompanyID *string `json:"companyId,omitempty"`
	// Domain: Company website domain, e.g. posthog.com. A full URL works too; only its host is sent.
	Domain *string `json:"domain,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Employees per page. A page costs the same at any size.
	Limit *int64 `json:"limit,omitempty"`
	// LinkedinURL: LinkedIn company page URL, e.g. https://www.linkedin.com/company/posthog.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Page: One-based page of employees.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PeopleSearchAviatoCompanyEmployeesData is the data payload for Company Employees - Aviato (people_search.aviato_company_employees).
type PeopleSearchAviatoCompanyEmployeesData struct {
	// People: Employees on this page, current and former, in Aviato's order.
	People []PeopleSearchAviatoCompanyEmployeesPeople `json:"people"`
	// TotalPages: Pages at the requested page size.
	TotalPages *int64 `json:"totalPages,omitempty"`
	// TotalResults: Employees Aviato holds for the company, current and former.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// PeopleSearchAviatoCompanyEmployeesPeople is a generated object type.
type PeopleSearchAviatoCompanyEmployeesPeople struct {
	// Department: Department of that title, e.g. ENGINEERING.
	Department *string `json:"department,omitempty"`
	// EndedUtc: When the person left the company; absent for a current employee. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EndedUtc *float64 `json:"endedUtc,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Full name.
	FullName *string `json:"fullName,omitempty"`
	// JobTitle: Latest title at the company.
	JobTitle *string `json:"jobTitle,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Location, e.g. Paris, Paris, France.
	Location *string `json:"location,omitempty"`
	// PersonID: Aviato person id. Send it back as the personId input of Person or Contact Enrichment - Aviato.
	PersonID *string `json:"personId"`
	// StartedUtc: When the person joined the company. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartedUtc *float64 `json:"startedUtc,omitempty"`
}

// PeopleSearchCrustdataInput is the request body for People Search - Crustdata (people_search.crustdata).
type PeopleSearchCrustdataInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Company domain without a path.
	CompanyDomain string  `json:"companyDomain"`
	Country       *string `json:"country,omitempty"`
	FuzzyTitle    *bool   `json:"fuzzyTitle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	Limit         *int64   `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality        *string `json:"preferQuality,omitempty"`
	ProfileKeywords      any     `json:"profileKeywords,omitempty"`
	RequireVerifiedEmail *bool   `json:"requireVerifiedEmail,omitempty"`
	// Seniority: Crustdata seniority level, or one of the listed shorthands (vp, manager, founder...); an array matches any of them.
	Seniority any `json:"seniority,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source        []string `json:"source,omitempty"`
	TitleKeywords any      `json:"titleKeywords"`
}

// PeopleSearchCrustdataData is the data payload for People Search - Crustdata (people_search.crustdata).
type PeopleSearchCrustdataData struct {
	// HasMore: True when more profiles exist beyond this page.
	HasMore *bool `json:"hasMore,omitempty"`
	// Profiles: Matching professional profiles.
	Profiles []PeopleSearchCrustdataProfile `json:"profiles"`
	// TotalCount: Total number of profiles matching the search.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// PeopleSearchCrustdataProfile is a generated object type.
type PeopleSearchCrustdataProfile struct {
	// City: City of residence.
	City *string `json:"city,omitempty"`
	// Continent: Continent of residence.
	Continent *string `json:"continent,omitempty"`
	// Country: Country of residence.
	Country *string `json:"country,omitempty"`
	// CurrentEmployers: Positions the person currently holds.
	CurrentEmployers []PeopleSearchCrustdataProfileCurrentEmployer `json:"currentEmployers,omitempty"`
	// EducationBackground: Education history exactly as Crustdata returns it (school, degree, years, location). Untyped passthrough: the structure ships verbatim and is not validated.
	EducationBackground any `json:"educationBackground,omitempty"`
	// FlagshipProfileURL: LinkedIn flagship profile URL. Usually the same value as linkedinUrl; Crustdata returns both and they can differ when the profile has a vanity URL.
	FlagshipProfileURL *string `json:"flagshipProfileUrl,omitempty"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// Image: Profile picture URL.
	Image *string `json:"image,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Full name of the person.
	Name *string `json:"name"`
	// PastEmployers: Positions the person previously held.
	PastEmployers []PeopleSearchCrustdataProfilePastEmployer `json:"pastEmployers,omitempty"`
	// PersonID: Crustdata identifier for this person.
	PersonID *string `json:"personId,omitempty"`
	// RecordUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When Crustdata last wrote the record. Differs from updatedUtc, which reports the profile's own last-updated stamp.
	RecordUpdatedUtc *int64 `json:"recordUpdatedUtc,omitempty"`
	// Region: Region string as published on the profile.
	Region *string `json:"region,omitempty"`
	// State: State or province of residence.
	State *string `json:"state,omitempty"`
	// TwitterHandle: X (Twitter) handle listed on the profile.
	TwitterHandle *string `json:"twitterHandle,omitempty"`
}

// PeopleSearchCrustdataProfileCurrentEmployer is a generated object type.
type PeopleSearchCrustdataProfileCurrentEmployer struct {
	// BusinessEmailVerified: True when a business email at this employer has been verified.
	BusinessEmailVerified *bool `json:"businessEmailVerified,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyHeadcount: Latest observed employee count at the employer.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount band, e.g. 51-200.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyHeadquartersCountry: Country of the employer's headquarters.
	CompanyHeadquartersCountry *string `json:"companyHeadquartersCountry,omitempty"`
	// CompanyHqLocation: Full headquarters location of the employer.
	CompanyHqLocation *string `json:"companyHqLocation,omitempty"`
	// CompanyHqLocationAddressComponents: The employer's headquarters location split into address components (city, county, state, country). Restates companyHqLocation in parts.
	CompanyHqLocationAddressComponents []string `json:"companyHqLocationAddressComponents,omitempty"`
	// CompanyID: Crustdata company identifier for this employer, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustries: All LinkedIn industries listed for the employer.
	CompanyIndustries []string `json:"companyIndustries,omitempty"`
	// CompanyIndustry: Primary LinkedIn industry of the employer.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: LinkedIn's own numeric identifier for the employer company page.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyType: Employer company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time or Contract.
	EmploymentType *string `json:"employmentType,omitempty"`
	// FunctionCategory: Job function category, e.g. Engineering or Sales.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// LinkedinID: LinkedIn's own numeric identifier for the employer page. Crustdata returns the same value as companyLinkedinId on this record.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// Location: Location of the role.
	Location *string `json:"location,omitempty"`
	// PositionID: Crustdata identifier for this specific position record.
	PositionID *string `json:"positionId,omitempty"`
	// PrimaryEmployer: True when this is the profile's primary listed position.
	PrimaryEmployer *bool `json:"primaryEmployer,omitempty"`
	// Seniority: Seniority level of the role, e.g. Entry Level or Owner / Partner.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Start of the role.
	StartUtc *int64 `json:"startUtc,omitempty"`
	// Title: Job title held at this employer.
	Title *string `json:"title,omitempty"`
	// YearsAtCompany: Whole years spent at this employer.
	YearsAtCompany *int64 `json:"yearsAtCompany,omitempty"`
	// YearsAtCompanyRange: Human-readable tenure band, e.g. 3 to 5 years.
	YearsAtCompanyRange *string `json:"yearsAtCompanyRange,omitempty"`
}

// PeopleSearchCrustdataProfilePastEmployer is a generated object type.
type PeopleSearchCrustdataProfilePastEmployer struct {
	// BusinessEmailVerified: True when a business email at this employer has been verified.
	BusinessEmailVerified *bool `json:"businessEmailVerified,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyHeadcount: Latest observed employee count at the employer.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount band, e.g. 51-200.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyHeadquartersCountry: Country of the employer's headquarters.
	CompanyHeadquartersCountry *string `json:"companyHeadquartersCountry,omitempty"`
	// CompanyHqLocation: Full headquarters location of the employer.
	CompanyHqLocation *string `json:"companyHqLocation,omitempty"`
	// CompanyHqLocationAddressComponents: The employer's headquarters location split into address components (city, county, state, country). Restates companyHqLocation in parts.
	CompanyHqLocationAddressComponents []string `json:"companyHqLocationAddressComponents,omitempty"`
	// CompanyID: Crustdata company identifier for this employer, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustries: All LinkedIn industries listed for the employer.
	CompanyIndustries []string `json:"companyIndustries,omitempty"`
	// CompanyIndustry: Primary LinkedIn industry of the employer.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: LinkedIn's own numeric identifier for the employer company page.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyType: Employer company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time or Contract.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. End of the role.
	EndUtc *int64 `json:"endUtc,omitempty"`
	// FunctionCategory: Job function category, e.g. Engineering or Sales.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// LinkedinID: LinkedIn's own numeric identifier for the employer page. Crustdata returns the same value as companyLinkedinId on this record.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// Location: Location of the role.
	Location *string `json:"location,omitempty"`
	// PositionID: Crustdata identifier for this specific position record.
	PositionID *string `json:"positionId,omitempty"`
	// PrimaryEmployer: True when this is the profile's primary listed position.
	PrimaryEmployer *bool `json:"primaryEmployer,omitempty"`
	// Seniority: Seniority level of the role, e.g. Entry Level or Owner / Partner.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Start of the role.
	StartUtc *int64 `json:"startUtc,omitempty"`
	// Title: Job title held at this employer.
	Title *string `json:"title,omitempty"`
	// YearsAtCompany: Whole years spent at this employer.
	YearsAtCompany *int64 `json:"yearsAtCompany,omitempty"`
	// YearsAtCompanyRange: Human-readable tenure band, e.g. 3 to 5 years.
	YearsAtCompanyRange *string `json:"yearsAtCompanyRange,omitempty"`
}

// PeopleSearchCrustdataV3Input is the request body for People Search - Crustdata v3 (legacy) (people_search.crustdata_v3).
type PeopleSearchCrustdataV3Input struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Company domain without a path.
	CompanyDomain string  `json:"companyDomain"`
	Country       *string `json:"country,omitempty"`
	FuzzyTitle    *bool   `json:"fuzzyTitle,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	Limit         *int64   `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality        *string `json:"preferQuality,omitempty"`
	ProfileKeywords      any     `json:"profileKeywords,omitempty"`
	RequireVerifiedEmail *bool   `json:"requireVerifiedEmail,omitempty"`
	Seniority            any     `json:"seniority,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source        []string `json:"source,omitempty"`
	TitleKeywords any      `json:"titleKeywords"`
}

// PeopleSearchCrustdataV3Data is the data payload for People Search - Crustdata v3 (legacy) (people_search.crustdata_v3).
type PeopleSearchCrustdataV3Data struct {
	// HasMore: True when more profiles exist beyond this page.
	HasMore *bool `json:"hasMore,omitempty"`
	// Profiles: Matching professional profiles.
	Profiles []PeopleSearchCrustdataV3Profile `json:"profiles"`
	// TotalCount: Total number of profiles matching the search.
	TotalCount *int64 `json:"totalCount,omitempty"`
}

// PeopleSearchCrustdataV3Profile is a generated object type.
type PeopleSearchCrustdataV3Profile struct {
	// AllEmployers: Every employer on the profile, current and past. Duplicates the contents of currentEmployers and pastEmployers in one combined list.
	AllEmployers []PeopleSearchCrustdataV3ProfileAllEmployer `json:"allEmployers,omitempty"`
	// Certifications: Certifications listed on the profile.
	Certifications []PeopleSearchCrustdataV3ProfileCertification `json:"certifications,omitempty"`
	// City: City of residence.
	City *string `json:"city,omitempty"`
	// ConnectionCount: Number of LinkedIn connections.
	ConnectionCount *int64 `json:"connectionCount,omitempty"`
	// ContactUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time the contact section was refreshed.
	ContactUpdatedUtc *int64 `json:"contactUpdatedUtc,omitempty"`
	// Continent: Continent of residence.
	Continent *string `json:"continent,omitempty"`
	// Country: Country of residence.
	Country *string `json:"country,omitempty"`
	// CurrentEmployers: Positions the person currently holds.
	CurrentEmployers []PeopleSearchCrustdataV3ProfileCurrentEmployer `json:"currentEmployers,omitempty"`
	// EducationBackground: Education history exactly as Crustdata returns it. Untyped passthrough: the structure ships verbatim and is not validated, because it was empty for every profile we captured.
	EducationBackground any `json:"educationBackground,omitempty"`
	// EducationUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time the education section was refreshed.
	EducationUpdatedUtc *int64 `json:"educationUpdatedUtc,omitempty"`
	// Emails: Email addresses found for the person.
	Emails []string `json:"emails,omitempty"`
	// EmployerUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time the employment section was refreshed.
	EmployerUpdatedUtc *int64 `json:"employerUpdatedUtc,omitempty"`
	// FirstName: Given name of the person.
	FirstName *string `json:"firstName,omitempty"`
	// FlagshipProfileURL: LinkedIn flagship profile URL. Usually the same value as linkedinUrl; Crustdata returns both and they can differ when the profile has a vanity URL.
	FlagshipProfileURL *string `json:"flagshipProfileUrl,omitempty"`
	// FollowerCount: Number of LinkedIn followers.
	FollowerCount *int64 `json:"followerCount,omitempty"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// Honors: Honors and awards exactly as Crustdata returns them. Untyped passthrough: the structure ships verbatim and is not validated, because it was empty for every profile we captured.
	Honors any `json:"honors,omitempty"`
	// Image: Profile picture URL.
	Image *string `json:"image,omitempty"`
	// IndexedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When Crustdata last indexed the record for search, which is usually just after recordUpdatedUtc.
	IndexedUtc *int64 `json:"indexedUtc,omitempty"`
	// Languages: Languages listed on the profile.
	Languages []string `json:"languages,omitempty"`
	// LastName: Family name of the person.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Full name of the person.
	Name *string `json:"name"`
	// OpenToCards: LinkedIn open-to cards (open to work, hiring, providing services) exactly as Crustdata returns them. Untyped passthrough: the structure ships verbatim and is not validated, because it was empty for every profile we captured.
	OpenToCards any `json:"openToCards,omitempty"`
	// PastEmployers: Positions the person previously held.
	PastEmployers []PeopleSearchCrustdataV3ProfilePastEmployer `json:"pastEmployers,omitempty"`
	// PersonID: Crustdata identifier for this person.
	PersonID *string `json:"personId,omitempty"`
	// ProfileLanguage: Language the profile itself is written in.
	ProfileLanguage *string `json:"profileLanguage,omitempty"`
	// ProfilePictureURL: Profile photo URL as LinkedIn serves it, query string intact because LinkedIn signs these URLs. The image field carries Crustdata's cached copy of the same photo, which does not expire.
	ProfilePictureURL *string `json:"profilePictureUrl,omitempty"`
	// ProfileUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time the profile section was refreshed.
	ProfileUpdatedUtc *int64 `json:"profileUpdatedUtc,omitempty"`
	// RecentlyChangedJobs: True when the person changed employer recently.
	RecentlyChangedJobs *bool `json:"recentlyChangedJobs,omitempty"`
	// RecordUpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When Crustdata last wrote the record. Differs from updatedUtc, which reports the profile's own last-updated stamp.
	RecordUpdatedUtc *int64 `json:"recordUpdatedUtc,omitempty"`
	// Region: Region string as published on the profile.
	Region *string `json:"region,omitempty"`
	// RegionAddressComponents: The region string split into address components (city, county, state, country). Restates region in parts.
	RegionAddressComponents []string `json:"regionAddressComponents,omitempty"`
	// Skills: Skills listed on the profile.
	Skills []string `json:"skills,omitempty"`
	// State: State or province of residence.
	State *string `json:"state,omitempty"`
	// Summary: Profile summary or About section text.
	Summary *string `json:"summary,omitempty"`
	// TwitterHandle: X (Twitter) handle listed on the profile.
	TwitterHandle *string `json:"twitterHandle,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time any part of this profile record was refreshed.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// YearsOfExperience: Total whole years of professional experience.
	YearsOfExperience *int64 `json:"yearsOfExperience,omitempty"`
	// YearsOfExperienceRange: Human-readable experience band, e.g. More than 10 years.
	YearsOfExperienceRange *string `json:"yearsOfExperienceRange,omitempty"`
}

// PeopleSearchCrustdataV3ProfileAllEmployer is a generated object type.
type PeopleSearchCrustdataV3ProfileAllEmployer struct {
	// BusinessEmailVerified: True when a business email at this employer has been verified.
	BusinessEmailVerified *bool `json:"businessEmailVerified,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyHeadcount: Latest observed employee count at the employer.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount band, e.g. 51-200.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyHeadquartersCountry: Country of the employer's headquarters.
	CompanyHeadquartersCountry *string `json:"companyHeadquartersCountry,omitempty"`
	// CompanyHqLocation: Full headquarters location of the employer.
	CompanyHqLocation *string `json:"companyHqLocation,omitempty"`
	// CompanyHqLocationAddressComponents: The employer's headquarters location split into address components (city, county, state, country). Restates companyHqLocation in parts.
	CompanyHqLocationAddressComponents []string `json:"companyHqLocationAddressComponents,omitempty"`
	// CompanyID: Crustdata company identifier for this employer, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustries: All LinkedIn industries listed for the employer.
	CompanyIndustries []string `json:"companyIndustries,omitempty"`
	// CompanyIndustry: Primary LinkedIn industry of the employer.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: LinkedIn's own numeric identifier for the employer company page.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyType: Employer company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// Description: Role description as written on the profile.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time or Contract.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. End of the role.
	EndUtc *int64 `json:"endUtc,omitempty"`
	// FunctionCategory: Job function category, e.g. Engineering or Sales.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// LinkedinID: LinkedIn's own numeric identifier for the employer page. Crustdata returns the same value as companyLinkedinId on this record.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// Location: Location of the role.
	Location *string `json:"location,omitempty"`
	// PositionID: Crustdata identifier for this specific position record.
	PositionID *string `json:"positionId,omitempty"`
	// PrimaryEmployer: True when this is the profile's primary listed position.
	PrimaryEmployer *bool `json:"primaryEmployer,omitempty"`
	// Seniority: Seniority level of the role, e.g. Entry Level or Owner / Partner.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Start of the role.
	StartUtc *int64 `json:"startUtc,omitempty"`
	// Title: Job title held at this employer.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time this employment record was refreshed.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// YearsAtCompany: Whole years spent at this employer.
	YearsAtCompany *int64 `json:"yearsAtCompany,omitempty"`
	// YearsAtCompanyRange: Human-readable tenure band, e.g. 3 to 5 years.
	YearsAtCompanyRange *string `json:"yearsAtCompanyRange,omitempty"`
}

// PeopleSearchCrustdataV3ProfileCertification is a generated object type.
type PeopleSearchCrustdataV3ProfileCertification struct {
	// CertificationID: Crustdata identifier for this certification record.
	CertificationID *string `json:"certificationId,omitempty"`
	// ExpiresUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the certification expires.
	ExpiresUtc *int64 `json:"expiresUtc,omitempty"`
	// IssuedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. When the certification was issued.
	IssuedUtc *int64 `json:"issuedUtc,omitempty"`
	// Issuer: Organization that issued the certification.
	Issuer *string `json:"issuer,omitempty"`
	// IssuerLinkedinID: LinkedIn's own numeric identifier for the issuing organization page.
	IssuerLinkedinID *string `json:"issuerLinkedinId,omitempty"`
	// Name: Certification name.
	Name *string `json:"name,omitempty"`
	// URL: Link to the certification.
	URL *string `json:"url,omitempty"`
}

// PeopleSearchCrustdataV3ProfileCurrentEmployer is a generated object type.
type PeopleSearchCrustdataV3ProfileCurrentEmployer struct {
	// BusinessEmailVerified: True when a business email at this employer has been verified.
	BusinessEmailVerified *bool `json:"businessEmailVerified,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyHeadcount: Latest observed employee count at the employer.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount band, e.g. 51-200.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyHeadquartersCountry: Country of the employer's headquarters.
	CompanyHeadquartersCountry *string `json:"companyHeadquartersCountry,omitempty"`
	// CompanyHqLocation: Full headquarters location of the employer.
	CompanyHqLocation *string `json:"companyHqLocation,omitempty"`
	// CompanyHqLocationAddressComponents: The employer's headquarters location split into address components (city, county, state, country). Restates companyHqLocation in parts.
	CompanyHqLocationAddressComponents []string `json:"companyHqLocationAddressComponents,omitempty"`
	// CompanyID: Crustdata company identifier for this employer, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustries: All LinkedIn industries listed for the employer.
	CompanyIndustries []string `json:"companyIndustries,omitempty"`
	// CompanyIndustry: Primary LinkedIn industry of the employer.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: LinkedIn's own numeric identifier for the employer company page.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyType: Employer company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// Description: Role description as written on the profile.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time or Contract.
	EmploymentType *string `json:"employmentType,omitempty"`
	// FunctionCategory: Job function category, e.g. Engineering or Sales.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// LinkedinID: LinkedIn's own numeric identifier for the employer page. Crustdata returns the same value as companyLinkedinId on this record.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// Location: Location of the role.
	Location *string `json:"location,omitempty"`
	// PositionID: Crustdata identifier for this specific position record.
	PositionID *string `json:"positionId,omitempty"`
	// PrimaryEmployer: True when this is the profile's primary listed position.
	PrimaryEmployer *bool `json:"primaryEmployer,omitempty"`
	// Seniority: Seniority level of the role, e.g. Entry Level or Owner / Partner.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Start of the role.
	StartUtc *int64 `json:"startUtc,omitempty"`
	// Title: Job title held at this employer.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time this employment record was refreshed.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// YearsAtCompany: Whole years spent at this employer.
	YearsAtCompany *int64 `json:"yearsAtCompany,omitempty"`
	// YearsAtCompanyRange: Human-readable tenure band, e.g. 3 to 5 years.
	YearsAtCompanyRange *string `json:"yearsAtCompanyRange,omitempty"`
}

// PeopleSearchCrustdataV3ProfilePastEmployer is a generated object type.
type PeopleSearchCrustdataV3ProfilePastEmployer struct {
	// BusinessEmailVerified: True when a business email at this employer has been verified.
	BusinessEmailVerified *bool `json:"businessEmailVerified,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyHeadcount: Latest observed employee count at the employer.
	CompanyHeadcount *int64 `json:"companyHeadcount,omitempty"`
	// CompanyHeadcountRange: Employer headcount band, e.g. 51-200.
	CompanyHeadcountRange *string `json:"companyHeadcountRange,omitempty"`
	// CompanyHeadquartersCountry: Country of the employer's headquarters.
	CompanyHeadquartersCountry *string `json:"companyHeadquartersCountry,omitempty"`
	// CompanyHqLocation: Full headquarters location of the employer.
	CompanyHqLocation *string `json:"companyHqLocation,omitempty"`
	// CompanyHqLocationAddressComponents: The employer's headquarters location split into address components (city, county, state, country). Restates companyHqLocation in parts.
	CompanyHqLocationAddressComponents []string `json:"companyHqLocationAddressComponents,omitempty"`
	// CompanyID: Crustdata company identifier for this employer, accepted by the Company Enrichment endpoint.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustries: All LinkedIn industries listed for the employer.
	CompanyIndustries []string `json:"companyIndustries,omitempty"`
	// CompanyIndustry: Primary LinkedIn industry of the employer.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyLinkedinID: LinkedIn's own numeric identifier for the employer company page.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Employer LinkedIn company page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyType: Employer company type, e.g. Privately Held or Public Company.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// Description: Role description as written on the profile.
	Description *string `json:"description,omitempty"`
	// EmploymentType: Employment type, e.g. Full-time or Contract.
	EmploymentType *string `json:"employmentType,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. End of the role.
	EndUtc *int64 `json:"endUtc,omitempty"`
	// FunctionCategory: Job function category, e.g. Engineering or Sales.
	FunctionCategory *string `json:"functionCategory,omitempty"`
	// LinkedinID: LinkedIn's own numeric identifier for the employer page. Crustdata returns the same value as companyLinkedinId on this record.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// Location: Location of the role.
	Location *string `json:"location,omitempty"`
	// PositionID: Crustdata identifier for this specific position record.
	PositionID *string `json:"positionId,omitempty"`
	// PrimaryEmployer: True when this is the profile's primary listed position.
	PrimaryEmployer *bool `json:"primaryEmployer,omitempty"`
	// Seniority: Seniority level of the role, e.g. Entry Level or Owner / Partner.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Start of the role.
	StartUtc *int64 `json:"startUtc,omitempty"`
	// Title: Job title held at this employer.
	Title *string `json:"title,omitempty"`
	// UpdatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. Last time this employment record was refreshed.
	UpdatedUtc *int64 `json:"updatedUtc,omitempty"`
	// YearsAtCompany: Whole years spent at this employer.
	YearsAtCompany *int64 `json:"yearsAtCompany,omitempty"`
	// YearsAtCompanyRange: Human-readable tenure band, e.g. 3 to 5 years.
	YearsAtCompanyRange *string `json:"yearsAtCompanyRange,omitempty"`
}

// PeopleSearchFullenrichInput is the request body for People Search - FullEnrich (people_search.fullenrich).
type PeopleSearchFullenrichInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CurrentCompanyDomains: Filter by current employer domain. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyDomains []PeopleSearchFullenrichInputCurrentCompanyDomain `json:"currentCompanyDomains,omitempty"`
	// CurrentCompanyFoundedYears: Filter by current employer founding year. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyFoundedYears []PeopleSearchFullenrichInputCurrentCompanyFoundedYear `json:"currentCompanyFoundedYears,omitempty"`
	// CurrentCompanyHeadcounts: Filter by current employer headcount band. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyHeadcounts []PeopleSearchFullenrichInputCurrentCompanyHeadcount `json:"currentCompanyHeadcounts,omitempty"`
	// CurrentCompanyHeadquarters: Filter by current employer headquarters location. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyHeadquarters []PeopleSearchFullenrichInputCurrentCompanyHeadquarter `json:"currentCompanyHeadquarters,omitempty"`
	// CurrentCompanyIDs: Filter by FullEnrich company id of the current employer. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyIDs []PeopleSearchFullenrichInputCurrentCompanyID `json:"currentCompanyIds,omitempty"`
	// CurrentCompanyIndustries: Filter by current employer industry. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyIndustries []PeopleSearchFullenrichInputCurrentCompanyIndustrie `json:"currentCompanyIndustries,omitempty"`
	// CurrentCompanyLinkedinURLs: Filter by current employer LinkedIn URL. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyLinkedinURLs []PeopleSearchFullenrichInputCurrentCompanyLinkedinURL `json:"currentCompanyLinkedinUrls,omitempty"`
	// CurrentCompanyNames: Filter by current employer name. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyNames []PeopleSearchFullenrichInputCurrentCompanyName `json:"currentCompanyNames,omitempty"`
	// CurrentCompanySpecialties: Filter by a current employer specialty. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanySpecialties []PeopleSearchFullenrichInputCurrentCompanySpecialtie `json:"currentCompanySpecialties,omitempty"`
	// CurrentCompanyTypes: Filter by current employer ownership type. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentCompanyTypes []PeopleSearchFullenrichInputCurrentCompanyType `json:"currentCompanyTypes,omitempty"`
	// CurrentPositionJobFunctions: Filter by current job function. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentPositionJobFunctions []PeopleSearchFullenrichInputCurrentPositionJobFunction `json:"currentPositionJobFunctions,omitempty"`
	// CurrentPositionSeniorityLevel: Filter by seniority, e.g. Owner, Founder, C-level, VP, Director, Manager. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentPositionSeniorityLevel []PeopleSearchFullenrichInputCurrentPositionSeniorityLevel `json:"currentPositionSeniorityLevel,omitempty"`
	// CurrentPositionSubFunctions: Filter by current job sub-function. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentPositionSubFunctions []PeopleSearchFullenrichInputCurrentPositionSubFunction `json:"currentPositionSubFunctions,omitempty"`
	// CurrentPositionTitles: Filter by current job title. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentPositionTitles []PeopleSearchFullenrichInputCurrentPositionTitle `json:"currentPositionTitles,omitempty"`
	// CurrentPositionYearsIn: Filter by years spent in the current position. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	CurrentPositionYearsIn []PeopleSearchFullenrichInputCurrentPositionYearsIn `json:"currentPositionYearsIn,omitempty"`
	// Cursor: Cursor from a previous response's nextCursor. Works at any depth, including past the 10000 offset ceiling.
	Cursor *string `json:"cursor,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Rows to return on this page, up to FullEnrich's maximum of 100. Every row returned is billed.
	Limit *int64 `json:"limit,omitempty"`
	// Offset: Rows to skip. FullEnrich caps offset at 10000; past that, page with cursor.
	Offset *int64 `json:"offset,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PastCompanyDomains: Filter by the domain of a past employer. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PastCompanyDomains []PeopleSearchFullenrichInputPastCompanyDomain `json:"pastCompanyDomains,omitempty"`
	// PastCompanyNames: Filter by an employer the person worked at before. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PastCompanyNames []PeopleSearchFullenrichInputPastCompanyName `json:"pastCompanyNames,omitempty"`
	// PastPositionTitles: Filter by a job title the person held before. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PastPositionTitles []PeopleSearchFullenrichInputPastPositionTitle `json:"pastPositionTitles,omitempty"`
	// PersonIDs: Filter by FullEnrich person id. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PersonIDs []PeopleSearchFullenrichInputPersonID `json:"personIds,omitempty"`
	// PersonLanguages: Filter by a language the person speaks. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PersonLanguages []PeopleSearchFullenrichInputPersonLanguage `json:"personLanguages,omitempty"`
	// PersonLinkedinURLs: Filter by person LinkedIn URL. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PersonLinkedinURLs []PeopleSearchFullenrichInputPersonLinkedinURL `json:"personLinkedinUrls,omitempty"`
	// PersonLocations: Filter by the person's city, region or country. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PersonLocations []PeopleSearchFullenrichInputPersonLocation `json:"personLocations,omitempty"`
	// PersonNames: Filter by person name. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PersonNames []PeopleSearchFullenrichInputPersonName `json:"personNames,omitempty"`
	// PersonSkills: Filter by a skill the person lists. Each entry is an object taking a `value` string and an optional `exact_match` boolean, e.g. [{"value": "stripe.com", "exact_match": true}]. A bare string is rejected.
	PersonSkills []PeopleSearchFullenrichInputPersonSkill `json:"personSkills,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyDomain is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyDomain struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyFoundedYear is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyFoundedYear struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyHeadcount is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyHeadcount struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyHeadquarter is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyHeadquarter struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyID is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyID struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyIndustrie is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyIndustrie struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyLinkedinURL is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyLinkedinURL struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyName is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyName struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanySpecialtie is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanySpecialtie struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentCompanyType is a generated object type.
type PeopleSearchFullenrichInputCurrentCompanyType struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentPositionJobFunction is a generated object type.
type PeopleSearchFullenrichInputCurrentPositionJobFunction struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentPositionSeniorityLevel is a generated object type.
type PeopleSearchFullenrichInputCurrentPositionSeniorityLevel struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentPositionSubFunction is a generated object type.
type PeopleSearchFullenrichInputCurrentPositionSubFunction struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentPositionTitle is a generated object type.
type PeopleSearchFullenrichInputCurrentPositionTitle struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputCurrentPositionYearsIn is a generated object type.
type PeopleSearchFullenrichInputCurrentPositionYearsIn struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPastCompanyDomain is a generated object type.
type PeopleSearchFullenrichInputPastCompanyDomain struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPastCompanyName is a generated object type.
type PeopleSearchFullenrichInputPastCompanyName struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPastPositionTitle is a generated object type.
type PeopleSearchFullenrichInputPastPositionTitle struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPersonID is a generated object type.
type PeopleSearchFullenrichInputPersonID struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPersonLanguage is a generated object type.
type PeopleSearchFullenrichInputPersonLanguage struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPersonLinkedinURL is a generated object type.
type PeopleSearchFullenrichInputPersonLinkedinURL struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPersonLocation is a generated object type.
type PeopleSearchFullenrichInputPersonLocation struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPersonName is a generated object type.
type PeopleSearchFullenrichInputPersonName struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichInputPersonSkill is a generated object type.
type PeopleSearchFullenrichInputPersonSkill struct {
	// ExactMatch: Require an exact match rather than a fuzzy one.
	ExactMatch *bool `json:"exact_match,omitempty"`
	// Value: The value to match.
	Value *string `json:"value,omitempty"`
}

// PeopleSearchFullenrichData is the data payload for People Search - FullEnrich (people_search.fullenrich).
type PeopleSearchFullenrichData struct {
	// NextCursor: Cursor for the next page, or null when this lane is complete. Send it back as cursor.
	NextCursor *string `json:"nextCursor,omitempty"`
	// Offset: Rows skipped before this page.
	Offset *int64 `json:"offset,omitempty"`
	// People: Matching people, each with their current employer's firmographic record. Email addresses and phone numbers are not included; FullEnrich reveals those through its enrichment endpoints.
	People []PeopleSearchFullenrichPeople `json:"people"`
	// Total: Rows matching the filters across all pages.
	Total *int64 `json:"total,omitempty"`
}

// PeopleSearchFullenrichPeople is a generated object type.
type PeopleSearchFullenrichPeople struct {
	// City: City the person is in.
	City *string `json:"city,omitempty"`
	// Company: The person's current employer, with FullEnrich's full firmographic record.
	Company *PeopleSearchFullenrichPeopleCompany `json:"company,omitempty"`
	// Country: Country name.
	Country *string `json:"country,omitempty"`
	// CountryCode: ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Description: Profile summary text.
	Description *string `json:"description,omitempty"`
	// Educations: Education history.
	Educations []PeopleSearchFullenrichPeopleEducation `json:"educations,omitempty"`
	// Experience: Known employment history.
	Experience []PeopleSearchFullenrichPeopleExperience `json:"experience,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// IsCurrent: True while FullEnrich treats the role as current.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// JobStartUtc: UTC epoch timestamp in seconds (Unix time) the current role started. Multiply by 1000 for a JS Date in milliseconds.
	JobStartUtc *float64 `json:"jobStartUtc,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Languages: Languages the person speaks.
	Languages []PeopleSearchFullenrichPeopleLanguage `json:"languages,omitempty"`
	// LastName: Last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinConnections: LinkedIn connection count.
	LinkedinConnections *int64 `json:"linkedinConnections,omitempty"`
	// LinkedinHandle: LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: LinkedIn numeric member id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PersonID: FullEnrich's own person identifier.
	PersonID *string `json:"personId,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// Seniority: Seniority band for the current role, e.g. Manager, C-level.
	Seniority *string `json:"seniority,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
}

// PeopleSearchFullenrichPeopleCompany is a generated object type.
//
// The person's current employer, with FullEnrich's full firmographic record.
type PeopleSearchFullenrichPeopleCompany struct {
	// CompanyID: FullEnrich's own company identifier.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyType: Ownership type, e.g. Public Company, Privately Held.
	CompanyType *string `json:"companyType,omitempty"`
	// Description: Company description.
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
	Headquarters *PeopleSearchFullenrichPeopleCompanyHeadquarters `json:"headquarters,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Main industry.
	Industry *string `json:"industry,omitempty"`
	// LinkedinFollowers: LinkedIn follower count.
	LinkedinFollowers *int64 `json:"linkedinFollowers,omitempty"`
	// LinkedinHandle: Company LinkedIn vanity handle.
	LinkedinHandle *string `json:"linkedinHandle,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// Offices: Every other office FullEnrich holds for the company.
	Offices []PeopleSearchFullenrichPeopleCompanyOffice `json:"offices,omitempty"`
	// Specialties: Specialties the company lists for itself.
	Specialties []string `json:"specialties,omitempty"`
	// Website: Company website URL.
	Website *string `json:"website,omitempty"`
}

// PeopleSearchFullenrichPeopleCompanyHeadquarters is a generated object type.
//
// Headquarters address.
type PeopleSearchFullenrichPeopleCompanyHeadquarters struct {
	// City: City.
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

// PeopleSearchFullenrichPeopleCompanyOffice is a generated object type.
type PeopleSearchFullenrichPeopleCompanyOffice struct {
	// Line1: First address line.
	Line1 *string `json:"line1,omitempty"`
	// Line2: Second address line, carrying city, region, postal code and country.
	Line2 *string `json:"line2,omitempty"`
}

// PeopleSearchFullenrichPeopleEducation is a generated object type.
type PeopleSearchFullenrichPeopleEducation struct {
	// Degree: Degree earned.
	Degree *string `json:"degree,omitempty"`
	// EndUtc: UTC epoch timestamp in seconds (Unix time) study ended. Multiply by 1000 for a JS Date in milliseconds.
	EndUtc *float64 `json:"endUtc,omitempty"`
	// SchoolName: School name.
	SchoolName *string `json:"schoolName"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time) study started. Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *float64 `json:"startUtc,omitempty"`
}

// PeopleSearchFullenrichPeopleExperience is a generated object type.
type PeopleSearchFullenrichPeopleExperience struct {
	// CompanyCity: Employer headquarters city.
	CompanyCity *string `json:"companyCity,omitempty"`
	// CompanyCountry: Employer headquarters country.
	CompanyCountry *string `json:"companyCountry,omitempty"`
	// CompanyDescription: Employer description.
	CompanyDescription *string `json:"companyDescription,omitempty"`
	// CompanyDomain: Employer primary domain.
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
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyRegion: Employer headquarters region or state.
	CompanyRegion *string `json:"companyRegion,omitempty"`
	// CompanyStreet: Employer headquarters street address.
	CompanyStreet *string `json:"companyStreet,omitempty"`
	// CompanyType: Employer company type, e.g. Privately Held.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyWebsite: Employer website URL.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// IsCurrent: Whether this is a current role.
	IsCurrent *bool `json:"isCurrent,omitempty"`
	// Seniority: Seniority band for the role.
	Seniority *string `json:"seniority,omitempty"`
	// StartUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	StartUtc *float64 `json:"startUtc,omitempty"`
	// Title: Role title.
	Title *string `json:"title,omitempty"`
}

// PeopleSearchFullenrichPeopleLanguage is a generated object type.
type PeopleSearchFullenrichPeopleLanguage struct {
	// Language: Language name.
	Language *string `json:"language"`
	// Proficiency: Proficiency band, e.g. FULL_PROFESSIONAL.
	Proficiency *string `json:"proficiency,omitempty"`
}

// PeopleSearchLushaInput is the request body for People Search - Lusha (people_search.lusha).
type PeopleSearchLushaInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ExcludeDnc: Exclude contacts whose phone numbers are all marked do-not-call.
	ExcludeDnc *bool `json:"excludeDnc,omitempty"`
	// Filters: Prospecting filters. Two keys are accepted, contacts and companies, and each takes an include and an exclude object. contacts.include and contacts.exclude accept departments, seniority, locations, existing_data_points and signals; companies.include and companies.exclude accept names, locations, sizes, revenues, technologies, intentTopics, mainIndustriesIds, subIndustriesIds, naicsCodes and sicCodes. Locations are objects such as {"country": "United States"}; sizes and revenues are ranges such as {"min": 200, "max": 500}. Example: {"companies": {"include": {"names": ["PostHog"]}}, "contacts": {"include": {"departments": ["Engineering & Technical"]}}}.
	Filters PeopleSearchLushaInputFilters `json:"filters"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludePartialContact: Include contacts Lusha holds only partial information for. Defaults to true upstream.
	IncludePartialContact *bool `json:"includePartialContact,omitempty"`
	// Pages: Which page of results to return. Lusha charges one flat price per page whatever its size.
	Pages *PeopleSearchLushaInputPages `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PeopleSearchLushaInputFilters is a generated object type.
//
// Prospecting filters. Two keys are accepted, contacts and companies, and each takes an include and an exclude object. contacts.include and contacts.exclude accept departments, seniority, locations, existing_data_points and signals; companies.include and companies.exclude accept names, locations, sizes, revenues, technologies, intentTopics, mainIndustriesIds, subIndustriesIds, naicsCodes and sicCodes. Locations are objects such as {"country": "United States"}; sizes and revenues are ranges such as {"min": 200, "max": 500}. Example: {"companies": {"include": {"names": ["PostHog"]}}, "contacts": {"include": {"departments": ["Engineering & Technical"]}}}.
type PeopleSearchLushaInputFilters struct {
	// Companies: Company-level include and exclude filters.
	Companies map[string]any `json:"companies,omitempty"`
	// Contacts: Person-level include and exclude filters.
	Contacts map[string]any `json:"contacts,omitempty"`
}

// PeopleSearchLushaInputPages is a generated object type.
//
// Which page of results to return. Lusha charges one flat price per page whatever its size.
type PeopleSearchLushaInputPages struct {
	// Page: Zero-based page number.
	Page *int64 `json:"page,omitempty"`
	// Size: Contacts per page. Lusha rejects a size below 10 or above 100.
	Size *int64 `json:"size,omitempty"`
}

// PeopleSearchLushaData is the data payload for People Search - Lusha (people_search.lusha).
type PeopleSearchLushaData struct {
	// CurrentPage: Zero-based page number this response holds.
	CurrentPage *int64 `json:"currentPage,omitempty"`
	// PageLength: Contacts returned on this page.
	PageLength *int64 `json:"pageLength,omitempty"`
	// People: Contacts on this page. Email addresses and phone numbers are not included here; reveal them with Person Enrichment - Lusha.
	People []PeopleSearchLushaPeople `json:"people"`
	// TotalResults: Total contacts matching the filters across all pages.
	TotalResults *int64 `json:"totalResults,omitempty"`
}

// PeopleSearchLushaPeople is a generated object type.
type PeopleSearchLushaPeople struct {
	// Available: What Lusha holds for this contact and would return on reveal. Every flag is a boolean; privateEmail can also come back as a redaction marker.
	Available *PeopleSearchLushaPeopleAvailable `json:"available,omitempty"`
	// CompanyDescription: Employer description.
	CompanyDescription *string `json:"companyDescription,omitempty"`
	// CompanyDomain: Fully qualified host for the employer's website.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyID: Lusha's own company identifier for the employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// ContactID: Lusha's contact identifier for this search row.
	ContactID *string `json:"contactId,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Image: Employer logo URL.
	Image *string `json:"image,omitempty"`
	// IsShown: True when this contact has already been revealed on the Lusha account.
	IsShown *bool `json:"isShown,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// PersonID: Lusha's own person identifier.
	PersonID *string `json:"personId,omitempty"`
}

// PeopleSearchLushaPeopleAvailable is a generated object type.
//
// What Lusha holds for this contact and would return on reveal. Every flag is a boolean; privateEmail can also come back as a redaction marker.
type PeopleSearchLushaPeopleAvailable struct {
	// CompanyCity: Employer city is available.
	CompanyCity *bool `json:"companyCity,omitempty"`
	// CompanyCountry: Employer country is available.
	CompanyCountry *bool `json:"companyCountry,omitempty"`
	// CompanyEmployeesCount: Employer headcount is available.
	CompanyEmployeesCount *bool `json:"companyEmployeesCount,omitempty"`
	// CompanyFunding: Employer funding data is available.
	CompanyFunding *bool `json:"companyFunding,omitempty"`
	// CompanyIntent: Employer buying-intent data is available.
	CompanyIntent *bool `json:"companyIntent,omitempty"`
	// CompanyMainIndustry: Employer top-level industry is available.
	CompanyMainIndustry *bool `json:"companyMainIndustry,omitempty"`
	// CompanyRevenue: Employer revenue is available.
	CompanyRevenue *bool `json:"companyRevenue,omitempty"`
	// CompanySubIndustry: Employer sub-industry is available.
	CompanySubIndustry *bool `json:"companySubIndustry,omitempty"`
	// CompanyTechnologies: Employer technology stack is available.
	CompanyTechnologies *bool `json:"companyTechnologies,omitempty"`
	// ContactLocation: The person's location is available.
	ContactLocation *bool `json:"contactLocation,omitempty"`
	// Department: A department is available.
	Department *bool `json:"department,omitempty"`
	// DirectPhone: A direct dial is available.
	DirectPhone *bool `json:"directPhone,omitempty"`
	// Emails: Any email address is available.
	Emails *bool `json:"emails,omitempty"`
	// MobilePhone: A mobile number is available.
	MobilePhone *bool `json:"mobilePhone,omitempty"`
	// Phones: Any phone number is available.
	Phones *bool `json:"phones,omitempty"`
	// PrivateEmail: A personal email address is available. Lusha redacts this flag on some plans, in which case it is a string marker rather than a boolean.
	PrivateEmail any `json:"privateEmail,omitempty"`
	// Seniority: A seniority band is available.
	Seniority *bool `json:"seniority,omitempty"`
	// SocialLink: A social profile link is available.
	SocialLink *bool `json:"socialLink,omitempty"`
	// WorkEmail: A work email address is available.
	WorkEmail *bool `json:"workEmail,omitempty"`
}

// PeopleSearchPeopledatalabsInput is the request body for People Search - People Data Labs (people_search.peopledatalabs).
type PeopleSearchPeopledatalabsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// DataInclude: Comma-separated People Data Labs fields to include, or a leading - list to exclude. Projection changes the payload only; billing still follows profiles returned.
	DataInclude *string `json:"dataInclude,omitempty"`
	// Dataset: People Data Labs dataset to search, when your plan exposes more than one.
	Dataset *string `json:"dataset,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Limit: Maximum profiles to return. Every profile returned is billed, so start at 1 to check a query and read total before asking for more.
	Limit *int64 `json:"limit,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Elasticsearch-style query over the People Data Labs person dataset, e.g. {"bool": {"must": [{"term": {"job_company_website": "posthog.com"}}]}}. Send this or sql, never both.
	Query map[string]any `json:"query,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// SQL: People Data Labs SQL, in the form SELECT * FROM person WHERE ... . String literals take single quotes, only SELECT * is supported, and field names must be real People Data Labs person fields including nested subfields such as experience.title.name. Do not include a LIMIT clause; People Data Labs rejects it. Use limit instead. Send this or query, never both.
	SQL *string `json:"sql,omitempty"`
	// Titlecase: Return text in title case instead of People Data Labs' lowercase default.
	Titlecase *bool `json:"titlecase,omitempty"`
}

// PeopleSearchPeopledatalabsData is the data payload for People Search - People Data Labs (people_search.peopledatalabs).
type PeopleSearchPeopledatalabsData struct {
	// DatasetVersion: Version of the People Data Labs dataset these records came from.
	DatasetVersion *string `json:"datasetVersion,omitempty"`
	// People: Matching person profiles, up to limit.
	People []PeopleSearchPeopledatalabsPeople `json:"people"`
	// Total: Profiles matching the query across the whole dataset, not just this page.
	Total *int64 `json:"total,omitempty"`
}

// PeopleSearchPeopledatalabsPeople is a generated object type.
type PeopleSearchPeopledatalabsPeople struct {
	// ActivityScore: People Data Labs' qualitative score for how recently the profile showed activity.
	ActivityScore *string `json:"activityScore,omitempty"`
	// Available: What People Data Labs holds for this person but does not return in search. Each flag is true when Person Enrichment - People Data Labs would return that field for this profile.
	Available *PeopleSearchPeopledatalabsPeopleAvailable `json:"available,omitempty"`
	// CompanyAddressLine2: Second line of the current employer's headquarters address.
	CompanyAddressLine2 *string `json:"companyAddressLine2,omitempty"`
	// CompanyContinent: Current employer headquarters continent.
	CompanyContinent *string `json:"companyContinent,omitempty"`
	// CompanyFacebookURL: Current employer Facebook page URL.
	CompanyFacebookURL *string `json:"companyFacebookUrl,omitempty"`
	// CompanyFounded: Year the current employer was founded.
	CompanyFounded *int64 `json:"companyFounded,omitempty"`
	// CompanyGeo: Current employer headquarters coordinates as "lat,lon".
	CompanyGeo *string `json:"companyGeo,omitempty"`
	// CompanyID: People Data Labs company id for the current employer.
	CompanyID *string `json:"companyId,omitempty"`
	// CompanyIndustry: Current employer industry.
	CompanyIndustry *string `json:"companyIndustry,omitempty"`
	// CompanyIndustryV2: Current employer industry on People Data Labs' newer taxonomy.
	CompanyIndustryV2 *string `json:"companyIndustryV2,omitempty"`
	// CompanyLinkedinID: Current employer LinkedIn numeric id.
	CompanyLinkedinID *string `json:"companyLinkedinId,omitempty"`
	// CompanyLinkedinURL: Current employer LinkedIn page URL.
	CompanyLinkedinURL *string `json:"companyLinkedinUrl,omitempty"`
	// CompanyLocality: Current employer headquarters city.
	CompanyLocality *string `json:"companyLocality,omitempty"`
	// CompanyLocationCountry: Current employer headquarters country.
	CompanyLocationCountry *string `json:"companyLocationCountry,omitempty"`
	// CompanyLocationName: Current employer headquarters as one display string.
	CompanyLocationName *string `json:"companyLocationName,omitempty"`
	// CompanyMetro: Current employer headquarters metro area.
	CompanyMetro *string `json:"companyMetro,omitempty"`
	// CompanyName: Current employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyPostalCode: Current employer headquarters postal code.
	CompanyPostalCode *string `json:"companyPostalCode,omitempty"`
	// CompanyRegion: Current employer headquarters state or region.
	CompanyRegion *string `json:"companyRegion,omitempty"`
	// CompanySize: Current employer headcount band.
	CompanySize *string `json:"companySize,omitempty"`
	// CompanyStreetAddress: Current employer headquarters street address.
	CompanyStreetAddress *string `json:"companyStreetAddress,omitempty"`
	// CompanyTwitterURL: Current employer X (Twitter) profile URL.
	CompanyTwitterURL *string `json:"companyTwitterUrl,omitempty"`
	// CompanyWebsite: Current employer website domain.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// Continent: Continent.
	Continent *string `json:"continent,omitempty"`
	// Countries: Every country associated with the person.
	Countries []string `json:"countries,omitempty"`
	// Country: Country.
	Country *string `json:"country,omitempty"`
	// Education: Education history.
	Education []PeopleSearchPeopledatalabsPeopleEducation `json:"education,omitempty"`
	// Emails: One entry per email address People Data Labs holds for the person. Search returns the kind only; the address itself comes from Person Enrichment - People Data Labs.
	Emails []PeopleSearchPeopledatalabsPeopleEmail `json:"emails,omitempty"`
	// Experience: Work history.
	Experience []PeopleSearchPeopledatalabsPeopleExperience `json:"experience,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Geo: Coordinates as "lat,lon".
	Geo *string `json:"geo,omitempty"`
	// Industry: Industry the person works in.
	Industry *string `json:"industry,omitempty"`
	// Interests: Interests the person lists.
	Interests []string `json:"interests,omitempty"`
	// JobChangedUtc: UTC epoch timestamp in seconds (Unix time) the person last changed jobs. Multiply by 1000 for a JS Date in milliseconds.
	JobChangedUtc *float64 `json:"jobChangedUtc,omitempty"`
	// JobStartDate: When the current role started: YYYY, YYYY-MM or YYYY-MM-DD.
	JobStartDate *string `json:"jobStartDate,omitempty"`
	// JobTitle: Current job title.
	JobTitle *string `json:"jobTitle,omitempty"`
	// JobTitleClass: Normalized title class.
	JobTitleClass *string `json:"jobTitleClass,omitempty"`
	// JobTitleLevels: Seniority levels for the current title.
	JobTitleLevels []string `json:"jobTitleLevels,omitempty"`
	// JobTitleRole: Normalized role for the current title.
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
	// Locality: City.
	Locality *string `json:"locality,omitempty"`
	// LocationName: Where the person lives, as one display string.
	LocationName *string `json:"locationName,omitempty"`
	// LocationNames: Every location People Data Labs has associated with the person.
	LocationNames []string `json:"locationNames,omitempty"`
	// LocationUpdatedUtc: UTC epoch timestamp in seconds (Unix time) the person's location was last updated. Multiply by 1000 for a JS Date in milliseconds.
	LocationUpdatedUtc *float64 `json:"locationUpdatedUtc,omitempty"`
	// Metro: Metro area.
	Metro *string `json:"metro,omitempty"`
	// MiddleInitial: Middle initial.
	MiddleInitial *string `json:"middleInitial,omitempty"`
	// MiddleName: Middle name.
	MiddleName *string `json:"middleName,omitempty"`
	// PdlID: People Data Labs persistent person id. Send it to Person Enrichment - People Data Labs to re-pull this record.
	PdlID *string `json:"pdlId,omitempty"`
	// PostalCode: Postal code.
	PostalCode *string `json:"postalCode,omitempty"`
	// ProfileScore: People Data Labs' qualitative score for how complete the profile is.
	ProfileScore *string `json:"profileScore,omitempty"`
	// Profiles: Networks People Data Labs has a profile for. Search returns the network name only; profile URLs and handles come from Person Enrichment - People Data Labs.
	Profiles []PeopleSearchPeopledatalabsPeopleProfile `json:"profiles,omitempty"`
	// Region: State or region.
	Region *string `json:"region,omitempty"`
	// Regions: Every region associated with the person.
	Regions []string `json:"regions,omitempty"`
	// Sex: Sex recorded for the person.
	Sex *string `json:"sex,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
}

// PeopleSearchPeopledatalabsPeopleAvailable is a generated object type.
//
// What People Data Labs holds for this person but does not return in search. Each flag is true when Person Enrichment - People Data Labs would return that field for this profile.
type PeopleSearchPeopledatalabsPeopleAvailable struct {
	// BirthDate: A birth date is available.
	BirthDate *bool `json:"birthDate,omitempty"`
	// BirthYear: A birth year is available.
	BirthYear *bool `json:"birthYear,omitempty"`
	// FacebookID: A Facebook numeric id is available.
	FacebookID *bool `json:"facebookId,omitempty"`
	// FacebookURL: A Facebook profile URL is available.
	FacebookURL *bool `json:"facebookUrl,omitempty"`
	// FacebookUsername: A Facebook handle is available.
	FacebookUsername *bool `json:"facebookUsername,omitempty"`
	// GithubURL: A GitHub profile URL is available.
	GithubURL *bool `json:"githubUrl,omitempty"`
	// GithubUsername: A GitHub handle is available.
	GithubUsername *bool `json:"githubUsername,omitempty"`
	// LocationAddressLine2: A second address line is available.
	LocationAddressLine2 *bool `json:"locationAddressLine2,omitempty"`
	// LocationStreetAddress: The current street address is available.
	LocationStreetAddress *bool `json:"locationStreetAddress,omitempty"`
	// MobilePhone: A mobile phone number is available.
	MobilePhone *bool `json:"mobilePhone,omitempty"`
	// PersonalEmails: Personal email addresses are available.
	PersonalEmails *bool `json:"personalEmails,omitempty"`
	// PhoneNumbers: Phone numbers are available.
	PhoneNumbers *bool `json:"phoneNumbers,omitempty"`
	// RecommendedPersonalEmail: A recommended personal email address is available.
	RecommendedPersonalEmail *bool `json:"recommendedPersonalEmail,omitempty"`
	// StreetAddresses: Street addresses are available.
	StreetAddresses *bool `json:"streetAddresses,omitempty"`
	// TwitterURL: An X (Twitter) profile URL is available.
	TwitterURL *bool `json:"twitterUrl,omitempty"`
	// TwitterUsername: An X (Twitter) handle is available.
	TwitterUsername *bool `json:"twitterUsername,omitempty"`
	// WorkEmail: A work email address is available.
	WorkEmail *bool `json:"workEmail,omitempty"`
}

// PeopleSearchPeopledatalabsPeopleEducation is a generated object type.
type PeopleSearchPeopledatalabsPeopleEducation struct {
	// Degrees: Degrees earned.
	Degrees []string `json:"degrees,omitempty"`
	// EndDate: When study ended.
	EndDate *string `json:"endDate,omitempty"`
	// Gpa: Grade point average, when published.
	Gpa *float64 `json:"gpa,omitempty"`
	// Majors: Majors studied.
	Majors []string `json:"majors,omitempty"`
	// Minors: Minors studied.
	Minors []string `json:"minors,omitempty"`
	// SchoolID: PeopleDataLabs identifier for the school.
	SchoolID *string `json:"schoolId,omitempty"`
	// SchoolLinkedinURL: School LinkedIn page URL.
	SchoolLinkedinURL *string `json:"schoolLinkedinUrl,omitempty"`
	// SchoolLocationName: School location as one display string.
	SchoolLocationName *string `json:"schoolLocationName,omitempty"`
	// SchoolName: School name.
	SchoolName *string `json:"schoolName,omitempty"`
	// SchoolType: School type.
	SchoolType *string `json:"schoolType,omitempty"`
	// SchoolWebsite: School website domain.
	SchoolWebsite *string `json:"schoolWebsite,omitempty"`
	// StartDate: When study started.
	StartDate *string `json:"startDate,omitempty"`
}

// PeopleSearchPeopledatalabsPeopleEmail is a generated object type.
type PeopleSearchPeopledatalabsPeopleEmail struct {
	// Type: Address kind, e.g. professional or personal.
	Type *string `json:"type,omitempty"`
}

// PeopleSearchPeopledatalabsPeopleExperience is a generated object type.
type PeopleSearchPeopledatalabsPeopleExperience struct {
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
	// CompanyLocationName: Employer headquarters location as one display string.
	CompanyLocationName *string `json:"companyLocationName,omitempty"`
	// CompanyMetro: Employer headquarters metro area.
	CompanyMetro *string `json:"companyMetro,omitempty"`
	// CompanyName: Employer name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanyRegion: Employer headquarters region or state.
	CompanyRegion *string `json:"companyRegion,omitempty"`
	// CompanySize: Employer headcount band.
	CompanySize *string `json:"companySize,omitempty"`
	// CompanyTwitterURL: Employer X or Twitter profile URL.
	CompanyTwitterURL *string `json:"companyTwitterUrl,omitempty"`
	// CompanyWebsite: Employer website domain.
	CompanyWebsite *string `json:"companyWebsite,omitempty"`
	// EndDate: When the role ended, absent while the role is current.
	EndDate *string `json:"endDate,omitempty"`
	// IsPrimary: True for the role People Data Labs treats as current.
	IsPrimary *bool `json:"isPrimary,omitempty"`
	// StartDate: When the role started: YYYY, YYYY-MM or YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// Title: Job title held.
	Title *string `json:"title,omitempty"`
	// TitleClass: Normalized job class.
	TitleClass *string `json:"titleClass,omitempty"`
	// TitleLevels: Seniority levels for the title.
	TitleLevels []string `json:"titleLevels,omitempty"`
	// TitleRole: Normalized role for the title.
	TitleRole *string `json:"titleRole,omitempty"`
	// TitleSubRole: Normalized job sub-role.
	TitleSubRole *string `json:"titleSubRole,omitempty"`
}

// PeopleSearchPeopledatalabsPeopleProfile is a generated object type.
type PeopleSearchPeopledatalabsPeopleProfile struct {
	// Network: Network name, e.g. linkedin, facebook, twitter.
	Network *string `json:"network"`
}

// PeopleSearchProspeoInput is the request body for People Search - Prospeo (people_search.prospeo).
type PeopleSearchProspeoInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Company: Filter by company names or websites, e.g. {"names": {"include": ["Stripe"]}, "websites": {"include": ["stripe.com"]}}.
	Company map[string]any `json:"company,omitempty"`
	// CompanyAttributes: Filter by company characteristics, e.g. B2B, has pricing, has a free trial.
	CompanyAttributes map[string]any `json:"companyAttributes,omitempty"`
	// CompanyEmailProvider: Filter by the company's email MX provider.
	CompanyEmailProvider []string `json:"companyEmailProvider,omitempty"`
	// CompanyFounded: Filter by founding year range.
	CompanyFounded map[string]any `json:"companyFounded,omitempty"`
	// CompanyFunding: Filter by funding stage or amount raised.
	CompanyFunding map[string]any `json:"companyFunding,omitempty"`
	// CompanyHeadcountByDepartment: Filter by headcount within a department.
	CompanyHeadcountByDepartment []string `json:"companyHeadcountByDepartment,omitempty"`
	// CompanyHeadcountCustom: Filter by a custom employee count range.
	CompanyHeadcountCustom map[string]any `json:"companyHeadcountCustom,omitempty"`
	// CompanyHeadcountGrowth: Filter by headcount growth.
	CompanyHeadcountGrowth map[string]any `json:"companyHeadcountGrowth,omitempty"`
	// CompanyHeadcountRange: Filter by Prospeo's predefined employee count bands.
	CompanyHeadcountRange []string `json:"companyHeadcountRange,omitempty"`
	// CompanyIndustry: Filter by company industry.
	CompanyIndustry map[string]any `json:"companyIndustry,omitempty"`
	// CompanyJobPostingHiringFor: Filter by the roles the company is currently hiring for.
	CompanyJobPostingHiringFor []string `json:"companyJobPostingHiringFor,omitempty"`
	// CompanyJobPostingQuantity: Filter by how many roles the company has open.
	CompanyJobPostingQuantity map[string]any `json:"companyJobPostingQuantity,omitempty"`
	// CompanyKeywords: Filter by keywords found in company data.
	CompanyKeywords map[string]any `json:"companyKeywords,omitempty"`
	// CompanyLocationSearch: Filter by company headquarters location.
	CompanyLocationSearch map[string]any `json:"companyLocationSearch,omitempty"`
	// CompanyNaics: Filter by NAICS codes.
	CompanyNaics map[string]any `json:"companyNaics,omitempty"`
	// CompanyRevenue: Filter by revenue range.
	CompanyRevenue map[string]any `json:"companyRevenue,omitempty"`
	// CompanySics: Filter by SIC codes.
	CompanySics map[string]any `json:"companySics,omitempty"`
	// CompanyTechnology: Filter by technologies the company uses.
	CompanyTechnology map[string]any `json:"companyTechnology,omitempty"`
	// CompanyType: Filter by ownership type.
	CompanyType *string `json:"companyType,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// MaxPersonPerCompany: Cap how many people one company may contribute to the results.
	MaxPersonPerCompany *int64 `json:"maxPersonPerCompany,omitempty"`
	// Page: Page number, one-based. Prospeo returns 25 results per page and charges one flat price per page.
	Page *int64 `json:"page,omitempty"`
	// PersonContactDetails: Filter by which contact channels Prospeo holds for the person.
	PersonContactDetails map[string]any `json:"personContactDetails,omitempty"`
	// PersonDepartment: Filter by department.
	PersonDepartment map[string]any `json:"personDepartment,omitempty"`
	// PersonDuplicateControl: Duplicate-control settings exported from the Prospeo dashboard.
	PersonDuplicateControl map[string]any `json:"personDuplicateControl,omitempty"`
	// PersonJobTitle: Filter by job title, with exact, contains and boolean semantics, e.g. {"include": ["VP Sales"]}.
	PersonJobTitle map[string]any `json:"personJobTitle,omitempty"`
	// PersonLocationSearch: Filter by where the person is located.
	PersonLocationSearch map[string]any `json:"personLocationSearch,omitempty"`
	// PersonName: Filter by person name.
	PersonName map[string]any `json:"personName,omitempty"`
	// PersonNameOrJobTitle: Free-text search across person name and job title.
	PersonNameOrJobTitle *string `json:"personNameOrJobTitle,omitempty"`
	// PersonSeniority: Filter by seniority. Prospeo's own values are case sensitive: Founder/Owner, C-Suite, Partner, Vice President, Head, Director, Manager, Senior, Entry, Intern. Common aliases such as vp and founder are normalized before the call.
	PersonSeniority map[string]any `json:"personSeniority,omitempty"`
	// PersonTimeInCurrentCompany: Filter by time at the current company, as a numeric range.
	PersonTimeInCurrentCompany map[string]any `json:"personTimeInCurrentCompany,omitempty"`
	// PersonTimeInCurrentRole: Filter by time in the current role, as a numeric range.
	PersonTimeInCurrentRole map[string]any `json:"personTimeInCurrentRole,omitempty"`
	// PersonYearOfExperience: Filter by total years of experience, as a numeric range.
	PersonYearOfExperience map[string]any `json:"personYearOfExperience,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// PeopleSearchProspeoData is the data payload for People Search - Prospeo (people_search.prospeo).
type PeopleSearchProspeoData struct {
	// CurrentPage: Page number this response holds, one-based.
	CurrentPage *int64 `json:"currentPage,omitempty"`
	// People: Matching people, each with their current employer's firmographic record. Email addresses and mobile numbers come back masked; reveal them with Person Enrichment - Prospeo.
	People []PeopleSearchProspeoPeople `json:"people"`
	// PerPage: Results Prospeo returns per page. Prospeo fixes this at 25 and charges one flat price per page.
	PerPage *int64 `json:"perPage,omitempty"`
	// TotalCount: Results matching the filters across all pages.
	TotalCount *int64 `json:"totalCount,omitempty"`
	// TotalPages: Pages of results behind these filters.
	TotalPages *int64 `json:"totalPages,omitempty"`
}

// PeopleSearchProspeoPeople is a generated object type.
type PeopleSearchProspeoPeople struct {
	// Company: The person's current employer, with Prospeo's full firmographic record.
	Company *PeopleSearchProspeoPeopleCompany `json:"company,omitempty"`
	// Email: Work email address. Prospeo returns the address only once it is revealed; status says why it is absent otherwise.
	Email *PeopleSearchProspeoPeopleEmail `json:"email,omitempty"`
	// FirstName: First name.
	FirstName *string `json:"firstName,omitempty"`
	// FullName: Person's full name.
	FullName *string `json:"fullName"`
	// Headline: LinkedIn headline.
	Headline *string `json:"headline,omitempty"`
	// JobChangeDetectedUtc: UTC epoch timestamp in seconds (Unix time) Prospeo last detected a job change. Multiply by 1000 for a JS Date in milliseconds.
	JobChangeDetectedUtc *float64 `json:"jobChangeDetectedUtc,omitempty"`
	// JobHistory: Every role Prospeo holds for the person, most recent first.
	JobHistory []PeopleSearchProspeoPeopleJobHistory `json:"jobHistory,omitempty"`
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
	Location *PeopleSearchProspeoPeopleLocation `json:"location,omitempty"`
	// Mobile: Mobile phone number. Digits are masked until the number is revealed; send enrichMobile to reveal it.
	Mobile *PeopleSearchProspeoPeopleMobile `json:"mobile,omitempty"`
	// PersonID: Prospeo's own person identifier. Send it back as this SKU's personId input.
	PersonID *string `json:"personId,omitempty"`
	// Skills: Skills the person lists.
	Skills []string `json:"skills,omitempty"`
}

// PeopleSearchProspeoPeopleCompany is a generated object type.
//
// The person's current employer, with Prospeo's full firmographic record.
type PeopleSearchProspeoPeopleCompany struct {
	// Attributes: What Prospeo detects about how the company sells.
	Attributes *PeopleSearchProspeoPeopleCompanyAttributes `json:"attributes,omitempty"`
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
	EmailTech *PeopleSearchProspeoPeopleCompanyEmailTech `json:"emailTech,omitempty"`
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
	Funding *PeopleSearchProspeoPeopleCompanyFunding `json:"funding,omitempty"`
	// Image: Company logo URL.
	Image *string `json:"image,omitempty"`
	// Industry: Company industry.
	Industry *string `json:"industry,omitempty"`
	// InstagramURL: Company Instagram profile URL.
	InstagramURL *string `json:"instagramUrl,omitempty"`
	// JobPostings: Open roles Prospeo currently sees for the company.
	JobPostings *PeopleSearchProspeoPeopleCompanyJobPostings `json:"jobPostings,omitempty"`
	// Keywords: Keywords Prospeo assigns the company.
	Keywords []string `json:"keywords,omitempty"`
	// LinkedinID: Company LinkedIn numeric id.
	LinkedinID *string `json:"linkedinId,omitempty"`
	// LinkedinURL: Company LinkedIn page URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Location: Company headquarters.
	Location *PeopleSearchProspeoPeopleCompanyLocation `json:"location,omitempty"`
	// NaicsCodes: NAICS classification codes for the company.
	NaicsCodes []string `json:"naicsCodes,omitempty"`
	// Name: Company name.
	Name *string `json:"name,omitempty"`
	// OtherWebsites: Other domains the company owns.
	OtherWebsites []string `json:"otherWebsites,omitempty"`
	// PhoneHq: Headquarters switchboard number.
	PhoneHq *PeopleSearchProspeoPeopleCompanyPhoneHq `json:"phoneHq,omitempty"`
	// RevenueRange: Annual revenue band in USD.
	RevenueRange *PeopleSearchProspeoPeopleCompanyRevenueRange `json:"revenueRange,omitempty"`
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

// PeopleSearchProspeoPeopleCompanyAttributes is a generated object type.
//
// What Prospeo detects about how the company sells.
type PeopleSearchProspeoPeopleCompanyAttributes struct {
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

// PeopleSearchProspeoPeopleCompanyEmailTech is a generated object type.
//
// How the company's email is hosted.
type PeopleSearchProspeoPeopleCompanyEmailTech struct {
	// Domain: Domain the company's email addresses use.
	Domain *string `json:"domain,omitempty"`
	// MxProvider: Mail provider behind the domain's MX records.
	MxProvider *string `json:"mxProvider,omitempty"`
}

// PeopleSearchProspeoPeopleCompanyFunding is a generated object type.
//
// Funding history.
type PeopleSearchProspeoPeopleCompanyFunding struct {
	// Events: One entry per funding round.
	Events []PeopleSearchProspeoPeopleCompanyFundingEvent `json:"events,omitempty"`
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

// PeopleSearchProspeoPeopleCompanyFundingEvent is a generated object type.
type PeopleSearchProspeoPeopleCompanyFundingEvent struct {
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

// PeopleSearchProspeoPeopleCompanyJobPostings is a generated object type.
//
// Open roles Prospeo currently sees for the company.
type PeopleSearchProspeoPeopleCompanyJobPostings struct {
	// ActiveCount: Open roles currently posted.
	ActiveCount *int64 `json:"activeCount,omitempty"`
	// ActiveTitles: Titles of the open roles.
	ActiveTitles []string `json:"activeTitles,omitempty"`
}

// PeopleSearchProspeoPeopleCompanyLocation is a generated object type.
//
// Company headquarters.
type PeopleSearchProspeoPeopleCompanyLocation struct {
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

// PeopleSearchProspeoPeopleCompanyPhoneHq is a generated object type.
//
// Headquarters switchboard number.
type PeopleSearchProspeoPeopleCompanyPhoneHq struct {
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

// PeopleSearchProspeoPeopleCompanyRevenueRange is a generated object type.
//
// Annual revenue band in USD.
type PeopleSearchProspeoPeopleCompanyRevenueRange struct {
	// Max: Upper bound in USD.
	Max *float64 `json:"max,omitempty"`
	// Min: Lower bound in USD.
	Min *float64 `json:"min,omitempty"`
}

// PeopleSearchProspeoPeopleEmail is a generated object type.
//
// Work email address. Prospeo returns the address only once it is revealed; status says why it is absent otherwise.
type PeopleSearchProspeoPeopleEmail struct {
	// Email: The email address, when Prospeo revealed one.
	Email *string `json:"email,omitempty"`
	// MxProvider: Mail provider behind the address domain, e.g. Google.
	MxProvider *string `json:"mxProvider,omitempty"`
	// Revealed: True when the address below is the full value rather than a masked preview.
	Revealed *bool `json:"revealed,omitempty"`
	// Status: Prospeo's verdict for the address, e.g. VERIFIED or UNAVAILABLE.
	Status *string `json:"status,omitempty"`
}

// PeopleSearchProspeoPeopleJobHistory is a generated object type.
type PeopleSearchProspeoPeopleJobHistory struct {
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

// PeopleSearchProspeoPeopleLocation is a generated object type.
//
// Where the person is located.
type PeopleSearchProspeoPeopleLocation struct {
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

// PeopleSearchProspeoPeopleMobile is a generated object type.
//
// Mobile phone number. Digits are masked until the number is revealed; send enrichMobile to reveal it.
type PeopleSearchProspeoPeopleMobile struct {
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

// PeopleSearchQuickenrichInput is the request body for People Search - QuickEnrich (people_search.quickenrich).
//
// At least one filter is required: any include/exclude dimension, hasEmail, or hasPhone.
type PeopleSearchQuickenrichInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// City: Filter on city name.
	City *PeopleSearchQuickenrichInputCity `json:"city,omitempty"`
	// CompanyDomain: Filter on employer website domain.
	CompanyDomain *PeopleSearchQuickenrichInputCompanyDomain `json:"companyDomain,omitempty"`
	// CompanyName: Filter on employer name.
	CompanyName *PeopleSearchQuickenrichInputCompanyName `json:"companyName,omitempty"`
	// Country: Filter on ISO 3166-1 alpha-2 country code, e.g. "US".
	Country *PeopleSearchQuickenrichInputCountry `json:"country,omitempty"`
	// EmployeeCount: Filter on employer headcount band. These bands differ from the companyEmployeeCount string returned on a result.
	EmployeeCount *PeopleSearchQuickenrichInputEmployeeCount `json:"employeeCount,omitempty"`
	// HasEmail: Keep only people with a work email on file. The address itself is not returned here.
	HasEmail *bool `json:"hasEmail,omitempty"`
	// HasPhone: Keep only people with a phone on file. The number itself is not returned here.
	HasPhone *bool `json:"hasPhone,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Industry: Filter on the employer's LinkedIn industry label. Values must match the QuickEnrich industry vocabulary exactly, e.g. "IT Services and IT Consulting".
	Industry *PeopleSearchQuickenrichInputIndustry `json:"industry,omitempty"`
	// Limit: Maximum people to return on this page.
	Limit *int64 `json:"limit,omitempty"`
	// LinkedinBio: Filter on words found in the employer's LinkedIn bio.
	LinkedinBio *PeopleSearchQuickenrichInputLinkedinBio `json:"linkedinBio,omitempty"`
	// Locality: Filter on locality.
	Locality *PeopleSearchQuickenrichInputLocality `json:"locality,omitempty"`
	// Page: One-based result page.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Revenue: Filter on employer revenue band.
	Revenue *PeopleSearchQuickenrichInputRevenue `json:"revenue,omitempty"`
	// Services: Filter on the services the employer lists.
	Services *PeopleSearchQuickenrichInputServices `json:"services,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Title: Filter on job title.
	Title *PeopleSearchQuickenrichInputTitle `json:"title,omitempty"`
}

// PeopleSearchQuickenrichInputCity is a generated object type.
//
// Filter on city name.
type PeopleSearchQuickenrichInputCity struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputCompanyDomain is a generated object type.
//
// Filter on employer website domain.
type PeopleSearchQuickenrichInputCompanyDomain struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputCompanyName is a generated object type.
//
// Filter on employer name.
type PeopleSearchQuickenrichInputCompanyName struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputCountry is a generated object type.
//
// Filter on ISO 3166-1 alpha-2 country code, e.g. "US".
type PeopleSearchQuickenrichInputCountry struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputEmployeeCount is a generated object type.
//
// Filter on employer headcount band. These bands differ from the companyEmployeeCount string returned on a result.
type PeopleSearchQuickenrichInputEmployeeCount struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputIndustry is a generated object type.
//
// Filter on the employer's LinkedIn industry label. Values must match the QuickEnrich industry vocabulary exactly, e.g. "IT Services and IT Consulting".
type PeopleSearchQuickenrichInputIndustry struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputLinkedinBio is a generated object type.
//
// Filter on words found in the employer's LinkedIn bio.
type PeopleSearchQuickenrichInputLinkedinBio struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputLocality is a generated object type.
//
// Filter on locality.
type PeopleSearchQuickenrichInputLocality struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputRevenue is a generated object type.
//
// Filter on employer revenue band.
type PeopleSearchQuickenrichInputRevenue struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputServices is a generated object type.
//
// Filter on the services the employer lists.
type PeopleSearchQuickenrichInputServices struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichInputTitle is a generated object type.
//
// Filter on job title.
type PeopleSearchQuickenrichInputTitle struct {
	// Exclude: Reject any of these values.
	Exclude []string `json:"exclude,omitempty"`
	// Include: Match any of these values.
	Include []string `json:"include,omitempty"`
}

// PeopleSearchQuickenrichData is the data payload for People Search - QuickEnrich (people_search.quickenrich).
type PeopleSearchQuickenrichData struct {
	// HasMore: Whether the upstream reports further pages beyond this one.
	HasMore bool `json:"hasMore"`
	// Page: One-based page this response covers.
	Page int64 `json:"page"`
	// PageSize: Records per page upstream applied.
	PageSize int64 `json:"pageSize"`
	// People: People on this page.
	People []PeopleSearchQuickenrichPeople `json:"people"`
	// Total: Total records matching the request.
	Total int64 `json:"total"`
	// TotalPages: Total pages available.
	TotalPages int64 `json:"totalPages"`
}

// PeopleSearchQuickenrichPeople is a generated object type.
type PeopleSearchQuickenrichPeople struct {
	// Address: Street address on the employer record.
	Address *string `json:"address,omitempty"`
	// AddressLine2: Second address line on the employer record.
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// City: City on the employer record.
	City *string `json:"city,omitempty"`
	// CompanyDomain: Employer website domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyEmail: Public address published on the employer home page.
	CompanyEmail *string `json:"companyEmail,omitempty"`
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
	// EmailDomain: Domain the work email resolves to.
	EmailDomain *string `json:"emailDomain,omitempty"`
	// EmpID: QuickEnrich's stable record id for this person, for de-duplicating across pages.
	EmpID *string `json:"empId,omitempty"`
	// FirstName: Person's first name.
	FirstName *string `json:"firstName"`
	// HasEmail: Whether a work email is held for this person. The address itself is masked on this SKU.
	HasEmail *bool `json:"hasEmail"`
	// HasLinkedin: Whether a LinkedIn profile is held for this person.
	HasLinkedin *bool `json:"hasLinkedin"`
	// HasPhone: Whether a phone is held for this person. The number itself is masked on this SKU.
	HasPhone *bool `json:"hasPhone"`
	// LastName: Person's last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: Person's LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Locality: Locality on the employer record.
	Locality *string `json:"locality,omitempty"`
	// PostalCode: Postal code on the employer record.
	PostalCode *string `json:"postalCode,omitempty"`
	// Region: State or region code on the employer record.
	Region *string `json:"region,omitempty"`
	// Title: Person's job title.
	Title *string `json:"title,omitempty"`
}

// PeopleSearchQuickenrichCompanyInput is the request body for People Search - QuickEnrich Company Contacts (people_search.quickenrich_company).
type PeopleSearchQuickenrichCompanyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Company website domain, normalized upstream (example.com or https://example.com both work).
	CompanyDomain string `json:"companyDomain"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Page: One-based result page. Each page holds up to 20 people. Charged per person returned; a page with no people is free.
	Page *int64 `json:"page,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Title: One job title, or several comma-separated, e.g. "CEO, CFO".
	Title *string `json:"title,omitempty"`
}

// PeopleSearchQuickenrichCompanyData is the data payload for People Search - QuickEnrich Company Contacts (people_search.quickenrich_company).
type PeopleSearchQuickenrichCompanyData struct {
	// Page: One-based page this response covers.
	Page int64 `json:"page"`
	// PageSize: Records per page upstream applied.
	PageSize int64 `json:"pageSize"`
	// People: People on this page.
	People []PeopleSearchQuickenrichCompanyPeople `json:"people"`
	// Total: Total records matching the request.
	Total int64 `json:"total"`
	// TotalPages: Total pages available.
	TotalPages int64 `json:"totalPages"`
}

// PeopleSearchQuickenrichCompanyPeople is a generated object type.
type PeopleSearchQuickenrichCompanyPeople struct {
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

// PeopleSearchNamespace exposes typed methods for the peopleSearch platform.
type PeopleSearchNamespace struct {
	client *Client
}

// AiArk calls People Search - AI Ark (slug "people_search.ai_ark").
//
// Search professional profiles with account, contact, and saved-list filters.
func (n *PeopleSearchNamespace) AiArk(ctx context.Context, input PeopleSearchAiArkInput, opts ...RequestOption) (*RunResult[PeopleSearchAiArkData], error) {
	return runTyped[PeopleSearchAiArkData](ctx, n.client, "people_search.ai_ark", input, opts...)
}

// Aviato calls People Search - Aviato (slug "people_search.aviato").
//
// Search Aviato's people database by name, current title, current employer and location, up to 100 people per page for one flat price. Each row carries the current role and employer; enrich a row with Person Enrichment - Aviato.
func (n *PeopleSearchNamespace) Aviato(ctx context.Context, input PeopleSearchAviatoInput, opts ...RequestOption) (*RunResult[PeopleSearchAviatoData], error) {
	return runTyped[PeopleSearchAviatoData](ctx, n.client, "people_search.aviato", input, opts...)
}

// AviatoCompanyEmployees calls Company Employees - Aviato (slug "people_search.aviato_company_employees").
//
// List the current and former employees of one company, 100 per page, with name, LinkedIn profile, title, department and start and end dates, from a domain, a LinkedIn company URL, or an Aviato company id.
func (n *PeopleSearchNamespace) AviatoCompanyEmployees(ctx context.Context, input PeopleSearchAviatoCompanyEmployeesInput, opts ...RequestOption) (*RunResult[PeopleSearchAviatoCompanyEmployeesData], error) {
	return runTyped[PeopleSearchAviatoCompanyEmployeesData](ctx, n.client, "people_search.aviato_company_employees", input, opts...)
}

// Crustdata calls People Search - Crustdata (slug "people_search.crustdata").
//
// Find up to 100 professional profiles by company domain and title keywords.
func (n *PeopleSearchNamespace) Crustdata(ctx context.Context, input PeopleSearchCrustdataInput, opts ...RequestOption) (*RunResult[PeopleSearchCrustdataData], error) {
	return runTyped[PeopleSearchCrustdataData](ctx, n.client, "people_search.crustdata", input, opts...)
}

// CrustdataV3 calls People Search - Crustdata v3 (legacy) (slug "people_search.crustdata_v3").
//
// Find up to 100 professional profiles by company domain and title keywords.
func (n *PeopleSearchNamespace) CrustdataV3(ctx context.Context, input PeopleSearchCrustdataV3Input, opts ...RequestOption) (*RunResult[PeopleSearchCrustdataV3Data], error) {
	return runTyped[PeopleSearchCrustdataV3Data](ctx, n.client, "people_search.crustdata_v3", input, opts...)
}

// Fullenrich calls People Search - FullEnrich (slug "people_search.fullenrich").
//
// Prospect FullEnrich's person database by title, seniority, function, skill, language and location, plus any current or past employer firmographic. Every row carries the person's employer record. Billed per person returned.
func (n *PeopleSearchNamespace) Fullenrich(ctx context.Context, input PeopleSearchFullenrichInput, opts ...RequestOption) (*RunResult[PeopleSearchFullenrichData], error) {
	return runTyped[PeopleSearchFullenrichData](ctx, n.client, "people_search.fullenrich", input, opts...)
}

// IterFullenrich iterates items across pages for People Search - FullEnrich (slug "people_search.fullenrich").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// Prospect FullEnrich's person database by title, seniority, function, skill, language and location, plus any current or past employer firmographic. Every row carries the person's employer record. Billed per person returned.
func (n *PeopleSearchNamespace) IterFullenrich(ctx context.Context, input PeopleSearchFullenrichInput, opts ...RequestOption) *Paginator[PeopleSearchFullenrichPeople, PeopleSearchFullenrichData] {
	return newPaginator[PeopleSearchFullenrichPeople, PeopleSearchFullenrichData](n.client, "people_search.fullenrich", input, "people", "nextCursor", opts...)
}

// Lusha calls People Search - Lusha (slug "people_search.lusha").
//
// Prospect Lusha's contact database by department, seniority, job title, location, company size, industry and technology. One flat price per page; reveal a contact's email and phone with Person Enrichment - Lusha.
func (n *PeopleSearchNamespace) Lusha(ctx context.Context, input PeopleSearchLushaInput, opts ...RequestOption) (*RunResult[PeopleSearchLushaData], error) {
	return runTyped[PeopleSearchLushaData](ctx, n.client, "people_search.lusha", input, opts...)
}

// Peopledatalabs calls People Search - People Data Labs (slug "people_search.peopledatalabs").
//
// Search People Data Labs' person dataset with SQL or an Elasticsearch query. Results carry the professional and firmographic record plus availability flags for contact data; pull the actual email and phone with Person Enrichment - People Data Labs. Billed per profile returned.
func (n *PeopleSearchNamespace) Peopledatalabs(ctx context.Context, input PeopleSearchPeopledatalabsInput, opts ...RequestOption) (*RunResult[PeopleSearchPeopledatalabsData], error) {
	return runTyped[PeopleSearchPeopledatalabsData](ctx, n.client, "people_search.peopledatalabs", input, opts...)
}

// Prospeo calls People Search - Prospeo (slug "people_search.prospeo").
//
// Prospect Prospeo's contact database by job title, department, seniority, experience, location and any company firmographic. One flat price per page of 25.
func (n *PeopleSearchNamespace) Prospeo(ctx context.Context, input PeopleSearchProspeoInput, opts ...RequestOption) (*RunResult[PeopleSearchProspeoData], error) {
	return runTyped[PeopleSearchProspeoData](ctx, n.client, "people_search.prospeo", input, opts...)
}

// Quickenrich calls People Search - QuickEnrich (slug "people_search.quickenrich").
//
// Build a prospect list by title, industry, headcount, revenue, or location, and see which people have a work email or phone on file before you pay to reveal one. Contact values themselves are masked here; use Person Enrichment or the QuickEnrich company contacts search to resolve them.
func (n *PeopleSearchNamespace) Quickenrich(ctx context.Context, input PeopleSearchQuickenrichInput, opts ...RequestOption) (*RunResult[PeopleSearchQuickenrichData], error) {
	return runTyped[PeopleSearchQuickenrichData](ctx, n.client, "people_search.quickenrich", input, opts...)
}

// QuickenrichCompany calls People Search - QuickEnrich Company Contacts (slug "people_search.quickenrich_company").
//
// Find people at a company by domain: contacts with work emails and direct phone numbers where known, up to 20 per page. Coverage is strongest for small and local businesses.
func (n *PeopleSearchNamespace) QuickenrichCompany(ctx context.Context, input PeopleSearchQuickenrichCompanyInput, opts ...RequestOption) (*RunResult[PeopleSearchQuickenrichCompanyData], error) {
	return runTyped[PeopleSearchQuickenrichCompanyData](ctx, n.client, "people_search.quickenrich_company", input, opts...)
}
