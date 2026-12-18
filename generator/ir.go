package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// IR is the normalized intermediate representation shared by the emitter and tests.
// It mirrors the contract in getanyapi-com/sdks SPEC.md sections 1.1-1.5.
type IR struct {
	Version        int         `json:"version"`
	GeneratedFrom  string      `json:"generatedFrom,omitempty"`
	OpenapiVersion string      `json:"openapiVersion"`
	BaseURL        string      `json:"baseUrl"`
	Warnings       []IRWarning `json:"warnings,omitempty"`
	SKUs           []SKU       `json:"skus"`
}

type IRWarning struct {
	Kind    string `json:"kind"`
	Slug    string `json:"slug"`
	Message string `json:"message"`
}

type SKU struct {
	Slug           string       `json:"slug"`
	Platform       string       `json:"platform"`
	Action         string       `json:"action"`
	OperationID    string       `json:"operationId"`
	Name           string       `json:"name"`
	Category       string       `json:"category"`
	Description    string       `json:"description"`
	TSNamespace    string       `json:"tsNamespace"`
	TSMethod       string       `json:"tsMethod"`
	TSIterMethod   *string      `json:"tsIterMethod"`
	PyNamespace    string       `json:"pyNamespace"`
	PyMethod       string       `json:"pyMethod"`
	PyIterMethod   *string      `json:"pyIterMethod"`
	InputTypeName  string       `json:"inputTypeName"`
	OutputTypeName string       `json:"outputTypeName"`
	Example        any          `json:"example"`
	Input          *SchemaNode  `json:"input"`
	Output         OutputSchema `json:"output"`
	Pagination     Pagination   `json:"pagination"`
}

type OutputSchema struct {
	Envelope string      `json:"envelope"`
	Data     *SchemaNode `json:"data"`
}

type Pagination struct {
	Paginated        bool    `json:"paginated"`
	ItemsField       *string `json:"itemsField"`
	CursorInputField *string `json:"cursorInputField"`
	NextCursorField  *string `json:"nextCursorField"`
}

type SchemaNode struct {
	Kind string `json:"kind"`

	Description string `json:"description,omitempty"`
	Nullable    bool   `json:"nullable,omitempty"`

	// Object fields.
	Properties   map[string]*SchemaNode `json:"properties,omitempty"`
	PropertyKeys []string               `json:"-"`
	Required     []string               `json:"required,omitempty"`
	Open         bool                   `json:"open,omitempty"`
	MustPopulate []string               `json:"mustPopulate,omitempty"`

	// Array fields.
	Items *SchemaNode `json:"items,omitempty"`

	// String fields.
	Enum    []string `json:"enum,omitempty"`
	Format  string   `json:"format,omitempty"`
	Default any      `json:"default,omitempty"`

	// Numeric fields.
	Minimum *float64 `json:"minimum,omitempty"`
	Maximum *float64 `json:"maximum,omitempty"`

	// HasDefault records whether a default key was present (including explicit null).
	HasDefault bool `json:"-"`
}

var (
	dashSpaced   = regexp.MustCompile("[ \\t]*[\\x{2014}\\x{2013}][ \\t]*")
	dashAny      = regexp.MustCompile("[\\x{2014}\\x{2013}]")
	trailSpace   = regexp.MustCompile("[ \\t]+$")
	gatewayNotes = regexp.MustCompile("(?s)\\s*\\*\\*(?:Price|Routing):\\*\\*.*$")
)

func normalizeDashes(input string) string {
	out := dashSpaced.ReplaceAllStringFunc(input, func(match string) string {
		before := len(match) > 0 && (match[0] == ' ' || match[0] == '\t')
		after := len(match) > 0 && (match[len(match)-1] == ' ' || match[len(match)-1] == '\t')
		switch {
		case before && after:
			return " - "
		case before:
			return " -"
		case after:
			return "- "
		default:
			return "-"
		}
	})
	out = dashAny.ReplaceAllString(out, "-")
	return trailSpace.ReplaceAllString(out, "")
}

