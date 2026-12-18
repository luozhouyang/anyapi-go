// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// ZillowAgentInput is the request body for Zillow Agent (zillow.agent).
type ZillowAgentInput struct {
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
	// URL: Zillow agent profile URL (e.g. https://www.zillow.com/profile/gregorycarlsonATX/).
	URL string `json:"url"`
}

// ZillowAgentData is the data payload for Zillow Agent (zillow.agent).
type ZillowAgentData struct {
	// Bio: Agent's self-written biography, as HTML.
	Bio *string `json:"bio,omitempty"`
	// Company: Brokerage or business name the agent works under. Populated whenever the provider has data for the entity.
	Company *string `json:"company,omitempty"`
	// Email: Agent's email address as listed on the profile. Populated whenever the provider has data for the entity.
	Email *string `json:"email,omitempty"`
	// ForSaleCount: Number of active for-sale listings.
	ForSaleCount *int64 `json:"forSaleCount,omitempty"`
	// Image: Profile photo URL. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// IsTopAgent: True when Zillow flags the agent as a top agent.
	IsTopAgent *bool `json:"isTopAgent,omitempty"`
	// Name: Agent's full name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Phone: Agent's phone number as listed on the profile (the cell number when one is listed). Populated whenever the provider has data for the entity.
	Phone *string `json:"phone,omitempty"`
	// Rating: Average review rating out of 5.
	Rating *float64 `json:"rating,omitempty"`
	// ReviewCount: Number of reviews on the profile.
	ReviewCount *int64 `json:"reviewCount,omitempty"`
	// ServiceAreas: Cities and areas the agent lists as served, e.g. "Austin, TX".
	ServiceAreas []string `json:"serviceAreas,omitempty"`
	// TotalSales: Total sales on record for the agent (for a team lead, the team's total).
	TotalSales *int64 `json:"totalSales,omitempty"`
	// URL: Canonical Zillow profile URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// Username: Zillow screen name, the last segment of the profile URL. Populated whenever the provider has data for the entity.
	Username string `json:"username"`
}

// ZillowPropertyInput is the request body for Zillow Property (zillow.property).
type ZillowPropertyInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `monthlyHoaFee`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be null on a property that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Zillow property details URL (e.g. https://www.zillow.com/homedetails/123-Main-St-Anytown-CA-90210/12345678_zpid/).
	URL string `json:"url"`
}

// ZillowPropertyData is the data payload for Zillow Property (zillow.property).
type ZillowPropertyData struct {
	// Items: The matched property record (single element for a property lookup). Populated whenever the provider has data for the entity.
	Items []ZillowPropertyItem `json:"items"`
}

