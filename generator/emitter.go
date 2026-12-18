package main

import (
	"fmt"
	"go/format"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type typeDef struct {
	name string
	body string
}

type emitter struct {
	ir       *IR
	header   string
	used     map[string]bool
	typeName map[*SchemaNode]string
	defs     []typeDef

	// paginationItems maps sku slug to the resolved Go item type for its iterator.
	paginationItems map[string]string
}

func newEmitter(ir *IR, header string) *emitter {
	return &emitter{
		ir:              ir,
		header:          header,
		used:            make(map[string]bool),
		typeName:        make(map[*SchemaNode]string),
		paginationItems: make(map[string]string),
	}
}

var goInitialisms = map[string]string{
	"API": "API", "ASCII": "ASCII", "ASIN": "ASIN", "CLI": "CLI", "CPU": "CPU",
	"CSS": "CSS", "DNS": "DNS", "EOF": "EOF", "GUID": "GUID", "HTML": "HTML",
	"HTTP": "HTTP", "HTTPS": "HTTPS", "ID": "ID", "IP": "IP", "JQ": "JQ",
	"JSON": "JSON", "JWT": "JWT", "MCP": "MCP", "QPS": "QPS", "RAM": "RAM",
	"RPC": "RPC", "SDK": "SDK", "SEO": "SEO", "SKU": "SKU", "SLA": "SLA",
	"SMTP": "SMTP", "SQL": "SQL", "SSH": "SSH", "TCP": "TCP", "TLS": "TLS",
	"TTL": "TTL", "UDP": "UDP", "UI": "UI", "UID": "UID", "URI": "URI",
	"URL": "URL", "USD": "USD", "UTF8": "UTF8", "UUID": "UUID", "VM": "VM",
	"XML": "XML", "XMPP": "XMPP", "XSRF": "XSRF", "XSS": "XSS",
}

func splitWords(s string) []string {
	runes := []rune(s)
	words := make([]string, 0, 2)
	cur := make([]rune, 0, 8)
	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}
	isSeparator := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}
	for i, r := range runes {
		if isSeparator(r) {
			flush()
			continue
		}
		if len(cur) > 0 {
			prev := cur[len(cur)-1]
			var next rune
			if i+1 < len(runes) {
				next = runes[i+1]
			}
			if unicode.IsUpper(r) {
				if unicode.IsLower(prev) || unicode.IsDigit(prev) {
					flush()
				} else if unicode.IsUpper(prev) && next != 0 && unicode.IsLower(next) {
					flush()
				}
			}
		}
		cur = append(cur, r)
	}
	flush()
	return words
}

func pascalName(s string) string {
	words := splitWords(s)
	var b strings.Builder
	for _, word := range words {
		if word == "" {
			continue
		}
		upper := strings.ToUpper(word)
		if rep, ok := goInitialisms[upper]; ok {
			b.WriteString(rep)
			continue
		}
		if len(upper) > 1 && strings.HasSuffix(upper, "S") {
			if rep, ok := goInitialisms[upper[:len(upper)-1]]; ok {
				b.WriteString(rep + "s")
				continue
			}
		}
		runes := []rune(word)
		allUpper := true
		for _, r := range runes {
			if unicode.IsLetter(r) && !unicode.IsUpper(r) {
				allUpper = false
				break
			}
		}
		runes[0] = unicode.ToUpper(runes[0])
		if allUpper && len(runes) > 1 {
			for i := 1; i < len(runes); i++ {
				runes[i] = unicode.ToLower(runes[i])
			}
		}
		b.WriteString(string(runes))
	}
	out := b.String()
	if out == "" {
		return "X"
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "X" + out
	}
	return out
}

func singularPascal(prop string) string {
	if len(prop) > 1 && strings.HasSuffix(prop, "s") {
		prop = prop[:len(prop)-1]
	}
	if prop == "" {
		return "Item"
	}
	return pascalName(prop)
}

func validGoIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) {
			continue
		}
		if i > 0 && unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}

func isNormalStruct(node *SchemaNode) bool {
	if node == nil || node.Kind != "object" || len(node.Properties) == 0 || len(node.PropertyKeys) == 0 {
		return false
	}
	for _, key := range node.PropertyKeys {
		if !validGoIdent(key) {
			return false
		}
	}
	return true
}

