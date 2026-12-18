package regex

import (
	"reflect"
	"regexp"
	"testing"
)

func TestGoProfile(t *testing.T) {
	for _, pattern := range []string{"", `a|`, `()`, `\Q[a]\E`, `(?P<word>\p{Greek}+)`, `(?i)k`, `(?m)^a$`, `(?s).`, `[^a]`, `[[:alpha:]]`, `a{2,4}?`, `\123`, `\A(a)?b\z`, `(a|ab)+`, `(?U)a+`} {
		p, e := Compile(pattern, CompileOptions{Parse: Options{Dialect: Go}, Policy: First})
		if e != nil {
			t.Fatal(pattern, e)
		}
		ref := regexp.MustCompile(pattern)
		for _, s := range []string{"", "a", "b", "ab", "aaab", "aaa", "[a]", "Ω", "K", "\na\n", "S"} {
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
				t.Fatalf("%s %q: %v vs %v", pattern, s, spans, ref.FindStringSubmatchIndex(s))
			}
		}
	}
	for _, s := range []string{`(?=a)`, `(a)\1`, `(?>a)`, `a++`} {
		if _, e := Parse(s, Options{Dialect: Go}); e == nil {
			t.Fatal("Go accepted", s)
		}
	}
}
