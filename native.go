package regex

import (
	"context"
	"github.com/theshantanujoshi/anchor/internal/native"
	"github.com/theshantanujoshi/anchor/internal/textindex"
	"time"
)

func (p *Pattern) nativeSearch(ctx context.Context, input string, offset int, full bool) (*Match, error) {
	if p.isPCRE2 {
		return p.pcreSearch(ctx, input, offset, full)
	}
	op := "search"
	if full {
		op = "full"
	}
	u, ok := textindex.ByteToUTF16(input, offset)
	if !ok {
		return nil, &ExecutionError{Code: "invalid_offset"}
	}
	q := native.Request{Op: op, Pattern: p.nativePattern, Flags: p.nativeFlags, Input: input, Offset: u}
	var r native.Response
	var e error
	if p.javascriptRuntime != nil {
		r, e = p.javascriptRuntime.pool.Call(ctx, q, p.nativeTimeout)
	} else {
		r, e = native.Run(ctx, q, p.nativeTimeout)
	}
	if e != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &ExecutionError{Code: e.Error()}
	}
	if r.Spans == nil {
		return nil, nil
	}
	mapping := textindex.UTF16Offsets(input)
	m := &Match{}
	for _, pair := range r.Spans {
		if len(pair) != 2 {
			return nil, &ExecutionError{Code: "native_protocol"}
		}
		a, b := pair[0], pair[1]
		if a < 0 && b < 0 {
			m.Captures = append(m.Captures, Capture{Start: -1, End: -1})
			continue
		}
		if a < 0 || b < a || b >= len(mapping) || mapping[a] < 0 || mapping[b] < 0 {
			return nil, &ExecutionError{Code: "unrepresentable_utf16_match"}
		}
		m.Captures = append(m.Captures, Capture{Start: mapping[a], End: mapping[b]})
	}
	if len(m.Captures) == 0 {
		return nil, &ExecutionError{Code: "native_protocol"}
	}
	m.Start, m.End = m.Captures[0].Start, m.Captures[0].End
	return m, nil
}
func nativeBudget(t time.Duration) time.Duration {
	if t == 0 {
		return time.Second
	}
	return t
}
