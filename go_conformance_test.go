package regex

import (
	"reflect"
	"regexp"
	"testing"
)

func TestGoConformance(t *testing.T) {
	patterns := []string{`a|ab`, `(a?)*`, `(a*)*`, `(a(b)?)+`, `(?P<n>a)(b)?`, `\b`, `a*?`, `(?i)[^k]`, `(?m)^.*$`, `[\p{L}\d]+`, `a{0,3}`, `[a-z&&b]`, `(?U)(a+)(a*)`, `\Q.*\E`, ""}
	inputs := []string{""}
	level := []string{""}
	for d := 0; d < 4; d++ {
		next := []string{}
		for _, prefix := range level {
			for _, r := range []rune{'a', 'b', 'é', '\n'} {
				next = append(next, prefix+string(r))
			}
		}
		inputs = append(inputs, next...)
		level = next
	}
	for _, pattern := range patterns {
		for _, policy := range []MatchPolicy{First, Longest} {
			p, e := Compile(pattern, CompileOptions{Parse: Options{Dialect: Go}, Policy: policy})
			if e != nil {
				t.Fatal(e)
			}
			ref := regexp.MustCompile(pattern)
			if policy == Longest {
				ref.Longest()
			}
			full := regexp.MustCompile(`\A(?:` + pattern + `)\z`)
			for _, s := range inputs {
				got, e := p.Search(s)
				if e != nil {
					t.Fatal(e)
				}
				var spans []int
				if got != nil {
					for _, c := range got.Captures {
						spans = append(spans, c.Start, c.End)
					}
				}
				if !reflect.DeepEqual(spans, ref.FindStringSubmatchIndex(s)) {
					t.Fatalf("%s %s %q", policy, pattern, s)
				}
				ok, e := p.Match(s)
				if e != nil || ok != full.MatchString(s) {
					t.Fatalf("full %s %q", pattern, s)
				}
			}
		}
	}
}
