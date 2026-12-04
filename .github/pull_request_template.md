## What this changes
<!-- A short description of the change and why it's needed. -->

Fixes #<!-- issue number, if there is one -->

## How changes get into a release
Every version is collected on its own branch, `vX.Y.Z-pre-release`, before it goes to `main`:

1. **Branch:** start from the latest open `origin/vX.Y.Z-pre-release` branch on GitHub.
   ```sh
   git fetch origin
   git checkout -b my-change origin/vX.Y.Z-pre-release
   ```
2. **Pull request:** open this PR with **base `vX.Y.Z-pre-release`, not `main`**. Keep it to one logical change using Red/Green TDD.
3. **Checks:** CI runs `./scripts/verify.sh` (`gofmt -s`, `go vet`, `staticcheck`, `golangci-lint`, `govulncheck`, and `go test -race -cover`) plus floor Go compatibility. All checks must be green.

See [CONTRIBUTING.md](https://github.com/Attumm/settingo/blob/main/CONTRIBUTING.md) for full details.

## Checklist
- [ ] This branch was created from the latest `origin/vX.Y.Z-pre-release` (fetched first), and the base of this PR is that branch, not `main`.
- [ ] `./scripts/verify.sh` passes locally (`gofmt -s`, `go vet`, `staticcheck`, `golangci-lint`, `govulncheck`, `go test -race -cover`).
- [ ] Production `go.mod` remains zero-dependency (any dev/test tooling changes are in `go.tool.mod` / `go.tool.sum`).
- [ ] Tests were written TDD-first (Red -> Green) and cover edge cases.
- [ ] Docs are updated if behavior changed (`README.md` examples verified by `TestReadmeGoExamples`, GoDoc comments).
