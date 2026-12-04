package settingo

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// FuzzEncryptDecrypt mirrors redis-dict's property-based fuzzing tests:
// any arbitrary UTF-8/byte secret encrypted with a generated 32-byte key must round-trip cleanly.
func FuzzEncryptDecrypt(f *testing.F) {
	f.Add("super_secret")
	f.Add("")
	f.Add("p@ssw0rd! with spaces & unicode 🚀")

	key, err := GenerateKey(32)
	if err != nil {
		f.Fatalf("GenerateKey failed: %v", err)
	}

	f.Fuzz(func(t *testing.T, secret string) {
		payload, err := Encrypt([]byte(key), secret)
		if err != nil {
			t.Fatalf("Encrypt failed: %v", err)
		}
		got, err := Decrypt([]byte(key), payload)
		if err != nil {
			t.Fatalf("Decrypt failed: %v", err)
		}
		if got != secret {
			t.Fatalf("round-trip mismatch: got %q, want %q", got, secret)
		}
	})
}

// FuzzDictAndMapRoundTrip verifies flat dict and map-of-slices serialization/parsing invariants.
func FuzzDictAndMapRoundTrip(f *testing.F) {
	f.Add("alpha", "one", "beta", "two")
	f.Add("k1", "v1", "k2", "")

	invalidChars := ";:,="
	f.Fuzz(func(t *testing.T, k1, v1, k2, v2 string) {
		if k1 == "" || k2 == "" || k1 == k2 {
			return
		}
		for _, s := range []string{k1, v1, k2, v2} {
			if strings.ContainsAny(s, invalidChars) {
				return
			}
		}

		origDict := map[string]string{k1: v1, k2: v2}
		line := ParseDictToLine(origDict)
		parsedDict := ParseLineToDict(line)
		if !reflect.DeepEqual(parsedDict, origDict) {
			t.Fatalf("dict round-trip: got %v, want %v (line=%q)", parsedDict, origDict, line)
		}

		origMap := map[string][]string{k1: {v1}, k2: {v1, v2}}
		mapLine := ParseMapToLine(origMap)
		parsedMap := ParseLineToMap(mapLine)
		if !reflect.DeepEqual(parsedMap, origMap) {
			t.Fatalf("map round-trip: got %v, want %v (line=%q)", parsedMap, origMap, mapLine)
		}
	})
}

// FuzzBasicTypesEnvAndCLI verifies string, int, float64, and bool round-tripping across Env and CLI.
func FuzzBasicTypesEnvAndCLI(f *testing.F) {
	f.Add("hello", 42, 3.14159, true)
	f.Add("", -999, -0.000125, false)

	f.Fuzz(func(t *testing.T, strVal string, intVal int, floatVal float64, boolVal bool) {
		if math.IsNaN(floatVal) || math.IsInf(floatVal, 0) {
			return
		}

		s := NewSettings()
		s.LookupEnv = func(k string) (string, bool) {
			switch k {
			case "S":
				return strVal, true
			case "I":
				return strconv.Itoa(intVal), true
			}
			return "", false
		}
		s.Args = []string{
			"app",
			"-f=" + strconv.FormatFloat(floatVal, 'g', -1, 64),
			"-b=" + strconv.FormatBool(boolVal),
		}

		s.Set("S", "def", "str")
		s.SetInt("I", 0, "int")
		s.SetFloat("F", 0.0, "float")
		s.SetBool("B", !boolVal, "bool")

		if err := s.ParseE(); err != nil {
			t.Fatalf("ParseE failed: %v", err)
		}
		if s.Get("S") != strVal {
			t.Fatalf("str got %q, want %q", s.Get("S"), strVal)
		}
		if s.GetInt("I") != intVal {
			t.Fatalf("int got %d, want %d", s.GetInt("I"), intVal)
		}
		if s.GetFloat("F") != floatVal {
			t.Fatalf("float got %v, want %v", s.GetFloat("F"), floatVal)
		}
		if s.GetBool("B") != boolVal {
			t.Fatalf("bool got %v, want %v", s.GetBool("B"), boolVal)
		}
	})
}
