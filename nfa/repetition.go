package nfa

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
)

// Preflight limits expansion before allocating states, including nested repeats.
const MaxStates = 100000

// EstimateStates checks the same expansion budget used by Compile without allocating an NFA.
func EstimateStates(node ast.Node) (int, error) {
	states, e := stateCost(node, 0)
	if e != nil {
		return 0, e
	}
	groups := 0
	ast.Walk(node, func(n ast.Node) {
		if g, ok := n.(*ast.Group); ok && g.Index > groups {
			groups = g.Index
		}
	})
	if groups > 0 && states > (4<<20)/(2*(groups+1)) {
		return 0, fmt.Errorf("capture_state_limit")
	}
	return states, nil
}

func stateCost(node ast.Node, depth int) (int, error) {
	if depth > 4096 {
		return 0, fmt.Errorf("compile depth limit exceeded")
	}
	child := func(n ast.Node) (int, error) { return stateCost(n, depth+1) }
	cost := 2
	switch n := node.(type) {
	case *ast.Native:
		return 0, fmt.Errorf("external grammar requires its certified backend")
	case *ast.Backreference, *ast.Atomic, *ast.Possessive:
		return 0, fmt.Errorf("advanced feature requires advanced execution")
	case *ast.Lookbehind:
		return 0, fmt.Errorf("lookbehind requires advanced execution")
	case *ast.Lookahead:
		return 0, fmt.Errorf("lookahead requires advanced execution")
	case *ast.Group:
		a, e := child(n.Expr)
		if e != nil {
			return 0, e
		}
		cost = a
		if n.Index > 0 {
			cost += 2
		}
	case *ast.Concat:
		a, e := child(n.Left)
		if e != nil {
			return 0, e
		}
		b, e := child(n.Right)
		if e != nil {
			return 0, e
		}
		cost = a + b
	case *ast.Alternation:
		a, e := child(n.Left)
		if e != nil {
			return 0, e
		}
		b, e := child(n.Right)
		if e != nil {
			return 0, e
		}
		cost = a + b + 2
	case *ast.Star:
		a, e := child(n.Expr)
		if e != nil {
			return 0, e
		}
		cost = a + 2
	case *ast.Plus:
		a, e := child(n.Expr)
		if e != nil {
			return 0, e
		}
		cost = a + 1
	case *ast.Question:
		a, e := child(n.Expr)
		if e != nil {
			return 0, e
		}
		cost = a + 2
	case *ast.Repeat:
		if n.Min < 0 || n.Min > 1000 || n.Max < -1 || n.Max > 1000 || (n.Max >= 0 && n.Max < n.Min) {
			return 0, fmt.Errorf("invalid repetition bounds")
		}
		a, e := child(n.Expr)
		if e != nil {
			return 0, e
		}
		if n.Max < 0 {
			cost = 2 + n.Min*a + a + 2
		} else {
			cost = 2 + n.Min*a + (n.Max-n.Min)*(a+2)
		}
	}
	if cost > MaxStates {
		return 0, fmt.Errorf("compiled state limit exceeded (%d)", MaxStates)
	}
	return cost, nil
}

func (c *Compiler) compileRepeat(n *ast.Repeat) (fragment, error) {
	start := c.builder.NewState()
	end := c.builder.NewState()
	AddEpsilon(start, end)
	result := fragment{start: start, accept: end}
	appendNode := func(node ast.Node) error {
		f, err := c.compileNode(node)
		if err != nil {
			return err
		}
		AddEpsilon(result.accept, f.start)
		result.accept = f.accept
		return nil
	}
	for i := 0; i < n.Min; i++ {
		if err := appendNode(n.Expr); err != nil {
			return fragment{}, err
		}
	}
	if n.Max < 0 {
		if err := appendNode(&ast.Star{Expr: n.Expr, Lazy: n.Lazy}); err != nil {
			return fragment{}, err
		}
	} else {
		for i := n.Min; i < n.Max; i++ {
			if err := appendNode(&ast.Question{Expr: n.Expr, Lazy: n.Lazy}); err != nil {
				return fragment{}, err
			}
		}
	}
	return result, nil
}
