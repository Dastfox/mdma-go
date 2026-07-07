package mdma

// Tokenizes a block body into text/expr/tag/comment spans, applies
// whitespace control, and builds the nested if/for AST.

import (
	"regexp"
	"strings"
)

type rawTokenKind int

const (
	rtText rawTokenKind = iota
	rtExpr
	rtTag
	rtComment
)

type rawToken struct {
	kind      rawTokenKind
	content   string
	trimLeft  bool
	trimRight bool
}

var tagSpanRe = regexp.MustCompile(`(?s)\{\{.*?\}\}|\{%.*?%\}|\{#.*?#\}`)

var (
	ifRe     = regexp.MustCompile(`(?s)^if\s+(.+)$`)
	elifRe   = regexp.MustCompile(`(?s)^elif\s+(.+)$`)
	elseRe   = regexp.MustCompile(`^else$`)
	endifRe  = regexp.MustCompile(`^endif$`)
	forRe    = regexp.MustCompile(`(?s)^for\s+([A-Za-z_][A-Za-z0-9_]*)\s+in\s+(.+)$`)
	endforRe = regexp.MustCompile(`^endfor$`)
)

func splitDelims(rawInner string) (content string, trimLeft, trimRight bool) {
	trimLeft = len(rawInner) > 0 && rawInner[0] == '-'
	body := rawInner
	if trimLeft {
		body = body[1:]
	}
	trimRight = len(body) > 0 && body[len(body)-1] == '-'
	if trimRight {
		body = body[:len(body)-1]
	}
	return trimEnd(trimStart(body)), trimLeft, trimRight
}

func tokenizeBody(body string) ([]rawToken, error) {
	var tokens []rawToken
	pos := 0
	for _, loc := range tagSpanRe.FindAllStringIndex(body, -1) {
		start, end := loc[0], loc[1]
		if start > pos {
			tokens = append(tokens, rawToken{kind: rtText, content: body[pos:start]})
		}
		raw := body[start:end]
		inner := raw[2 : len(raw)-2]
		content, trimLeft, trimRight := splitDelims(inner)
		var kind rawTokenKind
		switch {
		case raw[0:2] == "{{":
			kind = rtExpr
		case raw[0:2] == "{%":
			kind = rtTag
		default:
			kind = rtComment
		}
		tokens = append(tokens, rawToken{kind: kind, content: content, trimLeft: trimLeft, trimRight: trimRight})
		pos = end
	}
	if pos < len(body) {
		tokens = append(tokens, rawToken{kind: rtText, content: body[pos:]})
	}
	for _, tok := range tokens {
		if tok.kind == rtText && strings.Contains(tok.content, "{#") {
			return nil, newSyntaxError("Unclosed comment: missing '#}'")
		}
	}
	return tokens, nil
}

// A comment is "standalone" when nothing but whitespace shares its line; the
// whole line then vanishes from the output, so authors can annotate templates
// without leaving blank lines behind.
//
// \z, not $ under Go's (?m)-less default: Go's $ without the m flag already
// means "end of text" (unlike Python's $, which also matches just before a
// trailing newline) -- \z is used anyway to make that intent explicit.
var (
	standaloneLeftRe  = regexp.MustCompile(`(^|\n)[ \t]*\z`)
	standaloneRightRe = regexp.MustCompile(`^[ \t]*\n`)
	onlyIndentRe      = regexp.MustCompile(`^[ \t]*\z`)
)

type commentPlan struct {
	index int
	mode  string // "newline" | "eof"
}

