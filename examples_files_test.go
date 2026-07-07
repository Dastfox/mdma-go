package mdma_test

import "testing"

// Render the repo's example .mdma files end to end as a smoke + golden test.

func TestSimpleMdma(t *testing.T) {
	source := readExample(t, "simple.mdma")
	result := mustRender(t, source, map[string]any{
		"name": "Widget", "description": "A small reusable widget.", "tags": []any{"ui", "core"},
	})
	if v, _ := result.Get("badge-line"); v != "Widget — ui, core" {
		t.Fatalf("badge-line = %v", v)
	}
	if v, _ := result.Get("body"); v != "## Widget\n\nA small reusable widget.\n\n**Tags:** ui, core" {
		t.Fatalf("body = %v", v)
	}
}

// `{% if tags | length > 0 -%}` has no leading `-`, so the blank line before
// it is emitted even though the branch is false and renders empty (see the
// same whitespace-control behavior verified in spec_example_test.go).
func TestSimpleMdmaDraftAndNoTags(t *testing.T) {
	source := readExample(t, "simple.mdma")
	result := mustRender(t, source, map[string]any{"name": "Widget", "description": "Desc.", "draft": true})
	if v, _ := result.Get("badge-line"); v != "**[DRAFT]** Widget" {
		t.Fatalf("badge-line = %v", v)
	}
	if v, _ := result.Get("body"); v != "## Widget\n\nDesc.\n\n" {
		t.Fatalf("body = %v", v)
	}
}

func TestReleaseNotesMdmaFile(t *testing.T) {
	source := readExample(t, "release-notes.mdma")
	result := mustRender(t, source, map[string]any{
		"project":  "Acme SDK",
		"version":  "3.0.0",
		"date":     "2026-07-01",
		"added":    []any{"WebSocket support"},
		"breaking": true,
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
		},
	})
	if v, _ := result.Get("slug"); v != "Acme SDK-3.0.0" {
		t.Fatalf("slug = %v", v)
	}
	if v, _ := result.Get("title"); v != "Acme SDK 3.0.0" {
		t.Fatalf("title = %v", v)
	}
	entries := mustRenderList(t, source, map[string]any{
		"project":  "Acme SDK",
		"version":  "3.0.0",
		"date":     "2026-07-01",
		"added":    []any{"WebSocket support"},
		"breaking": true,
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
		},
	}, "changelog-entry")
	if len(entries) != 1 || entries[0] != "### 2.1.0 — 2026-06-01\n- Dark mode\n" {
		t.Fatalf("changelog-entry = %v", entries)
	}
}

func TestCommentsMdmaFile(t *testing.T) {
	source := readExample(t, "comments.mdma")
	result := mustRender(t, source, map[string]any{"name": "Widget", "tags": []any{"ui", "core"}})
	if v, _ := result.Get("header"); v != "## Widget" {
		t.Fatalf("header = %v", v)
	}
	if v, _ := result.Get("tag-line"); v != "Tags: ui, core" {
		t.Fatalf("tag-line = %v", v)
	}
	if got := mustRenderString(t, source, map[string]any{"name": "Widget"}, "tag-line"); got != "" {
		t.Fatalf("tag-line (no tags) = %q", got)
	}
}

func TestNamedBlocksMdmaFile(t *testing.T) {
	source := readExample(t, "named-blocks.mdma")
	named := mustRenderNamed(t, source, map[string]any{
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
			map[string]any{"version": "2.0.0", "date": "2026-05-01", "added": []any{"Initial release"}},
		},
	}, "changelog-by-version")
	if v, _ := named.Get("2.1.0"); v != "### 2.1.0 — 2026-06-01\n- Dark mode\n" {
		t.Fatalf("2.1.0 = %q", v)
	}
	if v, _ := named.Get("2.0.0"); v != "### 2.0.0 — 2026-05-01\n- Initial release\n" {
		t.Fatalf("2.0.0 = %q", v)
	}
}
