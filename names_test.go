package regex

import (
	"reflect"
	"testing"
)

func TestNamedCaptures(t *testing.T) {
	for _, mode := range []EngineMode{NFA, Advanced} {
		p, e := Compile(`(?<outer>(?<word>é))(x)?(?<tail>b)?`, CompileOptions{Engine: mode, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		want := map[string]int{"outer": 1, "word": 2, "tail": 4}
		if !reflect.DeepEqual(p.GroupNames(), want) {
			t.Fatal(p.GroupNames())
		}
		names := p.GroupNames()
		names["word"] = 999
		m, e := p.Search("é")
		if e != nil {
			t.Fatal(e)
		}
		c, ok := p.NamedCapture(m, "word")
		if !ok || c.Start != 0 || c.End != 2 {
			t.Fatalf("%s: %+v", mode, c)
		}
		c, ok = p.NamedCapture(m, "tail")
		if !ok || c.Start != -1 || c.End != -1 {
			t.Fatal(c)
		}
		if _, ok = p.NamedCapture(m, "missing"); ok {
			t.Fatal("unknown name exists")
		}
		if _, ok = p.NamedCapture(nil, "word"); ok {
			t.Fatal("nil result accepted")
		}
	}
}

func TestInvalidNamedGroups(t *testing.T) {
	for _, pattern := range []string{`(?<>a)`, `(?<1a>a)`, `(?<a-b>a)`, `(?<a>a)(?<a>b)`, `(?<é>a)`, `(?<name`, `(?P<name>a)`} {
		if _, e := Parse(pattern, Options{}); e == nil {
			t.Errorf("accepted %q", pattern)
		}
	}
	if _, e := Parse(`(?<name>a)`, Options{Dialect: Baseline}); e == nil {
		t.Fatal("baseline accepted named syntax")
	}
}
