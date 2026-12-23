package regex

import (
	"errors"
	"github.com/theshantanujoshi/anchor/ast"
	"testing"
)

func TestPCRE2Grammar(t *testing.T) {
	requireNative(t, true)
	for _, s := range []string{`(?P<x>a)\k<x>`, `(?>a|ab)c`, `a++`, `(?<=a)b`, `(?x)a # comment`, `(?R)`, `(?|(a)|(b))`, `(a)?(?(1)b|c)`, `\X`} {
		n, e := Parse(s, Options{Dialect: PCRE2})
		if e != nil {
			t.Fatal(s, e)
		}
		if n.(*ast.Native).Profile != string(PCRE2) {
			t.Fatal(n)
		}
	}
	for _, s := range []string{`[a`, `\C`} {
		if _, e := Parse(s, Options{Dialect: PCRE2}); e == nil {
			t.Fatal("accepted", s)
		}
	}
	r, e := Analyze(`(?<x>a)`, Options{Dialect: PCRE2})
	if e != nil || r.ExecutionEligible || r.NFAEligible || r.Captures != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	_, e = Compile(`a`, CompileOptions{Parse: Options{Dialect: PCRE2}, Policy: First})
	var x *ExecutionError
	if !errors.As(e, &x) || x.Code != "unsupported_pcre2_execution" {
		t.Fatal(e)
	}
}
