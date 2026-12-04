package settingo

import (
	"bytes"
	"encoding/hex"
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPrecedenceCLI_Env_Default_AllTypes(t *testing.T) {
	s := NewSettings()
	s.LookupEnv = func(k string) (string, bool) {
		env := map[string]string{
			"STR_ENV":   "from_env",
			"STR_CLI":   "from_env_overridden",
			"INT_CLI":   "10",
			"BOOL_BARE": "false",
			"SLICE_SEP": "x|y",
			"DICT_FLAT": "k1=v1&k2=v2",
			"MAP_LIST":  "a=1.2&b=3",
		}
		v, ok := env[k]
		return v, ok
	}
	s.Args = []string{
		"app",
		"--str_cli", "from_cli",
		"-int_cli=42",
		"-bool_bare",
		"--slice_sep=alpha|beta|gamma",
		"--dict_flat", "foo=bar&baz=qux",
		"--map_list=h1=v1.v2&h2=v3",
	}

	s.Set("STR_DEF", "def_val", "default string")
	s.Set("STR_ENV", "def_val", "env string")
	s.Set("STR_CLI", "def_val", "cli string")
	s.SetInt("INT_CLI", 1, "cli int")
	s.SetBool("BOOL_BARE", false, "bare bool flag")
	s.SetSlice("SLICE_SEP", []string{"def"}, "pipe slice", "|")
	s.SetDict("DICT_FLAT", map[string]string{"d": "1"}, "flat dict", WithDictSeps("&", "="))
	s.SetMap("MAP_LIST", map[string][]string{"d": {"1"}}, "map of slices", WithMapSeps("&", "=", "."))

	if err := s.ParseE(); err != nil {
		t.Fatalf("unexpected ParseE error: %v", err)
	}

	if got := s.Get("STR_DEF"); got != "def_val" {
		t.Errorf("STR_DEF = %q, want def_val", got)
	}
	if got := s.Get("STR_ENV"); got != "from_env" {
		t.Errorf("STR_ENV = %q, want from_env", got)
	}
	if got := s.Get("STR_CLI"); got != "from_cli" {
		t.Errorf("STR_CLI = %q, want from_cli", got)
	}
	if got := s.GetInt("INT_CLI"); got != 42 {
		t.Errorf("INT_CLI = %d, want 42", got)
	}
	if got := s.GetBool("BOOL_BARE"); !got {
		t.Errorf("BOOL_BARE = %v, want true", got)
	}
	if got := s.GetSlice("SLICE_SEP"); !reflect.DeepEqual(got, []string{"alpha", "beta", "gamma"}) {
		t.Errorf("SLICE_SEP = %v, want [alpha beta gamma]", got)
	}
	wantDict := map[string]string{"foo": "bar", "baz": "qux"}
	if got := s.GetDict("DICT_FLAT"); !reflect.DeepEqual(got, wantDict) {
		t.Errorf("DICT_FLAT = %v, want %v", got, wantDict)
	}
	wantMap := map[string][]string{"h1": {"v1", "v2"}, "h2": {"v3"}}
	if got := s.GetMap("MAP_LIST"); !reflect.DeepEqual(got, wantMap) {
		t.Errorf("MAP_LIST = %v, want %v", got, wantMap)
	}
}

func TestBugfixes_MapDoesNotCorruptBool_And_SetParsedInt_And_UntouchedDefault(t *testing.T) {
	s := NewSettings()
	s.LookupEnv = func(string) (string, bool) { return "", false }
	s.Args = []string{"app", "-headers", "Accept:application/json,text/plain", "-retries", "-5", "-empty_user", ""}

	s.SetBool("headers_bool", true, "unrelated bool")
	s.SetMap("headers", map[string][]string{"Accept": {"*/*"}}, "http headers")
	s.SetParsed("untouched_user", "default", "untouched username", func(in string) string {
		if in == "" {
			return "anonymous"
		}
		return strings.ToLower(in)
	})
	s.SetParsed("empty_user", "default", "empty cli username", func(in string) string {
		if in == "" {
			return "anonymous"
		}
		return strings.ToLower(in)
	})
	s.SetParsedInt("retries", "3", "clamped retries", func(n int) int {
		if n < 0 {
			return 0
		}
		return n
	})

	if err := s.ParseE(); err != nil {
		t.Fatalf("ParseE failed: %v", err)
	}

	if !s.GetBool("headers_bool") {
		t.Error("headers_bool was corrupted")
	}
	wantMap := map[string][]string{"Accept": {"application/json", "text/plain"}}
	if !reflect.DeepEqual(s.GetMap("headers"), wantMap) {
		t.Errorf("headers = %v, want %v", s.GetMap("headers"), wantMap)
	}
	if got := s.Get("untouched_user"); got != "default" {
		t.Errorf("untouched_user = %q, want %q (parser must not overwrite untouched default)", got, "default")
	}
	if got := s.Get("empty_user"); got != "anonymous" {
		t.Errorf("empty_user = %q, want %q", got, "anonymous")
	}
	if got := s.GetInt("retries"); got != 0 {
		t.Errorf("retries = %d, want 0", got)
	}
}

func TestValidation_Should_ShouldIf_Options_NonShortCircuiting(t *testing.T) {
	t.Run("aggregates all validation failures in one pass", func(t *testing.T) {
		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			if k == "HAMLET" {
				return "yes", true
			}
			return "", false
		}
		s.Args = []string{"app", "--env", "invalid_env"}

		s.Set("api_key", "fallback", "API token", Should())
		s.SetBool("hamlet", false, "enable hamlet")
		s.Set("outfile", "", "hamlet output path", ShouldIf("hamlet"))
		s.Set("env", "dev", "deployment env", Options("dev", "staging", "prod"))

		err := s.ParseE()
		if err == nil {
			t.Fatal("expected validation error, got nil")
		}
		msg := err.Error()
		if !strings.Contains(msg, "flag: api_key") || !strings.Contains(msg, "should be set") {
			t.Errorf("missing should error in %q", msg)
		}
		if !strings.Contains(msg, "flag: outfile") || !strings.Contains(msg, "hamlet") {
			t.Errorf("missing should_if error in %q", msg)
		}
		if !strings.Contains(msg, "flag: env") || !strings.Contains(msg, "[dev staging prod]") {
			t.Errorf("missing options error with allowed list in %q", msg)
		}
	})

	t.Run("transitive and multi-prerequisite should_if succeeds when satisfied", func(t *testing.T) {
		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			if k == "B" {
				return "env-b", true
			}
			return "", false
		}
		s.Args = []string{"app", "-a", "cli-a", "--c", "cli-c", "-d", "cli-d"}

		s.Set("a", "def a", "msg a")
		s.Set("b", "def b", "msg b", ShouldIf("a"))
		s.Set("c", "def c", "msg c", ShouldIf("b"))
		s.Set("d", "def d", "msg d", ShouldIf("a", "b", "c"))
		s.Set("e", "def e", "msg e", ShouldIf("z_unset"))

		if err := s.ParseE(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s.Get("d") != "cli-d" || s.Get("e") != "def e" {
			t.Errorf("unexpected values: d=%q e=%q", s.Get("d"), s.Get("e"))
		}
	})
}

