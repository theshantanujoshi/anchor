package parser

import "github.com/theshantanujoshi/anchor/ast"

func ParseDocument(pattern string, options Options) (ast.Document, error) {
	spans := map[ast.Node]ast.Span{}
	options.positions = spans
	n, e := Parse(pattern, options)
	if e != nil {
		return ast.Document{}, e
	}
	spans[n] = ast.Span{Start: 0, End: len(pattern)}
	root, e := ast.JSONTree(n, spans)
	d := options.Dialect
	if d == "" {
		d = Project
	}
	return ast.Document{Schema: "anchor.ast/v1", Dialect: string(d), Flags: options.Flags, Source: pattern, Root: root}, e
}
