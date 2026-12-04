#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
export PATH="$(go env GOPATH)/bin:$PATH"

# Install pinned dev/linting/security tools from the separate go.tool.mod module
# without adding any dependencies to the main library go.mod.
go install -modfile=go.tool.mod tool
