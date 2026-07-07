package mdma

import (
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// typename maps a runtime value (in mdma's value model: nil, bool, float64,
// string, []any, or map[string]any) to the type name used in error messages.
func typename(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return "unknown"
	}
}

// truthy implements mdma's truthiness rules: falsy values are nil, false,
// 0, "", and empty arrays/objects; everything else is truthy.
func truthy(v any) bool {
	switch val := v.(type) {
	case nil:
		return false
	case bool:
		return val
	case float64:
		return val != 0
	case string:
		return val != ""
	case []any:
		return len(val) > 0
	case map[string]any:
		return len(val) > 0
	default:
		return true
	}
}

// formatNumber renders a number for display: whole-valued floats print
// without a decimal point (e.g. 5, not 5.0). Always uses fixed ('f')
// notation, never exponential, regardless of magnitude.
func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// toDisplayString renders a value for direct output inside a {{ }}
// interpolation. Objects can never be stringified directly.
func toDisplayString(v any) (string, error) {
	switch val := v.(type) {
	case nil:
		return "", nil
	case bool:
		if val {
			return "true", nil
		}
		return "false", nil
	case float64:
		return formatNumber(val), nil
	case string:
		return val, nil
	case []any:
		var b strings.Builder
		for _, item := range val {
			s, err := toDisplayString(item)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		}
		return b.String(), nil
	case map[string]any:
		return "", &TypeError{Expected: "string", Actual: "object"}
	default:
		return "", nil
	}
}

// trimStart/trimEnd strip Unicode whitespace, used for the `-` whitespace
// control markers (matching Python's str.strip()/JS's String.trim(), both
// of which strip more than just ASCII space/tab).
func trimStart(s string) string { return strings.TrimLeftFunc(s, unicode.IsSpace) }
func trimEnd(s string) string   { return strings.TrimRightFunc(s, unicode.IsSpace) }

// canonicalKey produces a deterministic structural-equality key for a
// value, used by the `unique` filter (equivalent to TS's JSON.stringify-based
// dedup, and to Python's deep `==`). Object keys are sorted for determinism.
func canonicalKey(v any) string {
	var b strings.Builder
	writeCanonicalKey(&b, v)
	return b.String()
}

func writeCanonicalKey(b *strings.Builder, v any) {
	switch val := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if val {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case float64:
		b.WriteString("n:")
		b.WriteString(strconv.FormatFloat(val, 'g', -1, 64))
	case string:
		b.WriteString("s:")
		b.WriteString(strconv.Quote(val))
	case []any:
		b.WriteByte('[')
		for i, item := range val {
			if i > 0 {
				b.WriteByte(',')
			}
			writeCanonicalKey(b, item)
		}
		b.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.Quote(k))
			b.WriteByte(':')
			writeCanonicalKey(b, val[k])
		}
		b.WriteByte('}')
	}
}
