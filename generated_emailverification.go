// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// EmailVerificationAllegrowInput is the request body for Email Verification - Allegrow (email_verification.allegrow).
type EmailVerificationAllegrowInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: Email address to validate.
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

// EmailVerificationAllegrowData is the data payload for Email Verification - Allegrow (email_verification.allegrow).
type EmailVerificationAllegrowData struct {
	// AllegrowStatus: The Allegrow dataset's own verdict field, returned verbatim as the source spells it (safe in the captured response). It duplicates status in the same response and is not remapped into the good/risky/bad vocabulary email.verify uses.
	AllegrowStatus *string `json:"allegrowStatus,omitempty"`
	// Domain: Email domain.
	Domain *string `json:"domain,omitempty"`
	// Email: Validated email address.
	Email *string `json:"email"`
	// IsCatchAll: Whether the domain accepts mail for arbitrary recipients.
	IsCatchAll *bool `json:"isCatchAll,omitempty"`
	// IsRoleAccount: Whether the mailbox appears to be a role account.
	IsRoleAccount *bool `json:"isRoleAccount,omitempty"`
	// MxProvider: Detected mail provider.
	MxProvider *string `json:"mxProvider,omitempty"`
	// MxRecords: MX record hosts published by the email domain.
	MxRecords []string `json:"mxRecords,omitempty"`
	// ProviderRequestID: The source's own identifier for this validation, surfaced so a result can be traced back to the record the source created.
	ProviderRequestID *string `json:"providerRequestId,omitempty"`
	// Status: Deliverability verdict; negative verdicts are successful billable results.
	Status *string `json:"status"`
	// SubStatus: More specific validation result when available.
	SubStatus *string `json:"subStatus,omitempty"`
	// ValidatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	ValidatedUtc *float64 `json:"validatedUtc,omitempty"`
}

// EmailVerificationBouncebanInput is the request body for Email Verification - BounceBan (email_verification.bounceban).
type EmailVerificationBouncebanInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks        *bool  `json:"allowFallbacks,omitempty"`
	DisableCatchallVerify *bool  `json:"disableCatchallVerify,omitempty"`
	Email                 string `json:"email"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	Mode          *string  `json:"mode,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailVerificationBouncebanData is the data payload for Email Verification - BounceBan (email_verification.bounceban).
type EmailVerificationBouncebanData struct {
	Email        *string  `json:"email"`
	IsCatchAll   *bool    `json:"isCatchAll,omitempty"`
	IsDisposable *bool    `json:"isDisposable,omitempty"`
	IsFree       *bool    `json:"isFree,omitempty"`
	IsRole       *bool    `json:"isRole,omitempty"`
	Mode         *string  `json:"mode,omitempty"`
	MxRecords    []string `json:"mxRecords,omitempty"`
	Reason       *string  `json:"reason,omitempty"`
	// Result: Deliverability verdict; negative verdicts are successful results.
	Result       *string  `json:"result"`
	Score        *float64 `json:"score,omitempty"`
	SMTPProvider *string  `json:"smtpProvider,omitempty"`
	VerifiedAt   *string  `json:"verifiedAt,omitempty"`
}

