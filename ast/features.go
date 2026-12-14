package ast

// HasLazy reports a repetition preference that requires leftmost-first policy.
func HasLazy(node Node) bool {
	stack := []Node{node}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch x := n.(type) {
		case *Star:
			if x.Lazy {
				return true
			}
			stack = append(stack, x.Expr)
		case *Plus:
			if x.Lazy {
				return true
			}
			stack = append(stack, x.Expr)
		case *Question:
			if x.Lazy {
				return true
			}
			stack = append(stack, x.Expr)
		case *Repeat:
			if x.Lazy {
				return true
			}
			stack = append(stack, x.Expr)
		case *Group:
			stack = append(stack, x.Expr)
		case *Lookbehind:
			stack = append(stack, x.Expr)
		case *Lookahead:
			stack = append(stack, x.Expr)
		case *Concat:
			stack = append(stack, x.Left, x.Right)
		case *Alternation:
			stack = append(stack, x.Left, x.Right)
		}
	}
	return false
}
