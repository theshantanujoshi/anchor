package regex

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/parser"
)

func TestFlagConformance(t *testing.T) {
	patterns := []string{`(?i)abc`, `(?i:a)b`, `(?i:a(?-i:b)c)d`, `(?i)[^a-c]+`, `(?i)[A-z]+`, `(?i)\w+`, `(?i)(a)(?-i)(b)`, `(?i:a)|b`, `(a(?i)b)c`, `a(?i)b|c`, `(?-s).+`, `(?-s:a.(?s:.)b)`, `(?i)`, `(?i)(a+?)(b?)`, `(?i-s:a.)`}
	inputs := []string{"", "abc", "ABC", "AbC", "Abcd", "aBC", "abC", "Ab", "aB", "AB", "ac", "B", "C", "xyz", "XYZ", "a\n\nb", "a!\nb", "\n", "a\nb", "aaBB", "_[]", "éABC界"}
	for _, pattern := range patterns {
		checkFlagReference(t, pattern, inputs)
	}
}

// The common subset uses ASCII patterns/inputs for i; non-ASCII folding is
// intentionally different and tested separately. Anchor defaults dot to s.
func checkFlagReference(t *testing.T, pattern string, inputs []string) {
	t.Helper()
	for _, mode := range []EngineMode{NFA, Advanced} {
		p, err := Compile(pattern, CompileOptions{Engine: mode, Policy: First})
		if err != nil {
			t.Fatalf("%s %s: %v", mode, pattern, err)
		}
		ref := regexp.MustCompile(`(?s)` + pattern)
		fullRef := regexp.MustCompile(`(?s)\A(?:` + pattern + `)\z`)
		for _, input := range inputs {
			got, err := p.Search(input)
			if err != nil {
				t.Fatal(err)
			}
			want := ref.FindStringSubmatchIndex(input)
			var spans []int
			if got != nil {
				for _, c := range got.Captures {
					spans = append(spans, c.Start, c.End)
				}
			}
			if !reflect.DeepEqual(spans, want) {
				t.Fatalf("%s %s %q: %v vs %v", mode, pattern, input, spans, want)
			}
			full, err := p.Match(input)
			if err != nil || full != fullRef.MatchString(input) {
				t.Fatalf("full %s %s %q: %t %v", mode, pattern, input, full, err)
			}
		}
	}
}

func TestFlagASCIIOnlyAndLookahead(t *testing.T) {
	for _, mode := range []EngineMode{NFA, Advanced} {
		for _, tc := range []struct {
			pattern, input string
			want           bool
		}{
			{`(?i)k`, "K", false}, {`(?i)s`, "ſ", false}, {`(?i)é`, "É", false},
			{`(?i)[^k]`, "K", false}, {`(?i)[^k]`, "K", true}, {`(?i)k`, "K", true},
		} {
			p, err := Compile(tc.pattern, CompileOptions{Engine: mode, Policy: First})
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.Match(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("%s %+v: %t %v", mode, tc, got, err)
			}
		}
	}
	p, err := Compile(`(?i)(?<letter>a)(?=b)`, CompileOptions{Policy: First})
	if err != nil {
		t.Fatal(err)
	}
	m, err := p.Search("éAB")
	if err != nil || m == nil || m.Start != 2 || m.End != 3 || m.Captures[1].End != 3 {
		t.Fatalf("%+v %v", m, err)
	}
}

func TestFlagDiagnosticsAndInspection(t *testing.T) {
	for _, pattern := range []string{`(?ii)a`, `(?i-i)a`, `(?m-m)a`, `(?mm)a`, `(?im-)a`, `(?i--)a`, `(?i-)a`, `(?-)a`, `(?g)a`, `(?y)a`, `(?x)a`, `(?i`, `(?i)*`, `(?i:)`} {
		_, err := Parse(pattern, Options{})
		var d *parser.Diagnostic
		if !errors.As(err, &d) || d.Start < 0 || d.End > len(pattern) {
			t.Errorf("%s: %v", pattern, err)
		}
	}
	_, err := Parse(`é(?g)a`, Options{})
	var d *parser.Diagnostic
	if !errors.As(err, &d) || d.Code != "unsupported_flag" || d.Start != 4 || d.End != 5 {
		t.Fatalf("%v", err)
	}
	if _, err := Parse(`(?i)a`, Options{Dialect: Baseline}); err == nil {
		t.Fatal("baseline accepted flags")
	}
	n, err := Parse(`(?i:a)(?-s).`, Options{})
	if err != nil || !strings.Contains(ast.Print(n), "Flags(i)") || !strings.Contains(ast.Print(n), "Flags(-s)") {
		t.Fatalf("%v %v", n, err)
	}
	r, err := Analyze(`(?i:a)(?-s).`, Options{})
	if err != nil || !r.NFAEligible || !strings.Contains(strings.Join(r.Features, ","), "flags") {
		t.Fatalf("%+v %v", r, err)
	}
}