func isNilableGoType(t string) bool {
	return t == "any" || strings.HasPrefix(t, "[]") || strings.HasPrefix(t, "map[") || strings.HasPrefix(t, "*")
}

func (e *emitter) claimName(base string) string {
	if base == "" {
		base = "Item"
	}
	if !e.used[base] {
		e.used[base] = true
		return base
	}
	for n := 2; ; n++ {
		candidate := base + strconv.Itoa(n)
		if !e.used[candidate] {
			e.used[candidate] = true
			return candidate
		}
	}
}

func (e *emitter) registerRoot(node *SchemaNode, name string) error {
	if node == nil {
		return fmt.Errorf("missing root schema for %s", name)
	}
	if e.used[name] {
		return fmt.Errorf("duplicate generated type name %s", name)
	}
	e.used[name] = true
	e.typeName[node] = name
	return nil
}

func (e *emitter) opBase(sku *SKU) string {
	base := strings.TrimSuffix(sku.InputTypeName, "Input")
	if base == "" {
		return pascalName(sku.OperationID)
	}
	return base
}

func (e *emitter) prepareSKU(sku *SKU) error {
	if err := e.registerRoot(sku.Input, sku.InputTypeName); err != nil {
		return err
	}
	if err := e.registerRoot(sku.Output.Data, sku.OutputTypeName); err != nil {
		return err
	}
	if err := e.prepareFields(sku.Input, sku.InputTypeName, false, sku); err != nil {
		return err
	}
	if err := e.prepareFields(sku.Output.Data, sku.OutputTypeName, true, sku); err != nil {
		return err
	}
	return nil
}

func (e *emitter) prepareFields(node *SchemaNode, parentName string, rootData bool, sku *SKU) error {
	if node == nil || node.Kind != "object" {
		return nil
	}
	for _, prop := range node.PropertyKeys {
		child := node.Properties[prop]
		if child == nil {
			continue
		}
		switch child.Kind {
		case "object":
			if !isNormalStruct(child) {
				continue
			}
			name := e.claimName(parentName + pascalName(prop))
			e.typeName[child] = name
			if err := e.prepareFields(child, name, false, sku); err != nil {
				return err
			}
		case "array":
			if err := e.prepareArray(child, parentName, prop, rootData, sku); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *emitter) prepareArray(array *SchemaNode, parentName, propName string, rootData bool, sku *SKU) error {
	if array == nil || array.Items == nil {
		return nil
	}
	item := array.Items
	switch item.Kind {
	case "object":
		if !isNormalStruct(item) {
			return nil
		}
		suggested := parentName + singularPascal(propName)
		if propName == "" {
			suggested = parentName + "Item"
		}
		if rootData && sku != nil && propName != "" {
			suggested = e.opBase(sku) + singularPascal(propName)
		}
		name := e.claimName(suggested)
		e.typeName[item] = name
		return e.prepareFields(item, name, false, sku)
	case "array":
		innerParent := parentName + singularPascal(propName)
		if propName == "" {
			innerParent = parentName + "Item"
		}
		return e.prepareArray(item, innerParent, "Item", false, sku)
	default:
		return nil
	}
}

func (e *emitter) mapOrEmptyType(node *SchemaNode) string {
	if len(node.Properties) == 0 {
		if node.Open {
			return "map[string]any"
		}
		return "struct{}"
	}
	// Numeric-keyed records (for example star-rating distributions) become typed maps.
	var kind string
	for _, key := range node.PropertyKeys {
		child := node.Properties[key]
		if child == nil {
			return "map[string]any"
		}
		switch child.Kind {
		case "string", "integer", "number", "boolean":
			if kind == "" {
				kind = child.Kind
			} else if kind != child.Kind {
				return "map[string]any"
			}
		default:
			return "map[string]any"
		}
	}
	elem := "any"
	switch kind {
	case "string":
		elem = "string"
	case "integer":
		elem = "int64"
	case "number":
		elem = "float64"
	case "boolean":
		elem = "bool"
	}
	return "map[string]" + elem
}

func scalarGoType(kind string) string {
	switch kind {
	case "string":
		return "string"
	case "integer":
		return "int64"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	default:
		return "any"
	}
}

func (e *emitter) typeExpr(node *SchemaNode) (string, error) {
	if node == nil {
		return "any", nil
	}
	switch node.Kind {
	case "object":
		if isNormalStruct(node) {
			name := e.typeName[node]
			if name == "" {
				return "", fmt.Errorf("object type under %q was not named", node.Description)
			}
			return name, nil
		}
		return e.mapOrEmptyType(node), nil
	case "array":
		elem := "any"
		if node.Items != nil {
			base, err := e.typeExpr(node.Items)
			if err != nil {
				return "", err
			}
			if node.Items.Nullable && !isNilableGoType(base) && base != "struct{}" {
				base = "*" + base
			}
			elem = base
		}
		return "[]" + elem, nil
	default:
		return scalarGoType(node.Kind), nil
	}
}

func wrapFieldType(base string, node *SchemaNode, optional bool) string {
	if node == nil {
		return base
	}
	if isNilableGoType(base) {
		return base
	}
	if optional || node.Nullable {
		return "*" + base
	}
	return base
}

func commentLines(text string, indent string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	rawLines := strings.Split(text, "\n")
	out := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			out = append(out, indent+"//")
		} else {
			out = append(out, indent+"// "+line)
		}
	}
	return out
}

