package regex

import (
	"context"
	"github.com/theshantanujoshi/anchor/internal/native"
	"time"
)

// ECMAScriptState is a per-caller mutable JS RegExp state. Offsets are UTF-16
// code units, and inputs may contain lone surrogates. Exec does not advance an
// empty match automatically, matching RegExp.exec rather than matchAll.
type ECMAScriptState struct {
	Pattern   string
	Flags     string
	LastIndex int
	Timeout   time.Duration
	Runtime   *JavaScriptRuntime
}
type UTF16Match struct {
	Start, End int
	Captures   []Capture
}

func (s *ECMAScriptState) Exec(ctx context.Context, input []uint16) (*UTF16Match, error) {
	if ctx == nil {
		return nil, &ExecutionError{Code: "invalid_context"}
	}
	if s.LastIndex < 0 {
		return nil, &ExecutionError{Code: "invalid_offset"}
	}
	if len(input) > 1<<20 {
		return nil, &ExecutionError{Code: "input_limit"}
	}
	units := append([]uint16{}, input...)
	if units == nil {
		units = []uint16{}
	}
	q := native.Request{Op: "state", Pattern: s.Pattern, Flags: s.Flags, Units: units, Input: "", Offset: s.LastIndex}
	var r native.Response
	var e error
	if s.Runtime != nil {
		r, e = s.Runtime.pool.Call(ctx, q, nativeBudget(s.Timeout))
	} else {
		r, e = native.Run(ctx, q, nativeBudget(s.Timeout))
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if e != nil {
		return nil, &ExecutionError{Code: e.Error()}
	}
	s.LastIndex = r.LastIndex
	if r.Spans == nil {
		return nil, nil
	}
	m := &UTF16Match{}
	for _, pair := range r.Spans {
		if len(pair) != 2 {
			return nil, &ExecutionError{Code: "native_protocol"}
		}
		a, b := pair[0], pair[1]
		if !(a == -1 && b == -1) && (a < 0 || b < a || b > len(input)) {
			return nil, &ExecutionError{Code: "native_protocol"}
		}
		m.Captures = append(m.Captures, Capture{Start: a, End: b})
	}
	if len(m.Captures) == 0 {
		return nil, &ExecutionError{Code: "native_protocol"}
	}
	m.Start, m.End = m.Captures[0].Start, m.Captures[0].End
	return m, nil
}
func AdvanceUTF16Index(input []uint16, index int, unicode bool) (int, error) {
	if index < 0 || index > len(input) {
		return 0, &ExecutionError{Code: "invalid_offset"}
	}
	if unicode && index+1 < len(input) && input[index] >= 0xd800 && input[index] <= 0xdbff && input[index+1] >= 0xdc00 && input[index+1] <= 0xdfff {
		return index + 2, nil
	}
	return index + 1, nil
}
