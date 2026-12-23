package matcher

import (
	"context"
	"reflect"
	"github.com/theshantanujoshi/anchor/nfa"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
	"testing"
)

func TestSinglePassSearch(t *testing.T) {
	patterns := []string{`(a|aa)+b`, `(a)?b`, `(a*)b`, `(ab|a)+`, `(a(b)?)+`, `(?m)^(a*)$`, `\b(a+)\b`, `a*?`, `(a+?)(a*)`, `(a?)*`, `(a*)*`, `a|ab`, `(a){0}`, `a{1,3}?b`}
	inputs := []string{""}
	level := []string{""}
	for d := 0; d < 5; d++ {
		next := []string{}
		for _, prefix := range level {
			for _, r := range []rune{'a', 'b', '\n'} {
				next = append(next, prefix+string(r))
			}
		}
		inputs = append(inputs, next...)
		level = next
	}
	inputs = append(inputs, "éaa界b", strings.Repeat("a", 100)+"b")
	for _, pattern := range patterns {
		node, e := parser.Parse(pattern, parser.Options{})
		if e != nil {
			t.Fatal(e)
		}
		machine, e := nfa.Compile(node)
		if e != nil {
			t.Fatal(e)
		}
		for _, longest := range []bool{false, true} {
			for _, input := range inputs {
				got, e := SearchCapturesFrom(context.Background(), machine, input, longest, 0)
				if e != nil {
					t.Fatal(e)
				}
				want, _ := searchCapturesRestart(context.Background(), machine, input, longest, 0)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s longest=%t %q: %v vs %v", pattern, longest, input, got, want)
				}
			}
		}
	}
}
func BenchmarkSearchSinglePass(b *testing.B) { benchmarkSearch(b, false) }
func BenchmarkSearchRestart(b *testing.B)    { benchmarkSearch(b, true) }
func benchmarkSearch(b *testing.B, restart bool) {
	node, _ := parser.Parse(`a+b`, parser.Options{})
	machine, _ := nfa.Compile(node)
	input := strings.Repeat("a", 2048)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if restart {
			searchCapturesRestart(context.Background(), machine, input, false, 0)
		} else {
			SearchCapturesFrom(context.Background(), machine, input, false, 0)
		}
	}
}