func stripCommentLines(tokens []rawToken) []rawToken {
	tokens = append([]rawToken(nil), tokens...)

	// Decide standalone-ness on the untouched token stream first: removals
	// mutate the very text tokens the line-position checks rely on.
	var plans []commentPlan
	for i, tok := range tokens {
		if tok.kind != rtComment {
			continue
		}
		if i > 0 {
			prev := tokens[i-1]
			if prev.kind != rtText {
				continue
			}
			loc := standaloneLeftRe.FindStringSubmatchIndex(prev.content)
			if loc == nil {
				continue
			}
			// A match on '^' only proves line-start if the text token itself
			// opens the body; otherwise another tag sits on the same line.
			matchedEmpty := loc[2] == loc[3]
			if matchedEmpty && i != 1 {
				continue
			}
		}
		var nxt *rawToken
		if i+1 < len(tokens) {
			nxt = &tokens[i+1]
		}
		switch {
		case nxt == nil:
			plans = append(plans, commentPlan{i, "eof"})
		case nxt.kind == rtText && standaloneRightRe.MatchString(nxt.content):
			plans = append(plans, commentPlan{i, "newline"})
		case nxt.kind == rtText && i+2 == len(tokens) && onlyIndentRe.MatchString(nxt.content):
			plans = append(plans, commentPlan{i, "eof"})
		}
	}

	for _, plan := range plans {
		i, mode := plan.index, plan.mode
		if i > 0 {
			prev := tokens[i-1]
			// 'eof': the comment is the last line, so the line it vanishes
			// with includes the newline that started it.
			trimmed := strings.TrimRight(prev.content, " \t")
			if mode == "eof" && len(trimmed) > 0 && trimmed[len(trimmed)-1] == '\n' {
				trimmed = trimmed[:len(trimmed)-1]
			}
			tokens[i-1] = rawToken{kind: rtText, content: trimmed}
		}
		if i+1 < len(tokens) {
			nxt := tokens[i+1]
			var content string
			if mode == "newline" {
				if loc := standaloneRightRe.FindStringIndex(nxt.content); loc != nil {
					content = nxt.content[loc[1]:]
				} else {
					content = nxt.content
				}
			} else {
				content = ""
			}
			tokens[i+1] = rawToken{kind: rtText, content: content}
		}
	}
	return tokens
}

// dropComments removes comment tokens, honoring their trim markers, and
// merges the text tokens left adjacent so later whitespace control sees the
// same stream it would have without the comment.
func dropComments(tokens []rawToken) []rawToken {
	var result []rawToken
	pendingTrim := false
	for _, tok := range tokens {
		switch tok.kind {
		case rtComment:
			if tok.trimLeft && len(result) > 0 && result[len(result)-1].kind == rtText {
				result[len(result)-1].content = trimEnd(result[len(result)-1].content)
			}
			pendingTrim = pendingTrim || tok.trimRight
		case rtText:
			content := tok.content
			if pendingTrim {
				content = trimStart(content)
			}
			pendingTrim = false
			if len(result) > 0 && result[len(result)-1].kind == rtText {
				result[len(result)-1].content += content
			} else {
				result = append(result, rawToken{kind: rtText, content: content})
			}
		default:
			pendingTrim = false
			result = append(result, tok)
		}
	}
	return result
}

func applyWhitespaceControl(tokens []rawToken) []rawToken {
	tokens = append([]rawToken(nil), tokens...)
	for i, tok := range tokens {
		if tok.kind == rtText {
			continue
		}
		if tok.trimLeft && i > 0 && tokens[i-1].kind == rtText {
			tokens[i-1].content = trimEnd(tokens[i-1].content)
		}
		if tok.trimRight && i+1 < len(tokens) && tokens[i+1].kind == rtText {
			tokens[i+1].content = trimStart(tokens[i+1].content)
		}
	}
	return tokens
}

func classifyTag(stmt string) string {
	switch {
	case ifRe.MatchString(stmt):
		return "if"
	case elifRe.MatchString(stmt):
		return "elif"
	case elseRe.MatchString(stmt):
		return "else"
	case endifRe.MatchString(stmt):
		return "endif"
	case forRe.MatchString(stmt):
		return "for"
	case endforRe.MatchString(stmt):
		return "endfor"
	default:
		return ""
	}
}

