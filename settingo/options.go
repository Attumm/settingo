package settingo

import (
	"fmt"
	"strings"
)

// MapSeps holds item, key-value, and list delimiters for serializing and parsing
// `map[string]string` ([Settings.SetDict]) and `map[string][]string` ([Settings.SetMap]) values.
type MapSeps struct {
	// ItemSep separates distinct key-value entries (defaults to ITEM_DELIMITER, ";").
	ItemSep string
	// KeySep separates a map key from its value or value list (defaults to KEY_SEP, ":").
	KeySep string
	// ValSep separates slice elements within a map[string][]string entry (defaults to VAL_SEP, ",").
	ValSep string
}

type fieldMeta struct {
	should    bool
	shouldIf  []string
	options   []string
	hasOpts   bool
	password  bool
	encrypted bool
	sep       string
	itemSep   string
	keySep    string
}

// Option configures validation rules, secret redaction, custom delimiters, or
// split-secret encryption when registering a setting via `Set*` methods on [Settings]
// or package-level helpers such as [Set], [SetInt], [SetSlice], [SetDict], and [SetMap].
type Option func(*fieldMeta)

// Should marks a setting as required via an environment variable or CLI flag.
// Even if a non-zero default value is passed at registration, [Settings.ParseE] fails
// unless the setting is explicitly provided via CLI or environment.
func Should() Option {
	return func(m *fieldMeta) {
		m.should = true
	}
}

// ShouldIf marks a setting as conditionally required when all listed prerequisite
// flags are explicitly provided via environment variable or CLI flag.
// Prerequisite names follow the instance's [Settings.ContextualCasing] rules.
func ShouldIf(flags ...string) Option {
	return func(m *fieldMeta) {
		m.shouldIf = append(m.shouldIf, flags...)
	}
}

// Options restricts a setting's resolved value (or each element of a `[]string` slice)
// to one of the allowed comparable values formatted with `fmt.Sprint`.
func Options[T comparable](allowed ...T) Option {
	return func(m *fieldMeta) {
		m.hasOpts = true
		for _, v := range allowed {
			m.options = append(m.options, fmt.Sprint(v))
		}
	}
}

// Password redacts the setting from startup verbose output (`--settingo-verbose` or [Verbose]).
func Password() Option {
	return func(m *fieldMeta) {
		m.password = true
	}
}

// Encrypted marks a string setting as split-secret AES-256-GCM encrypted and
// automatically enables [Password] redaction.
//
// At runtime, the hex-encoded 12-byte nonce + ciphertext + GCM tag is read from the
// environment variable and the 32-byte ASCII key is read from the CLI flag. If neither
// is provided and the setting has a non-empty default without [Should], the default
// acts as a local-development fallback.
func Encrypted() Option {
	return func(m *fieldMeta) {
		m.encrypted = true
		m.password = true
	}
}

// WithSep configures a custom element delimiter for `[]string` ([Settings.SetSlice])
// or `map[string][]string` ([Settings.SetMap]) settings.
func WithSep(sep string) Option {
	return func(m *fieldMeta) {
		m.sep = sep
	}
}

// WithDictSeps configures custom entry (itemSep) and key-value (keySep) delimiters
// for flat `map[string]string` ([Settings.SetDict]) settings. Empty strings fall back
// to [ITEM_DELIMITER] (`";"`) and [KEY_SEP] (`":"`).
func WithDictSeps(itemSep, keySep string) Option {
	return func(m *fieldMeta) {
		m.itemSep = itemSep
		m.keySep = keySep
	}
}

// WithMapSeps configures custom entry (itemSep), key-value (keySep), and slice-element
// (valSep) delimiters for `map[string][]string` ([Settings.SetMap]) settings. Empty
// strings fall back to [ITEM_DELIMITER] (`";"`), [KEY_SEP] (`":"`), and [VAL_SEP] (`","`).
func WithMapSeps(itemSep, keySep, valSep string) Option {
	return func(m *fieldMeta) {
		m.itemSep = itemSep
		m.keySep = keySep
		m.sep = valSep
	}
}

// ParseOption configures execution of [Parse], [ParseE], [ParseTo], [ParseToE],
// and their corresponding [Settings] methods.
type ParseOption func(*Settings)

// Verbose enables printing resolved non-secret settings sorted alphabetically to
// [Settings.Output] (`os.Stdout` by default) once parsing and validation succeed.
// Settings marked with [Password] or [Encrypted] are omitted.
func Verbose() ParseOption {
	return func(s *Settings) {
		s.Verbose = true
	}
}

// parseStructTag parses a unified `settingo:"..."` struct tag into a help message and fieldMeta options.
func parseStructTag(raw string) (string, fieldMeta) {
	var meta fieldMeta
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", meta
	}

	if isLegacySemicolonSep(trimmed) {
		meta.sep = ";"
		return strings.TrimSpace(trimmed[5:]), meta
	}

	var helpParts []string
	for _, seg := range splitEscapedSemicolons(raw) {
		if help := processTagSegment(strings.TrimSpace(seg), &meta); help != "" {
			helpParts = append(helpParts, help)
		}
	}
	return strings.Join(helpParts, "; "), meta
}

