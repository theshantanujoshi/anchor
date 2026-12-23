package compat_test

import (
	"reflect"
	"github.com/theshantanujoshi/anchor"
	"github.com/theshantanujoshi/anchor/compat"
	"testing"
)

func TestTranslation(t *testing.T) {
	for _, source := range []string{`(?i)(?<x>a+)b?`, `(?m)^a$`, `(a|ab){1,3}?`, `.[a-z]`, `\bword\b`} {
		tr, e := compat.Translate(source, regex.Options{}, regex.Go)
		if e != nil {
			t.Fatal(e)
		}
		p, e := regex.Compile(source, regex.CompileOptions{Policy: regex.First})
		if e != nil {
			t.Fatal(e)
		}
		q, e := regex.Compile(tr.Pattern, regex.CompileOptions{Parse: tr.Options, Policy: regex.First})
		if e != nil {
			t.Fatal(e)
		}
		for _, s := range []string{"", "aaab", "AAb", "a\n", "word", "界a"} {
			a, e := p.Search(s)
			if e != nil {
				t.Fatal(e)
			}
			b, e := q.Search(s)
			if e != nil || !reflect.DeepEqual(a, b) {
				t.Fatalf("%s %q: %+v %+v %v", source, s, a, b, e)
			}
		}
	}
	if _, e := compat.Translate(`(a)\1`, regex.Options{}, regex.Go); e == nil {
		t.Fatal("lossy reference conversion")
	}
}