func parseNodes(tokens []rawToken, start int, stopKinds map[string]bool) ([]Node, int, error) {
	var nodes []Node
	i := start
	for i < len(tokens) {
		tok := tokens[i]
		switch tok.kind {
		case rtTag:
			kind := classifyTag(tok.content)
			if stopKinds[kind] {
				return nodes, i, nil
			}
			switch kind {
			case "if":
				node, ni, err := parseIf(tokens, i)
				if err != nil {
					return nil, 0, err
				}
				nodes = append(nodes, node)
				i = ni
			case "for":
				node, ni, err := parseFor(tokens, i)
				if err != nil {
					return nil, 0, err
				}
				nodes = append(nodes, node)
				i = ni
			default:
				return nil, 0, newSyntaxError("Unexpected tag: {%% %s %%}", tok.content)
			}
		case rtText:
			if tok.content != "" {
				nodes = append(nodes, TextNode{Text: tok.content})
			}
			i++
		default: // expr
			expr, err := parseExpression(tok.content)
			if err != nil {
				return nil, 0, err
			}
			nodes = append(nodes, ExprNode{Expr: expr})
			i++
		}
	}
	return nodes, i, nil
}

var ifElifElseEndifStop = map[string]bool{"elif": true, "else": true, "endif": true}

func parseIf(tokens []rawToken, i int) (Node, int, error) {
	m := ifRe.FindStringSubmatch(tokens[i].content)
	cond, err := parseExpression(m[1])
	if err != nil {
		return nil, 0, err
	}
	body, i, err := parseNodes(tokens, i+1, ifElifElseEndifStop)
	if err != nil {
		return nil, 0, err
	}
	branches := []IfBranch{{Condition: cond, Body: body}}

	for i < len(tokens) && classifyTag(tokens[i].content) == "elif" {
		em := elifRe.FindStringSubmatch(tokens[i].content)
		cond2, err := parseExpression(em[1])
		if err != nil {
			return nil, 0, err
		}
		var body2 []Node
		body2, i, err = parseNodes(tokens, i+1, ifElifElseEndifStop)
		if err != nil {
			return nil, 0, err
		}
		branches = append(branches, IfBranch{Condition: cond2, Body: body2})
	}

	if i < len(tokens) && classifyTag(tokens[i].content) == "else" {
		var elseBody []Node
		elseBody, i, err = parseNodes(tokens, i+1, map[string]bool{"endif": true})
		if err != nil {
			return nil, 0, err
		}
		branches = append(branches, IfBranch{Condition: nil, Body: elseBody})
	}

	if !(i < len(tokens) && classifyTag(tokens[i].content) == "endif") {
		return nil, 0, newSyntaxError("Missing {%% endif %%}")
	}
	i++
	return IfNode{Branches: branches}, i, nil
}

func parseFor(tokens []rawToken, i int) (Node, int, error) {
	m := forRe.FindStringSubmatch(tokens[i].content)
	varName := m[1]
	iterable, err := parseExpression(m[2])
	if err != nil {
		return nil, 0, err
	}
	body, i, err := parseNodes(tokens, i+1, map[string]bool{"endfor": true})
	if err != nil {
		return nil, 0, err
	}
	if !(i < len(tokens) && classifyTag(tokens[i].content) == "endfor") {
		return nil, 0, newSyntaxError("Missing {%% endfor %%}")
	}
	i++
	return ForNode{VarName: varName, Iterable: iterable, Body: body}, i, nil
}

func parseBlockBody(body string) ([]Node, error) {
	tokens, err := tokenizeBody(body)
	if err != nil {
		return nil, err
	}
	tokens = stripCommentLines(tokens)
	tokens = dropComments(tokens)
	tokens = applyWhitespaceControl(tokens)
	nodes, end, err := parseNodes(tokens, 0, map[string]bool{})
	if err != nil {
		return nil, err
	}
	if end != len(tokens) {
		return nil, newSyntaxError("Unmatched control tag: {%% %s %%}", tokens[end].content)
	}
	return nodes, nil
}