func isLegacySemicolonSep(trimmed string) bool {
	return strings.HasPrefix(trimmed, "sep=;") && (len(trimmed) == 5 || trimmed[5] == ' ')
}

func processTagSegment(part string, meta *fieldMeta) string {
	if part == "" {
		return ""
	}
	if matched, restHelp := consumeLeadingLegacySep(part, meta); matched {
		return restHelp
	}
	if applyDirective(part, meta) {
		return ""
	}
	return part
}

type semicolonSplitter struct {
	out     []string
	buf     strings.Builder
	quote   byte
	escaped bool
}

func (sp *semicolonSplitter) step(ch byte) {
	if sp.escaped {
		if ch != ';' && ch != '\\' {
			sp.buf.WriteByte('\\')
		}
		sp.buf.WriteByte(ch)
		sp.escaped = false
		return
	}
	if ch == '\\' && sp.quote == 0 {
		sp.escaped = true
		return
	}
	sp.stepUnescaped(ch)
}

func (sp *semicolonSplitter) stepUnescaped(ch byte) {
	if sp.quote != 0 {
		sp.buf.WriteByte(ch)
		if ch == sp.quote {
			sp.quote = 0
		}
		return
	}
	if ch == '\'' {
		sp.quote = ch
		sp.buf.WriteByte(ch)
		return
	}
	if ch == ';' {
		sp.out = append(sp.out, sp.buf.String())
		sp.buf.Reset()
		return
	}
	sp.buf.WriteByte(ch)
}

func splitEscapedSemicolons(s string) []string {
	var sp semicolonSplitter
	for i := 0; i < len(s); i++ {
		sp.step(s[i])
	}
	if sp.escaped {
		sp.buf.WriteByte('\\')
	}
	return append(sp.out, sp.buf.String())
}

func consumeLeadingLegacySep(part string, meta *fieldMeta) (bool, string) {
	if !strings.HasPrefix(part, "sep=") {
		return false, ""
	}
	rest := part[4:]
	idx := strings.IndexByte(rest, ' ')
	if idx == -1 {
		meta.sep = unquoteTagVal(rest)
		return true, ""
	}
	meta.sep = unquoteTagVal(rest[:idx])
	return true, strings.TrimSpace(rest[idx+1:])
}

func applyDirective(part string, meta *fieldMeta) bool {
	if applyBareFlagDirective(strings.ToLower(part), meta) {
		return true
	}
	eq := strings.IndexByte(part, '=')
	if eq <= 0 {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(part[:eq]))
	rawVal := strings.TrimSpace(part[eq+1:])
	return applyKeyValDirective(key, rawVal, meta)
}

func applyBareFlagDirective(lower string, meta *fieldMeta) bool {
	switch lower {
	case "should":
		meta.should = true
	case "password":
		meta.password = true
	case "encrypted":
		meta.encrypted = true
		meta.password = true
	default:
		return false
	}
	return true
}

func applyKeyValDirective(key, rawVal string, meta *fieldMeta) bool {
	val := unquoteTagVal(rawVal)
	if applyScalarDirective(key, val, meta) {
		return true
	}
	return applyListDirective(key, rawVal, meta)
}

func applyScalarDirective(key, val string, meta *fieldMeta) bool {
	switch key {
	case "should":
		meta.should = truthiness(val)
	case "password":
		meta.password = truthiness(val)
	case "encrypted":
		meta.encrypted = truthiness(val)
		if meta.encrypted {
			meta.password = true
		}
	case "sep":
		meta.sep = val
	case "item_sep":
		meta.itemSep = val
	case "key_sep":
		meta.keySep = val
	default:
		return false
	}
	return true
}

func applyListDirective(key, rawVal string, meta *fieldMeta) bool {
	switch key {
	case "should_if":
		appendTrimmedItems(&meta.shouldIf, rawVal, false)
		return true
	case "options":
		meta.hasOpts = true
		appendTrimmedItems(&meta.options, rawVal, true)
		return true
	default:
		return false
	}
}

func appendTrimmedItems(dst *[]string, rawVal string, keepEmpty bool) {
	if rawVal == "" && keepEmpty {
		*dst = append(*dst, "")
		return
	}
	for _, item := range strings.Split(rawVal, ",") {
		cleaned := unquoteTagVal(strings.TrimSpace(item))
		if cleaned != "" || keepEmpty {
			*dst = append(*dst, cleaned)
		}
	}
}

func unquoteTagVal(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func metaToOptions(meta fieldMeta) []Option {
	var opts []Option
	if meta.should {
		opts = append(opts, Should())
	}
	if len(meta.shouldIf) > 0 {
		opts = append(opts, ShouldIf(meta.shouldIf...))
	}
	if meta.hasOpts {
		opts = append(opts, Options(meta.options...))
	}
	if meta.password {
		opts = append(opts, Password())
	}
	if meta.encrypted {
		opts = append(opts, Encrypted())
	}
	return appendSepOptions(opts, meta)
}

func appendSepOptions(opts []Option, meta fieldMeta) []Option {
	if meta.sep != "" {
		opts = append(opts, WithSep(meta.sep))
	}
	if meta.itemSep != "" || meta.keySep != "" {
		opts = append(opts, WithDictSeps(meta.itemSep, meta.keySep))
	}
	return opts
}
