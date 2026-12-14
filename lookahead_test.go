package regex

import (
	"reflect"
	"testing"
)

func TestLookaheadCapturesAndRollback(t *testing.T) {
	for _, tc := range []struct {
		pattern, input string
		spans          []int
	}{
		{`(?=(?<ahead>ab))a`, "ab", []int{0, 1, 0, 2}},
		{`(?=(a|ab))ab`, "ab", []int{0, 2, 0, 1}},
		{`(?!(a))b`, "b", []int{0, 1, -1, -1}},
		{`(?!(a)b)a`, "ac", []int{0, 1, -1, -1}},
		{`(?:(?=(a))b|a)`, "a", []int{0, 1, -1, -1}},
		{`(?=(a+))a+`, "aaa", []int{0, 3, 0, 3}},
		{`(?=(a+?))a+`, "aaa", []int{0, 3, 0, 1}},
		{`(?=(a*))`, "b", []int{0, 0, 0, 0}},
		{`(?=(é))é`, "xé", []int{1, 3, 1, 3}},
		{`(?=(a(?=(b))))a`, "ab", []int{0, 1, 0, 1, 1, 2}},
		{`a(?=b)`, "ac", nil},
		{`a(?!b)`, "ab", nil},
	} {
		for _, mode := range []EngineMode{Auto, Advanced} {
			p, err := Compile(tc.pattern, CompileOptions{Engine: mode, Policy: First})
			if err != nil {
				t.Fatal(err)
			}
			m, err := p.Search(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			var spans []int
			if m != nil {
				for _, c := range m.Captures {
					spans = append(spans, c.Start, c.End)
				}
			}
			if !reflect.DeepEqual(spans, tc.spans) {
				t.Fatalf("%s %s %q: %v want %v", mode, tc.pattern, tc.input, spans, tc.spans)
			}
		}
	}
}

func TestLookaheadEligibilityAndFullMatch(t *testing.T) {
	for _, pattern := range []string{`(?=a)a`, `(?!b)a`} {
		r, err := Analyze(pattern, Options{})
		if err != nil || r.NFAEligible || !r.AdvancedEligible || r.MatchPolicy != string(First) || !r.CaptureResults {
			t.Fatalf("%+v %v", r, err)
		}
		if _, err := Compile(pattern, CompileOptions{Engine: NFA, Policy: First}); err == nil {
			t.Fatal("NFA accepted lookahead")
		}
		if _, err := Compile(pattern, CompileOptions{}); err == nil {
			t.Fatal("longest accepted lookahead")
		}
		p, err := Compile(pattern, CompileOptions{Policy: First})
		if err != nil {
			t.Fatal(err)
		}
		ok, err := p.Match("a")
		if err != nil || !ok {
			t.Fatalf("%t %v", ok, err)
		}
	}
	r, err := Analyze(`(?=(a))*`, Options{})
	if err != nil || r.AdvancedEligible || r.AdvancedReason != "unsupported_nullable_capture_loop" {
		t.Fatalf("%+v %v", r, err)
	}
}
