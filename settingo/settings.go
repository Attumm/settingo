package settingo

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	durationType = reflect.TypeOf(time.Duration(0))
	osExit       = os.Exit
)

func truthiness(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "y", "true", "yes", "1":
		return true
	default:
		return false
	}
}

func splitSliceString(raw, sep string) []string {
	if raw == "" {
		return []string{}
	}
	return strings.Split(raw, sep)
}

type boolFlagValue struct {
	val bool
	set bool
}

func (b *boolFlagValue) String() string {
	return strconv.FormatBool(b.val)
}

func (b *boolFlagValue) Set(s string) error {
	b.set = true
	if s == "" {
		b.val = true
		return nil
	}
	b.val = truthiness(s)
	return nil
}

func (b *boolFlagValue) IsBoolFlag() bool {
	return true
}

type encryptedPair struct {
	key        []byte
	ciphertext string
}

// Settings manages configuration registration, precedence resolution (`CLI > Env > Default`),
// startup validation, secret redaction, and struct binding.
//
// Construct an isolated instance with [NewSettings] or use the global [SETTINGS] instance
// via top-level package functions.
type Settings struct {
	msg map[string]string
	// VarString stores registered and resolved string settings keyed by normalized flag name.
	VarString map[string]string
	// VarInt stores registered and resolved int settings keyed by normalized flag name.
	VarInt map[string]int
	// VarFloat stores registered and resolved float64 settings keyed by normalized flag name.
	VarFloat map[string]float64
	// VarDuration stores registered and resolved time.Duration settings keyed by normalized flag name.
	VarDuration map[string]time.Duration
	// VarBool stores registered and resolved bool settings keyed by normalized flag name.
	VarBool map[string]bool
	// VarMap stores registered and resolved map[string][]string settings keyed by normalized flag name.
	VarMap map[string]map[string][]string
	// VarMapSeps stores transient MapSeps delimiters for VarMap entries prior to Parse completion.
	VarMapSeps map[string]MapSeps
	// VarDict stores registered and resolved flat map[string]string settings keyed by normalized flag name.
	VarDict map[string]map[string]string
	// VarDictSeps stores transient MapSeps delimiters for VarDict entries prior to Parse completion.
	VarDictSeps map[string]MapSeps
	// VarSlice stores registered and resolved []string settings keyed by normalized flag name.
	VarSlice map[string][]string
	// VarSliceSep stores transient element delimiters for VarSlice entries prior to Parse completion.
	VarSliceSep map[string]string
	// Parsers stores custom string transformations registered via SetParsed (cleared after Parse).
	Parsers map[string]func(string) string
	// ParsersInt stores custom int transformations registered via SetParsedInt (cleared after Parse).
	ParsersInt map[string]func(int) int
	// ParsersFloat stores custom float64 transformations registered via SetParsedFloat (cleared after Parse).
	ParsersFloat map[string]func(float64) float64
	// ParsersDuration stores custom time.Duration transformations registered via SetParsedDuration (cleared after Parse).
	ParsersDuration map[string]func(time.Duration) time.Duration
	// ContextualCasing controls flag and environment name normalization (true by default).
	// When true, flag names normalize to lowercase for CLI flags (-port) and uppercase for
	// environment variables (PORT). Set to false for exact case-sensitive matching.
	ContextualCasing bool
	// Verbose controls whether resolved non-secret settings are printed to Output at startup.
	// It can also be enabled via --settingo-verbose on the CLI or the Verbose() ParseOption.
	Verbose bool

	// Args overrides os.Args when non-nil (Args[0] is the program name; -test.* flags are filtered automatically).
	Args []string
	// LookupEnv overrides os.LookupEnv when non-nil.
	LookupEnv func(string) (string, bool)
	// Output overrides os.Stdout for startup verbose logging when non-nil.
	Output io.Writer
	// ErrOutput overrides os.Stderr for --help usage and error messages when non-nil.
	ErrOutput io.Writer
	// ExitFunc overrides os.Exit when non-nil (invoked with 0 on --help and 1 on Parse/ParseTo failure).
	ExitFunc func(int)

	meta             map[string]*fieldMeta
	encrypted        map[string]*encryptedPair
	encryptedDefs    map[string]string
	explicitlySet    map[string]bool
	envSet           map[string]bool
	cliSet           map[string]bool
	envParseErrs     map[string]error
	defaultParseErrs map[string]error
	structErrs       []error
	parsed           bool
}

// NewSettings constructs an initialized, isolated [Settings] instance with
// [Settings.ContextualCasing] enabled (`true`).
func NewSettings() *Settings {
	s := &Settings{
		ContextualCasing: true,
	}
	s.ensureInit()
	return s
}

func initMapIfNil[K comparable, V any](m *map[K]V) {
	if *m == nil {
		*m = make(map[K]V)
	}
}

func (s *Settings) ensureInit() {
	s.ensureValueMaps()
	s.ensureMetaMaps()
}

func (s *Settings) ensureValueMaps() {
	initMapIfNil(&s.msg)
	initMapIfNil(&s.VarString)
	initMapIfNil(&s.VarInt)
	initMapIfNil(&s.VarFloat)
	initMapIfNil(&s.VarDuration)
	initMapIfNil(&s.VarBool)
	initMapIfNil(&s.VarMap)
	initMapIfNil(&s.VarMapSeps)
	initMapIfNil(&s.VarDict)
	initMapIfNil(&s.VarDictSeps)
	initMapIfNil(&s.VarSlice)
	initMapIfNil(&s.VarSliceSep)
}

func (s *Settings) ensureMetaMaps() {
	initMapIfNil(&s.Parsers)
	initMapIfNil(&s.ParsersInt)
	initMapIfNil(&s.ParsersFloat)
	initMapIfNil(&s.ParsersDuration)
	initMapIfNil(&s.meta)
	initMapIfNil(&s.encrypted)
	initMapIfNil(&s.encryptedDefs)
	initMapIfNil(&s.explicitlySet)
	initMapIfNil(&s.envSet)
	initMapIfNil(&s.cliSet)
	initMapIfNil(&s.envParseErrs)
	initMapIfNil(&s.defaultParseErrs)
}

