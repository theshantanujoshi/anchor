package experiments

import (
	"regex/parser"
	"testing"
)

func TestSpecialized(t *testing.T) {
	for _, s := range []string{`(a)?(?(1)b|c)`, `(?R)`, `(?|(a)|(b))`, `(?J)(?<x>a)|(?<x>b)`, `a(*SKIP)(*FAIL)|b`, `a\Kb`, `\X`, `(?<=a{1,2})b`} {
		if _, e := parser.Parse(s, parser.Options{Dialect: parser.PCRE2}); e != nil {
			t.Fatal(s, e)
		}
	}
	if _, e := parser.Parse(`[\p{ASCII}&&\p{Letter}]`, parser.Options{Dialect: parser.ECMAScript, Flags: "v"}); e == nil {
		t.Fatal("unicode sets silently accepted")
	}
}
