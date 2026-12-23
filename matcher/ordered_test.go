package matcher_test

import (
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"github.com/theshantanujoshi/anchor/parser"
	"regexp"
	"testing"
)

func TestOrderedAgainstGo(t *testing.T) {
	patterns := []string{"a|ab", "ab|a", "a+", "a*", "a?", "(a|aa)+", "(aa|a)+", "(a?)*", "(a*)+", "(a|ab)*b", "a*b|a+", "(a|b){0,3}", "a{1,3}a", "^a|b$", "a?b?", "(ab|a)b", "(a+|b)*", "(a*)*b"}
	inputs := []string{"", "a", "b", "ab", "aa", "aaa", "aaaaab", "baab", "abab", "éab", "\n"}
	// Enumerate short binary inputs to exercise converging paths and nullable loops.
	for length := 1; length <= 7; length++ {
		for bits := 0; bits < 1<<length; bits++ {
			s := make([]byte, length)
			for i := range s {
				s[i] = 'a'
				if bits&(1<<i) != 0 {
					s[i] = 'b'
				}
			}
			inputs = append(inputs, string(s))
		}
	}
	for _, pattern := range patterns {
		n, err := parser.Parse(pattern, parser.Options{})
		if err != nil {
			t.Fatal(err)
		}
		m, err := nfa.Compile(n)
		if err != nil {
			t.Fatal(err)
		}
		re := regexp.MustCompile(pattern)
		for _, input := range inputs {
			start, end, ok := matcher.SearchFirst(m, input)
			want := re.FindStringIndex(input)
			if ok != (want != nil) {
				t.Fatalf("%q on %q: %v vs %v", pattern, input, ok, want)
			}
			if ok {
				r := []rune(input)
				got := string(r[start:end])
				if got != input[want[0]:want[1]] || len(string(r[:start])) != want[0] {
					t.Fatalf("%q on %q: [%d,%d) %q vs %v", pattern, input, start, end, got, want)
				}
			}
		}
	}
}