// Reset clears all registered settings, transient metadata, custom hooks, and parsed
// state on s while preserving its current [Settings.ContextualCasing] value.
func (s *Settings) Reset() {
	contextual := s.ContextualCasing
	*s = Settings{
		ContextualCasing: contextual,
	}
	s.ensureInit()
}

// Parsed reports whether [Settings.Parse], [Settings.ParseE], [Settings.ParseTo],
// or [Settings.ParseToE] has completed successfully on s.
func (s *Settings) Parsed() bool {
	return s.parsed
}

func (s *Settings) normalizeKey(flagName string) string {
	if s.ContextualCasing {
		return strings.ToLower(flagName)
	}
	return flagName
}

func (s *Settings) envKey(key string) string {
	if s.ContextualCasing {
		return strings.ToUpper(key)
	}
	return key
}

func (s *Settings) lookupEnv(key string) (string, bool) {
	if s.LookupEnv != nil {
		return s.LookupEnv(key)
	}
	return os.LookupEnv(key)
}

func (s *Settings) args() []string {
	if s.Args != nil {
		return s.Args
	}
	return os.Args
}

func (s *Settings) stdout() io.Writer {
	if s.Output != nil {
		return s.Output
	}
	return os.Stdout
}

func (s *Settings) stderr() io.Writer {
	if s.ErrOutput != nil {
		return s.ErrOutput
	}
	return os.Stderr
}

func (s *Settings) exit(code int) {
	if s.ExitFunc != nil {
		s.ExitFunc(code)
		return
	}
	osExit(code)
}

