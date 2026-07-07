// Package mdma is a from-scratch Go implementation of the MDMA templating
// language: a typed Markdown templating format for generating one or more
// Markdown strings from a declared @inputs schema.
//
// See https://dastfox.github.io/mdma/ for the full language specification.
// This package mirrors python-mdma and typescript-mdma module-for-module.
package mdma

// InputDecl is a single @inputs declaration.
type InputDecl struct {
	Name       string
	Type       string // one of: string, string[], number, number[], boolean, object, object[]
	HasDefault bool
	Default    any
}

// Block is a single parsed <name> block.
type Block struct {
	Name           string
	MultipleVar    string // "" if this isn't a `multiple` block
	MultipleSource string
	NameExpr       Expr // non-nil only alongside MultipleVar
	Body           []Node
}

// ParsedTemplate is the result of ParseFile: an @inputs schema plus the
// file's blocks, in declaration order.
type ParsedTemplate struct {
	Inputs []InputDecl
	Blocks []Block
}

// --- Expression AST ---------------------------------------------------

// Expr is an expression AST node: Literal, ArrayLiteral, Var, Not, BinOp, or FilterCall.
type Expr interface{ exprNode() }

// Literal is a string, number, or boolean literal.
type Literal struct{ Value any }

// ArrayLiteral is an `[a, b, ...]` expression.
type ArrayLiteral struct{ Items []Expr }

// Var is a dotted identifier chain, e.g. `entry.version` -> ["entry", "version"].
type Var struct{ Path []string }

// Not is a `not <operand>` expression.
type Not struct{ Operand Expr }

// BinOp is a binary `and`/`or`/comparison expression.
type BinOp struct {
	Op          string // "and" | "or" | "==" | "!=" | ">" | ">=" | "<" | "<="
	Left, Right Expr
}

// FilterCall is a `target | name(args...)` expression.
type FilterCall struct {
	Target Expr
	Name   string
	Args   []Expr
}

func (Literal) exprNode()      {}
func (ArrayLiteral) exprNode() {}
func (Var) exprNode()          {}
func (Not) exprNode()          {}
func (BinOp) exprNode()        {}
func (FilterCall) exprNode()   {}

// --- Block-body AST -----------------------------------------------------

// Node is a block-body AST node: TextNode, ExprNode, IfNode, or ForNode.
type Node interface{ nodeNode() }

// TextNode is literal output text.
type TextNode struct{ Text string }

// ExprNode is a `{{ expr }}` interpolation.
type ExprNode struct{ Expr Expr }

// IfBranch is one `if`/`elif`/`else` arm. Condition is nil for the else arm.
type IfBranch struct {
	Condition Expr
	Body      []Node
}

// IfNode is an `{% if %}...{% elif %}...{% else %}...{% endif %}` chain,
// flattened into an ordered list of branches evaluated top-to-bottom.
type IfNode struct{ Branches []IfBranch }

// ForNode is a `{% for var in iterable %}...{% endfor %}` loop.
type ForNode struct {
	VarName  string
	Iterable Expr
	Body     []Node
}

func (TextNode) nodeNode() {}
func (ExprNode) nodeNode() {}
func (IfNode) nodeNode()   {}
func (ForNode) nodeNode()  {}