// ZillowPropertyItem is a generated object type.
type ZillowPropertyItem struct {
	// AddressLine: Street address line of the property.
	AddressLine *string `json:"addressLine,omitempty"`
	// Agent: Listing agent. Both members are null when the listing names no agent.
	Agent *ZillowPropertyItemAgent `json:"agent,omitempty"`
	// Baths: Number of bathrooms.
	Baths *float64 `json:"baths,omitempty"`
	// Beds: Number of bedrooms.
	Beds *float64 `json:"beds,omitempty"`
	// Broker: Listing brokerage. Both members are null when the listing names none.
	Broker *ZillowPropertyItemBroker `json:"broker,omitempty"`
	// City: City the property is in.
	City *string `json:"city,omitempty"`
	// Country: Country the property is in.
	Country *string `json:"country,omitempty"`
	// County: County the property is in.
	County *string `json:"county,omitempty"`
	// Currency: Currency code for the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// DaysOnZillow: Days the listing has been on Zillow.
	DaysOnZillow *int64 `json:"daysOnZillow,omitempty"`
	// Description: Listing description text.
	Description *string `json:"description,omitempty"`
	// Facts: Home facts and features from the listing. Each list is null when the listing does not state it.
	Facts *ZillowPropertyItemFacts `json:"facts,omitempty"`
	// HomeStatus: Listing status (e.g. FOR_SALE, RECENTLY_SOLD, OTHER).
	HomeStatus *string `json:"homeStatus,omitempty"`
	// HomeType: Home type (e.g. SINGLE_FAMILY, CONDO, TOWNHOUSE).
	HomeType *string `json:"homeType,omitempty"`
	// Image: Primary listing photo URL.
	Image *string `json:"image,omitempty"`
	// Images: Listing photos.
	Images []ZillowPropertyItemImage `json:"images,omitempty"`
	// Latitude: Latitude of the property in decimal degrees.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude: Longitude of the property in decimal degrees.
	Longitude *float64 `json:"longitude,omitempty"`
	// LotSize: Lot size as Zillow states it, in the unit named by lotSizeUnit, or null when the listing has no lot size.
	LotSize *float64 `json:"lotSize,omitempty"`
	// LotSizeUnit: Unit of lotSize as the listing names it, such as sqft. Null when the listing names no unit.
	LotSizeUnit *string `json:"lotSizeUnit,omitempty"`
	// MlsName: Name of the multiple listing service the listing came from.
	MlsName *string `json:"mlsName,omitempty"`
	// MonthlyHoaFee: Monthly homeowners association fee, or null when the listing shows none or the serving source does not report it.
	MonthlyHoaFee *float64 `json:"monthlyHoaFee,omitempty"`
	// NearbyHomes: Homes near the property that Zillow shows on the listing.
	NearbyHomes []ZillowPropertyItemNearbyHome `json:"nearbyHomes,omitempty"`
	// PostalCode: Postal (ZIP) code of the property.
	PostalCode *string `json:"postalCode,omitempty"`
	// Price: Listed price in the listing currency.
	Price *float64 `json:"price,omitempty"`
	// PriceHistory: Listing and sale events, newest first.
	PriceHistory []ZillowPropertyItemPriceHistory `json:"priceHistory,omitempty"`
	// PricePerSqft: Listed price per square foot of living area, or null when Zillow shows none.
	PricePerSqft *float64 `json:"pricePerSqft,omitempty"`
	// PropertyTaxRate: Annual property tax rate as a percentage.
	PropertyTaxRate *float64 `json:"propertyTaxRate,omitempty"`
	// RentZestimate: Zillow estimated monthly rent, or null when Zillow shows no rent Zestimate for the property.
	RentZestimate *float64 `json:"rentZestimate,omitempty"`
	// Schools: Schools near the property.
	Schools []ZillowPropertyItemSchool `json:"schools,omitempty"`
	// Sqft: Interior living area in square feet.
	Sqft *float64 `json:"sqft,omitempty"`
	// State: Two-letter state code the property is in.
	State *string `json:"state,omitempty"`
	// TaxAnnualAmount: Annual property tax amount in the listing currency, or null when none is published.
	TaxAnnualAmount *float64 `json:"taxAnnualAmount,omitempty"`
	// TaxAssessedValue: Latest value the county tax authority assessed the property at, or null when none is published.
	TaxAssessedValue *float64 `json:"taxAssessedValue,omitempty"`
	// TaxHistory: Yearly property tax records, newest first.
	TaxHistory []ZillowPropertyItemTaxHistory `json:"taxHistory,omitempty"`
	// Title: Street address line used as the property title.
	Title *string `json:"title,omitempty"`
	// URL: Canonical Zillow property detail page URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// YearBuilt: Year the home was built, or null when the listing does not state it.
	YearBuilt *int64 `json:"yearBuilt,omitempty"`
	// Zestimate: Zillow estimated market value, or null when Zillow shows no Zestimate for the property.
	Zestimate *float64 `json:"zestimate,omitempty"`
	// Zpid: Zillow property id (zpid), the stable identifier for the property. Populated whenever the provider has data for the entity.
	Zpid string `json:"zpid"`
}

// ZillowPropertyItemAgent is a generated object type.
//
// Listing agent. Both members are null when the listing names no agent.
type ZillowPropertyItemAgent struct {
	// Name: Listing agent's name.
	Name *string `json:"name,omitempty"`
	// Phone: Listing agent's phone number.
	Phone *string `json:"phone,omitempty"`
}

// ZillowPropertyItemBroker is a generated object type.
//
// Listing brokerage. Both members are null when the listing names none.
type ZillowPropertyItemBroker struct {
	// Name: Brokerage name.
	Name *string `json:"name,omitempty"`
	// Phone: Brokerage phone number.
	Phone *string `json:"phone,omitempty"`
}

