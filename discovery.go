package anyapi

import (
	"math"
	"sort"
	"strings"
)

type catalogOptions struct {
	category string
}

// CatalogOption configures Client.Catalog.
type CatalogOption func(*catalogOptions)

// WithCategory restricts Catalog to one category.
func WithCategory(category string) CatalogOption {
	return func(o *catalogOptions) { o.category = category }
}

func malformed(path string) error {
	return &AnyAPIError{Message: "malformed discovery response: " + path, Status: 0}
}

func rejectUnsafeFields(value any, path string) error {
	switch v := value.(type) {
	case []any:
		for i, item := range v {
			if err := rejectUnsafeFields(item, path+"["+itoa(i)+"]"); err != nil {
				return err
			}
		}
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			item := v[key]
			if strings.Contains(strings.ToLower(key), "credit") {
				return malformed(path + "." + key)
			}
			if key == "provider" {
				s, ok := item.(string)
				if !ok || s != "AnyAPI" {
					return malformed(path + "." + key)
				}
			}
			if err := rejectUnsafeFields(item, path+"."+key); err != nil {
				return err
			}
		}
	}
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func record(value any, path string) (map[string]any, error) {
	raw, ok := value.(map[string]any)
	if !ok || raw == nil {
		return nil, malformed(path)
	}
	return raw, nil
}

func stringField(raw map[string]any, key, path string) (string, error) {
	value, ok := raw[key]
	if !ok {
		return "", malformed(path + "." + key)
	}
	s, ok := value.(string)
	if !ok {
		return "", malformed(path + "." + key)
	}
	return s, nil
}

func numberField(raw map[string]any, key, path string) (float64, error) {
	value, ok := raw[key]
	if !ok {
		return 0, malformed(path + "." + key)
	}
	number, ok := value.(float64)
	if !ok || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 {
		return 0, malformed(path + "." + key)
	}
	return number, nil
}

func integerField(raw map[string]any, key, path string) (int64, error) {
	number, err := numberField(raw, key, path)
	if err != nil {
		return 0, err
	}
	if math.Trunc(number) != number {
		return 0, malformed(path + "." + key)
	}
	return int64(number), nil
}

func methodField(raw map[string]any, key, path string) (string, error) {
	value, err := stringField(raw, key, path)
	if err != nil {
		return "", err
	}
	if value != "POST" {
		return "", malformed(path + "." + key)
	}
	return value, nil
}

func pathField(raw map[string]any, key, path string) (string, error) {
	value, err := stringField(raw, key, path)
	if err != nil {
		return "", err
	}
	if len(value) < 2 || !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") {
		return "", malformed(path + "." + key)
	}
	return value, nil
}

func boundedNumberField(raw map[string]any, key, path string, minimumExclusive *float64, maximumInclusive float64) (float64, error) {
	value, err := numberField(raw, key, path)
	if err != nil {
		return 0, err
	}
	if (minimumExclusive != nil && value <= *minimumExclusive) || value > maximumInclusive {
		return 0, malformed(path + "." + key)
	}
	return value, nil
}

func parseRates(value any, path string) (*RateOffer, error) {
	raw, err := record(value, path)
	if err != nil {
		return nil, err
	}
	perUnitRaw, err := record(raw["perUnitUsd"], path+".perUnitUsd")
	if err != nil {
		return nil, err
	}
	perUnitUSD := make(map[string]float64, len(perUnitRaw))
	for key := range perUnitRaw {
		number, err := numberField(perUnitRaw, key, path+".perUnitUsd")
		if err != nil {
			return nil, err
		}
		perUnitUSD[key] = number
	}
	field, err := stringField(raw, "field", path)
	if err != nil {
		return nil, err
	}
	billedUnit, err := stringField(raw, "billedUnit", path)
	if err != nil {
		return nil, err
	}
	billedPerUnit, err := integerField(raw, "billedPerUnit", path)
	if err != nil {
		return nil, err
	}
	addedBilledUnits, err := integerField(raw, "addedBilledUnits", path)
	if err != nil {
		return nil, err
	}
	return &RateOffer{
		Field:            field,
		PerUnitUSD:       perUnitUSD,
		BilledUnit:       billedUnit,
		BilledPerUnit:    billedPerUnit,
		AddedBilledUnits: addedBilledUnits,
	}, nil
}

