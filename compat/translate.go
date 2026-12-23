// Package compat translates only a bounded, regular project/Go subset whose
// resolved character semantics can be retained. It never delegates lossy casts.
package compat

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
)

type Finding struct {
	Status string    `json:"status"`
	Kind   string    `json:"kind"`
	Span   *ast.Span `json:"span"`
	Reason string    `json:"reason"`
}
type Report struct {
	Source     parser.Dialect `json:"source"`
	Target     parser.Dialect `json:"target"`
	Findings   []Finding      `json:"findings"`
	Compatible bool           `json:"compatible"`
}
type Translation struct {
	Pattern string         `json:"pattern"`
	Options parser.Options `json:"options"`
	Policy  string         `json:"policy"`
}

func Check(source string, options parser.Options, target parser.Dialect) (Report, error) {
	d, e := parser.ParseDocument(source, options)
	if e != nil {
		return Report{}, e
	}
	r := Report{Source: parser.Dialect(d.Dialect), Target: target, Compatible: true, Findings: []Finding{}}
	var walk func(ast.JSONNode)
	walk = func(n ast.JSONNode) {
		status, reason := "compatible", "Resolved regular semantics can be retained."
		switch n.Kind {
		case "Lookahead", "Lookbehind", "Backreference", "Atomic", "Possessive":
			status, reason = "incompatible", "Advanced behavior is outside the certified translator."
		case "Native":
			status, reason = "uncertain", "External native grammar is not decomposed for translation."
		case "Empty":
			if target == parser.Project {
				status, reason = "incompatible", "Project syntax excludes empty bodies."
			}
		}
		if target != parser.Project && target != parser.Go {
			status, reason = "uncertain", "Target lacks a certified translation path."
		}
		if status != "compatible" {
			r.Compatible = false
		}
		r.Findings = append(r.Findings, Finding{Status: status, Kind: n.Kind, Span: n.Span, Reason: reason})
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(d.Root)
	return r, nil
}
func Translate(source string, options parser.Options, target parser.Dialect) (Translation, error) {
	r, e := Check(source, options, target)
	if e != nil {
		return Translation{}, e
	}
	if !r.Compatible {
		return Translation{}, fmt.Errorf("unsupported_translation")
	}
	n, e := parser.Parse(source, options)
	if e != nil {
		return Translation{}, e
	}
	s, e := emit(n, 0)
	if e != nil {
		return Translation{}, e
	}
	if len(s) > 4096 {
		return Translation{}, fmt.Errorf("translation_output_limit")
	}
	opts := parser.Options{Dialect: target}
	if _, e = parser.Parse(s, opts); e != nil {
		return Translation{}, fmt.Errorf("unproven_translation: %w", e)
	}
	return Translation{Pattern: s, Options: opts, Policy: "leftmost-first"}, nil
}
func emit(n ast.Node, depth int) (string, error) {
	if depth > 4096 {
		return "", fmt.Errorf("translation_depth_limit")
	}
	child := func(n ast.Node) (string, error) { return emit(n, depth+1) }
	wrap := func(n ast.Node, suffix string) (string, error) { s, e := child(n); return "(?:" + s + ")" + suffix, e }
	switch x := n.(type) {
	case *ast.Literal:
		return fmt.Sprintf(`\x{%X}`, x.Value), nil
	case *ast.Dot:
		return `(?s:.)`, nil
	case *ast.CharClass:
		var b strings.Builder
		b.WriteByte('[')
		if x.Negated {
			b.WriteByte('^')
		}
		if len(x.Ranges) == 0 {
			return "", fmt.Errorf("unsupported_translation")
		}
		for _, r := range x.Ranges {
			fmt.Fprintf(&b, `\x{%X}`, r.Lo)
			if r.Lo != r.Hi {
				fmt.Fprintf(&b, `-\x{%X}`, r.Hi)
			}
		}
		b.WriteByte(']')
		return b.String(), nil
	case *ast.Concat:
		a, e := child(x.Left)
		if e != nil {
			return "", e
		}
		b, e := child(x.Right)
		return a + b, e
	case *ast.Alternation:
		a, e := child(x.Left)
		if e != nil {
			return "", e
		}
		b, e := child(x.Right)
		return "(?:" + a + "|" + b + ")", e
	case *ast.Group:
		s, e := child(x.Expr)
		if x.Index == 0 {
			return "(?:" + s + ")", e
		}
		if x.Name != "" {
			return "(?<" + x.Name + ">" + s + ")", e
		}
		return "(" + s + ")", e
	case *ast.Star:
		s := "*"
		if x.Lazy {
			s += "?"
		}
		return wrap(x.Expr, s)
	case *ast.Plus:
		s := "+"
		if x.Lazy {
			s += "?"
		}
		return wrap(x.Expr, s)
	case *ast.Question:
		s := "?"
		if x.Lazy {
			s += "?"
		}
		return wrap(x.Expr, s)
	case *ast.Repeat:
		s := fmt.Sprintf("{%d,%d}", x.Min, x.Max)
		if x.Max < 0 {
			s = fmt.Sprintf("{%d,}", x.Min)
		}
		if x.Lazy {
			s += "?"
		}
		return wrap(x.Expr, s)
	case *ast.StartAnchor:
		if x.Multiline {
			return `(?m:^)`, nil
		}
		return `\A`, nil
	case *ast.EndAnchor:
		if x.Multiline {
			return `(?m:$)`, nil
		}
		return `\z`, nil
	case *ast.Boundary:
		if x.Negative {
			return `\B`, nil
		}
		return `\b`, nil
	case *ast.FlagDirective:
		return `(?s)`, nil // Every consuming/assertion node already carries resolved semantics.
	case *ast.Empty:
		return `(?:)`, nil
	default:
		return "", fmt.Errorf("unsupported_translation")
	}
}
