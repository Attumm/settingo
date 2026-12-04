package settingo

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
)

func cloneSlice(in []string) []string {
	return slices.Clone(in)
}

func cloneDict(in map[string]string) map[string]string {
	return maps.Clone(in)
}

func cloneMapOfSlices(in map[string][]string) map[string][]string {
	if in == nil {
		return nil
	}
	out := make(map[string][]string, len(in))
	for k, v := range in {
		out[k] = slices.Clone(v)
	}
	return out
}

func cloneVarMap(in map[string]map[string][]string) map[string]map[string][]string {
	out := make(map[string]map[string][]string, len(in))
	for k, v := range in {
		out[k] = cloneMapOfSlices(v)
	}
	return out
}

func cloneMapOfDicts(in map[string]map[string]string) map[string]map[string]string {
	out := make(map[string]map[string]string, len(in))
	for k, v := range in {
		out[k] = maps.Clone(v)
	}
	return out
}

func cloneFieldMetaMap(in map[string]*fieldMeta) map[string]*fieldMeta {
	if in == nil {
		return make(map[string]*fieldMeta)
	}
	out := make(map[string]*fieldMeta, len(in))
	for k, m := range in {
		if m != nil {
			cp := *m
			cp.shouldIf = slices.Clone(m.shouldIf)
			cp.options = slices.Clone(m.options)
			out[k] = &cp
		}
	}
	return out
}

func cloneEncryptedMap(in map[string]*encryptedPair) map[string]*encryptedPair {
	out := make(map[string]*encryptedPair, len(in))
	for k, pair := range in {
		if pair == nil {
			out[k] = nil
			continue
		}
		out[k] = &encryptedPair{
			key:        slices.Clone(pair.key),
			ciphertext: pair.ciphertext,
		}
	}
	return out
}

func collectSortedErrors(errMap map[string]error) []error {
	if len(errMap) == 0 {
		return nil
	}
	keys := make([]string, 0, len(errMap))
	for k := range errMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	errs := make([]error, 0, len(keys))
	for _, k := range keys {
		errs = append(errs, errMap[k])
	}
	return errs
}

func (s *Settings) precheck() error {
	if s.parsed {
		return errors.New("there is a saying... if you're parsed you can't be parsed again")
	}
	var errs []error
	errs = append(errs, s.structErrs...)
	errs = append(errs, collectSortedErrors(s.defaultParseErrs)...)
	return errors.Join(errs...)
}

func (s *Settings) cloneForParse() *Settings {
	s.ensureInit()
	cp := *s
	cp.msg = maps.Clone(s.msg)
	cp.VarString = maps.Clone(s.VarString)
	cp.VarInt = maps.Clone(s.VarInt)
	cp.VarFloat = maps.Clone(s.VarFloat)
	cp.VarDuration = maps.Clone(s.VarDuration)
	cp.VarBool = maps.Clone(s.VarBool)
	cp.VarMap = cloneVarMap(s.VarMap)
	cp.VarMapSeps = maps.Clone(s.VarMapSeps)
	cp.VarDict = cloneMapOfDicts(s.VarDict)
	cp.VarDictSeps = maps.Clone(s.VarDictSeps)
	cp.VarSlice = cloneMapOfSlices(s.VarSlice)
	cp.VarSliceSep = maps.Clone(s.VarSliceSep)
	cp.Parsers = maps.Clone(s.Parsers)
	cp.ParsersInt = maps.Clone(s.ParsersInt)
	cp.ParsersFloat = maps.Clone(s.ParsersFloat)
	cp.ParsersDuration = maps.Clone(s.ParsersDuration)
	cp.meta = cloneFieldMetaMap(s.meta)
	cp.encrypted = cloneEncryptedMap(s.encrypted)
	cp.encryptedDefs = maps.Clone(s.encryptedDefs)
	cp.defaultParseErrs = maps.Clone(s.defaultParseErrs)
	cp.structErrs = slices.Clone(s.structErrs)
	cp.explicitlySet = make(map[string]bool)
	cp.envSet = make(map[string]bool)
	cp.cliSet = make(map[string]bool)
	cp.envParseErrs = make(map[string]error)
	return &cp
}

func requireStructPtr(cfg interface{}) (reflect.Value, error) {
	if cfg == nil {
		return reflect.Value{}, errors.New("target must be a non-nil pointer to a struct, got nil")
	}
	val := reflect.ValueOf(cfg)
	if val.Kind() != reflect.Pointer || val.IsNil() {
		return reflect.Value{}, fmt.Errorf("target must be a non-nil pointer to a struct, got %T", cfg)
	}
	elem := val.Elem()
	if elem.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("target must be a non-nil pointer to a struct, got %T", cfg)
	}
	return elem, nil
}

func derefStructOrPtr(cfg interface{}) (reflect.Value, error) {
	if cfg == nil {
		return reflect.Value{}, errors.New("configuration must be a struct or non-nil pointer to a struct, got nil")
	}
	val := reflect.ValueOf(cfg)
	if val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return reflect.Value{}, fmt.Errorf("configuration must be a struct or non-nil pointer to a struct, got nil %T", cfg)
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("configuration must be a struct or non-nil pointer to a struct, got %T", cfg)
	}
	return val, nil
}

func isSupportedMapType(t reflect.Type) bool {
	if t.Key().Kind() != reflect.String {
		return false
	}
	elem := t.Elem()
	if elem.Kind() == reflect.String {
		return true
	}
	return elem.Kind() == reflect.Slice && elem.Elem().Kind() == reflect.String
}

func isSupportedStructFieldType(t reflect.Type) bool {
	if t == durationType {
		return true
	}
	switch t.Kind() {
	case reflect.String, reflect.Int, reflect.Float32, reflect.Float64, reflect.Bool:
		return true
	case reflect.Slice:
		return t.Elem().Kind() == reflect.String
	case reflect.Map:
		return isSupportedMapType(t)
	default:
		return false
	}
}

func formatFieldRef(structType reflect.Type, fieldName string) string {
	if structType.Name() == "" {
		return fieldName
	}
	return structType.Name() + "." + fieldName
}

func precheckStructFields(typ reflect.Type) error {
	var errs []error
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() || field.Tag.Get("settingo") == "-" {
			continue
		}
		if !isSupportedStructFieldType(field.Type) {
			errs = append(errs, fmt.Errorf("unsupported configuration field: %s (%s)",
				formatFieldRef(typ, field.Name), field.Type))
		}
	}
	return errors.Join(errs...)
}

func reflectStringAs(s string, typ reflect.Type) reflect.Value {
	v := reflect.New(typ).Elem()
	v.SetString(s)
	return v
}