func parseFilePrice(value any, path string) (*FilePrice, error) {
	raw, err := record(value, path)
	if err != nil {
		return nil, err
	}
	baseUSD, err := numberField(raw, "baseUsd", path)
	if err != nil {
		return nil, err
	}
	perGBUSD, err := numberField(raw, "perGbUsd", path)
	if err != nil {
		return nil, err
	}
	return &FilePrice{BaseUSD: baseUSD, PerGBUSD: perGBUSD}, nil
}

func parseOffer(value any, path string) (PricingOffer, error) {
	var offer PricingOffer
	raw, err := record(value, path)
	if err != nil {
		return offer, err
	}
	model, err := stringField(raw, "model", path)
	if err != nil {
		return offer, err
	}
	unit, err := stringField(raw, "unit", path)
	if err != nil {
		return offer, err
	}
	maxUSD, err := numberField(raw, "maxUsd", path)
	if err != nil {
		return offer, err
	}
	maxPer1KUSD, err := numberField(raw, "maxPer1kUsd", path)
	if err != nil {
		return offer, err
	}
	offer.Model = model
	offer.Unit = unit
	offer.MaxUSD = maxUSD
	offer.MaxPer1KUSD = maxPer1KUSD
	switch model {
	case "flat":
		if unit != "request" {
			return offer, malformed(path)
		}
	case "linear":
		if unit == "" {
			return offer, malformed(path + ".unit")
		}
		baseUSD, err := numberField(raw, "baseUsd", path)
		if err != nil {
			return offer, err
		}
		perUnitUSD, err := numberField(raw, "perUnitUsd", path)
		if err != nil {
			return offer, err
		}
		offer.BaseUSD = baseUSD
		offer.PerUnitUSD = perUnitUSD
		if ratesRaw, ok := raw["rates"]; ok {
			rates, err := parseRates(ratesRaw, path+".rates")
			if err != nil {
				return offer, err
			}
			offer.Rates = rates
		}
	default:
		return offer, malformed(path + ".model")
	}
	if filePriceRaw, ok := raw["filePrice"]; ok {
		filePrice, err := parseFilePrice(filePriceRaw, path+".filePrice")
		if err != nil {
			return offer, err
		}
		offer.FilePrice = filePrice
	}
	return offer, nil
}

func parsePricing(value any, path string) (DiscoveryPricing, error) {
	var pricing DiscoveryPricing
	raw, err := record(value, path)
	if err != nil {
		return pricing, err
	}
	from, err := parseOffer(raw["from"], path+".from")
	if err != nil {
		return pricing, err
	}
	failoverMaxUSD, err := numberField(raw, "failoverMaxUsd", path)
	if err != nil {
		return pricing, err
	}
	failoverMaxPer1KUSD, err := numberField(raw, "failoverMaxPer1kUsd", path)
	if err != nil {
		return pricing, err
	}
	pricing.From = from
	pricing.FailoverMaxUSD = failoverMaxUSD
	pricing.FailoverMaxPer1KUSD = failoverMaxPer1KUSD
	return pricing, nil
}

func parseExecution(value any, path string) (DiscoveryExecution, error) {
	var execution DiscoveryExecution
	raw, err := record(value, path)
	if err != nil {
		return execution, err
	}
	mode, err := stringField(raw, "mode", path)
	if err != nil {
		return execution, err
	}
	if mode != "sync" && mode != "durable" {
		return execution, malformed(path + ".mode")
	}
	execution.Mode = mode
	return execution, nil
}

func parseSource(value any, path string) (DiscoverySource, error) {
	var source DiscoverySource
	raw, err := record(value, path)
	if err != nil {
		return source, err
	}
	kind, err := stringField(raw, "kind", path)
	if err != nil {
		return source, err
	}
	if kind != "anonymous" && kind != "brand" {
		return source, malformed(path + ".kind")
	}
	id, err := stringField(raw, "id", path)
	if err != nil {
		return source, err
	}
	name, err := stringField(raw, "name", path)
	if err != nil {
		return source, err
	}
	artworkKey, err := stringField(raw, "artworkKey", path)
	if err != nil {
		return source, err
	}
	source.ID = id
	source.Name = name
	source.Kind = kind
	source.ArtworkKey = artworkKey
	return source, nil
}

