package ast

// MaxLookbehindWidth bounds width arithmetic by the public input-byte budget.
// A body needing more runes cannot fit in an accepted input.
const MaxLookbehindWidth = 1 << 20

// FixedWidth returns a proven, bounded consumption width in runes. False means
// variable, unknown, excessively deep, or over budget; assertions consume zero.
func FixedWidth(node Node) (int, bool) { return fixedWidth(node, 0) }

func fixedWidth(node Node, depth int) (int, bool) {
	if depth > 4096 {
		return 0, false
	}
	child := func(n Node) (int, bool) { return fixedWidth(n, depth+1) }
	switch n := node.(type) {
	case *Literal, *Dot, *CharClass:
		return 1, true
	case *StartAnchor, *EndAnchor, *Boundary, *FlagDirective, *Lookahead, *Lookbehind:
		return 0, true
	case *Atomic:
		return child(n.Expr)
	case *Possessive:
		return child(n.Expr)
	case *Group:
		return child(n.Expr)
	case *Concat:
		a, aok := child(n.Left)
		b, bok := child(n.Right)
		if !aok || !bok || a > MaxLookbehindWidth-b {
			return 0, false
		}
		return a + b, true
	case *Alternation:
		a, aok := child(n.Left)
		b, bok := child(n.Right)
		return a, aok && bok && a == b
	case *Repeat:
		if n.Min < 0 || n.Max < -1 || (n.Max >= 0 && n.Max < n.Min) {
			return 0, false
		}
		if n.Max == 0 {
			return 0, true
		}
		w, ok := child(n.Expr)
		if !ok {
			return 0, false
		}
		if w == 0 {
			return 0, true
		}
		if n.Min != n.Max || n.Min > MaxLookbehindWidth/w {
			return 0, false
		}
		return w * n.Min, true
	case *Star:
		w, ok := child(n.Expr)
		return 0, ok && w == 0
	case *Plus:
		w, ok := child(n.Expr)
		return 0, ok && w == 0
	case *Question:
		w, ok := child(n.Expr)
		return 0, ok && w == 0
	default:
		return 0, false
	}
}
