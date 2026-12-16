package ast

func HasLazy(node Node) bool {
	lazy := false
	Walk(node, func(n Node) {
		switch x := n.(type) {
		case *Star:
			lazy = lazy || x.Lazy
		case *Plus:
			lazy = lazy || x.Lazy
		case *Question:
			lazy = lazy || x.Lazy
		case *Repeat:
			lazy = lazy || x.Lazy
		}
	})
	return lazy
}
