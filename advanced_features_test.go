package regex

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestBackreference(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		want bool
	}{
		{`(ab)\1`, `abab`, true}, {`(?<word>\w+) \k<word>`, `hello hello`, true},
		{`(a)?b\1`, `b`, false}, {`(a*)\1`, "", true}, {`(é)\1`, `éé`, true},
		{`(a|ab)\1`, `abab`, true}, {`(?=(a))a\1`, `aa`, true},
	} {
		p, e := Compile(tc.p, CompileOptions{Policy: First})
		if e != nil {
			t.Fatal(tc.p, e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v: %t %v", tc, got, e)
		}
	}
	for _, s := range []string{`\1(a)`, `(a\1)`, `(a)\2`, `(?<a>x)\k<b>`, `\0`, `(a)\10`} {
		if _, e := Parse(s, Options{}); e == nil {
			t.Fatal("accepted", s)
		}
	}
	if _, e := Compile(`(?i)(a)\1`, CompileOptions{Policy: First, Engine: Advanced}); e == nil {
		t.Fatal("silently used Unicode reference folding")
	}
	r, e := Analyze(`(a)\1`, Options{})
	if e != nil || !r.AdvancedEligible || r.NFAEligible {
		t.Fatalf("%+v %v", r, e)
	}
}

func TestBackreferenceLimit(t *testing.T) {
	p, e := Compile(`((a|aa)+)\1b`, CompileOptions{Policy: First, Timeout: time.Millisecond})
	if e != nil {
		t.Fatal(e)
	}
	_, e = p.Search(strings.Repeat("a", 4000))
	var limit *ExecutionError
	if !errors.As(e, &limit) || limit.Code != "execution_limit" {
		t.Fatalf("expected bounded failure, got %v", e)
	}
}

func TestAtomic(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		want bool
	}{
		{`(a|ab)c`, `abc`, true}, {`(?>a|ab)c`, `abc`, false},
		{`(?>ab|a)c`, `abc`, true}, {`(?>(a+))a`, `aaa`, false},
		{`(?>(?<x>a))\k<x>`, `aa`, true},
	} {
		p, e := Compile(tc.p, CompileOptions{Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %t %v", tc, got, e)
		}
	}
	if _, e := Compile(`(?>a)`, CompileOptions{Engine: NFA, Policy: First}); e == nil {
		t.Fatal("NFA accepted atomic")
	}
	if _, e := Parse(`(?>a)`, Options{Dialect: Baseline}); e == nil {
		t.Fatal("baseline accepted atomic")
	}
}

func TestPossessive(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		want bool
	}{
		{`a*a`, `aaa`, true}, {`a*+a`, `aaa`, false}, {`a++a`, `aaa`, false},
		{`a?+a`, `a`, false}, {`a{1,3}+a`, `aaa`, false}, {`a{2}+b`, `aab`, true},
		{`(a)++\1`, `aaa`, false}, {`a{0}+b`, `b`, true},
	} {
		p, e := Compile(tc.p, CompileOptions{Policy: First})
		if e != nil {
			t.Fatal(tc.p, e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %t %v", tc, got, e)
		}
	}
	for _, s := range []string{`a*+?`, `a++?`, `a{2}++`, `a?+*`} {
		if _, e := Parse(s, Options{}); e == nil {
			t.Fatal("accepted", s)
		}
	}
	r, e := Analyze(`a++`, Options{})
	if e != nil || r.NFAEligible || !r.AdvancedEligible {
		t.Fatalf("%+v %v", r, e)
	}
}

func TestCaptureHistoryPolicy(t *testing.T) {
	_, e := Compile(`(a)+`, CompileOptions{CaptureHistory: true})
	var x *ExecutionError
	if !errors.As(e, &x) || x.Code != "unsupported_capture_history" {
		t.Fatal(e)
	}
	r, e := Analyze(`(a)+`, Options{})
	if e != nil || r.CaptureHistory || r.CapturePolicy == "" {
		t.Fatalf("%+v %v", r, e)
	}
	for _, mode := range []EngineMode{NFA, Advanced} {
		p, e := Compile(`(a)+`, CompileOptions{Engine: mode, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		m, e := p.Search("aaa")
		if e != nil || m.Captures[1].Start != 2 || m.Captures[1].End != 3 {
			t.Fatalf("%+v %v", m, e)
		}
	}
}