func stripGatewayNotes(description string) string {
	return strings.TrimSpace(gatewayNotes.ReplaceAllString(description, ""))
}

func buildIRFromDocuments(openapiValue, catalogValue any) (*IR, error) {
	catalog, err := indexCatalog(catalogValue)
	if err != nil {
		return nil, err
	}
	openapi, ok := openapiValue.(*orderedMap)
	if !ok || openapi == nil {
		return nil, fmt.Errorf("openapi snapshot: expected an object")
	}
	paths := openapi.Map("paths")
	if paths == nil {
		paths = &orderedMap{Values: map[string]any{}}
	}

	warnings := make([]IRWarning, 0)
	skus := make([]SKU, 0)
	for _, path := range paths.Keys {
		if !strings.HasPrefix(path, "/v1/run/") {
			continue
		}
		pathItem := paths.Map(path)
		if pathItem == nil || isStaged(pathItem) {
			continue
		}
		slug := strings.TrimPrefix(path, "/v1/run/")
		sku, skuWarnings, err := extractSKU(slug, pathItem, catalog)
		if err != nil {
			return nil, err
		}
		warnings = append(warnings, skuWarnings...)
		skus = append(skus, sku)
	}

	sort.Slice(skus, func(i, j int) bool { return skus[i].Slug < skus[j].Slug })
	sort.Slice(warnings, func(i, j int) bool {
		if warnings[i].Slug != warnings[j].Slug {
			return warnings[i].Slug < warnings[j].Slug
		}
		return warnings[i].Kind < warnings[j].Kind
	})
	if err := detectCollisions(skus); err != nil {
		return nil, err
	}

	info := openapi.Map("info")
	servers := asSlice(mustGet(openapi, "servers"))
	baseURL := "https://api.getanyapi.com"
	if len(servers) > 0 {
		if first := asMap(servers[0]); first != nil {
			if u, ok := first.String("url"); ok && u != "" {
				baseURL = u
			}
		}
	}
	openapiVersion := ""
	if info != nil {
		openapiVersion, _ = info.String("version")
	}
	ir := &IR{
		Version:        1,
		GeneratedFrom:  "openapi.json snapshot",
		OpenapiVersion: openapiVersion,
		BaseURL:        baseURL,
		SKUs:           skus,
	}
	if len(warnings) > 0 {
		ir.Warnings = warnings
	}
	return ir, nil
}

func mustGet(m *orderedMap, key string) any {
	if m == nil {
		return nil
	}
	v, _ := m.Get(key)
	return v
}

func isStaged(pathItem *orderedMap) bool {
	post := pathItem.Map("post")
	if post == nil {
		return false
	}
	v, _ := post.String("x-anyapi-availability")
	return v == "staged"
}

type catalogEntry struct {
	slug     string
	category string
	provider string
}

func indexCatalog(raw any) (map[string]catalogEntry, error) {
	root, ok := raw.(*orderedMap)
	if !ok || root == nil {
		return nil, fmt.Errorf("catalog snapshot: expected an object envelope")
	}
	entriesRaw, ok := root.Get("apis")
	if !ok {
		return nil, fmt.Errorf("catalog snapshot: expected an apis array")
	}
	entries, ok := entriesRaw.([]any)
	if !ok {
		return nil, fmt.Errorf("catalog snapshot: expected an apis array")
	}
	out := make(map[string]catalogEntry, len(entries))
	for i, value := range entries {
		entryMap, ok := value.(*orderedMap)
		if !ok || entryMap == nil {
			return nil, fmt.Errorf("catalog snapshot: apis[%d] is not an object", i)
		}
		slug, ok := entryMap.String("slug")
		if !ok || slug == "" {
			return nil, fmt.Errorf("catalog snapshot: apis[%d].slug is missing", i)
		}
		category, _ := entryMap.String("category")
		provider, _ := entryMap.String("provider")
		out[slug] = catalogEntry{slug: slug, category: category, provider: provider}
	}
	return out, nil
}

