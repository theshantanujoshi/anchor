package regex

import (
	"context"
	"encoding/json"
	"github.com/theshantanujoshi/anchor/internal/textindex"
	"github.com/theshantanujoshi/anchor/matcher"
	"strings"
	"unicode/utf8"
)

const MaxResultBytes = 4 << 20

type IterationOptions struct {
	MaxMatches int
	MaxBytes   int
}
type Iterator struct {
	p                             *Pattern
	ctx                           context.Context
	input                         string
	options                       IterationOptions
	offset, count, bytes, lastEnd int
	done                          bool
	goMatches                     [][]int
	goReady                       bool
}

func (p *Pattern) Iterator(ctx context.Context, input string, options IterationOptions) (*Iterator, error) {
	if p.isPCRE2 {
		return nil, &ExecutionError{Code: "unsupported_pcre2_iteration"}
	}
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
	if options.MaxMatches < 0 || options.MaxMatches > 10000 || options.MaxBytes < 0 || options.MaxBytes > MaxResultBytes {
		return nil, &ExecutionError{Code: "invalid_iteration_limit"}
	}
	if options.MaxMatches == 0 {
		options.MaxMatches = 1000
	}
	if options.MaxBytes == 0 {
		options.MaxBytes = MaxResultBytes
	}
	if options.MaxBytes < 2 {
		return nil, &ExecutionError{Code: "output_limit"}
	}
	return &Iterator{p: p, ctx: ctx, input: input, options: options, lastEnd: -1, bytes: 2}, nil
}
func (p *Pattern) searchFrom(ctx context.Context, input string, offset int) (*Match, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if p.isNative {
		return p.nativeSearch(ctx, input, offset, false)
	}
	if p.advanced != nil {
		m, e := p.advanced.SearchFrom(input, offset)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if e != nil {
			return nil, e
		}
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		return m, nil
	}
	if p.prefix != "" {
		candidate := strings.Index(input[offset:], p.prefix)
		if candidate < 0 {
			return nil, nil
		}
		offset += candidate
	}
	slots, e := matcher.SearchCapturesFrom(ctx, p.machine, input, p.policy == Longest, utf8.RuneCountInString(input[:offset]))
	if e != nil {
		return nil, e
	}
	if slots == nil {
		return nil, nil
	}
	mapping := []int{}
	for offset := range input {
		mapping = append(mapping, offset)
	}
	mapping = append(mapping, len(input))
	for i, slot := range slots {
		if slot >= 0 {
			slots[i] = mapping[slot]
		}
	}
	return indexMatch(slots), nil
}
func (it *Iterator) Next() (*Match, error) {
	if it.done {
		return nil, nil
	}
	if e := it.ctx.Err(); e != nil {
		it.done = true
		return nil, e
	}
	if it.p.goRE != nil && !it.goReady {
		it.goReady = true
		size := 16 * (it.p.goRE.NumSubexp() + 1)
		n := min(it.options.MaxMatches+1, it.options.MaxBytes/max(1, size)+1)
		it.goMatches = it.p.goRE.FindAllStringSubmatchIndex(it.input, n)
		if e := it.ctx.Err(); e != nil {
			it.done = true
			return nil, e
		}
	}
	for !it.done {
		var m *Match
		var e error
		if it.p.goRE != nil {
			if len(it.goMatches) == 0 {
				it.done = true
				return nil, nil
			}
			m = indexMatch(it.goMatches[0])
			it.goMatches = it.goMatches[1:]
		} else {
			m, e = it.p.searchFrom(it.ctx, it.input, it.offset)
		}
		if e != nil {
			it.done = true
			return nil, e
		}
		if m == nil {
			it.done = true
			return nil, nil
		}
		empty := m.Start == m.End
		suppress := !it.p.isNative && empty && m.End == it.lastEnd
		it.offset = m.End
		if empty {
			if m.End == len(it.input) {
				it.done = true
			} else {
				_, size := utf8.DecodeRuneInString(it.input[m.End:])
				if it.p.isNative && !hasUnicodeFlag(it.p.nativeFlags) && size == 4 {
					it.done = true
					return nil, &ExecutionError{Code: "unrepresentable_utf16_progress"}
				}
				it.offset += size
			}
		}
		if suppress {
			continue
		}
		if it.count >= it.options.MaxMatches {
			it.done = true
			return nil, &ExecutionError{Code: "match_limit"}
		}
		encoded, encodeErr := json.Marshal(m)
		if encodeErr != nil {
			it.done = true
			return nil, encodeErr
		}
		size := len(encoded) + 1
		if it.bytes+size > it.options.MaxBytes {
			it.done = true
			return nil, &ExecutionError{Code: "output_limit"}
		}
		it.bytes += size
		it.count++
		it.lastEnd = m.End
		return m, nil
	}
	return nil, nil
}
func hasUnicodeFlag(flags string) bool {
	for _, c := range flags {
		if c == 'u' || c == 'v' {
			return true
		}
	}
	return false
}
func (p *Pattern) FindAll(ctx context.Context, input string, options IterationOptions) ([]*Match, error) {
	it, e := p.Iterator(ctx, input, options)
	if e != nil {
		return nil, e
	}
	out := []*Match{}
	for {
		m, e := it.Next()
		if e != nil {
			return out, e
		}
		if m == nil {
			return out, nil
		}
		out = append(out, m)
	}
}

// UTF16StartIndex is useful when interoperating with a stateless JS lastIndex.
// It rejects offsets inside a Go UTF-8 scalar rather than guessing a boundary.
func UTF16StartIndex(input string, byteOffset int) (int, error) {
	if !utf8.ValidString(input) {
		return 0, &ExecutionError{Code: "invalid_utf8"}
	}
	x, ok := textindex.ByteToUTF16(input, byteOffset)
	if !ok {
		return 0, &ExecutionError{Code: "invalid_offset"}
	}
	return x, nil
}
