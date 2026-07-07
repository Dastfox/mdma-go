package mdma_test

import (
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

// Golden-output test using the worked example from spec.md section 8.

const specExampleTemplate = `@inputs
project:  string
version:  string
date:     string
added:    string[] = []
changed:  string[] = []
fixed:    string[] = []
breaking: boolean  = false
releases: object[] = []

<slug>
{{ project }}-{{ version }}

<title>
{{ project }} {{ version }}

<release-notes>
# {{ title }} — {{ date }}

{%- if breaking %}

> **Breaking changes included in this release.**
{%- endif %}

{% if added | length > 0 -%}
### Added
{% for item in added -%}
- {{ item }}
{% endfor -%}
{% endif %}

{% if changed | length > 0 -%}
### Changed
{% for item in changed -%}
- {{ item }}
{% endfor -%}
{% endif %}

{% if fixed | length > 0 -%}
### Fixed
{% for item in fixed -%}
- {{ item }}
{% endfor -%}
{% endif %}

<changelog-entry
multiple: entry in releases
>

### {{ entry.version }} — {{ entry.date }}
{% for item in entry.added -%}
- {{ item }}
{% endfor %}
`

func specExampleInputs() map[string]any {
	return map[string]any{
		"project":  "Acme SDK",
		"version":  "3.0.0",
		"date":     "2026-07-01",
		"added":    []any{"WebSocket support"},
		"breaking": true,
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
			map[string]any{"version": "2.0.0", "date": "2026-05-01", "added": []any{"Initial release"}},
		},
	}
}

func TestSpecExampleSlug(t *testing.T) {
	got := mustRenderString(t, specExampleTemplate, specExampleInputs(), "slug")
	if got != "Acme SDK-3.0.0" {
		t.Fatalf("got %q", got)
	}
}

func TestSpecExampleTitle(t *testing.T) {
	got := mustRenderString(t, specExampleTemplate, specExampleInputs(), "title")
	if got != "Acme SDK 3.0.0" {
		t.Fatalf("got %q", got)
	}
}

// This differs from the abbreviated "Produces" table in spec.md section 8.
// The added/changed/fixed sections use `{% if ... -%}` (trim only after the
// tag), unlike `breaking`'s `{%- if %}...{%- endif %}` (trim both sides).
// Since changed and fixed are both empty here, their `{% if %}`/`{% endif %}`
// tags render to "", but the blank-line text surrounding them is untouched
// by whitespace control (no leading `-`) and is therefore emitted literally
// -- per the documented per-tag trim rules in spec.md section 5.3.
func TestSpecExampleReleaseNotes(t *testing.T) {
	got := mustRenderString(t, specExampleTemplate, specExampleInputs(), "release-notes")
	want := "# Acme SDK 3.0.0 — 2026-07-01\n" +
		"\n" +
		"> **Breaking changes included in this release.**\n" +
		"\n" +
		"### Added\n" +
		"- WebSocket support\n" +
		"\n" +
		"\n" +
		"\n" +
		"\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSpecExampleChangelogEntryIsArrayOfTwo(t *testing.T) {
	entries := mustRenderList(t, specExampleTemplate, specExampleInputs(), "changelog-entry")
	if len(entries) != 2 {
		t.Fatalf("len = %d, want 2", len(entries))
	}
	if entries[0] != "### 2.1.0 — 2026-06-01\n- Dark mode\n" {
		t.Fatalf("entries[0] = %q", entries[0])
	}
	if entries[1] != "### 2.0.0 — 2026-05-01\n- Initial release\n" {
		t.Fatalf("entries[1] = %q", entries[1])
	}
}

func TestSpecExampleRenderTemplateOnPreParsedTemplateMatchesRender(t *testing.T) {
	tmpl, err := mdma.ParseFile(specExampleTemplate)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	fromTemplate, err := mdma.RenderTemplate(tmpl, specExampleInputs())
	if err != nil {
		t.Fatalf("RenderTemplate: %v", err)
	}
	fromSource, err := mdma.Render(specExampleTemplate, specExampleInputs())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, name := range fromSource.Names() {
		a, _ := fromTemplate.Get(name)
		b, _ := fromSource.Get(name)
		if as, ok := a.(string); ok {
			bs, ok2 := b.(string)
			if !ok2 || as != bs {
				t.Fatalf("block %q: RenderTemplate=%v Render=%v", name, a, b)
			}
		}
	}
}