func extractSKU(slug string, pathItem *orderedMap, catalog map[string]catalogEntry) (SKU, []IRWarning, error) {
	op := pathItem.Map("post")
	if op == nil {
		return SKU{}, nil, fmt.Errorf("SKU %s: missing post operation", slug)
	}
	dot := strings.Index(slug, ".")
	platform := slug
	action := ""
	if dot >= 0 {
		platform = slug[:dot]
		action = slug[dot+1:]
	}

	operationID, ok := op.String("operationId")
	if !ok || operationID == "" {
		operationID = regexp.MustCompile("[^A-Za-z0-9]").ReplaceAllString(slug, "_")
	}
	summary, _ := op.String("summary")
	name := normalizeDashes(summary)
	descriptionRaw, _ := op.String("description")
	description := stripGatewayNotes(normalizeDashes(descriptionRaw))

	inputSchemaRaw := getInputSchema(op)
	input := toSchemaNode(inputSchemaRaw)
	if input.Kind != "object" {
		return SKU{}, nil, fmt.Errorf("SKU %s: input schema is not an object (kind=%s)", slug, input.Kind)
	}
	example := plain(extractExample(op, inputSchemaRaw))

	crackedData, bare, err := crackEnvelope(op)
	if err != nil {
		return SKU{}, nil, fmt.Errorf("SKU %s: %w", slug, err)
	}
	data := toSchemaNode(crackedData)
	envelope := "found-data"
	if bare {
		envelope = "bare"
	}

	entry, ok := catalog[slug]
	if !ok {
		return SKU{}, nil, fmt.Errorf("SKU %s: missing catalog discovery entry", slug)
	}
	if entry.provider != "AnyAPI" {
		return SKU{}, nil, fmt.Errorf("SKU %s: discovery provider must be AnyAPI", slug)
	}
	category := normalizeDashes(entry.category)
	pagination := detectPagination(input, data)

	warnings := make([]IRWarning, 0)
	if input.Kind == "object" {
		if _, hasCursor := input.Properties["cursor"]; hasCursor && !pagination.Paginated {
			warnings = append(warnings, IRWarning{
				Kind:    "dead-cursor",
				Slug:    slug,
				Message: "accepts a cursor input but our pagination rules do not wire it (no string cursor + nextCursor pair)",
			})
		}
	}

	pascal := pascalFromOperationID(operationID)
	var tsIter *string
	var pyIter *string
	if pagination.Paginated && pagination.ItemsField != nil {
		v := "iter" + pascalFromAction(action)
		tsIter = &v
		pv := pySafe("iter_" + action)
		pyIter = &pv
	}
	inputName := pascal + "Input"
	outputName := pascal + "Data"
	return SKU{
		Slug:           slug,
		Platform:       platform,
		Action:         action,
		OperationID:    operationID,
		Name:           name,
		Category:       category,
		Description:    description,
		TSNamespace:    camelCase(platform),
		TSMethod:       camelCase(action),
		TSIterMethod:   tsIter,
		PyNamespace:    pySafe(snakeCase(platform)),
		PyMethod:       pySafe(snakeCase(action)),
		PyIterMethod:   pyIter,
		InputTypeName:  inputName,
		OutputTypeName: outputName,
		Example:        example,
		Input:          input,
		Output:         OutputSchema{Envelope: envelope, Data: data},
		Pagination:     pagination,
	}, warnings, nil
}

func getInputSchema(op *orderedMap) *orderedMap {
	rb := op.Map("requestBody")
	if rb == nil {
		return &orderedMap{Values: map[string]any{}}
	}
	content := rb.Map("content")
	if content == nil {
		return &orderedMap{Values: map[string]any{}}
	}
	jsonContent := content.Map("application/json")
	if jsonContent == nil {
		return &orderedMap{Values: map[string]any{}}
	}
	schema := jsonContent.Map("schema")
	if schema == nil {
		return &orderedMap{Values: map[string]any{}}
	}
	return schema
}

