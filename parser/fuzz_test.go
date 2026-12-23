package parser

import (
	"github.com/theshantanujoshi/anchor/ast"
	"testing"
)

func FuzzProjectParser(f *testing.F) {
	for _, s := range []string{`(?<x>a{2,3})(?=b)`, `[\p{L}]`, `\x{1f600}`, `(a)\1`, `(?<=a)b`, `a++`, `(?i:a)`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, e := Parse(s, Options{MaxPatternBytes: 256, MaxDepth: 32})
		if e == nil {
			ast.Walk(n, func(n ast.Node) {
				if n == nil {
					t.Fatal("nil child")
				}
			})
		}
	})
}
