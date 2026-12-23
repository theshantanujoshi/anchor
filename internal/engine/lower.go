package engine

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"strings"
)

// Lower translates supported AST semantics, never forwards unchecked source.
func Lower(node ast.Node) (string, error) { return lower(node, 0) }
func lower(node ast.Node, depth int) (string, error) {
	var repeated ast.Node
	switch n := node.(type) {
	case *ast.Star:
		repeated = n.Expr
	case *ast.Plus:
		repeated = n.Expr
	case *ast.Repeat:
		if n.Max < 0 || n.Max > 1 {
			repeated = n.Expr
		}
	}
	if repeated != nil && nullable(repeated) && hasCapture(repeated) {
		return "", &Error{Code: "unsupported_nullable_capture_loop"}
	}
	if depth > 4096 {
		return "", &Error{Code: "compile_depth_limit"}
	}
	child := func(n ast.Node) (string, error) { return lower(n, depth+1) }
	wrap := func(n ast.Node, suffix string) (string, error) { s, e := child(n); return "(?:" + s + ")" + suffix, e }
	var result string
	switch n := node.(type) {
	case *ast.Backreference:
		if n.IgnoreCase {
			return "", &Error{Code: "unsupported_reference_folding"}
		}
		result = fmt.Sprintf(`\k<%d>`, n.Index)
	case *ast.Atomic:
		s, e := child(n.Expr)
		if e != nil {
			return "", e
		}
		result = "(?>" + s + ")"
	case *ast.Possessive:
		s, e := child(n.Expr)
		if e != nil {
			return "", e
		}
		result = "(?>" + s + ")"
	case *ast.Empty, *ast.FlagDirective:
		result = "(?:)"
	case *ast.Literal:
		result = fmt.Sprintf(`\x{%X}`, n.Value)
	case *ast.Boundary:
		if n.Negative {
			result = `(?:(?<=[A-Za-z0-9_])(?=[A-Za-z0-9_])|(?<![A-Za-z0-9_])(?![A-Za-z0-9_]))`
		} else {
			result = `(?:(?<=[A-Za-z0-9_])(?![A-Za-z0-9_])|(?<![A-Za-z0-9_])(?=[A-Za-z0-9_]))`
		}
	case *ast.Dot:
		result = `(?s:.)`
	case *ast.StartAnchor:
		result = `\A`
		if n.Multiline {
			result = `(?:\A|(?<=\n))`
		}
	case *ast.EndAnchor:
		result = `\z`
		if n.Multiline {
			result = `(?:\z|(?=\n))`
		}
	case *ast.CharClass:
		var b strings.Builder
		b.WriteByte('[')
		if n.Negated {
			b.WriteByte('^')
		}
		for _, r := range n.Ranges {
			fmt.Fprintf(&b, `\x{%X}`, r.Lo)
			if r.Hi != r.Lo {
				fmt.Fprintf(&b, `-\x{%X}`, r.Hi)
			}
		}
		b.WriteByte(']')
		result = b.String()
	case *ast.Concat:
		a, e := child(n.Left)
		if e != nil {
			return "", e
		}
		b, e := child(n.Right)
		if e != nil {
			return "", e
		}
		result = a + b
	case *ast.Alternation:
		a, e := child(n.Left)
		if e != nil {
			return "", e
		}
		b, e := child(n.Right)
		if e != nil {
			return "", e
		}
		result = "(?:" + a + "|" + b + ")"
	case *ast.Group:
		if n.Index > 0 {
			s, e := child(n.Expr)
			return "(" + s + ")", e
		}
		return wrap(n.Expr, "")
	case *ast.Star:
		suffix := "*"
		if n.Lazy {
			suffix += "?"
		}
		return wrap(n.Expr, suffix)
	case *ast.Plus:
		suffix := "+"
		if n.Lazy {
			suffix += "?"
		}
		return wrap(n.Expr, suffix)
	case *ast.Question:
		suffix := "?"
		if n.Lazy {
			suffix += "?"
		}
		return wrap(n.Expr, suffix)
	case *ast.Repeat:
		suffix := fmt.Sprintf("{%d,%d}", n.Min, n.Max)
		if n.Max < 0 {
			suffix = fmt.Sprintf("{%d,}", n.Min)
		}
		if n.Lazy {
			suffix += "?"
		}
		return wrap(n.Expr, suffix)
	case *ast.Lookbehind:
		if _, ok := ast.FixedWidth(n.Expr); !ok {
			return "", &Error{Code: "unsupported_lookbehind_width"}
		}
		s, e := child(n.Expr)
		if e != nil {
			return "", e
		}
		prefix := "(?<="
		if n.Negative {
			prefix = "(?<!"
		}
		result = prefix + s + ")"
	case *ast.Lookahead:
		s, e := child(n.Expr)
		if e != nil {
			return "", e
		}
		prefix := "(?="
		if n.Negative {
			prefix = "(?!"
		}
		result = prefix + s + ")"
	default:
		return "", &Error{Code: "unsupported_node"}
	}
	if len(result) > 4096 {
		return "", &Error{Code: "lowered_pattern_limit"}
	}
	return result, nil
}
