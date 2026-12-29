package regex

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestOptimization(t *testing.T) {
	for _, pattern := range []string{"abc(a|ab)+", "é(a)?b", "(a)b", "(?m)^abc", "abc\\b", "a|ab", "a*?", "(?i)abc"} {
		for _, policy := range []MatchPolicy{First, Longest} {
			original, e := Compile(pattern, CompileOptions{Policy: policy})
			if e != nil {
				continue
			}
			optimized, e := Compile(pattern, CompileOptions{Policy: policy, EnableOptimizations: true})
			if e != nil {
				t.Fatal(e)
			}
			for _, input := range []string{"", "abcab", "xabcaa", "éab", "a", "ab", "aabc", "ABC", strings.Repeat("x", 1000)} {
				a, e := original.Search(input)
				if e != nil {
					t.Fatal(e)
				}
				b, e := optimized.Search(input)
				if e != nil || !reflect.DeepEqual(a, b) {
					t.Fatalf("%s %s %q %+v %+v %v", pattern, policy, input, a, b, e)
				}
				fa, _ := original.FindAll(context.Background(), input, IterationOptions{MaxMatches: 2000})
				fb, e := optimized.FindAll(context.Background(), input, IterationOptions{MaxMatches: 2000})
				if e != nil || !reflect.DeepEqual(fa, fb) {
					t.Fatal(pattern, input, e)
				}
			}
		}
	}
}
