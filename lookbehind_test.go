package regex

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/parser"
)

func TestLookbehindCapturesAndOffsets(t *testing.T) {
	for _, tc := range []struct {
		pattern, input string
		spans          []int
	}{
		{`(?<=a)b`, "ab", []int{1, 2}},
		{`(?<!a)b`, "b", []int{0, 1}},
		{`(?<!a)b`, "ab", nil},
		{`(?<=a)b`, "b", nil},
		{`(?<=é)界`, "é界", []int{2, 5}},
		{`(?<=😀)b`, "😀b", []int{4, 5}},
		{`(?<=(?<prefix>é))(?<body>界)`, "é界", []int{2, 5, 0, 2, 2, 5}},
		{`(?<=(a){2})b`, "aab", []int{2, 3, 0, 1}},
		{`(?<=(a)(b))c`, "abc", []int{2, 3, 0, 1, 1, 2}},
		{`(?<!(a)b)c`, "axc", []int{2, 3, -1, -1}},
		{`(?:(?<=(a))c|b)`, "ab", []int{1, 2, -1, -1}},
		{`(?<=a|界)b`, "界b", []int{3, 4}},
		{`(?<=a{2})b`, "aab", []int{2, 3}},
		{`(?i)(?<=a)b`, "AB", []int{1, 2}},
		{`(?<=^a)b`, "xab", nil},
		{`(?m)(?<=^a)b`, "x\nab", []int{3, 4}},
		{`(?<=a(?=b))b`, "ab", []int{1, 2}},
		{`(?<=a)(?=b)`, "ab", []int{1, 1}},
		{`(?<=a{0})b`, "b", []int{0, 1}},
		{`(?<=\b)b`, "b", []int{0, 1}},
		{`(?<=a(?<=a))b`, "ab", []int{1, 2}},
	} {
		for _, mode := range []EngineMode{Auto, Advanced} {
			p, err := Compile(tc.pattern, CompileOptions{Engine: mode, Policy: First})
			if err != nil {
				t.Fatalf("%s: %v", tc.pattern, err)
			}
			m, err := p.Search(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			var spans []int
			if m != nil {
				for _, c := range m.Captures {
					spans = append(spans, c.Start, c.End)
				}
			}
			if !reflect.DeepEqual(spans, tc.spans) {
				t.Fatalf("%s %s %q: %v want %v", mode, tc.pattern, tc.input, spans, tc.spans)
			}
			if _, ok := p.GroupNames()["prefix"]; ok {
				c, found := p.NamedCapture(m, "prefix")
				if !found || c.Start != 0 || c.End != 2 {
					t.Fatalf("named capture: %+v %t", c, found)
				}
			}
		}
	}
}

func TestLookbehindIndependentSuffixOracle(t *testing.T) {
	inputs := []string{""}
	level := []string{""}
	for depth := 0; depth < 4; depth++ {
		var next []string
		for _, prefix := range level {
			for _, r := range []rune{'a', 'b', '界', '\n'} {
				next = append(next, prefix+string(r))
			}
		}
		inputs = append(inputs, next...)
		level = next
	}
	for _, prefix := range []string{"a", "aa", "界", "a界"} {
		for _, negative := range []bool{false, true} {
			op := "(?<="
			if negative {
				op = "(?<!"
			}
			p, err := Compile(op+prefix+")b", CompileOptions{Policy: First})
			if err != nil {
				t.Fatal(err)
			}
			for _, input := range inputs {
				want := -1
				for pos, r := range input {
					if r == 'b' && strings.HasSuffix(input[:pos], prefix) != negative {
						want = pos
						break
					}
				}
				got, err := p.Search(input)
				if err != nil || (got != nil) != (want >= 0) || (got != nil && (got.Start != want || got.End != want+1)) {
					t.Fatalf("%s %t %q: %+v %v want %d", prefix, negative, input, got, err, want)
				}
			}
		}
	}
}

func TestLookbehindWidthAndRouting(t *testing.T) {
	for _, pattern := range []string{`(?<=a+)b`, `(?<!a|aa)b`, `(?<=a{1,2})b`, `(?<=(?<=a+)b)c`, `(?<=((a{1000}){1000}){1000})b`} {
		if _, err := Parse(pattern, Options{}); err != nil {
			t.Fatalf("parse %s: %v", pattern, err)
		}
		r, err := Analyze(pattern, Options{})
		if err != nil || r.NFAEligible || r.AdvancedEligible || r.AdvancedReason != "unsupported_lookbehind_width" {
			t.Fatalf("%s: %+v %v", pattern, r, err)
		}
		_, err = Compile(pattern, CompileOptions{Policy: First})
		var e *ExecutionError
		if !errors.As(err, &e) || e.Code != "unsupported_lookbehind_width" {
			t.Fatalf("%s: %v", pattern, err)
		}
	}
	for _, opts := range []CompileOptions{{}, {Engine: NFA, Policy: First}} {
		if _, err := Compile(`(?<=a)b`, opts); err == nil {
			t.Fatal("unsupported route accepted")
		}
	}
	for _, pattern := range []string{`(?<=)`, `(?<!)`, `(?<=a`, `(?<a)b`} {
		_, err := Parse(pattern, Options{})
		var d *parser.Diagnostic
		if !errors.As(err, &d) || d.Start < 0 || d.End > len(pattern) {
			t.Fatalf("%s: %v", pattern, err)
		}
	}
	if _, err := Parse(`(?<=a)b`, Options{Dialect: Baseline}); err == nil {
		t.Fatal("baseline accepted lookbehind")
	}
	n, err := Parse(`(?<=(a{2}?))b`, Options{})
	if err != nil || !ast.HasLazy(n) || !strings.Contains(ast.Print(n), "Lookbehind") {
		t.Fatalf("%v %v", n, err)
	}
	r, err := Analyze(`(?<=(?<x>a))b`, Options{})
	if err != nil || !r.AdvancedEligible || r.NFAEligible || r.Captures != 1 || r.MatchPolicy != string(First) {
		t.Fatalf("%+v %v", r, err)
	}
	for _, tc := range []struct {
		pattern, input string
		want           bool
	}{{`a(?<=a)b`, "ab", true}, {`(?<!a)b`, "b", true}, {`(?<=a)b`, "ab", false}} {
		p, err := Compile(tc.pattern, CompileOptions{Policy: First})
		if err != nil {
			t.Fatal(err)
		}
		got, err := p.Match(tc.input)
		if err != nil || got != tc.want {
			t.Fatalf("%+v: %t %v", tc, got, err)
		}
	}
}
