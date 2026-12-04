package settingo

import "time"

// SETTINGS is the package-level default [Settings] instance used by top-level
// helper functions such as [Set], [Get], [Parse], and [ParseTo].
//
// For isolated configuration in libraries or parallel unit tests, prefer
// constructing an independent instance with [NewSettings].
var SETTINGS = *NewSettings()

// Reset clears the global [SETTINGS] instance back to a clean, unparsed state
// while preserving its current [Settings.ContextualCasing] setting.
func Reset() {
	SETTINGS.Reset()
}

// Parsed reports whether [Parse], [ParseE], [ParseTo], or [ParseToE] has
// completed successfully on the global [SETTINGS] instance.
func Parsed() bool {
	return SETTINGS.Parsed()
}

// Get returns the resolved string value of flagName from the global [SETTINGS] instance.
// Flag lookup obeys [Settings.ContextualCasing].
func Get(x string) string {
	return SETTINGS.Get(x)
}

// Set registers a string setting on the global [SETTINGS] instance with defaultVar,
// a `--help` message, and optional [Option] modifiers such as [Should], [Options],
// [Password], or [Encrypted].
func Set(flagName, defaultVar, message string, opts ...Option) {
	SETTINGS.Set(flagName, defaultVar, message, opts...)
}

// SetString registers a string setting on the global [SETTINGS] instance.
// It is an explicit type-named alias for [Set].
func SetString(flagName, defaultVar, message string, opts ...Option) {
	SETTINGS.SetString(flagName, defaultVar, message, opts...)
}

// SetEncrypted registers a split-secret AES-256-GCM string setting on the global
// [SETTINGS] instance. See [Settings.SetEncrypted] and [Encrypted] for key,
// environment ciphertext, and local-development fallback semantics.
func SetEncrypted(flagName, defaultVar, message string, opts ...Option) {
	SETTINGS.SetEncrypted(flagName, defaultVar, message, opts...)
}

// SetInt registers an int setting on the global [SETTINGS] instance with defaultVar,
// a `--help` message, and optional [Option] modifiers.
func SetInt(flagName string, defaultVar int, message string, opts ...Option) {
	SETTINGS.SetInt(flagName, defaultVar, message, opts...)
}

// SetFloat registers a float64 setting on the global [SETTINGS] instance with
// defaultVar, a `--help` message, and optional [Option] modifiers.
func SetFloat(flagName string, defaultVar float64, message string, opts ...Option) {
	SETTINGS.SetFloat(flagName, defaultVar, message, opts...)
}

// SetDuration registers a [time.Duration] setting on the global [SETTINGS] instance
// with defaultVar, a `--help` message, and optional [Option] modifiers.
// Environment and CLI inputs use [time.ParseDuration] syntax (for example, `"250ms"`, `"5s"`).
func SetDuration(flagName string, defaultVar time.Duration, message string, opts ...Option) {
	SETTINGS.SetDuration(flagName, defaultVar, message, opts...)
}

// SetBool registers a bool setting on the global [SETTINGS] instance with defaultVar,
// a `--help` message, and optional [Option] modifiers.
// See [Settings.SetBool] for accepted truthy values and bare CLI flag syntax.
func SetBool(flagName string, defaultVar bool, message string, opts ...Option) {
	SETTINGS.SetBool(flagName, defaultVar, message, opts...)
}

// SetMap registers a `map[string][]string` setting on the global [SETTINGS] instance.
// Delimiters default to [ITEM_DELIMITER] (`";"`), [KEY_SEP] (`":"`), and [VAL_SEP] (`","`)
// unless overridden with [WithMapSeps] or [WithSep].
func SetMap(flagName string, defaultVar map[string][]string, message string, opts ...Option) {
	SETTINGS.SetMap(flagName, defaultVar, message, opts...)
}

// SetDict registers a flat `map[string]string` setting on the global [SETTINGS] instance.
// Delimiters default to [ITEM_DELIMITER] (`";"`) and [KEY_SEP] (`":"`) unless
// overridden with [WithDictSeps].
func SetDict(flagName string, defaultVar map[string]string, message string, opts ...Option) {
	SETTINGS.SetDict(flagName, defaultVar, message, opts...)
}

// SetSlice registers a `[]string` setting on the global [SETTINGS] instance using sep
// as the element delimiter (defaulting to `","` when sep is empty unless [WithSep] is passed).
// An explicitly empty `""` input from CLI or environment yields an empty slice `[]string{}`.
func SetSlice(flagName string, defaultVar []string, message string, sep string, opts ...Option) {
	SETTINGS.SetSlice(flagName, defaultVar, message, sep, opts...)
}

