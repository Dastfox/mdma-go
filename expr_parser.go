package mdma

// Tokenizer and recursive-descent parser for expressions inside {{ }} / {% %}.
//
// Precedence, low to high: or > and > not > comparison > filter (|) > primary.

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

type tokenKind int

const (
	tokString tokenKind = iota
	tokNumber
	tokOp
	tokIdent
)

type token struct {
	kind  tokenKind
	value string
}

var (
	wsRe    = regexp.MustCompile(`^\s+`)
	tokenRe = regexp.MustCompile(`^(?:"(?:[^"\\]|\\.)*"` +
		`|-?\d+(?:\.\d+)?` +
		`|==|!=|>=|<=` +
		`|[><|,().\[\]]` +
		`|[A-Za-z_][A-Za-z0-9_]*)`)
)

var comparators = map[string]bool{"==": true, "!=": true, ">": true, ">=": true, "<": true, "<=": true}

func tokenize(src string) ([]token, error) {
	var tokens []token
	pos := 0
	n := len(src)
	for pos < n {
		if loc := wsRe.FindStringIndex(src[pos:]); loc != nil {
			pos += loc[1]
			if pos >= n {
				break
			}
		}
		loc := tokenRe.FindStringIndex(src[pos:])
		if loc == nil {
			end := pos + 20
			if end > n {
				end = n
			}
			return nil, newSyntaxError("Unexpected character in expression: %q", src[pos:end])
		}
		text := src[pos : pos+loc[1]]
		switch {
		case strings.HasPrefix(text, `"`):
			tokens = append(tokens, token{tokString, text})
		case text[0] == '-' || (text[0] >= '0' && text[0] <= '9'):
			tokens = append(tokens, token{tokNumber, text})
		case comparators[text]:
			tokens = append(tokens, token{tokOp, text})
		case len(text) == 1 && strings.ContainsRune("><|,().[]", rune(text[0])):
			tokens = append(tokens, token{tokOp, text})
		default:
			tokens = append(tokens, token{tokIdent, text})
		}
		pos += loc[1]
	}
	return tokens, nil
}

type exprParser struct {
	tokens []token
	pos    int
}

func (p *exprParser) peek() *token {
	if p.pos < len(p.tokens) {
		return &p.tokens[p.pos]
	}
	return nil
}

func (p *exprParser) advance() *token {
	t := p.peek()
	p.pos++
	return t
}

func (p *exprParser) isOp(value string) bool {
	t := p.peek()
	return t != nil && t.kind == tokOp && t.value == value
}

func (p *exprParser) expectOp(value string) error {
	t := p.advance()
	if t == nil || t.kind != tokOp || t.value != value {
		return newSyntaxError("Expected '%s' in expression", value)
	}
	return nil
}

func (p *exprParser) matchIdent(keyword string) bool {
	t := p.peek()
	if t != nil && t.kind == tokIdent && t.value == keyword {
		p.advance()
		return true
	}
	return false
}

func (p *exprParser) parse() (Expr, error) {
	expr, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.tokens) {
		return nil, newSyntaxError("Unexpected token in expression: %v", p.peek().value)
	}
	return expr, nil
}

func (p *exprParser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.matchIdent("or") {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = BinOp{Op: "or", Left: left, Right: right}
	}
	return left, nil
}

func (p *exprParser) parseAnd() (Expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.matchIdent("and") {
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = BinOp{Op: "and", Left: left, Right: right}
	}
	return left, nil
}

func (p *exprParser) parseNot() (Expr, error) {
	if p.matchIdent("not") {
		operand, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return Not{Operand: operand}, nil
	}
	return p.parseComparison()
}

func (p *exprParser) parseComparison() (Expr, error) {
	left, err := p.parseFilterExpr()
	if err != nil {
		return nil, err
	}
	t := p.peek()
	if t != nil && t.kind == tokOp && comparators[t.value] {
		p.advance()
		right, err := p.parseFilterExpr()
		if err != nil {
			return nil, err
		}
		return BinOp{Op: t.value, Left: left, Right: right}, nil
	}
	return left, nil
}

func (p *exprParser) parseFilterExpr() (Expr, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for p.isOp("|") {
		p.advance()
		nameTok := p.advance()
		if nameTok == nil || nameTok.kind != tokIdent {
			return nil, newSyntaxError("Expected filter name after '|'")
		}
		var args []Expr
		if p.isOp("(") {
			p.advance()
			if !p.isOp(")") {
				arg, err := p.parseOr()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
				for p.isOp(",") {
					p.advance()
					arg, err := p.parseOr()
					if err != nil {
						return nil, err
					}
					args = append(args, arg)
				}
			}
			if err := p.expectOp(")"); err != nil {
				return nil, err
			}
		}
		expr = FilterCall{Target: expr, Name: nameTok.value, Args: args}
	}
	return expr, nil
}

func (p *exprParser) parsePrimary() (Expr, error) {
	t := p.advance()
	if t == nil {
		return nil, newSyntaxError("Unexpected end of expression")
	}
	switch t.kind {
	case tokString:
		var s string
		if err := json.Unmarshal([]byte(t.value), &s); err != nil {
			return nil, newSyntaxError("Invalid string literal: %s", t.value)
		}
		return Literal{Value: s}, nil
	case tokNumber:
		f, err := strconv.ParseFloat(t.value, 64)
		if err != nil {
			return nil, newSyntaxError("Invalid number literal: %s", t.value)
		}
		return Literal{Value: f}, nil
	case tokOp:
		if t.value == "[" {
			var items []Expr
			if !p.isOp("]") {
				item, err := p.parseOr()
				if err != nil {
					return nil, err
				}
				items = append(items, item)
				for p.isOp(",") {
					p.advance()
					item, err := p.parseOr()
					if err != nil {
						return nil, err
					}
					items = append(items, item)
				}
			}
			if err := p.expectOp("]"); err != nil {
				return nil, err
			}
			return ArrayLiteral{Items: items}, nil
		}
	case tokIdent:
		if t.value == "true" {
			return Literal{Value: true}, nil
		}
		if t.value == "false" {
			return Literal{Value: false}, nil
		}
		path := []string{t.value}
		for p.isOp(".") {
			p.advance()
			nxt := p.advance()
			if nxt == nil || nxt.kind != tokIdent {
				return nil, newSyntaxError("Expected identifier after '.'")
			}
			path = append(path, nxt.value)
		}
		return Var{Path: path}, nil
	}
	return nil, newSyntaxError("Unexpected token in expression: %s", t.value)
}

func parseExpression(src string) (Expr, error) {
	if strings.TrimSpace(src) == "" {
		return nil, newSyntaxError("Empty expression")
	}
	tokens, err := tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &exprParser{tokens: tokens}
	return p.parse()
}
