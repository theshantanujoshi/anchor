package regex

import (
	"context"
	"reflect"
	"testing"
)

func TestBoundedCaptureHistory(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		want []CaptureEvent
	}{
		{"(a)+", "aaa", []CaptureEvent{{Group: 1, Start: 0, End: 1}, {Group: 1, Start: 1, End: 2}, {Group: 1, Start: 2, End: 3}}},
		{"(?:(a)b|a)c", "ac", nil},
		{"(é)+", "éé", []CaptureEvent{{Group: 1, Start: 0, End: 2}, {Group: 1, Start: 2, End: 4}}},
	} {
		p, e := Compile(tc.p, CompileOptions{Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		r, e := p.Observe(context.Background(), tc.s, ObservationOptions{History: true})
		if e != nil || !reflect.DeepEqual(r.History, tc.want) {
			t.Fatalf("%s: %+v %v", tc.p, r, e)
		}
	}
	p, _ := Compile("(a)+", CompileOptions{Policy: First})
	if _, e := p.Observe(context.Background(), "aaa", ObservationOptions{History: true, MaxEvents: 1}); e == nil {
		t.Fatal("unbounded history")
	}
}
