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
	if _, e := Compile(`(?i)(a)\1`, CompileOptions{Policy: First}); e == nil {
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
