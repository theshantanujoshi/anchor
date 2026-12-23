package parser

import (
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"testing"
)

func TestGroupIdentity(t *testing.T) {
	n, err := Parse("((é)(?:b))", Options{})
	if err != nil {
		t.Fatal(err)
	}
	outer := n.(*ast.Group)
	concat := outer.Expr.(*ast.Concat)
	inner := concat.Left.(*ast.Group)
	noncapture := concat.Right.(*ast.Group)
	if outer.Index != 1 || inner.Index != 2 || noncapture.Index != 0 {
		t.Fatalf("%+v %+v %+v", outer, inner, noncapture)
	}
	if outer.Start != 0 || outer.End != 11 || inner.Start != 1 || inner.End != 5 {
		t.Fatalf("bad spans: %+v %+v", outer, inner)
	}
	m, err := nfa.Compile(n)
	if err != nil {
		t.Fatal(err)
	}
	if !matcher.Match(m, "éb") {
		t.Fatal("group changed matching")
	}
	n, err = Parse("(a)", Options{Dialect: Baseline})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := n.(*ast.Literal); !ok {
		t.Fatal("baseline AST changed")
	}
}