func (s *Settings) applyOptions(key string, opts []Option) *fieldMeta {
	m := s.meta[key]
	if m == nil {
		m = &fieldMeta{}
		s.meta[key] = m
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

func defaultStr(val, fallback string) string {
	if val != "" {
		return val
	}
	return fallback
}

// Set registers a string setting with defaultVar, a `--help` message, and optional
// [Option] modifiers ([Should], [ShouldIf], [Options], [Password], [Encrypted]).
func (s *Settings) Set(flagName, defaultVar, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	m := s.applyOptions(key, opts)
	if m.encrypted {
		s.encryptedDefs[key] = defaultVar
		s.encrypted[key] = nil
		delete(s.VarString, key)
		return
	}
	s.VarString[key] = defaultVar
}

// SetString registers a string setting with defaultVar, a `--help` message, and
// optional [Option] modifiers. It is an explicit type-named alias for [Settings.Set].
func (s *Settings) SetString(flagName, defaultVar, message string, opts ...Option) {
	s.Set(flagName, defaultVar, message, opts...)
}

// SetEncrypted registers a split-secret AES-256-GCM string setting (automatically
// applying [Encrypted] and [Password]).
//
// At runtime, the hex-encoded 12-byte nonce + ciphertext + GCM tag is read from the
// environment variable and the 32-byte ASCII key is read from the CLI flag. If neither
// is set and defaultVar is non-empty without [Should], defaultVar is returned by
// [Settings.GetEncrypted] as a local-development fallback.
func (s *Settings) SetEncrypted(flagName, defaultVar, message string, opts ...Option) {
	allOpts := append([]Option{Encrypted()}, opts...)
	s.Set(flagName, defaultVar, message, allOpts...)
}

// SetInt registers an int setting with defaultVar, a `--help` message, and optional
// [Option] modifiers. Malformed integer environment variables produce an error in
// [Settings.ParseE] unless overridden by a valid CLI flag.
func (s *Settings) SetInt(flagName string, defaultVar int, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarInt[key] = defaultVar
	delete(s.defaultParseErrs, key)
	s.applyOptions(key, opts)
}

// SetFloat registers a float64 setting with defaultVar, a `--help` message, and
// optional [Option] modifiers. Malformed float environment variables produce an error
// in [Settings.ParseE] unless overridden by a valid CLI flag.
func (s *Settings) SetFloat(flagName string, defaultVar float64, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarFloat[key] = defaultVar
	delete(s.defaultParseErrs, key)
	s.applyOptions(key, opts)
}

// SetDuration registers a [time.Duration] setting with defaultVar, a `--help` message,
// and optional [Option] modifiers. Environment and CLI values use [time.ParseDuration]
// format (such as `"300ms"`, `"5s"`, `"2m"`).
func (s *Settings) SetDuration(flagName string, defaultVar time.Duration, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarDuration[key] = defaultVar
	delete(s.defaultParseErrs, key)
	s.applyOptions(key, opts)
}

// SetBool registers a bool setting with defaultVar, a `--help` message, and optional
// [Option] modifiers.
//
// Environment variables and explicit `--flag=<val>` arguments treat `"y"`, `"yes"`,
// `"true"`, and `"1"` (case-insensitive, trimmed) as `true`, and any other non-empty
// value as `false`. Passing a bare `-flag` or `--flag` on the command line sets `true`.
func (s *Settings) SetBool(flagName string, defaultVar bool, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarBool[key] = defaultVar
	s.applyOptions(key, opts)
}

// SetMap registers a `map[string][]string` setting with a defensive copy of defaultVar,
// a `--help` message, and optional [Option] modifiers. Delimiters default to
// [ITEM_DELIMITER] (`";"`), [KEY_SEP] (`":"`), and [VAL_SEP] (`","`), configurable
// via [WithMapSeps] or [WithSep].
func (s *Settings) SetMap(flagName string, defaultVar map[string][]string, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarMap[key] = cloneMapOfSlices(defaultVar)
	m := s.applyOptions(key, opts)
	prev := s.VarMapSeps[key]
	s.VarMapSeps[key] = MapSeps{
		ItemSep: defaultStr(m.itemSep, defaultStr(prev.ItemSep, ITEM_DELIMITER)),
		KeySep:  defaultStr(m.keySep, defaultStr(prev.KeySep, KEY_SEP)),
		ValSep:  defaultStr(m.sep, defaultStr(prev.ValSep, VAL_SEP)),
	}
}

// SetDict registers a flat `map[string]string` setting with a defensive copy of
// defaultVar, a `--help` message, and optional [Option] modifiers. Delimiters default
// to [ITEM_DELIMITER] (`";"`) and [KEY_SEP] (`":"`), configurable via [WithDictSeps].
func (s *Settings) SetDict(flagName string, defaultVar map[string]string, message string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarDict[key] = cloneDict(defaultVar)
	m := s.applyOptions(key, opts)
	prev := s.VarDictSeps[key]
	s.VarDictSeps[key] = MapSeps{
		ItemSep: defaultStr(m.itemSep, defaultStr(prev.ItemSep, ITEM_DELIMITER)),
		KeySep:  defaultStr(m.keySep, defaultStr(prev.KeySep, KEY_SEP)),
	}
}

// SetSlice registers a `[]string` setting with a defensive copy of defaultVar, a
// `--help` message, element separator sep (defaulting to `","` when empty unless
// [WithSep] is given), and optional [Option] modifiers. An explicitly empty `""`
// input from environment or CLI resolves to an empty slice `[]string{}`.
func (s *Settings) SetSlice(flagName string, defaultVar []string, message string, sep string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	m := s.applyOptions(key, opts)
	sep = defaultStr(sep, defaultStr(m.sep, ","))
	s.msg[key] = message
	s.VarSlice[key] = cloneSlice(defaultVar)
	s.VarSliceSep[key] = sep
}

// SetParsed registers a string setting whose parserFunc transforms inputs supplied
// via environment variable or CLI flag. If neither environment nor CLI provides the
// setting, defaultVar is retained without invoking parserFunc.
func (s *Settings) SetParsed(flagName, defaultVar, message string, parserFunc func(string) string, opts ...Option) {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	s.VarString[key] = defaultVar
	s.Parsers[key] = parserFunc
	s.applyOptions(key, opts)
}

// SetParsedIntE registers an int setting whose parserFunc transforms parsed integers
// supplied via environment variable or CLI flag, returning an error if defaultVar is
// not a valid base-10 integer (and recording it for precheck validation in [Settings.ParseE]).
func (s *Settings) SetParsedIntE(flagName, defaultVar, message string, parserFunc func(int) int, opts ...Option) error {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	defInt, err := strconv.Atoi(defaultVar)
	s.VarInt[key] = defInt
	s.ParsersInt[key] = parserFunc
	s.applyOptions(key, opts)
	if err != nil {
		parseErr := fmt.Errorf("flag: %s invalid default int %q: %w", key, defaultVar, err)
		s.defaultParseErrs[key] = parseErr
		return parseErr
	}
	delete(s.defaultParseErrs, key)
	return nil
}

// SetParsedInt registers an int setting (converting defaultVar via `strconv.Atoi`)
// whose parserFunc transforms parsed integers supplied via environment variable or CLI flag.
// If defaultVar is malformed, [Settings.ParseE] / [Settings.Parse] fails during precheck.
func (s *Settings) SetParsedInt(flagName, defaultVar, message string, parserFunc func(int) int, opts ...Option) {
	_ = s.SetParsedIntE(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedFloatE registers a float64 setting whose parserFunc transforms parsed floats
// supplied via environment variable or CLI flag, returning an error if defaultVar is
// not a valid float64 (and recording it for precheck validation in [Settings.ParseE]).
func (s *Settings) SetParsedFloatE(flagName, defaultVar, message string, parserFunc func(float64) float64, opts ...Option) error {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	defFloat, err := strconv.ParseFloat(defaultVar, 64)
	s.VarFloat[key] = defFloat
	s.ParsersFloat[key] = parserFunc
	s.applyOptions(key, opts)
	if err != nil {
		parseErr := fmt.Errorf("flag: %s invalid default float %q: %w", key, defaultVar, err)
		s.defaultParseErrs[key] = parseErr
		return parseErr
	}
	delete(s.defaultParseErrs, key)
	return nil
}

// SetParsedFloat registers a float64 setting (converting defaultVar via `strconv.ParseFloat`)
// whose parserFunc transforms parsed floats supplied via environment variable or CLI flag.
// If defaultVar is malformed, [Settings.ParseE] / [Settings.Parse] fails during precheck.
func (s *Settings) SetParsedFloat(flagName, defaultVar, message string, parserFunc func(float64) float64, opts ...Option) {
	_ = s.SetParsedFloatE(flagName, defaultVar, message, parserFunc, opts...)
}

// SetParsedDurationE registers a [time.Duration] setting whose parserFunc transforms parsed
// durations supplied via environment variable or CLI flag, returning an error if defaultVar
// is not a valid duration (and recording it for precheck validation in [Settings.ParseE]).
func (s *Settings) SetParsedDurationE(flagName, defaultVar, message string, parserFunc func(time.Duration) time.Duration, opts ...Option) error {
	s.ensureInit()
	key := s.normalizeKey(flagName)
	s.msg[key] = message
	defDur, err := time.ParseDuration(defaultVar)
	s.VarDuration[key] = defDur
	s.ParsersDuration[key] = parserFunc
	s.applyOptions(key, opts)
	if err != nil {
		parseErr := fmt.Errorf("flag: %s invalid default duration %q: %w", key, defaultVar, err)
		s.defaultParseErrs[key] = parseErr
		return parseErr
	}
	delete(s.defaultParseErrs, key)
	return nil
}

// SetParsedDuration registers a [time.Duration] setting (converting defaultVar via
// [time.ParseDuration]) whose parserFunc transforms parsed durations supplied via
// environment variable or CLI flag. If defaultVar is malformed, [Settings.ParseE] /
// [Settings.Parse] fails during precheck.
func (s *Settings) SetParsedDuration(flagName, defaultVar, message string, parserFunc func(time.Duration) time.Duration, opts ...Option) {
	_ = s.SetParsedDurationE(flagName, defaultVar, message, parserFunc, opts...)
}

// Get returns the resolved string value of flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) Get(flagName string) string {
	return s.VarString[s.normalizeKey(flagName)]
}

// GetInt returns the resolved int value of flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) GetInt(flagName string) int {
	return s.VarInt[s.normalizeKey(flagName)]
}

// GetFloat returns the resolved float64 value of flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) GetFloat(flagName string) float64 {
	return s.VarFloat[s.normalizeKey(flagName)]
}

// GetDuration returns the resolved [time.Duration] value of flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) GetDuration(flagName string) time.Duration {
	return s.VarDuration[s.normalizeKey(flagName)]
}

