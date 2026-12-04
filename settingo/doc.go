// Package settingo resolves application configuration from command-line flags,
// environment variables, and Go defaults using zero external dependencies.
//
// Defaults → Environment → CLI. Simple, predictable, explicit.
//
// # Overview
//
// Package settingo supports two interchangeable configuration styles:
//   - Struct binding via [ParseTo] and [ParseToE], which inspect exported struct
//     fields for typed Go defaults and read a single `settingo:"..."` struct tag
//     for help text, validation rules, custom delimiters, and secret handling.
//   - Programmatic registration via [Set], [SetString], [SetInt], [SetFloat],
//     [SetDuration], [SetBool], [SetSlice], [SetDict], [SetMap], [SetEncrypted],
//     and the custom parser helpers [SetParsed], [SetParsedInt], [SetParsedFloat],
//     and [SetParsedDuration], followed by [Parse] or [ParseE].
//
// Top-level package functions operate on the global [SETTINGS] instance for
// single-line convenience in `main`. Libraries, HTTP servers with custom startup
// recovery, and parallel tests can construct isolated instances with [NewSettings].
//
// # Precedence
//
// Every registered setting is resolved in strict order of precedence:
//  1. Command-line flags (`-flag val`, `--flag val`, `--flag=val`, or bare `-bool`)
//  2. Environment variables (`os.LookupEnv` or [Settings.LookupEnv])
//  3. Default values (struct literal fields or default arguments to `Set*`)
//
// By default ([Settings.ContextualCasing] = `true`), flag and struct field names are
// normalized to lowercase for CLI flags (`-port`, `--port`) and uppercase for
// environment variables (`PORT`). Setting `ContextualCasing = false` preserves exact
// case-sensitive names across both CLI flags and environment variables.
//
// If an integer, float, or duration environment variable contains a malformed value,
// [ParseE] records a descriptive parse error instead of silently falling back to the
// default. Because CLI flags have higher precedence, supplying a valid CLI flag for
// that same setting supersedes and clears the malformed environment variable error.
//
// # Struct Configuration
//
// Pass a non-nil struct pointer to [ParseTo] (exits on error) or [ParseToE]
// (returns an aggregated error):
//
//	type Config struct {
//		Host    string        `settingo:"Bind address"`
//		Port    int           `settingo:"Listen port; options=80,443,8080"`
//		Timeout time.Duration `settingo:"Read timeout"`
//		APIKey  string        `settingo:"Service API key; should; password"`
//	}
//
//	cfg := &Config{
//		Host:    "127.0.0.1",
//		Port:    8080,
//		Timeout: 5 * time.Second,
//	}
//	if err := settingo.ParseToE(cfg); err != nil {
//		log.Fatal(err)
//	}
//
// Struct tags divide segments on `;` (use `\;` or single quotes such as `item_sep=';'`
// when a delimiter itself is a semicolon). Supported tag directives are:
//   - `should` or `should=true`: require explicit CLI or environment input
//   - `should_if=FlagA,FlagB`: require explicit input when all listed flags are explicitly set
//   - `options=a,b,c`: restrict resolved value(s) to the allowed set
//   - `password` or `password=true`: redact from `--settingo-verbose` / [Verbose] startup output
//   - `encrypted` or `encrypted=true`: split-secret AES-256-GCM mode (implies `password`)
//   - `sep=<delim>`: element delimiter for `[]string` or `map[string][]string` (also supports legacy leading `sep=; help text`)
//   - `item_sep=<delim>`: entry delimiter for `map[string]string` or `map[string][]string`
//   - `key_sep=<delim>`: key-value delimiter for `map[string]string` or `map[string][]string`
//
// Any non-directive segment becomes the CLI `--help` description.
//
// # Programmatic Configuration
//
// Register typed flags on [SETTINGS] or an isolated [Settings] instance, attach
// [Option] modifiers ([Should], [ShouldIf], [Options], [Password], [Encrypted],
// [WithSep], [WithDictSeps], [WithMapSeps]), call [Parse] or [ParseE], and read
// values via [Get], [GetInt], [GetFloat], [GetDuration], [GetBool], [GetSlice],
// [GetDict], [GetMap], [GetEncrypted], or [MustGetEncrypted].
//
// # Validation and Security
//
// Validation never short-circuits on the first mistake: [ParseE] and [ParseToE]
// evaluate all environment parse errors, [Should], [ShouldIf], [Options], and
// [Encrypted] checks and combine every failure via [errors.Join].
//
// Passing `--settingo-verbose` on the command line or [Verbose] to [Parse] prints
// all resolved settings sorted alphabetically to `Output` (`os.Stdout` by default)
// while omitting any setting marked with [Password] or [Encrypted].
//
// For high-security deployments, [Encrypted] and [SetEncrypted] split an AES-256-GCM
// secret across two channels: the hex-encoded 12-byte nonce + ciphertext + GCM tag
// lives in the environment variable, while the 32-byte ASCII key is passed via CLI
// flag. Companion helpers [GenerateKey], [Encrypt], [Decrypt], [EncryptWithNonce],
// and [DecryptWithNonce] (plus the `cmd/settingo` CLI) generate and verify payloads.
package settingo
