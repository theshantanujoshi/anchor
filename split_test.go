package regex

import (
	"context"
	"reflect"
	"testing"
)

func TestSplit(t *testing.T) {
	for _, tc := range []struct {
		p, s string
		o    SplitOptions
		want []string
	}{{`,`, ",a,,b,", SplitOptions{}, []string{"", "a", "", "b", ""}}, {`(,)`, "a,b,c", SplitOptions{IncludeCaptures: true}, []string{"a", ",", "b", ",", "c"}}, {`,`, "a,b,c", SplitOptions{MaxParts: 2}, []string{"a", "b,c"}}, {`(,)`, "a,b", SplitOptions{MaxParts: 2, IncludeCaptures: true}, []string{"a,b"}}, {`\B`, "abc", SplitOptions{}, []string{"a", "b", "c"}}, {`\B`, "", SplitOptions{}, []string{""}}} {
		p, e := Compile(tc.p, CompileOptions{})
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.Split(context.Background(), tc.s, tc.o)
		if e != nil || !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%+v: %v %v", tc, got, e)
		}
	}
}
