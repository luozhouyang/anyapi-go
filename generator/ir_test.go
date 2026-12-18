package main

import (
	"testing"
)

func TestNamingAndDashHelpers(t *testing.T) {
	cases := map[string]string{
		"allowFallbacks":       "AllowFallbacks",
		"urlFrom":              "URLFrom",
		"resultId":             "ResultID",
		"jqError":              "JQError",
		"preferLatencyUnderMs": "PreferLatencyUnderMs",
		"company_enrichment":   "CompanyEnrichment",
		"alibaba1688":          "Alibaba1688",
		"ids":                  "IDs",
	}
	for input, want := range cases {
		if got := pascalName(input); got != want {
			t.Errorf("pascalName(%q) = %q, want %q", input, got, want)
		}
	}
	if got := singularPascal("items"); got != "Item" {
		t.Errorf("singularPascal(items) = %q", got)
	}
	if got := singularPascal("series"); got != "Serie" {
		t.Errorf("singularPascal(series) = %q", got)
	}
	if got := normalizeDashes("one \u2014 two"); got != "one - two" {
		t.Errorf("normalizeDashes = %q", got)
	}
	if got := stripGatewayNotes("Hello.\n\n**Routing:** blah"); got != "Hello." {
		t.Errorf("stripGatewayNotes = %q", got)
	}
}

func TestParseJSONPreservesOrder(t *testing.T) {
	value, err := parseJSON([]byte(`{"z":1,"a":{"b":true,"c":[1,2,3]}}`))
	if err != nil {
		t.Fatalf("parseJSON: %v", err)
	}
	root := value.(*orderedMap)
	if len(root.Keys) != 2 || root.Keys[0] != "z" || root.Keys[1] != "a" {
		t.Fatalf("keys = %v", root.Keys)
	}
	if root.Map("a").Keys[0] != "b" {
		t.Fatalf("nested keys not preserved")
	}
}

func TestBuildIRFromDocumentsSkipsStagedAndDetectsPagination(t *testing.T) {
	openapi := `{
	  "openapi": "3.1.0",
	  "info": {"version": "1.0.0"},
	  "servers": [{"url": "https://api.getanyapi.com"}],
	  "paths": {
	    "/v1/run/demo.page": {
	      "post": {
	        "operationId": "demo_page",
	        "summary": "Demo Page",
	        "description": "Paginated demo.",
	        "requestBody": {"content": {"application/json": {"schema": {
	          "type": "object", "additionalProperties": false,
	          "properties": {
	            "cursor": {"type": "string"},
	            "query": {"type": "string", "default": ""}
	          },
	          "required": ["query"]
	        }}}},
	        "responses": {"200": {"content": {"application/json": {"schema": {
	          "type": "object",
	          "properties": {
	            "output": {"type": ["object", "null"], "required": ["found", "data"], "properties": {
	              "found": {"type": "boolean"},
	              "data": {"oneOf": [{"type": "null"}, {"type": "object", "additionalProperties": false, "properties": {
	                "items": {"type": "array", "items": {"type": "object", "additionalProperties": false, "properties": {"id": {"type": "string"}}}},
	                "nextCursor": {"type": ["string", "null"]}
	              }}]}
	            }}}
	          }
	        }}}}
	      }
	    },
	    "/v1/run/demo.staged": {
	      "post": {
	        "operationId": "demo_staged",
	        "summary": "Staged",
	        "x-anyapi-availability": "staged",
	        "requestBody": {"content": {"application/json": {"schema": {"type": "object"}}}},
	        "responses": {"200": {"content": {"application/json": {"schema": {"type": "object"}}}}}
	      }
	    }
	  }
	}`
	catalog := `{"apis":[{"slug":"demo.page","category":"search","provider":"AnyAPI"}]}`
	openapiValue, err := parseJSON([]byte(openapi))
	if err != nil {
		t.Fatalf("parse openapi: %v", err)
	}
	catalogValue, err := parseJSON([]byte(catalog))
	if err != nil {
		t.Fatalf("parse catalog: %v", err)
	}
	ir, err := buildIRFromDocuments(openapiValue, catalogValue)
	if err != nil {
		t.Fatalf("buildIRFromDocuments: %v", err)
	}
	if len(ir.SKUs) != 1 {
		t.Fatalf("skus = %d, want 1 (staged must be skipped)", len(ir.SKUs))
	}
	sku := ir.SKUs[0]
	if sku.Slug != "demo.page" || sku.InputTypeName != "DemoPageInput" || sku.OutputTypeName != "DemoPageData" {
		t.Fatalf("unexpected sku: %+v", sku)
	}
	if !sku.Pagination.Paginated || sku.Pagination.ItemsField == nil || *sku.Pagination.ItemsField != "items" {
		t.Fatalf("pagination = %+v", sku.Pagination)
	}
	if len(sku.Input.PropertyKeys) != 2 || sku.Input.PropertyKeys[0] != "cursor" || sku.Input.PropertyKeys[1] != "query" {
		t.Fatalf("property order = %v", sku.Input.PropertyKeys)
	}
	if sku.Output.Data.Kind != "object" || sku.Output.Data.Properties["nextCursor"] == nil {
		t.Fatalf("unexpected output data: %+v", sku.Output.Data)
	}
	// Emitter smoke test: generated source must gofmt cleanly and include method + iterator.
	em := newEmitter(ir, "// Code generated; DO NOT EDIT.")
	files, err := em.emitAll()
	if err != nil {
		t.Fatalf("emitAll: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %d, want 2", len(files))
	}
	for name, content := range files {
		if len(content) == 0 {
			t.Errorf("%s is empty", name)
		}
	}
}
