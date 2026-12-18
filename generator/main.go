package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	defaultOpenAPIURL = "https://raw.githubusercontent.com/getanyapi-com/sdks/main/openapi.json"
	defaultCatalogURL = "https://raw.githubusercontent.com/getanyapi-com/sdks/main/catalog.json"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "anyapi-go generator:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("anyapi-go generator", flag.ContinueOnError)
	source := fs.String("source", "", "local directory containing openapi.json and catalog.json")
	openapiPath := fs.String("openapi", "", "path or URL to openapi.json (defaults to getanyapi-com/sdks main)")
	catalogPath := fs.String("catalog", "", "path or URL to catalog.json (defaults to getanyapi-com/sdks main)")
	outDir := fs.String("out", "..", "Go module root to write generated_*.go files into")
	revision := fs.String("revision", "", "optional upstream revision label recorded in generated file headers")
	check := fs.Bool("check", false, "check that generated files are up to date instead of writing")
	irOut := fs.String("ir-out", "", "optional path to write the extracted IR JSON for inspection")
	if err := fs.Parse(args); err != nil {
		return err
	}

	openLoc := *openapiPath
	catLoc := *catalogPath
	if *source != "" {
		if openLoc == "" {
			openLoc = filepath.Join(*source, "openapi.json")
		}
		if catLoc == "" {
			catLoc = filepath.Join(*source, "catalog.json")
		}
	}
	if openLoc == "" {
		openLoc = defaultOpenAPIURL
	}
	if catLoc == "" {
		catLoc = defaultCatalogURL
	}

	openapiData, err := readLocation(openLoc)
	if err != nil {
		return fmt.Errorf("read openapi: %w", err)
	}
	catalogData, err := readLocation(catLoc)
	if err != nil {
		return fmt.Errorf("read catalog: %w", err)
	}
	openapiValue, err := parseJSON(openapiData)
	if err != nil {
		return fmt.Errorf("parse openapi JSON: %w", err)
	}
	catalogValue, err := parseJSON(catalogData)
	if err != nil {
		return fmt.Errorf("parse catalog JSON: %w", err)
	}
	ir, err := buildIRFromDocuments(openapiValue, catalogValue)
	if err != nil {
		return err
	}
	if *irOut != "" {
		encoded, err := json.MarshalIndent(ir, "", "  ")
		if err != nil {
			return fmt.Errorf("encode IR: %w", err)
		}
		if err := os.WriteFile(*irOut, append(encoded, '\n'), 0o644); err != nil {
			return fmt.Errorf("write IR: %w", err)
		}
	}

	digest := sha256.New()
	digest.Write(openapiData)
	digest.Write(catalogData)
	sum := hex.EncodeToString(digest.Sum(nil))[:16]
	header := fmt.Sprintf("// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.\n// Source digest: sha256:%s.", sum)
	if *revision != "" {
		header += "\n// Source revision: " + *revision + "."
	}
	em := newEmitter(ir, header)
	files, err := em.emitAll()
	if err != nil {
		return err
	}

	if *check {
		drift, err := checkDrift(*outDir, files)
		if err != nil {
			return err
		}
		if len(drift) > 0 {
			return fmt.Errorf("generated files are out of date:\n  %s\nrun the generator again", strings.Join(drift, "\n  "))
		}
		fmt.Printf("Generated files are up to date (%d files, %d SKUs).\n", len(files), len(ir.SKUs))
		return nil
	}

	if err := writeFiles(*outDir, files); err != nil {
		return err
	}
	fmt.Printf("Generated %d files covering %d SKUs.\n", len(files), len(ir.SKUs))
	return nil
}

func readLocation(location string) ([]byte, error) {
	if strings.HasPrefix(location, "https://") || strings.HasPrefix(location, "http://") {
		client := &http.Client{Timeout: 90 * time.Second}
		req, err := http.NewRequest(http.MethodGet, location, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "anyapi-go-generator/1.0")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("GET %s: HTTP %d", location, resp.StatusCode)
		}
		return io.ReadAll(resp.Body)
	}
	return os.ReadFile(location)
}

func sortedFileNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func existingGeneratedFiles(outDir string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(outDir, "generated_*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(matches)
	return matches, nil
}

func checkDrift(outDir string, files map[string][]byte) ([]string, error) {
	drift := make([]string, 0)
	for _, name := range sortedFileNames(files) {
		path := filepath.Join(outDir, name)
		current, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				drift = append(drift, name+" (missing)")
				continue
			}
			return nil, err
		}
		if string(current) != string(files[name]) {
			drift = append(drift, name)
		}
	}
	existing, err := existingGeneratedFiles(outDir)
	if err != nil {
		return nil, err
	}
	for _, path := range existing {
		name := filepath.Base(path)
		if _, ok := files[name]; !ok {
			drift = append(drift, name+" (stale, should be removed)")
		}
	}
	return drift, nil
}

func writeFiles(outDir string, files map[string][]byte) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	existing, err := existingGeneratedFiles(outDir)
	if err != nil {
		return err
	}
	for _, path := range existing {
		name := filepath.Base(path)
		if _, ok := files[name]; !ok {
			if err := os.Remove(path); err != nil {
				return err
			}
		}
	}
	for _, name := range sortedFileNames(files) {
		path := filepath.Join(outDir, name)
		if err := os.WriteFile(path, files[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}
