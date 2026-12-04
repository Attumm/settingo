# Contributing to settingo

Thank you for helping out. This guide explains how to set up the development tools, run the tests and quality checks, follow Test-Driven Development (TDD), and get a change into a release.

## Module Separation (`go.mod` vs `go.tool.mod`)

`settingo` separates its **production module** from its **dev & testing module** using Go's `-modfile` and `tool` directives:

* **`go.mod`** — Production library module (`github.com/Attumm/settingo`). Has **zero external dependencies** so downstream consumers pull nothing extra.
* **`go.tool.mod` / `go.tool.sum`** — Development, linting, vulnerability scanning, and test-tooling module pinning `staticcheck`, `golangci-lint`, and `govulncheck` via Go's `tool (...)` block.

Install all pinned verification tools into `$(go env GOPATH)/bin`:

```sh
bash scripts/build_dev.sh   # runs: go install -modfile=go.tool.mod tool
```

## Tests & Quality Checks

All scripts can be run from any directory via `bash scripts/<name>.sh`:

```sh
bash scripts/verify.sh     # gofmt -s, go vet, staticcheck, golangci-lint, govulncheck, go test -race -cover
bash scripts/tests.sh      # go test -race -failfast -v ./...
bash scripts/lint.sh       # gofmt -s, go vet, staticcheck, golangci-lint, govulncheck
bash scripts/formatter.sh  # gofmt -s -w .
bash scripts/fuzz.sh 5s    # property/fuzz tests (Encrypt/Decrypt, Dict/Map round-trip, scalar types)
```

`ci.yml` runs `scripts/build_dev.sh` followed by `scripts/verify.sh`, plus a floor Go compatibility job verifying `go.mod` stays zero-dependency. `release.yml` verifies cross-compiling static `cmd/settingo` CLI binaries on PRs into `v*-pre-release` and `main`, and attaches them to GitHub Releases while warming `proxy.golang.org` when a release is published. Always run `bash scripts/verify.sh` locally before opening a pull request.

### README Example Verification
`settingo/readme_test.go` automatically extracts every fenced ```` ```go ```` code block in `README.md`, parses its AST, and type-checks standalone examples against the real `settingo` package so documentation never drifts from the code.

## TDD & Branch-Level Squash Workflow

Every version is staged on its own `vX.Y.Z-pre-release` branch before landing on `main` as a single squash commit:

1. **Branch from the active pre-release branch:**
   ```sh
   git fetch origin
   git checkout -b my-change origin/vX.Y.Z-pre-release
   ```
2. **Two-Commit Red/Green TDD per change:**
   - **Commit 1 (Red):** Add failing assertions + guard assertions in the canonical `*_test.go` files and verify the new assertions fail for the expected reason while existing tests pass.
   - **Commit 2 (Green):** Implement the minimal code + README/GoDoc updates, keep cyclomatic complexity <= 10, and run `bash scripts/verify.sh` until 100% green.
3. **Open Pull Request:** Target **base `vX.Y.Z-pre-release` (never `main`)**. Keep each PR scoped to one logical change. Maintainers merge into `vX.Y.Z-pre-release` via *Squash and merge*, and when the release is ready, open one squash PR from `vX.Y.Z-pre-release` into `main` followed by the GitHub Release tag.