func typeDoc(name, summary string, description string, indent string) []string {
	lines := []string{indent + "// " + name + " " + summary}
	if strings.TrimSpace(description) != "" {
		lines = append(lines, indent+"//")
		lines = append(lines, commentLines(strings.TrimSpace(description), indent)...)
	}
	return lines
}

func fieldDoc(goName string, node *SchemaNode, indent string) []string {
	if node == nil || strings.TrimSpace(node.Description) == "" {
		return nil
	}
	descLines := commentLines(strings.TrimSpace(node.Description), indent)
	if len(descLines) == 0 {
		return nil
	}
	// Replace the first comment marker with a field-prefixed doc line.
	first := strings.TrimPrefix(descLines[0], indent+"// ")
	if first == "" {
		descLines[0] = indent + "// " + goName + ":"
	} else {
		descLines[0] = indent + "// " + goName + ": " + first
	}
	return descLines
}

func jsonTag(prop string, optional bool) (string, error) {
	if strings.ContainsAny(prop, "`\"\\") {
		return "", fmt.Errorf("property %q contains a character unsafe in a struct tag", prop)
	}
	if optional {
		return "`json:\"" + prop + ",omitempty\"`", nil
	}
	return "`json:\"" + prop + "\"`", nil
}

func (e *emitter) emitStruct(node *SchemaNode, name, kind string, sku *SKU) error {
	idx := len(e.defs)
	e.defs = append(e.defs, typeDef{name: name})
	requiredSet := make(map[string]bool, len(node.Required))
	for _, key := range node.Required {
		requiredSet[key] = true
	}
	usedFields := make(map[string]int)
	var body strings.Builder
	var summary, description string
	switch kind {
	case "input":
		summary = fmt.Sprintf("is the request body for %s (%s).", sku.Name, sku.Slug)
		description = node.Description
	case "data":
		summary = fmt.Sprintf("is the data payload for %s (%s).", sku.Name, sku.Slug)
		description = node.Description
	default:
		summary = "is a generated object type."
		description = node.Description
	}
	for _, line := range typeDoc(name, summary, description, "") {
		body.WriteString(line)
		body.WriteByte('\n')
	}
	body.WriteString("type ")
	body.WriteString(name)
	body.WriteString(" struct {\n")

	for _, prop := range node.PropertyKeys {
		child := node.Properties[prop]
		if child == nil {
			continue
		}
		goField := pascalName(prop)
		if usedFields[goField] > 0 {
			usedFields[goField]++
			goField = goField + strconv.Itoa(usedFields[goField])
		} else {
			usedFields[goField] = 1
		}
		optional := !requiredSet[prop]
		if kind == "input" {
			// SPEC 1.4.3: an input property with a non-null default is optional even if listed required.
			if child.HasDefault && child.Default != nil {
				optional = true
			} else {
				optional = !requiredSet[prop]
			}
		}
		base, err := e.typeExpr(child)
		if err != nil {
			return err
		}
		fieldType := wrapFieldType(base, child, optional)
		if kind == "data" && sku != nil && sku.Pagination.ItemsField != nil && prop == *sku.Pagination.ItemsField && child.Kind == "array" {
			e.paginationItems[sku.Slug] = strings.TrimPrefix(fieldType, "[]")
		}
		tag, err := jsonTag(prop, optional)
		if err != nil {
			return err
		}
		for _, doc := range fieldDoc(goField, child, "\t") {
			body.WriteString(doc)
			body.WriteByte('\n')
		}
		body.WriteString("\t")
		body.WriteString(goField)
		body.WriteString(" ")
		body.WriteString(fieldType)
		body.WriteString(" ")
		body.WriteString(tag)
		body.WriteByte('\n')
	}
	body.WriteString("}\n")
	e.defs[idx].body = body.String()

	// Recursively emit named nested object types in declaration order after the parent.
	for _, prop := range node.PropertyKeys {
		child := node.Properties[prop]
		if child == nil {
			continue
		}
		if err := e.emitNestedTypes(child); err != nil {
			return err
		}
	}
	return nil
}