// GetBool returns the resolved bool value of flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) GetBool(flagName string) bool {
	return s.VarBool[s.normalizeKey(flagName)]
}

// GetMap returns a defensive deep copy of the resolved `map[string][]string` value
// of flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) GetMap(flagName string) map[string][]string {
	return cloneMapOfSlices(s.VarMap[s.normalizeKey(flagName)])
}

// GetDict returns a defensive copy of the resolved `map[string]string` value of
// flagName (normalized via [Settings.ContextualCasing]).
func (s Settings) GetDict(flagName string) map[string]string {
	return cloneDict(s.VarDict[s.normalizeKey(flagName)])
}

// GetSlice returns a defensive copy of the resolved `[]string` value of flagName
// (normalized via [Settings.ContextualCasing]).
func (s Settings) GetSlice(flagName string) []string {
	return cloneSlice(s.VarSlice[s.normalizeKey(flagName)])
}

// GetEncrypted decrypts and returns the plaintext for a setting registered with
// [Settings.SetEncrypted] or [Encrypted]. If neither CLI key nor environment
// ciphertext was supplied and a non-empty default exists, GetEncrypted returns that
// default. Otherwise it returns an error if the flag is unregistered, missing half
// of the split secret, or fails AES-GCM authentication.
func (s Settings) GetEncrypted(flagName string) (string, error) {
	key := s.normalizeKey(flagName)
	pair, ok := s.encrypted[key]
	if !ok {
		return "", fmt.Errorf("flag %q is not registered as encrypted", flagName)
	}
	if pair == nil {
		if def, hasDef := s.encryptedDefs[key]; hasDef && def != "" {
			return def, nil
		}
		return "", fmt.Errorf("flag %q encrypted credentials not set", flagName)
	}
	return Decrypt(pair.key, pair.ciphertext)
}

// MustGetEncrypted decrypts and returns an encrypted setting via [Settings.GetEncrypted],
// panicking if an error occurs.
func (s Settings) MustGetEncrypted(flagName string) string {
	val, err := s.GetEncrypted(flagName)
	if err != nil {
		panic(err)
	}
	return val
}

func (s *Settings) markEnvSet(key string) {
	s.envSet[key] = true
	s.explicitlySet[key] = true
}

// HandleOSInput loads environment variables (via [Settings.LookupEnv] or `os.LookupEnv`)
// into all registered settings and records any numeric or duration parse errors for
// subsequent reporting in [Settings.ParseE]. Most callers should use [Settings.Parse]
// or [Settings.ParseE], which invoke HandleOSInput automatically.
func (s *Settings) HandleOSInput() {
	s.ensureInit()
	s.loadEnvScalars()
	s.loadEnvCollections()
	s.loadEnvEncrypted()
}

func (s *Settings) loadEnvScalars() {
	for key := range s.VarString {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			s.setResolvedString(key, varEnv)
		}
	}
	s.loadEnvIntsAndFloats()
	s.loadEnvDurations()
	for key := range s.VarBool {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			s.VarBool[key] = truthiness(varEnv)
		}
	}
}

func (s *Settings) loadEnvIntsAndFloats() {
	for key := range s.VarInt {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			num, err := strconv.Atoi(varEnv)
			if err != nil {
				s.envParseErrs[key] = fmt.Errorf("flag: %s invalid int %q in environment variable %s: %w", key, varEnv, s.envKey(key), err)
				continue
			}
			s.setResolvedInt(key, num)
		}
	}
	for key := range s.VarFloat {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			num, err := strconv.ParseFloat(varEnv, 64)
			if err != nil {
				s.envParseErrs[key] = fmt.Errorf("flag: %s invalid float %q in environment variable %s: %w", key, varEnv, s.envKey(key), err)
				continue
			}
			s.setResolvedFloat(key, num)
		}
	}
}

func (s *Settings) loadEnvDurations() {
	for key := range s.VarDuration {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			dur, err := time.ParseDuration(varEnv)
			if err != nil {
				s.envParseErrs[key] = fmt.Errorf("flag: %s invalid duration %q in environment variable %s: %w", key, varEnv, s.envKey(key), err)
				continue
			}
			s.setResolvedDuration(key, dur)
		}
	}
}

func (s *Settings) loadEnvCollections() {
	for key := range s.VarMap {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			seps := s.mapSepsFor(key)
			s.VarMap[key] = ParseLineToMapWithSeps(varEnv, seps.ItemSep, seps.KeySep, seps.ValSep)
		}
	}
	for key := range s.VarDict {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			seps := s.dictSepsFor(key)
			s.VarDict[key] = ParseLineToDictWithSeps(varEnv, seps.ItemSep, seps.KeySep)
		}
	}
	for key := range s.VarSlice {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			s.VarSlice[key] = splitSliceString(varEnv, defaultStr(s.VarSliceSep[key], ","))
		}
	}
}

func (s *Settings) loadEnvEncrypted() {
	for key := range s.encrypted {
		if varEnv, found := s.lookupEnv(s.envKey(key)); found {
			s.markEnvSet(key)
			if s.encrypted[key] == nil {
				s.encrypted[key] = &encryptedPair{}
			}
			s.encrypted[key].ciphertext = varEnv
		}
	}
}

func (s *Settings) setResolvedString(key, val string) {
	if parseFunc, found := s.Parsers[key]; found {
		s.VarString[key] = parseFunc(val)
		return
	}
	s.VarString[key] = val
}

func (s *Settings) setResolvedInt(key string, val int) {
	if parseFunc, found := s.ParsersInt[key]; found {
		s.VarInt[key] = parseFunc(val)
		return
	}
	s.VarInt[key] = val
}

func (s *Settings) setResolvedFloat(key string, val float64) {
	if parseFunc, found := s.ParsersFloat[key]; found {
		s.VarFloat[key] = parseFunc(val)
		return
	}
	s.VarFloat[key] = val
}

func (s *Settings) setResolvedDuration(key string, val time.Duration) {
	if parseFunc, found := s.ParsersDuration[key]; found {
		s.VarDuration[key] = parseFunc(val)
		return
	}
	s.VarDuration[key] = val
}

