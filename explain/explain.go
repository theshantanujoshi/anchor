// Package explain renders deterministic semantic descriptions without services.
package explain

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/analysis"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
)

type Step struct {
	Kind     string    `json:"kind"`
	Text     string    `json:"text"`
	Span     *ast.Span `json:"span"`
	Children []Step    `json:"children,omitempty"`
}
type Explanation struct {
	Dialect      string          `json:"dialect"`
	Root         Step            `json:"root"`
	Capabilities analysis.Report `json:"capabilities"`
}

func Describe(source string, options parser.Options) (Explanation, error) {
	d, e := parser.ParseDocument(source, options)
	if e != nil {
		return Explanation{}, e
	}
	r, e := analysis.Analyze(source, options)
	return Explanation{Dialect: d.Dialect, Root: describe(d.Root), Capabilities: r}, e
}
func describe(n ast.JSONNode) Step {
	descriptions := map[string]string{"Literal": "Match a literal scalar.", "Dot": "Match any scalar including LF.", "Concat": "Match the children in sequence.", "Alternation": "Choose an alternative in source order under First policy.", "CharClass": "Match one scalar from the resolved ranges (complement when negated).", "Group": "Retain group identity; positive indices allocate capture slots.", "Repeat": "Repeat within the declared inclusive bounds.", "Star": "Repeat zero or more times.", "Plus": "Repeat one or more times.", "Question": "Match zero or one occurrence.", "Boundary": "Assert the selected profile's word/nonword boundary.", "StartAnchor": "Assert input start; with multiline, also a line start.", "EndAnchor": "Assert input end; with multiline, also a line end.", "Lookahead": "Assert ahead without consuming input; polarity is explicit.", "Lookbehind": "Assert behind without consuming input; project execution requires fixed width.", "Atomic": "Commit the internal choice after this group succeeds.", "Possessive": "Commit all repetition consumption.", "Backreference": "Match the text in the referenced participating capture.", "FlagDirective": "Change lexical flags for the rest of the enclosing group.", "Empty": "Match zero characters.", "Native": "Retain the native profile grammar and flags; check execution eligibility separately."}
	text, ok := descriptions[n.Kind]
	if !ok {
		text = "Unsupported node: semantic explanation unavailable."
	}
	if len(n.Attributes) > 0 {
		text += " Attributes: " + fmt.Sprint(n.Attributes)
	}
	s := Step{Kind: n.Kind, Text: text, Span: n.Span}
	for _, c := range n.Children {
		s.Children = append(s.Children, describe(c))
	}
	return s
}
func (e Explanation) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Dialect: %s\n", e.Dialect)
	var walk func(Step, int)
	walk = func(s Step, d int) {
		fmt.Fprintf(&b, "%s%s: %s\n", strings.Repeat("  ", d), s.Kind, s.Text)
		for _, c := range s.Children {
			walk(c, d+1)
		}
	}
	walk(e.Root, 0)
	fmt.Fprintf(&b, "Execution: %t via %s. %s\n", e.Capabilities.ExecutionEligible, e.Capabilities.ExecutionBackend, e.Capabilities.ExecutionReason)
	return b.String()
}
