package mdma

// Writes a Render() result to .md files on disk.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// WriteOutput writes one or all rendered blocks from a Render() result to
// .md files.
//
// block == "" (default) writes every top-level block, in file declaration
// order; block = "name" writes only that one. A string-valued block is
// written to {outputDir}/{block}.md. A `multiple` block ([]string, or an
// *OrderedMap if it also declared `name`) is written to {outputDir}/{block}/,
// one file per item -- {name}.md if the block declared `name`, otherwise
// {index}.md.
//
// Returns a *ReferenceError if block isn't present in result.
func WriteOutput(result *RenderResult, outputDir string, block string) ([]string, error) {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return nil, err
	}

	if block != "" {
		value, ok := result.Get(block)
		if !ok {
			return nil, &ReferenceError{Message: fmt.Sprintf("ReferenceError: block '%s' not found in render result", block)}
		}
		return writeBlock(block, value, outputDir)
	}

	var written []string
	for _, name := range result.Names() {
		value, _ := result.Get(name)
		paths, err := writeBlock(name, value, outputDir)
		if err != nil {
			return nil, err
		}
		written = append(written, paths...)
	}
	return written, nil
}

func writeBlock(name string, value RenderedValue, outputDir string) ([]string, error) {
	if s, ok := value.(string); ok {
		path := filepath.Join(outputDir, name+".md")
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			return nil, err
		}
		return []string{path}, nil
	}

	subdir := filepath.Join(outputDir, name)
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		return nil, err
	}

	switch v := value.(type) {
	case *OrderedMap:
		var written []string
		for _, key := range v.Keys() {
			itemValue, _ := v.Get(key)
			path, err := writeItem(subdir, key, itemValue)
			if err != nil {
				return nil, err
			}
			written = append(written, path)
		}
		return written, nil
	case []string:
		var written []string
		for i, itemValue := range v {
			path, err := writeItem(subdir, strconv.Itoa(i), itemValue)
			if err != nil {
				return nil, err
			}
			written = append(written, path)
		}
		return written, nil
	default:
		panic(fmt.Sprintf("mdma: unexpected rendered value type %T", value))
	}
}

// writeItem defends against path traversal from a malicious computed `name:`
// value (e.g. "../../evil") escaping subdir. Intentionally returns a plain
// error, not an mdma.Error -- matching both reference implementations, which
// keep this one exception outside the mdma error hierarchy.
func writeItem(subdir, name, value string) (string, error) {
	resolvedSubdir, err := filepath.Abs(subdir)
	if err != nil {
		return "", err
	}
	path, err := filepath.Abs(filepath.Join(subdir, name+".md"))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(resolvedSubdir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("unsafe filename derived from block item name: %q", name)
	}
	if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
