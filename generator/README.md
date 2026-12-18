# Generator

This nested Go module turns the upstream AnyAPI snapshots into the committed `generated_*.go` files at the repository root.

It reads `openapi.json` and `catalog.json` from `getanyapi-com/sdks` and:

1. Extracts a normalized intermediate representation (IR) from the OpenAPI 3.1 schemas and catalog entries, matching the upstream SDK contract's naming, pagination, envelope cracking, dash normalization, and staged-SKU rules.
2. Emits typed Go input/data structs, platform namespaces, typed run methods, and cursor-pagination iterators.
3. Verifies the generated tree against disk in `-check` mode.

The raw JSON snapshots are never written into the Go module (except an optional scratch IR via `-ir-out`, which is gitignored). This module has its own `go.mod`, so the root SDK module does not include generator sources in its module zip.

## Usage

```bash
# From the generator directory:
go run . -out ..                       # fetch upstream main and write ../generated_*.go
go run . -source /path/to/sdks -out .. # use local openapi.json and catalog.json
go run . -source /path/to/sdks -out .. -revision <git-sha>
go run . -source /path/to/sdks -out .. -check
go run . -source /path/to/sdks -out .. -ir-out /tmp/ir.json
```

Flags:

- `-source DIR`: local directory containing `openapi.json` and `catalog.json`.
- `-openapi PATH|URL` / `-catalog PATH|URL`: explicit inputs (defaults to `raw.githubusercontent.com/getanyapi-com/sdks/main/...`).
- `-out DIR`: Go module root to write `generated_*.go` (default `..`).
- `-revision LABEL`: optional upstream revision recorded in generated headers.
- `-check`: compare generated files to disk and fail on drift or stale `generated_*.go` files.
- `-ir-out FILE`: write the extracted IR JSON for inspection.

## Tests

```bash
go test ./...
```

## Implementation note

`oapi-codegen` was evaluated against the upstream specification. Its OpenAPI 3.1 support works, but generating directly from the 22 MB source spec produces roughly 35 MB of Go (about 710k lines), large anonymous response structs, and field/method collisions; normalizing to 622 model components still produces a much larger file and requires an extra runtime dependency. The generator above produces a compact, ergonomic, stdlib-only SDK instead.