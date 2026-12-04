#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
export PATH="$(go env GOPATH)/bin:$PATH"

# formatting: gofmt -l exits 0 even when files need changes, so fail on any output
unformatted=$(gofmt -s -l .)
if [ -n "$unformatted" ]; then
    echo "Needs formatting:"
    echo "$unformatted"
    exit 1
fi

go vet ./...
staticcheck ./...
golangci-lint run ./...
govulncheck ./...
go test -race -cover ./...
