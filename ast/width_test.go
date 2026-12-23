package ast_test

import (
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/parser"
	"testing"
)

func TestFixedWidth(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		width   int
		fixed   bool
	}{
		{"é😀", 2, true}, {`a|界`, 1, true}, {`a|aa`, 0, false}, {`a{3}`, 3, true},
		{`(?:ab){2}`, 4, true}, {`a{0}`, 0, true}, {`a{2,3}`, 0, false}, {`a*`, 0, false},
		{`a+`, 0, false}, {`a?`, 0, false}, {`(?=a)b`, 1, true}, {`(?<=a)b`, 1, true},
		{`(?m)^a$`, 1, true}, {`(?=a)*`, 0, true}, {`(?:a+){0}`, 0, true},
		{`((a{1000}){1000}){1000}`, 0, false},
	} {
		n, err := parser.Parse(tc.pattern, parser.Options{})
		if err != nil {
			t.Fatal(err)
		}
		w, ok := ast.FixedWidth(n)
		if ok != tc.fixed || (ok && w != tc.width) {
			t.Errorf("%s: %d %t", tc.pattern, w, ok)
		}
	}
	var deep ast.Node = &ast.Literal{Value: 'a'}
	for i := 0; i < 4100; i++ {
		deep = &ast.Group{Expr: deep}
	}
	if _, ok := ast.FixedWidth(deep); ok {
		t.Fatal("unbounded recursive width")
	}
}
