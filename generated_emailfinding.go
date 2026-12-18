// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// EmailFindingDropleadsInput is the request body for Email Finding - DropLeads (email_finding.dropleads).
type EmailFindingDropleadsInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Company domain without a path.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyName: Company name when the domain is unavailable.
	CompanyName *string `json:"companyName,omitempty"`
	// FirstName: Person's first name.
	FirstName string `json:"firstName"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Person's last name.
	LastName string `json:"lastName"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailFindingDropleadsData is the data payload for Email Finding - DropLeads (email_finding.dropleads).
type EmailFindingDropleadsData struct {
	// CompanyDomain: Matched company domain.
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// CompanyName: Matched company name.
	CompanyName *string `json:"companyName,omitempty"`
	// CompanySize: Company size when available.
	CompanySize any `json:"companySize,omitempty"`
	// Email: Matched email address.
	Email *string `json:"email"`
	// FirstName: Matched first name.
	FirstName *string `json:"firstName,omitempty"`
	// Industry: Company industry when available.
	Industry *string `json:"industry,omitempty"`
	// LastName: Matched last name.
	LastName *string `json:"lastName,omitempty"`
	// MxProvider: Detected mail provider.
	MxProvider *string `json:"mxProvider,omitempty"`
	// MxRecord: Selected mail exchange record.
	MxRecord *string `json:"mxRecord,omitempty"`
	// Status: Source validation status for the matched email.
	Status *string `json:"status"`
}

// EmailFindingHunterCountInput is the request body for Email Finding - Hunter Email Count (email_finding.hunter_count).
type EmailFindingHunterCountInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: Company domain without a scheme or path, e.g. stripe.com.
	Domain string `json:"domain"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Type: Count only personal mailboxes belonging to a named person, or only generic ones such as info@ and support@.
	Type *string `json:"type,omitempty"`
}

// EmailFindingHunterCountData is the data payload for Email Finding - Hunter Email Count (email_finding.hunter_count).
type EmailFindingHunterCountData struct {
	// DepartmentCounts: Contacts per department.
	DepartmentCounts *EmailFindingHunterCountDataDepartmentCounts `json:"departmentCounts,omitempty"`
	// Domain: The company domain the counts describe.
	Domain *string `json:"domain"`
	// GenericEmails: Contacts that are a shared inbox such as info@ or support@.
	GenericEmails *int64 `json:"genericEmails,omitempty"`
	// PersonalEmails: Contacts that are a named person's mailbox.
	PersonalEmails *int64 `json:"personalEmails,omitempty"`
	// SeniorityCounts: Contacts per seniority level.
	SeniorityCounts *EmailFindingHunterCountDataSeniorityCounts `json:"seniorityCounts,omitempty"`
	// Total: Contacts known for the domain.
	Total *int64 `json:"total"`
	// Type: Mailbox type the counts are limited to when the request filtered by type: personal or generic. Absent when the counts cover both.
	Type *string `json:"type,omitempty"`
}

// EmailFindingHunterCountDataDepartmentCounts is a generated object type.
//
// Contacts per department.
type EmailFindingHunterCountDataDepartmentCounts struct {
	// Administrative: Contacts in the administrative department.
	Administrative *int64 `json:"administrative,omitempty"`
	// Communication: Contacts in the communication department.
	Communication *int64 `json:"communication,omitempty"`
	// Consulting: Contacts in the consulting department.
	Consulting *int64 `json:"consulting,omitempty"`
	// Design: Contacts in the design department.
	Design *int64 `json:"design,omitempty"`
	// Education: Contacts in the education department.
	Education *int64 `json:"education,omitempty"`
	// Executive: Contacts in the executive department.
	Executive *int64 `json:"executive,omitempty"`
	// Finance: Contacts in the finance department.
	Finance *int64 `json:"finance,omitempty"`
	// Health: Contacts in the health department.
	Health *int64 `json:"health,omitempty"`
	// Hr: Contacts in the HR department.
	Hr *int64 `json:"hr,omitempty"`
	// It: Contacts in the IT department.
	It *int64 `json:"it,omitempty"`
	// Legal: Contacts in the legal department.
	Legal *int64 `json:"legal,omitempty"`
	// Management: Contacts in the management department.
	Management *int64 `json:"management,omitempty"`
	// Marketing: Contacts in the marketing department.
	Marketing *int64 `json:"marketing,omitempty"`
	// Operation: Contacts Hunter files under its separate operation department.
	Operation *int64 `json:"operation,omitempty"`
	// Operations: Contacts in the operations department.
	Operations *int64 `json:"operations,omitempty"`
	// Procurement: Contacts in the procurement department.
	Procurement *int64 `json:"procurement,omitempty"`
	// Product: Contacts in the product department.
	Product *int64 `json:"product,omitempty"`
	// Research: Contacts in the research department.
	Research *int64 `json:"research,omitempty"`
	// Sales: Contacts in the sales department.
	Sales *int64 `json:"sales,omitempty"`
	// Support: Contacts in the support department.
	Support *int64 `json:"support,omitempty"`
}

// EmailFindingHunterCountDataSeniorityCounts is a generated object type.
//
// Contacts per seniority level.
type EmailFindingHunterCountDataSeniorityCounts struct {
	// Executive: Contacts at executive level.
	Executive *int64 `json:"executive,omitempty"`
	// Junior: Contacts at junior level.
	Junior *int64 `json:"junior,omitempty"`
	// Senior: Contacts at senior level.
	Senior *int64 `json:"senior,omitempty"`
}

// EmailFindingHunterDomainInput is the request body for Email Finding - Hunter Domain Search (email_finding.hunter_domain).
type EmailFindingHunterDomainInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Department: Restrict to one department.
	Department *string `json:"department,omitempty"`
	// Domain: Company domain without a scheme or path, e.g. stripe.com.
	Domain string `json:"domain"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// JobTitle: One job-title keyword to match, e.g. editor. A single keyword only: a comma-separated list is not supported and only its last entry would apply.
	JobTitle *string `json:"jobTitle,omitempty"`
	// Limit: Maximum contacts to return in this response. Every returned contact is billed, so this is the cost control.
	Limit *int64 `json:"limit,omitempty"`
	// Offset: Number of contacts to skip before this page begins.
	Offset *int64 `json:"offset,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequiredField: Only return contacts that carry this field.
	RequiredField *string `json:"requiredField,omitempty"`
	// Seniority: Restrict to one seniority level.
	Seniority *string `json:"seniority,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// Type: Restrict to personal mailboxes belonging to a named person, or to generic ones such as info@ and support@.
	Type *string `json:"type,omitempty"`
}