func (s *Settings) mapSepsFor(key string) MapSeps {
	seps := s.VarMapSeps[key]
	return MapSeps{
		ItemSep: defaultStr(seps.ItemSep, ITEM_DELIMITER),
		KeySep:  defaultStr(seps.KeySep, KEY_SEP),
		ValSep:  defaultStr(seps.ValSep, VAL_SEP),
	}
}

func (s *Settings) dictSepsFor(key string) MapSeps {
	seps := s.VarDictSeps[key]
	return MapSeps{
		ItemSep: defaultStr(seps.ItemSep, ITEM_DELIMITER),
		KeySep:  defaultStr(seps.KeySep, KEY_SEP),
	}
}

type cliBindings struct {
	verbose   bool
	strings   map[string]*string
	ints      map[string]*int
	floats    map[string]*float64
	durations map[string]*time.Duration
	bools     map[string]*boolFlagValue
	maps      map[string]*string
	dicts     map[string]*string
	slices    map[string]*string
	encrypted map[string]*string
}

func (s *Settings) registerCLIFlags(fs *flag.FlagSet) *cliBindings {
	b := &cliBindings{
		strings:   make(map[string]*string, len(s.VarString)),
		ints:      make(map[string]*int, len(s.VarInt)),
		floats:    make(map[string]*float64, len(s.VarFloat)),
		durations: make(map[string]*time.Duration, len(s.VarDuration)),
		bools:     make(map[string]*boolFlagValue, len(s.VarBool)),
		maps:      make(map[string]*string, len(s.VarMap)),
		dicts:     make(map[string]*string, len(s.VarDict)),
		slices:    make(map[string]*string, len(s.VarSlice)),
		encrypted: make(map[string]*string, len(s.encrypted)),
	}
	fs.BoolVar(&b.verbose, "settingo-verbose", false, "Print resolved settings at startup")
	s.registerScalarCLIFlags(fs, b)
	s.registerDurationAndEncryptedCLIFlags(fs, b)
	s.registerCollectionCLIFlags(fs, b)
	return b
}

func (s *Settings) registerScalarCLIFlags(fs *flag.FlagSet, b *cliBindings) {
	for key, val := range s.VarString {
		b.strings[key] = fs.String(key, val, s.msg[key])
	}
	for key, val := range s.VarInt {
		b.ints[key] = fs.Int(key, val, s.msg[key])
	}
	for key, val := range s.VarFloat {
		b.floats[key] = fs.Float64(key, val, s.msg[key])
	}
	for key, val := range s.VarBool {
		bv := &boolFlagValue{val: val}
		fs.Var(bv, key, s.msg[key])
		b.bools[key] = bv
	}
}

func (s *Settings) registerDurationAndEncryptedCLIFlags(fs *flag.FlagSet, b *cliBindings) {
	for key, val := range s.VarDuration {
		b.durations[key] = fs.Duration(key, val, s.msg[key])
	}
	for key := range s.encrypted {
		b.encrypted[key] = fs.String(key, "", s.msg[key])
	}
}

func (s *Settings) registerCollectionCLIFlags(fs *flag.FlagSet, b *cliBindings) {
	for key, val := range s.VarMap {
		seps := s.mapSepsFor(key)
		b.maps[key] = fs.String(key, ParseMapToLineWithSeps(val, seps.ItemSep, seps.KeySep, seps.ValSep), s.msg[key])
	}
	for key, val := range s.VarDict {
		seps := s.dictSepsFor(key)
		b.dicts[key] = fs.String(key, ParseDictToLineWithSeps(val, seps.ItemSep, seps.KeySep), s.msg[key])
	}
	for key, val := range s.VarSlice {
		sep := defaultStr(s.VarSliceSep[key], ",")
		b.slices[key] = fs.String(key, strings.Join(val, sep), s.msg[key])
	}
}

// HandleCMDLineInput parses CLI arguments (from [Settings.Args] or `os.Args`,
// automatically stripping Go `-test.*` runner flags) using an isolated [flag.FlagSet]
// without mutating `flag.CommandLine`.
//
// Passing `-h` or `--help` writes generated usage to [Settings.ErrOutput] (`os.Stderr`
// by default) and invokes [Settings.ExitFunc] (`os.Exit(0)` by default). Valid CLI
// overrides clear any malformed lower-precedence environment parse errors for the same flag.
func (s *Settings) HandleCMDLineInput() error {
	s.ensureInit()
	progName, cliArgs := s.programAndCLIArgs()
	fs := flag.NewFlagSet(progName, flag.ContinueOnError)
	fs.SetOutput(s.stderr())

	bindings := s.registerCLIFlags(fs)
	if err := fs.Parse(cliArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			s.exit(0)
		}
		return err
	}

	visited := s.recordVisitedFlags(fs)
	if bindings.verbose {
		s.Verbose = true
	}
	s.applyScalarCLIFlags(bindings, visited)
	s.applyDurationAndEncryptedCLIFlags(bindings, visited)
	s.applyCollectionCLIFlags(bindings, visited)
	return nil
}

func (s *Settings) programAndCLIArgs() (string, []string) {
	rawArgs := s.args()
	if len(rawArgs) == 0 {
		return "settingo", nil
	}
	return rawArgs[0], filterTestRunnerArgs(rawArgs[1:])
}

func (s *Settings) recordVisitedFlags(fs *flag.FlagSet) map[string]bool {
	visited := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
		if f.Name != "settingo-verbose" {
			s.cliSet[f.Name] = true
			s.explicitlySet[f.Name] = true
			// Valid CLI override supersedes any malformed lower-precedence env var for the same flag.
			delete(s.envParseErrs, f.Name)
		}
	})
	return visited
}

func (s *Settings) applyScalarCLIFlags(b *cliBindings, visited map[string]bool) {
	for key, val := range b.strings {
		if visited[key] {
			s.setResolvedString(key, *val)
		}
	}
	for key, val := range b.ints {
		if visited[key] {
			s.setResolvedInt(key, *val)
		}
	}
	for key, val := range b.floats {
		if visited[key] {
			s.setResolvedFloat(key, *val)
		}
	}
	for key, bv := range b.bools {
		if visited[key] {
			s.VarBool[key] = bv.val
		}
	}
}

