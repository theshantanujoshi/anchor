package regex

import (
	"reflect"
	"regexp"
	"sync"
	"testing"
)

func TestNumberedCaptureConformance(t *testing.T) {
	for _, pattern := range []string{`(a)(b)?`, `((a)+)`, `(a*)(b?)`, `(a|ab)(b?)`, `((a)?b)+`, `(a){0}`, `(a?)*`, `(é)(界)?`} {
		for _, mode := range []EngineMode{NFA, Advanced} {
			if mode == Advanced && pattern == `(a?)*` {
				if _, err := Compile(pattern, CompileOptions{Engine: mode, Policy: First}); err == nil {
					t.Fatal("uncertified capture loop accepted")
				}
				continue
			}
			p, err := Compile(pattern, CompileOptions{Engine: mode, Policy: First})
			if err != nil {
				t.Fatal(err)
			}
			re := regexp.MustCompile(pattern)
			for _, input := range []string{"", "a", "ab", "aba", "abb", "aaa", "bbb", "é界", "xé"} {
				m, err := p.Search(input)
				if err != nil {
					t.Fatal(err)
				}
				want := re.FindStringSubmatchIndex(input)
				if (m != nil) != (want != nil) {
					t.Fatalf("%s %q %q: %+v vs %v", mode, pattern, input, m, want)
				}
				if m == nil {
					continue
				}
				var got []int
				for _, c := range m.Captures {
					got = append(got, c.Start, c.End)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s %q %q: %v vs %v", mode, pattern, input, got, want)
				}
			}
		}
	}
}

func TestCaptureIsolation(t *testing.T) {
	p, err := Compile(`(a)(b)?`, CompileOptions{Policy: First})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, e := p.Search("a")
			if e != nil || m == nil || m.Captures[2].Start != -1 {
				t.Errorf("%+v %v", m, e)
			}
		}()
	}
	wg.Wait()
}
