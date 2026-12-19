// Package regex exposes parsing and capability inspection for hybrid regex development.
package regex

import (
	"regex/analysis"
	"regex/ast"
	"regex/parser"
)

type Options = parser.Options
type Dialect = parser.Dialect
type Diagnostic = parser.Diagnostic
type Report = analysis.Report

const (
	Baseline   = parser.Baseline
	Project    = parser.Project
	Go         = parser.Go
	ECMAScript = parser.ECMAScript
	PCRE2      = parser.PCRE2
)

func Parse(pattern string, options Options) (ast.Node, error) { return parser.Parse(pattern, options) }
func Analyze(pattern string, options Options) (Report, error) {
	return analysis.Analyze(pattern, options)
}
