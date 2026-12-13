package engine

import (
	"errors"
	"github.com/dlclark/regexp2"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAdvancedOffsetsAndReuse(t *testing.T) {
	defer regexp2.StopTimeoutClock()
	re, err := CompileAdvanced(`界(?=x)`, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, e := re.Search("é界x")
			if e != nil || m == nil || m.Start != 2 || m.End != 5 {
				t.Errorf("%+v %v", m, e)
			}
		}()
	}
	wg.Wait()
	if m, e := re.Search("none"); m != nil || e != nil {
		t.Fatalf("%+v %v", m, e)
	}
	for _, pattern := range []string{`$`, `(?=é)`} {
		r, e := CompileAdvanced(pattern, 100*time.Millisecond)
		if e != nil {
			t.Fatal(e)
		}
		m, e := r.Search("é")
		if e != nil || m == nil || m.Start != m.End {
			t.Fatalf("%+v %v", m, e)
		}
	}
}

func TestAdvancedLimits(t *testing.T) {
	defer regexp2.StopTimeoutClock()
	if _, e := CompileAdvanced("a", 0); e == nil {
		t.Fatal("unlimited execution accepted")
	}
	r, e := CompileAdvanced(`^(a+)+$`, time.Millisecond)
	if e != nil {
		t.Fatal(e)
	}
	_, e = r.Search(strings.Repeat("a", 10000) + "!")
	var limit *Error
	if !errors.As(e, &limit) || limit.Code != "execution_limit" {
		t.Fatalf("%v", e)
	}
	if _, e = r.Search(strings.Repeat("x", (1<<20)+1)); !errors.As(e, &limit) || limit.Code != "input_limit" {
		t.Fatalf("%v", e)
	}
}
