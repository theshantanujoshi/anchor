// Package optimize contains semantic analyses only; source provenance and the
// original AST are never rewritten by the prefix filter.
package optimize

import "github.com/theshantanujoshi/anchor/ast"

func LiteralPrefix(node ast.Node) string { prefix, _ := literal(node, 0); return prefix }
func literal(node ast.Node, depth int) (string, bool) {
	if depth > 4096 {
		return "", false
	}
	switch n := node.(type) {
	case *ast.Literal:
		return string(n.Value), true
	case *ast.Group:
		return literal(n.Expr, depth+1)
	case *ast.Concat:
		a, all := literal(n.Left, depth+1)
		if !all {
			return a, false
		}
		b, all := literal(n.Right, depth+1)
		return a + b, all
	case *ast.Empty, *ast.FlagDirective:
		return "", true
	}
	return "", false
}
