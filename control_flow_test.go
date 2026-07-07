package mdma_test

import (
	"errors"
	"strings"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func TestIfElifElse(t *testing.T) {
	src := "@inputs\n" +
		"n: number\n" +
		"<out>\n" +
		"{% if n > 10 %}big{% elif n > 0 %}small{% else %}non-positive{% endif %}\n"
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"n": 20.0}, "out")); got != "big" {
		t.Fatalf("got %q", got)
	}
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"n": 5.0}, "out")); got != "small" {
		t.Fatalf("got %q", got)
	}
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"n": -1.0}, "out")); got != "non-positive" {
		t.Fatalf("got %q", got)
	}
}

func TestLogicalOperators(t *testing.T) {
	src := "@inputs\n" +
		"a: boolean = false\n" +
		"b: boolean = false\n" +
		"<out>\n" +
		"{% if a and b %}both{% elif a or b %}one{% else %}neither{% endif %}\n"
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"a": true, "b": true}, "out")); got != "both" {
		t.Fatalf("got %q", got)
	}
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"a": true, "b": false}, "out")); got != "one" {
		t.Fatalf("got %q", got)
	}
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"a": false, "b": false}, "out")); got != "neither" {
		t.Fatalf("got %q", got)
	}
}

func TestNotOperator(t *testing.T) {
	src := "@inputs\nflag: boolean = false\n<out>\n{% if not flag %}yes{% else %}no{% endif %}\n"
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"flag": false}, "out")); got != "yes" {
		t.Fatalf("got %q", got)
	}
	if got := strings.TrimSpace(mustRenderString(t, src, map[string]any{"flag": true}, "out")); got != "no" {
		t.Fatalf("got %q", got)
	}
}

func TestNestedIfAndFor(t *testing.T) {
	src := "@inputs\n" +
		"items: string[] = []\n" +
		"<out>\n" +
		"{% for item in items -%}\n" +
		"{% if loop.first %}[{% endif %}{{ item }}{% if not loop.last %}, {% endif %}" +
		"{% if loop.last %}]{% endif %}\n" +
		"{%- endfor %}"
	got := mustRenderString(t, src, map[string]any{"items": []any{"a", "b", "c"}}, "out")
	if got != "[a, b, c]" {
		t.Fatalf("got %q", got)
	}
}

func TestLoopVariables(t *testing.T) {
	src := "@inputs\n" +
		"items: string[] = []\n" +
		"<out>\n" +
		"{% for item in items -%}\n" +
		"{{ loop.index }}:{{ loop.index0 }}:{{ loop.length }} " +
		"{% endfor %}"
	got := mustRenderString(t, src, map[string]any{"items": []any{"x", "y"}}, "out")
	if got != "1:0:2 2:1:2 " {
		t.Fatalf("got %q", got)
	}
}

func TestWhitespaceControlMatchesSpec53Example(t *testing.T) {
	src := "@inputs\n" +
		"breaking: boolean = false\n" +
		"<out>\n" +
		"before\n" +
		"{%- if breaking %}\n" +
		"\n" +
		"> **Breaking changes included in this release.**\n" +
		"{%- endif %}\n" +
		"after"
	withBreaking := mustRenderString(t, src, map[string]any{"breaking": true}, "out")
	withoutBreaking := mustRenderString(t, src, map[string]any{"breaking": false}, "out")
	if want := "before\n\n> **Breaking changes included in this release.**\nafter"; withBreaking != want {
		t.Fatalf("got %q, want %q", withBreaking, want)
	}
	if want := "before\nafter"; withoutBreaking != want {
		t.Fatalf("got %q, want %q", withoutBreaking, want)
	}
}

