package regex

import (
	"regex/ast"
	"testing"
)

func TestECMAScriptGrammar(t *testing.T) {
	for _, tc := range []struct {
		p, f  string
		count int
	}{{`(?<x>a)(b)`, "u", 2}, {`(?<=a)b`, "", 0}, {`\u{1F600}`, "u", 0}, {"", "g", 0}, {`[a-z]+`, "i", 0}} {
		n, e := Parse(tc.p, Options{Dialect: ECMAScript, Flags: tc.f})
		if e != nil {
			t.Fatal(tc, e)
		}
		x := n.(*ast.Native)
		if x.Captures != tc.count || x.Flags != tc.f {
			t.Fatalf("%+v", x)
		}
	}
	for _, tc := range []struct{ p, f string }{{`[a`, ""}, {`a`, "ii"}, {`a`, "uv"}, {`[a&&b]`, "v"}, {`(?<x>a)|(?<x>b)`, ""}} {
		if _, e := Parse(tc.p, Options{Dialect: ECMAScript, Flags: tc.f}); e == nil {
			t.Fatal("accepted", tc)
		}
	}
}