// EmailFindingHunterDomainData is the data payload for Email Finding - Hunter Domain Search (email_finding.hunter_domain).
type EmailFindingHunterDomainData struct {
	// AcceptAll: True when the mail server accepts any address at this domain, so an address cannot be verified by delivery.
	AcceptAll *bool `json:"acceptAll,omitempty"`
	// Disposable: True when the domain belongs to a disposable-email service.
	Disposable *bool `json:"disposable,omitempty"`
	// Domain: The company domain the contacts belong to.
	Domain string `json:"domain"`
	// EmailPattern: Address pattern the company uses, e.g. {first}{last}.
	EmailPattern *string `json:"emailPattern,omitempty"`
	// Emails: Contacts returned by this page, one per billed result.
	Emails []EmailFindingHunterDomainEmail `json:"emails"`
	// LinkedDomains: Other domains Hunter has linked to this company. Deliberately untyped: the field is empty in every response we have captured, so the value passes through without a shape guarantee.
	LinkedDomains any `json:"linkedDomains,omitempty"`
	// Organization: Company name registered against the domain.
	Organization *string `json:"organization,omitempty"`
	// TotalCount: Contacts matching the filters across the whole domain, of which this response returns at most limit.
	TotalCount int64 `json:"totalCount"`
	// Webmail: True when the domain is a webmail provider rather than a company.
	Webmail *bool `json:"webmail,omitempty"`
}

