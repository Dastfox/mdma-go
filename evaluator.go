package mdma

// Scope model and expression evaluator.

import (
	"fmt"
	"strings"
)

// scope resolves variable names: innermost loop bindings first, then
// rendered blocks, then declared inputs.
type scope struct {
	blocks        map[string]any
	inputs        map[string]any
	allBlockNames map[string]bool
	layers        []map[string]any
}

func newScope(blocks, inputs map[string]any, allBlockNames map[string]bool) *scope {
	return &scope{blocks: blocks, inputs: inputs, allBlockNames: allBlockNames}
}

// child returns a new scope sharing blocks/inputs/allBlockNames but with one
// more binding layer appended; it never mutates the receiver.
func (s *scope) child(bindings map[string]any) *scope {
	layers := make([]map[string]any, len(s.layers)+1)
	copy(layers, s.layers)
	layers[len(s.layers)] = bindings
	return &scope{blocks: s.blocks, inputs: s.inputs, allBlockNames: s.allBlockNames, layers: layers}
}

func (s *scope) resolveRoot(name string) (any, error) {
	for i := len(s.layers) - 1; i >= 0; i-- {
		if v, ok := s.layers[i][name]; ok {
			return v, nil
		}
	}
	if v, ok := s.blocks[name]; ok {
		return v, nil
	}
	if s.allBlockNames[name] {
		return nil, ForwardBlockError(name)
	}
	if v, ok := s.inputs[name]; ok {
		return v, nil
	}
	return nil, UndefinedError(name)
}

func resolveVar(path []string, sc *scope) (any, error) {
	value, err := sc.resolveRoot(path[0])
	if err != nil {
		return nil, err
	}
	for _, key := range path[1:] {
		obj, ok := value.(map[string]any)
		if !ok {
			return nil, UndefinedError(strings.Join(path, "."))
		}
		value = obj[key] // missing key -> nil, matches Python's dict.get
	}
	return value, nil
}

func evaluate(expr Expr, sc *scope) (any, error) {
	switch e := expr.(type) {
	case Literal:
		return e.Value, nil
	case ArrayLiteral:
		items := make([]any, len(e.Items))
		for i, item := range e.Items {
			v, err := evaluate(item, sc)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return items, nil
	case Var:
		return resolveVar(e.Path, sc)
	case Not:
		v, err := evaluate(e.Operand, sc)
		if err != nil {
			return nil, err
		}
		return !truthy(v), nil
	case BinOp:
		return evalBinOp(e, sc)
	case FilterCall:
		target, err := evaluate(e.Target, sc)
		if err != nil {
			return nil, err
		}
		args := make([]any, len(e.Args))
		for i, a := range e.Args {
			v, err := evaluate(a, sc)
			if err != nil {
				return nil, err
			}
			args[i] = v
		}
		return applyFilter(e.Name, target, args)
	default:
		panic(fmt.Sprintf("mdma: unknown expression node %T", expr))
	}
}

func evalBinOp(e BinOp, sc *scope) (any, error) {
	switch e.Op {
	case "and":
		left, err := evaluate(e.Left, sc)
		if err != nil {
			return nil, err
		}
		if !truthy(left) {
			return left, nil
		}
		return evaluate(e.Right, sc)
	case "or":
		left, err := evaluate(e.Left, sc)
		if err != nil {
			return nil, err
		}
		if truthy(left) {
			return left, nil
		}
		return evaluate(e.Right, sc)
	default:
		left, err := evaluate(e.Left, sc)
		if err != nil {
			return nil, err
		}
		right, err := evaluate(e.Right, sc)
		if err != nil {
			return nil, err
		}
		return compare(e.Op, left, right)
	}
}

// compare implements ==, !=, >, >=, <, <=. Equality never fails (mismatched
// types simply compare unequal); ordering comparisons are only defined for
// number-number and string-string, and return a *TypeError instead of
// panicking for anything else -- Go has no polymorphic ordering operator,
// so unlike the Python/JS reference implementations (which respectively
// raise a raw TypeError or apply undefined-by-spec coercions here), this is
// always a catchable, well-defined error.
func compare(op string, left, right any) (any, error) {
	switch op {
	case "==":
		return valuesEqual(left, right), nil
	case "!=":
		return !valuesEqual(left, right), nil
	}
	switch l := left.(type) {
	case float64:
		r, ok := right.(float64)
		if !ok {
			return nil, &TypeError{Expected: "comparable operands", Actual: fmt.Sprintf("number and %s", typename(right))}
		}
		return compareOrdered(op, l, r)
	case string:
		r, ok := right.(string)
		if !ok {
			return nil, &TypeError{Expected: "comparable operands", Actual: fmt.Sprintf("string and %s", typename(right))}
		}
		return compareOrdered(op, l, r)
	default:
		return nil, &TypeError{Expected: "comparable operands", Actual: fmt.Sprintf("%s and %s", typename(left), typename(right))}
	}
}

type ordered interface{ float64 | string }

func compareOrdered[T ordered](op string, l, r T) (bool, error) {
	switch op {
	case ">":
		return l > r, nil
	case ">=":
		return l >= r, nil
	case "<":
		return l < r, nil
	case "<=":
		return l <= r, nil
	default:
		panic("mdma: unknown comparison operator " + op)
	}
}

func valuesEqual(a, b any) bool {
	switch av := a.(type) {
	case nil:
		return b == nil
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !valuesEqual(av[i], bv[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			bvv, ok := bv[k]
			if !ok || !valuesEqual(v, bvv) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
