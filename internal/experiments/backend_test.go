package experiments

import (
	"github.com/dlclark/regexp2"
	"strings"
	"testing"
	"time"
)

func TestBackendSemantics(t *testing.T) {
	defer regexp2.StopTimeoutClock()
	for _, tc := range []struct {
		pattern, input, want string
		index                int
	}{
		{`foo(?=bar)`, "foobar", "foo", 0},
		{`a|ab`, "ab", "a", 0},
		{`界(?=x)`, "é界x", "界", 1},
		{`.`, "😀", "😀", 0},
	} {
		re, err := regexp2.Compile(tc.pattern, 0)
		if err != nil {
			t.Fatal(err)
		}
		re.MatchTimeout = 100 * time.Millisecond
		m, err := re.FindStringMatch(tc.input)
		if err != nil {
			t.Fatal(err)
		}
		if m == nil || m.String() != tc.want || m.Index != tc.index {
			t.Fatalf("%q: %+v", tc.pattern, m)
		}
		t.Logf("%q => %q at rune offset %d", tc.pattern, m.String(), m.Index)
	}
}

func TestBackendTimeoutStopsExecution(t *testing.T) {
	defer regexp2.StopTimeoutClock()
	re, err := regexp2.Compile(`^(a+)+$`, 0)
	if err != nil {
		t.Fatal(err)
	}
	re.MatchTimeout = 10 * time.Millisecond
	start := time.Now()
	_, err = re.FindStringMatch(strings.Repeat("a", 10000) + "!")
	if err == nil || !strings.HasPrefix(err.Error(), "match timeout after ") {
		t.Fatalf("expected internal timeout, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("timeout returned too late: %v", elapsed)
	} else {
		t.Logf("synchronous execution returned on timeout after %v", elapsed)
	}
	// Reuse after exhaustion must work, proving the call has returned and its runner is reusable.
	m, err := re.FindStringMatch("aaa")
	if err != nil || m == nil {
		t.Fatalf("reuse failed: %v", err)
	}
}

func TestBackendSemanticDifferences(t *testing.T) {
	for _, tc := range []struct {
		pattern, input string
		want           bool
	}{
		{`^\d$`, "٣", true}, {`^.$`, "\n", false}, {`a$`, "a\n", true},
	} {
		re, err := regexp2.Compile(tc.pattern, 0)
		if err != nil {
			t.Fatal(err)
		}
		got, err := re.MatchString(tc.input)
		if err != nil || got != tc.want {
			t.Fatalf("%q: %v %v", tc.pattern, got, err)
		}
	}
}
