package experiments

import (
	"github.com/theshantanujoshi/anchor/parser"
	"os"
	"strings"
	"testing"
)

func TestSpecialized(t *testing.T) {
	if _, e := parser.Parse("a", parser.Options{Dialect: parser.PCRE2}); e != nil {
		if strings.Contains(e.Error(), "unavailable") || strings.Contains(e.Error(), "unsupported_node_version") {
			if os.Getenv("ANCHOR_REQUIRE_NATIVE") == "1" {
				t.Fatal(e)
			}
			t.Skip(e)
		} else {
			t.Fatal(e)
		}
	}
	for _, s := range []string{`(a)?(?(1)b|c)`, `(?R)`, `(?|(a)|(b))`, `(?J)(?<x>a)|(?<x>b)`, `a(*SKIP)(*FAIL)|b`, `a\Kb`, `\X`, `(?<=a{1,2})b`} {
		if _, e := parser.Parse(s, parser.Options{Dialect: parser.PCRE2}); e != nil {
			t.Fatal(s, e)
		}
	}
	if _, e := parser.Parse(`[\p{ASCII}&&\p{Letter}]`, parser.Options{Dialect: parser.ECMAScript, Flags: "v"}); e != nil {
		t.Fatal("certified native Unicode sets rejected:", e)
	}
}
