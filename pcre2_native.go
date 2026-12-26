package regex

import (
	"context"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/internal/native"
	"time"
	"unicode"
	"unicode/utf8"
)

type PCRE2Limits struct {
	Match   uint32
	Depth   uint32
	HeapKiB uint32
}

func compilePCRE2(source string, options CompileOptions, p *Pattern, node ast.Node) (*Pattern, error) {
	if options.Policy != First {
		return nil, &ExecutionError{Code: "incompatible_policy"}
	}
	if options.Engine != Auto && options.Engine != PCRE2Interpreter {
		return nil, &ExecutionError{Code: "unsupported_profile_engine"}
	}
	limits := options.PCRE2Limits
	if limits.Match == 0 {
		limits.Match = 1000000
	}
	if limits.Depth == 0 {
		limits.Depth = 1000
	}
	if limits.HeapKiB == 0 {
		limits.HeapKiB = 32768
	}
	if limits.Match > 10000000 || limits.Depth > 10000 || limits.HeapKiB > 65536 {
		return nil, &ExecutionError{Code: "invalid_pcre2_limit"}
	}
	p.nativeTimeout = nativeBudget(options.Timeout)
	if p.nativeTimeout <= 0 || p.nativeTimeout > time.Second {
		return nil, &ExecutionError{Code: "invalid_timeout"}
	}
	x := node.(*ast.Native)
	p.captureCount = x.Captures
	p.names = x.Names
	p.nativePattern = source
	p.nativeFlags = options.Parse.Flags
	p.isPCRE2 = true
	p.isNative = true
	p.backend = PCRE2Interpreter
	p.pcreLimits = map[string]uint32{"match": limits.Match, "depth": limits.Depth, "heap_kib": limits.HeapKiB}
	return p, nil
}
func (p *Pattern) pcreSearch(ctx context.Context, input string, offset int, full bool) (*Match, error) {
	op := "search"
	if full {
		op = "full"
	}
	q := native.Request{Op: op, Pattern: p.nativePattern, Flags: p.nativeFlags, Input: input, Offset: offset, Limits: p.pcreLimits, ProjectReferences: p.projectReferences, OriginalCaptures: p.captureCount}
	if p.referenceUnicode {
		q.FoldMap = map[string]string{}
		for _, r := range input {
			canonical := r
			for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
				if f < canonical {
					canonical = f
				}
			}
			q.FoldMap[string(r)] = string(canonical)
		}
	}
	r, e := native.RunPCRE2(ctx, q, p.nativeTimeout)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if e != nil {
		return nil, &ExecutionError{Code: e.Error()}
	}
	if r.Spans == nil {
		return nil, nil
	}
	m := &Match{}
	for _, s := range r.Spans {
		if len(s) != 2 {
			return nil, &ExecutionError{Code: "native_protocol"}
		}
		a, b := s[0], s[1]
		if a == -1 && b == -1 {
			m.Captures = append(m.Captures, Capture{Start: -1, End: -1})
			continue
		}
		if a < 0 || b < a || b > len(input) || (a < len(input) && !utf8.RuneStart(input[a])) || (b < len(input) && !utf8.RuneStart(input[b])) {
			return nil, &ExecutionError{Code: "unrepresentable_pcre2_match"}
		}
		m.Captures = append(m.Captures, Capture{Start: a, End: b})
	}
	if len(m.Captures) != p.captureCount+1 {
		return nil, &ExecutionError{Code: "native_protocol"}
	}
	m.Start, m.End = m.Captures[0].Start, m.Captures[0].End
	return m, nil
}