func (s *Settings) applyDurationAndEncryptedCLIFlags(b *cliBindings, visited map[string]bool) {
	for key, val := range b.durations {
		if visited[key] {
			s.setResolvedDuration(key, *val)
		}
	}
	for key, val := range b.encrypted {
		if visited[key] {
			if s.encrypted[key] == nil {
				s.encrypted[key] = &encryptedPair{}
			}
			s.encrypted[key].key = []byte(*val)
		}
	}
}

func (s *Settings) applyCollectionCLIFlags(b *cliBindings, visited map[string]bool) {
	for key, val := range b.maps {
		if visited[key] {
			seps := s.mapSepsFor(key)
			s.VarMap[key] = ParseLineToMapWithSeps(*val, seps.ItemSep, seps.KeySep, seps.ValSep)
		}
	}
	for key, val := range b.dicts {
		if visited[key] {
			seps := s.dictSepsFor(key)
			s.VarDict[key] = ParseLineToDictWithSeps(*val, seps.ItemSep, seps.KeySep)
		}
	}
	for key, val := range b.slices {
		if visited[key] {
			s.VarSlice[key] = splitSliceString(*val, defaultStr(s.VarSliceSep[key], ","))
		}
	}
}

func isTestRunnerFlag(arg string) bool {
	return strings.HasPrefix(arg, "-test.") || strings.HasPrefix(arg, "--test.")
}

func filterTestRunnerArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !isTestRunnerFlag(arg) {
			out = append(out, arg)
			continue
		}
		if !strings.Contains(arg, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			i++
		}
	}
	return out
}

func (s *Settings) valueAsStrings(key string) []string {
	if _, isEnc := s.encrypted[key]; isEnc {
		if dec, err := s.GetEncrypted(key); err == nil {
			return []string{dec}
		}
		return nil
	}
	return s.nonEncryptedValueAsStrings(key)
}

func (s *Settings) nonEncryptedValueAsStrings(key string) []string {
	if v, ok := s.VarString[key]; ok {
		return []string{v}
	}
	if v, ok := s.VarInt[key]; ok {
		return []string{strconv.Itoa(v)}
	}
	if v, ok := s.VarFloat[key]; ok {
		return []string{strconv.FormatFloat(v, 'g', -1, 64)}
	}
	if v, ok := s.VarDuration[key]; ok {
		return []string{v.String()}
	}
	if v, ok := s.VarBool[key]; ok {
		return []string{strconv.FormatBool(v)}
	}
	return s.VarSlice[key]
}

func (s *Settings) collectEnvParseErrors() []error {
	if len(s.envParseErrs) == 0 {
		return nil
	}
	keys := make([]string, 0, len(s.envParseErrs))
	for k := range s.envParseErrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	errs := make([]error, 0, len(keys))
	for _, k := range keys {
		errs = append(errs, s.envParseErrs[k])
	}
	return errs
}

func (s *Settings) validate() error {
	errs := s.collectEnvParseErrors()

	keys := make([]string, 0, len(s.meta))
	for k := range s.meta {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if m := s.meta[key]; m != nil {
			errs = append(errs, s.validateShould(key, m)...)
			errs = append(errs, s.validateShouldIf(key, m)...)
			if s.envParseErrs[key] == nil {
				errs = append(errs, s.validateOptions(key, m)...)
			}
			errs = append(errs, s.validateEncrypted(key, m)...)
		}
	}
	return errors.Join(errs...)
}

func (s *Settings) validateShould(key string, m *fieldMeta) []error {
	if m.should && !m.encrypted && !s.explicitlySet[key] {
		return []error{fmt.Errorf("flag: %s %s: should be set", key, s.msg[key])}
	}
	return nil
}

func (s *Settings) validateShouldIf(key string, m *fieldMeta) []error {
	if len(m.shouldIf) == 0 || s.explicitlySet[key] {
		return nil
	}
	normPrereqs := make([]string, 0, len(m.shouldIf))
	for _, prereq := range m.shouldIf {
		np := s.normalizeKey(prereq)
		if !s.explicitlySet[np] {
			return nil
		}
		normPrereqs = append(normPrereqs, np)
	}
	return []error{fmt.Errorf("flag: %s must be set when %v are set", key, normPrereqs)}
}

func (s *Settings) validateOptions(key string, m *fieldMeta) []error {
	if !m.hasOpts {
		return nil
	}
	allowed := make(map[string]bool, len(m.options))
	for _, opt := range m.options {
		allowed[opt] = true
	}
	var errs []error
	for _, val := range s.valueAsStrings(key) {
		if !allowed[val] {
			errs = append(errs, fmt.Errorf("flag: %s %v: is not part of allowed options %v", key, val, m.options))
		}
	}
	return errs
}

func (s *Settings) validateEncrypted(key string, m *fieldMeta) []error {
	if !m.encrypted {
		return nil
	}
	hasEnv, hasCLI := s.envSet[key], s.cliSet[key]
	if !hasEnv && !hasCLI {
		if !m.should && s.encryptedDefs[key] != "" {
			return nil
		}
		return []error{fmt.Errorf("flag: %s encrypted setting requires both environment variable (%s) and CLI flag (-%s)", key, s.envKey(key), key)}
	}
	if !hasEnv {
		return []error{fmt.Errorf("flag: %s encrypted setting missing ciphertext in environment variable %s", key, s.envKey(key))}
	}
	if !hasCLI {
		return []error{fmt.Errorf("flag: %s encrypted setting missing key in CLI flag -%s", key, key)}
	}
	if _, err := s.GetEncrypted(key); err != nil {
		return []error{fmt.Errorf("flag: %s %w", key, err)}
	}
	return nil
}

func (s *Settings) collectDisplayVars() map[string]string {
	all := make(map[string]string)
	for k, v := range s.VarString {
		all[k] = v
	}
	for k, v := range s.VarInt {
		all[k] = strconv.Itoa(v)
	}
	for k, v := range s.VarFloat {
		all[k] = strconv.FormatFloat(v, 'g', -1, 64)
	}
	for k, v := range s.VarDuration {
		all[k] = v.String()
	}
	s.collectCollectionDisplayVars(all)
	return all
}

