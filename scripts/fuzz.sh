#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

FUZZTIME="${1:-5s}"

for target in FuzzEncryptDecrypt FuzzDictAndMapRoundTrip FuzzBasicTypesEnvAndCLI; do
    echo "==> Fuzzing $target ($FUZZTIME)..."
    go test ./settingo -run=^$ -fuzz="^${target}$" -fuzztime="$FUZZTIME"
done
