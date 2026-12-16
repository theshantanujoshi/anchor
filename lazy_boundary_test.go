package regex

import (
	"reflect"
	"regexp"
	"testing"
)

func TestLazyAndBoundaryConformance(t *testing.T) {
	patterns := []string{`a*?`, `a+?`, `a??`, `a{1,3}?`, `a{2,}?`, `a{0}?`, `(a+?)(a*)`, `(ab|a)+?`, `a*?b`, `\bword\b`, `\B`, `\b`, `\b(a+?)\b`, `a\Bb`, `\b_\b`, `\Aa+\z`, `a\z`, `\A`}
	inputs := []string{"", "a", "aa", "aaaa", "ab", "aab", "abab", "word", "word!", "sword", "éword界", "_", "é", "界a", "a界", "\naaa\n"}
	for _, pattern := range patterns {
		for _, mode := range []EngineMode{NFA, Advanced} {
			p, err := Compile(pattern, CompileOptions{Engine: mode, Policy: First})
			if err != nil {
				t.Fatalf("%s: %v", pattern, err)
			}
			ref := regexp.MustCompile(pattern)
			for _, input := range inputs {
				got, err := p.Search(input)
				if err != nil {
					t.Fatal(err)
				}
				want := ref.FindStringSubmatchIndex(input)
				if (got == nil) != (want == nil) {
					t.Fatalf("%s %s %q: %+v vs %v", mode, pattern, input, got, want)
				}
				if got != nil {
					var spans []int
					for _, c := range got.Captures {
						spans = append(spans, c.Start, c.End)
					}
					if !reflect.DeepEqual(spans, want) {
						t.Fatalf("%s %s %q: %v vs %v", mode, pattern, input, spans, want)
					}
				}
				full, err := p.Match(input)
				if err != nil {
					t.Fatal(err)
				}
				if full != regexp.MustCompile(`\A(?:`+pattern+`)\z`).MatchString(input) {
					t.Fatalf("full %s %s %q", mode, pattern, input)
				}
			}
		}
	}
}

func TestLazyPolicyAndMalformedSuffixes(t *testing.T) {
	if _, err := Compile("a+?", CompileOptions{}); err == nil {
		t.Fatal("longest accepted lazy preference")
	}
	for _, pattern := range []string{"a*??", "a+?+", "a{2}??", "a???", "a**", "a+++"} {
		if _, err := Parse(pattern, Options{}); err == nil {
			t.Errorf("accepted %q", pattern)
		}
	}
	if _, err := Parse("a*?", Options{Dialect: Baseline}); err != nil {
		t.Fatal("baseline compatibility changed", err)
	}
	r, err := Analyze("a+?", Options{})
	if err != nil || !r.NFAEligible || r.MatchPolicy != string(First) {
		t.Fatalf("%+v %v", r, err)
	}
}