func TestVerboseMode_PrintsResolvedValues_And_RedactsPasswords(t *testing.T) {
	s := NewSettings()
	var out bytes.Buffer
	s.Output = &out
	s.LookupEnv = func(k string) (string, bool) {
		if k == "FOOBAR" {
			return "resolved_from_env", true
		}
		return "", false
	}
	s.Args = []string{"myapp", "--settingo-verbose", "--port", "9090"}

	s.Set("FOOBAR", "default_foo", "foo help")
	s.SetInt("PORT", 8080, "port help")
	s.Set("DB_PASS", "super_secret_pw", "password help", Password())

	if err := s.ParseE(); err != nil {
		t.Fatalf("ParseE failed: %v", err)
	}

	printed := out.String()
	if !strings.Contains(printed, "starting myapp with vars:") {
		t.Errorf("missing header in verbose output: %q", printed)
	}
	if !strings.Contains(printed, "-foobar: resolved_from_env") {
		t.Errorf("verbose output did not print resolved env value: %q", printed)
	}
	if !strings.Contains(printed, "-port: 9090") {
		t.Errorf("verbose output did not print resolved CLI value: %q", printed)
	}
	if strings.Contains(printed, "super_secret_pw") || strings.Contains(printed, "db_pass") {
		t.Errorf("password field leaked in verbose output: %q", printed)
	}
}

func TestSingleParseGuard_And_HelpExit_And_ErrorExit(t *testing.T) {
	s := NewSettings()
	s.LookupEnv = func(string) (string, bool) { return "", false }
	s.Args = []string{"app"}
	s.Set("foo", "bar", "help")

	if s.Parsed() {
		t.Fatal("Parsed() should be false before ParseE")
	}
	if err := s.ParseE(); err != nil {
		t.Fatalf("first ParseE failed: %v", err)
	}
	if !s.Parsed() {
		t.Fatal("Parsed() should be true after ParseE")
	}
	if err := s.ParseE(); err == nil || !strings.Contains(err.Error(), "can't be parsed again") {
		t.Fatalf("expected re-parse guard error, got: %v", err)
	}

	// Verify --help triggers exit(0)
	sHelp := NewSettings()
	var errBuf bytes.Buffer
	sHelp.ErrOutput = &errBuf
	sHelp.Args = []string{"app", "--help"}
	exitCode := -1
	sHelp.ExitFunc = func(c int) { exitCode = c }
	sHelp.Set("foo", "bar", "handy help")
	err := sHelp.ParseE()
	if !errors.Is(err, flag.ErrHelp) || exitCode != 0 {
		t.Fatalf("expected ErrHelp & exit 0, got err=%v exit=%d", err, exitCode)
	}
	if !strings.Contains(errBuf.String(), "handy help") {
		t.Errorf("help text missing: %q", errBuf.String())
	}

	// Verify Parse() calls exit(1) on validation failure
	sFail := NewSettings()
	sFail.ErrOutput = &bytes.Buffer{}
	sFail.LookupEnv = func(string) (string, bool) { return "", false }
	sFail.Args = []string{"app"}
	failExit := 0
	sFail.ExitFunc = func(c int) { failExit = c }
	sFail.Set("req", "", "must set", Should())
	sFail.Parse()
	if failExit != 1 {
		t.Errorf("expected exit code 1 on validation failure, got %d", failExit)
	}
}

