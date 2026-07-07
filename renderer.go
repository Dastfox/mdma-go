package mdma

// Renders a parsed .mdma template against an inputs map into a named output result.

import (
	"fmt"
	"os"
	"strings"
)

// RenderedValue is the rendered output of a single block: a string (plain
// block), a []string (`multiple` block), or an *OrderedMap (`multiple`
// block that also declares `name`).
type RenderedValue = any

// OrderedMap is a string-keyed, insertion-ordered map. Go maps have no
// defined iteration order, but a `multiple`+`name` block's computed order is
// semantically part of the render result, so it's tracked explicitly here.
type OrderedMap struct {
	keys   []string
	values map[string]string
}

func newOrderedMap() *OrderedMap {
	return &OrderedMap{values: make(map[string]string)}
}

// Set adds or overwrites key with value, appending key to the iteration
// order only the first time it's set.
func (m *OrderedMap) Set(key, value string) {
	if _, exists := m.values[key]; !exists {
		m.keys = append(m.keys, key)
	}
	m.values[key] = value
}

// Get returns the value for key and whether it was present.
func (m *OrderedMap) Get(key string) (string, bool) {
	v, ok := m.values[key]
	return v, ok
}

// Has reports whether key has been set.
func (m *OrderedMap) Has(key string) bool {
	_, ok := m.values[key]
	return ok
}

// Keys returns the keys in insertion order.
func (m *OrderedMap) Keys() []string {
	return append([]string(nil), m.keys...)
}

// Len returns the number of entries.
func (m *OrderedMap) Len() int { return len(m.keys) }

// RenderResult is the output of Render/RenderTemplate/RenderFile: each
// block's name mapped to its rendered value, preserving file declaration
// order (Go maps have no iteration order, but WriteOutput's default -- write
// every block -- relies on that order, matching Python dict / JS object
// insertion-order behavior).
type RenderResult struct {
	names  []string
	values map[string]RenderedValue
}

func newRenderResult() *RenderResult {
	return &RenderResult{values: make(map[string]RenderedValue)}
}

func (r *RenderResult) set(name string, value RenderedValue) {
	if _, exists := r.values[name]; !exists {
		r.names = append(r.names, name)
	}
	r.values[name] = value
}

// Get returns the rendered value for a block name.
func (r *RenderResult) Get(name string) (RenderedValue, bool) {
	v, ok := r.values[name]
	return v, ok
}

// Names returns all block names in file declaration order.
func (r *RenderResult) Names() []string {
	return append([]string(nil), r.names...)
}

// renderedValueToAny converts a RenderedValue into mdma's generic value
// model (nil/bool/float64/string/[]any/map[string]any) so a rendered block
// can be referenced from a later block's expressions. Order doesn't matter
// for that purpose -- only Names()/WriteOutput need it.
func renderedValueToAny(v RenderedValue) any {
	switch val := v.(type) {
	case []string:
		out := make([]any, len(val))
		for i, s := range val {
			out[i] = s
		}
		return out
	case *OrderedMap:
		out := make(map[string]any, val.Len())
		for _, k := range val.Keys() {
			s, _ := val.Get(k)
			out[k] = s
		}
		return out
	default:
		return val
	}
}

// Render parses and renders an .mdma source string against an inputs map.
//
// Returns a *RenderResult mapping each block name to its rendered value. A
// `multiple` block renders to a []string, or -- if it also declares `name`
// -- to an *OrderedMap keyed by each item's computed name.
func Render(source string, inputs map[string]any) (*RenderResult, error) {
	tmpl, err := ParseFile(source)
	if err != nil {
		return nil, err
	}
	return RenderTemplate(tmpl, inputs)
}

