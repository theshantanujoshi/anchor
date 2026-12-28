package regex

import (
	"context"
	"regexp"
	"testing"
)

func TestReplacementDialect(t *testing.T) {
	pattern := "(?<x>a)(b)?"
	p, e := Compile(pattern, CompileOptions{Policy: First})
	if e != nil {
		t.Fatal(e)
	}
	ref := regexp.MustCompile(pattern)
	for _, template := range []string{"${x}:$1:$2:$$", "$unknown-$1x", "${missing}", "$", "${", "$01", "${0}"} {
		got, e := p.Replace(context.Background(), "a ab", template, ReplaceOptions{Dialect: GoTemplate})
		if e != nil || got != ref.ReplaceAllString("a ab", template) {
			t.Fatalf("%q: %q vs %q %v", template, got, ref.ReplaceAllString("a ab", template), e)
		}
	}
	for _, tc := range []struct{ template, want string }{{"$<x>:$2:$$", "a::$ a:b:$"}, {"$99", "$99 $99"}, {"$12", "a2 a2"}, {"$&", "a ab"}, {"$0", "$0 $0"}} {
		got, e := p.Replace(context.Background(), "a ab", tc.template, ReplaceOptions{Dialect: ECMAScriptTemplate})
		if e != nil || got != tc.want {
			t.Fatalf("%s: %q want %q %v", tc.template, got, tc.want, e)
		}
	}
}