func (e *emitter) emitNestedTypes(node *SchemaNode) error {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case "object":
		if !isNormalStruct(node) {
			return nil
		}
		name := e.typeName[node]
		if name == "" {
			return fmt.Errorf("missing nested type name")
		}
		// Avoid emitting the same node twice; nested object nodes are unique in the IR tree,
		// but a root call could still pass a previously emitted pointer.
		for _, def := range e.defs {
			if def.name == name {
				return nil
			}
		}
		return e.emitStruct(node, name, "nested", nil)
	case "array":
		if node.Items != nil {
			return e.emitNestedTypes(node.Items)
		}
	}
	return nil
}

func (e *emitter) namespaceFieldName(tsNamespace string) string {
	return pascalName(tsNamespace)
}

func (e *emitter) methodName(sku *SKU) string {
	return pascalName(sku.TSMethod)
}

func (e *emitter) iterMethodName(sku *SKU) string {
	return "Iter" + pascalName(sku.TSMethod)
}

func methodDoc(sku *SKU, methodName string, iter bool) string {
	var b strings.Builder
	if iter {
		b.WriteString("// " + methodName + " iterates items across pages for " + sku.Name + " (slug \"" + sku.Slug + "\").\n")
		b.WriteString("// Use Pages to walk whole result pages instead, each carrying its own CostUSD.\n")
	} else {
		b.WriteString("// " + methodName + " calls " + sku.Name + " (slug \"" + sku.Slug + "\").\n")
	}
	if strings.TrimSpace(sku.Description) != "" {
		b.WriteString("//\n")
		for _, line := range commentLines(strings.TrimSpace(sku.Description), "") {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (e *emitter) formatFile(name string, src []byte) ([]byte, error) {
	formatted, err := format.Source(src)
	if err != nil {
		return nil, fmt.Errorf("gofmt %s: %w", name, err)
	}
	return formatted, nil
}

type namespaceGroup struct {
	tsNamespace string
	fieldName   string
	platform    string
	skus        []*SKU
}

func (e *emitter) emitAll() (map[string][]byte, error) {
	// Prepare every schema first so all names are assigned globally and deterministically.
	skus := make([]*SKU, len(e.ir.SKUs))
	for i := range e.ir.SKUs {
		skus[i] = &e.ir.SKUs[i]
		if err := e.prepareSKU(skus[i]); err != nil {
			return nil, err
		}
	}
	groupsByNS := make(map[string]*namespaceGroup)
	for _, sku := range skus {
		g := groupsByNS[sku.TSNamespace]
		if g == nil {
			g = &namespaceGroup{
				tsNamespace: sku.TSNamespace,
				fieldName:   e.namespaceFieldName(sku.TSNamespace),
				platform:    sku.Platform,
				skus:        make([]*SKU, 0),
			}
			groupsByNS[sku.TSNamespace] = g
		}
		g.skus = append(g.skus, sku)
	}
	groups := make([]*namespaceGroup, 0, len(groupsByNS))
	for _, g := range groupsByNS {
		sort.Slice(g.skus, func(i, j int) bool { return g.skus[i].Slug < g.skus[j].Slug })
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].fieldName < groups[j].fieldName })

	// Client namespace registry.
	var client strings.Builder
	client.WriteString(e.header)
	client.WriteString("\npackage anyapi\n\n")
	client.WriteString("// generatedNamespaces attaches every platform namespace to a Client.\n")
	client.WriteString("type generatedNamespaces struct {\n")
	for _, g := range groups {
		client.WriteString("\t" + g.fieldName + " *" + g.fieldName + "Namespace\n")
	}
	client.WriteString("}\n\n")
	client.WriteString("func newGeneratedNamespaces(c *Client) generatedNamespaces {\n")
	client.WriteString("\treturn generatedNamespaces{\n")
	for _, g := range groups {
		client.WriteString("\t\t" + g.fieldName + ": &" + g.fieldName + "Namespace{client: c},\n")
	}
	client.WriteString("\t}\n}\n")
	files := make(map[string][]byte)
	formatted, err := e.formatFile("generated_client.go", []byte(client.String()))
	if err != nil {
		return nil, err
	}
	files["generated_client.go"] = formatted

	for _, g := range groups {
		src, err := e.emitNamespaceFile(g)
		if err != nil {
			return nil, err
		}
		fileName := "generated_" + sanitizeFilePart(g.tsNamespace) + ".go"
		formatted, err := e.formatFile(fileName, src)
		if err != nil {
			return nil, err
		}
		files[fileName] = formatted
	}
	return files, nil
}

func sanitizeFilePart(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func (e *emitter) emitNamespaceFile(g *namespaceGroup) ([]byte, error) {
	e.defs = nil
	var b strings.Builder
	b.WriteString(e.header)
	b.WriteString("\n\npackage anyapi\n\nimport \"context\"\n\n")
	nsType := g.fieldName + "Namespace"
	for _, sku := range g.skus {
		// Emit root input, then nested types for input.
		if err := e.emitStruct(sku.Input, sku.InputTypeName, "input", sku); err != nil {
			return nil, err
		}
		// Emit root data, then nested types for data.
		if err := e.emitStruct(sku.Output.Data, sku.OutputTypeName, "data", sku); err != nil {
			return nil, err
		}
	}
	// Build namespace and methods after types so defs are complete and deterministic.
	var methods strings.Builder
	methods.WriteString("// " + nsType + " exposes typed methods for the " + g.tsNamespace + " platform.\n")
	methods.WriteString("type " + nsType + " struct {\n\tclient *Client\n}\n\n")
	methodNames := make(map[string]string)
	for _, sku := range g.skus {
		runName := e.methodName(sku)
		if prev, ok := methodNames[runName]; ok {
			return nil, fmt.Errorf("method collision in %s namespace: %s from %s and %s", g.tsNamespace, runName, prev, sku.Slug)
		}
		methodNames[runName] = sku.Slug
		methods.WriteString(methodDoc(sku, runName, false))
		methods.WriteString("func (n *" + nsType + ") " + runName + "(ctx context.Context, input " + sku.InputTypeName + ", opts ...RequestOption) (*RunResult[" + sku.OutputTypeName + "], error) {\n")
		methods.WriteString("\treturn runTyped[" + sku.OutputTypeName + "](ctx, n.client, " + strconv.Quote(sku.Slug) + ", input, opts...)\n")
		methods.WriteString("}\n\n")
		if sku.Pagination.Paginated && sku.Pagination.ItemsField != nil {
			itemType := e.paginationItems[sku.Slug]
			if itemType == "" {
				return nil, fmt.Errorf("missing pagination item type for %s", sku.Slug)
			}
			itemsField := *sku.Pagination.ItemsField
			nextCursorField := "nextCursor"
			if sku.Pagination.NextCursorField != nil {
				nextCursorField = *sku.Pagination.NextCursorField
			}
			iterName := e.iterMethodName(sku)
			if prev, ok := methodNames[iterName]; ok {
				return nil, fmt.Errorf("method collision in %s namespace: %s from %s and %s", g.tsNamespace, iterName, prev, sku.Slug)
			}
			methodNames[iterName] = sku.Slug
			methods.WriteString(methodDoc(sku, iterName, true))
			methods.WriteString("func (n *" + nsType + ") " + iterName + "(ctx context.Context, input " + sku.InputTypeName + ", opts ...RequestOption) *Paginator[" + itemType + ", " + sku.OutputTypeName + "] {\n")
			methods.WriteString("\treturn newPaginator[" + itemType + ", " + sku.OutputTypeName + "](n.client, " + strconv.Quote(sku.Slug) + ", input, " + strconv.Quote(itemsField) + ", " + strconv.Quote(nextCursorField) + ", opts...)\n")
			methods.WriteString("}\n\n")
		}
	}
	for _, def := range e.defs {
		b.WriteString(def.body)
		b.WriteString("\n")
	}
	b.WriteString(methods.String())
	return []byte(b.String()), nil
}