// ZillowPropertyItemFacts is a generated object type.
//
// Home facts and features from the listing. Each list is null when the listing does not state it.
type ZillowPropertyItemFacts struct {
	// Appliances: Included appliances.
	Appliances []string `json:"appliances,omitempty"`
	// Cooling: Cooling systems.
	Cooling []string `json:"cooling,omitempty"`
	// ExteriorFeatures: Exterior features.
	ExteriorFeatures []string `json:"exteriorFeatures,omitempty"`
	// Flooring: Flooring types.
	Flooring []string `json:"flooring,omitempty"`
	// GarageSpaces: Number of garage parking spaces, or null when the listing does not state it.
	GarageSpaces *int64 `json:"garageSpaces,omitempty"`
	// Heating: Heating systems.
	Heating []string `json:"heating,omitempty"`
	// InteriorFeatures: Interior features.
	InteriorFeatures []string `json:"interiorFeatures,omitempty"`
	// ParkingFeatures: Parking features, such as Attached or Driveway.
	ParkingFeatures []string `json:"parkingFeatures,omitempty"`
	// Stories: Number of stories, or null when the listing does not state it.
	Stories *float64 `json:"stories,omitempty"`
}

// ZillowPropertyItemImage is a generated object type.
type ZillowPropertyItemImage struct {
	// URL: Photo URL.
	URL *string `json:"url,omitempty"`
}

// ZillowPropertyItemNearbyHome is a generated object type.
type ZillowPropertyItemNearbyHome struct {
	// AddressLine: Street address line.
	AddressLine *string `json:"addressLine,omitempty"`
	// Baths: Number of bathrooms.
	Baths *float64 `json:"baths,omitempty"`
	// Beds: Number of bedrooms.
	Beds *float64 `json:"beds,omitempty"`
	// City: City.
	City *string `json:"city,omitempty"`
	// HomeStatus: Listing status (e.g. FOR_SALE, FOR_RENT, SOLD, OTHER).
	HomeStatus *string `json:"homeStatus,omitempty"`
	// HomeType: Home type (e.g. SINGLE_FAMILY, CONDO).
	HomeType *string `json:"homeType,omitempty"`
	// Image: Photo URL of the nearby home.
	Image *string `json:"image,omitempty"`
	// PostalCode: Postal (ZIP) code.
	PostalCode *string `json:"postalCode,omitempty"`
	// Price: Price Zillow shows for the home (list price, or an estimate when it is not listed).
	Price *float64 `json:"price,omitempty"`
	// Sqft: Interior living area in square feet.
	Sqft *float64 `json:"sqft,omitempty"`
	// State: Two-letter state code.
	State *string `json:"state,omitempty"`
	// URL: Zillow property detail page URL of the nearby home, or null when the serving source does not give it.
	URL *string `json:"url,omitempty"`
	// Zpid: Zillow property id (zpid) of the nearby home.
	Zpid *string `json:"zpid,omitempty"`
}

// ZillowPropertyItemPriceHistory is a generated object type.
type ZillowPropertyItemPriceHistory struct {
	// Event: What happened, such as Listed for sale, Price change or Sold.
	Event *string `json:"event,omitempty"`
	// EventUtc: Date of the event. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	EventUtc *float64 `json:"eventUtc,omitempty"`
	// Price: Price at the event in the listing currency.
	Price *float64 `json:"price,omitempty"`
	// PriceChangeRate: Change from the previous price as a fraction (-0.05 is a 5% cut).
	PriceChangeRate *float64 `json:"priceChangeRate,omitempty"`
	// PricePerSqft: Price per square foot at the event.
	PricePerSqft *float64 `json:"pricePerSqft,omitempty"`
	// Source: Who reported the event, such as the listing's multiple listing service.
	Source *string `json:"source,omitempty"`
}

// ZillowPropertyItemSchool is a generated object type.
type ZillowPropertyItemSchool struct {
	// Distance: Distance from the property in miles.
	Distance *float64 `json:"distance,omitempty"`
	// Grades: Grades the school serves, such as PK-5.
	Grades *string `json:"grades,omitempty"`
	// Link: URL of the school's rating page.
	Link *string `json:"link,omitempty"`
	// Name: School name.
	Name *string `json:"name,omitempty"`
	// Rating: School rating out of 10, or null when the school is unrated.
	Rating *float64 `json:"rating,omitempty"`
}

// ZillowPropertyItemTaxHistory is a generated object type.
type ZillowPropertyItemTaxHistory struct {
	// AssessedUtc: Date Zillow gives the tax record; its UTC year is the tax year. UTC epoch timestamp in seconds (Unix time). Multiply by 1000 for a JS Date in milliseconds.
	AssessedUtc *float64 `json:"assessedUtc,omitempty"`
	// TaxIncreaseRate: Change in tax paid from the year before as a fraction.
	TaxIncreaseRate *float64 `json:"taxIncreaseRate,omitempty"`
	// TaxPaid: Property tax paid that year, or null when none is published.
	TaxPaid *float64 `json:"taxPaid,omitempty"`
	// Value: Assessed value that year.
	Value *float64 `json:"value,omitempty"`
	// ValueIncreaseRate: Change in assessed value from the year before as a fraction.
	ValueIncreaseRate *float64 `json:"valueIncreaseRate,omitempty"`
}

