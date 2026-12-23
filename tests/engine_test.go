package tests

// Minimal end-to-end tests exercising the full pipeline: pattern string
// through the parser, the Thompson NFA compiler, and the matcher.

import (
	"testing"

	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"github.com/theshantanujoshi/anchor/parser"
)

func TestEngineMatchesEndToEnd(t *testing.T) {
	cases := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"a", "a", true},
		{"a", "b", false},
		{"ab", "ab", true},
		{"a.c", "abc", true},
		{"a.c", "ac", false},
		{"a|b", "b", true},
		{"a|b", "c", false},
		{"a*", "aaa", true},
		{"a*", "", true},
		{"a+", "", false},
		{"a+", "aaa", true},
		{"a?", "", true},
		{"a?", "a", true},
		{"a(b|c)*d+", "abccd", true},
		{"a(b|c)*d+", "ad", true},
		{"a(b|c)*d+", "a", false},
		{`a\*b`, "a*b", true},
		{`a\*b`, "ab", false},
		{"[abc]", "b", true},
		{"[abc]", "d", false},
		{"[a-z]+", "hello", true},
		{"[a-z]+", "Hello", false},
		{"[a-zA-Z0-9]+", "Go1", true},
		{"x[0-9]y", "x5y", true},
		{"x[0-9]y", "xay", false},
		{"[^0-9]+", "hello", true},
		{"[^0-9]+", "hell0", false},
		{"[^abc]", "d", true},
		{"[^abc]", "a", false},
		{`\d+`, "123", true},
		{`\d+`, "12a", false},
		{`\D+`, "abc", true},
		{`\D+`, "a1c", false},
		{`\w+`, "hello_1", true},
		{`\w+`, "hi there", false},
		{`\s`, " ", true},
		{`\s`, "a", false},
		{`a\sb`, "a b", true},
		{"^abc$", "abc", true},
		{"^abc$", "abcd", false},
		{"^abc$", "xabc", false},
		{"^$", "", true},
		{"^$", "a", false},
		{"a^b", "ab", false},
	}

	for _, tc := range cases {
		t.Run(tc.pattern+"/"+tc.input, func(t *testing.T) {
			node, err := parser.New(tc.pattern).Parse()
			if err != nil {
				t.Fatalf("unexpected parse error for %q: %v", tc.pattern, err)
			}

			machine, err := nfa.Compile(node)
			if err != nil {
				t.Fatalf("unexpected compile error for %q: %v", tc.pattern, err)
			}

			if got := matcher.Match(machine, tc.input); got != tc.want {
				t.Fatalf("Match(%q, %q) = %v, want %v", tc.pattern, tc.input, got, tc.want)
			}
		})
	}
}

func TestEngineSearchesEndToEnd(t *testing.T) {
	cases := []struct {
		pattern   string
		input     string
		wantFound bool
		wantMatch string
	}{
		{`\d+`, "abc123xyz", true, "123"},
		{"a+", "xxaaayy", true, "aaa"},
		{"cat", "no match here", false, ""},
		{"^abc", "xabc", false, ""},
		{"^abc", "abcxyz", true, "abc"},
		{"xyz$", "xyzabc", false, ""},
		{"xyz$", "abcxyz", true, "xyz"},
	}

	for _, tc := range cases {
		t.Run(tc.pattern+"/"+tc.input, func(t *testing.T) {
			node, err := parser.New(tc.pattern).Parse()
			if err != nil {
				t.Fatalf("unexpected parse error for %q: %v", tc.pattern, err)
			}

			machine, err := nfa.Compile(node)
			if err != nil {
				t.Fatalf("unexpected compile error for %q: %v", tc.pattern, err)
			}

			start, end, found := matcher.Search(machine, tc.input)
			if found != tc.wantFound {
				t.Fatalf("Search(%q, %q) found = %v, want %v", tc.pattern, tc.input, found, tc.wantFound)
			}

			if found {
				runes := []rune(tc.input)
				if got := string(runes[start:end]); got != tc.wantMatch {
					t.Fatalf("Search(%q, %q) matched %q, want %q", tc.pattern, tc.input, got, tc.wantMatch)
				}
			}
		})
	}
}
