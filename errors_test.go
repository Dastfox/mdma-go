package mdma_test

import (
	"errors"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func TestMissingRequiredInput(t *testing.T) {
	src := "@inputs\nname: string\n<out>\n{{ name }}\n"
	_, err := mdma.Render(src, nil)
	var missing *mdma.MissingInputError
	if !errors.As(err, &missing) {
		t.Fatalf("expected *mdma.MissingInputError, got %T (%v)", err, err)
	}
	if got, want := err.Error(), "MissingInput: name"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if missing.Name != "name" {
		t.Fatalf("Name = %q, want %q", missing.Name, "name")
	}
}

func TestInputTypeMismatch(t *testing.T) {
	src := "@inputs\ncount: number\n<out>\n{{ count }}\n"
	_, err := mdma.Render(src, map[string]any{"count": "not a number"})
	var terr *mdma.TypeError
	if !errors.As(err, &terr) {
		t.Fatalf("expected *mdma.TypeError, got %T (%v)", err, err)
	}
	if got, want := err.Error(), "TypeError: expected number, got string"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestArrayInputTypeMismatch(t *testing.T) {
	src := "@inputs\ntags: string[] = []\n<out>\n{{ tags }}\n"
	_, err := mdma.Render(src, map[string]any{"tags": "not an array"})
	var terr *mdma.TypeError
	if !errors.As(err, &terr) {
		t.Fatalf("expected *mdma.TypeError, got %T (%v)", err, err)
	}
}

func TestArrayItemTypeMismatch(t *testing.T) {
	src := "@inputs\ntags: string[] = []\n<out>\n{{ tags }}\n"
	_, err := mdma.Render(src, map[string]any{"tags": []any{"ok", 5.0}})
	var terr *mdma.TypeError
	if !errors.As(err, &terr) {
		t.Fatalf("expected *mdma.TypeError, got %T (%v)", err, err)
	}
}

func TestForwardBlockReference(t *testing.T) {
	src := "@inputs\nname: string\n<a>\n{{ b }}\n<b>\n{{ name }}\n"
	_, err := mdma.Render(src, map[string]any{"name": "x"})
	var rerr *mdma.ReferenceError
	if !errors.As(err, &rerr) {
		t.Fatalf("expected *mdma.ReferenceError, got %T (%v)", err, err)
	}
	if got, want := err.Error(), "ReferenceError: block 'b' not yet rendered"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUndefinedVariableReference(t *testing.T) {
	src := "@inputs\nname: string\n<out>\n{{ nope }}\n"
	_, err := mdma.Render(src, map[string]any{"name": "x"})
	var rerr *mdma.ReferenceError
	if !errors.As(err, &rerr) {
		t.Fatalf("expected *mdma.ReferenceError, got %T (%v)", err, err)
	}
	if got, want := err.Error(), "ReferenceError: 'nope' is not defined"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBackwardBlockReferenceIsAllowed(t *testing.T) {
	src := "@inputs\nname: string\n<a>\n{{ name }}\n<b>\n{{ a }}!\n"
	result := mustRender(t, src, map[string]any{"name": "hi"})
	if v, _ := result.Get("a"); v != "hi" {
		t.Fatalf("a = %v", v)
	}
	if v, _ := result.Get("b"); v != "hi!" {
		t.Fatalf("b = %v", v)
	}
}

// Resolution order: previously rendered blocks first, then inputs. A block
// named the same as an input cannot reference itself (it isn't rendered
// yet), but a later block referencing that name gets the block's output.
func TestBlockReferenceResolvesBeforeSameNamedInput(t *testing.T) {
	src := "@inputs\ntitle: string\n<title>\nCustom Title\n<out>\n{{ title }}\n"
	result := mustRender(t, src, map[string]any{"title": "Report"})
	if v, _ := result.Get("title"); v != "Custom Title" {
		t.Fatalf("title = %v", v)
	}
	if v, _ := result.Get("out"); v != "Custom Title" {
		t.Fatalf("out = %v", v)
	}
}
