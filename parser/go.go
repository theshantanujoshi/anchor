package parser

import (
	"github.com/theshantanujoshi/anchor/ast"
	"regexp/syntax"
)

// goAST uses the pinned standard-library parser as the authoritative Go grammar.
// Syntax has already validated repetition, UTF-8, names and escape ambiguity.
func goAST(pattern string) (ast.Node, error) {
	re, e := syntax.Parse(pattern, syntax.Perl)
	if e != nil {
		return nil, &Diagnostic{Code: "invalid_go_syntax", End: len(pattern), Message: e.Error()}
	}
	return fromGo(re), nil
}
func fromGo(re *syntax.Regexp) ast.Node {
	child := func() ast.Node { return fromGo(re.Sub[0]) }
	join := func(alternate bool) ast.Node {
		if len(re.Sub) == 0 {
			return &ast.Empty{}
		}
		n := fromGo(re.Sub[0])
		for _, s := range re.Sub[1:] {
			if alternate {
				n = &ast.Alternation{Left: n, Right: fromGo(s)}
			} else {
				n = &ast.Concat{Left: n, Right: fromGo(s)}
			}
		}
		return n
	}
	lazy := re.Flags&syntax.NonGreedy != 0
	switch re.Op {
	case syntax.OpEmptyMatch:
		return &ast.Empty{}
	case syntax.OpLiteral:
		var n ast.Node
		for _, r := range re.Rune {
			var part ast.Node = &ast.Literal{Value: r}
			if re.Flags&syntax.FoldCase != 0 {
				part = unicodeFold(&ast.CharClass{Ranges: []ast.CharRange{{Lo: r, Hi: r}}})
			}
			if n == nil {
				n = part
			} else {
				n = &ast.Concat{Left: n, Right: part}
			}
		}
		if n == nil {
			return &ast.Empty{}
		}
		return n
	case syntax.OpCharClass:
		rs := []ast.CharRange{}
		for i := 0; i < len(re.Rune); i += 2 {
			rs = append(rs, ast.CharRange{Lo: re.Rune[i], Hi: re.Rune[i+1]})
		}
		return &ast.CharClass{Ranges: rs}
	case syntax.OpAnyChar:
		return &ast.Dot{}
	case syntax.OpAnyCharNotNL:
		return &ast.CharClass{Ranges: []ast.CharRange{{Lo: '\n', Hi: '\n'}}, Negated: true}
	case syntax.OpBeginLine:
		return &ast.StartAnchor{Multiline: true}
	case syntax.OpEndLine:
		return &ast.EndAnchor{Multiline: true}
	case syntax.OpBeginText:
		return &ast.StartAnchor{}
	case syntax.OpEndText:
		return &ast.EndAnchor{}
	case syntax.OpWordBoundary:
		return &ast.Boundary{}
	case syntax.OpNoWordBoundary:
		return &ast.Boundary{Negative: true}
	case syntax.OpCapture:
		return &ast.Group{Expr: child(), Index: re.Cap, Name: re.Name, Start: -1, End: -1}
	case syntax.OpStar:
		return &ast.Star{Expr: child(), Lazy: lazy}
	case syntax.OpPlus:
		return &ast.Plus{Expr: child(), Lazy: lazy}
	case syntax.OpQuest:
		return &ast.Question{Expr: child(), Lazy: lazy}
	case syntax.OpRepeat:
		return &ast.Repeat{Expr: child(), Min: re.Min, Max: re.Max, Lazy: lazy}
	case syntax.OpConcat:
		return join(false)
	case syntax.OpAlternate:
		return join(true)
	default:
		return &ast.CharClass{} // OpNoMatch is an empty, non-negated set.
	}
}
