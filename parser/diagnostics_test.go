package parser

import (
	"errors"
	"testing"
)

func TestDiagnosticSpans(t *testing.T) {
	for _, tc := range []struct {
		pattern, code string
		start, end    int
	}{
		{"é)", "unexpected_token", 2, 3},
		{"(é", "unexpected_token", 3, 3},
		{"é[z-a]", "invalid_range", 2, 7},
		{"é[]", "empty_class", 2, 4},
	} {
		_, err := New(tc.pattern).Parse()
		var d *Diagnostic
		if !errors.As(err, &d) {
			t.Fatalf("%q: expected diagnostic, got %v", tc.pattern, err)
		}
		if d.Code != tc.code || d.Start != tc.start || d.End != tc.end {
			t.Fatalf("%q: %+v", tc.pattern, d)
		}
	}
}
