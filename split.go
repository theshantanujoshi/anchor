package regex

import "context"

type SplitOptions struct {
	MaxParts        int
	MaxBytes        int
	IncludeCaptures bool
	Iteration       IterationOptions
}

func (p *Pattern) Split(ctx context.Context, input string, options SplitOptions) ([]string, error) {
	parts := options.MaxParts
	if parts == 0 {
		parts = 1000
	}
	limit := options.MaxBytes
	if limit == 0 {
		limit = MaxResultBytes
	}
	if parts < 1 || parts > 10000 || limit < 0 || limit > MaxResultBytes {
		return nil, &ExecutionError{Code: "invalid_split_limit"}
	}
	it, e := p.Iterator(ctx, input, options.Iteration)
	if e != nil {
		return nil, e
	}
	out := []string{}
	cursor, bytes := 0, 0
	appendPart := func(s string) error {
		if bytes+len(s) > limit {
			return &ExecutionError{Code: "output_limit"}
		}
		bytes += len(s)
		out = append(out, s)
		return nil
	}
	for len(out) < parts-1 {
		m, e := it.Next()
		if e != nil {
			return nil, e
		}
		if m == nil {
			break
		}
		if m.Start == m.End && (m.Start == 0 || m.Start == len(input)) {
			continue
		}
		slots := 0
		if options.IncludeCaptures {
			slots = len(m.Captures) - 1
		}
		if len(out)+1+slots >= parts {
			break
		}
		if e = appendPart(input[cursor:m.Start]); e != nil {
			return nil, e
		}
		if options.IncludeCaptures {
			for _, c := range m.Captures[1:] {
				value := ""
				if c.Start >= 0 {
					value = input[c.Start:c.End]
				}
				if e = appendPart(value); e != nil {
					return nil, e
				}
			}
		}
		cursor = m.End
	}
	if e = appendPart(input[cursor:]); e != nil {
		return nil, e
	}
	return out, nil
}
