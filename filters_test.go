package mdma_test

import (
	"errors"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func TestLengthStringAndArray(t *testing.T) {
	if got := renderExpr(t, `"hello" | length`, ""); got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
	src := "@inputs\ntags: string[] = []\n<out>\n{{ tags | length }}\n"
	if got := mustRenderString(t, src, map[string]any{"tags": []any{"a", "b", "c"}}, "out"); got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestLowerUpperTrim(t *testing.T) {
	if got := renderExpr(t, `"HeLLo" | lower`, ""); got != "hello" {
		t.Fatalf("got %q", got)
	}
	if got := renderExpr(t, `"HeLLo" | upper`, ""); got != "HELLO" {
		t.Fatalf("got %q", got)
	}
	if got := renderExpr(t, `"  hi  " | trim`, ""); got != "hi" {
		t.Fatalf("got %q", got)
	}
}

func TestJoinDefaultAndCustomSeparator(t *testing.T) {
	src := `@inputs` + "\n" + `tags: string[] = []` + "\n" + `<out>` + "\n" + `{{ tags | join(", ") }}` + "\n"
	if got := mustRenderString(t, src, map[string]any{"tags": []any{"a", "b"}}, "out"); got != "a, b" {
		t.Fatalf("got %q", got)
	}
	src2 := "@inputs\ntags: string[] = []\n<out>\n{{ tags | join }}\n"
	if got := mustRenderString(t, src2, map[string]any{"tags": []any{"a", "b"}}, "out"); got != "ab" {
		t.Fatalf("got %q", got)
	}
}

func TestFirstLastOnEmptyArrayReturnsNothing(t *testing.T) {
	src := `@inputs` + "\n" + `tags: string[] = []` + "\n" + `<out>` + "\n" + `{{ tags | first | default("none") }}` + "\n"
	if got := mustRenderString(t, src, map[string]any{"tags": []any{}}, "out"); got != "none" {
		t.Fatalf("got %q", got)
	}
	src2 := `@inputs` + "\n" + `tags: string[] = []` + "\n" + `<out>` + "\n" + `{{ tags | last | default("none") }}` + "\n"
	if got := mustRenderString(t, src2, map[string]any{"tags": []any{}}, "out"); got != "none" {
		t.Fatalf("got %q", got)
	}
}

func TestFirstLastNonempty(t *testing.T) {
	src := "@inputs\ntags: string[] = []\n<out>\n{{ tags | first }}-{{ tags | last }}\n"
	if got := mustRenderString(t, src, map[string]any{"tags": []any{"a", "b", "c"}}, "out"); got != "a-c" {
		t.Fatalf("got %q", got)
	}
}

func TestDefaultOnMissingObjectProperty(t *testing.T) {
	src := `@inputs` + "\n" + `item: object` + "\n" + `<out>` + "\n" + `{{ item.description | default("N/A") }}` + "\n"
	if got := mustRenderString(t, src, map[string]any{"item": map[string]any{}}, "out"); got != "N/A" {
		t.Fatalf("got %q", got)
	}
	if got := mustRenderString(t, src, map[string]any{"item": map[string]any{"description": "hi"}}, "out"); got != "hi" {
		t.Fatalf("got %q", got)
	}
}

func TestDefaultOnEmptyArrayLiteral(t *testing.T) {
	src := "@inputs\ntags: string[] = []\n<out>\n{{ tags | default([]) | length }}\n"
	if got := mustRenderString(t, src, map[string]any{"tags": []any{}}, "out"); got != "0" {
		t.Fatalf("got %q", got)
	}
}

func TestReverseStringAndArray(t *testing.T) {
	if got := renderExpr(t, `"abc" | reverse`, ""); got != "cba" {
		t.Fatalf("got %q", got)
	}
	src := `@inputs` + "\n" + `tags: string[] = []` + "\n" + `<out>` + "\n" + `{{ tags | reverse | join(",") }}` + "\n"
	if got := mustRenderString(t, src, map[string]any{"tags": []any{"a", "b", "c"}}, "out"); got != "c,b,a" {
		t.Fatalf("got %q", got)
	}
}

func TestSortAndUnique(t *testing.T) {
	src := `@inputs` + "\n" + `tags: string[] = []` + "\n" + `<out>` + "\n" + `{{ tags | sort | unique | join(", ") }}` + "\n"
	got := mustRenderString(t, src, map[string]any{"tags": []any{"beta", "api", "beta", "stable"}}, "out")
	if want := "api, beta, stable"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestChainedFilters(t *testing.T) {
	src := "@inputs\nname: string\n<out>\n{{ name | lower | trim }}\n"
	if got := mustRenderString(t, src, map[string]any{"name": "  ACME  "}, "out"); got != "acme" {
		t.Fatalf("got %q", got)
	}
}

func TestFilterTypeErrors(t *testing.T) {
	cases := []struct {
		expr       string
		filterName string
	}{
		{"123 | length", "length"},
		{"123 | lower", "lower"},
		{"123 | upper", "upper"},
		{"123 | trim", "trim"},
		{`"x" | join(",")`, "join"},
		{`"x" | first`, "first"},
		{`"x" | last`, "last"},
		{`"x" | sort`, "sort"},
		{`"x" | unique`, "unique"},
	}
	for _, c := range cases {
		t.Run(c.filterName, func(t *testing.T) {
			source := "@inputs\n<out>\n{{ " + c.expr + " }}\n"
			_, err := mdma.Render(source, nil)
			if err == nil {
				t.Fatalf("expected FilterError, got nil")
			}
			var ferr *mdma.FilterError
			if !errors.As(err, &ferr) {
				t.Fatalf("expected *mdma.FilterError, got %T (%v)", err, err)
			}
			if ferr.FilterName != c.filterName {
				t.Fatalf("filterName = %q, want %q", ferr.FilterName, c.filterName)
			}
		})
	}

	// reverse accepts strings too -- should NOT raise.
	renderExpr(t, `"x" | reverse`, "")
}

func TestUnknownFilterRaisesSyntaxError(t *testing.T) {
	source := "@inputs\n<out>\n{{ \"x\" | notafilter }}\n"
	_, err := mdma.Render(source, nil)
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}