// ZillowSearchInput is the request body for Zillow Search (zillow.search).
type ZillowSearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// DaysOnZillow: Only include listings on Zillow at most this long (e.g. 1_week).
	DaysOnZillow *string `json:"daysOnZillow,omitempty"`
	// HomeTypes: Filter by property type; omit for any. Rentals support only singleFamily, multiFamily, townhome, and condo (e.g. ["singleFamily", "condo"]).
	HomeTypes []string `json:"homeTypes,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// IncludeAcceptingBackupOffers: Include listings accepting backup offers, which Zillow excludes by default (e.g. true).
	IncludeAcceptingBackupOffers *bool `json:"includeAcceptingBackupOffers,omitempty"`
	// IncludePendingAndUnderContract: Include pending and under-contract listings, which Zillow excludes by default (e.g. true).
	IncludePendingAndUnderContract *bool `json:"includePendingAndUnderContract,omitempty"`
	// IncludeRoomForRent: Include room-for-rent listings in rent searches; when omitted or false only entire places are returned (e.g. true).
	IncludeRoomForRent *bool `json:"includeRoomForRent,omitempty"`
	// Limit: Maximum number of results to return (1-25, default 25).
	Limit *int64 `json:"limit,omitempty"`
	// ListingTypes: Listing types to include for buy searches; omit for all standard types. fsba = agent listed, fsbo = for sale by owner. Ignored for rent and sold (e.g. ["newConstruction"]).
	ListingTypes []string `json:"listingTypes,omitempty"`
	// Location: Region-level location to search: ZIP code, city and state, county, or neighborhood (e.g. 'Austin, TX' or '78701'). Street addresses are not supported; use the property's ZIP code instead.
	Location string `json:"location"`
	// MaxBedrooms: Maximum number of bedrooms (e.g. 5).
	MaxBedrooms *int64 `json:"maxBedrooms,omitempty"`
	// MaxLivingAreaSqft: Maximum living area in square feet (e.g. 3000).
	MaxLivingAreaSqft *int64 `json:"maxLivingAreaSqft,omitempty"`
	// MaxPrice: Maximum price in USD: monthly rent for rentals, total price for buy/sold (e.g. 750000).
	MaxPrice *int64 `json:"maxPrice,omitempty"`
	// MinBedrooms: Minimum number of bedrooms (e.g. 3).
	MinBedrooms *int64 `json:"minBedrooms,omitempty"`
	// MinLivingAreaSqft: Minimum living area in square feet (e.g. 1500).
	MinLivingAreaSqft *int64 `json:"minLivingAreaSqft,omitempty"`
	// MinPrice: Minimum price in USD: monthly rent for rentals, total price for buy/sold (e.g. 250000).
	MinPrice *int64 `json:"minPrice,omitempty"`
	// Operation: Listing type: buy (for sale), rent, or sold.
	Operation *string `json:"operation,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `yearBuilt`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a listing that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// ShowOnlyPriceReductions: Only show listings with a price reduction. Buy searches only; ignored for rentals (e.g. true).
	ShowOnlyPriceReductions *bool `json:"showOnlyPriceReductions,omitempty"`
	// SortBy: Sort order for results; omit for Zillow's default relevance. rentalPriorityScore applies to rent searches only (e.g. newest).
	SortBy *string `json:"sortBy,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// ZillowSearchData is the data payload for Zillow Search (zillow.search).
type ZillowSearchData struct {
	// Items: Property listing records matching the search: address, price, beds, baths, living area, property type, status, Zestimate, and coordinates. Populated whenever the provider has data for the entity.
	Items []ZillowSearchItem `json:"items"`
}

// ZillowSearchItem is a generated object type.
type ZillowSearchItem struct {
	// Baths: Number of bathrooms.
	Baths *float64 `json:"baths,omitempty"`
	// Beds: Number of bedrooms.
	Beds *float64 `json:"beds,omitempty"`
	// BrokerName: Listing brokerage name.
	BrokerName *string `json:"brokerName,omitempty"`
	City       *string `json:"city,omitempty"`
	// Currency: ISO currency code of the price (e.g. USD).
	Currency *string `json:"currency,omitempty"`
	// DaysOnZillow: Days the listing has been on Zillow.
	DaysOnZillow *int64 `json:"daysOnZillow,omitempty"`
	// Image: URL of the primary listing photo. Populated whenever the provider has data for the entity.
	Image *string `json:"image,omitempty"`
	// Images: Listing photo URLs.
	Images []string `json:"images,omitempty"`
	// IsZillowOwned: True when Zillow itself owns the property.
	IsZillowOwned *bool    `json:"isZillowOwned,omitempty"`
	Latitude      *float64 `json:"latitude,omitempty"`
	// LivingArea: Interior living area in square feet.
	LivingArea *float64 `json:"livingArea,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
	// LotSize: Lot size as Zillow states it, in the unit named by lotSizeUnit (square feet or acres), or null when the listing has no lot size.
	LotSize *float64 `json:"lotSize,omitempty"`
	// LotSizeUnit: Unit of lotSize: sqft or acres. Null when the listing has no lot size or the serving source does not name the unit.
	LotSizeUnit *string `json:"lotSizeUnit,omitempty"`
	// Price: List price in the listing currency.
	Price *float64 `json:"price,omitempty"`
	// PropertyType: Property type (e.g. SINGLE_FAMILY, CONDO, TOWNHOUSE).
	PropertyType *string `json:"propertyType,omitempty"`
	// RentZestimate: Zillow estimated monthly rent, or null when Zillow shows no rent Zestimate for the listing.
	RentZestimate *float64 `json:"rentZestimate,omitempty"`
	// State: Two-letter state code.
	State *string `json:"state,omitempty"`
	// Status: Listing status (e.g. FOR_SALE, FOR_RENT, RECENTLY_SOLD).
	Status *string `json:"status,omitempty"`
	// StreetAddress: Street address of the property. Populated whenever the provider has data for the entity.
	StreetAddress *string `json:"streetAddress,omitempty"`
	// TaxAssessedValue: Assessed value the county tax authority carries for the property, or null when none is published.
	TaxAssessedValue *float64 `json:"taxAssessedValue,omitempty"`
	// URL: Absolute Zillow listing URL. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
	// YearBuilt: Year the home was built, or null when the serving source does not publish it.
	YearBuilt *int64 `json:"yearBuilt,omitempty"`
	// Zestimate: Zillow estimated market value, or null when Zillow shows no Zestimate for the listing.
	Zestimate *float64 `json:"zestimate,omitempty"`
	Zipcode   *string  `json:"zipcode,omitempty"`
	// Zpid: Zillow property id (zpid). Populated whenever the provider has data for the entity.
	Zpid string `json:"zpid"`
}

