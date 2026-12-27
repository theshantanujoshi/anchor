package syntax

import (
	"github.com/theshantanujoshi/anchor/parser"
	"testing"
)

func TestLosslessIncrementalRecovery(t *testing.T) {
	for _, source := range []string{"é(?i:a)\\+", "(?<x>a{2,3})", "[a\\-z]", "(?i:", "[abc", "\\", "(?x)a # comment\nb"} {
		tree, e := Parse(source, parser.Options{})
		if e != nil || tree.RoundTrip() != source {
			t.Fatalf("%q %+v %v", source, tree, e)
		}
		next, e := tree.Apply(len(source), len(source), ")", parser.Options{})
		if e != nil || next.RoundTrip() != source+")" || next.Version != 1 {
			t.Fatal(next, e)
		}
	}
	tree, _ := Parse("é(", parser.Options{})
	if len(tree.Diagnostics) == 0 {
		t.Fatal("missing incomplete diagnostic")
	}
	if _, e := tree.Apply(1, 1, "a", parser.Options{}); e == nil {
		t.Fatal("split scalar edit")
	}
}
