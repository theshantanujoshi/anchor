package regex

import (
	"strings"
	"testing"
	"unicode"
)

func TestUnicodeClassAndShorthand(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		want bool
	}{
		{`[\p{Greek}\d]+`, "Ω2", true}, {`[^\p{L}]`, "😀", true}, {`[^\p{L}]`, "界", false},
		{`[\d]`, "٣", false}, {`[\w]`, "é", false}, {`\b界\b`, "界", false}, {`[\p{Nd}]`, "٣", true},
	} {
		p, e := Compile(tc.p, CompileOptions{})
		if e != nil {
			t.Fatal(tc.p, e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %t %v", tc, got, e)
		}
	}
}

func TestUnicodeProperty(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		want bool
	}{{`\p{L}+`, "é界", true}, {`\p{Greek}`, "Ω", true}, {`\p{Nd}`, "٣", true}, {`\P{L}`, "😀", true}, {`\P{L}`, "𐐀", false}, {`\p{L}`, "𐐀", true}} {
		p, e := Compile(tc.p, CompileOptions{})
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %t %v", tc, got, e)
		}
	}
	for _, p := range []string{`\p{NoSuchProperty}`, `\p{}`, `\p{L`, `\pL`} {
		if _, e := Parse(p, Options{}); e == nil {
			t.Fatal("accepted", p)
		}
	}
	r, e := Analyze(`\p{L}`, Options{})
	if e != nil || r.UnicodeVersion != unicode.Version || !strings.Contains(strings.Join(r.Features, ","), "unicode_properties") {
		t.Fatalf("%+v %v", r, e)
	}
}
