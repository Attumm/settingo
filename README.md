# Settingo
[![GitHub release](https://img.shields.io/github/v/release/Attumm/settingo?sort=semver)](https://github.com/Attumm/settingo/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Attumm/settingo)](https://github.com/Attumm/settingo/blob/main/go.mod)
[![CI](https://github.com/Attumm/settingo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Attumm/settingo/actions/workflows/ci.yml)
[![Release](https://github.com/Attumm/settingo/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/Attumm/settingo/actions/workflows/release.yml)
[![codecov](https://codecov.io/gh/Attumm/settingo/branch/main/graph/badge.svg)](https://codecov.io/gh/Attumm/settingo)
[![Go Reference](https://pkg.go.dev/badge/github.com/Attumm/settingo/settingo.svg)](https://pkg.go.dev/github.com/Attumm/settingo/settingo)

## What `settingo` is

_Settings should be simple, and with settingo it is._

`settingo` resolves command-line flags, environment variables, and Go defaults in one call with **zero external dependencies**. Initialize a Go struct with real typed defaults (or register flags programmatically), add a single `settingo:"..."` struct tag for help text and validation rules, and call `settingo.ParseTo`:

```go
package main

import (
	"fmt"
	"time"

	"github.com/Attumm/settingo/settingo"
)

type Config struct {
	Port        int           `settingo:"HTTP listen port"`
	ReadTimeout time.Duration `settingo:"HTTP read timeout"`
	APIKey      string        `settingo:"API key for authentication; should; password"`
}

func main() {
	config := &Config{
		Port:        8080,
		ReadTimeout: 5 * time.Second,
		APIKey:      "dev-fallback",
	}
	settingo.ParseTo(config)
	fmt.Println("listening on", config.Port, "timeout", config.ReadTimeout)
}
```

`config` now holds the resolved values (`CLI > Environment > Default`), `--help` usage is wired automatically, `APIKey` is verified to come from CLI or environment, and `--settingo-verbose` redacts `APIKey` from startup logs.

---

## Why `settingo`?

Most Go configuration setups pull you toward one of two extremes: writing repetitive `flag` + `os.LookupEnv` + `strconv` plumbing by hand, or importing heavy configuration frameworks and stringly-typed struct-tag libraries. `settingo` takes a deliberately direct path:

- **Typed Go defaults instead of untyped tag strings**: Defaults are ordinary Go struct literals (`Port: 8080`, `ReadTimeout: 5 * time.Second`, `Hosts: []string{"localhost"}`), checked by the Go compiler rather than parsed from `default:"5s"` strings at runtime.
- **Unified `CLI > Env > Default` in one call**: Every setting automatically binds both a CLI flag (`-port` / `--port`) and an environment variable (`PORT`) without 80 lines of manual `flag.FlagSet` + `Viper` binding code.
- **Zero external dependencies**: `go.mod` contains only the Go standard library. Adding `settingo` adds zero transitive modules to your binary or supply chain.
- **All-at-once startup validation**: Missing required settings (`should`), unsatisfied conditional dependencies (`should_if`), disallowed enum choices (`options`), and malformed numeric/duration environment variables are collected in a single pass via `errors.Join` — operators fix every mistake in one deploy cycle instead of playing whack-a-mole.
- **Safe startup observability**: Passing `--settingo-verbose` or `settingo.Verbose()` logs the exact resolved configuration at startup while omitting `password` and `encrypted` settings.
- **Zero-dependency split-secret encryption**: `encrypted` settings split AES-256-GCM credentials across process environment variables (hex nonce + ciphertext) and CLI flags (32-byte key), so neither channel alone exposes a secret.

---

## Features

- **Two Interchangeable Workflows**: Struct binding (`ParseTo`, `ParseToE`, `LoadStruct`, `UpdateStruct`, `UpdateStructE`) and programmatic registration (`Set*` / `Get*` / `Parse` / `ParseE`).
- **Strict Precedence & Override Recovery**: `1. CLI` -> `2. Environment` -> `3. Default`. Malformed numeric/duration environment variables fail loudly unless superseded by a valid higher-precedence CLI flag.
- **Rich Standard Types**: `string`, `int`, `float64` (`float32` on structs), `time.Duration`, `bool`, `[]string`, `map[string]string` (`SetDict`), and `map[string][]string` (`SetMap`) with customizable delimiters.
- **Contextual Casing**: Maps field/flag names to lowercase CLI flags (`--readtimeout`) and uppercase environment variables (`READTIMEOUT`) by default, or exact case-sensitive names when `ContextualCasing = false`.
- **Declarative & Functional Validation**: `should` / `Should()`, `should_if` / `ShouldIf(...)`, and generic `options` / `Options[T](...)`.
- **Custom Input Parsers**: `SetParsed`, `SetParsedInt`, `SetParsedFloat`, and `SetParsedDuration` normalize or clamp CLI/env inputs while leaving untouched defaults intact.
- **Isolated Instances & Test Hooks**: `NewSettings()` avoids global state and `flag.CommandLine` mutation, filters `-test.*` runner flags automatically, and exposes `Args`, `LookupEnv`, `Output`, `ErrOutput`, and `ExitFunc` hooks.
- **Built-In Secret Generator CLI**: `cmd/settingo` generates 32-byte keys and encrypts/decrypts AES-256-GCM payloads interactively or in scripts.

---

## Installation

Install the library package:

```bash
go get github.com/Attumm/settingo/settingo
```

Run or install the companion encryption CLI (optional — prebuilt static binaries for Linux, macOS, and Windows are also attached to each [GitHub Release](https://github.com/Attumm/settingo/releases/latest)):

```bash
go run github.com/Attumm/settingo/cmd/settingo@latest --settingo-mode generate
```

---

## Precedence, CLI Syntax & Contextual Casing

Every setting resolves in strict priority order:

1. **Command-line flags**: `-port 9090`, `--port 9090`, `-port=9090`, `--port=9090`, and bare booleans (`-debug` / `--debug` or explicit `--debug=false`).
2. **Environment variables**: `PORT=9090`.
3. **Default values**: Struct literal field values or the default argument passed to `Set*`.

### Generated `--help` Output

Passing `-h` or `--help` prints generated usage to `ErrOutput` (`os.Stderr` by default) and exits with code `0`:

```text
$ ./myapp --help
Usage of ./myapp:
  -apikey string
        API key for authentication (default "dev-fallback")
  -port int
        HTTP listen port (default 8080)
  -readtimeout duration
        HTTP read timeout (default 5s)
  -settingo-verbose
        Print resolved settings at startup
```

### Malformed Environment Variables & CLI Override

Unlike configuration helpers that silently ignore unparseable environment variables, `settingo` reports a descriptive error when an `int`, `float`, or `time.Duration` environment variable is malformed (for example, `PORT=8080abc` or `TIMEOUT=5lightyears`). Because CLI flags outrank environment variables, passing a valid `--port=9090` on the command line cleanly overrides `PORT=8080abc` without error.

### Contextual Casing

By default (`ContextualCasing = true`), `settingo` normalizes names to match each medium's convention:
- Struct field `ReadTimeout` or `Set("ReadTimeout", ...)` -> CLI flag `-readtimeout` / `--readtimeout` and environment variable `READTIMEOUT`.
- Set `s.ContextualCasing = false` (or `settingo.SETTINGS.ContextualCasing = false`) before registering settings to preserve exact case-sensitive names (`-ReadTimeout` and `ReadTimeout`).

### Boolean Truthiness & Empty Slices

- **Booleans**: Environment variables and explicit `--flag=<value>` arguments treat `"y"`, `"yes"`, `"true"`, and `"1"` (case-insensitive, whitespace-trimmed) as `true`, and all other non-empty strings as `false`. Passing a bare `-flag` or `--flag` (or `-flag=`) sets `true`.
- **Empty Slices**: Explicitly passing an empty string via environment (`HOSTS=""`) or CLI (`--hosts=`) produces a zero-length `[]string{}` rather than `[]string{""}`.

---

## Struct-Based Configuration

`ParseTo` and `ParseToE` bind exported struct fields of type `string`, `int`, `float64`, `float32`, `time.Duration`, `bool`, `[]string`, `map[string]string`, and `map[string][]string`.

- `ParseTo(cfg, opts...)` prints errors to `stderr` and calls `os.Exit(1)` on invalid configuration.
- `ParseToE(cfg, opts...)` returns an aggregated `error` without calling `os.Exit(1)`.

```go
package main

import (
	"fmt"
	"time"

	"github.com/Attumm/settingo/settingo"
)

type ServerConfig struct {
	APIKey      string              `settingo:"API key for authentication; should; password"`
	Env         string              `settingo:"Deployment environment; options=dev,staging,prod"`
	Port        int                 `settingo:"Port to run the server on"`
	SampleRate  float32             `settingo:"Trace sample rate"`
	Threshold   float64             `settingo:"Score threshold; options=0.25,0.5,0.75"`
	ReadTimeout time.Duration       `settingo:"HTTP read timeout"`
	Verbose     bool                `settingo:"Enable debug output"`
	Hosts       []string            `settingo:"Allowed hosts (comma-separated)"`
	Items       []string            `settingo:"Pipe-separated items; sep=|"`
	LegacyList  []string            `settingo:"sep=; Semicolon-separated legacy tag syntax"`
	Labels      map[string]string   `settingo:"Flat key-value labels; item_sep=';'; key_sep=:"`
	Headers     map[string][]string `settingo:"HTTP headers; item_sep=';'; key_sep=:; sep=,"`
	TLSKey      string              `settingo:"TLS private key path; should_if=TLSCert"`
	TLSCert     string              `settingo:"TLS certificate path"`
}

func main() {
	cfg := &ServerConfig{
		Env:         "dev",
		Port:        8080,
		SampleRate:  0.1,
		Threshold:   0.5,
		ReadTimeout: 5 * time.Second,
		Verbose:     true,
		Hosts:       []string{"localhost", "127.0.0.1"},
		Items:       []string{"alpha", "beta"},
		LegacyList:  []string{"one", "two"},
		Labels:      map[string]string{"service": "api"},
		Headers:     map[string][]string{"Accept": {"application/json"}},
	}

	if err := settingo.ParseToE(cfg); err != nil {
		fmt.Println("configuration error:", err)
		return
	}
	fmt.Println("running", cfg.Env, "on port", cfg.Port)
}
```

### Struct Tag Grammar (`settingo:"..."`)

Segments inside `settingo:"..."` are separated by `;`. Any segment that does not match a known directive becomes part of the `--help` description (multiple text segments are joined with `"; "`).

- **Quoting & Escaping**: Wrap values containing `;` in single quotes (for example, `item_sep=';'`) or escape semicolons in help text with `\;`. Single or double quotes around directive values (`options='fast','slow'`) are stripped automatically.
- **Legacy Leading `sep=` Compatibility**: Tags starting with `sep=<delim> <help text>` (such as `` `settingo:"sep=; list of items"` ``) set `sep` to `<delim>` and use the remainder as the help text.

### Mixing Structs with Advanced Registration (`LoadStruct` & `UpdateStructE`)

Under the hood, `ParseToE(cfg)` runs `LoadStruct(cfg)`, `ParseE()`, and `UpdateStructE(cfg)` (and `UpdateStruct(cfg)` is the non-error-returning counterpart). Calling them step by step lets you combine struct fields with programmatic custom parsers:

```go
package main

import (
	"fmt"
	"net/url"

	"github.com/Attumm/settingo/settingo"
)

type DBConfig struct {
	Port   int    `settingo:"Database port"`
	DBHost string `settingo:"Database hostname"`
}

func main() {
	s := settingo.NewSettings()
	s.Args = []string{"myapp", "--dbhost=postgres://user:pass@db.internal:5432/app"}

	cfg := &DBConfig{
		Port:   5432,
		DBHost: "localhost",
	}

	s.LoadStruct(cfg)
	s.SetParsed("DBHOST", cfg.DBHost, "Database hostname or URL", func(raw string) string {
		if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
		return raw
	})

	if err := s.ParseE(); err != nil {
		panic(err)
	}
	if err := s.UpdateStructE(cfg); err != nil {
		panic(err)
	}
	fmt.Println(cfg.DBHost, cfg.Port)
}
```

---

## Programmatic API (`Set*` / `Get*`)

Every struct capability is available via typed `Set*` and `Get*` functions on the global `settingo.SETTINGS` instance or any `*settingo.Settings` instance:

| Registration | Retrieval | Default Delimiters |
|---|---|---|
| `Set(name, def, msg, opts...)` / `SetString(...)` | `Get(name) string` | — |
| `SetInt(name, def, msg, opts...)` | `GetInt(name) int` | — |
| `SetFloat(name, def, msg, opts...)` | `GetFloat(name) float64` | — |
| `SetDuration(name, def, msg, opts...)` | `GetDuration(name) time.Duration` | — |
| `SetBool(name, def, msg, opts...)` | `GetBool(name) bool` | — |
| `SetSlice(name, def, msg, sep, opts...)` | `GetSlice(name) []string` | `","` (or `sep` / `WithSep`) |
| `SetDict(name, def, msg, opts...)` | `GetDict(name) map[string]string` | `item=";"`, `key=":"` (`WithDictSeps`) |
| `SetMap(name, def, msg, opts...)` | `GetMap(name) map[string][]string` | `item=";"`, `key=":"`, `val=","` (`WithMapSeps`) |
| `SetEncrypted(name, def, msg, opts...)` | `GetEncrypted(name) (string, error)` / `MustGetEncrypted(name) string` | — |

```go
package main

import (
	"fmt"
	"time"

	"github.com/Attumm/settingo/settingo"
)

func main() {
	settingo.Reset()

	settingo.Set("SERVICE", "billing", "service name")
	settingo.SetString("HOST", "127.0.0.1", "bind address")
	settingo.SetInt("PORT", 8080, "server port", settingo.Options(80, 443, 8080))
	settingo.SetFloat("RATIO", 0.5, "sampling ratio", settingo.Options(0.1, 0.5, 1.0))
	settingo.SetDuration("TIMEOUT", 3*time.Second, "request timeout")
	settingo.SetBool("METRICS", true, "enable metrics endpoint")
	settingo.Set("METRICS_ADDR", ":9091", "metrics listen address", settingo.ShouldIf("METRICS"))
	settingo.SetSlice("REGIONS", []string{"eu-west-1", "us-east-1"}, "pipe-separated regions", "|")
	settingo.SetDict("LABELS", map[string]string{"tier": "backend"}, "flat labels", settingo.WithDictSeps(";", ":"))
	settingo.SetMap("HEADERS", map[string][]string{"Accept": {"application/json"}}, "headers", settingo.WithMapSeps(";", ":", ","))
	settingo.Set("DB_PASS", "dev_pass", "database password", settingo.Password())

	settingo.Parse(settingo.Verbose())

	fmt.Println(
		settingo.Get("SERVICE"),
		settingo.Get("HOST"),
		settingo.GetInt("PORT"),
		settingo.GetFloat("RATIO"),
		settingo.GetDuration("TIMEOUT"),
		settingo.GetBool("METRICS"),
		settingo.GetSlice("REGIONS"),
		settingo.GetDict("LABELS"),
		settingo.GetMap("HEADERS"),
		settingo.Parsed(),
	)
}
```

---

## Validation Directives, Options & Verbose Redaction

| Capability | Struct Tag (`settingo:"..."`) | Programmatic `Option` / `ParseOption` |
|---|---|---|
| Required via CLI or Env | `; should` (or `; should=true`) | `settingo.Should()` |
| Conditionally required | `; should_if=FlagA,FlagB` | `settingo.ShouldIf("FlagA", "FlagB")` |
| Allowed enum values | `; options=dev,staging,prod` | `settingo.Options("dev", "staging", "prod")` |
| Redact in startup output | `; password` (or `; password=true`) | `settingo.Password()` |
| Split-secret AES-256-GCM | `; encrypted` (implies `password`) | `settingo.Encrypted()` / `settingo.SetEncrypted(...)` |
| Slice / map-list delimiter | `; sep=\|` | `settingo.WithSep("\|")` |
| Flat `map[string]string` delimiters | `; item_sep=';'; key_sep=:` | `settingo.WithDictSeps(";", ":")` |
| `map[string][]string` delimiters | `; item_sep=';'; key_sep=:; sep=,` | `settingo.WithMapSeps(";", ":", ",")` |
| Print resolved startup settings | `--settingo-verbose` CLI flag | `settingo.Verbose()` passed to `Parse*` |

### Validation Semantics

- **`Should()` / `; should`**: Fails unless the setting is explicitly provided via CLI or environment variable, even when a non-empty default is registered.
- **`ShouldIf(flags...)` / `; should_if=A,B`**: Requires the target setting to be explicitly provided via CLI or environment whenever **all** prerequisite `flags` are explicitly set via CLI or environment (supports multi-flag and transitive chains).
- **`Options[T](allowed...)` / `; options=...`**: Type-parameterized (`Options(80, 443, 8080)`, `Options("dev", "prod")`, `Options(0.25, 0.5)`). Validates scalar values and every element of a `[]string` slice against the allowed list.
- **Non-Short-Circuiting Aggregation**: `ParseE` and `ParseToE` evaluate all environment parse errors and validation rules in deterministic sorted flag order and combine them with `errors.Join`.

### Verbose Mode & Secret Redaction

Enabling verbose mode via `--settingo-verbose` on the command line or `settingo.Verbose()` prints resolved settings sorted alphabetically to `Output` (`os.Stdout` by default) while excluding `password` and `encrypted` settings:

```text
starting billing-service with vars:
	-host: 127.0.0.1
	-labels: map[tier:backend]
	-port: 8080
	-timeout: 3s
```

---

## Custom Input Parsers (`SetParsed*`)

Register custom transformation or clamping functions for inputs that need cleanup:

- `SetParsed(flagName, defaultStr, message, func(string) string, opts...)`
- `SetParsedInt(flagName, defaultStr, message, func(int) int, opts...)`
- `SetParsedFloat(flagName, defaultStr, message, func(float64) float64, opts...)`
- `SetParsedDuration(flagName, defaultStr, message, func(time.Duration) time.Duration, opts...)`

Custom parser functions execute **only** when a value is supplied via environment variable or CLI flag; untouched defaults remain unchanged.

```go
package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/Attumm/settingo/settingo"
)

func main() {
	s := settingo.NewSettings()
	s.Args = []string{"worker", "--username=AdminUser", "--retries=-5", "--discount=1.8", "--backoff=10ms"}

	s.SetParsed("USERNAME", "default-user", "Lowercase username", func(input string) string {
		if input == "" {
			return "anonymous"
		}
		return strings.ToLower(input)
	})

	s.SetParsedInt("RETRIES", "3", "Retries clamped to >= 0", func(n int) int {
		if n < 0 {
			return 0
		}
		return n
	})

	s.SetParsedFloat("DISCOUNT", "0.0", "Discount clamped to [0, 1]", func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	})

	s.SetParsedDuration("BACKOFF", "100ms", "Minimum 100ms backoff", func(d time.Duration) time.Duration {
		if d < 100*time.Millisecond {
			return 100 * time.Millisecond
		}
		return d
	})

	if err := s.ParseE(); err != nil {
		panic(err)
	}
	fmt.Println(s.Get("USERNAME"), s.GetInt("RETRIES"), s.GetFloat("DISCOUNT"), s.GetDuration("BACKOFF"))
}
```

---

## Isolated Instances, Lifecycle & Testing (`NewSettings`)

For libraries, multi-component binaries, or `t.Parallel()` tests, construct isolated instances with `settingo.NewSettings()` instead of mutating the global `settingo.SETTINGS` singleton:

- **Injectable Hooks**:
  - `Args []string`: Overrides `os.Args` (`Args[0]` is the program name). Go test runner flags (`-test.*` / `--test.*` and their arguments) are stripped automatically so `go test` invocations never trigger unknown-flag errors.
  - `LookupEnv func(string) (string, bool)`: Overrides `os.LookupEnv`.
  - `Output io.Writer`: Overrides `os.Stdout` (used by `--settingo-verbose` / `Verbose()`).
  - `ErrOutput io.Writer`: Overrides `os.Stderr` (used by `--help` usage and `Parse` / `ParseTo` error output).
  - `ExitFunc func(int)`: Overrides `os.Exit` (`0` on `--help`, `1` on `Parse` / `ParseTo` failure).
- **Single-Parse Guard & Reset**: Each `Settings` instance can only be parsed once (`s.Parsed()` reports whether parsing succeeded; a second `ParseE()` returns an error). Call `s.Reset()` (or `settingo.Reset()` for `SETTINGS`) to restore a clean unparsed state while preserving `ContextualCasing`.
- **Post-Parse Metadata Cleanup**: Once `ParseE` completes, transient registration maps (help messages, custom parser closures, separator tables, and validation metadata) are released (`nil`ed) so long-running processes retain only the resolved values.
- **Stepwise Input Loading**: `s.HandleOSInput()` and `s.HandleCMDLineInput()` are exported if you ever need to inspect intermediate state between environment loading and isolated `flag.FlagSet` parsing.

```go
package main

import (
	"bytes"
	"fmt"

	"github.com/Attumm/settingo/settingo"
)

func main() {
	var stdout, stderr bytes.Buffer

	s := settingo.NewSettings()
	s.Args = []string{"api-gateway", "--env=staging"}
	s.LookupEnv = func(key string) (string, bool) {
		if key == "API_TOKEN" {
			return "secret-token", true
		}
		return "", false
	}
	s.Output = &stdout
	s.ErrOutput = &stderr
	s.ExitFunc = func(code int) {
		fmt.Println("exited with code:", code)
	}

	s.Set("API_TOKEN", "", "Upstream API token", settingo.Should(), settingo.Password())
	s.Set("ENV", "dev", "Environment", settingo.Options("dev", "staging", "prod"))

	if err := s.ParseE(settingo.Verbose()); err != nil {
		fmt.Println("invalid config:", err)
		return
	}
	fmt.Print(stdout.String())
	fmt.Println("env =", s.Get("ENV"), "parsed =", s.Parsed())
}
```

---

## Split-Secret Encryption & `cmd/settingo` CLI

`settingo` includes zero-dependency AES-256-GCM split-secret encryption so compromising only environment variables (for example, a container inspect or `/proc/<pid>/environ` leak) or only process arguments (`ps aux`) cannot reveal your secret:

- **Environment variable (`ENV`)**: Holds `<24-char hex 12-byte random nonce><hex ciphertext + 16-byte GCM tag>`.
- **CLI flag (`--flag`)**: Holds the 32-byte ASCII key.

### 1. Generate Credentials with `cmd/settingo`

`cmd/settingo` supports three `--settingo-mode` operations (`generate`, `encrypt`, `decrypt`) and optional flags `-settingo-key`, `-settingo-input`, and `-settingo-nonce` (24-char hex nonce override for deterministic vectors):

```bash
# Interactive prompt (disables terminal echo, generates a random 32-byte key + random 12-byte nonce)
go run github.com/Attumm/settingo/cmd/settingo@latest --settingo-mode generate
# Password:
#
# cli: wNn30Cp3tJPNVvm4OsNYUr42BjY0pRSm
# env: 8f4e2b91c0d3a74561e2f809b3c4d5e6a1b2c3d4e5f6...

# Non-interactive encrypt with an existing 32-byte key
go run github.com/Attumm/settingo/cmd/settingo@latest \
  --settingo-mode encrypt \
  -settingo-key wNn30Cp3tJPNVvm4OsNYUr42BjY0pRSm \
  -settingo-input "my-production-secret"

# Verify decryption
go run github.com/Attumm/settingo/cmd/settingo@latest \
  --settingo-mode decrypt \
  -settingo-key wNn30Cp3tJPNVvm4OsNYUr42BjY0pRSm \
  -settingo-input <hex-payload>
```

### 2. Local-Dev Fallback vs Production Enforcement (`; should`)

- **Local development convenience**: If an `encrypted` field has a **non-empty default** and **no** `should` directive, running locally with neither CLI key nor environment ciphertext falls back cleanly to the default value. Supplying only one half (CLI without env, or env without CLI) always fails validation.
- **Production enforcement**: Add `; should` (or `settingo.Should()`) or leave the default `""` to require both the environment ciphertext and CLI key at startup.

```go
package main

import (
	"fmt"

	"github.com/Attumm/settingo/settingo"
)

type SecretConfig struct {
	DBPass string `settingo:"Database password; encrypted; should"`
}

func main() {
	key, err := settingo.GenerateKey(32)
	if err != nil {
		panic(err)
	}
	payloadHex, err := settingo.Encrypt([]byte(key), "prod-db-password")
	if err != nil {
		panic(err)
	}

	s := settingo.NewSettings()
	s.LookupEnv = func(k string) (string, bool) {
		if k == "DBPASS" {
			return payloadHex, true
		}
		return "", false
	}
	s.Args = []string{"billing-api", "--dbpass", key}

	cfg := &SecretConfig{}
	if err := s.ParseToE(cfg); err != nil {
		panic(err)
	}
	fmt.Println("decrypted struct field matches:", cfg.DBPass == "prod-db-password")
}
```

### 3. Programmatic Encryption & Crypto Helpers

In addition to `SetEncrypted`, `GetEncrypted`, and `MustGetEncrypted`, `settingo` exports its underlying cryptographic primitives:

- `GenerateKey(length int) (string, error)`: Generates a random alphanumeric key using `crypto/rand` (`length <= 0` defaults to `32`; minimum `5`), guaranteed to contain uppercase, lowercase, and at least three digits.
- `Encrypt(key []byte, plaintext string) (string, error)` & `Decrypt(key []byte, payloadHex string) (string, error)`: Random 12-byte nonce prepended as 24 hex characters to the ciphertext+tag.
- `EncryptWithNonce(key []byte, plaintext string, nonce []byte) (string, error)` & `DecryptWithNonce(key []byte, ciphertextHex string, nonce []byte) (string, error)`: Explicit 12-byte nonce helpers (interoperable with [`settipy`](https://github.com/Attumm/settipy)).

```go
package main

import (
	"fmt"

	"github.com/Attumm/settingo/settingo"
)

func main() {
	s := settingo.NewSettings()
	s.Args = []string{"local-dev-app"}
	s.LookupEnv = func(string) (string, bool) { return "", false }

	s.SetEncrypted("DBPASS", "local_dev_fallback", "Database secret")
	if err := s.ParseE(); err != nil {
		panic(err)
	}

	secret, err := s.GetEncrypted("DBPASS")
	if err != nil {
		panic(err)
	}
	fmt.Println("resolved secret:", secret, "must:", s.MustGetEncrypted("DBPASS"))
}
```

---

## Map, Dict & String Utilities

`settingo` exports deterministic serialization and parsing helpers (keys sorted alphabetically on output) along with default delimiter constants `ITEM_DELIMITER` (`";"`), `KEY_SEP` (`":"`), `VAL_SEP` (`","`), and the `MapSeps` struct (`ItemSep`, `KeySep`, `ValSep`):

- **Flat `map[string]string` (`Dict`)**:
  - `ParseLineToDict(s string) map[string]string`
  - `ParseLineToDictWithSeps(s, itemSep, keySep string) map[string]string`
  - `ParseDictToLine(m map[string]string) string`
  - `ParseDictToLineWithSeps(m map[string]string, itemSep, keySep string) string`
- **Multi-value `map[string][]string` (`Map`)**:
  - `ParseLineToMap(s string) map[string][]string`
  - `ParseLineToMapWithSeps(s, itemSep, keySep, valSep string) map[string][]string`
  - `ParseMapToLine(m map[string][]string) string`
  - `ParseMapToLineWithSeps(m map[string][]string, itemSep, keySep, valSep string) string`
  - `FlattenMapStrSlice(ss map[string][]string) []string`: Deduplicates all string elements across all map slices.

```go
package main

import (
	"fmt"
	"sort"

	"github.com/Attumm/settingo/settingo"
)

func main() {
	dict := settingo.ParseLineToDict("env:prod;region:eu-west-1")
	fmt.Println(settingo.ParseDictToLine(dict))

	headers := settingo.ParseLineToMapWithSeps("Accept=json,xml&Cache=no-store", "&", "=", ",")
	fmt.Println(settingo.ParseMapToLineWithSeps(headers, settingo.ITEM_DELIMITER, settingo.KEY_SEP, settingo.VAL_SEP))

	uniqueVals := settingo.FlattenMapStrSlice(headers)
	sort.Strings(uniqueVals)
	fmt.Println(uniqueVals)
}
```

---

## Development & Verification

`settingo` separates its zero-dependency production module (`go.mod`) from its pinned linter and scanner module (`go.tool.mod` using Go's `tool` directive) — see [CONTRIBUTING.md](CONTRIBUTING.md) for details. Every fenced ```` ```go ```` block in this `README.md` is parsed and type-checked directly by `settingo/readme_test.go`.

```bash
bash scripts/build_dev.sh  # install pinned tools from go.tool.mod
bash scripts/formatter.sh  # gofmt -s -w .
bash scripts/verify.sh     # gofmt -s, go vet, staticcheck, golangci-lint, govulncheck, go test -race -cover
bash scripts/tests.sh      # fail-fast verbose unit, Example*, and README tests
bash scripts/fuzz.sh 5s    # property-based fuzzing tests
```

---

## License

MIT — see [LICENSE](LICENSE).