func (s *Settings) collectCollectionDisplayVars(all map[string]string) {
	for k, v := range s.VarBool {
		all[k] = strconv.FormatBool(v)
	}
	for k, v := range s.VarSlice {
		all[k] = fmt.Sprintf("%v", v)
	}
	for k, v := range s.VarDict {
		all[k] = fmt.Sprintf("%v", v)
	}
	for k, v := range s.VarMap {
		all[k] = fmt.Sprintf("%v", v)
	}
}

func (s *Settings) isRedacted(key string) bool {
	m := s.meta[key]
	return m != nil && (m.password || m.encrypted)
}

func (s *Settings) printStartupVars() {
	if !s.Verbose {
		return
	}
	prog, _ := s.programAndCLIArgs()
	out := s.stdout()
	_, _ = fmt.Fprintf(out, "starting %s with vars:\n", prog)

	all := s.collectDisplayVars()
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		if !s.isRedacted(k) {
			_, _ = fmt.Fprintf(out, "\t-%s: %s\n", k, all[k])
		}
	}
}

func (s *Settings) cleanTransientMetadata() {
	s.msg = nil
	s.Parsers = nil
	s.ParsersInt = nil
	s.ParsersFloat = nil
	s.ParsersDuration = nil
	s.VarSliceSep = nil
	s.VarMapSeps = nil
	s.VarDictSeps = nil
	s.meta = nil
	s.explicitlySet = nil
	s.envSet = nil
	s.cliSet = nil
	s.envParseErrs = nil
	s.defaultParseErrs = nil
	s.structErrs = nil
}

// ParseE runs upfront precheck validation, resolves settings transactionally in
// `CLI > Environment > Default` order on a staged snapshot, runs all validations
// without short-circuiting (combining failures via [errors.Join]), prints non-redacted
// startup settings when [Settings.Verbose] or `--settingo-verbose` is active, releases
// transient registration metadata, and commits the resolved configuration to s only
// when all checks succeed. If any error occurs, s remains untouched.
func (s *Settings) ParseE(opts ...ParseOption) error {
	s.ensureInit()
	if err := s.precheck(); err != nil {
		return err
	}

	work := s.cloneForParse()
	for _, opt := range opts {
		if opt != nil {
			opt(work)
		}
	}

	work.HandleOSInput()
	if err := work.HandleCMDLineInput(); err != nil {
		return err
	}
	if err := work.validate(); err != nil {
		return err
	}

	work.printStartupVars()
	work.cleanTransientMetadata()
	work.parsed = true
	*s = *work
	return nil
}

// Parse resolves settings on s via [Settings.ParseE]. If an error other than
// [flag.ErrHelp] occurs, Parse writes the error to [Settings.ErrOutput] (`os.Stderr`
// by default) and calls [Settings.ExitFunc](1) (`os.Exit(1)` by default).
func (s *Settings) Parse(opts ...ParseOption) {
	if err := s.ParseE(opts...); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		_, _ = fmt.Fprintln(s.stderr(), err)
		s.exit(1)
	}
}

// ParseToE validates that `to` is a non-nil pointer to a struct with supported
// exported fields (unless ignored via `settingo:"-"`), resolves and validates all
// settings transactionally, and writes resolved values into `to` only when all
// checks succeed. If any error occurs, both `s` and `to` remain untouched.
func (s *Settings) ParseToE(to interface{}, opts ...ParseOption) error {
	s.ensureInit()
	if err := s.precheck(); err != nil {
		return err
	}
	targetVal, err := requireStructPtr(to)
	if err != nil {
		return err
	}
	if err := precheckStructFields(targetVal.Type()); err != nil {
		return err
	}

	work := s.cloneForParse()
	_ = work.LoadStructE(to)
	if err := work.ParseE(opts...); err != nil {
		return err
	}

	staged := reflect.New(targetVal.Type())
	staged.Elem().Set(targetVal)
	work.UpdateStruct(staged.Interface())

	*s = *work
	targetVal.Set(staged.Elem())
	return nil
}

// ParseTo registers exported struct fields from `to`, resolves and validates settings,
// and populates `to`. On error, ParseTo writes to [Settings.ErrOutput] and calls
// [Settings.ExitFunc](1) (`os.Exit(1)` by default).
func (s *Settings) ParseTo(to interface{}, opts ...ParseOption) {
	if err := s.ParseToE(to, opts...); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		_, _ = fmt.Fprintln(s.stderr(), err)
		s.exit(1)
	}
}

// LoadStructE inspects exported fields of `cfg` (a struct value or non-nil struct
// pointer), returning a descriptive error if `cfg` is invalid or contains any
// unsupported exported field types (fields tagged `settingo:"-"` are skipped).
// When valid, each field's Go value is registered as the default alongside its
// `settingo:"..."` struct tag directives.
func (s *Settings) LoadStructE(cfg interface{}) error {
	s.ensureInit()
	val, err := derefStructOrPtr(cfg)
	if err != nil {
		return err
	}
	typ := val.Type()
	if err := precheckStructFields(typ); err != nil {
		return err
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.IsExported() && field.Tag.Get("settingo") != "-" {
			s.loadStructField(field, val.Field(i))
		}
	}
	return nil
}

// LoadStruct inspects exported fields of `cfg` (a struct value or non-nil struct pointer),
// using each field's current Go value as the default and parsing its `settingo:"..."`
// struct tag for help text, validation rules, delimiters, and encryption directives.
// Exported fields tagged `settingo:"-"` are ignored; any invalid input or unsupported
// exported field type is recorded and surfaces as an error during [Settings.ParseE].
func (s *Settings) LoadStruct(cfg interface{}) {
	if err := s.LoadStructE(cfg); err != nil {
		s.structErrs = append(s.structErrs, err)
	}
}

func (s *Settings) loadStructField(field reflect.StructField, value reflect.Value) {
	name := strings.ToUpper(field.Name)
	help, meta := parseStructTag(field.Tag.Get("settingo"))
	opts := metaToOptions(meta)

	if value.Type() == durationType {
		s.SetDuration(name, time.Duration(value.Int()), help, opts...)
		return
	}
	s.loadStructBasicOrCollectionField(name, help, meta, opts, value)
}

