package native

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func pcreAvailable(t *testing.T) {
	t.Helper()
	_, e := RunPCRE2(context.Background(), Request{Op: "parse", Pattern: "a"}, time.Second)
	if e != nil {
		if os.Getenv("ANCHOR_REQUIRE_PCRE2_NATIVE") == "1" {
			t.Fatal(e)
		}
		t.Skip(e)
	}
}
func TestPCRE2AdapterSpans(t *testing.T) {
	pcreAvailable(t)
	r, e := RunPCRE2(context.Background(), Request{Op: "search", Pattern: "(?<=(?<pre>é))(?<x>界)(a)?", Input: "é界"}, time.Second)
	if e != nil || !reflect.DeepEqual(r.Spans, [][]int{{2, 5}, {0, 2}, {2, 5}, {-1, -1}}) || r.Names["x"] != 2 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestPCRE2AdapterLimits(t *testing.T) {
	pcreAvailable(t)
	for _, tc := range []struct {
		limit map[string]uint32
		want  string
	}{
		{map[string]uint32{"match": 1, "depth": 1000, "heap_kib": 32768}, "pcre2_match_limit"},
		{map[string]uint32{"match": 10000000, "depth": 1, "heap_kib": 32768}, "pcre2_depth_limit"},
		{map[string]uint32{"match": 10000000, "depth": 10000, "heap_kib": 1}, "pcre2_heap_limit"},
	} {
		_, e := RunPCRE2(context.Background(), Request{Op: "search", Pattern: "(*NO_AUTO_POSSESS)(*NO_START_OPT)(a+)+$", Input: strings.Repeat("a", 120) + "!", Limits: tc.limit}, time.Second)
		if e == nil || e.Error() != tc.want {
			t.Fatalf("want %s got %v", tc.want, e)
		}
	}
}
