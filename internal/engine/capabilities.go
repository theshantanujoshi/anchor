package engine

import "regex/ast"

func nullable(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.Group:
		return nullable(x.Expr)
	case *ast.Concat:
		return nullable(x.Left) && nullable(x.Right)
	case *ast.Alternation:
		return nullable(x.Left) || nullable(x.Right)
	case *ast.FlagDirective, *ast.Star, *ast.Question, *ast.StartAnchor, *ast.EndAnchor, *ast.Lookahead, *ast.Lookbehind, *ast.Boundary:
		return true
	case *ast.Plus:
		return nullable(x.Expr)
	case *ast.Repeat:
		return x.Min == 0 || nullable(x.Expr)
	}
	return false
}
func hasCapture(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.Group:
		return x.Index > 0 || hasCapture(x.Expr)
	case *ast.Concat:
		return hasCapture(x.Left) || hasCapture(x.Right)
	case *ast.Alternation:
		return hasCapture(x.Left) || hasCapture(x.Right)
	case *ast.Star:
		return hasCapture(x.Expr)
	case *ast.Question:
		return hasCapture(x.Expr)
	case *ast.Plus:
		return hasCapture(x.Expr)
	case *ast.Repeat:
		return hasCapture(x.Expr)
	case *ast.Lookbehind:
		return hasCapture(x.Expr)
	case *ast.Lookahead:
		return hasCapture(x.Expr)
	}
	return false
}
