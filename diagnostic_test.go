package regex

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestErrorReport(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code string
		span bool
	}{{&Diagnostic{Code: "bad", Start: 2, End: 4, Message: "invalid token"}, "bad", true}, {&ExecutionError{Code: "input_limit"}, "input_limit", false}, {fmt.Errorf("wrapped: %w", context.Canceled), "canceled", false}, {fmt.Errorf("SECRET input"), "operation_failed", false}} {
		r := DescribeError(tc.err)
		if r.Code != tc.code || (r.Span != nil) != tc.span || !json.Valid(r.JSON()) {
			t.Fatal(r)
		}
	}
}
