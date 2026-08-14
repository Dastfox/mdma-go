package mdma

// Parses a full .mdma source into an @inputs declaration list and blocks.

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

var (
	inputDeclRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*:\s*` +
		`(string\[\]|number\[\]|object\[\]|string|number|boolean|object)` +
		`\s*(?:=\s*(.+))?$`)
	// Simple, single-line header: no modifiers, e.g. "<title>".
	simpleHeaderRe = regexp.MustCompile(`^<([A-Za-z0-9_][A-Za-z0-9_-]*)>$`)
	// Opening line of a multi-line header with modifiers: "<" alone, or "<name" with
	// no closing '>' yet. The name may be inline here, or given on the next line.
	openHeaderRe   = regexp.MustCompile(`^<\s*([A-Za-z0-9_][A-Za-z0-9_-]*)?\s*$`)
	bareNameLineRe = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_-]*)$`)
	closeHeaderRe  = regexp.MustCompile(`^>\s*$`)
	multipleModRe  = regexp.MustCompile(`^multiple\s*:\s*([A-Za-z_][A-Za-z0-9_]*)\s+in\s+([A-Za-z_][A-Za-z0-9_]*)$`)
	nameModRe      = regexp.MustCompile(`^name\s*:\s*(.+)$`)

	// One or more {# ... #} comments (each closing on this line) at the end of a
	// structural line. The non-greedy body plus the trailing anchor means a
	// comment-looking span inside a quoted default value never matches: the
	// closing quote after '#}' keeps the anchor from landing.
	trailingCommentSuffixRe = regexp.MustCompile(`[ \t]*(?:\{#.*?#\}[ \t]*)+$`)
	trailingCommentFullRe   = regexp.MustCompile(`^[ \t]*(?:\{#.*?#\}[ \t]*)+$`)

	defaultNumberRe = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
)

var reservedWords = map[string]bool{"multiple": true}

func isCommentLine(stripped string) bool {
	return strings.HasPrefix(stripped, "{#") && trailingCommentFullRe.MatchString(stripped)
}

func stripTrailingComment(s string) string {
	loc := trailingCommentSuffixRe.FindStringIndex(s)
	if loc == nil {
		return s
	}
	return s[:loc[0]]
}

func looksLikeBlockHeader(stripped string) bool {
	return simpleHeaderRe.MatchString(stripped) || openHeaderRe.MatchString(stripped)
}

