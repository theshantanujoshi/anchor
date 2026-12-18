package ast

// Backreference refers to a previously closed capture. Names retain source
// spelling; Index is the resolved numeric slot. IgnoreCase requires eligibility
// checking because project-v1 uses ASCII folding rather than backend folding.
type Backreference struct {
	Index      int
	Name       string
	IgnoreCase bool
}

func (*Backreference) node() {}

type Atomic struct{ Expr Node }

func (*Atomic) node() {}

type Possessive struct{ Expr Node }

func (*Possessive) node() {}

// Native preserves a runtime-validated external grammar without relabeling it as project AST.
type Native struct {
	Pattern, Flags, Profile string
	Captures, Depth         int
	Names                   map[string]int
}

func (*Native) node() {}

type Empty struct{}

func (*Empty) node() {}

// Children is the canonical source-order traversal for all composite nodes.
func Children(n Node) []Node {
	switch x := n.(type) {
	case *Group:
		return []Node{x.Expr}
	case *Lookahead:
		return []Node{x.Expr}
	case *Lookbehind:
		return []Node{x.Expr}
	case *Atomic:
		return []Node{x.Expr}
	case *Possessive:
		return []Node{x.Expr}
	case *Repeat:
		return []Node{x.Expr}
	case *Star:
		return []Node{x.Expr}
	case *Plus:
		return []Node{x.Expr}
	case *Question:
		return []Node{x.Expr}
	case *Concat:
		return []Node{x.Left, x.Right}
	case *Alternation:
		return []Node{x.Left, x.Right}
	default:
		return nil
	}
}

func Walk(n Node, visit func(Node)) {
	stack := []Node{n}
	for len(stack) > 0 {
		n = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		visit(n)
		children := Children(n)
		for i := len(children) - 1; i >= 0; i-- {
			stack = append(stack, children[i])
		}
	}
}
