package mdma_test

import (
	"errors"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func TestBlockNameAcceptsUnderscores(t *testing.T) {
	src := "@inputs\n<sales_channel_id>\nthe channel\n<carrier_name>\nthe carrier\n"
	if got := mustRenderString(t, src, nil, "sales_channel_id"); got != "the channel" {
		t.Fatalf("got %q", got)
	}
	if got := mustRenderString(t, src, nil, "carrier_name"); got != "the carrier" {
		t.Fatalf("got %q", got)
	}
}

func TestBlockNameAcceptsLeadingUnderscore(t *testing.T) {
	if got := mustRenderString(t, "@inputs\n<_private>\nhidden\n", nil, "_private"); got != "hidden" {
		t.Fatalf("got %q", got)
	}
}

func TestBlockNameAcceptsUnderscoresInMultiLineHeader(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n" +
		"<release_entry\nmultiple: entry in releases\n>\n{{ entry.version }}\n"
	inputs := map[string]any{"releases": []any{
		map[string]any{"version": "1.0"},
		map[string]any{"version": "2.0"},
	}}
	got := mustRenderList(t, src, inputs, "release_entry")
	if len(got) != 2 || got[0] != "1.0" || got[1] != "2.0" {
		t.Fatalf("got %q", got)
	}
}

func TestBlockNameAcceptsUnderscoresInBareNameLine(t *testing.T) {
	src := "@inputs\nreleases: object[] = []\n" +
		"<\nrelease_entry\nmultiple: entry in releases\n>\n{{ entry.version }}\n"
	inputs := map[string]any{"releases": []any{map[string]any{"version": "1.0"}}}
	got := mustRenderList(t, src, inputs, "release_entry")
	if len(got) != 1 || got[0] != "1.0" {
		t.Fatalf("got %q", got)
	}
}

// A hyphenated name cannot be referenced this way ("a - b" is a subtraction),
// which is what underscores buy beyond being a valid name.
func TestUnderscoredBlockIsReferencedFromALaterBlock(t *testing.T) {
	src := "@inputs\n<stock_query>\nexport_web\n<out>\nquery: {{ stock_query }}\n"
	if got := mustRenderString(t, src, nil, "out"); got != "query: export_web" {
		t.Fatalf("got %q", got)
	}
}

func TestBlockNameStillAcceptsHyphensAndRejectsOtherPunctuation(t *testing.T) {
	if got := mustRenderString(t, "@inputs\n<release-notes>\nnotes\n", nil, "release-notes"); got != "notes" {
		t.Fatalf("got %q", got)
	}
	// A line that is not a valid header is body text, so this file has no block at all.
	var syntaxErr *mdma.SyntaxError
	if _, err := mdma.Render("@inputs\n<not a header>\nbody\n", nil); !errors.As(err, &syntaxErr) {
		t.Fatalf("expected a syntax error, got %v", err)
	}
}
