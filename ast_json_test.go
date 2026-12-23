package regex

import (
	"bytes"
	"encoding/json"
	"github.com/theshantanujoshi/anchor/parser"
	"testing"
)

func TestJSONAST(t *testing.T) {
	source := `é(?<name>a{2,3}?)(?<=a)b`
	d, e := parser.ParseDocument(source, Options{})
	if e != nil {
		t.Fatal(e)
	}
	b, e := d.JSON()
	if e != nil {
		t.Fatal(e)
	}
	again, _ := d.JSON()
	if !bytes.Equal(b, again) {
		t.Fatal("nondeterministic")
	}
	var data map[string]any
	if json.Unmarshal(b, &data) != nil || data["schema"] != "anchor.ast/v1" {
		t.Fatal(string(b))
	}
	var check func(map[string]any)
	check = func(n map[string]any) {
		s, ok := n["span"].(map[string]any)
		if !ok {
			t.Fatal("missing source span", n)
		}
		a, z := int(s["start"].(float64)), int(s["end"].(float64))
		if a < 0 || z < a || z > len(source) {
			t.Fatal(s)
		}
		if children, ok := n["children"].([]any); ok {
			for _, c := range children {
				check(c.(map[string]any))
			}
		}
	}
	check(data["root"].(map[string]any))
}
