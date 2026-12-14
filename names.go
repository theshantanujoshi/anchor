package regex

import "regex/ast"

func collectNames(node ast.Node) map[string]int {
	names := map[string]int{}
	stack := []ast.Node{node}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch x := n.(type) {
		case *ast.Group:
			if x.Name != "" {
				names[x.Name] = x.Index
			}
			stack = append(stack, x.Expr)
		case *ast.Lookbehind:
			stack = append(stack, x.Expr)
		case *ast.Lookahead:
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
	return names
}