func TestEncrypted_RoundTrip_And_StructTag_ParseTo(t *testing.T) {
	key, err := GenerateKey(32)
	if err != nil {
		t.Fatalf("GenerateKey error: %v", err)
	}
	if len(key) != 32 {
		t.Fatalf("key len = %d, want 32", len(key))
	}
	secret := "correct-horse-battery-staple"
	payload, err := Encrypt([]byte(key), secret)
	if err != nil {
		t.Fatalf("Encrypt error: %v", err)
	}

	// Explicit fixed-nonce compatibility check (matching settipy's test vector!)
	settipyNonce, _ := hex.DecodeString("64a9433eae7ccceee2fc0eda")
	settipyPlain, err := DecryptWithNonce(
		[]byte("ObBlV94VqxPkyuVkoh5axrb37yjsGOUD"),
		"2c08897afc32cdd8429d49f377a556b810a4a332325bd5656464fa1c",
		settipyNonce,
	)
	if err != nil || settipyPlain != "super_secret" {
		t.Fatalf("settipy test vector failed: plain=%q err=%v", settipyPlain, err)
	}

	type FullParityConfig struct {
		APIKey    string              `settingo:"API key; should; password"`
		DBPass    string              `settingo:"DB secret; encrypted"`
		Env       string              `settingo:"Environment; options=dev,staging,prod"`
		Port      int                 `settingo:"Port; options=80,8080"`
		Items     []string            `settingo:"Items; sep=|"`
		Labels    map[string]string   `settingo:"Labels; item_sep=';'; key_sep=:"`
		Headers   map[string][]string `settingo:"Headers"`
		OutFile   string              `settingo:"Output file; should_if=EnableOut"`
		EnableOut bool                `settingo:"Enable output"`
	}

	s := NewSettings()
	var verboseOut bytes.Buffer
	s.Output = &verboseOut
	s.LookupEnv = func(k string) (string, bool) {
		switch k {
		case "DBPASS":
			return payload, true
		case "APIKEY":
			return "tok_live_123", true
		case "LABELS":
			return "env:prod;tier:backend", true
		case "ENABLEOUT":
			return "y", true
		}
		return "", false
	}
	s.Args = []string{
		"svc",
		"--dbpass", key,
		"--env", "prod",
		"--items", "one|two|three",
		"--outfile", "/tmp/out.json",
	}

	cfg := &FullParityConfig{
		Env:     "dev",
		Port:    8080,
		Headers: map[string][]string{"Accept": {"application/json"}},
	}

	if err := s.ParseToE(cfg, Verbose()); err != nil {
		t.Fatalf("ParseToE failed: %v", err)
	}

	if cfg.APIKey != "tok_live_123" {
		t.Errorf("APIKey = %q", cfg.APIKey)
	}
	if cfg.DBPass != secret {
		t.Errorf("DBPass = %q, want %q", cfg.DBPass, secret)
	}
	if s.MustGetEncrypted("DBPASS") != secret {
		t.Errorf("MustGetEncrypted mismatch")
	}
	if cfg.Env != "prod" || cfg.Port != 8080 {
		t.Errorf("Env=%q Port=%d", cfg.Env, cfg.Port)
	}
	if !reflect.DeepEqual(cfg.Items, []string{"one", "two", "three"}) {
		t.Errorf("Items = %v", cfg.Items)
	}
	if !reflect.DeepEqual(cfg.Labels, map[string]string{"env": "prod", "tier": "backend"}) {
		t.Errorf("Labels = %v", cfg.Labels)
	}
	if !cfg.EnableOut || cfg.OutFile != "/tmp/out.json" {
		t.Errorf("EnableOut=%v OutFile=%q", cfg.EnableOut, cfg.OutFile)
	}
	if strings.Contains(verboseOut.String(), "tok_live_123") || strings.Contains(verboseOut.String(), secret) {
		t.Errorf("secrets leaked in verbose output: %q", verboseOut.String())
	}
}

func TestGlobalPackageHelpers(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	SETTINGS.LookupEnv = func(k string) (string, bool) {
		if k == "FLAT" {
			return "a:1;b:2", true
		}
		return "", false
	}
	SETTINGS.Args = []string{"app"}

	SetDict("FLAT", map[string]string{}, "flat dict")
	if err := ParseE(); err != nil {
		t.Fatalf("ParseE error: %v", err)
	}
	if !Parsed() {
		t.Error("expected global Parsed() == true")
	}
	if got := GetDict("FLAT"); !reflect.DeepEqual(got, map[string]string{"a": "1", "b": "2"}) {
		t.Errorf("GetDict = %v", got)
	}
}