// ZillowNamespace exposes typed methods for the zillow platform.
type ZillowNamespace struct {
	client *Client
}

// Agent calls Zillow Agent (slug "zillow.agent").
//
// Fetch one Zillow real estate agent's profile by URL: name, phone, email, brokerage, rating, review count, sales, and service areas.
func (n *ZillowNamespace) Agent(ctx context.Context, input ZillowAgentInput, opts ...RequestOption) (*RunResult[ZillowAgentData], error) {
	return runTyped[ZillowAgentData](ctx, n.client, "zillow.agent", input, opts...)
}

// Property calls Zillow Property (slug "zillow.property").
//
// Fetch full details for a single Zillow property listing by URL: price, facts and features, photos, price and tax history, schools, listing agent and nearby homes.
func (n *ZillowNamespace) Property(ctx context.Context, input ZillowPropertyInput, opts ...RequestOption) (*RunResult[ZillowPropertyData], error) {
	return runTyped[ZillowPropertyData](ctx, n.client, "zillow.property", input, opts...)
}

// Search calls Zillow Search (slug "zillow.search").
//
// Search Zillow for-sale, rental, or sold listings by region-level location (city, ZIP, county, or neighborhood) with optional price, bedroom, living-area, home-type, recency, and sort filters and get matching properties (price, address, beds, baths, living area, status, Zestimate) as normalized JSON.
func (n *ZillowNamespace) Search(ctx context.Context, input ZillowSearchInput, opts ...RequestOption) (*RunResult[ZillowSearchData], error) {
	return runTyped[ZillowSearchData](ctx, n.client, "zillow.search", input, opts...)
}
