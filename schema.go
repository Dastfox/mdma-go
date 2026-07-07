package mdma

// Validates and applies defaults to a raw inputs map against @inputs declarations.

import (
	"fmt"
	"strings"
)

var scalarCheckers = map[string]func(any) bool{
	"string":  func(v any) bool { _, ok := v.(string); return ok },
	"boolean": func(v any) bool { _, ok := v.(bool); return ok },
	"number":  func(v any) bool { _, ok := v.(float64); return ok },
	"object":  func(v any) bool { _, ok := v.(map[string]any); return ok },
}

func validateInputs(decls []InputDecl, rawInputs map[string]any) (map[string]any, error) {
	result := make(map[string]any, len(decls))
	for _, decl := range decls {
		value, ok := rawInputs[decl.Name]
		if !ok {
			if decl.HasDefault {
				value = decl.Default
			} else {
				return nil, &MissingInputError{Name: decl.Name}
			}
		}
		if err := checkType(decl.Type, value); err != nil {
			return nil, err
		}
		result[decl.Name] = value
	}
	return result, nil
}

func checkType(typ string, value any) error {
	if strings.HasSuffix(typ, "[]") {
		scalar := strings.TrimSuffix(typ, "[]")
		list, ok := value.([]any)
		if !ok {
			return &TypeError{Expected: typ, Actual: typename(value)}
		}
		checker := scalarCheckers[scalar]
		for _, item := range list {
			if !checker(item) {
				return &TypeError{Expected: typ, Actual: fmt.Sprintf("%s[] containing %s", scalar, typename(item))}
			}
		}
		return nil
	}
	if !scalarCheckers[typ](value) {
		return &TypeError{Expected: typ, Actual: typename(value)}
	}
	return nil
}
