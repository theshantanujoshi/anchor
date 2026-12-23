package experiments

import (
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
	"testing"
)

func TestBoundedDFA(t *testing.T) {
	for _, p := range []string{`a*b`, `(?:a|b)*a(?:a|b){5}`, `[a-z]+`, `.+`} {
		node, e := parser.Parse(p, parser.Options{})
		if e != nil {
			t.Fatal(e)
		}
		machine, _ := nfa.Compile(node)
		for _, limit := range []int{0, 2, 16} {
			d, e := NewBoundedDFA(node, limit)
			if e != nil {
				t.Fatal(e)
			}
			for _, s := range []string{"", "b", "aaab", "abababaa", "é界", strings.Repeat("a", 40) + "b"} {
				got, _ := d.Match(s)
				if got != matcher.Match(machine, s) || len(d.cache) > limit {
					t.Fatalf("%s %q limit %d", p, s, limit)
				}
			}
		}
	}
	for _, p := range []string{`(a)`, `^a`, `a+?`, `a(?=b)`} {
		node, _ := parser.Parse(p, parser.Options{})
		if _, e := NewBoundedDFA(node, 4); e == nil {
			t.Fatal("ineligible accepted", p)
		}
	}
}
func BenchmarkDFABounded(b *testing.B) {
	node, _ := parser.Parse(`(?:a|b)*b`, parser.Options{})
	d, _ := NewBoundedDFA(node, 64)
	s := strings.Repeat("ab", 128)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		d.Match(s)
	}
}
func BenchmarkDFANFA(b *testing.B) {
	node, _ := parser.Parse(`(?:a|b)*b`, parser.Options{})
	m, _ := nfa.Compile(node)
	s := strings.Repeat("ab", 128)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		matcher.Match(m, s)
	}
}