func parseHealth(value any, path string) (*LaneHealth, error) {
	raw, err := record(value, path)
	if err != nil {
		return nil, err
	}
	window, err := stringField(raw, "window", path)
	if err != nil {
		return nil, err
	}
	uptimePct, err := boundedNumberField(raw, "uptimePct", path, nil, 100)
	if err != nil {
		return nil, err
	}
	latencyP50Ms, err := integerField(raw, "latencyP50Ms", path)
	if err != nil {
		return nil, err
	}
	uptimeSample, err := integerField(raw, "uptimeSample", path)
	if err != nil {
		return nil, err
	}
	latencySample, err := integerField(raw, "latencySample", path)
	if err != nil {
		return nil, err
	}
	requests, err := integerField(raw, "requests", path)
	if err != nil {
		return nil, err
	}
	servedRequests, err := integerField(raw, "servedRequests", path)
	if err != nil {
		return nil, err
	}
	return &LaneHealth{
		Window:         window,
		UptimePct:      uptimePct,
		LatencyP50Ms:   latencyP50Ms,
		UptimeSample:   uptimeSample,
		LatencySample:  latencySample,
		Requests:       requests,
		ServedRequests: servedRequests,
	}, nil
}

func parseLane(value any, path string) (DiscoveryLane, error) {
	var lane DiscoveryLane
	raw, err := record(value, path)
	if err != nil {
		return lane, err
	}
	pricing, err := parseOffer(raw["pricing"], path+".pricing")
	if err != nil {
		return lane, err
	}
	source, err := parseSource(raw["source"], path+".source")
	if err != nil {
		return lane, err
	}
	lane.Pricing = pricing
	lane.Source = source
	if healthRaw, ok := raw["health"]; ok {
		health, err := parseHealth(healthRaw, path+".health")
		if err != nil {
			return lane, err
		}
		lane.Health = health
	}
	return lane, nil
}

func parseLatency(value any, path string) (*DiscoveryLatency, error) {
	raw, err := record(value, path)
	if err != nil {
		return nil, err
	}
	basis, err := stringField(raw, "basis", path)
	if err != nil {
		return nil, err
	}
	if basis != "service_time_excludes_caller_requested_delay" {
		return nil, malformed(path + ".basis")
	}
	sample, err := integerField(raw, "sample", path)
	if err != nil {
		return nil, err
	}
	if sample < 1 {
		return nil, malformed(path + ".sample")
	}
	window, err := stringField(raw, "window", path)
	if err != nil {
		return nil, err
	}
	p50, err := integerField(raw, "p50Ms", path)
	if err != nil {
		return nil, err
	}
	p95, err := integerField(raw, "p95Ms", path)
	if err != nil {
		return nil, err
	}
	p99, err := integerField(raw, "p99Ms", path)
	if err != nil {
		return nil, err
	}
	return &DiscoveryLatency{
		Window: window,
		P50Ms:  p50,
		P95Ms:  p95,
		P99Ms:  p99,
		Sample: sample,
		Basis:  basis,
	}, nil
}

func parseProvider(raw map[string]any, path string) error {
	value, ok := raw["provider"]
	if !ok {
		return malformed(path + ".provider")
	}
	s, ok := value.(string)
	if !ok || s != "AnyAPI" {
		return malformed(path + ".provider")
	}
	return nil
}

func parseHighlight(value any, path string) (HighlightField, error) {
	var field HighlightField
	raw, err := record(value, path)
	if err != nil {
		return field, err
	}
	fieldPath, err := stringField(raw, "path", path)
	if err != nil {
		return field, err
	}
	fieldType, err := stringField(raw, "type", path)
	if err != nil {
		return field, err
	}
	field.Path = fieldPath
	field.Type = fieldType
	if _, ok := raw["why"]; ok {
		why, err := stringField(raw, "why", path)
		if err != nil {
			return field, err
		}
		field.Why = why
	}
	return field, nil
}

