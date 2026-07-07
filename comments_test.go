package mdma_test

import (
	"errors"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func TestInlineCommentIsStripped(t *testing.T) {
	src := "@inputs\nname: string\n<out>\nHello {# note #}world\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "Hello world" {
		t.Fatalf("got %q", got)
	}
}

func TestFullLineCommentVanishesWithItsLine(t *testing.T) {
	src := "@inputs\nname: string\n<out>\nline one\n{# gone #}\nline two\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "line one\nline two" {
		t.Fatalf("got %q", got)
	}
}

func TestIndentedFullLineCommentVanishes(t *testing.T) {
	src := "@inputs\nname: string\n<out>\nline one\n   {# gone #}   \nline two\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "line one\nline two" {
		t.Fatalf("got %q", got)
	}
}

func TestConsecutiveFullLineComments(t *testing.T) {
	src := "@inputs\nname: string\n<out>\nline one\n{# a #}\n{# b #}\nline two\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "line one\nline two" {
		t.Fatalf("got %q", got)
	}
}

func TestMultilineCommentAtEndOfBody(t *testing.T) {
	src := "@inputs\nname: string\n<out>\nline one\n{# spans\nseveral\nlines #}\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "line one" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentedOutTemplateCodeIsNotEvaluated(t *testing.T) {
	src := "@inputs\nname: string\n<out>\n{{ name }}{# {{ missing_var }} {% if broken %} #}\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "x" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentTrimMarkers(t *testing.T) {
	src := "@inputs\nname: string\n<out>\na  {#- note -#}  b\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "ab" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentEndsAtFirstCloser(t *testing.T) {
	src := "@inputs\nname: string\n<out>\nx{# a #} b #}\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "x b #}" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentLineInsideForLoop(t *testing.T) {
	src := "@inputs\nitems: string[] = []\n<out>\n" +
		"{% for item in items -%}\n" +
		"{# per-item note #}\n" +
		"- {{ item }}\n" +
		"{% endfor %}"
	got := mustRenderString(t, src, map[string]any{"items": []any{"a", "b"}}, "out")
	if got != "- a\n- b\n" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentOnlyBodyRendersEmpty(t *testing.T) {
	src := "@inputs\nname: string\n<out>\n{# nothing to see #}\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentsInInputsSection(t *testing.T) {
	src := "@inputs\n" +
		"{# who is greeted #}\n" +
		"name: string\n" +
		"count: number = 2  {# how many times #}\n" +
		"<out>\n" +
		"{{ name }} x{{ count }}\n"
	if got := mustRenderString(t, src, map[string]any{"name": "bob"}, "out"); got != "bob x2" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentLikeSpanInsideQuotedDefaultIsPreserved(t *testing.T) {
	src := `@inputs` + "\n" + `note: string = "keep {# this #}"` + "\n" + `<out>` + "\n" + `{{ note }}` + "\n"
	if got := mustRenderString(t, src, nil, "out"); got != "keep {# this #}" {
		t.Fatalf("got %q", got)
	}
}

func TestCommentLinesBetweenBlocks(t *testing.T) {
	src := "@inputs\n" +
		"name: string\n" +
		"\n" +
		"{# separator before the first block #}\n" +
		"<first>\n" +
		"{{ name }}\n" +
		"\n" +
		"{# separator between blocks #}\n" +
		"\n" +
		"<second>\n" +
		"{{ first }}!\n"
	result := mustRender(t, src, map[string]any{"name": "bob"})
	if v, _ := result.Get("first"); v != "bob" {
		t.Fatalf("first = %v", v)
	}
	if v, _ := result.Get("second"); v != "bob!" {
		t.Fatalf("second = %v", v)
	}
}

func TestLiteralCommentDelimiterViaInterpolation(t *testing.T) {
	src := `@inputs` + "\n" + `name: string` + "\n" + `<out>` + "\n" + `{{ "{#" }}comment{{ "#}" }}` + "\n"
	if got := mustRenderString(t, src, map[string]any{"name": "x"}, "out"); got != "{#comment#}" {
		t.Fatalf("got %q", got)
	}
}

func TestUnclosedCommentRaises(t *testing.T) {
	src := "@inputs\nname: string\n<out>\noops {# never closed\n"
	_, err := mdma.Render(src, map[string]any{"name": "x"})
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}

func TestUnclosedCommentInInputsRaises(t *testing.T) {
	src := "@inputs\n{# oops\nname: string\n<out>\nhi\n"
	_, err := mdma.Render(src, map[string]any{"name": "x"})
	var serr *mdma.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("expected *mdma.SyntaxError, got %T (%v)", err, err)
	}
}
