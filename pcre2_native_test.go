package regex

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"
)

func requireNativePCRE2(t *testing.T) {
	t.Helper()
	if _, e := Parse("a", Options{Dialect: PCRE2Native}); e != nil {
		if os.Getenv("ANCHOR_REQUIRE_PCRE2_NATIVE") == "1" {
			t.Fatal(e)
		}
		t.Skip(e)
	}
}
func TestPCRE2Execution(t *testing.T) {
	requireNativePCRE2(t)
	for _, tc := range []struct {
		p, s  string
		spans []int
	}{
		{`(?<=(?<pre>é))(?<x>界)(a)?`, "é界", []int{2, 5, 0, 2, 2, 5, -1, -1}},
		{`(a|ab)\1`, "abab", []int{0, 4, 0, 2}},
		{`(?>a|ab)c`, "abc", nil}, {`a++a`, "aaa", nil},
		{`(?:(a)b|a)c`, "ac", []int{0, 2, -1, -1}},
	} {
		p, e := Compile(tc.p, CompileOptions{Parse: Options{Dialect: PCRE2Native}, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		m, e := p.Search(tc.s)
		if e != nil {
			t.Fatal(e)
		}
		var spans []int
		if m != nil {
			for _, c := range m.Captures {
				spans = append(spans, c.Start, c.End)
			}
		}
		if !reflect.DeepEqual(spans, tc.spans) {
			t.Fatalf("%s %v want %v", tc.p, spans, tc.spans)
		}
	}
}
func TestPCRE2ExecutionContextAndLimits(t *testing.T) {
	requireNativePCRE2(t)
	p, e := Compile(`(*NO_START_OPT)(a+)+$`, CompileOptions{Parse: Options{Dialect: PCRE2Native}, Policy: First, PCRE2Limits: PCRE2Limits{Match: 1}, Timeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	_, e = p.Search("aaaa!")
	if e == nil || e.Error() != "pcre2_match_limit" {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = p.SearchContext(ctx, "a"); e != context.Canceled {
		t.Fatal(e)
	}
	p, e = Compile(`a|ab`, CompileOptions{Parse: Options{Dialect: PCRE2Native}, Policy: First})
	if e != nil {
		t.Fatal(e)
	}
	ok, e := p.Match("ab")
	if e != nil || !ok {
		t.Fatal(ok, e)
	}
	if _, e = p.FindAll(context.Background(), "ab", IterationOptions{}); e == nil {
		t.Fatal("uncertified iteration")
	}
}
