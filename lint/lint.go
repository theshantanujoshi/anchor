// Package lint reports conservative, advisory AST findings. It is not a ReDoS
// proof or a substitute for backend budgets.
package lint

import (
	"errors"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
)

type Finding struct {
	Code     string    `json:"code"`
	Severity string    `json:"severity"`
	Span     *ast.Span `json:"span"`
	Message  string    `json:"message"`
}

func Check(source string, options parser.Options) ([]Finding, error) {
	d, e := parser.ParseDocument(source, options)
	if e != nil {
		var diag *parser.Diagnostic
		if errors.As(e, &diag) {
			return []Finding{{Code: diag.Code, Severity: "error", Span: &ast.Span{Start: diag.Start, End: diag.End}, Message: diag.Message}}, nil
		}
		return nil, e
	}
	out := []Finding{}
	var walk func(ast.JSONNode, bool)
	walk = func(n ast.JSONNode, repeating bool) {
		repeat := n.Kind == "Repeat" || n.Kind == "Plus" || n.Kind == "Star" || n.Kind == "Question"
		if repeat && repeating {
			out = append(out, Finding{Code: "nested_repetition", Severity: "warning", Span: n.Span, Message: "Nested repetition may increase backtracking work; use execution budgets."})
		}
		if n.Kind == "CharClass" {
			if ranges, ok := n.Attributes["ranges"].([]ast.CharRange); ok {
				for _, r := range ranges {
					if r.Lo == 'A' && r.Hi == 'z' {
						out = append(out, Finding{Code: "ascii_punctuation_range", Severity: "warning", Span: n.Span, Message: "A-z includes punctuation between uppercase and lowercase letters."})
					}
				}
			}
			if n.Span != nil {
				raw := source[n.Span.Start:n.Span.End]
				if strings.HasPrefix(raw, `\w`) || strings.HasPrefix(raw, `\d`) {
					out = append(out, Finding{Code: "ascii_shorthand", Severity: "info", Span: n.Span, Message: "Project/Go shorthands are ASCII; use an explicit Unicode property when required."})
				}
			}
		}
		if n.Kind == "Native" {
			out = append(out, Finding{Code: "native_lint_unavailable", Severity: "info", Span: n.Span, Message: "Grammar is validated natively; structural lint rules are unavailable for this profile."})
		}
		for _, c := range n.Children {
			walk(c, repeating || repeat)
		}
	}
	walk(d.Root, false)
	return out, nil
}