// SetParsed registers a string setting on the global [SETTINGS] instance with a custom
// transformation function invoked only when the setting is provided via environment
// variable or CLI flag (untouched defaultVar values are preserved as-is).
func SetParsed(flagName, defaultVar, message string, parserFunc func(string) string, opts ...Option) {
	SETTINGS.SetParsed(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedIntE registers an int setting on the global [SETTINGS] instance with a
// custom transformation function, returning an error if defaultVar is not a valid base-10 integer.
func SetParsedIntE(flagName, defaultVar, message string, parserFunc func(int) int, opts ...Option) error {
	return SETTINGS.SetParsedIntE(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedInt registers an int setting on the global [SETTINGS] instance whose defaultVar
// string is converted via `strconv.Atoi` and whose parserFunc transforms values supplied
// via environment variable or CLI flag.
func SetParsedInt(flagName, defaultVar, message string, parserFunc func(int) int, opts ...Option) {
	SETTINGS.SetParsedInt(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedFloatE registers a float64 setting on the global [SETTINGS] instance with a
// custom transformation function, returning an error if defaultVar is not a valid float64.
func SetParsedFloatE(flagName, defaultVar, message string, parserFunc func(float64) float64, opts ...Option) error {
	return SETTINGS.SetParsedFloatE(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedFloat registers a float64 setting on the global [SETTINGS] instance whose
// defaultVar string is converted via `strconv.ParseFloat` and whose parserFunc transforms
// values supplied via environment variable or CLI flag.
func SetParsedFloat(flagName, defaultVar, message string, parserFunc func(float64) float64, opts ...Option) {
	SETTINGS.SetParsedFloat(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedDurationE registers a [time.Duration] setting on the global [SETTINGS] instance
// with a custom transformation function, returning an error if defaultVar is not a valid duration.
func SetParsedDurationE(flagName, defaultVar, message string, parserFunc func(time.Duration) time.Duration, opts ...Option) error {
	return SETTINGS.SetParsedDurationE(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedDuration registers a [time.Duration] setting on the global [SETTINGS] instance
// whose defaultVar string is converted via [time.ParseDuration] and whose parserFunc
// transforms values supplied via environment variable or CLI flag.
func SetParsedDuration(flagName, defaultVar, message string, parserFunc func(time.Duration) time.Duration, opts ...Option) {
	SETTINGS.SetParsedDuration(flagName, defaultVar, message, parserFunc, opts...)
}

// GetInt returns the resolved int value of flagName from the global [SETTINGS] instance.
func GetInt(flagName string) int {
	return SETTINGS.GetInt(flagName)
}

// GetFloat returns the resolved float64 value of flagName from the global [SETTINGS] instance.
func GetFloat(flagName string) float64 {
	return SETTINGS.GetFloat(flagName)
}

// GetDuration returns the resolved [time.Duration] value of flagName from the global [SETTINGS] instance.
func GetDuration(flagName string) time.Duration {
	return SETTINGS.GetDuration(flagName)
}

// GetBool returns the resolved bool value of flagName from the global [SETTINGS] instance.
func GetBool(flagName string) bool {
	return SETTINGS.GetBool(flagName)
}

// GetMap returns the resolved `map[string][]string` value of flagName from the global [SETTINGS] instance.
func GetMap(flagName string) map[string][]string {
	return SETTINGS.GetMap(flagName)
}

// GetDict returns the resolved `map[string]string` value of flagName from the global [SETTINGS] instance.
func GetDict(flagName string) map[string]string {
	return SETTINGS.GetDict(flagName)
}

// GetSlice returns the resolved `[]string` value of flagName from the global [SETTINGS] instance.
func GetSlice(flagName string) []string {
	return SETTINGS.GetSlice(flagName)
}

// GetEncrypted decrypts and returns the plaintext of a split-secret encrypted setting
// from the global [SETTINGS] instance. See [Settings.GetEncrypted] for error conditions.
func GetEncrypted(flagName string) (string, error) {
	return SETTINGS.GetEncrypted(flagName)
}

// MustGetEncrypted decrypts and returns the plaintext of a split-secret encrypted setting
// from the global [SETTINGS] instance, panicking if decryption fails or the flag is not encrypted.
func MustGetEncrypted(flagName string) string {
	return SETTINGS.MustGetEncrypted(flagName)
}

// Parse resolves environment variables and command-line flags on the global [SETTINGS]
// instance. On invalid input or failed validation, Parse writes errors to stderr and exits
// with status code 1 (or 0 on `--help`). Use [ParseE] to handle errors without exiting.
func Parse(opts ...ParseOption) {
	SETTINGS.Parse(opts...)
}

// ParseE resolves environment variables and command-line flags on the global [SETTINGS]
// instance and returns any aggregated parse or validation errors without calling `os.Exit(1)`.
func ParseE(opts ...ParseOption) error {
	return SETTINGS.ParseE(opts...)
}

// ParseTo registers exported fields from the struct pointer `to` on the global [SETTINGS]
// instance, resolves CLI flags and environment variables, validates constraints, and writes
// resolved values back into `to`. On error, ParseTo prints to stderr and exits with code 1.
func ParseTo(to interface{}, opts ...ParseOption) {
	SETTINGS.ParseTo(to, opts...)
}

// ParseToE registers exported fields from the struct pointer `to` on the global [SETTINGS]
// instance, resolves CLI flags and environment variables, validates constraints, and writes
// resolved values back into `to`, returning any aggregated error without calling `os.Exit(1)`.
func ParseToE(to interface{}, opts ...ParseOption) error {
	return SETTINGS.ParseToE(to, opts...)
}

// LoadStructE inspects exported fields of `cfg` and registers them on the global [SETTINGS]
// instance, returning an error on invalid input or unsupported exported field types.
func LoadStructE(cfg interface{}) error {
	return SETTINGS.LoadStructE(cfg)
}
