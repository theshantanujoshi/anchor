package regex

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestTrace(t *testing.T) {
	for _, policy := range []MatchPolicy{First, Longest} {
		p, e := Compile("(a|ab)", CompileOptions{Policy: policy})
		if e != nil {
			t.Fatal(e)
		}
		r, e := p.Observe(context.Background(), "ab", ObservationOptions{Trace: true, History: true})
		if e != nil || len(r.Frames) == 0 {
			t.Fatal(r, e)
		}
		want := 1
		if policy == Longest {
			want = 2
		}
		if r.Match.End != want {
			t.Fatal(r.Match)
		}
		again, _ := p.Observe(context.Background(), "ab", ObservationOptions{Trace: true, History: true})
		a, _ := json.Marshal(r)
		b, _ := json.Marshal(again)
		if !reflect.DeepEqual(a, b) {
			t.Fatal("nondeterministic trace")
		}
		if _, e = p.Observe(context.Background(), "ab", ObservationOptions{Trace: true, MaxBytes: 1}); e == nil {
			t.Fatal("unbounded trace")
		}
	}
}
