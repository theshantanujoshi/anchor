package regex

import (
	"context"
	"testing"
	"time"
)

func TestECMAScriptState(t *testing.T) {
	requireNative(t, false)
	for _, runtime := range []*JavaScriptRuntime{nil, mustRuntime(t)} {
		s := &ECMAScriptState{Pattern: ".", Flags: "g", Runtime: runtime}
		input := []uint16{0xd83d, 0xde00, 0xd800}
		for i := 0; i < 3; i++ {
			m, e := s.Exec(context.Background(), input)
			if e != nil || m == nil || m.Start != i || m.End != i+1 || s.LastIndex != i+1 {
				t.Fatalf("%+v index=%d %v", m, s.LastIndex, e)
			}
		}
		m, e := s.Exec(context.Background(), input)
		if e != nil || m != nil || s.LastIndex != 0 {
			t.Fatal(m, e)
		}
		s.Flags = "gu"
		m, e = s.Exec(context.Background(), input)
		if e != nil || m.End != 2 {
			t.Fatal(m, e)
		}
		s = &ECMAScriptState{Pattern: "(?:)", Flags: "g", Runtime: runtime}
		m, e = s.Exec(context.Background(), input)
		if e != nil || m.End != 0 || s.LastIndex != 0 {
			t.Fatal(m, e)
		}
		next, e := AdvanceUTF16Index(input, 0, true)
		if e != nil || next != 2 {
			t.Fatal(next, e)
		}
	}
}
func mustRuntime(t *testing.T) *JavaScriptRuntime {
	t.Helper()
	r, e := NewJavaScriptRuntime(JavaScriptRuntimeOptions{Workers: 1, Queue: 4, MaxRequests: 3})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { r.Close() })
	return r
}
func TestECMAScriptSets(t *testing.T) {
	requireNative(t, false)
	for _, tc := range []struct {
		p, s string
		want bool
	}{{`[\p{ASCII}&&\p{Letter}]+`, "ABC", true}, {`[\p{ASCII}&&\p{Letter}]+`, "é", false}, {`[\p{Letter}--[A-Z]]+`, "éa", true}, {`\p{RGI_Emoji}`, "👩‍💻", true}} {
		p, e := Compile(tc.p, CompileOptions{Parse: Options{Dialect: ECMAScript, Flags: "v"}, Policy: First, Timeout: time.Second})
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %t %v", tc, got, e)
		}
	}
	if _, e := Parse("a", Options{Dialect: ECMAScript, Flags: "uv"}); e == nil {
		t.Fatal("u and v accepted")
	}
}
