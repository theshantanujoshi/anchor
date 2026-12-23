package parser

import (
	"errors"
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"testing"
)

func TestStrictProfile(t *testing.T) {
	for _, pattern := range []string{`\`, `[abc`, `\q`, `a**`, `[\q]`} {
		if _, err := Parse(pattern, Options{}); err == nil {
			t.Errorf("accepted %q", pattern)
		}
	}
	for _, tc := range []struct{ pattern, input string }{
		{`\[a\]`, "[a]"}, {`[\]]`, "]"}, {`[a\-c]`, "-"}, {`[界-龥]`, "界"}, {`\^\$`, "^$"},
	} {
		node, err := Parse(tc.pattern, Options{})
		if err != nil {
			t.Fatal(err)
		}
		machine, err := nfa.Compile(node)
		if err != nil {
			t.Fatal(err)
		}
		if !matcher.Match(machine, tc.input) {
			t.Errorf("%q did not match %q", tc.pattern, tc.input)
		}
	}
}

func TestProfileLimits(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		options Options
		code    string
	}{
		{"abc", Options{MaxPatternBytes: 2}, "pattern_limit"},
		{"((a))", Options{MaxDepth: 1}, "depth_limit"},
		{"a", Options{Dialect: "pcre2"}, "unsupported_profile"},
		{"a", Options{MaxDepth: -1}, "invalid_options"},
		{string([]byte{255}), Options{}, "invalid_utf8"},
	} {
		_, err := Parse(tc.pattern, tc.options)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Code != tc.code {
			t.Fatalf("got %v, want %s", err, tc.code)
		}
	}
	for _, pattern := range []string{`\`, `[abc`, `a**`} {
		if _, err := Parse(pattern, Options{Dialect: Baseline}); err != nil {
			t.Fatal(err)
		}
	}
}
