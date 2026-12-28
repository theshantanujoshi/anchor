package regex

import (
	"bufio"
	"context"
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"io"
	"unicode/utf8"
)

type StreamOptions struct {
	MaxInputBytes int64
	MaxMatches    int
}

func (p *Pattern) streamLiteral() (string, error) {
	node, e := Parse(p.source, p.parseOptions)
	if e != nil {
		return "", e
	}
	var collect func(ast.Node) (string, bool)
	collect = func(n ast.Node) (string, bool) {
		switch x := n.(type) {
		case *ast.Literal:
			return string(x.Value), true
		case *ast.Concat:
			a, ok := collect(x.Left)
			if !ok {
				return "", false
			}
			b, ok := collect(x.Right)
			return a + b, ok
		case *ast.Group:
			if x.Index == 0 {
				return collect(x.Expr)
			}
		}
		return "", false
	}
	literal, ok := collect(node)
	if !ok || literal == "" {
		return "", &ExecutionError{Code: "unsupported_stream_semantics"}
	}
	return literal, nil
}

// FindAllReader streams the proven nonempty literal-only subset. It never
// retains the complete subject; reader cancellation requires a cooperative
// Reader (or caller-closing a blocked transport).
func (p *Pattern) FindAllReader(ctx context.Context, reader io.Reader, options StreamOptions) ([]*Match, error) {
	if ctx == nil || reader == nil {
		return nil, &ExecutionError{Code: "invalid_stream_input"}
	}
	if options.MaxInputBytes == 0 {
		options.MaxInputBytes = 64 << 20
	}
	if options.MaxMatches == 0 {
		options.MaxMatches = 1000
	}
	if options.MaxInputBytes < 1 || options.MaxInputBytes > 1<<30 || options.MaxMatches < 1 || options.MaxMatches > 10000 {
		return nil, &ExecutionError{Code: "invalid_stream_limit"}
	}
	literal, e := p.streamLiteral()
	if e != nil {
		return nil, e
	}
	prefix := make([]int, len(literal))
	for i, j := 1, 0; i < len(literal); i++ {
		for j > 0 && literal[i] != literal[j] {
			j = prefix[j-1]
		}
		if literal[i] == literal[j] {
			j++
		}
		prefix[i] = j
	}
	r := bufio.NewReaderSize(reader, 4096)
	var out []*Match
	offset, matched := 0, 0
	for {
		if e = ctx.Err(); e != nil {
			return out, e
		}
		scalar, size, err := r.ReadRune()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		if scalar == utf8.RuneError && size == 1 {
			return out, &ExecutionError{Code: "invalid_utf8"}
		}
		if int64(offset+size) > options.MaxInputBytes {
			return out, &ExecutionError{Code: "input_limit"}
		}
		encoded := string(scalar)
		for i := 0; i < len(encoded); i++ {
			b := encoded[i]
			for matched > 0 && literal[matched] != b {
				matched = prefix[matched-1]
			}
			if literal[matched] == b {
				matched++
			}
			offset++
			if matched == len(literal) {
				if len(out) >= options.MaxMatches {
					return out, &ExecutionError{Code: "match_limit"}
				}
				start := offset - len(literal)
				out = append(out, &Match{Start: start, End: offset, Captures: []Capture{{Start: start, End: offset}}})
				matched = 0
			}
		}
	}
}
func (p *Pattern) StreamingEligibility() error {
	_, e := p.streamLiteral()
	if e != nil {
		return fmt.Errorf("literal streaming eligibility: %w", e)
	}
	return nil
}