func TestEdgeCases_EncryptedErrors_ContextualCasingOff_And_PackageWrappers(t *testing.T) {
	// 1. ContextualCasing = false & SetEncrypted / GetEncrypted / SetParsedInt wrappers
	Reset()
	t.Cleanup(Reset)

	key, err := GenerateKey(0) // default 32
	if err != nil {
		t.Fatalf("GenerateKey(0): %v", err)
	}
	if _, err := GenerateKey(3); err == nil {
		t.Error("expected error for short GenerateKey(3)")
	}
	payload, err := Encrypt([]byte(key), "top-secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	SETTINGS.ContextualCasing = false
	t.Cleanup(func() { SETTINGS.ContextualCasing = true })

	SETTINGS.LookupEnv = func(k string) (string, bool) {
		switch k {
		case "MixedSecret":
			return payload, true
		case "ParsedNum":
			return "-10", true
		}
		return "", false
	}
	SETTINGS.Args = []string{"app", "-MixedSecret", key, `-boolEmpty=`}

	SetEncrypted("MixedSecret", "fallback", "case-sensitive secret")
	SetParsedInt("ParsedNum", "5", "clamped int", func(n int) int {
		if n < 0 {
			return 1
		}
		return n
	})
	SetBool("boolEmpty", false, "empty bool flag")

	Parse()

	gotSec, err := GetEncrypted("MixedSecret")
	if err != nil || gotSec != "top-secret" {
		t.Fatalf("GetEncrypted = %q, err = %v", gotSec, err)
	}
	if MustGetEncrypted("MixedSecret") != "top-secret" {
		t.Fatal("MustGetEncrypted mismatch")
	}
	if GetInt("ParsedNum") != 1 {
		t.Errorf("ParsedNum = %d, want 1", GetInt("ParsedNum"))
	}
	if !GetBool("boolEmpty") {
		t.Error("boolEmpty with empty string should be truthy")
	}

	// 2. ParseToE global wrapper & UpdateStruct direct call
	Reset()
	type Mini struct {
		Mode string `settingo:"mode; should=true; password=false; options='fast','slow'"`
	}
	SETTINGS.LookupEnv = func(k string) (string, bool) {
		if k == "MODE" {
			return "fast", true
		}
		return "", false
	}
	SETTINGS.Args = []string{"app"}
	m := &Mini{Mode: "slow"}
	if err := ParseToE(m); err != nil {
		t.Fatalf("ParseToE wrapper failed: %v", err)
	}
	SETTINGS.UpdateStruct(m)
	if m.Mode != "fast" {
		t.Errorf("m.Mode = %q, want fast", m.Mode)
	}

	// 3. Encrypted missing env / missing cli / bad ciphertext error paths
	for _, tc := range []struct {
		name string
		env  string
		cli  []string
		want string
	}{
		{"neither", "", []string{"app"}, "requires both"},
		{"missing_cli", payload, []string{"app"}, "missing key in CLI"},
		{"missing_env", "", []string{"app", "-sec", key}, "missing ciphertext in environment"},
		{"bad_hex", "zzzz", []string{"app", "-sec", key}, "invalid hex"},
		{"short_payload", "001122", []string{"app", "-sec", key}, "too short"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSettings()
			s.LookupEnv = func(k string) (string, bool) {
				if k == "SEC" && tc.env != "" {
					return tc.env, true
				}
				return "", false
			}
			s.Args = tc.cli
			s.SetEncrypted("sec", "", "secret")
			err := s.ParseE()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got err=%v, want substring %q", err, tc.want)
			}
		})
	}

	// 4. ParseLineToDict / ParseDictToLine helpers
	d := ParseLineToDict("k1:v1;bad;k2:v2")
	if !reflect.DeepEqual(d, map[string]string{"k1": "v1", "k2": "v2"}) {
		t.Errorf("ParseLineToDict = %v", d)
	}
	if line := ParseDictToLine(d); line != "k1:v1;k2:v2" {
		t.Errorf("ParseDictToLine = %q", line)
	}
}

