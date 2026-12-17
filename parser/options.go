package parser

import (
	"regex/ast"
	"regex/lexer"
	"unicode/utf8"
)

type Dialect string

const (
	Baseline Dialect = "baseline-v1"
	Project  Dialect = "project-v1"
)

// Options selects syntax independently of future engine selection.
// Zero limits use conservative defaults; negative limits are invalid.
type Options struct {
	UnicodeFold     bool // Use Go simple Unicode folding for i; no locale/full folds.
	Dialect         Dialect
	MaxPatternBytes int
	MaxDepth        int
}

// Parse parses a complete pattern. The zero options select strict project syntax.
func Parse(pattern string, options Options) (ast.Node, error) {
	if options.Dialect == "" {
		options.Dialect = Project
	}
	if options.Dialect != Baseline && options.Dialect != Project {
		return nil, &Diagnostic{Code: "unsupported_profile", Message: string(options.Dialect)}
	}
	if options.MaxPatternBytes < 0 || options.MaxDepth < 0 {
		return nil, &Diagnostic{Code: "invalid_options", Message: "limits must be nonnegative"}
	}
	if options.MaxPatternBytes == 0 {
		options.MaxPatternBytes = 4096
	}
	if options.MaxDepth == 0 {
		options.MaxDepth = 128
	}
	if len(pattern) > options.MaxPatternBytes {
		return nil, &Diagnostic{Code: "pattern_limit", End: len(pattern), Message: "pattern exceeds byte limit"}
	}
	if options.Dialect == Project && !utf8.ValidString(pattern) {
		return nil, &Diagnostic{Code: "invalid_utf8", End: len(pattern), Message: "pattern must be valid UTF-8"}
	}
	p := New(pattern)
	p.unicodeFold = options.UnicodeFold
	p.maxDepth = options.MaxDepth
	if options.Dialect == Project {
		p.lexer = lexer.NewStrict(pattern)
		p.strict = true
		p.advance()
	}
	return p.Parse()
}