// EmailFindingHunterDomainEmail is a generated object type.
type EmailFindingHunterDomainEmail struct {
	// Confidence: Upstream confidence in the address, 0 to 100.
	Confidence *int64 `json:"confidence,omitempty"`
	// DecisionMaker: True when the contact is judged a decision maker.
	DecisionMaker *bool `json:"decisionMaker,omitempty"`
	// Department: Department the contact works in.
	Department *string `json:"department,omitempty"`
	// Email: The work email address.
	Email *string `json:"email"`
	// FirstName: Contact's first name.
	FirstName *string `json:"firstName,omitempty"`
	// LastName: Contact's last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: Contact's LinkedIn profile URL.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// Phone: Contact's phone number.
	Phone *string `json:"phone,omitempty"`
	// Position: Contact's job title.
	Position *string `json:"position,omitempty"`
	// PositionRaw: Contact's job title exactly as written on the source page, before it was cleaned up.
	PositionRaw *string `json:"positionRaw,omitempty"`
	// Seniority: Seniority level: junior, senior or executive.
	Seniority *string `json:"seniority,omitempty"`
	// SourceType: How the address was obtained: found when it was seen on a public page, generated when it was inferred from the company's address pattern.
	SourceType *string `json:"sourceType,omitempty"`
	// Sources: Public pages the address was found on.
	Sources []EmailFindingHunterDomainEmailSource `json:"sources,omitempty"`
	// Twitter: Contact's Twitter/X handle or profile URL, exactly as the source recorded it.
	Twitter *string `json:"twitter,omitempty"`
	// Type: personal for a named person's mailbox, generic for a shared inbox.
	Type *string `json:"type,omitempty"`
	// VerificationStatus: Deliverability verdict recorded for the address.
	VerificationStatus *string `json:"verificationStatus,omitempty"`
	// VerifiedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	VerifiedUtc *float64 `json:"verifiedUtc,omitempty"`
}

// EmailFindingHunterDomainEmailSource is a generated object type.
type EmailFindingHunterDomainEmailSource struct {
	// Domain: Domain of the page the address was found on.
	Domain *string `json:"domain"`
	// ExtractedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	ExtractedUtc *float64 `json:"extractedUtc,omitempty"`
	// LastSeenUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LastSeenUtc *float64 `json:"lastSeenUtc,omitempty"`
	// StillOnPage: True when the address was still present at the last check.
	StillOnPage *bool `json:"stillOnPage,omitempty"`
	// URL: URL of the page the address was found on.
	URL *string `json:"url,omitempty"`
}

// EmailFindingIcypeasInput is the request body for Email Finding - Icypeas (email_finding.icypeas).
type EmailFindingIcypeasInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks  *bool   `json:"allowFallbacks,omitempty"`
	DomainOrCompany string  `json:"domainOrCompany"`
	Firstname       *string `json:"firstname,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	Lastname      *string  `json:"lastname,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailFindingIcypeasData is the data payload for Email Finding - Icypeas (email_finding.icypeas).