// ParseFile parses a full .mdma source string into its @inputs declarations
// and blocks.
func ParseFile(source string) (*ParsedTemplate, error) {
	text := strings.ReplaceAll(source, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")

	if strings.TrimSpace(lines[0]) != "@inputs" {
		return nil, newSyntaxError("File must begin with '@inputs' on its own line")
	}

	idx := 1
	var inputs []InputDecl
	seenNames := map[string]bool{}
	for idx < len(lines) {
		stripped := strings.TrimSpace(lines[idx])
		if stripped == "" || looksLikeBlockHeader(stripped) {
			break
		}
		if isCommentLine(stripped) {
			idx++
			continue
		}
		if strings.HasPrefix(stripped, "{#") {
			return nil, newSyntaxError(
				"Unclosed comment at line %d: comments in the @inputs section must close with '#}' on the same line",
				idx+1)
		}
		stripped = stripTrailingComment(stripped)
		decl, err := parseInputDecl(stripped, idx+1)
		if err != nil {
			return nil, err
		}
		if reservedWords[decl.Name] {
			return nil, newSyntaxError("'%s' is a reserved word and cannot be used as an input name", decl.Name)
		}
		if seenNames[decl.Name] {
			return nil, newSyntaxError("Duplicate input declaration: '%s'", decl.Name)
		}
		seenNames[decl.Name] = true
		inputs = append(inputs, decl)
		idx++
	}

	for idx < len(lines) {
		s := strings.TrimSpace(lines[idx])
		if s == "" || isCommentLine(s) {
			idx++
			continue
		}
		break
	}

	inputTypes := make(map[string]string, len(inputs))
	for _, decl := range inputs {
		inputTypes[decl.Name] = decl.Type
	}

	var blocks []Block
	blockNames := map[string]bool{}

	for idx < len(lines) {
		header := strings.TrimSpace(lines[idx])
		var name, multipleVar, multipleSource string
		var nameExpr Expr
		if m := simpleHeaderRe.FindStringSubmatch(header); m != nil {
			name = m[1]
			idx++
		} else {
			var err error
			name, multipleVar, multipleSource, nameExpr, idx, err = parseOpenHeader(lines, idx, inputTypes)
			if err != nil {
				return nil, err
			}
		}

		if reservedWords[name] {
			return nil, newSyntaxError("'%s' is a reserved word and cannot be used as a block name", name)
		}
		if blockNames[name] {
			return nil, newSyntaxError("Duplicate block declaration: '%s'", name)
		}
		blockNames[name] = true

		var bodyLines []string
		for idx < len(lines) && !looksLikeBlockHeader(strings.TrimSpace(lines[idx])) {
			bodyLines = append(bodyLines, lines[idx])
			idx++
		}
		// The blank line conventionally left between one block's content and the
		// next block's header (or EOF) is file formatting, not part of the block's
		// rendered value -- otherwise every block reference would carry a stray
		// trailing newline into whatever embeds it. Strip only the blank lines
		// touching the edges; blank lines in the middle of a body are preserved.
		bodyText := strings.Join(stripBlankEdges(bodyLines), "\n")

		bodyNodes, err := parseBlockBody(bodyText)
		if err != nil {
			return nil, newSyntaxError("In block '<%s>': %s", name, err.Error())
		}

		blocks = append(blocks, Block{
			Name:           name,
			MultipleVar:    multipleVar,
			MultipleSource: multipleSource,
			NameExpr:       nameExpr,
			Body:           bodyNodes,
		})
	}

	if len(blocks) == 0 {
		return nil, newSyntaxError("File must declare at least one block")
	}

	return &ParsedTemplate{Inputs: inputs, Blocks: blocks}, nil
}

// parseOpenHeader parses a multi-line block header, e.g.:
//
//	<changelog-entry
//	multiple: entry in releases
//	name: entry.version
//	>
//
// The name may also be given alone on the line right after `<`:
//
//	<
//	changelog-entry
//	multiple: entry in releases
//	>
//
// `multiple` and `name` may appear in either order; `name` requires `multiple`.
func parseOpenHeader(lines []string, idx int, inputTypes map[string]string) (name, multipleVar, multipleSource string, nameExpr Expr, nextIdx int, err error) {
	om := openHeaderRe.FindStringSubmatch(strings.TrimSpace(lines[idx]))
	if om == nil {
		return "", "", "", nil, 0, newSyntaxError("Expected a block header ('<name>') at line %d, got: %q", idx+1, lines[idx])
	}
	name = om[1]
	idx++

	if name == "" {
		if idx >= len(lines) {
			return "", "", "", nil, 0, newSyntaxError("Unterminated block header: expected a block name")
		}
		nm := bareNameLineRe.FindStringSubmatch(strings.TrimSpace(lines[idx]))
		if nm == nil {
			return "", "", "", nil, 0, newSyntaxError("Expected a block name at line %d, got: %q", idx+1, lines[idx])
		}
		name = nm[1]
		idx++
	}

	var nameExprRaw string
	hasNameExpr := false
	seen := map[string]bool{}
	for {
		if idx >= len(lines) {
			return "", "", "", nil, 0, newSyntaxError("Unterminated block header for '<%s>': missing closing '>'", name)
		}
		line := strings.TrimSpace(lines[idx])
		if closeHeaderRe.MatchString(line) {
			idx++
			break
		}
		if line == "" {
			return "", "", "", nil, 0, newSyntaxError("Unterminated block header for '<%s>': blank line before closing '>'", name)
		}
		if mm := multipleModRe.FindStringSubmatch(line); mm != nil {
			if seen["multiple"] {
				return "", "", "", nil, 0, newSyntaxError("Block '<%s>' declares 'multiple' more than once", name)
			}
			seen["multiple"] = true
			multipleVar, multipleSource = mm[1], mm[2]
			idx++
			continue
		}
		if nmm := nameModRe.FindStringSubmatch(line); nmm != nil {
			if seen["name"] {
				return "", "", "", nil, 0, newSyntaxError("Block '<%s>' declares 'name' more than once", name)
			}
			seen["name"] = true
			nameExprRaw = nmm[1]
			hasNameExpr = true
			idx++
			continue
		}
		return "", "", "", nil, 0, newSyntaxError("Unknown block modifier at line %d: %q", idx+1, lines[idx])
	}

	if hasNameExpr && multipleVar == "" {
		return "", "", "", nil, 0, newSyntaxError("Block '<%s>': 'name' modifier requires a 'multiple' modifier", name)
	}

	if multipleVar != "" {
		t, ok := inputTypes[multipleSource]
		if !ok {
			return "", "", "", nil, 0, newSyntaxError("Block '<%s>' multiple modifier references unknown input '%s'", name, multipleSource)
		}
		if !strings.HasSuffix(t, "[]") {
			return "", "", "", nil, 0, newSyntaxError(
				"Block '<%s>' multiple modifier requires an array input, but '%s' is '%s'", name, multipleSource, t)
		}
	}

	if hasNameExpr {
		nameExpr, err = parseExpression(nameExprRaw)
		if err != nil {
			return "", "", "", nil, 0, err
		}
	}

	return name, multipleVar, multipleSource, nameExpr, idx, nil
}

// stripBlankEdges trims leading/trailing blank-or-comment-only lines.
// Comment-only lines count as blank here: a comment line above or below a
// body's content (e.g. a separator between blocks) is file formatting too,
// and stripping it now keeps it from leaving a stray newline behind.
func stripBlankEdges(lines []string) []string {
	ignorable := func(line string) bool {
		s := strings.TrimSpace(line)
		return s == "" || isCommentLine(s)
	}
	start, end := 0, len(lines)
	for start < end && ignorable(lines[start]) {
		start++
	}
	for end > start && ignorable(lines[end-1]) {
		end--
	}
	return lines[start:end]
}

func parseInputDecl(stripped string, lineNo int) (InputDecl, error) {
	m := inputDeclRe.FindStringSubmatch(stripped)
	if m == nil {
		return InputDecl{}, newSyntaxError("Invalid input declaration at line %d: %q", lineNo, stripped)
	}
	name, typ, defaultRaw := m[1], m[2], m[3]
	if defaultRaw == "" {
		return InputDecl{Name: name, Type: typ, HasDefault: false}, nil
	}
	defaultValue, err := parseDefault(strings.TrimSpace(defaultRaw), lineNo)
	if err != nil {
		return InputDecl{}, err
	}
	return InputDecl{Name: name, Type: typ, HasDefault: true, Default: defaultValue}, nil
}

func parseDefault(raw string, lineNo int) (any, error) {
	switch {
	case raw == "[]":
		return []any{}, nil
	case raw == `""`:
		return "", nil
	case raw == "true":
		return true, nil
	case raw == "false":
		return false, nil
	case defaultNumberRe.MatchString(raw):
		f, _ := strconv.ParseFloat(raw, 64)
		return f, nil
	case strings.HasPrefix(raw, `"`) && strings.HasSuffix(raw, `"`) && len(raw) >= 2:
		var s string
		if err := json.Unmarshal([]byte(raw), &s); err != nil {
			return nil, newSyntaxError("Invalid default value at line %d: %q", lineNo, raw)
		}
		return s, nil
	default:
		return nil, newSyntaxError("Invalid default value at line %d: %q", lineNo, raw)
	}
}