func extractExample(op *orderedMap, inputSchema *orderedMap) any {
	if v, ok := inputSchema.Get("example"); ok && v != nil {
		return v
	}
	rb := op.Map("requestBody")
	if rb == nil {
		return nil
	}
	content := rb.Map("content")
	if content == nil {
		return nil
	}
	jsonContent := content.Map("application/json")
	if jsonContent == nil {
		return nil
	}
	if v, ok := jsonContent.Get("example"); ok && v != nil {
		return v
	}
	return nil
}

func crackEnvelope(op *orderedMap) (*orderedMap, bool, error) {
	responses := op.Map("responses")
	if responses == nil {
		return nil, false, fmt.Errorf("missing responses")
	}
	ok := responses.Map("200")
	if ok == nil {
		return nil, false, fmt.Errorf("missing 200 response")
	}
	content := ok.Map("content")
	if content == nil {
		return nil, false, fmt.Errorf("missing 200 response content")
	}
	jsonContent := content.Map("application/json")
	if jsonContent == nil {
		return nil, false, fmt.Errorf("missing 200 application/json response")
	}
	schema := jsonContent.Map("schema")
	if schema == nil {
		return nil, false, fmt.Errorf("missing 200 response schema")
	}
	props := schema.Map("properties")
	if props == nil {
		return nil, false, fmt.Errorf("missing 200 response properties")
	}
	output := props.Map("output")
	if output == nil {
		output = &orderedMap{Values: map[string]any{}}
	}
	output = collapseNullableOutput(output)
	outProps := output.Map("properties")
	if outProps == nil {
		outProps = &orderedMap{Values: map[string]any{}}
	}
	data := outProps.Map("data")
	required := stringSliceValue(mustGet(output, "required"))
	isFoundData := data != nil && contains(required, "found") && contains(required, "data")
	if !isFoundData {
		return output, true, nil
	}
	oneOf := asSlice(mustGet(data, "oneOf"))
	if len(oneOf) > 0 {
		for _, branch := range oneOf {
			bm := asMap(branch)
			if bm == nil {
				continue
			}
			if typ, _ := bm.String("type"); typ != "null" {
				return bm, false, nil
			}
		}
	}
	return data, false, nil
}

func collapseNullableOutput(output *orderedMap) *orderedMap {
	branchesRaw := asSlice(mustGet(output, "anyOf"))
	if len(branchesRaw) == 0 {
		return output
	}
	schemas := make([]*orderedMap, 0, len(branchesRaw))
	for _, b := range branchesRaw {
		bm := asMap(b)
		if bm == nil {
			return output
		}
		schemas = append(schemas, bm)
	}
	nonNull := make([]*orderedMap, 0, len(schemas))
	for _, branch := range schemas {
		if typ, _ := branch.String("type"); typ != "null" {
			nonNull = append(nonNull, branch)
		}
	}
	hasNull := len(nonNull) != len(schemas)
	if hasNull && len(nonNull) == 1 {
		return nonNull[0]
	}
	return output
}

func detectPagination(input, data *SchemaNode) Pagination {
	empty := Pagination{}
	if input == nil || input.Kind != "object" {
		return empty
	}
	cursor, hasCursor := input.Properties["cursor"]
	if !hasCursor || cursor.Kind != "string" {
		return empty
	}
	if data == nil || data.Kind != "object" {
		return empty
	}
	if _, hasNext := data.Properties["nextCursor"]; !hasNext {
		return empty
	}
	var itemsField *string
	for _, key := range data.PropertyKeys {
		if node := data.Properties[key]; node != nil && node.Kind == "array" {
			k := key
			itemsField = &k
			break
		}
	}
	cursorInput := "cursor"
	nextCursor := "nextCursor"
	return Pagination{
		Paginated:        true,
		ItemsField:       itemsField,
		CursorInputField: &cursorInput,
		NextCursorField:  &nextCursor,
	}
}

