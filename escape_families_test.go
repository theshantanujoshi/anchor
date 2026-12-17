package regex

import "testing"

func TestEscapeFamilies(t *testing.T) {
	for _, tc := range []struct{ p, s string }{{`\n\t`, "\n\t"}, {`\x41\u0042\U00000043`, "ABC"}, {`\x{1F600}`, "😀"}, {`\o{101}`, "A"}, {`[\n\x41]+`, "A\n"}, {`\\Q`, "\\Q"}} {
		p, e := Compile(tc.p, CompileOptions{})
		if e != nil {
			t.Fatal(tc.p, e)
		}
		ok, e := p.Match(tc.s)
		if e != nil || !ok {
			t.Fatalf("%+v %v", tc, e)
		}
	}
	for _, s := range []string{`\x1`, `\uD800`, `\x{110000}`, `\o{8}`, `\o101`, `\uZZZZ`, `\x{}`, `\x{-1}`} {
		if _, e := Parse(s, Options{}); e == nil {
			t.Fatal("accepted", s)
		}
	}
}
