package settingo

import (
	"fmt"
	"sort"
	"strings"
)

// ITEM_DELIMITER is the default entry separator (`";"`) between map entries in
// serialized `map[string]string` and `map[string][]string` strings.
const ITEM_DELIMITER = ";"

// VAL_SEP is the default element separator (`","`) between slice values within a
// serialized `map[string][]string` entry.
const VAL_SEP = ","

// KEY_SEP is the default key-value separator (`":"`) between a key and its value(s)
// in serialized `map[string]string` and `map[string][]string` strings.
const KEY_SEP = ":"

// parseKeyValueWithSeps parses a single key-value string item using custom separators.
func parseKeyValueWithSeps(s, keySep, valSep string) (string, []string, bool) {
	items := strings.Split(s, keySep)
	if len(items) != 2 {
		return "", nil, true
	}
	values := strings.Split(items[1], valSep)
	return items[0], values, false
}

// parseKeyValue parses a single key-value string item using default separators.
func parseKeyValue(s string) (string, []string, bool) {
	return parseKeyValueWithSeps(s, KEY_SEP, VAL_SEP)
}

// ParseLineToMapWithSeps parses s into a `map[string][]string` using itemSep between
// entries, keySep between a key and its value list, and valSep between slice elements.
// Empty separator arguments fall back to [ITEM_DELIMITER], [KEY_SEP], and [VAL_SEP].
// Malformed entries that do not split into a single key-value pair are discarded.
func ParseLineToMapWithSeps(s, itemSep, keySep, valSep string) map[string][]string {
	if itemSep == "" {
		itemSep = ITEM_DELIMITER
	}
	if keySep == "" {
		keySep = KEY_SEP
	}
	if valSep == "" {
		valSep = VAL_SEP
	}
	parsed := make(map[string][]string)
	if s == "" {
		return parsed
	}
	items := strings.Split(s, itemSep)
	for _, item := range items {
		key, values, err := parseKeyValueWithSeps(item, keySep, valSep)
		if err {
			fmt.Println("Settingo: Unable to parse line, discarded:", item)
			continue
		}
		parsed[key] = values
	}
	return parsed
}

// ParseLineToMap parses s into a `map[string][]string` using the default delimiters
// [ITEM_DELIMITER] (`";"`), [KEY_SEP] (`":"`), and [VAL_SEP] (`","`), such as
// `"Accept:application/json,text/plain;Cache-Control:no-cache"`.
func ParseLineToMap(s string) map[string][]string {
	if s == "" {
		fmt.Println("Settingo: Unable to parse line, discarded:", s)
		return make(map[string][]string)
	}
	return ParseLineToMapWithSeps(s, ITEM_DELIMITER, KEY_SEP, VAL_SEP)
}

// ParseMapToLineWithSeps formats m into a deterministic key-sorted string using
// itemSep, keySep, and valSep (falling back to [ITEM_DELIMITER], [KEY_SEP], and [VAL_SEP]
// when empty).
func ParseMapToLineWithSeps(m map[string][]string, itemSep, keySep, valSep string) string {
	if itemSep == "" {
		itemSep = ITEM_DELIMITER
	}
	if keySep == "" {
		keySep = KEY_SEP
	}
	if valSep == "" {
		valSep = VAL_SEP
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	items := make([]string, 0, len(keys))
	for _, k := range keys {
		items = append(items, fmt.Sprintf("%s%s%s", k, keySep, strings.Join(m[k], valSep)))
	}
	return strings.Join(items, itemSep)
}

// ParseMapToLine formats m into a deterministic key-sorted string using the default
// delimiters [ITEM_DELIMITER] (`";"`), [KEY_SEP] (`":"`), and [VAL_SEP] (`","`).
func ParseMapToLine(m map[string][]string) string {
	return ParseMapToLineWithSeps(m, ITEM_DELIMITER, KEY_SEP, VAL_SEP)
}

// ParseLineToDictWithSeps parses s into a flat `map[string]string` using itemSep
// between entries and keySep between each key and value (falling back to
// [ITEM_DELIMITER] and [KEY_SEP] when empty). Malformed entries are discarded.
func ParseLineToDictWithSeps(s, itemSep, keySep string) map[string]string {
	if itemSep == "" {
		itemSep = ITEM_DELIMITER
	}
	if keySep == "" {
		keySep = KEY_SEP
	}
	parsed := make(map[string]string)
	if s == "" {
		return parsed
	}
	items := strings.Split(s, itemSep)
	for _, item := range items {
		parts := strings.Split(item, keySep)
		if len(parts) != 2 {
			fmt.Println("Settingo: Unable to parse line, discarded:", item)
			continue
		}
		parsed[parts[0]] = parts[1]
	}
	return parsed
}

// ParseLineToDict parses s into a flat `map[string]string` using the default
// delimiters [ITEM_DELIMITER] (`";"`) and [KEY_SEP] (`":"`), such as `"env:prod;tier:api"`.
func ParseLineToDict(s string) map[string]string {
	return ParseLineToDictWithSeps(s, ITEM_DELIMITER, KEY_SEP)
}

// ParseDictToLineWithSeps formats a flat `map[string]string` into a deterministic
// key-sorted string using itemSep and keySep (falling back to [ITEM_DELIMITER] and
// [KEY_SEP] when empty).
func ParseDictToLineWithSeps(m map[string]string, itemSep, keySep string) string {
	if itemSep == "" {
		itemSep = ITEM_DELIMITER
	}
	if keySep == "" {
		keySep = KEY_SEP
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	items := make([]string, 0, len(keys))
	for _, k := range keys {
		items = append(items, fmt.Sprintf("%s%s%s", k, keySep, m[k]))
	}
	return strings.Join(items, itemSep)
}

// ParseDictToLine formats a flat `map[string]string` into a deterministic key-sorted
// string using the default delimiters [ITEM_DELIMITER] (`";"`) and [KEY_SEP] (`":"`).
func ParseDictToLine(m map[string]string) string {
	return ParseDictToLineWithSeps(m, ITEM_DELIMITER, KEY_SEP)
}

// FlattenMapStrSlice extracts all distinct string elements across every value slice
// in ss and returns a deduplicated slice of unique strings.
func FlattenMapStrSlice(ss map[string][]string) []string {
	uniqItems := make(map[string]bool)
	for _, values := range ss {
		for _, val := range values {
			uniqItems[val] = true
		}
	}
	items := []string{}
	for item := range uniqItems {
		items = append(items, item)
	}
	return items
}