func (s *Settings) loadStructBasicOrCollectionField(name, help string, meta fieldMeta, opts []Option, value reflect.Value) {
	switch value.Kind() {
	case reflect.String:
		s.SetString(name, value.String(), help, opts...)
	case reflect.Int:
		s.SetInt(name, int(value.Int()), help, opts...)
	case reflect.Float32, reflect.Float64:
		s.SetFloat(name, extractDefaultFloat(value), help, opts...)
	case reflect.Bool:
		s.SetBool(name, value.Bool(), help, opts...)
	case reflect.Slice:
		s.loadStructSliceField(name, help, meta, opts, value)
	case reflect.Map:
		s.loadStructMapField(name, help, meta, opts, value)
	}
}

func extractDefaultFloat(value reflect.Value) float64 {
	defFloat := value.Float()
	if value.Kind() == reflect.Float32 {
		defFloat, _ = strconv.ParseFloat(strconv.FormatFloat(defFloat, 'g', -1, 32), 64)
	}
	return defFloat
}

func (s *Settings) loadStructSliceField(name, help string, meta fieldMeta, opts []Option, value reflect.Value) {
	slice := make([]string, value.Len())
	for j := 0; j < value.Len(); j++ {
		slice[j] = value.Index(j).String()
	}
	sep := defaultStr(meta.sep, s.VarSliceSep[s.normalizeKey(name)])
	s.SetSlice(name, slice, help, sep, opts...)
}

func (s *Settings) loadStructMapField(name, help string, meta fieldMeta, opts []Option, value reflect.Value) {
	elemType := value.Type().Elem()
	if elemType.Kind() == reflect.Slice {
		if meta.itemSep != "" || meta.keySep != "" || meta.sep != "" {
			opts = append(opts, WithMapSeps(meta.itemSep, meta.keySep, meta.sep))
		}
		s.SetMap(name, copyReflectMapOfSlices(value), help, opts...)
		return
	}
	s.SetDict(name, copyReflectDict(value), help, opts...)
}

func copyReflectMapOfSlices(value reflect.Value) map[string][]string {
	m := make(map[string][]string, value.Len())
	iter := value.MapRange()
	for iter.Next() {
		vSlice := iter.Value()
		copied := make([]string, vSlice.Len())
		for j := 0; j < vSlice.Len(); j++ {
			copied[j] = vSlice.Index(j).String()
		}
		m[iter.Key().String()] = copied
	}
	return m
}

func copyReflectDict(value reflect.Value) map[string]string {
	d := make(map[string]string, value.Len())
	iter := value.MapRange()
	for iter.Next() {
		d[iter.Key().String()] = iter.Value().String()
	}
	return d
}

// UpdateStructE writes resolved values from s into the exported fields of `cfg`
// (which must be a non-nil pointer to a struct with supported field types; fields
// tagged `settingo:"-"` are skipped), returning an error if `cfg` is not a non-nil
// struct pointer, contains unsupported exported fields, or fails `encrypted` field decryption.
func (s *Settings) UpdateStructE(cfg interface{}) error {
	val, err := requireStructPtr(cfg)
	if err != nil {
		return err
	}
	typ := val.Type()
	if err := precheckStructFields(typ); err != nil {
		return err
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i)
		if field.IsExported() && field.Tag.Get("settingo") != "-" && value.CanSet() {
			if err := s.updateStructField(strings.ToUpper(field.Name), value); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Settings) updateStructField(name string, value reflect.Value) error {
	if value.Type() == durationType {
		value.SetInt(int64(s.GetDuration(name)))
		return nil
	}
	switch value.Kind() {
	case reflect.String:
		return s.updateStructStringField(name, value)
	case reflect.Int:
		value.SetInt(int64(s.GetInt(name)))
	case reflect.Float32, reflect.Float64:
		value.SetFloat(s.GetFloat(name))
	case reflect.Bool:
		value.SetBool(s.GetBool(name))
	case reflect.Slice:
		s.updateStructSliceField(name, value)
	case reflect.Map:
		s.updateStructMapField(name, value)
	}
	return nil
}

func (s *Settings) updateStructStringField(name string, value reflect.Value) error {
	if _, isEnc := s.encrypted[s.normalizeKey(name)]; isEnc {
		decrypted, err := s.GetEncrypted(name)
		if err != nil {
			return err
		}
		value.SetString(decrypted)
		return nil
	}
	value.SetString(s.Get(name))
	return nil
}

func (s *Settings) updateStructSliceField(name string, value reflect.Value) {
	slice := s.GetSlice(name)
	newSlice := reflect.MakeSlice(value.Type(), len(slice), len(slice))
	for j, str := range slice {
		newSlice.Index(j).SetString(str)
	}
	value.Set(newSlice)
}

func (s *Settings) updateStructMapField(name string, value reflect.Value) {
	if value.Type().Elem().Kind() == reflect.Slice {
		setReflectMapOfSlices(value, s.GetMap(name))
		return
	}
	setReflectDict(value, s.GetDict(name))
}

func setReflectMapOfSlices(value reflect.Value, m map[string][]string) {
	newMap := reflect.MakeMap(value.Type())
	keyType := value.Type().Key()
	elemType := value.Type().Elem()
	for k, v := range m {
		sliceValue := reflect.MakeSlice(elemType, len(v), len(v))
		for j, str := range v {
			sliceValue.Index(j).SetString(str)
		}
		newMap.SetMapIndex(reflectStringAs(k, keyType), sliceValue)
	}
	value.Set(newMap)
}

func setReflectDict(value reflect.Value, d map[string]string) {
	newMap := reflect.MakeMap(value.Type())
	keyType := value.Type().Key()
	elemType := value.Type().Elem()
	for k, v := range d {
		newMap.SetMapIndex(reflectStringAs(k, keyType), reflectStringAs(v, elemType))
	}
	value.Set(newMap)
}

// UpdateStruct writes resolved values from s into the exported fields of `cfg`
// (a non-nil pointer to a struct), discarding any decryption error. Prefer
// [Settings.UpdateStructE] or [Settings.ParseToE] when handling encrypted fields.
func (s *Settings) UpdateStruct(cfg interface{}) {
	_ = s.UpdateStructE(cfg)
}