// RenderTemplate renders an already-parsed template (from ParseFile) against
// an inputs map. Same semantics as Render, minus the parse -- parse once,
// render many times.
func RenderTemplate(tmpl *ParsedTemplate, inputs map[string]any) (*RenderResult, error) {
	resolvedInputs, err := validateInputs(tmpl.Inputs, inputs)
	if err != nil {
		return nil, err
	}
	allBlockNames := make(map[string]bool, len(tmpl.Blocks))
	for _, b := range tmpl.Blocks {
		allBlockNames[b.Name] = true
	}

	result := newRenderResult()
	blocksScope := make(map[string]any, len(tmpl.Blocks))

	for _, block := range tmpl.Blocks {
		scopeBase := newScope(blocksScope, resolvedInputs, allBlockNames)
		if block.MultipleVar != "" {
			itemsAny := resolvedInputs[block.MultipleSource]
			items, _ := itemsAny.([]any) // nil/missing source -> treated as empty

			if block.NameExpr != nil {
				named := newOrderedMap()
				for _, item := range items {
					itemScope := scopeBase.child(map[string]any{block.MultipleVar: item})
					nameVal, err := evaluate(block.NameExpr, itemScope)
					if err != nil {
						return nil, err
					}
					computedName, err := stringifyName(nameVal)
					if err != nil {
						return nil, err
					}
					if named.Has(computedName) {
						return nil, &DuplicateNameError{ComputedName: computedName, BlockName: block.Name}
					}
					rendered, err := renderNodes(block.Body, itemScope)
					if err != nil {
						return nil, err
					}
					named.Set(computedName, rendered)
				}
				result.set(block.Name, named)
				blocksScope[block.Name] = renderedValueToAny(named)
			} else {
				var list []string
				for _, item := range items {
					itemScope := scopeBase.child(map[string]any{block.MultipleVar: item})
					rendered, err := renderNodes(block.Body, itemScope)
					if err != nil {
						return nil, err
					}
					list = append(list, rendered)
				}
				result.set(block.Name, list)
				blocksScope[block.Name] = renderedValueToAny(list)
			}
		} else {
			rendered, err := renderNodes(block.Body, scopeBase)
			if err != nil {
				return nil, err
			}
			result.set(block.Name, rendered)
			blocksScope[block.Name] = rendered
		}
	}
	return result, nil
}

// RenderFile reads path as UTF-8 and renders it. Equivalent to
// Render(string(contents), inputs).
func RenderFile(path string, inputs map[string]any) (*RenderResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Render(string(data), inputs)
}

func stringifyName(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case float64:
		return formatNumber(v), nil
	default:
		return "", &TypeError{Expected: "string or number", Actual: typename(value)}
	}
}

func renderNodes(nodes []Node, sc *scope) (string, error) {
	var b strings.Builder
	for _, node := range nodes {
		s, err := renderNode(node, sc)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

func renderNode(node Node, sc *scope) (string, error) {
	switch n := node.(type) {
	case TextNode:
		return n.Text, nil
	case ExprNode:
		v, err := evaluate(n.Expr, sc)
		if err != nil {
			return "", err
		}
		return toDisplayString(v)
	case IfNode:
		for _, branch := range n.Branches {
			if branch.Condition == nil {
				return renderNodes(branch.Body, sc)
			}
			v, err := evaluate(branch.Condition, sc)
			if err != nil {
				return "", err
			}
			if truthy(v) {
				return renderNodes(branch.Body, sc)
			}
		}
		return "", nil
	case ForNode:
		iterableVal, err := evaluate(n.Iterable, sc)
		if err != nil {
			return "", err
		}
		var iterable []any
		if iterableVal != nil {
			list, ok := iterableVal.([]any)
			if !ok {
				return "", &TypeError{Expected: "array", Actual: typename(iterableVal)}
			}
			iterable = list
		}
		total := len(iterable)
		var b strings.Builder
		for index, item := range iterable {
			loopInfo := map[string]any{
				"index":  float64(index + 1),
				"index0": float64(index),
				"first":  index == 0,
				"last":   index == total-1,
				"length": float64(total),
			}
			childScope := sc.child(map[string]any{n.VarName: item, "loop": loopInfo})
			s, err := renderNodes(n.Body, childScope)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		}
		return b.String(), nil
	default:
		panic(fmt.Sprintf("mdma: unknown template node %T", node))
	}
}