func TestMultipleModifierProducesArray(t *testing.T) {
	src := "@inputs\n" +
		"releases: object[] = []\n" +
		"<entry\n" +
		"multiple: r in releases\n" +
		">\n" +
		"{{ r.version }}\n"
	got := mustRenderList(t, src, map[string]any{"releases": []any{
		map[string]any{"version": "1.0"},
		map[string]any{"version": "2.0"},
	}}, "entry")
	want := []string{"1.0", "2.0"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMultipleModifierEmptyArray(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<entry\nmultiple: r in releases\n>\n{{ r.version }}\n"
	got := mustRenderList(t, src, map[string]any{"releases": []any{}}, "entry")
	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}

func TestMultipleModifierWithOpenAngleAloneAndNameOnNextLine(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<\nentry\nmultiple: r in releases\n>\n{{ r.version }}\n"
	got := mustRenderList(t, src, map[string]any{"releases": []any{map[string]any{"version": "1.0"}}}, "entry")
	if len(got) != 1 || got[0] != "1.0" {
		t.Fatalf("got %v", got)
	}
}

func TestNameModifierProducesObjectKeyedByComputedName(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<entry\n" +
		"multiple: r in releases\nname: r.version\n>\n{{ r.date }}\n"
	named := mustRenderNamed(t, src, map[string]any{"releases": []any{
		map[string]any{"version": "2.1.0", "date": "2026-06-01"},
		map[string]any{"version": "2.0.0", "date": "2026-05-01"},
	}}, "entry")
	if v, _ := named.Get("2.1.0"); v != "2026-06-01" {
		t.Fatalf("got %q", v)
	}
	if v, _ := named.Get("2.0.0"); v != "2026-05-01" {
		t.Fatalf("got %q", v)
	}
	if named.Len() != 2 {
		t.Fatalf("len = %d, want 2", named.Len())
	}
}

func TestNameModifierMayPrecedeMultipleModifier(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<entry\n" +
		"name: r.version\nmultiple: r in releases\n>\n{{ r.date }}\n"
	named := mustRenderNamed(t, src, map[string]any{"releases": []any{
		map[string]any{"version": "2.1.0", "date": "2026-06-01"},
	}}, "entry")
	if v, _ := named.Get("2.1.0"); v != "2026-06-01" {
		t.Fatalf("got %q", v)
	}
}

func TestNameModifierWithEmptyArrayProducesEmptyObject(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<entry\n" +
		"multiple: r in releases\nname: r.version\n>\n{{ r.date }}\n"
	named := mustRenderNamed(t, src, map[string]any{"releases": []any{}}, "entry")
	if named.Len() != 0 {
		t.Fatalf("len = %d, want 0", named.Len())
	}
}

func TestNameModifierNumericNameIsStringified(t *testing.T) {
	src := "@inputs\nitems: object[] = []\n<entry\n" +
		"multiple: it in items\nname: it.id\n>\n{{ it.label }}\n"
	named := mustRenderNamed(t, src, map[string]any{"items": []any{
		map[string]any{"id": 1.0, "label": "a"},
		map[string]any{"id": 2.0, "label": "b"},
	}}, "entry")
	if v, _ := named.Get("1"); v != "a" {
		t.Fatalf("got %q", v)
	}
	if v, _ := named.Get("2"); v != "b" {
		t.Fatalf("got %q", v)
	}
}

func TestNameModifierDuplicateNamesRaise(t *testing.T) {
	src := "@inputs\nitems: object[] = []\n<entry\n" +
		"multiple: it in items\nname: it.id\n>\n{{ it.label }}\n"
	_, err := mdma.Render(src, map[string]any{"items": []any{
		map[string]any{"id": "x", "label": "a"},
		map[string]any{"id": "x", "label": "b"},
	}})
	var dup *mdma.DuplicateNameError
	if !errors.As(err, &dup) {
		t.Fatalf("expected *mdma.DuplicateNameError, got %T (%v)", err, err)
	}
	if got, want := err.Error(), "DuplicateName: 'x' in block 'entry'"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNameModifierNonScalarNameRaisesTypeError(t *testing.T) {
	src := "@inputs\nitems: object[] = []\n<entry\n" +
		"multiple: it in items\nname: it.tags\n>\n{{ it.label }}\n"
	_, err := mdma.Render(src, map[string]any{"items": []any{
		map[string]any{"tags": []any{"a", "b"}, "label": "x"},
	}})
	var terr *mdma.TypeError
	if !errors.As(err, &terr) {
		t.Fatalf("expected *mdma.TypeError, got %T (%v)", err, err)
	}
}

func TestNameModifierWithoutMultipleIsSyntaxError(t *testing.T) {
	src := "@inputs\nflag: boolean = false\n<out\nname: flag\n>\nhi\n"
	_, err := mdma.Render(src, nil)
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}

func TestDuplicateMultipleModifierIsSyntaxError(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<entry\n" +
		"multiple: r in releases\nmultiple: r in releases\n>\n{{ r.version }}\n"
	_, err := mdma.Render(src, map[string]any{"releases": []any{}})
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}

func TestUnterminatedBlockHeaderIsSyntaxError(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n<entry\nmultiple: r in releases\n{{ r.version }}\n"
	_, err := mdma.Render(src, map[string]any{"releases": []any{}})
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}

func TestDanglingEndifIsSyntaxError(t *testing.T) {
	src := "@inputs\nflag: boolean = false\n<out>\n{% endif %}\n"
	_, err := mdma.Render(src, nil)
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}

func TestMissingEndforIsSyntaxError(t *testing.T) {
	src := "@inputs\nitems: string[] = []\n<out>\n{% for x in items %}{{ x }}\n"
	_, err := mdma.Render(src, map[string]any{"items": []any{}})
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}
