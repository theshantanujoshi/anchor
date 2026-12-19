package parser

import (
	"context"
	"regex/ast"
	"regex/internal/native"
	"time"
)

func pcreAST(pattern, flags string) (ast.Node, error) {
	r, e := native.Run(context.Background(), native.Request{Runtime: "pcre2", Op: "parse", Pattern: pattern, Flags: flags}, time.Second)
	if e != nil {
		return nil, &Diagnostic{Code: e.Error(), End: len(pattern), Message: "PCRE2 native validation failed"}
	}
	return &ast.Native{Pattern: pattern, Flags: flags, Profile: string(PCRE2), Captures: r.Captures, Names: map[string]int{}}, nil
}
