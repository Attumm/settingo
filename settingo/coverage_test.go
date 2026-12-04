package settingo

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("rng failure")
}

func TestFullBranchCoverage(t *testing.T) {
	// 1. Crypto error branches (randReader, newCipher, newGCM, invalid key/nonce/hex/auth)
	origRand := randReader
	origCipher := newCipher
	origGCM := newGCM
	t.Cleanup(func() {
		randReader = origRand
		newCipher = origCipher
		newGCM = origGCM
	})

	randReader = failingReader{}
	if _, err := GenerateKey(16); err == nil {
		t.Fatal("expected GenerateKey error on failing rng")
	}
	if _, err := Encrypt(make([]byte, 32), "hi"); err == nil {
		t.Fatal("expected Encrypt nonce error on failing rng")
	}
	randReader = rand.Reader

	if _, err := Encrypt([]byte("short"), "hi"); err == nil {
		t.Fatal("expected Encrypt key len error")
	}
	if _, err := EncryptWithNonce([]byte("short"), "hi", make([]byte, 12)); err == nil {
		t.Fatal("expected EncryptWithNonce key len error")
	}
	if _, err := EncryptWithNonce(make([]byte, 32), "hi", []byte("short")); err == nil {
		t.Fatal("expected EncryptWithNonce nonce len error")
	}
	if _, err := DecryptWithNonce([]byte("short"), "00", make([]byte, 12)); err == nil {
		t.Fatal("expected DecryptWithNonce key len error")
	}
	if _, err := DecryptWithNonce(make([]byte, 32), "zzzz", make([]byte, 12)); err == nil {
		t.Fatal("expected DecryptWithNonce bad hex error")
	}
	if _, err := DecryptWithNonce(make([]byte, 32), hex.EncodeToString(make([]byte, 20)), make([]byte, 12)); err == nil {
		t.Fatal("expected DecryptWithNonce auth tag failure")
	}

	newCipher = func([]byte) (cipher.Block, error) {
		return nil, errors.New("cipher init error")
	}
	if _, err := EncryptWithNonce(make([]byte, 32), "hi", make([]byte, 12)); err == nil {
		t.Fatal("expected newCipher error")
	}
	newCipher = origCipher

	newGCM = func(cipher.Block) (cipher.AEAD, error) {
		return nil, errors.New("gcm init error")
	}
	if _, err := EncryptWithNonce(make([]byte, 32), "hi", make([]byte, 12)); err == nil {
		t.Fatal("expected newGCM error")
	}
	newGCM = origGCM

	// 2. Options & struct-tag edge cases
	help, meta := parseStructTag("   ")
	if help != "" || meta.should {
		t.Fatalf("expected empty tag result, got %q %+v", help, meta)
	}
	help, meta = parseStructTag(`a\nb; \;literal; ; sep=, ; key=val; encrypted=true; encrypted=false; options=`)
	if help == "" || meta.sep != "," || meta.encrypted || !meta.hasOpts {
		t.Fatalf("unexpected tag parse: help=%q meta=%+v", help, meta)
	}
	parts := splitEscapedSemicolons(`trailing\`)
	if len(parts) != 1 || parts[0] != `trailing\` {
		t.Fatalf("unexpected trailing backslash split: %v", parts)
	}
	help, meta = parseStructTag(`sep=|`)
	if help != "" || meta.sep != "|" {
		t.Fatalf("unexpected bare sep=|: help=%q sep=%q", help, meta.sep)
	}
	help, meta = parseStructTag(`sep=| help text; SEP=,`)
	if help != "help text" || meta.sep != "," {
		t.Fatalf("unexpected legacy+scalar sep: help=%q sep=%q", help, meta.sep)
	}

	// 3. strings_operations empty separator & empty input fallbacks
	_ = ParseLineToMapWithSeps("", "", "", "")
	_ = ParseLineToMapWithSeps("k:v1,v2", "", "", "")
	_ = ParseMapToLineWithSeps(map[string][]string{"k": {"v"}}, "", "", "")
	_ = ParseLineToDictWithSeps("", "", "")
	_ = ParseLineToDictWithSeps("k:v", "", "")
	_ = ParseDictToLineWithSeps(map[string]string{"k": "v"}, "", "")

	// 4. Settings stdout / osExit / empty Args / filterTestRunnerArgs / GetEncrypted / MustGetEncrypted
	origExit := osExit
	var recordedExit int
	osExit = func(code int) { recordedExit = code }
	t.Cleanup(func() { osExit = origExit })

	// Capture real os.Stdout briefly so s.stdout() default path is covered cleanly without noise
	origStdout := os.Stdout
	rPipe, wPipe, pipeErr := os.Pipe()
	if pipeErr == nil {
		os.Stdout = wPipe
		sOut := NewSettings()
		sOut.ErrOutput = &bytes.Buffer{}
		sOut.Args = []string{} // covers len(rawArgs) == 0
		sOut.LookupEnv = func(string) (string, bool) { return "", false }
		sOut.Set("k", "v", "msg")
		_ = sOut.ParseE(Verbose())
		_ = wPipe.Close()
		_ = rPipe.Close()
		os.Stdout = origStdout
	}

	sExit := NewSettings()
	sExit.ErrOutput = &bytes.Buffer{}
	sExit.Args = []string{"app"}
	sExit.LookupEnv = func(string) (string, bool) { return "", false }
	sExit.Set("need", "", "req", Should())
	sExit.Parse()
	if recordedExit != 1 {
		t.Fatalf("expected recordedExit=1, got %d", recordedExit)
	}

	// Parse() when --help is passed returns early on flag.ErrHelp
	sHelp := NewSettings()
	sHelp.ErrOutput = &bytes.Buffer{}
	sHelp.Args = []string{"app", "--help"}
	sHelp.Parse()

	// filterTestRunnerArgs with space-separated `-test.run Foo`
	filtered := filterTestRunnerArgs([]string{"-test.run", "TestFoo", "-k=v"})
	if len(filtered) != 1 || filtered[0] != "-k=v" {
		t.Fatalf("unexpected filtered args: %v", filtered)
	}

	// GetEncrypted unregistered, empty default unset, MustGetEncrypted panic, and valueAsStrings encrypted options
	sEnc := NewSettings()
	if _, err := sEnc.GetEncrypted("missing"); err == nil {
		t.Fatal("expected error on unregistered encrypted flag")
	}
	sEnc.SetEncrypted("empty_enc", "", "msg")
	if _, err := sEnc.GetEncrypted("empty_enc"); err == nil {
		t.Fatal("expected error on unset encrypted flag with empty default")
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected MustGetEncrypted to panic")
			}
		}()
		_ = sEnc.MustGetEncrypted("missing")
	}()

	key32, _ := GenerateKey(32)
	encPayload, _ := Encrypt([]byte(key32), "prod")
	sEncOpt := NewSettings()
	sEncOpt.LookupEnv = func(k string) (string, bool) {
		if k == "ENC_ENV" {
			return encPayload, true
		}
		return "", false
	}
	sEncOpt.Args = []string{"app", "-enc_env", key32}
	sEncOpt.SetEncrypted("enc_env", "", "enc with options", Options("prod", "dev"))
	if err := sEncOpt.ParseE(); err != nil {
		t.Fatalf("expected encrypted options match to pass: %v", err)
	}

	// valueAsStrings encrypted failure branch + bool options + slice options
	sEncBad := NewSettings()
	sEncBad.SetEncrypted("bad_enc", "", "msg")
	if vals := sEncBad.valueAsStrings("bad_enc"); vals != nil {
		t.Fatalf("expected nil valueAsStrings on undecryptable field, got %v", vals)
	}
	sBoolSliceOpt := NewSettings()
	sBoolSliceOpt.Args = []string{"app"}
	sBoolSliceOpt.LookupEnv = func(string) (string, bool) { return "", false }
	sBoolSliceOpt.SetBool("bflag", true, "bool opt", Options(true))
	sBoolSliceOpt.SetSlice("sflag", []string{"a", "b"}, "slice opt", ",", Options("a", "b"))
	if err := sBoolSliceOpt.ParseE(); err != nil {
		t.Fatalf("unexpected bool/slice options error: %v", err)
	}

	// 5. ParseTo / ParseToE / LoadStruct / LoadStructE / UpdateStructE edge cases
	type UnsupportedStruct struct {
		IntSlice  []int          `settingo:"unsupported slice"`
		IntKeyMap map[int]string `settingo:"unsupported map key"`
		IntValMap map[string]int `settingo:"unsupported map val"`
	}
	type EdgeStruct struct {
		unexported string
		Ignored    int                 `settingo:"-"`
		CustomMap  map[string][]string `settingo:"custom map; item_sep=&; key_sep==; sep=."`
		FlatDict   map[string]string   `settingo:"flat dict"`
		EncField   string              `settingo:"enc; encrypted"`
	}

	var nilPtr *EdgeStruct
	sBadLoad := NewSettings()
	sBadLoad.Args = []string{"app"}
	sBadLoad.LookupEnv = func(string) (string, bool) { return "", false }
	sBadLoad.LoadStruct(nil)
	sBadLoad.LoadStruct(nilPtr)
	sBadLoad.LoadStruct(123)
	sBadLoad.LoadStruct(UnsupportedStruct{})
	if err := sBadLoad.LoadStructE(&struct{ Bad chan int }{}); err == nil {
		t.Fatal("expected anonymous struct unsupported field error")
	}
	if err := sBadLoad.ParseE(); err == nil {
		t.Fatal("expected ParseE to fail when void LoadStruct recorded structErrs")
	}

	Reset()
	if err := LoadStructE(&EdgeStruct{EncField: "ok"}); err != nil {
		t.Fatalf("expected global LoadStructE to succeed, got %v", err)
	}
	Reset()

	sStruct := NewSettings()
	sStruct.LoadStruct(EdgeStruct{
		unexported: "skip",
		Ignored:    7,
		CustomMap:  map[string][]string{"k": {"v"}},
		FlatDict:   map[string]string{"d": "1"},
		EncField:   "dev_fallback",
	})
	if err := sStruct.UpdateStructE(nil); err == nil {
		t.Fatal("expected error on nil UpdateStructE")
	}
	if err := sStruct.UpdateStructE("not_a_ptr"); err == nil {
		t.Fatal("expected error on non-ptr UpdateStructE")
	}
	notStruct := 42
	if err := sStruct.UpdateStructE(&notStruct); err == nil {
		t.Fatal("expected error on ptr-to-non-struct UpdateStructE")
	}
	if err := sStruct.UpdateStructE(&UnsupportedStruct{}); err == nil {
		t.Fatal("expected error on unsupported fields in UpdateStructE")
	}

	target := &EdgeStruct{}
	if err := sStruct.UpdateStructE(target); err != nil {
		t.Fatalf("UpdateStructE failed: %v", err)
	}

	// UpdateStructE error when encrypted field has corrupt ciphertext + cloneEncryptedMap non-nil pair
	sStruct.encrypted["encfield"] = &encryptedPair{key: []byte(key32), ciphertext: "badhex"}
	_ = sStruct.cloneForParse()
	if err := sStruct.UpdateStructE(target); err == nil {
		t.Fatal("expected UpdateStructE error on corrupt encrypted field")
	}

	// cloneFieldMetaMap nil input & unregistered GetMap nil clone check
	_ = cloneFieldMetaMap(nil)
	_ = sStruct.GetMap("unregistered")

	// ParseToE already-parsed guard & ParseTo --help / error exit
	sParsed := NewSettings()
	sParsed.Args = []string{"app"}
	sParsed.LookupEnv = func(string) (string, bool) { return "", false }
	_ = sParsed.ParseE()
	if err := sParsed.ParseToE(&EdgeStruct{}); err == nil {
		t.Fatal("expected ParseToE re-parse guard error")
	}

	sParseToHelp := NewSettings()
	sParseToHelp.ErrOutput = &bytes.Buffer{}
	sParseToHelp.Args = []string{"app", "--help"}
	sParseToHelp.ParseTo(&EdgeStruct{EncField: "ok"})

	recordedExit = 0
	sParseToFail := NewSettings()
	sParseToFail.ErrOutput = &bytes.Buffer{}
	sParseToFail.Args = []string{"app"}
	sParseToFail.LookupEnv = func(string) (string, bool) { return "", false }
	sParseToFail.ParseTo(&EdgeStruct{}) // EncField == "" -> fails validation and exits 1
	if recordedExit != 1 {
		t.Fatalf("expected ParseTo exit 1, got %d", recordedExit)
	}
}
