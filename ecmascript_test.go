package regex

import (
	"errors"
	"github.com/theshantanujoshi/anchor/ast"
	"testing"
	"time"
)

func TestECMAScriptUTF16(t *testing.T) {
	requireNative(t, false)
	for _, tc := range []struct {
		p, f, s    string
		start, end int
	}{{`.`, "u", "😀", 0, 4}, {`(?<x>界)`, "u", "é界", 2, 5}, {`b`, "y", "ab", -1, -1}, {`b`, "g", "ab", 1, 2}, {`(?<=😀)b`, "u", "😀b", 4, 5}} {
		p, e := Compile(tc.p, CompileOptions{Parse: Options{Dialect: ECMAScript, Flags: tc.f}, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		m, e := p.Search(tc.s)
		if e != nil {
			t.Fatal(e)
		}
		if tc.start < 0 {
			if m != nil {
				t.Fatal(m)
			}
		} else if m == nil || m.Start != tc.start || m.End != tc.end {
			t.Fatalf("%+v: %+v", tc, m)
		}
	}
	p, e := Compile(`.`, CompileOptions{Parse: Options{Dialect: ECMAScript}, Policy: First})
	if e != nil {
		t.Fatal(e)
	}
	_, e = p.Search("😀")
	var x *ExecutionError
	if !errors.As(e, &x) || x.Code != "unrepresentable_utf16_match" {
		t.Fatal(e)
	}
	p, e = Compile(`(a+)+b`, CompileOptions{Parse: Options{Dialect: ECMAScript}, Policy: First, Timeout: 100 * time.Millisecond})
	if e != nil {
		t.Fatal(e)
	}
	_, e = p.Search("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if !errors.As(e, &x) || x.Code != "execution_limit" {
		t.Fatal(e)
	}
	p, e = Compile(`^a$`, CompileOptions{Parse: Options{Dialect: ECMAScript, Flags: "m"}, Policy: First})
	if e != nil {
		t.Fatal(e)
	}
	ok, e := p.Match("a\n")
	if e != nil || ok {
		t.Fatalf("full lost absolute end: %t %v", ok, e)
	}
}

func TestECMAScriptGrammar(t *testing.T) {
	requireNative(t, false)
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