func collapseType(rawType any) (typ any, nullable bool) {
	items, isArray := rawType.([]any)
	if !isArray {
		return rawType, false
	}
	nonNull := make([]any, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok && s == "null" {
			nullable = true
			continue
		}
		if s, ok := item.(string); ok {
			nonNull = append(nonNull, s)
		} else {
			nonNull = append(nonNull, item)
		}
	}
	if len(nonNull) == 1 {
		return nonNull[0], nullable
	}
	return nil, false
}

func toSchemaNode(raw *orderedMap) *SchemaNode {
	if raw == nil {
		raw = &orderedMap{Values: map[string]any{}}
	}
	typValue, _ := raw.Get("type")
	typValue, nullable := collapseType(typValue)
	typ, hasType := typValue.(string)
	if !hasType {
		hasType = false
	}
	var desc string
	if d, ok := raw.String("description"); ok {
		desc = normalizeDashes(d)
	}

	propsRaw := raw.Map("properties")
	itemsRaw := raw.Map("items")
	if !hasType && propsRaw == nil && itemsRaw == nil {
		return &SchemaNode{Kind: "unknown", Description: desc, Nullable: nullable}
	}
	if !hasType {
		if propsRaw != nil {
			typ = "object"
			hasType = true
		} else if itemsRaw != nil {
			typ = "array"
			hasType = true
		} else {
			return &SchemaNode{Kind: "unknown", Description: desc, Nullable: nullable}
		}
	}

	switch typ {
	case "object":
		props := make(map[string]*SchemaNode)
		keys := make([]string, 0)
		mustPopulate := make([]string, 0)
		if propsRaw != nil {
			for _, key := range propsRaw.Keys {
				child := propsRaw.Map(key)
				if child == nil {
					child = &orderedMap{Values: map[string]any{}}
				}
				if flag, _ := child.Get("x-anyapi-must-populate"); flag == true {
					mustPopulate = append(mustPopulate, key)
				}
				props[key] = toSchemaNode(child)
				keys = append(keys, key)
			}
		}
		required := stringSliceValue(mustGet(raw, "required"))
		open := true
		if v, ok := raw.Get("additionalProperties"); ok {
			if b, isBool := v.(bool); isBool && !b {
				open = false
			}
		}
		node := &SchemaNode{
			Kind:         "object",
			Description:  desc,
			Nullable:     nullable,
			Properties:   props,
			PropertyKeys: keys,
			Required:     required,
			Open:         open,
		}
		if len(mustPopulate) > 0 {
			node.MustPopulate = mustPopulate
		}
		return node
	case "array":
		return &SchemaNode{
			Kind:        "array",
			Description: desc,
			Nullable:    nullable,
			Items:       toSchemaNode(itemsRaw),
		}
	case "string":
		node := &SchemaNode{
			Kind:        "string",
			Description: desc,
			Nullable:    nullable,
		}
		if enumRaw, ok := raw.Get("enum"); ok {
			if list, ok := enumRaw.([]any); ok {
				node.Enum = make([]string, 0, len(list))
				for _, item := range list {
					node.Enum = append(node.Enum, stringify(item))
				}
			}
		}
		if format, ok := raw.String("format"); ok {
			node.Format = format
		}
		if def, ok := raw.Get("default"); ok {
			node.HasDefault = true
			node.Default = plain(def)
		}
		return node
	case "integer", "number":
		node := &SchemaNode{Kind: typ, Description: desc, Nullable: nullable}
		if v, ok := raw.Get("minimum"); ok {
			if f, ok := asFloat(v); ok {
				node.Minimum = &f
			}
		}
		if v, ok := raw.Get("maximum"); ok {
			if f, ok := asFloat(v); ok {
				node.Maximum = &f
			}
		}
		if def, ok := raw.Get("default"); ok {
			node.HasDefault = true
			node.Default = plain(def)
		}
		return node
	case "boolean":
		node := &SchemaNode{Kind: "boolean", Description: desc, Nullable: nullable}
		if def, ok := raw.Get("default"); ok {
			node.HasDefault = true
			node.Default = plain(def)
		}
		return node
	case "null":
		return &SchemaNode{Kind: "null", Description: desc}
	default:
		if propsRaw != nil {
			return &SchemaNode{Kind: "object", Description: desc, Nullable: nullable, Properties: map[string]*SchemaNode{}, PropertyKeys: []string{}, Open: true}
		}
		if itemsRaw != nil {
			return &SchemaNode{Kind: "array", Description: desc, Nullable: nullable, Items: toSchemaNode(itemsRaw)}
		}
		return &SchemaNode{Kind: "unknown", Description: desc, Nullable: nullable}
	}
}

