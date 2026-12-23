package nfa

// Package nfa contains a Compiler that converts AST nodes into NFA
// fragments used during regex compilation.

import (
	"fmt"

	"github.com/theshantanujoshi/anchor/ast"
)

// Compiler converts AST nodes into NFA fragments used during
// regex compilation.
type Compiler struct {
	builder *Builder
	groups  int
}

// fragment represents a small NFA with a single entry (`start`)
// and a single accept (`accept`) state used while composing
// larger NFAs from AST nodes.
type fragment struct {
	start  *State
	accept *State
}

func NewCompiler() *Compiler {
	return &Compiler{
		builder: NewBuilder(),
	}
}

// NewCompiler constructs and returns a ready-to-use Compiler.

func Compile(node ast.Node) (*NFA, error) {
	compiler := NewCompiler()
	return compiler.Compile(node)
}

// Compile converts the given AST node into an NFA. It returns the
// constructed NFA or an error if the AST contains unsupported nodes.
func (c *Compiler) Compile(node ast.Node) (*NFA, error) {
	if _, err := EstimateStates(node); err != nil {
		return nil, err
	}
	c.builder = NewBuilder()
	c.groups = 0
	stack := []ast.Node{node}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch x := n.(type) {
		case *ast.Group:
			if x.Index > c.groups {
				c.groups = x.Index
			}
			stack = append(stack, x.Expr)
		case *ast.Repeat:
			stack = append(stack, x.Expr)
		case *ast.Star:
			stack = append(stack, x.Expr)
		case *ast.Plus:
			stack = append(stack, x.Expr)
		case *ast.Question:
			stack = append(stack, x.Expr)
		case *ast.Concat:
			stack = append(stack, x.Left, x.Right)
		case *ast.Alternation:
			stack = append(stack, x.Left, x.Right)
		}
	}
	frag, err := c.compileNode(node)
	if err != nil {
		return nil, err
	}

	return &NFA{
		Groups: c.groups,
		Start:  frag.start,
		Accept: frag.accept,
	}, nil
}

// compileNode dispatches compilation based on the concrete AST node type.
func (c *Compiler) compileNode(node ast.Node) (fragment, error) {
	switch n := node.(type) {
	case *ast.Empty, *ast.FlagDirective:
		start, end := c.builder.NewState(), c.builder.NewState()
		AddEpsilon(start, end)
		return fragment{start: start, accept: end}, nil
	case *ast.Boundary:
		start, end := c.builder.NewState(), c.builder.NewState()
		kind := TransitionBoundary
		if n.Negative {
			kind = TransitionNonBoundary
		}
		start.Transitions = append(start.Transitions, Transition{Type: kind, To: end})
		return fragment{start: start, accept: end}, nil
	case *ast.Group:
		inner, err := c.compileNode(n.Expr)
		if err != nil {
			return fragment{}, err
		}
		if n.Index == 0 {
			return inner, nil
		}
		if n.Index > c.groups {
			c.groups = n.Index
		}
		start, end := c.builder.NewState(), c.builder.NewState()
		start.Capture = n.Index
		end.Capture = -n.Index
		AddEpsilon(start, inner.start)
		AddEpsilon(inner.accept, end)
		return fragment{start: start, accept: end}, nil
	case *ast.Repeat:
		return c.compileRepeat(n)
	case *ast.Literal:
		return c.compileLiteral(n), nil

	case *ast.Dot:
		return c.compileDot(), nil

	case *ast.CharClass:
		return c.compileCharClass(n), nil

	case *ast.StartAnchor:
		return c.compileStartAnchor(n.Multiline), nil

	case *ast.EndAnchor:
		return c.compileEndAnchor(n.Multiline), nil

	case *ast.Concat:
		return c.compileConcat(n)

	case *ast.Alternation:
		return c.compileAlternation(n)

	case *ast.Star:
		return c.compileStar(n)

	case *ast.Plus:
		return c.compilePlus(n)

	case *ast.Question:
		return c.compileQuestion(n)

	default:
		return fragment{}, fmt.Errorf("unsupported AST node: %T", node)
	}
}

// compileLiteral creates a fragment representing a single literal rune.
func (c *Compiler) compileLiteral(node *ast.Literal) fragment {
	start := c.builder.NewState()
	accept := c.builder.NewState()

	AddLiteral(start, accept, node.Value)

	return fragment{
		start:  start,
		accept: accept,
	}
}