func mapCatalogEntry(rawValue any) (CatalogEntry, error) {
	var entry CatalogEntry
	if err := rejectUnsafeFields(rawValue, "api"); err != nil {
		return entry, err
	}
	value, err := record(rawValue, "api")
	if err != nil {
		return entry, err
	}
	lanesRaw, ok := value["lanes"].([]any)
	if !ok {
		return entry, malformed("api.lanes")
	}
	entry.ID, err = stringField(value, "id", "api")
	if err != nil {
		return entry, err
	}
	entry.Slug, err = stringField(value, "slug", "api")
	if err != nil {
		return entry, err
	}
	entry.Category, err = stringField(value, "category", "api")
	if err != nil {
		return entry, err
	}
	entry.Name, err = stringField(value, "name", "api")
	if err != nil {
		return entry, err
	}
	entry.Description, err = stringField(value, "description", "api")
	if err != nil {
		return entry, err
	}
	entry.Method, err = methodField(value, "method", "api")
	if err != nil {
		return entry, err
	}
	entry.Path, err = pathField(value, "path", "api")
	if err != nil {
		return entry, err
	}
	entry.Execution, err = parseExecution(value["execution"], "api.execution")
	if err != nil {
		return entry, err
	}
	if err := parseProvider(value, "api"); err != nil {
		return entry, err
	}
	entry.Provider = "AnyAPI"
	entry.Pricing, err = parsePricing(value["pricing"], "api.pricing")
	if err != nil {
		return entry, err
	}
	entry.Lanes = make([]DiscoveryLane, len(lanesRaw))
	for i, laneRaw := range lanesRaw {
		lane, err := parseLane(laneRaw, "api.lanes["+itoa(i)+"]")
		if err != nil {
			return entry, err
		}
		entry.Lanes[i] = lane
	}
	if heavyRaw, ok := value["heavy"]; ok {
		heavy, ok := heavyRaw.(bool)
		if !ok {
			return entry, malformed("api.heavy")
		}
		entry.Heavy = heavy
	}
	tryEligible, ok := value["tryEligible"].(bool)
	if !ok {
		return entry, malformed("api.tryEligible")
	}
	entry.TryEligible = tryEligible
	if raw, ok := value["tryMaxItems"]; ok {
		tryMaxItems, err := integerField(value, "tryMaxItems", "api")
		if err != nil {
			return entry, err
		}
		if tryMaxItems < 1 {
			return entry, malformed("api.tryMaxItems")
		}
		_ = raw
		entry.TryMaxItems = &tryMaxItems
	}
	if failoverRaw, ok := value["failover"]; ok {
		failover, ok := failoverRaw.(bool)
		if !ok {
			return entry, malformed("api.failover")
		}
		entry.Failover = &failover
	}
	if excludesRaw, ok := value["excludesCallerDelay"]; ok {
		excludes, ok := excludesRaw.(bool)
		if !ok {
			return entry, malformed("api.excludesCallerDelay")
		}
		entry.ExcludesCallerDelay = &excludes
	}
	if schemaRaw, ok := value["inputSchema"]; ok {
		schema, err := record(schemaRaw, "api.inputSchema")
		if err != nil {
			return entry, err
		}
		entry.InputSchema = schema
	}
	if schemaRaw, ok := value["outputSchema"]; ok {
		schema, err := record(schemaRaw, "api.outputSchema")
		if err != nil {
			return entry, err
		}
		entry.OutputSchema = schema
	}
	if latencyRaw, ok := value["latency"]; ok {
		if latencyRaw == nil {
			entry.Latency = nil
		} else {
			latency, err := parseLatency(latencyRaw, "api.latency")
			if err != nil {
				return entry, err
			}
			entry.Latency = latency
		}
	}
	return entry, nil
}

func mapCatalogDetail(rawValue any) (CatalogEntry, error) {
	entry, err := mapCatalogEntry(rawValue)
	if err != nil {
		return entry, err
	}
	value, err := record(rawValue, "api")
	if err != nil {
		return entry, err
	}
	if _, ok := value["inputSchema"]; !ok {
		return entry, malformed("api.inputSchema")
	}
	if _, ok := value["outputSchema"]; !ok {
		return entry, malformed("api.outputSchema")
	}
	if _, ok := value["latency"]; !ok {
		return entry, malformed("api.latency")
	}
	return entry, nil
}

