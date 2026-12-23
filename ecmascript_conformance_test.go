package regex

import (
	"encoding/json"
	"os"
	"reflect"
	"github.com/theshantanujoshi/anchor/internal/textindex"
	"testing"
)

func TestECMAScriptConformance(t *testing.T) {
	requireNative(t, false)
	data, e := os.ReadFile("tests/testdata/ecmascript.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Runtime string
		Edition int
		Cases   []struct {
			Pattern, Flags, Input string
			Spans                 [][]int
		}
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.Runtime != "v24.19.0" || fixture.Edition != 2025 {
		t.Fatal("wrong oracle version")
	}
	for _, c := range fixture.Cases {
		p, e := Compile(c.Pattern, CompileOptions{Parse: Options{Dialect: ECMAScript, Flags: c.Flags}, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		m, e := p.Search(c.Input)
		if e != nil {
			t.Fatal(e)
		}
		var got [][]int
		if m != nil {
			for _, x := range m.Captures {
				got = append(got, []int{x.Start, x.End})
			}
		}
		var want [][]int
		mapping := textindex.UTF16Offsets(c.Input)
		for _, x := range c.Spans {
			if x[0] < 0 {
				want = append(want, []int{-1, -1})
			} else {
				want = append(want, []int{mapping[x[0]], mapping[x[1]]})
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%+v: %v vs %v", c, got, want)
		}
	}
}
