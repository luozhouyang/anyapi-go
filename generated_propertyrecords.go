// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// PropertyRecordsEnformionInput is the request body for Property Records - Enformion (property_records.enformion).
type PropertyRecordsEnformionInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// City: City of the property, e.g. Austin.
	City string `json:"city"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// State: US state of the property, as its two-letter code, e.g. TX.
	State string `json:"state"`
	// Street: Street line of one US property address, e.g. 4510 Secure Ln. Include a unit number when there is one.
	Street string `json:"street"`
	// Zip: Five-digit ZIP code, optionally with its four-digit extension, e.g. 78725.
	Zip *string `json:"zip,omitempty"`
}

// PropertyRecordsEnformionData is the data payload for Property Records - Enformion (property_records.enformion).
type PropertyRecordsEnformionData struct {
	// Records: Every parcel on record at the address. A campus or multi-parcel address returns several.
	Records []PropertyRecordsEnformionRecord `json:"records"`
}

// PropertyRecordsEnformionRecord is a generated object type.
type PropertyRecordsEnformionRecord struct {
	// Apn: Assessor's parcel number (APN) the county files this parcel under.
	Apn *string `json:"apn,omitempty"`
	// AppraisedValue: Total appraised value, in US dollars.
	AppraisedValue *float64 `json:"appraisedValue,omitempty"`
	// AssessedImprovementValue: Assessed value of the buildings and other improvements, in US dollars.
	AssessedImprovementValue *float64 `json:"assessedImprovementValue,omitempty"`
	// AssessedLandValue: Assessed value of the land alone, in US dollars.
	AssessedLandValue *float64 `json:"assessedLandValue,omitempty"`
	// AssessedValue: Total assessed value for property tax, in US dollars.
	AssessedValue *float64 `json:"assessedValue,omitempty"`
	// AssessedYear: Year of the assessment.
	AssessedYear *int64 `json:"assessedYear,omitempty"`
	// Baths: Number of bathrooms. Absent when the county records none.
	Baths *float64 `json:"baths,omitempty"`
	// Beds: Number of bedrooms. Absent when the county records none.
	Beds *int64 `json:"beds,omitempty"`
	// City: City of the property.
	City *string `json:"city,omitempty"`
	// County: County the parcel is recorded in.
	County *string `json:"county,omitempty"`
	// CurrentOwners: Owners on the current county record.
	CurrentOwners []PropertyRecordsEnformionRecordCurrentOwner `json:"currentOwners,omitempty"`
	// FipsCode: Five-digit FIPS code of the county. Pair it with apn to identify the parcel nationally.
	FipsCode *string `json:"fipsCode,omitempty"`
	// ForeclosureStage: Foreclosure stage code, when the parcel is in foreclosure.
	ForeclosureStage *string `json:"foreclosureStage,omitempty"`
	// LandUse: Land use as the county describes it, e.g. CONDOMINIUM or LABORATORY.
	LandUse *string `json:"landUse,omitempty"`
	// LastSalePrice: Price of the most recent recorded sale, in US dollars.
	LastSalePrice *float64 `json:"lastSalePrice,omitempty"`
	// LastSaleUtc: Date of the most recent recorded sale, as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	LastSaleUtc *float64 `json:"lastSaleUtc,omitempty"`
	// Latitude: Latitude of the parcel.
	Latitude *float64 `json:"latitude,omitempty"`
	// LivingAreaSqft: Living area in square feet. Absent when the county records none.
	LivingAreaSqft *int64 `json:"livingAreaSqft,omitempty"`
	// Longitude: Longitude of the parcel.
	Longitude *float64 `json:"longitude,omitempty"`
	// LotSize: Lot size as the county records it, usually in square feet.
	LotSize *float64 `json:"lotSize,omitempty"`
	// MarketImprovementValue: Market value of the buildings and other improvements, in US dollars.
	MarketImprovementValue *float64 `json:"marketImprovementValue,omitempty"`
	// MarketLandValue: Market value of the land alone, in US dollars.
	MarketLandValue *float64 `json:"marketLandValue,omitempty"`
	// MarketValue: Total market value the county records, in US dollars.
	MarketValue *float64 `json:"marketValue,omitempty"`
	// OwnerMailingAddress: Where the current owner receives mail, when the county records it.
	OwnerMailingAddress *string `json:"ownerMailingAddress,omitempty"`
	// OwnerOccupied: True when the owner lives at the property.
	OwnerOccupied *bool `json:"ownerOccupied,omitempty"`
	// PreviousOwners: Earlier owners of the parcel, most recent first.
	PreviousOwners []PropertyRecordsEnformionRecordPreviousOwner `json:"previousOwners,omitempty"`
	// PropertyType: Property type, e.g. SINGLE FAMILY RESIDENCE, INDUSTRIAL, or EXEMPT.
	PropertyType *string `json:"propertyType,omitempty"`
	// State: Two-letter US state code.
	State *string `json:"state,omitempty"`
	// Street: Street line of the property address, e.g. 4510 Secure LN.
	Street *string `json:"street"`
	// TaxAccountNumber: The county tax account number for the parcel.
	TaxAccountNumber *string `json:"taxAccountNumber,omitempty"`
	// TaxAmount: Annual property tax billed, in US dollars.
	TaxAmount *float64 `json:"taxAmount,omitempty"`
	// TaxYear: Year the tax amount was billed for.
	TaxYear *int64 `json:"taxYear,omitempty"`
	// YearBuilt: Year the main building was built.
	YearBuilt *int64 `json:"yearBuilt,omitempty"`
	// Zip: Five-digit ZIP code.
	Zip *string `json:"zip,omitempty"`
	// Zoning: Zoning code or zoning description on the county record.
	Zoning *string `json:"zoning,omitempty"`
}

// PropertyRecordsEnformionRecordCurrentOwner is a generated object type.
type PropertyRecordsEnformionRecordCurrentOwner struct {
	// IsBusiness: True when the owner is a company or other organization rather than a person.
	IsBusiness *bool `json:"isBusiness,omitempty"`
	// Name: Owner name, a person or a business.
	Name *string `json:"name"`
	// RecordedUtc: Date the ownership record was captured, as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds. It is not necessarily the purchase date; see lastSaleUtc.
	RecordedUtc *float64 `json:"recordedUtc,omitempty"`
}

// PropertyRecordsEnformionRecordPreviousOwner is a generated object type.
type PropertyRecordsEnformionRecordPreviousOwner struct {
	// Name: Owner name, a person or a business.
	Name *string `json:"name"`
	// RecordedUtc: Date the ownership record was captured, as a UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	RecordedUtc *float64 `json:"recordedUtc,omitempty"`
}

// PropertyRecordsNamespace exposes typed methods for the propertyRecords platform.
type PropertyRecordsNamespace struct {
	client *Client
}

// Enformion calls Property Records - Enformion (slug "property_records.enformion").
//
// Look up the public property records for one US address: current and previous owners, parcel number (APN), last sale, assessed and market values, property tax, beds, baths, living area, lot size, year built, land use, and zoning. One address can match several parcels, and every match is returned, up to 50. Billed once per lookup that finds a record, however many parcels it returns.
func (n *PropertyRecordsNamespace) Enformion(ctx context.Context, input PropertyRecordsEnformionInput, opts ...RequestOption) (*RunResult[PropertyRecordsEnformionData], error) {
	return runTyped[PropertyRecordsEnformionData](ctx, n.client, "property_records.enformion", input, opts...)
}
