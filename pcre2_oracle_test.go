package regex

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestPCRE2IndependentOracle(t *testing.T) {
	requireNativePCRE2(t)
	oracle := os.Getenv("ANCHOR_PCRE2_ORACLE")
	if oracle == "" {
		name := "pcre2-oracle"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		oracle = filepath.Join(".artifacts", "pcre2-oracle-build", name)
	}
	if _, e := os.Stat(oracle); e != nil {
		if os.Getenv("ANCHOR_REQUIRE_PCRE2_ORACLE") == "1" {
			t.Fatal(e)
		}
		t.Skip("build independent C oracle first")
	}
	dir := t.TempDir()
	patternFile := filepath.Join(dir, "pattern")
	inputFile := filepath.Join(dir, "subject")
	for _, tc := range []struct{ p, s string }{
		{"(?<=(?<pre>é))(?<x>界)(a)?", "é界"}, {"(a|ab)\\1", "abab"}, {"(?>a|ab)c", "abc"}, {"a++a", "aaa"}, {"(?m)^a$", "x\na\n"}, {"(?i)k", "K"}, {"(a)?(?(1)b|c)", "c"}, {"\\X", "👩‍💻"}, {"a\\Kb", "ab"}, {"(?<=a{1,2})b", "aab"},
	} {
		p, e := Compile(tc.p, CompileOptions{Parse: Options{Dialect: PCRE2Native}, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		os.WriteFile(patternFile, []byte(tc.p), 0600)
		os.WriteFile(inputFile, []byte(tc.s), 0600)
		for _, full := range []bool{false, true} {
			args := []string{"--files", patternFile, inputFile}
			if full {
				args = append(args, "full")
			}
			data, e := exec.Command(oracle, args...).CombinedOutput()
			if e != nil {
				t.Fatalf("%s %v", data, e)
			}
			var want struct {
				Spans [][]int
				Error int
			}
			if e = json.Unmarshal(data, &want); e != nil || want.Error != 0 {
				t.Fatalf("%s %v", data, e)
			}
			if full {
				got, e := p.Match(tc.s)
				if e != nil || got != (want.Spans != nil) {
					t.Fatalf("full %s got%t want%s %v", tc.p, got, data, e)
				}
			} else {
				got, e := p.Search(tc.s)
				if e != nil {
					t.Fatal(e)
				}
				var spans [][]int
				if got != nil {
					for _, c := range got.Captures {
						spans = append(spans, []int{c.Start, c.End})
					}
				}
				if !reflect.DeepEqual(spans, want.Spans) {
					t.Fatalf("%s: %v vs %s", tc.p, spans, data)
				}
			}
		}
	}
}