func TestFloatSupport_SetFloat_GetFloat_SetParsedFloat_And_StructFields(t *testing.T) {
	// 1. Precedence: Default vs Env vs CLI + Options + Verbose
	t.Run("precedence_options_verbose_and_parsed_float", func(t *testing.T) {
		s := NewSettings()
		var verboseBuf bytes.Buffer
		s.Output = &verboseBuf
		s.LookupEnv = func(k string) (string, bool) {
			switch k {
			case "FLOAT_ENV":
				return "2.71828", true
			case "FLOAT_CLI":
				return "9.99", true
			case "CLAMPED":
				return "-4.5", true
			}
			return "", false
		}
		s.Args = []string{"app", "--float_cli=3.14159", "--settingo-verbose"}

		s.SetFloat("FLOAT_DEF", 1.5, "default float")
		s.SetFloat("FLOAT_ENV", 0.0, "env float")
		s.SetFloat("FLOAT_CLI", 0.0, "cli float", Options(1.0, 3.14159, 6.28))
		s.SetParsedFloat("CLAMPED", "1.25", "non-negative float", func(f float64) float64 {
			if f < 0 {
				return 0.0
			}
			return f
		})

		if err := s.ParseE(); err != nil {
			t.Fatalf("ParseE failed: %v", err)
		}

		if got := s.GetFloat("FLOAT_DEF"); got != 1.5 {
			t.Errorf("FLOAT_DEF = %v, want 1.5", got)
		}
		if got := s.GetFloat("FLOAT_ENV"); got != 2.71828 {
			t.Errorf("FLOAT_ENV = %v, want 2.71828", got)
		}
		if got := s.GetFloat("FLOAT_CLI"); got != 3.14159 {
			t.Errorf("FLOAT_CLI = %v, want 3.14159", got)
		}
		if got := s.GetFloat("CLAMPED"); got != 0.0 {
			t.Errorf("CLAMPED = %v, want 0.0", got)
		}
		if !strings.Contains(verboseBuf.String(), "-float_cli: 3.14159") {
			t.Errorf("verbose output missing float_cli: %q", verboseBuf.String())
		}
	})

	// 2. Options validation rejects disallowed float
	t.Run("float_options_validation_failure", func(t *testing.T) {
		s := NewSettings()
		s.LookupEnv = func(string) (string, bool) { return "", false }
		s.Args = []string{"app", "-ratio", "0.75"}
		s.SetFloat("ratio", 0.5, "sampling ratio", Options(0.1, 0.5, 1.0))

		err := s.ParseE()
		if err == nil || !strings.Contains(err.Error(), "0.75") {
			t.Fatalf("expected options failure for 0.75, got %v", err)
		}
	})

	// 3. Struct binding (float64 and float32) + global wrappers
	t.Run("struct_float64_float32_and_global_wrappers", func(t *testing.T) {
		Reset()
		t.Cleanup(Reset)

		type FloatConfig struct {
			Threshold float64 `settingo:"Score threshold; should"`
			Rate      float32 `settingo:"Learning rate; options=0.01,0.1,0.5"`
			Fallback  float64 `settingo:"Default fallback float"`
		}

		SETTINGS.LookupEnv = func(k string) (string, bool) {
			if k == "THRESHOLD" {
				return "0.875", true
			}
			return "", false
		}
		SETTINGS.Args = []string{"app", "--rate", "0.01"}

		SetFloat("GLOBAL_PI", 3.14, "pi approximation")
		SetParsedFloat("GLOBAL_CLAMP", "2.5", "clamped global", func(v float64) float64 {
			return v * 2
		})

		cfg := &FloatConfig{
			Rate:     0.1,
			Fallback: 42.25,
		}
		if err := ParseToE(cfg); err != nil {
			t.Fatalf("ParseToE failed: %v", err)
		}
		if cfg.Threshold != 0.875 {
			t.Errorf("Threshold = %v, want 0.875", cfg.Threshold)
		}
		if cfg.Rate != float32(0.01) {
			t.Errorf("Rate = %v, want 0.01", cfg.Rate)
		}
		if cfg.Fallback != 42.25 {
			t.Errorf("Fallback = %v, want 42.25", cfg.Fallback)
		}
		if got := GetFloat("GLOBAL_PI"); got != 3.14 {
			t.Errorf("GLOBAL_PI = %v, want 3.14", got)
		}
		if got := GetFloat("GLOBAL_CLAMP"); got != 2.5 {
			t.Errorf("GLOBAL_CLAMP untouched default = %v, want 2.5", got)
		}
	})
}

