package mdma_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

func releaseNotesInputs() map[string]any {
	return map[string]any{
		"project": "Acme SDK",
		"version": "3.0.0",
		"date":    "2026-07-01",
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
			map[string]any{"version": "2.0.0", "date": "2026-05-01", "added": []any{"Initial release"}},
		},
	}
}

func releaseNotesResult(t *testing.T) *mdma.RenderResult {
	t.Helper()
	result, err := mdma.RenderFile(filepath.Join(examplesDir(), "release-notes.mdma"), releaseNotesInputs())
	if err != nil {
		t.Fatalf("RenderFile: %v", err)
	}
	return result
}

func TestRenderFileMatchesRender(t *testing.T) {
	source := readExample(t, "release-notes.mdma")
	fromRenderFile := releaseNotesResult(t)
	fromRender, err := mdma.Render(source, releaseNotesInputs())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, name := range fromRenderFile.Names() {
		a, _ := fromRenderFile.Get(name)
		b, _ := fromRender.Get(name)
		if s, ok := a.(string); ok {
			if s2, ok2 := b.(string); !ok2 || s != s2 {
				t.Fatalf("block %q: RenderFile=%v Render=%v", name, a, b)
			}
		}
	}
}

func TestWriteOutputAllBlocks(t *testing.T) {
	result := releaseNotesResult(t)
	dir := t.TempDir()
	written, err := mdma.WriteOutput(result, dir, "")
	if err != nil {
		t.Fatalf("WriteOutput: %v", err)
	}

	slug, _ := result.Get("slug")
	title, _ := result.Get("title")
	notes, _ := result.Get("release-notes")
	entries, _ := result.Get("changelog-entry")
	entryList := entries.([]string)

	assertFileContent(t, filepath.Join(dir, "slug.md"), slug.(string))
	assertFileContent(t, filepath.Join(dir, "title.md"), title.(string))
	assertFileContent(t, filepath.Join(dir, "release-notes.md"), notes.(string))
	assertFileContent(t, filepath.Join(dir, "changelog-entry", "0.md"), entryList[0])
	assertFileContent(t, filepath.Join(dir, "changelog-entry", "1.md"), entryList[1])

	if len(written) != 5 {
		t.Fatalf("wrote %d files, want 5: %v", len(written), written)
	}
}

func TestWriteOutputSingleBlock(t *testing.T) {
	result := releaseNotesResult(t)
	dir := t.TempDir()
	written, err := mdma.WriteOutput(result, dir, "slug")
	if err != nil {
		t.Fatalf("WriteOutput: %v", err)
	}
	if len(written) != 1 || written[0] != filepath.Join(dir, "slug.md") {
		t.Fatalf("written = %v", written)
	}
	slug, _ := result.Get("slug")
	assertFileContent(t, filepath.Join(dir, "slug.md"), slug.(string))
	if _, err := os.Stat(filepath.Join(dir, "title.md")); !os.IsNotExist(err) {
		t.Fatalf("title.md should not exist")
	}
}

func TestWriteOutputNamedMultipleBlock(t *testing.T) {
	source := readExample(t, "named-blocks.mdma")
	namedResult := mustRender(t, source, map[string]any{
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
		},
	})
	dir := t.TempDir()
	if _, err := mdma.WriteOutput(namedResult, dir, "changelog-by-version"); err != nil {
		t.Fatalf("WriteOutput: %v", err)
	}
	named := mustRenderNamed(t, source, map[string]any{
		"releases": []any{
			map[string]any{"version": "2.1.0", "date": "2026-06-01", "added": []any{"Dark mode"}},
		},
	}, "changelog-by-version")
	want, _ := named.Get("2.1.0")
	assertFileContent(t, filepath.Join(dir, "changelog-by-version", "2.1.0.md"), want)
}

func TestWriteOutputUnknownBlockRaises(t *testing.T) {
	result := releaseNotesResult(t)
	dir := t.TempDir()
	_, err := mdma.WriteOutput(result, dir, "does-not-exist")
	var rerr *mdma.ReferenceError
	if !errors.As(err, &rerr) {
		t.Fatalf("expected *mdma.ReferenceError, got %T (%v)", err, err)
	}
}

func TestWriteOutputRejectsPathTraversal(t *testing.T) {
	source := readExample(t, "named-blocks.mdma")
	malicious := mustRender(t, source, map[string]any{
		"releases": []any{
			map[string]any{"version": "../../evil", "date": "x", "added": []any{}},
		},
	})
	dir := t.TempDir()
	_, err := mdma.WriteOutput(malicious, dir, "changelog-by-version")
	if err == nil {
		t.Fatalf("expected an error for path traversal, got nil")
	}
	var mdmaErr mdma.Error
	if errors.As(err, &mdmaErr) {
		t.Fatalf("path traversal error should NOT be an mdma.Error, got %T", err)
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	if string(data) != want {
		t.Fatalf("%s content = %q, want %q", path, string(data), want)
	}
}
