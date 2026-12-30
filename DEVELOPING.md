# Developing Mergeway CLI

Use this guide when you are extending the CLI itself. For installation and everyday usage, stay with the main README.

## Prerequisites

### Required

- **Go 1.25.x** (the project currently targets Go 1.25.x)
- **devenv** (optional, but recommended for a consistent development environment via `devenv shell`)

### Optional

- [`golangci-lint`](https://golangci-lint.run/) v2.4.0 or newer for local linting and the pre-commit hook (CI uses v2.4.0)
- Hugo Extended 0.161.1 and Lychee 0.23.0 for the future public website (provided by devenv)
- [mdbook](https://rust-lang.github.io/mdBook/) for the temporary legacy-site build

## Development Environment

### Using devenv (Recommended)

The project provides a devenv.sh shell which sets up a complete development environment with all required dependencies:

```bash
# Enter the development shell
devenv shell

# Or use direnv for automatic environment activation
# (ensure .envrc is already present)
direnv allow
```

The devenv.sh environment includes:
- Go 1.25.x
- golangci-lint
- mdbook and mdbook-gitinfo
- graphviz (for ERD generation)
- pre-commit
- shellcheck

### Without devenv

Install the prerequisites manually:
- Install Go 1.25.x
- Install golangci-lint v2.4.0 or newer
- Install Hugo Extended and Lychee when working on the canonical website
- Install mdbook only when checking the legacy site during the transition
- Install graphviz if using the `gen-erd` command

## Project Layout

- `cmd/mergeway-cli/main.go` is the CLI entrypoint that wires flags into internal packages
- `cmd/mergeway-diff/main.go` is the semantic diff entrypoint
- `cmd/mergeway-lsp/main.go` is the stdio language server entrypoint
- `cmd/mergeway-mcp/main.go` is the standalone MCP server entrypoint
- `internal/` contains shared packages that power metadata handling and integrity checks
- `pkg/` contains public packages
- `examples/` stores sample configuration and data for demos and local tests
- `website/content/docs/` contains canonical user documentation for the Hugo website
- `website/migration-ledger.md` records legacy-page dispositions
- `docs/` remains the mdBook rollback source until production cutover; do not add a second canonical copy there
- `e2e_test/` contains end-to-end tests

## LSP Architecture

- `cmd/mergeway-lsp/main.go` owns process startup, stdio wiring, and logging configuration.
- `internal/lsp/` owns protocol handlers, diagnostics conversion, semantic editor features, and conservative quick fixes.
- `internal/workspace/` owns root detection, indexing, and overlay-backed runtime state for unsaved buffers.
- `internal/config/`, `internal/data/`, and `internal/validation/` remain the source of truth for schema loading, object parsing, and validation semantics.

Keep the layering intentional:

1. `cmd/mergeway-lsp` handles flags, stderr/file logging, and stdio transport.
2. `internal/lsp` translates protocol requests into shared workspace and validation operations.
3. Shared packages under `internal/` keep CLI and LSP semantics aligned.

If you add an editor-facing feature, prefer extending shared workspace/index helpers first and keep `internal/lsp` focused on protocol mapping.

## Common Tasks

### Formatting

- `make fmt` rewrites all Go sources with `gofmt`
- `make fmt-check` verifies formatting and is enforced in CI

### Linting

- `make lint` runs `golangci-lint run` across the entire Go module (CI uses golangci-lint v2.4.0).
- The pre-commit lint hook invokes `make lint` on every commit using the executable on your PATH. Install it with `pre-commit install` and run it manually with `pre-commit run golangci-lint --all-files`.

### Testing

- `make test` runs the unit suite
- `make race` re-runs tests with the race detector enabled
- `make coverage` generates a coverage report
  - Coverage profile is written to `coverage.out`
  - HTML report is automatically generated at `coverage.html`
- `go test ./internal/lsp` is the focused protocol-level suite for the language server

### Building

- `make build` produces `bin/mergeway-cli`, `bin/mergeway-diff`, `bin/mergeway-lsp`, and `bin/mergeway-mcp`
- `make build-mcp` builds only `bin/mergeway-mcp`
- The CLI build includes Git commit hash and build timestamp via `-ldflags`
- GoReleaser release assets cover all four binaries for each supported platform

### Documentation

- `make website-build` builds the production-like Hugo site into `website/public/`
- `make website-check` runs the Hugo build, route/search/content/example checks, and internal-link validation
- `make website-check-content` checks advanced examples, migration coverage, and orphan/duplicate reports
- `make website-serve` starts the local Hugo preview
- `make website-clean` removes generated Hugo output
- `make docs-build` and `make docs-serve` retain the legacy mdBook build and preview during migration

The Hugo site is the destination for new canonical user documentation, but the mdBook deployment remains recoverable until the cutover phase. Do not delete or redirect the mdBook source yet. Authoring conventions live in `website/content/docs/project/documentation.md`; the transition ledger lives in `website/migration-ledger.md`.

### All-in-one CI Check

- `make ci` aggregates fmt-check, lint, test, race, and coverage — matching the GitHub Actions workflow

### Clean

- `make clean` removes build artifacts (`bin/`, `dist/`, `coverage.out`, `.cache/`)

## Version Metadata

Version information is managed in `internal/version/`:

- `VERSION` contains the semantic version (for example `x.y.z-dev`) and is embedded into the binary with `//go:embed`
- Update `internal/version/VERSION` before cutting a release
- Build tooling injects Git commit hash and build timestamp via `-ldflags`
- Run `mergeway-cli version` to see the current version, commit, and build date

## Publishing

The project uses [GoReleaser](https://goreleaser.com/) for automated releases:

1. Update `internal/version/VERSION` (for example, change `x.y.1-dev` to `x.y.2-dev`)
2. Commit your changes
3. Tag the repo with `v<major>.<minor>.<patch>`:
   ```bash
   git tag vX.Y.Z
   git push origin vX.Y.Z
   ```
4. GitHub Actions runs CI on the tagged commit, cancelling any earlier running push CI test job. After CI succeeds, the Release workflow automatically:
   - Builds `mergeway-cli`, `mergeway-diff`, `mergeway-lsp`, and `mergeway-mcp` for Linux, macOS, and Windows on `amd64` and `arm64`
   - Creates release assets (`.tar.gz` for Unix, `.zip` for Windows) for all four binaries
   - Generates checksums
   - Publishes the release with all assets
   - Builds and publishes the CLI-only GHCR image
   - The embedded version comes from `internal/version/VERSION`, so the file must match the release tag before publishing
5. After CI and Release succeed, GitHub Actions publishes the tagged documentation and triggers the organization Hugo website workflow. Pushes to `main` and pull requests continue to build and validate docs.

See `.github/workflows/release.yml` and `.goreleaser.yaml` for configuration details.

## LSP Debugging

- Keep stdout protocol-only. Human-readable logs must go to stderr or a log file.
- Use `./bin/mergeway-lsp --log-stderr --log-level=debug` for local debugging.
- Use `MERGEWAY_LSP_LOG_FILE=/tmp/mergeway-lsp.log` when you want logs without mixing them into editor stderr capture.
- Protocol regression coverage lives in `internal/lsp/*_test.go`; prefer adding fixture-driven tests there for new editor features.

## MCP Debugging

- Keep stdout protocol-only when running `mergeway-mcp` with the default stdio transport.
- Use `./bin/mergeway-mcp --help` to verify flag wiring quickly.
- Use `./bin/mergeway-mcp --root examples/full --entity User` for a constrained local test target.
- Use `./bin/mergeway-mcp --root examples/full --transport=http --http-listen 127.0.0.1:8080 --http-base-path /` when you need to exercise the HTTP transport locally.
- Protocol regression coverage lives in `internal/mcp/*_test.go`; prefer adding fixture-driven tests there for tool, transport, and policy changes.
