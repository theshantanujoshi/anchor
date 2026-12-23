package analysis

import (
	"reflect"
	"github.com/theshantanujoshi/anchor/parser"
	"testing"
)

func TestAnalysisCapabilities(t *testing.T) {
	r, err := Analyze("((a)(?:b)){2}", parser.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Captures != 2 || !r.NFAEligible || !r.CaptureResults || r.EstimatedStates != 18 {
		t.Fatalf("%+v", r)
	}
	if !reflect.DeepEqual(r.Features, []string{"bounded_repetition", "groups", "literals"}) {
		t.Fatal(r.Features)
	}
	r, err = Analyze("(a{1000}){1000}", parser.Options{})
	if err != nil || r.NFAEligible || r.Reason == "" {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err = Analyze("a", parser.Options{Dialect: "pcre2"}); err == nil {
		t.Fatal("unsupported profile accepted")
	}
	if _, err = Analyze("((a))", parser.Options{MaxDepth: 1}); err == nil {
		t.Fatal("depth limit ignored")
	}
	r, err = Analyze(`\(a\)`, parser.Options{})
	if err != nil || r.Captures != 0 || !reflect.DeepEqual(r.Features, []string{"literals"}) {
		t.Fatalf("%+v %v", r, err)
	}
}