// EmailVerificationIcypeasInput is the request body for Email Verification - Icypeas (email_verification.icypeas).
type EmailVerificationIcypeasInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool  `json:"allowFallbacks,omitempty"`
	Email          string `json:"email"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailVerificationIcypeasData is the data payload for Email Verification - Icypeas (email_verification.icypeas).
type EmailVerificationIcypeasData struct {
	// Certainty: Confidence rating for the address, returned verbatim as the source spells it (ultra_sure in the captured response). It is not remapped to another verdict vocabulary.
	Certainty *string `json:"certainty,omitempty"`
	// CreatedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	CreatedUtc *float64 `json:"createdUtc,omitempty"`
	// Email: The verified email address as the source returned it.
	Email *string `json:"email,omitempty"`
	// Firstname: First name carried by the source's scan record. Present only when that record holds identity data, which the verification path usually does not.
	Firstname *string `json:"firstname,omitempty"`
	// Fullname: Full name carried by the source's scan record. Present only when that record holds identity data, which the verification path usually does not.
	Fullname *string `json:"fullname,omitempty"`
	// Gender: Gender carried by the source's scan record, returned verbatim. Present only when that record holds identity data, which the verification path usually does not; the source's UNKNOWN sentinel is reported as absent.
	Gender *string `json:"gender,omitempty"`
	// Lastname: Last name carried by the source's scan record. Present only when that record holds identity data, which the verification path usually does not.
	Lastname *string `json:"lastname,omitempty"`
	// LinkedinURL: LinkedIn profile URL carried by the source's scan record. Present only when that record holds identity data, which the verification path usually does not.
	LinkedinURL *string `json:"linkedinUrl,omitempty"`
	// ModifiedUtc: UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	ModifiedUtc *float64 `json:"modifiedUtc,omitempty"`
	// MxProvider: Mail provider detected from the address domain's MX records.
	MxProvider *string `json:"mxProvider,omitempty"`
	// MxRecords: MX record hosts published by the address domain.
	MxRecords []string `json:"mxRecords,omitempty"`
	// Phones: Phone numbers carried by the source's scan record, passed through in whatever shape the source returns them. Empty in the captured response and absent when the source holds none, so this field is not type-constrained.
	Phones any `json:"phones,omitempty"`
	// SaasServices: SaaS services carried by the source's scan record, passed through in whatever shape the source returns them. Empty in the captured response and absent when the source holds none, so this field is not type-constrained.
	SaasServices any `json:"saasServices,omitempty"`
	// ScanID: The source's own identifier for the scan record behind this verification, surfaced so a result can be traced back to it at the source.
	ScanID *string `json:"scanId,omitempty"`
	// ScanName: The source's own label for the kind of scan record it created, returned verbatim (__icypeas__individual in the captured response). It is not a person's name.
	ScanName *string `json:"scanName,omitempty"`
	// ScanOrder: Position the source assigned to this record within the scan it belongs to; 0 for a single-address verification.
	ScanOrder *int64 `json:"scanOrder,omitempty"`
	// ScanUser: The source's own identifier for the account that ran the scan.
	ScanUser *string `json:"scanUser,omitempty"`
	// Status: Scan outcome for the address, returned verbatim as the source spells it (FOUND in the captured response; the scan also reports NOT_FOUND). This is not the good/risky/bad vocabulary used by email.verify.
	Status *string `json:"status"`
}

// EmailVerificationZerobounceInput is the request body for Email Verification - ZeroBounce (email_verification.zerobounce).
type EmailVerificationZerobounceInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: Email address to validate.
	Email string `json:"email"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IPAddress: IP address the address signed up from. ZeroBounce uses it to add the geographic fields to the answer.
	IPAddress *string `json:"ipAddress,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// EmailVerificationZerobounceData is the data payload for Email Verification - ZeroBounce (email_verification.zerobounce).
type EmailVerificationZerobounceData struct {
	// Account: Local part of the address, before the @.
	Account *string `json:"account,omitempty"`
	// CatchallDomain: True when the domain accepts mail to any local part, so no address on it can be individually confirmed.
	CatchallDomain *bool `json:"catchallDomain,omitempty"`
	// City: City from the supplied signup IP.
	City *string `json:"city,omitempty"`
	// Country: Country from the supplied signup IP.
	Country *string `json:"country,omitempty"`
	// DidYouMean: Corrected address when ZeroBounce spots a likely typo.
	DidYouMean *string `json:"didYouMean,omitempty"`
	// Domain: Domain part of the address.
	Domain *string `json:"domain,omitempty"`
	// DomainAgeDays: How long the domain has been registered, in days.
	DomainAgeDays *int64 `json:"domainAgeDays,omitempty"`
	// Email: The address that was validated.
	Email *string `json:"email"`
	// FirstName: First name ZeroBounce associates with the address.
	FirstName *string `json:"firstName,omitempty"`
	// FreeEmail: True for a free consumer mailbox such as gmail.com.
	FreeEmail *bool `json:"freeEmail,omitempty"`
	// Gender: Gender ZeroBounce associates with the address.
	Gender *string `json:"gender,omitempty"`
	// LastName: Last name ZeroBounce associates with the address.
	LastName *string `json:"lastName,omitempty"`
	// MxFound: True when the domain publishes MX records.
	MxFound *bool `json:"mxFound,omitempty"`
	// MxRecord: The domain's primary MX host.
	MxRecord *string `json:"mxRecord,omitempty"`
	// ProcessedUtc: UTC epoch timestamp in seconds (Unix time) ZeroBounce ran the check. Multiply by 1000 for a JS Date in milliseconds.
	ProcessedUtc *float64 `json:"processedUtc,omitempty"`
	// Region: Region from the supplied signup IP.
	Region *string `json:"region,omitempty"`
	// SMTPProvider: Mailbox provider behind the domain, e.g. g-suite.
	SMTPProvider *string `json:"smtpProvider,omitempty"`
	// Status: Deliverability verdict: valid, invalid, catch-all, unknown, spamtrap, abuse or do_not_mail.
	Status *string `json:"status"`
	// SubStatus: Why that verdict was reached, e.g. mailbox_not_found, role_based, disposable.
	SubStatus *string `json:"subStatus,omitempty"`
	// Zipcode: Postal code from the supplied signup IP.
	Zipcode *string `json:"zipcode,omitempty"`
}

// EmailVerificationZerobounceActivityInput is the request body for Email Activity - ZeroBounce (email_verification.zerobounce_activity).
type EmailVerificationZerobounceActivityInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Email: Email address to check for activity.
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

// EmailVerificationZerobounceActivityData is the data payload for Email Activity - ZeroBounce (email_verification.zerobounce_activity).
type EmailVerificationZerobounceActivityData struct {
	// ActiveInDays: How recently the address was active, in days. ZeroBounce buckets this rather than giving an exact figure.
	ActiveInDays *int64 `json:"activeInDays,omitempty"`
	// Email: The address that was checked.
	Email *string `json:"email"`
	// FirstSeenUtc: UTC epoch timestamp in seconds (Unix time) ZeroBounce first saw activity from the address. Multiply by 1000 for a JS Date in milliseconds.
	FirstSeenUtc *float64 `json:"firstSeenUtc,omitempty"`
	// HasActivity: True when ZeroBounce has seen engagement from this address.
	HasActivity *bool `json:"hasActivity"`
}

// EmailVerificationNamespace exposes typed methods for the emailVerification platform.
type EmailVerificationNamespace struct {
	client *Client
}

// Allegrow calls Email Verification - Allegrow (slug "email_verification.allegrow").
//
// Validate an email address and return its deliverability verdict and mailbox signals.
func (n *EmailVerificationNamespace) Allegrow(ctx context.Context, input EmailVerificationAllegrowInput, opts ...RequestOption) (*RunResult[EmailVerificationAllegrowData], error) {
	return runTyped[EmailVerificationAllegrowData](ctx, n.client, "email_verification.allegrow", input, opts...)
}

// Bounceban calls Email Verification - BounceBan (slug "email_verification.bounceban").
//
// Verify an email address, including catch-all handling. Completion uses the durable Request lifecycle; a negative verdict is a successful result.
func (n *EmailVerificationNamespace) Bounceban(ctx context.Context, input EmailVerificationBouncebanInput, opts ...RequestOption) (*RunResult[EmailVerificationBouncebanData], error) {
	return runTyped[EmailVerificationBouncebanData](ctx, n.client, "email_verification.bounceban", input, opts...)
}

// Icypeas calls Email Verification - Icypeas (slug "email_verification.icypeas").
//
// Verify an email address. A valid negative verdict is a successful, billable result.
func (n *EmailVerificationNamespace) Icypeas(ctx context.Context, input EmailVerificationIcypeasInput, opts ...RequestOption) (*RunResult[EmailVerificationIcypeasData], error) {
	return runTyped[EmailVerificationIcypeasData](ctx, n.client, "email_verification.icypeas", input, opts...)
}

// Zerobounce calls Email Verification - ZeroBounce (slug "email_verification.zerobounce").
//
// Validate one email address against ZeroBounce, with the deliverability verdict, why it was reached, the mailbox provider, and any owner details ZeroBounce holds. A negative verdict is a successful, billable result.
func (n *EmailVerificationNamespace) Zerobounce(ctx context.Context, input EmailVerificationZerobounceInput, opts ...RequestOption) (*RunResult[EmailVerificationZerobounceData], error) {
	return runTyped[EmailVerificationZerobounceData](ctx, n.client, "email_verification.zerobounce", input, opts...)
}

// ZerobounceActivity calls Email Activity - ZeroBounce (slug "email_verification.zerobounce_activity").
//
// Check whether an email address has shown recent activity across ZeroBounce's engagement network before you re-engage it. A no-activity answer is a successful, billable result.
func (n *EmailVerificationNamespace) ZerobounceActivity(ctx context.Context, input EmailVerificationZerobounceActivityInput, opts ...RequestOption) (*RunResult[EmailVerificationZerobounceActivityData], error) {
	return runTyped[EmailVerificationZerobounceActivityData](ctx, n.client, "email_verification.zerobounce_activity", input, opts...)
}
