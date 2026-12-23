package tests

import (
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"github.com/theshantanujoshi/anchor/parser"
	"testing"
)

func TestBoundedRepetition(t *testing.T) {
	for _, tc := range []struct {
		pattern, input string
		want           bool
	}{
		{"a{2}", "aa", true}, {"a{2}", "a", false}, {"a{2}", "aaa", false},
		{"a{2,4}", "aaaa", true}, {"a{2,4}", "aaaaa", false},
		{"a{2,}", "aaaaa", true}, {"a{0}", "", true}, {"a{0}", "a", false},
		{"(ab){2,3}", "ababab", true}, {"(a{2}){3}", "aaaaaa", true},
		{"a{0,2}b", "b", true}, {`\{2\}`, "{2}", true},
	} {
		n, err := parser.Parse(tc.pattern, parser.Options{})
		if err != nil {
			t.Fatal(err)
		}
		m, err := nfa.Compile(n)
		if err != nil {
			t.Fatal(err)
		}
		if got := matcher.Match(m, tc.input); got != tc.want {
			t.Errorf("%q on %q = %v", tc.pattern, tc.input, got)
		}
	}
}

func TestRepetitionErrorsAndExpansionLimit(t *testing.T) {
	for _, pattern := range []string{"a{3,2}", "a{1001}", "a{999999999999999999999}", "a{}", "a{,2}", "a{2", "a{2}{3}", "a{+2}"} {
		if _, err := parser.Parse(pattern, parser.Options{}); err == nil {
			t.Errorf("accepted %q", pattern)
		}
	}
	n, err := parser.Parse("(a{1000}){1000}", parser.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = nfa.Compile(n); err == nil {
		t.Fatal("unbounded expansion accepted")
	}
	n, err = parser.Parse("a{2}", parser.Options{Dialect: parser.Baseline})
	if err != nil {
		t.Fatal(err)
	}
	m, err := nfa.Compile(n)
	if err != nil {
		t.Fatal(err)
	}
	if !matcher.Match(m, "a{2}") {
		t.Fatal("baseline brace behavior changed")
	}
}