type EmailFindingIcypeasData struct {
	// Certainty: Confidence label for the best matching address, e.g. ultra_sure.
	Certainty *string `json:"certainty,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Email: Best matching email address.
	Email *string `json:"email"`
	// Emails: Every candidate address found for the person, best first. The top-level email is the first entry.
	Emails []EmailFindingIcypeasEmail `json:"emails,omitempty"`
	// Firstname: Matched first name.
	Firstname *string `json:"firstname,omitempty"`
	// Fullname: Matched full name.
	Fullname *string `json:"fullname,omitempty"`
	// Gender: Gender recorded for the matched person. Absent when the source does not know it.
	Gender *string `json:"gender,omitempty"`
	// Lastname: Matched last name.
	Lastname *string `json:"lastname,omitempty"`
	// LinkedinURL: LinkedIn profile URL for the matched person, when the source has one.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// ModifiedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	ModifiedUtc *float64 `json:"modifiedUtc,omitempty"`
	// MxProvider: Mail provider behind the domain, e.g. google.
	MxProvider *string `json:"mxProvider,omitempty"`
	// MxRecords: Mail exchange records for the domain.
	MxRecords []string `json:"mxRecords,omitempty"`
	// Phones: Phone numbers Icypeas returned alongside the address. Deliberately untyped: the field is empty in every response we have captured, so the value passes through without a shape guarantee.
	Phones any `json:"phones,omitempty"`
	// SaasServices: SaaS services Icypeas associates with the person. Deliberately untyped: the field is empty in every response we have captured, so the value passes through without a shape guarantee.
	SaasServices any `json:"saasServices,omitempty"`
	// ScanID: Icypeas' identifier for the search that produced this result.
	ScanID *string `json:"scanId,omitempty"`
	// ScanName: Icypeas' internal label for the kind of search that ran, e.g. __icypeas__individual.
	ScanName *string `json:"scanName,omitempty"`
	// ScanOrder: Position of this result inside the Icypeas search batch. It is 0 for the single-person search this SKU runs.
	ScanOrder *int64 `json:"scanOrder,omitempty"`
	// ScanStatus: Icypeas' terminal status for the search, FOUND or NOT_FOUND. It duplicates the envelope's found flag.
	ScanStatus *string `json:"scanStatus,omitempty"`
	// ScanUser: Icypeas account that ran the search.
	ScanUser *string `json:"scanUser,omitempty"`
}

// EmailFindingIcypeasEmail is a generated object type.
type EmailFindingIcypeasEmail struct {
	// Certainty: Confidence label for this address, e.g. ultra_sure.
	Certainty *string `json:"certainty,omitempty"`
	// Email: Candidate email address.
	Email *string `json:"email,omitempty"`
	// MxProvider: Mail provider behind this address's domain.
	MxProvider *string `json:"mxProvider,omitempty"`
	// MxRecords: Mail exchange records for this address's domain.
	MxRecords []string `json:"mxRecords,omitempty"`
}

// EmailFindingQuickenrichInput is the request body for Email Finding - QuickEnrich (email_finding.quickenrich).
type EmailFindingQuickenrichInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// CompanyDomain: Company website domain, normalized upstream (example.com or https://example.com both work).
	CompanyDomain *string `json:"companyDomain,omitempty"`
	// FirstName: Person's first name.
	FirstName *string `json:"firstName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Person's last name.
	LastName *string `json:"lastName,omitempty"`
	// LinkedinURL: LinkedIn profile URL. Provide this, or companyDomain with firstName and lastName.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailFindingQuickenrichData is the data payload for Email Finding - QuickEnrich (email_finding.quickenrich).
type EmailFindingQuickenrichData struct {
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
	Email *string `json:"email"`
	// EmailDomain: Domain the work email resolves to.
	EmailDomain *string `json:"emailDomain,omitempty"`
	// EmailVerifiedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EmailVerifiedUtc *float64 `json:"emailVerifiedUtc,omitempty"`
	// FirstName: Person's first name.
	FirstName *string `json:"firstName,omitempty"`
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

// EmailFindingZerobounceInput is the request body for Email Finding - ZeroBounce (email_finding.zerobounce).
type EmailFindingZerobounceInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: Company domain to search, e.g. hubspot.com.
	Domain string `json:"domain"`
	// FirstName: First name of the person to find.
	FirstName *string `json:"firstName,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// LastName: Last name of the person to find.
	LastName *string `json:"lastName,omitempty"`
	// MiddleName: Middle name, when the company's address format uses one.
	MiddleName *string `json:"middleName,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailFindingZerobounceData is the data payload for Email Finding - ZeroBounce (email_finding.zerobounce).
type EmailFindingZerobounceData struct {
	// CompanyName: Company ZeroBounce associates with the domain.
	CompanyName *string `json:"companyName,omitempty"`
	// Confidence: ZeroBounce's confidence in the address: high, medium, low or undetermined.
	Confidence *string `json:"confidence,omitempty"`
	// DidYouMean: Corrected domain when ZeroBounce spots a likely typo.
	DidYouMean *string `json:"didYouMean,omitempty"`
	// Domain: Domain the address belongs to.
	Domain *string `json:"domain,omitempty"`
	// Email: The email address ZeroBounce found.
	Email *string `json:"email"`
	// FailureReason: Why ZeroBounce could not answer with more confidence.
	FailureReason *string `json:"failureReason,omitempty"`
}

// EmailFindingZerobounceDomainInput is the request body for Email Pattern - ZeroBounce (email_finding.zerobounce_domain).
type EmailFindingZerobounceDomainInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Domain: Company domain to inspect, e.g. hubspot.com.
	Domain string `json:"domain"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailFindingZerobounceDomainData is the data payload for Email Pattern - ZeroBounce (email_finding.zerobounce_domain).
type EmailFindingZerobounceDomainData struct {
	// CompanyName: Company ZeroBounce associates with the domain.
	CompanyName *string `json:"companyName,omitempty"`
	// Confidence: Confidence in that format: high, medium or low.
	Confidence *string `json:"confidence,omitempty"`
	// DidYouMean: Corrected domain when ZeroBounce spots a likely typo.
	DidYouMean *string `json:"didYouMean,omitempty"`
	// Domain: The domain that was inspected.
	Domain *string `json:"domain"`
	// FailureReason: Why ZeroBounce could not answer with more confidence.
	FailureReason *string `json:"failureReason,omitempty"`
	// Format: The address format ZeroBounce is most confident the domain uses, e.g. first.last or flast.
	Format *string `json:"format"`
	// OtherFormats: Every other address format ZeroBounce has seen on this domain, most confident first.
	OtherFormats []EmailFindingZerobounceDomainOtherFormat `json:"otherFormats,omitempty"`
}

// EmailFindingZerobounceDomainOtherFormat is a generated object type.
type EmailFindingZerobounceDomainOtherFormat struct {
	// Confidence: Confidence in that format: high, medium or low.
	Confidence *string `json:"confidence,omitempty"`
	// Format: Address format, e.g. last.first.
	Format *string `json:"format"`
}

// EmailFindingNamespace exposes typed methods for the emailFinding platform.
type EmailFindingNamespace struct {
	client *Client
}

// Dropleads calls Email Finding - DropLeads (slug "email_finding.dropleads").
//
// Find a professional email from a person's name and company domain or company name.
func (n *EmailFindingNamespace) Dropleads(ctx context.Context, input EmailFindingDropleadsInput, opts ...RequestOption) (*RunResult[EmailFindingDropleadsData], error) {
	return runTyped[EmailFindingDropleadsData](ctx, n.client, "email_finding.dropleads", input, opts...)
}

// HunterCount calls Email Finding - Hunter Email Count (slug "email_finding.hunter_count").
//
// Count how many contacts a company domain has, split by personal and generic mailboxes and broken down by department and seniority. Scope a domain cheaply before paying per contact.
func (n *EmailFindingNamespace) HunterCount(ctx context.Context, input EmailFindingHunterCountInput, opts ...RequestOption) (*RunResult[EmailFindingHunterCountData], error) {
	return runTyped[EmailFindingHunterCountData](ctx, n.client, "email_finding.hunter_count", input, opts...)
}

// HunterDomain calls Email Finding - Hunter Domain Search (slug "email_finding.hunter_domain").
//
// Find named contacts and their work email addresses at a company domain, filtered by job title, seniority or department. Priced per returned contact, so limit is the cost control.
func (n *EmailFindingNamespace) HunterDomain(ctx context.Context, input EmailFindingHunterDomainInput, opts ...RequestOption) (*RunResult[EmailFindingHunterDomainData], error) {
	return runTyped[EmailFindingHunterDomainData](ctx, n.client, "email_finding.hunter_domain", input, opts...)
}

// Icypeas calls Email Finding - Icypeas (slug "email_finding.icypeas").
//
// Find a professional email from a person and company through the durable Request lifecycle.
func (n *EmailFindingNamespace) Icypeas(ctx context.Context, input EmailFindingIcypeasInput, opts ...RequestOption) (*RunResult[EmailFindingIcypeasData], error) {
	return runTyped[EmailFindingIcypeasData](ctx, n.client, "email_finding.icypeas", input, opts...)
}

// Quickenrich calls Email Finding - QuickEnrich (slug "email_finding.quickenrich").
//
// Find a person's work email from their name and company domain, or from a LinkedIn profile URL. Coverage is strongest for small and local businesses and thin for large technology employers.
func (n *EmailFindingNamespace) Quickenrich(ctx context.Context, input EmailFindingQuickenrichInput, opts ...RequestOption) (*RunResult[EmailFindingQuickenrichData], error) {
	return runTyped[EmailFindingQuickenrichData](ctx, n.client, "email_finding.quickenrich", input, opts...)
}

// Zerobounce calls Email Finding - ZeroBounce (slug "email_finding.zerobounce").
//
// Find a person's work email at a company domain from their name, with ZeroBounce's confidence in the guess.
func (n *EmailFindingNamespace) Zerobounce(ctx context.Context, input EmailFindingZerobounceInput, opts ...RequestOption) (*RunResult[EmailFindingZerobounceData], error) {
	return runTyped[EmailFindingZerobounceData](ctx, n.client, "email_finding.zerobounce", input, opts...)
}

// ZerobounceDomain calls Email Pattern - ZeroBounce (slug "email_finding.zerobounce_domain").
//
// Read the email address format a company domain uses, with every alternative format ZeroBounce has seen and how confident it is in each. Use it to build addresses for a whole account at once.
func (n *EmailFindingNamespace) ZerobounceDomain(ctx context.Context, input EmailFindingZerobounceDomainInput, opts ...RequestOption) (*RunResult[EmailFindingZerobounceDomainData], error) {
	return runTyped[EmailFindingZerobounceDomainData](ctx, n.client, "email_finding.zerobounce_domain", input, opts...)
}
