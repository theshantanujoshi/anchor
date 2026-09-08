package ast

// Package ast defines the abstract syntax tree node types used
// by the regex parser. Each node implements the unexported
// `node()` method to satisfy the Node interface.

type Node interface { // Define the node interface that all AST nodes must implement.
	node()
}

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
	Expr Node
}

func (*Star) node() {}

type Plus struct {
	Expr Node
}

func (*Plus) node() {}

type Question struct {
	Expr Node
}

func (*Question) node() {}

// CharClass represents a character class such as [a-z0-9], matching
// any single rune contained in one of its ranges. If Negated is true,
// as in [^a-z0-9], it instead matches any rune not contained in one
// of its ranges.
type CharClass struct {
	Ranges  []CharRange
	Negated bool
}

func (*CharClass) node() {}

// CharRange represents an inclusive range of runes within a
// character class. A single character is represented as Lo == Hi.
type CharRange struct {
	Lo rune
	Hi rune
}

// StartAnchor represents the ^ assertion: matches at the start of
// the input without consuming any characters.
type StartAnchor struct{}

func (*StartAnchor) node() {}

// EndAnchor represents the $ assertion: matches at the end of the
// input without consuming any characters.
type EndAnchor struct{}

func (*EndAnchor) node() {}
