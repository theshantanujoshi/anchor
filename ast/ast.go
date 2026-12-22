package ast

// Package ast defines the abstract syntax tree node types used
// by the regex parser. Each node implements the unexported
// `node()` method to satisfy the Node interface.

type Node interface { // Define the node interface that all AST nodes must implement.
	node()
}

// Repeat represents inclusive bounds; Max == -1 means unbounded.
type Repeat struct {
	Lazy     bool
	Expr     Node
	Min, Max int
}

func (*Repeat) node() {}

// Group preserves source identity. Index is zero for noncapturing groups.
type Group struct {
	Flags      string // Source flag header for scoped, noncapturing groups.
	Name       string
	Expr       Node
	Index      int
	Start, End int
}

func (*Group) node() {}

// Lookbehind is a zero-width assertion over preceding input. Execution requires
// a fixed-width body; parsing preserves variable-width bodies for inspection.
type Lookbehind struct {
	Expr     Node
	Negative bool
}

func (*Lookbehind) node() {}

type Lookahead struct {
	Expr     Node
	Negative bool
}

func (*Lookahead) node() {}

// FlagDirective changes parsing flags for the rest of the enclosing group.
// Its execution is zero-width; effects are resolved in subsequent AST nodes.
type FlagDirective struct{ Spec string }

func (*FlagDirective) node() {}

type Boundary struct{ Negative bool }

func (*Boundary) node() {}

type Literal struct { // Defines literal AST node representing a literal character.
	Value rune
}

func (*Literal) node() {} // Implements the Node interface for the literal.
// Defines all stuff like Dot, Concat, Alternation, Star, Plus, Question, etc.
// In the lines given below by storing them then implementing the node interface.
type Dot struct{}

func (*Dot) node() {}

type Concat struct {
	Left  Node
	Right Node
}

func (*Concat) node() {}

type Alternation struct {
	Left  Node
	Right Node
}

func (*Alternation) node() {}

type Star struct {
	Lazy bool
	Expr Node
}

func (*Star) node() {}

type Plus struct {
	Lazy bool
	Expr Node
}

func (*Plus) node() {}

type Question struct {
	Lazy bool
	Expr Node
}

func (*Question) node() {}

// CharClass represents a character class such as [a-z0-9], matching
// any single rune contained in one of its ranges. If Negated is true,
// as in [^a-z0-9], it instead matches any rune not contained in one
// of its ranges.
type CharClass struct {
	Property string // Go Unicode property name, when sourced from a standalone property.
	Ranges   []CharRange
	Negated  bool
}

func (*CharClass) node() {}

// CharRange represents an inclusive range of runes within a
// character class. A single character is represented as Lo == Hi.
type CharRange struct {
	Lo rune `json:"lo"`
	Hi rune `json:"hi"`
}

// StartAnchor matches the start of input, or also just after LF when Multiline.
type StartAnchor struct{ Multiline bool }

func (*StartAnchor) node() {}

// EndAnchor matches the end of input, or also just before LF when Multiline.
type EndAnchor struct{ Multiline bool }

func (*EndAnchor) node() {}
