package regex

import (
	"context"
	"errors"
	"testing"
)

func TestReplace(t *testing.T) {
	p, e := Compile(`(?<word>a+)(b)?`, CompileOptions{Policy: First})
	if e != nil {
		t.Fatal(e)
	}
	got, e := p.Replace(context.Background(), "aa x ab", `${word}:${2}:$$`, ReplaceOptions{Dialect: BracedTemplate})
	if e != nil || got != "aa::$ x a:b:$" {
		t.Fatalf("%q %v", got, e)
	}
	got, e = p.Replace(context.Background(), "aa ab", `$1`, ReplaceOptions{Dialect: LiteralTemplate, First: true})
	if e != nil || got != "$1 ab" {
		t.Fatalf("%q %v", got, e)
	}
	for _, bad := range []string{`$1`, `${missing}`, `${9}`, `$`, `${`} {
		if _, e = p.Replace(context.Background(), "a", bad, ReplaceOptions{Dialect: BracedTemplate}); e == nil {
			t.Fatal("accepted", bad)
		}
	}
	_, e = p.Replace(context.Background(), "aaaa", `${0}${0}`, ReplaceOptions{Dialect: BracedTemplate, MaxBytes: 2})
	var x *ExecutionError
	if !errors.As(e, &x) || x.Code != "output_limit" {
		t.Fatal(e)
	}
}
func TestReplaceCallbackCancellation(t *testing.T) {
	p, _ := Compile(`a`, CompileOptions{})
	ctx, cancel := context.WithCancel(context.Background())
	_, e := p.ReplaceFunc(ctx, "aa", func(*Match) (string, error) { cancel(); return "x", nil }, ReplaceOptions{})
	if !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}

func TestReplaceCallbackCannotCorruptCursor(t *testing.T) {
	p, _ := Compile(`a`, CompileOptions{})
	s, e := p.ReplaceFunc(context.Background(), "ab", func(m *Match) (string, error) { m.End = 999; return "x", nil }, ReplaceOptions{})
	if e != nil || s != "xb" {
		t.Fatalf("%q %v", s, e)
	}
}
