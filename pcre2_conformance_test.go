package regex

import (
	"encoding/json"
	"os"
	"github.com/theshantanujoshi/anchor/ast"
	"testing"
)

func TestPCRE2Conformance(t *testing.T) {
	requireNative(t, true)
	b, e := os.ReadFile("tests/testdata/pcre2.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		Package string
		Cases   []struct {
			Pattern  string
			Valid    bool
			Captures int
		}
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	if f.Package != "pcre2-wasm@10.49.3" {
		t.Fatal("wrong version")
	}
	for _, c := range f.Cases {
		n, e := Parse(c.Pattern, Options{Dialect: PCRE2})
		if (e == nil) != c.Valid {
			t.Fatalf("%+v: %v", c, e)
		}
		if c.Valid && n.(*ast.Native).Captures != c.Captures {
			t.Fatal(c, n)
		}
		if c.Valid {
			if _, e := Compile(c.Pattern, CompileOptions{Parse: Options{Dialect: PCRE2}, Policy: First}); e == nil {
				t.Fatal("parse-only became executable")
			}
		}
	}
}
