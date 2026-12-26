// Package analysis reports pattern features and current execution capabilities.
package analysis

import (
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/internal/engine"
	"github.com/theshantanujoshi/anchor/nfa"
	"github.com/theshantanujoshi/anchor/parser"
	"sort"
)

type Report struct {
	NFACaptureHistory bool           `json:"nfa_capture_history"`
	ExecutionEligible bool           `json:"execution_eligible"`
	ExecutionBackend  string         `json:"execution_backend"`
	ExecutionReason   string         `json:"execution_reason"`
	UnicodeVersion    string         `json:"unicode_version"`
	CaptureHistory    bool           `json:"capture_history"`
	CapturePolicy     string         `json:"capture_policy"`
	AdvancedEligible  bool           `json:"advanced_eligible"`
	AdvancedReason    string         `json:"advanced_reason"`
	Dialect           parser.Dialect `json:"dialect"`
	Features          []string       `json:"features"`
	Captures          int            `json:"capture_groups"`
	CaptureResults    bool           `json:"capture_results"`
	NFAEligible       bool           `json:"nfa_eligible"`
	EstimatedStates   int            `json:"estimated_states"`
	MatchPolicy       string         `json:"match_policy"`
	Reason            string         `json:"reason"`
}

// Analyze parses with the requested limits and walks the AST, never pattern substrings.
func Analyze(pattern string, options parser.Options) (Report, error) {
	if options.Dialect == "" {
		options.Dialect = parser.Project
	}
	r := Report{UnicodeVersion: parser.UnicodeVersion, Dialect: options.Dialect, Features: []string{}, MatchPolicy: "leftmost-longest", CapturePolicy: "final participating capture; failed branches roll back; lookbehind evaluates right-to-left"}
	node, err := parser.Parse(pattern, options)
	if err != nil {
		return r, err
	}
	features := map[string]bool{}
	stack := []ast.Node{node}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch x := n.(type) {
		case *ast.Native:
			features["native_grammar"] = true
			r.Captures = x.Captures
		case *ast.Backreference:
			features["backreferences"] = true
		case *ast.Atomic:
			features["atomic_groups"] = true
			stack = append(stack, x.Expr)
		case *ast.Possessive:
			features["possessive_repetition"] = true
			stack = append(stack, x.Expr)
		case *ast.FlagDirective:
			features["flags"] = true
		case *ast.Boundary:
			features["word_boundaries"] = true
		case *ast.Lookbehind:
			features["lookbehind"] = true
			stack = append(stack, x.Expr)
		case *ast.Lookahead:
			features["lookahead"] = true
			stack = append(stack, x.Expr)
		case *ast.Group:
			if x.Flags != "" {
				features["flags"] = true
			}
			if x.Name != "" {
				features["named_groups"] = true
			}
			features["groups"] = true
			if x.Index > 0 {
				r.Captures++
			}
			stack = append(stack, x.Expr)
		case *ast.Repeat:
			if x.Lazy {
				features["lazy_repetition"] = true
			}
			features["bounded_repetition"] = true
			stack = append(stack, x.Expr)
		case *ast.Star:
			if x.Lazy {
				features["lazy_repetition"] = true
			}
			features["repetition"] = true
			stack = append(stack, x.Expr)
		case *ast.Plus:
			if x.Lazy {
				features["lazy_repetition"] = true
			}
			features["repetition"] = true
			stack = append(stack, x.Expr)
		case *ast.Question:
			if x.Lazy {
				features["lazy_repetition"] = true
			}
			features["repetition"] = true
			stack = append(stack, x.Expr)
		case *ast.Concat:
			stack = append(stack, x.Left, x.Right)
		case *ast.Alternation:
			features["alternation"] = true
			stack = append(stack, x.Left, x.Right)
		case *ast.CharClass:
			if x.Property != "" {
				features["unicode_properties"] = true
			}
			features["character_classes"] = true
		case *ast.StartAnchor, *ast.EndAnchor:
			features["anchors"] = true
		case *ast.Dot:
			features["wildcard"] = true
		case *ast.Literal:
			features["literals"] = true
		}
	}
	for feature := range features {
		r.Features = append(r.Features, feature)
	}
	sort.Strings(r.Features)
	if options.Dialect == parser.PCRE2Native {
		r.ExecutionEligible = true
		r.ExecutionBackend = "pcre2-native"
		r.ExecutionReason = "PCRE2 10.47 interpreter with native spans and match/depth/heap budgets"
		r.MatchPolicy = "leftmost-first"
		r.CaptureResults = true
		r.AdvancedReason = "external profile"
		r.UnicodeVersion = "PCRE2 native runtime"
		return r, nil
	}
	if options.Dialect == parser.ECMAScript || options.Dialect == parser.PCRE2 {
		r.UnicodeVersion = "runtime-defined (pinned external build)"
		r.MatchPolicy = "leftmost-first"
		r.NFAEligible = false
		if options.Dialect == parser.ECMAScript {
			r.UnicodeVersion = "17.0 (Node v24.19.0)"
			r.ExecutionEligible = true
			r.ExecutionBackend = "javascript"
			r.ExecutionReason = "Node v24.19.0 with UTF-16 boundary validation and a killed-process budget"
			r.CaptureResults = true
		} else {
			r.ExecutionBackend = "none"
			r.ExecutionReason = "unsupported_pcre2_execution: capture spans and heap limits are not exposed by the evaluated wrapper"
		}
		r.Reason = "Native grammar is inspectable; execution support is reported separately."
		r.AdvancedReason = "external profiles do not use the project advanced adapter"
		return r, nil
	}
	if options.Dialect == parser.Go {
		r.ExecutionEligible = true
		r.ExecutionBackend = "go-standard"
		r.ExecutionReason = "Go 1.26.2 standard regexp executor"
		r.CaptureResults = true
		r.Reason = "The certified Go profile uses go-standard, not project adapters."
		r.AdvancedReason = "unsupported_profile_engine"
		return r, nil
	}
	// Eligibility describes the supported first-policy adapter, not a promise
	// that a particular input will finish within its execution budget.
	lowered, lowerErr := engine.Lower(node)
	if lowerErr != nil {
		r.AdvancedReason = lowerErr.Error()
	} else if len(lowered)+8 > 4096 { // Same full-match wrapper as Compile.
		r.AdvancedReason = "pattern_limit"
	} else {
		r.AdvancedEligible = true
		r.AdvancedReason = "Supported with leftmost-first policy and bounded advanced execution."
	}
	if features["backreferences"] || features["atomic_groups"] || features["possessive_repetition"] || features["lookahead"] || features["lookbehind"] || features["lazy_repetition"] {
		r.MatchPolicy = "leftmost-first"
	}
	r.CaptureResults = r.AdvancedEligible
	r.ExecutionEligible = r.AdvancedEligible
	r.ExecutionBackend = "advanced"
	r.ExecutionReason = r.AdvancedReason
	insensitiveReference := false
	ast.Walk(node, func(n ast.Node) {
		if ref, ok := n.(*ast.Backreference); ok && ref.IgnoreCase {
			insensitiveReference = true
		}
	})
	if insensitiveReference {
		r.ExecutionEligible = true
		r.ExecutionBackend = "pcre2-native"
		r.ExecutionReason = "Anchor reference comparator requires optional PCRE2 10.47 native runtime"
		r.CaptureResults = true
	}
	r.EstimatedStates, err = nfa.EstimateStates(node)
	if err != nil {
		r.Reason = err.Error()
		return r, nil
	}
	r.NFAEligible = true
	r.NFACaptureHistory = true
	r.ExecutionEligible = true
	r.ExecutionBackend = "nfa"
	r.ExecutionReason = "Regular AST has bounded NFA compilation."
	if ast.HasLazy(node) {
		r.MatchPolicy = "leftmost-first"
		r.CaptureResults = true
		r.Reason = "Lazy repetition requires leftmost-first policy; supported by the ordered NFA."
		return r, nil
	}
	r.CaptureResults = true
	r.Reason = "Supported by the Thompson NFA for full matching and leftmost-longest search; search returns numbered capture spans."
	return r, nil
}