// compileDot creates a fragment that matches any single rune (dot).
func (c *Compiler) compileDot() fragment {
	start := c.builder.NewState()
	accept := c.builder.NewState()

	AddAny(start, accept)

	return fragment{
		start:  start,
		accept: accept,
	}
}

// compileCharClass creates a fragment that matches any single rune
// contained in one of the character class's ranges.
func (c *Compiler) compileCharClass(node *ast.CharClass) fragment {
	start := c.builder.NewState()
	accept := c.builder.NewState()

	ranges := make([]Range, len(node.Ranges))
	for i, r := range node.Ranges {
		ranges[i] = Range{Lo: r.Lo, Hi: r.Hi}
	}

	AddCharClass(start, accept, ranges, node.Negated)

	return fragment{
		start:  start,
		accept: accept,
	}
}

// compileStartAnchor creates a fragment that matches the zero-width
// start-of-input position.
func (c *Compiler) compileStartAnchor(multiline bool) fragment {
	start := c.builder.NewState()
	accept := c.builder.NewState()

	AddStartAnchor(start, accept)
	start.Transitions[0].Multiline = multiline

	return fragment{
		start:  start,
		accept: accept,
	}
}

// compileEndAnchor creates a fragment that matches the zero-width
// end-of-input position.
func (c *Compiler) compileEndAnchor(multiline bool) fragment {
	start := c.builder.NewState()
	accept := c.builder.NewState()

	AddEndAnchor(start, accept)
	start.Transitions[0].Multiline = multiline

	return fragment{
		start:  start,
		accept: accept,
	}
}

// compileConcat combines two fragments by connecting the accept state
// of the left fragment to the start state of the right fragment with
// an epsilon transition, producing a new fragment that represents
// the concatenation of the two subexpressions.
func (c *Compiler) compileConcat(node *ast.Concat) (fragment, error) {
	left, err := c.compileNode(node.Left)
	if err != nil {
		return fragment{}, err
	}

	right, err := c.compileNode(node.Right)
	if err != nil {
		return fragment{}, err
	}

	// Use the builder helper to add an epsilon transition between
	// the two sub-fragments.
	AddEpsilon(left.accept, right.start)

	return fragment{
		start:  left.start,
		accept: right.accept,
	}, nil
}

func (c *Compiler) compileAlternation(node *ast.Alternation) (fragment, error) {
	left, err := c.compileNode(node.Left)
	if err != nil {
		return fragment{}, err
	}

	right, err := c.compileNode(node.Right)
	if err != nil {
		return fragment{}, err
	}

	start := c.builder.NewState()
	accept := c.builder.NewState()

	AddEpsilon(start, left.start)
	AddEpsilon(start, right.start)

	AddEpsilon(left.accept, accept)
	AddEpsilon(right.accept, accept)

	return fragment{
		start:  start,
		accept: accept,
	}, nil
}

func (c *Compiler) compileStar(node *ast.Star) (fragment, error) {
	inner, err := c.compileNode(node.Expr)
	if err != nil {
		return fragment{}, err
	}
	start, end := c.builder.NewState(), c.builder.NewState()
	addChoice(start, inner.start, end, node.Lazy)
	addChoice(inner.accept, inner.start, end, node.Lazy)
	return fragment{start: start, accept: end}, nil
}
func (c *Compiler) compilePlus(node *ast.Plus) (fragment, error) {
	inner, err := c.compileNode(node.Expr)
	if err != nil {
		return fragment{}, err
	}
	end := c.builder.NewState()
	addChoice(inner.accept, inner.start, end, node.Lazy)
	return fragment{start: inner.start, accept: end}, nil
}
func (c *Compiler) compileQuestion(node *ast.Question) (fragment, error) {
	inner, err := c.compileNode(node.Expr)
	if err != nil {
		return fragment{}, err
	}
	start, end := c.builder.NewState(), c.builder.NewState()
	addChoice(start, inner.start, end, node.Lazy)
	AddEpsilon(inner.accept, end)
	return fragment{start: start, accept: end}, nil
}
func addChoice(from, consume, exit *State, lazy bool) {
	if lazy {
		AddEpsilon(from, exit)
		AddEpsilon(from, consume)
	} else {
		AddEpsilon(from, consume)
		AddEpsilon(from, exit)
	}
}

// compileQuestion creates a fragment that matches zero or one
// occurrences of the inner expression (the `?` quantifier). It
// provides an epsilon path that bypasses the inner fragment.
