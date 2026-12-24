package parser

import (
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/lexer"
	"unicode/utf8"
)

type Dialect string

const (
	Baseline    Dialect = "baseline-v1"
	Project     Dialect = "project-v1"
	Go          Dialect = "go-1.26"
	ECMAScript  Dialect = "ecmascript-2025"
	PCRE2       Dialect = "pcre2-10.49"
	PCRE2Native Dialect = "pcre2-10.47"
)

// Options selects syntax independently of future engine selection.
// Zero limits use conservative defaults; negative limits are invalid.
type Options struct {
	positions       map[ast.Node]ast.Span
	Flags           string // External-profile flags, independent from inline project flags.
	UnicodeFold     bool   // Use Go simple Unicode folding for i; no locale/full folds.
	Dialect         Dialect
	MaxPatternBytes int
	MaxDepth        int
}

// Parse parses a complete pattern. The zero options select strict project syntax.
func Parse(pattern string, options Options) (ast.Node, error) {
	if options.Dialect == "" {
		options.Dialect = Project
	}
	if options.Dialect != Baseline && options.Dialect != Project && options.Dialect != Go && options.Dialect != ECMAScript && options.Dialect != PCRE2 && options.Dialect != PCRE2Native {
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
	if options.Dialect != Baseline && !utf8.ValidString(pattern) {
		return nil, &Diagnostic{Code: "invalid_utf8", End: len(pattern), Message: "pattern must be valid UTF-8"}
	}
	if options.Dialect == ECMAScript {
		n, e := ecmaAST(pattern, options.Flags)
		if e != nil {
			return nil, e
		}
		if n.(*ast.Native).Depth > options.MaxDepth {
			return nil, &Diagnostic{Code: "depth_limit"}
		}
		return n, nil
	}
	if options.Dialect == PCRE2 {
		return pcreAST(pattern, options.Flags, options.MaxDepth)
	}
	if options.Dialect == PCRE2Native {
		return pcreNativeAST(pattern, options)
	}
	if options.Flags != "" {
		return nil, &Diagnostic{Code: "unsupported_flags", Message: "external flags require ECMAScript"}
	}
	if options.Dialect == Go {
		node, err := goAST(pattern)
		if err != nil {
			return nil, err
		}
		depthOK := true
		var check func(ast.Node, int)
		check = func(n ast.Node, d int) {
			if d > options.MaxDepth {
				depthOK = false
				return
			}
			for _, c := range ast.Children(n) {
				check(c, d+1)
			}
		}
		check(node, 0)
		if !depthOK {
			return nil, &Diagnostic{Code: "depth_limit", Message: "Go AST nesting exceeds limit"}
		}
		return node, nil
	}
	p := New(pattern)
	p.positions = options.positions
	p.unicodeFold = options.UnicodeFold
	p.maxDepth = options.MaxDepth
	if options.Dialect == Project {
		p.lexer = lexer.NewStrict(pattern)
		p.strict = true
		p.advance()
	}
	return p.Parse()
}