func TestEnvParseErrors_DurationSupport_EncryptedFallback_And_EmptySlice(t *testing.T) {
	// Item 1: Loud errors on malformed numeric / duration env vars (aggregated without short-circuiting)
	t.Run("loud_env_parse_errors_for_int_float_duration", func(t *testing.T) {
		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			switch k {
			case "PORT":
				return "8080abc", true
			case "RATIO":
				return "not_a_float", true
			case "TIMEOUT":
				return "5lightyears", true
			}
			return "", false
		}
		s.Args = []string{"app"}

		s.SetInt("PORT", 8080, "listen port", Should())
		s.SetFloat("RATIO", 0.5, "sample ratio")
		s.SetDuration("TIMEOUT", 2*time.Second, "request timeout")

		err := s.ParseE()
		if err == nil {
			t.Fatal("expected ParseE error for malformed env numbers/duration, got nil")
		}
		msg := err.Error()
		for _, wantSub := range []string{"8080abc", "not_a_float", "5lightyears"} {
			if !strings.Contains(msg, wantSub) {
				t.Errorf("expected error to mention %q, got %q", wantSub, msg)
			}
		}
		// Must NOT falsely say PORT "should be set" when PORT WAS set to an invalid value
		if strings.Contains(msg, "should be set") {
			t.Errorf("PORT was set in env (invalid value), should not report missing 'should be set': %q", msg)
		}

		// Valid CLI flag supersedes malformed env var due to CLI > Env precedence
		sOverride := NewSettings()
		sOverride.LookupEnv = func(k string) (string, bool) {
			if k == "PORT" {
				return "8080abc", true
			}
			return "", false
		}
		sOverride.Args = []string{"app", "--port=9090"}
		sOverride.SetInt("PORT", 8080, "listen port")
		if err := sOverride.ParseE(); err != nil {
			t.Fatalf("expected valid CLI --port=9090 to supersede malformed env PORT, got: %v", err)
		}
		if got := sOverride.GetInt("PORT"); got != 9090 {
			t.Errorf("PORT = %d, want 9090", got)
		}
	})

	// Item 2: time.Duration via SetDuration / GetDuration / SetParsedDuration & ParseTo struct field
	t.Run("time_duration_set_get_parsed_and_struct_binding", func(t *testing.T) {
		Reset()
		t.Cleanup(Reset)

		type ServerConfig struct {
			ReadTimeout  time.Duration `settingo:"HTTP read timeout; should"`
			WriteTimeout time.Duration `settingo:"HTTP write timeout; options=1s,5s,10s"`
			IdleTimeout  time.Duration `settingo:"HTTP idle timeout"`
		}

		var verboseBuf bytes.Buffer
		SETTINGS.Output = &verboseBuf
		SETTINGS.LookupEnv = func(k string) (string, bool) {
			switch k {
			case "READTIMEOUT":
				return "250ms", true
			case "CLAMP_DUR":
				return "-3s", true
			}
			return "", false
		}
		SETTINGS.Args = []string{"app", "--writetimeout=5s", "--settingo-verbose"}

		SetDuration("GLOBAL_DUR", 1500*time.Millisecond, "global duration")
		SetParsedDuration("CLAMP_DUR", "1s", "non-negative duration", func(d time.Duration) time.Duration {
			if d < 0 {
				return 0
			}
			return d
		})

		cfg := &ServerConfig{
			WriteTimeout: time.Second,
			IdleTimeout:  30 * time.Second,
		}
		if err := ParseToE(cfg); err != nil {
			t.Fatalf("ParseToE failed: %v", err)
		}

		if cfg.ReadTimeout != 250*time.Millisecond {
			t.Errorf("ReadTimeout = %v, want 250ms", cfg.ReadTimeout)
		}
		if cfg.WriteTimeout != 5*time.Second {
			t.Errorf("WriteTimeout = %v, want 5s", cfg.WriteTimeout)
		}
		if cfg.IdleTimeout != 30*time.Second {
			t.Errorf("IdleTimeout = %v, want 30s", cfg.IdleTimeout)
		}
		if got := GetDuration("GLOBAL_DUR"); got != 1500*time.Millisecond {
			t.Errorf("GLOBAL_DUR = %v, want 1.5s", got)
		}
		if got := GetDuration("CLAMP_DUR"); got != 0 {
			t.Errorf("CLAMP_DUR = %v, want 0", got)
		}
		if !strings.Contains(verboseBuf.String(), "-writetimeout: 5s") {
			t.Errorf("verbose output missing writetimeout: %q", verboseBuf.String())
		}
	})

	// Item 5a: Encrypted non-empty default fallback works when neither env nor CLI is set (unless Should() is set)
	t.Run("encrypted_default_fallback_and_should_enforcement", func(t *testing.T) {
		type DevSecretCfg struct {
			DBPass string `settingo:"DB secret; encrypted"`
		}
		s := NewSettings()
		s.LookupEnv = func(string) (string, bool) { return "", false }
		s.Args = []string{"app"}

		cfg := &DevSecretCfg{DBPass: "local_dev_default"}
		if err := s.ParseToE(cfg); err != nil {
			t.Fatalf("expected non-empty encrypted default fallback to succeed in local dev, got: %v", err)
		}
		if cfg.DBPass != "local_dev_default" {
			t.Errorf("cfg.DBPass = %q, want local_dev_default", cfg.DBPass)
		}

		// When Should() or empty default is used, missing env+cli must still fail!
		sStrict := NewSettings()
		sStrict.LookupEnv = func(string) (string, bool) { return "", false }
		sStrict.Args = []string{"app"}
		sStrict.SetEncrypted("prod_secret", "fallback", "strict secret", Should())
		if err := sStrict.ParseE(); err == nil {
			t.Fatal("expected Should() encrypted setting without env/cli to fail")
		}
	})

	// Item 5b: Empty string slice via env or CLI yields empty slice []string{}, not []string{""}
	t.Run("empty_slice_env_and_cli_yields_zero_len_slice", func(t *testing.T) {
		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			if k == "ENV_HOSTS" {
				return "", true
			}
			return "", false
		}
		s.Args = []string{"app", `--cli_hosts=`}
		s.SetSlice("ENV_HOSTS", []string{"localhost"}, "hosts from env", ",")
		s.SetSlice("CLI_HOSTS", []string{"localhost"}, "hosts from cli", ",")

		if err := s.ParseE(); err != nil {
			t.Fatalf("ParseE failed: %v", err)
		}
		if got := s.GetSlice("ENV_HOSTS"); len(got) != 0 {
			t.Errorf("ENV_HOSTS = %#v (len %d), want empty slice len 0", got, len(got))
		}
		if got := s.GetSlice("CLI_HOSTS"); len(got) != 0 {
			t.Errorf("CLI_HOSTS = %#v (len %d), want empty slice len 0", got, len(got))
		}
	})
}

