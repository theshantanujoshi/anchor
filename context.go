package regex

import (
	"context"
	"github.com/theshantanujoshi/anchor/matcher"
	"unicode/utf8"
)

func (p *Pattern) SearchContext(ctx context.Context, input string) (*Match, error) {
	if ctx == nil {
		return nil, &ExecutionError{Code: "invalid_context"}
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if len(input) > 1<<20 {
		return nil, &ExecutionError{Code: "input_limit"}
	}
	if !utf8.ValidString(input) {
		return nil, &ExecutionError{Code: "invalid_utf8"}
	}
	if p.goRE != nil {
		m, e := p.Search(input)
		if e != nil {
			return nil, e
		}
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		return m, nil
	}
	return p.searchFrom(ctx, input, 0)
}
func (p *Pattern) MatchContext(ctx context.Context, input string) (bool, error) {
	if ctx == nil {
		return false, &ExecutionError{Code: "invalid_context"}
	}
	if e := ctx.Err(); e != nil {
		return false, e
	}
	if len(input) > 1<<20 {
		return false, &ExecutionError{Code: "input_limit"}
	}
	if !utf8.ValidString(input) {
		return false, &ExecutionError{Code: "invalid_utf8"}
	}
	if p.machine != nil {
		return matcher.MatchContext(ctx, p.machine, input)
	}
	if p.isNative {
		if len(input) > 1<<20 {
			return false, &ExecutionError{Code: "input_limit"}
		}
		if !utf8.ValidString(input) {
			return false, &ExecutionError{Code: "invalid_utf8"}
		}
		m, e := p.nativeSearch(ctx, input, 0, true)
		return m != nil, e
	}
	ok, e := p.Match(input)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if e != nil {
		return false, e
	}
	if e = ctx.Err(); e != nil {
		return false, e
	}
	return ok, nil
}
