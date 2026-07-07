package mdma

// Built-in filters, per spec.md section 6 and docs/filters.md.

import (
	"fmt"
	"sort"
	"strings"
)

func applyFilter(name string, value any, args []any) (any, error) {
	switch name {
	case "length":
		return filterLength(value)
	case "lower":
		return filterLower(value)
	case "upper":
		return filterUpper(value)
	case "trim":
		return filterTrim(value)
	case "join":
		return filterJoin(value, args)
	case "first":
		return filterFirst(value)
	case "last":
		return filterLast(value)
	case "default":
		return filterDefault(value, args), nil
	case "reverse":
		return filterReverse(value)
	case "sort":
		return filterSort(value)
	case "unique":
		return filterUnique(value)
	default:
		return nil, newSyntaxError("Unknown filter: '%s'", name)
	}
}

func filterLength(value any) (any, error) {
	switch v := value.(type) {
	case string:
		return float64(len([]rune(v))), nil
	case []any:
		return float64(len(v)), nil
	}
	return nil, &FilterError{"length", "string or array"}
}

func filterLower(value any) (any, error) {
	s, ok := value.(string)
	if !ok {
		return nil, &FilterError{"lower", "string"}
	}
	return strings.ToLower(s), nil
}

func filterUpper(value any) (any, error) {
	s, ok := value.(string)
	if !ok {
		return nil, &FilterError{"upper", "string"}
	}
	return strings.ToUpper(s), nil
}

func filterTrim(value any) (any, error) {
	s, ok := value.(string)
	if !ok {
		return nil, &FilterError{"trim", "string"}
	}
	return strings.TrimSpace(s), nil
}

func filterJoin(value any, args []any) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, &FilterError{"join", "array"}
	}
	sep := ""
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			sep = s
		}
	}
	parts := make([]string, len(list))
	for i, item := range list {
		s, err := toDisplayString(item)
		if err != nil {
			return nil, err
		}
		parts[i] = s
	}
	return strings.Join(parts, sep), nil
}

func filterFirst(value any) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, &FilterError{"first", "array"}
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}

func filterLast(value any) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, &FilterError{"last", "array"}
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[len(list)-1], nil
}

func filterDefault(value any, args []any) any {
	if truthy(value) {
		return value
	}
	if len(args) > 0 {
		return args[0]
	}
	return nil
}

func filterReverse(value any) (any, error) {
	switch v := value.(type) {
	case string:
		runes := []rune(v)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		return string(runes), nil
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[len(v)-1-i] = item
		}
		return out, nil
	}
	return nil, &FilterError{"reverse", "array or string"}
}

func filterSort(value any) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, &FilterError{"sort", "array"}
	}
	out := make([]any, len(list))
	copy(out, list)
	var sortErr error
	sort.SliceStable(out, func(i, j int) bool {
		if sortErr != nil {
			return false
		}
		less, err := lessForSort(out[i], out[j])
		if err != nil {
			sortErr = err
			return false
		}
		return less
	})
	if sortErr != nil {
		return nil, sortErr
	}
	return out, nil
}

func lessForSort(a, b any) (bool, error) {
	switch av := a.(type) {
	case float64:
		bv, ok := b.(float64)
		if !ok {
			return false, &TypeError{Expected: "comparable operands", Actual: fmt.Sprintf("number and %s", typename(b))}
		}
		return av < bv, nil
	case string:
		bv, ok := b.(string)
		if !ok {
			return false, &TypeError{Expected: "comparable operands", Actual: fmt.Sprintf("string and %s", typename(b))}
		}
		return av < bv, nil
	default:
		return false, &TypeError{Expected: "comparable operands", Actual: fmt.Sprintf("%s and %s", typename(a), typename(b))}
	}
}

func filterUnique(value any) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, &FilterError{"unique", "array"}
	}
	seenKeys := make(map[string]bool, len(list))
	out := make([]any, 0, len(list))
	for _, item := range list {
		key := canonicalKey(item)
		if !seenKeys[key] {
			seenKeys[key] = true
			out = append(out, item)
		}
	}
	return out, nil
}
