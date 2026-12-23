package engine

import "github.com/theshantanujoshi/anchor/ast"

func nullable(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.Group:
		return nullable(x.Expr)
	case *ast.Atomic:
		return nullable(x.Expr)
	case *ast.Possessive:
		return nullable(x.Expr)
	case *ast.Concat:
		return nullable(x.Left) && nullable(x.Right)
	case *ast.Alternation:
		return nullable(x.Left) || nullable(x.Right)
	case *ast.Empty, *ast.Backreference, *ast.FlagDirective, *ast.Star, *ast.Question, *ast.StartAnchor, *ast.EndAnchor, *ast.Lookahead, *ast.Lookbehind, *ast.Boundary:
		return true
	case *ast.Plus:
		return nullable(x.Expr)
	case *ast.Repeat:
		return x.Min == 0 || nullable(x.Expr)
	}
	return false
}
func hasCapture(n ast.Node) bool {
	found := false
	ast.Walk(n, func(n ast.Node) {
		if g, ok := n.(*ast.Group); ok && g.Index > 0 {
			found = true
		}
	})
	return found
}