func mapCatalogList(rawValue any) ([]CatalogEntry, error) {
	if err := rejectUnsafeFields(rawValue, "catalog"); err != nil {
		return nil, err
	}
	envelope, err := record(rawValue, "catalog")
	if err != nil {
		return nil, err
	}
	apisRaw, ok := envelope["apis"].([]any)
	if !ok {
		return nil, malformed("catalog.apis")
	}
	entries := make([]CatalogEntry, len(apisRaw))
	for i, apiRaw := range apisRaw {
		entry, err := mapCatalogEntry(apiRaw)
		if err != nil {
			return nil, err
		}
		entries[i] = entry
	}
	return entries, nil
}

func mapSearchResult(rawValue any, path string) (CatalogSearchResult, error) {
	var result CatalogSearchResult
	raw, err := record(rawValue, path)
	if err != nil {
		return result, err
	}
	result.Slug, err = stringField(raw, "slug", path)
	if err != nil {
		return result, err
	}
	result.PlatformID, err = stringField(raw, "platformId", path)
	if err != nil {
		return result, err
	}
	result.Name, err = stringField(raw, "name", path)
	if err != nil {
		return result, err
	}
	result.Description, err = stringField(raw, "description", path)
	if err != nil {
		return result, err
	}
	result.Category, err = stringField(raw, "category", path)
	if err != nil {
		return result, err
	}
	result.Method, err = methodField(raw, "method", path)
	if err != nil {
		return result, err
	}
	result.Path, err = pathField(raw, "path", path)
	if err != nil {
		return result, err
	}
	result.Execution, err = parseExecution(raw["execution"], path+".execution")
	if err != nil {
		return result, err
	}
	if err := parseProvider(raw, path); err != nil {
		return result, err
	}
	result.Provider = "AnyAPI"
	result.Pricing, err = parsePricing(raw["pricing"], path+".pricing")
	if err != nil {
		return result, err
	}
	failover, ok := raw["failover"].(bool)
	if !ok {
		return result, malformed(path + ".failover")
	}
	result.Failover = failover
	var zero float64
	result.Relevance, err = boundedNumberField(raw, "relevance", path, &zero, 1)
	if err != nil {
		return result, err
	}
	if _, ok := raw["tryMaxItems"]; ok {
		tryMaxItems, err := integerField(raw, "tryMaxItems", path)
		if err != nil {
			return result, err
		}
		if tryMaxItems < 1 {
			return result, malformed(path + ".tryMaxItems")
		}
		result.TryMaxItems = &tryMaxItems
	}
	if excludesRaw, ok := raw["excludesCallerDelay"]; ok {
		excludes, ok := excludesRaw.(bool)
		if !ok {
			return result, malformed(path + ".excludesCallerDelay")
		}
		result.ExcludesCallerDelay = &excludes
	}
	if highlightRaw, ok := raw["highlightFields"]; ok {
		highlightList, ok := highlightRaw.([]any)
		if !ok {
			return result, malformed(path + ".highlightFields")
		}
		result.HighlightFields = make([]HighlightField, len(highlightList))
		for i, fieldRaw := range highlightList {
			field, err := parseHighlight(fieldRaw, path+".highlightFields["+itoa(i)+"]")
			if err != nil {
				return result, err
			}
			result.HighlightFields[i] = field
		}
	}
	return result, nil
}

func mapCatalogSearch(rawValue any) (*CatalogSearchResults, error) {
	if err := rejectUnsafeFields(rawValue, "search"); err != nil {
		return nil, err
	}
	envelope, err := record(rawValue, "search")
	if err != nil {
		return nil, err
	}
	resultsRaw, ok := envelope["results"].([]any)
	if !ok {
		return nil, malformed("search.results")
	}
	ranking, err := stringField(envelope, "ranking", "search")
	if err != nil {
		return nil, err
	}
	if ranking != "semantic" && ranking != "keyword" {
		return nil, malformed("search.ranking")
	}
	total, err := integerField(envelope, "total", "search")
	if err != nil {
		return nil, err
	}
	results := make([]CatalogSearchResult, len(resultsRaw))
	for i, rowRaw := range resultsRaw {
		row, err := mapSearchResult(rowRaw, "search.results["+itoa(i)+"]")
		if err != nil {
			return nil, err
		}
		results[i] = row
	}
	return &CatalogSearchResults{Results: results, Total: total, Ranking: ranking}, nil
}
