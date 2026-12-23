package regex

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/theshantanujoshi/anchor/ast"
)

// ErrorReport is a transport representation; the original error remains usable
// with errors.As/Is. Unknown source locations are null, never invented zeros.
type ErrorReport struct {
	Code    string    `json:"code"`
	Message string    `json:"message"`
	Span    *ast.Span `json:"span"`
}

func DescribeError(err error) ErrorReport {
	if err == nil {
		return ErrorReport{Code: "ok"}
	}
	var d *Diagnostic
	if errors.As(err, &d) {
		r := ErrorReport{Code: d.Code, Message: d.Message}
		if d.End > d.Start && d.Start >= 0 {
			r.Span = &ast.Span{Start: d.Start, End: d.End}
		}
		return r
	}
	if errors.Is(err, context.Canceled) {
		return ErrorReport{Code: "canceled", Message: "operation canceled"}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrorReport{Code: "deadline_exceeded", Message: "operation deadline exceeded"}
	}
	var e *ExecutionError
	if errors.As(err, &e) {
		return ErrorReport{Code: e.Code, Message: e.Code}
	}
	return ErrorReport{Code: "operation_failed", Message: "operation failed; inspect the local error for details"}
}
func (r ErrorReport) JSON() []byte { b, _ := json.Marshal(r); return b }