func TestPrecheck_TransactionalParse_NamedMaps_And_DefensiveCopies(t *testing.T) {
	// Finding 1: Invalid defaults in SetParsedInt / SetParsedFloat / SetParsedDuration + *E variants
	t.Run("finding1_invalid_defaults_rejected_by_precheck_and_E_methods", func(t *testing.T) {
		Reset()
		t.Cleanup(Reset)

		if err := SetParsedIntE("BAD_I", "not_int", "bad int", func(n int) int { return n }); err == nil {
			t.Fatal("expected SetParsedIntE error")
		}
		if err := SetParsedFloatE("BAD_F", "not_float", "bad float", func(f float64) float64 { return f }); err == nil {
			t.Fatal("expected SetParsedFloatE error")
		}
		if err := SetParsedDurationE("BAD_D", "not_dur", "bad dur", func(d time.Duration) time.Duration { return d }); err == nil {
			t.Fatal("expected SetParsedDurationE error")
		}

		// Void SetParsed* records error caught by precheck even if CLI passes an override
		s := NewSettings()
		s.LookupEnv = func(string) (string, bool) { return "", false }
		s.Args = []string{"app", "--port=9090"}
		s.SetParsedInt("PORT", "invalid", "Server port", func(n int) int { return n })
		s.SetParsedFloat("RATE", "bad_rate", "Rate", func(f float64) float64 { return f })
		s.SetParsedDuration("WAIT", "bad_wait", "Wait", func(d time.Duration) time.Duration { return d })

		err := s.ParseE()
		if err == nil {
			t.Fatal("expected precheck error on invalid defaults, got nil")
		}
		for _, sub := range []string{"invalid", "bad_rate", "bad_wait"} {
			if !strings.Contains(err.Error(), sub) {
				t.Errorf("expected error to contain %q, got %q", sub, err.Error())
			}
		}

		// Re-registering with valid typed defaults clears prior invalid default errors
		s.SetInt("PORT", 8080, "Server port")
		if err := s.SetParsedFloatE("RATE", "0.5", "Rate", func(f float64) float64 { return f }); err != nil {
			t.Fatalf("unexpected SetParsedFloatE error: %v", err)
		}
		if err := s.SetParsedDurationE("WAIT", "2s", "Wait", func(d time.Duration) time.Duration { return d }); err != nil {
			t.Fatalf("unexpected SetParsedDurationE error: %v", err)
		}
		if err := s.ParseE(); err != nil {
			t.Fatalf("expected ParseE to succeed after fixing defaults, got: %v", err)
		}
		if s.GetInt("PORT") != 9090 {
			t.Errorf("PORT = %d, want 9090", s.GetInt("PORT"))
		}
	})

	// Finding 2: Unsupported exported struct fields fail loudly in precheck (unless tagged settingo:"-")
	t.Run("finding2_unsupported_struct_fields_rejected_and_dash_tag_ignored", func(t *testing.T) {
		type DatabaseConfig struct {
			DSN string
		}
		type BadConfig struct {
			Port     int
			Database DatabaseConfig
			Retries  int64
			Ignored  int64 `settingo:"-"`
		}

		s := NewSettings()
		s.Args = []string{"app"}
		s.LookupEnv = func(string) (string, bool) { return "", false }

		err := s.ParseToE(&BadConfig{Port: 8080, Ignored: 99})
		if err == nil {
			t.Fatal("expected unsupported configuration field error, got nil")
		}
		msg := err.Error()
		if !strings.Contains(msg, "BadConfig.Database") || !strings.Contains(msg, "BadConfig.Retries") {
			t.Errorf("expected error naming BadConfig.Database and BadConfig.Retries, got: %q", msg)
		}
		if strings.Contains(msg, "Ignored") {
			t.Errorf("settingo:\"-\" field should be skipped, got: %q", msg)
		}

		// Explicit settingo:"-" without unsupported fields succeeds cleanly and preserves Ignored
		type WithIgnored struct {
			Port    int   `settingo:"port"`
			Ignored int64 `settingo:"-"`
		}
		sOk := NewSettings()
		sOk.Args = []string{"app", "--port=7070"}
		sOk.LookupEnv = func(string) (string, bool) { return "", false }
		okCfg := &WithIgnored{Port: 80, Ignored: 12345}
		if err := sOk.ParseToE(okCfg); err != nil {
			t.Fatalf("ParseToE failed on settingo:\"-\" struct: %v", err)
		}
		if okCfg.Port != 7070 || okCfg.Ignored != 12345 {
			t.Errorf("unexpected okCfg: %+v", okCfg)
		}
	})

	// Finding 3: Named map & slice types work without reflection panic
	t.Run("finding3_named_map_and_slice_types_do_not_panic", func(t *testing.T) {
		type HeaderName string
		type HeaderVal string
		type CustomDict map[HeaderName]HeaderVal
		type CustomMap map[HeaderName][]HeaderVal
		type Host string

		type NamedTypesConfig struct {
			Labels  CustomDict `settingo:"custom dict"`
			Headers CustomMap  `settingo:"custom map"`
			Hosts   []Host     `settingo:"custom slice"`
		}

		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			if k == "LABELS" {
				return "env:prod;tier:edge", true
			}
			return "", false
		}
		s.Args = []string{
			"app",
			"--headers=Accept:json,xml;X-Role:admin",
			"--hosts=a.local,b.local",
		}

		cfg := &NamedTypesConfig{
			Labels:  CustomDict{"env": "dev"},
			Headers: CustomMap{"Accept": {"*/*"}},
			Hosts:   []Host{"localhost"},
		}
		if err := s.ParseToE(cfg); err != nil {
			t.Fatalf("ParseToE failed on named map/slice types: %v", err)
		}
		if cfg.Labels["env"] != "prod" || cfg.Labels["tier"] != "edge" {
			t.Errorf("unexpected Labels: %v", cfg.Labels)
		}
		if !reflect.DeepEqual(cfg.Headers["Accept"], []HeaderVal{"json", "xml"}) {
			t.Errorf("unexpected Headers: %v", cfg.Headers)
		}
		if !reflect.DeepEqual(cfg.Hosts, []Host{"a.local", "b.local"}) {
			t.Errorf("unexpected Hosts: %v", cfg.Hosts)
		}
	})

	// Finding 4: Transactional ParseE & ParseToE leave Settings and target struct untouched on error
	t.Run("finding4_transactional_rollback_and_clean_retry", func(t *testing.T) {
		envMap := map[string]string{
			"HOST": "mutated-env-host",
			"PORT": "bad_int",
		}
		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			v, ok := envMap[k]
			return v, ok
		}
		s.Args = []string{"app", "--settingo-verbose"}
		s.Set("HOST", "default-host", "host")
		s.SetInt("PORT", 8080, "port")

		if err := s.ParseE(); err == nil {
			t.Fatal("expected ParseE failure on bad_int")
		}
		// Must NOT leave half-applied env mutation or Verbose=true or Parsed=true
		if s.Parsed() || s.Verbose {
			t.Errorf("expected Parsed=false and Verbose=false after failed ParseE, got Parsed=%v Verbose=%v", s.Parsed(), s.Verbose)
		}
		if got := s.Get("HOST"); got != "default-host" {
			t.Errorf("HOST was mutated on failed ParseE: got %q, want default-host", got)
		}

		// Retry after fixing environment succeeds cleanly with zero stale envParseErrs
		delete(envMap, "PORT")
		s.Args = []string{"app"}
		if err := s.ParseE(); err != nil {
			t.Fatalf("retry ParseE failed: %v", err)
		}
		if got := s.Get("HOST"); got != "mutated-env-host" {
			t.Errorf("HOST after successful retry = %q, want mutated-env-host", got)
		}
		if got := s.GetInt("PORT"); got != 8080 {
			t.Errorf("PORT after successful retry = %d, want 8080", got)
		}
	})

	// Finding 5: ParseToE rejects struct by value, nil, typed-nil, and pointer-to-non-struct
	t.Run("finding5_parseto_rejects_non_pointer_and_nil_targets", func(t *testing.T) {
		type SimpleCfg struct {
			Host string `settingo:"host"`
		}
		var nilCfg *SimpleCfg
		notAStruct := 42

		for _, badTarget := range []interface{}{
			SimpleCfg{Host: "by-value"},
			nil,
			nilCfg,
			&notAStruct,
		} {
			s := NewSettings()
			s.Args = []string{"app"}
			s.LookupEnv = func(string) (string, bool) { return "", false }
			if err := s.ParseToE(badTarget); err == nil {
				t.Errorf("expected ParseToE(%T) to return error, got nil", badTarget)
			}
			if s.Parsed() {
				t.Errorf("s.Parsed() must remain false when ParseToE(%T) rejects target", badTarget)
			}
		}
	})

	// Finding 6: Defensive copies on SetSlice/SetDict/SetMap and GetSlice/GetDict/GetMap
	t.Run("finding6_defensive_cloning_prevents_external_mutation", func(t *testing.T) {
		s := NewSettings()
		s.Args = []string{"app"}
		s.LookupEnv = func(string) (string, bool) { return "", false }

		inSlice := []string{"h1", "h2"}
		inDict := map[string]string{"k": "v"}
		inMap := map[string][]string{"m": {"a", "b"}}

		s.SetSlice("HOSTS", inSlice, "hosts", ",")
		s.SetDict("DICT", inDict, "dict")
		s.SetMap("MAP", inMap, "map")

		// Mutate caller's input collections BEFORE ParseE
		inSlice[0] = "corrupted"
		inDict["k"] = "corrupted"
		inMap["m"][0] = "corrupted"

		if err := s.ParseE(); err != nil {
			t.Fatalf("ParseE failed: %v", err)
		}

		// Mutate returned collections AFTER ParseE
		outSlice := s.GetSlice("HOSTS")
		outSlice[0] = "hijacked"
		outDict := s.GetDict("DICT")
		outDict["k"] = "hijacked"
		outMap := s.GetMap("MAP")
		outMap["m"][0] = "hijacked"

		if got := s.GetSlice("HOSTS"); !reflect.DeepEqual(got, []string{"h1", "h2"}) {
			t.Errorf("GetSlice mutated internally: %v", got)
		}
		if got := s.GetDict("DICT"); !reflect.DeepEqual(got, map[string]string{"k": "v"}) {
			t.Errorf("GetDict mutated internally: %v", got)
		}
		if got := s.GetMap("MAP"); !reflect.DeepEqual(got, map[string][]string{"m": {"a", "b"}}) {
			t.Errorf("GetMap mutated internally: %v", got)
		}
	})
}

