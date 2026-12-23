package lint

import (
	"github.com/theshantanujoshi/anchor/parser"
	"testing"
)

func TestLint(t *testing.T) {
	f, e := Check(`é(a+)+[A-z]`, parser.Options{})
	if e != nil || len(f) != 2 {
		t.Fatalf("%+v %v", f, e)
	}
	for _, x := range f {
		if x.Span == nil || x.Span.Start < 2 {
			t.Fatal(x)
		}
	}
	f, e = Check(`a\+b`, parser.Options{})
	if e != nil || len(f) != 0 {
		t.Fatal(f, e)
	}
	f, e = Check(`\q`, parser.Options{})
	if e != nil || len(f) != 1 || f[0].Severity != "error" {
		t.Fatal(f, e)
	}
}
