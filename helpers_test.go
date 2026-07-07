package mdma_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func examplesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "tests", "examples")
}

func readExample(t testing.TB, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(examplesDir(), name))
	if err != nil {
		t.Fatalf("reading example %s: %v", name, err)
	}
	return string(data)
}

// renderExpr builds a minimal one-block template to test a bare expression,
// mirroring python/tests/test_filters.py's _render_expr helper.
func renderExpr(t testing.TB, expr string, extraInputDecls string) string {
	t.Helper()
	source := "@inputs\n" + extraInputDecls + "<out>\n{{ " + expr + " }}\n"
	return mustRenderString(t, source, nil, "out")
}

func mustRender(t testing.TB, source string, inputs map[string]any) *mdma.RenderResult {
	t.Helper()
	result, err := mdma.Render(source, inputs)
	if err != nil {
		t.Fatalf("Render(%q): unexpected error: %v", source, err)
	}
	return result
}

func mustRenderString(t testing.TB, source string, inputs map[string]any, block string) string {
	t.Helper()
	result := mustRender(t, source, inputs)
	v, ok := result.Get(block)
	if !ok {
		t.Fatalf("Render result missing block %q", block)
	}
	s, ok := v.(string)
	if !ok {
		t.Fatalf("block %q: expected string, got %T (%v)", block, v, v)
	}
	return s
}

func mustRenderList(t testing.TB, source string, inputs map[string]any, block string) []string {
	t.Helper()
	result := mustRender(t, source, inputs)
	v, ok := result.Get(block)
	if !ok {
		t.Fatalf("Render result missing block %q", block)
	}
	if v == nil {
		return nil
	}
	list, ok := v.([]string)
	if !ok {
		t.Fatalf("block %q: expected []string, got %T (%v)", block, v, v)
	}
	return list
}

func mustRenderNamed(t testing.TB, source string, inputs map[string]any, block string) *mdma.OrderedMap {
	t.Helper()
	result := mustRender(t, source, inputs)
	v, ok := result.Get(block)
	if !ok {
		t.Fatalf("Render result missing block %q", block)
	}
	named, ok := v.(*mdma.OrderedMap)
	if !ok {
		t.Fatalf("block %q: expected *mdma.OrderedMap, got %T (%v)", block, v, v)
	}
	return named
}
