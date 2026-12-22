package regex

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"testing"
)

func TestFindAll(t *testing.T) {
	for _, pattern := range []string{`a*`, `a+?`, `\b`, `(a)?b`, `(?m)^`, `a|ab`} {
		for _, mode := range []EngineMode{NFA, Advanced} {
			p, e := Compile(pattern, CompileOptions{Engine: mode, Policy: First})
			if e != nil {
				t.Fatal(e)
			}
			for _, s := range []string{"", "aa", "ababa", "éa界b", "a\nb"} {
				got, e := p.FindAll(context.Background(), s, IterationOptions{})
				if e != nil {
					t.Fatal(e)
				}
				var spans [][]int
				for _, m := range got {
					pair := []int{}
					for _, c := range m.Captures {
						pair = append(pair, c.Start, c.End)
					}
					spans = append(spans, pair)
				}
				want := regexp.MustCompile(pattern).FindAllStringSubmatchIndex(s, -1)
				if !reflect.DeepEqual(spans, want) {
					t.Fatalf("%s %s %q: %v vs %v", mode, pattern, s, spans, want)
				}
			}
		}
	}
}
func TestIteratorLimitsAndContext(t *testing.T) {
	p, e := Compile(`a`, CompileOptions{})
	if e != nil {
		t.Fatal(e)
	}
	got, e := p.FindAll(context.Background(), "aaa", IterationOptions{MaxMatches: 2})
	var x *ExecutionError
	if len(got) != 2 || !errors.As(e, &x) || x.Code != "match_limit" {
		t.Fatalf("%v %v", got, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = p.Iterator(ctx, "a", IterationOptions{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	_, e = p.FindAll(context.Background(), "aa", IterationOptions{MaxBytes: 1})
	if !errors.As(e, &x) || x.Code != "output_limit" {
		t.Fatal(e)
	}
}
func TestIterationAssertionContext(t *testing.T) {
	p, e := Compile(`(?<=a)b`, CompileOptions{Policy: First})
	if e != nil {
		t.Fatal(e)
	}
	m, e := p.FindAll(context.Background(), "abab", IterationOptions{})
	if e != nil || len(m) != 2 || m[1].Start != 3 {
		t.Fatalf("%+v %v", m, e)
	}
}

func TestContextAndSerializedOutputBudget(t *testing.T) {
	p, _ := Compile(`a`, CompileOptions{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := p.SearchContext(ctx, "a"); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, e := p.MatchContext(ctx, "a"); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, e := p.FindAll(context.Background(), "a", IterationOptions{MaxBytes: 32}); e == nil {
		t.Fatal("serialized object exceeded byte cap")
	}
}