func stringify(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return fmt.Sprintf("%v", x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", x)
	}
}

func stringSliceValue(v any) []string {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, needle string) bool {
	for _, item := range list {
		if item == needle {
			return true
		}
	}
	return false
}

func detectCollisions(skus []SKU) error {
	tsNS := make(map[string]string)
	pyNS := make(map[string]string)
	tsMethods := make(map[string]string)
	pyMethods := make(map[string]string)
	for _, s := range skus {
		if prev, ok := tsNS[s.TSNamespace]; ok && prev != s.Platform {
			return fmt.Errorf("TS namespace collision: %q from platforms %q and %q", s.TSNamespace, prev, s.Platform)
		}
		tsNS[s.TSNamespace] = s.Platform
		if prev, ok := pyNS[s.PyNamespace]; ok && prev != s.Platform {
			return fmt.Errorf("Python namespace collision: %q from platforms %q and %q", s.PyNamespace, prev, s.Platform)
		}
		pyNS[s.PyNamespace] = s.Platform
		tsKey := s.TSNamespace + "." + s.TSMethod
		if prev, ok := tsMethods[tsKey]; ok {
			return fmt.Errorf("TS method collision: %q from slugs %q and %q", tsKey, prev, s.Slug)
		}
		tsMethods[tsKey] = s.Slug
		pyKey := s.PyNamespace + "." + s.PyMethod
		if prev, ok := pyMethods[pyKey]; ok {
			return fmt.Errorf("Python method collision: %q from slugs %q and %q", pyKey, prev, s.Slug)
		}
		pyMethods[pyKey] = s.Slug
	}
	return nil
}

// Naming helpers ported from getanyapi-com/sdks generator/src/naming.ts (SPEC 1.5).
func camelCase(segment string) string {
	parts := strings.Split(segment, "_")
	out := ""
	for _, part := range parts {
		if part == "" {
			continue
		}
		if out == "" {
			out += strings.ToLower(part)
		} else {
			out += titleFirst(part)
		}
	}
	if len(out) > 0 && out[0] >= '0' && out[0] <= '9' {
		out = "_" + out
	}
	return out
}

func snakeCase(segment string) string { return segment }

var pyReserved = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true, "assert": true,
	"async": true, "await": true, "break": true, "class": true, "continue": true, "def": true,
	"del": true, "elif": true, "else": true, "except": true, "finally": true, "for": true,
	"from": true, "global": true, "if": true, "import": true, "in": true, "is": true,
	"lambda": true, "nonlocal": true, "not": true, "or": true, "pass": true, "raise": true,
	"return": true, "try": true, "while": true, "with": true, "yield": true,
	"match": true, "case": true, "type": true,
}

func pySafe(name string) string {
	if pyReserved[name] {
		return name + "_"
	}
	return name
}

func pascalFromOperationID(operationID string) string {
	parts := regexp.MustCompile("[^A-Za-z0-9]+").Split(operationID, -1)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, titleFirst(part))
		}
	}
	return strings.Join(out, "")
}

func titleFirst(part string) string {
	if part == "" {
		return part
	}
	return strings.ToUpper(part[:1]) + part[1:]
}

func pascalFromAction(action string) string {
	parts := strings.Split(action, "_")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, titleFirst(part))
		}
	}
	return strings.Join(out, "")
}
