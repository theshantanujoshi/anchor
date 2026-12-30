package regex

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestECMAScriptIndependentAdditions(t *testing.T) {
	requireNative(t, false)
	data, err := os.ReadFile("tests/testdata/ecmascript_additions.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Runtime, Unicode string
		States           []struct {
			Pattern, Flags string
			Units          []uint16
			Steps          []struct {
				Spans     [][]int
				LastIndex int
			}
		}
		Replacements []struct{ Template, Want string }
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Runtime != "v24.19.0" || fixture.Unicode != "17.0" {
		t.Fatal("wrong oracle runtime")
	}
	for _, runtime := range []*JavaScriptRuntime{nil, mustRuntime(t)} {
		for _, c := range fixture.States {
			s := &ECMAScriptState{Pattern: c.Pattern, Flags: c.Flags, Runtime: runtime, Timeout: time.Second}
			for _, step := range c.Steps {
				m, e := s.Exec(context.Background(), c.Units)
				if e != nil {
					t.Fatal(e)
				}
				var spans [][]int
				if m != nil {
					for _, x := range m.Captures {
						spans = append(spans, []int{x.Start, x.End})
					}
				}
				if !reflect.DeepEqual(spans, step.Spans) || s.LastIndex != step.LastIndex {
					t.Fatalf("%s: %v index%d want %+v", c.Pattern, spans, s.LastIndex, step)
				}
				if m != nil && m.Start == m.End {
					s.LastIndex, e = AdvanceUTF16Index(c.Units, s.LastIndex, strings.ContainsAny(c.Flags, "uv"))
					if e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
	p, err := Compile("(?<x>a)(b)?", CompileOptions{Policy: First})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range fixture.Replacements {
		got, e := p.Replace(context.Background(), "a ab", c.Template, ReplaceOptions{Dialect: ECMAScriptTemplate})
		if e != nil || got != c.Want {
			t.Fatalf("%s: %q want %q %v", c.Template, got, c.Want, e)
		}
	}
}
