package parser

import (
	"context"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/internal/native"
	"time"
)

func pcreNativeAST(pattern string, options Options) (ast.Node, error) {
	depth := 0
	for i := 0; i < len(pattern); i++ {
		if pattern[i] == '\\' {
			i++
			continue
		}
		if pattern[i] == '(' {
			depth++
			if depth > options.MaxDepth {
				return nil, &Diagnostic{Code: "depth_limit", Start: i, End: i + 1}
			}
		}
		if pattern[i] == ')' && depth > 0 {
			depth--
		}
	}
	r, e := native.RunPCRE2(context.Background(), native.Request{Op: "parse", Pattern: pattern, Flags: options.Flags}, time.Second)
	if e != nil {
		d := &Diagnostic{Code: e.Error(), Message: "native PCRE2 validation failed"}
		if r.ErrorOffset != nil && *r.ErrorOffset <= len(pattern) {
			d.Start = *r.ErrorOffset
			d.End = min(len(pattern), d.Start+1)
		}
		return nil, d
	}
	return &ast.Native{Pattern: pattern, Flags: options.Flags, Profile: string(PCRE2Native), Captures: r.Captures, Names: r.Names}, nil
}

func pcreAST(pattern, flags string, maxDepth int) (ast.Node, error) {
	depth := 0
	class := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if c == '\\' {
			i++
			continue
		}
		if c == '[' {
			class = true
		}
		if c == ']' {
			class = false
		}
		if class {
			continue
		}
		if c == '(' {
			depth++
			if depth > maxDepth {
				return nil, &Diagnostic{Code: "depth_limit", Start: i, End: i + 1, Message: "conservative native source nesting limit"}
			}
		}
		if c == ')' && depth > 0 {
			depth--
		}
	}
	r, e := native.Run(context.Background(), native.Request{Runtime: "pcre2", Op: "parse", Pattern: pattern, Flags: flags}, time.Second)
	if e != nil {
		return nil, &Diagnostic{Code: e.Error(), End: len(pattern), Message: "PCRE2 native validation failed"}
	}
	return &ast.Native{Pattern: pattern, Flags: flags, Profile: string(PCRE2), Captures: r.Captures, Names: map[string]int{}}, nil
}
